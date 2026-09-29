-- 036: RLS design phase 3b, enforcement (docs/architecture/auth-service-rls-design.md
-- sections 3 and 5). After this migration a context with neither a tenant
-- (store.WithTenant / InTenant) nor platform scope (store.WithPlatformScope)
-- sees no row of any tenant table: a missed scope returns empty results or
-- a WITH CHECK error, never another tenant's data.
--
-- 1. admin_bypass is dropped everywhere. platform_scope (migration 035) is the
--    only way to see every tenant's rows.
-- 2. Every tenant_isolation policy gets an explicit WITH CHECK equal to its
--    USING, so writes are filtered as well as reads. (PostgreSQL already
--    reuses USING when WITH CHECK is absent; stating it makes the invariant
--    visible and lets the RLS lint test assert it.)
-- 3. ENABLE and FORCE ROW LEVEL SECURITY on every table except `licenses` and
--    golang-migrate's schema_migrations. FORCE binds the table owner too: the
--    migration runner (authuser in production) is subject to the same
--    policies as auth_app.
-- 4. The eight tables that had no RLS (section 5) are classified:
--    - tenant-scoped (tenant_isolation + platform_scope):
--        audit_logs, tenant_impersonation_sessions;
--    - platform-only (platform_scope alone; tenant contexts see nothing).
--      Every runtime caller already runs platform-scoped (VERIFIED by call
--      site, 2026-09-28), so these fail closed instead of being readable
--      across tenants:
--        audit_chain_head        one global hash chain, written only by the
--                                audit flush (AuditService.flush);
--        tenant_state_transitions platform-operator lifecycle log (021):
--                                AdminGuard and /internal/v1 only;
--        llm_provider_models     global model registry, /v1/admin only;
--        async_jobs              bulk-import jobs, /v1/admin only; rows carry
--                                no tenant column;
--        idempotency_keys        no runtime caller; no tenant column;
--    - cross-tenant, intentional (no RLS):
--        licenses                global reference data with no tenant column,
--                                read inside tenant requests by the quota and
--                                entitlement check (QuotaStore).
--    Each class is recorded as a table COMMENT ('rls-platform-only: <why>' or
--    'rls-exempt: <why>'), which the RLS lint test
--    (store/rls_lint_integration_test.go) reads: a table without RLS needs
--    'rls-exempt:', and a table with a tenant_id column but no
--    tenant_isolation policy needs 'rls-platform-only:'.
--
-- For future migrations: FORCE means a data migration running as the owner
-- sees and writes nothing in these tables unless it first runs
-- SET LOCAL app.platform_scope = 'all'. DDL is unaffected.
--
-- audit_logs is partitioned. RLS on the parent governs every query through
-- the parent; auth_app has no privilege on the partitions themselves
-- (migration 031), so it cannot sidestep the parent's policies.

-- 1. admin_bypass.
DROP POLICY admin_bypass ON api_keys;
DROP POLICY admin_bypass ON departments;
DROP POLICY admin_bypass ON group_members;
DROP POLICY admin_bypass ON group_roles;
DROP POLICY admin_bypass ON groups;
DROP POLICY admin_bypass ON mfa_recovery_codes;
DROP POLICY admin_bypass ON password_reset_tokens;
DROP POLICY admin_bypass ON permissions;
DROP POLICY admin_bypass ON refresh_tokens;
DROP POLICY admin_bypass ON role_permissions;
DROP POLICY admin_bypass ON roles;
DROP POLICY admin_bypass ON scim_tokens;
DROP POLICY admin_bypass ON sso_providers;
DROP POLICY admin_bypass ON tenant_admin_settings;
DROP POLICY admin_bypass ON tenant_entitlements;
DROP POLICY admin_bypass ON tenant_quota_usage;
DROP POLICY admin_bypass ON tenants;
DROP POLICY admin_bypass ON user_mfa;
DROP POLICY admin_bypass ON user_permissions;
DROP POLICY admin_bypass ON user_roles;
DROP POLICY admin_bypass ON user_sessions;
DROP POLICY admin_bypass ON users;
DROP POLICY admin_bypass ON webauthn_credentials;

-- 2. tenant_isolation WITH CHECK, equal to each policy's USING (032's form).
ALTER POLICY tenant_isolation ON api_keys
    WITH CHECK (user_id IN (SELECT id FROM users WHERE tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID));
ALTER POLICY tenant_isolation ON departments
    WITH CHECK (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);
ALTER POLICY tenant_isolation ON group_members
    WITH CHECK (group_id IN (SELECT id FROM groups WHERE tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID));
