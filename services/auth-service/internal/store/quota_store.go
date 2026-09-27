package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
)

type QuotaStore struct {
	pool *pgxpool.Pool
}

func NewQuotaStore(pool *pgxpool.Pool) *QuotaStore {
	return &QuotaStore{pool: pool}
}

// CheckAndConsume atomically increments usage for the current window and
// reports whether the request is within limit. First use of a given
// (tenant, quota_type, window) seeds limit_value from defaultLimit; a
// later change to defaultLimit does not retroactively change an
// already-seeded window's limit (matches how a rate window naturally
// behaves -- mid-window limit changes take effect on the NEXT window).
//
// Uses a single INSERT ... ON CONFLICT ... WHERE ... RETURNING statement so
// the check-and-increment is atomic under concurrent requests (no
// read-then-write race): if the WHERE clause's guard fails (usage already
// at/over limit), the UPDATE is skipped, RETURNING yields no row, and this
// is treated as a breach without a second round-trip.
func (s *QuotaStore) CheckAndConsume(ctx context.Context, tenantID uuid.UUID, quotaType string, windowStart time.Time, windowSize time.Duration, defaultLimit int64) (model.QuotaCheckResult, error) {
	var used, limit int64
	err := db(ctx, s.pool).QueryRow(ctx, `
		INSERT INTO tenant_quota_usage (tenant_id, quota_type, window_start, used, limit_value)
		VALUES ($1, $2, $3, 1, $4)
		ON CONFLICT (tenant_id, quota_type, window_start) DO UPDATE
			SET used = tenant_quota_usage.used + 1
			WHERE tenant_quota_usage.used < tenant_quota_usage.limit_value
		RETURNING used, limit_value`,
		tenantID, quotaType, windowStart, defaultLimit,
	).Scan(&used, &limit)

	if errors.Is(err, pgx.ErrNoRows) {
		// The WHERE guard failed: the row exists and is already at/over
		// its limit. Fetch the real used/limit for an accurate Retry-After.
		if selErr := db(ctx, s.pool).QueryRow(ctx,
			`SELECT used, limit_value FROM tenant_quota_usage WHERE tenant_id = $1 AND quota_type = $2 AND window_start = $3`,
			tenantID, quotaType, windowStart,
		).Scan(&used, &limit); selErr != nil {
			return model.QuotaCheckResult{}, fmt.Errorf("read breached quota row: %w", selErr)
		}
		return model.QuotaCheckResult{Allowed: false, Used: used, Limit: limit, WindowEnd: windowStart.Add(windowSize)}, nil
	}
	if err != nil {
		return model.QuotaCheckResult{}, fmt.Errorf("check-and-consume quota: %w", err)
	}
	return model.QuotaCheckResult{Allowed: true, Used: used, Limit: limit, WindowEnd: windowStart.Add(windowSize)}, nil
}

func (s *QuotaStore) GetEntitlement(ctx context.Context, tenantID uuid.UUID) (*model.TenantEntitlement, error) {
	var e model.TenantEntitlement
	var lic model.License
	err := db(ctx, s.pool).QueryRow(ctx, `
		SELECT te.tenant_id, te.license_id, te.updated_at, l.id, l.name, l.capabilities
		FROM tenant_entitlements te JOIN licenses l ON l.id = te.license_id
		WHERE te.tenant_id = $1`,
		tenantID,
	).Scan(&e.TenantID, &e.LicenseID, &e.UpdatedAt, &lic.ID, &lic.Name, &lic.Capabilities)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("no entitlement configured for tenant")
		}
		return nil, fmt.Errorf("get entitlement: %w", err)
	}
	e.License = &lic
	return &e, nil
}

func (s *QuotaStore) SetEntitlement(ctx context.Context, tenantID uuid.UUID, licenseName string) error {
	var licenseID uuid.UUID
	if err := db(ctx, s.pool).QueryRow(ctx, `SELECT id FROM licenses WHERE name = $1`, licenseName).Scan(&licenseID); err != nil {
		return fmt.Errorf("look up license %q: %w", licenseName, err)
	}
	_, err := db(ctx, s.pool).Exec(ctx, `
		INSERT INTO tenant_entitlements (tenant_id, license_id, updated_at) VALUES ($1, $2, now())
		ON CONFLICT (tenant_id) DO UPDATE SET license_id = $2, updated_at = now()`,
		tenantID, licenseID,
	)
	if err != nil {
		return fmt.Errorf("set entitlement: %w", err)
	}
	return nil
}
