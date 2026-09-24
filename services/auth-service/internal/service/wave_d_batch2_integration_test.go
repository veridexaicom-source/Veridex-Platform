//go:build integration

package service_test

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/lestrrat-go/jwx/v2/jwa"
	"github.com/lestrrat-go/jwx/v2/jwk"
	"github.com/pquerna/otp/totp"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/cache"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/service"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/store"
)

// testMFAEncryptionKeyHex is a fixed, non-production 32-byte AES-256-GCM key
// used only to encrypt TOTP secrets under test.
const testMFAEncryptionKeyHex = "0102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f20"

// newTestSigningKey builds a real RSA signing key so tests that exercise
// GenerateTokenPair (via Login/CompleteMFALogin) can actually sign a JWT —
// jwt.Sign panics on a nil jwk.Key rather than erroring, so this must never
// be skipped for any test path that reaches token issuance.
func newTestSigningKey(t *testing.T) jwk.Key {
	t.Helper()
	raw, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate RSA key: %v", err)
	}
	key, err := jwk.FromRaw(raw)
	if err != nil {
		t.Fatalf("build jwk from raw key: %v", err)
	}
	if err := key.Set(jwk.AlgorithmKey, jwa.RS256); err != nil {
		t.Fatalf("set key algorithm: %v", err)
	}
	if err := jwk.AssignKeyID(key); err != nil {
		t.Fatalf("assign key id: %v", err)
	}
	return key
}

