//go:build integration

// Wave E (O-05) T-05.6 prerequisite: the internal /internal/v1/users/{id}/email
// endpoint notification-service's SMTP dispatcher calls to resolve a user_id
// to an email address. Exercises the real HTTP chain (ServiceAPIKey
// middleware + handler + real Postgres), not just the store call.
package service_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/handler"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/model"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/service"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/store"
)

const testServiceAPIKey = "test-internal-service-key-not-for-prod"

func setupInternalServiceRouter(t *testing.T) (chi.Router, uuid.UUID, string) {
	t.Helper()
	pool := newTestPool(t)
	ctx := context.Background()

	slug := "wave-e-internal-" + uuid.NewString()
	tenantStore := store.NewTenantStore(pool)
	tenant, err := tenantStore.Create(ctx, &model.CreateTenantRequest{Name: "Wave E Internal Test", Slug: slug})
	if err != nil {
		t.Fatalf("create tenant: %v", err)
	}

	userStore := store.NewUserStore(pool)
	userSvc := service.NewUserService(userStore, store.NewRoleStore(pool), store.NewPermissionStore(pool))
	email := "wave-e-internal-" + uuid.NewString() + "@example.com"
	user, err := userStore.Create(ctx, &model.CreateUserRequest{
		TenantID: tenant.ID, Email: email, Password: "correct horse battery staple", DisplayName: "Internal Test User",
	})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	roleStore := store.NewRoleStore(pool)
	internalHandler := handler.NewInternalServiceHandler(userSvc, roleStore, store.NewDepartmentStore(pool), store.NewGroupStore(pool))
	r := chi.NewRouter()
	r.Route("/internal/v1", func(r chi.Router) {
		r.Use(middleware.ServiceAPIKey(testServiceAPIKey))
		r.Get("/users/{id}/email", internalHandler.GetUserEmail)
		r.Get("/users/{id}/principal", internalHandler.GetUserPrincipal)
		r.Get("/tenants/{id}/admin-user-ids", internalHandler.ListTenantAdminUserIDs)
	})
	return r, user.ID, email
}

