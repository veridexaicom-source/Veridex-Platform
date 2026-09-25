package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/redis/rueidis"
)

// WebAuthnSessionStore holds the short-lived webauthn.SessionData for an
// in-flight registration or login ceremony. Two independent key namespaces
// are used: registration sessions are keyed by user ID (one enrollment in
// flight at a time), login sessions are keyed by the existing MFA login
// challenge ID so a WebAuthn assertion completes the same login pause that
// a TOTP/recovery code would.
type WebAuthnSessionStore struct {
	client rueidis.Client
	ttl    time.Duration
}

func NewWebAuthnSessionStore(client rueidis.Client, ttl time.Duration) *WebAuthnSessionStore {
	return &WebAuthnSessionStore{client: client, ttl: ttl}
}

func regKey(userID string) string               { return "webauthn:reg:" + userID }
func loginSessionKey(challengeID string) string { return "webauthn:login:" + challengeID }

func (s *WebAuthnSessionStore) PutRegistration(ctx context.Context, userID string, session *webauthn.SessionData) error {
	return s.put(ctx, regKey(userID), session)
}

func (s *WebAuthnSessionStore) GetRegistration(ctx context.Context, userID string) (*webauthn.SessionData, error) {
	return s.get(ctx, regKey(userID))
}

func (s *WebAuthnSessionStore) DeleteRegistration(ctx context.Context, userID string) {
	_ = s.client.Do(ctx, s.client.B().Del().Key(regKey(userID)).Build()).Error()
}

func (s *WebAuthnSessionStore) PutLogin(ctx context.Context, challengeID string, session *webauthn.SessionData) error {
	return s.put(ctx, loginSessionKey(challengeID), session)
}

func (s *WebAuthnSessionStore) GetLogin(ctx context.Context, challengeID string) (*webauthn.SessionData, error) {
	return s.get(ctx, loginSessionKey(challengeID))
}

func (s *WebAuthnSessionStore) DeleteLogin(ctx context.Context, challengeID string) {
	_ = s.client.Do(ctx, s.client.B().Del().Key(loginSessionKey(challengeID)).Build()).Error()
}

func (s *WebAuthnSessionStore) put(ctx context.Context, key string, session *webauthn.SessionData) error {
	data, err := json.Marshal(session)
	if err != nil {
		return fmt.Errorf("marshal webauthn session: %w", err)
	}
	return s.client.Do(ctx, s.client.B().Set().Key(key).Value(string(data)).Ex(s.ttl).Build()).Error()
}

func (s *WebAuthnSessionStore) get(ctx context.Context, key string) (*webauthn.SessionData, error) {
	data, err := s.client.Do(ctx, s.client.B().Get().Key(key).Build()).AsBytes()
	if err != nil {
		return nil, fmt.Errorf("webauthn session not found or expired: %w", err)
	}
	var session webauthn.SessionData
	if err := json.Unmarshal(data, &session); err != nil {
		return nil, fmt.Errorf("unmarshal webauthn session: %w", err)
	}
	return &session, nil
}
