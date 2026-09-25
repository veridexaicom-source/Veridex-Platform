-- 015: Phase 3e (EG-63, trigger-based half) -- direct SQL UPDATE/DELETE on
-- the chained-hash audit_logs table must fail. Before this migration the
-- table was tamper-EVIDENT only (prev_hash/current_hash/hmac_signature make
-- rewrites detectable by VerifyChain); this makes it tamper-RESISTANT at the
-- SQL layer as well. INSERT is untouched -- the writer is append-only by
-- design and no production code path updates or deletes audit rows
-- (verified by grep before this migration; the only UPDATE in the tree is a
-- test deliberately forging a row, adapted alongside this migration).
--
-- Row-level triggers declared on a partitioned parent propagate to all
-- current and future partitions (PostgreSQL 13+), so monthly partition
-- maintenance (migration 014) needs no changes.
--
-- Retention note: partition DROP/DETACH is DDL, not row DELETE, so
-- retention-driven partition rotation still works without touching this
-- trigger.

CREATE FUNCTION audit_logs_reject_mutation() RETURNS trigger AS $$
BEGIN
    RAISE EXCEPTION '% on audit_logs is not permitted: append-only chained-hash audit table', TG_OP
        USING ERRCODE = 'insufficient_privilege';
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_audit_logs_immutable
    BEFORE UPDATE OR DELETE ON audit_logs
    FOR EACH ROW EXECUTE FUNCTION audit_logs_reject_mutation();
