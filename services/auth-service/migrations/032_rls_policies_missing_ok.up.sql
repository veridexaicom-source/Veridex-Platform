-- 032: RLS design phase 2a (docs/architecture/auth-service-rls-design.md).
-- Makes every tenant policy safe to evaluate for a non-owner role, before
-- auth-service connects as auth_app (phase 2b). No behaviour change for the
-- service as it runs today (as the owner, with app.current_tenant_id never
-- set).
--
-- 1. tenant_isolation: 14 policies from 002/006/007/008/009 call
--    current_setting('app.current_tenant_id') WITHOUT missing_ok. For a role
--    RLS applies to, an unset setting then RAISES ("unrecognized
--    configuration parameter"): permissive policies are OR'd with no
--    guaranteed evaluation order, so admin_bypass cannot be relied on to
--    short-circuit (013 fixed the same defect for four tables). Rewritten to
--    013's form: unset or empty -> NULL -> matches no row, never an error.
--
-- 2. admin_bypass: `current_setting(..., true) IS NULL` is true only while the
--    setting was never defined in the session. Once a transaction sets it with
--    set_config(..., true) (phase 2c, per-transaction tenant context), it
--    reads '' -- not NULL -- on that pooled connection afterwards, so an
--    unscoped query there would see zero rows. Treat '' as unset.
--
-- Structure of every policy is unchanged (same column, same subquery).

-- 1. tenant_isolation, missing_ok form.
ALTER POLICY tenant_isolation ON api_keys
    USING (user_id IN (SELECT id FROM users WHERE tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID));
ALTER POLICY tenant_isolation ON departments
    USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);
ALTER POLICY tenant_isolation ON group_members
    USING (group_id IN (SELECT id FROM groups WHERE tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID));
ALTER POLICY tenant_isolation ON group_roles
    USING (group_id IN (SELECT id FROM groups WHERE tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID));
ALTER POLICY tenant_isolation ON mfa_recovery_codes
    USING (user_id IN (SELECT id FROM users WHERE tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID));
ALTER POLICY tenant_isolation ON password_reset_tokens
    USING (user_id IN (SELECT id FROM users WHERE tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID));
ALTER POLICY tenant_isolation ON refresh_tokens
    USING (user_id IN (SELECT id FROM users WHERE tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID));
ALTER POLICY tenant_isolation ON role_permissions
    USING (role_id IN (SELECT id FROM roles WHERE tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID));
ALTER POLICY tenant_isolation ON tenants
    USING (id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);
ALTER POLICY tenant_isolation ON user_mfa
    USING (user_id IN (SELECT id FROM users WHERE tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID));
ALTER POLICY tenant_isolation ON user_permissions
    USING (user_id IN (SELECT id FROM users WHERE tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID));
ALTER POLICY tenant_isolation ON user_roles
    USING (user_id IN (SELECT id FROM users WHERE tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID));
ALTER POLICY tenant_isolation ON user_sessions
    USING (user_id IN (SELECT id FROM users WHERE tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID));
ALTER POLICY tenant_isolation ON webauthn_credentials
    USING (user_id IN (SELECT id FROM users WHERE tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID));

-- 2. admin_bypass: unset OR empty.
ALTER POLICY admin_bypass ON api_keys
    USING (NULLIF(current_setting('app.current_tenant_id', true), '') IS NULL);
ALTER POLICY admin_bypass ON departments
    USING (NULLIF(current_setting('app.current_tenant_id', true), '') IS NULL);
ALTER POLICY admin_bypass ON group_members
    USING (NULLIF(current_setting('app.current_tenant_id', true), '') IS NULL);
ALTER POLICY admin_bypass ON group_roles
    USING (NULLIF(current_setting('app.current_tenant_id', true), '') IS NULL);
ALTER POLICY admin_bypass ON groups
    USING (NULLIF(current_setting('app.current_tenant_id', true), '') IS NULL);
ALTER POLICY admin_bypass ON mfa_recovery_codes
    USING (NULLIF(current_setting('app.current_tenant_id', true), '') IS NULL);
ALTER POLICY admin_bypass ON password_reset_tokens
    USING (NULLIF(current_setting('app.current_tenant_id', true), '') IS NULL);
ALTER POLICY admin_bypass ON permissions
    USING (NULLIF(current_setting('app.current_tenant_id', true), '') IS NULL);
ALTER POLICY admin_bypass ON refresh_tokens
    USING (NULLIF(current_setting('app.current_tenant_id', true), '') IS NULL);
ALTER POLICY admin_bypass ON role_permissions
    USING (NULLIF(current_setting('app.current_tenant_id', true), '') IS NULL);
ALTER POLICY admin_bypass ON roles
    USING (NULLIF(current_setting('app.current_tenant_id', true), '') IS NULL);
ALTER POLICY admin_bypass ON scim_tokens
    USING (NULLIF(current_setting('app.current_tenant_id', true), '') IS NULL);
ALTER POLICY admin_bypass ON sso_providers
    USING (NULLIF(current_setting('app.current_tenant_id', true), '') IS NULL);
ALTER POLICY admin_bypass ON tenant_admin_settings
    USING (NULLIF(current_setting('app.current_tenant_id', true), '') IS NULL);
ALTER POLICY admin_bypass ON tenant_entitlements
    USING (NULLIF(current_setting('app.current_tenant_id', true), '') IS NULL);
ALTER POLICY admin_bypass ON tenant_quota_usage
    USING (NULLIF(current_setting('app.current_tenant_id', true), '') IS NULL);
ALTER POLICY admin_bypass ON tenants
    USING (NULLIF(current_setting('app.current_tenant_id', true), '') IS NULL);
ALTER POLICY admin_bypass ON user_mfa
    USING (NULLIF(current_setting('app.current_tenant_id', true), '') IS NULL);
ALTER POLICY admin_bypass ON user_permissions
    USING (NULLIF(current_setting('app.current_tenant_id', true), '') IS NULL);
ALTER POLICY admin_bypass ON user_roles
    USING (NULLIF(current_setting('app.current_tenant_id', true), '') IS NULL);
ALTER POLICY admin_bypass ON user_sessions
    USING (NULLIF(current_setting('app.current_tenant_id', true), '') IS NULL);
ALTER POLICY admin_bypass ON users
    USING (NULLIF(current_setting('app.current_tenant_id', true), '') IS NULL);
ALTER POLICY admin_bypass ON webauthn_credentials
    USING (NULLIF(current_setting('app.current_tenant_id', true), '') IS NULL);
