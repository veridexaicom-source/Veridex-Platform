package middleware

import (
	"net/http"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

type ipLimiter struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

type RateLimiterStore struct {
	mu       sync.RWMutex
	limiters map[string]*ipLimiter
	rate     rate.Limit
	burst    int
}

func NewRateLimiter(ratePerSec, burst int) *RateLimiterStore {
	rl := &RateLimiterStore{
		limiters: make(map[string]*ipLimiter),
		rate:     rate.Limit(ratePerSec),
		burst:    burst,
	}

	go rl.cleanup()

	return rl
}

func (rl *RateLimiterStore) getLimiter(key string) *rate.Limiter {
	rl.mu.RLock()
	entry, exists := rl.limiters[key]
	rl.mu.RUnlock()

	if exists {
		rl.mu.Lock()
		entry.lastSeen = time.Now()
		rl.mu.Unlock()
		return entry.limiter
	}

	rl.mu.Lock()
	defer rl.mu.Unlock()

	entry = &ipLimiter{
		limiter:  rate.NewLimiter(rl.rate, rl.burst),
		lastSeen: time.Now(),
	}
	rl.limiters[key] = entry
	return entry.limiter
}

func (rl *RateLimiterStore) cleanup() {
	ticker := time.NewTicker(10 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		rl.mu.Lock()
		for key, entry := range rl.limiters {
			if time.Since(entry.lastSeen) > 10*time.Minute {
				delete(rl.limiters, key)
			}
		}
		rl.mu.Unlock()
	}
}

func RateLimiter(ratePerSec, burst int) func(http.Handler) http.Handler {
	store := NewRateLimiter(ratePerSec, burst)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := r.RemoteAddr
			limiter := store.getLimiter(key)

			if !limiter.Allow() {
				WriteRFC7807(w, http.StatusTooManyRequests, "rate-limit-exceeded", "too many requests")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
