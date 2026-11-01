package handler

import (
	"encoding/json"
	"errors"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/auth"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/service"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
	"net/http"
)

type AdminUserHandler struct {
	userService  *service.UserService
	auditService *service.AuditService
	roleStore    *store.RoleStore
	// lifecycle is Phase 16.5's membership-termination funnel. Delete
	// (platform-admin soft-delete) routes through it; other methods here are
	// unaffected.
	lifecycle *service.MembershipLifecycleService
}

func NewAdminUserHandler(svc *service.UserService, audit *service.AuditService, roleStore *store.RoleStore, lifecycle *service.MembershipLifecycleService) *AdminUserHandler {
	return &AdminUserHandler{
		userService:  svc,
		auditService: audit,
		roleStore:    roleStore,
		lifecycle:    lifecycle,
	}
}

func (h *AdminUserHandler) List(w http.ResponseWriter, r *http.Request) {
	var filter model.UserFilter

	if tid := r.URL.Query().Get("tenant_id"); tid != "" {
		uid, err := uuid.Parse(tid)
		if err == nil {
			filter.TenantID = &uid
		}
	}
	filter.Status = r.URL.Query().Get("status")
	filter.Search = r.URL.Query().Get("search")
	filter.Cursor = r.URL.Query().Get("cursor")

	limit := 20
	if l := r.URL.Query().Get("limit"); l != "" {
		if parsed, err := parseInt(l); err == nil && parsed > 0 && parsed <= 100 {
			limit = parsed
		}
	}
	filter.Limit = limit

	users, pagination, err := h.userService.List(r.Context(), filter)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "list-failed", err.Error())
		return
	}

	resp := model.ListResponse{
		Data:       users,
		Pagination: *pagination,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (h *AdminUserHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req model.CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "invalid request body")
		return
	}
	if req.TenantID == uuid.Nil || req.Email == "" || req.Password == "" {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "missing-fields", "tenant_id, email, and password are required")
		return
	}
	// An admin-chosen password gets the same policy as a self-chosen one.
	if err := auth.ValidatePasswordStrength(req.Password); err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "weak-password", err.Error())
		return
	}

	user, err := h.userService.Create(r.Context(), &req)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "create-failed", err.Error())
		return
	}

	h.auditService.Log(r.Context(), model.AuditEntry{
		TenantID:     user.TenantID,
		ResourceType: "user",
		ResourceID:   user.ID.String(),
		Action:       "admin.user.create",
	})

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(user)
}

func (h *AdminUserHandler) Get(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	userID, err := uuid.Parse(idStr)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-id", "invalid user ID")
		return
	}

	user, err := h.userService.Get(r.Context(), userID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusNotFound, "user-not-found", err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

func (h *AdminUserHandler) Update(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	userID, err := uuid.Parse(idStr)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-id", "invalid user ID")
		return
	}

	var req model.UpdateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "invalid request body")
		return
	}
	// Phase 16.5 D304, same finding as TenantAdminHandler.UpdateUser: this
	// endpoint forwarded a decoded request body unfiltered, so
	// {"status":"inactive"} here would terminate a user with no audit row and
	// no credential revocation, bypassing MembershipLifecycleService
	// entirely. Status is stripped unconditionally -- see that handler's
	// fuller comment for why neither legitimate origin of a status change
	// (invited->active via password-reset completion, active->terminated via
	// Delete/DeactivateUser) needs this generic endpoint at all.
	req.Status = nil

	user, err := h.userService.Update(r.Context(), userID, &req)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "update-failed", err.Error())
		return
	}

	h.auditService.Log(r.Context(), model.AuditEntry{
		TenantID:     user.TenantID,
		ResourceType: "user",
		ResourceID:   user.ID.String(),
		Action:       "admin.user.update",
	})

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

