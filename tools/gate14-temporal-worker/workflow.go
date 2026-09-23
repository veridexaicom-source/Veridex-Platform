package main

import (
	"context"
	"fmt"
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

// timerDuration is G14-C5's durable timer. The spec fixes it at 120 s: long
// enough for the operator to delete the history, matching and frontend pods
// while it is pending. It is deliberately not a flag.
const timerDuration = 120 * time.Second

// C5Workflow is G14-C5's workflow: activity 1, a durable timer, then
// activities 2 and 3. Its result is assembled from the three activity
// results, so it equals expectedResult(nonce) only if every activity really
// ran and returned; a workflow that skipped one cannot produce it.
//
// Replay safety: the only inputs are the nonce and activity results, both
// recorded in history. No wall clock, randomness, map iteration or I/O.
func C5Workflow(ctx workflow.Context, nonce string) (string, error) {
	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 30 * time.Second,
		// Unlimited attempts: the check is bounded by the workflow's
		// execution timeout, and a server restart must be retried through,
		// not surfaced as a failure.
		RetryPolicy: &temporal.RetryPolicy{
			InitialInterval:    time.Second,
			BackoffCoefficient: 2,
			MaximumInterval:    15 * time.Second,
		},
	})

	var r1, r2, r3 string
	if err := workflow.ExecuteActivity(ctx, Step1, nonce).Get(ctx, &r1); err != nil {
		return "", fmt.Errorf("step1: %w", err)
	}
	if err := workflow.NewTimer(ctx, timerDuration).Get(ctx, nil); err != nil {
		return "", fmt.Errorf("timer: %w", err)
	}
	if err := workflow.ExecuteActivity(ctx, Step2, nonce).Get(ctx, &r2); err != nil {
		return "", fmt.Errorf("step2: %w", err)
	}
	if err := workflow.ExecuteActivity(ctx, Step3, nonce).Get(ctx, &r3); err != nil {
		return "", fmt.Errorf("step3: %w", err)
	}
	return r1 + "|" + r2 + "|" + r3, nil
}

// The three activities are pure functions of the nonce, so a retried or
// duplicated execution has no side effect and returns the same value.

func Step1(_ context.Context, nonce string) (string, error) { return "step1:" + nonce, nil }
func Step2(_ context.Context, nonce string) (string, error) { return "step2:" + nonce, nil }
func Step3(_ context.Context, nonce string) (string, error) { return "step3:" + nonce, nil }

// activityTypes are the registered names of Step1..Step3 (the SDK registers
// a function under its own name). The verdict requires one completion of each.
var activityTypes = []string{"Step1", "Step2", "Step3"}

// expectedResult is the only result G14-C5 accepts for a run with this nonce.
func expectedResult(nonce string) string {
	return "step1:" + nonce + "|step2:" + nonce + "|step3:" + nonce
}
