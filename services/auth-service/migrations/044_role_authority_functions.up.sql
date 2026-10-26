-- 044: migration 042's functions with pg_temp last in search_path, and a
-- lock order for the tenants epoch trigger (plan AUTH-ROLE-1 revision 3, R7;
-- approved 2026-10-26 in PR 763).
--
-- Functions only, no data change. Each function is re-created from its
-- latest definition with only search_path changed to
-- pg_catalog, public, pg_temp, as migration 033 does, so a session's own
-- temporary table can never stand in for users or user_clearances (T9-2).
-- Migration 043's functions already have it and are not touched; 043's
-- auth_user_roles_epoch_trigger (which locks the users row) stays as 043
-- wrote it.
--
-- auth_tenants_epoch_trigger's body also changes (R9-1): one statement locks
-- the tenant's users rows FOR KEY SHARE in id order and upserts their
-- user_clearances rows in the same order. Before, it wrote the clearance rows
-- without locking users, so a suspension and a clearance write
-- (ClearanceStore.SetForTarget: users FOR UPDATE, then user_clearances) could
-- each wait on the other. A user added after the statement began is not in
-- it and is not written by it. A bulk writer that still deadlocks with a
-- suspension loses, or the suspension is retried (R8, in the store).
--
-- Expand-only: the previous image works with these functions.

CREATE OR REPLACE FUNCTION auth_level_rank(p_level text) RETURNS integer
    LANGUAGE sql IMMUTABLE STRICT
    SET search_path = pg_catalog, public, pg_temp AS $$
    SELECT array_position(ARRAY['public', 'internal', 'confidential', 'restricted', 'executive_only'], p_level) - 1
$$;

CREATE OR REPLACE FUNCTION auth_user_clearances_tenant_check() RETURNS trigger
    LANGUAGE plpgsql
    SET search_path = pg_catalog, public, pg_temp AS $$
BEGIN
    IF current_setting('app.platform_scope', true) IS DISTINCT FROM 'all'
       AND NEW.tenant_id IS DISTINCT FROM NULLIF(current_setting('app.current_tenant_id', true), '')::uuid THEN
        RETURN NEW;
    END IF;
    IF NEW.tenant_id IS DISTINCT FROM (SELECT tenant_id FROM users WHERE id = NEW.user_id) THEN
        RAISE EXCEPTION 'user_clearances.tenant_id must be the user''s own tenant';
    END IF;
    RETURN NEW;
END;
$$;

CREATE OR REPLACE FUNCTION auth_bump_revocation_epoch(p_user_id uuid, p_tenant_id uuid) RETURNS void
    LANGUAGE sql
    SET search_path = pg_catalog, public, pg_temp AS $$
    INSERT INTO user_clearances (user_id, tenant_id, revocation_epoch)
    VALUES (p_user_id, p_tenant_id, 1)
    ON CONFLICT (user_id) DO UPDATE
        SET revocation_epoch = user_clearances.revocation_epoch + 1, updated_at = NOW()
$$;

CREATE OR REPLACE FUNCTION auth_users_epoch_trigger() RETURNS trigger
    LANGUAGE plpgsql
    SET search_path = pg_catalog, public, pg_temp AS $$
BEGIN
    PERFORM auth_bump_revocation_epoch(NEW.id, NEW.tenant_id);
    RETURN NULL;
END;
$$;

CREATE OR REPLACE FUNCTION auth_tenants_epoch_trigger() RETURNS trigger
    LANGUAGE plpgsql
    SET search_path = pg_catalog, public, pg_temp AS $$
BEGIN
    INSERT INTO user_clearances (user_id, tenant_id, revocation_epoch)
    SELECT l.id, l.tenant_id, 1
    FROM (SELECT u.id, u.tenant_id FROM users u WHERE u.tenant_id = NEW.id ORDER BY u.id FOR KEY SHARE) l
    ORDER BY l.id
    ON CONFLICT (user_id) DO UPDATE
        SET revocation_epoch = user_clearances.revocation_epoch + 1, updated_at = NOW();
    RETURN NULL;
END;
$$;
