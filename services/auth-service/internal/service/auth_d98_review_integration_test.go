//go:build integration

// AUTH-D98 protected gates AD-G1 and AD-G3: cases added after the first
// build review (docs/evidence/auth-d98-claims/build-review-reviewer-pass1-
// 2026-10-26.md R1 and R5, build-review-security-pass1-2026-10-26.md S1 and
// S4). Each case would fail if its fix in commit 1dbd78fe were reverted; the
// comment on each test names that mutation. Written by the independent
// gate-test implementer (see auth_d98_env_integration_test.go), not by the
// builder.
package service_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/service"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

// problemTitle returns the RFC 7807 title of an error response.
func problemTitle(rec *httptest.ResponseRecorder) string {
	var p struct {
		Title string `json:"title"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &p)
	return p.Title
}

// clearanceAuditRows counts tenant clearance-set audit entries for target,
// in the intake and in the chained log.
func (e *d98Env) clearanceAuditRows(target uuid.UUID) int {
	e.t.Helper()
	var intake, chained int
	ctx := context.Background()
	if err := e.seed.QueryRow(ctx,
		`SELECT count(*) FROM audit_intake WHERE action = 'tenant_admin.clearance_set' AND resource_id = $1`,
		target.String()).Scan(&intake); err != nil {
		e.t.Fatalf("read audit_intake: %v", err)
	}
	if err := e.seed.QueryRow(ctx,
		`SELECT count(*) FROM audit_logs WHERE action = 'tenant_admin.clearance_set' AND resource_id = $1`,
		target.String()).Scan(&chained); err != nil {
		e.t.Fatalf("read audit_logs: %v", err)
	}
	return intake + chained
}

// R1 (AD-G1, C1): one tenant admin never sets another tenant admin's
// levels, nor their own; a tenant admin's levels are set only on the
// platform path, which alerts the owner. The refusal is 403
// target-is-tenant-admin, the target's levels and epoch do not move, and no
// clearance-set audit entry is written. A plain user target still works.
//
// Mutation: delete the `case TargetNotTenantAdmin: if isAdmin { ... }`
// branch (or the holdsSystemRole call) in store.ClearanceStore.SetForTarget,
// where the check moved in revision 9 (the handler passes
// TargetNotTenantAdmin). A, whose own limit is internal, then sets B to
// internal/internal and lowers themselves to internal/public, both 200.
func TestAuthD98_ADG1_TenantAdminTargetRefused(t *testing.T) {
	e := newD98Env(t)
	tenant := e.newTenant()
	adminA, tokA := e.tenantAdmin(tenant)
	adminB, _ := e.tenantAdmin(tenant)
	plain := e.newUser(tenant)
	e.setLevels(adminA, "internal", "internal") // A may assign internal
	path := func(id uuid.UUID) string { return "/v1/tenant/users/" + id.String() + "/clearance" }

	cases := []struct {
		what   string
		target uuid.UUID
		body   map[string]any
		wantC  string
		wantM  string
	}{
		// Within A's own limit, so only the target check can refuse it.
		{"second tenant admin of the same tenant", adminB, levelsBody("internal", "internal"), "public", "public"},
		// A lowering of A's own max_assignable_level, also within the limit.
		{"the tenant admin themselves", adminA, levelsBody("internal", "public"), "internal", "internal"},
	}
	accepted := 0
	for _, c := range cases {
		epochBefore := e.epoch(c.target)
		auditBefore := e.clearanceAuditRows(c.target)
		rec := e.do(http.MethodPut, path(c.target), tokA, c.body)
		if rec.Code != http.StatusForbidden || problemTitle(rec) != "target-is-tenant-admin" {
			accepted++
			t.Errorf("%s: status %d title %q, want 403 target-is-tenant-admin; body %s", c.what, rec.Code, problemTitle(rec), rec.Body.String())
		}
		e.wantLevels(c.what, c.target, c.wantC, c.wantM)
		if got := e.epoch(c.target); got != epochBefore {
			t.Errorf("%s: revocation_epoch moved %d -> %d on a refused set", c.what, epochBefore, got)
		}
		if got := e.clearanceAuditRows(c.target); got != auditBefore {
			t.Errorf("%s: %d clearance-set audit entries written for a refused set", c.what, got-auditBefore)
		}
	}

	// Positive control: a plain user of the same tenant, same body.
	rec := e.do(http.MethodPut, path(plain), tokA, levelsBody("internal", "internal"))
	if rec.Code != http.StatusOK {
		t.Fatalf("positive control: plain user target: status %d, body %s", rec.Code, rec.Body.String())
	}
	e.wantLevels("plain user", plain, "internal", "internal")
	if e.clearanceAuditRows(plain) == 0 {
		t.Errorf("positive control: no clearance-set audit entry for the plain user, so the audit check above proves nothing")
	}
	if accepted != 0 {
		t.Errorf("AD-G1 tenant_admin_target_refused: %d sets on a tenant admin accepted, threshold 0", accepted)
	}
}

// S1 (AD-G1, C6): a tenant-owned role row carrying a reserved name (as a
// rename before the fix could leave it) grants nothing. Its holder's login
// and impersonation tokens carry neither the name nor admin:*, and
// TenantAdminGuard and AdminGuard refuse the holder. A user holding the
// system tenant-admin row still gets it, and a superadmin still gets
// admin:*.
//
// Mutation: delete the `if !store.IssuableInToken(r) { continue }` lines in
// TokenService.GenerateTokenPair (the login case then carries superadmin,
// tenant-admin and admin:*, and both guards admit the holder); the same
// lines in GenerateImpersonationTokenPair (the impersonation case fails); or
// make store.IssuableInToken return true.
func TestAuthD98_ADG1_TenantRowReservedNameNotIssued(t *testing.T) {
	e := newD98Env(t)
	ctx := context.Background()
	tenant := e.newTenant()
	holder := e.newUser(tenant)
	for _, name := range []string{"superadmin", "tenant-admin"} {
		var id uuid.UUID
		if err := e.seed.QueryRow(ctx,
			`INSERT INTO roles (tenant_id, name, description) VALUES ($1, $2, 'renamed before the fix') RETURNING id`,
			tenant, name).Scan(&id); err != nil {
			t.Fatalf("seed tenant-owned %q row: %v", name, err)
		}
		e.grantDirect(holder, id)
	}
	plain := e.newUser(tenant)

	checkToken := func(what, tok string) {
		t.Helper()
		claims, err := e.jwtSvc.ValidateToken(ctx, tok)
		if err != nil {
			t.Fatalf("%s: validate: %v", what, err)
		}
		for _, r := range claims.Roles {
			if r == "superadmin" || r == "tenant-admin" {
				t.Errorf("%s: token carries role %q from a tenant-owned row", what, r)
			}
		}
		for _, s := range claims.Scopes {
			if s == "admin:*" {
				t.Errorf("%s: token carries admin:* from a tenant-owned superadmin row", what)
			}
		}
	}

	holderTok := e.login(tenant, holder).AccessToken
	checkToken("login token", holderTok)
	if rec := e.do(http.MethodPut, "/v1/tenant/users/"+plain.String()+"/clearance", holderTok, levelsBody("public", "public")); rec.Code != http.StatusForbidden || problemTitle(rec) != "tenant-admin-required" {
		t.Errorf("TenantAdminGuard: status %d title %q, want 403 tenant-admin-required", rec.Code, problemTitle(rec))
	}
	if rec := e.do(http.MethodPost, "/v1/admin/roles", holderTok, map[string]any{"name": "d98-s1-" + uuid.NewString()[:8]}); rec.Code < 400 {
		t.Errorf("AdminGuard admitted the holder of a tenant-owned superadmin row (status %d)", rec.Code)
		if rec.Code == http.StatusCreated {
			id := mustID(t, rec)
			t.Cleanup(func() { _, _ = e.seed.Exec(context.Background(), `DELETE FROM roles WHERE id = $1`, id) })
		}
	}

	pair, _, err := e.tokens.GenerateImpersonationTokenPair(store.WithTenant(ctx, tenant), uuid.New(), holder, uuid.New(), time.Now().Add(10*time.Minute))
	if err != nil {
		t.Fatalf("mint impersonation token: %v", err)
	}
	checkToken("impersonation token", pair.AccessToken)

	// Positive controls: the system rows still count.
	_, adminTok := e.tenantAdmin(tenant)
	ac, err := e.jwtSvc.ValidateToken(ctx, adminTok)
	if err != nil {
		t.Fatalf("validate tenant-admin token: %v", err)
	}
	found := false
	for _, r := range ac.Roles {
		found = found || r == "tenant-admin"
	}
	if !found {
		t.Errorf("positive control: holder of the system tenant-admin row has roles %v, want tenant-admin", ac.Roles)
	}
	if rec := e.do(http.MethodPut, "/v1/tenant/users/"+plain.String()+"/clearance", adminTok, levelsBody("public", "public")); rec.Code != http.StatusOK {
		t.Errorf("positive control: system tenant-admin refused by the tenant route: status %d, body %s", rec.Code, rec.Body.String())
	}
	_, superTok := e.superadmin()
	sc, err := e.jwtSvc.ValidateToken(ctx, superTok)
	if err != nil {
		t.Fatalf("validate superadmin token: %v", err)
	}
	hasAdmin := false
	for _, s := range sc.Scopes {
		hasAdmin = hasAdmin || s == "admin:*"
	}
	if !hasAdmin {
		t.Errorf("positive control: system superadmin has scopes %v, want admin:*", sc.Scopes)
	}
}

// S4 (AD-G3, C5): a system-tenant subject is never exchanged; the system
// tenant holds platform operators, not tenant content. Both a plain active
// system-tenant user and a superadmin are refused, and no token is issued.
//
// Mutation: delete the `if tenantID == uuid.Nil { ... }` block in
// IngestionExchangeService.Exchange; both subjects then get an ingestion
// token whose tenant_id is the nil UUID.
func TestAuthD98_ADG3_SystemTenantSubjectRefused(t *testing.T) {
	e := newD98Env(t)
	ctx := context.Background()
	plain := e.newUser(systemTenantID)
	_, superTok := e.superadmin()

	// Positive control, so the refusals are not an environment failure.
	tenant := e.newTenant()
	e.mustExchange(e.login(tenant, e.newUser(tenant)).AccessToken)

	issued := 0
	for what, tok := range map[string]string{
		"plain system-tenant user": e.login(systemTenantID, plain).AccessToken,
		"superadmin":               superTok,
	} {
		res := e.exchange(tok)
		if res.code == http.StatusOK || res.token != "" {
			issued++
		}
		refused(t, what, res)
		if res.code >= 500 {
			t.Errorf("%s: status %d, want a 4xx refusal, not a failure", what, res.code)
		}
		sub, err := e.jwtSvc.ValidateToken(ctx, tok)
		if err != nil {
			t.Fatalf("%s: validate: %v", what, err)
		}
		if got, err := e.exchangeService(e.tokStore).Exchange(store.WithTenant(ctx, systemTenantID), sub); err == nil || got != nil {
			issued++
			t.Errorf("%s: Exchange in the system tenant's scope issued a token", what)
		}
	}
	if issued != 0 {
		t.Errorf("AD-G3 system_tenant_subject: %d tokens issued, threshold 0", issued)
	}
}

// R5 and S2/R6 (AD-G1, C6): the reserved-name block itself fails closed.
// The subject is found, active and not cut off, so Exchange reaches
// ReservedNameRoleCount; a tenant-owned row whose name is reserved only
// after Go normalization (a trailing tab, which SQL btrim does not trim; a
// mixed-case name with a trailing space) blocks the tenant with
// ErrExchangeTenantBlocked, which the handler answers 403. A clean tenant is
// not blocked.
//
// Mutations: restore the SQL `lower(btrim(name)) = ANY(...)` comparison in
// ClearanceStore.ReservedNameRoleCount (the tab case is then issued a
// token); delete the `if blocked > 0` check in Exchange (both cases issued);
// treat a count error as 0 (not distinguishable here: a dead clearance pool
// also fails the later Get).
func TestAuthD98_ADG1_ReservedNameBlockReached(t *testing.T) {
	e := newD98Env(t)
	ctx := context.Background()

	for _, name := range []string{"department-admin\t", "Classification-Approver "} {
		t.Run(name, func(t *testing.T) {
			tenant := e.newTenant()
			u := e.newUser(tenant)
			e.exec(`INSERT INTO roles (tenant_id, name, description) VALUES ($1, $2, 'pre-deploy row')`, tenant, name)
			tok := e.login(tenant, u).AccessToken

			res := e.exchange(tok)
			refused(t, "tenant with a tenant-owned "+name+" row", res)
			if res.code != http.StatusForbidden {
				t.Errorf("status %d, want 403 (tenant blocked); body %s", res.code, res.body)
			}

			sub, err := e.jwtSvc.ValidateToken(ctx, tok)
			if err != nil {
				t.Fatalf("validate: %v", err)
			}
			got, err := e.exchangeService(e.tokStore).Exchange(store.WithTenant(ctx, tenant), sub)
			if !errors.Is(err, service.ErrExchangeTenantBlocked) || got != nil {
				t.Errorf("Exchange: err = %v, want ErrExchangeTenantBlocked (the count must be reached and count the row)", err)
			}
			if n, err := e.clear.ReservedNameRoleCount(store.WithTenant(ctx, tenant), tenant); err != nil || n != 1 {
				t.Errorf("ReservedNameRoleCount = %d, %v; want 1", n, err)
			}
		})
	}

	// Positive control: a tenant whose only extra row is not reserved.
	clean := e.newTenant()
	e.exec(`INSERT INTO roles (tenant_id, name, description) VALUES ($1, 'department-admins-legacy', 'not reserved')`, clean)
	e.mustExchange(e.login(clean, e.newUser(clean)).AccessToken)
}
