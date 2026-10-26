-- 043: assigning the system tenant-admin role resets the user's levels (plan
-- AUTH-D98 revision 9, C1, approved 2026-10-26 in PR 760).
--
-- A tenant admin's levels come only from the platform endpoint, which alerts
-- the owner. A tenant admin can set a plain user's levels, so without this a
-- superadmin promoting that user would leave levels the platform path never
-- set (build review R1). The trigger covers every writer of user_roles,
-- including the ops and seed scripts' direct SQL.
--
-- Lock order: every function below locks the user's users row (FOR KEY SHARE)
-- before it writes user_clearances, the same order as ClearanceStore.Set
-- (users FOR UPDATE, then user_clearances). An INSERT takes that lock through
-- its foreign-key check anyway; a DELETE or an UPDATE of role_id does not, so
-- the functions take it themselves (plan review N1). The clearance write and
-- any tenant-admin grant or removal therefore serialize, with no cycle.
--
-- The system role is matched by its ID, never by name, so a tenant-owned row
-- named tenant-admin is not a promotion. The functions run as the invoker
-- under the writer's RLS scope, like migration 042's, with pg_temp last in
-- search_path (as migration 033 does), so a session's own temporary table
-- cannot stand in for roles or users. If the system tenant-admin role is
-- missing, every user_roles write fails: a deliberate fail-closed choice
-- (build review R9-4).
--
-- Expand-only: the previous image never reads user_clearances.

CREATE FUNCTION auth_system_tenant_admin_role_id() RETURNS uuid
    LANGUAGE sql STABLE
    SET search_path = pg_catalog, public, pg_temp AS $$
    SELECT id FROM roles
    WHERE tenant_id = '00000000-0000-0000-0000-000000000000' AND is_system AND name = 'tenant-admin'
$$;

-- auth_lock_user_tenant locks one users row FOR KEY SHARE and returns its
-- tenant. A user it cannot read raises, so the write that fired it fails.
CREATE FUNCTION auth_lock_user_tenant(p_user_id uuid) RETURNS uuid
    LANGUAGE plpgsql
    SET search_path = pg_catalog, public, pg_temp AS $$
DECLARE
    v_tenant uuid;
BEGIN
    SELECT tenant_id INTO v_tenant FROM users WHERE id = p_user_id FOR KEY SHARE;
    IF v_tenant IS NULL THEN
        RAISE EXCEPTION 'tenant-admin role change: user % is not readable in this scope', p_user_id;
    END IF;
    RETURN v_tenant;
END;
$$;

CREATE FUNCTION auth_user_roles_tenant_admin_trigger() RETURNS trigger
    LANGUAGE plpgsql
    SET search_path = pg_catalog, public, pg_temp AS $$
DECLARE
    v_role uuid;
    v_tenant uuid;
    v_rows integer;
BEGIN
    v_role := auth_system_tenant_admin_role_id();
    IF v_role IS NULL THEN
        RAISE EXCEPTION 'tenant-admin role change: the system tenant-admin role is not readable in this scope';
    END IF;

    -- A row moving off tenant-admin (or to another user) lowers access for
    -- the old holder: raise their epoch, as a removal does (plan review N4).
    IF TG_OP = 'UPDATE' AND OLD.role_id = v_role
       AND (NEW.role_id IS DISTINCT FROM v_role OR NEW.user_id IS DISTINCT FROM OLD.user_id) THEN
        v_tenant := auth_lock_user_tenant(OLD.user_id);
        PERFORM auth_bump_revocation_epoch(OLD.user_id, v_tenant);
    END IF;

    -- Not a promotion: nothing to reset. Checked before the user read, so an
    -- unrelated assignment never fails here (plan review N4).
    IF NEW.role_id IS DISTINCT FROM v_role
       OR (TG_OP = 'UPDATE' AND OLD.role_id = v_role AND OLD.user_id = NEW.user_id) THEN
        RETURN NULL;
    END IF;

    v_tenant := auth_lock_user_tenant(NEW.user_id);
    INSERT INTO user_clearances (user_id, tenant_id, clearance_level, max_assignable_level, revocation_epoch)
    VALUES (NEW.user_id, v_tenant, 'public', 'public', 1)
    ON CONFLICT (user_id) DO UPDATE SET
        clearance_level = 'public',
        max_assignable_level = 'public',
        revocation_epoch = user_clearances.revocation_epoch + 1,
        updated_at = NOW(),
        updated_by = NULL;
    GET DIAGNOSTICS v_rows = ROW_COUNT;
    IF v_rows <> 1 THEN
        RAISE EXCEPTION 'tenant-admin role change: could not reset the levels of user %', NEW.user_id;
    END IF;
    RETURN NULL;
END;
$$;

CREATE TRIGGER trg_user_roles_tenant_admin_reset
    AFTER INSERT OR UPDATE OF user_id, role_id ON user_roles
    FOR EACH ROW
    EXECUTE FUNCTION auth_user_roles_tenant_admin_trigger();

-- Migration 042's removal trigger, now also locking the users row first
-- (plan review N1), so a demotion serializes with a clearance write. A user
-- deleted in the same statement (ON DELETE CASCADE) has no row left; its
-- clearance row goes with it.
CREATE OR REPLACE FUNCTION auth_user_roles_epoch_trigger() RETURNS trigger
    LANGUAGE plpgsql
    SET search_path = pg_catalog, public, pg_temp AS $$
DECLARE
    v_tenant uuid;
BEGIN
    SELECT tenant_id INTO v_tenant FROM users WHERE id = OLD.user_id FOR KEY SHARE;
    IF v_tenant IS NOT NULL THEN
        PERFORM auth_bump_revocation_epoch(OLD.user_id, v_tenant);
    END IF;
    RETURN NULL;
END;
$$;

-- One-time reset of every current holder of the system tenant-admin role who
-- already has a clearance row (plan review P2). The owner runs this under
-- FORCE, so it needs platform scope, or it would match no row (N2).
SELECT set_config('app.platform_scope', 'all', true);

UPDATE user_clearances uc SET
    clearance_level = 'public',
    max_assignable_level = 'public',
    revocation_epoch = uc.revocation_epoch + 1,
    updated_at = NOW(),
    updated_by = NULL
FROM user_roles ur
WHERE ur.user_id = uc.user_id AND ur.role_id = auth_system_tenant_admin_role_id();
