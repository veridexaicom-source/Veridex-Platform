package heartbeat

import (
	"context"
	"log/slog"
	"sync"
)

// Activity names, registered explicitly so a Go rename cannot change them.
const ActivityRecordHeartbeat = "RecordHeartbeat"

// Recorder holds the activity's effect: the newest tick this process has
// recorded. Recording is monotonic, so applying a tick twice (a retry after
// a lost completion, or Temporal redelivering to another worker) leaves the
// same state as applying it once.
type Recorder struct {
	log *slog.Logger

	mu   sync.Mutex
	last *Tick
}

// NewRecorder returns a Recorder that logs to log.
func NewRecorder(log *slog.Logger) *Recorder { return &Recorder{log: log} }

// RecordHeartbeat records tick unless this process has already recorded it
// or a later tick of the same chain. A tick of a different chain replaces the
// state: a new chain starts only after the old one failed.
func (r *Recorder) RecordHeartbeat(_ context.Context, tick Tick) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.last != nil && r.last.Chain == tick.Chain && !after(tick, *r.last) {
		r.log.Info("heartbeat already recorded", "chain", tick.Chain, "generation", tick.Generation, "seq", tick.Seq)
		return nil
	}
	t := tick
	r.last = &t
	r.log.Info("heartbeat", "chain", tick.Chain, "generation", tick.Generation, "seq", tick.Seq, "at", tick.At)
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
