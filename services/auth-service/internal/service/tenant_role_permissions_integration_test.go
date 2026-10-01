//go:build integration

// POST /v1/tenant/roles used to drop the request's permissions, so a tenant
// admin could create permissions and roles but never connect them (found by
// unit 51's in-cluster test, 2026-10-01). Runs as the runtime role auth_app
// through the production tenant-scoping middleware, like a real request.
//
// Run with:
//
//	TEST_DATABASE_URL=... TEST_APP_DATABASE_URL=... TEST_REDIS_ADDR=... go test -tags=integration ./internal/service/... -run TestTenantCreateRole -v
package service_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/auth"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/handler"
	authmw "github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/service"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

type tenantRoleEnv struct {
	*rbacGenEnv
	router *chi.Mux
}

func newTenantRoleEnv(t *testing.T) *tenantRoleEnv {
	t.Helper()
	e := newRBACGenEnv(t)
	userStore := store.NewUserStore(e.app)
	auditStore := store.NewAuditStore(e.app)
	auditSvc := service.NewAuditService(auditStore, "test-tenant-role-hmac-key")
	h := handler.NewTenantAdminHandler(service.NewUserService(userStore, e.roles, e.perms), e.roles, e.groups, e.perms,
		auditStore, store.NewTenantSettingsStore(e.app), auditSvc, nil)
	r := chi.NewRouter()
	r.Route("/v1/tenant", func(r chi.Router) {
		r.Use(withFakeAdminClaims(&auth.UserClaims{UserID: uuid.NewString(), TenantID: e.tenantID.String(), Roles: []string{"tenant-admin"}}))
		r.Use(authmw.TenantScope(store.WithTenant))
		r.Post("/roles", h.CreateRole)
	})
	return &tenantRoleEnv{rbacGenEnv: e, router: r}
}

