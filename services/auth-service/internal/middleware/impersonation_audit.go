package middleware

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/redis/rueidis"
)

// ImpersonationAudit is D170/EG147's "every action taken during it produces
// two audit entries (actor + target)" requirement, implemented once at the
// middleware layer rather than retrofitted into every individual handler's
// own audit call sites: any request carrying an impersonation-token's
// actor_user_id claim gets a dual-actor row logged for that HTTP request
// itself, in addition to whatever audit logging (if any) the specific
// handler does. Must run AFTER JWTValidation (needs claims in context) and
// only wraps routes that need to be in scope for impersonated actions.
func ImpersonationAudit(logger func(tenantID uuid.UUID, actorID, targetID uuid.UUID, method, path string)) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims := GetUserClaims(r.Context())
			if claims != nil && claims.ActorUserID != "" {
				actorID, errA := uuid.Parse(claims.ActorUserID)
				targetID, errT := uuid.Parse(claims.UserID)
				tenantID, errTen := uuid.Parse(claims.TenantID)
				if errA == nil && errT == nil && errTen == nil {
					logger(tenantID, actorID, targetID, r.Method, r.URL.Path)
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

// ImpersonationRevocationCheck rejects a request whose token has been
// early-terminated (DELETE /v1/admin/impersonation/sessions/{id}) even
// though the JWT itself hasn't naturally expired yet. Found via adversarial
// review: ImpersonationService.EndSession already writes
// "revoked:jti:<jti>" to Redis, but until this middleware existed nothing
// on auth-service's OWN request path ever consulted it -- only
// ForwardAuthHandler (used by OTHER services validating a token) checked
// that key, so a manually-ended impersonation session kept working against
// auth-service's own routes for up to the full session TTL. Deliberately
// scoped to impersonation tokens only (claims.ActorUserID != "") so normal
// user/admin tokens pay no extra Redis round trip -- this is not a general
// JTI-revocation feature for all tokens, which remains a separate,
// pre-existing, unaddressed gap outside this fix's scope.
func ImpersonationRevocationCheck(redisClient rueidis.Client) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims := GetUserClaims(r.Context())
			if claims != nil && claims.ActorUserID != "" && claims.JTI != "" && redisClient != nil {
				n, err := redisClient.Do(r.Context(), redisClient.B().Exists().Key("revoked:jti:"+claims.JTI).Build()).AsInt64()
				if err == nil && n > 0 {
					WriteRFC7807(w, http.StatusUnauthorized, "session_revoked", "this impersonation session has been ended")
					return
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}
