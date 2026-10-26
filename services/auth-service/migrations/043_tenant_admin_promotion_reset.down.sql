-- Development rollback only: a released migration is never reversed (AGENTS.md
-- Section 4). The one-time reset of tenant admins' levels is not undone.
DROP TRIGGER IF EXISTS trg_user_roles_tenant_admin_reset ON user_roles;
DROP FUNCTION IF EXISTS auth_user_roles_tenant_admin_trigger();
DROP FUNCTION IF EXISTS auth_lock_user_tenant(uuid);
DROP FUNCTION IF EXISTS auth_system_tenant_admin_role_id();

-- Migration 042's removal trigger function, as 042 created it.
CREATE OR REPLACE FUNCTION auth_user_roles_epoch_trigger() RETURNS trigger
    LANGUAGE plpgsql
    SET search_path = pg_catalog, public AS $$
DECLARE
    v_tenant uuid;
BEGIN
    SELECT tenant_id INTO v_tenant FROM users WHERE id = OLD.user_id;
    -- A user deleted in the same statement (ON DELETE CASCADE) has no row
    -- left to raise; its clearance row goes with it.
    IF v_tenant IS NOT NULL THEN
        PERFORM auth_bump_revocation_epoch(OLD.user_id, v_tenant);
    END IF;
    RETURN NULL;
END;
$$;
