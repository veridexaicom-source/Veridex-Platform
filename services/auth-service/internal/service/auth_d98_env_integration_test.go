//go:build integration

// AUTH-D98 protected gate tests: shared environment.
//
// Written by the independent gate-test implementer (lean operating guide
// docs/operating-guide.md Section 2A.4), not by the builder, against the
// approved plan docs/evidence/auth-d98-claims/plan.md revision 8 and its
// annex (plan-annex.md, section 2). The assertions follow the plan's text
// and thresholds, not the code's behaviour: a test that fails here is a
// gate the code does not meet, and must not be "fixed" by editing the test.
//
// Every store and service runs on the auth_app runtime role
// (TEST_APP_DATABASE_URL: NOSUPERUSER NOBYPASSRLS, production RLS). The
// superuser pool (TEST_DATABASE_URL) is used only to seed fixtures and to
// read back what was written. The HTTP chains reuse the production
// middleware (JWTValidation, TenantAdminGuard, TenantScope, AdminGuard) and
// handlers; only TenantGuard (an X-Tenant-ID header check), the rate
// limiter and the SCIM bearer-token lookup are left out, because they are
// not what these gates test.
package service_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lestrrat-go/jwx/v2/jwk"
	"github.com/lestrrat-go/jwx/v2/jwt"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/auth"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/handler"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/service"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

const (
	d98Issuer   = "test-issuer"
	d98Audience = "test-audience"
	// d98MaxTTL is plan C5's cap: exp is at most iat + 240.
	d98MaxTTL = 240
	// d98SCIMTenantHeader stands in for SCIMAuth's bearer-token lookup.
	d98SCIMTenantHeader = "X-Test-SCIM-Tenant"
)

// d98ApproverRoles are the approver roles no token may carry in this plan
// (C6, OD-7).
var d98ApproverRoles = []string{"classification-approver", "break-glass-approver", "scan-exception-approver"}

// d98ReservedNames are the names C6 reserves on create and rename.
var d98ReservedNames = []string{"superadmin", "tenant-admin", "classification-approver", "break-glass-approver", "scan-exception-approver", "department-admin"}

// d98C7Claims is exactly the claim set plan C7 says the ingestion token
// carries.
var d98C7Claims = []string{"iss", "sub", "tenant_id", "aud", "jti", "iat", "exp", "actor_type", "clearance_level", "max_assignable_level", "department_ids", "roles", "revocation_epoch"}

type d98Env struct {
	t        *testing.T
	seed     *pgxpool.Pool // superuser: fixtures and read-back only
	app      *pgxpool.Pool // auth_app: everything under test
	priv     jwk.Key
	pub      jwk.Set
	jwtSvc   *auth.JWTService
	users    *store.UserStore
	roles    *store.RoleStore
	groups   *store.GroupStore
	clear    *store.ClearanceStore
	tokStore *store.TokenStore
	tenants  *store.TenantStore
	userSvc  *service.UserService
	tokens   *service.TokenService
	audit    *service.AuditService
	life     *service.MembershipLifecycleService
	scim     *service.SCIMService
	router   chi.Router
	schema   *d98Schema
}

func newD98Env(t *testing.T) *d98Env {
	t.Helper()
	e := &d98Env{t: t, seed: newTestPool(t), app: newAppPool(t)}
	e.requireProductionRole()
	e.priv, e.pub = testSigningKey(t)
	jwks := auth.NewJWKSManager("")
	jwks.SetKeySetForTesting(e.pub)
	e.jwtSvc = auth.NewJWTService(jwks, d98Audience, d98Issuer)
	e.users = store.NewUserStore(e.app)
	e.roles = store.NewRoleStore(e.app)
	e.groups = store.NewGroupStore(e.app)
	e.clear = store.NewClearanceStore(e.app)
	e.tokStore = store.NewTokenStore(e.app)
	e.tenants = store.NewTenantStore(e.app)
	e.userSvc = service.NewUserService(e.users, e.roles, store.NewPermissionStore(e.app))
	e.tokens = e.tokenService(15 * time.Minute)
	e.audit = service.NewAuditService(store.NewAuditStore(e.seed), "test-auth-d98-hmac")
	e.life = service.NewMembershipLifecycleService(e.users, e.tokens, e.audit)
	e.scim = service.NewSCIMService(e.users, e.groups, e.life)
	e.router = e.buildRouter(e.exchangeService(e.tokStore))
	e.schema = loadD98Schema(t)
	return e
}

