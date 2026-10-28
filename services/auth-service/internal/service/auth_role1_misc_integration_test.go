//go:build integration

// AUTH-ROLE-1 gate cases outside the three gate tables' main cases, all
// part of the protected gates' scope (plan revision 3 abuse list and the
// confirm review's carried items):
//
//   - set_for_target_unknown_rule_refused (R6, T9-1)
//   - T9-3: ClearanceStore.Set keeps its strict default
//   - assign_role_unknown_user_404 (R9, F9-3)
//   - assign_role_unknown_role_or_group_404 (R9; build review B2-R3)
//   - AR-C7: the shared normalization widens AUTH-D98's ingestion block
//
// Written by the independent gate-test implementer (see
// auth_role1_env_integration_test.go).
package service_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/service"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

// set_for_target_unknown_rule_refused (R6). SetForTarget with a rule value
// that is neither TargetNotTenantAdmin nor TargetTenantAdmin is refused, on
// a plain user and on a tenant admin, and writes nothing. Positive
// controls: each known rule still writes for its own kind of target.
//
// Mutation: remove the `default:` branch in SetForTarget's rule switch (the
// unknown rules write the levels).
func TestAuthRole1_SetForTargetUnknownRuleRefused(t *testing.T) {
	a := newAREnv(t)
	ctx := context.Background()
	tenant := a.newTenant()
	plain := a.newUser(tenant)
	ta, _ := a.tenantAdmin(tenant)
	inTenant, platform := store.WithTenant(ctx, tenant), store.WithPlatformScope(ctx)
	accepted := 0
	for _, rule := range []store.TargetRule{2, 3, -1, 99} {
		for _, target := range []struct {
			name string
			id   uuid.UUID
			ctx  context.Context
		}{{"plain", plain, inTenant}, {"tenant_admin", ta, platform}} {
			c0, m0 := a.levels(target.id)
			ep := a.epoch(target.id)
			if _, err := a.clear.SetForTarget(target.ctx, target.id, "internal", "public", nil, rule); err == nil {
				accepted++
				t.Errorf("AR-G1/R6 set_for_target_unknown_rule_refused: rule %d on %s was accepted", rule, target.name)
			}
			a.wantUntouched("unknown rule on "+target.name, target.id, c0, m0, ep)
		}
	}
	if _, err := a.clear.SetForTarget(inTenant, plain, "internal", "public", nil, store.TargetNotTenantAdmin); err != nil {
		t.Errorf("control: TargetNotTenantAdmin on a plain user: %v", err)
	}
	if _, err := a.clear.SetForTarget(platform, ta, "internal", "public", nil, store.TargetTenantAdmin); err != nil {
		t.Errorf("control: TargetTenantAdmin on a tenant admin: %v", err)
	}
	if accepted != 0 {
		t.Errorf("set_for_target_unknown_rule_refused: %d accepted, threshold 0", accepted)
	}
}

// T9-3. ClearanceStore.Set, which names no rule, keeps the strict default
// (TargetNotTenantAdmin): it refuses a tenant-admin target with
// ErrTargetIsTenantAdmin and writes nothing, in tenant and platform scope.
// Positive control: Set writes a plain user's levels.
//
// Mutation: make Set pass TargetTenantAdmin (or an unknown rule that checks
// nothing) to SetForTarget: the tenant admin's levels are written.
func TestAuthRole1_ClearanceSetStrictDefault(t *testing.T) {
	a := newAREnv(t)
	ctx := context.Background()
	tenant := a.newTenant()
	ta, _ := a.tenantAdmin(tenant)
	plain := a.newUser(tenant)
	for _, sc := range []struct {
		name string
		ctx  context.Context
	}{{"tenant_scope", store.WithTenant(ctx, tenant)}, {"platform_scope", store.WithPlatformScope(ctx)}} {
		c0, m0 := a.levels(ta)
		ep := a.epoch(ta)
		if _, err := a.clear.Set(sc.ctx, ta, "internal", "internal", nil); !errors.Is(err, store.ErrTargetIsTenantAdmin) {
			t.Errorf("T9-3 %s: Set on a tenant admin: err %v, want ErrTargetIsTenantAdmin", sc.name, err)
		}
		a.wantUntouched("T9-3 "+sc.name, ta, c0, m0, ep)
	}
	if _, err := a.clear.Set(store.WithTenant(ctx, tenant), plain, "internal", "internal", nil); err != nil {
		t.Errorf("control: Set on a plain user: %v", err)
	}
	a.wantLevels("control", plain, "internal", "internal")
}

