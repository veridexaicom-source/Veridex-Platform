# Ingestion plan v0.16 retro rescan: annex (design rules and gates)

| Field | Value |
| --- | --- |
| Belongs to | `plan-v0.16-retro-rescan.md` (same status, same commit, same approval) |
| Status | `DRAFT`, revision 1. Specifies rules for the build step; changes no approved record until the owner approves the amendments. |
| Labels | `ASSUMED` marks a number with no measurement behind it; each is owner decision OD-R1. |
| IDs | The IDs used here were reserved for this plan by plan v0.15 annex section 11: D106, D115, EG73, EG79, EG80 (new), invariant 21, threats C16 and C19 (C20 new), failure rows F-59, F-60, F-61, F-62, F-66, F-67, kill points K14 and K15, TX10. |

## 1. Hold lifecycle and propagation

1. `scan_hold` joins the overlay flags that deny content reads (architecture 8.2): authorized callers see "pending", everyone else gets the not-found response (invariant 17).
2. **Hold-class events** (`document.held.v1`, hold exit, `document.recalled.v1`; fields in section 5) carry a per-level sequence number. The sequence is assigned from a `hold_sequence` table of one row per level, with no tenant column, reachable only through a definer function by the hold service role, outside tenant RLS by an explicit policy. The counter increments in the same transaction as the hold and its outbox row. These events are rare, so the row lock costs nothing that matters.
3. **Freshness is proved against the producer's head, not against received events.** A contiguous watermark proves no event was missed; it cannot prove the newest event arrived. So:
   - The hold service writes a signed beacon per level, `{level, head sequence, timestamp}`, to the journal bucket every 30 seconds (`ASSUMED`), and serves the same value on a pull endpoint. Both are independent of NATS and the relay.
   - File Manager and every consumer that D103 requires to enforce labels read the beacon at least every 60 seconds and keep a watermark over contiguous sequence numbers.
   - A consumer's hold view is fresh only if its last successful beacon read is no older than the maximum revocation lag (5 minutes, the D6 value invariant 15 uses for claims), and either its watermark is at or above the beacon's head, or the head has been ahead of the watermark for no longer than the lag.
   - Otherwise the view is stale: the consumer refuses content reads and pages (fail closed). This covers NATS stopped, the relay stopped, a consumer stalled or deleted, a dead-lettered hold event (outbox decision O40), and a beacon that stops (writer down or blocked).
   - Failing closed couples content reads to the hold writer, which must be highly available. Owner decision OD-R2 may relax this for Public and Internal content.
   - One dead-lettered hold-class event stalls its level for every tenant until an operator repairs it. It is paged and fails closed (failure row F-62, the runbook, and owner decision OD-R3).
4. A consumer keeps the hold, or a permanent `recalled` marker, in its view until every registered consumer has acknowledged the withdrawal of derived artifacts. Invariant 19 is extended: derived artifacts inherit a hold and are suspended with it. Enforcement is part of D42 and D44.
5. **Exits, and only these:**
   - *Confirm.* A second rescan at the same engine and ruleset versions. A confirmed named-signature hit starts the recall of section 3.
   - *Disposition.* A recorded decision by a human who is not the uploader and not an agent, citing a verdict made at the current versions (or the false-positive rule of plan v0.15 annex section 2), clears the hold, with the sole-operator alert.
   - A clean rescan never clears a hold. A flag change, a rollback or a restore never lifts a hold.
6. `scan_hold` is stuck after 1 hour (`ASSUMED`): page, as for `reconciliation_required`.

## 2. Rescan scope, bytes and capacity

