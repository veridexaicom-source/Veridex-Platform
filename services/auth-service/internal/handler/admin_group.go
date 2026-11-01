package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/service"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

type AdminGroupHandler struct {
	groupStore  *store.GroupStore
	userService *service.UserService
}

func NewAdminGroupHandler(groupStore *store.GroupStore, userService *service.UserService) *AdminGroupHandler {
	return &AdminGroupHandler{groupStore: groupStore, userService: userService}
}

func tenantIDFromClaims(r *http.Request) (uuid.UUID, bool) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		return uuid.Nil, false
	}
	id, err := uuid.Parse(claims.TenantID)
	if err != nil {
		return uuid.Nil, false
	}
	return id, true
}

func (h *AdminGroupHandler) List(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := tenantIDFromClaims(r)
	if !ok {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "unauthorized", "user claims not found")
		return
	}

	groups, err := h.groupStore.List(r.Context(), tenantID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "list-failed", err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(groups)
}

func (h *AdminGroupHandler) Create(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := tenantIDFromClaims(r)
	if !ok {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "unauthorized", "user claims not found")
		return
	}

	var req model.CreateGroupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "invalid request body")
		return
	}
	if req.Name == "" {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "missing-field", "name is required")
		return
	}

	group, err := h.groupStore.Create(r.Context(), tenantID, &req)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "create-failed", err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(group)
}

func (h *AdminGroupHandler) Update(w http.ResponseWriter, r *http.Request) {
	groupID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-id", "invalid group ID")
		return
	}

	var req model.UpdateGroupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "invalid request body")
		return
	}

	group, err := h.groupStore.Update(r.Context(), groupID, &req)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "update-failed", err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(group)
}

func (h *AdminGroupHandler) Delete(w http.ResponseWriter, r *http.Request) {
	groupID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-id", "invalid group ID")
		return
	}

	if err := h.groupStore.Delete(r.Context(), groupID); err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "delete-failed", err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *AdminGroupHandler) ListMembers(w http.ResponseWriter, r *http.Request) {
	groupID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-id", "invalid group ID")
		return
	}

	members, err := h.groupStore.ListMembers(r.Context(), groupID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "list-failed", err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(members)
}

func (h *AdminGroupHandler) AddMember(w http.ResponseWriter, r *http.Request) {
	groupID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-id", "invalid group ID")
		return
	}

	var req model.AddGroupMemberRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.UserID == uuid.Nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "user_id is required")
		return
	}

	// V028: mirror tenant_admin.go's AddGroupMember check (its own comment
	// cites EG-33) -- this platform-scoped route previously had no equivalent
	// guard, so a group and a member from two different tenants could be
	// attached with nothing to stop it beyond the database constraint V028
	// also adds. Checked here too so the caller gets a clear 4xx instead of
	// discovering the mismatch as an opaque FK-violation 500.
	group, err := h.groupStore.Get(r.Context(), groupID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusNotFound, "group-not-found", "group not found")
		return
	}
	member, err := h.userService.Get(r.Context(), req.UserID)
	if err != nil || member.TenantID != group.TenantID {
		middleware.WriteRFC7807(w, http.StatusForbidden, "cross-tenant-denied", "user does not belong to the group's tenant")
		return
	}

	if err := h.groupStore.AddMember(r.Context(), groupID, req.UserID); err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "add-member-failed", err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *AdminGroupHandler) RemoveMember(w http.ResponseWriter, r *http.Request) {
	groupID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-id", "invalid group ID")
		return
	}
	userID, err := uuid.Parse(chi.URLParam(r, "user_id"))
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-id", "invalid user ID")
		return
	}

	if err := h.groupStore.RemoveMember(r.Context(), groupID, userID); err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "remove-member-failed", err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *AdminGroupHandler) ListRoles(w http.ResponseWriter, r *http.Request) {
	groupID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-id", "invalid group ID")
		return
	}

	roles, err := h.groupStore.ListRoles(r.Context(), groupID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "list-failed", err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(roles)
}

func (h *AdminGroupHandler) AddRole(w http.ResponseWriter, r *http.Request) {
	groupID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-id", "invalid group ID")
		return
	}

	var req model.AddGroupRoleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.RoleID == uuid.Nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "role_id is required")
		return
	}

	if err := h.groupStore.AddRole(r.Context(), groupID, req.RoleID); err != nil {
		if errors.Is(err, store.ErrCrossTenantRole) {
			middleware.WriteRFC7807(w, http.StatusUnprocessableEntity, "cross-tenant-role", err.Error())
			return
		}
		if errors.Is(err, store.ErrGroupNotFound) || errors.Is(err, store.ErrRoleNotFound) {
			middleware.WriteRFC7807(w, http.StatusNotFound, "not-found", err.Error())
			return
		}
		middleware.WriteProblemLogged(w, r, http.StatusInternalServerError, "add-role-failed", "role could not be added to group", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *AdminGroupHandler) RemoveRole(w http.ResponseWriter, r *http.Request) {
	groupID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-id", "invalid group ID")
		return
	}
	roleID, err := uuid.Parse(chi.URLParam(r, "role_id"))
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-id", "invalid role ID")
		return
	}

	if err := h.groupStore.RemoveRole(r.Context(), groupID, roleID); err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "remove-role-failed", err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
