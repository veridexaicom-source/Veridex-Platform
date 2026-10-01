// Package heartbeat is the worker's own liveness workflow (scope §2.3 phase
// T0; worker plan D7, D11, D12). It carries no tenant data and no business
// meaning: it proves dispatch, retries, idempotent activities, signals and
// Continue-As-New on the real cluster.
//
// Released workflow code is immutable (CLAUDE.md §4): once a revision has
// run anywhere, change its steps only behind workflow.GetVersion, and keep a
// replay test of the old history (replay_test.go).
package heartbeat

import (
	"errors"
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

// Names other code and operators rely on. Changing any of them breaks
// running chains.
const (
	WorkflowID     = "temporal-worker-heartbeat"
	WorkflowName   = "HeartbeatWorkflow"
	SignalInterval = "reconfigure-interval"
)

// Change IDs for workflow.GetVersion. Never reuse or remove one while a run
// that recorded it can still replay.
const (
	// ChangePublishMetric (v2) adds ActivityPublishHeartbeatMetric per tick.
	ChangePublishMetric = "publish-heartbeat-metric"
)

// Bounds on the tick interval and on the ticks run before Continue-As-New.
const (
	MinInterval        = time.Second
	MaxInterval        = time.Hour
	DefaultTicksPerRun = 200 // about 2,200 history events per run
	MaxTicksPerRun     = 1000
)

// Input is the workflow's input, and the state carried across
// Continue-As-New.
type Input struct {
	Interval time.Duration
	// Generation counts Continue-As-New runs in this chain, from 0.
	Generation int64
	// NextSeq is the next tick's sequence number. It never resets inside a
	// chain, so (chain, generation, seq) is unique.
	NextSeq int64
	// TicksPerRun is the Continue-As-New threshold; 0 means DefaultTicksPerRun.
	TicksPerRun int
}

// Reconfigure is the SignalInterval payload.
type Reconfigure struct {
	Interval time.Duration
}

// Tick is one heartbeat: the activity input, and its idempotency key.
type Tick struct {
	// Chain is the first run ID of the Continue-As-New chain. A fresh start
	// after a failed chain gets a new one, so its sequence numbers are not
	// mistaken for repeats of the old chain's.
	Chain      string
	Generation int64
	Seq        int64
	// At is the workflow time of the tick (deterministic).
	At time.Time
}

// ErrInvalidInput is the non-retryable error type for a bad Input.
const ErrInvalidInput = "InvalidHeartbeatInput"

// Validate checks an Input and fills defaults.
func (in Input) Validate() (Input, error) {
	if in.TicksPerRun == 0 {
		in.TicksPerRun = DefaultTicksPerRun
	}
	switch {
	case in.Interval < MinInterval || in.Interval > MaxInterval:
		return in, errors.New("interval out of range")
	case in.TicksPerRun < 1 || in.TicksPerRun > MaxTicksPerRun:
		return in, errors.New("ticks per run out of range")
	case in.Generation < 0 || in.NextSeq < 0:
		return in, errors.New("negative generation or sequence")
	}
	return in, nil
}

func validInterval(d time.Duration) bool { return d >= MinInterval && d <= MaxInterval }

// Workflow ticks every Interval, recording each tick once through
// RecordHeartbeat, and continues as new after TicksPerRun ticks (or when the
// server suggests it). The SignalInterval signal changes the interval of the
// running chain; the new interval starts counting when the signal arrives.
func Workflow(ctx workflow.Context, in Input) error {
	in, err := in.Validate()
	if err != nil {
		return temporal.NewNonRetryableApplicationError(err.Error(), ErrInvalidInput, err)
	}
	log := workflow.GetLogger(ctx)
	chain := workflow.GetInfo(ctx).FirstRunID

	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 10 * time.Second,
		RetryPolicy: &temporal.RetryPolicy{
			InitialInterval:    time.Second,
			BackoffCoefficient: 2,
			MaximumInterval:    time.Minute,
			// Unlimited: a heartbeat that cannot be recorded keeps trying,
			// and the missing ticks are what the liveness alert sees.
		},
	})
	signals := workflow.GetSignalChannel(ctx, SignalInterval)
	apply := func(r Reconfigure) bool {
		if !validInterval(r.Interval) {
			log.Warn("ignoring reconfigure signal: interval out of range", "interval", r.Interval)
			return false
		}
		in.Interval = r.Interval
		log.Info("interval reconfigured", "interval", r.Interval)
		return true
	}

	// v2 publishes each tick as a metric. Decided once per run: a run that
	// started on v1 (no marker in its history) stays on v1 to its end, and
	// its Continue-As-New successor takes v2.
	publish := workflow.GetVersion(ctx, ChangePublishMetric, workflow.DefaultVersion, 1) >= 1

	for i := 0; i < in.TicksPerRun; i++ {
		tick := Tick{Chain: chain, Generation: in.Generation, Seq: in.NextSeq, At: workflow.Now(ctx)}
		if err := workflow.ExecuteActivity(ctx, ActivityRecordHeartbeat, tick).Get(ctx, nil); err != nil {
			return err
		}
		if publish {
			if err := workflow.ExecuteActivity(ctx, ActivityPublishHeartbeatMetric, tick).Get(ctx, nil); err != nil {
				return err
			}
		}
		in.NextSeq++

		// Wait one interval. A valid signal restarts the wait with the new
		// interval; an invalid one leaves the running timer alone.
		for waiting := true; waiting; {
			timerCtx, cancel := workflow.WithCancel(ctx)
			timer := workflow.NewTimer(timerCtx, in.Interval)
			for {
				var r Reconfigure
				fired, restart := false, false
				workflow.NewSelector(ctx).
					AddFuture(timer, func(workflow.Future) { fired = true }).
					AddReceive(signals, func(c workflow.ReceiveChannel, _ bool) {
						c.Receive(ctx, &r)
						restart = apply(r)
					}).
					Select(ctx)
				if fired {
					waiting = false
					break
				}
				if restart {
					break
				}
			}
			cancel()
		}

		if workflow.GetInfo(ctx).GetContinueAsNewSuggested() {
			break
		}
	}

	// Signals not yet received would be lost with this run: apply them first.
	for {
		var r Reconfigure
		if !signals.ReceiveAsync(&r) {
			break
		}
		apply(r)
	}
	in.Generation++
	return workflow.NewContinueAsNewError(ctx, WorkflowName, in)
}
