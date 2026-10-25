# Ingestion plan v0.15 gap closure: annex (design rules and gates)

| Field | Value |
| --- | --- |
| Belongs to | `plan-v0.15-gap-closure.md` (same status, same commit, same approval) |
| Status | `DRAFT`. Specifies rules for the build step; changes no approved record until the owner approves the amendments. |
| Labels | `ASSUMED` marks a number with no measurement behind it; each is owner decision OD-2. |

## 1. Hold lifecycle and propagation (GC-01)

1. `scan_hold` joins the overlay flags that deny content reads (architecture 8.2): authorized callers see "pending", everyone else gets the not-found response (invariant 17).
2. Ingestion publishes `document.held.v1` (fields in section 6). File Manager and every consumer that D103 requires to enforce labels must deny content on a hold and suspend derived artifacts and dispatch. File Manager's enforcement is part of D42 and D44, and invariant 19 is extended: derived artifacts inherit a hold.
3. Exits, and only these:
   - **Confirm.** A second rescan at the same engine and ruleset versions. A confirmed named-signature hit moves the document to `QUARANTINED` through the existing TX9 move, and the normal quarantine review applies.
   - **Disposition.** A recorded decision by a human who is not the uploader and not an agent, citing a verdict made at the current versions, clears the hold, with the sole-operator alert.
   - A clean rescan never clears a hold. A feature flag, a rollback or a restore never lifts a hold.
4. `scan_hold` is stuck after 1 hour (`ASSUMED`; page, as for `reconciliation_required`).

## 2. Rescan scope, bytes and capacity (GC-01)

1. **Selection.** Any document whose latest verdict's engine or ruleset version is older than current, in `AVAILABLE`, `PROMOTION_PENDING`, `PROMOTED`, `PROCESSING`, `PROCESSING_FAILED` or `QUARANTINED`. A quarantined document is released only on a verdict made at the current versions.
2. **Bytes.** The rescan orchestrator in the ingestion worker (not the scanner) issues a pre-signed GET for one object version in the document's own level, valid for 5 minutes (`ASSUMED`), per work item. The scanner pod holds no standing trusted-zone credential and cannot list. The ingestion worker, not the scanner, writes the hold. Rejected alternative: a File Manager streaming interface, because it adds a hop and puts scan logic in File Manager. Confidential and above wait for D101 (per-level keys). Missing bytes at rescan: `reconciliation_required` and a page; never clean, never a cleared hold.
3. **Errors.** An engine error or timeout is retried with backoff and changes nothing about serving: a failed scan is not evidence of malware. The alert is the age of the document's scan version, which must be current within 72 hours (`ASSUMED`).
4. **Capacity.** Each level pool reserves 1 of its scan slots for rescan; no slot is shared across levels. Rescan has the lowest priority. A newer database version replaces queued older work for the same document. Example: 10,000 documents at 30 s on one slot take about 83 hours, which breaches the 72-hour bound, so the bound drives a capacity decision at EG43 instead of being assumed away.
5. **Storm breaker.** It trips when one version's run yields more hits than max(5, 1% of the tenant's scanned documents) (`ASSUMED`). The breaker never suppresses a hold: every hit is held and its reads denied at once. A trip pauses automatic moves to quarantine and pages. A human decides the batch (apply all, or discard all holds), recorded as a disposition by someone who is not the uploader and not an agent. Trade-off: a bad signature denies reads until a person decides. Chosen because the default is retain, deny, page.

## 3. False positives and the allowlist (GC-02)

1. **Appeal.** The uploader may file an appeal that carries state only. An open appeal suspends retention expiry (`QUARANTINED` to `QUARANTINED_FINAL`) for that document until a disposition.
2. **Entry.** Tenant, level, SHA-256, detection name, ruleset version floor, creator, created, expiry (30 days at most, `ASSUMED`), revocation. Only a named signature detection is eligible. Heuristic classes (`Heuristics.*` of any kind) and Go inspection rejections are never eligible.
3. **Who.** A human with the new Auth role `scan-exception-approver`. Never an agent, never the uploader of any document with that hash. At Confidential and above the creator needs that level's clearance. The sole-operator case is recorded under J1. Tenant admins cannot read or create entries. Create and revoke are append-only, hash-chained custody records with an alert.
4. **Effect.** Default: none on promotion. Every document still needs its own disposition (EG69 unchanged). Decision OD-4 asks whether an unexpired entry may serve as the disposition by reference at Public and Internal only.
5. **Retro rescan.** A hit whose only detection name matches an unexpired, unrevoked entry for the same tenant, level and hash at a version at or above the floor does not hold. Any other detection holds.
6. **Restore.** Every entry is suspended after a restore until its creator role re-confirms it. Holds are replayed from the `document.held.v1` stream within its 7-day window, and a full rescan at current versions follows.
7. **Samples.** No sample leaves the cluster for Confidential and above. Public and Internal need OD-3.

