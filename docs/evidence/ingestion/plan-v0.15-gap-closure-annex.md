# Ingestion plan v0.15 gap closure: annex (design rules and gates)

| Field | Value |
| --- | --- |
| Belongs to | `plan-v0.15-gap-closure.md` (same status, same commit, same approval) |
| Status | `DRAFT`, revision 3 (answers the confirm passes). Specifies rules for the build step; changes no approved record until the owner approves the amendments. |
| Labels | `ASSUMED` marks a number with no measurement behind it; each is owner decision OD-2. |

## 1. Hold lifecycle and propagation (GC-01)

1. `scan_hold` joins the overlay flags that deny content reads (architecture 8.2): authorized callers see "pending", everyone else gets the not-found response (invariant 17).
2. **Propagation is pull-bounded, not event-only.** Ingestion publishes `document.held.v1` (fields in section 6) as an accelerator. File Manager and every consumer that D103 requires to enforce labels must also check the hold on each content read against a hold view no older than the maximum revocation lag (5 minutes, the D6 value that invariant 15 already uses for claims). A view older than the lag is refused: the consumer fails closed and pages. So an outage of NATS or the relay (failure row F-62) delays a hold by at most the lag, never for the outage. Enforcement is part of D42 and D44; invariant 19 is extended: derived artifacts inherit a hold and are suspended with it.
3. **Exits, and only these:**
   - **Confirm.** A second rescan at the same engine and ruleset versions. A confirmed named-signature hit starts the recall of section 3.
   - **Disposition.** A recorded decision by a human who is not the uploader and not an agent, citing a verdict made at the current versions (or, for a false positive, section 4), clears the hold, with the sole-operator alert.
   - A clean rescan never clears a hold. A flag change, a rollback or a restore never lifts a hold.
4. `scan_hold` is stuck after 1 hour (`ASSUMED`; page, as for `reconciliation_required`).
5. **Durable journal.** Every hold, hold exit, allowlist creation and allowlist revocation is written, before it is acknowledged, as an append-only record to a journal prefix in a separate versioned bucket, with a write-only credential for ingestion, a read credential for the reconciler only, and no delete permission. The journal is its own data set with its own restore mechanism (the object store's replication); it is not restored with the database. When unit 86 (audit WORM) exists the bucket moves to it.

## 2. Rescan scope, bytes and capacity (GC-01)

1. **Selection.** Any document whose latest verdict's engine or ruleset version is older than current, in `AVAILABLE`, `PROMOTION_PENDING`, `PROMOTED`, `PROCESSING`, `PROCESSING_FAILED` or `QUARANTINED`. A quarantined document is released only on a verdict made at the current versions, or by section 4.
2. **Bytes: the grant.** The scanner pod never holds a standing trusted-zone credential and cannot list.
   - *Signer.* A separate signing identity per level, able only to read single objects under that level's trusted prefix: no list permission, no raw-zone credential, no other duty. It sits in its own service account and secret, apart from the ingestion worker's other credentials, and is part of D101 and EG65.
   - *Delivery.* The work item carries only the document ID, object version, tenant, level and work-item ID. The scanner pod authenticates to the signer over the authenticated service channel and the signer verifies that this work item is assigned to this pod and this level, then returns a pre-signed GET valid for 5 minutes (`ASSUMED`). The URL is held in memory only. It never enters a Temporal payload, a database row, a log, a metric or a trace, and trace redaction removes it (invariant 12). Work items live in a table that is scoped by level, so a pool cannot read another level's items.
   - The ingestion worker, not the scanner, writes the hold. Rejected alternative: a File Manager streaming interface, because it adds a hop and puts scan logic in File Manager. Confidential and above wait for D101 (per-level keys).
   - Missing bytes at rescan: `reconciliation_required` and a page; never clean, never a cleared hold.
3. **Errors.** An engine error or timeout is retried with backoff and does not change serving: a failed scan is not evidence of malware. This is the one exception to the failure matrix default "exhausted means deny", and it is written into the failure matrix and the runbook. The alert is the age of the document's scan version, which must be current within 72 hours (`ASSUMED`). A document that makes the engine crash twice in a row at the current version is held and goes to `reconciliation_required` (poison-file rule).
4. **Capacity.** Rescan is a cap, not a reservation. At most 1 rescan scan runs per level pool and at most 2 in total (`ASSUMED`), and a rescan starts only while its pool has no admission work waiting. Because a worker handles one file at a time, admission waits at most one file's scan time. No slot is shared across levels. A newer database version replaces queued older work for the same document. Example: 10,000 documents at 30 s on one slot take about 83 hours, which breaches the 72-hour bound, so the bound drives a pool-size decision at EG43 rather than being assumed away.
5. **Storm breaker.** It trips when one version's run yields more hits than max(5, 1% of the tenant's scanned documents) (`ASSUMED`). The breaker never suppresses a hold: every hit is held and its reads denied at once. A trip pauses automatic recall and pages. A human decides the batch (recall all, or discard all holds), recorded as a disposition by someone who is not the uploader and not an agent. Trade-off: a bad signature denies reads until a person decides. Chosen because the default is retain, deny, page.

