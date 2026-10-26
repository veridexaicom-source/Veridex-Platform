package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/service"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

// platformClearanceSets counts every use of the platform clearance path. It
// is the owner-alert signal of plan AUTH-D98 C1: an alert rule on any
// increase is a deploy-time manifest change (Authorization 2), not part of
// this code.
var platformClearanceSets = promauto.NewCounter(prometheus.CounterOpts{
	Name: "auth_platform_clearance_set_total",
	Help: "Uses of the platform admin endpoint that sets a tenant admin's ingestion clearance. Every use should alert the owner (AUTH-D98 C1).",
})

// platformClearanceCap is the highest level the platform path may set until
// plan AUTH-D98-C pins the owner identity (C1, PR37/PS32).
const platformClearanceCap = model.LevelInternal

// ClearanceHandler serves the ingestion D98 clearance endpoints (plan
// AUTH-D98, C1 and C6). The levels are written only here; no create, invite,
// SCIM, SSO or user-update path can set them, because they live in their own
// table (migration 042).
type ClearanceHandler struct {
	users        *service.UserService
	clearances   *store.ClearanceStore
	roles        *store.RoleStore
	auditService *service.AuditService
}

func NewClearanceHandler(users *service.UserService, clearances *store.ClearanceStore, roles *store.RoleStore, audit *service.AuditService) *ClearanceHandler {
	return &ClearanceHandler{users: users, clearances: clearances, roles: roles, auditService: audit}
}

// callerID returns the caller's user ID, and refuses a break-glass
// impersonation token or a service token: neither may change who can read
// what (C1, C6).
func callerID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "unauthorized", "user claims not found")
		return uuid.Nil, false
	}
	if claims.ActorUserID != "" || claims.ImpersonationSessionID != "" || claims.TokenType != "" {
		middleware.WriteRFC7807(w, http.StatusForbidden, "token-type-refused", "this action needs the caller's own user token")
		return uuid.Nil, false
	}
	id, err := uuid.Parse(claims.UserID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "unauthorized", "invalid subject")
		return uuid.Nil, false
	}
	return id, true
}

func decodeLevels(w http.ResponseWriter, r *http.Request) (model.SetClearanceRequest, int, int, bool) {
	var req model.SetClearanceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "invalid request body")
		return req, 0, 0, false
	}
	cr, ok1 := model.LevelRank(req.ClearanceLevel)
	mr, ok2 := model.LevelRank(req.MaxAssignableLevel)
	if !ok1 || !ok2 {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-level", "unknown classification level")
		return req, 0, 0, false
	}
	if mr > cr {
		middleware.WriteRFC7807(w, http.StatusUnprocessableEntity, "invalid-level", "max_assignable_level must not exceed clearance_level")
		return req, 0, 0, false
	}
	// executive_only stays ungrantable until a second human approver is
	// onboarded (access-model decisions 2 and 3).
	if req.ClearanceLevel == model.LevelExecutiveOnly || req.MaxAssignableLevel == model.LevelExecutiveOnly {
		middleware.WriteRFC7807(w, http.StatusForbidden, "level-not-grantable", "executive_only cannot be granted yet")
		return req, 0, 0, false
	}
	return req, cr, mr, true
}

func (h *ClearanceHandler) audit(r *http.Request, tenantID uuid.UUID, actor uuid.UUID, action string, target uuid.UUID, meta map[string]interface{}) {
	h.auditService.Log(r.Context(), model.AuditEntry{
		TenantID:     tenantID,
		UserID:       &actor,
		ResourceType: "user",
		ResourceID:   target.String(),
		Action:       action,
		Metadata:     meta,
		CreatedAt:    time.Now(),
	})
}

// SetTenantClearance is PUT /v1/tenant/users/{id}/clearance. A tenant admin
// sets a user of their own tenant who is not a tenant admin, never above the
// admin's own max_assignable_level (C1, PS29).
func (h *ClearanceHandler) SetTenantClearance(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := tenantIDFromClaims(r)
	if !ok {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "unauthorized", "user claims not found")
		return
	}
	actor, ok := callerID(w, r)
	if !ok {
		return
	}
	target, ok := h.userInTenant(w, r, tenantID)
	if !ok {
		return
	}
	// A tenant admin's levels are set only on the platform path, which
	// alerts the owner (C1); one tenant admin never sets another's, or their
	// own (AUTH-D98 build review R1).
	targetIsAdmin, err := h.clearances.HoldsSystemRole(r.Context(), target.ID, "tenant-admin")
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "clearance-failed", "could not check the target's roles")
		return
	}
	if targetIsAdmin {
		middleware.WriteRFC7807(w, http.StatusForbidden, "target-is-tenant-admin", "a tenant admin's clearance is set on the platform path")
		return
	}
	req, cr, _, ok := decodeLevels(w, r)
	if !ok {
		return
	}
	granter, err := h.clearances.Get(r.Context(), actor)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "clearance-failed", "could not read the caller's clearance")
		return
	}
	limit, _ := model.LevelRank(granter.MaxAssignableLevel)
	if cr > limit {
		middleware.WriteRFC7807(w, http.StatusForbidden, "above-granter-limit", "level is above the caller's max_assignable_level")
		return
	}
	before, err := h.clearances.Get(r.Context(), target.ID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "clearance-failed", "could not read the current clearance")
		return
	}
	after, err := h.clearances.Set(r.Context(), target.ID, req.ClearanceLevel, req.MaxAssignableLevel, &actor)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "clearance-failed", "could not set the clearance")
		return
	}
	h.audit(r, tenantID, actor, "tenant_admin.clearance_set", target.ID, map[string]interface{}{
		"from_clearance": before.ClearanceLevel, "from_max_assignable": before.MaxAssignableLevel,
		"to_clearance": after.ClearanceLevel, "to_max_assignable": after.MaxAssignableLevel,
		"revocation_epoch": after.RevocationEpoch,
	})
	writeJSON(w, http.StatusOK, after)
}

