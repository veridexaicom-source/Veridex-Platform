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

// InternalTenantOffboardingHandler serves D169's narrow internal surface
// (/internal/v1/tenants/{id}/*). Since T1a plan D3 it is gated by the
// lifecycle worker's workload identity (middleware.RequireWorkload), not
// the ServiceAPIKey the rest of /internal/v1 uses -- called exclusively by
// the lifecycle worker's TenantOffboardingWorkflow, never routed externally (see auth-ingressroute
// internal-only endpoint list). Deliberately separate from the AdminGuard
// /v1/admin/tenants/{id}/transitions path: a workflow activity is a trusted
// internal caller, not an authenticated human admin, and should not need an
// admin-scoped JWT to advance a state machine the workflow itself already
// authorized starting.
type InternalTenantOffboardingHandler struct {
	stateService       *service.TenantStateService
	offboardingService *service.TenantOffboardingService
}

func NewInternalTenantOffboardingHandler(state *service.TenantStateService, offboarding *service.TenantOffboardingService) *InternalTenantOffboardingHandler {
	return &InternalTenantOffboardingHandler{stateService: state, offboardingService: offboarding}
}

func (h *InternalTenantOffboardingHandler) Export(w http.ResponseWriter, r *http.Request) {
	tenantID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-id", "invalid tenant ID")
		return
	}

	checksum, count, err := h.offboardingService.ExportTenantData(r.Context(), tenantID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "export-failed", err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"tenant_id":    tenantID,
		"checksum":     checksum,
		"member_count": count,
	})
}

type internalTransitionRequest struct {
	ToState     string `json:"to_state"`
	Reason      string `json:"reason,omitempty"`
	ActorUserID string `json:"actor_user_id"`
}

func (h *InternalTenantOffboardingHandler) Transition(w http.ResponseWriter, r *http.Request) {
	tenantID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-id", "invalid tenant ID")
		return
	}

	var req internalTransitionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "invalid request body")
		return
	}
	actorID, err := uuid.Parse(req.ActorUserID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-actor", "actor_user_id is required and must be a valid UUID")
		return
	}

	// EnsureState, not Transition: the workflow retries this call, and a
	// tenant already in the requested state is a success (200), not a
	// conflict (T1a plan section 8.4). A refused transition is 409, which the
	// workflow treats as final: e.g. an admin re-activated the tenant during
	// its grace period, so it must not be deprovisioned or purged.
	transition, changed, err := h.stateService.EnsureState(r.Context(), tenantID, &model.TransitionTenantStateRequest{ToState: req.ToState, Reason: req.Reason}, actorID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusConflict, "transition-rejected", err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if !changed {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"tenant_id": tenantID, "to_state": req.ToState, "unchanged": true})
		return
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(transition)
}

func (h *InternalTenantOffboardingHandler) Purge(w http.ResponseWriter, r *http.Request) {
	tenantID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-id", "invalid tenant ID")
		return
	}

	count, err := h.offboardingService.PurgeTenantUsers(r.Context(), tenantID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "purge-failed", err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"tenant_id":    tenantID,
		"purged_count": count,
	})
}