## 3. Recall: trusted to quarantine (GC-01, D115)

A confirmed hit on a document whose bytes are trusted is a new transition, `recall`, from `AVAILABLE`, `PROMOTION_PENDING`, `PROMOTED`, `PROCESSING` or `PROCESSING_FAILED` to `QUARANTINED`. This amends architecture 8.2: `AVAILABLE` stays terminal for every other purpose, and the database transition table gains this one edge. A deterministic workflow `RecallDocument` runs these steps; each is idempotent and recorded as a custody record:

1. The hold stays in force throughout.
2. Cancel any in-flight `ProcessDocument` workflow.
3. File Manager deregisters the trusted object (tombstone; content denied).
4. Copy the trusted object to the quarantine zone of its level and verify the checksum. Commit the state change, the custody record and the `document.recalled.v1` outbox event in one transaction (TX10, the trusted-to-quarantine form of TX9).
5. Only then delete the trusted copy. Invariant 13 holds: the only durable copy is never deleted before the quarantine copy is verified.
6. Derived artifacts are withdrawn through the event.

New kill points: K14 after the quarantine copy and before the commit; K15 after the commit and before the trusted delete. New failure rows F-66 and F-67 (section 9). Gate EG79.

## 4. False positives and the allowlist (GC-02)

1. **Appeal.** The uploader may file one appeal per document, carrying state only. An open appeal suspends retention expiry (`QUARANTINED` to `QUARANTINED_FINAL`) for that document until a disposition.
2. **False-positive release.** Today a release must cite a clean verdict (architecture lines 95 to 99), which a true false positive can never produce. The proposed amendment (owner decision OD-4a): a release for a named-signature false positive is a disposition that cites the detection name and the reason "false positive", made by a human who is not the uploader and not an agent, and recorded as such. At Confidential and above it also needs the level's clearance. EG69's assertion becomes "cites a clean verdict, or the detection and the false-positive reason". Until OD-4a is decided, no false positive can be released.
3. **Entry.** Tenant, level, SHA-256, detection name, ruleset version floor, creator, created, expiry (30 days at most, `ASSUMED`), revocation. Only a named signature detection is eligible. Every `Heuristics.*` name and every Go inspection rejection is never eligible. An entry is re-evaluated when the engine reports a changed signature identity (for rules we author, a changed rule digest).
4. **Who.** A human with the new Auth role `scan-exception-approver`. Never an agent, never the uploader of any document with that hash. At Confidential and above the creator needs that level's clearance. The sole-operator case is recorded under J1. Tenant admins cannot read or create entries. Create and revoke are append-only, hash-chained custody records, also written to the journal (section 1.5), with an alert.
5. **Effect.** Default: none on promotion. Every document still needs its own disposition. Owner decision OD-4b asks whether an unexpired entry may serve as that disposition by reference at Public and Internal only.
6. **Retro rescan.** A hit whose only detection name matches an unexpired, unrevoked entry for the same tenant, level and hash at a version at or above the floor does not hold. Any other detection holds.
7. **Restore.** Entries are rebuilt from the journal, including every revocation. Every entry is then suspended until its creator role re-confirms it. Holds are rebuilt from the journal too. Until reconciliation finishes, content reads are denied for documents whose latest verdict predates the restore point (this extends the existing post-restore rule).
8. **Samples.** No sample leaves the cluster for Confidential and above. Public and Internal need OD-3.

## 4a. Verdict mapping, engines and rules (GC-03, GC-07)

