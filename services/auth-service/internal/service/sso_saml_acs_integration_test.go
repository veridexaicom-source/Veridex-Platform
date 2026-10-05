//go:build integration

package service_test

import (
	"bytes"
	"compress/flate"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/crewjam/saml"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/cache"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/service"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/testutil/samlidp"
)

// Unit 51 exit-gate item 9 (plan "Phase AUTH-1", D3): the SAML assertion
// consumer, end to end through SSOService against real Postgres and Redis,
// driven by an in-process identity provider that signs real responses. Before
// this file the SAML tests covered provider-config validation only.
//
// Every refusal must (a) return an error, (b) name the control that refused it,
// and (c) leave no trace: no token pair, no new user, no new session.

const samlPublicBase = "https://auth.example.test"

type samlEnv struct {
	t          *testing.T
	pool       *pgxpool.Pool
	svc        *service.SSOService
	idp        *samlidp.IdP
	tenantID   uuid.UUID
	adminEmail string
	providerID uuid.UUID
}

func newSAMLEnv(t *testing.T) *samlEnv {
	t.Helper()
	pool := newTestPool(t)
	redis := newTestRedis(t)
	userStore := store.NewUserStore(pool)
	privKey, pubKeySet := testSigningKey(t)
	tokenSvc := service.NewTokenService(
		store.NewTokenStore(pool), userStore, store.NewRoleStore(pool), nil, nil, nil, store.NewSessionStore(pool),
		redis, privKey, pubKeySet, 15*time.Minute, 720*time.Hour, "test-audience", "test-issuer",
	)
	svc := service.NewSSOService(store.NewSSOStore(pool), userStore, tokenSvc, cache.NewSSOStateStore(redis, 5*time.Minute), samlPublicBase)

	adminEmail := fmt.Sprintf("saml-admin-%s@example.test", uuid.NewString()[:8])
	tenantID, adminID, _ := createTestTenantAndUser(t, pool, adminEmail)

	idp, err := samlidp.New("https://idp.example.test/metadata")
	if err != nil {
		t.Fatal(err)
	}
	e := &samlEnv{t: t, pool: pool, svc: svc, idp: idp, tenantID: tenantID, adminEmail: adminEmail}
	e.providerID = e.addProvider(adminID, idp, true)
	return e
}

func (e *samlEnv) addProvider(createdBy uuid.UUID, idp *samlidp.IdP, enabled bool) uuid.UUID {
	cfg, _ := json.Marshal(model.SAMLConfig{EntityID: idp.EntityID, SSOURL: "https://idp.example.test/sso", X509Cert: idp.CertPEM})
	p, err := e.svc.Create(context.Background(), &model.CreateSSOProviderRequest{
		TenantID: e.tenantID, ProviderType: "saml", DisplayName: "Test IdP " + uuid.NewString()[:8], Config: cfg, Enabled: enabled,
	}, createdBy)
	if err != nil {
		e.t.Fatalf("create provider: %v", err)
	}
	return p.ID
}

func (e *samlEnv) count(query string, args ...any) int {
	e.t.Helper()
	var n int
	if err := e.pool.QueryRow(context.Background(), query, args...).Scan(&n); err != nil {
		e.t.Fatal(err)
	}
	return n
}

func (e *samlEnv) users() int {
	return e.count(`SELECT count(*) FROM users WHERE tenant_id = $1`, e.tenantID)
}

func (e *samlEnv) sessions() int {
	return e.count(`SELECT count(*) FROM user_sessions s JOIN users u ON u.id = s.user_id WHERE u.tenant_id = $1`, e.tenantID)
}

// login starts a login and returns the RelayState and the AuthnRequest ID the
// IdP must answer.
func (e *samlEnv) login(providerID uuid.UUID) (relay, requestID string) {
	e.t.Helper()
	redirect, err := e.svc.InitiateLogin(context.Background(), providerID)
	if err != nil {
		e.t.Fatalf("initiate login: %v", err)
	}
	u, err := url.Parse(redirect)
	if err != nil {
		e.t.Fatal(err)
	}
	raw, err := base64.StdEncoding.DecodeString(u.Query().Get("SAMLRequest"))
	if err != nil {
		e.t.Fatalf("decode SAMLRequest: %v", err)
	}
	xml, err := io.ReadAll(flate.NewReader(bytes.NewReader(raw)))
	if err != nil {
		e.t.Fatalf("inflate SAMLRequest: %v", err)
	}
	m := regexp.MustCompile(`\bID="([^"]+)"`).FindSubmatch(xml)
	if m == nil {
		e.t.Fatalf("no ID in AuthnRequest: %s", xml)
	}
	return u.Query().Get("RelayState"), string(m[1])
}

