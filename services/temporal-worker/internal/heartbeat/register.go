package heartbeat

import (
	"context"
	"fmt"
	"time"

	enumspb "go.temporal.io/api/enums/v1"
	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
	"go.temporal.io/sdk/workflow"

	"github.com/veridexaicom-source/veridex-platform/services/temporal-worker/internal/queues"
)

// Register adds the workflow and its activities to w under fixed names.
func Register(w worker.Registry, r *Recorder, p *Publisher) {
	w.RegisterWorkflowWithOptions(Workflow, workflow.RegisterOptions{Name: WorkflowName})
	w.RegisterActivityWithOptions(r.RecordHeartbeat, activity.RegisterOptions{Name: ActivityRecordHeartbeat})
	w.RegisterActivityWithOptions(p.PublishHeartbeatMetric, activity.RegisterOptions{Name: ActivityPublishHeartbeatMetric})
}

// StartOptions are the options every start of the heartbeat chain uses.
//
//   - One chain per namespace: the workflow ID is fixed.
//   - USE_EXISTING: a start while the chain runs returns the running chain,
//     so every replica can call EnsureRunning at start-up.
//   - ALLOW_DUPLICATE_FAILED_ONLY: a chain that failed, timed out or was
//     terminated can be started again under the same ID.
func StartOptions() client.StartWorkflowOptions {
	return client.StartWorkflowOptions{
		ID:                       WorkflowID,
		TaskQueue:                queues.Liveness,
		WorkflowIDReusePolicy:    enumspb.WORKFLOW_ID_REUSE_POLICY_ALLOW_DUPLICATE_FAILED_ONLY,
		WorkflowIDConflictPolicy: enumspb.WORKFLOW_ID_CONFLICT_POLICY_USE_EXISTING,
	}
}

// EnsureRunning starts the heartbeat chain unless it is already running, and
// returns the run ID of the current run.
func EnsureRunning(ctx context.Context, c client.Client, interval time.Duration) (string, error) {
	in, err := Input{Interval: interval}.Validate()
	if err != nil {
		return "", fmt.Errorf("heartbeat input: %w", err)
	}
	run, err := c.ExecuteWorkflow(ctx, StartOptions(), WorkflowName, in)
	if err != nil {
		return "", fmt.Errorf("start %s: %w", WorkflowID, err)
	}
	return run.GetRunID(), nil
}