1. **Selection.** Any document whose latest verdict's engine or ruleset version is older than current, in `AVAILABLE`, `PROMOTION_PENDING`, `PROMOTED`, `PROCESSING`, `PROCESSING_FAILED` or `QUARANTINED`. A quarantined document is released only on a verdict made at the current versions, or by the false-positive rule of plan v0.15.
2. **Bytes, and a Job per rescan.** The scanner never holds a standing trusted-zone credential and cannot list.
   - *Signer.* A separate signing identity per level, able only to read single objects under that level's trusted prefix: no list permission, no raw-zone credential, no other duty. It sits in its own service account and secret and is part of D101 and EG65.
   - *Offer and Job.* The rescan orchestrator, not a scanner pod, decides what is rescanned. For each offered item it creates one Kubernetes Job in that level's scanner namespace: a single pod, `restartPolicy: Never`, `backoffLimit: 0`, a hard `activeDeadlineSeconds` of 10 minutes (`ASSUMED`), the same C10 pod hardening, and the item bound at creation by a one-time token. The token is a random 256-bit value in a Secret that is created for that Job alone, mounted read-only into that Job only, owned by the Job so deletion cascades, with only its hash stored on the item row. The orchestrator creates at most 1 Job per level pool and 2 in total (`ASSUMED`).
   - *No claim race.* Admission scanner pods are different workloads: they have no Kubernetes API access and no rescan Secret mounted, and they never pick a rescan item. There is nothing to win.
   - *Grant.* The Job presents the token to the signer over the authenticated service channel. The signer checks the token hash, the lease (5 minutes, `ASSUMED`) and that no grant was issued for this item, then returns a pre-signed GET for the one object version, valid for 5 minutes. The token and URL are held in memory only. Neither enters a Temporal payload, a database row, a log, a metric or a trace, and trace redaction removes them (invariant 12).
   - *Residual.* A compromised rescan Job can read its one object. Pod identity is not available (scanner pods have no token and workload identity is undecided, threat S4), so the bound is the Job's single item and the cap; when S4 is decided the signer binds the grant to the pod identity too. The signer alerts on a grant rate above what the cap allows, on a Job that ends without a verdict, and on more grants than Jobs.
   - The orchestrator's right to create Jobs and Secrets in the scanner namespaces is a narrow Role (create and delete objects named for a rescan item) and a Section 12 RBAC item; a native CEL admission policy rejects a rescan Job or pod lacking the required hardening.
   - The ingestion worker, not the scanner, writes the hold. Rejected alternative: a File Manager streaming interface, because it adds a hop and puts scan logic in File Manager. Confidential and above wait for D101 (per-level keys).
   - Missing bytes at rescan: `reconciliation_required` and a page; never clean, never a cleared hold.
3. **Errors.** An engine error or timeout is retried with backoff and does not change serving: a failed scan is not evidence of malware. This is the one exception to the failure matrix default "exhausted means deny", and it is written into the failure matrix and the runbook. The alert is the age of the document's scan version, which must be current within 72 hours (`ASSUMED`). A document that makes the engine crash twice in a row at the current version is held and goes to `reconciliation_required` (poison-file rule).
4. **Capacity.** Rescan is a cap with a floor. At most 1 rescan Job per level pool and 2 in total run at once. Rescan also has a guaranteed minimum share: at least 1 in every 10 scan starts in a pool while rescan work is queued (`ASSUMED`), even when admission work is waiting, and offers are drawn round-robin across tenants, as are admission scans. A tenant that keeps the admission queue full cannot starve the level's rescan, and admission waits at most one file's scan time because a worker handles one file at a time. No slot is shared across levels. A newer database version replaces queued older work for the same document. Example: 10,000 documents at 30 s on one slot take about 83 hours, which breaches the 72-hour bound, so the bound drives a pool-size decision at EG43 rather than being assumed away.
5. **Storm breaker.** It trips when one version's run yields more hits than max(5, 1% of the tenant's scanned documents) (`ASSUMED`). The breaker never suppresses a hold: every hit is held and its reads denied at once. A trip pauses automatic recall and pages. A human decides the batch (recall all, or discard all holds), recorded as a disposition by someone who is not the uploader and not an agent. Trade-off: a bad signature denies reads until a person decides, chosen because the default is retain, deny, page.
6. **Allowlist.** A hit whose only detection matches an unexpired, unrevoked allowlist entry (plan v0.15 annex section 2) does not hold; any other detection holds.

## 3. Recall: trusted to quarantine (D115)

