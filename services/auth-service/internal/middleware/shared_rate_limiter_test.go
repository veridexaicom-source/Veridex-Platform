package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/redis/rueidis"
)

func testRedis(t *testing.T) rueidis.Client {
	t.Helper()
	addr := os.Getenv("TEST_REDIS_ADDR")
	if addr == "" {
		addr = "localhost:16379"
	}
	c, err := rueidis.NewClient(rueidis.ClientOption{InitAddress: []string{addr}})
	if err != nil {
		t.Skipf("redis not available at %s: %v", addr, err)
	}
	t.Cleanup(c.Close)
	return c
}

var okHandler = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })

func hit(h http.Handler, ip string) int {
	req := httptest.NewRequest(http.MethodPost, "/", nil)
	req.RemoteAddr = ip + ":40000"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Code
}

// Two middleware instances stand in for two replicas. Before the fix each
// pod kept its own bucket, so N replicas allowed N times the burst.
func TestSharedRateLimiter_LimitIsSharedAcrossReplicas(t *testing.T) {
	c := testRedis(t)
	name := "test-" + uuid.NewString()
	podA := SharedRateLimiter(c, name, 1, 5)(okHandler)
	podB := SharedRateLimiter(c, name, 1, 5)(okHandler)

	allowed := 0
	for i := 0; i < 10; i++ {
		pod := podA
		if i%2 == 1 {
			pod = podB
		}
		if hit(pod, "203.0.113.7") == http.StatusOK {
			allowed++
		}
	}
	if allowed != 5 {
		t.Fatalf("allowed %d across two replicas, want exactly the burst of 5", allowed)
	}
}

func TestSharedRateLimiter_IsolatesIPsAndRoutes(t *testing.T) {
	c := testRedis(t)
	name := "test-" + uuid.NewString()
	h := SharedRateLimiter(c, name, 1, 2)(okHandler)
	for i := 0; i < 2; i++ {
		hit(h, "203.0.113.8")
	}
	if code := hit(h, "203.0.113.8"); code != http.StatusTooManyRequests {
		t.Fatalf("exhausted IP got %d, want 429", code)
	}
	if code := hit(h, "203.0.113.9"); code != http.StatusOK {
		t.Fatalf("a different IP was limited (%d)", code)
	}
	other := SharedRateLimiter(c, name+"-other", 1, 2)(okHandler)
	if code := hit(other, "203.0.113.8"); code != http.StatusOK {
		t.Fatalf("a different route shared the bucket (%d)", code)
	}
}

func TestSharedRateLimiter_Refills(t *testing.T) {
	c := testRedis(t)
	h := SharedRateLimiter(c, "test-"+uuid.NewString(), 5, 1)(okHandler)
	if hit(h, "203.0.113.10") != http.StatusOK {
		t.Fatal("first request limited")
	}
	if hit(h, "203.0.113.10") != http.StatusTooManyRequests {
		t.Fatal("second immediate request allowed past burst 1")
	}
	time.Sleep(300 * time.Millisecond) // 5/s refills one token in 200ms
	if hit(h, "203.0.113.10") != http.StatusOK {
		t.Fatal("bucket did not refill")
	}
}

// With Redis down the limiter must neither fail open (no limit) nor fail
// closed (public auth endpoints down); it falls back to the per-pod limit.
func TestSharedRateLimiter_RedisDownFallsBackToLocalLimit(t *testing.T) {
	// A closed client fails every command, the same as an unreachable Redis.
	dead := testRedis(t)
	dead.Close()
	if err := dead.Do(context.Background(), dead.B().Ping().Build()).Error(); err == nil {
		t.Fatal("closed client still works; test would not exercise the fallback")
	}
	h := SharedRateLimiter(dead, "test-"+uuid.NewString(), 1, 3)(okHandler)
	allowed := 0
	for i := 0; i < 6; i++ {
		if hit(h, "203.0.113.11") == http.StatusOK {
			allowed++
		}
	}
	if allowed != 3 {
		t.Fatalf("with Redis down allowed %d, want the local burst of 3", allowed)
	}
}