// assign_role_unknown_user_404 (R9). Admin role assignment to a user ID
// that does not exist answers 404 for every grantable role: the system
// superadmin, tenant-admin, user and department-admin rows, a tenant role
// and a non-system system-tenant role. (The approver roles are refused
// before any user read, 422 role-not-grantable, as AUTH-D98 C6 requires.)
// No row is written. Positive control: the same request for a real user
// is 204.
//
// Mutations: drop the users read in AssignToUserAuditingReset and the
// user_roles_user_id_fkey mapping (non-tenant-admin roles answer 500); drop
// only the mapping and move the read back under the tenant-admin branch
// (the pre-AUTH-ROLE-1 shape: every other role answers 500).
func TestAuthRole1_AssignRoleUnknownUser404(t *testing.T) {
	a := newAREnv(t)
	_, superTok := a.superadmin()
	tenant := a.newTenant()
	roles := map[string]uuid.UUID{
		"system superadmin":        a.systemRoleID("superadmin"),
		"system tenant-admin":      a.systemRoleID("tenant-admin"),
		"system user":              a.systemRoleID("user"),
		"system department-admin":  a.systemRoleID("department-admin"),
		"tenant role":              a.legacyRole(tenant, "ar-404-"+uuid.NewString()[:6], false),
		"system-tenant plain role": a.legacyRole(systemTenantID, "ar-404-sys-"+uuid.NewString()[:6], false),
	}
	for name, role := range roles {
		ghost := uuid.New()
		rec := a.req(http.MethodPost, "/v1/admin/users/"+ghost.String()+"/roles", superTok, map[string]any{"role_id": role})
		if rec.Code != http.StatusNotFound {
			t.Errorf("R9 assign_role_unknown_user_404 %s: status %d body %s, want 404", name, rec.Code, rec.Body.String())
		}
		if a.holds(ghost, role) {
			t.Errorf("%s: a user_roles row exists for an unknown user", name)
		}
	}
	u := a.newUser(tenant)
	if rec := a.req(http.MethodPost, "/v1/admin/users/"+u.String()+"/roles", superTok, map[string]any{"role_id": roles["tenant role"]}); rec.Code != http.StatusNoContent {
		t.Errorf("control: assign to a real user: status %d body %s", rec.Code, rec.Body.String())
	}
}

