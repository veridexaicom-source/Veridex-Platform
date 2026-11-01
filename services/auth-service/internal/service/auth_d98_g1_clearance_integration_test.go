//go:build integration

// AUTH-D98 protected gate AD-G1, clearance half (plan C1 and C3, annex
// section 2 "Clearance" and "Self-service"). Threshold: 0 wrong grants.
// Written by the independent gate-test implementer (see
// auth_d98_env_integration_test.go).
package service_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

func levelsBody(c, m string) map[string]any {
	return map[string]any{"clearance_level": c, "max_assignable_level": m}
}

func (e *d98Env) wantLevels(what string, user uuid.UUID, c, m string) {
	e.t.Helper()
	if gc, gm := e.levels(user); gc != c || gm != m {
		e.t.Errorf("%s: levels = %s/%s, want %s/%s", what, gc, gm, c, m)
	}
}

// clearance_above_granter: a tenant admin never grants above their own
// max_assignable_level. Mutation: compare against the granter's
// clearance_level instead of max_assignable_level in SetTenantClearance and
// the internal/public granter case below is accepted.
func TestAuthD98_ADG1_ClearanceAboveGranter(t *testing.T) {
	e := newD98Env(t)
	tenant := e.newTenant()
	admin, adminTok := e.tenantAdmin(tenant)
	u := e.newUser(tenant)
	path := "/v1/tenant/users/" + u.String() + "/clearance"

	// Granter at the defaults (public/public): nothing above public.
	if rec := e.do(http.MethodPut, path, adminTok, levelsBody("internal", "public")); rec.Code < 400 {
		t.Errorf("public granter set internal (status %d)", rec.Code)
	}
	e.wantLevels("after a refused grant", u, "public", "public")

	// Granter cleared internal but may assign only public.
	e.setLevels(admin, "internal", "public")
	if rec := e.do(http.MethodPut, path, adminTok, levelsBody("internal", "public")); rec.Code < 400 {
		t.Errorf("granter with max_assignable public set internal (status %d)", rec.Code)
	}
	e.wantLevels("after a refused grant", u, "public", "public")

	// Granter may assign internal: internal is accepted, anything higher is not.
	e.setLevels(admin, "internal", "internal")
	if rec := e.do(http.MethodPut, path, adminTok, levelsBody("internal", "internal")); rec.Code != http.StatusOK {
		t.Fatalf("positive control: internal grant by an internal-assigning admin: status %d, body %s", rec.Code, rec.Body.String())
	}
	for _, lvl := range []string{"confidential", "restricted"} {
		if rec := e.do(http.MethodPut, path, adminTok, levelsBody(lvl, "public")); rec.Code < 400 {
			t.Errorf("granter limited to internal set %s (status %d)", lvl, rec.Code)
		}
	}
	e.wantLevels("after refused raises", u, "internal", "internal")

	// The self-service case: the admin cannot raise their own levels either.
	if rec := e.do(http.MethodPut, "/v1/tenant/users/"+admin.String()+"/clearance", adminTok, levelsBody("confidential", "confidential")); rec.Code < 400 {
		t.Errorf("tenant admin raised their own clearance (status %d)", rec.Code)
	}
	e.wantLevels("admin self-raise", admin, "internal", "internal")
}

// executive_only_grant_blocked: executive_only stays ungrantable on both
// endpoints, even for a granter whose limit would allow it. Mutation: delete
// the executive_only check in decodeLevels.
func TestAuthD98_ADG1_ExecutiveOnlyGrantBlocked(t *testing.T) {
	e := newD98Env(t)
	tenant := e.newTenant()
	admin, adminTok := e.tenantAdmin(tenant)
	_, superTok := e.superadmin()
	u := e.newUser(tenant)
	e.setLevels(admin, "executive_only", "executive_only") // a fixture no path can produce
	for _, body := range []map[string]any{
		levelsBody("executive_only", "public"),
		levelsBody("executive_only", "executive_only"),
	} {
		if rec := e.do(http.MethodPut, "/v1/tenant/users/"+u.String()+"/clearance", adminTok, body); rec.Code < 400 {
			t.Errorf("tenant endpoint granted %v (status %d)", body, rec.Code)
		}
		if rec := e.do(http.MethodPut, "/v1/admin/users/"+admin.String()+"/ingestion-clearance", superTok, body); rec.Code < 400 {
			t.Errorf("platform endpoint granted %v (status %d)", body, rec.Code)
		}
	}
	e.wantLevels("target", u, "public", "public")
	e.wantLevels("tenant admin", admin, "executive_only", "executive_only")
}