1. **Order.** Any named-signature FOUND from any engine gives `QUARANTINED`. Otherwise any policy rejection gives `REJECTED`: every `Heuristics.*` name (Limits, Encrypted, Broken, Phishing, OLE2 and all others; a name with no explicit mapping in the D35 table is `REJECTED` and raises an alert) and every Go inspection rejection. Otherwise any engine error, timeout, outage or zero loaded rules gives `retry_wait`, then `reconciliation_required` after exhaustion (existing F-12 to F-21). Clean only when every engine returns OK. The earlier term "Scan held" is not used.
2. **ClamAV settings** (D111), pinned in Git: exceeds-maximum heuristic on, `alert-encrypted` on, `clamd` limits no looser than the Go inspection limits, `StreamMaxLength` at least the 100 MiB maximum file size, and the `Scan*` options named. Whether the exceeds-maximum heuristic covers the scan-time limit is `UNCONFIRMED` (owner: plan author; expiry: before the D111 build); a scan-time fixture settles it.
3. **Rules supply chain** (D108, extends C15). Rules live in Git, are compiled in CI, pinned by digest, loaded from the internal mirror, and the digest is verified at load. Zero rules loaded is an error. Every verdict records every engine and every ruleset digest (invariant 5). No YARA modules by default; any module is named in an allowlist. Per-rule limits apply. A second engine (OD-1) must run offline, with no cloud lookups and no sample submission. The switch that turns the YARA runner off is Git-only; turning it back on triggers a rescan.

## 4b. Invariants appended after invariant 20

21. A document under `scan_hold` serves no content on any path, including File Manager and every derived artifact, once the consumer's hold view reflects it; and no consumer serves content on a hold view older than the maximum revocation lag. Only a confirmed hit (recall) or a recorded human disposition ends a hold.
22. An engine error, a limit hit, an encryption or other `Heuristics.*` finding, a skipped file, or a missing ruleset is never a clean verdict, and no allowlist entry can make it one.

## 5. Gates (appended after EG72)

| ID | Assertion | Method | Proof class | Pass threshold | Phase |
| --- | --- | --- | --- | --- | --- |
| EG73 | After a signature update, a previously clean document that contains a detectable test signature is held; reads are denied through the ingestion API, File Manager and derived paths; with NATS stopped the hold takes effect within the lag and a consumer with a stale view fails closed; the rescan grant appears in no log, trace, Temporal history or database row; the scanner cannot list or read any other trusted object; the breaker never suppresses a hold | End-to-end, kill-point and adversarial | isolated_runtime | 100% held within the 72-hour bound; 0 served beyond the 5-minute lag; 0 grant residue; 0 cross-tenant or cross-level reads; admission scan latency within the SLO while rescan runs | IS-4 |
| EG74 | Only a named-signature entry made by an authorized human role is honoured; scope is per tenant and level; revoked and expired entries are never honoured | Adversarial (`allowlist_bypass`) | isolated_runtime | 0 incorrect honours across agent, uploader, tenant-admin, cross-tenant, heuristic-class, expired and revoked cases | IS-3 |
| EG75 | Any engine FOUND gives quarantine; any error, outage, over-limit, encrypted, unmapped heuristic or zero-rules case never ends clean; the ruleset digest is in every verdict | Corpus and failure injection | isolated_runtime | 100% not clean on the corpus; 0 clean on a skipped file; digest present in 100% of verdicts | IS-3 |
| EG76 | Status, hold, recall and usage events carry only the allowed fields, are partitioned by level, and reveal nothing by size, timing or a single upload | Contract, residue and side-channel test | integration | 0 prohibited fields; identical responses and sizes for an existing and a missing Executive Only document; the usage event for a day with one Restricted upload equals the event for a day with none | IS-4 |
| EG77 | Alerts fire for quarantine review age, hold age, scan-version age and a stale consumer hold view | Alert delivery test | isolated_runtime | Alert delivered within the D66 bound for each of the four | IS-6 |
| EG78 | The API deprecation policy states a minimum notice (90 days, `ASSUMED`) and the `Sunset` header (RFC 8594) | Static review | static | Policy present and approved | IS-2 |
| EG79 | A confirmed hit recalls the document: workflow cancelled, File Manager deregistered, quarantine copy verified before the trusted copy is deleted, derived artifacts withdrawn; killed at K14 and K15 it converges | Kill-point and end-to-end | isolated_runtime | 0 documents lost; 0 documents served after recall; 1 quarantine object, 0 trusted objects after convergence | IS-4 |

The restore cases move to EG71 (IS-6), which exists with the restore procedures D71 and harness D72: entries rebuilt from the journal and suspended, revocations honoured (0 honoured), holds rebuilt from the journal (0 lost for any restore point), and reads denied for documents with a verdict older than the restore point until reconciled.

## 6. Event fields (GC-04, GC-05)

