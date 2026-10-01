package heartbeat

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"

	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/converter"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/testsuite"
	"go.temporal.io/sdk/workflow"
)

// ticks collects the ticks the activity saw, in order.
type ticks struct {
	mu  sync.Mutex
	all []Tick
}

func (t *ticks) record(_ context.Context, tick Tick) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.all = append(t.all, tick)
	return nil
}

func newEnv(t *testing.T, rec func(context.Context, Tick) error) *testsuite.TestWorkflowEnvironment {
	t.Helper()
	return newEnvWithPublish(t, rec, func(context.Context, Tick) error { return nil })
}

func newEnvWithPublish(t *testing.T, rec, pub func(context.Context, Tick) error) *testsuite.TestWorkflowEnvironment {
	t.Helper()
	var s testsuite.WorkflowTestSuite
	env := s.NewTestWorkflowEnvironment()
	env.RegisterWorkflowWithOptions(Workflow, workflow.RegisterOptions{Name: WorkflowName})
	env.RegisterActivityWithOptions(rec, activityOpts())
	env.RegisterActivityWithOptions(pub, activity.RegisterOptions{Name: ActivityPublishHeartbeatMetric})
	return env
}

// A run started on v2 publishes every tick it records, after recording it.
func TestV2PublishesEveryTick(t *testing.T) {
	var recorded, published ticks
	env := newEnvWithPublish(t, recorded.record, published.record)
	env.ExecuteWorkflow(Workflow, Input{Interval: time.Minute, TicksPerRun: 4})
	continuedAs(t, env)
	if len(published.all) != 4 || len(recorded.all) != 4 {
		t.Fatalf("recorded %d, published %d; want 4 and 4", len(recorded.all), len(published.all))
	}
	for i := range published.all {
		if published.all[i] != recorded.all[i] {
			t.Errorf("tick %d: published %+v, recorded %+v", i, published.all[i], recorded.all[i])
		}
	}
}

// continuedAs returns the input the run continued as new with.
func continuedAs(t *testing.T, env *testsuite.TestWorkflowEnvironment) Input {
	t.Helper()
	if !env.IsWorkflowCompleted() {
		t.Fatal("workflow did not finish")
	}
	var can *workflow.ContinueAsNewError
	if err := env.GetWorkflowError(); !errors.As(err, &can) {
		t.Fatalf("want ContinueAsNew, got %v", err)
	}
	if can.WorkflowType.Name != WorkflowName {
		t.Errorf("continued as %q", can.WorkflowType.Name)
	}
	var next Input
	if err := converter.GetDefaultDataConverter().FromPayloads(can.Input, &next); err != nil {
		t.Fatal(err)
	}
	return next
}

func TestTicksThenContinuesAsNewCarryingState(t *testing.T) {
	var got ticks
	env := newEnv(t, got.record)
	env.ExecuteWorkflow(Workflow, Input{Interval: time.Minute, Generation: 4, NextSeq: 40, TicksPerRun: 5})

	next := continuedAs(t, env)
	want := Input{Interval: time.Minute, Generation: 5, NextSeq: 45, TicksPerRun: 5}
	if next != want {
		t.Errorf("continued with %+v, want %+v", next, want)
	}
	if len(got.all) != 5 {
		t.Fatalf("%d ticks, want 5", len(got.all))
	}
	for i, tk := range got.all {
		// The test environment leaves FirstRunID empty, so Chain is checked
		// against a real server in the integration test.
		if tk.Seq != int64(40+i) || tk.Generation != 4 {
			t.Errorf("tick %d = %+v", i, tk)
		}
		if i > 0 {
			if gap := tk.At.Sub(got.all[i-1].At); gap != time.Minute {
				t.Errorf("tick %d came %s after the previous one, want 1m", i, gap)
			}
		}
	}
}

func TestSignalChangesIntervalOfRunningChain(t *testing.T) {
	var got ticks
	env := newEnv(t, got.record)
	// Ticks at 0 and 1m; the signal at 1m30s restarts the wait with 10s.
	env.RegisterDelayedCallback(func() {
		env.SignalWorkflow(SignalInterval, Reconfigure{Interval: 10 * time.Second})
	}, 90*time.Second)
	env.ExecuteWorkflow(Workflow, Input{Interval: time.Minute, TicksPerRun: 4})

	next := continuedAs(t, env)
	if next.Interval != 10*time.Second {
		t.Errorf("carried interval %s, want 10s", next.Interval)
	}
	var gaps []time.Duration
	for i := 1; i < len(got.all); i++ {
		gaps = append(gaps, got.all[i].At.Sub(got.all[i-1].At))
	}
	want := []time.Duration{time.Minute, 40 * time.Second, 10 * time.Second}
	if len(gaps) != len(want) {
		t.Fatalf("gaps %v, want %v", gaps, want)
	}
	for i := range want {
		if gaps[i] != want[i] {
			t.Errorf("gaps %v, want %v", gaps, want)
			break
		}
	}
}