// assign_role_unknown_role_or_group_404 (R9; build review B2-R3, the B1-S4
// mapping). Next to assign_role_unknown_user_404: admin user AssignRole with
// a real user and an unknown role answers 404 with detail "role not found";
// admin group AddRole with an unknown group answers 404 "group not found",
// and with a real group and an unknown role 404 "role not found". No body
// carries database error text (SQLSTATE, pgx) and no row is written.
// Positive control: the same group request with a real tenant role is 204.
//
// Mutations (run for B2-R3, each fails its case):
//   - Y3: in AdminGroupHandler.AddRole remove the
//     `errors.Is(err, store.ErrGroupNotFound) || errors.Is(err,
//     store.ErrRoleNotFound)` 404 branch: both group cases answer 500.
//   - Y4: in AdminUserHandler.AssignRole remove the
//     `errors.Is(err, store.ErrRoleNotFound)` 404 branch: the user case
//     answers 500.
func TestAuthRole1_AssignRoleUnknownRoleOrGroup404(t *testing.T) {
	a := newAREnv(t)
	_, superTok := a.superadmin()
	tenant := a.newTenant()
	u := a.newUser(tenant)
	group := a.newGroup(tenant)
	ghostRole, ghostGroup := uuid.New(), uuid.New()
	tenantRole := a.legacyRole(tenant, "ar-404-grp-"+uuid.NewString()[:6], false)
	for _, c := range []struct {
		name, path string
		role       uuid.UUID
		detail     string
	}{
		{"user_assign_unknown_role", "/v1/admin/users/" + u.String() + "/roles", ghostRole, "role not found"},
		{"group_add_role_unknown_group", "/v1/admin/groups/" + ghostGroup.String() + "/roles", tenantRole, "group not found"},
		{"group_add_role_unknown_role", "/v1/admin/groups/" + group.String() + "/roles", ghostRole, "role not found"},
	} {
		rec := a.req(http.MethodPost, c.path, superTok, map[string]any{"role_id": c.role})
		var p struct {
			Detail string `json:"detail"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &p)
		if rec.Code != http.StatusNotFound || p.Detail != c.detail {
			t.Errorf("R9/B2-R3 %s: status %d detail %q (body %s), want 404 %q", c.name, rec.Code, p.Detail, rec.Body.String(), c.detail)
		}
		if body := strings.ToLower(rec.Body.String()); strings.Contains(body, "sqlstate") || strings.Contains(body, "pgx") {
			t.Errorf("R9/B2-R3 %s: body carries database error text: %s", c.name, rec.Body.String())
		}
	}
	if a.holds(u, ghostRole) || a.groupHolds(ghostGroup, tenantRole) || a.groupHolds(group, ghostRole) {
		t.Errorf("R9/B2-R3: a row was written for an unknown role or group")
	}
	if rec := a.req(http.MethodPost, "/v1/admin/groups/"+group.String()+"/roles", superTok, map[string]any{"role_id": tenantRole}); rec.Code != http.StatusNoContent {
		t.Errorf("control: add a real role to a real group: status %d body %s", rec.Code, rec.Body.String())
	}
}

// AR-C7 (confirm review, Info): the shared normalization also widens
// AUTH-D98's ingestion block. A tenant whose legacy row carries a reserved
// name spelled with a fullwidth letter, or with a ZWJ inside it, is now
// blocked from ingestion exchange (403, ErrExchangeTenantBlocked, counted
// by ReservedNameRoleCount). Positive controls: a tenant whose legacy row
// is a platform scope name ("admin"), which is a separate predicate (AR-Q2),
// is not blocked, nor is a clean tenant.
//
// Mutation: drop NFKC (fullwidth case) or the default-ignorable removal
// (ZWJ case) from NormalizeRoleName: the tenant is not blocked; make
// IsReservedRoleName also match platform scope names: the "admin" control
// is blocked.
func TestAuthRole1_ARC7_FullwidthReservedNameBlocksExchange(t *testing.T) {
	a := newAREnv(t)
	ctx := context.Background()
	for _, name := range []string{"\uff44epartment-admin", "department\u200d-admin", "\uff53uperadmin"} {
		tenant := a.newTenant()
		a.legacyRole(tenant, name, false)
		u := a.newUser(tenant)
		tok := a.login(tenant, u).AccessToken
		res := a.exchange(tok)
		refused(t, "tenant with a legacy "+name+" row", res)
		if res.code != http.StatusForbidden {
			t.Errorf("AR-C7 %q: status %d, want 403 (tenant blocked); body %s", name, res.code, res.body)
		}
		sub, err := a.jwtSvc.ValidateToken(ctx, tok)
		if err != nil {
			t.Fatalf("validate: %v", err)
		}
		if got, err := a.exchangeService(a.tokStore).Exchange(store.WithTenant(ctx, tenant), sub); !errors.Is(err, service.ErrExchangeTenantBlocked) || got != nil {
			t.Errorf("AR-C7 %q: Exchange err = %v, want ErrExchangeTenantBlocked", name, err)
		}
		if n, err := a.clear.ReservedNameRoleCount(store.WithTenant(ctx, tenant), tenant); err != nil || n != 1 {
			t.Errorf("AR-C7 %q: ReservedNameRoleCount = %d, %v; want 1", name, n, err)
		}
	}
	platformNamed := a.newTenant()
	a.legacyRole(platformNamed, "admin", false)
	a.mustExchange(a.login(platformNamed, a.newUser(platformNamed)).AccessToken)
	clean := a.newTenant()
	a.mustExchange(a.login(clean, a.newUser(clean)).AccessToken)
}
