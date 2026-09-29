//go:build integration

// Phase 13b acceptance-tenant provisioning needs a way to mark synthetic
// tenants (acceptance-tenant-a/b, plus the pre-existing load-test and
// governance-isolation-test tenants seeded by migrations 012/018) so future
// billing/reporting/notification queries can exclude them (migration 025
// adds tenants.type). These tests exercise the real HTTP chain, the real
// Postgres CHECK constraint (not just the handler's app-level check), and
// the up/down migration files themselves -- not hand-copied SQL that could
// drift from what's actually deployed.
package service_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/google/uuid"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/auth"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/handler"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/service"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

func newTenantTypeTestRouter(t *testing.T) (*chi.Mux, *store.TenantStore) {
	t.Helper()
	pool := newTestPool(t)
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
	return r, tenantStore
}

func createTenantViaHandler(t *testing.T, r *chi.Mux, req model.CreateTenantRequest) (*httptest.ResponseRecorder, model.Tenant) {
	t.Helper()
	body, _ := json.Marshal(req)
	httpReq := httptest.NewRequest(http.MethodPost, "/v1/admin/tenants", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httpReq)

	var created model.Tenant
	if rec.Code == http.StatusCreated {
		if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
			t.Fatalf("decode created tenant: %v", err)
		}
	}
	return rec, created
}

func TestTenantType_DefaultsToCustomerWhenUnset(t *testing.T) {
	r, tenantStore := newTenantTypeTestRouter(t)

	slug := "tenant-type-default-" + uuid.NewString()
	rec, created := createTenantViaHandler(t, r, model.CreateTenantRequest{Name: "Default Type Test", Slug: slug})
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /v1/admin/tenants status = %d, want 201, body: %s", rec.Code, rec.Body.String())
	}
	if created.Type != "customer" {
		t.Fatalf("expected default type 'customer', got %q", created.Type)
	}

	fetched, err := tenantStore.Get(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if fetched.Type != "customer" {
		t.Fatalf("TenantStore.Get: expected type 'customer', got %q", fetched.Type)
	}
}

func TestTenantType_ExplicitTestValuePersists(t *testing.T) {
	r, tenantStore := newTenantTypeTestRouter(t)

	slug := "tenant-type-explicit-test-" + uuid.NewString()
	rec, created := createTenantViaHandler(t, r, model.CreateTenantRequest{Name: "Explicit Test Type", Slug: slug, Type: "test"})
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /v1/admin/tenants status = %d, want 201, body: %s", rec.Code, rec.Body.String())
	}
	if created.Type != "test" {
		t.Fatalf("expected type 'test', got %q", created.Type)
	}

	bySlug, err := tenantStore.GetBySlug(context.Background(), slug)
	if err != nil {
		t.Fatalf("GetBySlug: %v", err)
	}
	if bySlug.Type != "test" {
		t.Fatalf("TenantStore.GetBySlug: expected type 'test', got %q", bySlug.Type)
	}
}

func TestTenantType_InvalidValueRejectedByHandler(t *testing.T) {
	r, _ := newTenantTypeTestRouter(t)

	slug := "tenant-type-invalid-handler-" + uuid.NewString()
	rec, _ := createTenantViaHandler(t, r, model.CreateTenantRequest{Name: "Invalid Type", Slug: slug, Type: "enterprise"})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid type, got %d, body: %s", rec.Code, rec.Body.String())
	}
}

// Proves the CHECK constraint is real at the database layer, not only
// enforced by admin_tenant.go's handler-level check -- a direct SQL insert
// bypassing the Go application entirely (as any future service, migration,
// or admin tool might) must still be rejected.
func TestTenantType_InvalidValueRejectedByDatabase(t *testing.T) {
	pool := newTestPool(t)
	slug := "tenant-type-invalid-db-" + uuid.NewString()

	_, err := pool.Exec(context.Background(),
		`INSERT INTO tenants (name, slug, type) VALUES ($1, $2, $3)`,
		"Invalid DB Type", slug, "enterprise",
	)
	if err == nil {
		t.Fatal("expected a CHECK constraint violation inserting an invalid tenants.type value, got no error")
	}
}

func TestTenantType_ListReturnsTypeForEachTenant(t *testing.T) {
	r, _ := newTenantTypeTestRouter(t)

	customerSlug := "tenant-type-list-customer-" + uuid.NewString()
	testSlug := "tenant-type-list-test-" + uuid.NewString()
	_, customerTenant := createTenantViaHandler(t, r, model.CreateTenantRequest{Name: "List Customer", Slug: customerSlug})
	_, testTenant := createTenantViaHandler(t, r, model.CreateTenantRequest{Name: "List Test", Slug: testSlug, Type: "test"})

	pool := newTestPool(t)
	tenants, err := store.NewTenantStore(pool).List(context.Background(), "")
	if err != nil {
		t.Fatalf("List: %v", err)
	}

	var sawCustomer, sawTest bool
	for _, tn := range tenants {
		if tn.ID == customerTenant.ID {
			sawCustomer = true
			if tn.Type != "customer" {
				t.Fatalf("List: customer tenant has type %q, want 'customer'", tn.Type)
			}
		}
		if tn.ID == testTenant.ID {
			sawTest = true
			if tn.Type != "test" {
				t.Fatalf("List: test tenant has type %q, want 'test'", tn.Type)
			}
		}
	}
	if !sawCustomer || !sawTest {
		t.Fatalf("List did not return both created tenants (sawCustomer=%v, sawTest=%v)", sawCustomer, sawTest)
	}
}

