package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// SSOProvider is D164 (Phase 13a): a tenant-configured OIDC or SAML
// federated-login provider. Config holds provider_type-specific fields as
// JSON and never holds a secret. An OIDC client secret lives only in
// ClientSecretEncrypted (AES-256-GCM, see SSOService), which is never
// serialized; HasClientSecret tells an admin whether one is set.
type SSOProvider struct {
	ID              uuid.UUID       `json:"id"`
	TenantID        uuid.UUID       `json:"tenant_id"`
	ProviderType    string          `json:"provider_type"`
	DisplayName     string          `json:"display_name"`
	Config          json.RawMessage `json:"config"`
	Enabled         bool            `json:"enabled"`
	HasClientSecret bool            `json:"has_client_secret"`
	CreatedBy       uuid.UUID       `json:"created_by"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`

	ClientSecretEncrypted  *string `json:"-"`
	ClientSecretKeyVersion *int    `json:"-"`
}

// OIDCConfig is the shape Config holds when ProviderType == "oidc". The
// client secret is not part of it: it is sent as the request's
// client_secret field and stored encrypted, outside Config.
type OIDCConfig struct {
	Issuer   string `json:"issuer"`
	ClientID string `json:"client_id"`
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
	// ClientSecret is write-only: required for oidc, refused for saml.
	ClientSecret string `json:"client_secret,omitempty"`
}

type UpdateSSOProviderRequest struct {
	DisplayName *string          `json:"display_name,omitempty"`
	Config      *json.RawMessage `json:"config,omitempty"`
	Enabled     *bool            `json:"enabled,omitempty"`
	// ClientSecret, when set, replaces the stored oidc client secret.
	ClientSecret *string `json:"client_secret,omitempty"`
}
