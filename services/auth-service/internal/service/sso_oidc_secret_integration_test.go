//go:build integration

package service_test

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/cache"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/service"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/testutil/oidcidp"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/testutil/samlidp"
)

// OIDC client secrets: sealed by auth-service, stored only as ciphertext
// bound to their row, and sent to the IdP's token endpoint at login. Before
// this file the secret was never resolved and every OIDC login sent an empty
// one. The IdP here refuses a wrong secret exactly like a real one.

const oidcPublicBase = "https://auth.example.test"

var (
	oidcKeyV1 = strings.Repeat("a1", 32)
	oidcKeyV2 = strings.Repeat("b2", 32)
)

type oidcEnv struct {
	t        *testing.T
	pool     *pgxpool.Pool
	newSvc   func(cur string, curVer int, prev string, prevVer int) *service.SSOService
	svc      *service.SSOService
	idp      *oidcidp.IdP
	tenantID uuid.UUID
	adminID  uuid.UUID
	provider uuid.UUID
}

func newOIDCEnv(t *testing.T) *oidcEnv {
	t.Helper()
	pool := newTestPool(t)
	redis := newTestRedis(t)
	userStore := store.NewUserStore(pool)
	privKey, pubKeySet := testSigningKey(t)
	tokenSvc := service.NewTokenService(
		store.NewTokenStore(pool), userStore, store.NewRoleStore(pool), nil, nil, nil, store.NewSessionStore(pool),
		redis, privKey, pubKeySet, 15*time.Minute, 720*time.Hour, "test-audience", "test-issuer",
	)
	newSvc := func(cur string, curVer int, prev string, prevVer int) *service.SSOService {
		s, err := service.NewSSOService(store.NewSSOStore(pool), userStore, tokenSvc, cache.NewSSOStateStore(redis, 5*time.Minute), oidcPublicBase).
			WithClientSecretKeys(cur, curVer, prev, prevVer)
		if err != nil {
			t.Fatalf("configure keys: %v", err)
		}
		return s
	}
	tenantID, adminID, _ := createTestTenantAndUser(t, pool, fmt.Sprintf("oidc-admin-%s@example.test", uuid.NewString()[:8]))
	e := &oidcEnv{t: t, pool: pool, newSvc: newSvc, svc: newSvc(oidcKeyV1, 1, "", 0), tenantID: tenantID, adminID: adminID}
	e.idp = e.newIdP()
	e.provider = e.create(e.svc, e.tenantID, e.idp, e.idp.ClientSecret)
	return e
}

func (e *oidcEnv) newIdP() *oidcidp.IdP {
	e.t.Helper()
	idp, err := oidcidp.New("client-"+uuid.NewString()[:8], "secret-"+uuid.NewString())
	if err != nil {
		e.t.Fatal(err)
	}
	e.t.Cleanup(idp.Close)
	return idp
}

func oidcConfig(idp *oidcidp.IdP) json.RawMessage {
	cfg, _ := json.Marshal(model.OIDCConfig{Issuer: idp.Issuer(), ClientID: idp.ClientID})
	return cfg
}

func (e *oidcEnv) create(svc *service.SSOService, tenantID uuid.UUID, idp *oidcidp.IdP, secret string) uuid.UUID {
	e.t.Helper()
	p, err := svc.Create(context.Background(), &model.CreateSSOProviderRequest{
		TenantID: tenantID, ProviderType: "oidc", DisplayName: "OIDC " + uuid.NewString()[:8],
		Config: oidcConfig(idp), Enabled: true, ClientSecret: secret,
	}, e.adminID)
	if err != nil {
		e.t.Fatalf("create provider: %v", err)
	}
	return p.ID
}