// Migration 025 backfills the two pre-existing synthetic tenants seeded by
// migrations 012 (load-test) and 018 (governance-isolation-test) to
// type='test'. These rows exist in every test database because `go run
// ./cmd/migrate -up` applies the full migration chain before this suite
// runs (see CI's "Run migrations" step).
func TestTenantType_KnownSyntheticTenantsBackfilledToTest(t *testing.T) {
	pool := newTestPool(t)
	tenantStore := store.NewTenantStore(pool)

	for _, slug := range []string{"load-test", "governance-isolation-test"} {
		tn, err := tenantStore.GetBySlug(context.Background(), slug)
		if err != nil {
			t.Fatalf("GetBySlug(%q): %v", slug, err)
		}
		if tn.Type != "test" {
			t.Fatalf("expected migration 025 to have backfilled %q to type='test', got %q", slug, tn.Type)
		}
	}
}

// Exercises the real 025 up/down migration files via the same golang-migrate
// library cmd/migrate uses (not hand-copied SQL), rolling back to the exact
// version before 025 and reapplying up to wherever this DB actually started.
// t.Cleanup guarantees the reapply runs even if an assertion fails partway,
// so a failure here can't leave tenants.type missing for the rest of the
// suite.
//
// Targets migration 025 by absolute version (Migrate(24), then restore to
// the captured starting version), not by a step count relative to whatever
// migration happens to be latest. This test used to call Steps(-1)/Steps(1),
// which silently rolled back and reapplied the WRONG migration the moment
// migration 026 was added after this test was written: Steps(-1) always
// targets "one before the current tip," so once 026 became the tip, it rolled
// back 026 instead of 025, and the assertion below (which only checks
// tenants.type, a column 026 never touches) then failed -- not because 025's
// down script has a bug, but because the test stopped exercising 025 at all.
// Confirmed by reproducing PASS at the commit immediately before 026 existed
// and FAIL only once it did. Absolute versioning makes this correct
// regardless of how many later migrations exist.
//
// Runs as the database owner (TEST_OWNER_DATABASE_URL), the role the migrate
// init container uses, not the superuser: re-applying 025 onward as a
// superuser would recreate migration 033/035's definer functions and
// definer_lookup policies for the wrong role, and every later test would run
// against a schema production never has. The round trip also exercises
// every later migration's down file (036's included) as the owner, whom
// FORCE ROW LEVEL SECURITY binds.
func TestTenantType_Migration025RollsBackAndReapplies(t *testing.T) {
	databaseURL := mustEnv("TEST_OWNER_DATABASE_URL", "postgres://authuser:test@localhost:15432/authtest?sslmode=disable")
	m, err := migrate.New("file://../../migrations", databaseURL)
	if err != nil {
		t.Fatalf("create migrator: %v", err)
	}

	startVersion, dirty, err := m.Version()
	if err != nil {
		t.Fatalf("get current migration version: %v", err)
	}
	if dirty {
		t.Fatalf("migration state is dirty (version %d) before this test even starts -- refusing to touch it", startVersion)
	}

	t.Cleanup(func() {
		if err := m.Migrate(startVersion); err != nil && err != migrate.ErrNoChange {
			t.Fatalf("FAILED TO RESTORE migration version %d after rollback test -- schema is likely missing columns for subsequent tests: %v", startVersion, err)
		}
	})

	// Migration 037's down refuses while audit_intake holds unchained entries
	// (it would destroy them), and earlier tests in this package may leave
	// some. Chain them first, as a running replica would.
	drainer := service.NewAuditService(store.NewAuditStore(newTestPool(t)), "test-hmac-key-not-for-prod")
	dctx, dcancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer dcancel()
	if err := drainer.Shutdown(dctx); err != nil {
		t.Fatalf("drain audit_intake before rolling back: %v", err)
	}

	if err := m.Migrate(24); err != nil {
		t.Fatalf("roll back to the version immediately before migration 025: %v", err)
	}

	pool := newTestPool(t)
	var exists bool
	err = pool.QueryRow(context.Background(),
		`SELECT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'tenants' AND column_name = 'type')`,
	).Scan(&exists)
	if err != nil {
		t.Fatalf("check column existence: %v", err)
	}
	if exists {
		t.Fatal("expected tenants.type to be dropped after rolling back migration 025, but it still exists")
	}
}
