# Ingestion Service Architecture

| Field | Value |
| --- | --- |
| Status | `PROPOSED` |
| Deliverable | D1 of the Enterprise Ingestion Service plan |
| Source | Moved verbatim from plan Sections 8.1 and 8.2 |

### 8.1 Architecture and Ownership

```text
Authenticated client
    -> admission API
    -> immutable raw-zone object
    -> document/upload row + ingestion.admitted.v1 outbox event
    -> 202 Accepted

Scanner/validator worker
    -> content inspection + ClamAV
    -> verdict evidence
    -> quarantine OR trusted promotion

Trusted promotion
    -> File Manager registration
    -> document.uploaded.v1 outbox event
    -> deterministic ProcessDocument Temporal workflow

Outbox relay
    -> NATS JetStream
    -> idempotent consumers / retry / DLQ / replay
```

The ingestion service owns admission identity, validation policy, verdicts, and
dispatch. File Manager owns trusted object registration and document access.
Client Sync owns chunk/session assembly. Temporal workers own long-running
processing and scheduled cleanup. Data Consistency owns the single outbox relay
unless a recorded decision assigns per-service relays.

### 8.2 State and Data Model

Required lifecycle:

```text
RECEIVED -> RAW_STORED -> SCAN_PENDING -> SCANNING
SCANNING -> QUARANTINED | REJECTED | PROMOTION_PENDING
QUARANTINED -> SCAN_PENDING        (authorized rescan, new verdict)
QUARANTINED -> QUARANTINED_FINAL   (recorded disposition or retention expiry)
PROMOTION_PENDING -> PROMOTED -> PROCESSING -> AVAILABLE

Retry states: RETRY_WAIT, RECONCILIATION_REQUIRED
  Entered from any non-terminal state; every return path is bounded.
Terminal states: REJECTED, QUARANTINED_FINAL, AVAILABLE, DELETED
  DELETED is reachable only from a terminal state under the D6 retention rule.

Upload session: OPEN -> FINALIZING -> FINALIZED | EXPIRED | ABORTED
```

- Malware found enters `QUARANTINED`. `QUARANTINED_FINAL` means a disposition
  was recorded and no further rescan occurs without a recorded operator override.
- A clean rescan of a quarantined object returns it to `PROMOTION_PENDING` only
  with a recorded, authorized disposition. A rescan alone never promotes.
- `PROCESSING` means the workflow start is confirmed. `AVAILABLE` is set only
  on the versioned completion event from the ProcessDocument workflow owner
  (contract in D5). The ingestion service never infers it.

State transitions are database-enforced, tenant-scoped, versioned, and paired
with atomic outbox/custody records. Raw and trusted object identities include
immutable object versions and SHA-256 checksums.
