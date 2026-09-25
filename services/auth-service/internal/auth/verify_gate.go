package auth

import (
	"context"
	"errors"
	"time"
)

// ErrVerifyBusy means every password-verification slot stayed taken for
// the whole wait. Callers shed the request (503 + Retry-After) instead of
// queueing it behind the CPU.
var ErrVerifyBusy = errors.New("password verification busy")

// VerifyGate bounds concurrent bcrypt work. bcrypt is deliberately slow
// and CPU-bound, so an unbounded login flood saturates the pod: requests
// queue past the server's 10s write timeout and die without a response,
// and ForwardAuth, JWKS and the probes -- which every other service depends
// on -- starve with them (observed: 42 of 60 concurrent logins on one CPU
// lost their connection). With a gate, excess logins fail fast and cheap
// while everything else keeps its CPU.
type VerifyGate struct {
	slots chan struct{}
	wait  time.Duration
}

// NewVerifyGate allows `concurrency` verifications at once; a caller waits
// at most `wait` for a slot.
func NewVerifyGate(concurrency int, wait time.Duration) *VerifyGate {
	if concurrency < 1 {
		concurrency = 1
	}
	return &VerifyGate{slots: make(chan struct{}, concurrency), wait: wait}
}

// Acquire returns a release func, or ErrVerifyBusy when no slot frees up in
// time (or ctx ends first). The release func is safe to call once.
func (g *VerifyGate) Acquire(ctx context.Context) (func(), error) {
	t := time.NewTimer(g.wait)
	defer t.Stop()
	select {
	case g.slots <- struct{}{}:
		return func() { <-g.slots }, nil
	case <-t.C:
		return nil, ErrVerifyBusy
	case <-ctx.Done():
		return nil, ErrVerifyBusy
	}
}
