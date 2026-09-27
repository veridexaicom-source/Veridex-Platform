package middleware

import (
	"context"
	"net/http"

	"github.com/google/uuid"
)

// TenantScope marks the request context with its authenticated tenant, so every
// store call made for the request is RLS-scoped to it
// (docs/architecture/auth-service-rls-design.md, phase 2c-3c). The tenant is
// the one the request is already bound to: on SCIM routes the tenant its SCIM
// token resolved to, otherwise the JWT's tenant claim -- the tenant handlers
// bind their queries to. It runs after TenantGuard / SCIMAuth. withTenant is
// store.WithTenant, passed in so this package does not depend on store. A
// request with no parseable tenant passes through unscoped, as before.
func TenantScope(withTenant func(context.Context, uuid.UUID) context.Context) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			if id, ok := requestTenant(ctx); ok {
				ctx = withTenant(ctx, id)
			}
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func requestTenant(ctx context.Context) (uuid.UUID, bool) {
	if id, ok := GetSCIMTenant(ctx); ok {
		return id, true
	}
	if claims := GetUserClaims(ctx); claims != nil && claims.TenantID != "" {
		if id, err := uuid.Parse(claims.TenantID); err == nil {
			return id, true
		}
	}
	return uuid.Nil, false
}
