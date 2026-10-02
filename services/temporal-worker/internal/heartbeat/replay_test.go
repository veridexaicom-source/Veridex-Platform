package heartbeat

import (
	"path/filepath"
	"testing"

	"go.temporal.io/sdk/worker"
	"go.temporal.io/sdk/workflow"
)

// Every history in testdata was recorded from a real server running an
// earlier revision of the workflow (integration_test.go, UPDATE_HISTORY=1).
// The current code must replay each one without a non-determinism error;
// that is what lets a new worker take over a chain an old worker started.
// Never delete or re-record a released revision's history.
func TestReplayRecordedHistories(t *testing.T) {
	files, err := filepath.Glob("testdata/heartbeat-*-history.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("no recorded histories in testdata")
	}
	for _, f := range files {
		t.Run(filepath.Base(f), func(t *testing.T) {
			r := worker.NewWorkflowReplayer()
			r.RegisterWorkflowWithOptions(Workflow, workflow.RegisterOptions{Name: WorkflowName})
			if err := r.ReplayWorkflowHistoryFromJSONFile(nil, f); err != nil {
				t.Errorf("replay: %v", err)
			}
		})
	}
}
