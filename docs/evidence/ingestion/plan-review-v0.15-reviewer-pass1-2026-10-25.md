# Reviewer, pass 1: ingestion plan v0.15 gap closure

| Field | Value |
| --- | --- |
| Role | Reviewer (lean guide Section 2A.2), a fresh subagent session; the harness did not show it an agent id |
| Model | `claude-opus-5-5` (requested by the planner session; not verified from the transcript) |
| Plan | `docs/evidence/ingestion/plan-v0.15-gap-closure.md` |
| Head reviewed | `24038d40052afda48039dfa07a618535cc6889fd` (PR 752), confirmed by the reviewer with `git rev-parse HEAD` |
| Date | 2026-10-25 |
| Verdict | **CHANGE_REQUEST**: 1 high and 14 medium material findings, 6 low, 1 info |
| Tier | A is correct; not raised |
| Security-relevant | Yes (verdict path, trusted-storage gate, release path, tenancy) |
| Shape | Mostly fits the short-plan shape and is under two pages. Short of 2A.1 in three places: the protected gates it touches are not listed with assertions and thresholds, the new gates have none (R9), and the validation plan is only "document checks and diff read". |

P is `plan-v0.15-gap-closure.md`; E is `gap-confirmation-2026-10-25.md`. Item labels (G1 to G11) are the labels used at pass 1; the revision renames them (R21).

## Findings

