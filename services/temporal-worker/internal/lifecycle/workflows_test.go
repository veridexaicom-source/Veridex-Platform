package lifecycle

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/testsuite"
	"go.temporal.io/sdk/workflow"
)

var (
	tenant = uuid.MustParse("6f1c2a7e-0b4d-4c3a-9e2f-1a2b3c4d5e6f")
	admin  = uuid.MustParse("0d9e8f7a-6b5c-4d3e-8f2a-9b8c7d6e5f4a")
)

// The IDs are a contract with auth-service, pinned for the same tenant in
// its handler test (tenant_workflow_start_test.go).
func TestWorkflowIDsMatchAuthService(t *testing.T) {
	if got := OffboardingWorkflowID(tenant); got != "tenant-offboard-6f1c2a7e-0b4d-4c3a-9e2f-1a2b3c4d5e6f" {
		t.Errorf("offboarding ID %q", got)
	}
	if got := ProvisioningWorkflowID(tenant); got != "tenant-provision-v1-6f1c2a7e-0b4d-4c3a-9e2f-1a2b3c4d5e6f" {
		t.Errorf("provisioning ID %q", got)
	}
}

// calls records each activity call with the workflow time it ran at.
type calls struct {
	mu  sync.Mutex
	log []string
	at  map[string]time.Time
}

func (c *calls) add(name string, at time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.log = append(c.log, name)
	if c.at == nil {
		c.at = map[string]time.Time{}
	}
	c.at[name] = at
}

func newEnv(t *testing.T) *testsuite.TestWorkflowEnvironment {
	t.Helper()
	var s testsuite.WorkflowTestSuite
	env := s.NewTestWorkflowEnvironment()
	env.RegisterWorkflowWithOptions(OffboardingWorkflow, workflow.RegisterOptions{Name: WorkflowOffboarding})
	env.RegisterWorkflowWithOptions(ProvisioningWorkflow, workflow.RegisterOptions{Name: WorkflowProvisioning})
	env.RegisterWorkflowWithOptions(ReconcileWorkflow, workflow.RegisterOptions{Name: WorkflowReconcile})
	a := &Activities{}
	for name, fn := range map[string]any{
		ActivityExport: a.ExportTenantData, ActivityTransition: a.TransitionTenantState, ActivityPurge: a.PurgeTenantData,
		ActivityCheckTenantActive: a.CheckTenantActive, ActivityListActiveTenants: a.ListActiveTenantIDs,
		ActivityEnsureProvisioning: a.EnsureProvisioningStarted, ActivityRecordReconcile: a.RecordReconcileSuccess,
	} {
		env.RegisterActivityWithOptions(fn, activity.RegisterOptions{Name: name})
	}
	return env
}

func refused(msg string) error {
	return temporal.NewNonRetryableApplicationError(msg, "AuthServiceRefused", nil)
}

