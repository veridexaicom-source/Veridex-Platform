-- Development rollback only: a released migration is never reversed (AGENTS.md
-- Section 4). Restores migration 042's five functions as 042 created them.

CREATE OR REPLACE FUNCTION auth_level_rank(p_level text) RETURNS integer
    LANGUAGE sql IMMUTABLE STRICT
    SET search_path = pg_catalog, public AS $$
    SELECT array_position(ARRAY['public', 'internal', 'confidential', 'restricted', 'executive_only'], p_level) - 1
$$;

CREATE OR REPLACE FUNCTION auth_user_clearances_tenant_check() RETURNS trigger
    LANGUAGE plpgsql
    SET search_path = pg_catalog, public AS $$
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
    SET search_path = pg_catalog, public AS $$
    INSERT INTO user_clearances (user_id, tenant_id, revocation_epoch)
    VALUES (p_user_id, p_tenant_id, 1)
    ON CONFLICT (user_id) DO UPDATE
        SET revocation_epoch = user_clearances.revocation_epoch + 1, updated_at = NOW()
$$;

CREATE OR REPLACE FUNCTION auth_users_epoch_trigger() RETURNS trigger
    LANGUAGE plpgsql
    SET search_path = pg_catalog, public AS $$
BEGIN
    PERFORM auth_bump_revocation_epoch(NEW.id, NEW.tenant_id);
    RETURN NULL;
END;
$$;

CREATE OR REPLACE FUNCTION auth_tenants_epoch_trigger() RETURNS trigger
    LANGUAGE plpgsql
    SET search_path = pg_catalog, public AS $$
BEGIN
    INSERT INTO user_clearances (user_id, tenant_id, revocation_epoch)
    SELECT u.id, u.tenant_id, 1 FROM users u WHERE u.tenant_id = NEW.id
    ON CONFLICT (user_id) DO UPDATE
        SET revocation_epoch = user_clearances.revocation_epoch + 1, updated_at = NOW();
    RETURN NULL;
END;
$$;
