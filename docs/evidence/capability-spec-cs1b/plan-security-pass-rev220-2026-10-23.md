# CS-1b plan security pass, revision 2.2.0

| Field | Value |
| --- | --- |
| Plan | `docs/plans/capability-spec-cs1b-plan.md`, revision 2.2.0 |
| Packet commit | `2d270d3a0acbf4364074c67e4c339b22eb356517` (PR #723) |
| Pass | Required security pass for the plan (Tier A; standard Section 7), counted inside the review cap |
| Reviewer | Security Reviewer role, fresh session independent of the planner and of the pass 1 Reviewer; model `claude-opus-5-5` |
| Date | 2026-10-23 |
| Verdict | `PASS_WITH_FIXES`: 11 material findings (6 Medium, 5 Low); M2 needs an owner decision; a delta security pass rechecks the fixes |

Demonstrated in the reviewer's scratchpad: with pytest 8.3.4 and PyYAML 6.0.2, `python -I -m pytest` is defeated four ways (`tests/yaml.py`, root `yaml.py` plus `conftest.py`, root `pytest.ini` with `addopts = --co`, `tests/conftest.py` forcing a pass); hardened flags block all four. A `git mv` of a plan with a small edit (R098) leaves the CI plan-lint file lists empty.

## Material findings

| ID | Severity | Where | Finding | Required fix |
| --- | --- | --- | --- | --- |
| M1 | Medium | 3.1, 11, row O115 | `-I` does not isolate a pytest step; the four vectors above are inside the plan's own step and outside O115's scope | Run with `PYTEST_DISABLE_PLUGIN_AUTOLOAD=1`, `-p no:cacheprovider`, `-c` an empty ini, `--rootdir=.`, `--noconftest`, `--import-mode=importlib`; add `tests/conftest.py` and root `pytest.ini` cases to EG.CSB.1; correct Section 11 |
| M2 | Medium (owner) | 6.2, 15, rows O114, O115, O88 | O115's control ("owner review of requirements and `.github/` changes") does not exist on the agent-merge path; requirements files, `units.yaml` and the classifier script are agent-mergeable and can disable the test | Owner chooses: (a) a row extending the owner-merge hold to `docs/verification/units.yaml`, both requirements files and `.github/scripts/classify-ci-changes.sh`; or (b) a row restating O115 with the control that exists, re-accepted |
| M3 | Medium | 8.3, 15, ci.yml | Plan-lint file lists use `--diff-filter=AM` without `--no-renames`, so a renamed plan is never linted (reproduced) | Add `--no-renames` in the D.CSB.1 PR (amend Section 3.2); add a renamed-plan mutation |
| M4 | Medium | 3.1, 8.3, EG.CSB.2 | The lint keys 6.0.0 rules and the downgrade guard on the literal version; 7.0.0 plans would lose them | Apply every 6.0.0 rule to 6.0.0 and 7.0.0; guard every downgrade from 6.0.0 up; add four mutations |
| M5 | Medium | 3.1, 12, 15 | O107 (6.0.0 activation, exceptions B, C, D) is not carried into `PRIOR_ACTIVATION_ROWS`; the 7.0.0 row need not restate B, C, D; the plan relies on exception D, which expires 2026-12-11 | Pin O107 with a mutation; restate B, C, D and O113 in the 7.0.0 row; record the dependency on D's expiry |
| M6 | Medium | EG.CSB.1 | No negative case for duplicate function ID, unresolved dependency or banned value | Add the three cases (13 total); specify NFKC and casefold matching with a mixed-case case |
| M7 | Low | EG.CSB.2 | Allowlist and obligation count cover only the standard and only added lines | Line-level allowlist for removed and added lines; apply it to the template, `build-workflow.md` and `AGENTS.md` |
| M8 | Low | 3.1, 8.1, 8.3, row O113 | The Section 7 citation rule and the map's commit SHA are not machine-checked, though O113 keeps structure machine-checked | Add `MAP_SHA` and a non-empty rows check; drop or allowlist and check the citation rule |
| M9 | Low | 8.1, 9, Invariant 9 | Contradiction on whether Preflight can unblock a BLOCKED function | State that Preflight only stops; only a packet revision unblocks |
| M10 | Low | 3.3, standard 8 | "Same pull request, by the same session" lets the builder edit a protected test elsewhere; who writes the check logic is unstated | The builder never authors or modifies the protected test files; the gate-test session writes the whole catalog test |
| M11 | Low | 16 preflight | Missing rows for revert pushes and merges, the D.CSB.2 successor rollback, and action at the 2027-01-31 expiries | Add the rows |

## Optional suggestions

Apply `MAP_MISSING` to every file the lint treats as a plan; check the map heading in visible text only; fail closed on unknown versions; refuse symlinks, multiple YAML documents, non-string keys and implicit types; name the `units.yaml` field for WITHDRAWN and decide on DEFERRED; update stale registry titles; list or rename the ci.yml step "Validate Standard 6.0.0 activation bundle"; state that rollback reverts every file of the activation PR.

## Left open

`-c /dev/null` on the Linux runner is ASSUMED (tested with an empty ini file); whether a step `env:` overrides a `PYTEST_ADDOPTS` set through `$GITHUB_ENV` is UNKNOWN (O115 class); the D.CSB.0 method content and the D2 seed were not reviewed.

This record is not an approval, a ledger row or a maturity claim.
