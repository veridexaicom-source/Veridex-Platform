package cache

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
)

func parallel(n int, fn func()) {
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			fn()
		}()
	}
	close(start)
	wg.Wait()
}

// The old Get-then-verify-then-count flow let every parallel guess pass
// before any failure was recorded. Reserve must hand out exactly
// maxVerifyAttempts attempts, then destroy the challenge.
func TestMFAChallenge_ReserveBoundsParallelGuesses(t *testing.T) {
	s := NewMFAChallengeStore(newTestRedisClientForCache(t), time.Minute)
	ctx := context.Background()
	id, err := s.Create(ctx, uuid.NewString())
	if err != nil {
		t.Fatal(err)
	}

	var granted atomic.Int32
	parallel(50, func() {
		if _, err := s.Reserve(ctx, id); err == nil {
			granted.Add(1)
		}
	})
	if got := granted.Load(); got != maxVerifyAttempts {
		t.Fatalf("%d of 50 parallel attempts granted, want exactly %d", got, maxVerifyAttempts)
	}
	if _, err := s.Reserve(ctx, id); err == nil {
		t.Fatal("exhausted challenge granted another attempt")
	}
}

// Surplus attempts must not destroy the challenge under an attempt that
// was granted and is still in flight (it may be holding the right code).
func TestMFAChallenge_ExhaustionDoesNotBreakInflightWinner(t *testing.T) {
	s := NewMFAChallengeStore(newTestRedisClientForCache(t), time.Minute)
	ctx := context.Background()
	id, _ := s.Create(ctx, uuid.NewString())
	if _, err := s.Reserve(ctx, id); err != nil { // the legitimate attempt
		t.Fatal(err)
	}
	for i := 0; i < 20; i++ { // attacker floods past the cap
		s.Reserve(ctx, id)
	}
	if ok, err := s.Consume(ctx, id); err != nil || !ok {
		t.Fatalf("in-flight winner lost its challenge to surplus attempts (ok=%v err=%v)", ok, err)
	}
}

// Two requests that both presented a valid code must not both win.
func TestMFAChallenge_ConsumeHasOneWinner(t *testing.T) {
	s := NewMFAChallengeStore(newTestRedisClientForCache(t), time.Minute)
	ctx := context.Background()
	id, _ := s.Create(ctx, uuid.NewString())

	var winners atomic.Int32
	parallel(20, func() {
		if ok, err := s.Consume(ctx, id); err == nil && ok {
			winners.Add(1)
		}
	})
	if got := winners.Load(); got != 1 {
		t.Fatalf("%d winners, want exactly 1", got)
	}
	if _, err := s.Reserve(ctx, id); err == nil {
		t.Fatal("consumed challenge can still be reserved")
	}
}

func TestMFAChallenge_ReserveUnknownChallengeCreatesNothing(t *testing.T) {
	c := newTestRedisClientForCache(t)
	s := NewMFAChallengeStore(c, time.Minute)
	ctx := context.Background()
	ghost := uuid.NewString()
	if _, err := s.Reserve(ctx, ghost); err == nil {
		t.Fatal("unknown challenge reserved")
	}
	// Guessing challenge IDs must not leave counters behind in Redis.
	if n, _ := c.Do(ctx, c.B().Exists().Key(attemptsKey(ghost)).Build()).AsInt64(); n != 0 {
		t.Fatal("reserve on an unknown challenge created an attempts key")
	}
}

// RFC 6238 section 5.2: a code is accepted once.
func TestMFAChallenge_ClaimTOTPCodeOnce(t *testing.T) {
	s := NewMFAChallengeStore(newTestRedisClientForCache(t), time.Minute)
	ctx := context.Background()
	user, other := uuid.NewString(), uuid.NewString()

	var firsts atomic.Int32
	parallel(20, func() {
		if ok, err := s.ClaimTOTPCode(ctx, user, "123456"); err == nil && ok {
			firsts.Add(1)
		}
	})
	if got := firsts.Load(); got != 1 {
		t.Fatalf("code claimed %d times, want 1", got)
	}
	if ok, _ := s.ClaimTOTPCode(ctx, other, "123456"); !ok {
		t.Fatal("another user's identical code was treated as a replay")
	}
}

// Login and MFA limiters must not share counters for the same subject text.
func TestAttemptLimiter_PrefixesAreSeparate(t *testing.T) {
	c := newTestRedisClientForCache(t)
	ctx := context.Background()
	subject := uuid.NewString()
	login := NewLoginThrottle(c, 1, time.Minute)
	mfa := NewMFAAttemptLimiter(c, 1, time.Minute)

	login.Attempt(ctx, subject)
	if ok, _, _ := login.Attempt(ctx, subject); ok {
		t.Fatal("login limiter not locked")
	}
	if ok, _, _ := mfa.Attempt(ctx, subject); !ok {
		t.Fatal("MFA limiter inherited the login limiter's count")
	}
}
