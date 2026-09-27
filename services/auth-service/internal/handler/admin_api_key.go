package handler

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"github.com/go-chi/chi/v5"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

type AdminAPIKeyHandler struct {
	apiKeyStore *store.APIKeyStore
}

func NewAdminAPIKeyHandler(apiKeyStore *store.APIKeyStore) *AdminAPIKeyHandler {
	return &AdminAPIKeyHandler{apiKeyStore: apiKeyStore}
}

func (h *AdminAPIKeyHandler) List(w http.ResponseWriter, r *http.Request) {
	userIDStr := r.URL.Query().Get("user_id")
	if userIDStr == "" {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "missing-param", "user_id query parameter is required")
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-user-id", "invalid user_id")
		return
	}

	keys, err := h.apiKeyStore.List(r.Context(), userID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "list-failed", err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(keys)
}

func (h *AdminAPIKeyHandler) Create(w http.ResponseWriter, r *http.Request) {
	userIDStr := r.URL.Query().Get("user_id")
	if userIDStr == "" {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "missing-param", "user_id query parameter is required")
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-user-id", "invalid user_id")
		return
	}

	var req model.CreateAPIKeyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "invalid request body")
		return
	}
	if req.Name == "" {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "missing-field", "name is required")
		return
	}
	if len(req.Scopes) == 0 {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "missing-field", "scopes is required")
		return
	}

	key, err := h.apiKeyStore.Create(r.Context(), userID, &req)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "create-failed", err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(key)
}

func (h *AdminAPIKeyHandler) Delete(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	keyID, err := uuid.Parse(idStr)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-id", "invalid API key ID")
		return
	}

	if err := h.apiKeyStore.Delete(r.Context(), keyID); err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "delete-failed", err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