// requireProductionRole refuses to run unless the app pool really is a
// NOSUPERUSER NOBYPASSRLS role, so a relaxed test role cannot make these
// gates pass (AGENTS.md Section 8).
func (e *d98Env) requireProductionRole() {
	e.t.Helper()
	var super, bypass bool
	if err := e.app.QueryRow(context.Background(),
		`SELECT rolsuper, rolbypassrls FROM pg_roles WHERE rolname = current_user`).Scan(&super, &bypass); err != nil {
		e.t.Fatalf("read app role: %v", err)
	}
	if super || bypass {
		e.t.Fatalf("TEST_APP_DATABASE_URL must be a NOSUPERUSER NOBYPASSRLS role (got super=%v bypassrls=%v)", super, bypass)
	}
}

func (e *d98Env) tokenService(ttl time.Duration) *service.TokenService {
	return service.NewTokenService(e.tokStore, e.users, e.roles, nil, nil, nil, store.NewSessionStore(e.app),
		nil, e.priv, e.pub, ttl, 720*time.Hour, d98Audience, d98Issuer)
}

func (e *d98Env) exchangeService(tokStore *store.TokenStore) *service.IngestionExchangeService {
	return service.NewIngestionExchangeService(e.users, e.clear, tokStore, e.priv, d98Issuer)
}

// buildRouter mirrors the production route groups (internal/router) for the
// routes these gates exercise.
func (e *d98Env) buildRouter(exch *service.IngestionExchangeService) chi.Router {
	perms := store.NewPermissionStore(e.app)
	clearance := handler.NewClearanceHandler(e.userSvc, e.clear, e.roles, e.audit)
	tenantAdmin := handler.NewTenantAdminHandler(e.userSvc, e.roles, e.groups, perms,
		store.NewAuditStore(e.seed), store.NewTenantSettingsStore(e.app), e.audit, e.life)
	adminUser := handler.NewAdminUserHandler(e.userSvc, e.audit, e.roles, e.life)
	adminRole := handler.NewAdminRoleHandler(e.roles, perms)
	scimH := handler.NewSCIMHandler(e.scim)
	exH := handler.NewIngestionExchangeHandler(e.jwtSvc, exch)

	r := chi.NewRouter()
	r.Post("/v1/token/exchange", exH.Exchange)
	r.Route("/v1", func(r chi.Router) {
		r.Use(middleware.JWTValidation(e.jwtSvc))
		r.Group(func(r chi.Router) {
			r.Use(middleware.TenantAdminGuard)
			r.Use(middleware.TenantScope(store.WithTenant))
			r.Post("/tenant/users", tenantAdmin.InviteUser)
			r.Put("/tenant/users/{id}", tenantAdmin.UpdateUser)
			r.Delete("/tenant/users/{id}", tenantAdmin.DeactivateUser)
			r.Post("/tenant/roles", tenantAdmin.CreateRole)
			r.Put("/tenant/roles/{id}", tenantAdmin.UpdateRole)
			r.Put("/tenant/users/{id}/clearance", clearance.SetTenantClearance)
			r.Post("/tenant/users/{id}/department-admin", clearance.GrantDepartmentAdmin)
			r.Delete("/tenant/users/{id}/department-admin", clearance.RevokeDepartmentAdmin)
		})
		r.Group(func(r chi.Router) {
			r.Use(middleware.AdminGuard)
			r.Post("/admin/users", adminUser.Create)
			r.Put("/admin/users/{id}", adminUser.Update)
			r.Delete("/admin/users/{id}", adminUser.Delete)
			r.Post("/admin/users/{id}/roles", adminUser.AssignRole)
			r.Delete("/admin/users/{id}/roles/{role_id}", adminUser.RemoveRole)
			r.Post("/admin/roles", adminRole.Create)
			r.Delete("/admin/roles/{id}", adminRole.Delete)
			r.Put("/admin/users/{id}/ingestion-clearance", clearance.SetPlatformClearance)
		})
	})
	r.Route("/scim/v2", func(r chi.Router) {
		r.Use(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				id, err := uuid.Parse(req.Header.Get(d98SCIMTenantHeader))
				if err != nil {
					http.Error(w, "no scim tenant", http.StatusUnauthorized)
					return
				}
				next.ServeHTTP(w, req.WithContext(context.WithValue(req.Context(), middleware.CtxKeySCIMTenant, id)))
			})
		})
		r.Use(middleware.TenantScope(store.WithTenant))
		r.Post("/Users", scimH.CreateUser)
		r.Patch("/Users/{id}", scimH.PatchUser)
		r.Delete("/Users/{id}", scimH.DeleteUser)
	})
	return r
}

