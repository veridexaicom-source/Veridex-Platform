package model

import (
	"time"

	"github.com/google/uuid"
)

// TenantImpersonationSession is D170 (Phase 13a): time-limited, dual-actor-
// audited break-glass support access to a tenant's context.
type TenantImpersonationSession struct {
	ID           uuid.UUID  `json:"id"`
	TenantID     uuid.UUID  `json:"tenant_id"`
	ActorUserID  uuid.UUID  `json:"actor_user_id"`
	TargetUserID uuid.UUID  `json:"target_user_id"`
	Reason       string     `json:"reason"`
	StartedAt    time.Time  `json:"started_at"`
	ExpiresAt    time.Time  `json:"expires_at"`
	EndedAt      *time.Time `json:"ended_at,omitempty"`
	AuditRef     uuid.UUID  `json:"audit_ref"`
	// TokenJTI is the JTI of the access token minted for this session
	// (migration 027). Recorded at StartSession so EndSession can revoke the
	// token regardless of which admin ends the session -- the caller cannot
	// be relied on to present the impersonation token itself, because
	// AdminGuard would reject it for any non-admin target. uuid.Nil for
	// sessions created before migration 027. Never serialized: the JTI is an
	// internal revocation handle, not part of the session's public shape.
	TokenJTI uuid.UUID `json:"-"`
}

type StartImpersonationRequest struct {
	TargetUserID uuid.UUID `json:"target_user_id" validate:"required"`
	Reason       string    `json:"reason" validate:"required"`
}
