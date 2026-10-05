-- Reverses 040. Drops every stored OIDC client secret: after this, OIDC
-- providers need their client_secret set again once 040 is re-applied.
ALTER TABLE sso_providers
    DROP CONSTRAINT IF EXISTS sso_providers_client_secret_oidc_only,
    DROP CONSTRAINT IF EXISTS sso_providers_client_secret_pair,
    DROP COLUMN IF EXISTS client_secret_key_version,
    DROP COLUMN IF EXISTS client_secret_encrypted;
