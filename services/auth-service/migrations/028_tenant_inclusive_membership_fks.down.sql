-- =============================================================
-- V028 DOWN.
-- =============================================================

ALTER TABLE users DROP CONSTRAINT IF EXISTS fk_users_department_tenant;

ALTER TABLE group_members DROP CONSTRAINT IF EXISTS fk_group_members_user_tenant;
ALTER TABLE group_members DROP CONSTRAINT IF EXISTS fk_group_members_group_tenant;
ALTER TABLE group_members ALTER COLUMN tenant_id DROP NOT NULL;
ALTER TABLE group_members DROP COLUMN IF EXISTS tenant_id;

ALTER TABLE departments DROP CONSTRAINT IF EXISTS uq_departments_id_tenant;
ALTER TABLE groups      DROP CONSTRAINT IF EXISTS uq_groups_id_tenant;
ALTER TABLE users       DROP CONSTRAINT IF EXISTS uq_users_id_tenant;
