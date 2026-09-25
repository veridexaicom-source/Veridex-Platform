package model

import (
	"time"

	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/google/uuid"
)

type WebAuthnCredentialRecord struct {
	ID           uuid.UUID           `json:"id"`
	UserID       uuid.UUID           `json:"user_id"`
	CredentialID string              `json:"credential_id"`
	Name         string              `json:"name"`
	Credential   webauthn.Credential `json:"-"`
	CreatedAt    time.Time           `json:"created_at"`
	LastUsedAt   *time.Time          `json:"last_used_at,omitempty"`
}

type RegisterWebAuthnFinishRequest struct {
	Name string `json:"name"`
}
