//go:build integration

// AUTH-ROLE-1 protected gate tests: shared environment.
//
// Written by the independent gate-test implementer (lean operating guide
// docs/operating-guide.md Section 2A.4, ledger row O141), not by the
// builder, against the approved plan docs/evidence/auth-role-1/plan.md
// revision 3 ("Abuse cases and bypass tests", "Protected gates") and the
// items its confirm review carried to the build
// (plan-review-rev3-confirm-2026-10-26.md). The assertions follow the
// plan's text and thresholds, not the code's behaviour: a test that fails
// here is a gate the code does not meet, and must not be "fixed" by editing
// the test.
//
// It reuses the AUTH-D98 environment (d98Env): every store, service and
// handler runs on auth_app (NOSUPERUSER NOBYPASSRLS, FORCE RLS); the
// superuser pool only seeds fixtures (including legacy rows that the API
// now refuses), holds barriers and reads back. arEnv adds the routes the
// AUTH-ROLE-1 gates need, mirroring the production route groups in
// internal/router: the guards themselves (AdminGuard, TenantGuard), role and
// permission create on both paths, group role assignment, and the internal
// principal and tenant-admin endpoints behind ServiceAPIKey.
package service_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/handler"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

const (
	arInternalKey = "test-auth-role1-internal-key"
	// arProbe answers 200 behind a guard, so a test sees the guard alone.
	arAdminProbe  = "/v1/admin/ar-probe"
	arTenantProbe = "/v1/ar-tenant-probe"
)

// arPlatformScopeNames are the role names the plan calls platform scope
// names (R1, R2), as they would be stored by a legacy row: the issued scope
// prefixes except "user", spelled with case, white space, ':' and a
// fullwidth letter.
var arPlatformScopeNames = []string{
	"admin", "Admin ", "admin:x", "admin:*", "service", "processing-authorization",
	"\uff41dmin", // fullwidth "\uff41dmin"
}

type arEnv struct {
	*d98Env
	perms *store.PermissionStore
	r     chi.Router
}

func newAREnv(t *testing.T) *arEnv {
	t.Helper()
	a := &arEnv{d98Env: newD98Env(t)}
	a.perms = store.NewPermissionStore(a.app)
	a.r = a.buildARRouter()
	return a
}

func (a *arEnv) sub(t *testing.T) *arEnv {
	c := *a
	c.d98Env = a.d98Env.sub(t)
	return &c
}

func (a *arEnv) buildARRouter() chi.Router {
	e := a.d98Env
	tenantAdmin := handler.NewTenantAdminHandler(e.userSvc, e.roles, e.groups, a.perms,
		store.NewAuditStore(e.seed), store.NewTenantSettingsStore(e.app), e.audit, e.life)
	adminUser := handler.NewAdminUserHandler(e.userSvc, e.audit, e.roles, e.life)
	adminRole := handler.NewAdminRoleHandler(e.roles, a.perms)
	adminPerm := handler.NewAdminPermissionHandler(a.perms)
	adminGroup := handler.NewAdminGroupHandler(e.groups, e.userSvc)
	internal := handler.NewInternalServiceHandler(e.userSvc, e.roles, store.NewDepartmentStore(e.app), e.groups)
	ok := func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }

	r := chi.NewRouter()
	r.Route("/v1", func(r chi.Router) {
		r.Use(middleware.JWTValidation(e.jwtSvc))
		r.With(middleware.TenantGuard).Get(arTenantProbe[len("/v1"):], ok)
		r.Group(func(r chi.Router) {
			r.Use(middleware.TenantAdminGuard)
			r.Use(middleware.TenantScope(store.WithTenant))
			r.Post("/tenant/roles", tenantAdmin.CreateRole)
			r.Put("/tenant/roles/{id}", tenantAdmin.UpdateRole)
			r.Delete("/tenant/roles/{id}", tenantAdmin.DeleteRole)
			r.Post("/tenant/permissions", tenantAdmin.CreatePermission)
		})
		r.Group(func(r chi.Router) {
			r.Use(middleware.AdminGuard)
			r.Get(arAdminProbe[len("/v1"):], ok)
			r.Post("/admin/users/{id}/roles", adminUser.AssignRole)
			r.Post("/admin/roles", adminRole.Create)
			r.Delete("/admin/roles/{id}", adminRole.Delete)
			r.Post("/admin/permissions", adminPerm.Create)
			r.Post("/admin/groups/{id}/roles", adminGroup.AddRole)
		})
	})
	r.Route("/internal/v1", func(r chi.Router) {
		r.Use(middleware.ServiceAPIKey(arInternalKey))
		r.Get("/users/{id}/principal", internal.GetUserPrincipal)
		r.Get("/tenants/{id}/admin-user-ids", internal.ListTenantAdminUserIDs)
	})
	return r
}

// req runs one request through the AUTH-ROLE-1 router.
func (a *arEnv) req(method, path, token string, body any, headers ...string) *httptest.ResponseRecorder {
	a.t.Helper()
	var rd *bytes.Reader
	if body == nil {
		rd = bytes.NewReader(nil)
	} else {
		raw, err := json.Marshal(body)
		if err != nil {
			a.t.Fatalf("marshal body: %v", err)
		}
		rd = bytes.NewReader(raw)
	}
	r := httptest.NewRequest(method, path, rd)
	r.Header.Set("Content-Type", "application/json")
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	for i := 0; i+1 < len(headers); i += 2 {
		r.Header.Set(headers[i], headers[i+1])
	}
	rec := httptest.NewRecorder()
	a.r.ServeHTTP(rec, r)
	return rec
}

