package router

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/config"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/handler"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/workloadidentity"
)

type tokenVerifier map[string]workloadidentity.Identity

func (v tokenVerifier) Verify(_ context.Context, raw string) (workloadidentity.Identity, error) {
	if id, ok := v[raw]; ok {
		return id, nil
	}
	return workloadidentity.Identity{}, workloadidentity.ErrInvalidToken
}

// lifecycleRouter is the real router with the real handlers, given nil
// services: an admitted request reaches the handler, which answers however
// it does without them (400 for the invalid tenant ID, 503, or a recovered
// panic). "Refused" is judged by the auth middlewares' own problem types,
// never by status alone.
func lifecycleRouter(t *testing.T, v WorkloadVerifierForTest) http.Handler {
	t.Helper()
	pass := func(next http.Handler) http.Handler { return next }
	deps := &Dependencies{
		InternalTenantOffboarding: handler.NewInternalTenantOffboardingHandler(nil, nil),
		InternalService:           &handler.InternalServiceHandler{},
		WorkloadVerifier:          v,
	}
	deps.SCIMAuth, deps.ImpersonationAudit, deps.ImpersonationRevocationCheck = pass, pass, pass
	deps.QuotaCheck, deps.SSOEntitlementCheck = pass, pass
	deps.MetricsHandler = http.NotFoundHandler()
	deps.Middleware = &MiddlewareGroup{JWTValidation: pass, AdminGuard: pass, TenantGuard: pass, TenantAdminGuard: pass, TenantScope: pass}
	return New(&config.Config{InternalServiceAPIKey: "shared-key"}, deps)
}

// WorkloadVerifierForTest lets a test pass a nil verifier as a true nil
// interface (workload identity off).
type WorkloadVerifierForTest = interface {
	Verify(context.Context, string) (workloadidentity.Identity, error)
}

var testTokens = tokenVerifier{
	"lifecycle": LifecycleWorker,
	"heartbeat": {Namespace: "veridex-workers", ServiceAccount: "temporal-worker"},
	"web":       {Namespace: "veridex-messaging", ServiceAccount: "temporal-web"},
}

// result is the status and the problem title, "" when the body is not a
// problem document.
type result struct {
	code  int
	title string
}

func status(t *testing.T, h http.Handler, method, path string, headers map[string]string) result {
	t.Helper()
	req := httptest.NewRequest(method, path, nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var p struct{ Title string }
	_ = json.Unmarshal(rec.Body.Bytes(), &p)
	return result{rec.Code, p.Title}
}

// The titles only the auth middlewares write.
var authRefusals = map[string]bool{
	"service-auth-required":         true,
	"missing-workload-token":        true,
	"invalid-workload-token":        true,
	"workload-not-permitted":        true,
	"workload-identity-unavailable": true,
}

func refused(r result) bool { return authRefusals[r.title] }

var (
	key       = map[string]string{"X-Internal-API-Key": "shared-key"}
	lifecycle = map[string]string{"Authorization": "Bearer lifecycle"}
	heartbeat = map[string]string{"Authorization": "Bearer heartbeat"}
	web       = map[string]string{"Authorization": "Bearer web"}
)

// T1a plan D3, invariant 2: the write routes accept only the lifecycle
// worker; the shared key no longer opens them.
func TestLifecycleWriteRoutesAdmitOnlyTheLifecycleWorker(t *testing.T) {
	r := lifecycleRouter(t, testTokens)
	for _, path := range []string{
		"/internal/v1/tenants/not-a-uuid/export",
		"/internal/v1/tenants/not-a-uuid/transitions",
		"/internal/v1/tenants/not-a-uuid/purge",
	} {
		for _, c := range []struct {
			name    string
			headers map[string]string
			want    bool // reached
		}{
			{"lifecycle worker", lifecycle, true},
			{"shared API key", key, false},
			{"heartbeat worker", heartbeat, false},
			{"web UI", web, false},
			{"nothing", nil, false},
		} {
			res := status(t, r, http.MethodPost, path, c.headers)
			if got := !refused(res); got != c.want {
				t.Errorf("POST %s as %s: %+v, reached=%v, want %v", path, c.name, res, got, c.want)
			}
		}
	}
}

func TestActiveTenantListTakesKeyOrLifecycleWorker(t *testing.T) {
	r := lifecycleRouter(t, testTokens)
	const path = "/internal/v1/tenants/active-ids"
	for _, c := range []struct {
		name    string
		headers map[string]string
		want    bool
	}{
		{"shared API key", key, true},
		{"lifecycle worker", lifecycle, true},
		{"heartbeat worker", heartbeat, false},
		{"nothing", nil, false},
	} {
		res := status(t, r, http.MethodGet, path, c.headers)
		if got := !refused(res); got != c.want {
			t.Errorf("GET %s as %s: %+v, reached=%v, want %v", path, c.name, res, got, c.want)
		}
	}
}

// The lifecycle worker's identity opens nothing else under /internal/v1,
// and the key still opens what it opened before.
func TestLifecycleWorkerReachesNoOtherInternalRoute(t *testing.T) {
	r := lifecycleRouter(t, testTokens)
	for _, rt := range []struct{ method, path string }{
		{http.MethodGet, "/internal/v1/users/not-a-uuid/email"},
		{http.MethodGet, "/internal/v1/tenants/customer-ids"},
		{http.MethodGet, "/internal/v1/tenants/not-a-uuid/admin-user-ids"},
		{http.MethodPost, "/internal/v1/gate/challenge"},
		{http.MethodPost, "/internal/v1/audit/log"},
		{http.MethodPost, "/internal/v1/service-tokens"},
	} {
		if res := status(t, r, rt.method, rt.path, lifecycle); !refused(res) {
			t.Errorf("%s %s reached with the lifecycle worker's token (%+v)", rt.method, rt.path, res)
		}
	}
	if res := status(t, r, http.MethodGet, "/internal/v1/tenants/customer-ids", key); refused(res) {
		t.Errorf("the shared key no longer opens customer-ids (%+v)", res)
	}
}

// Workload identity off: the lifecycle routes fail closed with 503.
func TestLifecycleRoutesFailClosedWithoutWorkloadIdentity(t *testing.T) {
	r := lifecycleRouter(t, nil)
	for name, h := range map[string]map[string]string{"lifecycle token": lifecycle, "shared key": key} {
		res := status(t, r, http.MethodPost, "/internal/v1/tenants/not-a-uuid/purge", h)
		if res.code != http.StatusServiceUnavailable || res.title != "workload-identity-unavailable" {
			t.Errorf("purge with identity off, %s: %+v, want 503 workload-identity-unavailable", name, res)
		}
	}
}
