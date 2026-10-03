package router

import (
	"net/http"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/config"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/handler"
)

func walkRoutes(t *testing.T, deps *Dependencies) map[string]int {
	t.Helper()
	pass := func(next http.Handler) http.Handler { return next }
	deps.SCIMAuth, deps.ImpersonationAudit, deps.ImpersonationRevocationCheck = pass, pass, pass
	deps.QuotaCheck, deps.SSOEntitlementCheck = pass, pass
	deps.MetricsHandler = http.NotFoundHandler()
	deps.Middleware = &MiddlewareGroup{JWTValidation: pass, AdminGuard: pass, TenantGuard: pass, TenantAdminGuard: pass, TenantScope: pass}
	r := New(&config.Config{InternalServiceAPIKey: "k"}, deps)
	routes := map[string]int{}
	_ = chi.Walk(r, func(method, route string, _ http.Handler, mws ...func(http.Handler) http.Handler) error {
		routes[method+" "+strings.TrimSuffix(route, "/*")] = len(mws)
		return nil
	})
	return routes
}

// Off by default: with no handler wired, the route does not exist.
func TestWorkloadTemporalTokenRouteOnlyWhenConfigured(t *testing.T) {
	const key = "POST /v1/workload/temporal-token"
	if _, ok := walkRoutes(t, &Dependencies{})[key]; ok {
		t.Errorf("%s served with workload identity off", key)
	}
	on := walkRoutes(t, &Dependencies{WorkloadTemporalToken: &handler.WorkloadTemporalTokenHandler{}})
	mws, ok := on[key]
	if !ok {
		t.Fatalf("%s not served with workload identity on", key)
	}
	// Exactly one more than a public /v1 token route (the rate limiter): not
	// the internal API key middleware (the projected token is the
	// credential), not end-user JWT validation.
	public := on["POST /v1/token/create"]
	if mws != public+1 {
		t.Errorf("%s has %d middlewares, want %d (public /v1 + rate limiter)", key, mws, public+1)
	}
	if on["POST /internal/v1/service-tokens"] != public+2 {
		t.Error("sanity: /internal/v1/service-tokens should carry the API key middleware plus the limiter")
	}
}
