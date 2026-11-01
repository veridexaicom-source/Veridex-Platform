package handler

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/service"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

// TenantAdminHandler serves /v1/tenant/* — the tenant-scoped administration
// surface (Phase 3a.5). Every query is bound to the caller's JWT tenant_id
// (via tenantIDFromClaims); client-supplied tenant identifiers are never
// read. Cross-tenant object references (a role/group/user ID belonging to
// another tenant) are rejected with 403 after an ownership check, so a
// tenant admin can neither read nor mutate another tenant's data (EG-33).
type TenantAdminHandler struct {
	userService   *service.UserService
	roleStore     *store.RoleStore
	groupStore    *store.GroupStore
	permStore     *store.PermissionStore
	auditStore    *store.AuditStore
	settingsStore *store.TenantSettingsStore
	auditService  *service.AuditService
	// lifecycle is Phase 16.5's membership-termination funnel. DeactivateUser
	// routes through it; every other method here (ordinary profile updates,
	// role grants) is unaffected and keeps using userService directly.
	lifecycle *service.MembershipLifecycleService
}

func NewTenantAdminHandler(
	userService *service.UserService,
	roleStore *store.RoleStore,
	groupStore *store.GroupStore,
	permStore *store.PermissionStore,
	auditStore *store.AuditStore,
	settingsStore *store.TenantSettingsStore,
	auditService *service.AuditService,
	lifecycle *service.MembershipLifecycleService,
) *TenantAdminHandler {
	return &TenantAdminHandler{
		userService:   userService,
		roleStore:     roleStore,
		groupStore:    groupStore,
		permStore:     permStore,
		auditStore:    auditStore,
		settingsStore: settingsStore,
		auditService:  auditService,
		lifecycle:     lifecycle,
	}
}

func (h *TenantAdminHandler) audit(r *http.Request, tenantID uuid.UUID, action, resourceType, resourceID string) {
	claims := middleware.GetUserClaims(r.Context())
	entry := model.AuditEntry{
		TenantID:     tenantID,
		ResourceType: resourceType,
		ResourceID:   resourceID,
		Action:       action,
		CreatedAt:    time.Now(),
	}
	if claims != nil {
		if uid, err := uuid.Parse(claims.UserID); err == nil {
			entry.UserID = &uid
		}
	}
	h.auditService.Log(r.Context(), entry)
}

// auditWithMetadata is audit() with a metadata payload. Separate rather than
// a variadic on audit() so the ~20 existing call sites stay untouched.
func (h *TenantAdminHandler) auditWithMetadata(r *http.Request, tenantID uuid.UUID, action, resourceType, resourceID string, metadata map[string]interface{}) {
	claims := middleware.GetUserClaims(r.Context())
	entry := model.AuditEntry{
		TenantID:     tenantID,
		ResourceType: resourceType,
		ResourceID:   resourceID,
		Action:       action,
		Metadata:     metadata,
		CreatedAt:    time.Now(),
	}
	if claims != nil {
		if uid, err := uuid.Parse(claims.UserID); err == nil {
			entry.UserID = &uid
		}
	}
	h.auditService.Log(r.Context(), entry)
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// --- Users ---

func (h *TenantAdminHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := tenantIDFromClaims(r)
	if !ok {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "unauthorized", "user claims not found")
		return
	}

	filter := model.UserFilter{TenantID: &tenantID}
	filter.Status = r.URL.Query().Get("status")
	filter.Search = r.URL.Query().Get("search")
	filter.Cursor = r.URL.Query().Get("cursor")
	filter.Limit = 20
	if l := r.URL.Query().Get("limit"); l != "" {
		if parsed, err := parseInt(l); err == nil && parsed > 0 && parsed <= 100 {
			filter.Limit = parsed
		}
	}

	users, pagination, err := h.userService.List(r.Context(), filter)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "list-failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, model.ListResponse{Data: users, Pagination: *pagination})
}

