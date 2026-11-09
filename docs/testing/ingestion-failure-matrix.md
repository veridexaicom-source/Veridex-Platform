# Ingestion Service Failure-Injection Matrix (D7)

| Field | Value |
| --- | --- |
| Deliverable | D7 of the Enterprise Ingestion Service plan; evidence for EG6 |
| Proof class | static (review) |
| Status | `APPROVED`: the v0.15 amendment was approved by Daniel Gessel (`gesseld`) on 2026-10-26, by typed message naming pull request 754 and `bb287248906aae71042456d79eec42fb5d1c53fc` (https://github.com/veridexaicom-source/Veridex-Platform/pull/754#issuecomment-6406046552) (W14, W15, F-63 to F-65, F-68). The earlier text was approved by Daniel Gessel (`gesseld`) on 2026-10-02, by explicit reply "Approve D1, D4, D7 and D8". Convergence bounds are the D6 state-age thresholds, confirmed as provisional on 2026-10-03. |
| Depends on | D1 architecture, D4 threat model |
| Used by | D72 chaos and failure-injection harness; the gates named in each row |
| Evidence label | Design analysis. No injection has run; every row is a test to be built. |

## How to read this

EG6 asks that every external-call and transaction boundary has a durable
outcome and an owner, with no unowned failure. This matrix lists each boundary,
the faults to inject at it, the durable state that must result, what the caller
sees, who recovers, and the gate that proves it.

In the "Caller sees" column, "Pending" means what an authorized caller sees.
Everyone else gets the not-found response (invariant 17).

Convergence bounds are the D6 state-age thresholds, confirmed as provisional on
2026-10-03 and re-baselined at EG43. Alerts come from D66. The rows below say
what must converge; D6 says how fast.

## Boundaries

| ID | External call or transaction |
| --- | --- |
| W1 | Client to admission API (upload stream) |
| W2 | Admission API to the object store (raw write) |
| W3 | Scanner worker to the object store (read retained bytes) |
| W4 | Scanner worker to the scan engines (ClamAV and the YARA runner, D108) |
| W5 | Promotion worker to File Manager |
| W6 | Service to the Auth Service (claims, token mint, revocation feed) |
| W7 | Service to Temporal (workflow start) |
| W8 | Outbox relay to NATS JetStream |
| W9 | Consumers to NATS (delivery, DLQ, replay) |
| W10 | Service to Redis (limits, circuit state) |
| W11 | Scanner to the signature mirror |
| W12 | Operator or agent to the service (break-glass, rescan) |
| W13 | Backup and restore (database, object store) |
| W14 | Hook-based upload server to the service (hook delivery, D112) |
| W15 | Service to the allowlist journal bucket (journal write, D107) |
| TX1 | Admission: document row, label history, custody, and outbox event |
| TX2 | State transition with its outbox and custody records |
| TX3 | Promotion: trusted registration with the `document.uploaded.v1` event |
| TX4 | Label change and the cross-level object move |
| TX5 | Session or batch finalization |
| TX6 | Reconciler action |
| TX7 | Retention deletion and post-promotion raw deletion, with the custody record |
| TX8 | Relay marks an outbox row delivered |
| TX9 | Raw-to-quarantine object move with the state transition |

## Kill points

Each kill point is a named injection point in the D72 harness. A run kills the
process at that exact point, restarts it, and checks the pass criteria.

| ID | Kill point | Boundary |
| --- | --- | --- |
| K1 | After the first byte, before the raw object commits | W1, W2 |
| K2 | After the raw object commits, before the database transaction | W2, TX1 |
| K3 | Inside the transaction, between the document insert and the outbox insert | TX1 |
| K4 | After the database commit, before the response | TX1 |
| K5 | After the scan verdict, before the state transition commits | W4, TX2 |
| K6 | After the trusted object is written, before registration commits | W5, TX3 |
| K7 | After registration commits, before the relay publishes | TX3, W8 |
| K8 | After the event is published, before it is marked delivered | W8, TX8 |
| K9 | After the workflow starts, before the start is recorded | W7 |
| K10 | In the middle of a level move | TX4 |
| K11 | In the middle of a retention deletion | TX7 |
| K12 | After the object is copied to the quarantine zone, before the transition commits | W4, TX9 |
| K13 | A database restore to an earlier point while newer acknowledged objects exist | W13, TX7 |

Pass criteria for every kill point: zero acknowledged documents lost, zero
duplicate document identities, zero `document.uploaded.v1` events before
trusted registration, and every non-terminal record back on a bounded path.

## Matrix

### Admission

| ID | Boundary | Fault injected | Durable state after | Caller sees | Recovery owner | Gate |
| --- | --- | --- | --- | --- | --- | --- |
| F-01 | W1 | Client disconnects mid-stream (K1) | No admission; multipart aborted | Connection failure | Client; orphan cleanup (D25, D61) | EG16, EG18 |
| F-02 | W2 | Object store refuses or times out on the raw write | No admission | 503 with Retry-After | Client retry | EG16 |
| F-03 | W2, TX1 | Process killed after the raw write, before the database commit (K2) | Orphan raw version | Retryable failure | Admission reconciler (D25) | EG16, EG18 |
| F-04 | TX1 | Process killed after commit, before the response (K4) | Admitted | Same-key retry returns the same document | API idempotency (D22) | EG16 |
| F-05 | TX1 | Database unavailable at admission | No admission; orphan raw if already written | 503 with Retry-After | Client; reconciler | EG16 |
| F-06 | TX1 | Crash between the document insert and the outbox insert (K3) | Neither row exists | Retryable failure | Client; orphan reconciler (D25) | EG10 |
| F-07 | W1 | Client checksum differs from the server checksum | No admission; raw removed | 4xx problem response | API | EG16 |
| F-08 | W6 | Auth claims unavailable or stale | No admission | 503, retryable (fail closed) | Client | EG12, EG64 |
| F-09 | W6 | Service-token mint fails | Call not made | Fail closed, retryable; no fallback to the caller's token | Caller | EG12 |
| F-10 | W2 | Raw capacity or tenant quota exhausted | No admission | 429 or 503 with Retry-After | Capacity owner | EG17 |
| F-11 | W10 | Redis unavailable | Database ceiling still holds; circuit fails closed | Bounded degradation | Platform | EG17 |

### Scanning and quarantine

| ID | Boundary | Fault injected | Durable state after | Caller sees | Recovery owner | Gate |
| --- | --- | --- | --- | --- | --- | --- |
| F-12 | W4 | ClamAV unavailable | `RETRY_WAIT` | Pending | Scanner worker (backoff, circuit probe) | EG24 |
| F-13 | W4 | ClamAV returns an error or unknown reply | `RETRY_WAIT`, never recorded as malware | Pending | Scanner worker | EG23 |
| F-14 | W4 | ClamAV times out | `RETRY_WAIT` | Pending | Scanner worker | EG23 |
| F-15 | W11 | Signatures stale | `RETRY_WAIT`; no clean verdict | Pending | Scanner worker | EG24 |
| F-16 | W4 | Scanner worker killed mid-scan | Lease expires; back to `SCAN_PENDING` (`RESCAN_PENDING` for a rescan) | Pending | Scanner worker | EG24, EG44 |
| F-17 | W4, TX2 | Crash after the verdict, before the transition commits (K5) | Prior state kept; rescan from retained bytes | Pending | Scanner worker | EG24 |
| F-18 | W4 | Malware found | `QUARANTINED`; custody recorded | Safe rejection | Security workflow | EG23, EG69 |
| F-19 | W4 | Archive limit exceeded or bomb detected | `REJECTED`; resources stay bounded | Rejection | Scanner worker | EG22 |
| F-20 | W4 | Inspection library panics | `retry_wait`, then `reconciliation_required` after exhaustion; never clean | Pending | Scanner worker | EG22 |
| F-21 | W4 | Retries exhausted | `reconciliation_required`; bytes retained, access denied, operator paged; never deleted or promoted | Pending | Operator | EG24 |
| F-22 | W3, W12 | Rescan requested but the retained bytes are missing | `reconciliation_required`; never marked verified; operator paged | Pending | Operator | EG25 |
| F-23 | W4, W12 | Scanner down during a rescan | `RESCAN_PENDING` with `retry_wait`; the document stays quarantined | Unchanged | Scanner worker | EG25 |
| F-24 | W12 | Unauthorized read of quarantined bytes | Denied; access logged | Same as not found | Security | EG26 |
| F-58 | W4, TX9 | Crash after the object is copied to the quarantine zone, before the transition commits (K12) | Object present in the quarantine zone; state unchanged; reconciler completes the transition | Pending | Reconciler | EG26, EG72 |
| F-65 | W4, W11 | An engine loads zero rules or a ruleset whose digest does not verify | `retry_wait`, then `reconciliation_required`; never clean; alert | Pending | Scanner worker; operator | EG24, EG75 |

### Promotion, events, and workflow

| ID | Boundary | Fault injected | Durable state after | Caller sees | Recovery owner | Gate |
| --- | --- | --- | --- | --- | --- | --- |
| F-25 | W5 | Promotion call times out, outcome unknown | `RECONCILIATION_REQUIRED` | Pending | Promotion reconciler (query registry and object) | EG28 |
| F-26 | W5 | File Manager rejects the promotion | `RETRY_WAIT`, then operator | Pending | Promotion worker | EG28 |
| F-27 | W5, TX3 | Crash after the trusted object is written, before registration (K6) | Orphan trusted object | Pending | Promotion reconciler (match by checksum) | EG28, EG29 |
| F-28 | TX3, W8 | Crash after registration, before the relay publishes (K7) | Registered; event unsent in the outbox | No loss | Relay | EG29, EG32 |
| F-29 | W5 | Duplicate promotion request | One trusted object, one registration | Same result | Promotion worker | EG28 |
| F-30 | W7 | Temporal unavailable at start | `PROMOTED`, no workflow ID | Pending processing | Restart sweep (D48) | EG30 |
| F-31 | W7 | Duplicate workflow start (K9) | One workflow under the deterministic ID | Same result | Starter | EG30 |
| F-32 | W9 | The completion event never arrives | Stays `PROCESSING`; moves to `PROCESSING_FAILED` after the D6 threshold; never inferred `AVAILABLE` | Pending | Workflow owner; restart sweep | EG68 |
| F-33 | W8 | NATS or the relay is unavailable | Committed unsent events | No loss | Relay (backoff, then DLQ) | EG32 |
| F-34 | W9 | Poison event | Dead-letter queue; replay is safe | No effect | Operator | EG32 |
| F-35 | W9 | Duplicate or reordered delivery | Idempotent effect | No effect | Consumer | EG32 |
| F-36 | W8, TX8 | Relay crashes after publish, before marking delivered (K8) | Event published twice | No duplicate effect | Consumer idempotency | EG32 |
| F-56 | W7 | Restart sweep after recovery dispatches a Restricted or higher document to a consumer that does not enforce its label | `dispatch_held` blocks dispatch until the consumer is proven (D103) | Pending | Dispatcher | EG67 |
| F-57 | W7 | Workflow fails terminally | `PROCESSING_FAILED`; bounded automated restart; then access denied and operator paged | Pending | Starter; operator | EG68 |

### Labels and access

| ID | Boundary | Fault injected | Durable state after | Caller sees | Recovery owner | Gate |
| --- | --- | --- | --- | --- | --- | --- |
| F-37 | W6 | Revocation feed lags or is down | Claims older than the lag are refused; revocation applies on the next read | Denied as not found | Auth Service | EG64 |
| F-38 | TX4 | Level move interrupted (K10) | `label_move_pending`; the stricter label applies; content reads denied | Pending to authorized callers; not found to others | Reconciler | EG65 |
| F-39 | TX4, TX6 | Label store and object location disagree | `reconciliation_required`; the stricter label applies; access denied | Pending to authorized callers; not found to others | Reconciler | EG65 |
| F-40 | TX4 | Downgrade approval abandoned | Label unchanged; request expires | Unchanged | Owner and approver | EG64 |
| F-41 | W12 | Break-glass window expires mid-read | Access ends at expiry; custody recorded | Denied | Security | EG66 |

### Sessions and bulk

| ID | Boundary | Fault injected | Durable state after | Caller sees | Recovery owner | Gate |
| --- | --- | --- | --- | --- | --- | --- |
| F-42 | TX5 | Concurrent chunks across replicas | One ordered byte sequence | Structured conflict on the loser | Session store | EG36 |
| F-43 | TX5 | Duplicate finalization or lost response | One document | Same document | API | EG37 |
| F-44 | TX5 | Stale client offset | Server offset wins | Machine-readable conflict | API | EG35 |
| F-45 | TX5, TX6 | Expiry races a late finalization | `FINALIZING` cannot expire; one compare-and-set on the session row lets finalize or expire win | Consistent outcome | Expiry workflow | EG39 |
| F-46 | TX5 | Bulk batch fails partway | Per-file results; no hidden partial failure | Per-file status | API | EG38 |
| F-64 | W14, TX5 | The upload server's `post-finish` hook is lost or forged | Lost: the reconciler finalizes from the session row, exactly once; forged: rejected, since the hook is a trigger only and every request is authorized against the session row | One document | Reconciler | EG37 |

### Platform and recovery

| ID | Boundary | Fault injected | Durable state after | Caller sees | Recovery owner | Gate |
| --- | --- | --- | --- | --- | --- | --- |
| F-47 | all | Pod or node loss | Durable state intact; leases expire | Retry or poll | Kubernetes and workers | EG44 |
| F-48 | TX1, TX2 | Database failover mid-transaction | Transaction rolled back; retry is idempotent | Retryable | Client; workers | EG10, EG44 |
| F-49 | W2, W3 | Object store partial outage | Admission fails closed; scans retry | 503 or pending | Platform | EG44 |
| F-50 | W13, TX7 | Database restored behind the object store (K13) | Orphan deletion and raw-retention deletion disabled; unmatched objects held; rows rebuilt from object metadata, outbox, and events | Pending | Reconciler; operator disposes of leftovers | EG18, EG71 |
| F-51 | W13 | Restore resurrects data that was erased or expired | Erasure and retention re-applied; tombstones kept | None | Operator | EG71 |
| F-52 | W13 | Key lost or rotation fails | Documented loss and recovery procedure (D70) | Admission off for the level | Operator | EG46 |
| F-53 | TX7 | Crash mid-deletion (K11) | `deleting` flag set; deletion resumes; never removes the only copy | None | Reconciler | EG71 |
| F-54 | TX7 | Legal hold set during a deletion | Hold wins; deletion checks it in the same transaction | None | Operator | EG71 |
| F-55 | all | Rollout during in-flight work | Compatible mixed-version state | Status preserved | Rollback operator | EG53 |
| F-63 | W13 | Database restored while allowlist entries and revocations exist | Entries and every revocation rebuilt from the journal; every entry suspended until its creator re-confirms it; journal unreadable: no entry honoured | None | Reconciler; `scan-exception-approver` | EG71 |
| F-68 | W15 | Journal write fails or times out on an allowlist create or revoke | Create: not acknowledged and not in effect until the journal write succeeds; revoke: the entry is suspended in the database at once (fail closed), and the revoke is acknowledged after the journal write | Retryable failure | Service | EG74 |

## Coverage

### Every boundary has a row

| Boundary | Rows |
| --- | --- |
| W1 | F-01, F-07 |
| W2 | F-02, F-03, F-10, F-49 |
| W3 | F-22, F-49 |
| W4 | F-12 to F-14, F-16 to F-21, F-23, F-58, F-65 |
| W5 | F-25 to F-27, F-29 |
| W6 | F-08, F-09, F-37 |
| W7 | F-30, F-31, F-56, F-57 |
| W8 | F-28, F-33, F-36 |
| W9 | F-32, F-34, F-35 |
| W10 | F-11 |
| W11 | F-15, F-65 |
| W12 | F-22 to F-24, F-41 |
| W13 | F-50 to F-52, F-63 |
| W14 | F-64 |
| W15 | F-68 |
| TX1 | F-03 to F-06, F-48 |
| TX2 | F-17, F-48 |
| TX3 | F-27, F-28 |
| TX4 | F-38 to F-40 |
| TX5 | F-42 to F-46, F-64 |
| TX6 | F-39, F-45 |
| TX7 | F-50, F-53, F-54 |
| TX8 | F-36 |
| TX9 | F-58 |

### The plan's failure table is covered

| Plan failure | Rows |
| --- | --- |
| Client disconnect before raw commit | F-01 |
| Raw commit succeeds, database commit fails | F-03 |
| Database commits, response lost | F-04 |
| Scanner unavailable | F-12 |
| Scanner unknown or error response | F-13 |
| Malware found | F-18 |
| Auth claims unavailable or stale | F-08 |
| Clearance or department revoked mid-session | F-37 |
| Downgrade approval pending or abandoned | F-40 |
| Level change interrupted | F-38 |
| Label store and object location disagree | F-39 |
| Promotion response ambiguous | F-25 |
| Workflow start fails | F-30 |
| Outbox or NATS unavailable | F-33 |
| Pod or node loss | F-47 |
| Raw capacity exhausted | F-10 |
| Rollback during in-flight work | F-55 |

### Threats from D4 with a failure row

A1 to A3 and A7 are covered by the database and tenant tests (EG9), which are
not failure injections. These D4 threats have injection rows: C8 (F-13, F-14),
C9 (F-15), C11 (F-17, F-27), C12 (F-22, F-23), S2 (F-09), E3 (F-31, F-35),
F1 to F3 (F-02, F-10), F6 (F-45), F9 (F-11), H1 to H4 (F-50, F-51), H5 and H6
(F-55), H8 (F-54), B8 (F-37), B11 (F-38), C17 (F-63, F-68), C18 (F-65), and
A10 (F-64).

## Owners

Every row names a recovery owner. The owner types are: the client, the API, a
named worker (scanner, promotion, relay, expiry), a reconciler, the Auth
Service, Kubernetes, or the operator. The operator today is Daniel Gessel. A
row that ends with the operator needs an alert from D66, because no automation
will notice it.

When automation is exhausted the default is always the same: retain the bytes,
deny access, and page the operator. Never delete and never promote.

## Open items

- Rows that end with the operator (F-21, F-22, F-34, F-50, F-51, F-52, F-54, F-57)
  need an alert (D66) and a runbook (D54, D64, D71) before Phase IS-6.
- Timing and size side-channel injection belongs to the D104 access suite, not
  this matrix.
- Rows F-59 to F-62, F-66 and F-67, kill points K14 and K15, and boundary TX10 are
  reserved for the retro-rescan plan.

## Review history

- 2026-10-02: advisory LLM review by a fresh-context general-purpose subagent
  (Sonnet 5.5), kept as evidence and not an approval. It reported 15 findings
  against D1, D4, D7, and D8. Daniel Gessel approved the recommended fixes the
  same day. This revision applies them. The document stayed `PROPOSED` until
  Daniel Gessel approved it on 2026-10-02 (see Status).
- 2026-10-25: v0.15 build step adds boundaries W14 and W15 and rows F-63 to
  F-65, as approved in plan v0.15 (pull request 752), and F-68 for the journal
  write boundary. It went back to `PROPOSED` until the owner approved this
  amendment on 2026-10-26 (see Status).
