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

// RegisterFailedAttempt increments the failure counter for a challenge and
// deletes the challenge outright once maxVerifyAttempts is reached, forcing
// the user back through password login rather than allowing indefinite guesses.
func (s *MFAChallengeStore) RegisterFailedAttempt(ctx context.Context, id string) error {
	count, err := s.client.Do(ctx, s.client.B().Incr().Key(attemptsKey(id)).Build()).ToInt64()
	if err != nil {
		return fmt.Errorf("increment MFA attempt counter: %w", err)
	}
	if count == 1 {
		_ = s.client.Do(ctx, s.client.B().Expire().Key(attemptsKey(id)).Seconds(int64(s.ttl.Seconds())).Build()).Error()
	}
	if count >= maxVerifyAttempts {
		return s.Delete(ctx, id)
	}
	return nil
}

// Delete invalidates a challenge (used on success, to enforce single-use).
func (s *MFAChallengeStore) Delete(ctx context.Context, id string) error {
	_ = s.client.Do(ctx, s.client.B().Del().Key(attemptsKey(id)).Build()).Error()
	return s.client.Do(ctx, s.client.B().Del().Key(challengeKey(id)).Build()).Error()
}
