# CS-1b-A plan security pass, revision 3.3.0, pass 8 of 11

| Field | Value |
| --- | --- |
| Plan | `docs/plans/capability-spec-cs1b-plan.md`, revision 3.3.0 (CS-1b-A), `DRAFT` |
| Packet commit and blob | `6c940642390e6a4d52d1280e0291ef4a4a3e33ed` (PR #723 head, checked with `gh pr view` at start); plan blob `ed81b24d952ae557caf591a606ee86a3d0a6b7e5`; compared with origin/main `e9e68a49` |
| Pass | CS-1b-A review pass 8 of 11 (review Seq 14); full security pass, intended as the final one |
| Reviewer | Security Reviewer role; top-level Claude Code session (VS Code extension) `23d76a54-5546-40e6-9d20-cdaac2cb86e7`, started by the owner (row O120 item 2); `claude-opus-5-5`; wrote none of the packet; independent of the planner sessions and of the parallel Full Context Review (Seq 13) |
| Date | 2026-10-25, start 16:23:29 UTC |
| Verdict | `PASS_WITH_FIXES`: 1 Medium and 3 Low new findings. The Medium (N1) lets a broken catalog pass, so this pass is final only after N1 is fixed and the fix rechecked, or the owner accepts it |

Method: the Section 3.1 step text written out as a shell script and run on WSL Ubuntu with a standalone CPython 3.12.9 build (a fresh copy per case, standing in for the runner's toolcache), against a fake checkout with a broken catalog and a 29-case stand-in test. The plan-lint list logic and guard of Section 3.1 were written out and run on scratch git repositories. Check 5's token rule was written out in Python. No GitHub runner was used. Only the Python tarball of the pass-6 lab was reused; the scripts are new.

## Gate check

Revision 3.3.0 was committed at 2026-10-23 12:39:56 UTC, before standard 7.0.0 activated at 15:27:22 UTC (PR #740, row O126). Row O126 item (6) keeps the pass counts of open plan pull requests, so this pass is inside the O124 budget (11 passes, 5 revisions). Two points for the Full Context reviewer, not settled here: (a) any later revision is "materially revised" after activation and so follows 7.0.0 review rules, whose Tier A cap (3 passes, 2 revisions) the packet already exceeds; (b) Document Control still says approval is the owner's merge, but after activation `AGENTS.md` and 7.0.0 make approval a typed owner message plus an approval record.

## Closed-vectors recheck

Exact step, broken catalog, all blocked (VERIFIED): `tests/yaml.py`; root `yaml.py` with a pass-forcing `conftest.py`; `addopts = --co` in `pytest.ini` and `pyproject.toml`; a pass-forcing `tests/conftest.py`; `tests/__init__.py` patching `yaml.safe_load`, with a root `__init__.py`; root `sitecustomize.py`, `usercustomize.py` and `.pth`; a dropper `.pth` in the base interpreter's site-packages (it ran in plain `python3` and flipped the catalog, but never inside the step); `PYTEST_ADDOPTS`, `PYTEST_PLUGINS`, `PYTHONPATH` with a fake `yaml`, `PYTHONSTARTUP`, `PIP_INDEX_URL` and `PIP_CONFIG_FILE` set together; a root `xml/` package faking the report; a skip-only run (`junit 29 29 0 0`, fails); 20 tests instead of 29 (fails). The pip cache cannot reach the venv install (`--no-cache-dir`), but see N1 for the base interpreter. `--no-deps` with both held files gives a complete set: `pip check` is clean (PyYAML 6.0.2, jsonschema 4.26.0 and its pins, pytest 8.3.4, pluggy 1.5.0, iniconfig 2.0.0, packaging 24.2).

## Earlier security findings, final state

| Pass | ID | Final state | Where |
| --- | --- | --- | --- |
| 2 | M1 `.pth` dropper | Resolved for the `.pth` route (VERIFIED). A related route through the base standard library is open as N1 | 3.1 step (`-I -S` venv, `--no-cache-dir`); 9; 11 |
| 2 | L1 self-modifying inputs | Resolved | Invariant 7; Section 9 row; Section 11; Section 15 row |
| 2 | L2 `.MD`, `.markdown` | Resolved for `.MD`; `.markdown` is a stated Section 15 residual, proposed for acceptance through the owner report | 3.1 classifier; 15 |
| 2 | L3 pure moves | Resolved | 3.1 lists; 12 |
| 2 | L4 preflight rows | Resolved | 16 preflight |
| 4 | L-A JUnit check | Resolved (VERIFIED) | 3.1 step |
| 4 | L-B `Docs` folder | Resolved for listed paths (VERIFIED); a pure move into a mis-cased folder is open as N2 | 3.1 lists; 9; 12 |
| 4 | L-C file symlink | Resolved (VERIFIED) | 3.1 step |
| 4 | L-D preflight | Resolved | 16 preflight |
| 4 | Optional: two-step laundering | Resolved: a pure move into `docs/plans/` is listed (VERIFIED) | 3.1 lists |
| 6 | F1 symlinked folder | Resolved (VERIFIED, see attacks); EG.CSB.1 has the `tests/` and `scripts/` cases. N4 is an adjacent route | 3.1 step; 9; 11; EG.CSB.1 |
| 6 | F2 non-regular listed path | Resolved (VERIFIED in emulation); EG.CSB.1 has the dangling-symlink case | 3.1 lists; 9; 11; 12; EG.CSB.1 |
| 6 | O1 `docs/Plans/` | Resolved for added and edited files; pure moves open as N2 | 3.1 lists |
| 6 | O2 `PIP_CONFIG_FILE` | Resolved | 3.1 step (`env -u PIP_CONFIG_FILE`) |
| 6 | O3 archive by pure move | Resolved | 12 |
| 6 | O4 Python patch pin | Not taken (optional) | none |
| 6 | O5 scratch pull requests | Resolved | 16 preflight push row |

## New findings

| ID | Severity | Where | Finding | Evidence | Fix |
| --- | --- | --- | --- | --- | --- |
| N1 | Medium | 3.1 step position; 9 pip-cache row; 11 ("nor a tampered pip cache"); EG.CSB.1 | The step's venv shares the base interpreter's standard library, and `-S` covers only venv creation: the venv's `-I` pip and pytest still import `sitecustomize` from the base stdlib folder. The step runs after "Install pinned lint dependencies", which installs into the base interpreter from the pip cache that `actions/setup-python` restores under a key that includes the unheld `ansible/requirements-python.txt`. A wheel can write any file under the interpreter prefix through its `.data/data/` folder | VERIFIED: base `pip install` of a wheel whose data folder holds `lib/python3.12/sitecustomize.py`, then the exact step with a broken catalog: `junit 29 0 0 0`, step passes. A plain copy into the stdlib folder (control) also passes. The EG.CSB.1 `.pth` case does not catch it. ASSUMED, as in passes 2 and 4: that a pull request can poison its own later runs' pip cache so pip installs the substituted wheel | Place the catalog step directly after "Set up Python", before "Install pinned lint dependencies", so nothing installs into the base interpreter before it (the step needs neither global package). Correct 3.1 ("only SHA-pinned actions and the held classifier script run before it"), the Section 9 cache row and Section 11, and state that the base interpreter is trusted only because nothing writes to it first. Add an EG.CSB.1 check on the D.CSB.1 head that no `pip install` step precedes the catalog step. No flag can defend a modified stdlib, so ordering is the control |
| N2 | Low | 3.1 lists ("pure moves ... under `docs/plans/`"); 9; 12 | The plan does not say the pure-move test is case-insensitive. Read literally, a pure move into `docs/Plans/` or `Docs/plans/` is not listed, so the exact-case rule never sees it, and on a case-insensitive checkout (the owner's Windows) the file lands in `docs/plans/` | VERIFIED in emulation: `R100 docs/evidence/legacy.md docs/Plans/legacy.md` and `... Docs/plans/legacy.md` give empty lists and the step passes; the added-file case `docs/Plans/x.md` fails as intended | Make the pure-move test case-insensitive (`${new,,} == docs/plans/*`), so such a move is listed and then fails the exact-case rule. Add an EG.CSB.1 scratch case: move an older plan unchanged into `docs/Plans/` |
| N3 | Low | 8.3 check 5; EG.CSB.1 negative cases | Check 5's token match is beaten by format characters and look-alikes. NFKC does not remove them, and splitting on non-alphanumerics breaks the word | VERIFIED with the stated rule: `Ver​ified` (zero-width space), soft hyphen, word joiner, Cyrillic `е` and `С`, dotless `ı` and a combining accent are not matched; full-width and `in-progress` are. Whether such a value can reach a structured field depends on the D2 schema's patterns, which do not exist yet (UNKNOWN). Revision 2.3.2's printable-ASCII rule (P1) went with the dropped validator | Require every structured string value outside the free-text and path fields to be printable ASCII (or require the schema to give each one an enum or an ASCII pattern, and test that), and add a negative case: a zero-width character inside a banned word in a structured value |
| N4 | Low | 3.1 step; 11 | The realpath rule covers the held requirements files but not what they include: pip follows `-r` and `-c` lines to unheld files. After one owner-merged include line, later pin changes sit outside every hold, the same shape as pass-6 F1 | VERIFIED: `-r ../docs/notes/deps.txt` in `scripts/requirements-lint.txt`, under the step's exact pip flags, installed a package listed only in the unheld file | The step fails unless every non-blank, non-comment line of both held files is `name==version`. This also closes SEC6-1 for the catalog step. Otherwise state it in Section 11 as part of the O115 class, which accepts option lines in the shared install as they affect this step |

Optional:

- The F2 guard, like the whole plan-lint step, runs after steps that run pull-request code (for example a `tests/conftest.py` loaded by "Unit-test the plan linters"), which can change working-tree files before the guard. This is the stated O115 class ("can change the results of other checks"). Section 9 could say the guard is subject to it.
- Path fields (a feature's source may be an external reference that is never opened) are free strings to check 5. This is the stated Section 15 residual. An ASCII path pattern in the D2 schema would narrow it.
- Pin the Python patch version (carried).

## Attacks tried and results

| Attack | Result |
| --- | --- |
| F1: `tests/` symlink to a folder with a passing test | Refused: resolves elsewhere |
| F1: `scripts/` symlink to a folder with other pins | Refused before any install |
| F1: two-level symlink (`tests` to `real/tests` to `evil`) | Refused |
| F1: test file and plan-tests file each a symlink | Refused: not a regular file |
| F1: workspace root reached through a symlink, good catalog | Passes correctly (realpath on both sides) |
| F1: `tests/` re-cased to `Tests/`; test file deleted; gitlink checked out as an empty folder | Refused: missing file |
| F1: hard link to a passing file | Passes, but git cannot store a hard link, and nothing that runs before the step is pull-request code; not applicable |
| F1: `..` in a path | Not applicable: the three paths are literals in `ci.yml` |
| F1: change between check and use | Nothing from the pull request runs before or during the step except N1's route |
| F1: `-r` include to an unheld file | Gets through: N4 |
| F2: dangling symlink; symlink to a folder; symlink to a file elsewhere; regular file retyped to a symlink (`T`); gitlink | Each fails the guard |
| F2: name with a space, a newline and a leading `-` | Read exactly with `-z` and `mapfile -d ''`; a regular file, so linted. Pathspecs keep every path starting with `docs/` or a re-cased form, so no path reaches the lint as an option |
| F2: FIFO or other special file | Git cannot store one; only earlier pull-request code could make one (O115 class) |
| F2: re-case inside `docs/plans/` (`OLD.MD`, `R100`) | Listed |
| F2: added `docs/Plans/x.md` | Fails the exact-case rule |
| F2: pure move into `docs/Plans/` or `Docs/plans/` | Not listed: N2 |
| F2: pure move to an archive folder | Not listed, as the plan intends |
| Base interpreter stdlib `sitecustomize.py` via a wheel data folder | Broken catalog passes: N1 |
| Check 5 Unicode | Full-width and hyphen forms caught; format characters and look-alikes not: N3. Splitting a claim across keys: keys are closed by check 1 and lists are matched per item, so no route found without the schema |
| Self-modifying exception | Stated in Invariant 7, Sections 9, 11 and 15. Its inputs (classifier, both requirements files, `ci.yml`) are owner-merged under rows O89, O117 and O121. N1 adds an input the list misses: the pip cache, keyed in part on unheld `ansible/requirements-python.txt` |
| Pushes and merges | Every place that needs it says D.CSB.1 pushes and scratch pushes need the owner (Sections 2, 3.4, 6.2, 13 preamble, 14, preflight). D.CSB.0 is "a document under docs/", and 3.3 forbids an agent merge of `.github/`, `scripts/lint-*`, `scripts/check-*`, held files or the catalog; no wording lets an agent merge D.CSB.1 or a held input |
| Supply chain | Exact pins; `pip check` clean under `--no-deps`; `--only-binary=:all:`; no new action, secret or permission. The shared install stays unhashed (O115) |

## Not covered

- No run on a GitHub `ubuntu-slim` runner, so `-c /dev/null` and the toolcache layout are not proven there.
- The pip-cache poisoning step of N1 is ASSUMED, not reproduced.
- The real catalog test, the D2 schema and seed, and the D.CSB.0 method text do not exist yet; N3's reach depends on the schema.
- The plan-lint list logic was emulated from the plan text, not built.

This record is not an approval, a ledger row or a maturity claim.
