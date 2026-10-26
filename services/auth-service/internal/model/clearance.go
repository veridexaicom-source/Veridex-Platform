package model

import (
	"time"

	"github.com/google/uuid"
)

// Classification levels of the ingestion D98 contract
// (schemas/ingestion/classification/v1/common.schema.json), lowest first.
// They are separate from PIIClearance, which is a different scale with a
// different meaning (plan AUTH-D98, C1).
const (
	LevelPublic        = "public"
	LevelInternal      = "internal"
	LevelConfidential  = "confidential"
	LevelRestricted    = "restricted"
	LevelExecutiveOnly = "executive_only"
)

var levelOrder = []string{LevelPublic, LevelInternal, LevelConfidential, LevelRestricted, LevelExecutiveOnly}

// LevelRank returns a level's position (public = 0) and whether it is a
// known level. It mirrors migration 042's auth_level_rank.
func LevelRank(level string) (int, bool) {
	for i, l := range levelOrder {
		if l == level {
			return i, true
		}
	}
	return 0, false
}

// Clearance is one user's D98 clearance state. A user with no row has the
// zero values below, read as public / public / epoch 0.
type Clearance struct {
	UserID             uuid.UUID  `json:"user_id"`
	TenantID           uuid.UUID  `json:"tenant_id"`
	ClearanceLevel     string     `json:"clearance_level"`
	MaxAssignableLevel string     `json:"max_assignable_level"`
	RevocationEpoch    int64      `json:"revocation_epoch"`
	UpdatedAt          *time.Time `json:"updated_at,omitempty"`
	UpdatedBy          *uuid.UUID `json:"updated_by,omitempty"`
}

// SetClearanceRequest is the body of both clearance endpoints.
type SetClearanceRequest struct {
	ClearanceLevel     string `json:"clearance_level"`
	MaxAssignableLevel string `json:"max_assignable_level"`
}
