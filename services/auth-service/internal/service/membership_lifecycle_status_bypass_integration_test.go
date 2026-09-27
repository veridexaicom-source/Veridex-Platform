//go:build integration

// Phase 16.5 D304 -- a defect found while WRITING the structural bypass test,
// not by it: both generic profile-update endpoints decoded
// model.UpdateUserRequest straight from the request body and forwarded it
// with Status untouched, so {"status":"inactive"} on an ordinary PUT/PATCH
// would terminate a user with no audit row and no credential revocation,
// bypassing MembershipLifecycleService entirely -- through an endpoint that
// was never one of the four known termination paths in the first place. Run
// with:
//
//	TEST_DATABASE_URL=... TEST_REDIS_ADDR=... go test -tags=integration ./internal/service/... -run StatusBypass -v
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

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/auth"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/handler"
	authmw "github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/service"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

// TestStatusBypass_TenantAdminUpdateUserCannotTerminate is the attack this
// finding describes, run for real through the actual HTTP handler chain, and
// confirmed refused: a caller of the ordinary profile-update endpoint cannot
// set status to a terminating value, and -- the assertion that actually
// matters -- no token revocation and no membership-termination audit row
// occur as a side effect of trying.
func TestStatusBypass_TenantAdminUpdateUserCannotTerminate(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	redisClient := newTestRedis(t)

	tenantStore := store.NewTenantStore(pool)
	tenant, err := tenantStore.Create(ctx, &model.CreateTenantRequest{Name: "Bypass Test", Slug: "bypass-test-" + uuid.NewString()})
	if err != nil {
		t.Fatalf("create tenant: %v", err)
	}
	userStore := store.NewUserStore(pool)
	user, err := userStore.Create(ctx, &model.CreateUserRequest{
		TenantID: tenant.ID, Email: "bypass-target-" + uuid.NewString() + "@example.com",
		Password: "x", DisplayName: "Bypass Target",
	})
	if err != nil {
		t.Fatalf("create target user: %v", err)
	}

	roleStore := store.NewRoleStore(pool)
	privKey, pubKeySet := testSigningKey(t)
	tokenSvc := service.NewTokenService(
		store.NewTokenStore(pool), userStore, roleStore, nil, nil, nil, store.NewSessionStore(pool),
		redisClient, privKey, pubKeySet, 15*time.Minute, 720*time.Hour, "test-audience", "test-issuer",
	)
	// The credential that must survive the attempted bypass.
	pair, err := tokenSvc.GenerateTokenPair(ctx, user.ID, "test-device", "127.0.0.1")
	if err != nil {
		t.Fatalf("GenerateTokenPair: %v", err)
	}

	permStore := store.NewPermissionStore(pool)
	auditStore := store.NewAuditStore(pool)
	auditSvc := service.NewAuditService(auditStore, "test-bypass-hmac-key")
	userSvc := service.NewUserService(userStore, roleStore, permStore)
	lifecycleSvc := service.NewMembershipLifecycleService(userStore, tokenSvc, auditSvc)
	tenantAdminHandler := handler.NewTenantAdminHandler(userSvc, roleStore, store.NewGroupStore(pool), permStore, auditStore, store.NewTenantSettingsStore(pool), auditSvc, lifecycleSvc)

	r := chi.NewRouter()
	r.Route("/v1/tenant", func(r chi.Router) {
		r.Use(withFakeAdminClaims(&auth.UserClaims{UserID: uuid.NewString(), TenantID: tenant.ID.String(), Scopes: []string{"tenant-admin:read"}}))
		r.Put("/users/{id}", tenantAdminHandler.UpdateUser)
	})

	// The attack: an ordinary profile-update request carrying status.
	body, _ := json.Marshal(map[string]any{"status": "inactive", "display_name": "Still Bypass Target"})
	req := httptest.NewRequest(http.MethodPut, "/v1/tenant/users/"+user.ID.String(), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("UpdateUser returned %d, want 200 (the display-name change is legitimate; only status should be dropped)", rec.Code)
	}

	updated, err := userStore.Get(ctx, user.ID)
	if err != nil {
		t.Fatalf("get user after attempted bypass: %v", err)
	}
	if updated.Status != "active" {
		t.Fatalf("user status = %q after an UpdateUser request carrying status=inactive, want unchanged (active) -- the bypass succeeded", updated.Status)
	}
	if updated.DisplayName != "Still Bypass Target" {
		t.Fatal("the legitimate display_name change did not apply -- Status stripping broke ordinary profile updates")
	}

	// The assertion that actually matters: the credential issued before this
	// request must still work. If the bypass had succeeded, this would fail
	// exactly like TestMembershipLifecycle_DeactivateRevokesRefreshCapability's
	// positive case does after a REAL deactivation.
	if _, err := tokenSvc.Refresh(ctx, pair.RefreshToken, "test-device", "127.0.0.1"); err != nil {
		t.Fatalf("Refresh failed after a non-terminating UpdateUser call: %v -- credentials were revoked when they should not have been", err)
	}

	var auditRows int
	if err := pool.QueryRow(ctx,
		`SELECT count(*) FROM audit_logs WHERE resource_id = $1 AND action = 'membership.deactivated'`,
		user.ID.String(),
	).Scan(&auditRows); err != nil {
		t.Fatalf("count membership audit rows: %v", err)
	}
	if auditRows != 0 {
		t.Fatalf("membership.deactivated audit rows = %d after a non-termination request, want 0", auditRows)
	}
}

