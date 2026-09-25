package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/llmproviders"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/model"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/store"
)

// AdminLLMProviderHandler implements /v1/admin/llm-providers/* — lets an
// admin add a provider's API key, discover that provider's real available
// models, register the ones they choose with the LiteLLM Gateway, and
// remove them later. The provider API key itself is forwarded to
// rag-orchestrator (which forwards it to LiteLLM) and never stored here —
// only non-secret metadata (llmProviderStore) is persisted.
type AdminLLMProviderHandler struct {
	llmProviderStore *store.LLMProviderStore
	ragClient        *llmproviders.Client
}

func NewAdminLLMProviderHandler(llmProviderStore *store.LLMProviderStore, ragClient *llmproviders.Client) *AdminLLMProviderHandler {
	return &AdminLLMProviderHandler{llmProviderStore: llmProviderStore, ragClient: ragClient}
}

// Discover implements POST /v1/admin/llm-providers/discover: returns the
// provider's real available models for the given key. Nothing is persisted.
func (h *AdminLLMProviderHandler) Discover(w http.ResponseWriter, r *http.Request) {
	var req model.DiscoverLLMProviderModelsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "invalid request body")
		return
	}
	if req.ProviderType == "" || req.APIKey == "" {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "missing-fields", "provider_type and api_key are required")
		return
	}

	models, err := h.ragClient.Discover(r.Context(), llmproviders.DiscoverRequest{
		ProviderType: req.ProviderType,
		APIKey:       req.APIKey,
		APIBase:      req.APIBase,
	})
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadGateway, "discover-failed", err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"models": models})
}

// List implements GET /v1/admin/llm-providers/models: lists models already
// registered via this admin page (local metadata, not a live LiteLLM call).
func (h *AdminLLMProviderHandler) List(w http.ResponseWriter, r *http.Request) {
	models, err := h.llmProviderStore.List(r.Context())
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "list-failed", err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(models)
}

// Create implements POST /v1/admin/llm-providers/models: registers the
// chosen model with LiteLLM (via rag-orchestrator) and records its metadata.
func (h *AdminLLMProviderHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req model.AddLLMProviderModelRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "invalid request body")
		return
	}
	if req.ProviderType == "" || req.APIKey == "" || req.ModelID == "" || req.DisplayName == "" {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "missing-fields", "provider_type, api_key, model_id, and display_name are required")
		return
	}

	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		middleware.WriteRFC7807(w, http.StatusForbidden, "unauthorized", "authentication required")
		return
	}
	addedBy, err := uuid.Parse(claims.UserID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "invalid-actor", "could not resolve acting admin user")
		return
	}

	added, err := h.ragClient.AddModel(r.Context(), llmproviders.AddModelRequest{
		ProviderType: req.ProviderType,
		APIKey:       req.APIKey,
		APIBase:      req.APIBase,
		ModelID:      req.ModelID,
		DisplayName:  req.DisplayName,
	})
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadGateway, "register-failed", err.Error())
		return
	}

	row := model.LLMProviderModel{
		ID:             uuid.New(),
		ProviderType:   req.ProviderType,
		ModelID:        req.ModelID,
		DisplayName:    req.DisplayName,
		LiteLLMModelID: added.ModelID,
		AddedBy:        addedBy,
		CreatedAt:      time.Now(),
	}
	if err := h.llmProviderStore.Create(r.Context(), &row); err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "create-failed", err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(row)
}

// Delete implements DELETE /v1/admin/llm-providers/models/{id}: removes the
// model from LiteLLM (via rag-orchestrator) and its local metadata.
func (h *AdminLLMProviderHandler) Delete(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-id", "invalid model ID")
		return
	}

	litellmModelID, err := h.llmProviderStore.GetLiteLLMModelID(r.Context(), id)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusNotFound, "not-found", "model not found")
		return
	}

	if err := h.ragClient.DeleteModel(r.Context(), litellmModelID); err != nil {
		middleware.WriteRFC7807(w, http.StatusBadGateway, "delete-failed", err.Error())
		return
	}
	if err := h.llmProviderStore.Delete(r.Context(), id); err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "delete-failed", err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// GetDefault implements GET /v1/admin/llm-providers/default: the model_name
// currently used when a RAG query doesn't specify one.
func (h *AdminLLMProviderHandler) GetDefault(w http.ResponseWriter, r *http.Request) {
	defaultModel, err := h.ragClient.GetDefaultModel(r.Context())
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadGateway, "get-default-failed", err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"default_model": defaultModel})
}

type setDefaultModelRequest struct {
	ModelName string `json:"model_name"`
}

// SetDefault implements PUT /v1/admin/llm-providers/default: the "Set as
// Default" action. rag-orchestrator validates model_name against LiteLLM's
// live model list before persisting -- this handler just forwards the
// request and surfaces whatever error comes back.
func (h *AdminLLMProviderHandler) SetDefault(w http.ResponseWriter, r *http.Request) {
	var req setDefaultModelRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "invalid request body")
		return
	}
	if req.ModelName == "" {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "missing-field", "model_name is required")
		return
	}

	if err := h.ragClient.SetDefaultModel(r.Context(), req.ModelName); err != nil {
		middleware.WriteRFC7807(w, http.StatusBadGateway, "set-default-failed", err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
