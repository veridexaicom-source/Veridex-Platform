package model

import (
	"time"

	"github.com/google/uuid"
)

type UserMFA struct {
	UserID              uuid.UUID `json:"user_id"`
	TOTPSecretEncrypted string    `json:"-"`
	// KeyVersion identifies which MFA encryption key (current vs previous)
	// TOTPSecretEncrypted was sealed with, so a key rotation only requires
	// configuring the new "current" key — existing rows keep decrypting via
	// their recorded version until they're naturally re-enrolled.
	KeyVersion  int        `json:"-"`
	TOTPEnabled bool       `json:"totp_enabled"`
	EnrolledAt  *time.Time `json:"enrolled_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type MFAStatus struct {
	TOTPEnabled            bool       `json:"totp_enabled"`
	EnrolledAt             *time.Time `json:"enrolled_at,omitempty"`
	RecoveryCodesRemaining int        `json:"recovery_codes_remaining"`
}

// MFAEnrollResponse is returned once, at enrollment start: the raw secret is
// shown for manual entry and embedded in the otpauth:// URI the frontend
// renders as a QR code. Enrollment is not active until ConfirmEnroll succeeds.
type MFAEnrollResponse struct {
	Secret     string `json:"secret"`
	OTPAuthURL string `json:"otpauth_url"`
}

type MFAConfirmRequest struct {
	Code string `json:"code" validate:"required"`
}

// MFAConfirmResponse returns the recovery codes exactly once — the caller is
// responsible for surfacing them to the user immediately; only their hashes
// are persisted.
type MFAConfirmResponse struct {
	RecoveryCodes []string `json:"recovery_codes"`
}

type MFADisableRequest struct {
	Password string `json:"password" validate:"required"`
}

type MFARegenerateRecoveryCodesRequest struct {
	Password string `json:"password" validate:"required"`
}

type MFARegenerateRecoveryCodesResponse struct {
	RecoveryCodes []string `json:"recovery_codes"`
}

// LoginResult is returned by Login in place of a bare TokenPair so the
// handler can distinguish "fully authenticated" from "password correct,
// MFA challenge pending" without changing the response shape for the
// (majority, non-MFA) case: TokenPair is populated and MFARequired is false.
type LoginResult struct {
	*TokenPair
	MFARequired       bool   `json:"mfa_required,omitempty"`
	ChallengeID       string `json:"challenge_id,omitempty"`
	WebAuthnAvailable bool   `json:"webauthn_available,omitempty"`
}

type MFAVerifyRequest struct {
	ChallengeID  string `json:"challenge_id" validate:"required"`
	Code         string `json:"code,omitempty"`
	RecoveryCode string `json:"recovery_code,omitempty"`
}

// MFAHealthReport is a deep, synthetic self-check — distinct from /readyz —
// intended for CI/staging gating and key-rotation verification. It never
// touches real user data: the encryption/TOTP checks run against a
// throwaway canary value generated fresh on every call.
//
// Healthy and Degraded are deliberately separate signals, not one conflated
// boolean: Healthy covers the live login path (current-key round-trip and
// the TOTP library self-test) — if either fails, every current user's MFA
// login is broken, which is a 503-worthy outage. Degraded covers the
// previous-key round-trip and the key-version distribution query, which
// only matter during an in-progress key rotation (see
// docs/runbooks/mfa-key-rotation.md) and would otherwise page an operator
// at outage severity for what's usually a routine rotation-config typo.
type MFAHealthReport struct {
	Healthy                bool        `json:"healthy"`
	Degraded               bool        `json:"degraded,omitempty"`
	CurrentKeyRoundTrip    bool        `json:"current_key_round_trip"`
	PreviousKeyConfigured  bool        `json:"previous_key_configured"`
	PreviousKeyRoundTrip   bool        `json:"previous_key_round_trip,omitempty"`
	TOTPSelfCheck          bool        `json:"totp_self_check"`
	KeyVersionDistribution map[int]int `json:"key_version_distribution"`
	Errors                 []string    `json:"errors,omitempty"`
}
