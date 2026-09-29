-- 037: durable audit capture and automatic partitions.
--
-- 1. audit_intake. AuditService.Log used to hold entries in process memory
--    for up to 5s before the flush chained them, so a crash, OOM kill or
--    SIGKILL lost them, and a long database outage dropped entries past a
--    10,000 cap. Now every entry is written to audit_intake synchronously,
--    in the caller's request path; the chainer (AuditService.flush, under
--    audit_chain_head's lock) moves rows into audit_logs and deletes them in
--    the same transaction, so each is chained exactly once. The intake is a
--    plain table: inserting needs no chain lock, so capture never waits on
--    chaining.
--
--    sync marks a LogSync entry. Its caller must never be told "failed" for
--    a row that is written later, so a sync row is chained only by the
--    LogSync call that wrote it, by id, in its own transaction; every other
--    chainer skips it. If that call fails, the row is never chained, and the
--    chainer deletes sync rows older than 10 minutes (far past any LogSync
--    deadline). Unflagged rows (Log) are chained by whichever pod gets the
--    chain lock first.
--
--    seq is a sequence default (not GENERATED ALWAYS), so the RLS
--    enforcement test can insert a copy of a row and reach WITH CHECK.
--    auth_app gets INSERT, SELECT and DELETE only: an intake row is never
--    edited.
--
-- 2. audit_ensure_partitions(months). audit_logs partitions ran out at
--    2028-01-01, after which rows would pile into audit_logs_default, where
--    no future partition could be created for their range. The service calls
--    this hourly; it appends monthly partitions contiguously after the
--    latest upper bound until the horizon is at least `months` ahead, and
--    returns the horizon. SECURITY DEFINER (DDL needs the owner), pinned
--    search_path, EXECUTE for auth_app only, one advisory lock so two pods
--    cannot race, and a lock_timeout so the brief lock DDL takes on the
--    parent can never stall audit writes for long. It takes that lock only
--    when a month is actually missing.

CREATE TABLE audit_intake (
    id            UUID        PRIMARY KEY,
    seq           BIGSERIAL   NOT NULL UNIQUE,
    tenant_id     UUID        NOT NULL,
    user_id       UUID,
    action        TEXT        NOT NULL,
    resource_type TEXT        NOT NULL,
    resource_id   TEXT        NOT NULL,
    metadata      JSONB       NOT NULL DEFAULT '{}',
    created_at    TIMESTAMPTZ NOT NULL,
    received_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    sync          BOOLEAN     NOT NULL DEFAULT false
);
CREATE INDEX idx_audit_intake_unsynced ON audit_intake (seq) WHERE NOT sync;

REVOKE UPDATE ON audit_intake FROM auth_app;

-- Platform-only (RLS design section 5): written and chained only through
-- platform-scoped contexts.
CREATE POLICY platform_scope ON audit_intake
    USING (current_setting('app.platform_scope', true) = 'all')
    WITH CHECK (current_setting('app.platform_scope', true) = 'all');
ALTER TABLE audit_intake ENABLE ROW LEVEL SECURITY, FORCE ROW LEVEL SECURITY;
COMMENT ON TABLE audit_intake IS
    'rls-platform-only: durable audit capture awaiting the chainer; written and drained only platform-scoped (migration 037).';

CREATE FUNCTION audit_ensure_partitions(p_months integer) RETURNS timestamptz
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path = pg_catalog, public, pg_temp
    -- Function-scoped (restored on exit), unlike SET LOCAL, which would leak
    -- into the caller's transaction.
    SET lock_timeout = '5s'
AS $$
DECLARE
    horizon timestamptz;
    target  timestamptz;
    part    text;
BEGIN
    IF p_months IS NULL OR p_months < 1 OR p_months > 24 THEN
        RAISE EXCEPTION 'audit_ensure_partitions: months must be 1..24, got %', p_months;
    END IF;
    -- One caller at a time, cluster-wide; released at transaction end.
    PERFORM pg_advisory_xact_lock(hashtext('audit_ensure_partitions'));

    SELECT max((regexp_match(pg_get_expr(c.relpartbound, c.oid), 'TO \(''([^'']+)''\)'))[1]::timestamptz)
      INTO horizon
      FROM pg_inherits i JOIN pg_class c ON c.oid = i.inhrelid
     WHERE i.inhparent = 'public.audit_logs'::regclass
       AND pg_get_expr(c.relpartbound, c.oid) <> 'DEFAULT';
    IF horizon IS NULL THEN
        RAISE EXCEPTION 'audit_ensure_partitions: audit_logs has no ranged partition to extend';
    END IF;

    target := date_trunc('month', now() AT TIME ZONE 'UTC') AT TIME ZONE 'UTC'
              + make_interval(months => p_months + 1);
    WHILE horizon < target LOOP
        part := format('audit_logs_%s', to_char(horizon AT TIME ZONE 'UTC', 'YYYY_MM'));
        EXECUTE format('CREATE TABLE public.%I PARTITION OF public.audit_logs FOR VALUES FROM (%L) TO (%L)',
                       part, horizon, horizon + interval '1 month');
        -- Migration 031's rule: the runtime role reaches audit rows only
        -- through the parent, whose policies it cannot sidestep.
        EXECUTE format('REVOKE ALL ON public.%I FROM auth_app', part);
        horizon := horizon + interval '1 month';
    END LOOP;
    RETURN horizon;
END
$$;

REVOKE ALL ON FUNCTION audit_ensure_partitions(integer) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION audit_ensure_partitions(integer) TO auth_app;
