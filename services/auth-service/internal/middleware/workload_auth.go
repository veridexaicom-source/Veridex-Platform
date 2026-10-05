package middleware

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/workloadidentity"
)

// WorkloadVerifier checks a projected ServiceAccount token. Satisfied by
// *workloadidentity.Verifier.
type WorkloadVerifier interface {
	Verify(ctx context.Context, raw string) (workloadidentity.Identity, error)
}

// RequireWorkload admits a request only when its Bearer credential is a
// projected ServiceAccount token (audience veridex-auth, verified offline
// against the cluster JWKS) naming one of allowed (T1a plan D3).
//
// It is the only credential these routes accept: the shared
// X-Internal-API-Key opens every /internal/v1 route, so it must not also
// open a destructive one such as purge. Answers: 401 for a missing or
// invalid token (reason logged, never returned), 403 for a genuine workload
// that is not allowed, 503 when the cluster keys cannot be loaded or
// workload identity is not configured (v nil: fail closed).
//
// Like ServiceAPIKey, it runs the request platform-scoped (RLS design,
// phase 3a): these are platform callers acting on a tenant they name.
func RequireWorkload(v WorkloadVerifier, allowed ...workloadidentity.Identity) func(http.Handler) http.Handler {
	ok := make(map[string]bool, len(allowed))
	for _, id := range allowed {
		ok[id.Key()] = true
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if v == nil {
				WriteRFC7807(w, http.StatusServiceUnavailable, "workload-identity-unavailable", "workload identity is not configured")
				return
			}
			raw, present := workloadBearer(r)
			if !present {
				WriteRFC7807(w, http.StatusUnauthorized, "missing-workload-token", "a projected ServiceAccount token is required as a Bearer credential")
				return
			}
			id, err := v.Verify(r.Context(), raw)
			if errors.Is(err, workloadidentity.ErrKeysUnavailable) {
				slog.Error("workload identity keys unavailable", "path", r.URL.Path, "error", err)
				WriteRFC7807(w, http.StatusServiceUnavailable, "workload-identity-unavailable", "workload identity cannot be checked right now; retry later")
				return
			}
			if err != nil {
				slog.Warn("workload identity refused", "path", r.URL.Path, "remote_addr", r.RemoteAddr, "error", err)
				WriteRFC7807(w, http.StatusUnauthorized, "invalid-workload-token", "the workload token was not accepted")
				return
			}
			if !ok[id.Key()] {
				slog.Warn("workload not permitted on this route", "workload", id.Key(), "path", r.URL.Path, "remote_addr", r.RemoteAddr)
				WriteRFC7807(w, http.StatusForbidden, "workload-not-permitted", "this workload may not call this route")
				return
			}
			next.ServeHTTP(w, r.WithContext(store.WithPlatformScope(r.Context())))
		})
	}
}

// ServiceAPIKeyOrWorkload accepts either credential, for a read-only route
// that existing key holders use and a workload also needs (the active
// tenant list). A request carrying the key header is judged on the key
// alone; otherwise it must pass RequireWorkload.
func ServiceAPIKeyOrWorkload(expectedKey string, v WorkloadVerifier, allowed ...workloadidentity.Identity) func(http.Handler) http.Handler {
	byKey := ServiceAPIKey(expectedKey)
	byWorkload := RequireWorkload(v, allowed...)
	return func(next http.Handler) http.Handler {
		key, workload := byKey(next), byWorkload(next)
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if _, sent := r.Header["X-Internal-Api-Key"]; sent {
				key.ServeHTTP(w, r)
				return
			}
			workload.ServeHTTP(w, r)
		})
	}
}

func workloadBearer(r *http.Request) (string, bool) {
	h := r.Header.Get("Authorization")
	const prefix = "Bearer "
	if len(h) <= len(prefix) || !strings.EqualFold(h[:len(prefix)], prefix) {
		return "", false
	}
	raw := strings.TrimSpace(h[len(prefix):])
	if raw == "" || strings.ContainsAny(raw, " \t") {
		return "", false
	}
	return raw, true
}