// --- HTTP -------------------------------------------------------------------

func (e *d98Env) do(method, path, token string, body any, headers ...string) *httptest.ResponseRecorder {
	e.t.Helper()
	var rd *bytes.Reader
	if body == nil {
		rd = bytes.NewReader(nil)
	} else {
		raw, err := json.Marshal(body)
		if err != nil {
			e.t.Fatalf("marshal body: %v", err)
		}
		rd = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, path, rd)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	rec := httptest.NewRecorder()
	e.router.ServeHTTP(rec, req)
	return rec
}

type d98Exchange struct {
	code  int
	token string
	body  string
	resp  map[string]any
}

func d98ExchangeForm(subject string) url.Values {
	return url.Values{
		"grant_type":         {"urn:ietf:params:oauth:grant-type:token-exchange"},
		"subject_token":      {subject},
		"subject_token_type": {"urn:ietf:params:oauth:token-type:access_token"},
		"audience":           {"ingestion"},
	}
}

func (e *d98Env) exchangeOn(r http.Handler, form url.Values) d98Exchange {
	e.t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/v1/token/exchange", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	out := d98Exchange{code: rec.Code, body: rec.Body.String()}
	_ = json.Unmarshal(rec.Body.Bytes(), &out.resp)
	if tok, ok := out.resp["access_token"].(string); ok {
		out.token = tok
	}
	return out
}

func (e *d98Env) exchangeForm(form url.Values) d98Exchange { return e.exchangeOn(e.router, form) }

func (e *d98Env) exchange(subject string) d98Exchange {
	return e.exchangeForm(d98ExchangeForm(subject))
}

// mustExchange exchanges subject, expects a token, and checks it against
// every AD-G2 property before returning its claims.
func (e *d98Env) mustExchange(subject string) map[string]any {
	e.t.Helper()
	res := e.exchange(subject)
	if res.code != http.StatusOK || res.token == "" {
		e.t.Fatalf("exchange: status %d, want 200 with a token; body %s", res.code, res.body)
	}
	sub, err := e.jwtSvc.ValidateToken(context.Background(), subject)
	if err != nil {
		e.t.Fatalf("subject token no longer validates: %v", err)
	}
	claims := e.ingestionClaims(res.token)
	e.assertD98Token(claims, sub.Expiry)
	return claims
}

// refused asserts that an exchange issued no token (AD-G3: 0 tokens).
func refused(t *testing.T, what string, res d98Exchange) {
	t.Helper()
	if res.code == http.StatusOK || res.token != "" {
		t.Errorf("%s: exchange issued a token (status %d); the plan requires a refusal", what, res.code)
	}
}