func TestOffboardingRunsInOrderAndWaitsTheGracePeriod(t *testing.T) {
	env := newEnv(t)
	start := env.Now()
	c := &calls{}
	env.OnActivity(ActivityExport, mock.Anything, tenant).Return(func(context.Context, uuid.UUID) (ExportResult, error) {
		c.add("export", env.Now())
		return ExportResult{Checksum: "abc", MemberCount: 4}, nil
	})
	env.OnActivity(ActivityTransition, mock.Anything, mock.Anything).Return(func(_ context.Context, in TransitionInput) error {
		if in.TenantID != tenant || in.ActorUserID != admin {
			t.Errorf("transition for %v by %v", in.TenantID, in.ActorUserID)
		}
		switch in.ToState {
		case "suspended":
			if in.Reason != ReasonOffboarding {
				t.Errorf("suspend reason %q", in.Reason)
			}
		case "deprovisioned":
			if in.Reason != ReasonGraceElapsed {
				t.Errorf("deprovision reason %q", in.Reason)
			}
		}
		c.add(in.ToState, env.Now())
		return nil
	})
	env.OnActivity(ActivityPurge, mock.Anything, tenant).Return(func(context.Context, uuid.UUID) (PurgeResult, error) {
		c.add("purge", env.Now())
		return PurgeResult{PurgedCount: 4}, nil
	})

	const grace = 720 * time.Hour
	env.ExecuteWorkflow(WorkflowOffboarding, OffboardingInput{TenantID: tenant, RequestedBy: admin, GracePeriod: grace})
	if !env.IsWorkflowCompleted() || env.GetWorkflowError() != nil {
		t.Fatalf("workflow: %v", env.GetWorkflowError())
	}
	var out OffboardingOutput
	if err := env.GetWorkflowResult(&out); err != nil {
		t.Fatal(err)
	}
	want := []string{"export", "suspended", "deprovisioned", "purge"}
	if len(c.log) != len(want) {
		t.Fatalf("calls %v, want %v", c.log, want)
	}
	for i := range want {
		if c.log[i] != want[i] {
			t.Fatalf("calls %v, want %v", c.log, want)
		}
	}
	// Invariant 4: nothing is deprovisioned (or purged) before grace + margin.
	if d := c.at["deprovisioned"].Sub(start); d < grace+time.Minute {
		t.Errorf("deprovisioned %s after start, before grace %s + 1m", d, grace)
	}
	if out.ExportChecksum != "abc" || out.ExportedMembers != 4 || out.PurgedMembers != 4 || out.DeprovisionedAt.Before(start.Add(grace)) {
		t.Errorf("output %+v", out)
	}
}

// An admin re-activated the tenant during the grace period: auth-service
// refuses the deprovision (409, final). The run fails and nothing is purged.
func TestOffboardingNeverPurgesAfterARefusedDeprovision(t *testing.T) {
	env := newEnv(t)
	purged := false
	deprovisionCalls := 0
	env.OnActivity(ActivityExport, mock.Anything, mock.Anything).Return(ExportResult{}, nil)
	env.OnActivity(ActivityTransition, mock.Anything, mock.Anything).Return(func(_ context.Context, in TransitionInput) error {
		if in.ToState == "deprovisioned" {
			deprovisionCalls++
			return refused("invalid transition: active -> deprovisioned")
		}
		return nil
	})
	env.OnActivity(ActivityPurge, mock.Anything, mock.Anything).Return(func(context.Context, uuid.UUID) (PurgeResult, error) {
		purged = true
		return PurgeResult{}, nil
	})
	env.ExecuteWorkflow(WorkflowOffboarding, OffboardingInput{TenantID: tenant, RequestedBy: admin, GracePeriod: time.Hour})
	if env.GetWorkflowError() == nil {
		t.Fatal("the run completed after a refused deprovision")
	}
	if purged {
		t.Fatal("PURGED after a refused deprovision")
	}
	if deprovisionCalls != 1 {
		t.Errorf("a final refusal was retried: %d calls", deprovisionCalls)
	}
}

// A transient auth-service failure is retried, and the run completes.
func TestOffboardingRetriesTransientFailures(t *testing.T) {
	env := newEnv(t)
	exports := 0
	env.OnActivity(ActivityExport, mock.Anything, mock.Anything).Return(func(context.Context, uuid.UUID) (ExportResult, error) {
		exports++
		if exports < 3 {
			return ExportResult{}, errors.New("auth-service answered 503")
		}
		return ExportResult{Checksum: "x"}, nil
	})
	env.OnActivity(ActivityTransition, mock.Anything, mock.Anything).Return(nil)
	env.OnActivity(ActivityPurge, mock.Anything, mock.Anything).Return(PurgeResult{}, nil)
	env.ExecuteWorkflow(WorkflowOffboarding, OffboardingInput{TenantID: tenant, RequestedBy: admin, GracePeriod: time.Hour})
	if err := env.GetWorkflowError(); err != nil || exports != 3 {
		t.Fatalf("err %v after %d exports", err, exports)
	}
}

