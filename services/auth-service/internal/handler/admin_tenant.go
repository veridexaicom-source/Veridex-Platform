package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	enumspb "go.temporal.io/api/enums/v1"
	"go.temporal.io/api/serviceerror"
	"go.temporal.io/sdk/client"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/service"
)

type AdminTenantHandler struct {
	tenantService *service.TenantService
	auditService  *service.AuditService

	// Temporal starts TenantProvisioningWorkflow (temporal-workers) after a
	// successful Create -- nil until Temporal connects (mirrors
	// AdminTenantOffboardHandler.Temporal), but unlike that handler, a nil or
	// failed start here does NOT fail the HTTP response: the tenant row
	// already committed, and TenantProvisioningReconcileWorkflow's hourly
	// sweep is the backstop, so this is a best-effort fast path, not the only
	// path (tenant onboarding gap fix, 2026-08-19).
	Temporal  TenantOffboardingWorkflowStarter
	TaskQueue string
}

func NewAdminTenantHandler(svc *service.TenantService, audit *service.AuditService, taskQueue string) *AdminTenantHandler {
	return &AdminTenantHandler{
		tenantService: svc,
		auditService:  audit,
		TaskQueue:     taskQueue,
	}
}

func (h *AdminTenantHandler) List(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	tenants, err := h.tenantService.List(r.Context(), status)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "list-failed", err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tenants)
}

func (h *AdminTenantHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req model.CreateTenantRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "invalid request body")
		return
	}
	if req.Name == "" || req.Slug == "" {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "missing-fields", "name and slug are required")
		return
	}
	if req.Type != "" && req.Type != "customer" && req.Type != "test" {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-type", "type must be 'customer' or 'test'")
		return
	}

	tenant, err := h.tenantService.Create(r.Context(), &req)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "create-failed", err.Error())
		return
	}

	h.auditService.Log(r.Context(), model.AuditEntry{
		TenantID:     tenant.ID,
		ResourceType: "tenant",
		ResourceID:   tenant.ID.String(),
		Action:       "admin.tenant.create",
	})

	h.startProvisioning(r.Context(), tenant.ID)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(tenant)
}

// tenantProvisioningWorkflowInput mirrors temporal-workers/internal/workflows.
// TenantProvisioningInput's JSON shape -- duplicated rather than imported,
// same reasoning as tenantOffboardingWorkflowInput in admin_tenant_offboard.go:
// auth-service does not (and should not) depend on temporal-workers' Go
// module, and Temporal matches workflow input by field name/type at the wire
// boundary, not by shared Go types.
type tenantProvisioningWorkflowInput struct {
	TenantID uuid.UUID `json:"tenant_id"`
}

// TenantProvisioningVersion is the version of the provisioning step list
// (T1a plan section 8.3). v1 is a guard step only; ingestion-service adds
// its upload-policy step as v2. A new version gives every tenant a new
// workflow ID, so the reconcile provisions them all again under it.
const TenantProvisioningVersion = "v1"

// TenantProvisioningWorkflowID is the deterministic workflow ID for a
// tenant's provisioning under the current version. The lifecycle worker's
// code pins the same value in its own test.
func TenantProvisioningWorkflowID(tenantID uuid.UUID) string {
	return "tenant-provision-" + TenantProvisioningVersion + "-" + tenantID.String()
}

// startProvisioning fires TenantProvisioningWorkflow (temporal-workers) for a
// newly created tenant. Best-effort: logs and returns on any failure to
// connect or start rather than propagating an error, since the tenant is
// already created and TenantProvisioningReconcileWorkflow's hourly sweep will
// pick up anything missed here.
func (h *AdminTenantHandler) startProvisioning(ctx context.Context, tenantID uuid.UUID) {
	if h.Temporal == nil {
		slog.Warn("tenant provisioning workflow not started: Temporal not connected", "tenant_id", tenantID)
		return
	}
	_, err := h.Temporal.ExecuteWorkflow(ctx, client.StartWorkflowOptions{
		ID:        TenantProvisioningWorkflowID(tenantID),
		TaskQueue: h.TaskQueue,
		// A failed run may be started again (by the reconcile); a running
		// or completed one is never duplicated.
		WorkflowIDReusePolicy:                    enumspb.WORKFLOW_ID_REUSE_POLICY_ALLOW_DUPLICATE_FAILED_ONLY,
		WorkflowExecutionErrorWhenAlreadyStarted: true,
	}, "TenantProvisioningWorkflow", tenantProvisioningWorkflowInput{TenantID: tenantID})
	var started *serviceerror.WorkflowExecutionAlreadyStarted
	switch {
	case errors.As(err, &started):
		slog.Info("tenant provisioning already started", "tenant_id", tenantID)
	case err != nil:
		slog.Warn("tenant provisioning workflow start failed; hourly reconcile will backfill", "tenant_id", tenantID, "error", err)
	}
}

func (h *AdminTenantHandler) Update(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	tenantID, err := uuid.Parse(idStr)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-id", "invalid tenant ID")
		return
	}

	var req model.UpdateTenantRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "invalid request body")
		return
	}

	tenant, err := h.tenantService.Update(r.Context(), tenantID, &req)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "update-failed", err.Error())
		return
	}

	h.auditService.Log(r.Context(), model.AuditEntry{
		TenantID:     tenant.ID,
		ResourceType: "tenant",
		ResourceID:   tenant.ID.String(),
		Action:       "admin.tenant.update",
	})

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tenant)
}

func (h *AdminTenantHandler) Delete(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	tenantID, err := uuid.Parse(idStr)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-id", "invalid tenant ID")
		return
	}

	if err := h.tenantService.Terminate(r.Context(), tenantID); err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "delete-failed", err.Error())
		return
	}

	h.auditService.Log(r.Context(), model.AuditEntry{
		TenantID:     tenantID,
		ResourceType: "tenant",
		ResourceID:   tenantID.String(),
		Action:       "admin.tenant.delete",
	})

	w.WriteHeader(http.StatusNoContent)
}
