//go:build integration

// Refresh-token reuse: replaying a rotated refresh token must revoke every
// token of that user, including the replacement the legitimate client holds.
// Found live (unit 51, T13b): the reuse branch was unreachable because the
// rotated token was already revoked and usage_count was never written.
package service_test

import (
	"context"
	"sync"
	"testing"
)

func TestRefreshReuse_ReplayRevokesReplacementToken(t *testing.T) {
	s := newScopedServices(t)
	ctx := context.Background()

	res, err := s.tokens.Login(ctx, s.email, scopingTestPassword, "ua", "203.0.113.40")
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	old := res.TokenPair.RefreshToken
	rotated, err := s.tokens.Refresh(ctx, old, "ua", "203.0.113.40")
	if err != nil {
		t.Fatalf("first refresh: %v", err)
	}

	// The attack: the thief replays the rotated-out token.
	_, err = s.tokens.Refresh(ctx, old, "ua", "203.0.113.41")
	if err == nil || err.Error() != "refresh token reuse detected: all tokens revoked" {
		t.Fatalf("replay must be refused as reuse, got %v", err)
	}
	// The replacement must now be dead, and refused as merely revoked.
	_, err = s.tokens.Refresh(ctx, rotated.RefreshToken, "ua", "203.0.113.40")
	if err == nil {
		t.Fatal("replacement refresh token still works after reuse was detected")
	}
}

func TestRefreshReuse_LogoutRevokedTokenDoesNotRevokeOthers(t *testing.T) {
	s := newScopedServices(t)
	ctx := context.Background()

	a, err := s.tokens.Login(ctx, s.email, scopingTestPassword, "ua", "203.0.113.42")
	if err != nil {
		t.Fatalf("login a: %v", err)
	}
	b, err := s.tokens.Login(ctx, s.email, scopingTestPassword, "ua", "203.0.113.43")
	if err != nil {
		t.Fatalf("login b: %v", err)
	}
	if err := s.tokens.Revoke(ctx, a.TokenPair.RefreshToken); err != nil {
		t.Fatalf("revoke a: %v", err)
	}
	// A logged-out token being presented is not a theft signal.
	_, err = s.tokens.Refresh(ctx, a.TokenPair.RefreshToken, "ua", "203.0.113.42")
	if err == nil || err.Error() != "refresh token revoked" {
		t.Fatalf("logout-revoked token must be refused as revoked, got %v", err)
	}
	if _, err := s.tokens.Refresh(ctx, b.TokenPair.RefreshToken, "ua", "203.0.113.43"); err != nil {
		t.Fatalf("another device's token was revoked by a logged-out token: %v", err)
	}
}

func TestRefreshReuse_ConcurrentUseOfOneTokenLeavesNoLiveToken(t *testing.T) {
	s := newScopedServices(t)
	ctx := context.Background()

	res, err := s.tokens.Login(ctx, s.email, scopingTestPassword, "ua", "203.0.113.44")
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	tok := res.TokenPair.RefreshToken

	const n = 32
	var wg sync.WaitGroup
	refreshTokens := make(chan string, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if p, err := s.tokens.Refresh(ctx, tok, "ua", "203.0.113.44"); err == nil {
				refreshTokens <- p.RefreshToken
			}
		}()
	}
	wg.Wait()
	close(refreshTokens)

	var issued []string
	for r := range refreshTokens {
		issued = append(issued, r)
	}
	// Two uses of one token at once is a replay. At most one request may have
	// been handed a replacement, and it must not stay usable: it was issued
	// after, or revoked by, the replay's sweep.
	if len(issued) > 1 {
		t.Fatalf("one token was used %d times at once and %d replacements were issued, want at most 1", n, len(issued))
	}
	// No replacement may survive the detected reuse, whichever request issued it.
	for _, r := range issued {
		if _, err := s.tokens.Refresh(ctx, r, "ua", "203.0.113.44"); err == nil {
			t.Fatal("a replacement survived a detected concurrent reuse")
		}
	}
}
