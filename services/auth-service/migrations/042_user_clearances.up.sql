-- 042: per-user classification clearance and revocation epoch for the
-- ingestion D98 claims (plan AUTH-D98, revision 8, approved 2026-10-26; PR 757).
--
-- Kept in its own table, not as columns on users: no existing users INSERT or
-- UPDATE names these columns, so every create and provisioning path (admin
-- create, tenant-admin invite, SCIM, SSO sign-up) leaves a user with no row,
-- and no row means public / public / epoch 0 (C1, PS34). Only the dedicated
-- clearance endpoints write the levels.
--
-- revocation_epoch rises in the same transaction as every write that lowers
-- access (plan annex section 1). The triggers below cover the paths that do
-- not go through the clearance endpoints, whichever code path makes the
-- change: a department change, a user leaving active, a user deleted, a
-- direct user_roles row removed (a role deletion cascades here too), and a
-- tenant leaving active. The clearance endpoints raise it themselves when they
-- lower a level.
--
-- Tenant-scoped like every table: RLS enabled and FORCEd, with the same
-- tenant_isolation and platform_scope policies as migration 041 and no
-- bypass. auth_app gets its DML from migration 031's default privileges. The
-- trigger functions run as the invoker, so the same policies apply to their
-- writes: a write to users or user_roles that RLS admits for a tenant can
-- only raise epochs for that tenant's users.
--
-- Expand-only: the previous image ignores the table, the function, the
-- triggers and the extra system role.

CREATE FUNCTION auth_level_rank(p_level text) RETURNS integer
    LANGUAGE sql IMMUTABLE STRICT
    SET search_path = pg_catalog, public AS $$
    SELECT array_position(ARRAY['public', 'internal', 'confidential', 'restricted', 'executive_only'], p_level) - 1
$$;

CREATE TABLE user_clearances (
    user_id              UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    tenant_id            UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    clearance_level      TEXT NOT NULL DEFAULT 'public'
        CHECK (clearance_level IN ('public', 'internal', 'confidential', 'restricted', 'executive_only')),
    max_assignable_level TEXT NOT NULL DEFAULT 'public'
        CHECK (max_assignable_level IN ('public', 'internal', 'confidential', 'restricted', 'executive_only')),
    revocation_epoch     BIGINT NOT NULL DEFAULT 0 CHECK (revocation_epoch >= 0),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_by           UUID,
    CHECK (auth_level_rank(max_assignable_level) <= auth_level_rank(clearance_level))
);

CREATE INDEX idx_user_clearances_tenant ON user_clearances (tenant_id);

-- A row's tenant must be its user's own tenant: nothing else ties the two,
-- so without this a writer could label a user of tenant B with tenant A
-- (found by the AUTH-D98 gate tests, AD-G5). The lookup runs under the
-- writer's RLS scope; a user it cannot see reads as NULL and is refused.
-- A row outside the writer's own scope is left to RLS, which runs after
-- this BEFORE trigger and refuses it with the policy's own error; the check
-- here covers rows that RLS would admit.
CREATE FUNCTION auth_user_clearances_tenant_check() RETURNS trigger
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

CREATE TRIGGER trg_user_clearances_tenant_check
    BEFORE INSERT OR UPDATE OF user_id, tenant_id ON user_clearances
    FOR EACH ROW
    EXECUTE FUNCTION auth_user_clearances_tenant_check();

ALTER TABLE user_clearances ENABLE ROW LEVEL SECURITY, FORCE ROW LEVEL SECURITY;

CREATE POLICY tenant_isolation ON user_clearances
    USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID)
    WITH CHECK (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);
CREATE POLICY platform_scope ON user_clearances
    USING (current_setting('app.platform_scope', true) = 'all')
    WITH CHECK (current_setting('app.platform_scope', true) = 'all');

-- auth_bump_revocation_epoch raises one user's epoch, creating the row (at the
-- public defaults) if the user has none yet.
CREATE FUNCTION auth_bump_revocation_epoch(p_user_id uuid, p_tenant_id uuid) RETURNS void
    LANGUAGE sql
    SET search_path = pg_catalog, public AS $$
    INSERT INTO user_clearances (user_id, tenant_id, revocation_epoch)
    VALUES (p_user_id, p_tenant_id, 1)
    ON CONFLICT (user_id) DO UPDATE
        SET revocation_epoch = user_clearances.revocation_epoch + 1, updated_at = NOW()
$$;

CREATE FUNCTION auth_users_epoch_trigger() RETURNS trigger
    LANGUAGE plpgsql
    SET search_path = pg_catalog, public AS $$
BEGIN
    PERFORM auth_bump_revocation_epoch(NEW.id, NEW.tenant_id);
    RETURN NULL;
END;
$$;

CREATE TRIGGER trg_users_revocation_epoch
    AFTER UPDATE OF department_id, status, deleted_at ON users
    FOR EACH ROW
    WHEN (OLD.department_id IS DISTINCT FROM NEW.department_id
          OR (OLD.status = 'active' AND NEW.status IS DISTINCT FROM 'active')
          OR (OLD.deleted_at IS NULL AND NEW.deleted_at IS NOT NULL))
    EXECUTE FUNCTION auth_users_epoch_trigger();

CREATE FUNCTION auth_user_roles_epoch_trigger() RETURNS trigger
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

CREATE TRIGGER trg_user_roles_revocation_epoch
    AFTER DELETE ON user_roles
    FOR EACH ROW
    EXECUTE FUNCTION auth_user_roles_epoch_trigger();

CREATE FUNCTION auth_tenants_epoch_trigger() RETURNS trigger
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

CREATE TRIGGER trg_tenants_revocation_epoch
    AFTER UPDATE OF status, deleted_at ON tenants
    FOR EACH ROW
    WHEN ((OLD.status = 'active' AND NEW.status IS DISTINCT FROM 'active')
          OR (OLD.deleted_at IS NULL AND NEW.deleted_at IS NOT NULL))
    EXECUTE FUNCTION auth_tenants_epoch_trigger();

-- The owner runs this under FORCE, so the seed below needs platform scope
-- (as migration 038 does); without it the insert into roles is refused.
SELECT set_config('app.platform_scope', 'all', true);

-- The one system department-admin role (C6): a D98 role is issued only from a
-- system-tenant role row, so a tenant-owned role that happens to carry this
-- name grants nothing.
INSERT INTO roles (tenant_id, name, description, is_system)
VALUES ('00000000-0000-0000-0000-000000000000', 'department-admin',
        'Department administrator for the ingestion D98 claims (AUTH-D98)', true)
ON CONFLICT (tenant_id, name) DO NOTHING;
