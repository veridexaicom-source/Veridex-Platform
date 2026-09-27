-- 035: RLS design phase 3a (docs/architecture/auth-service-rls-design.md).
-- Prepares enforcement without changing behaviour: admin_bypass still admits
-- every row to an unscoped context until phase 3b drops it.
--
-- 1. platform_scope: the opt-in replacement for admin_bypass. It admits every
--    row only while the session's app.platform_scope is 'all', which
--    auth-service sets (store.WithPlatformScope) only after AdminGuard
--    (superadmin, admin:* scope) or ServiceAPIKey (internal /internal/v1/*)
--    has passed, or for a named background worker. Unset -> NULL -> no row,
--    so the default stays fail-closed. WITH CHECK makes it cover writes.
--
-- 2. Two more pre-tenant resolvers, in 033's form:
--    - auth_resolve_sso_provider_tenant: SSO login/callback, where the
--      provider id in the URL is the tenant selector;
--    - auth_resolve_user_tenant: MFA login verification, where the Redis
--      challenge yields a user id and nothing else.
--    Both return a tenant id only. sso_providers gets 033's definer_lookup
--    policy so the resolver still sees it after phase 3b.

-- 1. platform_scope, on every table that has admin_bypass today.
CREATE POLICY platform_scope ON api_keys
    USING (current_setting('app.platform_scope', true) = 'all')
    WITH CHECK (current_setting('app.platform_scope', true) = 'all');
CREATE POLICY platform_scope ON departments
    USING (current_setting('app.platform_scope', true) = 'all')
    WITH CHECK (current_setting('app.platform_scope', true) = 'all');
CREATE POLICY platform_scope ON group_members
    USING (current_setting('app.platform_scope', true) = 'all')
    WITH CHECK (current_setting('app.platform_scope', true) = 'all');
CREATE POLICY platform_scope ON group_roles
    USING (current_setting('app.platform_scope', true) = 'all')
    WITH CHECK (current_setting('app.platform_scope', true) = 'all');
CREATE POLICY platform_scope ON groups
    USING (current_setting('app.platform_scope', true) = 'all')
    WITH CHECK (current_setting('app.platform_scope', true) = 'all');
CREATE POLICY platform_scope ON mfa_recovery_codes
    USING (current_setting('app.platform_scope', true) = 'all')
    WITH CHECK (current_setting('app.platform_scope', true) = 'all');
CREATE POLICY platform_scope ON password_reset_tokens
    USING (current_setting('app.platform_scope', true) = 'all')
    WITH CHECK (current_setting('app.platform_scope', true) = 'all');
CREATE POLICY platform_scope ON permissions
    USING (current_setting('app.platform_scope', true) = 'all')
    WITH CHECK (current_setting('app.platform_scope', true) = 'all');
CREATE POLICY platform_scope ON refresh_tokens
    USING (current_setting('app.platform_scope', true) = 'all')
    WITH CHECK (current_setting('app.platform_scope', true) = 'all');
CREATE POLICY platform_scope ON role_permissions
    USING (current_setting('app.platform_scope', true) = 'all')
    WITH CHECK (current_setting('app.platform_scope', true) = 'all');
CREATE POLICY platform_scope ON roles
    USING (current_setting('app.platform_scope', true) = 'all')
    WITH CHECK (current_setting('app.platform_scope', true) = 'all');
CREATE POLICY platform_scope ON scim_tokens
    USING (current_setting('app.platform_scope', true) = 'all')
    WITH CHECK (current_setting('app.platform_scope', true) = 'all');
CREATE POLICY platform_scope ON sso_providers
    USING (current_setting('app.platform_scope', true) = 'all')
    WITH CHECK (current_setting('app.platform_scope', true) = 'all');
CREATE POLICY platform_scope ON tenant_admin_settings
    USING (current_setting('app.platform_scope', true) = 'all')
    WITH CHECK (current_setting('app.platform_scope', true) = 'all');
CREATE POLICY platform_scope ON tenant_entitlements
    USING (current_setting('app.platform_scope', true) = 'all')
    WITH CHECK (current_setting('app.platform_scope', true) = 'all');
CREATE POLICY platform_scope ON tenant_quota_usage
    USING (current_setting('app.platform_scope', true) = 'all')
    WITH CHECK (current_setting('app.platform_scope', true) = 'all');
CREATE POLICY platform_scope ON tenants
    USING (current_setting('app.platform_scope', true) = 'all')
    WITH CHECK (current_setting('app.platform_scope', true) = 'all');
CREATE POLICY platform_scope ON user_mfa
    USING (current_setting('app.platform_scope', true) = 'all')
    WITH CHECK (current_setting('app.platform_scope', true) = 'all');
CREATE POLICY platform_scope ON user_permissions
    USING (current_setting('app.platform_scope', true) = 'all')
    WITH CHECK (current_setting('app.platform_scope', true) = 'all');
CREATE POLICY platform_scope ON user_roles
    USING (current_setting('app.platform_scope', true) = 'all')
    WITH CHECK (current_setting('app.platform_scope', true) = 'all');
CREATE POLICY platform_scope ON user_sessions
    USING (current_setting('app.platform_scope', true) = 'all')
    WITH CHECK (current_setting('app.platform_scope', true) = 'all');
CREATE POLICY platform_scope ON users
    USING (current_setting('app.platform_scope', true) = 'all')
    WITH CHECK (current_setting('app.platform_scope', true) = 'all');
CREATE POLICY platform_scope ON webauthn_credentials
    USING (current_setting('app.platform_scope', true) = 'all')
    WITH CHECK (current_setting('app.platform_scope', true) = 'all');

-- 2. Resolvers.
CREATE POLICY definer_lookup ON sso_providers FOR SELECT TO CURRENT_USER USING (true);

-- SSO login/callback: the provider's tenant (SSOStore.GetByIDAnyTenant's key).
CREATE FUNCTION auth_resolve_sso_provider_tenant(p_provider_id uuid) RETURNS uuid
    LANGUAGE sql STABLE SECURITY DEFINER
    SET search_path = pg_catalog, public, pg_temp
AS $$
    SELECT tenant_id FROM public.sso_providers WHERE id = p_provider_id
$$;

-- MFA login verification: the challenged user's tenant.
CREATE FUNCTION auth_resolve_user_tenant(p_user_id uuid) RETURNS uuid
    LANGUAGE sql STABLE SECURITY DEFINER
    SET search_path = pg_catalog, public, pg_temp
AS $$
    SELECT tenant_id FROM public.users WHERE id = p_user_id
$$;

REVOKE ALL ON FUNCTION
    auth_resolve_sso_provider_tenant(uuid),
    auth_resolve_user_tenant(uuid)
FROM PUBLIC;

GRANT EXECUTE ON FUNCTION
    auth_resolve_sso_provider_tenant(uuid),
    auth_resolve_user_tenant(uuid)
TO auth_app;