// login runs the whole round trip: auth-service's redirect, the user signing
// in at idp, and the callback that exchanges the code.
func (e *oidcEnv) login(svc *service.SSOService, providerID uuid.UUID, idp *oidcidp.IdP, email string) (*model.TokenPair, error) {
	e.t.Helper()
	ctx := idp.Context(context.Background())
	authURL, err := svc.InitiateLogin(ctx, providerID)
	if err != nil {
		return nil, fmt.Errorf("initiate: %w", err)
	}
	code, state, err := idp.Authorize(authURL, email)
	if err != nil {
		return nil, err
	}
	cb := fmt.Sprintf("%s/v1/auth/sso/%s/callback?%s", oidcPublicBase, providerID, url.Values{"code": {code}, "state": {state}}.Encode())
	r, _ := http.NewRequest(http.MethodGet, cb, nil)
	return svc.HandleCallback(ctx, providerID, r)
}

func (e *oidcEnv) email() string {
	return fmt.Sprintf("oidc-user-%s@example.test", uuid.NewString()[:8])
}

func (e *oidcEnv) row(id uuid.UUID) (config, enc string, ver *int) {
	e.t.Helper()
	var encp *string
	if err := e.pool.QueryRow(context.Background(),
		`SELECT config::text, client_secret_encrypted, client_secret_key_version FROM sso_providers WHERE id = $1`, id,
	).Scan(&config, &encp, &ver); err != nil {
		e.t.Fatal(err)
	}
	if encp != nil {
		enc = *encp
	}
	return config, enc, ver
}

func (e *oidcEnv) sessions() int {
	var n int
	if err := e.pool.QueryRow(context.Background(),
		`SELECT count(*) FROM user_sessions s JOIN users u ON u.id = s.user_id WHERE u.tenant_id = $1`, e.tenantID,
	).Scan(&n); err != nil {
		e.t.Fatal(err)
	}
	return n
}

func TestOIDCSecret_LoginSendsTheStoredSecret(t *testing.T) {
	e := newOIDCEnv(t)
	pair, err := e.login(e.svc, e.provider, e.idp, e.email())
	if err != nil || pair == nil || pair.AccessToken == "" {
		t.Fatalf("login refused: %v", err)
	}
	got := e.idp.ReceivedSecrets()
	if len(got) == 0 || got[len(got)-1] != e.idp.ClientSecret {
		t.Fatalf("token endpoint received %q, want the stored secret", got)
	}
}

func TestOIDCSecret_NeverStoredOrReturnedInPlaintext(t *testing.T) {
	e := newOIDCEnv(t)
	secret := e.idp.ClientSecret
	config, enc, ver := e.row(e.provider)
	if enc == "" || ver == nil || *ver != 1 {
		t.Fatalf("stored secret %q version %v, want ciphertext under version 1", enc, ver)
	}
	for _, leak := range []string{secret, hex.EncodeToString([]byte(secret))} {
		if strings.Contains(config, leak) || strings.Contains(enc, leak) {
			t.Fatal("plaintext secret is in the database row")
		}
	}

	ctx := context.Background()
	got, _ := e.svc.List(ctx, e.tenantID)
	one, _ := store.NewSSOStore(e.pool).Get(ctx, e.tenantID, e.provider)
	upd, err := e.svc.Update(ctx, e.tenantID, e.provider, &model.UpdateSSOProviderRequest{ClientSecret: &secret})
	if err != nil {
		t.Fatal(err)
	}
	for name, v := range map[string]any{"list": got, "get": one, "update": upd} {
		b, _ := json.Marshal(v)
		if strings.Contains(string(b), secret) || strings.Contains(string(b), enc) || strings.Contains(string(b), "client_secret_encrypted") {
			t.Fatalf("%s response exposes the secret or its ciphertext: %s", name, b)
		}
		if !strings.Contains(string(b), `"has_client_secret":true`) {
			t.Fatalf("%s response does not report has_client_secret: %s", name, b)
		}
	}
}

