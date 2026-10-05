// Package lifecycle runs tenant lifecycle workflows on the
// temporal-worker-lifecycle queue (T1a plan D4, "docs/Engineering
// Documents/t1a-tenant-lifecycle-plan.md"): TenantOffboarding and
// TenantProvisioning, started by auth-service, and the hourly
// TenantProvisioningReconcile, started by a Temporal Schedule.
//
// Workflow inputs and results hold identifiers and counts only (plan
// invariant 5). Every activity is idempotent (section 8.4), so a retry never
// applies an effect twice.
package lifecycle

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

// Workflow type names. auth-service starts the first two by these names.
const (
	WorkflowOffboarding  = "TenantOffboardingWorkflow"
	WorkflowProvisioning = "TenantProvisioningWorkflow"
	WorkflowReconcile    = "TenantProvisioningReconcileWorkflow"
)

// ProvisioningVersion versions the provisioning step list (plan section
// 8.3). v1 is the guard step only; ingestion-service adds its upload-policy
// step as v2, with a new ID for every tenant, so the reconcile provisions
// them all again. auth-service holds the same constant.
const ProvisioningVersion = "v1"

// OffboardingWorkflowID and ProvisioningWorkflowID are the deterministic
// workflow IDs; auth-service builds the same ones (pinned in both modules).
func OffboardingWorkflowID(tenantID uuid.UUID) string { return "tenant-offboard-" + tenantID.String() }

func ProvisioningWorkflowID(tenantID uuid.UUID) string {
	return "tenant-provision-" + ProvisioningVersion + "-" + tenantID.String()
}

// Transition reasons are fixed codes, never caller text.
const (
	ReasonOffboarding   = "tenant offboarding"
	ReasonGraceElapsed  = "offboarding grace period elapsed"
	activityTimeout     = 30 * time.Second
	listActivityTimeout = 2 * time.Minute
)

// graceMargin keeps the deprovision past auth-service's own grace end;
// minGracePeriod refuses a run whose grace is too short to mean anything.
// Variables only so the dev-server integration test and its recorded
// histories can run in seconds; production code never changes them.
var (
	graceMargin    = time.Minute
	minGracePeriod = time.Minute
)

// OffboardingInput is auth-service's start input (identifiers only).
type OffboardingInput struct {
	TenantID    uuid.UUID     `json:"tenant_id"`
	RequestedBy uuid.UUID     `json:"requested_by"`
	GracePeriod time.Duration `json:"grace_period"`
}

// OffboardingOutput is the completed run's result.
type OffboardingOutput struct {
	ExportChecksum  string    `json:"export_checksum"`
	ExportedMembers int       `json:"exported_members"`
	PurgedMembers   int       `json:"purged_members"`
	DeprovisionedAt time.Time `json:"deprovisioned_at"`
}

// ProvisioningInput is auth-service's (and the reconcile's) start input.
type ProvisioningInput struct {
	TenantID uuid.UUID `json:"tenant_id"`
}

// ReconcileOutput summarises one reconcile run.
type ReconcileOutput struct {
	ActiveTenants int `json:"active_tenants"`
	Started       int `json:"started"`
	Existing      int `json:"existing"`
}

// errBadInput fails the run at once: retrying cannot fix its input.
func errBadInput(msg string) error {
	return temporal.NewNonRetryableApplicationError(msg, "InvalidInput", nil)
}

func activityOptions(timeout time.Duration) workflow.ActivityOptions {
	return workflow.ActivityOptions{
		StartToCloseTimeout: timeout,
		RetryPolicy: &temporal.RetryPolicy{
			InitialInterval:    time.Second,
			BackoffCoefficient: 2,
			MaximumInterval:    time.Minute,
			MaximumAttempts:    10,
		},
	}
}

