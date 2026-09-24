package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/pquerna/otp/totp"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/auth"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/cache"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/model"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/store"
)

// recoveryCodeCount matches common practice (GitHub, Google) for the number
// of single-use fallback codes issued when TOTP is enrolled or regenerated.
const recoveryCodeCount = 10

type MFAService struct {
	mfaStore  *store.MFAStore
	userStore *store.UserStore
	auditSvc  *AuditService
	issuer    string

	currentKeyHex      string
	currentKeyVersion  int
	previousKeyHex     string
	previousKeyVersion int

	reauthLimiter *cache.AttemptLimiter
	verifyGate    *auth.VerifyGate
}

// ErrReauthThrottled means the user has used up their password re-checks.
var ErrReauthThrottled = errors.New("too many password attempts, try again later")

// ErrReauthInvalid is a wrong password on a re-check.
var ErrReauthInvalid = errors.New("invalid password")

// WithReauth bounds the password re-checks that guard Disable and
// RegenerateRecoveryCodes. Without a per-user limit, a hijacked session --
// exactly what those checks exist to stop -- could guess the password
// without end; the gate shares login's bcrypt budget so the endpoints cannot
// be used to burn CPU either.
func (s *MFAService) WithReauth(l *cache.AttemptLimiter, g *auth.VerifyGate) *MFAService {
	s.reauthLimiter, s.verifyGate = l, g
	return s
}

// reverifyPassword is the single password re-check used by both guarded
// operations.
func (s *MFAService) reverifyPassword(ctx context.Context, userID uuid.UUID, hash, password string) error {
	if s.verifyGate != nil {
		release, err := s.verifyGate.Acquire(ctx)
		if err != nil {
			return ErrReauthThrottled
		}
		defer release()
	}
	if s.reauthLimiter != nil {
		allowed, _, err := s.reauthLimiter.Attempt(ctx, userID.String())
		if err == nil && !allowed {
			return ErrReauthThrottled
		}
	}
	if !auth.VerifyPassword(hash, password) {
		return ErrReauthInvalid
	}
	if s.reauthLimiter != nil {
		_ = s.reauthLimiter.Reset(ctx, userID.String())
	}
	return nil
}

// NewMFAService takes both the current encryption key/version and an
// optional previous one — supplying the previous pair lets rows encrypted
// before a key rotation keep decrypting without a bulk re-encryption
// migration; leave previousKeyHex empty outside of an active rotation.
func NewMFAService(mfaStore *store.MFAStore, userStore *store.UserStore, auditSvc *AuditService, currentKeyHex string, currentKeyVersion int, previousKeyHex string, previousKeyVersion int, issuer string) *MFAService {
	return &MFAService{
		mfaStore:           mfaStore,
		userStore:          userStore,
		auditSvc:           auditSvc,
		issuer:             issuer,
		currentKeyHex:      currentKeyHex,
		currentKeyVersion:  currentKeyVersion,
		previousKeyHex:     previousKeyHex,
		previousKeyVersion: previousKeyVersion,
	}
}

// decryptSecret picks the encryption key matching the row's recorded
// key_version, so a rotation only needs the new key configured as current
// plus the old one kept as previous until every row re-enrolls.
func (s *MFAService) decryptSecret(encrypted string, keyVersion int) (string, error) {
	switch keyVersion {
	case s.currentKeyVersion:
		return auth.DecryptTOTPSecret(s.currentKeyHex, encrypted)
	case s.previousKeyVersion:
		if s.previousKeyHex == "" {
			return "", fmt.Errorf("no key configured for MFA key version %d", keyVersion)
		}
		return auth.DecryptTOTPSecret(s.previousKeyHex, encrypted)
	default:
		return "", fmt.Errorf("unrecognized MFA key version %d", keyVersion)
	}
}

// Enroll generates a new TOTP secret and stores it in a pending (disabled)
// state — it does not become active until ConfirmEnroll validates a code
// against it, so an abandoned enrollment never silently enables MFA.
func (s *MFAService) Enroll(ctx context.Context, userID uuid.UUID, accountEmail string) (*model.MFAEnrollResponse, error) {
	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      s.issuer,
		AccountName: accountEmail,
	})
	if err != nil {
		return nil, fmt.Errorf("generate TOTP secret: %w", err)
	}

	encrypted, err := auth.EncryptTOTPSecret(s.currentKeyHex, key.Secret())
	if err != nil {
		return nil, fmt.Errorf("encrypt TOTP secret: %w", err)
	}

	if err := s.mfaStore.UpsertPendingSecret(ctx, userID, encrypted, s.currentKeyVersion); err != nil {
		return nil, fmt.Errorf("store pending MFA secret: %w", err)
	}

	return &model.MFAEnrollResponse{
		Secret:     key.Secret(),
		OTPAuthURL: key.String(),
	}, nil
}

