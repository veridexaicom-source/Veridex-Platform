//go:build integration

// Phase 16.5 design section "Control 7 -- verification, not construction"
// (phase-16.5-design.md), compensating assertion: "the newly-inactive owner
// cannot exercise the implicit MANAGE -- refused: ownership without an
// authenticated session grants nothing."
//
// This is the auth-service half of a claim split deliberately across two
// services (see services/file-manager/internal/service/
// control7_race_integration_test.go's file-level doc comment for the
// file-manager half and why one service's test cannot prove both). What
// this test proves: a user who is deactivated -- for any reason, including
// mid-flight during the D298 race BulkTransferOwner accepts -- cannot
// obtain a working session afterward, at all, regardless of what they own.
//
// What closes the loop with file-manager: file-manager's own JWTAuth
// middleware (internal/middleware/jwtauth.go) validates only a token's
// signature and claims -- it does NOT check the Redis revocation cutoff
// this test exercises. That check exists here, in
// redisRevocationChecker/ForwardAuthHandler, and is reached in production
// only because Traefik routes file-manager's document traffic through the
// forward-auth chain BEFORE any request reaches file-manager at all
// (gitops/infra/traefik/api-ingressroute.yaml: the `/v1/documents/{id}/files`
// rule uses the `auth-chain` middleware chain, which composes
// `forward-auth` -- verified present in that manifest, not assumed). A
// terminated user's implicit ownership-derived MANAGE (file-manager's own
// DocumentACLStore.Can, which does not itself check activation status --
// see TestOwnerAuthority_OwnershipAloneGrantsNoDataAccess) is therefore
// unreachable only because THIS gate stops the request first, not because
// file-manager's authority model would refuse it on its own.
//
// Run with:
//
//	TEST_DATABASE_URL=... TEST_REDIS_ADDR=... go test -tags=integration ./internal/service/... -run TestControl7Compensation -v
package service_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/auth"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/handler"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/service"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

// noopRBACCache satisfies ForwardAuthHandler's unexported rbacPermissionCache
// interface structurally (GetPermissions only). Used here instead of a real
// cache.NewRBACCache: that constructor registers a Prometheus counter at
// CALL time, not package-init time, so a second test in this same package
// constructing one panics with "duplicate metrics collector registration
// attempted" -- found by this test coexisting with the pre-existing
// TestMembershipLifecycle_ForwardAuthCutoff_ExistingAccessTokenStopsWorkingImmediately,
// which already constructs one. This test's own assertions only need the
// response STATUS CODE, never RBAC-derived headers, and
// ForwardAuthHandler.Handle already treats a GetPermissions error as
// non-fatal (logged, request proceeds) -- so a trivial stand-in is both
// sufficient and the correct fix, rather than working around the
// pre-existing constructor design by, e.g., sharing one global instance.
type noopRBACCache struct{}

func (noopRBACCache) GetPermissions(_ context.Context, _ uuid.UUID) ([]model.Permission, error) {
	return nil, nil
}

func TestControl7Compensation_TerminatedOwnerCannotObtainASession(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	redisClient := newTestRedis(t)

	tenantStore := store.NewTenantStore(pool)
	tenant, err := tenantStore.Create(ctx, &model.CreateTenantRequest{Name: "Control7 Test", Slug: "control7-" + uuid.NewString()})
	if err != nil {
		t.Fatalf("create tenant: %v", err)
	}
	userStore := store.NewUserStore(pool)
	user, err := userStore.Create(ctx, &model.CreateUserRequest{
		TenantID: tenant.ID, Email: "control7-" + uuid.NewString() + "@example.com",
		Password: "x", DisplayName: "Control7 Target",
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
	auditSvc := service.NewAuditService(store.NewAuditStore(pool), "test-control7-hmac-key")
	lifecycleSvc := service.NewMembershipLifecycleService(userStore, tokenSvc, auditSvc)

	// The credential minted while this user was still an eligible,
	// validated owner -- exactly the moment BulkTransferOwner's single
	// eligibility check would have observed them as active, before this
	// test simulates the race's aftermath.
	pair, err := tokenSvc.GenerateTokenPair(ctx, user.ID, "test-device", "127.0.0.1")
	if err != nil {
		t.Fatalf("GenerateTokenPair: %v", err)
	}

	jwksManager := auth.NewJWKSManager("")
	jwksManager.SetKeySetForTesting(pubKeySet)
	jwtSvc := auth.NewJWTService(jwksManager, "test-audience", "test-issuer")
	revocationChecker := handler.NewRedisRevocationChecker(redisClient)
	markRevocationLoaded(t, redisClient) // unit 52 D17: ForwardAuth denies until the copy is marked whole
	fa := handler.NewForwardAuthHandler(jwtSvc, noopRBACCache{}, auditSvc, revocationChecker)

	doForwardAuth := func() int {
		req := httptest.NewRequest(http.MethodGet, "/v1/forward-auth", nil)
		req.Header.Set("Authorization", "Bearer "+pair.AccessToken)
		rec := httptest.NewRecorder()
		fa.Handle(rec, req)
		return rec.Code
	}

	// Positive control: before termination, the target's session is live --
	// this is the "target validates while active" state the race begins
	// from.
	if code := doForwardAuth(); code != http.StatusOK {
		t.Fatalf("ForwardAuth status = %d before termination, want 200 -- if this also fails, the assertion below proves nothing specific", code)
	}

	// The termination -- whatever its trigger (the design's own race is one
	// example among several; this test proves the compensating guarantee
	// holds regardless of cause).
	if _, err := lifecycleSvc.Deactivate(ctx, user.ID, nil, service.SourceTenantAdmin); err != nil {
		t.Fatalf("Deactivate: %v", err)
	}

	// 6a. The existing access token -- still cryptographically valid and
	// unexpired -- is refused. This is the gate that makes "ownership
	// without an authenticated session grants nothing" true: whatever
	// implicit MANAGE file-manager's authority model would compute for this
	// owner is never reached, because this check runs first.
	if code := doForwardAuth(); code != http.StatusUnauthorized {
		t.Fatalf("ForwardAuth status = %d after termination, want 401 -- a terminated owner's existing session was not cut off", code)
	}

	// 6b. No NEW session is obtainable either -- Refresh independently
	// refuses a non-active user, so the target cannot route around the
	// cutoff above by minting a fresh access token.
	if _, err := tokenSvc.Refresh(ctx, pair.RefreshToken, "test-device", "127.0.0.1"); err == nil {
		t.Fatal("Refresh succeeded for a terminated user -- a new session would let them route around the ForwardAuth cutoff")
	}
}
