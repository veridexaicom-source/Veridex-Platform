-- D171/D178 (Phase 13a): real-time API-call/AI-token quota enforcement plus
-- license/entitlement gating, both evaluated in the same request-scoped
-- middleware (entitlement check first, then quota -- see D171/D178 handler).
-- Reuses file-manager's existing per-tenant quota table shape
-- (tenant_id, quota_type, limit, window) rather than inventing a new one.
CREATE TABLE tenant_quota_usage (
    tenant_id     UUID        NOT NULL REFERENCES tenants(id),
    quota_type    TEXT        NOT NULL CHECK (quota_type IN ('api_calls', 'ai_tokens')),
    window_start  TIMESTAMPTZ NOT NULL,
    used          BIGINT      NOT NULL DEFAULT 0,
    limit_value   BIGINT      NOT NULL,
    PRIMARY KEY (tenant_id, quota_type, window_start)
);

CREATE TABLE licenses (
    id            UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    name          TEXT        NOT NULL UNIQUE,
    capabilities  TEXT[]      NOT NULL
);

CREATE TABLE tenant_entitlements (
    tenant_id   UUID        PRIMARY KEY REFERENCES tenants(id),
    license_id  UUID        NOT NULL REFERENCES licenses(id),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

ALTER TABLE tenant_quota_usage ENABLE ROW LEVEL SECURITY;
ALTER TABLE tenant_quota_usage FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON tenant_quota_usage
    USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);
CREATE POLICY admin_bypass ON tenant_quota_usage
    USING (current_setting('app.current_tenant_id', true) IS NULL);

ALTER TABLE tenant_entitlements ENABLE ROW LEVEL SECURITY;
ALTER TABLE tenant_entitlements FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON tenant_entitlements
    USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);
CREATE POLICY admin_bypass ON tenant_entitlements
    USING (current_setting('app.current_tenant_id', true) IS NULL);

-- licenses is a small global catalog (platform-defined tiers), not
-- tenant-scoped -- no RLS, matching the treatment other platform-level
-- catalogs (e.g. permissions' role/permission definitions) get in this schema.
INSERT INTO licenses (name, capabilities) VALUES
    ('standard', '{}'),
    ('enterprise', ARRAY['sso', 'scim', 'esignature', 'business_rules']);