func (e *samlEnv) acs(providerID uuid.UUID) string {
	return fmt.Sprintf("%s/v1/auth/sso/%s/callback", samlPublicBase, providerID)
}

func (e *samlEnv) goodResponse(providerID uuid.UUID, requestID, nameID string) samlidp.Response {
	return samlidp.Response{
		NameID: nameID, InResponseTo: requestID, Audience: samlPublicBase + "/v1/auth/sso/metadata",
		Destination: e.acs(providerID), Recipient: e.acs(providerID),
	}
}

func (e *samlEnv) callback(providerID uuid.UUID, form url.Values) (*model.TokenPair, error) {
	e.t.Helper()
	r, _ := http.NewRequest(http.MethodPost, e.acs(providerID), strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return e.svc.HandleCallback(context.Background(), providerID, r)
}

func TestSAMLACS_ValidResponseSignsInAndProvisions(t *testing.T) {
	e := newSAMLEnv(t)
	newcomer := fmt.Sprintf("saml-new-%s@example.test", uuid.NewString()[:8])
	usersBefore, sessionsBefore := e.users(), e.sessions()

	relay, id := e.login(e.providerID)
	form, err := e.idp.Form(e.goodResponse(e.providerID, id, newcomer), relay)
	if err != nil {
		t.Fatal(err)
	}
	pair, err := e.svc.HandleCallback(context.Background(), e.providerID, postForm(e.acs(e.providerID), form))
	if err != nil || pair == nil || pair.AccessToken == "" {
		t.Fatalf("valid response refused: %v", err)
	}
	if e.users() != usersBefore+1 || e.sessions() != sessionsBefore+1 {
		t.Fatalf("users %d to %d, sessions %d to %d; want one new of each", usersBefore, e.users(), sessionsBefore, e.sessions())
	}
}

func TestSAMLACS_ExistingUserSignsInWithoutANewUser(t *testing.T) {
	e := newSAMLEnv(t)
	usersBefore := e.users()
	relay, id := e.login(e.providerID)
	form, _ := e.idp.Form(e.goodResponse(e.providerID, id, e.adminEmail), relay)
	if pair, err := e.callback(e.providerID, form); err != nil || pair == nil {
		t.Fatalf("existing user refused: %v", err)
	}
	if e.users() != usersBefore {
		t.Fatalf("an existing user's login created a user: %d to %d", usersBefore, e.users())
	}
}

func postForm(target string, form url.Values) *http.Request {
	r, _ := http.NewRequest(http.MethodPost, target, strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return r
}

func TestSAMLACS_UnsafeResponsesAreRefusedForTheirOwnReasonAndLeaveNoTrace(t *testing.T) {
	other, err := samlidp.New("https://idp.example.test/metadata") // same entity ID, a different key
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name string
		mod  func(e *samlEnv, r *samlidp.Response)
		want string // text in the verifier's private reason
	}{
		{"unsigned", func(_ *samlEnv, r *samlidp.Response) { r.Unsigned = true }, "signature element not present"},
		{"signed by another key", func(_ *samlEnv, r *samlidp.Response) { r.SignedBy = other }, "cannot validate signature"},
		{"NameID changed to the admin after signing", func(e *samlEnv, r *samlidp.Response) {
			r.Mutate = func(x string) string { return strings.Replace(x, "victim@example.test", e.adminEmail, 1) }
		}, "cannot validate signature"},
		{"wrong audience", func(_ *samlEnv, r *samlidp.Response) { r.Audience = "https://other.example.test/metadata" }, "AudienceRestriction"},
		{"no audience restriction at all", func(_ *samlEnv, r *samlidp.Response) { r.NoAudience = true }, "no AudienceRestriction"},
		{"expired", func(_ *samlEnv, r *samlidp.Response) {
			past := time.Now().Add(-time.Hour)
			r.NotBefore, r.NotOnOrAfter, r.IssueInstant = past.Add(-time.Minute), past, past
		}, "expired"},
		{"InResponseTo does not match the request", func(_ *samlEnv, r *samlidp.Response) { r.InResponseTo = "id-someone-elses" }, "InResponseTo"},
		{"wrong issuer", func(_ *samlEnv, r *samlidp.Response) { r.Issuer = "https://evil.example.test/metadata" }, "Issuer"},
		{"wrong destination", func(_ *samlEnv, r *samlidp.Response) { r.Destination = "https://evil.example.test/callback" }, "Destination"},
		{"wrong recipient", func(_ *samlEnv, r *samlidp.Response) { r.Recipient = "https://evil.example.test/callback" }, "Recipient"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := newSAMLEnv(t)
			relay, id := e.login(e.providerID)
			resp := e.goodResponse(e.providerID, id, "victim@example.test")
			c.mod(e, &resp)
			form, err := e.idp.Form(resp, relay)
			if err != nil {
				t.Fatal(err)
			}
			usersBefore, sessionsBefore := e.users(), e.sessions()
			pair, err := e.callback(e.providerID, form)
			if err == nil || pair != nil {
				t.Fatalf("an unsafe response was accepted: pair %v", pair != nil)
			}
			var ire *saml.InvalidResponseError
			if !errors.As(err, &ire) || ire.PrivateErr == nil || !strings.Contains(ire.PrivateErr.Error(), c.want) {
				t.Fatalf("refused for the wrong reason: %v (want %q)", err, c.want)
			}
			if e.users() != usersBefore || e.sessions() != sessionsBefore {
				t.Fatalf("a refused response left a trace: users %d to %d, sessions %d to %d", usersBefore, e.users(), sessionsBefore, e.sessions())
			}
		})
	}
}

