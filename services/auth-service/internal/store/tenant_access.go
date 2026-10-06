package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

// A tenant that is not active, or is deleted, locks its users out entirely
// (owner decision 2026-10-06, docs/architecture/oidc-sso.md gap G3):
//
//   - no new tokens by any path: GenerateTokenPair asks TenantIsActive;
//   - existing access tokens revoked: every change away from active writes a
//     cutoff for each of the tenant's users, in the same transaction as the
//     change, into the durable record unit 52 D16 added
//     (access_token_cutoffs). RevocationSync copies it into Redis within one
//     interval (15 s), where ForwardAuth enforces it.
//
// The system tenant holds the platform's superadmins and can never be taken
// out of active.

// ErrSystemTenantImmutable refuses suspending, deprovisioning or deleting
// the system tenant.
var ErrSystemTenantImmutable = errors.New("the system tenant cannot be suspended, deprovisioned or deleted")

// tenantCutoffMargin places the cutoff after the moment of the change, so a
// token minted by a login that read the tenant as active just before the
// change committed is still covered (ForwardAuth revokes iat <= cutoff, in
// seconds).
const tenantCutoffMargin = 30 * time.Second

// defaultCutoffTTL is the access-token lifetime assumed when a store was not
// given the real one (WithAccessTokenTTL). It is the longest TOKEN_TTL
// config.Load allows, so a row never expires before the tokens it covers.
const defaultCutoffTTL = 24 * time.Hour

// cutoffLifetime is how long after the change a cutoff row must live: the
// margin plus the access-token lifetime. Rows are kept no longer than that,
// because RevocationSync re-copies every unexpired row on every tick.
func cutoffLifetime(accessTTL time.Duration) time.Duration {
	if accessTTL <= 0 {
		accessTTL = defaultCutoffTTL
	}
	return tenantCutoffMargin + accessTTL
}

type execer interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// guardSystemTenant refuses a change that would take the system tenant out
// of active.
func guardSystemTenant(id uuid.UUID) error {
	if id == systemTenantID {
		return ErrSystemTenantImmutable
	}
	return nil
}

// revokeTenantAccessTx writes an access-token cutoff for every user of
// tenantID, keeping the later value where one exists. Run it in the same
// transaction as the status change. It runs under the caller's scope:
// platform scope for the admin, service and workload routes that change a
// tenant's status.
func revokeTenantAccessTx(ctx context.Context, tx execer, tenantID uuid.UUID, accessTTL time.Duration) error {
	if _, err := tx.Exec(ctx,
		`INSERT INTO access_token_cutoffs (user_id, tenant_id, cutoff_at, expires_at)
		 SELECT id, tenant_id,
		        clock_timestamp() + make_interval(secs => $2),
		        clock_timestamp() + make_interval(secs => $3)
		 FROM users WHERE tenant_id = $1
		 ON CONFLICT (user_id) DO UPDATE SET
		     cutoff_at  = GREATEST(access_token_cutoffs.cutoff_at, EXCLUDED.cutoff_at),
		     expires_at = GREATEST(access_token_cutoffs.expires_at, EXCLUDED.expires_at)`,
		tenantID, tenantCutoffMargin.Seconds(), cutoffLifetime(accessTTL).Seconds(),
	); err != nil {
		return fmt.Errorf("revoke tenant access: %w", err)
	}
	return nil
}

// TenantIsActive reports whether tenantID exists, is active and is not
// deleted, under ctx's scope. A tenant the caller cannot see counts as not
// active, so the check fails closed.
func (s *UserStore) TenantIsActive(ctx context.Context, tenantID uuid.UUID) (bool, error) {
	var active bool
	err := db(ctx, s.pool).QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM tenants WHERE id = $1 AND status = 'active' AND deleted_at IS NULL)`,
		tenantID,
	).Scan(&active)
	if err != nil {
		return false, fmt.Errorf("read tenant status: %w", err)
	}
	return active, nil
}
