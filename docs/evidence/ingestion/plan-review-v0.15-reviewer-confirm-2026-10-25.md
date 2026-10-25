# Reviewer, confirm pass: ingestion plan v0.15 gap closure

| Field | Value |
| --- | --- |
| Role | Reviewer (lean guide Sections 2A.2 and 2A.6), the same subagent as pass 1, resumed; the harness did not show it an agent id |
| Model | `claude-opus-5-5` (requested by the planner session; not verified from the transcript) |
| Plan | `docs/evidence/ingestion/plan-v0.15-gap-closure.md` and its annex `plan-v0.15-gap-closure-annex.md` |
| Head reviewed | `ca2a17f70ef8601fe5d427881362512647e3a40a` (PR 752), confirmed by the reviewer with `git rev-parse HEAD` |
| Date | 2026-10-25 |
| Pass | Final allowed pass for this role under Section 2A.2 (two passes per role) |
| Verdict | **CHANGE_REQUEST**: all 22 pass-1 findings fixed; 6 new medium findings, 4 new low |
| Independence | Did not read the Security Reviewer's file. The pass-1 record matches what the reviewer reported. |

P is the plan; A is the annex; E is `gap-confirmation-2026-10-25.md`.

## Status of R1 to R22

All 22 are **FIXED**, with these pointers: R1 A:22 and P:34 (but see R23); R2 A:12 and A:45 (but see R24); R3 A:25 and P:42; R4 A:13-17 and A:84 (but see R25); R5 A:30-31 and P:43; R6 A:30 and A:33; R7 A:39, A:30, A:46; R8 A:29 and E:25; R9 A:50-57 and A:84; R10 A:62 and A:55 (residual: R29); R11 P:64 and A:16; R12 A:31, A:34, P:60 (but see R30); R13 A:23-24 (but see R31); R14 A:84; R15 A:41; R16 A:39; R17 A:61; R18 E:37; R19 E:32; R20 P:30; R21 P:16-26 and E:12; R22 P:25 and A:57.

## New findings

| ID | Sev | Location | Scenario | Suggested fix |
| --- | --- | --- | --- | --- |
| R23 | medium | A:22, P:34 | A pre-signed URL is a bearer token. A per-work-item grant passed as a Temporal activity input is stored in history; payload encryption covers Restricted and above only (D103). An operator can open a Public or Internal trusted object within 5 minutes without break-glass. The grant also breaks invariant 12 if logged. The signer's credential scope is not stated: one ingestion worker holding trusted-zone read for every level, beside its raw-zone credentials, breaks per-level separation (access decision 11, plan Section 11). | Signer credential per level, read on one prefix only, separate from raw credentials. The grant is passed in memory only, never persisted or logged. Add an EG73 residue case. |
| R24 | medium | A:12, A:45, A:52 | File Manager learns of a hold only through `document.held.v1` via the outbox relay. The relay retries but never dead-letters, so with NATS down (F-33) for 2 hours File Manager serves the held file for 2 hours. That breaks invariant 21 and EG73's "0 served while held". F-62 is named but has no behaviour. | File Manager checks the hold synchronously, or set a bounded staleness: File Manager fails closed when its hold view is older than X, like the revocation lag. Give F-62 that behaviour and test it. |
| R25 | medium | A:14 | A confirm sends an `AVAILABLE` or `PROCESSING` document to `QUARANTINED` through TX9. `AVAILABLE` is terminal and transitions are enforced in the database (architecture:59, 122), and TX9 moves raw to quarantine while the raw copy is gone. A confirmed hit fails the transition or lands in `reconciliation_required`. Removing the File Manager registration and stopping an in-flight workflow are undefined. | Define the new transitions and a trusted-to-quarantine move (deregistration, workflow cancel, derived artifacts). Add a failure row and a kill point. |
| R28 | medium | A:53, A:52 | EG74 (IS-3) and EG73 (IS-4) both require a restore drill. Restore procedures D71 and harness D72 are IS-6. IS-3 cannot close, or its restore cases get skipped. | Move the restore parts into EG71 (IS-6), or move these gates. |
| R30 | medium | A:34, P:60 | After a restore, holds are replayed from a 7-day stream. Restore to 10 days ago: a hold set on day 9 is lost and the document is served until the full rescan reaches it, up to about 83 h by A:24. That breaks invariant 21 and EG73's "survives a restore". | Keep durable hold records outside the restored database (custody/WORM path or object metadata), or deny reads of documents with stale verdicts until rescanned. |
| R31 | medium | A:24, OD-2 | Scans run 4 at a time globally (SLOs:121), across 4 level pools, one file per pod. Reserving 1 slot per pool for rescan reserves all 4; admission scanning stalls and P:42's "admission latency within SLO" fails. "Reserved" also contradicts "lowest priority". | Make it a cap (at most 1 rescan per pool, only while admission work is idle), or raise pool sizes. Put the numbers in the capacity amendment. |
| R26 | low | A:39 | Heuristic classes other than Limits, Encrypted and Broken (for example `Heuristics.Phishing.*`, `Heuristics.OLE2.*`) have no mapping. | Map every `Heuristics.*` explicitly. |
| R27 | low | A:29 | Unlimited appeals that each suspend expiry can fill the 15 GiB quarantine cap (SLOs:124). The age alerts limit this. | One appeal per document, with an upper bound. |
| R29 | low | A:62 | A new disclosure residual is accepted "under B14" without an owner decision. | Add it as an owner decision; a row if accepted. |
| R32 | low | A:84 | D106 to D114 have no phase. `is-5.md` (D112) is not on the amend list. | Assign phases. |

## Attacks that found nothing

New IDs do not collide (C16 to C18, G9, A10, F-59 to F-65, EG78). Gate rows have an assertion, method, proof class, threshold and phase. The breaker cannot suppress a hold. The heuristic class cannot be allowlisted. A cross-tenant allowlist entry is refused. The rollback flag cannot lift a hold. Totals in E match its table. Line citations still hold. Tier A is still correct; security-relevant: yes. Still the short-plan shape (about one page plus a two-page annex).

## Not checked

tusd HEAD and PATCH authorization (A:66, `UNCONFIRMED`; the plan names an owner and an expiry). Whether the exceeds-maximum heuristic covers the scan-time limit (A:40). How work items actually reach the scanners; R23 assumes Temporal, and if they arrive another way the persistence risk moves with them. No live checks.

## Reviewer's next step

Under Section 2A.6 the author stops and asks the owner in PR 752 to decide R23, R24, R25, R28, R30 and R31: one more revision with an owner-typed reason (2A.5), or acceptance with a ledger row.
