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

// AttemptLimiter caps attempts per subject (an email, a user ID) across
// every auth-service replica. It complements per-IP limits, which an
// attacker spreading guesses over many addresses does not hit.
//
// The key is a hash of the normalized subject, never the subject itself.
type AttemptLimiter struct {
	client      rueidis.Client
	prefix      string
	maxAttempts int
	window      time.Duration
}

// NewLoginThrottle is the per-source lockout tier: attempts per (email,
// client source). An attacker at one source locks only that pair, never the
// real user signing in from elsewhere. Callers pass the combined subject.
func NewLoginThrottle(client rueidis.Client, maxAttempts int, window time.Duration) *AttemptLimiter {
	return &AttemptLimiter{client: client, prefix: "login:attempts:", maxAttempts: maxAttempts, window: window}
}

// NewAccountLoginThrottle is the per-account tier: attempts per email from
// all sources together. It is the bound on distributed guessing; set well
// above the per-source limit so one source cannot reach it alone. Both
// tiers apply to every submitted email, existing or not, so neither reveals
// whether an account exists.
func NewAccountLoginThrottle(client rueidis.Client, maxAttempts int, window time.Duration) *AttemptLimiter {
	return &AttemptLimiter{client: client, prefix: "login:account:", maxAttempts: maxAttempts, window: window}
}

// NewMFAAttemptLimiter limits second-factor code guesses per user across
// all of that user's challenges (login and gate). The per-challenge cap
// alone is not enough: anyone holding the password can open a fresh
// challenge at will, and the login throttle resets on a correct password.
func NewMFAAttemptLimiter(client rueidis.Client, maxAttempts int, window time.Duration) *AttemptLimiter {
	return &AttemptLimiter{client: client, prefix: "mfa:attempts:", maxAttempts: maxAttempts, window: window}
}

// NewResetRequestLimiter caps password-reset emails per address.
func NewResetRequestLimiter(client rueidis.Client, maxAttempts int, window time.Duration) *AttemptLimiter {
	return &AttemptLimiter{client: client, prefix: "reset:requests:", maxAttempts: maxAttempts, window: window}
}

// NewReauthLimiter caps password re-checks per user on sensitive
// operations (MFA disable, recovery-code regeneration).
func NewReauthLimiter(client rueidis.Client, maxAttempts int, window time.Duration) *AttemptLimiter {
	return &AttemptLimiter{client: client, prefix: "reauth:attempts:", maxAttempts: maxAttempts, window: window}
}

func (t *AttemptLimiter) key(subject string) string {
	sum := sha256.Sum256([]byte(strings.ToLower(strings.TrimSpace(subject))))
	return t.prefix + hex.EncodeToString(sum[:])
}

// Attempt reserves one attempt. allowed=false means the account is locked
// for retryAfter.
func (t *AttemptLimiter) Attempt(ctx context.Context, subject string) (allowed bool, retryAfter time.Duration, err error) {
	res, err := loginAttemptScript.Exec(ctx, t.client,
		[]string{t.key(subject)},
		[]string{fmt.Sprint(t.maxAttempts), fmt.Sprint(t.window.Milliseconds())},
	).AsIntSlice()
	if err != nil {
		return false, 0, fmt.Errorf("attempt limiter: %w", err)
	}
	if len(res) != 2 {
		return false, 0, fmt.Errorf("attempt limiter: unexpected reply %v", res)
	}
	if res[0] == 1 {
		return true, 0, nil
	}
	return false, time.Duration(res[1]) * time.Millisecond, nil
}

// Reset clears the subject's counter after a successful check.
func (t *AttemptLimiter) Reset(ctx context.Context, subject string) error {
	return t.client.Do(ctx, t.client.B().Del().Key(t.key(subject)).Build()).Error()
}
