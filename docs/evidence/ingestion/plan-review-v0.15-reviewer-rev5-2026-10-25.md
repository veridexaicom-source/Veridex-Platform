# Reviewer, confirm pass on revision 5: ingestion plan v0.15 gap closure

| Field | Value |
| --- | --- |
| Role | Reviewer (lean guide Sections 2A.2, 2A.5 and 2A.6), the same subagent as the earlier passes, resumed; the harness did not show it an agent id |
| Model | `claude-opus-5-5` (named in an earlier API error for this agent; the transcript was not otherwise inspected) |
| Plan | `docs/evidence/ingestion/plan-v0.15-gap-closure.md` and its annex `plan-v0.15-gap-closure-annex.md` |
| Head reviewed | `c296119d13b18f8d6f361b25546de46b181f43c8` (PR 752), confirmed by the reviewer with `git rev-parse HEAD`; it read the full plan and annex and the diff from `13aff36f` |
| Date | 2026-10-25 |
| Pass | The extra pass the owner allowed under Section 2A.5 for revision 5 (reason quoted in the pull request) |
| Verdict | **CHANGE_REQUEST**, for one medium finding (R45) that the reduction introduced; the fix is one sentence. Removal cleanliness: clean. |
| Independence | Did not open the Security Reviewer's files. |

P is the plan; A is the annex.

## Removal cleanliness: clean

No remaining text depends on a hold, recall, grant, watermark, signer, EG73, EG79, D106, D115, K14, K15, F-59 to F-62, F-66, F-67, C16, C19, TX10 or invariant 21. Each appears only in a statement that it moved (P:7, P:31, A:6) or in the reservation list (A:34, A:46, A:80). The allowlist journal stands on its own (A:11) and its restore story is complete: rebuild, suspend, and no entry honoured if the journal is unreadable (A:20, A:46, P:57). The false-positive release refers to the existing D39 rescan instead of the removed one (A:16). The hand-off (A:22) is one-way and asks nothing of v0.15. RA-1 and OD-6 cover the lost rescan, including documents scanned while YARA was off (P:31, A:28). EG77 is reduced to the review age and stays testable (A:43, IS-6, matches D110). The ID reservation (A:80) is consistent with A:72's numbering: F-63 to F-65 used, the rest reserved.

## New findings

| ID | Sev | Location | Scenario | Suggested fix |
| --- | --- | --- | --- | --- |
| R45 | medium | P:49 | Revision 4 treated EG73 to EG79 as protected (verdict path, release path, tenancy). Revision 5 protects only EG74 and EG75 and drops "tenancy". EG76 asserts level partitioning and no existence oracle by size, timing or a single upload, which is an access-control and tenancy gate (2A.4). Under revision 5 the builder may write the EG76 side-channel test, and a weak test lets a level-existence leak pass. A silent loss of protection, and it is security, so at least medium. | List EG76 as protected (tenancy). |
| R44 | low | P:44 vs P:49, A:57-68 | GC-08 adds a `staging_per_level` case to EG65, an existing protected gate. EG65 is missing from "Protected gates touched" and from annex section 8, where its row went out with GC-01. | Add an EG65 row with the per-level staging case. |
| R42 | low | A:19, A:22 | With OD-4b "no" and retro rescan not yet built, the allowlist (D107, the journal bucket and its Section 12 secrets) has no consumer in this plan. That conflicts with "no dead code" in AGENTS Section 11. | Make building D107 and the journal conditional on OD-4b being yes, or on v0.16 being approved. |
| R43 | low | P:31, OD-6 | RA-1 ends only when v0.16 reaches Verified, with no dated expiry. EG61 requires an expiry, and the plan does not say whether IS-8 or real-tenant admission may proceed with RA-1 open. | Give RA-1 a dated expiry, or make it block IS-8 closure. |

Earlier lows on the remaining text: R27, R35 and R37 stay fixed (A:15, A:11, A:16). R39 to R41 went out with GC-01.

## Attacks that found nothing

Searched both files for every removed term and ID: only move notes and reservations remain. The release rule with OD-4a undecided still refuses every release (A:16), and EG74's refusal cases test cleanly either way. An unreadable journal fails closed. Retention and personal-data rules for the journal are intact. The usage floor and the hint at one hidden upload at the floor are disclosed under OD-5. The verdict order and the ban on clean for any `Heuristics.*` name are unchanged. Phases for D107 to D113 are consistent with the gate phases. No reserved ID is reused. Tier A is still correct; security-relevant: yes. Still the short-plan shape.

## Not checked

`plan-v0.16-retro-rescan.md` (PR 753, out of scope; not present on this commit). MinIO object lock and replication recovery point (`UNCONFIRMED` in the plan). tusd HEAD and PATCH authorization (`UNCONFIRMED`). Whether the scan-time heuristic exists (`UNCONFIRMED`). No live checks.

## Reviewer's next step

The builder raises R45 with the owner in PR 752: authorize the one-sentence fix (EG76 protected) plus a confirm, or accept R45 with a ledger row. The lows can go in the same edit.
