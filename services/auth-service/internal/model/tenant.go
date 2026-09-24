package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type Tenant struct {
	ID        uuid.UUID  `json:"id"`
	Name      string     `json:"name"`
	Slug      string     `json:"slug"`
	Status    string     `json:"status"`
	Type      string     `json:"type"`
	Settings  JSONB      `json:"settings"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
}

// CreateTenantRequest.Type is admin-settable so acceptance/load-test tenants
// can be marked 'test' at creation time (migration 025); empty defaults to
// 'customer' in TenantStore.Create.
type CreateTenantRequest struct {
	Name     string `json:"name" validate:"required"`
	Slug     string `json:"slug" validate:"required"`
	Type     string `json:"type,omitempty" validate:"omitempty,oneof=customer test"`
	Settings JSONB  `json:"settings,omitempty"`
}

type UpdateTenantRequest struct {
	Name     *string `json:"name,omitempty"`
	Status   *string `json:"status,omitempty"`
	Settings *JSONB  `json:"settings,omitempty"`
}

// TenantAdminSettings is the per-tenant configuration surface managed by
// tenant admins via /v1/tenant/settings (Phase 3a.5, migration 013).
type TenantAdminSettings struct {
	TenantID          uuid.UUID       `json:"tenant_id"`
	SSOEnabled        bool            `json:"sso_enabled"`
	SSOConfig         json.RawMessage `json:"sso_config,omitempty"`
	DataRetentionDays int             `json:"data_retention_days"`
	FeatureFlags      json.RawMessage `json:"feature_flags"`
	UpdatedBy         *uuid.UUID      `json:"updated_by,omitempty"`
	UpdatedAt         time.Time       `json:"updated_at"`
}

type UpdateTenantAdminSettingsRequest struct {
	SSOEnabled        *bool           `json:"sso_enabled,omitempty"`
	SSOConfig         json.RawMessage `json:"sso_config,omitempty"`
	DataRetentionDays *int            `json:"data_retention_days,omitempty"`
	FeatureFlags      json.RawMessage `json:"feature_flags,omitempty"`
}