ALTER POLICY tenant_isolation ON group_roles
    WITH CHECK (group_id IN (SELECT id FROM groups WHERE tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID));
ALTER POLICY tenant_isolation ON groups
    WITH CHECK (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);
ALTER POLICY tenant_isolation ON mfa_recovery_codes
    WITH CHECK (user_id IN (SELECT id FROM users WHERE tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID));
ALTER POLICY tenant_isolation ON password_reset_tokens
    WITH CHECK (user_id IN (SELECT id FROM users WHERE tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID));
ALTER POLICY tenant_isolation ON permissions
    WITH CHECK (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);
ALTER POLICY tenant_isolation ON refresh_tokens
    WITH CHECK (user_id IN (SELECT id FROM users WHERE tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID));
ALTER POLICY tenant_isolation ON role_permissions
    WITH CHECK (role_id IN (SELECT id FROM roles WHERE tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID));
ALTER POLICY tenant_isolation ON roles
    WITH CHECK (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);
ALTER POLICY tenant_isolation ON scim_tokens
    WITH CHECK (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);
ALTER POLICY tenant_isolation ON sso_providers
    WITH CHECK (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);
ALTER POLICY tenant_isolation ON tenant_admin_settings
    WITH CHECK (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);
ALTER POLICY tenant_isolation ON tenant_entitlements
    WITH CHECK (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);
ALTER POLICY tenant_isolation ON tenant_quota_usage
    WITH CHECK (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);
ALTER POLICY tenant_isolation ON tenants
    WITH CHECK (id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);
ALTER POLICY tenant_isolation ON user_mfa
    WITH CHECK (user_id IN (SELECT id FROM users WHERE tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID));
ALTER POLICY tenant_isolation ON user_permissions
    WITH CHECK (user_id IN (SELECT id FROM users WHERE tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID));
ALTER POLICY tenant_isolation ON user_roles
    WITH CHECK (user_id IN (SELECT id FROM users WHERE tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID));
ALTER POLICY tenant_isolation ON user_sessions
    WITH CHECK (user_id IN (SELECT id FROM users WHERE tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID));
ALTER POLICY tenant_isolation ON users
    WITH CHECK (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);
ALTER POLICY tenant_isolation ON webauthn_credentials
    WITH CHECK (user_id IN (SELECT id FROM users WHERE tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID));

-- 4a. Newly tenant-scoped tables: tenant_isolation and platform_scope, in
--     the same form as every other policy table.
CREATE POLICY tenant_isolation ON audit_logs
    USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID)
    WITH CHECK (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);
CREATE POLICY platform_scope ON audit_logs
    USING (current_setting('app.platform_scope', true) = 'all')
    WITH CHECK (current_setting('app.platform_scope', true) = 'all');

CREATE POLICY tenant_isolation ON tenant_impersonation_sessions
    USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID)
    WITH CHECK (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);
CREATE POLICY platform_scope ON tenant_impersonation_sessions
    USING (current_setting('app.platform_scope', true) = 'all')
    WITH CHECK (current_setting('app.platform_scope', true) = 'all');

-- 4b. Platform-only tables.
CREATE POLICY platform_scope ON audit_chain_head
    USING (current_setting('app.platform_scope', true) = 'all')
    WITH CHECK (current_setting('app.platform_scope', true) = 'all');
CREATE POLICY platform_scope ON tenant_state_transitions
    USING (current_setting('app.platform_scope', true) = 'all')
    WITH CHECK (current_setting('app.platform_scope', true) = 'all');
CREATE POLICY platform_scope ON llm_provider_models
    USING (current_setting('app.platform_scope', true) = 'all')
    WITH CHECK (current_setting('app.platform_scope', true) = 'all');
CREATE POLICY platform_scope ON async_jobs
    USING (current_setting('app.platform_scope', true) = 'all')
    WITH CHECK (current_setting('app.platform_scope', true) = 'all');
CREATE POLICY platform_scope ON idempotency_keys
    USING (current_setting('app.platform_scope', true) = 'all')
    WITH CHECK (current_setting('app.platform_scope', true) = 'all');

