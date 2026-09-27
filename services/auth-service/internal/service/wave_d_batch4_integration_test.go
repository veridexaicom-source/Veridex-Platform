//go:build integration

package service_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/google/uuid"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/cache"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/service"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

// A full registration/authentication ceremony requires a virtual
// authenticator producing valid CBOR attestation objects and signatures,
// which is out of scope to fabricate here (doing so convincingly would mean
// reimplementing go-webauthn's own internal test fixtures). These tests
// instead cover everything this Wave D change actually added on top of the
// library: credential persistence, the Redis-backed ceremony session store,
// and the service-level guards around both.

// TestWaveD_WebAuthn_CredentialStore_CreateListTouchDeleteOwned covers T-04.3
// persistence: a stored credential round-trips through JSONB, Touch updates
// the sign counter/last-used timestamp, and DeleteOwned enforces ownership
// exactly like APIKeyStore.DeleteOwned already does for API keys.
func TestWaveD_WebAuthn_CredentialStore_CreateListTouchDeleteOwned(t *testing.T) {
	pool := newTestPool(t)
	ctx := context.Background()

	_, userID, _ := createTestTenantAndUser(t, pool, fmt.Sprintf("wave-d-webauthn-%s@example.test", uuid.New().String()[:8]))
	_, otherUserID, _ := createTestTenantAndUser(t, pool, fmt.Sprintf("wave-d-webauthn-other-%s@example.test", uuid.New().String()[:8]))

	credStore := store.NewWebAuthnStore(pool)

	rawID := []byte("test-credential-id-" + uuid.New().String())
	rec := &model.WebAuthnCredentialRecord{
		UserID:       userID,
		CredentialID: fmt.Sprintf("%x", rawID),
		Name:         "Test security key",
		Credential: webauthn.Credential{
			ID:              rawID,
			PublicKey:       []byte("fake-public-key-bytes"),
			AttestationType: "none",
			Authenticator: webauthn.Authenticator{
				SignCount: 1,
			},
		},
	}
	if err := credStore.Create(ctx, rec); err != nil {
		t.Fatalf("create credential: %v", err)
	}

	creds, err := credStore.ListByUser(ctx, userID)
	if err != nil {
		t.Fatalf("list credentials: %v", err)
	}
	if len(creds) != 1 || creds[0].Name != "Test security key" {
		t.Fatalf("expected exactly one credential named 'Test security key', got %+v", creds)
	}
	if creds[0].Credential.Authenticator.SignCount != 1 {
		t.Fatalf("expected sign count 1 to round-trip through JSONB, got %d", creds[0].Credential.Authenticator.SignCount)
	}

	// Touch simulates what FinishLogin does after a successful assertion:
	// persist the updated sign counter and last-used timestamp.
	updated := creds[0]
	updated.Credential.Authenticator.SignCount = 2
	if err := credStore.Touch(ctx, updated.ID, updated); err != nil {
		t.Fatalf("touch credential: %v", err)
	}
	afterTouch, err := credStore.Get(ctx, updated.ID)
	if err != nil {
		t.Fatalf("get credential after touch: %v", err)
	}
	if afterTouch.Credential.Authenticator.SignCount != 2 {
		t.Fatalf("expected sign count 2 after touch, got %d", afterTouch.Credential.Authenticator.SignCount)
	}
	if afterTouch.LastUsedAt == nil {
		t.Fatalf("expected last_used_at to be set after touch")
	}

	// Cross-user delete must fail (ownership check), matching the API key
	// self-service pattern.
	deleted, err := credStore.DeleteOwned(ctx, updated.ID, otherUserID)
	if err != nil {
		t.Fatalf("DeleteOwned (wrong owner) errored: %v", err)
	}
	if deleted {
		t.Fatalf("DeleteOwned succeeded for a non-owning user — ownership check is broken")
	}

	deleted, err = credStore.DeleteOwned(ctx, updated.ID, userID)
	if err != nil {
		t.Fatalf("DeleteOwned (correct owner) errored: %v", err)
	}
	if !deleted {
		t.Fatalf("DeleteOwned failed for the owning user")
	}
}