// TestCorrelationID_TerminationAndHandlerAuditRowsShareOneID proves the
// correlation id actually CORRELATES, end-to-end through the real HTTP
// handler -- not merely that a UUID-shaped value is present.
//
// Self-review finding after Tier 2's F4 fix: the first implementation
// generated the id inside MembershipLifecycleService.terminate and never
// returned it, so nothing else could ever know the value. That is the exact
// defect class as F3 (D305's operation_id: minted, returned, never
// written), and arguably worse -- a populated column makes correlation look
// like it works. Design section 1.7 defines the field as "shared with the
// request and any reconciliation"; a value only one row ever sees meets
// neither half.
//
// The assertion: the termination row (membership.soft_deleted, written by
// the lifecycle service) and the operation row (admin.user.delete, written
// by the handler afterwards) carry the SAME correlation id.
func TestCorrelationID_TerminationAndHandlerAuditRowsShareOneID(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	redisClient := newTestRedis(t)

	tenantStore := store.NewTenantStore(pool)
	tenant, err := tenantStore.Create(ctx, &model.CreateTenantRequest{Name: "Corr Test", Slug: "corr-test-" + uuid.NewString()})
	if err != nil {
		t.Fatalf("create tenant: %v", err)
	}
	userStore := store.NewUserStore(pool)
	user, err := userStore.Create(ctx, &model.CreateUserRequest{
		TenantID: tenant.ID, Email: "corr-" + uuid.NewString() + "@example.com",
		Password: "x", DisplayName: "Correlation Target",
	})
	if err != nil {
		t.Fatalf("create target user: %v", err)
	}

	roleStore := store.NewRoleStore(pool)
	privKey, pubKeySet := testSigningKey(t)
	tokenSvc := service.NewTokenService(
		store.NewTokenStore(pool), userStore, roleStore, nil, nil, nil, store.NewSessionStore(pool),
		redisClient, privKey, pubKeySet, 15*time.Minute, 720*time.Hour, "test-audience", "test-issuer",
	)
	permStore := store.NewPermissionStore(pool)
	auditSvc := service.NewAuditService(store.NewAuditStore(pool), "test-corr-hmac-key")
	userSvc := service.NewUserService(userStore, roleStore, permStore)
	lifecycleSvc := service.NewMembershipLifecycleService(userStore, tokenSvc, auditSvc)
	adminUserHandler := handler.NewAdminUserHandler(userSvc, auditSvc, roleStore, lifecycleSvc)

	r := chi.NewRouter()
	r.Route("/v1/admin", func(r chi.Router) {
		r.Use(withFakeAdminClaims(&auth.UserClaims{UserID: uuid.NewString(), Scopes: []string{"admin:*"}}))
		r.Use(authmw.AdminGuard)
		r.Delete("/users/{id}", adminUserHandler.Delete)
	})

	req := httptest.NewRequest(http.MethodDelete, "/v1/admin/users/"+user.ID.String(), nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("Delete returned %d, want 204", rec.Code)
	}

	// AuditService.Log is asynchronous (buffered flush); LogSyncReturningID
	// used by the lifecycle service is not. Poll briefly for the handler's
	// row rather than assuming it has landed.
	var terminationCorr, operationCorr string
	deadline := time.Now().Add(10 * time.Second)
	for {
		err = pool.QueryRow(ctx,
			`SELECT
			   (SELECT metadata->>'correlation_id' FROM audit_logs
			     WHERE resource_id = $1 AND action = 'membership.soft_deleted'),
			   (SELECT metadata->>'correlation_id' FROM audit_logs
			     WHERE resource_id = $1 AND action = 'admin.user.delete')`,
			user.ID.String(),
		).Scan(&terminationCorr, &operationCorr)
		if err == nil && terminationCorr != "" && operationCorr != "" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("audit rows did not both appear with correlation ids within 10s (last err=%v, termination=%q, operation=%q)",
				err, terminationCorr, operationCorr)
		}
		time.Sleep(200 * time.Millisecond)
	}

	if terminationCorr != operationCorr {
		t.Fatalf("correlation_id differs between the termination row (%s) and the operation row that caused it (%s) -- "+
			"the field is not correlating anything", terminationCorr, operationCorr)
	}
	if _, perr := uuid.Parse(terminationCorr); perr != nil {
		t.Fatalf("correlation_id %q is not a UUID: %v", terminationCorr, perr)
	}
}

