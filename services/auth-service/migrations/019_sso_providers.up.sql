-- D164 (Phase 13a): OIDC/SAML federated-login provider configuration.
CREATE TABLE sso_providers (
    id                UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id         UUID        NOT NULL REFERENCES tenants(id),
    provider_type     TEXT        NOT NULL CHECK (provider_type IN ('oidc', 'saml')),
    display_name      TEXT        NOT NULL,
    config            JSONB       NOT NULL,
    enabled           BOOLEAN     NOT NULL DEFAULT false,
    created_by        UUID        NOT NULL REFERENCES users(id),
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, display_name)
);

ALTER TABLE sso_providers ENABLE ROW LEVEL SECURITY;
ALTER TABLE sso_providers FORCE ROW LEVEL SECURITY;

CREATE POLICY tenant_isolation ON sso_providers
    USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

CREATE POLICY admin_bypass ON sso_providers
    USING (current_setting('app.current_tenant_id', true) IS NULL);
