-- Reverses 039. Cached entries keyed by generation age out by TTL.
DROP TRIGGER IF EXISTS rbac_generation_bump_truncate ON group_members;
DROP TRIGGER IF EXISTS rbac_generation_bump_truncate ON group_roles;
DROP TRIGGER IF EXISTS rbac_generation_bump_truncate ON user_roles;
DROP TRIGGER IF EXISTS rbac_generation_bump_truncate ON role_permissions;
DROP TRIGGER IF EXISTS rbac_generation_bump_truncate ON user_permissions;
DROP TRIGGER IF EXISTS rbac_generation_bump_truncate ON permissions;
DROP TRIGGER IF EXISTS rbac_generation_bump ON group_members;
DROP TRIGGER IF EXISTS rbac_generation_bump ON group_roles;
DROP TRIGGER IF EXISTS rbac_generation_bump ON user_roles;
DROP TRIGGER IF EXISTS rbac_generation_bump ON role_permissions;
DROP TRIGGER IF EXISTS rbac_generation_bump ON user_permissions;
DROP TRIGGER IF EXISTS rbac_generation_bump ON permissions;
DROP FUNCTION IF EXISTS auth_bump_rbac_generation();
-- DROP TABLE does not fire the guard's DELETE or TRUNCATE triggers.
DROP TABLE IF EXISTS rbac_generation;
DROP FUNCTION IF EXISTS auth_guard_rbac_generation();