// ConfirmEnroll validates a code against the pending secret and, if valid,
// activates MFA and issues a fresh batch of recovery codes (returned once,
// raw — only their hashes are ever persisted).
func (s *MFAService) ConfirmEnroll(ctx context.Context, userID uuid.UUID, tenantID uuid.UUID, code string) ([]string, error) {
	rec, err := s.mfaStore.Get(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("no pending MFA enrollment")
	}

	secret, err := s.decryptSecret(rec.TOTPSecretEncrypted, rec.KeyVersion)
	if err != nil {
		return nil, fmt.Errorf("decrypt pending MFA secret: %w", err)
	}

	if !totp.Validate(code, secret) {
		return nil, fmt.Errorf("invalid verification code")
	}

	if err := s.mfaStore.Enable(ctx, userID); err != nil {
		return nil, fmt.Errorf("enable MFA: %w", err)
	}

	codes, hashes, err := generateRecoveryCodeBatch()
	if err != nil {
		return nil, err
	}
	if err := s.mfaStore.ReplaceRecoveryCodes(ctx, userID, hashes); err != nil {
		return nil, fmt.Errorf("store recovery codes: %w", err)
	}

	s.auditSvc.Log(ctx, model.AuditEntry{
		TenantID:     tenantID,
		UserID:       &userID,
		Action:       "mfa.totp.enabled",
		ResourceType: "user",
		ResourceID:   userID.String(),
	})

	return codes, nil
}

// Status reports enrollment state without exposing the secret.
func (s *MFAService) Status(ctx context.Context, userID uuid.UUID) (*model.MFAStatus, error) {
	rec, err := s.mfaStore.Get(ctx, userID)
	if err != nil {
		return &model.MFAStatus{TOTPEnabled: false}, nil
	}

	remaining := 0
	if rec.TOTPEnabled {
		remaining, err = s.mfaStore.CountUnusedRecoveryCodes(ctx, userID)
		if err != nil {
			return nil, fmt.Errorf("count recovery codes: %w", err)
		}
	}

	return &model.MFAStatus{
		TOTPEnabled:            rec.TOTPEnabled,
		EnrolledAt:             rec.EnrolledAt,
		RecoveryCodesRemaining: remaining,
	}, nil
}

// Disable requires the caller's current password so a hijacked but
// unlocked session cannot silently strip MFA off the account.
func (s *MFAService) Disable(ctx context.Context, userID, tenantID uuid.UUID, password string) error {
	user, err := s.userStore.Get(ctx, userID)
	if err != nil {
		return fmt.Errorf("get user: %w", err)
	}
	if err := s.reverifyPassword(ctx, userID, user.PasswordHash, password); err != nil {
		return err
	}

	if err := s.mfaStore.Delete(ctx, userID); err != nil {
		return fmt.Errorf("disable MFA: %w", err)
	}

	s.auditSvc.Log(ctx, model.AuditEntry{
		TenantID:     tenantID,
		UserID:       &userID,
		Action:       "mfa.totp.disabled",
		ResourceType: "user",
		ResourceID:   userID.String(),
	})
	return nil
}

// RegenerateRecoveryCodes requires the caller's current password for the
// same reason Disable does, and atomically invalidates every prior code.
func (s *MFAService) RegenerateRecoveryCodes(ctx context.Context, userID, tenantID uuid.UUID, password string) ([]string, error) {
	user, err := s.userStore.Get(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}
	if err := s.reverifyPassword(ctx, userID, user.PasswordHash, password); err != nil {
		return nil, err
	}

	rec, err := s.mfaStore.Get(ctx, userID)
	if err != nil || !rec.TOTPEnabled {
		return nil, fmt.Errorf("MFA is not enabled")
	}

	codes, hashes, err := generateRecoveryCodeBatch()
	if err != nil {
		return nil, err
	}
	if err := s.mfaStore.ReplaceRecoveryCodes(ctx, userID, hashes); err != nil {
		return nil, fmt.Errorf("store recovery codes: %w", err)
	}

	s.auditSvc.Log(ctx, model.AuditEntry{
		TenantID:     tenantID,
		UserID:       &userID,
		Action:       "mfa.recovery_codes.regenerated",
		ResourceType: "user",
		ResourceID:   userID.String(),
	})
	return codes, nil
}

