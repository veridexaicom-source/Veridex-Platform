package middleware

import (
	"crypto/subtle"
	"net/http"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/store"
)

// ServiceAPIKey gates the narrow /internal/v1/* surface used by other
// in-cluster services (not end users, not admins) — a separate credential
// class from JWTAuth/AdminGuard so a leaked key exposes only what these
// endpoints do, not the full admin API. Uses subtle.ConstantTimeCompare to
// avoid a timing side-channel on key comparison, the same defense already
// applied to the DLQ-replay token in data-consistency (BUILD-STATUS.md,
// Phase 2 remediation pass #2).
func ServiceAPIKey(expectedKey string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			got := r.Header.Get("X-Internal-API-Key")
			if got == "" || subtle.ConstantTimeCompare([]byte(got), []byte(expectedKey)) != 1 {
				WriteRFC7807(w, http.StatusUnauthorized, "service-auth-required", "a valid internal service API key is required")
				return
			}
			// The internal surface serves platform callers (tenant listing,
			// offboarding, chain verification, principal validation), so it
			// runs platform-scoped (RLS design, phase 3a).
			next.ServeHTTP(w, r.WithContext(store.WithPlatformScope(r.Context())))
		})
	}
}
