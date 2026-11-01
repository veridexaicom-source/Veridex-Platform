package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/go-chi/chi/v5"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

type AdminPermissionHandler struct {
	permStore *store.PermissionStore
}

func NewAdminPermissionHandler(permStore *store.PermissionStore) *AdminPermissionHandler {
	return &AdminPermissionHandler{permStore: permStore}
}

func (h *AdminPermissionHandler) List(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "unauthorized", "user claims not found")
		return
	}

	tenantID, err := uuid.Parse(claims.TenantID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-tenant", "invalid tenant ID in claims")
		return
	}

	permissions, err := h.permStore.List(r.Context(), tenantID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "list-failed", err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(permissions)
}

func (h *AdminPermissionHandler) Create(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "unauthorized", "user claims not found")
		return
	}

	tenantID, err := uuid.Parse(claims.TenantID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-tenant", "invalid tenant ID in claims")
		return
	}

	var req model.CreatePermissionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "invalid request body")
		return
	}
	if req.ResourceType == "" || req.Action == "" || req.Name == "" {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "missing-fields", "resource_type, action, and name are required")
		return
	}

	perm, err := h.permStore.Create(r.Context(), tenantID, &req)
	if err != nil {
		if errors.Is(err, store.ErrInvalidPermission) {
			middleware.WriteRFC7807(w, http.StatusUnprocessableEntity, "invalid-permission", err.Error())
			return
		}
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "create-failed", err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(perm)
}

func (h *AdminPermissionHandler) Delete(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	permID, err := uuid.Parse(idStr)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-id", "invalid permission ID")
		return
	}

	if err := h.permStore.Delete(r.Context(), permID); err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "delete-failed", err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