// AssignRole grants a role to a user. The role must belong to the user's
// tenant or be one of the system tenant's is_system rows (superadmin and
// tenant-admin; see migrations/004_seed_data.up.sql); the store refuses any
// other tenant's role (AUTH-ROLE-1, R3), as AdminGroupHandler.AddRole does.
// AdminGuard restricts this route to platform-admin callers.
func (h *AdminUserHandler) AssignRole(w http.ResponseWriter, r *http.Request) {
	userID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-id", "invalid user ID")
		return
	}

	var req model.AssignUserRoleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.RoleID == uuid.Nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "role_id is required")
		return
	}

	reset, err := h.roleStore.AssignToUserAuditingReset(r.Context(), userID, req.RoleID)
	if err != nil {
		if errors.Is(err, store.ErrRoleNotGrantable) {
			middleware.WriteRFC7807(w, http.StatusUnprocessableEntity, "role-not-grantable", err.Error())
			return
		}
		if errors.Is(err, store.ErrCrossTenantRole) {
			middleware.WriteRFC7807(w, http.StatusUnprocessableEntity, "cross-tenant-role", err.Error())
			return
		}
		if errors.Is(err, store.ErrUserNotFound) {
			middleware.WriteRFC7807(w, http.StatusNotFound, "not-found", "user not found")
			return
		}
		if errors.Is(err, store.ErrRoleNotFound) {
			middleware.WriteRFC7807(w, http.StatusNotFound, "not-found", "role not found")
			return
		}
		middleware.WriteProblemLogged(w, r, http.StatusInternalServerError, "assign-role-failed", "role could not be assigned", err)
		return
	}

	entry := model.AuditEntry{
		ResourceType: "user",
		ResourceID:   userID.String(),
		Action:       "admin.user.role_assigned",
	}
	if reset != nil {
		// Assigning tenant-admin reset the user's levels to public
		// (migration 043); record what it lowered (plan AUTH-D98 revision 9).
		entry.Metadata = map[string]interface{}{
			"role_id":                   req.RoleID.String(),
			"clearance_reset_from":      reset.ClearanceLevel,
			"max_assignable_reset_from": reset.MaxAssignableLevel,
		}
	}
	h.auditService.Log(r.Context(), entry)

	w.WriteHeader(http.StatusNoContent)
}

func (h *AdminUserHandler) RemoveRole(w http.ResponseWriter, r *http.Request) {
	userID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-id", "invalid user ID")
		return
	}
	roleID, err := uuid.Parse(chi.URLParam(r, "role_id"))
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-id", "invalid role ID")
		return
	}

	if err := h.roleStore.RemoveFromUser(r.Context(), userID, roleID); err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "remove-role-failed", err.Error())
		return
	}

	h.auditService.Log(r.Context(), model.AuditEntry{
		ResourceType: "user",
		ResourceID:   userID.String(),
		Action:       "admin.user.role_removed",
	})

	w.WriteHeader(http.StatusNoContent)
}

// Delete routes through MembershipLifecycleService (Phase 16.5) rather than
// calling userService.Delete directly -- this is a termination path, and
// unlike an ordinary profile change it must revoke the user's existing
// credentials.
func (h *AdminUserHandler) Delete(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	userID, err := uuid.Parse(idStr)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-id", "invalid user ID")
		return
	}

	var actorID *uuid.UUID
	if claims := middleware.GetUserClaims(r.Context()); claims != nil {
		if uid, err := uuid.Parse(claims.UserID); err == nil {
			actorID = &uid
		}
	}

	correlationID, err := h.lifecycle.SoftDelete(r.Context(), userID, actorID, service.SourceAdminDelete)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "delete-failed", err.Error())
		return
	}

	// Carries the lifecycle service's correlation id onto this handler's own
	// audit row, so the termination row and the operation row that caused it
	// are joinable. Without this the correlation id would be written once and
	// correlate nothing -- design section 1.7 defines it as "shared with the
	// request and any reconciliation", and a value only one row ever sees
	// meets neither half.
	h.auditService.Log(r.Context(), model.AuditEntry{
		ResourceType: "user",
		ResourceID:   userID.String(),
		Action:       "admin.user.delete",
		Metadata:     map[string]interface{}{"correlation_id": correlationID.String()},
	})

	w.WriteHeader(http.StatusNoContent)
}
