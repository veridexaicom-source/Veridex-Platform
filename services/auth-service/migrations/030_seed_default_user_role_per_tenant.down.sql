-- Reverses V030.
--
-- Order matters: the grants reference the roles, so they go first.
--
-- Both statements are deliberately narrow. The grant removal targets only
-- users whose ONLY role is 'user' -- someone who has since been given another
-- role alongside it has been administered since this migration ran, and
-- stripping their baseline here would be an unrelated privilege change made
-- by a rollback. Likewise the role deletion skips any 'user' role that still
-- has grants attached, so a down-migration cannot silently revoke access that
-- is actively in use.
--
-- The consequence, stated plainly: this down is not a perfect inverse. It
-- cannot be, because the up-migration's effects become indistinguishable from
-- ordinary administration the moment anyone edits roles afterwards, and
-- guessing wrong in that direction removes people's access.
--
-- The up-migration's is_system promotion is deliberately NOT reverted. Nothing
-- records which rows were false beforehand, so a blanket
-- `SET is_system = false` would strip protection from roles that were seeded
-- protected, and there is no query that distinguishes the two. Leaving a role
-- marked protected is the harmless direction to be wrong in: the cost is that
-- an administrator cannot delete it, not that someone loses access.
DELETE FROM user_roles ur
 USING roles r
 WHERE ur.role_id = r.id
   AND r.name = 'user'
   AND NOT EXISTS (
       SELECT 1 FROM user_roles other
        WHERE other.user_id = ur.user_id
          AND other.role_id <> ur.role_id
   );

DELETE FROM roles r
 WHERE r.name = 'user'
   AND NOT EXISTS (SELECT 1 FROM user_roles ur WHERE ur.role_id = r.id);
