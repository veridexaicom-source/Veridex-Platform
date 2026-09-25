//go:build integration

// Gap fill, not a numbered phase deliverable: before this change, no HTTP
// API in this codebase could write to user_roles at all -- the only place
// that table was ever written was scripts/seed-admin.sh, a raw-SQL bootstrap
// script run directly against the database, bypassing audit logging and
// GitOps entirely. This test exercises the real HTTP chain (AdminGuard +
// AdminUserHandler + real Postgres) for the new POST/DELETE
// /v1/admin/users/{id}/roles endpoints, proving a role can be granted and
// revoked through the audited application API instead.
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
	"github.com/google/uuid"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/auth"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/handler"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/model"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/service"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/store"
)

var systemTenantID = uuid.MustParse("00000000-0000-0000-0000-000000000000")

// hasRole reports whether the set contains the given role id.
//
// These tests originally asserted on the LENGTH of a user's role set, which
// was only ever valid while UserService.Create granted nothing. It now grants
// the default 'user' role (see service.DefaultRoleName), so "exactly one role"
// and "no roles" describe a state that no longer exists for any real account.
// Asserting on the presence of the specific role under test keeps what each
// case is actually about -- that a grant lands, and that a rejected request
// does not -- without re-encoding the defect the default-role change fixed.
func hasRole(roles []model.Role, id uuid.UUID) bool {
	for _, r := range roles {
		if r.ID == id {
			return true
		}
	}
	return false
}

func TestAdminUserRoleAssignment_GrantAndRevoke(t *testing.T) {
	pool := newTestPool(t)
	ctx := context.Background()

	userStore := store.NewUserStore(pool)
	roleStore := store.NewRoleStore(pool)
	permStore := store.NewPermissionStore(pool)
	auditStore := store.NewAuditStore(pool)
	auditSvc := service.NewAuditService(auditStore, "test-audit-hmac-key")
	userSvc := service.NewUserService(userStore, roleStore, permStore)
	// Phase 16.5: NewAdminUserHandler now requires a MembershipLifecycleService
	// even though this test only exercises role grant/revoke, never the
	// termination path -- same minimal-TokenService construction the
	// impersonation integration tests already use (testSigningKey, this
	// package).
	privKey, pubKeySet := testSigningKey(t)
	tokenSvc := service.NewTokenService(
		store.NewTokenStore(pool), userStore, roleStore, nil, nil, nil, store.NewSessionStore(pool),
		nil, privKey, pubKeySet, 15*time.Minute, 720*time.Hour, "test-audience", "test-issuer",
	)
	lifecycleSvc := service.NewMembershipLifecycleService(userStore, tokenSvc, auditSvc)
	adminUserHandler := handler.NewAdminUserHandler(userSvc, auditSvc, roleStore, lifecycleSvc)

	r := chi.NewRouter()
	r.Route("/v1/admin", func(r chi.Router) {
		r.Use(withFakeAdminClaims(&auth.UserClaims{UserID: uuid.NewString(), Scopes: []string{"admin:*"}}))
		r.Use(middleware.AdminGuard)
		r.Post("/users/{id}/roles", adminUserHandler.AssignRole)
		r.Delete("/users/{id}/roles/{role_id}", adminUserHandler.RemoveRole)
	})

	user, err := userSvc.Create(ctx, &model.CreateUserRequest{
		TenantID: systemTenantID,
		Email:    "role-assign-" + uuid.NewString() + "@example.com",
		Password: "test-password-value-12",
	})
	if err != nil {
		t.Fatalf("seed user: %v", err)
	}

	role, err := roleStore.Create(ctx, systemTenantID, &model.CreateRoleRequest{
		Name: "role-assign-test-" + uuid.NewString(),
	})
	if err != nil {
		t.Fatalf("seed role: %v", err)
	}

	postRoles := func() *httptest.ResponseRecorder {
		body, _ := json.Marshal(model.AssignUserRoleRequest{RoleID: role.ID})
		req := httptest.NewRequest(http.MethodPost, "/v1/admin/users/"+user.ID.String()+"/roles", bytes.NewReader(body))
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		return rec
	}

	if rec := postRoles(); rec.Code != http.StatusNoContent {
		t.Fatalf("POST .../roles status = %d, want 204, body: %s", rec.Code, rec.Body.String())
	}

	roles, err := roleStore.GetByUser(ctx, user.ID)
	if err != nil {
		t.Fatalf("GetByUser after assign: %v", err)
	}
	if !hasRole(roles, role.ID) {
		t.Fatalf("assigned role %s missing after grant, got %+v", role.ID, roles)
	}

	// Idempotency: re-assigning the same role must not error or duplicate the row.
	if rec := postRoles(); rec.Code != http.StatusNoContent {
		t.Fatalf("re-POST .../roles status = %d, want 204, body: %s", rec.Code, rec.Body.String())
	}
	// Idempotency is still asserted by COUNT, just of this role rather than of
	// every role: a duplicate assign must not add a second row for it.
	if roles, err = roleStore.GetByUser(ctx, user.ID); err != nil || countRole(roles, role.ID) != 1 {
		t.Fatalf("expected exactly one row for the assigned role after duplicate assign, got roles=%+v err=%v", roles, err)
	}

	delReq := httptest.NewRequest(http.MethodDelete, "/v1/admin/users/"+user.ID.String()+"/roles/"+role.ID.String(), nil)
	delRec := httptest.NewRecorder()
	r.ServeHTTP(delRec, delReq)
	if delRec.Code != http.StatusNoContent {
		t.Fatalf("DELETE .../roles/{role_id} status = %d, want 204, body: %s", delRec.Code, delRec.Body.String())
	}

	// Revoke removes the role under test; the default 'user' role granted at
	// creation legitimately survives it, so this asserts the absence of the
	// revoked role rather than an empty set.
	if roles, err = roleStore.GetByUser(ctx, user.ID); err != nil || hasRole(roles, role.ID) {
		t.Fatalf("role %s still present after revoke, got roles=%+v err=%v", role.ID, roles, err)
	}
}

