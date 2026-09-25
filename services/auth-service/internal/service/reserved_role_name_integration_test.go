//go:build integration

// T-14c's independent security review (2026-08-12) found that
// RoleStore.Create had no reserved-word check: a tenant-scoped admin could
// create a role literally named "superadmin" or "tenant-admin" in their OWN
// tenant (the (tenant_id, name) UNIQUE constraint does not reject a
// different tenant_id reusing either name), which every downstream consumer
// trusting those two names as a bare string match -- this service's own
// token-minting scope grant (token_service.go), and hitl-service's T-14c
// break-glass authority-domain classification -- would then misclassify.
// These tests exercise the real HTTP chain (AdminGuard + AdminRoleHandler +
// real Postgres), the same pattern this package's other admin-role tests
// already establish, plus a store-level test for the boundary case (the
// system tenant itself must still be able to hold these two roles -- they
// are seeded there).
package service_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/auth"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/handler"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/model"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/store"
)

func TestRoleStore_Create_RejectsReservedNamesOutsideSystemTenant(t *testing.T) {
	pool := newTestPool(t)
	ctx := context.Background()
	roleStore := store.NewRoleStore(pool)
	tenantStore := store.NewTenantStore(pool)

	tenant, err := tenantStore.Create(ctx, &model.CreateTenantRequest{
		Name: "Reserved Role Name Test", Slug: "reserved-role-" + uuid.NewString(),
	})
	if err != nil {
		t.Fatalf("create tenant: %v", err)
	}

	for _, reserved := range []string{"superadmin", "tenant-admin"} {
		_, err := roleStore.Create(ctx, tenant.ID, &model.CreateRoleRequest{Name: reserved})
		if err == nil {
			t.Fatalf("Create(%q) in a non-system tenant must be refused, got no error", reserved)
		}
		if !isReservedRoleNameErr(err) {
			t.Fatalf("Create(%q): got %v, want store.ErrReservedRoleName", reserved, err)
		}
	}

	// An ordinary, non-reserved name in the same tenant is unaffected.
	role, err := roleStore.Create(ctx, tenant.ID, &model.CreateRoleRequest{Name: "ordinary-role-" + uuid.NewString()})
	if err != nil {
		t.Fatalf("create ordinary role: %v", err)
	}
	if role == nil {
		t.Fatal("expected a created role")
	}
}

func TestRoleStore_Create_AllowsReservedNamesInSystemTenant(t *testing.T) {
	pool := newTestPool(t)
	ctx := context.Background()
	roleStore := store.NewRoleStore(pool)

	// "superadmin"/"tenant-admin" already exist in the system tenant
	// (migrations/004_seed_data.up.sql) -- Create itself must not refuse
	// the NAME here (only the DB's own (tenant_id, name) UNIQUE constraint
	// would, which is a different, expected failure this test does not
	// need to force). Proven instead with a name distinct from the two
	// seeded ones but still reserved would require a third reserved name,
	// which does not exist -- so this test proves the boundary the other
	// way: the reserved-name check itself, called directly, does not fire
	// for the system tenant.
	_, err := roleStore.Create(ctx, systemTenantID, &model.CreateRoleRequest{Name: "superadmin"})
	if err != nil && isReservedRoleNameErr(err) {
		t.Fatalf("the system tenant must never be refused for using its own reserved names, got: %v", err)
	}
	// Any other error here (a UNIQUE violation, since "superadmin" already
	// exists in the system tenant) is expected and is NOT what this test
	// checks -- only that ErrReservedRoleName specifically was not it.
}

func TestAdminRoleHandler_Create_RejectsReservedNamesWithUnprocessableEntity(t *testing.T) {
	pool := newTestPool(t)
	ctx := context.Background()
	roleStore := store.NewRoleStore(pool)
	permStore := store.NewPermissionStore(pool)
	tenantStore := store.NewTenantStore(pool)
	roleHandler := handler.NewAdminRoleHandler(roleStore, permStore)

	tenant, err := tenantStore.Create(ctx, &model.CreateTenantRequest{
		Name: "Reserved Role Name HTTP Test", Slug: "reserved-role-http-" + uuid.NewString(),
	})
	if err != nil {
		t.Fatalf("create tenant: %v", err)
	}

	r := chi.NewRouter()
	r.Route("/v1/admin", func(r chi.Router) {
		r.Use(withFakeAdminClaims(&auth.UserClaims{UserID: uuid.NewString(), TenantID: tenant.ID.String(), Scopes: []string{"admin:*"}}))
		r.Use(middleware.AdminGuard)
		r.Post("/roles", roleHandler.Create)
	})

	body, _ := json.Marshal(model.CreateRoleRequest{Name: "superadmin"})
	req := httptest.NewRequest(http.MethodPost, "/v1/admin/roles", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422 (reserved-role-name), body: %s", rec.Code, rec.Body.String())
	}
}

func isReservedRoleNameErr(err error) bool {
	return errors.Is(err, store.ErrReservedRoleName)
}