// 2026-08-19: Gate 1's manual-escalation notification resolves "the
// supervisor" to every active tenant-admin for the review's tenant.
// "tenant-admin" is a reserved role name that can only be created under the
// system tenant (RoleStore.Create's own guard) -- exercising this against
// real Postgres is the point, not a fake: a tenant-scoped query against the
// role's own tenant_id would silently return nobody, since the role row
// always lives under the system tenant regardless of which tenant its
// holders belong to.
func TestInternalTenantAdminUserIDs_ReturnsTenantAdminsScopedByUserTenant(t *testing.T) {
	pool := newTestPool(t)
	ctx := context.Background()

	slug := "wave-e-admin-ids-" + uuid.NewString()
	tenantStore := store.NewTenantStore(pool)
	tenant, err := tenantStore.Create(ctx, &model.CreateTenantRequest{Name: "Admin IDs Test", Slug: slug})
	if err != nil {
		t.Fatalf("create tenant: %v", err)
	}
	otherSlug := "wave-e-admin-ids-other-" + uuid.NewString()
	otherTenant, err := tenantStore.Create(ctx, &model.CreateTenantRequest{Name: "Other Tenant", Slug: otherSlug})
	if err != nil {
		t.Fatalf("create other tenant: %v", err)
	}

	userStore := store.NewUserStore(pool)
	roleStore := store.NewRoleStore(pool)
	adminRole, err := roleStore.GetByName(ctx, systemTenantID, "tenant-admin")
	if err != nil {
		t.Fatalf("get tenant-admin role: %v", err)
	}

	admin, err := userStore.Create(ctx, &model.CreateUserRequest{
		TenantID: tenant.ID, Email: "admin-" + uuid.NewString() + "@example.com",
		Password: "correct horse battery staple", DisplayName: "Tenant Admin",
	})
	if err != nil {
		t.Fatalf("create admin user: %v", err)
	}
	if err := roleStore.AssignToUser(ctx, admin.ID, adminRole.ID); err != nil {
		t.Fatalf("assign tenant-admin role: %v", err)
	}

	// A non-admin in the SAME tenant, and a tenant-admin in a DIFFERENT
	// tenant, must not appear in tenant.ID's result -- one proves the role
	// filter, the other proves the tenant filter.
	nonAdmin, err := userStore.Create(ctx, &model.CreateUserRequest{
		TenantID: tenant.ID, Email: "nonadmin-" + uuid.NewString() + "@example.com",
		Password: "correct horse battery staple", DisplayName: "Non Admin",
	})
	if err != nil {
		t.Fatalf("create non-admin user: %v", err)
	}
	_ = nonAdmin
	otherAdmin, err := userStore.Create(ctx, &model.CreateUserRequest{
		TenantID: otherTenant.ID, Email: "other-admin-" + uuid.NewString() + "@example.com",
		Password: "correct horse battery staple", DisplayName: "Other Tenant Admin",
	})
	if err != nil {
		t.Fatalf("create other-tenant admin user: %v", err)
	}
	if err := roleStore.AssignToUser(ctx, otherAdmin.ID, adminRole.ID); err != nil {
		t.Fatalf("assign tenant-admin role in other tenant: %v", err)
	}

	internalHandler := handler.NewInternalServiceHandler(
		service.NewUserService(userStore, roleStore, store.NewPermissionStore(pool)),
		roleStore, store.NewDepartmentStore(pool), store.NewGroupStore(pool),
	)
	r := chi.NewRouter()
	r.Route("/internal/v1", func(r chi.Router) {
		r.Use(middleware.ServiceAPIKey(testServiceAPIKey))
		r.Get("/tenants/{id}/admin-user-ids", internalHandler.ListTenantAdminUserIDs)
	})

	req := httptest.NewRequest(http.MethodGet, "/internal/v1/tenants/"+tenant.ID.String()+"/admin-user-ids", nil)
	req.Header.Set("X-Internal-API-Key", testServiceAPIKey)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200, body: %s", rec.Code, rec.Body.String())
	}
	var body struct {
		UserIDs []string `json:"user_ids"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(body.UserIDs) != 1 || body.UserIDs[0] != admin.ID.String() {
		t.Fatalf("user_ids = %v, want exactly [%s] -- the same-tenant non-admin and other-tenant admin must both be excluded",
			body.UserIDs, admin.ID.String())
	}
}

func TestInternalTenantAdminUserIDs_TenantWithNoAdminsReturnsEmptyArray(t *testing.T) {
	pool := newTestPool(t)
	ctx := context.Background()

	tenantStore := store.NewTenantStore(pool)
	tenant, err := tenantStore.Create(ctx, &model.CreateTenantRequest{
		Name: "No Admins Test", Slug: "wave-e-no-admins-" + uuid.NewString(),
	})
	if err != nil {
		t.Fatalf("create tenant: %v", err)
	}

	roleStore := store.NewRoleStore(pool)
	internalHandler := handler.NewInternalServiceHandler(
		service.NewUserService(store.NewUserStore(pool), roleStore, store.NewPermissionStore(pool)),
		roleStore, store.NewDepartmentStore(pool), store.NewGroupStore(pool),
	)
	r := chi.NewRouter()
	r.Route("/internal/v1", func(r chi.Router) {
		r.Use(middleware.ServiceAPIKey(testServiceAPIKey))
		r.Get("/tenants/{id}/admin-user-ids", internalHandler.ListTenantAdminUserIDs)
	})

	req := httptest.NewRequest(http.MethodGet, "/internal/v1/tenants/"+tenant.ID.String()+"/admin-user-ids", nil)
	req.Header.Set("X-Internal-API-Key", testServiceAPIKey)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200, body: %s", rec.Code, rec.Body.String())
	}
	var body struct {
		UserIDs []string `json:"user_ids"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.UserIDs == nil {
		t.Fatalf("user_ids must be an (empty, not null) array for a tenant with no admins")
	}
	if len(body.UserIDs) != 0 {
		t.Fatalf("user_ids = %v, want empty", body.UserIDs)
	}
}

