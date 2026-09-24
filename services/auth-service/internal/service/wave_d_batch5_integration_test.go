//go:build integration

package service_test

import (
	"context"
	"testing"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/service"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/store"
)

// TestWaveD_MFA_HealthCheck covers the synthetic self-check used for
// CI/staging gating and key-rotation verification (see
// docs/runbooks/mfa-key-rotation.md and
// docs/runbooks/mfa-webauthn-staging-validation.md). It must never touch
// real user data — only a throwaway canary value and aggregate counts.
func TestWaveD_MFA_HealthCheck(t *testing.T) {
	pool := newTestPool(t)
	ctx := context.Background()

	userStore := store.NewUserStore(pool)
	mfaStore := store.NewMFAStore(pool)
	auditStore := store.NewAuditStore(pool)
	auditSvc := service.NewAuditService(auditStore, "test-hmac-key-not-for-prod")

	t.Run("current key only", func(t *testing.T) {
		mfaSvc := service.NewMFAService(mfaStore, userStore, auditSvc, testMFAEncryptionKeyHex, 1, "", 0, "entrepeAI Test")

		report := mfaSvc.HealthCheck(ctx)
		if !report.Healthy {
			t.Fatalf("expected healthy report with a valid current key, got errors: %v", report.Errors)
		}
		if !report.CurrentKeyRoundTrip {
			t.Fatalf("expected current key round-trip to succeed")
		}
		if report.PreviousKeyConfigured {
			t.Fatalf("expected previous key to be reported as not configured")
		}
		if !report.TOTPSelfCheck {
			t.Fatalf("expected TOTP self-check to succeed")
		}
		if report.KeyVersionDistribution == nil {
			t.Fatalf("expected a (possibly empty) key version distribution map, got nil")
		}
		if report.Degraded {
			t.Fatalf("expected a fully healthy report to not also be degraded")
		}
	})

	t.Run("current and previous key both valid", func(t *testing.T) {
		previousKeyHex := "0102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f21"
		mfaSvc := service.NewMFAService(mfaStore, userStore, auditSvc, testMFAEncryptionKeyHex, 2, previousKeyHex, 1, "entrepeAI Test")

		report := mfaSvc.HealthCheck(ctx)
		if !report.Healthy {
			t.Fatalf("expected healthy report with valid current+previous keys, got errors: %v", report.Errors)
		}
		if !report.PreviousKeyConfigured || !report.PreviousKeyRoundTrip {
			t.Fatalf("expected previous key to be configured and round-trip successfully, got %+v", report)
		}
		if report.Degraded {
			t.Fatalf("expected no degradation when both keys round-trip successfully")
		}
	})

	t.Run("malformed current key reports unhealthy, not a panic", func(t *testing.T) {
		mfaSvc := service.NewMFAService(mfaStore, userStore, auditSvc, "not-a-valid-hex-key", 1, "", 0, "entrepeAI Test")

		report := mfaSvc.HealthCheck(ctx)
		if report.Healthy {
			t.Fatalf("expected an unhealthy report for a malformed encryption key")
		}
		if len(report.Errors) == 0 {
			t.Fatalf("expected at least one error explaining the failure")
		}
	})

	// This is the case the reviewer flagged: a broken previous key (e.g. an
	// operator typo during a routine rotation) must not page at the same
	// severity as a broken current key — it only affects the subset of
	// users still on the old key version, not the live login path.
	t.Run("malformed previous key degrades but does not report unhealthy", func(t *testing.T) {
		mfaSvc := service.NewMFAService(mfaStore, userStore, auditSvc, testMFAEncryptionKeyHex, 2, "not-a-valid-hex-key", 1, "entrepeAI Test")

		report := mfaSvc.HealthCheck(ctx)
		if !report.Healthy {
			t.Fatalf("expected a broken previous key to NOT mark the report unhealthy, got errors: %v", report.Errors)
		}
		if !report.Degraded {
			t.Fatalf("expected a broken previous key to mark the report degraded")
		}
		if !report.CurrentKeyRoundTrip {
			t.Fatalf("expected the current key to still round-trip successfully")
		}
		if len(report.Errors) == 0 {
			t.Fatalf("expected at least one error explaining the previous-key failure")
		}
	})
}
