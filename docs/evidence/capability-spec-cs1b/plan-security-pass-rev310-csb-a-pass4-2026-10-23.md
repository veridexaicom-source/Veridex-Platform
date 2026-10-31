# CS-1b-A plan security pass, revision 3.1.0, pass 4 of 11

| Field | Value |
| --- | --- |
| Plan | `docs/plans/capability-spec-cs1b-plan.md`, revision 3.1.0 (CS-1b-A) |
| Packet commit | `f2328ee751d80f8fa0d677e4c5caf52a66f2a526` (PR #723), compared with origin/main `3ca06a25` |
| Pass | CS-1b-A review pass 4 of 11 (review Seq 10); full security pass, intended as the final one |
| Reviewer | Security Reviewer role; top-level session `beaeb70d-357b-4edf-983d-0a6129e5ee62` started by the owner (row O120); `claude-opus-5-5` |
| Date | 2026-10-23 |
| Verdict | `PASS_WITH_FIXES`: 4 Low material findings, nothing Medium or higher; with the held inputs unchanged, no attack made a broken catalog pass |

The report was pasted to the planner session by the owner. A standalone CPython 3.12.9 build stood in for the runner's toolcache; nothing ran on a GitHub runner.

Prior findings: M1 is closed (VERIFIED: a dropper `.pth` planted in the base interpreter's site-packages ran in plain `python3` but never during venv creation, the venv's pip install or pytest, and the step still failed on the broken catalog). L1, L3 and L4 are closed (one preflight row has since gone stale, L-D). L2 is closed for the `.MD` suffix; a re-cased folder stays open (L-B). Main today lints no renamed, moved or re-cased plan; 3.1.0 closes that gap.

Blocked (VERIFIED, exact step, broken catalog): `tests/yaml.py`, root `yaml.py`, root and `tests/__init__.py`; root and `tests/conftest.py`; `addopts` in `pytest.ini`, `pyproject.toml`, `tox.ini` and `setup.cfg`; `sitecustomize.py`, `usercustomize.py`, a root `.pth`, a root `pip.conf`; a committed unchecked-hash `.pyc`; `PYTEST_ADDOPTS`; a skip-only test (caught by the JUnit check); the pip cache, which cannot reach the venv.

## Material findings

| ID | Severity | Finding | Fix |
| --- | --- | --- | --- |
| L-A | Low | The JUnit check does not state its interpreter, flags or folder; run as `python3 -c` from the checkout, a planted root `xml/` package fakes the report, and a skip-only run passed (VERIFIED) | Run it with `"$TMP/venv/bin/python" -I` in `$TMP`; the report must exist and show at least 28 tests, 0 skipped, 0 errors, 0 failures; an EG.CSB.1 case |
| L-B | Low | The lint treats a file as a plan only under a folder named exactly `docs`; a broken `Docs/plans/evil-plan.md` passes both lint calls (VERIFIED); on a Windows checkout it appears inside `docs/plans/` | Fail any listed path whose first folder is not exactly `docs`, or record a residual |
| L-C | Low | The step follows symlinks: the test file turned into a symlink to a passing, unheld file made the step pass (VERIFIED); after one owner-merged type change the target is editable freely; the requirements files share the weakness (not run) | Refuse the test and both requirements files unless they are regular files |
| L-D | Low | The preflight still marks the acknowledgement of passes 7 and 8 as required although row O125 records it; Document Control stops at O124 | Mark it `PRESENT` (row O125) and cite O125 |

Optional: a legacy plan parked in `docs/evidence/` and then moved unchanged into `docs/plans/` skips the canonical-scaffold check (two-step laundering, VERIFIED); pip `--isolated --only-binary=:all: --no-deps`; list #723 itself as owner-merged; pin the Python patch version.

Left open: no GitHub-runner run; the pip-cache poisoning chain is ASSUMED and no longer reaches the catalog step; the method text and the D2 seed do not exist yet. The reviewer suggests a short delta check of L-A and L-C, at the owner's choice.

This record is not an approval, a ledger row or a maturity claim.
