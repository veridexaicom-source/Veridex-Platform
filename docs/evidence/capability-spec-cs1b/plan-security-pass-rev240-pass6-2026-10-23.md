# CS-1b plan security pass, revision 2.4.0, pass 6 of 11

| Field | Value |
| --- | --- |
| Plan | `docs/plans/capability-spec-cs1b-plan.md`, revision 2.4.0 |
| Packet commit | `b68f0f4607f1739b5a8ec493a689fbace8f0c80a` (PR #723), compared with origin/main `e87e5483` |
| Pass | Tier A review pass 6 of 11; full security pass, intended as the final one |
| Reviewer | Security Reviewer role; top-level session `282aca0e-744c-43cf-a3ca-bb14d6deb443` started by the owner (row O120); `claude-opus-5-5`; took part in no earlier pass |
| Date | 2026-10-23 |
| Verdict | `PASS_WITH_FIXES`: 1 Medium and 7 Low material findings; the Medium defeats the catalog test, so this pass cannot be the final security pass; a top-level delta pass follows the fixes |

The report was pasted to the planner session by the owner. Lab: pytest 8.3.4, PyYAML 6.0.2, jsonschema 4.26.0 in a WSL venv on Python 3.14 (CI uses 3.12); the exact Section 3.1 command against a fake checkout whose test must fail.

## Attack results

Bypassed: `tests/__init__.py` patching `yaml.safe_load`; root `__init__.py` with `tests/__init__.py`; an empty `tests/__init__.py` with a committed unchecked-hash `tests/__pycache__/__init__.*.pyc`. Blocked: `__init__.pyc` without source; an unchecked `.pyc` for the test module; root and `tests/` `conftest.py`; `pytest.ini`, `pyproject.toml`, `setup.cfg`, `tox.ini`, `.pytest.ini`; root `yaml.py`; a `tests/yaml/` package; `sitecustomize.py` and `usercustomize.py`; `$GITHUB_ENV`, `$GITHUB_PATH`, `.pth` and `PIP_*` from earlier steps (blocked by placement). The pip cache is open (F2). A renamed plan is blocked for `.md` to `.md` but escapes for `.MD`, `.markdown` or a move out of `docs/` (F3). The known-version rule fails closed. The `CURRENT_VERSION` check catches a second assignment, `+=` and the walrus form, but not `globals()[...]`, module `setattr` or a lint using another literal (F6). No wording lets an agent merge D.CSB.1, D.CSB.2 or held inputs, deploy, close, read credentials or skip a security pass.

## Material findings

| ID | Severity | Section | Finding | Fix |
| --- | --- | --- | --- | --- |
| F1 | Medium | 3.1, 9, 11, EG.CSB.1 | With `--import-mode=importlib`, pytest 8.3 still imports the parent package `tests/__init__.py`, which is not held, so an agent-merged file defeats the test; Sections 9 and 11 are false | Copy the test into an empty temporary directory and run it there with `--rootdir` set to it (verified to block all three); add step cases for `tests/__init__.py` and for an empty `__init__.py` with an unchecked `.pyc`; correct Sections 9 and 11 |
| F2 | Low | 9, 11, 15 | The pip cache key hashes `ansible/requirements-python.txt`, which no row holds; "owner review of held inputs" does not control this route and O115 does not name the cache (exploit chain ASSUMED) | Install both requirements files in the step with `--no-cache-dir --force-reinstall`, or correct the control and have the owner accept the risk by row |
| F3 | Low | 8.3 | Renames to `.MD`, `.markdown` or out of `docs/` leave the file lists empty | `:(icase)` pathspecs and `*.markdown`, or fail when a deleted plan has no listed counterpart; or narrow the claim and list a residual |
| F4 | Low | 14 | Reverting D.CSB.1 drops `--no-renames` and the classifier patterns, reopening the rename gap | Keep the flag when reverting |
| F5 | Low | 3.1, 8.3, 14, EG.CSB.4 | After rollback "same or active" lets 7.0.0 move to 6.0.0, contradicting EG.CSB.4 | "Never to a lower version" |
| F6 | Low | 3.1, 15 | The ast check proves the value, not use; dynamic rebinding passes; "owner review" is not a control on the agent-merge path of `AGENTS.md` 2.1 | Refuse `globals`, `vars`, `setattr`, `exec` and `eval` in the lint and list every binding form; state which merge rule binds |
| F7 | Low | 3.1, 8.6 | `scripts/requirements-plan-tests.txt` pins only pytest; pluggy, iniconfig and packaging install unpinned | Pin them (owner merge under O117) |
| F8 | Low | Preflight | Missing rows: the owner's acknowledgement of passes 5 and 6 (O119 item 4); and, if O89 binds, the interactive owner turn naming the pull request before an agent merges D.CSB.0 | Add the rows |

## Left open

- Conflict for the owner (`AGENTS.md` Section 0): row O89 binds and owner-merges `.github/`, `scripts/lint-*`, `scripts/check-*`, the contract manifest and CODEOWNERS, and requires an interactive owner turn naming the pull request before an agent merge; `AGENTS.md` 2.1 (commit `2ca63344`, marked draft) owner-merges only `.github/workflows/`. No later row adopts the looser text. The owner decides which rule binds.
- Not proven on the runner: `-c /dev/null` and the F1 fix on Python 3.12. Not reviewed: the D.CSB.0 method and the D2 seed.

This record is not an approval, a ledger row or a maturity claim.