// --- tokens -----------------------------------------------------------------

func (e *d98Env) login(tenant, user uuid.UUID) *model.TokenPair {
	e.t.Helper()
	pair, err := e.tokens.GenerateTokenPair(store.WithTenant(context.Background(), tenant), user, "test-device", "127.0.0.1")
	if err != nil {
		e.t.Fatalf("GenerateTokenPair(%s): %v", user, err)
	}
	return pair
}

// signRaw signs an arbitrary claim set with the test key, for subject tokens
// that no minting path produces (a forged tenant claim, a spoofed claim).
func (e *d98Env) signRaw(claims map[string]any) string {
	e.t.Helper()
	b := jwt.NewBuilder()
	for k, v := range claims {
		b = b.Claim(k, v)
	}
	tok, err := b.Build()
	if err != nil {
		e.t.Fatalf("build raw token: %v", err)
	}
	signed, err := jwt.Sign(tok, jwt.WithKey(e.priv.Algorithm(), e.priv))
	if err != nil {
		e.t.Fatalf("sign raw token: %v", err)
	}
	return string(signed)
}

// ingestionClaims verifies an ingestion token's signature, issuer and
// audience, then returns its payload exactly as issued (numbers kept as
// json.Number so the schema check sees integers).
func (e *d98Env) ingestionClaims(tok string) map[string]any {
	e.t.Helper()
	if _, err := jwt.Parse([]byte(tok), jwt.WithKeySet(e.pub), jwt.WithValidate(true),
		jwt.WithAudience("ingestion"), jwt.WithIssuer(d98Issuer)); err != nil {
		e.t.Fatalf("ingestion token does not verify: %v", err)
	}
	parts := strings.Split(tok, ".")
	if len(parts) != 3 {
		e.t.Fatalf("ingestion token is not a compact JWS")
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		e.t.Fatalf("decode payload: %v", err)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var m map[string]any
	if err := dec.Decode(&m); err != nil {
		e.t.Fatalf("parse payload: %v", err)
	}
	return m
}

func claimInt(t *testing.T, claims map[string]any, name string) int64 {
	t.Helper()
	n, ok := claims[name].(json.Number)
	if !ok {
		t.Fatalf("claim %s is %T, want an integer", name, claims[name])
	}
	v, err := n.Int64()
	if err != nil {
		t.Fatalf("claim %s = %s is not an integer", name, n)
	}
	return v
}

func claimStrings(t *testing.T, claims map[string]any, name string) []string {
	t.Helper()
	arr, ok := claims[name].([]any)
	if !ok {
		t.Fatalf("claim %s is %T, want an array", name, claims[name])
	}
	out := make([]string, 0, len(arr))
	for _, v := range arr {
		s, ok := v.(string)
		if !ok {
			t.Fatalf("claim %s holds %T, want strings", name, v)
		}
		out = append(out, s)
	}
	return out
}

// assertD98Token is AD-G2 for one token: exactly the C7 claims, valid
// against the amended D98 v1 schema, exp - iat <= 240, exp not after the
// subject's exp, aud ingestion, a jti, actor_type user, and (AD-G1) no role
// but department-admin.
//
// Mutations this catches: IngestionTokenMaxTTL raised above 240 s; the
// subject-exp clamp removed from IngestionExpiry; any claim added to or
// dropped from the builder in service/ingestion_exchange.go; actor_type
// taken from anywhere but the constant; an approver name added to
// store.IssuableD98RoleNames.
func (e *d98Env) assertD98Token(claims map[string]any, subjectExp int64) {
	t := e.t
	t.Helper()
	got := make([]string, 0, len(claims))
	for k := range claims {
		got = append(got, k)
	}
	sort.Strings(got)
	want := append([]string(nil), d98C7Claims...)
	sort.Strings(want)
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("AD-G2: claim set = %v, want exactly %v", got, want)
	}
	if errs := e.schema.validate(claims); len(errs) > 0 {
		t.Errorf("AD-G2: token is not valid against claims.schema.json: %v", errs)
	}
	iat, exp := claimInt(t, claims, "iat"), claimInt(t, claims, "exp")
	if exp-iat > d98MaxTTL || exp <= iat {
		t.Errorf("AD-G2: exp - iat = %d s, want 1..%d", exp-iat, d98MaxTTL)
	}
	if exp > subjectExp {
		t.Errorf("AD-G2: exp %d is after the subject token's exp %d", exp, subjectExp)
	}
	switch aud := claims["aud"].(type) {
	case string:
		if aud != "ingestion" {
			t.Errorf("AD-G2: aud = %q, want ingestion", aud)
		}
	case []any:
		if len(aud) != 1 || aud[0] != "ingestion" {
			t.Errorf("AD-G2: aud = %v, want [ingestion]", aud)
		}
	default:
		t.Errorf("AD-G2: aud is %T, want ingestion", claims["aud"])
	}
	if jti, _ := claims["jti"].(string); jti == "" {
		t.Errorf("AD-G2: jti missing or empty")
	}
	if at := claims["actor_type"]; at != "user" {
		t.Errorf("AD-G2: actor_type = %v, want user", at)
	}
	for _, r := range claimStrings(t, claims, "roles") {
		if r != "department-admin" {
			t.Errorf("AD-G1: token carries role %q; only department-admin may be issued in this plan", r)
		}
	}
}

