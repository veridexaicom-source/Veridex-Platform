DROP TABLE IF EXISTS tenant_admin_settings;

ALTER TABLE users       NO FORCE ROW LEVEL SECURITY;
ALTER TABLE roles       NO FORCE ROW LEVEL SECURITY;
ALTER TABLE groups      NO FORCE ROW LEVEL SECURITY;
ALTER TABLE permissions NO FORCE ROW LEVEL SECURITY;

-- Restore the original 002/008 policy expressions (no missing_ok).
ALTER POLICY tenant_isolation ON users
    USING (tenant_id = current_setting('app.current_tenant_id')::UUID);
ALTER POLICY tenant_isolation ON roles
    USING (tenant_id = current_setting('app.current_tenant_id')::UUID);
ALTER POLICY tenant_isolation ON groups
    USING (tenant_id = current_setting('app.current_tenant_id')::UUID);
ALTER POLICY tenant_isolation ON permissions
    USING (tenant_id = current_setting('app.current_tenant_id')::UUID);