| ID | Sev | Location | Scenario | Suggested fix |
| --- | --- | --- | --- | --- |
| R1 | high | P:18, P:34 | Retro rescan must read bytes already `AVAILABLE`. Raw copies are deleted 24 h to 7 days after promotion (SLOs:40). Sandbox 3b gives scanner pools "nothing on the trusted zone" and plan Section 11 says raw credentials cannot read trusted objects. An `AVAILABLE` Restricted document from 30 days ago cannot be rescanned unless the build quietly gives scanners per-level trusted-zone read. P:34 says C10 hardening is unchanged and lists no new credential. | Name the read path: a per-level read-only trusted credential or a File Manager streaming interface. Amend sandbox 3b and C10, add it to boundary 4, add an EG72 case. |
| R2 | medium | P:18 | `scan_hold` is an ingestion overlay flag but File Manager owns trusted access (architecture:34). D42 carries the label, not flags. A flagged document is still downloadable through File Manager and its derived artifacts stay readable. | Amend D42 and D44 so File Manager enforces the hold. Add a kill-point test: hold set, File Manager read returns not-found. |
| R3 | medium | P:18, P:41 | The breaker trips at "more than 1% or more than 50". In a tenant with 99 documents, one true hit is 1.01%, the breaker trips and 0 are flagged. Real malware stays readable until a person acts. A mass true positive past 50 is also left readable. | Fail closed: hold-read every hit and page, with the breaker only suppressing status events. Or set a minimum absolute floor. State the trade-off for OD-2. |
| R4 | medium | P:18, P:22 | `scan_hold` has no exit, no state-age row and no failure row. A held document sits forever with no alert (invariant 8 in spirit). | Define the hold's dispositions, a D6 age row and its failure rows. |
| R5 | medium | P:19 | Allowlist scope and authority undefined. Tenant A's approver allowlists hash H; tenant B uploads H and it passes as clean. Unclear who may create entries and whether a platform operator may judge content at Confidential and above without break-glass. | Scope entries per tenant and per level. Name the creating role and its clearance. Add a cross-tenant case to `allowlist_bypass`. |
| R6 | medium | P:18, P:19 | Entries are pinned to the ruleset version, which changes several times a day. A released false positive is held again at the next version, so the 30-day expiry never matters. Whether retro rescan consults the allowlist is not stated. | Pin to the signature name or rule ID plus hash, with a version floor. State how retro rescan uses the allowlist. |
| R7 | medium | P:23, D35 | With `AlertExceedsMax` or `AlertEncrypted` on, clamd replies `Heuristics.Limits.Exceeded.MaxFileSize FOUND` (`DOCUMENTED`: clamd.conf man page and `libclamav/others.c`, via Context7). D35's four-way mapping calls that FOUND, so the document goes `QUARANTINED` instead of `REJECTED` (sandbox:89, F-19). An approver then allowlists a file that was never scanned. "Never turns a limit hit into clean" has no mechanism. | D111 maps `Heuristics.Limits.*` and `Heuristics.Encrypted.*` to policy `REJECTED`. The allowlist refuses those names. Add fixtures. |
| R8 | medium | P:19, P:22, E:25 | `QUARANTINED` expires to `QUARANTINED_FINAL` at retention (architecture:55; 14 days for Restricted). An uploader appeals on day 10, the sole approver acts on day 15, and the bytes are gone. E:25 says `QUARANTINED` has no bound but leaves out this expiry path. | An open appeal suspends retention expiry, or record the loss as an accepted risk. Correct E:25. |
| R9 | medium | P:16-26, P:50 | EG73 to EG77 have no assertion, method, proof class or pass threshold. EG77 has nothing at all. No new D or EG is assigned to a phase and the phase files are not in the amends list. `is-3.md` lists only EG21 to EG27, EG66, EG69, EG72, so IS-3 can close without EG75. | Add the gates as plan Section 13 rows with phase allocation. Add them to the phase files and Section 16. |
| R10 | medium | P:21, P:44 | An hourly `ingestion.usage.v1` broken down by level shows an Executive Only count +1 and its bytes to billing readers without clearance. An existence oracle (B5, invariant 17). `event_residue` checks field names only. | Fix the aggregation dimensions (tenant total only, or level-partitioned for enforcing consumers). Add a side-channel case to EG76. |
| R11 | medium | P:62 | If the rescan feature flag wraps the hold check, switching it off makes held malicious documents readable again. | Rollback never lifts an existing hold. Only a disposition clears it. |
| R12 | medium | P:56-58 | Allowlist revocation undefined. A restore to a point before a revocation brings the entry back and it is honoured until expiry. The EG71 extension has no threshold. | Add revocation with a custody record. Re-apply revocations after restore. Threshold: 0 revoked entries honoured. |
| R13 | medium | P:18 | One slot, a rescan keyed per document and version, several signature versions a day: 10,000 documents at 30 s each is about 83 h per pass, so the queue grows without bound. "1 of 4 global slots" across four level pools is undefined. | Coalesce to the latest version per document, set a completion bound or alert, say which pool gets the slot. |
| R14 | medium | P:10, P:18-26 | The plan amends records that are `APPROVED` (D1, D4, D6, D7, C10) and IS-0 gates already passed (EG2, EG3, EG6, EG8 at `82bd653`). After the build the threat model still says "APPROVED 2026-10-02, 86 threats" while holding an unapproved C16. | State the re-approval path for each amended record and re-run and record the IS-0 static gates. |
| R15 | medium | P:20, P:34 | YARA rule source, pinning, verification and version identity not stated. An unpinned community rule change can cause a storm or a silent miss. C15 covers only the ClamAV mirror and images. | Pin rules by digest through the mirror. Extend C15 and invariant 5. |
| R16 | low | P:20, P:42 | "Scan held" is undefined. It differs from `RETRY_WAIT` (F-13) and from `scan_hold`, and EG75's "100% end as Scan held" contradicts the F-13 retry path. Fail-closed either way. | Use the existing state names. |
| R17 | low | P:21 | "IDs and state only" conflicts with the level partitioning EG67 requires. | Allow the level in the event. |
| R18 | low | E:38 | The table has 16 rows and 7+5+1+3 = 16, but the text says 15 items. | Correct the count. |
| R19 | low | E:24 | G6a is not refuted: reviewer #2 is not onboarded (plan:617). It is an accepted risk (J1). | Relabel as covered by an accepted risk. |
| R20 | low | P:30 | Units 94 to 96 are LLM prompt-injection, moderation and PII controls, not document sensitivity detection. | Correct the citation. |
| R21 | low | P:16-26 | Item IDs G1 to G11 collide with threat-model G1 to G8, and "G3" already means the egress design (plan:11). | Rename the items. |
| R22 | info | P:25 | D113 has no gate and no notice number. The file name is not `plan.md` (guide 2.1). D106 to D114 and EG73 to EG77 also appear in gates 12 and 32 and the Public TLS plan, but the ingestion plan has its own numbering, so no material collision. | Optional. |

## Attacks tried that found no problem

Every cited line number in E checked out (plan 133, 204, 210, 217-221, 256, 518, 564, 617; architecture 53, 54, 59, 95-99; SLOs 121, 137; sandbox 35, 89; failure matrix 107; threat model 102). Counts are right (86 threats, 58 failure rows, 72 Exit Gates). No ID collides inside the ingestion documents (highest existing: F-58, C15, invariant 20, D105, EG72). G5 correctly refuted (D22, F-04, A5, 7-day keys). C-c correctly refuted (invariant 5). G1, G3 and G9 hold up: no YARA, allowlist, sunset, WORM anchor or rescan of `AVAILABLE` in any of the nine documents or the phase files. The G11 claim matches the ClamAV documentation. Tier A is correct. "Authorizes nothing, no owner authorization" is consistent with Section 12.

## Not checked

tusd hook behaviour (taken as `DOCUMENTED` only); whether units 60, 87 and 88 have packets; the ClamAV encrypted-PDF false-positive rate (`UNCONFIRMED`; owner: plan author; expiry: before the D111 build). No live or cluster checks, because none were needed.