// A response is single-use: the RelayState is consumed by the first callback,
// so replaying the same bytes must fail and must not add a session.
func TestSAMLACS_ReplayIsRefused(t *testing.T) {
	e := newSAMLEnv(t)
	relay, id := e.login(e.providerID)
	form, _ := e.idp.Form(e.goodResponse(e.providerID, id, e.adminEmail), relay)
	if _, err := e.callback(e.providerID, form); err != nil {
		t.Fatalf("first callback refused: %v", err)
	}
	sessions := e.sessions()
	pair, err := e.callback(e.providerID, form)
	if err == nil || pair != nil || !strings.Contains(err.Error(), "sso state not found or expired") {
		t.Fatalf("replay: pair %v, err %v; want a refusal for the consumed state", pair != nil, err)
	}
	if e.sessions() != sessions {
		t.Fatal("a replay created a session")
	}
}

// A login started for provider A must not complete at provider B's callback,
// even with a response B's IdP signed.
func TestSAMLACS_StateFromAnotherProviderIsRefused(t *testing.T) {
	e := newSAMLEnv(t)
	var adminID uuid.UUID
	if err := e.pool.QueryRow(context.Background(), `SELECT id FROM users WHERE tenant_id = $1 LIMIT 1`, e.tenantID).Scan(&adminID); err != nil {
		t.Fatal(err)
	}
	providerB := e.addProvider(adminID, e.idp, true)

	relayA, idA := e.login(e.providerID)
	form, _ := e.idp.Form(e.goodResponse(providerB, idA, e.adminEmail), relayA)
	sessions := e.sessions()
	pair, err := e.callback(providerB, form)
	if err == nil || pair != nil || !strings.Contains(err.Error(), "state does not match provider") {
		t.Fatalf("pair %v, err %v; want 'state does not match provider'", pair != nil, err)
	}
	if e.sessions() != sessions {
		t.Fatal("a cross-provider callback created a session")
	}
}

func TestSAMLACS_MissingOrUnknownRelayStateIsRefused(t *testing.T) {
	e := newSAMLEnv(t)
	_, id := e.login(e.providerID)
	for name, relay := range map[string]string{"missing": "", "never issued": "not-a-real-state"} {
		t.Run(name, func(t *testing.T) {
			form, _ := e.idp.Form(e.goodResponse(e.providerID, id, e.adminEmail), relay)
			sessions := e.sessions()
			if pair, err := e.callback(e.providerID, form); err == nil || pair != nil {
				t.Fatalf("accepted with RelayState %q", relay)
			}
			if e.sessions() != sessions {
				t.Fatal("a refused callback created a session")
			}
		})
	}
}

func TestSAMLACS_DisabledProviderCannotStartALogin(t *testing.T) {
	e := newSAMLEnv(t)
	var adminID uuid.UUID
	if err := e.pool.QueryRow(context.Background(), `SELECT id FROM users WHERE tenant_id = $1 LIMIT 1`, e.tenantID).Scan(&adminID); err != nil {
		t.Fatal(err)
	}
	disabled := e.addProvider(adminID, e.idp, false)
	if _, err := e.svc.InitiateLogin(context.Background(), disabled); err == nil {
		t.Fatal("a disabled provider started a login")
	}
}
