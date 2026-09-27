//go:build integration

// RLS design phase 2c-3c (docs/architecture/auth-service-rls-design.md):
// migration 034's shared, read-only System catalogue. Runs as auth_app (SET
// ROLE) with every call scoped to a fresh tenant X via WithTenant -- the way
// TenantScope scopes JWT requests -- and proves that:
//   - effective permissions and roles still include System-tenant rows
//     (without 034 they vanish and RBAC denies everything);
//   - another tenant's roles stay invisible;
//   - the catalogue cannot be changed from tenant X.
//
// Run with:
//
//	TEST_DATABASE_URL=... go test -tags=integration ./internal/store/... -run TestSharedCatalogue -v
package store

import (
	"context"
	"testing"

	"github.com/google/uuid"
)

func TestSharedCatalogueReadableNotWritable(t *testing.T) {
	ctx := context.Background()
	owner := resolveTestPool(t)
	tenantX := seedTenant(ctx, t, owner)
	tenantY := seedTenant(ctx, t, owner)
	user := seedUser(ctx, t, owner, tenantX, "catalogue-x", "active", false)

	seedID := func(sql string, args ...any) uuid.UUID {
		t.Helper()
		var id uuid.UUID
		if err := owner.QueryRow(ctx, sql, args...).Scan(&id); err != nil {
			t.Fatalf("seed: %v", err)
		}
		return id
	}
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := owner.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	system := uuid.Nil
	// Catalogue rows in the System tenant (as migration 004 seeds them).
	sysPerm := seedID(`INSERT INTO permissions (tenant_id, resource_type, action, name)
		VALUES ($1, $2, 'read', $3) RETURNING id`, system, "cat-"+uuid.NewString()[:8], "cat:read:"+uuid.NewString()[:8])
	sysAdminPerm := seedID(`INSERT INTO permissions (tenant_id, resource_type, action, name)
		VALUES ($1, $2, 'manage', $3) RETURNING id`, system, "cat-"+uuid.NewString()[:8], "cat:manage:"+uuid.NewString()[:8])
	sysRole := seedID(`INSERT INTO roles (tenant_id, name, is_system) VALUES ($1, $2, true) RETURNING id`,
		system, "catalogue-admin-"+uuid.NewString()[:8])
	exec(`INSERT INTO role_permissions (role_id, permission_id) VALUES ($1, $2)`, sysRole, sysAdminPerm)
	// Tenant X's own role, pointing at a System permission.
	xRole := seedID(`INSERT INTO roles (tenant_id, name) VALUES ($1, 'catalogue-user') RETURNING id`, tenantX)
	exec(`INSERT INTO role_permissions (role_id, permission_id) VALUES ($1, $2)`, xRole, sysPerm)
	exec(`INSERT INTO user_roles (user_id, role_id) VALUES ($1, $2), ($1, $3)`, user, xRole, sysRole)
	// Tenant Y's role must stay invisible to X.
	yRole := seedID(`INSERT INTO roles (tenant_id, name) VALUES ($1, 'catalogue-other') RETURNING id`, tenantY)

	app := authAppPool(t)
	inX := WithTenant(ctx, tenantX)

	perms, err := NewPermissionStore(app).GetUserPermissions(inX, user)
	if err != nil {
		t.Fatalf("GetUserPermissions scoped to X: %v", err)
	}
	gotPerm := map[uuid.UUID]bool{}
	for _, p := range perms {
		gotPerm[p.ID] = true
	}
	if !gotPerm[sysPerm] {
		t.Error("scoped to X: a System permission granted through X's own role is missing")
	}
	if !gotPerm[sysAdminPerm] {
		t.Error("scoped to X: a System permission granted through a System role is missing")
	}

	roles, err := NewRoleStore(app).GetByUser(inX, user)
	if err != nil {
		t.Fatalf("GetByUser scoped to X: %v", err)
	}
	gotRole := map[uuid.UUID]bool{}
	for _, r := range roles {
		gotRole[r.ID] = true
	}
	if !gotRole[xRole] || !gotRole[sysRole] {
		t.Errorf("scoped to X: roles %v, want X's role and the System role", roles)
	}

	var visible bool
	if err := app.QueryRow(inX, `SELECT EXISTS (SELECT 1 FROM roles WHERE id = $1)`, yRole).Scan(&visible); err != nil {
		t.Fatalf("read other tenant's role: %v", err)
	}
	if visible {
		t.Error("scoped to X: tenant Y's role is visible")
	}

	// Read-only: no change to the catalogue from tenant X.
	for _, w := range []struct {
		name string
		sql  string
		args []any
	}{
		{"update System permission", `UPDATE permissions SET description = 'tampered' WHERE id = $1`, []any{sysPerm}},
		{"delete System permission", `DELETE FROM permissions WHERE id = $1`, []any{sysPerm}},
		{"update System role", `UPDATE roles SET description = 'tampered' WHERE id = $1`, []any{sysRole}},
		{"unlink System role permission", `DELETE FROM role_permissions WHERE role_id = $1`, []any{sysRole}},
	} {
		tag, err := app.Exec(inX, w.sql, w.args...)
		if err != nil {
			t.Errorf("%s: %v (want 0 rows affected, not an error)", w.name, err)
			continue
		}
		if tag.RowsAffected() != 0 {
			t.Errorf("%s from tenant X affected %d rows, want 0", w.name, tag.RowsAffected())
		}
	}
	if _, err := app.Exec(inX, `INSERT INTO permissions (tenant_id, resource_type, action, name)
		VALUES ($1, 'forged', 'x', 'forged:x')`, system); err == nil {
		t.Error("tenant X inserted a System-tenant permission")
	}
}
