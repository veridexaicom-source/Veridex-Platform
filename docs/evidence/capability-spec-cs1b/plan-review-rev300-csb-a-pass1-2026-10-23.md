# CS-1b-A plan review, revision 3.0.0, pass 1 of 11

| Field | Value |
| --- | --- |
| Plan | `docs/plans/capability-spec-cs1b-plan.md`, revision 3.0.0 (CS-1b-A after the split of row O124) |
| Packet commit | `5fc6549a50678b79c726363259fa8817492c5fda` (PR #723) |
| Pass | CS-1b-A review pass 1 of 11 (review Seq 7); Full Context Review, intended as the final one |
| Reviewer | Reviewer role; top-level session `cc614d65-b617-4411-ab5f-a3848046a694` started by the owner (row O120); `claude-opus-5-5`; took part in no earlier pass and wrote none of the packet |
| Date | 2026-10-23 |
| Verdict | `CHANGE_REQUEST`: 4 Medium and 4 Low material findings; this pass cannot be the final Full Context Review |

The report was pasted to the planner session by the owner; the reviewer's own full record is in its session scratchpad. Checks: both plan lints pass on an export of `5fc6549a`, also with `--base` against 2.5.0, 2.4.0 and main; the bundle validator passes; the registry parses (8 entries, all `active`); the planner model is VERIFIED from the transcript (939 `claude-opus-5-5` entries, 2 harness `<synthetic>`, no other model); PD-1 to PD-18 cite merged pull requests at the stated times; the step placement holds against ci.yml.

## Material findings

| ID | Severity | Finding | Fix |
| --- | --- | --- | --- |
| A1 | Medium | `.markdown` renames are listed but never linted: `is_plan` accepts only `.md`; a broken renamed `.markdown` plan and a new broken `.markdown` plan pass every lint call (reproduced). The gate's "listed" threshold passes while the goal fails | Drop `.markdown` and add a residual, or extend `is_plan` with mutation tests; threshold "the step fails on a deliberately broken renamed plan" |
| A2 | Medium | Check 5 bans words the catalog must use: `DEFERRED` and `WITHDRAWN` are unit states, and D2 uses `deferred` and `withdrawn` as status values; the matching rule is undefined; check 4 lost the "feature out of scope" case | Define the banned list, the allowed lifecycle values and their fields, and the matching rule; add the out-of-scope check with a negative case |
| A3 | Medium | "A tampered pip cache cannot change the result" is false: an extra package from a tampered wheel survives `--force-reinstall --no-cache-dir` and its `.pth` runs under `python -I` (VERIFIED locally; the CI route ASSUMED); no gate tests it | Run the test in a fresh venv without system site-packages and add a case that plants a `.pth` before the step; or narrow the claim and accept the risk by row |
| A4 | Medium | EG.CSB.0's "re-run diff empty" cannot be run: the input is not a named file and no comparison form is defined | Name the input file and section, a normalised list format, the diff command and the pass rule |
| A5 | Low-Medium | Some 1.x carried findings are marked "Fixed" by text the split removed (T2-2 to T2-5, T2-11 to T2-14, T2-17, T2-24, R136-1 to R136-3, T-6, T-8); row O124 moves only findings of passes 1 to 6 | Mark them "moved to CS-1b-B"; the owner's acknowledgement row confirms O124 covers them |
| A6 | Low | The provenance record has no rows for 2.5.0 or 3.0.0 | Add both |
| A7 | Low | The D.CSB.1 rollback has no verification step, and the revert deletes the protected test without saying who writes that change | Name the author; add a CI check on the revert pull request |
| A8 | Low | The T-9 resolved-path refusal is only in the dispositions table | Add the rule to Section 8.3 and a negative case for a symlinked parent directory |

Earlier findings: most against D.CSB.0 and D.CSB.1 are fixed; partly fixed are pass 6 F2 (now A3), pass 6 F3 (now A1) and T2-20 (part of A2); pass 5 F11 regressed (A6). The split removed nothing D.CSB.0 or D.CSB.1 needs.

This record is not an approval, a ledger row or a maturity claim.