// InviteUser creates a user in the caller's tenant with a random unusable
// password and status "invited"; the invitee activates the account (status
// -> "active") by completing the existing password-reset flow, which cannot
// authenticate until then (see UserStore.GetByEmailGlobal/Login). Role IDs
// in the request are deliberately not honored here — role assignment is a
// separate concern and CreateUserRequest.Roles is unused by
// UserService.Create anyway.
func (h *TenantAdminHandler) InviteUser(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := tenantIDFromClaims(r)
	if !ok {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "unauthorized", "user claims not found")
		return
	}

	var req struct {
		Email       string `json:"email"`
		DisplayName string `json:"display_name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Email == "" {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "email is required")
		return
	}

	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "invite-failed", "could not generate credentials")
		return
	}

	user, err := h.userService.Create(r.Context(), &model.CreateUserRequest{
		TenantID:    tenantID,
		Email:       req.Email,
		Password:    hex.EncodeToString(buf),
		DisplayName: req.DisplayName,
		Status:      "invited",
	})
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusConflict, "invite-failed", err.Error())
		return
	}

	h.audit(r, tenantID, "tenant_admin.user_invited", "user", user.ID.String())
	writeJSON(w, http.StatusCreated, user)
}

// userInTenant loads a user and confirms it belongs to the caller's tenant.
func (h *TenantAdminHandler) userInTenant(w http.ResponseWriter, r *http.Request, tenantID uuid.UUID) (*model.User, bool) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-id", "invalid user id")
		return nil, false
	}
	user, err := h.userService.Get(r.Context(), id)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusNotFound, "not-found", "user not found")
		return nil, false
	}
	if user.TenantID != tenantID {
		// 403, and no detail about the foreign object (EG-33).
		middleware.WriteRFC7807(w, http.StatusForbidden, "cross-tenant-denied", "resource does not belong to your tenant")
		return nil, false
	}
	return user, true
}

func (h *TenantAdminHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := tenantIDFromClaims(r)
	if !ok {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "unauthorized", "user claims not found")
		return
	}
	user, ok := h.userInTenant(w, r, tenantID)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, user)
}

func (h *TenantAdminHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := tenantIDFromClaims(r)
	if !ok {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "unauthorized", "user claims not found")
		return
	}
	user, ok := h.userInTenant(w, r, tenantID)
	if !ok {
		return
	}

	var req model.UpdateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", err.Error())
		return
	}
	// Tenant admins manage identity within their tenant, not clearance or
	// role escalation — those stay on the platform-admin surface.
	req.PIIClearance = nil
	req.Roles = nil
	// Phase 16.5 D304, found while building the structural bypass guard: this
	// generic profile-update endpoint decoded model.UpdateUserRequest
	// straight from the request body and forwarded it unfiltered, so a caller
	// could set {"status":"inactive"} here and terminate a user with NO audit
	// row and NO credential revocation -- silently defeating
	// MembershipLifecycleService entirely via an endpoint that was never one
	// of the four known termination paths. Status has exactly two legitimate
	// origins: invited->active via PasswordResetService.CompleteActivation's
	// own dedicated transaction (never this endpoint), and
	// active->inactive/deleted via DeactivateUser -> the lifecycle service.
	// Neither needs this endpoint to touch it, so it is stripped
	// unconditionally rather than validated.
	req.Status = nil

	updated, err := h.userService.Update(r.Context(), user.ID, &req)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "update-failed", err.Error())
		return
	}

	h.audit(r, tenantID, "tenant_admin.user_updated", "user", user.ID.String())
	writeJSON(w, http.StatusOK, updated)
}

// DeactivateUser routes through MembershipLifecycleService (Phase 16.5)
// rather than calling userService.Update directly -- termination revokes the
// user's existing credentials; an ordinary profile Update (see UpdateUser
// above) must not.
func (h *TenantAdminHandler) DeactivateUser(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := tenantIDFromClaims(r)
	if !ok {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "unauthorized", "user claims not found")
		return
	}
	user, ok := h.userInTenant(w, r, tenantID)
	if !ok {
		return
	}

	var actorID *uuid.UUID
	if claims := middleware.GetUserClaims(r.Context()); claims != nil {
		if uid, err := uuid.Parse(claims.UserID); err == nil {
			actorID = &uid
		}
	}

	correlationID, err := h.lifecycle.Deactivate(r.Context(), user.ID, actorID, service.SourceTenantAdmin)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "deactivate-failed", err.Error())
		return
	}

	// Correlation id carried onto this handler's own audit row -- see
	// AdminUserHandler.Delete for why a write-only correlation id is worse
	// than none.
	h.auditWithMetadata(r, tenantID, "tenant_admin.user_deactivated", "user", user.ID.String(),
		map[string]interface{}{"correlation_id": correlationID.String()})
	w.WriteHeader(http.StatusNoContent)
}

// --- Roles ---

func (h *TenantAdminHandler) ListRoles(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := tenantIDFromClaims(r)
	if !ok {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "unauthorized", "user claims not found")
		return
	}
	roles, err := h.roleStore.List(r.Context(), tenantID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "list-failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"data": roles})
}

func (h *TenantAdminHandler) CreateRole(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := tenantIDFromClaims(r)
	if !ok {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "unauthorized", "user claims not found")
		return
	}
	var req model.CreateRoleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Name == "" {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "name is required")
		return
	}
	// Permissions were silently dropped here, so a tenant could create
	// permissions and roles but never connect them: no API path gave a
	// tenant user a tenant permission (found by unit 51's in-cluster test,
	// 2026-10-01). Every one is checked before anything is written: it must
	// exist in the caller's own tenant. Not-found and another tenant's
	// permission get the same answer, so ids from other tenants cannot be
	// probed.
	permIDs, ok := h.tenantPermissionIDs(w, r, tenantID, req.Permissions)
	if !ok {
		return
	}
	role, err := h.roleStore.Create(r.Context(), tenantID, &req)
	if err != nil {
		if errors.Is(err, store.ErrReservedRoleName) || errors.Is(err, store.ErrInvalidRoleName) {
			middleware.WriteRFC7807(w, http.StatusUnprocessableEntity, "invalid-role-name", err.Error())
			return
		}
		middleware.WriteRFC7807(w, http.StatusConflict, "create-failed", err.Error())
		return
	}
	for _, permID := range permIDs {
		if err := h.roleStore.AddPermission(r.Context(), role.ID, permID); err != nil {
			// Never leave a role holding only some of what was asked for.
			// If even that fails, say which role is left, for an operator.
			if delErr := h.roleStore.Delete(r.Context(), role.ID); delErr != nil {
				slog.Error("tenant role create: attaching permissions failed and the partial role could not be deleted",
					"tenant_id", tenantID, "role_id", role.ID, "attach_error", err, "delete_error", delErr)
			}
			middleware.WriteRFC7807(w, http.StatusInternalServerError, "create-failed", "could not attach the role's permissions")
			return
		}
	}
	h.audit(r, tenantID, "tenant_admin.role_created", "role", role.ID.String())
	writeJSON(w, http.StatusCreated, role)
}

// maxRolePermissions bounds one create request.
const maxRolePermissions = 100

// tenantPermissionIDs returns ids de-duplicated, after checking that each is
// a permission of tenantID; otherwise it writes the error and returns false.
func (h *TenantAdminHandler) tenantPermissionIDs(w http.ResponseWriter, r *http.Request, tenantID uuid.UUID, ids []uuid.UUID) ([]uuid.UUID, bool) {
	if len(ids) > maxRolePermissions {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "too-many-permissions", "a role can be created with at most 100 permissions")
		return nil, false
	}
	seen := make(map[uuid.UUID]bool, len(ids))
	out := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		if seen[id] {
			continue
		}
		seen[id] = true
		p, err := h.permStore.Get(r.Context(), id)
		if err != nil || p.TenantID != tenantID {
			middleware.WriteRFC7807(w, http.StatusUnprocessableEntity, "invalid-permission", "permission "+id.String()+" is not a permission of your tenant")
			return nil, false
		}
		out = append(out, id)
	}
	return out, true
}

// roleInTenant loads a role, confirms tenant ownership, and rejects system
// roles — a tenant admin must not rename or delete tenant-admin itself.
func (h *TenantAdminHandler) roleInTenant(w http.ResponseWriter, r *http.Request, tenantID uuid.UUID) (*model.Role, bool) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-id", "invalid role id")
		return nil, false
	}
	role, err := h.roleStore.Get(r.Context(), id)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusNotFound, "not-found", "role not found")
		return nil, false
	}
	if role.TenantID != tenantID {
		middleware.WriteRFC7807(w, http.StatusForbidden, "cross-tenant-denied", "resource does not belong to your tenant")
		return nil, false
	}
	if role.IsSystem {
		middleware.WriteRFC7807(w, http.StatusForbidden, "system-role-protected", "system roles cannot be modified")
		return nil, false
	}
	return role, true
}

func (h *TenantAdminHandler) UpdateRole(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := tenantIDFromClaims(r)
	if !ok {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "unauthorized", "user claims not found")
		return
	}
	role, ok := h.roleInTenant(w, r, tenantID)
	if !ok {
		return
	}
	var req model.UpdateRoleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", err.Error())
		return
	}
	updated, err := h.roleStore.Update(r.Context(), role.ID, &req)
	if err != nil {
		if errors.Is(err, store.ErrReservedRoleName) || errors.Is(err, store.ErrInvalidRoleName) || errors.Is(err, store.ErrSystemRole) {
			// A rename to a reserved name (superadmin, tenant-admin or a D98
			// role): refused since AUTH-D98 C6, see reservedRoleNames.
			middleware.WriteRFC7807(w, http.StatusUnprocessableEntity, "reserved-role-name", err.Error())
			return
		}
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "update-failed", err.Error())
		return
	}
	h.audit(r, tenantID, "tenant_admin.role_updated", "role", role.ID.String())
	writeJSON(w, http.StatusOK, updated)
}

func (h *TenantAdminHandler) DeleteRole(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := tenantIDFromClaims(r)
	if !ok {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "unauthorized", "user claims not found")
		return
	}
	role, ok := h.roleInTenant(w, r, tenantID)
	if !ok {
		return
	}
	if err := h.roleStore.Delete(r.Context(), role.ID); err != nil {
		if errors.Is(err, store.ErrSystemRole) {
			middleware.WriteRFC7807(w, http.StatusUnprocessableEntity, "system-role", err.Error())
			return
		}
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "delete-failed", err.Error())
		return
	}
	h.audit(r, tenantID, "tenant_admin.role_deleted", "role", role.ID.String())
	w.WriteHeader(http.StatusNoContent)
}

// --- Groups ---

func (h *TenantAdminHandler) ListGroups(w http.ResponseWriter, r *http.Request) {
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
	writeJSON(w, http.StatusOK, map[string]interface{}{"data": groups})
}

func (h *TenantAdminHandler) CreateGroup(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := tenantIDFromClaims(r)
	if !ok {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "unauthorized", "user claims not found")
		return
	}
	var req model.CreateGroupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Name == "" {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "name is required")
		return
	}
	group, err := h.groupStore.Create(r.Context(), tenantID, &req)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusConflict, "create-failed", err.Error())
		return
	}
	h.audit(r, tenantID, "tenant_admin.group_created", "group", group.ID.String())
	writeJSON(w, http.StatusCreated, group)
}

func (h *TenantAdminHandler) groupInTenant(w http.ResponseWriter, r *http.Request, tenantID uuid.UUID) (*model.Group, bool) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-id", "invalid group id")
		return nil, false
	}
	group, err := h.groupStore.Get(r.Context(), id)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusNotFound, "not-found", "group not found")
		return nil, false
	}
	if group.TenantID != tenantID {
		middleware.WriteRFC7807(w, http.StatusForbidden, "cross-tenant-denied", "resource does not belong to your tenant")
		return nil, false
	}
	return group, true
}

func (h *TenantAdminHandler) ListGroupMembers(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := tenantIDFromClaims(r)
	if !ok {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "unauthorized", "user claims not found")
		return
	}
	group, ok := h.groupInTenant(w, r, tenantID)
	if !ok {
		return
	}
	members, err := h.groupStore.ListMembers(r.Context(), group.ID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "list-failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"data": members})
}

func (h *TenantAdminHandler) AddGroupMember(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := tenantIDFromClaims(r)
	if !ok {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "unauthorized", "user claims not found")
		return
	}
	group, ok := h.groupInTenant(w, r, tenantID)
	if !ok {
		return
	}
	var req model.AddGroupMemberRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.UserID == uuid.Nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "user_id is required")
		return
	}
	// The member being added must belong to this tenant too — otherwise a
	// tenant admin could attach a foreign user to their group (EG-33).
	member, err := h.userService.Get(r.Context(), req.UserID)
	if err != nil || member.TenantID != tenantID {
		middleware.WriteRFC7807(w, http.StatusForbidden, "cross-tenant-denied", "user does not belong to your tenant")
		return
	}
	if err := h.groupStore.AddMember(r.Context(), group.ID, req.UserID); err != nil {
		middleware.WriteRFC7807(w, http.StatusConflict, "add-member-failed", err.Error())
		return
	}
	h.audit(r, tenantID, "tenant_admin.group_member_added", "group", group.ID.String())
	w.WriteHeader(http.StatusNoContent)
}

func (h *TenantAdminHandler) RemoveGroupMember(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := tenantIDFromClaims(r)
	if !ok {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "unauthorized", "user claims not found")
		return
	}
	group, ok := h.groupInTenant(w, r, tenantID)
	if !ok {
		return
	}
	userID, err := uuid.Parse(chi.URLParam(r, "user_id"))
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-id", "invalid user id")
		return
	}
	if err := h.groupStore.RemoveMember(r.Context(), group.ID, userID); err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "remove-member-failed", err.Error())
		return
	}
	h.audit(r, tenantID, "tenant_admin.group_member_removed", "group", group.ID.String())
	w.WriteHeader(http.StatusNoContent)
}

// --- Permissions ---

func (h *TenantAdminHandler) ListPermissions(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := tenantIDFromClaims(r)
	if !ok {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "unauthorized", "user claims not found")
		return
	}
	perms, err := h.permStore.List(r.Context(), tenantID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "list-failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"data": perms})
}

func (h *TenantAdminHandler) CreatePermission(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := tenantIDFromClaims(r)
	if !ok {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "unauthorized", "user claims not found")
		return
	}
	var req model.CreatePermissionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Name == "" || req.ResourceType == "" || req.Action == "" {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "resource_type, action, and name are required")
		return
	}
	perm, err := h.permStore.Create(r.Context(), tenantID, &req)
	if err != nil {
		if errors.Is(err, store.ErrInvalidPermission) {
			middleware.WriteRFC7807(w, http.StatusUnprocessableEntity, "invalid-permission", err.Error())
			return
		}
		middleware.WriteRFC7807(w, http.StatusConflict, "create-failed", err.Error())
		return
	}
	h.audit(r, tenantID, "tenant_admin.permission_created", "permission", perm.ID.String())
	writeJSON(w, http.StatusCreated, perm)
}

// --- Audit ---

func (h *TenantAdminHandler) QueryAudit(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := tenantIDFromClaims(r)
	if !ok {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "unauthorized", "user claims not found")
		return
	}

	// Tenant is always the caller's own — any client-supplied tenant filter
	// is ignored, not merged.
	q := model.AuditQuery{TenantID: &tenantID}
	if uid := r.URL.Query().Get("user"); uid != "" {
		if parsed, err := uuid.Parse(uid); err == nil {
			q.UserID = &parsed
		}
	}
	q.Action = r.URL.Query().Get("action")
	if dateRange := r.URL.Query().Get("date_range"); dateRange != "" {
		if parsed, err := time.Parse(time.RFC3339, dateRange); err == nil {
			q.DateTo = &parsed
			from := parsed.Add(-24 * time.Hour)
			q.DateFrom = &from
		}
	}
	q.Cursor = r.URL.Query().Get("cursor")
	q.Limit = 50
	if l := r.URL.Query().Get("limit"); l != "" {
		if parsed, err := parseInt(l); err == nil && parsed > 0 && parsed <= 200 {
			q.Limit = parsed
		}
	}

	entries, pagination, err := h.auditStore.Query(r.Context(), q)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "query-failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, model.ListResponse{Data: entries, Pagination: *pagination})
}

// --- Settings ---

func (h *TenantAdminHandler) GetSettings(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := tenantIDFromClaims(r)
	if !ok {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "unauthorized", "user claims not found")
		return
	}
	settings, err := h.settingsStore.Get(r.Context(), tenantID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "get-failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, settings)
}

func (h *TenantAdminHandler) UpdateSettings(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := tenantIDFromClaims(r)
	if !ok {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "unauthorized", "user claims not found")
		return
	}

	var req model.UpdateTenantAdminSettingsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", err.Error())
		return
	}

	current, err := h.settingsStore.Get(r.Context(), tenantID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "get-failed", err.Error())
		return
	}

	if req.SSOEnabled != nil {
		current.SSOEnabled = *req.SSOEnabled
	}
	if req.SSOConfig != nil {
		current.SSOConfig = req.SSOConfig
	}
	if req.DataRetentionDays != nil {
		if *req.DataRetentionDays < 1 {
			middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "data_retention_days must be positive")
			return
		}
		current.DataRetentionDays = *req.DataRetentionDays
	}
	if req.FeatureFlags != nil {
		current.FeatureFlags = req.FeatureFlags
	}
	current.TenantID = tenantID
	if claims := middleware.GetUserClaims(r.Context()); claims != nil {
		if uid, err := uuid.Parse(claims.UserID); err == nil {
			current.UpdatedBy = &uid
		}
	}

	updated, err := h.settingsStore.Upsert(r.Context(), current)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "update-failed", err.Error())
		return
	}

	h.audit(r, tenantID, "tenant_admin.settings_updated", "tenant_settings", tenantID.String())
	writeJSON(w, http.StatusOK, updated)
}
