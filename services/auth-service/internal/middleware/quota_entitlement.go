package middleware

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/store"
)

// QuotaAndEntitlement is D171/D178 (Phase 13a): both checks run in the same
// request-scoped middleware, entitlement-then-quota -- a request for a
// capability the tenant's license doesn't include is rejected with 403
// before quota is even consulted; a quota breach returns 429 with a
// Retry-After header derived from the window.
//
// requiredCapability == "" skips the entitlement check entirely (routes with
// no license gate); quotaType == "" skips the quota check (routes with no
// metering).
func QuotaAndEntitlement(quotaStore *store.QuotaStore, requiredCapability, quotaType string, windowSize time.Duration, defaultLimit int64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims := GetUserClaims(r.Context())
			if claims == nil {
				WriteRFC7807(w, http.StatusUnauthorized, "unauthorized", "authentication required")
				return
			}
			tenantID, err := uuid.Parse(claims.TenantID)
			if err != nil {
				WriteRFC7807(w, http.StatusBadRequest, "invalid-tenant", "invalid tenant claim")
				return
			}

			if requiredCapability != "" {
				ent, err := quotaStore.GetEntitlement(r.Context(), tenantID)
				if err != nil || !hasCapability(ent.License.Capabilities, requiredCapability) {
					WriteRFC7807(w, http.StatusForbidden, "entitlement-required",
						fmt.Sprintf("tenant license does not include capability %q", requiredCapability))
					return
				}
			}

			if quotaType != "" {
				windowStart := time.Now().Truncate(windowSize)
				result, err := quotaStore.CheckAndConsume(r.Context(), tenantID, quotaType, windowStart, windowSize, defaultLimit)
				if err != nil {
					WriteRFC7807(w, http.StatusInternalServerError, "quota-check-failed", err.Error())
					return
				}
				if !result.Allowed {
					w.Header().Set("Retry-After", strconv.Itoa(int(time.Until(result.WindowEnd).Seconds())))
					WriteRFC7807(w, http.StatusTooManyRequests, "quota-exceeded",
						fmt.Sprintf("%s quota exceeded (%d/%d this window)", quotaType, result.Used, result.Limit))
					return
				}
			}

			next.ServeHTTP(w, r)
		})
	}
}

func hasCapability(capabilities []string, want string) bool {
	for _, c := range capabilities {
		if c == want {
			return true
		}
	}
	return false
}