A confirmed hit on a document whose bytes are trusted is a new transition, `recall`, from `AVAILABLE`, `PROMOTION_PENDING`, `PROMOTED`, `PROCESSING` or `PROCESSING_FAILED` to `QUARANTINED`. This amends architecture 8.2: `AVAILABLE` stays terminal for every other purpose, and the database transition table gains this one edge. A deterministic workflow `RecallDocument` runs these steps; each is idempotent and recorded as a custody record:

1. The hold stays in force throughout.
2. Cancel any in-flight `ProcessDocument` workflow.
3. File Manager deregisters the trusted object (tombstone; content denied).
4. Copy the trusted object to the quarantine zone of its level and verify the checksum. Commit the state change, the custody record and the `document.recalled.v1` outbox event in one transaction (TX10, the trusted-to-quarantine form of TX9).
5. File Manager deletes the trusted object, on the strength of the committed recall record. Invariant 13 holds: the only durable copy is never deleted before the quarantine copy is verified and committed.
6. Derived artifacts are withdrawn through the event.

**Recall identity.** Step 4 runs under a separate per-level recall identity: read of the named trusted object and write to that level's quarantine prefix, with no list permission and no delete permission. It has its own service account and secret and runs only in that level's recall activity worker. File Manager owns the trusted objects, so the delete in step 5 is File Manager's: it refuses a delete that has no matching committed recall record, so a compromised recall worker cannot delete trusted objects of its level. Where the deployment supports it, the trusted bucket is also versioned with a delete-marker retention window of 7 days (`ASSUMED`; `UNCONFIRMED`: owner Platform; expiry before D101), so a mistaken delete is recoverable. The recall identity is part of D101 and EG65.

New kill points: K14 after the quarantine copy and before the commit; K15 after the commit and before the trusted delete. New failure rows F-66 and F-67. Gate EG79.

## 4. Journal for holds

Holds use the journal of plan v0.15 annex section 1 (unique keys, write-only credential for the writer, read credential for the reconciler, no delete, object lock where supported, retention by the D6 rule, opaque IDs only). Two rules are specific to holds:

- A hold record is written to the journal **before** the database commit. A crash between the two leaves a phantom hold, which fails safe: the reconciler re-applies any journal hold that is missing from the database, so the journal is the source of truth for holds.
- A hold-exit record is written only **after** its disposition commits, so a hold stays in the journal until its exit exists. A crash between the commit and the exit record leaves the document held; the reconciler writes the exit after it finds the committed disposition.

On restore, holds are rebuilt from the journal for any restore point; content reads of held or recalled documents stay denied throughout; the `hold_sequence` row is rebuilt from the highest journal sequence. If the journal cannot be read, every content read is denied until it can be (fail closed). A rescan at current versions follows in the background and does not gate reads.

## 5. Event fields

`document.held.v1`, hold exit and `document.recalled.v1`: document ID, tenant, level, department ID, state, flag names, a hold reason class, the per-level sequence number, occurrence time, schema version, correlation and trace IDs. Never the owner, actor, filename, eyes-only members or content (invariants 12 and 18). Subjects are partitioned by level (EG67).

## 6. Invariant and gates

**Invariant 21.** A document under `scan_hold` serves no content on any path, including File Manager and every derived artifact, once the consumer's hold view reflects it; and no consumer serves content on a hold view that is stale by section 1.3. Only a confirmed hit (recall) or a recorded human disposition ends a hold.

| ID | Assertion | Method | Proof class | Pass threshold | Phase |
| --- | --- | --- | --- | --- | --- |
| EG73 | After a signature update, a previously clean document that contains a detectable test signature is held; reads are denied through the ingestion API, File Manager and derived paths; with NATS stopped, with the relay stopped, with a consumer stalled at sequence N while N+1 commits, and with a dead-lettered hold event, the consumer fails closed within the lag and pages; the grant and token appear in no log, trace, Temporal history or database row; a second use of a token is refused; a rescan Job cannot list or read any other trusted object; Jobs and grants never exceed the cap; the breaker never suppresses a hold; a busy tenant cannot starve rescan | End-to-end, kill-point and adversarial | isolated_runtime | 100% held within the 72-hour bound; 0 served beyond the 5-minute lag; 0 grant or token residue; 0 cross-tenant or cross-level reads; at least 1 in 10 scan starts goes to rescan while rescan is queued; admission scan latency within the SLO while rescan runs | IS-4 |
| EG79 | A confirmed hit recalls the document: workflow cancelled, File Manager deregistered, quarantine copy verified before the trusted copy is deleted, derived artifacts withdrawn; killed at K14 and K15 it converges; the recall identity cannot delete; File Manager refuses a delete without a committed recall record | Kill-point, end-to-end and adversarial | isolated_runtime | 0 documents lost; 0 documents served after recall; 1 quarantine object, 0 trusted objects after convergence; 0 unauthorized deletes | IS-4 |
| EG80 | Alerts fire for hold age, scan-version age, a stale consumer hold view, a rescan Job that ends without a verdict, and a grant rate above the cap | Alert delivery test | isolated_runtime | Alert delivered within the D66 bound for each of the five | IS-6 |

