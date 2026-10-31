# CS-1b-A plan review, revision 3.2.0, pass 5 of 11

| Field | Value |
| --- | --- |
| Plan | `docs/plans/capability-spec-cs1b-plan.md`, revision 3.2.0 (CS-1b-A) |
| Packet commit | `3ee450c802ad046414d83b1fda22ca081d9d6a41` (PR #723); plan blob `5d3b783b16510bdad26d4a240dd264a74e8bf6a7` |
| Pass | CS-1b-A review pass 5 of 11 (review Seq 11); Full Context Review, intended as the final one |
| Reviewer | Reviewer role; top-level session `c9935f72-6a46-4549-b162-8609c64fd170` started by the owner (row O120); `claude-opus-5-5`; took part in no earlier pass and wrote none of the packet |
| Date | 2026-10-23 |
| Verdict | `APPROVE_WITH_FIXES`: 5 Low material findings, all text changes; nothing Medium or higher; not clean, so this pass cannot be the final Full Context Review |

Checks (VERIFIED): both lints pass on an export of `3ee450c8`; the registry parses (8 entries); the planner model from the transcript of session `f83b1812-609e-4542-a50b-3d3113ee5c80` (1006 `claude-opus-5-5` entries, 2 harness `<synthetic>`, no other model; it names `3ee450c8`); PD-1 to PD-18 cite rows on main whose PR merge times match the Closed (UTC) cells; row O125 is on main; `units.yaml` meets the strict-loader rules and unit 57 is `ACTIVE`; main today lints no renamed, re-cased or `Docs/` plan (git repo in WSL). Prior findings: B2, B4 to B7 and L-A, L-B, L-D fixed; B1 partly fixed (L1); B3 fixed for pure moves; B8 fixed in Section 14's first bullet but contradicted elsewhere (L4); L-C fixed for the file, not a parent folder (L3).

## Material findings

| ID | Severity | Finding | Fix |
| --- | --- | --- | --- |
| L1 | Low | EG.CSB.0: Section 8.7 rows naming unit 57 carry no gap IDs and no rule maps them to Section 8.6; multi-unit rows (T-01.4, T-02.4, T-02.5-7, T-03.1, T-03.4-5, T-03.6-8, T-05.5) do not say who owns what; F5 and F29 disagree between 8.6 and 8.7; a function with no gap has no line form | The method states the 8.7 to 8.6 join rule, ownership by the 8.6 Owning unit cell, and the form for a gapless function |
| L2 | Low | Check 5: splitting tokens on non-alphanumerics makes `IN_PROGRESS` and `NOT_STARTED` unmatchable; path-valued fields are checked, and 32 paths on main hold a banned token, while Section 3.3 forbids weakening the check | Match banned terms as consecutive token runs with a negative case; exclude path fields or add a residual |
| L3 | Low | The step's regular-file check looks at the last path component only; with `tests` symlinked to `evil/` the check passed (reproduced in WSL); same for `scripts/` | Require `realpath -e` to equal the literal workspace path; add an EG.CSB.1 case |
| L4 | Low | Section 14's order line ("each can be reverted alone") contradicts the repair-forward rule after D2 merges; the Section 6 Repair cell still says revert | Reword the order line and align the cell |
| L5 | Low | Line 19 says 2.1.0 to 3.2.0 are each in the provenance record; it stops at 3.1.0 | Add the rows or reword |

Optional: archiving with an edit (the 2026-10-07 `R098` move) now fails the lint, so state the pure-move or `docs/evidence/` route; the step needs `--name-status -z`; pure moves into `docs/plans/` skip the integrity lint, and "under `docs/plans/`" needs a depth; a pure re-case outside `docs/plans/` is not linted, contrary to the wording; the T-7 disposition is stale; state that the 28 threshold is a literal in `ci.yml`; add a symlinked requirements-file case; state the remaining review and builder budget; a mis-cased nested `docs/Plans/` is not refused. Blocked attacks: a root `ensurepip.py` (venv runs ensurepip with `cwd=env_dir`), the classifier and schema path, steps before the catalog step, the base-comparison of renamed plans, agent-merge wording. Not covered: nothing ran on a GitHub runner or on Python 3.12; the method text and the D2 seed do not exist yet.

This record is not an approval, a ledger row or a maturity claim.
