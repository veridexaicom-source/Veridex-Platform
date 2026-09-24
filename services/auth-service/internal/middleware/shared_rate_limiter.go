package middleware

import (
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/redis/rueidis"
)

// tokenBucketScript is a token bucket kept in Redis so every auth-service
// replica shares one limit per key. It reads Redis's own clock (TIME), so
// clock skew between pods cannot refill a bucket early.
//
// KEYS[1] bucket key; ARGV[1] refill rate per second; ARGV[2] burst.
// Returns 1 when the request is allowed, 0 when it is limited.
var tokenBucketScript = rueidis.NewLuaScript(`
local rate = tonumber(ARGV[1])
local burst = tonumber(ARGV[2])
local t = redis.call('TIME')
local now = tonumber(t[1]) + tonumber(t[2]) / 1000000
local v = redis.call('HMGET', KEYS[1], 'tokens', 'ts')
local tokens = tonumber(v[1])
local ts = tonumber(v[2])
if tokens == nil or ts == nil then
  tokens = burst
  ts = now
end
if now > ts then
  tokens = math.min(burst, tokens + (now - ts) * rate)
end
local allowed = 0
if tokens >= 1 then
  tokens = tokens - 1
  allowed = 1
end
redis.call('HSET', KEYS[1], 'tokens', tokens, 'ts', now)
redis.call('PEXPIRE', KEYS[1], math.ceil(burst / rate * 1000) + 1000)
return allowed
`)

// SharedRateLimiter limits requests per client IP across all replicas.
// name separates buckets for different routes. When Redis is unreachable it
// falls back to the per-pod in-memory limiter rather than failing open or
// failing closed: the limit gets looser, it never disappears, and the
// public auth endpoints do not go down with the cache.
func SharedRateLimiter(client rueidis.Client, name string, ratePerSec, burst int) func(http.Handler) http.Handler {
	local := NewRateLimiter(ratePerSec, burst)
	var lastWarn atomic.Int64

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := rateLimitSubject(r.RemoteAddr)

			allowed, err := false, error(nil)
			if client != nil {
				allowed, err = sharedAllow(r, client, "rl:"+name+":"+ip, ratePerSec, burst)
			}
			if client == nil || err != nil {
				if err != nil {
					now := time.Now().Unix()
					if prev := lastWarn.Load(); now-prev >= 60 && lastWarn.CompareAndSwap(prev, now) {
						slog.Warn("shared rate limiter unavailable, using per-pod limit", "limiter", name, "error", err)
					}
				}
				allowed = local.getLimiter(ip).Allow()
			}

			if !allowed {
				WriteRFC7807(w, http.StatusTooManyRequests, "rate-limit-exceeded", "too many requests")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func sharedAllow(r *http.Request, client rueidis.Client, key string, ratePerSec, burst int) (bool, error) {
	n, err := tokenBucketScript.Exec(r.Context(), client,
		[]string{key},
		[]string{fmt.Sprint(ratePerSec), fmt.Sprint(burst)},
	).AsInt64()
	if err != nil {
		return false, err
	}
	return n == 1, nil
}

// rateLimitSubject is the bucket key for a client address. IPv6 clients
// are grouped by /64: an ordinary allocation gives one customer at least a
// /64, so a per-address key would hand them ~1.8e19 fresh buckets.
func rateLimitSubject(remoteAddr string) string {
	host := remoteAddr
	if h, _, err := net.SplitHostPort(remoteAddr); err == nil {
		host = h
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return host
	}
	if v4 := ip.To4(); v4 != nil {
		return v4.String()
	}
	return ip.Mask(net.CIDRMask(64, 128)).String() + "/64"
}
