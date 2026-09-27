package middleware

import (
	"net/http"
	"strings"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

func AdminGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims := GetUserClaims(r.Context())

		if claims == nil {
			WriteRFC7807(w, http.StatusForbidden, "unauthorized", "authentication required")
			return
		}

		hasAdmin := false
		for _, scope := range claims.Scopes {
			if strings.HasPrefix(scope, "admin:") {
				hasAdmin = true
				break
			}
		}

		if !hasAdmin {
			WriteRFC7807(w, http.StatusForbidden, "admin-required", "admin scope is required")
			return
		}

		// /v1/admin/* is cross-tenant by design, and only superadmin carries
		// an admin: scope (TokenService issues admin:* to it alone), so this
		// is where the platform scope is granted (RLS design, phase 3a).
		next.ServeHTTP(w, r.WithContext(store.WithPlatformScope(r.Context())))
	})
}