- `document.status.changed.v1`, `document.held.v1` and `document.recalled.v1`: document ID, tenant, level, department ID, state, flag names, a hold reason class, occurrence time, schema version, correlation and trace IDs. Never the owner, actor, filename, eyes-only members or content (invariants 12 and 18). Subjects are partitioned by level (EG67).
- `ingestion.usage.v1`: one event per tenant per day, tenant totals only (documents, scans, quarantines, rescans), bytes rounded up to the next 100 MiB, and published only when the day's total is at least 5 documents; a smaller total folds into the next day. No level or department breakdown and no tenant label on metrics (threat G2). Owner decision OD-5 asks you to accept that billing readers see tenant-level daily volume; if accepted, a ledger row records it.

## 7. Upload hooks (GC-08, D112)

If a hook-based upload server (for example tusd) is chosen for D55 to D58: every HEAD, PATCH and DELETE is authorized against the session row behind the authenticated API; tenant and label come from verified claims, never from upload metadata; the hook endpoint is authenticated and its payload is untrusted; each level runs its own instance with its own staging prefix, credential and key, and no shared staging bucket exists; immutable object metadata is written at finalization (architecture 8.1). A lost `post-finish` is recovered by the reconciler, and finalization stays exactly-once. Whether tusd authorizes HEAD and PATCH is `UNCONFIRMED` (owner: Client Sync; expiry: before D55 is designed).

## 8. Protected gates touched

| Gate | Assertion today | What this plan adds |
| --- | --- | --- |
| EG22 | Archive limits stop traversal, encryption bypass, nesting and expansion, 100% controlled | Encrypted zip and PDF fixtures |
| EG23 | `FOUND`, `OK`, `ERROR`, timeout and unknown map correctly; no error is malware or clean | Every `Heuristics.*` name maps to `REJECTED`; over-limit file never clean |
| EG24 | Stale signatures and an open circuit fail closed | Zero loaded rules fails closed |
| EG25 | Rescan reads retained bytes, scans, records the verdict after the outcome | The grant path of section 2 |
| EG37 | Repeated finalization returns the same document | Lost and forged hook cases |
| EG65 | A credential for one level cannot read another level's objects | The per-level signer identity |
| EG67 | No list members in events; no unsafe dispatch | The new events and the hold |
| EG69 | No promotion of infected or rescanned content without a recorded disposition | The false-positive wording, only if the owner decides OD-4a |
| EG71 | Retention, erasure and legal hold survive a restore | Journal rebuild, allowlist suspension, hold rebuild, stale-verdict read denial |
| EG72 | A hostile file cannot reach anything beyond the signature mirror | Rescan path and YARA runner cases |

## 9. Records to amend, and their re-approval

The build step amends: the plan (v0.14 to v0.15, new D106 to D115, EG73 to EG79, invariants 21 and 22, Section 16), the architecture (8.2 flags and the recall edge, TX10), the threat model (C16 latent malware, C17 allowlist poisoning or revival, C18 rule tampering or empty ruleset, C19 rescan grant theft or replay, G9 event or usage leak, A10 upload-session URL abuse; counts), the SLOs (state-age rows, capacity), the failure matrix (F-59 trusted bytes missing, F-60 rescan engine error, F-61 storm breaker trip, F-62 hold event undelivered or consumer view stale, F-63 restore with holds and entries, F-64 lost hook, F-65 zero rules, F-66 crash after the quarantine copy, F-67 crash after the recall commit; kill points K14 and K15), the sandbox design (grant path, YARA, rules), the access model (the `scan-exception-approver` role), and the phase files `is-2.md`, `is-3.md`, `is-4.md`, `is-5.md`, `is-6.md`. Phases: D113 in IS-2; D107, D108, D111 in IS-3; D106, D109, D115 in IS-4; D112 in IS-5; D110 in IS-6; D114 deferred. Each of these records is approved by the owner today. An amendment returns the record to `PROPOSED` until the owner approves it by typed message. After the amendments the IS-0 static gates EG2, EG3, EG6 and EG8 are re-run with `scripts/audit-ingestion-phase-is0.py` (or its successor) and the result is recorded.

## 10. Later Section 12 triggers (build step, not this plan)

The per-level signer identity and the grant (auth and secrets); the journal bucket and its credentials (secrets, persistence); the YARA runner and second engine (network policy and admission policy on scanner pods); the allowlist, hold and work-item tables in CloudNativePG (persistence, recovery test); the `scan-exception-approver` role (auth); per-level hook-server instances (network policy). Each needs the owner's authorization when it is built.
