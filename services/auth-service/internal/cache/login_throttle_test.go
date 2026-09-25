package cache

import (
	"context"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestLoginThrottle_LocksAfterMaxAttempts(t *testing.T) {
	c := newTestRedisClientForCache(t)
	lt := NewLoginThrottle(c, 3, time.Minute)
	ctx := context.Background()
	email := uuid.NewString() + "@example.com"

	for i := 1; i <= 3; i++ {
		ok, _, err := lt.Attempt(ctx, email)
		if err != nil || !ok {
			t.Fatalf("attempt %d refused (err %v)", i, err)
		}
	}
	ok, retry, err := lt.Attempt(ctx, email)
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Fatal("4th attempt allowed with max 3")
	}
	if retry <= 0 || retry > time.Minute {
		t.Fatalf("retryAfter %v outside (0, 1m]", retry)
	}
}

// The check-then-record race the atomic script exists to close: many
// parallel guesses must not all slip past before any failure is counted.
func TestLoginThrottle_ParallelGuessesCannotExceedLimit(t *testing.T) {
	c := newTestRedisClientForCache(t)
	lt := NewLoginThrottle(c, 5, time.Minute)
	email := uuid.NewString() + "@example.com"

	var allowed atomic.Int32
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			if ok, _, err := lt.Attempt(context.Background(), email); err == nil && ok {
				allowed.Add(1)
			}
		}()
	}
	close(start)
	wg.Wait()
	if got := allowed.Load(); got != 5 {
		t.Fatalf("%d of 50 parallel attempts allowed, want exactly 5", got)
	}
}

// Case and whitespace variants of one address must share a counter,
// otherwise "Victim@x" and "victim@x " each get a fresh allowance.
func TestLoginThrottle_NormalizesEmail(t *testing.T) {
	c := newTestRedisClientForCache(t)
	lt := NewLoginThrottle(c, 2, time.Minute)
	ctx := context.Background()
	base := uuid.NewString() + "@example.com"

	lt.Attempt(ctx, base)
	lt.Attempt(ctx, strings.ToUpper(base))
	if ok, _, _ := lt.Attempt(ctx, "  "+base+"  "); ok {
		t.Fatal("case/whitespace variant got a fresh allowance")
	}
}

func TestLoginThrottle_ResetAndWindowExpiry(t *testing.T) {
	c := newTestRedisClientForCache(t)
	ctx := context.Background()

	lt := NewLoginThrottle(c, 1, time.Minute)
	email := uuid.NewString() + "@example.com"
	lt.Attempt(ctx, email)
	if ok, _, _ := lt.Attempt(ctx, email); ok {
		t.Fatal("not locked")
	}
	if err := lt.Reset(ctx, email); err != nil {
		t.Fatal(err)
	}
	if ok, _, _ := lt.Attempt(ctx, email); !ok {
		t.Fatal("still locked after Reset")
	}

	short := NewLoginThrottle(c, 1, 1*time.Second)
	email2 := uuid.NewString() + "@example.com"
	short.Attempt(ctx, email2)
	// Hammering a locked account must not push the unlock time out.
	for i := 0; i < 5; i++ {
		short.Attempt(ctx, email2)
		time.Sleep(150 * time.Millisecond)
	}
	time.Sleep(500 * time.Millisecond)
	if ok, _, _ := short.Attempt(ctx, email2); !ok {
		t.Fatal("repeated attempts extended the lockout past its window")
	}
}

// Redis must never hold the plaintext email.
func TestLoginThrottle_KeyDoesNotContainEmail(t *testing.T) {
	email := "Person@Example.com"
	key := NewLoginThrottle(nil, 1, time.Second).key(email)
	if strings.Contains(strings.ToLower(key), "person") || strings.Contains(strings.ToLower(key), "example") {
		t.Fatalf("key %q leaks the email", key)
	}
}