func TestInvalidSignalIsIgnoredAndKeepsTimer(t *testing.T) {
	var got ticks
	env := newEnv(t, got.record)
	for _, bad := range []time.Duration{0, -time.Second, MinInterval - 1, MaxInterval + 1} {
		env.RegisterDelayedCallback(func() {
			env.SignalWorkflow(SignalInterval, Reconfigure{Interval: bad})
		}, 30*time.Second)
	}
	env.ExecuteWorkflow(Workflow, Input{Interval: time.Minute, TicksPerRun: 2})

	if next := continuedAs(t, env); next.Interval != time.Minute {
		t.Errorf("interval changed to %s by an invalid signal", next.Interval)
	}
	if len(got.all) != 2 || got.all[1].At.Sub(got.all[0].At) != time.Minute {
		t.Errorf("invalid signals disturbed the cadence: %+v", got.all)
	}
}

// A signal that arrives during the last wait must not be lost when the run
// continues as new.
func TestSignalDuringLastWaitIsCarriedAcrossContinueAsNew(t *testing.T) {
	var got ticks
	env := newEnv(t, got.record)
	env.RegisterDelayedCallback(func() {
		env.SignalWorkflow(SignalInterval, Reconfigure{Interval: 5 * time.Second})
	}, 30*time.Second)
	env.ExecuteWorkflow(Workflow, Input{Interval: time.Minute, TicksPerRun: 1})
	if next := continuedAs(t, env); next.Interval != 5*time.Second {
		t.Errorf("carried interval %s, want 5s", next.Interval)
	}
}

func TestInvalidInputFailsWithoutRetry(t *testing.T) {
	for name, in := range map[string]Input{
		"zero interval":     {},
		"interval too long": {Interval: MaxInterval + 1},
		"too many ticks":    {Interval: time.Minute, TicksPerRun: MaxTicksPerRun + 1},
		"negative ticks":    {Interval: time.Minute, TicksPerRun: -1},
		"negative seq":      {Interval: time.Minute, NextSeq: -1},
		"negative gen":      {Interval: time.Minute, Generation: -1},
	} {
		t.Run(name, func(t *testing.T) {
			var got ticks
			env := newEnv(t, got.record)
			env.ExecuteWorkflow(Workflow, in)
			var appErr *temporal.ApplicationError
			if err := env.GetWorkflowError(); !errors.As(err, &appErr) || appErr.Type() != ErrInvalidInput || !appErr.NonRetryable() {
				t.Fatalf("want non-retryable %s, got %v", ErrInvalidInput, err)
			}
			if len(got.all) != 0 {
				t.Errorf("ticked on invalid input")
			}
		})
	}
}

// A failing activity is retried, and the tick it carries is recorded once.
func TestActivityRetryRecordsTickOnce(t *testing.T) {
	rec := NewRecorder(slog.New(slog.NewTextHandler(io.Discard, nil)))
	var mu sync.Mutex
	calls := map[int64]int{}
	flaky := func(ctx context.Context, tick Tick) error {
		mu.Lock()
		calls[tick.Seq]++
		n := calls[tick.Seq]
		mu.Unlock()
		if err := rec.RecordHeartbeat(ctx, tick); err != nil {
			return err
		}
		if n < 3 {
			// The effect happened but the completion is "lost": Temporal
			// retries, and the retry must not record a second time.
			return errors.New("completion lost")
		}
		return nil
	}
	env := newEnv(t, flaky)
	env.ExecuteWorkflow(Workflow, Input{Interval: time.Second, TicksPerRun: 3})
	continuedAs(t, env)

	for seq := int64(0); seq < 3; seq++ {
		if calls[seq] != 3 {
			t.Errorf("seq %d: %d attempts, want 3", seq, calls[seq])
		}
	}
	if last, ok := rec.Last(); !ok || last.Seq != 2 {
		t.Errorf("last recorded %+v", last)
	}
}
