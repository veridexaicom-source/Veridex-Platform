package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/redis/rueidis"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/auth"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/cache"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
)

// revocationChecker reports whether a token or user has been explicitly revoked.
// JTI revocation is per-token (specific access token revoked).
// User revocation is per-user, but scoped by issuedAt: only tokens minted
// AT OR BEFORE the stored revocation timestamp are revoked. A token minted by
// a fresh login/refresh that happens after that timestamp is unaffected —
// otherwise logging out (or revoking one session) would also lock the user
// out of any new login for the remainder of the revocation TTL window.
type revocationChecker interface {
	IsRevoked(ctx context.Context, jti string) (bool, error)
	IsUserRevoked(ctx context.Context, userID string, issuedAt int64) (bool, error)
	// Loaded reports whether Redis holds the whole revocation record: false
	// after a restart or flush until RevocationSync has copied the database
	// back (unit 52 D17).
	Loaded(ctx context.Context) (bool, error)
}

// redisRevocationChecker checks Redis for token and user revocation entries.
//
// Key: revoked:jti:<jti>   — set by ImpersonationService.EndSession for the session's token.
// Key: revoked:user:<id>   — Unix-seconds timestamp of the revocation event, set by
//                            TokenService.Revoke / RevokeAllUserTokens on logout or replay.
//
// Fail-closed (unit 52 D11, gate ledger O35): a Redis error, or a cutoff value
// that does not parse, is returned as an error and Handle denies the request.
// Each Redis error is also counted here.
type redisRevocationChecker struct {
	client      rueidis.Client
	redisErrors prometheus.Counter
}

// NewRedisRevocationChecker wires the revocation checker against the shared Redis client.
//
// Registers via prometheus.Register (not promauto, which panics on a
// duplicate) and reuses the existing collector on AlreadyRegisteredError --
// the client library's own documented pattern for a constructor that may
// legitimately run more than once in a process. Production calls this
// exactly once at startup, so this changes nothing there; it matters for a
// second construction within one process, which multiple integration
// tests in this package now do independently (found when a second test
// constructing its own instance panicked the whole binary).
func NewRedisRevocationChecker(client rueidis.Client) *redisRevocationChecker {
	counter := prometheus.NewCounter(prometheus.CounterOpts{
		Name: "forward_auth_revocation_redis_errors_total",
		Help: "Total Redis errors during revocation checks; each one denied a ForwardAuth request (fail-closed)",
	})
	if err := prometheus.Register(counter); err != nil {
		if are, ok := err.(prometheus.AlreadyRegisteredError); ok {
			counter = are.ExistingCollector.(prometheus.Counter)
		} else {
			panic(err)
		}
	}
	return &redisRevocationChecker{
		client:      client,
		redisErrors: counter,
	}
}

func (c *redisRevocationChecker) IsRevoked(ctx context.Context, jti string) (bool, error) {
	key := fmt.Sprintf("revoked:jti:%s", jti)
	n, err := c.client.Do(ctx, c.client.B().Exists().Key(key).Build()).AsInt64()
	if err != nil {
		c.redisErrors.Inc()
		return false, err
	}
	return n > 0, nil
}

func (c *redisRevocationChecker) IsUserRevoked(ctx context.Context, userID string, issuedAt int64) (bool, error) {
	key := fmt.Sprintf("revoked:user:%s", userID)
	val, err := c.client.Do(ctx, c.client.B().Get().Key(key).Build()).ToString()
	if err != nil {
		if rueidis.IsRedisNil(err) {
			return false, nil
		}
		c.redisErrors.Inc()
		return false, err
	}
	revokedAt, err := strconv.ParseInt(val, 10, 64)
	if err != nil {
		// We write only Unix seconds here, so a value that does not parse
		// means the key was written by something else: deny rather than
		// guess (Handle treats any error as "cannot tell").
		return false, fmt.Errorf("revoked:user:%s holds a malformed cutoff: %w", userID, err)
	}
	return issuedAt <= revokedAt, nil
}