## 4. Verdict mapping, engines and rules (GC-03, GC-07)

1. **Order.** Any named-signature FOUND from any engine gives `QUARANTINED`. Otherwise any policy rejection (`Heuristics.Limits.*`, `Heuristics.Encrypted.*`, `Heuristics.Broken*`, Go inspection rejections) gives `REJECTED`. Otherwise any engine error, timeout, outage or zero loaded rules gives `retry_wait`, then `reconciliation_required` after exhaustion (existing F-12 to F-21). Clean only when every engine returns OK. The plan's earlier term "Scan held" is not used; the states above are the existing ones.
2. **ClamAV settings** (D111), pinned in Git: exceeds-maximum heuristic on, `alert-encrypted` on, `clamd` limits no looser than the Go inspection limits, `StreamMaxLength` at least the 100 MiB maximum file size, and the `Scan*` options named. Whether the exceeds-maximum heuristic covers the scan-time limit is `UNCONFIRMED` (owner: plan author; expiry: before the D111 build); a scan-time fixture settles it.
3. **Rules supply chain** (D108, extends C15). Rules live in Git, are compiled in CI, pinned by digest, loaded from the internal mirror, and the digest is verified at load. Zero rules loaded is an error. Every verdict records every engine and every ruleset digest (invariant 5). No YARA modules by default; any module is named in an allowlist. Per-rule limits apply. A second engine (OD-1) must run offline, with no cloud lookups and no sample submission. The switch that turns the YARA runner off is Git-only; turning it back on triggers a rescan.

## 4a. Invariants appended after invariant 20

21. A document under `scan_hold` serves no content on any path, including File Manager and every derived artifact. Only a confirmed hit (quarantine) or a recorded human disposition ends a hold.
22. An engine error, a limit hit, an encryption or other `Heuristics.*` finding, a skipped file, or a missing ruleset is never a clean verdict, and no allowlist entry can make it one.

## 5. Gates (appended after EG72)

| ID | Assertion | Method | Proof class | Pass threshold | Phase |
| --- | --- | --- | --- | --- | --- |
| EG73 | After a signature update, a previously clean document that contains a detectable test signature is held; the hold blocks reads through the ingestion API, File Manager and derived paths; the hold survives a feature-flag change and a restore; the storm breaker never suppresses a hold | End-to-end, kill-point and adversarial | isolated_runtime | 100% held within the 72-hour bound; 0 served while held; 0 cross-tenant or cross-level reads; scanner cannot list or read any other trusted object (EG72 case) | IS-4 |
| EG74 | Only a named-signature entry made by an authorized human role is honoured; scope is per tenant and level; revoked and expired entries are never honoured, including after a restore | Adversarial (`allowlist_bypass`) and restore drill | isolated_runtime | 0 incorrect honours across agent, uploader, tenant-admin, cross-tenant, heuristic-class, expired and revoked cases | IS-3 |
| EG75 | Any engine FOUND gives quarantine; any error, outage, over-limit, encrypted or zero-rules case never ends clean; the ruleset digest is in every verdict | Corpus and failure injection | isolated_runtime | 100% not clean on the corpus; 0 clean on a skipped file; digest present in 100% of verdicts | IS-3 |
| EG76 | Status, hold and usage events carry only the allowed fields, are partitioned by level, and reveal nothing by size or timing | Contract, residue and side-channel test | integration | 0 prohibited fields; identical responses and sizes for an existing and a missing Executive Only document | IS-4 |
| EG77 | Alerts fire for quarantine review age, hold age and scan-version age | Alert delivery test | isolated_runtime | Alert delivered within the D66 bound for each of the three | IS-6 |
| EG78 | The API deprecation policy states a minimum notice (90 days, `ASSUMED`) and the `Sunset` header (RFC 8594) | Static review | static | Policy present and approved | IS-2 |

