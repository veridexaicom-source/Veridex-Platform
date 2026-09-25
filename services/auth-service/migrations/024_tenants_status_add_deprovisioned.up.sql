-- D168 (Phase 13a): tenant_state_transitions.to_state allows 'deprovisioned'
-- (migration 021), but tenants.status's original CHECK constraint (001) only
-- allowed active/suspended/terminated -- so syncing a deprovisioned
-- transition onto tenants.status (TenantStateStore.Insert) would violate the
-- constraint. Additive: 'terminated' is kept (nothing in this codebase
-- writes it, but removing an existing allowed value on a live column is
-- exactly the kind of non-additive change this build plan avoids elsewhere).
ALTER TABLE tenants DROP CONSTRAINT tenants_status_check;
ALTER TABLE tenants ADD CONSTRAINT tenants_status_check
    CHECK (status IN ('active', 'suspended', 'terminated', 'deprovisioned'));