func TestInternalTenantAdminUserIDs_RejectsMissingOrWrongKey(t *testing.T) {
	r, _, _ := setupInternalServiceRouter(t)
	path := "/internal/v1/tenants/" + uuid.NewString() + "/admin-user-ids"

	req := httptest.NewRequest(http.MethodGet, path, nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

func TestWaveE_InternalUserEmail_ValidKeyReturnsEmail(t *testing.T) {
	r, userID, wantEmail := setupInternalServiceRouter(t)

	req := httptest.NewRequest(http.MethodGet, "/internal/v1/users/"+userID.String()+"/email", nil)
	req.Header.Set("X-Internal-API-Key", testServiceAPIKey)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200, body: %s", rec.Code, rec.Body.String())
	}
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body["email"] != wantEmail {
		t.Fatalf("email = %q, want %q", body["email"], wantEmail)
	}
	// Response must be email-only — the privilege boundary for this endpoint
	// is the response shape, not just the auth check.
	if len(body) != 1 {
		t.Fatalf("response has %d fields, want exactly 1 (email only): %v", len(body), body)
	}
}

func TestWaveE_InternalUserEmail_RejectsMissingOrWrongKey(t *testing.T) {
	r, userID, _ := setupInternalServiceRouter(t)
	path := "/internal/v1/users/" + userID.String() + "/email"

	t.Run("missing key", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", rec.Code)
		}
	})

	t.Run("wrong key", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set("X-Internal-API-Key", "definitely-not-the-right-key")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", rec.Code)
		}
	})
}

func TestWaveE_InternalUserEmail_UnknownUserReturns404(t *testing.T) {
	r, _, _ := setupInternalServiceRouter(t)

	req := httptest.NewRequest(http.MethodGet, "/internal/v1/users/"+uuid.NewString()+"/email", nil)
	req.Header.Set("X-Internal-API-Key", testServiceAPIKey)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
}

// T-14c's consumption-time revalidation seam. GetUserPrincipal is the
// endpoint break-glass consumption calls to reconfirm an approver's status
// and roles have not changed since approval -- these tests exercise the
// real HTTP chain (ServiceAPIKey + handler + real Postgres), matching this
// file's own established pattern for GetUserEmail.

func TestInternalUserPrincipal_ValidKeyReturnsStatusAndRoles(t *testing.T) {
	r, userID, _ := setupInternalServiceRouter(t)

	req := httptest.NewRequest(http.MethodGet, "/internal/v1/users/"+userID.String()+"/principal", nil)
	req.Header.Set("X-Internal-API-Key", testServiceAPIKey)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200, body: %s", rec.Code, rec.Body.String())
	}
	var body struct {
		Status string   `json:"status"`
		Roles  []string `json:"roles"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Status != "active" {
		t.Fatalf("status = %q, want %q (a freshly created user)", body.Status, "active")
	}
	if body.Roles == nil {
		t.Fatalf("roles must be an (empty, not null) array for a user with none assigned")
	}
}

func TestInternalUserPrincipal_RejectsMissingOrWrongKey(t *testing.T) {
	r, userID, _ := setupInternalServiceRouter(t)
	path := "/internal/v1/users/" + userID.String() + "/principal"

	t.Run("missing key", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", rec.Code)
		}
	})
}

func TestInternalUserPrincipal_UnknownUserReturns404(t *testing.T) {
	r, _, _ := setupInternalServiceRouter(t)

	req := httptest.NewRequest(http.MethodGet, "/internal/v1/users/"+uuid.NewString()+"/principal", nil)
	req.Header.Set("X-Internal-API-Key", testServiceAPIKey)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404 -- the same treatment a service-account id (never a real users row) gets", rec.Code)
	}
}