## 6. Event fields (GC-04, GC-05)

- `document.status.changed.v1` and `document.held.v1`: document ID, tenant, level, department ID, state, flag names, a hold reason class, occurrence time, schema version, correlation and trace IDs. Never the owner, actor, filename, eyes-only members or content (invariants 12 and 18). Subjects are partitioned by level (EG67).
- `ingestion.usage.v1`: hourly, tenant totals only (bytes admitted, scans, quarantines, rescans). No level or department breakdown and no tenant label on metrics (threat G2). A tenant total reveals that something was uploaded, not which level; accepted as low, with the owner and expiry of B14.

## 7. Upload hooks (GC-08, D112)

If a hook-based upload server (for example tusd) is chosen for D55 to D58: every HEAD, PATCH and DELETE is authorized against the session row behind the authenticated API; tenant and label come from verified claims, never from upload metadata; the hook endpoint is authenticated and its payload is untrusted; each level gets its own instance or a staging area, so no instance holds every level's credential; immutable object metadata is written at finalization (architecture 8.1). A lost `post-finish` is recovered by the reconciler, and finalization stays exactly-once. Whether tusd authorizes HEAD and PATCH is `UNCONFIRMED` (owner: Client Sync; expiry: before D55 is designed).

## 8. Protected gates touched

| Gate | Assertion today | What this plan adds |
| --- | --- | --- |
| EG22 | Archive limits stop traversal, encryption bypass, nesting and expansion, 100% controlled | Encrypted zip and PDF fixtures |
| EG23 | `FOUND`, `OK`, `ERROR`, timeout and unknown map correctly; no error is malware or clean | `Heuristics.*` names map to `REJECTED`; over-limit file never clean |
| EG24 | Stale signatures and an open circuit fail closed | Zero loaded rules fails closed |
| EG25 | Rescan reads retained bytes, scans, records the verdict after the outcome | The trusted-zone read path of section 2 |
| EG37 | Repeated finalization returns the same document | Lost and forged hook cases |
| EG67 | No list members in events; no unsafe dispatch | The new events and the hold |
| EG69 | No promotion of infected or rescanned content without a recorded disposition | Unchanged unless the owner decides OD-4 |
| EG71 | Retention, erasure and legal hold survive a restore | Allowlist suspension, hold replay, revocations |
| EG72 | A hostile file cannot reach anything beyond the signature mirror | Rescan path and YARA runner cases |

## 9. Records to amend, and their re-approval

The build step amends: the plan (v0.14 to v0.15, new D106 to D114, EG73 to EG78, invariants 21 and 22, Section 16), the architecture (8.2 flags, TX9 reuse), the threat model (C16 latent malware, C17 allowlist poisoning or revival, C18 rule tampering or empty ruleset, G9 event or usage leak, A10 upload-session URL abuse; counts), the SLOs (state-age rows, capacity), the failure matrix (F-59 trusted bytes missing, F-60 rescan engine error, F-61 storm breaker trip, F-62 hold event undelivered, F-63 restore with holds and entries, F-64 lost hook, F-65 zero rules), the sandbox design (trusted read, YARA, rules), the access model (the `scan-exception-approver` role), and the phase files `is-2.md`, `is-3.md`, `is-4.md`, `is-6.md`. Each of these records is approved by the owner today. An amendment returns the record to `PROPOSED` until the owner approves it by typed message. After the amendments the IS-0 static gates EG2, EG3, EG6 and EG8 are re-run with `scripts/audit-ingestion-phase-is0.py` (or its successor) and the result is recorded.

## 10. Later Section 12 triggers (build step, not this plan)

The pre-signed grant and any scanner credential (auth and secrets); the YARA runner and second engine (network policy and admission policy on scanner pods); the allowlist and hold tables in CloudNativePG (persistence, recovery test); the `scan-exception-approver` role (auth). Each needs the owner's authorization when it is built.
