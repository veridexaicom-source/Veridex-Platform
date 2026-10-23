# CS-1b plan review, revision 2.3.0, pass 3 of 11

| Field | Value |
| --- | --- |
| Plan | `docs/plans/capability-spec-cs1b-plan.md`, revision 2.3.0 |
| Packet commit | `4ae1cc977d87f2628c987677b864cb34ea41e8d9` (PR #723) |
| Pass | Tier A review pass 3 of 11; Full Context Review |
| Reviewer | Reviewer role, `claude-opus-5-5`; took part in no earlier pass and wrote none of the plan; a subagent (`agent-abb4b77f1572eceb9`) of the planner session `f83b1812-609e-4542-a50b-3d3113ee5c80`, sharing its scratchpad (finding M8) |
| Date | 2026-10-23 |
| Verdict | `CHANGE_REQUEST`: 2 High and 11 Medium/Low material findings |

Checks: lint (with and without `--base`), integrity and bundle validator pass; blob `b89cb718` and commit `0a94f456` VERIFIED; planner model VERIFIED from the session transcript (683 `claude-opus-5-5` entries, no other model; it names the 2.1.0 to 2.3.0 commits); PD-1 to PD-12 records exist with matching merge times; `-c /dev/null` and `--no-renames` work as specified.

## Material findings

| ID | Severity | Finding | Fix |
| --- | --- | --- | --- |
| H1 | High | Replacing "must keep declaring 6.0.0" with a downgrade-only guard lets a plan move to 7.0.1, 8.0.0 or 7.0.0-rc and escape the map and every 6.0.0 rule (reopens T2-4) | Closed set of known versions; a base at 6.0.0 or later may declare only 6.0.0 or the active version; unknown versions fail (`VERSION_UNKNOWN`); mutations 7.0.1, 8.0.0, 7.0.0-rc |
| H2 | High | The earlier unisolated step "Unit-test the plan linters" loads a pull request's `tests/conftest.py`, which can plant a `.pth` in site-packages; the isolated catalog step then passes a broken catalog (reproduced). `PYTEST_ADDOPTS` and `PYTEST_PLUGINS` also defeat the command | Move the step before any step that runs repository code, with its own pinned install, and clear `PYTEST_ADDOPTS` and `PYTEST_PLUGINS`; or state the accepted risk correctly within O115; add a whole-job EG.CSB.1 case; correct Sections 9, 11 and 15 |
| M1 | Medium | After rollback, a revised 7.0.0 packet must move to 6.0.0 but the kept guard refuses it | State the post-rollback rule; add the fixture |
| M2 | Medium | EG.CSB.4 (rollback, a governance gate) is marked unprotected | Protected; gate-test session; ownership table |
| M3 | Medium | The scoped search misses `-v6` pointers, the standard's own cells, test paths, hash pins and the lint's `CANONICAL_TEMPLATE` | Widen the search; search the old SHA-256 pins; name `CANONICAL_TEMPLATE` with a mutation |
| M4 | Medium | The allowed hunks omit the Section 11 template and profile link lines; the `-v7` profile is not allowlisted | Add them; diff the `-v7` profile |
| M5 | Medium | `tests/test_check_agent_contract.py`, and likely `tests/test_build_phase_adapters.py`, change at activation but have no gate owner | Give them to the gate-test session |
| M6 | Medium | Seven Section 8.3 checks have no negative case (duplicate feature or gap ID, withdrawn feature, NFKC beyond casefold, multi-document, non-string key, symlink), and check 7's failure path is untested | Add the cases (17 to 24); update the registry title |
| M7 | Medium | No owner acknowledgement rows for the Tier A and security findings on 2.2.0 | Owner acknowledgement row |
| M8 | Low-Medium | Passes 1 to 3 are subagents of the planner session; row O104 treated a subagent as not fresh for a final pass; row O116 is silent | Record agent and parent IDs; owner rules; the final review and the gate-test sessions run top-level |
| M9 | Low | The provenance record lacks a 2.3.0 row | Add it |
| M10 | Low | The Preflight duty is stated two ways | One sentence, used in the allowlist |
| M11 | Low | Scratch commits get no CI without a non-draft pull request; no preflight row for scratch-branch pushes; `VERSION_ROW_AMBIGUOUS` would fail two existing plans outside `docs/plans/`; rev135 and rev136 findings answered as a group | Specify; add rows; scope the rule; answer each finding |

Optional: obligation words "require(s)" and imperatives; renamed plans skip the base comparison; the CI step must exist before the red commit; placeholder SHAs; fixture location; reverting D.CSB.1 reopens the rename gap; define builder-revision counting.

This record is not an approval, a ledger row or a maturity claim.
