-- Development rollback only: a released migration is never reversed (AGENTS.md
-- Section 4). Dropping the table loses every clearance and epoch; the next
-- up re-creates them at the public defaults.
DROP TRIGGER IF EXISTS trg_tenants_revocation_epoch ON tenants;
DROP TRIGGER IF EXISTS trg_user_roles_revocation_epoch ON user_roles;
DROP TRIGGER IF EXISTS trg_users_revocation_epoch ON users;
DROP TRIGGER IF EXISTS trg_user_clearances_tenant_check ON user_clearances;
DROP FUNCTION IF EXISTS auth_user_clearances_tenant_check();
DROP FUNCTION IF EXISTS auth_tenants_epoch_trigger();
DROP FUNCTION IF EXISTS auth_user_roles_epoch_trigger();
DROP FUNCTION IF EXISTS auth_users_epoch_trigger();
DROP FUNCTION IF EXISTS auth_bump_revocation_epoch(uuid, uuid);
DROP TABLE IF EXISTS user_clearances;
DROP FUNCTION IF EXISTS auth_level_rank(text);
SELECT set_config('app.platform_scope', 'all', true);
DELETE FROM roles WHERE tenant_id = '00000000-0000-0000-0000-000000000000' AND name = 'department-admin'
  AND NOT EXISTS (SELECT 1 FROM user_roles ur WHERE ur.role_id = roles.id);
