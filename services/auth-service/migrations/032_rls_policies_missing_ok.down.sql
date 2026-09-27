-- Restores the pre-032 policy expressions verbatim.
ALTER POLICY tenant_isolation ON api_keys
    USING (user_id IN (SELECT id FROM users WHERE tenant_id = current_setting('app.current_tenant_id')::UUID));
ALTER POLICY tenant_isolation ON departments
    USING (tenant_id = current_setting('app.current_tenant_id')::UUID);
ALTER POLICY tenant_isolation ON group_members
    USING (group_id IN (SELECT id FROM groups WHERE tenant_id = current_setting('app.current_tenant_id')::UUID));
ALTER POLICY tenant_isolation ON group_roles
    USING (group_id IN (SELECT id FROM groups WHERE tenant_id = current_setting('app.current_tenant_id')::UUID));
ALTER POLICY tenant_isolation ON mfa_recovery_codes
    USING (user_id IN (SELECT id FROM users WHERE tenant_id = current_setting('app.current_tenant_id')::UUID));
ALTER POLICY tenant_isolation ON password_reset_tokens
    USING (user_id IN (SELECT id FROM users WHERE tenant_id = current_setting('app.current_tenant_id')::UUID));
ALTER POLICY tenant_isolation ON refresh_tokens
    USING (user_id IN (SELECT id FROM users WHERE tenant_id = current_setting('app.current_tenant_id')::UUID));
ALTER POLICY tenant_isolation ON role_permissions
    USING (role_id IN (SELECT id FROM roles WHERE tenant_id = current_setting('app.current_tenant_id')::UUID));
ALTER POLICY tenant_isolation ON tenants
    USING (id = current_setting('app.current_tenant_id')::UUID);
ALTER POLICY tenant_isolation ON user_mfa
    USING (user_id IN (SELECT id FROM users WHERE tenant_id = current_setting('app.current_tenant_id')::UUID));
ALTER POLICY tenant_isolation ON user_permissions
    USING (user_id IN (SELECT id FROM users WHERE tenant_id = current_setting('app.current_tenant_id')::UUID));
ALTER POLICY tenant_isolation ON user_roles
    USING (user_id IN (SELECT id FROM users WHERE tenant_id = current_setting('app.current_tenant_id')::UUID));
ALTER POLICY tenant_isolation ON user_sessions
    USING (user_id IN (SELECT id FROM users WHERE tenant_id = current_setting('app.current_tenant_id')::UUID));
ALTER POLICY tenant_isolation ON webauthn_credentials
    USING (user_id IN (SELECT id FROM users WHERE tenant_id = current_setting('app.current_tenant_id')::UUID));
ALTER POLICY admin_bypass ON api_keys
    USING (current_setting('app.current_tenant_id', true) IS NULL);
ALTER POLICY admin_bypass ON departments
    USING (current_setting('app.current_tenant_id', true) IS NULL);
ALTER POLICY admin_bypass ON group_members
    USING (current_setting('app.current_tenant_id', true) IS NULL);
ALTER POLICY admin_bypass ON group_roles
    USING (current_setting('app.current_tenant_id', true) IS NULL);
ALTER POLICY admin_bypass ON groups
    USING (current_setting('app.current_tenant_id', true) IS NULL);
ALTER POLICY admin_bypass ON mfa_recovery_codes
    USING (current_setting('app.current_tenant_id', true) IS NULL);
ALTER POLICY admin_bypass ON password_reset_tokens
    USING (current_setting('app.current_tenant_id', true) IS NULL);
ALTER POLICY admin_bypass ON permissions
    USING (current_setting('app.current_tenant_id', true) IS NULL);
ALTER POLICY admin_bypass ON refresh_tokens
    USING (current_setting('app.current_tenant_id', true) IS NULL);
ALTER POLICY admin_bypass ON role_permissions
    USING (current_setting('app.current_tenant_id', true) IS NULL);
ALTER POLICY admin_bypass ON roles
    USING (current_setting('app.current_tenant_id', true) IS NULL);
ALTER POLICY admin_bypass ON scim_tokens
    USING (current_setting('app.current_tenant_id', true) IS NULL);
ALTER POLICY admin_bypass ON sso_providers
    USING (current_setting('app.current_tenant_id', true) IS NULL);
ALTER POLICY admin_bypass ON tenant_admin_settings
    USING (current_setting('app.current_tenant_id', true) IS NULL);
ALTER POLICY admin_bypass ON tenant_entitlements
    USING (current_setting('app.current_tenant_id', true) IS NULL);
ALTER POLICY admin_bypass ON tenant_quota_usage
    USING (current_setting('app.current_tenant_id', true) IS NULL);
ALTER POLICY admin_bypass ON tenants
    USING (current_setting('app.current_tenant_id', true) IS NULL);
ALTER POLICY admin_bypass ON user_mfa
    USING (current_setting('app.current_tenant_id', true) IS NULL);
ALTER POLICY admin_bypass ON user_permissions
    USING (current_setting('app.current_tenant_id', true) IS NULL);
ALTER POLICY admin_bypass ON user_roles
    USING (current_setting('app.current_tenant_id', true) IS NULL);
ALTER POLICY admin_bypass ON user_sessions
    USING (current_setting('app.current_tenant_id', true) IS NULL);
ALTER POLICY admin_bypass ON users
    USING (current_setting('app.current_tenant_id', true) IS NULL);
ALTER POLICY admin_bypass ON webauthn_credentials
    USING (current_setting('app.current_tenant_id', true) IS NULL);