// --- fixtures (superuser) ---------------------------------------------------

func (e *d98Env) exec(sql string, args ...any) {
	e.t.Helper()
	if _, err := e.seed.Exec(context.Background(), sql, args...); err != nil {
		e.t.Fatalf("seed %q: %v", sql, err)
	}
}

func (e *d98Env) newTenant() uuid.UUID {
	e.t.Helper()
	id := uuid.New()
	e.exec(`INSERT INTO tenants (id, name, slug) VALUES ($1, $2, $3)`, id, "AUTH-D98 gate tenant", "d98-"+id.String())
	return id
}

func (e *d98Env) newUser(tenant uuid.UUID) uuid.UUID {
	e.t.Helper()
	id := uuid.New()
	hash, err := auth.HashPassword("OriginalPassw0rd!")
	if err != nil {
		e.t.Fatalf("hash: %v", err)
	}
	e.exec(`INSERT INTO users (id, tenant_id, email, password_hash, display_name, status) VALUES ($1, $2, $3, $4, 'AUTH-D98 gate user', 'active')`,
		id, tenant, "d98-"+id.String()+"@example.com", hash)
	if tenant == systemTenantID {
		e.t.Cleanup(func() { _, _ = e.seed.Exec(context.Background(), `DELETE FROM users WHERE id = $1`, id) })
	}
	return id
}

func (e *d98Env) systemRoleID(name string) uuid.UUID {
	e.t.Helper()
	var id uuid.UUID
	if err := e.seed.QueryRow(context.Background(),
		`SELECT id FROM roles WHERE tenant_id = $1 AND name = $2`, systemTenantID, name).Scan(&id); err != nil {
		e.t.Fatalf("system role %q: %v", name, err)
	}
	return id
}

// seedSystemRole makes a system-tenant role row with this exact name (or
// reuses one) and removes it when the test ends. It stands in for a role row
// that some path managed to create, so the grant and issuance paths can be
// tried against it.
func (e *d98Env) seedSystemRole(name string) uuid.UUID {
	e.t.Helper()
	var id uuid.UUID
	if err := e.seed.QueryRow(context.Background(),
		`INSERT INTO roles (tenant_id, name, description, is_system) VALUES ($1, $2, 'AUTH-D98 gate fixture', true)
		 ON CONFLICT (tenant_id, name) DO UPDATE SET description = roles.description RETURNING id`,
		systemTenantID, name).Scan(&id); err != nil {
		e.t.Fatalf("seed system role %q: %v", name, err)
	}
	if name != "department-admin" && name != "superadmin" && name != "tenant-admin" && name != "user" {
		e.t.Cleanup(func() { _, _ = e.seed.Exec(context.Background(), `DELETE FROM roles WHERE id = $1`, id) })
	}
	return id
}

