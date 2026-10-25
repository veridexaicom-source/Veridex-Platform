# Reviewer, final confirm pass: ingestion plan v0.15 gap closure

| Field | Value |
| --- | --- |
| Role | Reviewer (lean guide Sections 2A.2, 2A.5 and 2A.6), the same subagent as passes 1 and 2, resumed once after a usage-limit interruption; the harness did not show it an agent id |
| Model | `claude-opus-5-5` (the API error text names this model; the transcript was not otherwise inspected) |
| Plan | `docs/evidence/ingestion/plan-v0.15-gap-closure.md` and its annex `plan-v0.15-gap-closure-annex.md` |
| Head reviewed | `06353304c77c983ca655e1bfbe6cd9ae6914f274` (PR 752), confirmed by the reviewer with `git rev-parse HEAD` |
| Date | 2026-10-25 |
| Pass | The extra pass the owner allowed under Section 2A.5 (reason quoted in the pull request) |
| Verdict | **CHANGE_REQUEST**: every earlier medium finding is fixed; revision 3 adds two new medium findings (R33, R34) and three low |
| Independence | Did not open the Security Reviewer's files. |

P is the plan; A is the annex.

## Status of earlier findings

| ID | Status | Where |
| --- | --- | --- |
| R23 | FIXED (but see R34) | A:24-25; EG73 at A:71 |
| R24 | FIXED | A:12, A:64, A:71 |
| R25 | FIXED (but see R33) | A:34-43, A:77 |
| R28 | FIXED | A:72, A:79; P:60 |
| R30 | FIXED | A:18, A:53, A:79 |
| R31 | FIXED | A:29; EG73 threshold |
| R26 | FIXED | A:58 |
| R27 | PARTLY FIXED (low, does not block): one appeal per document, but no upper bound on how long it suspends expiry | A:47 |
| R29 | FIXED | P OD-5; A:84 |
| R32 | FIXED | A:107 |

## New findings

| ID | Sev | Location | Scenario | Suggested fix |
| --- | --- | --- | --- | --- |
| R33 | medium | A:34-40, A:111 | `RecallDocument` step 4 copies the trusted object into that level's quarantine zone, which needs trusted read plus quarantine write. The plan names no identity for it. The per-level signer can only read single objects, and A:111's list of Section 12 credentials leaves recall out. A build that gives the recall worker one credential with trusted read and quarantine write on every level means one compromise reads every level, breaking the per-level separation of access decision 11 and EG65. | Name a per-level recall identity, or reuse the signer's grant plus the pool's existing quarantine-write credential. Add it to A:111 and add an EG65 case. |
| R34 | medium | A:25 | The scanner pod "authenticates to the signer over the authenticated service channel" and the signer checks that "this work item is assigned to this pod". Scanner pods have no service-account token (sandbox:50, :134) and the workload mTLS mechanism is undecided (threat S4, accepted until IS-7). EG73 runs at IS-4, so the pod has no identity to present. Either the build mounts a token, against the approved sandbox hardening, or the signer trusts network position, in which case a compromised pod in a pool can ask for grants on other work items at its level. | Name the mechanism, for example a one-time nonce bound to the work-item lease and checked by the signer, or a projected token with the signer as its only audience, with sandbox section 2 amended to match. Link it to S4. |
| R35 | low | A:18 | The journal is append-only with no delete permission and holds allowlist creator IDs. No retention is set, which conflicts with the D6 rules on erasure and audit records without personal data. | Set a journal retention and keep personal data out. |
| R36 | low | A:53, A:79 | Every restored verdict predates the restore point, so after a restore the whole library is read-denied. "Until reconciled" is undefined; if it means a full rescan the outage could last about 83 h. | Define reconciliation as the journal replay and bound it. |
| R37 | low | A:48 | OD-4a lets a named-signature finding be released to trusted storage. Invariant 4 says infected content never enters trusted storage, and OD-4a does not amend it. | Have OD-4a amend the wording of invariant 4 too. |

## Attacks that found nothing

New IDs do not collide with anything in the ingestion documents or phase files (D115, EG79, K14, K15, F-66, F-67, C19, TX10, OD-4a, OD-4b, OD-5). Recall step order keeps invariant 13. A crash at K14 or K15 converges, given idempotent steps and the hold staying in force. The hold is written to the journal before it is acknowledged; if the database commit fails afterwards, the leftover record only makes things stricter. A NATS outage cannot extend serving beyond the 5-minute lag. The grant cannot leak through Temporal, the database or logs as specified. The rescan cap cannot starve admission for longer than one file's scan. An allowlist entry cannot cover a `Heuristics.*` name or a Go rejection, and revocations survive a restore through the journal. The usage floor and rounding make a one-upload day look like an empty day (the rest is OD-5). Gate rows are complete. Tier A is still correct; security-relevant: yes. Still the short-plan shape.

## Not checked

tusd HEAD and PATCH authorization (`UNCONFIRMED`, with an owner and an expiry). Whether the exceeds-maximum heuristic covers the scan-time limit (`UNCONFIRMED`, same). Whether MinIO replication alone meets the recovery point the journal needs. No live checks.

## Reviewer's next step

Under Section 2A.6 the builder asks the owner in PR 752: accept R33 and R34 with a ledger row, or authorize the two small fixes and a further confirm.
