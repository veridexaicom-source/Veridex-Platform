package cache

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/redis/rueidis"
)

// loginAttemptScript atomically reserves one login attempt for an account.
// The counter is incremented BEFORE the password is checked, so N parallel
// guesses cannot all pass a read-then-check window: exactly maxAttempts of
// them are allowed per window, the rest are refused. The window starts at
// the first attempt and is never extended by later ones, so a lockout
// always ends when the window does.
//
// Returns {1, 0} when allowed, {0, remaining_ms} when locked.
var loginAttemptScript = rueidis.NewLuaScript(`
local n = redis.call('INCR', KEYS[1])
if n == 1 then
  redis.call('PEXPIRE', KEYS[1], ARGV[2])
end
if n > tonumber(ARGV[1]) then
  local ttl = redis.call('PTTL', KEYS[1])
  if ttl < 0 then
    redis.call('PEXPIRE', KEYS[1], ARGV[2])
    ttl = tonumber(ARGV[2])
  end
  return {0, ttl}
end
return {1, 0}
`)

// LoginThrottle limits password attempts per account across every
// auth-service replica. It complements the per-IP limit at the edge, which
// an attacker spreading guesses over many addresses does not hit.
//
// The key is a hash of the normalized email, never the email itself, and it
// is applied to every submitted email whether or not an account exists, so
// being throttled reveals nothing about account existence.
type LoginThrottle struct {
	client      rueidis.Client
	maxAttempts int
	window      time.Duration
}

func NewLoginThrottle(client rueidis.Client, maxAttempts int, window time.Duration) *LoginThrottle {
	return &LoginThrottle{client: client, maxAttempts: maxAttempts, window: window}
}

func loginAttemptKey(email string) string {
	sum := sha256.Sum256([]byte(strings.ToLower(strings.TrimSpace(email))))
	return "login:attempts:" + hex.EncodeToString(sum[:])
}

// Attempt reserves one attempt. allowed=false means the account is locked
// for retryAfter.
func (t *LoginThrottle) Attempt(ctx context.Context, email string) (allowed bool, retryAfter time.Duration, err error) {
	res, err := loginAttemptScript.Exec(ctx, t.client,
		[]string{loginAttemptKey(email)},
		[]string{fmt.Sprint(t.maxAttempts), fmt.Sprint(t.window.Milliseconds())},
	).AsIntSlice()
	if err != nil {
		return false, 0, fmt.Errorf("login throttle: %w", err)
	}
	if len(res) != 2 {
		return false, 0, fmt.Errorf("login throttle: unexpected reply %v", res)
	}
	if res[0] == 1 {
		return true, 0, nil
	}
	return false, time.Duration(res[1]) * time.Millisecond, nil
}

// Reset clears the account's counter after a successful password check.
func (t *LoginThrottle) Reset(ctx context.Context, email string) error {
	return t.client.Do(ctx, t.client.B().Del().Key(loginAttemptKey(email)).Build()).Error()
}
