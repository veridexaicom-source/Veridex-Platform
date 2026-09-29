package model

import (
	"time"

	"github.com/google/uuid"
)

type AuditEntry struct {
	ID            uuid.UUID              `json:"id"`
	TenantID      uuid.UUID              `json:"tenant_id"`
	UserID        *uuid.UUID             `json:"user_id,omitempty"`
	Action        string                 `json:"action"`
	ResourceType  string                 `json:"resource_type"`
	ResourceID    string                 `json:"resource_id"`
	Metadata      map[string]interface{} `json:"metadata,omitempty"`
	PrevHash      string                 `json:"prev_hash"`
	CurrentHash   string                 `json:"current_hash"`
	HMACSignature string                 `json:"hmac_signature"`
	CreatedAt     time.Time              `json:"created_at"`
}

// AuditCheckpoint is a signed record of the audit chain head at a moment
// (migration 038). The same JSON is the object copied to the WORM bucket, so
// a verifier can check it from the object alone. UploadedAt is local state:
// when the WORM copy was confirmed.
type AuditCheckpoint struct {
	Seq                int64      `json:"seq"`
	CreatedAt          time.Time  `json:"created_at"`
	HeadHash           string     `json:"head_hash"`
	RowCount           int64      `json:"row_count"`
	PrevCheckpointHash string     `json:"prev_checkpoint_hash"`
	CheckpointHash     string     `json:"checkpoint_hash"`
	HMACSignature      string     `json:"hmac_signature"`
	UploadedAt         *time.Time `json:"uploaded_at,omitempty"`
}

type AuditQuery struct {
	UserID   *uuid.UUID `json:"user_id,omitempty"`
	TenantID *uuid.UUID `json:"tenant_id,omitempty"`
	Action   string     `json:"action,omitempty"`
	DateFrom *time.Time `json:"date_from,omitempty"`
	DateTo   *time.Time `json:"date_to,omitempty"`
	Cursor   string     `json:"cursor,omitempty"`
	Limit    int        `json:"limit,omitempty"`
}
