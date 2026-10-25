# Ingestion design gap confirmation

| Field | Value |
| --- | --- |
| Date | 2026-10-25 (revised the same day after review pass 1) |
| Purpose | Confirm or refute each suspected gap in the ingestion design before the Tier A plan revision (`plan-v0.15-gap-closure.md`) relies on it |
| Base | `origin/main` at `520f1650` |
| Method | Full read of the nine ingestion documents listed below. A keyword search came first and found the candidates; this record rests on the full read, not on the search. |
| Read in full | The plan (641 lines), `ingestion-service-architecture.md`, `ingestion-access-model.md`, `ingestion-migration.md`, `ingestion-service-slos.md`, `ingestion-threat-model.md`, `ingestion-scanner-sandbox-design.md`, `ingestion-model-egress-design.md`, `ingestion-failure-matrix.md` |
| Evidence labels | `VERIFIED` = read in the repository file at the base. `DOCUMENTED` = from vendor documentation read through Context7 on 2026-10-25 (`docs.clamav.net`, the tusd hook documentation); not checked against any image or build of ours. |
| Not used as evidence | GitHub search results. Only repository names and descriptions were seen, no code, and the repositories are small and built for AWS Lambda. |
| Item labels | `GC-nn` (gap closure). Pass 1 used `G1` to `G11`, which collided with threat-model rows G1 to G8 (review finding R21). Pass-1 label in brackets. |

Paths below are shortened: `plan` is `docs/Engineering Documents/enterprise-ingestion-service-plan.md`; the others sit in `docs/architecture/`, `docs/security/` and `docs/testing/` under the names above.

## Result per item

