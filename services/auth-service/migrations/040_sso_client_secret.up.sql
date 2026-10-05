-- OIDC client secrets, encrypted by auth-service (AES-256-GCM, key from the
-- SOPS-managed auth-sso-key Secret) and bound to tenant_id + id. The
-- plaintext never reaches this table, and the columns are never returned by
-- the API. Replaces the unimplemented config.client_secret_ref design, which
-- pointed at SealedSecrets this platform does not run.
--
-- Existing OIDC rows keep a NULL secret: they never worked (the secret was
-- never resolved), and auth-service refuses to log in through them until an
-- admin sets client_secret.
ALTER TABLE sso_providers
    ADD COLUMN client_secret_encrypted   TEXT,
    ADD COLUMN client_secret_key_version INTEGER,
    ADD CONSTRAINT sso_providers_client_secret_pair
        CHECK ((client_secret_encrypted IS NULL) = (client_secret_key_version IS NULL)),
    ADD CONSTRAINT sso_providers_client_secret_oidc_only
        CHECK (provider_type = 'oidc' OR client_secret_encrypted IS NULL);