func (c *redisRevocationChecker) Loaded(ctx context.Context) (bool, error) {
	n, err := c.client.Do(ctx, c.client.B().Exists().Key(cache.RevocationMarkerKey).Build()).AsInt64()
	if err != nil {
		c.redisErrors.Inc()
		return false, err
	}
	return n > 0, nil
}

// noopRevocationChecker satisfies the interface when Redis is not configured.
// Safe to use in tests and local development where Redis may be absent.
type noopRevocationChecker struct{}

func (c *noopRevocationChecker) IsRevoked(_ context.Context, _ string) (bool, error) {
	return false, nil
}

func (c *noopRevocationChecker) IsUserRevoked(_ context.Context, _ string, _ int64) (bool, error) {
	return false, nil
}

func (c *noopRevocationChecker) Loaded(context.Context) (bool, error) { return true, nil }

// Interfaces below match the concrete implementations so the compiler enforces
// wiring correctness when main.go passes real dependencies.
type jwtValidator interface {
	ValidateToken(ctx context.Context, tokenStr string) (*auth.UserClaims, error)
}

type rbacPermissionCache interface {
	GetPermissions(ctx context.Context, userID uuid.UUID) ([]model.Permission, error)
}

type auditLogger interface {
	Log(ctx context.Context, entry model.AuditEntry) string
}

var (
	forwardAuthLatency = promauto.NewHistogram(prometheus.HistogramOpts{
		Name:    "forward_auth_duration_ms",
		Help:    "End-to-end latency of ForwardAuth handler in milliseconds",
		Buckets: []float64{1, 5, 10, 25, 50, 100, 250, 500, 1000},
	})
	forwardAuthResults = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "forward_auth_results_total",
		Help: "ForwardAuth outcomes labelled by result (ok, invalid_token, revoked, missing_token, revocation_unavailable, rbac_cache_error)",
	}, []string{"result"})
)

type ForwardAuthHandler struct {
	jwtService        jwtValidator
	rbacCache         rbacPermissionCache
	auditService      auditLogger
	revocationChecker revocationChecker
}

// NewForwardAuthHandler constructs the handler. Pass NewRedisRevocationChecker in
// production and noopRevocationChecker{} in tests without Redis.
func NewForwardAuthHandler(
	jwtService jwtValidator,
	rbacCache rbacPermissionCache,
	auditService auditLogger,
	revocationChecker revocationChecker,
) *ForwardAuthHandler {
	return &ForwardAuthHandler{
		jwtService:        jwtService,
		rbacCache:         rbacCache,
		auditService:      auditService,
		revocationChecker: revocationChecker,
	}
}

