-- Reverses 037. Refuses while audit_intake holds unchained entries: dropping
-- it then would silently destroy audit records. Drain it first (a running
-- auth-service chains it within seconds). Sync rows do not count: each is a
-- LogSync whose caller was told it failed, which must never be chained.
-- Partitions the function created are left in place: they hold audit rows.
DO $$
DECLARE
    pending bigint;
BEGIN
    -- audit_intake is FORCEd platform-only, so the owner needs platform scope
    -- to see its rows at all.
    PERFORM set_config('app.platform_scope', 'all', true);
    SELECT count(*) INTO pending FROM audit_intake WHERE NOT sync;
    IF pending > 0 THEN
        RAISE EXCEPTION 'audit_intake still holds % unchained audit entries; drain it before reverting 037', pending;
    END IF;
END
$$;

DROP FUNCTION IF EXISTS audit_ensure_partitions(integer);
DROP TABLE IF EXISTS audit_intake;
