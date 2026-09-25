ALTER TABLE tenant_impersonation_sessions
    DROP COLUMN IF EXISTS token_jti;
