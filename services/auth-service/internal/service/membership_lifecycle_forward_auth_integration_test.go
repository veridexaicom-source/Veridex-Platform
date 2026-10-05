//go:build integration

// Phase 16.5 D304: closes the last open proof item from the operator's
// review -- "existing access tokens are cut off normally through
// ForwardAuth." membership_lifecycle_integration_test.go already proves
// Deactivate/SoftDelete deny a REFRESH; this proves the separate guarantee
// that an already-issued, cryptographically still-valid ACCESS token stops
// working immediately too, via the real ForwardAuthHandler and the real
// Redis-backed revocationChecker -- not a simulation of the check. Run
// with:
//
//	TEST_DATABASE_URL=... TEST_REDIS_ADDR=... go test -tags=integration ./internal/service/... -run ForwardAuthCutoff -v
package service_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/auth"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/cache"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/handler"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/service"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

func TestMembershipLifecycle_ForwardAuthCutoff_ExistingAccessTokenStopsWorkingImmediately(t *testing.T) {
	ctx := context.Background()
	pool := newTestPool(t)
	redisClient := newTestRedis(t)

	tenantStore := store.NewTenantStore(pool)
	tenant, err := tenantStore.Create(ctx, &model.CreateTenantRequest{
		Name: "ForwardAuth Cutoff Test", Slug: "fa-cutoff-" + uuid.NewString(),
	})
	if err != nil {
		t.Fatalf("create tenant: %v", err)
	}
	userStore := store.NewUserStore(pool)
	user, err := userStore.Create(ctx, &model.CreateUserRequest{
		TenantID: tenant.ID, Email: "fa-cutoff-" + uuid.NewString() + "@example.com",
		Password: "x", DisplayName: "Forward Auth Cutoff Target",
	})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	roleStore := store.NewRoleStore(pool)
	permStore := store.NewPermissionStore(pool)
	privKey, pubKeySet := testSigningKey(t)
	tokenSvc := service.NewTokenService(
		store.NewTokenStore(pool), userStore, roleStore, nil, nil, nil, store.NewSessionStore(pool),
		redisClient, privKey, pubKeySet, 15*time.Minute, 720*time.Hour, "test-audience", "test-issuer",
	)
	auditSvc := service.NewAuditService(store.NewAuditStore(pool), "test-fa-cutoff-hmac-key")
	lifecycleSvc := service.NewMembershipLifecycleService(userStore, tokenSvc, auditSvc)

	// The credential under test: minted while the user is still active.
	pair, err := tokenSvc.GenerateTokenPair(ctx, user.ID, "test-device", "127.0.0.1")
	if err != nil {
		t.Fatalf("GenerateTokenPair: %v", err)
	}

	jwksManager := auth.NewJWKSManager("")
	jwksManager.SetKeySetForTesting(pubKeySet)
	jwtSvc := auth.NewJWTService(jwksManager, "test-audience", "test-issuer")

	rbacCache := cache.NewRBACCache(redisClient, time.Minute, permStore)
	revocationChecker := handler.NewRedisRevocationChecker(redisClient)
	markRevocationLoaded(t, redisClient) // unit 52 D17: ForwardAuth denies until the copy is marked whole
	fa := handler.NewForwardAuthHandler(jwtSvc, rbacCache, auditSvc, revocationChecker)

	doForwardAuth := func() *http.Response {
		req := httptest.NewRequest(http.MethodGet, "/v1/forward-auth", nil)
		req.Header.Set("Authorization", "Bearer "+pair.AccessToken)
		rec := httptest.NewRecorder()
		fa.Handle(rec, req)
		return rec.Result()
	}

	// Positive control: before deactivation, the freshly-minted access token
	// is admitted.
	if resp := doForwardAuth(); resp.StatusCode != http.StatusOK {
		t.Fatalf("ForwardAuth status = %d before deactivation, want 200 -- if this also fails, the cutoff assertion below proves nothing about the cutoff specifically", resp.StatusCode)
	}

	if _, err := lifecycleSvc.Deactivate(ctx, user.ID, nil, service.SourceTenantAdmin); err != nil {
		t.Fatalf("Deactivate: %v", err)
	}

	// The assertion that matters: the SAME access token, still
	// cryptographically valid and unexpired, is now refused -- proving the
	// Redis revoked:user:<id> cutoff RevokeAllUserTokens wrote is what
	// ForwardAuth actually checks in production, not merely that a refresh
	// is denied (a separate code path, already covered by
	// TestMembershipLifecycle_DeactivateRevokesRefreshCapability).
	resp := doForwardAuth()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("ForwardAuth status = %d after deactivation, want 401 -- an existing access token was not cut off", resp.StatusCode)
	}
}
