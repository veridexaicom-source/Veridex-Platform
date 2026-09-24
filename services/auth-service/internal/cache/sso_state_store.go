package cache

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/rueidis"
)

// SSOStateStore holds the short-lived, single-use state bridging an
// initiated OIDC/SAML login redirect to its callback: the state param
// prevents CSRF against the callback, and the PKCE verifier (OIDC only)
// prevents authorization-code interception. Both are opaque to the IdP.
type SSOStateStore struct {
	client rueidis.Client
	ttl    time.Duration
}

func NewSSOStateStore(client rueidis.Client, ttl time.Duration) *SSOStateStore {
	return &SSOStateStore{client: client, ttl: ttl}
}

type SSOState struct {
	ProviderID   string `json:"provider_id"`
	PKCEVerifier string `json:"pkce_verifier,omitempty"`
}

func ssoStateKey(state string) string { return "sso:state:" + state }

// Create issues a new opaque state token bound to the given provider/PKCE
// verifier and returns it for embedding in the IdP redirect URL.
func (s *SSOStateStore) Create(ctx context.Context, providerID, pkceVerifier string) (string, error) {
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate sso state: %w", err)
	}
	state := base64.RawURLEncoding.EncodeToString(buf)

	payload, err := json.Marshal(SSOState{ProviderID: providerID, PKCEVerifier: pkceVerifier})
	if err != nil {
		return "", fmt.Errorf("marshal sso state: %w", err)
	}

	if err := s.client.Do(ctx, s.client.B().Set().Key(ssoStateKey(state)).Value(string(payload)).Ex(s.ttl).Build()).Error(); err != nil {
		return "", fmt.Errorf("store sso state: %w", err)
	}
	return state, nil
}

// Consume resolves and deletes a state token in one atomic step (GETDEL,
// not a separate GET then DEL) -- single-use really means single-use: found
// via adversarial review that the previous GET-then-DEL sequence let two
// concurrent callbacks with the same state/RelayState both pass the GET
// before either DEL landed, defeating the "single-use" guarantee under
// concurrency. GETDEL is a single Redis command, so there is no window
// between the read and the delete for a second caller to race into.
func (s *SSOStateStore) Consume(ctx context.Context, state string) (*SSOState, error) {
	raw, err := s.client.Do(ctx, s.client.B().Getdel().Key(ssoStateKey(state)).Build()).ToString()
	if err != nil {
		return nil, fmt.Errorf("sso state not found or expired")
	}

	var st SSOState
	if err := json.Unmarshal([]byte(raw), &st); err != nil {
		return nil, fmt.Errorf("decode sso state: %w", err)
	}
	return &st, nil
}
