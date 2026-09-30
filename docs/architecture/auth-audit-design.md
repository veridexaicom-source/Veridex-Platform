# auth-service audit log design

Status: **capture, chaining and anchoring delivered in code** (migrations
037 and 038, 2026-09-28/29). Anchoring waits for the WORM bucket (section
5); retention is the next change (section 6). Nothing here is deployed
until an image PR bumps the auth-service digest.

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

## 5. Independent anchoring and full-history verification

Built (migration 038). The `veridex-audit-worm` bucket and its writer and
reader keys exist (created 2026-09-29 by `scripts/New-AuditWormBucket.ps1`;
evidence `docs/evidence/audit-worm/bucket-and-keys-20260929T122527Z.txt`).
**Running since 2026-09-29:** image 7970b0d (with `/app/auditworm`) is
deployed and both CronJobs are enabled. If either is suspended again,
`AuditAnchoringSuspended` (P2) fires after an hour.

**Why.** The chain is tamper-evident only to someone without both the HMAC
key and the database owner role. With both, the whole chain can be rebuilt,
consistent and correctly signed (`TestAuditAnchor_RebuiltChainWithTheKey…`
proves every internal check then passes). Only a copy the cluster cannot
alter catches that.

**Checkpoints.** `POST /internal/v1/audit/checkpoints` records the chain
head and row count under the chain lock, linked to the previous checkpoint
and HMAC-signed (`audit_checkpoints`).

**Anchoring** (`audit-worm-anchor`, hourly). Runs `auditworm anchor`, which:

- takes a checkpoint, then copies every checkpoint not yet confirmed to the
  bucket, named `<date>/<seq>-<hash>.json`;
- confirms each copy (Content-MD5 on upload, ETag on read-back), then
  records it as anchored. A failed upload stays pending and is retried on
  the next run (`AuditCheckpointNotAnchored`, P1, after 2h).

The writer key holds `listBuckets, listFiles, writeFiles` only. No object
gets its own retention: the bucket's default Object Lock applies.

**Full-history verification** (`audit-worm-verify`, daily). Runs
`auditworm verify`, which reads every anchor back with the reader key and
posts them to `/internal/v1/audit/verify-full`. That verifies the whole
chain, not a window:

1. every row's hash and HMAC recompute;
2. roots, forks and tips are exactly the recorded baseline. With those
   tolerated, one root, no fork and only the head childless mean a single
   unbroken chain over every row;
3. every anchor verifies (hash and HMAC), links to the anchor before it,
   matches the database's checkpoint of the same sequence, and its head is
   still in the chain;
4. every checkpoint recorded as anchored is among the anchors read back.

A failed or stale run pages P0 (`AuditWormVerificationFailing`,
`AuditWormVerificationStale`).

**The baseline, and its limit.** History written before the 2026-07-19
multi-writer fix can hold forks, and the chain starts at a genesis value.
Migration 038 records the roots, forks and tips present when it runs
(`audit_chain_baseline`), and verification tolerates exactly those and
nothing new. **Anything tampered with before migration 038 runs is recorded
there, not detected.** Review the baseline rows after deploy and file them
as evidence.

**Network.** The jobs reach auth-service on 8080 and B2 only at
`s3.us-east-005.backblazeb2.com:443`. Path-style S3 requests keep every
request on that one name. They hold no database credentials.

**What is proven, and where.** Request signing matches botocore
byte-for-byte. The jobs run end to end against the real handlers and an
in-process locked bucket. On B2 itself (2026-09-29): the jobs' own S3 client
uploads with Content-MD5, confirms the ETag, lists and reads back over
path-style requests; the bucket default (GOVERNANCE, 7 years) is applied to
both native and S3 uploads; the writer cannot write outside `auth-audit/`,
delete or remove a retention; the reader can only read. Not yet proven live:
the CronJobs themselves, which need the image.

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
