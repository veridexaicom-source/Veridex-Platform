package router

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/config"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/handler"
)

// undocumentedRoutes are served but deliberately left out of openapi.json:
// probes, metrics, the spec itself and the JWKS document, none of which is
// part of the API contract. Anything else the router serves must be in the
// spec.
var undocumentedRoutes = map[string]string{
	"GET /health":                "liveness probe",
	"GET /healthz":               "liveness probe",
	"GET /readyz":                "readiness probe",
	"GET /startupz":              "startup probe",
	"GET /metrics":               "Prometheus scrape",
	"GET /openapi.json":          "the spec itself",
	"GET /.well-known/jwks.json": "standard JWKS document",
}

var pathParam = regexp.MustCompile(`\{[^}]+\}`)

// routeKey normalizes a route to "METHOD /path/{}" so a parameter renamed in
// one place but not the other does not count as drift.
func routeKey(method, path string) string {
	return strings.ToUpper(method) + " " + pathParam.ReplaceAllString(path, "{}")
}

// servedRoutes walks the real router. Handlers are never invoked, so nil
// handler dependencies are safe; middleware and the metrics handler must be
// non-nil because the router calls or dereferences them while building.
func servedRoutes(t *testing.T) map[string]bool {
	t.Helper()
	pass := func(next http.Handler) http.Handler { return next }
	r := New(&config.Config{InternalServiceAPIKey: "drift-test"}, &Dependencies{
		SCIMAuth:                     pass,
		ImpersonationAudit:           pass,
		ImpersonationRevocationCheck: pass,
		QuotaCheck:                   pass,
		SSOEntitlementCheck:          pass,
		MetricsHandler:               http.NotFoundHandler(),
		// Optional route (served only when workload identity is on): include
		// it so the spec entry is checked too.
		WorkloadTemporalToken: &handler.WorkloadTemporalTokenHandler{},
		Middleware: &MiddlewareGroup{
			JWTValidation: pass, AdminGuard: pass, TenantGuard: pass,
			TenantAdminGuard: pass, TenantScope: pass,
		},
	})
	routes := map[string]bool{}
	if err := chi.Walk(r, func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		routes[routeKey(method, strings.TrimSuffix(route, "/*"))] = true
		return nil
	}); err != nil {
		t.Fatalf("walk router: %v", err)
	}
	return routes
}

type openAPIOperation struct {
	Security *[]map[string][]string `json:"security"`
}

type openAPIDoc struct {
	Paths      map[string]map[string]json.RawMessage `json:"paths"`
	Components struct {
		SecuritySchemes map[string]json.RawMessage `json:"securitySchemes"`
	} `json:"components"`
}

// servedSpec reads the spec through the real /openapi.json handler, so the
// test checks exactly what clients are served.
func servedSpec(t *testing.T) openAPIDoc {
	t.Helper()
	rec := httptest.NewRecorder()
	handler.OpenAPI(rec, httptest.NewRequest(http.MethodGet, "/openapi.json", nil))
	var doc openAPIDoc
	if err := json.Unmarshal(rec.Body.Bytes(), &doc); err != nil {
		t.Fatalf("decode served spec: %v", err)
	}
	return doc
}

var httpMethods = map[string]bool{"get": true, "put": true, "post": true, "delete": true, "patch": true, "head": true, "options": true, "trace": true}

func specOperations(doc openAPIDoc) map[string]json.RawMessage {
	ops := map[string]json.RawMessage{}
	for path, item := range doc.Paths {
		for method, op := range item {
			if httpMethods[method] {
				ops[routeKey(method, path)] = op
			}
		}
	}
	return ops
}

func sorted(keys []string) []string { sort.Strings(keys); return keys }

// TestOpenAPIMatchesRouter fails when a route is added to the router without
// a spec entry, when the spec documents a route the router no longer serves,
// or when an exemption above names a route that no longer exists.
func TestOpenAPIMatchesRouter(t *testing.T) {
	served := servedRoutes(t)
	documented := specOperations(servedSpec(t))

	var missing, stale, staleExempt []string
	for k := range served {
		if _, ok := documented[k]; !ok && undocumentedRoutes[k] == "" {
			missing = append(missing, k)
		}
	}
	for k := range documented {
		if !served[k] {
			stale = append(stale, k)
		}
		if undocumentedRoutes[k] != "" {
			t.Errorf("%s is documented but listed in undocumentedRoutes; remove the exemption", k)
		}
	}
	for k := range undocumentedRoutes {
		if !served[k] {
			staleExempt = append(staleExempt, k)
		}
	}
	for _, k := range sorted(missing) {
		t.Errorf("served but not in openapi.json: %s", k)
	}
	for _, k := range sorted(stale) {
		t.Errorf("in openapi.json but not served: %s", k)
	}
	for _, k := range sorted(staleExempt) {
		t.Errorf("undocumentedRoutes lists %s, which the router no longer serves", k)
	}
	if len(served) < 100 {
		t.Fatalf("walked only %d routes; the router walk is broken", len(served))
	}
}

// TestOpenAPIInternalAuthScheme: /internal/v1/* authenticates with the
// X-Internal-API-Key header (middleware.ServiceAPIKey), not an end-user JWT,
// and no other route accepts that key.
func TestOpenAPIInternalAuthScheme(t *testing.T) {
	doc := servedSpec(t)
	var scheme struct {
		Type string `json:"type"`
		In   string `json:"in"`
		Name string `json:"name"`
	}
	if err := json.Unmarshal(doc.Components.SecuritySchemes["internalApiKey"], &scheme); err != nil ||
		scheme.Type != "apiKey" || scheme.In != "header" || scheme.Name != "X-Internal-API-Key" {
		t.Fatalf("internalApiKey scheme = %+v (err %v), want apiKey in header X-Internal-API-Key", scheme, err)
	}
	for key, raw := range specOperations(doc) {
		var op openAPIOperation
		if err := json.Unmarshal(raw, &op); err != nil {
			t.Fatalf("%s: %v", key, err)
		}
		path := strings.SplitN(key, " ", 2)[1]
		usesKey := false
		if op.Security != nil {
			for _, req := range *op.Security {
				if _, ok := req["internalApiKey"]; ok {
					usesKey = true
				}
			}
		}
		internal := strings.HasPrefix(path, "/internal/v1/")
		switch {
		case internal && (op.Security == nil || len(*op.Security) != 1 || !usesKey || len((*op.Security)[0]) != 1):
			t.Errorf("%s: security must be exactly [{internalApiKey: []}]", key)
		case !internal && usesKey:
			t.Errorf("%s: only /internal/v1/* may use internalApiKey", key)
		}
	}
}
