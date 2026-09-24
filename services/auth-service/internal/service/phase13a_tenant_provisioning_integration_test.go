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
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/auth"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/handler"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/model"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/service"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/store"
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

	// Seed a user into the newly-provisioned tenant using the SAME
	// unprivileged, non-owner role the real service connects as (not the
	// pgxpool.Pool test connection, which may run as postgres/owner).
	nonOwnerPool := newNonOwnerAppPool(t)
	defer nonOwnerPool.Close()

	userID := uuid.New()
	setTenantGUC(t, ctx, nonOwnerPool, created.ID)
	_, err := nonOwnerPool.Exec(ctx,
		`INSERT INTO users (id, tenant_id, email, password_hash, display_name, status) VALUES ($1, $2, $3, 'x', 'D167 Test User', 'active')`,
		userID, created.ID, "d167-"+uuid.NewString()+"@example.com",
	)
	if err != nil {
		t.Fatalf("seed user into provisioned tenant (as non-owner role): %v", err)
	}

	// Cross-tenant read attempt: a DIFFERENT tenant's session must see zero
	// rows, proving RLS isolation on the tenant D167 just provisioned.
	otherTenantID := uuid.New()
	setTenantGUC(t, ctx, nonOwnerPool, otherTenantID)
	var count int
	if err := nonOwnerPool.QueryRow(ctx, `SELECT count(*) FROM users WHERE id = $1`, userID).Scan(&count); err != nil {
		t.Fatalf("cross-tenant read query: %v", err)
	}
	if count != 0 {
		t.Fatalf("EG145 FAILED: a different tenant's session read %d row(s) belonging to tenant %s (RLS did not isolate)", count, created.ID)
	}

	// Sanity check: the SAME tenant's session (real isolation, not just
	// "everyone sees zero") must see the row.
	setTenantGUC(t, ctx, nonOwnerPool, created.ID)
	if err := nonOwnerPool.QueryRow(ctx, `SELECT count(*) FROM users WHERE id = $1`, userID).Scan(&count); err != nil {
		t.Fatalf("same-tenant read query: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected the provisioning tenant's own session to see its user row, got count=%d", count)
	}
}

func setTenantGUC(t *testing.T, ctx context.Context, pool *pgxpool.Pool, tenantID uuid.UUID) {
	t.Helper()
	if _, err := pool.Exec(ctx, fmt.Sprintf("SET app.current_tenant_id = '%s'", tenantID.String())); err != nil {
		t.Fatalf("set tenant GUC: %v", err)
	}
}

// newNonOwnerAppPool connects as a dedicated, non-superuser, non-owner role
// (created out-of-band in the disposable test database -- see
// docs/build/phases/evidence/phase-13a/), matching how the real service
// connects. A superuser/owner connection bypasses PostgreSQL RLS regardless
// of FORCE ROW LEVEL SECURITY, which would silently hide a real isolation
// defect -- this was caught once already during this phase's migration
// verification and must not be reintroduced here.
func newNonOwnerAppPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dbURL := os.Getenv("TEST_APP_DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://authapp:test@localhost:15432/authtest?sslmode=disable"
	}
	pool, err := pgxpool.New(context.Background(), dbURL)
	if err != nil {
		t.Fatalf("connect as non-owner app role (%s): %v -- did you create it? see evidence doc for the CREATE ROLE statement", dbURL, err)
	}
	t.Cleanup(pool.Close)
	return pool
}
