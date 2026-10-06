package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	enumspb "go.temporal.io/api/enums/v1"
	"go.temporal.io/api/serviceerror"
	"go.temporal.io/sdk/client"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
)

// TenantOffboardingWorkflowID is the deterministic workflow ID for a
// tenant's offboarding (T1a plan section 8.4). The lifecycle worker's code
// pins the same value in its own test.
func TenantOffboardingWorkflowID(tenantID uuid.UUID) string {
	return "tenant-offboard-" + tenantID.String()
}

// offboardAuditor records the start, with the free-text reason, in the
// audit chain. Satisfied by *service.AuditService.
type offboardAuditor interface {
	Log(ctx context.Context, entry model.AuditEntry) string
}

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
	Temporal           TenantOffboardingWorkflowStarter // nil until Temporal connects -> 503
	TaskQueue          string
	DefaultGracePeriod time.Duration
	// Audit records each start and its reason (T1a plan invariant 5: the
	// reason is free text, so it stays out of workflow history). nil: not
	// recorded (tests only; main.go always sets it).
	Audit offboardAuditor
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
//
// Identifiers only (T1a plan invariant 5): no reason, name or e-mail, since
// any client with `read` on the namespace can read workflow history.
type tenantOffboardingWorkflowInput struct {
	TenantID    uuid.UUID     `json:"tenant_id"`
	RequestedBy uuid.UUID     `json:"requested_by"`
	GracePeriod time.Duration `json:"grace_period"`
}

func (h *AdminTenantOffboardHandler) Offboard(w http.ResponseWriter, r *http.Request) {
	tenantID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-id", "invalid tenant ID")
		return
	}
	// The System tenant (nil UUID, migration 004) is the platform itself: it
	// is never offboarded. Refused here, before any workflow starts (the
	// workflow would refuse it too, as "no tenant").
	if tenantID == uuid.Nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "system-tenant", "the System tenant cannot be offboarded")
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

	// Deterministic workflow ID, one run per tenant. A request while a run
	// is open, or after one completed, is refused (409) instead of starting
	// a second cascade; only a FAILED run may be started again.
	run, err := h.Temporal.ExecuteWorkflow(r.Context(), client.StartWorkflowOptions{
		ID:                                       TenantOffboardingWorkflowID(tenantID),
		TaskQueue:                                h.TaskQueue,
		WorkflowIDReusePolicy:                    enumspb.WORKFLOW_ID_REUSE_POLICY_ALLOW_DUPLICATE_FAILED_ONLY,
		WorkflowExecutionErrorWhenAlreadyStarted: true,
	}, "TenantOffboardingWorkflow", tenantOffboardingWorkflowInput{
		TenantID:    tenantID,
		RequestedBy: actorID,
		GracePeriod: h.DefaultGracePeriod,
	})
	var started *serviceerror.WorkflowExecutionAlreadyStarted
	if errors.As(err, &started) {
		middleware.WriteRFC7807(w, http.StatusConflict, "offboarding-exists", "this tenant already has an offboarding run (open or completed)")
		return
	}
	if err != nil {
		slog.Error("tenant offboarding start failed", "tenant_id", tenantID, "error", err)
		middleware.WriteRFC7807(w, http.StatusServiceUnavailable, "offboard-start-failed", "the offboarding workflow could not be started; retry later")
		return
	}
	if h.Audit != nil {
		h.Audit.Log(r.Context(), model.AuditEntry{
			TenantID:     tenantID,
			UserID:       &actorID,
			ResourceType: "tenant",
			ResourceID:   tenantID.String(),
			Action:       "admin.tenant.offboard",
			Metadata:     map[string]interface{}{"reason": req.Reason, "workflow_id": run.GetID(), "run_id": run.GetRunID()},
		})
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(map[string]string{
		"workflow_id": run.GetID(),
		"run_id":      run.GetRunID(),
		"status":      "offboarding_started",
	})
}
