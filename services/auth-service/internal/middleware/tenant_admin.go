package middleware

import (
	"net/http"
)

// TenantAdminRole is the seeded system role name (004_seed_data) that grants
// tenant-scoped administration. The guard checks the JWT roles[] claim
// directly rather than the scope-string convention — the scope switch in
// GenerateTokenPair only special-cases superadmin/user, and building a second
// guard on derived scope strings is how AdminGuard ended up checking a value
// no token carried.
const TenantAdminRole = "tenant-admin"

// TenantAdminGuard admits only callers whose JWT carries the tenant-admin
// role AND a non-empty tenant_id claim. It must run after JWTValidation and
// after TenantGuard (which enforces X-Tenant-ID == JWT tenant_id), so by the
// time a request reaches a /v1/tenant/* handler the tenant identity is
// bound to the token, never to client-supplied input.
//
// A missing tenant_id is rejected outright rather than defaulting to any
// tenant (EG-36). superadmin without tenant-admin is rejected (EG-34) —
// platform admins operate through /v1/admin/*, not through a tenant's own
// admin surface.
func TenantAdminGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims := GetUserClaims(r.Context())

		if claims == nil {
			WriteRFC7807(w, http.StatusUnauthorized, "unauthorized", "authentication required")
			return
		}

		if claims.TenantID == "" {
			WriteRFC7807(w, http.StatusForbidden, "tenant-required", "token carries no tenant_id claim")
			return
		}

		hasTenantAdmin := false
		for _, role := range claims.Roles {
			if role == TenantAdminRole {
				hasTenantAdmin = true
				break
			}
		}

		if !hasTenantAdmin {
			WriteRFC7807(w, http.StatusForbidden, "tenant-admin-required", "tenant-admin role is required")
			return
		}

		next.ServeHTTP(w, r)
	})
}
