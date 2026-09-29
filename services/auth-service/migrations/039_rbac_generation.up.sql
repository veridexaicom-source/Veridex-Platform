-- 039: invalidate the RBAC permission cache on every permission change.
--
-- RBACCache kept a user's effective permissions in Redis under rbac:<user>
-- for RBAC_CACHE_TTL (default 5m) and nothing invalidated it, so a removed
-- role, group membership, group role or permission, or a grant flipped to
-- deny, stayed effective in /v1/rbac/check and ForwardAuth until the entry
-- expired. Effective permissions come from six tables
-- (PermissionStore.GetUserPermissions), and a role or group write changes
-- many users at once, so per-user invalidation calls in Go would be easy to
-- miss on some path (SCIM, bulk import, cascades).
--
-- Instead the cache key carries a generation number that the database bumps
-- on any write to those six tables. A new generation makes every cached
-- entry a miss; old entries age out by TTL.
--
-- 1. rbac_generation: one row, one counter. It holds no tenant data, and
--    auth_app reads it in every scope (tenant, platform and ForwardAuth), so
--    it is rls-exempt; auth_app may only SELECT it.
--
-- 2. auth_bump_rbac_generation: SECURITY DEFINER (auth_app cannot UPDATE the
--    counter), bumps once per transaction (a transaction-local marker), and
--    runs as a DEFERRABLE INITIALLY DEFERRED constraint trigger, so:
--    - the new generation becomes visible in the same commit as the
--      permission change, never before it (a reader that saw the new
--      generation early would cache the old permissions under it);
--    - the counter row is locked only at commit, after every data row lock
--      the transaction takes, so two RBAC writers cannot deadlock on it.
--    A savepoint rollback also rolls back the marker (GUCs are
--    transactional), so a later write in the same transaction bumps again.
--
-- 3. AFTER TRUNCATE statement triggers: constraint triggers are row-level
--    only, and TRUNCATE fires no row trigger.
--
-- 4. rbac_generation_guard: the row cannot be deleted or truncated, and the
--    counter only increases, for the owner too. Without the row every
--    permission check fails (closed, but it stops all authorization); a
--    lower counter would bring stale cached entries back into use.
--
-- Rollback: the down migration drops all of it; the previous image ignores
-- the table, so image and schema can be rolled back independently.

CREATE TABLE rbac_generation (
    singleton  BOOLEAN PRIMARY KEY DEFAULT true CHECK (singleton),
    generation BIGINT  NOT NULL DEFAULT 1 CHECK (generation > 0)
);
INSERT INTO rbac_generation DEFAULT VALUES;
REVOKE INSERT, UPDATE, DELETE ON rbac_generation FROM auth_app;
COMMENT ON TABLE rbac_generation IS
    'rls-exempt: one global counter with no tenant data; part of every RBAC cache key, bumped only by auth_bump_rbac_generation (migration 039).';

CREATE FUNCTION auth_bump_rbac_generation() RETURNS trigger
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path = pg_catalog, public, pg_temp
AS $$
BEGIN
    IF current_setting('auth.rbac_generation_bumped', true) IS DISTINCT FROM pg_current_xact_id()::text THEN
        UPDATE public.rbac_generation SET generation = generation + 1;
        PERFORM set_config('auth.rbac_generation_bumped', pg_current_xact_id()::text, true);
    END IF;
    RETURN NULL;
END
$$;
REVOKE ALL ON FUNCTION auth_bump_rbac_generation() FROM PUBLIC;

CREATE FUNCTION auth_guard_rbac_generation() RETURNS trigger
    LANGUAGE plpgsql
    SET search_path = pg_catalog, public, pg_temp
AS $$
BEGIN
    IF TG_OP = 'UPDATE' AND NEW.generation > OLD.generation THEN
        RETURN NEW;
    END IF;
    RAISE EXCEPTION 'rbac_generation: % refused; the counter row is permanent and only increases (migration 039)', TG_OP
        USING ERRCODE = 'insufficient_privilege';
END
$$;
REVOKE ALL ON FUNCTION auth_guard_rbac_generation() FROM PUBLIC;

CREATE TRIGGER rbac_generation_guard BEFORE UPDATE OR DELETE ON rbac_generation
    FOR EACH ROW EXECUTE FUNCTION auth_guard_rbac_generation();
CREATE TRIGGER rbac_generation_guard_truncate BEFORE TRUNCATE ON rbac_generation
    FOR EACH STATEMENT EXECUTE FUNCTION auth_guard_rbac_generation();

CREATE CONSTRAINT TRIGGER rbac_generation_bump AFTER INSERT OR UPDATE OR DELETE ON permissions
    DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION auth_bump_rbac_generation();
CREATE CONSTRAINT TRIGGER rbac_generation_bump AFTER INSERT OR UPDATE OR DELETE ON user_permissions
    DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION auth_bump_rbac_generation();
CREATE CONSTRAINT TRIGGER rbac_generation_bump AFTER INSERT OR UPDATE OR DELETE ON role_permissions
    DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION auth_bump_rbac_generation();
CREATE CONSTRAINT TRIGGER rbac_generation_bump AFTER INSERT OR UPDATE OR DELETE ON user_roles
    DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION auth_bump_rbac_generation();
CREATE CONSTRAINT TRIGGER rbac_generation_bump AFTER INSERT OR UPDATE OR DELETE ON group_roles
    DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION auth_bump_rbac_generation();
CREATE CONSTRAINT TRIGGER rbac_generation_bump AFTER INSERT OR UPDATE OR DELETE ON group_members
    DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION auth_bump_rbac_generation();

CREATE TRIGGER rbac_generation_bump_truncate AFTER TRUNCATE ON permissions
    FOR EACH STATEMENT EXECUTE FUNCTION auth_bump_rbac_generation();
CREATE TRIGGER rbac_generation_bump_truncate AFTER TRUNCATE ON user_permissions
    FOR EACH STATEMENT EXECUTE FUNCTION auth_bump_rbac_generation();
CREATE TRIGGER rbac_generation_bump_truncate AFTER TRUNCATE ON role_permissions
    FOR EACH STATEMENT EXECUTE FUNCTION auth_bump_rbac_generation();
CREATE TRIGGER rbac_generation_bump_truncate AFTER TRUNCATE ON user_roles
    FOR EACH STATEMENT EXECUTE FUNCTION auth_bump_rbac_generation();
CREATE TRIGGER rbac_generation_bump_truncate AFTER TRUNCATE ON group_roles
    FOR EACH STATEMENT EXECUTE FUNCTION auth_bump_rbac_generation();
CREATE TRIGGER rbac_generation_bump_truncate AFTER TRUNCATE ON group_members
    FOR EACH STATEMENT EXECUTE FUNCTION auth_bump_rbac_generation();
