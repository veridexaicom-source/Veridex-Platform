package heartbeat

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	commonpb "go.temporal.io/api/common/v1"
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
	// Ticks at 0 and 1m; the signal at 1m30s sets 10s, counted from the last
	// tick (v3), so it is already due and ticks at once.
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
	want := []time.Duration{time.Minute, 30 * time.Second, 10 * time.Second}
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

// A signal that repeats the current interval, sent more often than the
// interval, must not postpone the ticks (v3).
func TestRepeatedSignalsDoNotPostponeTicks(t *testing.T) {
	var got ticks
	env := newEnv(t, got.record)
	for at := 10 * time.Second; at < 5*time.Minute; at += 10 * time.Second {
		env.RegisterDelayedCallback(func() {
			env.SignalWorkflow(SignalInterval, Reconfigure{Interval: time.Minute})
		}, at)
	}
	env.ExecuteWorkflow(Workflow, Input{Interval: time.Minute, TicksPerRun: 4})
	continuedAs(t, env)
	if len(got.all) != 4 {
		t.Fatalf("%d ticks, want 4", len(got.all))
	}
	for i := 1; i < len(got.all); i++ {
		if gap := got.all[i].At.Sub(got.all[i-1].At); gap != time.Minute {
			t.Errorf("tick %d came %s after the previous one, want 1m", i, gap)
		}
	}
}

// A signal flood ends the run after MaxSignalsPerRun signals, and a valid
// signal in the same batch still applies. All of them are taken before the
// wait, so this does not reach the final drain in Workflow: that runs only
// for signals that share a workflow task with the last timer firing, which
// the test environment cannot produce, so the drain is covered by reasoning.
func TestSignalFloodAppliesBufferedValidSignal(t *testing.T) {
	var got ticks
	var env *testsuite.TestWorkflowEnvironment
	// The signals are sent while the first tick's activity runs, so they are
	// all buffered when the wait starts (the test environment otherwise runs
	// the workflow after each signal, and the last one would never arrive).
	flood := func(ctx context.Context, tick Tick) error {
		if tick.Seq == 0 {
			for i := 0; i < MaxSignalsPerRun; i++ {
				env.SignalWorkflow(SignalInterval, Reconfigure{Interval: 0}) // invalid
			}
			env.SignalWorkflow(SignalInterval, Reconfigure{Interval: 7 * time.Second})
		}
		return got.record(ctx, tick)
	}
	env = newEnv(t, flood)
	env.ExecuteWorkflow(Workflow, Input{Interval: time.Minute, TicksPerRun: 100})

	next := continuedAs(t, env)
	if len(got.all) != 1 {
		t.Errorf("%d ticks; want the run to end after the first, when the flood hit the cap", len(got.all))
	}
	if next.Interval != 7*time.Second {
		t.Errorf("carried interval %s; the buffered signal was not drained", next.Interval)
	}
	if next.NextSeq != 1 || next.Generation != 1 {
		t.Errorf("continued with %+v", next)
	}
}

// The signal cap counts every signal of the run, in any wait, valid or not:
// the run continues as new right after the 500th, and not before.
func TestSignalCapIsPerRunAndExact(t *testing.T) {
	for name, tc := range map[string]struct {
		perTick   []int // signals sent during tick i's activity
		valid     bool
		garbage   bool // payloads that do not decode as Reconfigure
		wantTicks int  // ticks in the run before Continue-As-New
	}{
		"499 in one wait: no early end":      {perTick: []int{MaxSignalsPerRun - 1}, wantTicks: 3},
		"500 in one wait: ends after it":     {perTick: []int{MaxSignalsPerRun}, wantTicks: 1},
		"300 then 200: counted across waits": {perTick: []int{300, 200}, wantTicks: 2},
		"500 undecodable signals count too":  {perTick: []int{MaxSignalsPerRun}, garbage: true, wantTicks: 1},
		"500 valid signals count too":        {perTick: []int{MaxSignalsPerRun}, valid: true, wantTicks: 1},
	} {
		t.Run(name, func(t *testing.T) {
			var got ticks
			var env *testsuite.TestWorkflowEnvironment
			send := func(ctx context.Context, tick Tick) error {
				if int(tick.Seq) < len(tc.perTick) {
					for i := 0; i < tc.perTick[tick.Seq]; i++ {
						iv := time.Duration(0) // invalid
						if tc.valid {
							iv = time.Minute + time.Duration(i%2)*time.Second
						}
						if tc.garbage {
							env.SignalWorkflow(SignalInterval, "garbage")
							continue
						}
						env.SignalWorkflow(SignalInterval, Reconfigure{Interval: iv})
					}
				}
				return got.record(ctx, tick)
			}
			env = newEnv(t, send)
			env.ExecuteWorkflow(Workflow, Input{Interval: time.Minute, TicksPerRun: 3})
			next := continuedAs(t, env)
			if len(got.all) != tc.wantTicks || next.NextSeq != int64(tc.wantTicks) {
				t.Errorf("%d ticks, next seq %d; want %d", len(got.all), next.NextSeq, tc.wantTicks)
			}
		})
	}
}

