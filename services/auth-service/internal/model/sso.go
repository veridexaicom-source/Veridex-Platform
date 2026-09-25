package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// SSOProvider is D164 (Phase 13a): a tenant-configured OIDC or SAML
// federated-login provider. Config holds provider_type-specific fields as
// JSON; secrets within it (OIDC client_secret, SAML signing material) are
// SealedSecret references, never plaintext, matching migration 019's comment.
type SSOProvider struct {
	ID           uuid.UUID       `json:"id"`
	TenantID     uuid.UUID       `json:"tenant_id"`
	ProviderType string          `json:"provider_type"`
	DisplayName  string          `json:"display_name"`
	Config       json.RawMessage `json:"config"`
	Enabled      bool            `json:"enabled"`
	CreatedBy    uuid.UUID       `json:"created_by"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
}

// OIDCConfig is the shape Config holds when ProviderType == "oidc".
type OIDCConfig struct {
	Issuer            string `json:"issuer"`
	ClientID          string `json:"client_id"`
	ClientSecretRef   string `json:"client_secret_ref"` // SealedSecret name, resolved at request time
	ClientSecretPlain string `json:"-"`                 // populated only after SealedSecret resolution, never (un)marshaled
}

// SAMLConfig is the shape Config holds when ProviderType == "saml".
type SAMLConfig struct {
	EntityID string `json:"entity_id"`
	SSOURL   string `json:"sso_url"`
	X509Cert string `json:"x509_cert"` // PEM-encoded IdP signing certificate
}

type CreateSSOProviderRequest struct {
	TenantID     uuid.UUID       `json:"tenant_id" validate:"required"`
	ProviderType string          `json:"provider_type" validate:"required"`
	DisplayName  string          `json:"display_name" validate:"required"`
	Config       json.RawMessage `json:"config" validate:"required"`
	Enabled      bool            `json:"enabled"`
}

type UpdateSSOProviderRequest struct {
	DisplayName *string          `json:"display_name,omitempty"`
	Config      *json.RawMessage `json:"config,omitempty"`
	Enabled     *bool            `json:"enabled,omitempty"`
}
