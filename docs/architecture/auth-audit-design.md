# auth-service audit log design

Status: **capture and chaining delivered in code** (migration 037, 2026-09-28);
independent anchoring and retention are the next two changes (sections 5
and 6). Nothing here is deployed until an image PR bumps the auth-service
digest.

The audit log must hold every security-relevant action, be tamper-evident,
survive crashes, keep each tenant's records to that tenant, and stay
verifiable for its whole retention. This document is the one place that
says how.

## 1. Capture

- `AuditService.Log` writes each entry to `audit_intake` before returning.
  The row is in PostgreSQL, so a crash, OOM kill or restart afterwards
  cannot lose it. The write is detached from the request context, so a
  client disconnect cannot cancel it.
- If that insert fails, the entry is held in process memory until the next
  flush. This is counted (`auth_audit_intake_fallback_total`,
  `auth_audit_buffered_entries`) and alerted on (`AuditCaptureDegraded`),
  because a crash then would lose it. The in-memory backlog is capped at
  10,000 entries. Past the cap, entries are dropped, counted
  (`auth_audit_dropped_total`) and paged P0 (`AuditEntriesDropped`).
- `LogSync` (gate signals, impersonation) returns only once its entry is in
  the hash chain. Its intake row carries `sync = true`:
  - only that call ever chains it, by id, in its own chain transaction;
  - if the call fails, the caller is told so and the row is never chained;
    the chainer deletes sync rows older than 10 minutes;
  - the outcome comes from the chain transaction's commit, not from a
    later read, so "success" always means committed.

## 2. Chaining

- One global SHA-256 hash chain with an HMAC per row. `audit_chain_head`
  holds the tail and is locked (`FOR UPDATE`) by every chain transaction,
  so replicas cannot fork the chain.
- A chain transaction (`AuditStore.ChainIntake`) takes held entries and up
  to 500 unflagged intake rows in arrival order (`DELETE … RETURNING`),
  chains them, inserts them into `audit_logs` and advances the head,
  atomically. A failed transaction puts everything back.
- Hashes are computed from the values read back out of `audit_intake`,
  which are the values verification later reads out of `audit_logs`.
- Writes are platform-scoped: the batch holds every tenant's rows (RLS
  design, phase 3b).

## 3. Storage and tenant isolation

- `audit_logs` is append-only (trigger, migration 015), partitioned by
  month, and tenant-scoped under RLS. A tenant reads its own rows; platform
  reads use platform scope. The runtime role has no privilege on any
  partition directly.
- `audit_ensure_partitions(months)` (migration 037, owner-run) keeps
  partitions 3 months ahead. The service calls it hourly, and it creates a
  partition only when a month is missing. Before this, partitions ended at
  2028-01-01; after that, rows would have piled into `audit_logs_default`,
  where no partition for their range could be created.
  `AuditPartitionHorizonShort` alerts at under 60 days.

## 4. Verification today

- `audit-chain-verify` (CronJob, hourly) re-verifies the last 48 hours
  through `/internal/v1/audit/verify-chain`. A failure, or a check that
  stops running, pages P0 (`AuditChainVerificationFailing`,
  `AuditChainVerificationStale`).
- Chaining health: `AuditChainingStalled` (oldest intake row over 10
  minutes) and `AuditChainerStale` (no chain commit for 10 minutes).

## 5. Next: independent anchoring and full-history verification

Planned. The chain is tamper-evident only to someone without both the HMAC
key and the database owner role. Hourly signed checkpoints of the chain head
will be copied to the Object-Locked `veridex-audit-worm` bucket, and a daily
job will verify the whole chain and every anchor against it. Needs the
bucket and its keys.

## 6. Next: retention

Planned. 13 months online, then each closed monthly partition is archived
to `veridex-audit-worm` (7-year Object Lock), verified, and only then
dropped. Needs the bucket, and its Compliance-mode lock only after a
recorded approval (Initial Stages Plan, Gate 19).

## Rollback

- Migration 037 cannot be undone by reverting the image (the same rule as
  RLS phase 3b; see that design's Rollback section). Roll forward with a
  migration whose body is `037_audit_intake.down.sql`.
- That down file refuses while `audit_intake` holds unchained entries, so a
  rollback cannot destroy audit records. Sync rows do not count: their
  callers were told they failed.