func TestOIDCSecret_CreateRefusesUnsafeInput(t *testing.T) {
	e := newOIDCEnv(t)
	samlIdP, err := samlidp.New("https://idp.example.test/metadata")
	if err != nil {
		t.Fatal(err)
	}
	samlCfg, _ := json.Marshal(model.SAMLConfig{EntityID: samlIdP.EntityID, SSOURL: "https://idp.example.test/sso", X509Cert: samlIdP.CertPEM})
	cases := []struct {
		name string
		svc  *service.SSOService
		req  model.CreateSSOProviderRequest
	}{
		{"no secret", e.svc, model.CreateSSOProviderRequest{ProviderType: "oidc", Config: oidcConfig(e.idp)}},
		{"blank secret", e.svc, model.CreateSSOProviderRequest{ProviderType: "oidc", Config: oidcConfig(e.idp), ClientSecret: "  "}},
		{"secret inside config", e.svc, model.CreateSSOProviderRequest{ProviderType: "oidc",
			Config: json.RawMessage(`{"issuer":"` + e.idp.Issuer() + `","client_id":"c","client_secret":"plain-in-config"}`), ClientSecret: "x"}},
		{"secret on a saml provider", e.svc, model.CreateSSOProviderRequest{ProviderType: "saml",
			Config: samlCfg, ClientSecret: "x"}},
		{"no encryption key configured", e.newSvc("", 1, "", 0), model.CreateSSOProviderRequest{ProviderType: "oidc", Config: oidcConfig(e.idp), ClientSecret: "x"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var before int
			e.pool.QueryRow(context.Background(), `SELECT count(*) FROM sso_providers WHERE tenant_id = $1`, e.tenantID).Scan(&before)
			c.req.TenantID, c.req.DisplayName = e.tenantID, "bad "+uuid.NewString()[:8]
			if _, err := c.svc.Create(context.Background(), &c.req, e.adminID); err == nil {
				t.Fatal("accepted")
			}
			var after int
			e.pool.QueryRow(context.Background(), `SELECT count(*) FROM sso_providers WHERE tenant_id = $1`, e.tenantID).Scan(&after)
			if after != before {
				t.Fatal("a refused create left a row")
			}
		})
	}
}

// The attack this binding stops: someone with write access to the table
// copies tenant A's ciphertext into tenant B's provider, which points at an
// IdP they control, and waits for a login to post A's secret to it.
func TestOIDCSecret_CiphertextCopiedToAnotherRowIsNeverSent(t *testing.T) {
	e := newOIDCEnv(t)
	otherTenant, _, _ := createTestTenantAndUser(t, e.pool, fmt.Sprintf("oidc-other-%s@example.test", uuid.NewString()[:8]))
	attackerIdP := e.newIdP()
	target := e.create(e.svc, otherTenant, attackerIdP, attackerIdP.ClientSecret)

	if _, err := e.pool.Exec(context.Background(),
		`UPDATE sso_providers SET client_secret_encrypted = src.client_secret_encrypted, client_secret_key_version = src.client_secret_key_version
		 FROM sso_providers src WHERE src.id = $1 AND sso_providers.id = $2`, e.provider, target); err != nil {
		t.Fatal(err)
	}
	if _, err := e.login(e.svc, target, attackerIdP, e.email()); err == nil {
		t.Fatal("login succeeded with a ciphertext copied from another tenant")
	}
	for _, s := range attackerIdP.ReceivedSecrets() {
		if s == e.idp.ClientSecret {
			t.Fatal("tenant A's secret reached tenant B's IdP")
		}
	}
	if n := len(attackerIdP.ReceivedSecrets()); n != 0 {
		t.Fatalf("the IdP was sent %d secrets; the copied row must fail before any network call", n)
	}
}

