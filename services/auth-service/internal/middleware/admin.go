package middleware

import (
	"net/http"
	"strings"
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

		next.ServeHTTP(w, r)
	})
}
