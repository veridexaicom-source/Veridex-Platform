package middleware

import (
	"context"
	"errors"
	"net/http"
)

// RevocationChecker is the revocation copy ForwardAuth reads
// (handler.NewRedisRevocationChecker satisfies it). Declared here, not
// imported, because handler imports middleware.
type RevocationChecker interface {
	IsRevoked(ctx context.Context, jti string) (bool, error)
	IsUserRevoked(ctx context.Context, userID string, issuedAt int64) (bool, error)
	Loaded(ctx context.Context) (bool, error)
}

var errRevocationCopyNotLoaded = errors.New("revocation copy not loaded in Redis")

// RevocationCheck applies to auth-service's own authenticated routes the
// same revocation decisions ForwardAuth applies to everything behind it
// (docs/architecture/oidc-sso.md gap G11). Without it a token revoked by a
// logout, a refresh-token replay, an ended impersonation session or a
// tenant lockout kept working on these routes until it expired.
//
// Runs after JWTValidation. In ForwardAuth's order: the token's JTI, then
// the user's cutoff (tokens issued at or before it), then the marker that
// says Redis holds the whole record (unit 52 D17). Fail closed: a Redis
// error or a missing marker answers 503, never a pass (gate ledger O35).
// A nil checker (no Redis configured, local development) passes through.
func RevocationCheck(c RevocationChecker) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		if c == nil {
			return next
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims := GetUserClaims(r.Context())
			if claims == nil {
				// JWTValidation always sets claims before this runs; a request
				// without them was not authenticated here.
				WriteRFC7807(w, http.StatusUnauthorized, "missing_authorization", "authentication is required")
				return
			}
			ctx := r.Context()
			if claims.JTI != "" {
				revoked, err := c.IsRevoked(ctx, claims.JTI)
				if err != nil {
					revocationUnavailable(w, r, err)
					return
				}
				if revoked {
					WriteRFC7807(w, http.StatusUnauthorized, "token-revoked", "token has been revoked")
					return
				}
			}
			if claims.UserID != "" {
				revoked, err := c.IsUserRevoked(ctx, claims.UserID, claims.IssuedAt)
				if err != nil {
					revocationUnavailable(w, r, err)
					return
				}
				if revoked {
					WriteRFC7807(w, http.StatusUnauthorized, "token-revoked", "token has been revoked")
					return
				}
			}
			loaded, err := c.Loaded(ctx)
			if err == nil && !loaded {
				err = errRevocationCopyNotLoaded
			}
			if err != nil {
				revocationUnavailable(w, r, err)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func revocationUnavailable(w http.ResponseWriter, r *http.Request, err error) {
	WriteProblemLogged(w, r, http.StatusServiceUnavailable, "revocation-unavailable",
		"token revocation status cannot be checked; try again shortly", err)
}