// TestCorrelationID_TenantAdminDeactivateSharesOneID is the same assertion
// for the OTHER handler that carries the correlation id.
//
// Added because Tier 2 review of the remediation observed that no test
// asserted the tenant-admin join. That observation was half right: the
// platform-admin path IS covered (the test above), but the reviewer
// searched for a `tenant_admin_test.go` filename and there is none -- these
// handler tests live in this package. The tenant-admin half, though, was
// genuinely uncovered, so `auditWithMetadata` could have silently stopped
// carrying the id with nothing failing.
func TestCorrelationID_TenantAdminDeactivateSharesOneID(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	redisClient := newTestRedis(t)

	tenantStore := store.NewTenantStore(pool)
	tenant, err := tenantStore.Create(ctx, &model.CreateTenantRequest{Name: "Corr TA", Slug: "corr-ta-" + uuid.NewString()})
	if err != nil {
		t.Fatalf("create tenant: %v", err)
	}
	userStore := store.NewUserStore(pool)
	user, err := userStore.Create(ctx, &model.CreateUserRequest{
		TenantID: tenant.ID, Email: "corr-ta-" + uuid.NewString() + "@example.com",
		Password: "x", DisplayName: "Correlation Target TA",
	})
	if err != nil {
		t.Fatalf("create target user: %v", err)
	}

	roleStore := store.NewRoleStore(pool)
	permStore := store.NewPermissionStore(pool)
	privKey, pubKeySet := testSigningKey(t)
	tokenSvc := service.NewTokenService(
		store.NewTokenStore(pool), userStore, roleStore, nil, nil, nil, store.NewSessionStore(pool),
		redisClient, privKey, pubKeySet, 15*time.Minute, 720*time.Hour, "test-audience", "test-issuer",
	)
	auditStore := store.NewAuditStore(pool)
	auditSvc := service.NewAuditService(auditStore, "test-corr-ta-hmac-key")
	userSvc := service.NewUserService(userStore, roleStore, permStore)
	lifecycleSvc := service.NewMembershipLifecycleService(userStore, tokenSvc, auditSvc)
	tenantAdminHandler := handler.NewTenantAdminHandler(userSvc, roleStore, store.NewGroupStore(pool), permStore,
		auditStore, store.NewTenantSettingsStore(pool), auditSvc, lifecycleSvc)

	r := chi.NewRouter()
	r.Route("/v1/tenant", func(r chi.Router) {
		r.Use(withFakeAdminClaims(&auth.UserClaims{
			UserID: uuid.NewString(), TenantID: tenant.ID.String(), Scopes: []string{"tenant-admin:read"},
		}))
		r.Delete("/users/{id}", tenantAdminHandler.DeactivateUser)
	})

	req := httptest.NewRequest(http.MethodDelete, "/v1/tenant/users/"+user.ID.String(), nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("DeactivateUser returned %d, want 204 (body: %s)", rec.Code, rec.Body.String())
	}

	var terminationCorr, operationCorr string
	deadline := time.Now().Add(10 * time.Second)
	for {
		err = pool.QueryRow(ctx,
			`SELECT
			   (SELECT metadata->>'correlation_id' FROM audit_logs
			     WHERE resource_id = $1 AND action = 'membership.deactivated'),
			   (SELECT metadata->>'correlation_id' FROM audit_logs
			     WHERE resource_id = $1 AND action = 'tenant_admin.user_deactivated')`,
			user.ID.String(),
		).Scan(&terminationCorr, &operationCorr)
		if err == nil && terminationCorr != "" && operationCorr != "" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("audit rows did not both appear with correlation ids within 10s (last err=%v, termination=%q, operation=%q)",
				err, terminationCorr, operationCorr)
		}
		time.Sleep(200 * time.Millisecond)
	}

	if terminationCorr != operationCorr {
		t.Fatalf("correlation_id differs between the termination row (%s) and the tenant-admin operation row (%s) -- "+
			"auditWithMetadata is not carrying the id through", terminationCorr, operationCorr)
	}
}

