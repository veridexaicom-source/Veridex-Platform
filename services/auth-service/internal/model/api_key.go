package model

import (
	"time"

	"github.com/google/uuid"
)

type APIKey struct {
	ID         uuid.UUID  `json:"id"`
	UserID     uuid.UUID  `json:"user_id"`
	Name       string     `json:"name"`
	KeyPrefix  string     `json:"key_prefix"`
	KeyHash    string     `json:"-"`
	Scopes     []string   `json:"scopes"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty"`
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
}

// CreatedAPIKey is returned only from Create/Rotate: it carries the raw
// secret exactly once. It is never stored or retrievable again afterward.
type CreatedAPIKey struct {
	APIKey
	Secret string `json:"secret"`
}

type CreateAPIKeyRequest struct {
	Name      string     `json:"name" validate:"required"`
	Scopes    []string   `json:"scopes" validate:"required"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}
