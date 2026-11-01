package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

type AdminRoleHandler struct {
	roleStore *store.RoleStore
	permStore *store.PermissionStore
}

func NewAdminRoleHandler(roleStore *store.RoleStore, permStore *store.PermissionStore) *AdminRoleHandler {
	return &AdminRoleHandler{
		roleStore: roleStore,
		permStore: permStore,
	}
}

func (h *AdminRoleHandler) List(w http.ResponseWriter, r *http.Request) {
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

	roles, err := h.roleStore.List(r.Context(), tenantID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "list-failed", err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(roles)
}

func (h *AdminRoleHandler) Create(w http.ResponseWriter, r *http.Request) {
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

	var req model.CreateRoleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "invalid request body")
		return
	}
	if req.Name == "" {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "missing-field", "name is required")
		return
	}

	role, err := h.roleStore.Create(r.Context(), tenantID, &req)
	if err != nil {
		if errors.Is(err, store.ErrReservedRoleName) {
			// A tenant admin (this route is tenant-scoped -- tenantID above
			// is the caller's OWN tenant from verified claims, never
			// client-supplied) attempting to create a role literally named
			// "superadmin"/"tenant-admin" outside the system tenant. Found
			// by T-14c's independent security review, 2026-08-12: every
			// downstream consumer of these two names (this service's own
			// token-minting scope grant, hitl-service's break-glass
			// authority-domain classification) trusts them as a bare string
			// match with no tenant-awareness of its own -- this is where
			// that trust is actually earned.
			middleware.WriteRFC7807(w, http.StatusUnprocessableEntity, "reserved-role-name", err.Error())
			return
		}
		if errors.Is(err, store.ErrInvalidRoleName) {
			// Platform scope names and control or format characters
			// (AUTH-ROLE-1, R2), mapped as tenant_admin.go maps them.
			middleware.WriteRFC7807(w, http.StatusUnprocessableEntity, "invalid-role-name", err.Error())
			return
		}
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "create-failed", err.Error())
		return
	}

	for _, permID := range req.Permissions {
		_ = h.roleStore.AddPermission(r.Context(), role.ID, permID)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(role)
}

func (h *AdminRoleHandler) Delete(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	roleID, err := uuid.Parse(idStr)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-id", "invalid role ID")
		return
	}

	if err := h.roleStore.Delete(r.Context(), roleID); err != nil {
		if errors.Is(err, store.ErrSystemRole) {
			middleware.WriteRFC7807(w, http.StatusUnprocessableEntity, "system-role", err.Error())
			return
		}
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "delete-failed", err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
