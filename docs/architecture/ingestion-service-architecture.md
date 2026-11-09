# Ingestion Service Architecture

| Field | Value |
| --- | --- |
| Status | `APPROVED`: the v0.15 amendment was approved by Daniel Gessel (`gesseld`) on 2026-10-26, by typed message naming pull request 754 and `bb287248906aae71042456d79eec42fb5d1c53fc` (https://github.com/veridexaicom-source/Veridex-Platform/pull/754#issuecomment-6406046552) (release rule and appeal). The earlier text was approved by Daniel Gessel (`gesseld`) on 2026-10-02, by explicit reply "Approve D1, D4, D7 and D8". The advisory review in Review history is evidence, not the approval. |
| Deliverable | D1 of the Enterprise Ingestion Service plan |
| Source | Originally moved from plan Sections 8.1 and 8.2; maintained here |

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
processing and scheduled cleanup. Each publishing service runs its own outbox relay as shared library code and
publishes only its own event types. This was approved for ingestion on
2026-10-02, following the unit 54 recommendation in the Temporal and NATS
worker scope. There is no generic relay, and each relay reads only its own
service's outbox, so two relays never own the same rows.

Each raw object carries immutable metadata written with it: tenant, document
ID, upload ID, checksum, and level. That lets a restore rebuild the record of
an acknowledged object whose database row was lost (see the restore rule).

### 8.2 State and Data Model

Required lifecycle. Each document has one primary state:

```text
RAW_STORED -> SCAN_PENDING -> SCANNING
SCANNING -> QUARANTINED | REJECTED | PROMOTION_PENDING
QUARANTINED -> RESCAN_PENDING -> RESCANNING -> QUARANTINED   (always returns here)
QUARANTINED -> PROMOTION_PENDING     (only by a recorded disposition)
QUARANTINED -> QUARANTINED_FINAL     (recorded disposition or retention expiry)
PROMOTION_PENDING -> PROMOTED -> PROCESSING -> AVAILABLE | PROCESSING_FAILED
PROCESSING_FAILED -> PROCESSING      (bounded automated restart)

Terminal states: REJECTED, QUARANTINED_FINAL, AVAILABLE, DELETED
  DELETED is reachable only from a terminal state under the D6 retention rule.
  PROCESSING_FAILED is not terminal and is never silently abandoned.

Upload session: OPEN -> FINALIZING -> FINALIZED | EXPIRED | ABORTED
```

`RECEIVED` is not a persisted state. The first durable state is `RAW_STORED`,
written in the admission transaction.

**Overlay flags.** These can be set on a document in any state, including a
terminal one. A flag never changes the primary state by itself.

| Flag | Meaning |
| --- | --- |
| `retry_wait` | A call failed and will be retried with bounded backoff |
| `reconciliation_required` | Automation could not settle an outcome |
| `label_move_pending` | A level change is moving the object between zones |
| `deleting` | A retention or erasure deletion has started |
| `dispatch_held` | Dispatch waits until every consumer that must enforce the label is proven to (D103) |

While `label_move_pending`, `deleting`, or `reconciliation_required` is set,
content reads are denied and the stricter label applies. An authorized caller
sees "pending"; anyone else gets the not-found response (invariant 17). The
names `RETRY_WAIT` and `RECONCILIATION_REQUIRED` in other documents mean the
`retry_wait` and `reconciliation_required` flags.

**Rules.**

- Malware found enters `QUARANTINED`. A policy rejection enters `REJECTED`. The
  bytes of both are moved to the quarantine zone, and the state changes in the
  same transaction that records the move. A crash between the copy and the
  commit leaves the bytes in the quarantine zone and the state unchanged; the
  reconciler finishes the transition. Raw-zone credentials belong only to the
  admission writer and the scanner, promotion, and reconciler workers, never to
  an ordinary read path.
- A rescan only records a new verdict and returns the document to
  `QUARANTINED`. A clean verdict never promotes. Promotion from `QUARANTINED`
  needs a recorded disposition that cites the clean verdict and is made by an
  approver who is not the uploader. While the sole-operator exception lasts that
  approver is Daniel Gessel, with an alert.
- **False-positive release (owner decision OD-4a, D107).** A named-signature
  false positive can never produce a clean verdict, so it may instead be
  released by a disposition that (a) cites a verdict made at the current engine
  and ruleset versions (the D39 rescan runs first if the latest verdict is
  older), (b) cites every detection in that verdict, each with the reason
  "false positive", and (c) is made by a holder of the `scan-exception-approver`
  role, issued by the Auth Service, who is not an agent and not the uploader, with
  the level's clearance from Confidential up. The verdict must have been made
  with all-match scanning on (D111). It is refused if any detection is a
  `Heuristics.*` name, a Go inspection rejection, or not a named signature. At
  Public and Internal only, allowlist entries may serve as that disposition by
  reference (OD-4b), and only when every detection of the current verdict is
  matched by name by an unexpired, unrevoked entry for the same tenant, level
  and hash, at or above the entry's ruleset floor, and no matching entry was
  created by the uploader of this document (checked at the time of use). Above
  Internal every document needs its own disposition. In these rules the
  uploader is every principal in the upload's delegation chain (the subject
  and any actor), so a file an agent or service uploaded for a holder counts as
  the holder's upload.
