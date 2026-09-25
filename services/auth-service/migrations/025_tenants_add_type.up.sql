-- Phase 13b follow-up: tenants has no way to distinguish real customer
-- tenants from synthetic ones used for load/governance/acceptance testing
-- (migrations 012, 018 already seed such tenants without any marker). Without
-- a flag, cross-tenant reporting has no way to exclude test tenants -- see
-- admin_storage.go's storage-utilization dashboard (Wave E T-05.5, EG-E3),
-- the first real reporting site this closes. Additive: existing rows default
-- to 'customer'.
ALTER TABLE tenants ADD COLUMN type TEXT NOT NULL DEFAULT 'customer'
    CHECK (type IN ('customer', 'test'));

UPDATE tenants SET type = 'test'
    WHERE slug IN ('load-test', 'governance-isolation-test');
