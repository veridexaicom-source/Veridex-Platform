package heartbeat

import (
	"context"
	"log/slog"
	"sync"
)

// Activity names, registered explicitly so a Go rename cannot change them.
const ActivityRecordHeartbeat = "RecordHeartbeat"

// Recorder holds the activity's effect: the newest tick this process has
// recorded. Recording is monotonic, so a retry that lands on the same process
// (after a lost completion) leaves the same state as applying the tick once.
// The state is per process: a retry on another replica records (logs) the
// tick there too. That is harmless here, because the only effects are a log
// line and the monotonic gauge; an activity with a durable effect needs a
// durable idempotency key instead.
type Recorder struct {
	log *slog.Logger

	mu   sync.Mutex
	last *Tick
}

// NewRecorder returns a Recorder that logs to log.
func NewRecorder(log *slog.Logger) *Recorder { return &Recorder{log: log} }

// RecordHeartbeat records tick unless this process has already recorded it
// or a later tick of the same chain. A tick of a different chain replaces the
// state: a new chain starts only after the old one ended. Chains have no
// order, so a late retry from an ended chain also replaces it, until the
// current chain's next tick.
func (r *Recorder) RecordHeartbeat(_ context.Context, tick Tick) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.last != nil && r.last.Chain == tick.Chain && !after(tick, *r.last) {
		r.log.Info("heartbeat already recorded", "chain", tick.Chain, "generation", tick.Generation, "seq", tick.Seq)
		return nil
	}
	t := tick
	r.last = &t
	attrs := []any{"chain", tick.Chain, "generation", tick.Generation, "seq", tick.Seq, "at", tick.At}
	if tick.Interval > 0 { // v4 runs only
		attrs = append(attrs, "interval", tick.Interval.String())
	}
	r.log.Info("heartbeat", attrs...)
	return nil
}

// Last returns the newest recorded tick, if any.
func (r *Recorder) Last() (Tick, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.last == nil {
		return Tick{}, false
	}
	return *r.last, true
}

// after reports whether a is later than b in the same chain.
func after(a, b Tick) bool {
	if a.Generation != b.Generation {
		return a.Generation > b.Generation
	}
	return a.Seq > b.Seq
}