| ID | Suspected gap | Result | Evidence |
| --- | --- | --- | --- |
| GC-01 [G1] | Nothing rescans an `AVAILABLE` document when signatures change | **CONFIRMED** | `AVAILABLE` is terminal (architecture line 59). Rescan runs only from `QUARANTINED` (line 53). D39 covers the quarantine rescan only (plan line 221). No threat row covers a file that was clean at scan time and malicious under newer signatures (threat model C7 to C12). No failure row (failure matrix F-12 to F-24). No state-age row (SLOs line 137 onward). The capacity model sets 4 global concurrent scans (SLOs line 121) and has no rescan budget. Review pass 1 added: raw copies are deleted 24 hours to 7 days after promotion (SLOs line 40) and scanner pools hold nothing on the trusted zone (sandbox section 3b), so the rescan has no way to read the bytes today. |
| GC-02 [G2] | No false-positive path | **PARTIAL** | A release path exists: promotion from `QUARANTINED` needs a recorded disposition by someone other than the uploader (architecture lines 54 and 95 to 99; EG69, plan line 564). Missing: an uploader appeal request, a hash-pinned and expiring allowlist, and a rule on sending samples to a vendor. Review pass 1 added: `QUARANTINED` expires to `QUARANTINED_FINAL` at retention (architecture line 55; 14 days for Restricted, SLOs retention table), so an appeal can outlast the bytes. |
| GC-03 [G3, C-b] | Single scan engine; standalone YARA runner needed | **CONFIRMED** | D35 to D37 name ClamAV only (plan lines 217 to 219). The sandbox runs the worker and `clamd` together (sandbox line 35). No other engine or rule set appears in any of the nine documents. ClamAV's native YARA support has no modules, no global rules, no precompiled rules and at most 64 strings per rule (`DOCUMENTED`). |
| GC-04 [G4] | No push of outcomes to the uploader | **CONFIRMED** | D28 is a polling contract (plan line 210). Events carry level, department and document ID only (invariant 18). No notification or webhook deliverable exists in the plan. Delivery belongs to units 60 and 87, which have no packets. |
| GC-05 [G8] | No per-tenant usage events | **CONFIRMED** | D74 is a cost review only (plan line 256). D23 and D24 enforce limits and emit no usage record. Billing is unit 88, which has no packet. |
| GC-06 [G6b] | No age alert for quarantined documents awaiting disposition | **CONFIRMED** | The state-age table lists no row for `QUARANTINED` (SLOs line 137 onward). `QUARANTINED` is not in the "stuck" definition used by the zero-stuck-records target. `QUARANTINED` does have a retention expiry path to `QUARANTINED_FINAL` (architecture line 55), which is separate from any review deadline. |
| GC-07 [G11, C-a] | A file above the ClamAV limits could be treated as clean; encrypted archives not flagged by default | **PARTIAL** | Intent is covered: "Hitting a limit is a rejection, never a clean verdict" (sandbox line 89), F-19 (failure matrix line 107) and threat C6 (threat model line 102). The ClamAV mechanism is not: per the ClamAV documentation, files above `max-filesize` are skipped and treated as clean unless the exceeds-maximum heuristic is on, and `alert-encrypted` defaults to off (`DOCUMENTED`). D35 and EG23 test OK, FOUND, ERROR, timeout and unknown only (plan lines 217 and 518). Review pass 1 added: with the heuristics on, clamd replies `Heuristics.Limits.Exceeded... FOUND` (`DOCUMENTED`), which D35's four-way mapping reads as a malware finding, so the document would go `QUARANTINED` instead of `REJECTED`. |
| GC-08 [C-d] | Upload hooks must not be the only trigger | **CONFIRMED as a constraint** | tusd `post-finish` is non-blocking and `pre-finish` runs once with no re-fetch (`DOCUMENTED`). The plan names no upload library; D55 to D58 say "compatibility implementation" only. Review pass 1 added that hook metadata comes from the client and authorization of HEAD, PATCH and DELETE is `UNCONFIRMED`. |
| GC-09 [G9] | No API deprecation policy | **PARTIAL** | Versioning is required (plan Section 12; migration "Client compatibility": the status resource is a new API version). No notice period or sunset signalling is defined. |
| GC-10 [G7] | Custody chain can be rewritten by whoever owns the database | **PARTIAL** | The chain is append-only and hash-chained (D52, D105, threat E1) and the runtime role is non-owner (E5). Nothing anchors the chain head outside the database. Unit 86 (audit WORM) is not built, so anchoring cannot be built yet. |
| GC-11 [G10] | No content disarm and reconstruction | **CONFIRMED, deferred** | D34 detects macros and malformed containers and does not rewrite files. Left out of this revision (see the plan). |
| GC-12 [G5] | No admission idempotency key | **REFUTED** | D22 (plan line 204), D28, D60, failure row F-04 ("same-key retry returns the same document"), threat A5 (keys include the tenant) and the 7-day key retention (SLOs line 51) cover it. Dropped. |
| GC-13 [G6a] | No deputy for the single approver | **REFUTED as a new gap; covered by an accepted risk** | The "Executive Only reviewer #2" slot, its six onboarding conditions and the accepted risks J1 and J3 exist (access model decisions 17 to 19 and the onboarding table; plan line 617). The deputy is identified but not onboarded, so the gap is real and already accepted and tracked, not new. Dropped as a new item. |
| GC-14 [C-c] | Verdict does not record signature version | **REFUTED** | Invariant 5 already requires the engine and signature/version identity in every verdict (plan line 133). The retro-rescan trigger on a database version change is new and belongs to GC-01. |

## Totals

Of the 14 items checked: 5 confirmed (GC-01, GC-03, GC-04, GC-05, GC-06), 1 confirmed as a constraint (GC-08), 4 partial (GC-02, GC-07, GC-09, GC-10), 1 confirmed and deferred (GC-11), 3 refuted or covered (GC-12, GC-13, GC-14). Pass 1 of this record counted 15 rows by splitting two items; the table above merges them.

## Limits

- The nine documents are design records. Nothing here has run, and no ClamAV image of ours was tested.
- The vendor claims are `DOCUMENTED`. The plan treats each as a test to run on our own image (see the plan, items GC-07 and GC-08).
- No code was read, because no ingestion service code exists on main.
- Review pass 1 (Reviewer and Security Reviewer, `plan-review-v0.15-*-pass1-2026-10-25.md`) re-read the nine documents and found every cited line number correct.
