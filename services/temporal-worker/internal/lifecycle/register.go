package lifecycle

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	enumspb "go.temporal.io/api/enums/v1"
	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/worker"
	"go.temporal.io/sdk/workflow"

	"github.com/veridexaicom-source/veridex-platform/services/temporal-worker/internal/queues"
)

// Register adds the three workflows and their activities to w under fixed
// names.
func Register(w worker.Registry, a *Activities) {
	w.RegisterWorkflowWithOptions(OffboardingWorkflow, workflow.RegisterOptions{Name: WorkflowOffboarding})
	w.RegisterWorkflowWithOptions(ProvisioningWorkflow, workflow.RegisterOptions{Name: WorkflowProvisioning})
	w.RegisterWorkflowWithOptions(ReconcileWorkflow, workflow.RegisterOptions{Name: WorkflowReconcile})
	for name, fn := range map[string]any{
		ActivityExport:             a.ExportTenantData,
		ActivityTransition:         a.TransitionTenantState,
		ActivityPurge:              a.PurgeTenantData,
		ActivityCheckTenantActive:  a.CheckTenantActive,
		ActivityListActiveTenants:  a.ListActiveTenantIDs,
		ActivityEnsureProvisioning: a.EnsureProvisioningStarted,
		ActivityRecordReconcile:    a.RecordReconcileSuccess,
	} {
		w.RegisterActivityWithOptions(fn, activity.RegisterOptions{Name: name})
	}
}

// The reconcile Schedule (plan D9).
const (
	ReconcileScheduleID = "tenant-provisioning-reconcile"
	ReconcileWorkflowID = "tenant-provisioning-reconcile"
	ReconcileInterval   = time.Hour
	reconcileRunTimeout = 30 * time.Minute
)

// ReconcileScheduleOptions: hourly; a run still going when the next is due
// is not doubled (SKIP).
func ReconcileScheduleOptions() client.ScheduleOptions {
	return client.ScheduleOptions{
		ID:   ReconcileScheduleID,
		Spec: client.ScheduleSpec{Intervals: []client.ScheduleIntervalSpec{{Every: ReconcileInterval}}},
		Action: &client.ScheduleWorkflowAction{
			ID:                       ReconcileWorkflowID,
			Workflow:                 WorkflowReconcile,
			TaskQueue:                queues.Lifecycle,
			WorkflowExecutionTimeout: reconcileRunTimeout,
		},
		Overlap: enumspb.SCHEDULE_OVERLAP_POLICY_SKIP,
	}
}

// EnsureSchedule creates the reconcile Schedule unless it exists. An
// existing Schedule is left as it is: changing it is a reviewed operation
// (runbook), not something a replica does at start-up.
func EnsureSchedule(ctx context.Context, c client.ScheduleClient) (created bool, err error) {
	_, err = c.Create(ctx, ReconcileScheduleOptions())
	switch {
	case errors.Is(err, temporal.ErrScheduleAlreadyRunning):
		return false, nil
	case err != nil:
		return false, fmt.Errorf("create schedule %s: %w", ReconcileScheduleID, err)
	}
	return true, nil
}

// KeepSchedule calls EnsureSchedule now and every recheck until ctx ends,
// so a deleted Schedule comes back. Any replica may run it.
func KeepSchedule(ctx context.Context, c client.ScheduleClient, recheck time.Duration, log *slog.Logger) {
	for {
		wait := recheck
		created, err := EnsureSchedule(ctx, c)
		switch {
		case ctx.Err() != nil:
			return
		case err != nil:
			log.Error("reconcile schedule not ensured; retrying", "error", err)
			wait = min(recheck, 10*time.Second)
		case created:
			log.Info("reconcile schedule created", "schedule_id", ReconcileScheduleID, "every", ReconcileInterval)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
	}
}
