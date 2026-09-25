package model

import (
	"time"

	"github.com/google/uuid"
)

// D171/D178 (Phase 13a): real-time quota enforcement + license/entitlement
// gating, both evaluated in the same request-scoped middleware (entitlement
// first, then quota).

const (
	QuotaTypeAPICalls = "api_calls"
	QuotaTypeAITokens = "ai_tokens"
)

type QuotaCheckResult struct {
	Allowed   bool
	Used      int64
	Limit     int64
	WindowEnd time.Time
}

type License struct {
	ID           uuid.UUID `json:"id"`
	Name         string    `json:"name"`
	Capabilities []string  `json:"capabilities"`
}

type TenantEntitlement struct {
	TenantID  uuid.UUID `json:"tenant_id"`
	LicenseID uuid.UUID `json:"license_id"`
	License   *License  `json:"license,omitempty"`
	UpdatedAt time.Time `json:"updated_at"`
}
