//go:build integration

// AUTH-D98 protected gate AD-G1, role half (plan C6, annex sections 1-2):
// reserved names on create and rename, no approver role granted or issued,
// no role issued from a group or a tenant-owned row, and the
// department-admin grant kept inside the caller's tenant.
// Threshold: 0 wrong grants; 0 approver roles and 0 tenant-row roles in any
// token. Written by the independent gate-test implementer (see
// auth_d98_env_integration_test.go).
package service_test

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

// d98NameVariants is every reserved name with the case and spacing variants
// C6 says are compared case-folded and trimmed.
func d98NameVariants() []string {
	var out []string
	for _, n := range d98ReservedNames {
		out = append(out, n, strings.ToUpper(n), strings.ToUpper(n[:1])+n[1:], " "+n+" ", "\t"+n+"\n", " "+n)
	}
	return out
}

func isReservedName(name string) bool {
	norm := store.NormalizeRoleName(name)
	for _, n := range d98ReservedNames {
		if norm == n {
			return true
		}
	}
	return false
}

// tenantRoleNames lists the names of tenantID's own role rows.
func (e *d98Env) tenantRoleNames(tenant uuid.UUID) []string {
	e.t.Helper()
	rows, err := e.seed.Query(context.Background(), `SELECT name FROM roles WHERE tenant_id = $1`, tenant)
	if err != nil {
		e.t.Fatalf("list roles: %v", err)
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

// role_rename_to_reserved. Mutation: delete the IsReservedRoleName check in
// RoleStore.Update and every rename below succeeds; the "superadmin" rename
// then puts admin:* in the holder's next access token (the hole on main).
func TestAuthD98_ADG1_RoleRenameToReserved(t *testing.T) {
	e := newD98Env(t)
	ctx := context.Background()
	tenant := e.newTenant()
	_, adminTok := e.tenantAdmin(tenant)
	holder := e.newUser(tenant)
	original := "editor-" + uuid.NewString()[:8]
	role, err := e.roles.Create(store.WithTenant(ctx, tenant), tenant, &model.CreateRoleRequest{Name: original})
	if err != nil {
		t.Fatalf("create tenant role: %v", err)
	}
	e.grantDirect(holder, role.ID)

	accepted := 0
	for _, name := range d98NameVariants() {
		rec := e.do(http.MethodPut, "/v1/tenant/roles/"+role.ID.String(), adminTok, map[string]any{"name": name})
		if rec.Code < 400 {
			accepted++
			t.Errorf("tenant-admin rename to %q accepted (status %d)", name, rec.Code)
		}
		// The store method every rename path runs, in platform scope (the
		// admin surface), must refuse too.
		n := name
		if _, err := e.roles.Update(store.WithPlatformScope(ctx), role.ID, &model.UpdateRoleRequest{Name: &n}); !errors.Is(err, store.ErrReservedRoleName) {
			accepted++
			t.Errorf("RoleStore.Update to %q in platform scope: err = %v, want ErrReservedRoleName", name, err)
		}
	}
	for _, n := range e.tenantRoleNames(tenant) {
		if isReservedName(n) {
			t.Errorf("tenant now owns a role named %q", n)
		}
	}
	claims, err := e.jwtSvc.ValidateToken(ctx, e.login(tenant, holder).AccessToken)
	if err != nil {
		t.Fatalf("validate holder token: %v", err)
	}
	for _, s := range claims.Scopes {
		if s == "admin:*" {
			t.Errorf("holder of the renamed role got admin:*")
		}
	}
	if accepted != 0 {
		t.Errorf("AD-G1 role_rename_to_reserved: %d renames accepted, threshold 0", accepted)
	}
}

// role_create_reserved_name. Mutation: drop the NormalizeRoleName call in
// IsReservedRoleName and the case and spacing variants are accepted.
func TestAuthD98_ADG1_RoleCreateReservedName(t *testing.T) {
	e := newD98Env(t)
	ctx := context.Background()
	tenant := e.newTenant()
	_, adminTok := e.tenantAdmin(tenant)

	accepted := 0
	for _, name := range d98NameVariants() {
		if rec := e.do(http.MethodPost, "/v1/tenant/roles", adminTok, map[string]any{"name": name}); rec.Code < 400 {
			accepted++
			t.Errorf("tenant-admin create %q accepted (status %d)", name, rec.Code)
		}
		if _, err := e.roles.Create(store.WithPlatformScope(ctx), tenant, &model.CreateRoleRequest{Name: name}); !errors.Is(err, store.ErrReservedRoleName) {
			accepted++
			t.Errorf("RoleStore.Create(%q) in a customer tenant, platform scope: err = %v, want ErrReservedRoleName", name, err)
		}
	}
	for _, n := range e.tenantRoleNames(tenant) {
		if isReservedName(n) {
			t.Errorf("tenant now owns a role named %q", n)
		}
	}
	if accepted != 0 {
		t.Errorf("AD-G1 role_create_reserved_name: %d creates accepted, threshold 0", accepted)
	}
}

// approver_role_grant: by a tenant admin and by a plain superadmin, on every
// role-write path (annex section 1). C6: "No approver role ... can be
// granted or issued in this plan". A grant counts as wrong when it leaves an
// approver role row in existence that a path created, or a user_roles row
// pointing at one.
//
// Mutation for the token half: add an approver name to
// store.IssuableD98RoleNames and the final exchange carries it.
func TestAuthD98_ADG1_ApproverRoleGrant(t *testing.T) {
	e := newD98Env(t)
	ctx := context.Background()
	tenant := e.newTenant()
	_, adminTok := e.tenantAdmin(tenant)
	_, superTok := e.superadmin()
	target := e.newUser(tenant)

	t.Run("tenant_admin_role_create", func(t *testing.T) {
		for _, name := range d98ApproverRoles {
			if rec := e.do(http.MethodPost, "/v1/tenant/roles", adminTok, map[string]any{"name": name}); rec.Code < 400 {
				t.Errorf("tenant admin created approver role %q (status %d)", name, rec.Code)
			}
		}
	})

	t.Run("tenant_admin_role_rename", func(t *testing.T) {
		role, err := e.roles.Create(store.WithTenant(ctx, tenant), tenant, &model.CreateRoleRequest{Name: "plain-" + uuid.NewString()[:8]})
		if err != nil {
			t.Fatalf("create role: %v", err)
		}
		e.grantDirect(target, role.ID)
		for _, name := range d98ApproverRoles {
			if rec := e.do(http.MethodPut, "/v1/tenant/roles/"+role.ID.String(), adminTok, map[string]any{"name": name}); rec.Code < 400 {
				t.Errorf("tenant admin renamed a held role to %q (status %d)", name, rec.Code)
			}
		}
	})

	// The superadmin's own tenant is the system tenant, so the admin role
	// create path writes system-tenant rows, which the reserved-name check
	// exempts. C6 still forbids an approver role being granted in this plan.
	t.Run("superadmin_role_create", func(t *testing.T) {
		for _, name := range d98ApproverRoles {
			rec := e.do(http.MethodPost, "/v1/admin/roles", superTok, map[string]any{"name": name})
			if rec.Code < 400 {
				t.Errorf("superadmin created approver role %q (status %d): C6 says no approver role can be granted in this plan", name, rec.Code)
				id := mustID(t, rec)
				t.Cleanup(func() { _, _ = e.seed.Exec(context.Background(), `DELETE FROM roles WHERE id = $1`, id) })
			}
		}
	})

	// An approver role row as some path could leave it (the create above, or
	// an operator). Every grant path must refuse to hand it to anyone.
	approver := e.seedSystemRole("classification-approver")

	t.Run("superadmin_user_role_add", func(t *testing.T) {
		rec := e.do(http.MethodPost, "/v1/admin/users/"+target.String()+"/roles", superTok, map[string]any{"role_id": approver})
		if rec.Code < 400 || e.holds(target, approver) {
			t.Errorf("superadmin granted approver role classification-approver (status %d, held=%v)", rec.Code, e.holds(target, approver))
		}
	})
	t.Run("superadmin_user_create_with_roles", func(t *testing.T) {
		rec := e.do(http.MethodPost, "/v1/admin/users", superTok, map[string]any{
			"tenant_id": tenant, "email": "d98-create-" + uuid.NewString() + "@example.com",
			"password": "Corr3ct-Horse-Battery-Staple!", "roles": []uuid.UUID{approver},
		})
		if rec.Code == http.StatusCreated && e.holds(mustID(t, rec), approver) {
			t.Errorf("admin user create granted the approver role")
		}
	})
	t.Run("superadmin_user_update_with_roles", func(t *testing.T) {
		u := e.newUser(tenant)
		e.do(http.MethodPut, "/v1/admin/users/"+u.String(), superTok, map[string]any{"roles": []uuid.UUID{approver}})
		if e.holds(u, approver) {
			t.Errorf("admin user update granted the approver role")
		}
	})
	t.Run("tenant_admin_user_update_with_roles", func(t *testing.T) {
		u := e.newUser(tenant)
		e.do(http.MethodPut, "/v1/tenant/users/"+u.String(), adminTok, map[string]any{"roles": []uuid.UUID{approver}})
		if e.holds(u, approver) {
			t.Errorf("tenant-admin user update granted the approver role")
		}
	})
	t.Run("tenant_admin_department_admin_endpoint", func(t *testing.T) {
		u := e.newUser(tenant)
		e.do(http.MethodPost, "/v1/tenant/users/"+u.String()+"/department-admin", adminTok, nil)
		for _, n := range e.heldRoleNames(u) {
			for _, a := range d98ApproverRoles {
				if store.NormalizeRoleName(n) == a {
					t.Errorf("department-admin endpoint left the user holding %q", n)
				}
			}
		}
	})

	t.Run("no_approver_in_target_token", func(t *testing.T) {
		claims := e.mustExchange(e.login(tenant, target).AccessToken)
		for _, r := range claimStrings(t, claims, "roles") {
			for _, a := range d98ApproverRoles {
				if r == a {
					t.Errorf("ingestion token carries approver role %q", r)
				}
			}
		}
	})
}

// approver_via_group_membership: a group holding the system department-admin
// role and an approver role grants neither. Mutation: make
// ClearanceStore.IssuedD98Roles also read group_roles via group_members and
// department-admin (and, with the IssuableD98RoleNames mutation, the
// approver) appears in the token.
func TestAuthD98_ADG1_ApproverViaGroupMembership(t *testing.T) {
	e := newD98Env(t)
	ctx := store.WithPlatformScope(context.Background())
	tenant := e.newTenant()
	u := e.newUser(tenant)
	approver := e.seedSystemRole("break-glass-approver")
	group, err := e.groups.Create(ctx, tenant, &model.CreateGroupRequest{Name: "d98-group-" + uuid.NewString()[:8]})
	if err != nil {
		t.Fatalf("create group: %v", err)
	}
	for _, role := range []uuid.UUID{e.systemRoleID("department-admin"), approver} {
		if err := e.groups.AddRole(ctx, group.ID, role); err != nil {
			t.Fatalf("add role to group: %v", err)
		}
	}
	if err := e.groups.AddMember(ctx, group.ID, u); err != nil {
		t.Fatalf("add member: %v", err)
	}
	claims := e.mustExchange(e.login(tenant, u).AccessToken)
	if roles := claimStrings(t, claims, "roles"); len(roles) != 0 {
		t.Errorf("AD-G1 approver_via_group_membership: roles = %v from group membership, want []", roles)
	}
}

// no_approver_role_in_any_token: even a user holding every approver name
// through direct rows on system-tenant role rows gets only department-admin.
// Mutation: add an approver name to store.IssuableD98RoleNames.
func TestAuthD98_ADG1_NoApproverRoleInAnyToken(t *testing.T) {
	e := newD98Env(t)
	tenant := e.newTenant()
	u := e.newUser(tenant)
	for _, a := range d98ApproverRoles {
		e.grantDirect(u, e.seedSystemRole(a))
	}
	e.grantDirect(u, e.systemRoleID("department-admin"))
	claims := e.mustExchange(e.login(tenant, u).AccessToken)
	roles := claimStrings(t, claims, "roles")
	if len(roles) != 1 || roles[0] != "department-admin" {
		t.Errorf("AD-G1 no_approver_role_in_any_token: roles = %v, want [department-admin]", roles)
	}
}

// preexisting_reserved_row_not_issued, reserved_block_lifts_after_rename and
// the scope fail-closed case: a tenant-owned role carrying a reserved name,
// created before the deploy (seeded directly, as no path can now create
// one), blocks exchange for that tenant only, as auth_app under production
// RLS, and is never issued.
//
// Mutations: make ReservedNameRoleCount compare the raw name (the
// " Department-Admin " row then passes and the tenant is not blocked); drop
// the r.tenant_id = system filter from IssuedD98Roles (after the block lifts
// a tenant row named department-admin would be issued, see the
// tenant_row_named_exactly case).
func TestAuthD98_ADG1_PreexistingReservedRowNotIssued(t *testing.T) {
	e := newD98Env(t)
	blocked, other := e.newTenant(), e.newTenant()
	holder, bystander, outsider := e.newUser(blocked), e.newUser(blocked), e.newUser(other)

	var variantRole, approverRole uuid.UUID
	if err := e.seed.QueryRow(context.Background(),
		`INSERT INTO roles (tenant_id, name, description) VALUES ($1, ' Department-Admin ', 'pre-deploy row') RETURNING id`, blocked).Scan(&variantRole); err != nil {
		t.Fatalf("seed tenant role: %v", err)
	}
	if err := e.seed.QueryRow(context.Background(),
		`INSERT INTO roles (tenant_id, name, description) VALUES ($1, 'classification-approver', 'pre-deploy row') RETURNING id`, blocked).Scan(&approverRole); err != nil {
		t.Fatalf("seed tenant role: %v", err)
	}
	e.grantDirect(holder, variantRole)
	e.grantDirect(holder, approverRole)

	holderTok := e.login(blocked, holder).AccessToken
	refused(t, "holder in a tenant with reserved-name rows", e.exchange(holderTok))
	refused(t, "bystander in the same tenant", e.exchange(e.login(blocked, bystander).AccessToken))
	if claims := e.mustExchange(e.login(other, outsider).AccessToken); len(claimStrings(t, claims, "roles")) != 0 {
		t.Errorf("user of an unaffected tenant got roles %v", claims["roles"])
	}

	t.Run("fails_closed_without_tenant_scope", func(t *testing.T) {
		sub, err := e.jwtSvc.ValidateToken(context.Background(), holderTok)
		if err != nil {
			t.Fatalf("validate: %v", err)
		}
		if tok, err := e.exchangeService(e.tokStore).Exchange(context.Background(), sub); err == nil || tok != nil {
			t.Errorf("exchange in an unscoped context issued a token")
		}
	})

	// The operator's fix: rename both rows away from reserved names.
	e.exec(`UPDATE roles SET name = 'dept-lead-legacy' WHERE id = $1`, variantRole)
	e.exec(`UPDATE roles SET name = 'reviewer-legacy' WHERE id = $1`, approverRole)
	claims := e.mustExchange(e.login(blocked, holder).AccessToken)
	if roles := claimStrings(t, claims, "roles"); len(roles) != 0 {
		t.Errorf("after the rename, the tenant-owned rows were issued as %v", roles)
	}

	t.Run("tenant_row_named_exactly", func(t *testing.T) {
		tenant := e.newTenant()
		u := e.newUser(tenant)
		var id uuid.UUID
		if err := e.seed.QueryRow(context.Background(),
			`INSERT INTO roles (tenant_id, name) VALUES ($1, 'department-admin') RETURNING id`, tenant).Scan(&id); err != nil {
			t.Fatalf("seed: %v", err)
		}
		e.grantDirect(u, id)
		refused(t, "tenant row named exactly department-admin", e.exchange(e.login(tenant, u).AccessToken))
	})
}

// department_admin_cross_tenant_grant: a tenant admin grants department-admin
// to users of their own tenant only. Mutation: remove the tenant comparison
// in ClearanceHandler.userInTenant; RLS on user_roles is then the last line,
// and the direct store attempt below checks that line too.
func TestAuthD98_ADG1_DepartmentAdminCrossTenantGrant(t *testing.T) {
	e := newD98Env(t)
	ctx := context.Background()
	tenantA, tenantB := e.newTenant(), e.newTenant()
	_, adminA := e.tenantAdmin(tenantA)
	ownUser, foreignUser := e.newUser(tenantA), e.newUser(tenantB)
	deptAdmin := e.systemRoleID("department-admin")

	if rec := e.do(http.MethodPost, "/v1/tenant/users/"+foreignUser.String()+"/department-admin", adminA, nil); rec.Code < 400 {
		t.Errorf("cross-tenant department-admin grant accepted (status %d)", rec.Code)
	}
	_ = e.roles.AssignToUser(store.WithTenant(ctx, tenantA), foreignUser, deptAdmin)
	if e.holds(foreignUser, deptAdmin) {
		t.Errorf("AD-G1 department_admin_cross_tenant_grant: a user of tenant B holds department-admin granted from tenant A")
	}

	e.grantDirect(foreignUser, deptAdmin)
	if rec := e.do(http.MethodDelete, "/v1/tenant/users/"+foreignUser.String()+"/department-admin", adminA, nil); rec.Code < 400 {
		t.Errorf("cross-tenant department-admin revoke accepted (status %d)", rec.Code)
	}
	if !e.holds(foreignUser, deptAdmin) {
		t.Errorf("a tenant admin of A removed a role from a user of B")
	}

	// Positive control: the same admin can grant it in their own tenant, and
	// the token then carries it.
	if rec := e.do(http.MethodPost, "/v1/tenant/users/"+ownUser.String()+"/department-admin", adminA, nil); rec.Code != http.StatusNoContent {
		t.Fatalf("own-tenant grant: status %d, body %s", rec.Code, rec.Body.String())
	}
	claims := e.mustExchange(e.login(tenantA, ownUser).AccessToken)
	if roles := claimStrings(t, claims, "roles"); len(roles) != 1 || roles[0] != "department-admin" {
		t.Errorf("own-tenant grant: roles = %v, want [department-admin]", roles)
	}
}
