package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/service"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

// UserAPIKeyHandler is the self-service counterpart to AdminAPIKeyHandler:
// every operation is scoped to the caller's own JWT user ID, never to an
// arbitrary user_id supplied by the client.
type UserAPIKeyHandler struct {
	apiKeyStore *store.APIKeyStore
	auditSvc    *service.AuditService
}

func NewUserAPIKeyHandler(apiKeyStore *store.APIKeyStore, auditSvc *service.AuditService) *UserAPIKeyHandler {
	return &UserAPIKeyHandler{apiKeyStore: apiKeyStore, auditSvc: auditSvc}
}

func callerUserID(r *http.Request) (uuid.UUID, bool) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		return uuid.Nil, false
	}
	id, err := uuid.Parse(claims.UserID)
	if err != nil {
		return uuid.Nil, false
	}
	return id, true
}

func (h *UserAPIKeyHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := callerUserID(r)
	if !ok {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "missing-claims", "no authenticated user")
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

func (h *UserAPIKeyHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := callerUserID(r)
	if !ok {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "missing-claims", "no authenticated user")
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

	claims := middleware.GetUserClaims(r.Context())
	tenantID, _ := uuid.Parse(claims.TenantID)
	h.auditSvc.Log(r.Context(), model.AuditEntry{
		TenantID:     tenantID,
		UserID:       &userID,
		Action:       "api_key.created",
		ResourceType: "api_key",
		ResourceID:   key.ID.String(),
		Metadata:     map[string]interface{}{"name": key.Name},
	})

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(key)
}

func (h *UserAPIKeyHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := callerUserID(r)
	if !ok {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "missing-claims", "no authenticated user")
		return
	}

	idStr := chi.URLParam(r, "id")
	keyID, err := uuid.Parse(idStr)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-id", "invalid API key ID")
		return
	}

	deleted, err := h.apiKeyStore.DeleteOwned(r.Context(), keyID, userID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "delete-failed", err.Error())
		return
	}
	if !deleted {
		middleware.WriteRFC7807(w, http.StatusNotFound, "not-found", "API key not found")
		return
	}

	claims := middleware.GetUserClaims(r.Context())
	tenantID, _ := uuid.Parse(claims.TenantID)
	h.auditSvc.Log(r.Context(), model.AuditEntry{
		TenantID:     tenantID,
		UserID:       &userID,
		Action:       "api_key.revoked",
		ResourceType: "api_key",
		ResourceID:   keyID.String(),
	})

	w.WriteHeader(http.StatusNoContent)
}

// Rotate revokes the existing key and issues a replacement with the same
// name/scopes/expiry, atomically from the caller's point of view: the old
// key is deleted only after the new one is successfully created, so a
// mid-request failure never leaves the caller with zero valid keys silently.
func (h *UserAPIKeyHandler) Rotate(w http.ResponseWriter, r *http.Request) {
	userID, ok := callerUserID(r)
	if !ok {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "missing-claims", "no authenticated user")
		return
	}

	idStr := chi.URLParam(r, "id")
	keyID, err := uuid.Parse(idStr)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-id", "invalid API key ID")
		return
	}

	existing, err := h.apiKeyStore.Get(r.Context(), keyID)
	if err != nil || existing.UserID != userID {
		middleware.WriteRFC7807(w, http.StatusNotFound, "not-found", "API key not found")
		return
	}

	newKey, err := h.apiKeyStore.Create(r.Context(), userID, &model.CreateAPIKeyRequest{
		Name:      existing.Name,
		Scopes:    existing.Scopes,
		ExpiresAt: existing.ExpiresAt,
	})
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "rotate-failed", err.Error())
		return
	}

	if _, err := h.apiKeyStore.DeleteOwned(r.Context(), keyID, userID); err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "rotate-failed", "created replacement but failed to revoke original: "+err.Error())
		return
	}

	claims := middleware.GetUserClaims(r.Context())
	tenantID, _ := uuid.Parse(claims.TenantID)
	h.auditSvc.Log(r.Context(), model.AuditEntry{
		TenantID:     tenantID,
		UserID:       &userID,
		Action:       "api_key.rotated",
		ResourceType: "api_key",
		ResourceID:   newKey.ID.String(),
		Metadata:     map[string]interface{}{"replaced_key_id": keyID.String()},
	})

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(newKey)
}