-- 3. ENABLE and FORCE everywhere (idempotent for the tables already FORCEd).
ALTER TABLE api_keys                      ENABLE ROW LEVEL SECURITY, FORCE ROW LEVEL SECURITY;
ALTER TABLE async_jobs                    ENABLE ROW LEVEL SECURITY, FORCE ROW LEVEL SECURITY;
ALTER TABLE audit_chain_head              ENABLE ROW LEVEL SECURITY, FORCE ROW LEVEL SECURITY;
ALTER TABLE audit_logs                    ENABLE ROW LEVEL SECURITY, FORCE ROW LEVEL SECURITY;
ALTER TABLE departments                   ENABLE ROW LEVEL SECURITY, FORCE ROW LEVEL SECURITY;
ALTER TABLE group_members                 ENABLE ROW LEVEL SECURITY, FORCE ROW LEVEL SECURITY;
ALTER TABLE group_roles                   ENABLE ROW LEVEL SECURITY, FORCE ROW LEVEL SECURITY;
ALTER TABLE groups                        ENABLE ROW LEVEL SECURITY, FORCE ROW LEVEL SECURITY;
ALTER TABLE idempotency_keys              ENABLE ROW LEVEL SECURITY, FORCE ROW LEVEL SECURITY;
ALTER TABLE llm_provider_models           ENABLE ROW LEVEL SECURITY, FORCE ROW LEVEL SECURITY;
ALTER TABLE mfa_recovery_codes            ENABLE ROW LEVEL SECURITY, FORCE ROW LEVEL SECURITY;
ALTER TABLE password_reset_tokens         ENABLE ROW LEVEL SECURITY, FORCE ROW LEVEL SECURITY;
ALTER TABLE permissions                   ENABLE ROW LEVEL SECURITY, FORCE ROW LEVEL SECURITY;
ALTER TABLE refresh_tokens                ENABLE ROW LEVEL SECURITY, FORCE ROW LEVEL SECURITY;
ALTER TABLE role_permissions              ENABLE ROW LEVEL SECURITY, FORCE ROW LEVEL SECURITY;
ALTER TABLE roles                         ENABLE ROW LEVEL SECURITY, FORCE ROW LEVEL SECURITY;
ALTER TABLE scim_tokens                   ENABLE ROW LEVEL SECURITY, FORCE ROW LEVEL SECURITY;
ALTER TABLE sso_providers                 ENABLE ROW LEVEL SECURITY, FORCE ROW LEVEL SECURITY;
ALTER TABLE tenant_admin_settings         ENABLE ROW LEVEL SECURITY, FORCE ROW LEVEL SECURITY;
ALTER TABLE tenant_entitlements           ENABLE ROW LEVEL SECURITY, FORCE ROW LEVEL SECURITY;
ALTER TABLE tenant_impersonation_sessions ENABLE ROW LEVEL SECURITY, FORCE ROW LEVEL SECURITY;
ALTER TABLE tenant_quota_usage            ENABLE ROW LEVEL SECURITY, FORCE ROW LEVEL SECURITY;
ALTER TABLE tenant_state_transitions      ENABLE ROW LEVEL SECURITY, FORCE ROW LEVEL SECURITY;
ALTER TABLE tenants                       ENABLE ROW LEVEL SECURITY, FORCE ROW LEVEL SECURITY;
ALTER TABLE user_mfa                      ENABLE ROW LEVEL SECURITY, FORCE ROW LEVEL SECURITY;
ALTER TABLE user_permissions              ENABLE ROW LEVEL SECURITY, FORCE ROW LEVEL SECURITY;
ALTER TABLE user_roles                    ENABLE ROW LEVEL SECURITY, FORCE ROW LEVEL SECURITY;
ALTER TABLE user_sessions                 ENABLE ROW LEVEL SECURITY, FORCE ROW LEVEL SECURITY;
ALTER TABLE users                         ENABLE ROW LEVEL SECURITY, FORCE ROW LEVEL SECURITY;
ALTER TABLE webauthn_credentials          ENABLE ROW LEVEL SECURITY, FORCE ROW LEVEL SECURITY;

-- 4c. The classification, recorded where the RLS lint test reads it.
COMMENT ON TABLE audit_chain_head IS
    'rls-platform-only: one global hash chain; written only by the platform-scoped audit flush (migration 036).';
COMMENT ON TABLE tenant_state_transitions IS
    'rls-platform-only: platform-operator lifecycle log; AdminGuard and /internal/v1 only (migrations 021, 036).';
COMMENT ON TABLE llm_provider_models IS
    'rls-platform-only: global model registry managed through /v1/admin only (migration 036).';
COMMENT ON TABLE async_jobs IS
    'rls-platform-only: bulk-import jobs, /v1/admin only; rows carry no tenant column (migration 036).';
COMMENT ON TABLE idempotency_keys IS
    'rls-platform-only: no runtime caller and no tenant column; fails closed until one is designed (migration 036).';
COMMENT ON TABLE licenses IS
    'rls-exempt: global reference data with no tenant column; read inside tenant requests by the quota and entitlement check (migration 036).';
