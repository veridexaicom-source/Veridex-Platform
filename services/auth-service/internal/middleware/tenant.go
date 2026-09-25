package middleware

import (
	"net/http"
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
				// "admin:*" is what GenerateTokenPair actually issues for
				// superadmin; "admin:tenants" kept for narrower future scopes.
				if scope == "admin:tenants" || scope == "admin:*" {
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
