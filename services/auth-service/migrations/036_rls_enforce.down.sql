-- Reverses 036: restores migration 035's state exactly, admin_bypass
-- included. The tenant_isolation WITH CHECK clauses stay: each equals its
-- USING, which PostgreSQL applies to writes anyway when WITH CHECK is absent,
-- so behaviour is identical to 035 (ALTER POLICY cannot remove a WITH CHECK).

COMMENT ON TABLE licenses IS NULL;
COMMENT ON TABLE idempotency_keys IS NULL;
COMMENT ON TABLE async_jobs IS NULL;
COMMENT ON TABLE llm_provider_models IS NULL;
COMMENT ON TABLE tenant_state_transitions IS NULL;
COMMENT ON TABLE audit_chain_head IS NULL;

-- FORCE and RLS back to 035: these tables had RLS enabled but not FORCEd.
ALTER TABLE api_keys             NO FORCE ROW LEVEL SECURITY;
ALTER TABLE departments          NO FORCE ROW LEVEL SECURITY;
ALTER TABLE group_members        NO FORCE ROW LEVEL SECURITY;
ALTER TABLE group_roles          NO FORCE ROW LEVEL SECURITY;
ALTER TABLE mfa_recovery_codes   NO FORCE ROW LEVEL SECURITY;
ALTER TABLE password_reset_tokens NO FORCE ROW LEVEL SECURITY;
ALTER TABLE refresh_tokens       NO FORCE ROW LEVEL SECURITY;
ALTER TABLE role_permissions     NO FORCE ROW LEVEL SECURITY;
ALTER TABLE tenants              NO FORCE ROW LEVEL SECURITY;
ALTER TABLE user_mfa             NO FORCE ROW LEVEL SECURITY;
ALTER TABLE user_permissions     NO FORCE ROW LEVEL SECURITY;
ALTER TABLE user_roles           NO FORCE ROW LEVEL SECURITY;
ALTER TABLE user_sessions        NO FORCE ROW LEVEL SECURITY;
ALTER TABLE webauthn_credentials NO FORCE ROW LEVEL SECURITY;

-- These had no RLS at all.
ALTER TABLE async_jobs                    NO FORCE ROW LEVEL SECURITY, DISABLE ROW LEVEL SECURITY;
ALTER TABLE audit_chain_head              NO FORCE ROW LEVEL SECURITY, DISABLE ROW LEVEL SECURITY;
ALTER TABLE audit_logs                    NO FORCE ROW LEVEL SECURITY, DISABLE ROW LEVEL SECURITY;
ALTER TABLE idempotency_keys              NO FORCE ROW LEVEL SECURITY, DISABLE ROW LEVEL SECURITY;
ALTER TABLE llm_provider_models           NO FORCE ROW LEVEL SECURITY, DISABLE ROW LEVEL SECURITY;
ALTER TABLE tenant_impersonation_sessions NO FORCE ROW LEVEL SECURITY, DISABLE ROW LEVEL SECURITY;
ALTER TABLE tenant_state_transitions      NO FORCE ROW LEVEL SECURITY, DISABLE ROW LEVEL SECURITY;

DROP POLICY platform_scope ON idempotency_keys;
DROP POLICY platform_scope ON async_jobs;
DROP POLICY platform_scope ON llm_provider_models;
DROP POLICY platform_scope ON tenant_state_transitions;
DROP POLICY platform_scope ON audit_chain_head;
DROP POLICY platform_scope ON tenant_impersonation_sessions;
DROP POLICY tenant_isolation ON tenant_impersonation_sessions;
DROP POLICY platform_scope ON audit_logs;
DROP POLICY tenant_isolation ON audit_logs;

-- admin_bypass, in 032's form.
CREATE POLICY admin_bypass ON api_keys              USING (NULLIF(current_setting('app.current_tenant_id', true), '') IS NULL);
CREATE POLICY admin_bypass ON departments           USING (NULLIF(current_setting('app.current_tenant_id', true), '') IS NULL);
CREATE POLICY admin_bypass ON group_members         USING (NULLIF(current_setting('app.current_tenant_id', true), '') IS NULL);
CREATE POLICY admin_bypass ON group_roles           USING (NULLIF(current_setting('app.current_tenant_id', true), '') IS NULL);
CREATE POLICY admin_bypass ON groups                USING (NULLIF(current_setting('app.current_tenant_id', true), '') IS NULL);
CREATE POLICY admin_bypass ON mfa_recovery_codes    USING (NULLIF(current_setting('app.current_tenant_id', true), '') IS NULL);
CREATE POLICY admin_bypass ON password_reset_tokens USING (NULLIF(current_setting('app.current_tenant_id', true), '') IS NULL);
CREATE POLICY admin_bypass ON permissions           USING (NULLIF(current_setting('app.current_tenant_id', true), '') IS NULL);
CREATE POLICY admin_bypass ON refresh_tokens        USING (NULLIF(current_setting('app.current_tenant_id', true), '') IS NULL);
CREATE POLICY admin_bypass ON role_permissions      USING (NULLIF(current_setting('app.current_tenant_id', true), '') IS NULL);
CREATE POLICY admin_bypass ON roles                 USING (NULLIF(current_setting('app.current_tenant_id', true), '') IS NULL);
CREATE POLICY admin_bypass ON scim_tokens           USING (NULLIF(current_setting('app.current_tenant_id', true), '') IS NULL);
CREATE POLICY admin_bypass ON sso_providers         USING (NULLIF(current_setting('app.current_tenant_id', true), '') IS NULL);
CREATE POLICY admin_bypass ON tenant_admin_settings USING (NULLIF(current_setting('app.current_tenant_id', true), '') IS NULL);
CREATE POLICY admin_bypass ON tenant_entitlements   USING (NULLIF(current_setting('app.current_tenant_id', true), '') IS NULL);
CREATE POLICY admin_bypass ON tenant_quota_usage    USING (NULLIF(current_setting('app.current_tenant_id', true), '') IS NULL);
CREATE POLICY admin_bypass ON tenants               USING (NULLIF(current_setting('app.current_tenant_id', true), '') IS NULL);
CREATE POLICY admin_bypass ON user_mfa              USING (NULLIF(current_setting('app.current_tenant_id', true), '') IS NULL);
CREATE POLICY admin_bypass ON user_permissions      USING (NULLIF(current_setting('app.current_tenant_id', true), '') IS NULL);
CREATE POLICY admin_bypass ON user_roles            USING (NULLIF(current_setting('app.current_tenant_id', true), '') IS NULL);
CREATE POLICY admin_bypass ON user_sessions         USING (NULLIF(current_setting('app.current_tenant_id', true), '') IS NULL);
CREATE POLICY admin_bypass ON users                 USING (NULLIF(current_setting('app.current_tenant_id', true), '') IS NULL);
CREATE POLICY admin_bypass ON webauthn_credentials  USING (NULLIF(current_setting('app.current_tenant_id', true), '') IS NULL);
