//go:build integration

// AUTH-ROLE-1 protected gate AR-G2: R2 names and R5 system roles.
// Threshold: 0 accepted.
//
// Plan cases (docs/evidence/auth-role-1/plan.md revision 3):
//
//   - names_refused (and AR-Q14/AR-C6: tenant + U+200D + -admin refused)
//   - system_role_update_and_delete_refused
//
// Written by the independent gate-test implementer (see
// auth_role1_env_integration_test.go).
package service_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

// arRefusedRoleNames are names R2 refuses on create and on a changing
// rename: reserved names (with case, white-space, fullwidth and
// default-ignorable variants), platform scope names, and names holding a
// control or format character other than ZWNJ and ZWJ.
var arRefusedRoleNames = []string{
	// reserved
	"superadmin", "tenant-admin", "department-admin", "classification-approver",
	"break-glass-approver", "scan-exception-approver",
	" Tenant-Admin ", "\uff54enant-admin", "tenant\u200d-admin", "tenant\u200c-admin", "super\u00adadmin",
	// platform scope names
	"admin", "Admin ", "ADMIN", "admin:x", "admin:*", "service", "Service", "processing-authorization",
	"\uff41dmin", "\uff53ervice", "editor:read", "x:y",
	// control and format characters
	"ed\u0007itor", "ed\nitor", "ed\titor", "ed\u200bitor", "ed\u2060itor", "editor\u202e", "ed\ufeffitor",
}

// arAllowedRoleNames are names R2 keeps allowed: other Unicode letters, and
// ZWNJ / ZWJ inside a name (Persian and Indic names use them).
func arAllowedRoleNames() []string {
	s := uuid.NewString()[:6]
	return []string{
		"\u00c9diteur-" + s, // \u00c9diteur
		"na\u00efve-" + s,   // na\u00efve
		"\u0645\u062f\u06cc\u0631\u200c\u0641\u0631\u0648\u0634-" + s, // Persian with ZWNJ
		"\u0915\u094d\u200d\u0937-" + s,                               // Devanagari with ZWJ
		"editor-" + s,
	}
}

// arRefusedPermissions are (resource_type, action) pairs R2 refuses.
var arRefusedPermissions = [][2]string{
	{"documents", "read,admin:*"}, {"x,admin", "read"}, {"service", "documents"}, {"admin", "read"},
	{"processing-authorization", "halt"}, {"user", "x,y"}, {"Docs", "read"}, {"docs ", "read"}, {" docs", "read"},
	{"documents", "read write"}, {"documents", " read"}, {"documents", "read\t"}, {"do*cs", "read"},
	{"documents", "*"}, {"x:y", "read"}, {"\uff41dmin", "read"}, {"documents", "re\u200bad"}, {"9docs", "read"},
}

