-- Identifies which MFA_ENCRYPTION_KEY_HEX* (current vs previous) a row's
-- totp_secret_encrypted was encrypted with, so the key can be rotated
-- without a disruptive bulk re-encryption migration: decrypt picks the
-- matching key by version, and new enrollments always stamp the current
-- version. See docs/runbooks/mfa-key-rotation.md.
ALTER TABLE user_mfa ADD COLUMN key_version SMALLINT NOT NULL DEFAULT 1;
