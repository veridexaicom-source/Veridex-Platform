package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/google/uuid"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/service"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

type RBACHandler struct {
	rbacService *service.RBACService
	userStore   *store.UserStore
}

func NewRBACHandler(svc *service.RBACService, userStore *store.UserStore) *RBACHandler {
	return &RBACHandler{rbacService: svc, userStore: userStore}
}

func (h *RBACHandler) Check(w http.ResponseWriter, r *http.Request) {
	var req model.RBACCheckRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "invalid request body")
		return
	}
	if req.UserID == uuid.Nil || req.ResourceType == "" || req.Action == "" {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "missing-fields", "user_id, resource_type, and action are required")
		return
	}

	if !h.mayCheck(w, r, req.UserID) {
		return
	}

	resp, err := h.rbacService.Check(r.Context(), &req)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "check-failed", err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// mayCheck decides whose permissions the caller may ask about. The target
// user_id came from the request body and was trusted as-is, so any user
// could read any other user's permissions -- across tenants too, because
// the permission cache was keyed by user alone (found by unit 51's
// in-cluster test T6b against production, 2026-10-01). Now:
//   - anyone may check themselves;
//   - a tenant admin may check a user of their own tenant;
//   - nobody else may check another user (service tokens included: they
//     read permissions from ForwardAuth's X-Roles instead).
// The platform superadmin is no exception: it belongs to the System tenant,
// so like any tenant admin it can check System-tenant users only; a user of
// another tenant is a 404 to it too. Deliberate: platform operators use the
// /v1/admin surface, not this tenant endpoint.
// A target that does not exist and one in another tenant get the same 404,
// so user ids cannot be probed. The lookup runs on the request's
// tenant-scoped context, so RLS hides other tenants' users as well.
func (h *RBACHandler) mayCheck(w http.ResponseWriter, r *http.Request, target uuid.UUID) bool {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "unauthorized", "user claims not found")
		return false
	}
	if claims.UserID == target.String() {
		return true
	}
	isTenantAdmin := false
	for _, role := range claims.Roles {
		if role == middleware.TenantAdminRole {
			isTenantAdmin = true
		}
	}
	if !isTenantAdmin {
		middleware.WriteRFC7807(w, http.StatusForbidden, "forbidden", "you may only check your own permissions")
		return false
	}
	u, err := h.userStore.Get(r.Context(), target)
	switch {
	case errors.Is(err, store.ErrUserNotFound) || (err == nil && u.TenantID.String() != claims.TenantID):
		middleware.WriteRFC7807(w, http.StatusNotFound, "user-not-found", "user not found")
		return false
	case err != nil:
		// A database failure is not "no such user": say so, rather than hide
		// an outage behind a 404 (the caller learns nothing about the target).
		slog.Error("rbac check: looking up the target user failed", "target", target, "error", err)
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "check-failed", "could not check permissions")
		return false
	}
	return true
}

func (h *RBACHandler) ListRoles(w http.ResponseWriter, r *http.Request) {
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

	roles, err := h.rbacService.ListRoles(r.Context(), tenantID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "list-roles-failed", err.Error())
		return
	}

	limit := 50
	

	hasMore := len(roles) > limit
	if len(roles) > limit {
		roles = roles[:limit]
	}

	var nextCursor string
	if hasMore && len(roles) > 0 {
		nextCursor = roles[len(roles)-1].ID.String()
	}

	resp := model.ListResponse{
		Data: roles,
		Pagination: model.Pagination{
			NextCursor: nextCursor,
			HasMore:    hasMore,
			Limit:      limit,
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (h *RBACHandler) ListPermissions(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "unauthorized", "user claims not found")
		return
	}

	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-user-id", "invalid user ID in claims")
		return
	}

	permissions, err := h.rbacService.ListUserPermissions(r.Context(), userID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "list-permissions-failed", err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(permissions)
}