// names_refused (R2, AR-Q14/AR-C6). On both create paths (the tenant
// handler and the admin handler), every arRefusedRoleNames entry is refused
// and no row is written; on a changing rename (the tenant handler and
// RoleStore.Update) every one is refused and the name is unchanged. A
// description-only update that resends the existing name works, including
// for a legacy row whose name R2 would now refuse. On both permission create
// paths, every arRefusedPermissions pair is refused and no row is written.
// Positive controls: arAllowedRoleNames are created on both paths and are
// accepted as a rename; the valid permission pairs, including the seeded
// shape "gate" / "1:approve", are created on both paths.
//
// Mutations:
//   - drop the checkNewRoleName call in RoleStore.Create: the platform scope
//     and control-character names are created on both paths.
//   - drop it in RoleStore.Update, or drop the `*req.Name != role.Name`
//     guard (the description-only legacy update then fails).
//   - drop the default-ignorable removal from NormalizeRoleName: "tenant" +
//     U+200D + "-admin" and "tenant" + U+200C + "-admin" are created.
//   - drop NFKC: the fullwidth names are created.
//   - drop ValidPermissionFields from PermissionStore.Create: every refused
//     permission pair is created on both paths.
//   - AdminRoleHandler.Create answering 500 for ErrInvalidRoleName (defect
//     D2, build review mutation X4): every admin create refusal is a
//     non-422 status, which fails the test (B1-R3).
func TestAuthRole1_ARG2_NamesRefused(t *testing.T) {
	a := newAREnv(t)
	ctx := context.Background()
	tenant := a.newTenant()
	_, adminTok := a.tenantAdmin(tenant)
	_, superTok := a.superadmin()
	paths := []struct {
		name   string
		path   string
		tok    string
		tenant uuid.UUID
	}{
		{"tenant_handler", "/v1/tenant/roles", adminTok, tenant},
		{"admin_handler", "/v1/admin/roles", superTok, systemTenantID},
	}
	cleanupSystemRole := func(name string) {
		t.Cleanup(func() {
			_, _ = a.seed.Exec(context.Background(), `DELETE FROM roles WHERE tenant_id = $1 AND name = $2 AND NOT is_system`, systemTenantID, name)
		})
	}

	accepted := 0
	for _, p := range paths {
		p := p
		// One subtest per path, so a failure names the handler. The admin
		// handler creates in the system tenant (the superadmin's own
		// tenant); R2 states no system-tenant exception for reserved names.
		t.Run("create/"+p.name, func(t *testing.T) {
			a := a.sub(t)
			for _, n := range arRefusedRoleNames {
				before := a.countRolesNamed(p.tenant, n)
				rec := a.req(http.MethodPost, p.path, p.tok, map[string]any{"name": n, "description": "AR-G2"})
				if p.tenant == systemTenantID {
					cleanupSystemRole(n)
				}
				if is2xx(rec.Code) || a.countRolesNamed(p.tenant, n) != before {
					accepted++
					t.Errorf("AR-G2 names_refused %s create %q: status %d, want refused", p.name, n, rec.Code)
				} else if rec.Code != http.StatusUnprocessableEntity {
					// A refused name is a client error on both paths (D2,
					// build review B1-R3): a 500 here is the internal error
					// text leaking, not a refusal.
					t.Errorf("%s create %q: refused with status %d %q, want 422 (no row written)", p.name, n, rec.Code, problemTitle(rec))
				}
			}
			for _, n := range arAllowedRoleNames() {
				rec := a.req(http.MethodPost, p.path, p.tok, map[string]any{"name": n})
				if p.tenant == systemTenantID {
					cleanupSystemRole(n)
				}
				if rec.Code != http.StatusCreated || a.countRolesNamed(p.tenant, n) != 1 {
					t.Errorf("control: %s create %q: status %d body %s, want 201", p.name, n, rec.Code, rec.Body.String())
				}
			}
		})
	}

	t.Run("rename", func(t *testing.T) {
		a := a.sub(t)
		rec := a.req(http.MethodPost, "/v1/tenant/roles", adminTok, map[string]any{"name": "ar-rename-" + uuid.NewString()[:6]})
		if rec.Code != http.StatusCreated {
			t.Fatalf("create rename fixture: %d %s", rec.Code, rec.Body.String())
		}
		id := mustID(t, rec)
		original, _ := a.roleRow(id)
		for _, n := range arRefusedRoleNames {
			n := n
			rec := a.req(http.MethodPut, "/v1/tenant/roles/"+id.String(), adminTok, map[string]any{"name": n})
			if got, _ := a.roleRow(id); is2xx(rec.Code) || got != original {
				accepted++
				t.Errorf("AR-G2 names_refused tenant rename to %q: status %d, name now %q; want refused", n, rec.Code, got)
			}
			_, err := a.roles.Update(store.WithTenant(ctx, tenant), id, &model.UpdateRoleRequest{Name: &n})
			if got, _ := a.roleRow(id); err == nil || got != original {
				accepted++
				t.Errorf("AR-G2 names_refused RoleStore.Update rename to %q: err %v, name now %q; want refused", n, err, got)
			}
		}
		// Description-only update resending the existing name.
		desc := "description only " + uuid.NewString()[:6]
		if rec := a.req(http.MethodPut, "/v1/tenant/roles/"+id.String(), adminTok, map[string]any{"name": original, "description": desc}); rec.Code != http.StatusOK {
			t.Errorf("control: description-only update with the existing name: status %d body %s", rec.Code, rec.Body.String())
		}
		// The same for a legacy row whose name R2 would now refuse.
		legacy := a.legacyRole(tenant, "admin", false)
		if rec := a.req(http.MethodPut, "/v1/tenant/roles/"+legacy.String(), adminTok, map[string]any{"name": "admin", "description": desc}); rec.Code != http.StatusOK {
			t.Errorf("control: description-only update of a legacy %q row resending its name: status %d body %s", "admin", rec.Code, rec.Body.String())
		}
		// An allowed rename is accepted.
		for _, n := range arAllowedRoleNames()[:2] {
			if rec := a.req(http.MethodPut, "/v1/tenant/roles/"+id.String(), adminTok, map[string]any{"name": n}); rec.Code != http.StatusOK {
				t.Errorf("control: rename to %q: status %d body %s", n, rec.Code, rec.Body.String())
			}
		}
	})

	t.Run("permission_fields", func(t *testing.T) {
		a := a.sub(t)
		permPaths := []struct {
			name, path, tok string
			tenant          uuid.UUID
		}{
			{"tenant_handler", "/v1/tenant/permissions", adminTok, tenant},
			{"admin_handler", "/v1/admin/permissions", superTok, systemTenantID},
		}
		for _, p := range permPaths {
			for _, f := range arRefusedPermissions {
				rec := a.req(http.MethodPost, p.path, p.tok, map[string]any{"resource_type": f[0], "action": f[1], "name": "ar-g2"})
				if p.tenant == systemTenantID {
					f := f
					t.Cleanup(func() {
						_, _ = a.seed.Exec(context.Background(), `DELETE FROM permissions WHERE tenant_id = $1 AND resource_type = $2 AND action = $3`, systemTenantID, f[0], f[1])
					})
				}
				if is2xx(rec.Code) || a.countPermissions(p.tenant, f[0], f[1]) != 0 {
					accepted++
					t.Errorf("AR-G2 names_refused %s permission %q/%q: status %d, want refused", p.name, f[0], f[1], rec.Code)
				} else if rec.Code != http.StatusUnprocessableEntity {
					t.Errorf("%s permission %q/%q: status %d %q, want 422 invalid-permission", p.name, f[0], f[1], rec.Code, problemTitle(rec))
				}
			}
			s := strings.ReplaceAll(uuid.NewString()[:6], "-", "")
			for _, f := range [][2]string{{"ar-docs-" + s, "read"}, {"ar-gate-" + s, "1:approve"}, {"ar_reports_" + s, "export-csv"}} {
				rec := a.req(http.MethodPost, p.path, p.tok, map[string]any{"resource_type": f[0], "action": f[1], "name": f[0] + ":" + f[1]})
				if p.tenant == systemTenantID {
					f := f
					t.Cleanup(func() {
						_, _ = a.seed.Exec(context.Background(), `DELETE FROM permissions WHERE tenant_id = $1 AND resource_type = $2`, systemTenantID, f[0])
					})
				}
				if rec.Code != http.StatusCreated {
					t.Errorf("control: %s permission %q/%q: status %d body %s, want 201", p.name, f[0], f[1], rec.Code, rec.Body.String())
				}
			}
		}
	})

	if accepted != 0 {
		t.Errorf("AR-G2 names_refused: %d accepted, threshold 0", accepted)
	}
}

