# CS-1b-A plan review, revision 3.1.0, pass 3 of 11

| Field | Value |
| --- | --- |
| Plan | `docs/plans/capability-spec-cs1b-plan.md`, revision 3.1.0 (CS-1b-A) |
| Packet commit | `f2328ee751d80f8fa0d677e4c5caf52a66f2a526` (PR #723) |
| Pass | CS-1b-A review pass 3 of 11 (review Seq 9); Full Context Review, intended as the final one |
| Reviewer | Reviewer role; top-level session `88b0c92b-febb-402b-b96a-307111c12cf1` started by the owner (row O120); `claude-opus-5-5`; took part in no earlier pass and wrote none of the packet |
| Date | 2026-10-23 |
| Verdict | `CHANGE_REQUEST`: 1 Medium and 7 Low material findings, all text changes; this pass cannot be the final Full Context Review |

The report was pasted to the planner session by the owner. Checks: both lints pass on an export of `f2328ee7`, the template lint also with `--base` against main, 3.0.0 and 2.5.0; the registry parses (8 entries); the planner model is VERIFIED from the transcript (982 `claude-opus-5-5` entries, 2 harness `<synthetic>`, no other model); PD-1 to PD-18 cite rows on main with matching merge times; the exact Section 3.1 step, run in WSL Ubuntu (Python 3.14; CI uses 3.12) against a fake checkout with hostile `conftest.py`, `pytest.ini` (`--co`) and `yaml.py`, ran 1 test and failed it, and the virtual environment held exactly the 11 pinned packages. Earlier findings A1 to A3, A5 to A8, M1, L1 and L4 are fixed; A4, L2 and L3 are partly fixed (B1, B4, B3).

The reviewer disclosed that one command ran `git init -q` in the main checkout by mistake; on an existing repository that only re-initialises, and the planner confirmed afterwards that the checkout's branch, remote and files were unchanged.

## Material findings

| ID | Severity | Finding | Fix |
| --- | --- | --- | --- |
| B1 | Medium | EG.CSB.0's re-run cannot be done: the list form needs source gap IDs, but no Section 8.7 row naming unit 57 has any; they are in Section 8.6 (`F1-F3, F7`; `F4, F14`; `F5`; `F8`; `F24`) | Name Sections 8.6 and 8.7 as input; define range expansion, rows shared by several units, and several gaps per line |
| B2 | Low | Check 5 skips free text, so "Verified and done" in a description passes, while Invariant 1 still claims no such claim exists | Narrow Invariant 1 to structured fields and add a residual, or check free text |
| B3 | Low | Main today lints no renamed plan; under 3.1.0 a pure move is linted, so moving or archiving an older plan fails CI (reproduced on the 2026-10-07 archive move); Section 12's "as before" is wrong | Correct Section 12 and state what to do |
| B4 | Low | `Docs/plans/evil.md` is listed but passes the lint unchecked, because the lint needs an exact-case `docs` folder | Narrow the claim and add a residual, or fail such paths |
| B5 | Low | Whether added files and edited renames stay in the changed list is unstated; read literally, added plans drop out of the `--base` and integrity calls | Changed list A, M, T and R; added list A plus R below 100 percent; pass `-M` explicitly |
| B6 | Low | Row O125 is not cited and the preflight still marks that acknowledgement as missing | Cite O125; mark the row `PRESENT` |
| B7 | Low | The EG.CSB.1 registry title still says 25 and 7 | Update it |
| B8 | Low | Rolling back D.CSB.0 says "D2 then waits again", which fails once D2 has merged | State the rollback after D2 merges |

Optional (8 in the reviewer's record), including: T2-10 is answered by rows O115 and O122, and T2-23 moves to CS-1b-B. Not covered: nothing ran on a GitHub runner or on Python 3.12; the method text and the D2 seed do not exist yet.

This record is not an approval, a ledger row or a maturity claim.
