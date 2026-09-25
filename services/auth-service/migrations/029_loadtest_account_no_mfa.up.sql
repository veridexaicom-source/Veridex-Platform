-- V029: the load-test service account (V012, 00000000-0000-4000-8000-000000104251)
-- must never require interactive MFA -- it is a headless, fully automated
-- credential used by services/ingestion-service/cmd/loadtest, which logs in
-- via POST /v1/token/create and has no way to answer a TOTP/recovery-code
-- challenge. Found live (2026-08-21): this account currently has TOTP
-- enrolled, so every login attempt returns {"mfa_required": true} instead of
-- an access token, and login() in cmd/loadtest/main.go has no MFA-completion
-- path -- the tool has been unusable since whenever this enrollment
-- happened. No migration ever enabled MFA for this account (confirmed:
-- V012 seeds the user with no user_mfa row), so this is accidental drift,
-- not a deliberate prior decision this migration would be overriding.
--
-- Idempotent: DELETEs affecting zero rows (the common case once this has
-- run once) are not errors, so this is safe to include in every future
-- up/down/up migration-chain verification without any conditional guard.
DELETE FROM mfa_recovery_codes WHERE user_id = '00000000-0000-4000-8000-000000104251';
DELETE FROM user_mfa WHERE user_id = '00000000-0000-4000-8000-000000104251';
