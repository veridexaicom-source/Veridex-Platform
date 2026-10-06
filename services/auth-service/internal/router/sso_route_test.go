package router

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/config"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/handler"
)

// marker refuses with a status and a header naming the middleware, so a
// test can tell which guard stopped a request.
func marker(name string, code int) func(http.Handler) http.Handler {
	return func(http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("X-Refused-By", name)
			w.WriteHeader(code)
		})
	}
}

// ssoRouter is the real router with the real SSO handlers and nil services,
// and the named guards replaced by markers.
func ssoRouter(t *testing.T, jwt, admin func(http.Handler) http.Handler) http.Handler {
	t.Helper()
	pass := func(next http.Handler) http.Handler { return next }
	deps := &Dependencies{
		AdminSSO: handler.NewAdminSSOHandler(nil),
		SSOAuth:  handler.NewSSOAuthHandler(nil),
	}
	deps.SCIMAuth, deps.ImpersonationAudit, deps.ImpersonationRevocationCheck = pass, pass, pass
	deps.QuotaCheck, deps.SSOEntitlementCheck = pass, pass
	deps.MetricsHandler = http.NotFoundHandler()
	deps.Middleware = &MiddlewareGroup{JWTValidation: jwt, AdminGuard: admin, TenantGuard: pass, TenantAdminGuard: pass, TenantScope: pass}
	return New(&config.Config{InternalServiceAPIKey: "k"}, deps)
}

var adminSSORoutes = []struct{ method, path string }{
	{http.MethodGet, "/v1/admin/sso/providers"},
	{http.MethodPost, "/v1/admin/sso/providers"},
	{http.MethodPatch, "/v1/admin/sso/providers/00000000-0000-0000-0000-000000000001"},
	{http.MethodDelete, "/v1/admin/sso/providers/00000000-0000-0000-0000-000000000001"},
}

func refusedBy(h http.Handler, method, path string) string {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
	return rec.Header().Get("X-Refused-By")
}

func TestSSOAdminRoutesNeedAJWT(t *testing.T) {
	h := ssoRouter(t, marker("jwt", http.StatusUnauthorized), marker("admin", http.StatusForbidden))
	for _, r := range adminSSORoutes {
		if got := refusedBy(h, r.method, r.path); got != "jwt" {
			t.Errorf("%s %s: refused by %q, want the JWT check first", r.method, r.path, got)
		}
	}
}

func TestSSOAdminRoutesNeedPlatformAdmin(t *testing.T) {
	pass := func(next http.Handler) http.Handler { return next }
	h := ssoRouter(t, pass, marker("admin", http.StatusForbidden))
	for _, r := range adminSSORoutes {
		if got := refusedBy(h, r.method, r.path); got != "admin" {
			t.Errorf("%s %s: refused by %q, want AdminGuard", r.method, r.path, got)
		}
	}
}

// The login and callback routes are public by design: they issue the
// first token. They must not sit behind the JWT or admin guards.
func TestSSOLoginRoutesArePublic(t *testing.T) {
	h := ssoRouter(t, marker("jwt", http.StatusUnauthorized), marker("admin", http.StatusForbidden))
	for _, r := range []struct{ method, path string }{
		{http.MethodGet, "/v1/auth/sso/not-a-uuid/login"},
		{http.MethodGet, "/v1/auth/sso/not-a-uuid/callback"},
		{http.MethodPost, "/v1/auth/sso/not-a-uuid/callback"},
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(r.method, r.path, nil))
		if by := rec.Header().Get("X-Refused-By"); by != "" {
			t.Errorf("%s %s: refused by %q; the route must be public", r.method, r.path, by)
		}
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s %s: status %d, want 400 from the handler's provider-id check", r.method, r.path, rec.Code)
		}
	}
}