// legacyRole inserts a role row directly, as a row written before the R2
// rules (or by raw SQL) would exist. A system-tenant row is removed when
// the test ends.
func (a *arEnv) legacyRole(tenant uuid.UUID, name string, isSystem bool) uuid.UUID {
	a.t.Helper()
	var id uuid.UUID
	if err := a.seed.QueryRow(context.Background(),
		`INSERT INTO roles (tenant_id, name, description, is_system) VALUES ($1, $2, 'AUTH-ROLE-1 gate fixture', $3) RETURNING id`,
		tenant, name, isSystem).Scan(&id); err != nil {
		a.t.Fatalf("seed legacy role %q: %v", name, err)
	}
	if tenant == systemTenantID {
		a.t.Cleanup(func() { _, _ = a.seed.Exec(context.Background(), `DELETE FROM roles WHERE id = $1`, id) })
	}
	return id
}

// legacyPermission inserts a permission row directly (R2's field rules now
// refuse many of these on create) and attaches it to role.
func (a *arEnv) legacyPermission(tenant, role uuid.UUID, resourceType, action string) uuid.UUID {
	a.t.Helper()
	var id uuid.UUID
	if err := a.seed.QueryRow(context.Background(),
		`INSERT INTO permissions (tenant_id, resource_type, action, name) VALUES ($1, $2, $3, $4) RETURNING id`,
		tenant, resourceType, action, "ar-legacy-"+uuid.NewString()[:8]).Scan(&id); err != nil {
		a.t.Fatalf("seed legacy permission %q/%q: %v", resourceType, action, err)
	}
	a.exec(`INSERT INTO role_permissions (role_id, permission_id) VALUES ($1, $2)`, role, id)
	return id
}

func (a *arEnv) roleRow(id uuid.UUID) (name string, exists bool) {
	a.t.Helper()
	err := a.seed.QueryRow(context.Background(), `SELECT name FROM roles WHERE id = $1`, id).Scan(&name)
	return name, err == nil
}

func (a *arEnv) countRolesNamed(tenant uuid.UUID, name string) int {
	a.t.Helper()
	var n int
	if err := a.seed.QueryRow(context.Background(),
		`SELECT count(*) FROM roles WHERE tenant_id = $1 AND name = $2`, tenant, name).Scan(&n); err != nil {
		a.t.Fatalf("count roles: %v", err)
	}
	return n
}

func (a *arEnv) countPermissions(tenant uuid.UUID, resourceType, action string) int {
	a.t.Helper()
	var n int
	if err := a.seed.QueryRow(context.Background(),
		`SELECT count(*) FROM permissions WHERE tenant_id = $1 AND resource_type = $2 AND action = $3`,
		tenant, resourceType, action).Scan(&n); err != nil {
		a.t.Fatalf("count permissions: %v", err)
	}
	return n
}

// claimsOf verifies a token and returns its claims.
func (a *arEnv) claimsOf(token string) (scopes, roles []string) {
	a.t.Helper()
	c, err := a.jwtSvc.ValidateToken(context.Background(), token)
	if err != nil {
		a.t.Fatalf("token does not validate: %v", err)
	}
	return c.Scopes, c.Roles
}

// impersonate mints an impersonation token for target, as the admin
// impersonation start does, under platform scope.
func (a *arEnv) impersonate(actor, target uuid.UUID) string {
	a.t.Helper()
	pair, _, err := a.tokens.GenerateImpersonationTokenPair(store.WithPlatformScope(context.Background()),
		actor, target, uuid.New(), time.Now().Add(10*time.Minute))
	if err != nil {
		a.t.Fatalf("GenerateImpersonationTokenPair: %v", err)
	}
	return pair.AccessToken
}

func (a *arEnv) internalGet(path string) *httptest.ResponseRecorder {
	a.t.Helper()
	return a.req(http.MethodGet, path, "", nil, "X-Internal-API-Key", arInternalKey)
}

// principalRoles returns the principal endpoint's roles for user.
func (a *arEnv) principalRoles(user uuid.UUID) []string {
	a.t.Helper()
	rec := a.internalGet("/internal/v1/users/" + user.String() + "/principal")
	if rec.Code != http.StatusOK {
		a.t.Fatalf("principal: status %d body %s", rec.Code, rec.Body.String())
	}
	var body struct {
		Roles []string `json:"roles"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		a.t.Fatalf("decode principal: %v", err)
	}
	return body.Roles
}

// newGroup makes a group of tenant directly.
func (a *arEnv) newGroup(tenant uuid.UUID) uuid.UUID {
	a.t.Helper()
	var id uuid.UUID
	if err := a.seed.QueryRow(context.Background(),
		`INSERT INTO groups (tenant_id, name) VALUES ($1, $2) RETURNING id`, tenant, "ar-group-"+uuid.NewString()).Scan(&id); err != nil {
		a.t.Fatalf("seed group: %v", err)
	}
	return id
}

func (a *arEnv) groupHolds(group, role uuid.UUID) bool {
	a.t.Helper()
	var held bool
	if err := a.seed.QueryRow(context.Background(),
		`SELECT EXISTS (SELECT 1 FROM group_roles WHERE group_id = $1 AND role_id = $2)`, group, role).Scan(&held); err != nil {
		a.t.Fatalf("read group_roles: %v", err)
	}
	return held
}

// hasAdminScope reports whether any scope is, or starts like, a platform
// admin scope.
func hasAdminScope(scopes []string) bool {
	for _, s := range scopes {
		if strings.HasPrefix(strings.ToLower(strings.TrimSpace(s)), "admin") {
			return true
		}
	}
	return false
}

func is2xx(code int) bool { return code/100 == 2 }