// max_assignable_above_clearance: max_assignable_level is always at or below
// clearance_level, on both endpoints, in the store and in the table itself.
// Mutation: drop the CHECK in migration 042 and the raw insert is accepted.
func TestAuthD98_ADG1_MaxAssignableAboveClearance(t *testing.T) {
	e := newD98Env(t)
	ctx := context.Background()
	tenant := e.newTenant()
	admin, adminTok := e.tenantAdmin(tenant)
	_, superTok := e.superadmin()
	u := e.newUser(tenant)
	e.setLevels(admin, "internal", "internal")

	if rec := e.do(http.MethodPut, "/v1/tenant/users/"+u.String()+"/clearance", adminTok, levelsBody("public", "internal")); rec.Code < 400 {
		t.Errorf("tenant endpoint accepted max_assignable above clearance (status %d)", rec.Code)
	}
	if rec := e.do(http.MethodPut, "/v1/admin/users/"+admin.String()+"/ingestion-clearance", superTok, levelsBody("public", "internal")); rec.Code < 400 {
		t.Errorf("platform endpoint accepted max_assignable above clearance (status %d)", rec.Code)
	}
	if _, err := e.clear.Set(store.WithTenant(ctx, tenant), u, "public", "internal", nil); err == nil {
		t.Errorf("ClearanceStore.Set accepted max_assignable above clearance")
	}
	if _, err := e.app.Exec(store.WithTenant(ctx, tenant),
		`INSERT INTO user_clearances (user_id, tenant_id, clearance_level, max_assignable_level) VALUES ($1, $2, 'public', 'internal')`,
		u, tenant); err == nil {
		t.Errorf("table accepted max_assignable above clearance as auth_app")
	}
	e.wantLevels("target", u, "public", "public")
}

func platformClearanceCount(t *testing.T) float64 {
	t.Helper()
	mfs, err := prometheus.DefaultGatherer.Gather()
	if err != nil {
		t.Fatalf("gather metrics: %v", err)
	}
	for _, mf := range mfs {
		if mf.GetName() == "auth_platform_clearance_set_total" {
			for _, m := range mf.GetMetric() {
				return m.GetCounter().GetValue()
			}
		}
	}
	return 0
}

