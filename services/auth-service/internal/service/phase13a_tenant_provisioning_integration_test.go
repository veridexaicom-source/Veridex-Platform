//go:build integration

// D167 (Phase 13a): admin-initiated tenant provisioning was previously only
// implicitly present (router.go wired POST /v1/admin/tenants but no test
// ever exercised it) -- the Appendix's "implied but not discrete" gap this
// deliverable closes. This test exercises the real HTTP chain (AdminGuard +
// AdminTenantHandler + real Postgres) and additionally proves EG145's
// cross-tenant RLS isolation on the freshly-provisioned tenant's own users
// table, using a real non-owner, non-superuser Postgres role -- a superuser
// connection always bypasses RLS regardless of FORCE ROW LEVEL SECURITY, so
// testing as one would silently hide a real isolation gap.
package service_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/auth"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/handler"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/service"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

func withFakeAdminClaims(claims *auth.UserClaims) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := context.WithValue(r.Context(), middleware.CtxKeyUser, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func TestD167_AdminInitiatedTenantProvisioning_DiscreteEndpointAndRLSIsolation(t *testing.T) {
	pool := newTestPool(t)
	ctx := context.Background()

	tenantStore := store.NewTenantStore(pool)
	auditStore := store.NewAuditStore(pool)
	auditSvc := service.NewAuditService(auditStore, "test-audit-hmac-key")
	tenantSvc := service.NewTenantService(tenantStore, store.NewUserStore(pool), store.NewSessionStore(pool), store.NewTokenStore(pool), store.NewRoleStore(pool))
	adminTenantHandler := handler.NewAdminTenantHandler(tenantSvc, auditSvc, "")

	r := chi.NewRouter()
	r.Route("/v1/admin", func(r chi.Router) {
		r.Use(withFakeAdminClaims(&auth.UserClaims{UserID: uuid.NewString(), Scopes: []string{"admin:*"}}))
		r.Use(middleware.AdminGuard)
		r.Post("/tenants", adminTenantHandler.Create)
	})

	slug := "d167-provision-test-" + uuid.NewString()
	body, _ := json.Marshal(model.CreateTenantRequest{Name: "D167 Provisioning Test", Slug: slug})
	req := httptest.NewRequest(http.MethodPost, "/v1/admin/tenants", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /v1/admin/tenants status = %d, want 201, body: %s", rec.Code, rec.Body.String())
	}

	var created model.Tenant
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode created tenant: %v", err)
	}
	if created.Slug != slug || created.Status != "active" {
		t.Fatalf("unexpected created tenant: %+v", created)
	}

	// Seed a user into the newly-provisioned tenant through the production
	// path: the runtime role auth_app, a pool built by NewPostgresPool (so
	// the tenant-scoping checkout hook is installed), and the real
	// UserStore, scoped with store.WithTenant -- never a hand-set
	// app.current_tenant_id (RLS design, section 6).
	appPool := newRuntimeRolePool(t)
	users := store.NewUserStore(appPool)
	inCreated := store.WithTenant(ctx, created.ID)

	user, err := users.Create(inCreated, &model.CreateUserRequest{
		TenantID: created.ID, Email: "d167-" + uuid.NewString() + "@example.com",
		Password: "x", DisplayName: "D167 Test User",
	})
	if err != nil {
		t.Fatalf("seed user into provisioned tenant (as auth_app, scoped): %v", err)
	}

	// Cross-tenant read attempt: a DIFFERENT tenant's scope must not see
	// the user, proving RLS isolation on the tenant D167 just provisioned.
	if u, err := users.Get(store.WithTenant(ctx, uuid.New()), user.ID); err == nil {
		t.Fatalf("EG145 FAILED: a different tenant's scope read user %s of tenant %s (RLS did not isolate)", u.ID, created.ID)
	}
	// No scope at all: fail closed.
	if u, err := users.Get(ctx, user.ID); err == nil {
		t.Fatalf("EG145 FAILED: an unscoped context read user %s (RLS must fail closed)", u.ID)
	}
	// Writing into the provisioned tenant from another tenant's scope is
	// refused by WITH CHECK.
	if _, err := users.Create(store.WithTenant(ctx, uuid.New()), &model.CreateUserRequest{
		TenantID: created.ID, Email: "d167-forged-" + uuid.NewString() + "@example.com", Password: "x",
	}); err == nil {
		t.Fatal("EG145 FAILED: another tenant's scope created a user in the provisioned tenant")
	}

	// Sanity check: the SAME tenant's scope (real isolation, not just
	// "everyone sees nothing") must see the row.
	if _, err := users.Get(inCreated, user.ID); err != nil {
		t.Fatalf("expected the provisioning tenant's own scope to see its user, got %v", err)
	}
}

// newRuntimeRolePool connects as the runtime role auth_app exactly as the
// service does (store.NewPostgresPool). A superuser/owner connection bypasses
// PostgreSQL RLS, which would silently hide a real isolation defect -- this
// was caught once already during this phase's migration verification and
// must not be reintroduced here, so the role's attributes are checked.
func newRuntimeRolePool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dbURL := os.Getenv("TEST_APP_DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://auth_app:test@localhost:15432/authtest?sslmode=disable"
	}
	pool, err := store.NewPostgresPool(context.Background(), dbURL, 4, 0)
	if err != nil {
		t.Fatalf("connect as the runtime role (%s): %v", dbURL, err)
	}
	t.Cleanup(pool.Close)
	var super, bypass bool
	if err := pool.QueryRow(context.Background(),
		`SELECT rolsuper, rolbypassrls FROM pg_roles WHERE rolname = current_user`).Scan(&super, &bypass); err != nil {
		t.Fatalf("read runtime role attributes: %v", err)
	}
	if super || bypass {
		t.Fatalf("runtime role is superuser=%v bypassrls=%v; this test would pass vacuously", super, bypass)
	}
	return pool
}
