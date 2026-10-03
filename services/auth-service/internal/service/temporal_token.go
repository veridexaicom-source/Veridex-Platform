package service

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/lestrrat-go/jwx/v2/jwt"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/workloadidentity"
)

// temporalTokenTTL bounds a Temporal token's life. Clients refresh before
// expiry; a stolen token is useful for at most this long (threat model TM-5).
const temporalTokenTTL = 5 * time.Minute

// temporalWorkloadPermissions is the ONE place that decides which workload
// gets which Temporal permissions (Temporal client-auth plan TA-2; gate
// ledger O22 D1). Keys are "<namespace>/<serviceaccount>" from a verified
// projected ServiceAccount token; values are Temporal default-authorizer
// permissions, "<temporal-namespace>:<read|write|worker|admin>".
//
// Least privilege (threat model TM-7): add an entry only when the workload
// exists and its exact need is known.
//
// Temporal's default authorizer (server v1.31.2, common/authorization)
// ranks roles worker < read < write < admin and allows a call when the
// caller's role is at least the API's required one. `worker` is below
// `read`, so it is refused every namespace API, polling included: polling,
// completing tasks and starting workflows need `write`. Namespace
// registration needs `admin`. Checked against that code, not the docs
// (docs/evidence/temporal-auth/ta2-permissions-2026-10-03.md).
var temporalWorkloadPermissions = map[string][]string{
	// The phase T0 heartbeat worker (unit 66): polls and completes tasks,
	// and starts its own HeartbeatWorkflow chain, in `veridex`.
	"veridex-workers/temporal-worker": {"veridex:write"},
	// The Sync-hook Job that registers the `veridex` namespace (TA-2 D10):
	// DescribeNamespace, then RegisterNamespace if missing.
	"veridex-workers/temporal-namespace-init": {"veridex:admin"},
	// The Temporal web UI's token proxy (D11), in the temporal-web pod: a
	// dedicated read-only token (gate ledger O22 D2, amended by O25). The UI
	// calls the cluster-scoped GetClusterInfo and ListNamespaces on every
	// page load, which a namespace role is refused, so it holds Temporal's
	// system read role: read in every namespace, no write and no admin
	// (docs/evidence/temporal-auth/ta2-ui-token-proxy-2026-10-03.md).
	"veridex-messaging/temporal-web": {"temporal-system:read"},
}

// TemporalPermissionsFor returns the permissions a workload may hold, and
// whether it may hold any.
func TemporalPermissionsFor(id workloadidentity.Identity) ([]string, bool) {
	p, ok := temporalWorkloadPermissions[id.Key()]
	if !ok {
		return nil, false
	}
	return append([]string(nil), p...), true
}

// MintTemporalToken issues a short-lived JWT that Temporal's default JWT
// claim mapper reads: audience `audience` (temporal-frontend, distinct from
// every other token this service signs, so a user token can never be
// replayed against Temporal and a Temporal token is refused everywhere
// else), and the workload's permissions in the `permissions` claim. Signed
// with the same key, so Temporal verifies it through this service's JWKS.
//
// It carries no tenant_id: the service's own ValidateToken requires one, a
// second reason this token is useless outside Temporal.
func (s *TokenService) MintTemporalToken(id workloadidentity.Identity, audience string) (token string, expiresIn int, jti string, perms []string, err error) {
	if audience == "" || audience == s.audience {
		return "", 0, "", nil, fmt.Errorf("temporal token audience must be set and distinct from %q", s.audience)
	}
	perms, ok := TemporalPermissionsFor(id)
	if !ok {
		return "", 0, "", nil, fmt.Errorf("workload %s holds no Temporal permissions", id.Key())
	}
	now := time.Now()
	jti = uuid.New().String()
	tok, err := jwt.NewBuilder().
		Subject(id.Subject()).
		Issuer(s.issuer).
		Audience([]string{audience}).
		Expiration(now.Add(temporalTokenTTL)).
		IssuedAt(now).
		NotBefore(now).
		JwtID(jti).
		Claim("token_type", "temporal_workload").
		Claim("permissions", perms).
		Build()
	if err != nil {
		return "", 0, "", nil, fmt.Errorf("build temporal jwt: %w", err)
	}
	signed, err := jwt.Sign(tok, jwt.WithKey(s.signingKey.Algorithm(), s.signingKey))
	if err != nil {
		return "", 0, "", nil, fmt.Errorf("sign temporal jwt: %w", err)
	}
	return string(signed), int(temporalTokenTTL.Seconds()), jti, perms, nil
}
