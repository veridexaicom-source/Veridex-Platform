# CS-1b-A plan security pass, revision 3.2.0, pass 6 of 11

| Field | Value |
| --- | --- |
| Plan | `docs/plans/capability-spec-cs1b-plan.md`, revision 3.2.0 (CS-1b-A) |
| Packet commit | `3ee450c802ad046414d83b1fda22ca081d9d6a41` (PR #723), compared with origin/main `3ca06a25` |
| Pass | CS-1b-A review pass 6 of 11 (review Seq 12); full security pass, intended as the final one |
| Reviewer | Security Reviewer role; top-level session `59a7bfe8-8e8c-4edc-b3bb-3817b964dd76` started by the owner (row O120); `claude-opus-5-5` |
| Date | 2026-10-23 |
| Verdict | `PASS_WITH_FIXES`: 2 Low material findings, nothing Medium or higher |

Method: the step text of Section 3.1 run as a shell script (standalone CPython 3.12.9 on WSL Ubuntu standing in for the runner's toolcache) against a copy of origin/main with a broken catalog and a 28-case stand-in test. No GitHub runner was used. The real catalog test and the D2 seed do not exist yet.

## Prior findings

| ID | Result |
| --- | --- |
| L-A JUnit check | Closed (VERIFIED). A root `xml/` package did not fake the report; a skip-only run failed (`junit 28 28 0 0`) |
| L-B `Docs` folder | Closed for the first folder. The same issue one level down is an optional item (O1) |
| L-C symlinks | Closed for a symlinked file (VERIFIED: refused). Still open for a symlinked parent folder (F1) |
| L-D preflight | Closed: O125 is `PRESENT` and Document Control cites O114 to O125 |

Closed vectors recheck (VERIFIED, broken catalog, exact step): `tests/yaml.py`; root `yaml.py` with `conftest.py`; `addopts` in `pytest.ini` and `pyproject.toml`; a pass-forcing `tests/conftest.py`; `tests/__init__.py` patching yaml, with a root `__init__.py`; root `sitecustomize.py` and `usercustomize.py`; a dropper `.pth` in the base interpreter's site-packages; a `.pth` in user site-packages; `PYTEST_ADDOPTS` with `PYTEST_PLUGINS`; `PYTHONPATH` with a fake `yaml`; `PIP_INDEX_URL`. All blocked. `--no-deps` with main's lint pins plus pytest 8.3.4, pluggy 1.5.0, iniconfig 2.0.0 and packaging 24.2 installs a full set (`pip check` is clean). With today's plan-tests file (pytest alone) pytest cannot import pluggy, so it fails closed.

## Material findings

| ID | Severity | Section | Finding | Reproduction | Fix |
| --- | --- | --- | --- | --- | --- |
| F1 | Low | 3.1 step; 9; 11 | The regular-file check looks only at the final path part. A symlinked parent folder gets past it | Replace `tests/` with a symlink to `evil/`, a copy that holds a passing `test_capability_catalog.py`. With a broken catalog, the step passed (`junit 28 0 0 0`) (VERIFIED). `scripts/` as a symlink to `s2/` made the step install from the redirected requirements file (VERIFIED). After one owner-merged change, `evil/` is outside every hold, so agents can merge edits to it | For each of the three files, require that `realpath -e` equals `$GITHUB_WORKSPACE/<path>`, the same rule T-9 applies to the test's own inputs. Add it as an EG.CSB.1 step case |
| F2 | Low | 3.1 plan-lint lists; 9 ("retyped") | The lint skips any listed path that is not a regular file (`if not path.is_file(): continue`). So a dangling symlink, or a symlink to a folder, added or type-changed at `docs/plans/*.md`, passes both lint calls | VERIFIED: `--require-canonical` on a dangling `docs/plans/evil-plan.md` gives "passed". A later pull request adds the target as `docs/evidence/evil-notes.txt`, which falls outside the pathspec and the plan class. The plans folder then holds a "plan" that is never linted | The step fails any listed path for which `[[ -L $p \|\| ! -f $p ]]`, before calling the lint, so `scripts/lint-*` stays unchanged. Add it as an EG.CSB.1 plan-lint case |

## Optional

- O1: `docs/Plans/x.md` passes when its content does not look like a plan (VERIFIED), and on a Windows checkout it merges into `docs/plans/`. Extend the exact-case rule to the `plans` folder.
- O2: `pip --isolated` still reads `PIP_CONFIG_FILE` (VERIFIED), as well as `/etc/pip.conf` and the venv's `pip.conf`. A pull request cannot set these before the step. For defence in depth, add `-u PIP_CONFIG_FILE` to the step's environment.
- O3: archiving a legacy plan with an edit (rename at R099) fails `--require-canonical` (VERIFIED on `docs/Engineering Documents/alert-notification-fabric-plan.md`). An in-place edit of that plan already fails today, so this is no new restriction. Section 12 could say that a pure move is the way to archive.
- O4: pin the Python patch version (carried from pass 4).
- O5: the preflight push row could also name opening the scratch pull requests.

## Wording and holds

No wording lets an agent merge D.CSB.1 or a held input, deploy, read credentials or skip a security pass. The holds cover the catalog, its schema (in `docs/capabilities/`), the test, `units.yaml`, both requirements files, the classifier and `.github/`. F1 is the one way around them: it moves the files that run outside the held paths. The preflight is complete apart from O5.

## Left open

- No run on a GitHub `ubuntu-slim` runner.
- The plan-lint list logic was emulated (lint script and `git diff -M --name-status`), not built.
- The real test and the D2 seed do not exist yet.

This record is not an approval, a ledger row or a maturity claim.