// SetPlatformClearance is PUT /v1/admin/users/{id}/ingestion-clearance. A
// superadmin sets a tenant admin's levels, never above internal until
// AUTH-D98-C (C1). It refuses a self-target, an impersonation or service
// token, and a target that is not a tenant admin in a customer tenant.
// Every use is audited and counted for the owner alert.
//
// The plan's same-granter refusal (C1, PR41) needs a record of who granted
// the target's tenant-admin role, which user_roles does not keep; that gap
// is accepted until 2027-01-31 or AUTH-D98-C by ledger row O138 (PR45).
func (h *ClearanceHandler) SetPlatformClearance(w http.ResponseWriter, r *http.Request) {
	actor, ok := callerID(w, r)
	if !ok {
		return
	}
	targetID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-id", "invalid user id")
		return
	}
	if targetID == actor {
		middleware.WriteRFC7807(w, http.StatusForbidden, "self-target-refused", "a superadmin cannot set their own clearance")
		return
	}
	req, cr, _, ok := decodeLevels(w, r)
	if !ok {
		return
	}
	capRank, _ := model.LevelRank(platformClearanceCap)
	if cr > capRank {
		middleware.WriteRFC7807(w, http.StatusForbidden, "above-platform-cap", "the platform path cannot set a level above internal")
		return
	}
	target, err := h.users.Get(r.Context(), targetID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusNotFound, "not-found", "user not found")
		return
	}
	if target.TenantID == uuid.Nil || target.Status != "active" {
		middleware.WriteRFC7807(w, http.StatusForbidden, "target-refused", "the target must be an active user of a customer tenant")
		return
	}
	isAdmin, err := h.clearances.HoldsSystemRole(r.Context(), target.ID, "tenant-admin")
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "clearance-failed", "could not check the target's roles")
		return
	}
	if !isAdmin {
		middleware.WriteRFC7807(w, http.StatusForbidden, "target-refused", "the target must hold tenant-admin")
		return
	}
	before, err := h.clearances.Get(r.Context(), target.ID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "clearance-failed", "could not read the current clearance")
		return
	}
	after, err := h.clearances.Set(r.Context(), target.ID, req.ClearanceLevel, req.MaxAssignableLevel, &actor)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "clearance-failed", "could not set the clearance")
		return
	}
	platformClearanceSets.Inc()
	h.audit(r, target.TenantID, actor, "admin.platform_clearance_set", target.ID, map[string]interface{}{
		"from_clearance": before.ClearanceLevel, "from_max_assignable": before.MaxAssignableLevel,
		"to_clearance": after.ClearanceLevel, "to_max_assignable": after.MaxAssignableLevel,
		"revocation_epoch": after.RevocationEpoch, "owner_alert": true,
	})
	writeJSON(w, http.StatusOK, after)
}

// GrantDepartmentAdmin is POST /v1/tenant/users/{id}/department-admin. A
// tenant admin grants the one system department-admin role to a user of
// their own tenant (C6). RLS on user_roles admits only users of the
// caller's tenant.
func (h *ClearanceHandler) GrantDepartmentAdmin(w http.ResponseWriter, r *http.Request) {
	h.departmentAdmin(w, r, true)
}

// RevokeDepartmentAdmin is DELETE /v1/tenant/users/{id}/department-admin.
// The removal raises the user's revocation epoch (migration 042 trigger).
func (h *ClearanceHandler) RevokeDepartmentAdmin(w http.ResponseWriter, r *http.Request) {
	h.departmentAdmin(w, r, false)
}

func (h *ClearanceHandler) departmentAdmin(w http.ResponseWriter, r *http.Request, grant bool) {
	tenantID, ok := tenantIDFromClaims(r)
	if !ok {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "unauthorized", "user claims not found")
		return
	}
	actor, ok := callerID(w, r)
	if !ok {
		return
	}
	target, ok := h.userInTenant(w, r, tenantID)
	if !ok {
		return
	}
	roleID, err := h.clearances.SystemRoleID(r.Context(), "department-admin")
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "role-failed", "department-admin role not found")
		return
	}
	action := "tenant_admin.department_admin_granted"
	if grant {
		err = h.roles.AssignToUser(r.Context(), target.ID, roleID)
	} else {
		action = "tenant_admin.department_admin_revoked"
		err = h.roles.RemoveFromUser(r.Context(), target.ID, roleID)
	}
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "role-failed", "could not change the role")
		return
	}
	h.audit(r, tenantID, actor, action, target.ID, nil)
	w.WriteHeader(http.StatusNoContent)
}

// userInTenant loads the {id} user and confirms it is in the caller's tenant,
// answering 403 with no detail otherwise (EG-33), like TenantAdminHandler.
func (h *ClearanceHandler) userInTenant(w http.ResponseWriter, r *http.Request, tenantID uuid.UUID) (*model.User, bool) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-id", "invalid user id")
		return nil, false
	}
	user, err := h.users.Get(r.Context(), id)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusNotFound, "not-found", "user not found")
		return nil, false
	}
	if user.TenantID != tenantID {
		middleware.WriteRFC7807(w, http.StatusForbidden, "cross-tenant-denied", "resource does not belong to your tenant")
		return nil, false
	}
	return user, true
}
