-- D165/D166 (Phase 13a): SCIM 2.0 bearer-token auth, scoped per tenant.
-- Directory/group sync reuses the existing groups/group_members tables
-- (migration 008) -- no new group model here.
CREATE TABLE scim_tokens (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   UUID        NOT NULL REFERENCES tenants(id),
    token_hash  TEXT        NOT NULL,
    created_by  UUID        NOT NULL REFERENCES users(id),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    revoked_at  TIMESTAMPTZ,
    UNIQUE (tenant_id, token_hash)
);
CREATE INDEX idx_scim_tokens_hash ON scim_tokens (token_hash) WHERE revoked_at IS NULL;

ALTER TABLE scim_tokens ENABLE ROW LEVEL SECURITY;
ALTER TABLE scim_tokens FORCE ROW LEVEL SECURITY;

CREATE POLICY tenant_isolation ON scim_tokens
    USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

CREATE POLICY admin_bypass ON scim_tokens
    USING (current_setting('app.current_tenant_id', true) IS NULL);
