# Planner hardening log: VERIDEX-PLAN-STANDARD-8-ACTIVATION revision 1.0.0

Role: Planner (Claude Code session `cbc7fa6f-10a8-4e3d-931d-1763287cc07e`, model `claude-opus-5-5`). This is the Planner's own `AGENTS.md` Section 14 hardening loop on the plan, not an independent review. It counts toward no review cap.

Plan file: `docs/plans/veridex-plan-standard-8-activation.md`. Draft input: local commit `08c40268` on branch `docs/standard-docs-tier-c-draft`, base main `66647b7b`.

## Round 1 (weaknesses found in the first full draft)

| # | Weakness | Fix |
| --- | --- | --- |
| 1 | The plan lint ignores files outside `docs/`, so the store check could not lint a plan-store plan | D.PS8.4 adds an option to lint a named file as a plan; EG.PS8.4 tests it |
| 2 | The approval index file was not on the owner-merge list, so an agent merge of an index row broke no written rule | Section 6.1 item (3) adds it to the lists of rows O121 and O126 |
| 3 | Pushing the plan store to a backup remote is a write to a shared system, which the draft did not account for | PD-2 option A ramifications |
| 4 | EG.PS8.9 required the activation row to stay the last ledger row, which later rows would break | Reworded: it follows every row on main at the candidate's base |
| 5 | The reviewed SHA of this plan is unreachable from main if its PR is squash-merged, so its approval record would fail | Section 2: merge commit required (PRs #740 and #742 used merge commits) |
| 6 | "No plan-store record is edited" contradicted the owner report kept current until approval | Section 3.3: no history rewrite; every change is a new commit |
| 7 | A build pull request could omit its plan reference and escape the index match | R-6 added; EG.PS8.7 tightened in round 2 |
| 8 | PR #741 was treated as a possible CI blocker | Checked: the quoted-paths test is in no workflow; Section 2 updated |

## Round 2 (attacks on the round 1 fixes)

| # | Attack | Result and fix |
| --- | --- | --- |
| 1 | Lint a plan-store plan with fix 1: are the Section 8 revision rules (no deleted or reused decision ID, no reopened decision, revised time forward) checked? | No: they read this repository's git. D.PS8.4 now reads them from a named repository and EG.PS8.6 tests each against the previous store commit |
| 2 | Write `Canonical plan/phase: see plan` with no reference | Passed R-6's control. EG.PS8.7 now accepts only N/A with a reason, a `docs/` path or a plan reference |
| 3 | Run EG.PS8.8's force-push test against the real backup | A misconfigured backup would be rewritten, and the push needs authorization. Replaced by a read of the protection setting by or for the owner |
| 4 | Follow the dependency column | D.PS8.3 and D.PS8.9 depended on each other (a cycle, against standard Section 3). D.PS8.9 now depends on D.PS8.1 only |
| 5 | Ask who implements the static gates EG.PS8.1, EG.PS8.2 and EG.PS8.9 | Unassigned. Protected Gate Ownership now names them |
| 6 | Read the draft-defect table for severities | It had none. A Planner-severity column was added; reviewers set the binding ones |

## Round 3 (attacks on the round 2 fixes)

| # | Attack | Result and fix |
| --- | --- | --- |
| 1 | The stricter canonical-plan rule runs on every pull request; do open pull requests then fail on their next push? | Possibly. EG.PS8.7 now requires every open pull request body at build time to pass, or the failures listed for the owner |
| 2 | Append a forged approval commit to the store's main; does reachability catch it? | No: reachability proves history, not identity. Left to PD-6 (option C recommended) and residual R-1 |
| 3 | Merge an index-row pull request as an agent | Not technically blocked: one account merges everything (read 2026-10-23). Residual R-1, the same as under 7.0.0 |

## Left open

- Approval identity (PD-6, R-1, R-2), store reach (PD-2, R-3), Tier C judgement (PD-3, R-4), timeline (PD-5, R-5) and omitted plan references (R-6) need the owner's decisions or stay as residual risks.
- The plan is about 340 lines against the standard's target of about 150. Seven open decisions and nine deliverables account for most of it.

## Revision 1.1.0 (Planner revision 1 of 2, answering plan review pass 1)

Same Planner session and model. Input: records `plan-review-pass1-adversarial-2026-10-23.md` (RF-1 to RF-19) and `plan-review-pass1-security-2026-10-23.md` (SF-1 to SF-14), both REQUEST CHANGES on head `5c898642`. Every fix is mapped in the owner report of PR #743. This log lists only what the Planner's own loop found in the revision.

| Round | Weakness found in the revision | Fix |
| --- | --- | --- |
| 1 | The store check's index match read this repository's local main, which any session can edit | Reads `refs/remotes/origin/main` after a fetch and is marked advisory; CI's read at the pull request's base is the binding match |
| 1 | The approval date in a build pull request was not compared with the index row | EG.PS8.7 fails a differing approval date |
| 1 | The PD-3 B diff check had no source of tier and paths for a plan kept in this repository (PD-7 A) | Reads its latest approval record at the base commit |
| 1 | "Review record" in the store was undefined, so add-only and severity checks had nothing to parse | Section 8.2 defines it: every other file in the plan's folder, with an ID and Severity findings table |
| 1 | Sharing the secret patterns changes `scripts/lint-secret-register.py`, a security-controlling path the deliverable did not list | Listed in D.PS8.6; EG.PS8.6 proves it still fails a key block |
| 1 | New approval-record fields could break records already on main | Required only for records made under 8.0.0; 0 records exist on main |
| 1 | The exemption for items under O90 exception B made the phrase scan depend on a moving set | The scan covers only the standard and the D.PS8.2 files, so no exemption is needed |
| 1 | Retired phrases could collide with the PD-7 A wording for in-repo plans | The in-repo path is worded without them |
| 1 | EG.PS8.8 asked for a shell state nobody can show | The owner records it |
| 1 | The registry insert put D.PS8.10 mid-file, which reads as an edit of an append-only file | Moved to the end with a comment |
| 2 | R-1 did not name the two-step route (merge a forged index row, cite it later) | R-1 names it; no technical fix exists while one account merges everything |
| 2 | A test of the shared secret function that adds a tracked key fixture would trip the real lint | EG.PS8.6 uses a temporary repository |
| 2 | The revised time was first written ahead of the clock (RF-13 again) | Set at the last edit, before the commit |

Left open: the owner's ten decisions; residual risks R-1, R-6, R-7 and R-8 proposed for acceptance with expiry 2027-01-31; the timeline to 2026-10-31 is now unlikely. The plan is about 410 lines.
