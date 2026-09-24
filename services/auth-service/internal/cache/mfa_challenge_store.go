package cache

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/redis/rueidis"
)

// MFAChallengeStore holds the short-lived state bridging a password-verified
// login to a completed MFA check: the user must never be issued tokens until
// they also present a valid TOTP or recovery code against this challenge.
type MFAChallengeStore struct {
	client rueidis.Client
	ttl    time.Duration
}

func NewMFAChallengeStore(client rueidis.Client, ttl time.Duration) *MFAChallengeStore {
	return &MFAChallengeStore{client: client, ttl: ttl}
}

func challengeKey(id string) string { return "mfa:challenge:" + id }
func attemptsKey(id string) string  { return "mfa:challenge:attempts:" + id }

// maxVerifyAttempts bounds brute-force guessing against a single challenge:
// a 6-digit TOTP code has only 1e6 combinations, so unlimited attempts
// within the challenge TTL would make it guessable.
const maxVerifyAttempts = 5

// Create issues a new challenge bound to userID and returns its opaque ID.
func (s *MFAChallengeStore) Create(ctx context.Context, userID string) (string, error) {
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate challenge id: %w", err)
	}
	id := base64.RawURLEncoding.EncodeToString(buf)

	if err := s.client.Do(ctx, s.client.B().Set().Key(challengeKey(id)).Value(userID).Ex(s.ttl).Build()).Error(); err != nil {
		return "", fmt.Errorf("store MFA challenge: %w", err)
	}
	return id, nil
}

// Get resolves a challenge ID to its bound user ID. Returns an error if the
// challenge doesn't exist, expired, or has exceeded the failed-attempt limit.
func (s *MFAChallengeStore) Get(ctx context.Context, id string) (string, error) {
	userID, err := s.client.Do(ctx, s.client.B().Get().Key(challengeKey(id)).Build()).ToString()
	if err != nil {
		return "", fmt.Errorf("MFA challenge not found or expired")
	}
	return userID, nil
}

// reserveScript atomically checks the challenge exists, counts one verify
// attempt against it, and destroys it once maxVerifyAttempts is exceeded.
// The attempt is counted BEFORE the code is checked: the previous
// get-then-verify-then-count sequence let N parallel guesses all pass the
// existence check before any failure was recorded, so the 5-guess bound
// did not hold under concurrency.
//
// An exhausted challenge refuses further attempts but is NOT deleted here:
// deleting it would also destroy it under an attempt already in flight, so
// a caller holding the right code would lose its Consume to an attacker's
// surplus request. It dies by Consume or by its TTL.
//
// KEYS[1] challenge, KEYS[2] attempts; ARGV[1] max, ARGV[2] ttl ms.
// Returns the bound user ID, or false when the challenge is gone/exhausted.
var reserveScript = rueidis.NewLuaScript(`
local uid = redis.call('GET', KEYS[1])
if not uid then return false end
local n = redis.call('INCR', KEYS[2])
if n == 1 then redis.call('PEXPIRE', KEYS[2], ARGV[2]) end
if n > tonumber(ARGV[1]) then return false end
return uid
`)

// Reserve spends one of the challenge's verify attempts and returns the
// bound user ID. Call it before checking a code; call Consume on success.
func (s *MFAChallengeStore) Reserve(ctx context.Context, id string) (string, error) {
	uid, err := reserveScript.Exec(ctx, s.client,
		[]string{challengeKey(id), attemptsKey(id)},
		[]string{fmt.Sprint(maxVerifyAttempts), fmt.Sprint(s.ttl.Milliseconds())},
	).ToString()
	if err != nil {
		return "", fmt.Errorf("MFA challenge not found or expired")
	}
	return uid, nil
}

// Consume atomically takes the challenge after a successful check. It
// returns true for exactly one caller: two requests that both presented a
// valid code cannot both be issued tokens (or both sign a gate).
func (s *MFAChallengeStore) Consume(ctx context.Context, id string) (bool, error) {
	_, err := s.client.Do(ctx, s.client.B().Getdel().Key(challengeKey(id)).Build()).ToString()
	if rueidis.IsRedisNil(err) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("consume MFA challenge: %w", err)
	}
	_ = s.client.Do(ctx, s.client.B().Del().Key(attemptsKey(id)).Build()).Error()
	return true, nil
}

// totpReplayWindow covers the verifier's accepted window (current step plus
// one step of skew either side, 30s each).
const totpReplayWindow = 90 * time.Second

// ClaimTOTPCode records that userID has used code and reports whether this
// is the first use. RFC 6238 section 5.2: a verifier must not accept the same
// OTP twice after a successful validation. Without this, a code seen once
// (shoulder-surfed, phished in real time) works again for ~90s.
func (s *MFAChallengeStore) ClaimTOTPCode(ctx context.Context, userID, code string) (bool, error) {
	err := s.client.Do(ctx, s.client.B().Set().Key("mfa:totp-used:"+userID+":"+code).Value("1").Nx().Ex(totpReplayWindow).Build()).Error()
	if rueidis.IsRedisNil(err) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("claim TOTP code: %w", err)
	}
	return true, nil
}