func (e *tenantRoleEnv) createRole(t *testing.T, name string, perms []uuid.UUID) *httptest.ResponseRecorder {
	t.Helper()
	body, _ := json.Marshal(model.CreateRoleRequest{Name: name, Permissions: perms})
	req := httptest.NewRequest(http.MethodPost, "/v1/tenant/roles", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	e.router.ServeHTTP(rec, req)
	return rec
}

func (e *tenantRoleEnv) permission(t *testing.T, ctx context.Context, tenantID uuid.UUID, resource string) *model.Permission {
	t.Helper()
	p, err := e.perms.Create(ctx, tenantID, &model.CreatePermissionRequest{ResourceType: resource, Action: "read", Name: resource + ":read"})
	if err != nil {
		t.Fatalf("create permission: %v", err)
	}
	return p
}

func (e *tenantRoleEnv) roleCount(t *testing.T, name string) int {
	t.Helper()
	var n int
	if err := e.seed.QueryRow(context.Background(), `SELECT count(*) FROM roles WHERE name = $1`, name).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestTenantCreateRole_AttachesOwnTenantPermissionsAndTheyTakeEffect(t *testing.T) {
	e := newTenantRoleEnv(t)
	resource := "trp-" + uuid.NewString()[:8]
	p := e.permission(t, e.ctx, e.tenantID, resource)

	rec := e.createRole(t, resource+"-role", []uuid.UUID{p.ID, p.ID}) // a duplicate is collapsed
	if rec.Code != http.StatusCreated {
		t.Fatalf("CreateRole = %d %s, want 201", rec.Code, rec.Body.String())
	}
	var role model.Role
	if err := json.Unmarshal(rec.Body.Bytes(), &role); err != nil {
		t.Fatal(err)
	}
	var links int
	if err := e.seed.QueryRow(context.Background(), `SELECT count(*) FROM role_permissions WHERE role_id = $1`, role.ID).Scan(&links); err != nil {
		t.Fatal(err)
	}
	if links != 1 {
		t.Fatalf("role has %d permission links, want 1", links)
	}

	// And it really grants: a user given the role is allowed.
	userID := e.user(t)
	if err := e.roles.AssignToUser(e.ctx, userID, role.ID); err != nil {
		t.Fatalf("assign role: %v", err)
	}
	if !e.allowed(t, userID, resource) {
		t.Fatal("a user holding the new role is not allowed its permission")
	}
}

func TestTenantCreateRole_RefusesPermissionsOutsideTheTenantAndWritesNothing(t *testing.T) {
	e := newTenantRoleEnv(t)
	own := e.permission(t, e.ctx, e.tenantID, "trp-own-"+uuid.NewString()[:8])

	otherTenant := uuid.New()
	if _, err := e.seed.Exec(context.Background(), `INSERT INTO tenants (id, name, slug) VALUES ($1, 'other', $2)`, otherTenant, "trp-other-"+otherTenant.String()[:8]); err != nil {
		t.Fatal(err)
	}
	foreign := e.permission(t, store.WithTenant(context.Background(), otherTenant), otherTenant, "trp-foreign-"+uuid.NewString()[:8])

	cases := []struct {
		name  string
		perms []uuid.UUID
	}{
		{"another tenant's permission", []uuid.UUID{foreign.ID}},
		{"a permission that does not exist", []uuid.UUID{uuid.New()}},
		{"own then foreign: nothing written", []uuid.UUID{own.ID, foreign.ID}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			name := "trp-refused-" + uuid.NewString()[:8]
			rec := e.createRole(t, name, c.perms)
			if rec.Code != http.StatusUnprocessableEntity {
				t.Fatalf("CreateRole = %d %s, want 422", rec.Code, rec.Body.String())
			}
			if n := e.roleCount(t, name); n != 0 {
				t.Fatalf("%d role(s) created despite the refusal", n)
			}
		})
	}

	// Not-found and another tenant's permission are indistinguishable.
	a := e.createRole(t, "trp-a-"+uuid.NewString()[:8], []uuid.UUID{foreign.ID})
	b := e.createRole(t, "trp-b-"+uuid.NewString()[:8], []uuid.UUID{uuid.New()})
	var pa, pb map[string]any
	_ = json.Unmarshal(a.Body.Bytes(), &pa)
	_ = json.Unmarshal(b.Body.Bytes(), &pb)
	if pa["type"] != pb["type"] || a.Code != b.Code {
		t.Fatalf("foreign (%d %v) and missing (%d %v) permissions are distinguishable", a.Code, pa["type"], b.Code, pb["type"])
	}
}

func TestTenantCreateRole_BoundsAndBackwardCompatibility(t *testing.T) {
	e := newTenantRoleEnv(t)
	many := make([]uuid.UUID, 101)
	for i := range many {
		many[i] = uuid.New()
	}
	if rec := e.createRole(t, "trp-many-"+uuid.NewString()[:8], many); rec.Code != http.StatusBadRequest {
		t.Fatalf("101 permissions: CreateRole = %d, want 400", rec.Code)
	}
	if rec := e.createRole(t, "trp-none-"+uuid.NewString()[:8], nil); rec.Code != http.StatusCreated {
		t.Fatalf("no permissions: CreateRole = %d %s, want 201", rec.Code, rec.Body.String())
	}
}

// A deny permission (granted = false) is attached like any other, and a user
// holding the role gets an explicit deny, not merely "no matching permission".
func TestTenantCreateRole_AttachedDenyPermissionIsAnExplicitDeny(t *testing.T) {
	e := newTenantRoleEnv(t)
	resource := "trp-deny-" + uuid.NewString()[:8]
	p := e.permission(t, e.ctx, e.tenantID, resource)
	// No API sets granted = false; the seed (superuser) connection does it here.
	if _, err := e.seed.Exec(context.Background(), `UPDATE permissions SET granted = false WHERE id = $1`, p.ID); err != nil {
		t.Fatal(err)
	}
	rec := e.createRole(t, resource+"-role", []uuid.UUID{p.ID})
	if rec.Code != http.StatusCreated {
		t.Fatalf("CreateRole = %d %s, want 201", rec.Code, rec.Body.String())
	}
	var role model.Role
	if err := json.Unmarshal(rec.Body.Bytes(), &role); err != nil {
		t.Fatal(err)
	}
	userID := e.user(t)
	if err := e.roles.AssignToUser(e.ctx, userID, role.ID); err != nil {
		t.Fatalf("assign role: %v", err)
	}
	resp, err := e.rbac.Check(e.ctx, &model.RBACCheckRequest{UserID: userID, ResourceType: resource, Action: "read"})
	if err != nil {
		t.Fatalf("rbac check: %v", err)
	}
	if resp.Allowed || resp.Reason != "explicit deny for "+resource+":read" {
		t.Fatalf("check = allowed %v, reason %q; want an explicit deny", resp.Allowed, resp.Reason)
	}
}
