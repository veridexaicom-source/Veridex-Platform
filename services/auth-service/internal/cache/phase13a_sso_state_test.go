package cache

import (
	"context"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/redis/rueidis"
)

func newTestRedisClientForCache(t *testing.T) rueidis.Client {
	t.Helper()
	addr := os.Getenv("TEST_REDIS_ADDR")
	if addr == "" {
		addr = "localhost:16379"
	}
	client, err := rueidis.NewClient(rueidis.ClientOption{InitAddress: []string{addr}})
	if err != nil {
		t.Skipf("redis not available at %s, skipping: %v", addr, err)
	}
	t.Cleanup(client.Close)
	return client
}

// TestSSOStateStore_Consume_AtomicSingleUse closes a race an adversarial
// review found: the previous GET-then-DEL sequence let two concurrent
// callbacks with the same state both pass the GET before either DEL landed,
// defeating "single-use" under concurrency. GETDEL must guarantee exactly
// one of two simultaneous Consume calls for the SAME state succeeds.
func TestSSOStateStore_Consume_AtomicSingleUse(t *testing.T) {
	client := newTestRedisClientForCache(t)
	store := NewSSOStateStore(client, 10*time.Second)

	state, err := store.Create(context.Background(), "provider-123", "verifier-abc")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	const attempts = 20
	start := make(chan struct{})
	results := make(chan error, attempts)
	var wg sync.WaitGroup
	wg.Add(attempts)
	for i := 0; i < attempts; i++ {
		go func() {
			defer wg.Done()
			<-start
			_, err := store.Consume(context.Background(), state)
			results <- err
		}()
	}
	close(start)
	wg.Wait()
	close(results)

	successes := 0
	for err := range results {
		if err == nil {
			successes++
		}
	}
	if successes != 1 {
		t.Fatalf("atomic single-use FAILED: expected exactly 1 of %d concurrent Consume calls to succeed, got %d", attempts, successes)
	}
}