func TestOffboardingRefusesBadInputBeforeAnyEffect(t *testing.T) {
	for name, in := range map[string]OffboardingInput{
		"no tenant":   {RequestedBy: admin, GracePeriod: time.Hour},
		"no actor":    {TenantID: tenant, GracePeriod: time.Hour},
		"no grace":    {TenantID: tenant, RequestedBy: admin},
		"short grace": {TenantID: tenant, RequestedBy: admin, GracePeriod: 30 * time.Second},
	} {
		t.Run(name, func(t *testing.T) {
			env := newEnv(t)
			touched := false
			env.OnActivity(ActivityExport, mock.Anything, mock.Anything).Return(func(context.Context, uuid.UUID) (ExportResult, error) {
				touched = true
				return ExportResult{}, nil
			})
			env.ExecuteWorkflow(WorkflowOffboarding, in)
			if env.GetWorkflowError() == nil || touched {
				t.Errorf("err %v, export called %v", env.GetWorkflowError(), touched)
			}
		})
	}
}

func TestProvisioningV1(t *testing.T) {
	env := newEnv(t)
	env.OnActivity(ActivityCheckTenantActive, mock.Anything, tenant).Return(nil).Once()
	env.ExecuteWorkflow(WorkflowProvisioning, ProvisioningInput{TenantID: tenant})
	if err := env.GetWorkflowError(); err != nil {
		t.Fatal(err)
	}
	env.AssertExpectations(t)

	env = newEnv(t)
	checks := 0
	env.OnActivity(ActivityCheckTenantActive, mock.Anything, tenant).Return(func(context.Context, uuid.UUID) error {
		checks++
		return temporal.NewNonRetryableApplicationError("not active", "TenantNotActive", nil)
	})
	env.ExecuteWorkflow(WorkflowProvisioning, ProvisioningInput{TenantID: tenant})
	if env.GetWorkflowError() == nil || checks != 1 {
		t.Errorf("inactive tenant: err %v after %d checks", env.GetWorkflowError(), checks)
	}

	env = newEnv(t)
	env.ExecuteWorkflow(WorkflowProvisioning, ProvisioningInput{})
	if env.GetWorkflowError() == nil {
		t.Error("nil tenant accepted")
	}
}

func TestReconcile(t *testing.T) {
	ids := []uuid.UUID{uuid.New(), uuid.New(), tenant}

	env := newEnv(t)
	recorded := false
	env.OnActivity(ActivityListActiveTenants, mock.Anything).Return(ids, nil)
	env.OnActivity(ActivityEnsureProvisioning, mock.Anything, ids).Return(EnsureResult{Started: 1, Existing: 2}, nil)
	env.OnActivity(ActivityRecordReconcile, mock.Anything).Return(func(context.Context) error { recorded = true; return nil })
	env.ExecuteWorkflow(WorkflowReconcile)
	var out ReconcileOutput
	if err := env.GetWorkflowError(); err != nil {
		t.Fatal(err)
	}
	_ = env.GetWorkflowResult(&out)
	if out != (ReconcileOutput{ActiveTenants: 3, Started: 1, Existing: 2}) || !recorded {
		t.Errorf("output %+v recorded %v", out, recorded)
	}

	// No tenants: nothing to start, still a successful run.
	env = newEnv(t)
	env.OnActivity(ActivityListActiveTenants, mock.Anything).Return([]uuid.UUID{}, nil)
	env.OnActivity(ActivityRecordReconcile, mock.Anything).Return(nil)
	env.ExecuteWorkflow(WorkflowReconcile)
	if err := env.GetWorkflowError(); err != nil {
		t.Fatal(err)
	}

	// A failed run is not recorded as a success (the freshness alert fires).
	env = newEnv(t)
	recorded = false
	env.OnActivity(ActivityListActiveTenants, mock.Anything).Return(ids, nil)
	env.OnActivity(ActivityEnsureProvisioning, mock.Anything, ids).Return(EnsureResult{}, refused("bad"))
	env.OnActivity(ActivityRecordReconcile, mock.Anything).Return(func(context.Context) error { recorded = true; return nil })
	env.ExecuteWorkflow(WorkflowReconcile)
	if env.GetWorkflowError() == nil || recorded {
		t.Errorf("err %v recorded %v", env.GetWorkflowError(), recorded)
	}
}
