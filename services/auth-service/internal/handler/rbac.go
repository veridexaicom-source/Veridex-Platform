package handler

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/model"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/service"
)

type RBACHandler struct {
	rbacService *service.RBACService
}

func NewRBACHandler(svc *service.RBACService) *RBACHandler {
	return &RBACHandler{rbacService: svc}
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

	resp, err := h.rbacService.Check(r.Context(), &req)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "check-failed", err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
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