func (e *d98Env) grantDirect(user, role uuid.UUID) {
	e.t.Helper()
	e.exec(`INSERT INTO user_roles (user_id, role_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, user, role)
}

func (e *d98Env) holds(user, role uuid.UUID) bool {
	e.t.Helper()
	var held bool
	if err := e.seed.QueryRow(context.Background(),
		`SELECT EXISTS (SELECT 1 FROM user_roles WHERE user_id = $1 AND role_id = $2)`, user, role).Scan(&held); err != nil {
		e.t.Fatalf("read user_roles: %v", err)
	}
	return held
}

// heldRoleNames lists every role name userID holds directly, whoever owns
// the role row.
func (e *d98Env) heldRoleNames(user uuid.UUID) []string {
	e.t.Helper()
	rows, err := e.seed.Query(context.Background(),
		`SELECT r.name FROM user_roles ur JOIN roles r ON r.id = ur.role_id WHERE ur.user_id = $1`, user)
	if err != nil {
		e.t.Fatalf("read held roles: %v", err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			e.t.Fatalf("scan: %v", err)
		}
		out = append(out, n)
	}
	return out
}

func (e *d98Env) tenantAdmin(tenant uuid.UUID) (uuid.UUID, string) {
	e.t.Helper()
	id := e.newUser(tenant)
	e.grantDirect(id, e.systemRoleID("tenant-admin"))
	return id, e.login(tenant, id).AccessToken
}

func (e *d98Env) superadmin() (uuid.UUID, string) {
	e.t.Helper()
	id := e.newUser(systemTenantID)
	e.grantDirect(id, e.systemRoleID("superadmin"))
	return id, e.login(systemTenantID, id).AccessToken
}

func (e *d98Env) newDepartment(tenant uuid.UUID) uuid.UUID {
	e.t.Helper()
	id := uuid.New()
	e.exec(`INSERT INTO departments (id, tenant_id, name) VALUES ($1, $2, $3)`, id, tenant, "d98-dept-"+id.String())
	return id
}

// setLevels writes a user's levels directly, as a fixture.
func (e *d98Env) setLevels(user uuid.UUID, clearance, maxAssignable string) {
	e.t.Helper()
	e.exec(`INSERT INTO user_clearances (user_id, tenant_id, clearance_level, max_assignable_level)
	        SELECT id, tenant_id, $2, $3 FROM users WHERE id = $1
	        ON CONFLICT (user_id) DO UPDATE SET clearance_level = EXCLUDED.clearance_level, max_assignable_level = EXCLUDED.max_assignable_level`,
		user, clearance, maxAssignable)
}

// levels reads a user's stored levels; no row reads as public / public.
func (e *d98Env) levels(user uuid.UUID) (string, string) {
	e.t.Helper()
	c, m := "public", "public"
	err := e.seed.QueryRow(context.Background(),
		`SELECT clearance_level, max_assignable_level FROM user_clearances WHERE user_id = $1`, user).Scan(&c, &m)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		e.t.Fatalf("read levels: %v", err)
	}
	return c, m
}

func (e *d98Env) epoch(user uuid.UUID) int64 {
	e.t.Helper()
	var ep int64
	err := e.seed.QueryRow(context.Background(),
		`SELECT revocation_epoch FROM user_clearances WHERE user_id = $1`, user).Scan(&ep)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		e.t.Fatalf("read epoch: %v", err)
	}
	return ep
}

func mustID(t *testing.T, rec *httptest.ResponseRecorder) uuid.UUID {
	t.Helper()
	var body struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode id from %s: %v", rec.Body.String(), err)
	}
	id, err := uuid.Parse(body.ID)
	if err != nil {
		t.Fatalf("response id %q: %v", body.ID, err)
	}
	return id
}

// --- D98 schema check -------------------------------------------------------
//
// The service has no JSON Schema library, and adding one is outside this
// gate's scope, so this is a small validator for exactly the draft 2020-12
// keywords claims.schema.json and its common.schema.json references use.
// It reads the schema files from the repository, so a change to the
// contract is picked up here, and TestAuthD98_ADG2_SchemaCheckRejectsMutations
// proves it rejects what the schema forbids. A keyword it does not know
// fails the check rather than being skipped.

type d98Schema struct {
	root, common map[string]any
}

func loadD98Schema(t *testing.T) *d98Schema {
	t.Helper()
	base := filepath.Join("..", "..", "..", "..", "schemas", "ingestion")
	read := func(rel string) map[string]any {
		raw, err := os.ReadFile(filepath.Join(base, rel))
		if err != nil {
			t.Fatalf("read schema %s: %v", rel, err)
		}
		var m map[string]any
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatalf("parse schema %s: %v", rel, err)
		}
		return m
	}
	return &d98Schema{
		root:   read(filepath.Join("auth-claims", "v1", "claims.schema.json")),
		common: read(filepath.Join("classification", "v1", "common.schema.json")),
	}
}

func (s *d98Schema) validate(inst any) []string { return s.check(s.root, inst, "$") }

var d98KnownKeywords = map[string]bool{
	"$schema": true, "$id": true, "title": true, "description": true, "$defs": true,
	"$ref": true, "type": true, "enum": true, "const": true, "minLength": true, "pattern": true,
	"minimum": true, "maxItems": true, "minItems": true, "uniqueItems": true, "items": true,
	"properties": true, "required": true, "additionalProperties": true, "oneOf": true,
	"allOf": true, "if": true, "then": true, "else": true, "not": true, "format": true,
}

func (s *d98Schema) resolve(ref string) (map[string]any, error) {
	parts := strings.SplitN(ref, "#", 2)
	doc := s.root
	if parts[0] != "" {
		if !strings.HasSuffix(parts[0], "classification/v1/common.schema.json") {
			return nil, fmt.Errorf("unknown $ref document %q", parts[0])
		}
		doc = s.common
	}
	var node any = doc
	if len(parts) == 2 && parts[1] != "" {
		for _, seg := range strings.Split(strings.TrimPrefix(parts[1], "/"), "/") {
			m, ok := node.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("bad $ref %q", ref)
			}
			node = m[seg]
		}
	}
	m, ok := node.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("unresolved $ref %q", ref)
	}
	return m, nil
}

func d98Canon(v any) string {
	if n, ok := v.(json.Number); ok {
		return n.String()
	}
	if f, ok := v.(float64); ok {
		return fmt.Sprintf("%v", f)
	}
	raw, _ := json.Marshal(v)
	return string(raw)
}

func d98IsInteger(v any) bool {
	switch n := v.(type) {
	case json.Number:
		_, err := n.Int64()
		return err == nil
	case float64:
		return n == float64(int64(n))
	}
	return false
}

func d98Number(v any) (float64, bool) {
	switch n := v.(type) {
	case json.Number:
		f, err := n.Float64()
		return f, err == nil
	case float64:
		return n, true
	}
	return 0, false
}

func d98TypeOK(v any, typ string) bool {
	switch typ {
	case "string":
		_, ok := v.(string)
		return ok
	case "integer":
		return d98IsInteger(v)
	case "number":
		_, ok := d98Number(v)
		return ok
	case "array":
		_, ok := v.([]any)
		return ok
	case "object":
		_, ok := v.(map[string]any)
		return ok
	case "boolean":
		_, ok := v.(bool)
		return ok
	}
	return false
}

func (s *d98Schema) check(node map[string]any, inst any, path string) []string {
	var errs []string
	fail := func(format string, a ...any) { errs = append(errs, path+": "+fmt.Sprintf(format, a...)) }
	for k := range node {
		if !d98KnownKeywords[k] {
			fail("schema keyword %q is not supported by this check", k)
		}
	}
	if ref, ok := node["$ref"].(string); ok {
		target, err := s.resolve(ref)
		if err != nil {
			fail("%v", err)
		} else {
			errs = append(errs, s.check(target, inst, path)...)
		}
	}
	if typ, ok := node["type"].(string); ok && !d98TypeOK(inst, typ) {
		fail("is %T, want %s", inst, typ)
		return errs
	}
	if en, ok := node["enum"].([]any); ok {
		found := false
		for _, v := range en {
			if d98Canon(v) == d98Canon(inst) {
				found = true
			}
		}
		if !found {
			fail("%s is not one of %v", d98Canon(inst), en)
		}
	}
	if c, ok := node["const"]; ok && d98Canon(c) != d98Canon(inst) {
		fail("%s is not %s", d98Canon(inst), d98Canon(c))
	}
	if str, ok := inst.(string); ok {
		if v, ok := d98Number(node["minLength"]); ok && float64(len([]rune(str))) < v {
			fail("shorter than %v", v)
		}
		if p, ok := node["pattern"].(string); ok && !regexp.MustCompile(p).MatchString(str) {
			fail("%q does not match %s", str, p)
		}
	}
	if n, ok := d98Number(inst); ok {
		if v, ok := d98Number(node["minimum"]); ok && n < v {
			fail("%v is below %v", n, v)
		}
	}
	if arr, ok := inst.([]any); ok {
		if v, ok := d98Number(node["maxItems"]); ok && float64(len(arr)) > v {
			fail("more than %v items", v)
		}
		if v, ok := d98Number(node["minItems"]); ok && float64(len(arr)) < v {
			fail("fewer than %v items", v)
		}
		if u, _ := node["uniqueItems"].(bool); u {
			seen := map[string]bool{}
			for _, it := range arr {
				if seen[d98Canon(it)] {
					fail("duplicate item %s", d98Canon(it))
				}
				seen[d98Canon(it)] = true
			}
		}
		if items, ok := node["items"].(map[string]any); ok {
			for i, it := range arr {
				errs = append(errs, s.check(items, it, fmt.Sprintf("%s[%d]", path, i))...)
			}
		}
	}
	if obj, ok := inst.(map[string]any); ok {
		props, _ := node["properties"].(map[string]any)
		if req, ok := node["required"].([]any); ok {
			for _, r := range req {
				if _, ok := obj[r.(string)]; !ok {
					fail("required property %q missing", r)
				}
			}
		}
		for k, v := range obj {
			if ps, ok := props[k].(map[string]any); ok {
				errs = append(errs, s.check(ps, v, path+"."+k)...)
			} else if ap, ok := node["additionalProperties"].(bool); ok && !ap {
				fail("property %q is not allowed", k)
			}
		}
	}
	if one, ok := node["oneOf"].([]any); ok {
		passed := 0
		for _, sub := range one {
			if len(s.check(sub.(map[string]any), inst, path)) == 0 {
				passed++
			}
		}
		if passed != 1 {
			fail("matches %d of oneOf, want exactly 1", passed)
		}
	}
	if all, ok := node["allOf"].([]any); ok {
		for _, sub := range all {
			errs = append(errs, s.check(sub.(map[string]any), inst, path)...)
		}
	}
	if ifn, ok := node["if"].(map[string]any); ok {
		if len(s.check(ifn, inst, path)) == 0 {
			if then, ok := node["then"].(map[string]any); ok {
				errs = append(errs, s.check(then, inst, path)...)
			}
		} else if els, ok := node["else"].(map[string]any); ok {
			errs = append(errs, s.check(els, inst, path)...)
		}
	}
	if not, ok := node["not"].(map[string]any); ok && len(s.check(not, inst, path)) == 0 {
		fail("matches a schema it must not match")
	}
	return errs
}
