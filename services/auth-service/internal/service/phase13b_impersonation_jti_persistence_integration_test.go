//go:build integration

// Phase 13b Stage 5 (2026-08-02) regression test for a real, live-measured
// production defect: ending a break-glass impersonation session returned 204
// but left the issued access token fully usable until its natural expiry.
//
// Why the pre-existing coverage missed it:
// TestD170_EarlyTermination_RevokesAccessImmediately (phase13a) extracts the
// JTI from the impersonation token and hands it to EndSession -- i.e. it
// exercises the "caller presents the impersonation token as its own bearer
// credential" path. That path is UNREACHABLE in production for the ordinary
// support case: DELETE /v1/admin/impersonation/sessions/{id} sits behind
// AdminGuard (admin:* scope), and an impersonation token minted for a
// non-admin target carries the TARGET's scopes, which are empty. So the only
// caller that can pass AdminGuard is a different admin holding a different
// token -- and admin_impersonation.go's End handler then extracts no JTI at
// all, falling through to `jti = uuid.Nil` and skipping revocation entirely.
//
// Live-measured against production before the fix (2026-08-02): DELETE
// returned 204, then the same impersonation token still returned 200 on
// GET /v1/user/info.
//
// The fix (migration 027) records the token's JTI on the session row at
// StartSession, so EndSession resolves it from the DB rather than the caller.
// This test reproduces the real production path by passing uuid.Nil as the
// caller-supplied JTI -- exactly what the handler passes when a different
// admin ends the session -- and asserts the token is still revoked.
package service_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/auth"
	authmw "github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/model"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/service"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/store"
)

func TestD170_EndSessionByDifferentAdmin_StillRevokesToken(t *testing.T) {
	pool := newTestPool(t)
	ctx := context.Background()
	redisClient := newTestRedisClient(t)

	tenantStore := store.NewTenantStore(pool)
	tenant, err := tenantStore.Create(ctx, &model.CreateTenantRequest{
		Name: "D170 JTI Persistence Test",
		Slug: "d170-jti-" + uuid.NewString(),
	})
	if err != nil {
		t.Fatalf("create tenant: %v", err)
	}

	userStore := store.NewUserStore(pool)
	actor, err := userStore.Create(ctx, &model.CreateUserRequest{
		TenantID: tenant.ID, Email: "d170-jti-actor-" + uuid.NewString() + "@example.com",
		Password: "x", DisplayName: "Actor",
	})
	if err != nil {
		t.Fatalf("create actor: %v", err)
	}
	target, err := userStore.Create(ctx, &model.CreateUserRequest{
		TenantID: tenant.ID, Email: "d170-jti-target-" + uuid.NewString() + "@example.com",
		Password: "x", DisplayName: "Target",
	})
	if err != nil {
		t.Fatalf("create target: %v", err)
	}

	privKey, pubKeySet := testSigningKey(t)
	tokenSvc := service.NewTokenService(
		store.NewTokenStore(pool), userStore, store.NewRoleStore(pool), nil, nil, nil, store.NewSessionStore(pool),
		nil, privKey, pubKeySet, 15*time.Minute, 720*time.Hour, "test-audience", "test-issuer",
	)
	auditSvc := service.NewAuditService(store.NewAuditStore(pool), "test-hmac-key")

	// Long TTL so a rejection can only come from revocation, never expiry.
	const sessionTTL = 30 * time.Minute
	impStore := store.NewImpersonationStore(pool)
	impSvc := service.NewImpersonationService(impStore, userStore, auditSvc, tokenSvc, redisClient, sessionTTL)

	sess, pair, err := impSvc.StartSession(ctx, actor.ID, &model.StartImpersonationRequest{
		TargetUserID: target.ID, Reason: "phase 13b stage 5 jti persistence regression",
	})
	if err != nil {
		t.Fatalf("StartSession: %v", err)
	}

	// The JTI must be persisted on the session row -- this is the whole
	// mechanism. Asserted directly so a regression here fails loudly with a
	// clear cause rather than surfacing as a confusing revocation failure.
	stored, err := impStore.Get(ctx, sess.ID)
	if err != nil {
		t.Fatalf("re-read session: %v", err)
	}
	if stored.TokenJTI == uuid.Nil {
		t.Fatal("token_jti was not persisted on the session row (migration 027) — EndSession cannot revoke a token whose JTI it never recorded")
	}

	jwksManager := auth.NewJWKSManager("")
	jwksManager.SetKeySetForTesting(pubKeySet)
	jwtSvc := auth.NewJWTService(jwksManager, "test-audience", "test-issuer")

	mux := http.NewServeMux()
	mux.Handle("/v1/user/info", authmw.JWTValidation(jwtSvc)(
		authmw.ImpersonationRevocationCheck(redisClient)(
			http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }),
		),
	))

	// Positive control: the token works before the session is ended. Without
	// this, a token rejected for some unrelated reason would make the
	// post-end assertion below pass vacuously.
	req := httptest.NewRequest(http.MethodGet, "/v1/user/info", nil)
	req.Header.Set("Authorization", "Bearer "+pair.AccessToken)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("positive control failed: token should work before EndSession, got %d", rec.Code)
	}

	// The real production path: a DIFFERENT admin ends the session, so the
	// handler has no impersonation token to extract a JTI from and passes
	// uuid.Nil. Before migration 027 this silently skipped revocation.
	if err := impSvc.EndSession(ctx, sess.ID, uuid.Nil, actor.ID); err != nil {
		t.Fatalf("EndSession: %v", err)
	}

	req2 := httptest.NewRequest(http.MethodGet, "/v1/user/info", nil)
	req2.Header.Set("Authorization", "Bearer "+pair.AccessToken)
	rec2 := httptest.NewRecorder()
	mux.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 after EndSession with no caller-supplied JTI (the real admin-ends-another's-session path); got %d — the token has %v left on its natural TTL, so this is a revocation failure, not expiry", rec2.Code, sessionTTL)
	}
}
