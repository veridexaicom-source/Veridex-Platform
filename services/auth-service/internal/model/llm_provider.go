package model

import (
	"time"

	"github.com/google/uuid"
)

// LLMProviderModel is a model an admin has registered with the LiteLLM
// Gateway via the /v1/admin/llm-providers API. Only non-secret metadata is
// stored here — the provider API key is forwarded to rag-orchestrator
// (which forwards it to LiteLLM) and never persisted by auth-service.
type LLMProviderModel struct {
	ID             uuid.UUID `json:"id"`
	ProviderType   string    `json:"provider_type"`
	ModelID        string    `json:"model_id"`
	DisplayName    string    `json:"display_name"`
	LiteLLMModelID string    `json:"litellm_model_id"`
	AddedBy        uuid.UUID `json:"added_by"`
	CreatedAt      time.Time `json:"created_at"`
}

// AddLLMProviderModelRequest is the admin API's request body for
// POST /v1/admin/llm-providers/models.
type AddLLMProviderModelRequest struct {
	ProviderType string `json:"provider_type"`
	APIKey       string `json:"api_key"`
	APIBase      string `json:"api_base,omitempty"`
	ModelID      string `json:"model_id"`
	DisplayName  string `json:"display_name"`
}

// DiscoverLLMProviderModelsRequest is the admin API's request body for
// POST /v1/admin/llm-providers/discover.
type DiscoverLLMProviderModelsRequest struct {
	ProviderType string `json:"provider_type"`
	APIKey       string `json:"api_key"`
	APIBase      string `json:"api_base,omitempty"`
}
