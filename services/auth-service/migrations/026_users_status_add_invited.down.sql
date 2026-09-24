-- Deterministic rollback: any row still 'invited' is coerced to 'inactive'
-- (never 'active') before the narrower constraint is restored, so rollback
-- never grants access to an account that never completed activation.
--
-- Requires auth-service scaled down first: if InviteUser is still live
-- between this UPDATE and the ADD CONSTRAINT below, a newly-inserted
-- 'invited' row commits after the coercion but before the narrower CHECK is
-- restored, and ADD CONSTRAINT's validation then fails the whole
-- rollback transaction (fails closed, not a data-integrity risk, but not a
-- guaranteed-clean rollback under live traffic either).
UPDATE users SET status = 'inactive', updated_at = now() WHERE status = 'invited';

ALTER TABLE users DROP CONSTRAINT users_status_check;
ALTER TABLE users ADD CONSTRAINT users_status_check
    CHECK (status IN ('active', 'suspended', 'inactive'));
