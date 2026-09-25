ALTER TABLE tenants ENABLE ROW LEVEL SECURITY;
ALTER TABLE departments ENABLE ROW LEVEL SECURITY;
ALTER TABLE users ENABLE ROW LEVEL SECURITY;
ALTER TABLE roles ENABLE ROW LEVEL SECURITY;
ALTER TABLE permissions ENABLE ROW LEVEL SECURITY;
ALTER TABLE role_permissions ENABLE ROW LEVEL SECURITY;
ALTER TABLE user_roles ENABLE ROW LEVEL SECURITY;
ALTER TABLE user_permissions ENABLE ROW LEVEL SECURITY;
ALTER TABLE user_sessions ENABLE ROW LEVEL SECURITY;
ALTER TABLE refresh_tokens ENABLE ROW LEVEL SECURITY;
ALTER TABLE api_keys ENABLE ROW LEVEL SECURITY;

-- Tenant isolation policy
CREATE POLICY tenant_isolation ON tenants
    USING (id = current_setting('app.current_tenant_id')::UUID);

CREATE POLICY tenant_isolation ON departments
    USING (tenant_id = current_setting('app.current_tenant_id')::UUID);

CREATE POLICY tenant_isolation ON users
    USING (tenant_id = current_setting('app.current_tenant_id')::UUID);

CREATE POLICY tenant_isolation ON roles
    USING (tenant_id = current_setting('app.current_tenant_id')::UUID);

CREATE POLICY tenant_isolation ON permissions
    USING (tenant_id = current_setting('app.current_tenant_id')::UUID);

CREATE POLICY tenant_isolation ON role_permissions
    USING (role_id IN (
        SELECT id FROM roles WHERE tenant_id = current_setting('app.current_tenant_id')::UUID
    ));

CREATE POLICY tenant_isolation ON user_roles
    USING (user_id IN (
        SELECT id FROM users WHERE tenant_id = current_setting('app.current_tenant_id')::UUID
    ));

CREATE POLICY tenant_isolation ON user_permissions
    USING (user_id IN (
        SELECT id FROM users WHERE tenant_id = current_setting('app.current_tenant_id')::UUID
    ));

CREATE POLICY tenant_isolation ON user_sessions
    USING (user_id IN (
        SELECT id FROM users WHERE tenant_id = current_setting('app.current_tenant_id')::UUID
    ));

CREATE POLICY tenant_isolation ON refresh_tokens
    USING (user_id IN (
        SELECT id FROM users WHERE tenant_id = current_setting('app.current_tenant_id')::UUID
    ));

CREATE POLICY tenant_isolation ON api_keys
    USING (user_id IN (
        SELECT id FROM users WHERE tenant_id = current_setting('app.current_tenant_id')::UUID
    ));

-- Admin bypass policy
CREATE POLICY admin_bypass ON tenants
    USING (current_setting('app.current_tenant_id', true) IS NULL);

CREATE POLICY admin_bypass ON departments
    USING (current_setting('app.current_tenant_id', true) IS NULL);

CREATE POLICY admin_bypass ON users
    USING (current_setting('app.current_tenant_id', true) IS NULL);

CREATE POLICY admin_bypass ON roles
    USING (current_setting('app.current_tenant_id', true) IS NULL);

CREATE POLICY admin_bypass ON permissions
    USING (current_setting('app.current_tenant_id', true) IS NULL);

CREATE POLICY admin_bypass ON role_permissions
    USING (current_setting('app.current_tenant_id', true) IS NULL);

CREATE POLICY admin_bypass ON user_roles
    USING (current_setting('app.current_tenant_id', true) IS NULL);

CREATE POLICY admin_bypass ON user_permissions
    USING (current_setting('app.current_tenant_id', true) IS NULL);

CREATE POLICY admin_bypass ON user_sessions
    USING (current_setting('app.current_tenant_id', true) IS NULL);

CREATE POLICY admin_bypass ON refresh_tokens
    USING (current_setting('app.current_tenant_id', true) IS NULL);

CREATE POLICY admin_bypass ON api_keys
    USING (current_setting('app.current_tenant_id', true) IS NULL);