// TestAdminUserRoleAssignment_RequiresAdminScope proves the route is not
// reachable without an admin: scope -- AdminGuard must reject it before it
// ever reaches the store, so a non-admin caller cannot self-grant any role.
func TestAdminUserRoleAssignment_RequiresAdminScope(t *testing.T) {
	pool := newTestPool(t)
	ctx := context.Background()

	userStore := store.NewUserStore(pool)
	roleStore := store.NewRoleStore(pool)
	permStore := store.NewPermissionStore(pool)
	auditStore := store.NewAuditStore(pool)
	auditSvc := service.NewAuditService(auditStore, "test-audit-hmac-key")
	userSvc := service.NewUserService(userStore, roleStore, permStore)
	// Phase 16.5: NewAdminUserHandler now requires a MembershipLifecycleService
	// even though this test only exercises role grant/revoke, never the
	// termination path -- same minimal-TokenService construction the
	// impersonation integration tests already use (testSigningKey, this
	// package).
	privKey, pubKeySet := testSigningKey(t)
	tokenSvc := service.NewTokenService(
		store.NewTokenStore(pool), userStore, roleStore, nil, nil, nil, store.NewSessionStore(pool),
		nil, privKey, pubKeySet, 15*time.Minute, 720*time.Hour, "test-audience", "test-issuer",
	)
	lifecycleSvc := service.NewMembershipLifecycleService(userStore, tokenSvc, auditSvc)
	adminUserHandler := handler.NewAdminUserHandler(userSvc, auditSvc, roleStore, lifecycleSvc)

	r := chi.NewRouter()
	r.Route("/v1/admin", func(r chi.Router) {
		r.Use(withFakeAdminClaims(&auth.UserClaims{UserID: uuid.NewString(), Scopes: []string{"tenant-admin:read"}}))
		r.Use(middleware.AdminGuard)
		r.Post("/users/{id}/roles", adminUserHandler.AssignRole)
	})

	user, err := userSvc.Create(ctx, &model.CreateUserRequest{
		TenantID: systemTenantID,
		Email:    "role-assign-noauth-" + uuid.NewString() + "@example.com",
		Password: "test-password-value-12",
	})
	if err != nil {
		t.Fatalf("seed user: %v", err)
	}
	role, err := roleStore.Create(ctx, systemTenantID, &model.CreateRoleRequest{
		Name: "role-assign-noauth-test-" + uuid.NewString(),
	})
	if err != nil {
		t.Fatalf("seed role: %v", err)
	}

	body, _ := json.Marshal(model.AssignUserRoleRequest{RoleID: role.ID})
	req := httptest.NewRequest(http.MethodPost, "/v1/admin/users/"+user.ID.String()+"/roles", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403 (admin scope required), body: %s", rec.Code, rec.Body.String())
	}
	// The point of this case is that the REJECTED grant had no effect -- not
	// that the user has no roles at all, which is no longer true of any
	// account. Asserting the specific role is absent keeps the security
	// property; asserting emptiness would only re-assert the old default.
	if roles, err := roleStore.GetByUser(ctx, user.ID); err != nil || hasRole(roles, role.ID) {
		t.Fatalf("role %s was granted despite a 403, got roles=%+v err=%v", role.ID, roles, err)
	}
}

// countRole returns how many times a role id appears in the set. Used to
// assert that a duplicate assign does not create a second row, which is what
// the length check guarded before the default role made totals unstable.
func countRole(roles []model.Role, id uuid.UUID) int {
	n := 0
	for _, r := range roles {
		if r.ID == id {
			n++
		}
	}
	return n
}