The restore cases live in EG71 (IS-6), where the restore procedures D71 and harness D72 exist: holds rebuilt from the journal for any restore point (0 lost), every content read denied while the journal is unreadable, and the `hold_sequence` row rebuilt.

## 7. Protected gates touched

| Gate | Assertion today | What this plan adds |
| --- | --- | --- |
| EG25 | Rescan reads retained bytes, scans, records the verdict after the outcome | The grant path of section 2 |
| EG65 | A credential for one level cannot read another level's objects | The per-level signer and recall identities |
| EG67 | No list members in events; no unsafe dispatch | The hold and recall events |
| EG71 | Retention, erasure and legal hold survive a restore | Hold rebuild from the journal, fail-closed journal |
| EG72 | A hostile file cannot reach anything beyond the signature mirror | The rescan Job path |

## 8. Records to amend, and their re-approval

The build step amends: the plan (v0.14 to v0.16, new D106 and D115, EG73, EG79, EG80, invariant 21, Section 16), the architecture (8.2 flags and the recall edge, TX10), the threat model (C16 latent malware, C19 rescan grant theft or replay, C20 stale or blocked hold view; counts), the SLOs (state-age rows for `scan_hold`, scan-version age; capacity), the failure matrix (F-59 trusted bytes missing, F-60 rescan engine error, F-61 storm breaker trip, F-62 hold event undelivered, consumer view stale or dead-letter stall, F-66 crash after the quarantine copy, F-67 crash after the recall commit; kill points K14 and K15), the sandbox design (section 3b: signer, Jobs; the database role is unchanged because there is no claim), D42, D44 and D101, and the phase files `is-4.md` and `is-6.md`. Each of these records is approved by the owner today. An amendment returns the record to `PROPOSED` until the owner approves it by typed message. After the amendments the IS-0 static gates EG2, EG3, EG6 and EG8 are re-run with `scripts/audit-ingestion-phase-is0.py` (or its successor) and the result is recorded.

## 9. Where the inherited findings are answered

R1, S2, S17: signer and grant (2). R2, S1: hold check by File Manager (1.4). R3, S3: breaker (2.5). R4, S4: exits, selection (1.5, 2.1). R6, R12, S7, S18, S34, R30: journal (4). R13, S11, R31, S28, R39: capacity and share (2.4). R15: plan v0.15. R23, S16: token and grant never persisted (2). R24, S19, S26, R38, S33: freshness against the head (1.3). R25, S21: recall (3). R33: recall identity (3). R34, S25, S32: Job per rescan (2). R35: plan v0.15 journal retention. R36, S30: restore (4). R40, S36: dead-letter stall (1.3). R41: `hold_sequence` policy (1.2). S35: File Manager deletes (3). S23: errors (2.3). S15: no slot shared across levels (2.4).

## 10. Later Section 12 triggers (build step, not this plan)

The rescan orchestrator's RBAC to create Jobs and Secrets in the scanner namespaces (RBAC); the per-level signer and recall identities (auth and secrets); the hold-head beacon writer and readers and the journal credentials (secrets, persistence); the admission policy and NetworkPolicy for rescan Jobs (admission policy, network policy); the trusted bucket versioning (persistence); the hold, work-item and sequence tables in CloudNativePG (persistence, recovery test). Each needs the owner's authorization when it is built.