- **Appeal (D107).** The uploader may file one appeal per document. It carries
  state only and suspends the retention move from `QUARANTINED` to
  `QUARANTINED_FINAL` until a disposition, for at most 90 days. At that limit the
  operator is paged and decides; the bytes are never deleted automatically while
  the appeal is open.
- `QUARANTINED_FINAL` means a disposition was recorded and no further rescan
  occurs without a recorded operator override.
- `PROCESSING` means the workflow start is confirmed. `AVAILABLE` is set only on
  the versioned completion event from the ProcessDocument workflow owner
  (contract in D5). The ingestion service never infers it.
- `PROCESSING_FAILED` is entered when the workflow fails terminally or
  `PROCESSING` outlasts the D6 threshold (1 hour, provisional). Automation
  restarts the workflow a bounded number of times. After that the document stays
  `PROCESSING_FAILED`, access is denied, and the operator is paged.
- Every return path from `retry_wait` and `reconciliation_required` is bounded
  by the D6 state-age thresholds. When automation is exhausted the default is
  always the same: retain the bytes, deny access, page. Never delete and never
  promote.
- `FINALIZING` cannot expire. One compare-and-set transition on the session row
  decides between finalize and expire, and the loser fails. Expiry never deletes
  the bytes of a session whose finalize transaction has begun.
- **Restore rule.** After any database restore, orphan deletion and raw-retention
  deletion stay disabled until reconciliation finishes. An object with no row is
  held, not deleted. The reconciler rebuilds its row from the object's metadata
  and from the outbox and event stream, and asks the operator to dispose of
  anything it cannot match. Deletion resumes only by a recorded operator action.

State transitions are database-enforced, tenant-scoped, versioned, and paired
with atomic outbox/custody records. Raw and trusted object identities include
immutable object versions and SHA-256 checksums.

## Review history

- 2026-10-02: advisory LLM review by a fresh-context general-purpose subagent
  (Sonnet 5.5), kept as evidence and not an approval. It reported 15 findings
  against D1, D4, D7, and D8. Daniel Gessel approved the recommended fixes the
  same day. This revision applies them. The document stayed `PROPOSED` until
  Daniel Gessel approved it on 2026-10-02 (see Status).
- 2026-10-25: v0.15 build step adds the false-positive release and the appeal,
  as approved in plan v0.15 (pull request 752; owner decisions OD-4a and OD-4b).
  It went back to `PROPOSED` until the owner approved this amendment on
  2026-10-26 (see Status).
