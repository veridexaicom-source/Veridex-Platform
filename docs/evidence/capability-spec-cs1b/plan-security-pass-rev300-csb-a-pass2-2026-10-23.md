# CS-1b-A plan security pass, revision 3.0.0, pass 2 of 11

| Field | Value |
| --- | --- |
| Plan | `docs/plans/capability-spec-cs1b-plan.md`, revision 3.0.0 (CS-1b-A) |
| Packet commit | `5fc6549a50678b79c726363259fa8817492c5fda` (PR #723), compared with origin/main `1658017c` |
| Pass | CS-1b-A review pass 2 of 11 (review Seq 8); full security pass, intended as the final one |
| Reviewer | Security Reviewer role; top-level session `6c72a726-41e0-4255-9aeb-3a09f33a63b4` started by the owner (row O120); `claude-opus-5-5`; independent of the planner and of pass 1 |
| Date | 2026-10-23 |
| Verdict | `PASS_WITH_FIXES`: 1 Medium and 4 Low material findings; the Medium lets a broken catalog pass, so this pass cannot be the final security pass; a top-level delta pass rechecks M1 and L2 |

Lab: WSL Ubuntu, Python 3.14 (CI uses 3.12), pytest 8.3.4, PyYAML 6.0.2, jsonschema 4.26.0; the exact Section 3.1 step run against a fake checkout whose test must fail.

Blocked by the 3.0.0 step (VERIFIED): `tests/yaml.py`; root `yaml.py` with `conftest.py`; `pytest.ini` or `pyproject.toml` with `addopts = --co`; a force-pass `tests/conftest.py`; a `tests/__init__.py` patching `yaml`; root `__init__.py` with `tests/__init__.py`; root `sitecustomize.py` or `usercustomize.py`; a root `.pth`; a root `pip.conf`; `PYTHONPATH=.`; `PYTEST_ADDOPTS` and `PYTEST_PLUGINS`. Earlier vectors pass 6 F1, pass 4 N1 and pass 6 F7 are closed. Every input the test relies on is owner-merged (rows O114, O117, O89 and O121) except `ansible/requirements-python.txt`, part of the pip cache key, which matters only through M1. No wording lets an agent merge D.CSB.1 or a held input, deploy, read credentials or skip a security pass.

## Material findings

| ID | Severity | Finding | Fix |
| --- | --- | --- | --- |
| M1 | Medium | The reinstall does not isolate the step from site-packages: `.pth` files run even under `-I`, so a package installed before the step can drop a second `.pth` that `--force-reinstall` leaves; pytest then exits 0 (reproduced: "1 failed", exit 0, even after the dropper is uninstalled). Routes: a tampered pip cache (cache-key change through the unheld `ansible/requirements-python.txt`; wheel substitution ASSUMED), or a line added to either requirements file. Sections 9 and 11 are false; the whole-job case only attacks from a later step | Create a fresh venv with `python3 -I -S -m venv "$TMP/venv"`, install both held files into it with `--no-cache-dir`, run pytest with the venv's python (VERIFIED blocked); correct Sections 5, 9, 11; add an EG.CSB.1 case where a scratch step before the catalog step installs a dropper `.pth` wheel globally and the catalog step still fails |
| L1 | Low | Held inputs are a merge-time control: in a pull request that changes the classifier, a requirements file or `ci.yml`, that pull request's copy runs before or inside the step (for example appending to `$GITHUB_PATH` to shadow `python3` or `env`) | State that on such a pull request the catalog result is not evidence and the owner reviews those files as code; add a Section 9 row |
| L2 | Low | Adding `docs/plans/evil-plan.MD` gives classifier `plan=false` (case-sensitive match); `.markdown` is skipped by the classifier and passed by the lint (`is_plan` needs `.md`, `scripts/lint-plan-template.py:435`); the threshold "every renamed plan is listed" passes anyway (reproduced) | Lower-case match in the classifier's plan class; fail on added or renamed `docs/**/*.markdown` files, or drop the claim and record a residual; threshold "the lint fails each renamed, re-cased or retyped broken plan" |
| L3 | Low | `--no-renames` makes a pure move of an older plan a new file under `--require-canonical`; a past move (R098 of `docs/Engineering Documents/sequential-service-build-plan.md` into `archive/`) now fails both lint calls (VERIFIED); Section 12 says existing plans are unaffected | State the rule, or keep the added list rename-aware so a pure move is linted as changed |
| L4 | Low | Preflight lacks rows for: the owner's acknowledgement of passes 7, 8 and later (row O119 item 4); the D.CSB.1-head security pass as a top-level session (row O120 item 2); a new owner approval of D2 if D.CSB.0 changes what D2's schema depends on (row O101 item 2); the owner's action at the 2027-01-31 expiries of rows O114, O115 and O117 | Add the rows |

Optional: the D.CSB.0 deliverable row should say "under row O89 (row O121)"; the step could check the number of tests run itself, for example with JUnit XML; `python-version: "3.12"` does not pin a patch version.

Left open: not proven on the runner (`-c /dev/null` and the venv fix on Python 3.12; the cache-poisoning chain is ASSUMED); the D.CSB.0 method text and the D2 seed were not reviewed.

This record is not an approval, a ledger row or a maturity claim.
