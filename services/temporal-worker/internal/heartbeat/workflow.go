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

	sdklog "go.temporal.io/sdk/log"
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
	// ChangeBoundedSignalWait (v3) stops signals from postponing ticks or
	// growing a run's history without bound (waitBounded).
	ChangeBoundedSignalWait = "bounded-signal-wait"
	// ChangeTickInterval (v4) puts the interval in effect into each Tick.
	// It is COMMAND-NEUTRAL: it changes an activity input only, never which
	// commands the workflow issues, so a build without it (the v3 image) can
	// replay a v4 run -- the SDK skips a version marker the code does not
	// ask for, and does not compare activity inputs. That is what makes a
	// rollback to the v3 image safe (worker plan EG12; registry doc,
	// "Rollback rule"). TestRollbackBuildReplaysV4Histories keeps it true.
	ChangeTickInterval = "tick-interval"
)

// includeTickInterval is false only in tests, to build the v3 workflow
// exactly (no ChangeTickInterval GetVersion call) and replay v4 histories
// with it, as a rollback to the v3 image would.
var includeTickInterval = true

// Bounds on the tick interval and on the ticks run before Continue-As-New.
const (
	MinInterval        = time.Second
	MaxInterval        = time.Hour
	DefaultTicksPerRun = 200 // about 3,500 history events per run on v2 (about 17 per tick)
	MaxTicksPerRun     = 1000
	// MaxSignalsPerRun (v3) ends a run early, through Continue-As-New, once
	// it has received this many signals of any kind. It bounds the history a
	// signal flood adds to one run by count, not by size; signals that arrive
	// while an activity is still running are counted when it ends.
	MaxSignalsPerRun = 500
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
	// Interval is the tick interval in effect (v4, ChangeTickInterval).
	// Zero, and omitted, in ticks from v1-v3 runs.
	Interval time.Duration `json:",omitempty"`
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
// server suggests it, or, from v3, after MaxSignalsPerRun signals). The
// SignalInterval signal changes the interval of the
// running chain. From v3 (waitBounded) the next tick is due at last tick +
// the new interval; v1 and v2 runs count the new interval from the signal.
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
	// its Continue-As-New successor takes the newest version.
	publish := workflow.GetVersion(ctx, ChangePublishMetric, workflow.DefaultVersion, 1) >= 1
	// v3 bounds what signals can do to the wait; decided once per run too.
	bounded := workflow.GetVersion(ctx, ChangeBoundedSignalWait, workflow.DefaultVersion, 1) >= 1
	// v4 puts the interval into each tick; decided once per run too.
	withInterval := includeTickInterval && workflow.GetVersion(ctx, ChangeTickInterval, workflow.DefaultVersion, 1) >= 1
	received := 0

	for i := 0; i < in.TicksPerRun; i++ {
		tick := Tick{Chain: chain, Generation: in.Generation, Seq: in.NextSeq, At: workflow.Now(ctx)}
		if withInterval {
			tick.Interval = in.Interval
		}
		if err := workflow.ExecuteActivity(ctx, ActivityRecordHeartbeat, tick).Get(ctx, nil); err != nil {
			return err
		}
		if publish {
			if err := workflow.ExecuteActivity(ctx, ActivityPublishHeartbeatMetric, tick).Get(ctx, nil); err != nil {
				return err
			}
		}
		in.NextSeq++

		if bounded {
			if waitBounded(ctx, signals, &in, tick.At, &received, log) {
				break
			}
		} else {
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

// waitBounded is the v3 wait: it returns at lastTick + Interval. A valid
// signal sets the interval and restarts the timer, but the deadline is still
// counted from the last tick, so signals cannot postpone ticks; an invalid
// or undecodable signal changes nothing. It returns true when the run should
// continue as new before its next tick: it has received MaxSignalsPerRun
// signals, or the server suggests it.
//
// Signals that arrived while the tick's activities ran are taken first, so
// they count and apply even when the wait is already over.
func waitBounded(ctx workflow.Context, signals workflow.ReceiveChannel, in *Input, lastTick time.Time, received *int, log sdklog.Logger) bool {
	// take receives buffered signals until one decodes (or none are left),
	// counts every signal it consumed, and reports whether the interval
	// changed. ReceiveAsync never blocks and decodes with the worker's data
	// converter; the SDK drops (and logs) a payload that does not decode, so
	// the length difference counts those too.
	take := func() bool {
		before := signals.Len()
		var r Reconfigure
		ok := signals.ReceiveAsync(&r)
		*received += before - signals.Len()
		switch {
		case !ok:
			return false
		case !validInterval(r.Interval):
			log.Warn("ignoring reconfigure signal: interval out of range", "interval", r.Interval)
			return false
		}
		in.Interval = r.Interval
		log.Info("interval reconfigured", "interval", r.Interval)
		return true
	}
	full := func() bool {
		return *received >= MaxSignalsPerRun || workflow.GetInfo(ctx).GetContinueAsNewSuggested()
	}
	for {
		for signals.Len() > 0 {
			take()
		}
		if full() {
			return true
		}
		d := lastTick.Add(in.Interval).Sub(workflow.Now(ctx))
		if d <= 0 {
			return false
		}
		timerCtx, cancel := workflow.WithCancel(ctx)
		timer := workflow.NewTimer(timerCtx, d)
		for changed := false; !changed; {
			fired := false
			workflow.NewSelector(ctx).
				AddFuture(timer, func(workflow.Future) { fired = true }).
				AddReceive(signals, func(workflow.ReceiveChannel, bool) { changed = take() }).
				Select(ctx)
			if fired {
				cancel()
				return false
			}
			if full() {
				cancel()
				return true
			}
		}
		cancel()
	}
}