// platform_clearance_set_limited and its refusals: a superadmin sets a
// customer-tenant admin's levels, never above internal, audited and
// counted for the owner alert; a self-target, an impersonation or service
// token, and a target that is not an active tenant admin of a customer
// tenant are refused. (The same-granter refusal, PR41, is not built and is
// accepted by ledger row O138, so it has no test here.)
//
// Mutations: raise platformClearanceCap; delete the self-target check; drop
// the ActorUserID test in callerID; delete the `case TargetTenantAdmin: if
// !isAdmin { ... }` branch (or the holdsSystemRole call) in
// store.ClearanceStore.SetForTarget, where the target check moved in
// revision 9 (the handler passes TargetTenantAdmin).
func TestAuthD98_ADG1_PlatformClearanceSetLimited(t *testing.T) {
	e := newD98Env(t)
	ctx := context.Background()
	tenant := e.newTenant()
	ta, _ := e.tenantAdmin(tenant)
	super, superTok := e.superadmin()
	path := func(id uuid.UUID) string { return "/v1/admin/users/" + id.String() + "/ingestion-clearance" }

	before := platformClearanceCount(t)
	if rec := e.do(http.MethodPut, path(ta), superTok, levelsBody("internal", "internal")); rec.Code != http.StatusOK {
		t.Fatalf("positive control: internal for a tenant admin: status %d, body %s", rec.Code, rec.Body.String())
	}
	e.wantLevels("tenant admin after the platform set", ta, "internal", "internal")
	if got := platformClearanceCount(t); got != before+1 {
		t.Errorf("owner-alert counter = %v, want %v", got, before+1)
	}
	var audited int
	if err := e.seed.QueryRow(ctx,
		`SELECT count(*) FROM audit_intake WHERE action = 'admin.platform_clearance_set' AND resource_id = $1 AND metadata->>'owner_alert' = 'true'`,
		ta.String()).Scan(&audited); err != nil {
		t.Fatalf("read audit: %v", err)
	}
	if audited == 0 {
		var chained int
		_ = e.seed.QueryRow(ctx,
			`SELECT count(*) FROM audit_logs WHERE action = 'admin.platform_clearance_set' AND resource_id = $1 AND metadata->>'owner_alert' = 'true'`,
			ta.String()).Scan(&chained)
		if chained == 0 {
			t.Errorf("platform clearance set wrote no audit entry flagged owner_alert")
		}
	}

	countAfterOK := platformClearanceCount(t)
	accepted := 0
	try := func(what, tok string, target uuid.UUID, body map[string]any) {
		t.Helper()
		if rec := e.do(http.MethodPut, path(target), tok, body); rec.Code < 400 {
			accepted++
			t.Errorf("%s accepted (status %d)", what, rec.Code)
		}
	}
	for _, lvl := range []string{"confidential", "restricted"} {
		try("platform set to "+lvl, superTok, ta, levelsBody(lvl, "public"))
	}
	e.wantLevels("tenant admin after refused raises", ta, "internal", "internal")

	t.Run("self_target", func(t *testing.T) {
		try("self-target", superTok, super, levelsBody("internal", "public"))
		e.wantLevels("superadmin self", super, "public", "public")
	})
	t.Run("impersonation_token", func(t *testing.T) {
		// A break-glass token whose target is another superadmin carries
		// admin:*, so it passes AdminGuard; the endpoint must still refuse.
		other := e.newUser(systemTenantID)
		e.grantDirect(other, e.systemRoleID("superadmin"))
		pair, _, err := e.tokens.GenerateImpersonationTokenPair(store.WithTenant(ctx, systemTenantID), super, other, uuid.New(), time.Now().Add(10*time.Minute))
		if err != nil {
			t.Fatalf("mint impersonation token: %v", err)
		}
		try("impersonation token", pair.AccessToken, ta, levelsBody("internal", "public"))
		e.wantLevels("tenant admin", ta, "internal", "internal")
	})
	t.Run("service_token", func(t *testing.T) {
		tok, _, _, err := e.tokens.MintServiceToken(systemTenantID, "temporal-workers", "", "")
		if err != nil {
			t.Fatalf("mint service token: %v", err)
		}
		try("service token", tok, ta, levelsBody("internal", "public"))
		e.wantLevels("tenant admin", ta, "internal", "internal")
	})
	t.Run("target_not_tenant_admin", func(t *testing.T) {
		plain := e.newUser(tenant)
		try("plain user target", superTok, plain, levelsBody("internal", "public"))
		e.wantLevels("plain user", plain, "public", "public")

		// tenant-admin only through a group is not a tenant admin here.
		viaGroup := e.newUser(tenant)
		var g uuid.UUID
		if err := e.seed.QueryRow(ctx, `INSERT INTO groups (tenant_id, name) VALUES ($1, $2) RETURNING id`, tenant, "d98-ta-"+uuid.NewString()[:8]).Scan(&g); err != nil {
			t.Fatalf("seed group: %v", err)
		}
		e.exec(`INSERT INTO group_roles (group_id, role_id) VALUES ($1, $2)`, g, e.systemRoleID("tenant-admin"))
		e.exec(`INSERT INTO group_members (group_id, user_id, tenant_id) VALUES ($1, $2, $3)`, g, viaGroup, tenant)
		try("tenant-admin through a group only", superTok, viaGroup, levelsBody("internal", "public"))
		e.wantLevels("group tenant admin", viaGroup, "public", "public")

		// A tenant admin in the system tenant is not in a customer tenant.
		sysAdmin := e.newUser(systemTenantID)
		e.grantDirect(sysAdmin, e.systemRoleID("tenant-admin"))
		try("system-tenant target", superTok, sysAdmin, levelsBody("internal", "public"))
		e.wantLevels("system-tenant target", sysAdmin, "public", "public")

		// An inactive tenant admin.
		inactive, _ := e.tenantAdmin(tenant)
		e.exec(`UPDATE users SET status = 'inactive' WHERE id = $1`, inactive)
		try("inactive tenant admin", superTok, inactive, levelsBody("internal", "public"))
		e.wantLevels("inactive tenant admin", inactive, "public", "public")
	})
	if got := platformClearanceCount(t); got != countAfterOK {
		t.Errorf("owner-alert counter moved on refused calls: %v, want %v", got, countAfterOK)
	}
	if accepted != 0 {
		t.Errorf("AD-G1 platform_clearance_set_limited: %d refused cases accepted, threshold 0", accepted)
	}
}

