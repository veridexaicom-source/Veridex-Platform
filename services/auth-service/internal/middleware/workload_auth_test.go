package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/workloadidentity"
)

// fakeVerifier maps a raw token to an identity or an error.
type fakeVerifier map[string]any

func (f fakeVerifier) Verify(_ context.Context, raw string) (workloadidentity.Identity, error) {
	switch v := f[raw].(type) {
	case workloadidentity.Identity:
		return v, nil
	case error:
		return workloadidentity.Identity{}, v
	}
	return workloadidentity.Identity{}, workloadidentity.ErrInvalidToken
}

var (
	lifecycle = workloadidentity.Identity{Namespace: "veridex-workers", ServiceAccount: "temporal-worker-lifecycle"}
	heartbeat = workloadidentity.Identity{Namespace: "veridex-workers", ServiceAccount: "temporal-worker"}
	verifier  = fakeVerifier{
		"lifecycle-token": lifecycle,
		"heartbeat-token": heartbeat,
		"keys-down":       errors.Join(workloadidentity.ErrKeysUnavailable, errors.New("api server unreachable")),
	}
)

// reached records the scope the handler ran in.
func reached(scope *string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*scope = store.ScopeKey(r.Context())
		w.WriteHeader(http.StatusTeapot)
	})
}

func do(h http.Handler, headers map[string]string) int {
	req := httptest.NewRequest(http.MethodPost, "/internal/v1/tenants/x/purge", nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Code
}

func TestRequireWorkload(t *testing.T) {
	for _, c := range []struct {
		name    string
		v       WorkloadVerifier
		headers map[string]string
		want    int
	}{
		{"lifecycle worker admitted", verifier, map[string]string{"Authorization": "Bearer lifecycle-token"}, http.StatusTeapot},
		{"lowercase scheme admitted", verifier, map[string]string{"Authorization": "bearer lifecycle-token"}, http.StatusTeapot},
		{"other genuine workload refused", verifier, map[string]string{"Authorization": "Bearer heartbeat-token"}, http.StatusForbidden},
		{"invalid token refused", verifier, map[string]string{"Authorization": "Bearer forged"}, http.StatusUnauthorized},
		{"no credential refused", verifier, nil, http.StatusUnauthorized},
		{"shared API key alone refused", verifier, map[string]string{"X-Internal-API-Key": "k"}, http.StatusUnauthorized},
		{"basic auth refused", verifier, map[string]string{"Authorization": "Basic bGlmZWN5Y2xl"}, http.StatusUnauthorized},
		{"two tokens refused", verifier, map[string]string{"Authorization": "Bearer lifecycle-token heartbeat-token"}, http.StatusUnauthorized},
		{"keys unavailable is 503", verifier, map[string]string{"Authorization": "Bearer keys-down"}, http.StatusServiceUnavailable},
		{"identity off fails closed", nil, map[string]string{"Authorization": "Bearer lifecycle-token"}, http.StatusServiceUnavailable},
	} {
		t.Run(c.name, func(t *testing.T) {
			var scope string
			got := do(RequireWorkload(c.v, lifecycle)(reached(&scope)), c.headers)
			if got != c.want {
				t.Fatalf("status %d, want %d", got, c.want)
			}
			if got == http.StatusTeapot && scope != "platform" {
				t.Errorf("handler ran in scope %q, want platform", scope)
			}
		})
	}
}

func TestServiceAPIKeyOrWorkload(t *testing.T) {
	for _, c := range []struct {
		name    string
		headers map[string]string
		want    int
	}{
		{"key admitted", map[string]string{"X-Internal-API-Key": "k"}, http.StatusTeapot},
		{"lifecycle worker admitted", map[string]string{"Authorization": "Bearer lifecycle-token"}, http.StatusTeapot},
		{"wrong key refused", map[string]string{"X-Internal-API-Key": "nope"}, http.StatusUnauthorized},
		// A request that sends the key is judged on the key alone: a wrong
		// key is not rescued by a valid token.
		{"wrong key plus valid token refused", map[string]string{"X-Internal-API-Key": "nope", "Authorization": "Bearer lifecycle-token"}, http.StatusUnauthorized},
		{"empty key header refused", map[string]string{"X-Internal-API-Key": ""}, http.StatusUnauthorized},
		{"other workload refused", map[string]string{"Authorization": "Bearer heartbeat-token"}, http.StatusForbidden},
		{"nothing refused", nil, http.StatusUnauthorized},
	} {
		t.Run(c.name, func(t *testing.T) {
			var scope string
			got := do(ServiceAPIKeyOrWorkload("k", verifier, lifecycle)(reached(&scope)), c.headers)
			if got != c.want {
				t.Fatalf("status %d, want %d", got, c.want)
			}
			if got == http.StatusTeapot && scope != "platform" {
				t.Errorf("handler ran in scope %q, want platform", scope)
			}
		})
	}
}
