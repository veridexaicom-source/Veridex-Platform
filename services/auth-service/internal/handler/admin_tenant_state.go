package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/service"
)

// AdminTenantStateHandler is D168's explicit state-machine surface, under
// the existing /admin/tenants/* AdminGuard-only group.
type AdminTenantStateHandler struct {
	stateService *service.TenantStateService
	auditService *service.AuditService
}

func NewAdminTenantStateHandler(svc *service.TenantStateService, audit *service.AuditService) *AdminTenantStateHandler {
	return &AdminTenantStateHandler{stateService: svc, auditService: audit}
}

func (h *AdminTenantStateHandler) Transition(w http.ResponseWriter, r *http.Request) {
	tenantID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-id", "invalid tenant ID")
		return
	}
	actorID, err := adminUserIDFromContext(r)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-user", "invalid user context")
		return
	}

	var req model.TransitionTenantStateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "invalid request body")
		return
	}

	transition, err := h.stateService.Transition(r.Context(), tenantID, &req, actorID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusConflict, "transition-rejected", err.Error())
		return
	}

	h.auditService.Log(r.Context(), model.AuditEntry{
		TenantID:     tenantID,
		ResourceType: "tenant_state_transition",
		ResourceID:   transition.ID.String(),
		Action:       "admin.tenant.transition." + req.ToState,
	})

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(transition)
}

func (h *AdminTenantStateHandler) History(w http.ResponseWriter, r *http.Request) {
	tenantID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-id", "invalid tenant ID")
		return
	}

	history, err := h.stateService.History(r.Context(), tenantID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "list-failed", err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(history)
}
