# CS-1b plan security pass, revision 2.3.0 (delta)

| Field | Value |
| --- | --- |
| Plan | `docs/plans/capability-spec-cs1b-plan.md`, revision 2.3.0 |
| Packet commit | `4ae1cc977d87f2628c987677b864cb34ea41e8d9` (PR #723) |
| Pass | Tier A review pass 4 of 11; delta security pass on the fixes for the 2.2.0 security pass |
| Reviewer | Security Reviewer role, `claude-opus-5-5`; independent of the planner and of pass 3; a subagent of the planner session |
| Date | 2026-10-23 |
| Verdict | `PASS_WITH_FIXES`: 2 Medium and 5 Low material findings; no new owner decision |

Lab: pytest 8.3.4, PyYAML 6.0.2 and jsonschema 4.26.0 in WSL Ubuntu (Python 3.14; CI uses 3.12). With the exact Section 3.1 command, all seven in-checkout vectors fail closed; `-c /dev/null` works on Linux (VERIFIED locally, not yet on the runner).

## Recheck of the 2.2.0 security findings

M1 partly fixed (N1); M2 fixed by O117 for the four paths; M3 fixed; M4 mostly fixed, with a new weakening (N2); M5 fixed; M6 fixed (N5 open); M7 fixed for four files (N6); M8 fixed; M9 fixed; M10 fixed (N4); M11 mostly fixed (N7).

## Material findings

| ID | Severity | Finding | Fix |
| --- | --- | --- | --- |
| N1 | Medium | Earlier unisolated steps run pull-request code: a `tests/conftest.py` loaded by "Unit-test the plan linters" wrote `PYTEST_ADDOPTS=--co` to the env file and planted a `.pth`; the isolated command then passed a failing test (reproduced). `ansible/requirements-python.txt` and an unpinned `yamllint` install also run earlier and are not held by O117 | Run the step right after "Install pinned lint dependencies", with its own held install, or as its own job; clear `PYTEST_ADDOPTS` and `PYTEST_PLUGINS`; a whole-job EG.CSB.1 case; correct Sections 9, 11 and 15 |
| N2 | Medium | The downgrade-only guard lets a 6.0.0 plan move to 8.0.0 and escape every rule; the spelling, ASCII/NFKC and loose checks keyed on "6.0.0" are not named in the generalisation; line 252 would fail edited 6.0.0 plans once the constant moves | Fail-closed known-version check (`VERSION_UNKNOWN`); name the spelling checks; mutations 6.0.0 to 8.0.0 and 6.0.1, a loose 7.0.0, an unedited 6.0.0 plan passing; the rollback keeps 7.0.0 known |
| N3 | Low | The `CURRENT_VERSION` check proves a value, not that the lint uses it | Parse with `ast`; exactly one module-level string assignment; mutations |
| N4 | Low | The rollback partly reverts protected test files, but EG.CSB.4 is the builder's; the `CURRENT_VERSION` cross-check is dropped by the rollback | The gate-test session owns that part; keep the kept-part tests and the cross-check; a 7.0.0 to 6.0.0 downgrade fixture |
| N5 | Low | Loader refusals (symlink, multi-document, non-string keys, non-regular file) have no negative case | Add the cases |
| N6 | Low | The `-v7` profile and the agent-contract manifest are not in the line allowlist | Add them, or require a byte-identical copy apart from version lines |
| N7 | Low | The preflight lacks rows for scratch-branch pushes from the D.CSB.1 branch and for an owner row extending exception D | Add both rows |

Optional: `T` in `--diff-filter`; state that moving a pre-7.0.0 plan forces 7.0.0; `MAP_SHA` checks the SHAs resolve; widen the EG.CSB.2 (5) search; record that the map rule lives in an agent-mergeable validator after activation.

Left open: runner-only behaviour (`-c /dev/null` on Python 3.12, `$GITHUB_PATH` shadowing, a step `env:` against `$GITHUB_ENV`); the D.CSB.0 method and the D2 seed were not reviewed.

This record is not an approval, a ledger row or a maturity claim.
