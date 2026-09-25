-- Root cause (found via CI on PR #193's concurrent-writer test, 2026-07-19):
-- the audit hash-chain writer used to find "the current tail" by querying
-- audit_logs itself (ORDER BY created_at DESC, id DESC LIMIT 1). Under real
-- concurrent writers, created_at (microsecond-truncated before hashing --
-- see AuditService.enqueue) collides often enough that the id DESC tiebreak
-- -- a random UUID carrying no information about write order -- could pick
-- the wrong row as "latest". A Postgres advisory lock correctly serialized
-- the writers, but the ambiguous tail lookup running inside that lock could
-- still hand two different transactions the same (wrong) tail, producing a
-- genuine forked chain: two rows both chaining onto the same prev_hash.
--
-- Fix: stop inferring the tail by querying audit_logs at all. Track it
-- explicitly in a one-row control table, locked via SELECT ... FOR UPDATE
-- (transaction-scoped, released automatically on commit/rollback/connection
-- loss -- the same semantics AuditStore.WithChainLock previously got from
-- pg_advisory_xact_lock, but now the lock and the tail value are the same
-- object, so there's nothing left to be ambiguous about). This is also O(1)
-- regardless of audit_logs table size, unlike a query that has to rank rows
-- in a growing, indefinitely-retained partitioned table.
CREATE TABLE audit_chain_head (
    id BOOLEAN PRIMARY KEY DEFAULT true CHECK (id),
    current_hash TEXT NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Seed with the same best-effort heuristic AuditService used to bootstrap
-- s.prevHash at every pod startup (removed as part of this fix) -- a
-- one-time read, not a per-row backfill, so the known ambiguity-under-ties
-- risk is bounded to picking the wrong seed on this single row rather than
-- corrupting ordering across the whole historical table. Worst case if this
-- picks a "wrong" tail: the next write starts what looks like a fresh
-- restart-continuity segment, the same well-understood, self-healing
-- failure mode already documented for the 2026-07-17 incident -- not a
-- fork, not data loss.
INSERT INTO audit_chain_head (id, current_hash)
SELECT true, COALESCE(
    (SELECT current_hash FROM audit_logs ORDER BY created_at DESC, id DESC LIMIT 1),
    ''
);
