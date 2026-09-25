package model

import (
	"time"

	"github.com/google/uuid"
)

// TenantStateTransition is D168 (Phase 13a): the audited Active -> Suspended
// -> Deprovisioned state machine, replacing tenants.status as a bare,
// independently-writable field. tenants.status is kept in sync (existing
// readers), but this table is now the source of truth for the transition
// itself and its grace period.
type TenantStateTransition struct {
	ID                uuid.UUID  `json:"id"`
	TenantID          uuid.UUID  `json:"tenant_id"`
	FromState         string     `json:"from_state"`
	ToState           string     `json:"to_state"`
	GracePeriodEndsAt *time.Time `json:"grace_period_ends_at,omitempty"`
	TransitionedBy    uuid.UUID  `json:"transitioned_by"`
	Reason            string     `json:"reason,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
}

type TransitionTenantStateRequest struct {
	ToState string `json:"to_state" validate:"required"` // "active" | "suspended" | "deprovisioned"
	Reason  string `json:"reason,omitempty"`
}