// A signal whose payload is not a Reconfigure is counted and ignored; it must
// not stop the ticks (v3).
func TestUndecodableSignalDoesNotStopTicks(t *testing.T) {
	var got ticks
	env := newEnv(t, got.record)
	env.RegisterDelayedCallback(func() {
		env.SignalWorkflow(SignalInterval, `{"Interval":"1m"}`) // a string, not a Reconfigure
	}, 30*time.Second)
	env.RegisterDelayedCallback(func() {
		env.SignalWorkflow(SignalInterval, "garbage")
	}, 90*time.Second)
	env.ExecuteWorkflow(Workflow, Input{Interval: time.Minute, TicksPerRun: 3})
	next := continuedAs(t, env)
	if len(got.all) != 3 || next.Interval != time.Minute {
		t.Fatalf("%d ticks, interval %s; want 3 and 1m", len(got.all), next.Interval)
	}
	for i := 1; i < len(got.all); i++ {
		if gap := got.all[i].At.Sub(got.all[i-1].At); gap != time.Minute {
			t.Errorf("tick %d came %s after the previous one, want 1m", i, gap)
		}
	}
}

// When the server suggests Continue-As-New, the run ends before its next
// tick: checked after a wait that ended normally, and inside a wait woken by
// a signal.
func TestServerSuggestedContinueAsNew(t *testing.T) {
	for name, withSignal := range map[string]bool{"after the wait": false, "inside the wait": true} {
		t.Run(name, func(t *testing.T) {
			var got ticks
			env := newEnv(t, got.record)
			env.RegisterDelayedCallback(func() {
				env.SetContinueAsNewSuggested(true)
				if withSignal {
					// Without the check in the wait, this 2m interval would
					// still allow a second tick before the run ends.
					env.SignalWorkflow(SignalInterval, Reconfigure{Interval: 2 * time.Minute})
				}
			}, 30*time.Second)
			env.ExecuteWorkflow(Workflow, Input{Interval: time.Minute, TicksPerRun: 5})
			next := continuedAs(t, env)
			if len(got.all) != 1 || next.NextSeq != 1 {
				t.Errorf("%d ticks, next seq %d; want the run to end after 1", len(got.all), next.NextSeq)
			}
			// Woken by the signal at 30s, the wait ends the run then, not at
			// the 2m deadline; otherwise it ends at the 1m deadline.
			want := time.Minute
			if withSignal {
				want = 30 * time.Second
			}
			if ended := env.Now().Sub(got.all[0].At); ended != want {
				t.Errorf("run ended %s after its tick, want %s", ended, want)
			}
		})
	}
}

// Signals that arrive while a tick's activity runs past the interval (here a
// retry) still count toward the cap: the wait is already over, so they are
// taken before it.
func TestSignalsDuringOverdueActivityCount(t *testing.T) {
	var got ticks
	var env *testsuite.TestWorkflowEnvironment
	attempts := map[int64]int{}
	var mu sync.Mutex
	slow := func(ctx context.Context, tick Tick) error {
		mu.Lock()
		attempts[tick.Seq]++
		n := attempts[tick.Seq]
		mu.Unlock()
		if n == 1 {
			for i := 0; i < 300; i++ {
				env.SignalWorkflow(SignalInterval, Reconfigure{Interval: 0}) // invalid
			}
			return errors.New("retry me") // the 1 s retry overruns the 1 s interval
		}
		return got.record(ctx, tick)
	}
	env = newEnv(t, slow)
	env.ExecuteWorkflow(Workflow, Input{Interval: time.Second, TicksPerRun: 6})
	next := continuedAs(t, env)
	if len(got.all) != 2 || next.NextSeq != 2 {
		t.Errorf("%d ticks, next seq %d; want the run to end after 2 (600 signals)", len(got.all), next.NextSeq)
	}
}

// poisonCodec fails to decode any payload holding "poison", as a codec with
// the wrong key would.
type poisonCodec struct{}