func (h *ForwardAuthHandler) Handle(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	defer func() {
		forwardAuthLatency.Observe(float64(time.Since(start).Milliseconds()))
	}()

	tokenStr := extractBearerToken(r)
	if tokenStr == "" {
		forwardAuthResults.WithLabelValues("missing_token").Inc()
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "missing-token", "Bearer token is required")
		return
	}

	claims, err := h.jwtService.ValidateToken(r.Context(), tokenStr)
	if err != nil {
		forwardAuthResults.WithLabelValues("invalid_token").Inc()
		middleware.WriteProblemLogged(w, r, http.StatusUnauthorized, "invalid-token", "invalid or expired token", err)
		return
	}

	// Check per-token JTI revocation (written when an impersonation session ends).
	if claims.JTI != "" {
		revoked, err := h.revocationChecker.IsRevoked(r.Context(), claims.JTI)
		if err != nil {
			denyRevocationUnavailable(w, r, err)
			return
		}
		if revoked {
			forwardAuthResults.WithLabelValues("revoked").Inc()
			middleware.WriteRFC7807(w, http.StatusUnauthorized, "token-revoked", "token has been revoked")
			return
		}
	}

	// Check user-level revocation — written by TokenService.Revoke on logout and by
	// TokenService.Refresh on replay detection. Invalidates all outstanding access
	// tokens issued at-or-before that event immediately rather than waiting for TTL
	// expiry; tokens issued by a later login/refresh are unaffected (see
	// revocationChecker's doc comment for why this must be time-scoped).
	if claims.UserID != "" {
		revoked, err := h.revocationChecker.IsUserRevoked(r.Context(), claims.UserID, claims.IssuedAt)
		if err != nil {
			denyRevocationUnavailable(w, r, err)
			return
		}
		if revoked {
			forwardAuthResults.WithLabelValues("revoked").Inc()
			middleware.WriteRFC7807(w, http.StatusUnauthorized, "token-revoked", "token has been revoked")
			return
		}
	}

	// Checked last, after the reads above: if Redis restarted at any point
	// before this, the marker is gone and the "not revoked" answers above may
	// come from an empty instance, so deny (unit 52 D17).
	loaded, err := h.revocationChecker.Loaded(r.Context())
	if err == nil && !loaded {
		err = errRevocationNotLoaded
	}
	if err != nil {
		denyRevocationUnavailable(w, r, err)
		return
	}

	requestID := r.Header.Get("X-Request-ID")
	if !validRequestID(requestID) {
		requestID = uuid.New().String()
	}

	userUUID, _ := uuid.Parse(claims.UserID)
	var roles []string
	if userUUID != uuid.Nil {
		// No JWT middleware on this route: scope the permission lookup to
		// the token's own tenant claim (RLS design, phase 3a).
		permissions, err := h.rbacCache.GetPermissions(middleware.ScopeToTenantClaim(r.Context(), claims.TenantID), userUUID)
		if err == nil {
			roleSet := make(map[string]struct{})
			for _, p := range permissions {
				// A legacy permission that breaks the field rules is
				// dropped, so every X-Roles element is one resource and one
				// action (AUTH-ROLE-1 plan review AR-Q13).
				if !store.ValidPermissionFields(p.ResourceType, p.Action) {
					continue
				}
				roleSet[p.ResourceType+":"+p.Action] = struct{}{}
			}
			for role := range roleSet {
				roles = append(roles, role)
			}
		} else {
			forwardAuthResults.WithLabelValues("rbac_cache_error").Inc()
		}
	}

	headers := map[string]string{
		"X-User-ID":       claims.UserID,
		"X-Tenant-ID":     claims.TenantID,
		"X-Roles":         strings.Join(roles, ","),
		"X-PII-Clearance": fmt.Sprintf("%d", claims.PIIClearance),
		"X-Request-ID":    requestID,
	}

	for k, v := range headers {
		w.Header().Set(k, v)
	}

	tenantUUID, _ := uuid.Parse(claims.TenantID)
	h.auditService.Log(r.Context(), model.AuditEntry{
		TenantID:     tenantUUID,
		ResourceType: "auth",
		ResourceID:   claims.UserID,
		Action:       "forward_auth",
		Metadata: map[string]interface{}{
			"request_id": requestID,
			"email":      claims.Email,
		},
		CreatedAt: time.Now(),
	})

	forwardAuthResults.WithLabelValues("ok").Inc()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(headers)
}

var errRevocationNotLoaded = errors.New("revocation record not loaded into Redis (marker missing)")

// denyRevocationUnavailable answers a request whose revocation state could
// not be read. 503, not 401: the token is not known to be bad, the check is
// unavailable, and a 401 would send clients into refresh and sign-in loops
// for the length of a Redis outage. Traefik passes any non-2xx back to the
// client without calling the backend, so this still denies.
func denyRevocationUnavailable(w http.ResponseWriter, r *http.Request, err error) {
	forwardAuthResults.WithLabelValues("revocation_unavailable").Inc()
	middleware.WriteProblemLogged(w, r, http.StatusServiceUnavailable, "revocation-unavailable", "token revocation could not be checked; retry shortly", err)
}

// validRequestID accepts a client-supplied X-Request-ID only if it is short
// and plain, since it is copied into the audit row and onto the backend
// request. Anything else is replaced with a generated ID.
func validRequestID(id string) bool {
	if id == "" || len(id) > 64 {
		return false
	}
	for _, c := range id {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-') {
			return false
		}
	}
	return true
}

func extractBearerToken(r *http.Request) string {
	auth := r.Header.Get("Authorization")
	if !strings.HasPrefix(auth, "Bearer ") {
		return ""
	}
	return strings.TrimPrefix(auth, "Bearer ")
}
