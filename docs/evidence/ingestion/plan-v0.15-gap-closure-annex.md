# Ingestion plan v0.15 gap closure: annex (design rules and gates)

| Field | Value |
| --- | --- |
| Belongs to | `plan-v0.15-gap-closure.md` (same status, same commit, same approval) |
| Status | `DRAFT`, revision 5. GC-01 (retro rescan, grant, recall, hold propagation) moved out to `plan-v0.16-retro-rescan.md` by the owner's decision of 2026-10-25; this annex keeps GC-02 to GC-10. |
| Labels | `ASSUMED` marks a number with no measurement behind it; each is owner decision OD-2. |

## 1. Durable journal for allowlist records (GC-02)

Every allowlist creation and revocation is written, before it is acknowledged, as an append-only record to a journal prefix in a separate versioned bucket. Each record has its own unique key (never an overwrite), and object lock is used where the deployment supports it (`UNCONFIRMED`: owner Platform; expiry before D101). Ingestion holds a write-only credential, the reconciler a read credential that reads every version, and nobody has delete permission. The journal is its own data set with its own restore mechanism (the object store's replication); it is not restored with the database. When unit 86 (audit WORM) exists the bucket moves to it. Retention follows the D6 rule for verdict and custody records (1, 3 or 7 years by level). Records hold opaque role and document IDs, never names or other personal data. The retro-rescan plan extends this journal with holds; it does not change these rules.

## 2. False positives and the allowlist (GC-02)

1. **Appeal.** The uploader may file one appeal per document, carrying state only. An open appeal suspends retention expiry (`QUARANTINED` to `QUARANTINED_FINAL`) for that document until a disposition, for at most 90 days (`ASSUMED`). At that limit the operator is paged and decides; the bytes are never deleted automatically while the appeal is open.
2. **False-positive release.** Today a release must cite a clean verdict (architecture lines 95 to 99), which a true false positive can never produce. The proposed amendment (owner decision OD-4a): a release for a named-signature false positive is a disposition made by a human who is not the uploader and not an agent, recorded as such, that (a) cites a verdict made at the current engine and ruleset versions (the existing quarantine rescan, D39, runs first if the latest verdict is older), (b) cites every detection in that verdict, each with the reason "false positive", and (c) is refused if any detection in the verdict is a `Heuristics.*` name, a Go inspection rejection, or not a named signature. At Confidential and above it also needs the level's clearance. EG69's assertion becomes "cites a clean verdict, or every detection of a current verdict with the false-positive reason", and invariant 4 gains the matching exception: infected content never enters trusted storage, except a named-signature false positive released under OD-4a. Until OD-4a is decided, no false positive can be released.
3. **Entry.** Tenant, level, SHA-256, detection name, ruleset version floor, creator, created, expiry (30 days at most, `ASSUMED`), revocation. Only a named signature detection is eligible. Every `Heuristics.*` name and every Go inspection rejection is never eligible. An entry is re-evaluated when the engine reports a changed signature identity (for rules we author, a changed rule digest).
4. **Who.** A human with the new Auth role `scan-exception-approver`. Never an agent, never the uploader of any document with that hash. At Confidential and above the creator needs that level's clearance. The sole-operator case is recorded under J1. Tenant admins cannot read or create entries. Create and revoke are append-only, hash-chained custody records, also written to the journal (section 1), with an alert.
5. **Effect.** Default: none on promotion. Every document still needs its own disposition. Owner decision OD-4b asks whether an unexpired entry may serve as that disposition by reference at Public and Internal only.
6. **Restore.** Entries and every revocation are rebuilt from the journal. Every entry is then suspended until its creator role re-confirms it. If the journal cannot be read, no entry is honoured (fail closed: detections keep their quarantine).
7. **Samples.** No sample leaves the cluster for Confidential and above. Public and Internal need OD-3.
8. **Hand-off.** When retro rescan is built (`plan-v0.16-retro-rescan.md`), a rescan hit whose only detection matches an unexpired, unrevoked entry for the same tenant, level and hash at a version at or above the floor does not hold; any other detection does.

## 3. Verdict mapping, engines and rules (GC-03, GC-07)

1. **Order.** Any named-signature FOUND from any engine gives `QUARANTINED`. Otherwise any policy rejection gives `REJECTED`: every `Heuristics.*` name (Limits, Encrypted, Broken, Phishing, OLE2 and all others; a name with no explicit mapping in the D35 table is `REJECTED` and raises an alert) and every Go inspection rejection. Otherwise any engine error, timeout, outage or zero loaded rules gives `retry_wait`, then `reconciliation_required` after exhaustion (existing F-12 to F-21). Clean only when every engine returns OK. The earlier term "Scan held" is not used.
2. **ClamAV settings** (D111), pinned in Git: exceeds-maximum heuristic on, `alert-encrypted` on, `clamd` limits no looser than the Go inspection limits, `StreamMaxLength` at least the 100 MiB maximum file size, and the `Scan*` options named. Whether the exceeds-maximum heuristic covers the scan-time limit is `UNCONFIRMED` (owner: plan author; expiry: before the D111 build); a scan-time fixture settles it.
3. **Rules supply chain** (D108, extends C15). Rules live in Git, are compiled in CI, pinned by digest, loaded from the internal mirror, and the digest is verified at load. Zero rules loaded is an error. Every verdict records every engine and every ruleset digest (invariant 5). No YARA modules by default; any module is named in an allowlist. Per-rule limits apply. A second engine (OD-1) must run offline, with no cloud lookups and no sample submission. The switch that turns the YARA runner off is Git-only. Documents scanned while it was off are not rescanned until the retro-rescan plan is built; that is residual risk RA-1 until then.

## 4. Invariant appended after invariant 20

22. An engine error, a limit hit, an encryption or other `Heuristics.*` finding, a skipped file, or a missing ruleset is never a clean verdict, and no allowlist entry can make it one.

Invariant 21 is reserved for the retro-rescan plan.

## 5. Gates (appended after EG72)

| ID | Assertion | Method | Proof class | Pass threshold | Phase |
| --- | --- | --- | --- | --- | --- |
| EG74 | Only a named-signature entry made by an authorized human role is honoured; scope is per tenant and level; revoked and expired entries are never honoured; a false-positive release must cite every detection of a current verdict | Adversarial (`allowlist_bypass`) | isolated_runtime | 0 incorrect honours across agent, uploader, tenant-admin, cross-tenant, heuristic-class, expired and revoked cases; a release that omits any detection, cites an old verdict, or covers a `Heuristics.*` or Go rejection is refused (100%) | IS-3 |
| EG75 | Any engine FOUND gives quarantine; any error, outage, over-limit, encrypted, unmapped heuristic or zero-rules case never ends clean; the ruleset digest is in every verdict | Corpus and failure injection | isolated_runtime | 100% not clean on the corpus; 0 clean on a skipped file; digest present in 100% of verdicts | IS-3 |
| EG76 | Status and usage events carry only the allowed fields, are partitioned by level, and reveal nothing by size, timing or a single upload | Contract, residue and side-channel test | integration | 0 prohibited fields; identical responses and sizes for an existing and a missing Executive Only document; the usage event for a day with one Restricted upload equals the event for a day with none | IS-4 |
| EG77 | An alert fires when a document waits for review beyond the age threshold | Alert delivery test | isolated_runtime | Alert delivered within the D66 bound at 24 h and the page at 72 h | IS-6 |
| EG78 | The API deprecation policy states a minimum notice (90 days, `ASSUMED`) and the `Sunset` header (RFC 8594) | Static review | static | Policy present and approved | IS-2 |

EG73 and EG79 are reserved for the retro-rescan plan. The restore cases for this plan live in EG71 (IS-6), where the restore procedures D71 and harness D72 exist: entries and revocations rebuilt from the journal (0 revoked entries honoured), entries suspended until re-confirmed, and, with the journal unreadable, no entry honoured.

## 6. Event fields (GC-04, GC-05)

- `document.status.changed.v1`: document ID, tenant, level, department ID, state, flag names, occurrence time, schema version, correlation and trace IDs. Never the owner, actor, filename, eyes-only members or content (invariants 12 and 18). Subjects are partitioned by level (EG67). The retro-rescan plan adds hold and recall events.
- `ingestion.usage.v1`: one event per tenant per day, tenant totals only (documents, scans, quarantines), bytes rounded up to the next 100 MiB, and published only when the day's total is at least 5 documents; a smaller total folds into the next day. No level or department breakdown and no tenant label on metrics (threat G2). Owner decision OD-5 asks you to accept that billing readers see tenant-level daily volume; if accepted, a ledger row records it. The count still hints at one hidden upload at the floor (a day with a fifth document publishes, a day with four folds); OD-5 covers that too.

## 7. Upload hooks (GC-08, D112)

If a hook-based upload server (for example tusd) is chosen for D55 to D58: every HEAD, PATCH and DELETE is authorized against the session row behind the authenticated API; tenant and label come from verified claims, never from upload metadata; the hook endpoint is authenticated and its payload is untrusted; each level runs its own instance with its own staging prefix, credential and key, and no shared staging bucket exists; immutable object metadata is written at finalization (architecture 8.1). A lost `post-finish` is recovered by the reconciler, and finalization stays exactly-once. Whether tusd authorizes HEAD and PATCH is `UNCONFIRMED` (owner: Client Sync; expiry: before D55 is designed).

## 8. Protected gates touched

| Gate | Assertion today | What this plan adds |
| --- | --- | --- |
| EG22 | Archive limits stop traversal, encryption bypass, nesting and expansion, 100% controlled | Encrypted zip and PDF fixtures |
| EG23 | `FOUND`, `OK`, `ERROR`, timeout and unknown map correctly; no error is malware or clean | Every `Heuristics.*` name maps to `REJECTED`; over-limit file never clean |
| EG24 | Stale signatures and an open circuit fail closed | Zero loaded rules fails closed |
| EG37 | Repeated finalization returns the same document | Lost and forged hook cases |
| EG67 | No list members in events; no unsafe dispatch | The status event |
| EG69 | No promotion of infected or rescanned content without a recorded disposition | The false-positive wording (current verdict, every detection, no `Heuristics.*`), and the matching exception in invariant 4, only if the owner decides OD-4a |
| EG71 | Retention, erasure and legal hold survive a restore | Journal rebuild and allowlist suspension |
| EG72 | A hostile file cannot reach anything beyond the signature mirror | YARA runner cases |

## 9. Records to amend, and their re-approval

The build step amends: the plan (v0.14 to v0.15, new D107 to D113 and D114 deferred, EG74 to EG78, invariant 22, the invariant 4 exception if OD-4a is decided, Section 16), the threat model (C17 allowlist poisoning or revival, C18 rule tampering or empty ruleset, G9 event or usage leak, A10 upload-session URL abuse; counts), the SLOs (quarantine review age row), the failure matrix (F-63 restore with allowlist entries, F-64 lost hook, F-65 zero rules), the sandbox design (YARA, rules), the access model (the `scan-exception-approver` role), the architecture (release wording, architecture lines 95 to 99, if OD-4a is decided), and the phase files `is-2.md`, `is-3.md`, `is-4.md`, `is-5.md`, `is-6.md`. Phases: D113 in IS-2; D107, D108, D111 in IS-3; D109 in IS-4; D112 in IS-5; D110 in IS-6; D114 deferred. Each of these records is approved by the owner today. An amendment returns the record to `PROPOSED` until the owner approves it by typed message. After the amendments the IS-0 static gates EG2, EG3, EG6 and EG8 are re-run with `scripts/audit-ingestion-phase-is0.py` (or its successor) and the result is recorded.

## 10. Later Section 12 triggers (build step, not this plan)

The journal bucket and its credentials (secrets, persistence); the YARA runner and second engine (network policy and admission policy on scanner pods); the allowlist tables in CloudNativePG (persistence, recovery test); the `scan-exception-approver` role (auth); per-level hook-server instances (network policy). Each needs the owner's authorization when it is built.

## 11. IDs reserved for the retro-rescan plan

D106, D115, EG73, EG79, EG80, invariant 21, threats C16 and C19, failure rows F-59, F-60, F-61, F-62, F-66 and F-67, kill points K14 and K15, TX10. This plan does not use them.
