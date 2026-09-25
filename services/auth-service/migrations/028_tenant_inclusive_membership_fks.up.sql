-- =============================================================
-- V028: tenant-inclusive foreign keys for group membership and department
--       assignment.
--
-- WHY THIS MIGRATION EXISTS. Found while extending GetUserPrincipal
-- (phase-3b.1-t19-scope-aware-routing-decision-record.md's T-19a work) to
-- surface group_ids in its response -- not planned before that work started,
-- and not scope creep from it either: making the "cross-tenant membership"
-- test the T-19a authorization required actually mean something forced
-- reading AddMember all the way down, which found this.
--
-- THE GAP, confirmed by reading every call site, not assumed:
--   - TenantAdminHandler.AddGroupMember (POST /tenant/groups/{id}/members)
--     IS already protected: it loads the group scoped to the caller's own
--     tenant (groupInTenant) AND explicitly checks the target user's
--     tenant_id before calling the store (tenant_admin.go:425-431, its own
--     comment citing EG-33), and it audit-logs the addition.
--   - AdminGroupHandler.AddMember (POST /admin/groups/{id}/members, the
--     PLATFORM-scoped equivalent) has NEITHER check. It decodes group_id
--     and user_id from the request and calls GroupStore.AddMember directly
--     (admin_group.go:135-154). GroupStore.AddMember itself
--     (group_store.go:113-123) is a bare INSERT with no tenant comparison
--     at all.
-- Two routes performing the same operation enforce the invariant
-- asymmetrically -- one checks, one does not. That asymmetry, not a
-- hypothetical, is the actual bug: nothing stops a platform-admin-issued
-- request (or any future third call site that reuses GroupStore.AddMember
-- without rediscovering EG-33 itself) from attaching a Tenant A user to a
-- Tenant B group, after which that user inherits Tenant B's group_roles
-- grants.
--
-- users.department_id has the SAME missing structural guarantee, but with
-- NO currently reachable gap: grep confirms no handler in this codebase
-- sets department_id today (handler/user.go only ever READS it into
-- UserProfile responses). The FK below is added anyway, preemptively and at
-- near-zero cost (department_id is nullable; MATCH SIMPLE composite FK
-- semantics mean a NULL department_id trivially satisfies it), so that
-- whichever handler eventually sets it does not have to rediscover this
-- same class of gap from scratch.
--
-- WHY A DATABASE CONSTRAINT AND NOT ONLY A GO-LAYER FIX. This migration is
-- paired with a Go-layer fix to AdminGroupHandler.AddMember (mirroring
-- tenant_admin.go's own EG-33 check) in the same commit -- but the DB
-- constraint is what makes the invariant hold regardless of which handler,
-- present or future, calls GroupStore.AddMember. This is the same two-layer
-- posture (Go table/check pre-validates, DB constraint independently
-- re-checks the same invariant) this repo has used consistently since T-10's
-- authorization-state machine.
--
-- WHY group_members GAINS A tenant_id COLUMN. group_members currently has no
-- tenant_id of its own -- only group_id and user_id, each transitively
-- tenant-scoped through a different parent table. A composite FK needs a
-- column to constrain, so tenant_id is added, backfilled from the row's own
-- group, and then bound by TWO composite FKs: one to groups(id, tenant_id),
-- one to users(id, tenant_id). A row can only exist where all three values
-- (group_members.tenant_id, the referenced group's tenant_id, the
-- referenced user's tenant_id) agree, structurally, not by convention.
-- =============================================================

-- FK targets. None of these three tables had a composite (id, tenant_id)
-- unique constraint before now -- only PRIMARY KEY(id) plus an unrelated
-- UNIQUE(tenant_id, name/email). Redundant with the PK for uniqueness
-- purposes; required as the referenced side of a tenant-inclusive FK.
ALTER TABLE users       ADD CONSTRAINT uq_users_id_tenant       UNIQUE (id, tenant_id);
ALTER TABLE groups      ADD CONSTRAINT uq_groups_id_tenant      UNIQUE (id, tenant_id);
ALTER TABLE departments ADD CONSTRAINT uq_departments_id_tenant UNIQUE (id, tenant_id);

-- --- group_members: close the confirmed, reachable gap. ---------------

ALTER TABLE group_members ADD COLUMN tenant_id UUID;

-- Backfill from each row's own group. In a system where AddMember has
-- always been called through the protected tenant-scoped path this is a
-- no-op; it exists so this migration is honest about --  and safe against
-- -- any pre-existing row that happens not to already agree, which the next
-- statement turns into a loud migration failure rather than a silent
-- constraint that could never actually be added.
UPDATE group_members gm
SET tenant_id = g.tenant_id
FROM groups g
WHERE g.id = gm.group_id;

-- If backfill left any row NULL (a group_id that no longer resolves) or, more
-- importantly, if any existing row's group and user tenants actually
-- disagree, fail the migration loudly here rather than let the NOT NULL /
-- FK additions below fail with a less diagnostic error, or -- worse --
-- silently coerce/drop the offending rows.
DO $$
DECLARE
    orphaned_count  INT;
    mismatched_count INT;
BEGIN
    SELECT count(*) INTO orphaned_count
    FROM group_members WHERE tenant_id IS NULL;
    IF orphaned_count > 0 THEN
        RAISE EXCEPTION
            'V028: % group_members row(s) reference a group_id with no matching groups row; resolve before this migration can add tenant_id NOT NULL',
            orphaned_count;
    END IF;

    SELECT count(*) INTO mismatched_count
    FROM group_members gm
    JOIN users u ON u.id = gm.user_id
    WHERE gm.tenant_id <> u.tenant_id;
    IF mismatched_count > 0 THEN
        RAISE EXCEPTION
            'V028: % group_members row(s) already have a cross-tenant member (group tenant <> user tenant); this migration closes that gap going forward but will not silently delete pre-existing corrupted rows -- resolve manually first',
            mismatched_count;
    END IF;
END $$;

ALTER TABLE group_members ALTER COLUMN tenant_id SET NOT NULL;

ALTER TABLE group_members
  ADD CONSTRAINT fk_group_members_group_tenant
    FOREIGN KEY (group_id, tenant_id) REFERENCES groups (id, tenant_id) ON DELETE CASCADE,
  ADD CONSTRAINT fk_group_members_user_tenant
    FOREIGN KEY (user_id, tenant_id) REFERENCES users (id, tenant_id) ON DELETE CASCADE;

-- --- users.department_id: preemptive, currently unreachable, near-zero cost. ---

ALTER TABLE users
  ADD CONSTRAINT fk_users_department_tenant
    FOREIGN KEY (department_id, tenant_id) REFERENCES departments (id, tenant_id);
-- MATCH SIMPLE (Postgres's default): a NULL department_id satisfies this
-- trivially, so every existing user with no department assigned is
-- unaffected. Any FUTURE handler that starts setting department_id inherits
-- the tenant-consistency guarantee automatically, without needing to know
-- this migration exists.