// TestWaveD_WebAuthn_SessionStore_RoundTrip covers the Redis-backed ceremony
// session store: both the registration and login namespaces put/get/delete
// independently without colliding.
func TestWaveD_WebAuthn_SessionStore_RoundTrip(t *testing.T) {
	redisClient := newTestRedis(t)
	ctx := context.Background()

	sessionStore := cache.NewWebAuthnSessionStore(redisClient, 5*time.Minute)

	userID := uuid.New().String()
	regSession := &webauthn.SessionData{Challenge: "reg-challenge", UserID: []byte(userID)}
	if err := sessionStore.PutRegistration(ctx, userID, regSession); err != nil {
		t.Fatalf("put registration session: %v", err)
	}

	challengeID := uuid.New().String()
	loginSession := &webauthn.SessionData{Challenge: "login-challenge", UserID: []byte(userID)}
	if err := sessionStore.PutLogin(ctx, challengeID, loginSession); err != nil {
		t.Fatalf("put login session: %v", err)
	}

	gotReg, err := sessionStore.GetRegistration(ctx, userID)
	if err != nil {
		t.Fatalf("get registration session: %v", err)
	}
	if gotReg.Challenge != "reg-challenge" {
		t.Fatalf("expected registration session challenge 'reg-challenge', got %q", gotReg.Challenge)
	}

	gotLogin, err := sessionStore.GetLogin(ctx, challengeID)
	if err != nil {
		t.Fatalf("get login session: %v", err)
	}
	if gotLogin.Challenge != "login-challenge" {
		t.Fatalf("expected login session challenge 'login-challenge', got %q", gotLogin.Challenge)
	}

	sessionStore.DeleteRegistration(ctx, userID)
	if _, err := sessionStore.GetRegistration(ctx, userID); err == nil {
		t.Fatalf("expected registration session to be gone after delete")
	}
	// Login session in the other namespace must be unaffected by deleting
	// the registration session for the same user ID.
	if _, err := sessionStore.GetLogin(ctx, challengeID); err != nil {
		t.Fatalf("expected login session to survive registration-session delete: %v", err)
	}

	sessionStore.DeleteLogin(ctx, challengeID)
	if _, err := sessionStore.GetLogin(ctx, challengeID); err == nil {
		t.Fatalf("expected login session to be gone after delete")
	}
}

// TestWaveD_WebAuthn_BeginLogin_RequiresEnrolledCredential covers the guard
// in WebAuthnService.BeginLogin: a user with no enrolled credential must be
// rejected rather than handed a ceremony for zero allowed credentials.
func TestWaveD_WebAuthn_BeginLogin_RequiresEnrolledCredential(t *testing.T) {
	pool := newTestPool(t)
	redisClient := newTestRedis(t)
	ctx := context.Background()

	userStore := store.NewUserStore(pool)
	credStore := store.NewWebAuthnStore(pool)
	auditStore := store.NewAuditStore(pool)
	auditSvc := service.NewAuditService(auditStore, "test-hmac-key-not-for-prod")
	sessionStore := cache.NewWebAuthnSessionStore(redisClient, 5*time.Minute)

	webAuthnCfg, err := webauthn.New(&webauthn.Config{
		RPID:          "example.test",
		RPDisplayName: "Test",
		RPOrigins:     []string{"https://example.test"},
	})
	if err != nil {
		t.Fatalf("init webauthn config: %v", err)
	}

	_, userID, _ := createTestTenantAndUser(t, pool, fmt.Sprintf("wave-d-webauthn-nocreds-%s@example.test", uuid.New().String()[:8]))
	waSvc := service.NewWebAuthnService(webAuthnCfg, credStore, userStore, sessionStore, auditSvc)

	hasCreds, err := waSvc.HasCredentials(ctx, userID)
	if err != nil {
		t.Fatalf("HasCredentials: %v", err)
	}
	if hasCreds {
		t.Fatalf("expected a freshly created user to have no WebAuthn credentials")
	}

	if _, err := waSvc.BeginLogin(ctx, userID, uuid.New().String()); err == nil {
		t.Fatalf("expected BeginLogin to reject a user with no enrolled credentials")
	}
}