// TestWaveD_MFA_EnrollConfirmRejectAndRecoveryLogin covers EG-D2: enroll +
// verify + reject-invalid-code + recovery-code fallback login all pass.
func TestWaveD_MFA_EnrollConfirmRejectAndRecoveryLogin(t *testing.T) {
	pool := newTestPool(t)
	redisClient := newTestRedis(t)
	ctx := context.Background()

	userStore := store.NewUserStore(pool)
	mfaStore := store.NewMFAStore(pool)
	auditStore := store.NewAuditStore(pool)
	auditSvc := service.NewAuditService(auditStore, "test-hmac-key-not-for-prod")

	email := fmt.Sprintf("wave-d-mfa-%s@example.test", uuid.New().String()[:8])
	tenantID, userID, password := createTestTenantAndUser(t, pool, email)

	mfaSvc := service.NewMFAService(mfaStore, userStore, auditSvc, testMFAEncryptionKeyHex, 1, "", 0, "entrepeAI Test")

	// Enroll: get a pending secret; MFA must not be active yet.
	enrollResp, err := mfaSvc.Enroll(ctx, userID, email)
	if err != nil {
		t.Fatalf("Enroll: %v", err)
	}
	if enrollResp.Secret == "" || enrollResp.OTPAuthURL == "" {
		t.Fatalf("expected non-empty secret and otpauth_url, got %+v", enrollResp)
	}

	status, err := mfaSvc.Status(ctx, userID)
	if err != nil {
		t.Fatalf("Status (pre-confirm): %v", err)
	}
	if status.TOTPEnabled {
		t.Fatalf("MFA must not be enabled before ConfirmEnroll")
	}

	// Reject an invalid code — must fail without activating MFA.
	if _, err := mfaSvc.ConfirmEnroll(ctx, userID, tenantID, "000000"); err == nil {
		t.Fatalf("expected ConfirmEnroll to reject an invalid code")
	}
	status, err = mfaSvc.Status(ctx, userID)
	if err != nil {
		t.Fatalf("Status (after rejected confirm): %v", err)
	}
	if status.TOTPEnabled {
		t.Fatalf("MFA must remain disabled after a rejected confirmation code")
	}

	// Confirm with a valid, freshly generated code.
	validCode, err := totp.GenerateCode(enrollResp.Secret, time.Now())
	if err != nil {
		t.Fatalf("generate valid TOTP code: %v", err)
	}
	recoveryCodes, err := mfaSvc.ConfirmEnroll(ctx, userID, tenantID, validCode)
	if err != nil {
		t.Fatalf("ConfirmEnroll (valid code): %v", err)
	}
	if len(recoveryCodes) != 10 {
		t.Fatalf("expected 10 recovery codes, got %d", len(recoveryCodes))
	}

	status, err = mfaSvc.Status(ctx, userID)
	if err != nil {
		t.Fatalf("Status (post-confirm): %v", err)
	}
	if !status.TOTPEnabled {
		t.Fatalf("MFA must be enabled after a valid confirmation code")
	}
	if status.RecoveryCodesRemaining != 10 {
		t.Fatalf("expected 10 unused recovery codes, got %d", status.RecoveryCodesRemaining)
	}

	// --- Login flow: password-verified login must pause on an MFA challenge ---
	tokenStore := store.NewTokenStore(pool)
	roleStore := store.NewRoleStore(pool)
	sessionStore := store.NewSessionStore(pool)
	mfaChallengeStore := cache.NewMFAChallengeStore(redisClient, 5*time.Minute)
	tokenSvc := service.NewTokenService(tokenStore, userStore, roleStore, mfaStore, mfaChallengeStore, nil, sessionStore, redisClient,
		newTestSigningKey(t), nil, 15*time.Minute, 720*time.Hour, "test-audience", "test-issuer")

	loginResult, err := tokenSvc.Login(ctx, email, password, "test-device", "127.0.0.1")
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	if !loginResult.MFARequired || loginResult.ChallengeID == "" {
		t.Fatalf("expected login to pause on an MFA challenge, got %+v", loginResult)
	}
	if loginResult.TokenPair != nil {
		t.Fatalf("tokens must not be issued before MFA verification, got %+v", loginResult.TokenPair)
	}

	// Reject an invalid TOTP code against the live challenge.
	if valid, _ := mfaSvc.VerifyTOTP(ctx, userID, "000000"); valid {
		t.Fatalf("expected an invalid TOTP code to be rejected")
	}

	// Recovery-code fallback login: consume one of the issued codes.
	valid, err := mfaSvc.VerifyRecoveryCode(ctx, userID, recoveryCodes[0])
	if err != nil {
		t.Fatalf("VerifyRecoveryCode: %v", err)
	}
	if !valid {
		t.Fatalf("expected the first recovery code to be valid")
	}

	pair, err := tokenSvc.CompleteMFALogin(ctx, userID, "test-device", "127.0.0.1")
	if err != nil {
		t.Fatalf("CompleteMFALogin: %v", err)
	}
	if pair.AccessToken == "" || pair.RefreshToken == "" {
		t.Fatalf("expected a populated token pair after MFA verification, got %+v", pair)
	}

	// Regression coverage: a real login must populate user_sessions (it never
	// did before this fix — SessionStore.Create was wired nowhere in the
	// login path), and revoking that session must actually kill the
	// underlying refresh token, not just remove it from the list.
	sessions, err := sessionStore.ListByUser(ctx, userID)
	if err != nil {
		t.Fatalf("ListByUser: %v", err)
	}
	if len(sessions) != 1 {
		t.Fatalf("expected exactly one session after MFA login, got %d", len(sessions))
	}
	if sessions[0].DeviceInfo != "test-device" || sessions[0].IPAddress != "127.0.0.1" {
		t.Fatalf("expected session to record device/IP from login, got %+v", sessions[0])
	}

	refreshHash, err := sessionStore.RevokeForUser(ctx, sessions[0].ID, userID)
	if err != nil {
		t.Fatalf("RevokeForUser: %v", err)
	}
	if err := tokenStore.RevokeRefreshTokenByHash(ctx, refreshHash); err != nil {
		t.Fatalf("RevokeRefreshTokenByHash: %v", err)
	}
	if _, err := tokenSvc.Refresh(ctx, pair.RefreshToken, "test-device", "127.0.0.1"); err == nil {
		t.Fatalf("expected the refresh token to be dead after its session was revoked")
	}

	// Replay of the same recovery code must fail — it is single-use.
	if valid, err := mfaSvc.VerifyRecoveryCode(ctx, userID, recoveryCodes[0]); err != nil || valid {
		t.Fatalf("expected recovery code replay to be rejected, valid=%v err=%v", valid, err)
	}
}
