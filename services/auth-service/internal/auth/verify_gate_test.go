package auth

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// Under a flood the gate must never let more than `concurrency` holders in.
func TestVerifyGate_BoundsConcurrency(t *testing.T) {
	g := NewVerifyGate(3, 5*time.Second)
	var inside, maxInside atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			release, err := g.Acquire(context.Background())
			if err != nil {
				return
			}
			n := inside.Add(1)
			for {
				m := maxInside.Load()
				if n <= m || maxInside.CompareAndSwap(m, n) {
					break
				}
			}
			time.Sleep(5 * time.Millisecond)
			inside.Add(-1)
			release()
		}()
	}
	wg.Wait()
	if got := maxInside.Load(); got > 3 {
		t.Fatalf("%d concurrent holders, limit 3", got)
	}
}

func TestVerifyGate_ShedsWhenFullAndRecovers(t *testing.T) {
	g := NewVerifyGate(1, 50*time.Millisecond)
	release, err := g.Acquire(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	if _, err := g.Acquire(context.Background()); !errors.Is(err, ErrVerifyBusy) {
		t.Fatalf("full gate: got %v, want ErrVerifyBusy", err)
	}
	if waited := time.Since(start); waited > time.Second {
		t.Fatalf("shed took %v; it must fail fast", waited)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	full := NewVerifyGate(1, time.Hour)
	full.Acquire(context.Background())
	if _, err := full.Acquire(ctx); !errors.Is(err, ErrVerifyBusy) {
		t.Fatalf("cancelled ctx on a full gate: %v", err)
	}
	release()
	if r2, err := g.Acquire(context.Background()); err != nil {
		t.Fatalf("gate did not recover after release: %v", err)
	} else {
		r2()
	}
}
