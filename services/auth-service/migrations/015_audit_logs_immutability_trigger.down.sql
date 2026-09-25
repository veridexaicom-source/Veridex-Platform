-- 015 down: remove the audit_logs immutability trigger (reverts to
-- tamper-evident-only via the hash chain).
DROP TRIGGER IF EXISTS trg_audit_logs_immutable ON audit_logs;
DROP FUNCTION IF EXISTS audit_logs_reject_mutation();