// VerifyTOTP checks a 6-digit code against the user's active secret.
func (s *MFAService) VerifyTOTP(ctx context.Context, userID uuid.UUID, code string) (bool, error) {
	rec, err := s.mfaStore.Get(ctx, userID)
	if err != nil || !rec.TOTPEnabled {
		return false, fmt.Errorf("MFA is not enabled")
	}
	secret, err := s.decryptSecret(rec.TOTPSecretEncrypted, rec.KeyVersion)
	if err != nil {
		return false, fmt.Errorf("decrypt MFA secret: %w", err)
	}
	return totp.Validate(code, secret), nil
}

// VerifyRecoveryCode checks and, on success, atomically consumes a recovery
// code so it cannot be replayed.
func (s *MFAService) VerifyRecoveryCode(ctx context.Context, userID uuid.UUID, code string) (bool, error) {
	hash := auth.HashResetToken(code)
	return s.mfaStore.ConsumeRecoveryCode(ctx, userID, hash)
}

// HealthCheck is a synthetic self-test for CI/staging gating and key
// rotation verification (docs/runbooks/mfa-webauthn-staging-validation.md,
// docs/runbooks/mfa-key-rotation.md) — it never reads or writes real user
// data, only a throwaway canary value and the aggregate key_version counts.
func (s *MFAService) HealthCheck(ctx context.Context) *model.MFAHealthReport {
	report := &model.MFAHealthReport{Healthy: true}

	canary := "mfa-health-check-canary"

	encrypted, err := auth.EncryptTOTPSecret(s.currentKeyHex, canary)
	if err != nil {
		report.Healthy = false
		report.Errors = append(report.Errors, fmt.Sprintf("current key encrypt failed: %v", err))
	} else {
		decrypted, err := auth.DecryptTOTPSecret(s.currentKeyHex, encrypted)
		if err != nil || decrypted != canary {
			report.Healthy = false
			report.Errors = append(report.Errors, fmt.Sprintf("current key round-trip failed: %v", err))
		} else {
			report.CurrentKeyRoundTrip = true
		}
	}

	// A previous-key failure only matters during an in-progress rotation —
	// it does not affect any user still on the current key — so it degrades
	// rather than fails the report. Conflating it with Healthy would make a
	// routine rotation-config typo page at the same severity as every
	// current user's MFA login being broken.
	report.PreviousKeyConfigured = s.previousKeyHex != ""
	if report.PreviousKeyConfigured {
		encrypted, err := auth.EncryptTOTPSecret(s.previousKeyHex, canary)
		if err != nil {
			report.Degraded = true
			report.Errors = append(report.Errors, fmt.Sprintf("previous key encrypt failed: %v", err))
		} else {
			decrypted, err := auth.DecryptTOTPSecret(s.previousKeyHex, encrypted)
			if err != nil || decrypted != canary {
				report.Degraded = true
				report.Errors = append(report.Errors, fmt.Sprintf("previous key round-trip failed: %v", err))
			} else {
				report.PreviousKeyRoundTrip = true
			}
		}
	}

	if key, err := totp.Generate(totp.GenerateOpts{Issuer: s.issuer, AccountName: "health-check@internal"}); err != nil {
		report.Healthy = false
		report.Errors = append(report.Errors, fmt.Sprintf("totp self-check generate failed: %v", err))
	} else {
		code, err := totp.GenerateCode(key.Secret(), time.Now())
		if err != nil || !totp.Validate(code, key.Secret()) {
			report.Healthy = false
			report.Errors = append(report.Errors, fmt.Sprintf("totp self-check validate failed: %v", err))
		} else {
			report.TOTPSelfCheck = true
		}
	}

	// Same reasoning as the previous-key check: this query only feeds the
	// rotation retirement gate, not the live login path, so its failure
	// degrades rather than fails the report.
	counts, err := s.mfaStore.CountByKeyVersion(ctx)
	if err != nil {
		report.Degraded = true
		report.Errors = append(report.Errors, fmt.Sprintf("key version distribution query failed: %v", err))
	} else {
		report.KeyVersionDistribution = counts
	}

	return report
}

func generateRecoveryCodeBatch() (codes []string, hashes []string, err error) {
	codes = make([]string, recoveryCodeCount)
	hashes = make([]string, recoveryCodeCount)
	for i := 0; i < recoveryCodeCount; i++ {
		code, genErr := auth.GenerateRecoveryCode()
		if genErr != nil {
			return nil, nil, fmt.Errorf("generate recovery code: %w", genErr)
		}
		codes[i] = code
		hashes[i] = auth.HashResetToken(code)
	}
	return codes, hashes, nil
}
