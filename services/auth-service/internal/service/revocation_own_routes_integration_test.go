//go:build integration

package service_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/auth"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/handler"
	authmw "github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

// G11 (docs/architecture/oidc-sso.md): auth-service's own authenticated
// routes enforce the same revocations as ForwardAuth. The chain is the one
// production wires: JWTValidation, then RevocationCheck over the real Redis
// checker, with RevocationSync copying the database record, as auth_app.

func (e *revEnv) ownRoute() http.Handler {
	jwks := auth.NewJWKSManager("")
	jwks.SetKeySetForTesting(e.pubKeys)
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	return authmw.JWTValidation(auth.NewJWTService(jwks, "test-audience", "test-issuer"))(
		authmw.RevocationCheck(handler.NewRedisRevocationChecker(e.redis))(ok))
}

func callOwn(h http.Handler, token string) int {
	req := httptest.NewRequest(http.MethodGet, "/v1/users/me", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Code
}

func TestOwnRoutes_LogoutRevokesTheAccessToken(t *testing.T) {
	e := newRevEnv(t)
	h := e.ownRoute()
	pair, err := e.tokens.GenerateTokenPair(e.scope(e.tenantA), e.userA, "d", "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	other := e.accessToken(t, e.tenantB, e.userB)
	expectStatus(t, "fresh token", callOwn(h, pair.AccessToken), http.StatusOK)

	if err := e.tokens.Revoke(e.scope(e.tenantA), pair.RefreshToken); err != nil {
		t.Fatalf("logout: %v", err)
	}
	expectStatus(t, "access token after logout", callOwn(h, pair.AccessToken), http.StatusUnauthorized)
	expectStatus(t, "another user's token", callOwn(h, other), http.StatusOK)
}

func TestOwnRoutes_TenantSuspensionRevokesExistingTokens(t *testing.T) {
	e := newRevEnv(t)
	h := e.ownRoute()
	tokA, tokB := e.accessToken(t, e.tenantA, e.userA), e.accessToken(t, e.tenantB, e.userB)
	t.Cleanup(func() {
		e.seed.Exec(context.Background(), `DELETE FROM access_token_cutoffs WHERE tenant_id = $1`, e.tenantA)
	})
	expectStatus(t, "before suspension", callOwn(h, tokA), http.StatusOK)

	s := "suspended"
	if _, err := store.NewTenantStore(e.app).Update(platform(), e.tenantA, &model.UpdateTenantRequest{Status: &s}); err != nil {
		t.Fatal(err)
	}
	if !e.sync.Tick(context.Background()) {
		t.Fatal("sync tick failed")
	}
	expectStatus(t, "suspended tenant's existing token", callOwn(h, tokA), http.StatusUnauthorized)
	expectStatus(t, "other tenant's token", callOwn(h, tokB), http.StatusOK)
}

// After a Redis restart the copy may be empty, so every authenticated call
// is refused with 503 until RevocationSync has rebuilt it; never a pass.
func TestOwnRoutes_FailClosedUntilTheRevocationCopyIsRebuilt(t *testing.T) {
	e := newRevEnv(t)
	h := e.ownRoute()
	tok := e.accessToken(t, e.tenantA, e.userA)
	expectStatus(t, "loaded", callOwn(h, tok), http.StatusOK)

	e.loseRedisCopy(t)
	expectStatus(t, "after losing the Redis copy", callOwn(h, tok), http.StatusServiceUnavailable)

	if !e.sync.Tick(context.Background()) {
		t.Fatal("rebuild tick failed")
	}
	expectStatus(t, "after the rebuild", callOwn(h, tok), http.StatusOK)
}