func (poisonCodec) Encode(p []*commonpb.Payload) ([]*commonpb.Payload, error) { return p, nil }
func (poisonCodec) Decode(p []*commonpb.Payload) ([]*commonpb.Payload, error) {
	for _, x := range p {
		if strings.Contains(string(x.GetData()), "poison") {
			return nil, errors.New("cannot decode")
		}
	}
	return p, nil
}

// A signal the worker's data converter cannot decode (here its codec fails)
// must not stop the ticks either.
func TestSignalFailingCodecDoesNotStopTicks(t *testing.T) {
	var got ticks
	env := newEnv(t, got.record)
	env.SetDataConverter(converter.NewCodecDataConverter(converter.GetDefaultDataConverter(), poisonCodec{}))
	env.RegisterDelayedCallback(func() { env.SignalWorkflow(SignalInterval, "poison") }, 30*time.Second)
	env.ExecuteWorkflow(Workflow, Input{Interval: time.Minute, TicksPerRun: 3})
	continuedAs(t, env)
	if len(got.all) != 3 {
		t.Errorf("%d ticks, want 3", len(got.all))
	}
}

// A flood of invalid signals during a long wait ends the run at the cap,
// not when the timer fires.
func TestInvalidSignalFloodDuringWaitHitsCap(t *testing.T) {
	var got ticks
	env := newEnv(t, got.record)
	env.RegisterDelayedCallback(func() {
		for i := 0; i < MaxSignalsPerRun; i++ {
			env.SignalWorkflow(SignalInterval, Reconfigure{Interval: 0})
		}
	}, 30*time.Second)
	env.ExecuteWorkflow(Workflow, Input{Interval: time.Hour, TicksPerRun: 5})
	continuedAs(t, env)
	if len(got.all) != 1 {
		t.Fatalf("%d ticks, want 1", len(got.all))
	}
	if ended := env.Now().Sub(got.all[0].At); ended != 30*time.Second {
		t.Errorf("run ended %s after its tick, want 30s (at the flood)", ended)
	}
}

// An invalid signal changes nothing: it does not even restart the timer.
// A valid one does (the control).
func TestOnlyValidSignalRestartsTimer(t *testing.T) {
	for name, tc := range map[string]struct {
		interval time.Duration
		cancels  int
	}{"invalid": {0, 0}, "valid": {2 * time.Minute, 1}} {
		t.Run(name, func(t *testing.T) {
			var got ticks
			env := newEnv(t, got.record)
			cancels := 0
			env.SetOnTimerCanceledListener(func(string) { cancels++ })
			env.RegisterDelayedCallback(func() {
				env.SignalWorkflow(SignalInterval, Reconfigure{Interval: tc.interval})
			}, 30*time.Second)
			env.ExecuteWorkflow(Workflow, Input{Interval: time.Minute, TicksPerRun: 2})
			continuedAs(t, env)
			if cancels != tc.cancels {
				t.Errorf("%d timers cancelled, want %d", cancels, tc.cancels)
			}
		})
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

// v4: each tick carries the interval in effect, and a signal changes it
// from the next tick on.
func TestV4TickCarriesInterval(t *testing.T) {
	var got ticks
	env := newEnv(t, got.record)
	env.RegisterDelayedCallback(func() {
		env.SignalWorkflow(SignalInterval, Reconfigure{Interval: 2 * time.Minute})
	}, 90*time.Second)
	env.ExecuteWorkflow(Workflow, Input{Interval: time.Minute, TicksPerRun: 4})
	continuedAs(t, env)
	want := []time.Duration{time.Minute, time.Minute, 2 * time.Minute, 2 * time.Minute}
	if len(got.all) != len(want) {
		t.Fatalf("%d ticks, want %d", len(got.all), len(want))
	}
	for i, tk := range got.all {
		if tk.Interval != want[i] {
			t.Errorf("tick %d interval %s, want %s", i, tk.Interval, want[i])
		}
	}
}

// The v3 build (no ChangeTickInterval call) still issues exactly the same
// commands and leaves Interval zero: v4 changes an activity input only.
func TestV3BuildLeavesIntervalZero(t *testing.T) {
	includeTickInterval = false
	defer func() { includeTickInterval = true }()
	var got ticks
	env := newEnv(t, got.record)
	env.ExecuteWorkflow(Workflow, Input{Interval: time.Minute, TicksPerRun: 3})
	continuedAs(t, env)
	if len(got.all) != 3 {
		t.Fatalf("%d ticks, want 3", len(got.all))
	}
	for i, tk := range got.all {
		if tk.Interval != 0 {
			t.Errorf("tick %d interval %s on the v3 build, want 0", i, tk.Interval)
		}
	}
}
