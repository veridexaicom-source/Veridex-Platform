-- Phase 13c: users.status gains 'invited' -- TenantAdminHandler.InviteUser
-- creates the member row immediately (membership is real from the moment of
-- invite) but the account cannot authenticate until it completes password
-- setup through the existing password-reset flow. 'invited' distinguishes
-- that pending-activation state from 'active' without a separate
-- invitations table. Additive, following the same pattern as migration 024.
ALTER TABLE users DROP CONSTRAINT users_status_check;
ALTER TABLE users ADD CONSTRAINT users_status_check
    CHECK (status IN ('active', 'suspended', 'inactive', 'invited'));
