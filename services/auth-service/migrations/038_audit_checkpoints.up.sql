-- 038: independent anchoring and full-history verification of the audit
-- hash chain.
--
-- The chain is tamper-evident only to someone without the HMAC key and the
-- database owner role: with both, the whole chain can be rebuilt consistent.
-- Checkpoints fix that. Each is the chain head (hash and row count) at a
-- moment, taken under the chain lock, linked to the previous checkpoint and
-- HMAC-signed; the audit-worm-anchor CronJob copies each one to the
-- Object-Locked veridex-audit-worm bucket, which no cluster identity can
-- alter or delete. Verification then checks that every anchored head is
-- still in the chain: a chain rebuilt after an anchor was taken loses it.
--
-- 1. audit_checkpoints: platform-only; written only by the service under the
--    chain lock. uploaded_at is set once the anchor job confirmed the WORM
--    copy (AuditCheckpointNotAnchored alerts when it lags).
--
-- 2. audit_chain_baseline: full-history verification requires one root, no
--    fork and every hash valid. History written before the 2026-07-19
--    multi-writer fix can hold forks, and the chain's first row points at a
--    genesis value. Rather than fail forever, or silently skip history,
--    this migration records the anomalies present when it runs -- dangling
--    parents (roots) and forked parents -- and verification tolerates exactly
--    those and nothing new. The rows are evidence: review them after deploy
--    (docs/evidence), because anything tampered with before this migration is
--    recorded here, not detected. auth_app can read the baseline, never write.

CREATE TABLE audit_checkpoints (
    seq            BIGSERIAL   PRIMARY KEY,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    head_hash      TEXT        NOT NULL,
    row_count      BIGINT      NOT NULL,
    prev_checkpoint_hash TEXT  NOT NULL,
    checkpoint_hash TEXT       NOT NULL UNIQUE,
    hmac_signature TEXT        NOT NULL,
    uploaded_at    TIMESTAMPTZ
);
REVOKE DELETE ON audit_checkpoints FROM auth_app;
CREATE POLICY platform_scope ON audit_checkpoints
    USING (current_setting('app.platform_scope', true) = 'all')
    WITH CHECK (current_setting('app.platform_scope', true) = 'all');
ALTER TABLE audit_checkpoints ENABLE ROW LEVEL SECURITY, FORCE ROW LEVEL SECURITY;
COMMENT ON TABLE audit_checkpoints IS
    'rls-platform-only: signed chain-head checkpoints, anchored to the WORM bucket; written under the chain lock only (migration 038).';

CREATE TABLE audit_chain_baseline (
    -- root: a parent no row has (the chain's start, or a pre-fix restart
    --   segment); fork: a parent shared by several rows (pre-fix fork);
    -- tip: a row no row points at, other than the chain head (the dead end
    --   of a pre-fix fork's losing branch) -- stored in prev_hash as that
    --   row's own hash;
    -- archived: a parent hash whose row was archived to WORM and dropped by
    --   retention (migration 039); surviving rows may point at it.
    kind       TEXT        NOT NULL CHECK (kind IN ('root', 'fork', 'tip', 'archived')),
    prev_hash  TEXT        NOT NULL,
    rows       BIGINT      NOT NULL,
    recorded_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (kind, prev_hash)
);
REVOKE INSERT, UPDATE, DELETE ON audit_chain_baseline FROM auth_app;
CREATE POLICY platform_scope ON audit_chain_baseline
    USING (current_setting('app.platform_scope', true) = 'all')
    WITH CHECK (current_setting('app.platform_scope', true) = 'all');
ALTER TABLE audit_chain_baseline ENABLE ROW LEVEL SECURITY, FORCE ROW LEVEL SECURITY;
COMMENT ON TABLE audit_chain_baseline IS
    'rls-platform-only: chain anomalies present when migration 038 ran, tolerated by full-history verification and kept as evidence (migration 038).';

-- The owner runs this under FORCE, so it needs platform scope to see rows.
SELECT set_config('app.platform_scope', 'all', true);

-- The chain head's row is found by hash on every verification.
CREATE INDEX IF NOT EXISTS idx_audit_current_hash ON audit_logs (current_hash);
CREATE INDEX IF NOT EXISTS idx_audit_prev_hash ON audit_logs (prev_hash);

INSERT INTO audit_chain_baseline (kind, prev_hash, rows)
SELECT 'root', a.prev_hash, count(*)
FROM audit_logs a
WHERE NOT EXISTS (SELECT 1 FROM audit_logs b WHERE b.current_hash = a.prev_hash)
GROUP BY a.prev_hash;

INSERT INTO audit_chain_baseline (kind, prev_hash, rows)
SELECT 'fork', prev_hash, count(*)
FROM audit_logs
GROUP BY prev_hash
HAVING count(*) > 1;

INSERT INTO audit_chain_baseline (kind, prev_hash, rows)
SELECT 'tip', a.current_hash, 1
FROM audit_logs a
WHERE NOT EXISTS (SELECT 1 FROM audit_logs b WHERE b.prev_hash = a.current_hash)
  AND a.current_hash <> (SELECT current_hash FROM audit_chain_head)
ON CONFLICT DO NOTHING;

-- The next row's parent is the chain head. On an empty table that is the
-- genesis value migration 016 seeded (''), which no row yet points at, so it
-- is recorded as the root the chain will start from.
INSERT INTO audit_chain_baseline (kind, prev_hash, rows)
SELECT 'root', h.current_hash, 0
FROM audit_chain_head h
WHERE NOT EXISTS (SELECT 1 FROM audit_logs WHERE current_hash = h.current_hash)
ON CONFLICT DO NOTHING;
