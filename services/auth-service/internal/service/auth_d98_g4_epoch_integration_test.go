//go:build integration

// AUTH-D98 protected gate AD-G4 (epoch_monotonic): every write path in annex
// section 1 raises revocation_epoch in the same transaction. Threshold:
// 100% of the annex section 1 paths. Every path is driven through the
// production handler or store as auth_app, never by writing the table
// directly. Written by the independent gate-test implementer (see
// auth_d98_env_integration_test.go).
//
// Mutations: drop trg_users_revocation_epoch (department, deactivation,
// deletion and SCIM cases fail), trg_user_roles_revocation_epoch (role
// removal and system-role deletion fail), trg_tenants_revocation_epoch
// (tenant cases fail), or the bump in ClearanceStore.Set (the lowering cases
// fail); make the trigger AFTER ... DEFERRABLE INITIALLY DEFERRED or move
// the bump to a second transaction and the rolled-back case fails.
package service_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/google/uuid"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

// rises runs write and asserts every user's epoch rose: by exactly one when
// exact is set (tenant suspension: "one rise per affected user"), by at
// least one otherwise. It also asserts no epoch went down.
func (e *d98Env) rises(t *testing.T, path string, exact bool, write func(), users ...uuid.UUID) {
	t.Helper()
	before := make([]int64, len(users))
	for i, u := range users {
		before[i] = e.epoch(u)
	}
	write()
	for i, u := range users {
		after := e.epoch(u)
		switch {
		case after <= before[i]:
			t.Errorf("AD-G4 %s: epoch of %s %d -> %d, want a rise", path, u, before[i], after)
		case exact && after != before[i]+1:
			t.Errorf("AD-G4 %s: epoch of %s %d -> %d, want exactly one rise", path, u, before[i], after)
		}
	}
}

// wantStatus fails the case when a write the case depends on did not
// succeed; want names the expected code, and any 2xx is accepted.
func wantStatus(t *testing.T, what string, got, want int) {
	t.Helper()
	if got/100 != 2 {
		t.Fatalf("%s: status %d, want %d", what, got, want)
	}
}