func TestOIDCSecret_ChangingTheIdPNeedsANewSecret(t *testing.T) {
	e := newOIDCEnv(t)
	ctx := context.Background()
	newIdP := e.newIdP()
	cfg := oidcConfig(newIdP)
	_, encBefore, _ := e.row(e.provider)

	if _, err := e.svc.Update(ctx, e.tenantID, e.provider, &model.UpdateSSOProviderRequest{Config: &cfg}); err == nil {
		t.Fatal("issuer changed without a new secret: the old IdP's secret would go to the new one")
	}
	if cfgNow, encNow, _ := e.row(e.provider); encNow != encBefore || strings.Contains(cfgNow, newIdP.Issuer()) {
		t.Fatal("a refused update changed the row")
	}
	sameIssuerNewClient := json.RawMessage(`{"issuer":"` + e.idp.Issuer() + `","client_id":"other-client"}`)
	if _, err := e.svc.Update(ctx, e.tenantID, e.provider, &model.UpdateSSOProviderRequest{Config: &sameIssuerNewClient}); err == nil {
		t.Fatal("client_id changed without a new secret")
	}

	secret := newIdP.ClientSecret
	if _, err := e.svc.Update(ctx, e.tenantID, e.provider, &model.UpdateSSOProviderRequest{Config: &cfg, ClientSecret: &secret}); err != nil {
		t.Fatalf("issuer change with a new secret refused: %v", err)
	}
	if _, err := e.login(e.svc, e.provider, newIdP, e.email()); err != nil {
		t.Fatalf("login through the new IdP: %v", err)
	}
	for _, s := range newIdP.ReceivedSecrets() {
		if s == e.idp.ClientSecret {
			t.Fatal("the old IdP's secret reached the new IdP")
		}
	}
}

func TestOIDCSecret_UnrelatedUpdatesKeepTheSecret(t *testing.T) {
	e := newOIDCEnv(t)
	ctx := context.Background()
	name, off, on := "Renamed "+uuid.NewString()[:8], false, true
	sameCfg := oidcConfig(e.idp)
	for _, req := range []model.UpdateSSOProviderRequest{{DisplayName: &name}, {Enabled: &off}, {Enabled: &on}, {Config: &sameCfg}} {
		if _, err := e.svc.Update(ctx, e.tenantID, e.provider, &req); err != nil {
			t.Fatalf("update %+v: %v", req, err)
		}
	}
	if _, err := e.login(e.svc, e.provider, e.idp, e.email()); err != nil {
		t.Fatalf("login after unrelated updates: %v", err)
	}
}

func TestOIDCSecret_KeyRotation(t *testing.T) {
	e := newOIDCEnv(t) // sealed under v1
	rotated := e.newSvc(oidcKeyV2, 2, oidcKeyV1, 1)
	if _, err := e.login(rotated, e.provider, e.idp, e.email()); err != nil {
		t.Fatalf("v1 row during rotation (v2 current, v1 previous): %v", err)
	}
	secret := e.idp.ClientSecret
	if _, err := rotated.Update(context.Background(), e.tenantID, e.provider, &model.UpdateSSOProviderRequest{ClientSecret: &secret}); err != nil {
		t.Fatal(err)
	}
	if _, _, ver := e.row(e.provider); ver == nil || *ver != 2 {
		t.Fatalf("re-set secret stored under version %v, want 2", ver)
	}
	if _, err := e.login(e.newSvc(oidcKeyV2, 2, "", 0), e.provider, e.idp, e.email()); err != nil {
		t.Fatalf("v2 row after the previous key is removed: %v", err)
	}
	if _, err := e.login(e.newSvc(oidcKeyV1, 1, "", 0), e.provider, e.idp, e.email()); err == nil {
		t.Fatal("v2 row opened by a service holding only v1")
	}
}

