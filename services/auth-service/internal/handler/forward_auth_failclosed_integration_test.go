//go:build integration

package handler

import (
	"context"
	"net/http"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/redis/rueidis"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/cache"
)

// Unit 52 D11 (plan EG15) against a real Redis: the production
// revocation checker, not a stub, must deny when it cannot read the state.

func realRedis(t *testing.T) rueidis.Client {
	t.Helper()
	addr := os.Getenv("TEST_REDIS_ADDR")
	if addr == "" {
		t.Skip("TEST_REDIS_ADDR not set")
	}
	client, err := rueidis.NewClient(rueidis.ClientOption{InitAddress: []string{addr}, DisableCache: true})
	if err != nil {
		// The variable is set, so Redis is meant to be there: a skip here
		// would hide a broken CI service.
		t.Fatalf("redis at %s: %v", addr, err)
	}
	t.Cleanup(client.Close)
	// Unit 52 D17: ForwardAuth denies until the revocation copy is marked
	// whole; these tests are about the checks, not the rebuild.
	if err := client.Do(context.Background(), client.B().Set().Key(cache.RevocationMarkerKey).Value("test").Build()).Error(); err != nil {
		t.Fatalf("set revocation marker: %v", err)
	}
	return client
}

func TestForwardAuthRealRedisMalformedCutoffDenies(t *testing.T) {
	client := realRedis(t)
	h, audit, token := forwardAuthFixture(t, NewRedisRevocationChecker(client))
	sub := claimSubject(t, h, token)

	key := "revoked:user:" + sub
	ctx := context.Background()
	if err := client.Do(ctx, client.B().Set().Key(key).Value("not-a-number").Ex(time.Minute).Build()).Error(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { client.Do(context.Background(), client.B().Del().Key(key).Build()) })

	if rec := callForwardAuth(h, token, nil); rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("malformed cutoff: status %d, want 503", rec.Code)
	}
	if len(audit.entries) != 0 {
		t.Fatal("denied request was audited as a forward_auth success")
	}

	// Control: a well-formed cutoff before the token's iat admits it, so the
	// 503 above came from the malformed value and not from the setup.
	past := time.Now().Add(-time.Hour).Unix()
	if err := client.Do(ctx, client.B().Set().Key(key).Value(strconv.FormatInt(past, 10)).Ex(time.Minute).Build()).Error(); err != nil {
		t.Fatal(err)
	}
	if rec := callForwardAuth(h, token, nil); rec.Code != http.StatusOK {
		t.Fatalf("well-formed old cutoff: status %d, want 200", rec.Code)
	}
}

func TestForwardAuthRealRedisUnavailableDenies(t *testing.T) {
	client := realRedis(t)
	checker := NewRedisRevocationChecker(client)
	h, _, token := forwardAuthFixture(t, checker)
	if rec := callForwardAuth(h, token, nil); rec.Code != http.StatusOK {
		t.Fatalf("control with Redis up: status %d, want 200", rec.Code)
	}
	// Every command on a closed client fails, as it would with Redis down.
	client.Close()
	if rec := callForwardAuth(h, token, nil); rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("Redis unavailable: status %d, want 503", rec.Code)
	}
}

func claimSubject(t *testing.T, h *ForwardAuthHandler, token string) string {
	t.Helper()
	claims, err := h.jwtService.ValidateToken(context.Background(), token)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := uuid.Parse(claims.UserID); err != nil {
		t.Fatalf("fixture subject is not a UUID: %q", claims.UserID)
	}
	return claims.UserID
}
