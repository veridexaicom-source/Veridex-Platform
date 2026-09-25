-- Phase 3a.5 (Multi-Tenant Architecture Correction): tenant_admin_settings +
-- forced RLS on the tenant-admin-managed tables (EG-35).
--
-- FORCE ordering matters: 002's tenant_isolation policies call
-- current_setting('app.current_tenant_id') WITHOUT missing_ok, which raises
-- an error when the GUC is unset. That was harmless while RLS did not apply
-- to the table owner (ENABLE without FORCE — the app connects as owner), but
-- FORCE makes every app query evaluate the policies, and permissive policies
-- are OR'd with no guaranteed short-circuit order. So the policies are
-- rewritten to the missing_ok form FIRST, then FORCE is enabled. Unset GUC →
-- NULLIF(...) is NULL → tenant_isolation is NULL (not an error) → the
-- admin_bypass policy (002, already missing_ok) keeps owner queries working
-- exactly as before. A session that DOES set app.current_tenant_id gets real
-- row filtering — which is what the EG-35 probe measures.

ALTER POLICY tenant_isolation ON users
    USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);
ALTER POLICY tenant_isolation ON roles
    USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);
ALTER POLICY tenant_isolation ON groups
    USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);
ALTER POLICY tenant_isolation ON permissions
    USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

ALTER TABLE users       FORCE ROW LEVEL SECURITY;
ALTER TABLE roles       FORCE ROW LEVEL SECURITY;
ALTER TABLE groups      FORCE ROW LEVEL SECURITY;
ALTER TABLE permissions FORCE ROW LEVEL SECURITY;

CREATE TABLE tenant_admin_settings (
    tenant_id           UUID        PRIMARY KEY REFERENCES tenants(id),
    sso_enabled         BOOLEAN     NOT NULL DEFAULT FALSE,
    sso_config          JSONB,
    data_retention_days INTEGER     NOT NULL DEFAULT 365,
    feature_flags       JSONB       NOT NULL DEFAULT '{}',
    updated_by          UUID        REFERENCES users(id),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

ALTER TABLE tenant_admin_settings ENABLE ROW LEVEL SECURITY;
ALTER TABLE tenant_admin_settings FORCE ROW LEVEL SECURITY;

CREATE POLICY tenant_isolation ON tenant_admin_settings
    USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

CREATE POLICY admin_bypass ON tenant_admin_settings
    USING (current_setting('app.current_tenant_id', true) IS NULL);