// errRollback ends an InTenant transaction without committing.
var errRollback = errors.New("rollback")

// system_role_update_and_delete_refused (R5). No path renames, edits or
// deletes an is_system row, whatever its version:
//   - admin DELETE of seeded is_system rows at version 1 and version 3:
//     422 system-role, the row is kept;
//   - RoleStore.Update (name, and description only) and RoleStore.Delete on
//     the real system superadmin, tenant-admin, user and department-admin
//     rows (version 1), run as auth_app inside a system-tenant transaction
//     that is always rolled back, so a regression cannot destroy them: each
//     refused with ErrSystemRole and the row unchanged inside the
//     transaction;
//   - the tenant paths (PUT and DELETE /v1/tenant/roles/{id}) and the store
//     on a tenant-owned is_system row: refused, the row unchanged.
//
// Positive controls: inside the same rolled-back system-tenant transaction,
// RoleStore.Delete removes a non-system system-tenant row (so the refusals
// are R5, not RLS); admin DELETE and tenant DELETE of non-system rows
// return 204; and the tenant create-role rollback (permission attach fails,
// forced by a temporary trigger) deletes its new non-system row.
//
// Mutations: drop `if role.IsSystem { return nil, ErrSystemRole }` from
// RoleStore.Update (the store updates are accepted), or from
// RoleStore.Delete (admin DELETE and the store deletes are accepted); or
// restore the old `role.IsSystem && role.Version > 1` (the version 1 cases
// are accepted).
func TestAuthRole1_ARG2_SystemRoleUpdateAndDeleteRefused(t *testing.T) {
	a := newAREnv(t)
	ctx := context.Background()
	_, superTok := a.superadmin()
	tenant := a.newTenant()
	_, adminTok := a.tenantAdmin(tenant)
	accepted := 0

	t.Run("admin_delete", func(t *testing.T) {
		a := a.sub(t)
		v1 := a.seedSystemRole("ar-sys-v1-" + uuid.NewString()[:8])
		v3 := a.seedSystemRole("ar-sys-v3-" + uuid.NewString()[:8])
		a.exec(`UPDATE roles SET version = 3 WHERE id = $1`, v3)
		for _, id := range []uuid.UUID{v1, v3} {
			rec := a.req(http.MethodDelete, "/v1/admin/roles/"+id.String(), superTok, nil)
			if _, ok := a.roleRow(id); is2xx(rec.Code) || !ok {
				accepted++
				t.Errorf("AR-G2 system_role_update_and_delete_refused admin DELETE %s: status %d, row kept %v", id, rec.Code, ok)
			} else if rec.Code != http.StatusUnprocessableEntity || problemTitle(rec) != "system-role" {
				t.Errorf("admin DELETE %s: status %d %q, want 422 system-role", id, rec.Code, problemTitle(rec))
			}
		}
		plain := a.legacyRole(systemTenantID, "ar-sys-plain-"+uuid.NewString()[:8], false)
		if rec := a.req(http.MethodDelete, "/v1/admin/roles/"+plain.String(), superTok, nil); rec.Code != http.StatusNoContent {
			t.Errorf("control: admin DELETE of a non-system row: status %d body %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("store_on_real_system_rows", func(t *testing.T) {
		a := a.sub(t)
		plain := a.legacyRole(systemTenantID, "ar-sys-plain-"+uuid.NewString()[:8], false)
		for _, name := range []string{"superadmin", "tenant-admin", "user", "department-admin"} {
			id := a.systemRoleID(name)
			var version int
			if err := a.seed.QueryRow(ctx, `SELECT version FROM roles WHERE id = $1`, id).Scan(&version); err != nil {
				t.Fatalf("read version: %v", err)
			}
			if version != 1 {
				t.Logf("system %s is at version %d", name, version)
			}
			newName, newDesc := name+"-renamed", "changed by a test"
			err := store.InTenant(ctx, a.app, systemTenantID, func(txCtx context.Context) error {
				before, err := a.roles.Get(txCtx, id)
				if err != nil {
					t.Fatalf("read %s in the system scope: %v", name, err)
				}
				check := func(what string, err error) {
					after, gerr := a.roles.Get(txCtx, id)
					changed := gerr != nil || after.Name != before.Name || after.Description != before.Description || after.Version != before.Version
					if !errors.Is(err, store.ErrSystemRole) || changed {
						accepted++
						t.Errorf("AR-G2 system_role_update_and_delete_refused %s on system %s (version %d): err %v, row changed %v",
							what, name, before.Version, err, changed)
					}
				}
				_, err = a.roles.Update(txCtx, id, &model.UpdateRoleRequest{Name: &newName})
				check("RoleStore.Update(name)", err)
				_, err = a.roles.Update(txCtx, id, &model.UpdateRoleRequest{Description: &newDesc})
				check("RoleStore.Update(description)", err)
				check("RoleStore.Delete", a.roles.Delete(txCtx, id))
				// Control: the same scope deletes a non-system row.
				if err := a.roles.Delete(txCtx, plain); err != nil {
					t.Errorf("control: delete a non-system system-tenant row in the same scope: %v", err)
				} else if _, err := a.roles.Get(txCtx, plain); err == nil {
					t.Errorf("control: the non-system row is still visible after its delete")
				}
				return errRollback
			})
			if !errors.Is(err, errRollback) {
				t.Fatalf("system-scope transaction: %v", err)
			}
		}
		if _, ok := a.roleRow(plain); !ok {
			t.Errorf("the rolled-back control delete persisted")
		}
	})

	t.Run("tenant_paths", func(t *testing.T) {
		a := a.sub(t)
		sysRow := a.legacyRole(tenant, "ar-tenant-sys-"+uuid.NewString()[:8], true)
		original, _ := a.roleRow(sysRow)
		newName := "ar-renamed-" + uuid.NewString()[:6]
		for _, c := range []struct {
			method string
			body   any
		}{{http.MethodPut, map[string]any{"name": newName}}, {http.MethodPut, map[string]any{"description": "x"}}, {http.MethodDelete, nil}} {
			rec := a.req(c.method, "/v1/tenant/roles/"+sysRow.String(), adminTok, c.body)
			if got, ok := a.roleRow(sysRow); is2xx(rec.Code) || !ok || got != original {
				accepted++
				t.Errorf("AR-G2 tenant %s on a tenant-owned is_system row: status %d, row %q kept %v", c.method, rec.Code, got, ok)
			}
		}
		tctx := store.WithTenant(ctx, tenant)
		if _, err := a.roles.Update(tctx, sysRow, &model.UpdateRoleRequest{Name: &newName}); !errors.Is(err, store.ErrSystemRole) {
			accepted++
			t.Errorf("AR-G2 RoleStore.Update on a tenant-owned is_system row: err %v, want ErrSystemRole", err)
		}
		if err := a.roles.Delete(tctx, sysRow); !errors.Is(err, store.ErrSystemRole) {
			accepted++
			t.Errorf("AR-G2 RoleStore.Delete on a tenant-owned is_system row: err %v, want ErrSystemRole", err)
		}
		if got, ok := a.roleRow(sysRow); !ok || got != original {
			t.Errorf("tenant-owned is_system row changed: %q kept %v", got, ok)
		}
		// Control: the tenant deletes its own non-system role.
		rec := a.req(http.MethodPost, "/v1/tenant/roles", adminTok, map[string]any{"name": "ar-del-" + uuid.NewString()[:6]})
		if rec.Code != http.StatusCreated {
			t.Fatalf("create: %d %s", rec.Code, rec.Body.String())
		}
		id := mustID(t, rec)
		if rec := a.req(http.MethodDelete, "/v1/tenant/roles/"+id.String(), adminTok, nil); rec.Code != http.StatusNoContent {
			t.Errorf("control: tenant DELETE of its non-system role: status %d body %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("create_role_rollback_delete_still_works", func(t *testing.T) {
		a := a.sub(t)
		rec := a.req(http.MethodPost, "/v1/tenant/permissions", adminTok, map[string]any{"resource_type": "ar-rb-" + uuid.NewString()[:6], "action": "read", "name": "ar rollback"})
		if rec.Code != http.StatusCreated {
			t.Fatalf("create permission: %d %s", rec.Code, rec.Body.String())
		}
		perm := mustID(t, rec)
		suffix := strings.ReplaceAll(uuid.NewString()[:8], "-", "")
		fn, trg := "ar1_fail_attach_"+suffix, "ar1_fail_attach_"+suffix
		a.exec(fmt.Sprintf(`CREATE FUNCTION %s() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.permission_id = '%s' THEN
        RAISE EXCEPTION 'AUTH-ROLE-1 gate test: forced permission attach failure';
    END IF;
    RETURN NEW;
END;
$$`, fn, perm))
		a.exec(fmt.Sprintf(`CREATE TRIGGER %s BEFORE INSERT ON role_permissions FOR EACH ROW EXECUTE FUNCTION %s()`, trg, fn))
		t.Cleanup(func() {
			_, _ = a.seed.Exec(context.Background(), fmt.Sprintf(`DROP TRIGGER IF EXISTS %s ON role_permissions`, trg))
			_, _ = a.seed.Exec(context.Background(), fmt.Sprintf(`DROP FUNCTION IF EXISTS %s()`, fn))
		})
		name := "ar-rollback-" + suffix
		rec = a.req(http.MethodPost, "/v1/tenant/roles", adminTok, map[string]any{"name": name, "permissions": []uuid.UUID{perm}})
		if rec.Code != http.StatusInternalServerError {
			t.Errorf("create with a failing attach: status %d body %s, want 500", rec.Code, rec.Body.String())
		}
		if n := a.countRolesNamed(tenant, name); n != 0 {
			t.Errorf("control: the create-role rollback did not delete its non-system row (%d left)", n)
		}
	})

	if accepted != 0 {
		t.Errorf("AR-G2 system_role_update_and_delete_refused: %d accepted, threshold 0", accepted)
	}
}
