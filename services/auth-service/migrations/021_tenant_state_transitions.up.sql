-- D168 (Phase 13a): explicit Active -> Suspended -> Deprovisioned tenant
-- state machine with a grace period, replacing tenants.status as a bare,
-- independently-writable field. tenants.status is left in place (existing
-- column, existing readers) but becomes a value derived from the latest row
-- here rather than written directly by anything new.
CREATE TABLE tenant_state_transitions (
    id                    UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id             UUID        NOT NULL REFERENCES tenants(id),
    from_state            TEXT        NOT NULL,
    to_state              TEXT        NOT NULL CHECK (to_state IN ('active', 'suspended', 'deprovisioned')),
    grace_period_ends_at  TIMESTAMPTZ,
    transitioned_by       UUID        NOT NULL REFERENCES users(id),
    reason                TEXT,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_tenant_state_transitions_tenant ON tenant_state_transitions (tenant_id, created_at DESC);

-- Not tenant-RLS-scoped: this table is written by platform admins only
-- (AdminGuard, no TenantGuard on the routes that touch it -- see D168's
-- handler) and a tenant's own state history must remain admin-readable even
-- while the tenant is suspended/deprovisioned. Matches the platform-level
-- treatment already given to `tenants` itself (migration 001), which also
-- carries no tenant_id/RLS policy of its own.