// OffboardingWorkflow exports the tenant, suspends it, waits out the grace
// period, deprovisions it and purges its users (D169, migrated).
//
// The purge runs only after auth-service accepted the deprovision. If an
// admin re-activated the tenant during the grace period, auth-service
// refuses that transition (409, a final error here), so the run fails
// before the purge and nothing is deleted (plan invariant 4).
func OffboardingWorkflow(ctx workflow.Context, in OffboardingInput) (OffboardingOutput, error) {
	switch {
	case in.TenantID == uuid.Nil:
		return OffboardingOutput{}, errBadInput("tenant_id is required")
	case in.RequestedBy == uuid.Nil:
		return OffboardingOutput{}, errBadInput("requested_by is required")
	case in.GracePeriod < minGracePeriod:
		return OffboardingOutput{}, errBadInput(fmt.Sprintf("grace_period %s is under %s", in.GracePeriod, minGracePeriod))
	}
	ctx = workflow.WithActivityOptions(ctx, activityOptions(activityTimeout))
	log := workflow.GetLogger(ctx)

	var export ExportResult
	if err := workflow.ExecuteActivity(ctx, ActivityExport, in.TenantID).Get(ctx, &export); err != nil {
		return OffboardingOutput{}, fmt.Errorf("export: %w", err)
	}
	if err := workflow.ExecuteActivity(ctx, ActivityTransition, TransitionInput{
		TenantID: in.TenantID, ToState: "suspended", Reason: ReasonOffboarding, ActorUserID: in.RequestedBy,
	}).Get(ctx, nil); err != nil {
		return OffboardingOutput{}, fmt.Errorf("suspend: %w", err)
	}
	log.Info("tenant suspended; grace period running", "tenant_id", in.TenantID, "grace_period", in.GracePeriod)

	if err := workflow.Sleep(ctx, in.GracePeriod+graceMargin); err != nil {
		return OffboardingOutput{}, fmt.Errorf("grace period: %w", err)
	}

	if err := workflow.ExecuteActivity(ctx, ActivityTransition, TransitionInput{
		TenantID: in.TenantID, ToState: "deprovisioned", Reason: ReasonGraceElapsed, ActorUserID: in.RequestedBy,
	}).Get(ctx, nil); err != nil {
		return OffboardingOutput{}, fmt.Errorf("deprovision (nothing purged): %w", err)
	}
	deprovisionedAt := workflow.Now(ctx)

	var purge PurgeResult
	if err := workflow.ExecuteActivity(ctx, ActivityPurge, in.TenantID).Get(ctx, &purge); err != nil {
		return OffboardingOutput{}, fmt.Errorf("purge: %w", err)
	}
	log.Info("tenant offboarded", "tenant_id", in.TenantID, "purged_members", purge.PurgedCount)
	return OffboardingOutput{
		ExportChecksum:  export.Checksum,
		ExportedMembers: export.MemberCount,
		PurgedMembers:   purge.PurgedCount,
		DeprovisionedAt: deprovisionedAt,
	}, nil
}

// provisioningSteps is the v1 step list: activity names run in order, each
// idempotent. v1 holds only the guard that the tenant exists and is active.
var provisioningSteps = []string{ActivityCheckTenantActive}

// ProvisioningWorkflow runs the provisioning steps of ProvisioningVersion
// for one tenant.
func ProvisioningWorkflow(ctx workflow.Context, in ProvisioningInput) error {
	if in.TenantID == uuid.Nil {
		return errBadInput("tenant_id is required")
	}
	ctx = workflow.WithActivityOptions(ctx, activityOptions(activityTimeout))
	for _, step := range provisioningSteps {
		if err := workflow.ExecuteActivity(ctx, step, in.TenantID).Get(ctx, nil); err != nil {
			return fmt.Errorf("%s: %w", step, err)
		}
	}
	return nil
}

// ReconcileWorkflow is the backstop for a provisioning start that never
// reached Temporal, or a run that failed: it starts provisioning for every
// active tenant without a running or completed run of the current version.
// Only identifiers and counts cross into history.
func ReconcileWorkflow(ctx workflow.Context) (ReconcileOutput, error) {
	ctx = workflow.WithActivityOptions(ctx, activityOptions(listActivityTimeout))
	var ids []uuid.UUID
	if err := workflow.ExecuteActivity(ctx, ActivityListActiveTenants).Get(ctx, &ids); err != nil {
		return ReconcileOutput{}, fmt.Errorf("list active tenants: %w", err)
	}
	var res EnsureResult
	if len(ids) > 0 {
		if err := workflow.ExecuteActivity(ctx, ActivityEnsureProvisioning, ids).Get(ctx, &res); err != nil {
			return ReconcileOutput{}, fmt.Errorf("ensure provisioning: %w", err)
		}
	}
	if err := workflow.ExecuteActivity(ctx, ActivityRecordReconcile).Get(ctx, nil); err != nil {
		return ReconcileOutput{}, fmt.Errorf("record reconcile: %w", err)
	}
	return ReconcileOutput{ActiveTenants: len(ids), Started: res.Started, Existing: res.Existing}, nil
}