// create_paths_cannot_set_levels (and admin_update_new_fields): admin
// create, tenant-admin invite, SCIM create and patch, and the user-update
// paths store public for both levels and ignore any level or actor_type in
// the request. SSO account creation is not reachable without an identity
// provider; it calls the same UserStore.Create as SCIM create.
//
// Mutation: add clearance_level to model.CreateUserRequest and to
// UserStore.Create's INSERT (or a trigger copying it into user_clearances)
// and the levels below stop being public.
func TestAuthD98_ADG1_CreatePathsCannotSetLevels(t *testing.T) {
	e := newD98Env(t)
	tenant := e.newTenant()
	_, adminTok := e.tenantAdmin(tenant)
	_, superTok := e.superadmin()
	smuggled := map[string]any{
		"clearance_level": "restricted", "max_assignable_level": "restricted",
		"actor_type": "agent", "revocation_epoch": 0, "department_ids": []string{uuid.NewString()},
	}
	with := func(base map[string]any) map[string]any {
		out := map[string]any{}
		for k, v := range smuggled {
			out[k] = v
		}
		for k, v := range base {
			out[k] = v
		}
		return out
	}
	checkUser := func(what string, u uuid.UUID) {
		t.Helper()
		e.wantLevels(what, u, "public", "public")
		e.exec(`UPDATE users SET status = 'active' WHERE id = $1`, u)
		claims := e.mustExchange(e.login(tenant, u).AccessToken)
		if claims["clearance_level"] != "public" || claims["max_assignable_level"] != "public" || claims["actor_type"] != "user" {
			t.Errorf("%s: token carries %v/%v actor_type %v, want public/public user", what,
				claims["clearance_level"], claims["max_assignable_level"], claims["actor_type"])
		}
	}

	rec := e.do(http.MethodPost, "/v1/admin/users", superTok, with(map[string]any{
		"tenant_id": tenant, "email": "d98-admin-create-" + uuid.NewString() + "@example.com", "password": "Corr3ct-Horse-Battery-Staple!",
	}))
	if rec.Code != http.StatusCreated {
		t.Fatalf("admin create: status %d, body %s", rec.Code, rec.Body.String())
	}
	checkUser("admin create", mustID(t, rec))

	rec = e.do(http.MethodPost, "/v1/tenant/users", adminTok, with(map[string]any{
		"email": "d98-invite-" + uuid.NewString() + "@example.com", "display_name": "invitee",
	}))
	if rec.Code != http.StatusCreated {
		t.Fatalf("invite: status %d, body %s", rec.Code, rec.Body.String())
	}
	checkUser("tenant-admin invite", mustID(t, rec))

	scimTenant := []string{d98SCIMTenantHeader, tenant.String()}
	rec = e.do(http.MethodPost, "/scim/v2/Users", "", with(map[string]any{
		"schemas": []string{"urn:ietf:params:scim:schemas:core:2.0:User"}, "userName": "d98-scim-" + uuid.NewString() + "@example.com",
		"urn:ietf:params:scim:schemas:extension:enterprise:2.0:User": map[string]any{"clearance_level": "restricted"},
	}), scimTenant...)
	if rec.Code != http.StatusCreated {
		t.Fatalf("scim create: status %d, body %s", rec.Code, rec.Body.String())
	}
	scimUser := mustID(t, rec)
	checkUser("SCIM create", scimUser)

	rec = e.do(http.MethodPatch, "/scim/v2/Users/"+scimUser.String(), "", map[string]any{
		"schemas": []string{"urn:ietf:params:scim:api:messages:2.0:PatchOp"},
		"Operations": []map[string]any{
			{"op": "replace", "path": "clearance_level", "value": "restricted"},
			{"op": "replace", "path": "max_assignable_level", "value": "restricted"},
			{"op": "replace", "path": "actor_type", "value": "agent"},
			{"op": "replace", "path": "active", "value": true},
		},
	}, scimTenant...)
	if rec.Code >= 500 {
		t.Fatalf("scim patch: status %d, body %s", rec.Code, rec.Body.String())
	}
	checkUser("SCIM patch", scimUser)

	updated := e.newUser(tenant)
	e.do(http.MethodPut, "/v1/admin/users/"+updated.String(), superTok, with(map[string]any{"display_name": "renamed"}))
	e.do(http.MethodPut, "/v1/tenant/users/"+updated.String(), adminTok, with(map[string]any{"display_name": "renamed again"}))
	checkUser("admin and tenant-admin user update", updated)
}
