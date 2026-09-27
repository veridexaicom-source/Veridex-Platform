package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
)

type TenantSettingsStore struct {
	pool *pgxpool.Pool
}

func NewTenantSettingsStore(pool *pgxpool.Pool) *TenantSettingsStore {
	return &TenantSettingsStore{pool: pool}
}

// Get returns the tenant's settings row, or defaults if none has been
// written yet — a tenant that never touched settings still gets a coherent
// GET response rather than a 404.
func (s *TenantSettingsStore) Get(ctx context.Context, tenantID uuid.UUID) (*model.TenantAdminSettings, error) {
	row := db(ctx, s.pool).QueryRow(ctx, `
		SELECT tenant_id, sso_enabled, sso_config, data_retention_days,
		       feature_flags, updated_by, updated_at
		FROM tenant_admin_settings
		WHERE tenant_id = $1`, tenantID)

	var out model.TenantAdminSettings
	var ssoConfig, featureFlags []byte
	err := row.Scan(&out.TenantID, &out.SSOEnabled, &ssoConfig,
		&out.DataRetentionDays, &featureFlags, &out.UpdatedBy, &out.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return &model.TenantAdminSettings{
			TenantID:          tenantID,
			SSOEnabled:        false,
			DataRetentionDays: 365,
			FeatureFlags:      json.RawMessage(`{}`),
		}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get tenant settings: %w", err)
	}
	if ssoConfig != nil {
		out.SSOConfig = json.RawMessage(ssoConfig)
	}
	if featureFlags != nil {
		out.FeatureFlags = json.RawMessage(featureFlags)
	}
	return &out, nil
}

// Upsert writes the tenant's settings row, creating it on first update.
func (s *TenantSettingsStore) Upsert(ctx context.Context, settings *model.TenantAdminSettings) (*model.TenantAdminSettings, error) {
	featureFlags := settings.FeatureFlags
	if featureFlags == nil {
		featureFlags = json.RawMessage(`{}`)
	}

	row := db(ctx, s.pool).QueryRow(ctx, `
		INSERT INTO tenant_admin_settings
			(tenant_id, sso_enabled, sso_config, data_retention_days, feature_flags, updated_by, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (tenant_id) DO UPDATE SET
			sso_enabled         = EXCLUDED.sso_enabled,
			sso_config          = EXCLUDED.sso_config,
			data_retention_days = EXCLUDED.data_retention_days,
			feature_flags       = EXCLUDED.feature_flags,
			updated_by          = EXCLUDED.updated_by,
			updated_at          = EXCLUDED.updated_at
		RETURNING tenant_id, sso_enabled, sso_config, data_retention_days,
		          feature_flags, updated_by, updated_at`,
		settings.TenantID, settings.SSOEnabled, []byte(settings.SSOConfig),
		settings.DataRetentionDays, []byte(featureFlags), settings.UpdatedBy, time.Now())

	var out model.TenantAdminSettings
	var ssoConfig, outFlags []byte
	err := row.Scan(&out.TenantID, &out.SSOEnabled, &ssoConfig,
		&out.DataRetentionDays, &outFlags, &out.UpdatedBy, &out.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("upsert tenant settings: %w", err)
	}
	if ssoConfig != nil {
		out.SSOConfig = json.RawMessage(ssoConfig)
	}
	if outFlags != nil {
		out.FeatureFlags = json.RawMessage(outFlags)
	}
	return &out, nil
}
