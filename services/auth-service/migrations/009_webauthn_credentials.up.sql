CREATE TABLE webauthn_credentials (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    -- Base64url-encoded raw credential ID (authenticator-assigned), used to
    -- look up which stored credential a login assertion is responding to.
    credential_id TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL DEFAULT '',
    -- Serialized github.com/go-webauthn/webauthn.Credential (public key,
    -- sign counter, transports, flags) — stored as a single JSONB blob
    -- rather than exploded into columns, since the library owns that
    -- struct's shape and we only ever read/write it as a whole.
    credential JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_used_at TIMESTAMPTZ
);

CREATE INDEX idx_webauthn_credentials_user_id ON webauthn_credentials(user_id);

ALTER TABLE webauthn_credentials ENABLE ROW LEVEL SECURITY;

CREATE POLICY tenant_isolation ON webauthn_credentials
    USING (user_id IN (
        SELECT id FROM users WHERE tenant_id = current_setting('app.current_tenant_id')::UUID
    ));

CREATE POLICY admin_bypass ON webauthn_credentials
    USING (current_setting('app.current_tenant_id', true) IS NULL);
