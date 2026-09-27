-- 034: RLS design phase 2c-3c (docs/architecture/auth-service-rls-design.md).
-- The System tenant (id 00000000-0000-0000-0000-000000000000, migration 004)
-- holds the shared role and permission catalogue: the tenant-admin role and
-- every permission (document:*, gate:*, user:manage, ...). Each tenant's own
-- roles point at those permission rows through role_permissions, and tenant
-- users may hold the System tenant-admin role, so a request scoped to its own
-- tenant must still READ them -- or effective-permission lookups come back
-- empty and RBAC denies everything.
--
-- Owner decision (2026-09-27): shared, read-only. These are SELECT-only
-- permissive policies; INSERT, UPDATE and DELETE stay governed by
-- tenant_isolation / admin_bypass alone, so a tenant can read the catalogue
-- but never change it.

CREATE POLICY shared_catalogue ON roles FOR SELECT
    USING (tenant_id = '00000000-0000-0000-0000-000000000000'::uuid);

CREATE POLICY shared_catalogue ON permissions FOR SELECT
    USING (tenant_id = '00000000-0000-0000-0000-000000000000'::uuid);

-- The System roles' own permission links (e.g. tenant-admin -> user:manage).
CREATE POLICY shared_catalogue ON role_permissions FOR SELECT
    USING (role_id IN (
        SELECT id FROM public.roles WHERE tenant_id = '00000000-0000-0000-0000-000000000000'::uuid
    ));
