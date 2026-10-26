package middleware

import (
	"net/http"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
)

func TenantGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims := GetUserClaims(r.Context())

		tenantHeader := r.Header.Get("X-Tenant-ID")

		if tenantHeader == "" {
			WriteRFC7807(w, http.StatusForbidden, "tenant-required", "X-Tenant-ID header is required")
			return
		}

		if claims != nil && claims.TenantID != "" && claims.TenantID != tenantHeader {
			hasAdmin := false
			for _, scope := range claims.Scopes {
				// Only the exact admin:* scope, issued from the system
				// superadmin row (AUTH-ROLE-1, R1).
				if scope == model.ScopeAdminAll {
					hasAdmin = true
					break
				}
			}
			if !hasAdmin {
				WriteRFC7807(w, http.StatusForbidden, "tenant-mismatch", "tenant ID does not match claims")
				return
			}
		}

		next.ServeHTTP(w, r)
	})
}
