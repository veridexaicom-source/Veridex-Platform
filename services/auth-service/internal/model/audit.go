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

type AuditQuery struct {
	UserID   *uuid.UUID `json:"user_id,omitempty"`
	TenantID *uuid.UUID `json:"tenant_id,omitempty"`
	Action   string     `json:"action,omitempty"`
	DateFrom *time.Time `json:"date_from,omitempty"`
	DateTo   *time.Time `json:"date_to,omitempty"`
	Cursor   string     `json:"cursor,omitempty"`
	Limit    int        `json:"limit,omitempty"`
}
