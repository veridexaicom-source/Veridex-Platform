package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/store"
)

const CtxKeySCIMTenant contextKey = "scim_tenant_id"

// SCIMTokenResolver is satisfied by store.SCIMTokenStore; declared as an
// interface here so this middleware package doesn't import store (which
// would create an import cycle: store -> model, middleware -> model, but
// middleware must not depend on store directly).
type SCIMTokenResolver interface {
	ResolveTenant(ctx context.Context, rawToken string) (uuid.UUID, error)
}

// SCIMAuth is a distinct credential class from end-user JWTs and the
// internal ServiceAPIKey (D165/166, Phase 13a): a SCIM bearer token
// authenticates an external IdP's directory-sync client, scoped to exactly
// one tenant, never carrying user-level claims.
func SCIMAuth(resolver SCIMTokenResolver) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if !strings.HasPrefix(authHeader, "Bearer ") {
				WriteRFC7807(w, http.StatusUnauthorized, "missing_authorization", "SCIM bearer token is required")
				return
			}
			token := strings.TrimPrefix(authHeader, "Bearer ")

			tenantID, err := resolver.ResolveTenant(r.Context(), token)
			if err != nil {
				WriteProblemLogged(w, r, http.StatusUnauthorized, "invalid_scim_token", "invalid SCIM bearer token", err)
				return
			}

			ctx := context.WithValue(r.Context(), CtxKeySCIMTenant, tenantID)
			ctx = store.WithTenant(ctx, tenantID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func GetSCIMTenant(ctx context.Context) (uuid.UUID, bool) {
	tenantID, ok := ctx.Value(CtxKeySCIMTenant).(uuid.UUID)
	return tenantID, ok
}
