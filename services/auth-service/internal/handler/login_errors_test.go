package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/redis/rueidis"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/cache"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/service"
)

// A locked account answers 429 with Retry-After and a fixed body. The
// throttle is checked before any store is touched, so a TokenService with
// no stores is enough to drive this path.
func TestLogin_LockedAccountReturns429WithRetryAfter(t *testing.T) {
	addr := os.Getenv("TEST_REDIS_ADDR")
	if addr == "" {
		addr = "localhost:16379"
	}
	redis, err := rueidis.NewClient(rueidis.ClientOption{InitAddress: []string{addr}})
	if err != nil {
		t.Skipf("redis not available at %s: %v", addr, err)
	}
	t.Cleanup(redis.Close)

	throttle := cache.NewLoginThrottle(redis, 1, time.Minute)
	email := uuid.NewString() + "@example.com"
	if ok, _, err := throttle.Attempt(context.Background(), email); err != nil || !ok {
		t.Fatalf("seed attempt: ok=%v err=%v", ok, err)
	}
	svc := service.NewTokenService(nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
		time.Minute, time.Hour, "aud", "iss").WithLoginThrottle(throttle)
	h := NewTokenHandler(svc)

	body := `{"email":"` + email + `","password":"whatever"}`
	req := httptest.NewRequest(http.MethodPost, "/v1/token/create", strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.Login(rec, req)

	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("status %d, want 429", rec.Code)
	}
	secs, err := strconv.Atoi(rec.Header().Get("Retry-After"))
	if err != nil || secs < 1 || secs > 60 {
		t.Fatalf("Retry-After %q, want 1..60 seconds", rec.Header().Get("Retry-After"))
	}
	if strings.Contains(strings.ToLower(rec.Body.String()), strings.ToLower(email)) {
		t.Fatal("response echoes the submitted email")
	}
}
