-- V030: every tenant gets a 'user' role, and every role-less member gets it.
--
-- Why this exists. token_service derives a token's scopes from its role NAMES:
-- 'superadmin' -> 'admin:*', 'user' -> 'user:*', and anything else it does not
-- recognise -> '<role>:read'. file-manager gates writes at the WORKSPACE ROOT
-- on that scope alone -- the root is not a folder, so there is no ACL to fall
-- back to (folder_handler.go authorize, file_handler.go
-- authorizeDestinationFolder). A member holding no roles therefore gets
-- 403 "workspace root write access denied" the first time they try to create a
-- folder or upload to the root.
--
-- That is not hypothetical. Observed live 2026-09-04: 7 of 20 active accounts
-- held no roles at all, including real (non-test) users, because
-- UserService.Create discarded its roleStore with a blank assignment and never
-- granted anything. The 'user' role itself was seeded nowhere -- 004_seed_data
-- creates only 'superadmin' and 'tenant-admin', both on the system tenant --
-- so the single 'user' row that did exist had been created ad hoc for one
-- tenant.
--
-- Two halves, and both are needed: creating the role alone leaves the existing
-- accounts locked out, and granting alone cannot work for the tenants where no
-- such role exists to grant.

-- 1. The role, for every tenant that does not already have one.
--
-- is_system = true matches how 004_seed_data marks the roles the platform
-- depends on, and is what stops a tenant admin deleting the role their own
-- members' baseline access is derived from.
INSERT INTO roles (tenant_id, name, description, is_system)
SELECT t.id, 'user', 'Baseline access for a tenant member', true
  FROM tenants t
ON CONFLICT (tenant_id, name) DO NOTHING;

-- 1b. Promote any PRE-EXISTING 'user' role to is_system.
--
-- The INSERT above cannot do this: ON CONFLICT DO NOTHING leaves an existing
-- row exactly as it was. The one 'user' role that predates this migration was
-- created ad hoc through the ordinary role API and carries is_system = false
-- (verified live 2026-09-04 on tenant 10000000-0000-4000-a000-000000000001),
-- which means a tenant administrator can delete it -- and deleting it silently
-- removes the baseline write access of every member whose scopes derive from
-- it. Seeding new rows as protected while leaving the one real row deletable
-- would fix the least urgent half of the problem.
UPDATE roles
   SET is_system = true
 WHERE name = 'user'
   AND is_system = false;

-- 2. Grant it to active members who hold no role at all.
--
-- Scoped deliberately to users with ZERO roles rather than "everyone missing
-- 'user'": a member who already holds, say, 'editor' was given that
-- deliberately, and silently widening their grants here would be an
-- unreviewed privilege change. This restores the baseline for accounts that
-- were left with nothing, and touches no one else.
--
-- Soft-deleted and non-active users are excluded: re-granting access to a
-- deactivated account during a migration is exactly the kind of quiet
-- reactivation an offboarding process is supposed to prevent.
INSERT INTO user_roles (user_id, role_id)
SELECT u.id, r.id
  FROM users u
  JOIN roles r ON r.tenant_id = u.tenant_id AND r.name = 'user'
 WHERE u.status = 'active'
   AND u.deleted_at IS NULL
   AND NOT EXISTS (SELECT 1 FROM user_roles ur WHERE ur.user_id = u.id)
ON CONFLICT DO NOTHING;