func TestAuthD98_ADG4_EpochMonotonic(t *testing.T) {
	e := newD98Env(t)
	ctx := context.Background()
	tenant := e.newTenant()
	admin, adminTok := e.tenantAdmin(tenant)
	_, superTok := e.superadmin()
	e.setLevels(admin, "internal", "internal")
	scimTenant := []string{d98SCIMTenantHeader, tenant.String()}

	t.Run("clearance_lowering_tenant_endpoint", func(t *testing.T) {
		u := e.newUser(tenant)
		path := "/v1/tenant/users/" + u.String() + "/clearance"
		wantStatus(t, "raise", e.do(http.MethodPut, path, adminTok, levelsBody("internal", "internal")).Code, http.StatusOK)
		raised := e.epoch(u)
		e.rises(t, "clearance lowering (max_assignable only)", false, func() {
			wantStatus(t, "lower max", e.do(http.MethodPut, path, adminTok, levelsBody("internal", "public")).Code, http.StatusOK)
		}, u)
		e.rises(t, "clearance lowering (both)", false, func() {
			wantStatus(t, "lower", e.do(http.MethodPut, path, adminTok, levelsBody("public", "public")).Code, http.StatusOK)
		}, u)
		// Monotonic: a later raise never takes the epoch back down.
		wantStatus(t, "raise again", e.do(http.MethodPut, path, adminTok, levelsBody("internal", "public")).Code, http.StatusOK)
		if e.epoch(u) < raised+2 {
			t.Errorf("epoch went down after a raise: %d", e.epoch(u))
		}
	})

	t.Run("clearance_lowering_platform_endpoint", func(t *testing.T) {
		ta, _ := e.tenantAdmin(tenant)
		path := "/v1/admin/users/" + ta.String() + "/ingestion-clearance"
		wantStatus(t, "raise", e.do(http.MethodPut, path, superTok, levelsBody("internal", "internal")).Code, http.StatusOK)
		e.rises(t, "platform clearance lowering", false, func() {
			wantStatus(t, "lower", e.do(http.MethodPut, path, superTok, levelsBody("public", "public")).Code, http.StatusOK)
		}, ta)
	})

	t.Run("department_change_tenant_admin_update", func(t *testing.T) {
		u := e.newUser(tenant)
		d1, d2 := e.newDepartment(tenant), e.newDepartment(tenant)
		for _, d := range []uuid.UUID{d1, d2} {
			d := d
			e.rises(t, "tenant-admin department change", false, func() {
				wantStatus(t, "update", e.do(http.MethodPut, "/v1/tenant/users/"+u.String(), adminTok, map[string]any{"department_id": d}).Code, http.StatusOK)
			}, u)
		}
	})

	t.Run("department_change_admin_update", func(t *testing.T) {
		u := e.newUser(tenant)
		e.rises(t, "admin department change", false, func() {
			wantStatus(t, "update", e.do(http.MethodPut, "/v1/admin/users/"+u.String(), superTok, map[string]any{"department_id": e.newDepartment(tenant)}).Code, http.StatusOK)
		}, u)
	})

	t.Run("user_roles_removal_department_admin_endpoint", func(t *testing.T) {
		u := e.newUser(tenant)
		wantStatus(t, "grant", e.do(http.MethodPost, "/v1/tenant/users/"+u.String()+"/department-admin", adminTok, nil).Code, http.StatusNoContent)
		e.rises(t, "department-admin revoke", false, func() {
			wantStatus(t, "revoke", e.do(http.MethodDelete, "/v1/tenant/users/"+u.String()+"/department-admin", adminTok, nil).Code, http.StatusNoContent)
		}, u)
	})

	t.Run("user_roles_removal_admin", func(t *testing.T) {
		u := e.newUser(tenant)
		role := e.systemRoleID("department-admin")
		e.grantDirect(u, role)
		e.rises(t, "admin user role remove", false, func() {
			wantStatus(t, "remove", e.do(http.MethodDelete, "/v1/admin/users/"+u.String()+"/roles/"+role.String(), superTok, nil).Code, http.StatusNoContent)
		}, u)
	})

	// Rewritten by the AUTH-ROLE-1 gate-test implementer (plan AUTH-ROLE-1
	// revision 3, AR-P1 and AR-C8; the plan's approval approves this change
	// to the AD-G4 gate). R5 refuses deleting any is_system role, so the
	// cascade is now driven by a NON-system role, owned by one tenant and
	// held by users in two tenants. R3 refuses that cross-tenant assignment
	// through the API, so the holder rows are seeded with raw SQL, as a
	// legacy row would exist. The epoch-cascade assertion is unchanged: the
	// role deletion cascades user_roles and raises both holders' epochs.
	//
	// Mutation: drop trg_user_roles_revocation_epoch: neither epoch rises.
	t.Run("system_role_deletion", func(t *testing.T) {
		owner, other := tenant, e.newTenant()
		u1, u2 := e.newUser(owner), e.newUser(other)
		var role uuid.UUID
		if err := e.seed.QueryRow(ctx,
			`INSERT INTO roles (tenant_id, name, description, is_system) VALUES ($1, $2, 'AD-G4 cascade fixture', false) RETURNING id`,
			owner, "d98-epoch-cascade-role-"+uuid.NewString()[:8]).Scan(&role); err != nil {
			t.Fatalf("seed non-system role: %v", err)
		}
		e.grantDirect(u1, role)
		e.grantDirect(u2, role) // cross-tenant holder: raw SQL only (R3)
		e.rises(t, "role deletion cascade (holders in two tenants)", false, func() {
			wantStatus(t, "delete role", e.do(http.MethodDelete, "/v1/admin/roles/"+role.String(), superTok, nil).Code, http.StatusNoContent)
		}, u1, u2)
		if e.holds(u1, role) || e.holds(u2, role) {
			t.Errorf("AD-G4 role deletion: user_roles rows survived the cascade")
		}
	})

	t.Run("deactivation_tenant_admin", func(t *testing.T) {
		u := e.newUser(tenant)
		e.rises(t, "tenant-admin deactivation", false, func() {
			wantStatus(t, "deactivate", e.do(http.MethodDelete, "/v1/tenant/users/"+u.String(), adminTok, nil).Code, http.StatusNoContent)
		}, u)
	})

	t.Run("deletion_admin", func(t *testing.T) {
		u := e.newUser(tenant)
		e.rises(t, "admin user deletion", false, func() {
			wantStatus(t, "delete", e.do(http.MethodDelete, "/v1/admin/users/"+u.String(), superTok, nil).Code, http.StatusNoContent)
		}, u)
	})

	t.Run("scim_deprovision", func(t *testing.T) {
		u := e.newUser(tenant)
		e.rises(t, "SCIM DELETE", false, func() {
			wantStatus(t, "scim delete", e.do(http.MethodDelete, "/scim/v2/Users/"+u.String(), "", nil, scimTenant...).Code, http.StatusNoContent)
		}, u)
		v := e.newUser(tenant)
		e.rises(t, "SCIM PATCH active=false", false, func() {
			wantStatus(t, "scim patch", e.do(http.MethodPatch, "/scim/v2/Users/"+v.String(), "", map[string]any{
				"schemas":    []string{"urn:ietf:params:scim:api:messages:2.0:PatchOp"},
				"Operations": []map[string]any{{"op": "replace", "path": "active", "value": false}},
			}, scimTenant...).Code, http.StatusOK)
		}, v)
	})

	t.Run("tenant_suspension", func(t *testing.T) {
		tn := e.newTenant()
		a, b := e.newUser(tn), e.newUser(tn)
		e.setLevels(b, "internal", "public") // one user with a row, one without
		suspended := "suspended"
		e.rises(t, "tenant suspension", true, func() {
			if _, err := e.tenants.Update(store.WithPlatformScope(ctx), tn, &model.UpdateTenantRequest{Status: &suspended}); err != nil {
				t.Fatalf("suspend tenant: %v", err)
			}
		}, a, b)

		tn2 := e.newTenant()
		c := e.newUser(tn2)
		e.rises(t, "tenant soft delete", true, func() {
			if err := e.tenants.SoftDelete(store.WithPlatformScope(ctx), tn2); err != nil {
				t.Fatalf("delete tenant: %v", err)
			}
		}, c)
	})

	t.Run("same_transaction", func(t *testing.T) {
		// A department change that rolls back leaves the epoch where it was;
		// the same change committed raises it.
		u := e.newUser(tenant)
		d := e.newDepartment(tenant)
		before := e.epoch(u)
		errRollback := errors.New("roll back")
		err := store.InTenant(ctx, e.app, tenant, func(txCtx context.Context) error {
			if _, err := e.users.Update(txCtx, u, &model.UpdateUserRequest{DepartmentID: &d}); err != nil {
				return err
			}
			return errRollback
		})
		if !errors.Is(err, errRollback) {
			t.Fatalf("InTenant: %v", err)
		}
		if got := e.epoch(u); got != before {
			t.Errorf("a rolled-back department change moved the epoch %d -> %d", before, got)
		}
		e.rises(t, "committed department change", false, func() {
			if err := store.InTenant(ctx, e.app, tenant, func(txCtx context.Context) error {
				_, err := e.users.Update(txCtx, u, &model.UpdateUserRequest{DepartmentID: &d})
				return err
			}); err != nil {
				t.Fatalf("InTenant: %v", err)
			}
		}, u)
	})

	t.Run("token_carries_new_epoch", func(t *testing.T) {
		u := e.newUser(tenant)
		subject := e.login(tenant, u).AccessToken
		first := claimInt(t, e.mustExchange(subject), "revocation_epoch")
		wantStatus(t, "dept", e.do(http.MethodPut, "/v1/tenant/users/"+u.String(), adminTok, map[string]any{"department_id": e.newDepartment(tenant)}).Code, http.StatusOK)
		second := claimInt(t, e.mustExchange(subject), "revocation_epoch")
		if second <= first {
			t.Errorf("token epoch %d -> %d after a department change, want a rise", first, second)
		}
	})
}
