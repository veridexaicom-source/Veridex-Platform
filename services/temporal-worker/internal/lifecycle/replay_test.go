package lifecycle

import (
	"path/filepath"
	"testing"
	"time"

	"go.temporal.io/sdk/worker"
	"go.temporal.io/sdk/workflow"
)

func newReplayer() worker.WorkflowReplayer {
	r := worker.NewWorkflowReplayer()
	r.RegisterWorkflowWithOptions(OffboardingWorkflow, workflow.RegisterOptions{Name: WorkflowOffboarding})
	r.RegisterWorkflowWithOptions(ProvisioningWorkflow, workflow.RegisterOptions{Name: WorkflowProvisioning})
	r.RegisterWorkflowWithOptions(ReconcileWorkflow, workflow.RegisterOptions{Name: WorkflowReconcile})
	return r
}

// Every history in testdata was recorded from a real dev server running a
// released revision (integration_test.go, UPDATE_HISTORY=1). The current
// code must replay each one without a non-determinism error: that is what
// lets a new worker take over a run an old worker started, including an
// offboarding asleep in its 30-day grace period (plan invariant 6). Never
// delete or re-record a released revision's history.
//
// The recordings used the integration test's grace bounds (seconds), so
// the replay uses them too; they change no command, only the input check.
func TestReplayRecordedHistories(t *testing.T) {
	oldMin, oldMargin := minGracePeriod, graceMargin
	minGracePeriod, graceMargin = time.Second, time.Second
	defer func() { minGracePeriod, graceMargin = oldMin, oldMargin }()

	files, err := filepath.Glob("testdata/lifecycle-*-history.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) < 4 {
		t.Fatalf("recorded histories: %v, want offboarding, offboarding-cancelled, provisioning, reconcile", files)
	}
	for _, f := range files {
		t.Run(filepath.Base(f), func(t *testing.T) {
			if err := newReplayer().ReplayWorkflowHistoryFromJSONFile(nil, f); err != nil {
				t.Errorf("replay: %v", err)
			}
		})
	}
}
