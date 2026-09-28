package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"go.temporal.io/sdk/client"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/middleware"
)

// TenantOffboardingWorkflowStarter is satisfied by client.Client -- an
// interface so tests can fake the Temporal dependency, matching
// data-consistency's erasure.Handler precedent.
type TenantOffboardingWorkflowStarter interface {
	ExecuteWorkflow(ctx context.Context, options client.StartWorkflowOptions, workflow interface{}, args ...interface{}) (client.WorkflowRun, error)
}

// AdminTenantOffboardHandler starts D169's TenantOffboardingWorkflow
// (temporal-workers). Cross-tenant, AdminGuard-only, matching
// AdminTenantHandler's convention. The workflow itself owns the actual
// export -> suspend -> retention-hold -> deprovision -> purge sequence; this
// handler only validates the request and starts it.
type AdminTenantOffboardHandler struct {
	Temporal            TenantOffboardingWorkflowStarter // nil until Temporal connects -> 503
	TaskQueue           string
	DefaultGracePeriod  time.Duration
}

func NewAdminTenantOffboardHandler(taskQueue string, defaultGracePeriod time.Duration) *AdminTenantOffboardHandler {
	return &AdminTenantOffboardHandler{TaskQueue: taskQueue, DefaultGracePeriod: defaultGracePeriod}
}

type offboardTenantRequest struct {
	Reason string `json:"reason,omitempty"`
}

// tenantOffboardingWorkflowInput mirrors
// temporal-workers/internal/workflows.TenantOffboardingInput's JSON shape --
// duplicated rather than imported, since auth-service does not (and should
// not) depend on temporal-workers' Go module; Temporal matches workflow
// input by field name/type at the wire boundary, not by shared Go types.
type tenantOffboardingWorkflowInput struct {
	TenantID    uuid.UUID     `json:"tenant_id"`
	RequestedBy uuid.UUID     `json:"requested_by"`
	GracePeriod time.Duration `json:"grace_period"`
	Reason      string        `json:"reason,omitempty"`
}

func (h *AdminTenantOffboardHandler) Offboard(w http.ResponseWriter, r *http.Request) {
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

	var req offboardTenantRequest
	_ = json.NewDecoder(r.Body).Decode(&req) // body is optional (reason only)

	if h.Temporal == nil {
		middleware.WriteRFC7807(w, http.StatusServiceUnavailable, "temporal-unavailable", "offboarding workflow backend not ready (Temporal not connected)")
		return
	}

	// Deterministic workflow ID: a duplicate offboard request for the same
	// tenant attaches to / is rejected against the already-running workflow
	// instead of starting a second cascade.
	run, err := h.Temporal.ExecuteWorkflow(r.Context(), client.StartWorkflowOptions{
		ID:        "tenant-offboard-" + tenantID.String(),
		TaskQueue: h.TaskQueue,
	}, "TenantOffboardingWorkflow", tenantOffboardingWorkflowInput{
		TenantID:    tenantID,
		RequestedBy: actorID,
		GracePeriod: h.DefaultGracePeriod,
		Reason:      req.Reason,
	})
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "offboard-start-failed", err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(map[string]string{
		"workflow_id": run.GetID(),
		"run_id":      run.GetRunID(),
		"status":      "offboarding_started",
	})
}