// Rows written before migration 040 hold client_secret_ref and no secret.
// They must refuse to start a login rather than send an empty secret.
func TestOIDCSecret_RowWithoutASecretRefusesLogin(t *testing.T) {
	e := newOIDCEnv(t)
	legacy := uuid.New()
	if _, err := e.pool.Exec(context.Background(),
		`INSERT INTO sso_providers (id, tenant_id, provider_type, display_name, config, enabled, created_by)
		 VALUES ($1, $2, 'oidc', $3, $4, true, $5)`,
		legacy, e.tenantID, "Legacy "+uuid.NewString()[:8],
		`{"issuer":"`+e.idp.Issuer()+`","client_id":"`+e.idp.ClientID+`","client_secret_ref":"never-resolved"}`, e.adminID); err != nil {
		t.Fatal(err)
	}
	sent := len(e.idp.ReceivedSecrets())
	if _, err := e.svc.InitiateLogin(e.idp.Context(context.Background()), legacy); err == nil || !strings.Contains(err.Error(), "no client secret") {
		t.Fatalf("legacy row started a login: %v", err)
	}
	if len(e.idp.ReceivedSecrets()) != sent {
		t.Fatal("the IdP was contacted for a row with no secret")
	}
}

func TestOIDCSecret_WrongSecretIsRefusedByTheIdPAndLeavesNoSession(t *testing.T) {
	e := newOIDCEnv(t)
	wrong := "not-" + e.idp.ClientSecret
	if _, err := e.svc.Update(context.Background(), e.tenantID, e.provider, &model.UpdateSSOProviderRequest{ClientSecret: &wrong}); err != nil {
		t.Fatal(err)
	}
	before := e.sessions()
	if pair, err := e.login(e.svc, e.provider, e.idp, e.email()); err == nil || pair != nil {
		t.Fatal("login succeeded with the wrong client secret")
	}
	if e.sessions() != before {
		t.Fatal("a refused login created a session")
	}
}

// The table refuses inconsistent rows even if the service is bypassed.
func TestOIDCSecret_TableConstraints(t *testing.T) {
	e := newOIDCEnv(t)
	cases := map[string]string{
		"ciphertext without version": `UPDATE sso_providers SET client_secret_key_version = NULL WHERE id = $1`,
		"version without ciphertext": `UPDATE sso_providers SET client_secret_encrypted = NULL WHERE id = $1`,
		"secret on a saml row":       `UPDATE sso_providers SET provider_type = 'saml' WHERE id = $1`,
	}
	for name, q := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := e.pool.Exec(context.Background(), q, e.provider); err == nil {
				t.Fatal("constraint did not fire")
			}
		})
	}
}

// The race the conditional write closes: an admin sets a new secret for the
// IdP they see while another update moves the issuer. The test holds the
// issuer change uncommitted, lets the secret update read the old config and
// block on the row lock, then commits. The secret update must fail, never
// pair its secret with the new issuer.
func TestOIDCSecret_ConcurrentIssuerChangeCannotPairTheWrongSecret(t *testing.T) {
	e := newOIDCEnv(t)
	ctx := context.Background()
	_, encBefore, _ := e.row(e.provider)
	movedIdP := e.newIdP()

	tx, err := e.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `UPDATE sso_providers SET config = $1 WHERE id = $2`, oidcConfig(movedIdP), e.provider); err != nil {
		t.Fatal(err)
	}

	done := make(chan error, 1)
	secretForOldIdP := "rotated-" + e.idp.ClientSecret
	go func() {
		_, err := e.svc.Update(ctx, e.tenantID, e.provider, &model.UpdateSSOProviderRequest{ClientSecret: &secretForOldIdP})
		done <- err
	}()
	deadline := time.Now().Add(10 * time.Second)
	for {
		var waiting int
		e.pool.QueryRow(ctx, `SELECT count(*) FROM pg_stat_activity WHERE wait_event_type = 'Lock' AND query LIKE 'UPDATE sso_providers SET updated_at%'`).Scan(&waiting)
		if waiting > 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the service update never blocked on the row lock")
		}
		time.Sleep(20 * time.Millisecond)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}

	if err := <-done; !errors.Is(err, store.ErrSSOProviderChanged) {
		t.Fatalf("update over a concurrent issuer change: %v, want ErrSSOProviderChanged", err)
	}
	if _, encNow, _ := e.row(e.provider); encNow != encBefore {
		t.Fatal("the secret meant for the old IdP was stored next to the new issuer")
	}
}