// TestStatusBypass_AdminUserUpdateCannotTerminate is the same attack against
// the platform-admin surface, which had NO field stripping at all before
// this fix (TenantAdminHandler at least stripped PIIClearance/Roles).
func TestStatusBypass_AdminUserUpdateCannotTerminate(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	redisClient := newTestRedis(t)

	tenantStore := store.NewTenantStore(pool)
	tenant, err := tenantStore.Create(ctx, &model.CreateTenantRequest{Name: "Bypass Test 2", Slug: "bypass-test2-" + uuid.NewString()})
	if err != nil {
		t.Fatalf("create tenant: %v", err)
	}
	userStore := store.NewUserStore(pool)
	user, err := userStore.Create(ctx, &model.CreateUserRequest{
		TenantID: tenant.ID, Email: "bypass-target2-" + uuid.NewString() + "@example.com",
		Password: "x", DisplayName: "Bypass Target 2",
	})
	if err != nil {
		t.Fatalf("create target user: %v", err)
	}

	roleStore := store.NewRoleStore(pool)
	privKey, pubKeySet := testSigningKey(t)
	tokenSvc := service.NewTokenService(
		store.NewTokenStore(pool), userStore, roleStore, nil, nil, nil, store.NewSessionStore(pool),
		redisClient, privKey, pubKeySet, 15*time.Minute, 720*time.Hour, "test-audience", "test-issuer",
	)
	pair, err := tokenSvc.GenerateTokenPair(ctx, user.ID, "test-device", "127.0.0.1")
	if err != nil {
		t.Fatalf("GenerateTokenPair: %v", err)
	}

	permStore := store.NewPermissionStore(pool)
	auditSvc := service.NewAuditService(store.NewAuditStore(pool), "test-bypass2-hmac-key")
	userSvc := service.NewUserService(userStore, roleStore, permStore)
	lifecycleSvc := service.NewMembershipLifecycleService(userStore, tokenSvc, auditSvc)
	adminUserHandler := handler.NewAdminUserHandler(userSvc, auditSvc, roleStore, lifecycleSvc)

	r := chi.NewRouter()
	r.Route("/v1/admin", func(r chi.Router) {
		r.Use(withFakeAdminClaims(&auth.UserClaims{UserID: uuid.NewString(), Scopes: []string{"admin:*"}}))
		r.Use(authmw.AdminGuard)
		r.Put("/users/{id}", adminUserHandler.Update)
	})

	body, _ := json.Marshal(map[string]any{"status": "inactive"})
	req := httptest.NewRequest(http.MethodPut, "/v1/admin/users/"+user.ID.String(), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("Update returned %d, want 200", rec.Code)
	}

	updated, err := userStore.Get(ctx, user.ID)
	if err != nil {
		t.Fatalf("get user: %v", err)
	}
	if updated.Status != "active" {
		t.Fatalf("user status = %q, want unchanged (active) -- the bypass succeeded", updated.Status)
	}
	if _, err := tokenSvc.Refresh(ctx, pair.RefreshToken, "test-device", "127.0.0.1"); err != nil {
		t.Fatalf("Refresh failed after a non-terminating Update call: %v", err)
	}
}
