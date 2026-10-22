# CS-1b plan revision 1.3.3: security pass (Review Manifest Seq 8)

**Verdict: REQUEST CHANGES.** Head `8199944dd692c021c5b8981601bc53b83815e088` (revision 1.3.3). The D.CSB.1(a) refusal rule (checks a0 to a3) holds on every variant I ran, but the packet has five control gaps outside that rule that let a change to the catalog test's inputs or to the plan-packet gate pass without the owner hold, and one of them is a regression of the map-presence gate on `main`. Nothing is approved, merged or bound by this record.

## Identity and scope

| Field | Value |
| --- | --- |
| Head reviewed | `8199944dd692c021c5b8981601bc53b83815e088` (`docs(plan): CS-1b revision 1.3.3 ...`) |
| Plan file | `docs/plans/capability-spec-cs1b-plan.md`, blob `fe0afcaea710b852c8c29676e0c2413ce593c84e` (confirmed with `git ls-tree HEAD`) |
| Role | Security Reviewer (AGENTS.md "Agent Roles"; Standard Section 7; Review Manifest Seq 8) |
| Model | `claude-haiku-5-5` (Claude Haiku 5.5) |
| Session id | **Could not confirm.** The session list shows no row for this worktree. The shared notes folder name suggests `local_8bcd367b-7825-45fa-bf99-85417687c360`, but that id is listed against a different worktree (`fervent-dijkstra-feef50`, rev 1.2.0 pass), so it is not treated as confirmed. |
| Branch | `cs1b-sec-pass-rev133` (new on origin; this record is the only file added by this commit) |
| Repository state | Read-only review. No plan, script, workflow, `.github/` or ledger file was edited. No pull request, merge or ledger row was made. |

### Independence statement

This session did not write revision 1.3.3, 1.3.2, 1.3.1, 1.3.0 or 1.2.0. It did not take part in the Tier 2 passes (Seq 1, Seq 2, Seq 4 pending) and is not `cs1b-sec-rev130`, `cs1b-sec-rev131` or `cs1b-sec-rev132`. The two earlier security records (commits `cac1b88e` and `2515c789`) were read after forming my own view and are treated as claims to check. Independence is shown by the separate session and by the record, not by a session id I could confirm.

### What I read

- `AGENTS.md` (Agent Roles, Sections 4, 12, 14, 15), `docs/plan-and-phase-standard.md` Section 7 (not separately re-read here beyond the Review Manifest rule it sets).
- The whole plan at the frozen head, including Section 2 (D-1 to D-10, OD-1 to OD-3), Section 3.1, Section 8.3, Section 11, Section 13 (EG.CSB.1 and the E2 list), Section 15 and the Review Manifest.
- `.github/workflows/ci.yml` (job `fast-validation`: `permissions: contents: read`, no `secrets.` use in the job; the install step at lines 83 to 86; the plan steps at lines 219 to 250), `.github/scripts/classify-ci-changes.sh`, `.github/CODEOWNERS`.
- `scripts/requirements-lint.txt`, `scripts/requirements-plan-tests.txt`, `scripts/lint-plan-template.py` (full), `scripts/validate-plan-standard-v5.py` (pins and archive check).
- Sibling record read: branch `cs1b-sec-pass-rev131` at `2515c789` (`plan-security-pass-rev131-2026-10-22.md`; N-1 to N-7), read with `git show` after forming my own view. **Not done:** I did not fetch the rev130 record (`cs1b-sec-pass-rev130` at `cac1b88e`); its findings are cited only as the rev131 record and the plan's Document Control state them, so that record is not independently checked here.
- `git diff 93ac761d 8199944d -- docs/plans/capability-spec-cs1b-plan.md` (51 insertions, 40 deletions; Section 2 decisions D-1 to D-10, OD-3 scope, M0 text, citation rule, E2 and archive text).
- pip 25.2 source (`pip/_internal/req/req_file.py` `_decode_req_file` and `COMMENT_RE`, `pip/_internal/utils/filetypes.py`, `pip/_internal/req/constructors.py` `_get_url_from_path`, `pip/_internal/utils/misc.py` `splitext`) and pytest 8.3.4 `_pytest/config/findpaths.py`.
- Read-only GitHub reads: branch protection of `main` (`gh api .../branches/main/protection`).

### Method and environment

- Local Python 3.11.9 with pip 25.2 (the system install) for pip-behaviour checks. CI uses Python 3.12 (`ci.yml` line 63, `setup-python`), so results are for 3.11 and pip 25.2; the 3.12 and CI-pip results are an open item (F-12).
- Scratch venvs (outside the repository, never committed): `venv-pins` (pip 24.0 bundled, pytest 8.3.4, PyYAML 6.0.2, jsonschema 4.26.0 from `requirements-lint.txt`) and `venv-evil` (a copy of `venv-pins` plus one local wheel).
- An independent implementation of checks a0 to a3 was written from the plan text only (not from any repository code, since the step does not exist yet). It was run with `python -I` against a 55-variant corpus (10 expected accept, 45 expected refuse). For each accepted variant, pip 25.2's own parser was run with `python -I` and the result compared with the expected pins.

## Attacks and results

### A. Refusal rule D.CSB.1(a) (checks a0 to a3)

| # | Attack | Result |
| --- | --- | --- |
| A1 | Real files `requirements-lint.txt` and `requirements-plan-tests.txt` | **Accepted** by all four checks. pip 25.2 reads `pytest==8.3.4` (and the lint pins) with no options and no link. PASS |
| A2 | 55 corpus variants (10 accept, 45 refuse) on the plan's E2 families and new ones: option lines (leading `-`, tab- and space-led), `@`, `://`, inline `--hash`, `;` markers, `$` variables, `/` and `\`, whitespace inside a requirement, `#` glued to a version, trailing `+`, `_` and `-`, trailing dot, archive suffixes in every letter case (`.zip`, `.whl`, `.tar.gz`, `.tar.bz2`, `.tar`, `.tgz`, `.tbz`, `.tar.xz`, `.txz`, `.tlz`, `.tar.lz`, `.tar.lzma`), UTF-8 BOM, UTF-16 with and without BOM, NBSP, CR, CRLF, VT, FF, FS, NUL, DEL, `coding` in a comment in any case (line 1, 2 and trailing), non-ASCII comment | **All 55 match the expected verdict.** For every accepted variant pip 25.2 gives no options and no link. PASS (see F-11 for the test harness) |
| A3 | Accepted-but-odd forms: `foo==1.0.zip0`, `foo==1.0.tar.gz.1` (archive text in the version but not a suffix) | Accepted by the checks; **pip 25.2 raises** a `packaging` parse error on them, so `pip install` fails. Fail-closed. PASS (see F-10) |
| A4 | Trailing-comment and tab-comment positives: `foo==1.0 # c`, `\tfoo==1.0\t#c`, `# foo==1.0.zip` | Accepted; pip agrees (comment removed, `foo==1.0` only). PASS |
| A5 | a0: symbolic link `scripts/link.txt` to a regular file | **Refused** (`a0`), because `os.lstat` reports a symlink. PASS |
| A6 | a0: directory named `scripts/requirements-lint.txt` | **Refused** (`a0`). PASS |
| A7 | a0: hard link to a valid file | **Accepted**, correctly: the bytes checked are the bytes read and the bytes pip reads. PASS |
| A8 | a0: intermediate symlinked directory (`scripts` itself a symlink) | Not refused (`lstat` checks only the last component). Not a bypass: the check and pip resolve the same path and read the same bytes. Recorded as F-9 (hardening only). PASS with note |
| A9 | a0 TOCTOU (replace file between `lstat` and read) | Needs a writer inside the same step; no PR code runs between steps in the job. Not exploitable as the step is written. Recorded in F-9. PASS with note |
| A10 | Rule removed by a PR editing `ci.yml` | Not blocked by the rule (the PR runs its own workflow). Accepted residual D-10; the owner merge of `.github/` changes is the control. Not re-litigated. Noted in F-6 and F-11 |
| A11 | Name-level attack: a pinned name that is a hostile PyPI package (`evilhook==1.0`) | **Accepted** by the refusal, as the plan says (SR-3, D-6). The consequence is the subject of attacks C2 to C4 and finding F-1 |

### B. Scope and what the catalog test loads (D-1, D-2, OD-3)

| # | Attack | Result |
| --- | --- | --- |
| B1 | `scripts/requirements-lint.txt` changes (installed unconditionally in the same job before the test; not in the OD-3 list) | **Not held.** AGENTS allows an agent merge of this file (not `.github/`, not branch protection). Reaches the catalog test's interpreter (C2). **Fails: F-1** |
| B2 | `.pytest.ini` (pytest 8.3.4 reads it, `_pytest/config/findpaths.py` line 93; not in the OD-3 list; not in the classifier) with `addopts = --deselect tests/test_catalog.py::test_catalog_bad` | Under `python3 -I -m pytest`: **`1 passed, 1 deselected`, exit 0**. Control without the file: `1 failed`, exit 1. The same content in `pytest.ini` (in scope) behaves the same way, so the scope lists the file but not its twin. **Fails: F-3** |
| B3 | `tests/jsonschema.pyc`, a sourceless compiled module in `tests/` (`*.pyc` is not in the OD-3 list; the test imports `jsonschema` if it uses the schema library) | Under `-I`, the shadow is imported (`jsonschema.__file__` is the `.pyc`); control without it passes. **Fails: F-3** (applies only if the catalog test imports the shadowed module; the plan does not say which modules it imports, see F-3) |
| B4 | `tests/conftest.py`, `tests/__init__.py`, `conftest.py`, `pyproject.toml`, `setup.cfg`, `tox.ini`, `*.pth`, `sitecustomize.py` | Named by the OD-3 list (`tests/**/*.py`, `conftest.py` anywhere, `pyproject.toml`, `setup.cfg`, `tox.ini`, `*.pth`, `sitecustomize.py`, `usercustomize.py`). **Held as written.** PASS as far as the list goes |
| B5 | `docs/capabilities/`, `tests/test_capability_catalog.py`, `docs/verification/units.yaml`, `docs/evidence/unit-*/closure*.md` (D-2) | Named. Consistent with the classifier additions. PASS |
| B6 | `plugin` loading through `-p` in `.pytest.ini` with `pythonpath = .` | Did **not** load: pytest imports `-p` plugins before `pythonpath` is applied (`No module named 'evilplug'`). Not an attack vector as written; the `addopts --deselect` route (B2) does not need it |

### C. C10 and the import of `yaml` (Section 8.3)

| # | Attack | Result |
| --- | --- | --- |
| C1 | Baseline: C10 as written on a clean `venv-pins` under `-I` | `2 passed`. PASS |
| C2 | A pinned package (`evilhook==1.0`, local wheel; its `.pth` sets `sys.modules['yaml']` to a fake module whose `__file__` is the real origin and whose `safe_load` returns a canned value) installed into `venv-evil` | **C10 passes** (`PathFinder` origin is the real site-packages file, `yaml.__file__` matches it), while `yaml.safe_load("a: 1")` returns `{'fake': True}` and the second test fails. **C10 does not detect startup-injected `sys.modules` entries.** **Fails: F-2** (reaches via F-1) |
| C3 | Meta-path finder installed by the same `.pth` (not run; same class as C2) | Expected to pass C10 in the same way, since C10 uses `PathFinder` only. Recorded, not separately executed |
| C4 | `tests/yaml.py` setting `__file__` to a site-packages path, with `tests/` first on `sys.path` (E3) | Refused by C10's origin check as written (origin is under `tests/`). PASS by reading the spec; the E3 test is in the builder's list |
| C5 | Root `yaml.py` under `-I` (E1) | Not on `sys.path` under `-I` (safe_path). Passes under `-I`, as E1 says. PASS |

### D. Packet gate: M0 to M5 and the diff filter (D-3, D-8, D-9)

| # | Attack | Result |
| --- | --- | --- |
| D1 | Plan-named packet `docs/plans/evil-plan.md`: 15 numbered headings (no `## 16`), no version row | Current `lint-plan-template.py` **fails** it (`missing required section: Evidence Manifest`, `canonical-standard plan missing required marker`). Independent reading of **M0 as written: "NOT A PACKET"**, so M0 skips it. **Regression. Fails: F-4** |
| D2 | `docs/plans/capability-catalog.md`: same body, name without plan/phase, 15 headings | Current linter **fails** it (the first-60-lines heading route matches `# Capability Specification Plan`). M0 as written: **not a packet**. **Fails: F-4** |
| D3 | Control: 16 headings, no version row | M0 as written: packet (sixteen headings); M1 then fails `VERSION_ROW_MISSING`. Current linter fails it too. PASS |
| D4 | Renamed-and-revised packet `docs/plans/cs-x-plan.md` to `cs-x-plan-renamed.md` with `## 13` removed (R086) | CI command `git diff --name-only -z --diff-filter=AM ... -- 'docs/*.md' 'docs/**/*.md'` **lists nothing**; with `--no-renames` (as the classifier does) the file is listed and the current linter **fails** it. **Fails: F-5** (present on `main` today) |
| D5 | Citation rule D-3: an agent adds a ledger row containing the packet path in the same pull request, then cites it from a packet declaring 2.0.1 | By the spec text, M2 accepts a citation to "an existing row ... that contains the packet path", with no check that the row existed before the change. Not executed (it is a reading of the rule); the record is a record-only row under AGENTS. **Fails: F-7** |
| D6 | Map gate M3 with a citation: does a citation exempt a packet from the map? | No. A changed packet that cites a transition row must carry the map (M3). So the citation can only add a requirement, not remove one. PASS as to the exemption; F-7 is about the owner decision the citation stands in for |
| D7 | Two version rows, renamed key `Standard version and status`, backtick and space normalisation | Consistent with M1 and N-6. PASS |
| D8 | Existing plan steps run on main today: `python3 scripts/lint-plan-template.py` (and the other `python3` plan steps without `-I`) with a shadow `scripts/re.py` (non-held, agent-mergeable) | **The shadow runs.** Plain `python3` executed `scripts/re.py` (the marker printed from the shadow, then the import chain broke). Under `python3 -I` the real `re` is used and the check runs normally. **Fails: F-6.** The exposure is present on `main` today, not introduced by 1.3.3 |
| D9 | `D-9` timing: does D.CSB.1 itself carry the `-I` change? | The plan says D-9 settles "before D.CSB.2 merges" (Section 2) and places it in D.CSB.1(d) (Section 3.1), and says a step that cannot run under `-I` is "reported, not left unchanged". The timing and the unchanged-step allowance are ambiguous. **F-6** |
| D10 | Activation bundle: 5.0.0 pin added to `validate-plan-standard-v5.py` in the same change as the archive | The pin is self-asserted in the PR that moves it. EG.CSB.2 does not compare the pin to the 5.0.0 blob on `origin/main` (`8169dcda…`). **F-8** |

### E. The E2 list, the harness and the 19 catalog variants (Section 13)

| # | Attack or check | Result |
| --- | --- | --- |
| E-count | Counted the E2 variants: 9 (option and continuation families) + 9 (boundary characters) + NBSP, BOM, UTF-16 (21), plus 6 archive, 2 declaration on lines 1 and 2, 1 on line 3, 2 `cp037`/UTF-16, 1 `re.py`, 2 trailing-dot, 1 `+` (15) = **36**. Catalog V1 to V19 = **19**. Both match the text | PASS (count) |
| E-harness | The harness loads `ci.yml`, finds the step by name and runs its `run:` text under `bash` in a temporary directory | The step does not exist in `ci.yml` at this head, so the harness cannot be run yet. The test must assert the step exists exactly once, is unconditional and is ordered before the install step, or a pull request that deletes it passes. **F-11** |
| E-V | The 19 catalog variants (V1 to V19) are each defined by check name and expected failure | Defined well enough to test; the import-level variants (V11 to V19) depend on how the test loads YAML (see F-3 and the open item on the test's imports). PASS with note |

## Findings

Each finding has a verdict. Overall verdict: **REQUEST CHANGES**.

**F-1 (High). The owner hold does not cover the file that installs packages into the catalog test's interpreter, and the D-6 rationale is wrong.**
- Evidence: `scripts/requirements-lint.txt` is installed unconditionally in the same job before the test (`ci.yml` lines 83 to 86) and is not in the OD-3 scope (Section 2) or the classifier additions (Section 3.1 (c)). The refusal accepts any pinned name (attack A11). A `.pth` in an installed wheel changes the interpreter before the test (attack C2). D-6 says "requirement changes already go to the owner under CODEOWNERS". Branch protection on `main` reads `require_code_owner_reviews: false` and `required_approving_review_count: 0` (read-only `gh api` call, this session). CODEOWNERS is not enforced, so an agent may merge the file under AGENTS.
- Verdict: **REQUEST CHANGES.** Add `scripts/requirements-lint.txt` to the OD-3 scope and to classifier (c), and correct the D-6 rationale (or the owner accepts the residual with the correct reason). The D-6 acceptance row must say that the catalog test's interpreter is part of the risk.

**F-2 (Medium). C10 can be satisfied when `yaml` is replaced before the test runs.**
- Evidence: C10 uses `PathFinder.find_spec` only and then imports `yaml`. A module already in `sys.modules`, or a meta-path finder installed at start-up, changes what `import yaml` returns while the origin check still passes (attack C2 reproduced: `test_c10_as_written` passed with a fake `yaml`).
- Fix (text): (a) assert `'yaml' not in sys.modules` before the import; (b) compare `importlib.util.find_spec('yaml').origin` (which goes through `sys.meta_path`) with the `PathFinder` origin; (c) assert `sys.meta_path` and `sys.path_hooks` equal their expected defaults; (d) keep the `Path.resolve()` containment check and also test the unresolved origin path. Verdict: **REQUEST CHANGES** (text; EG.CSB.1 must add a variant for C2).

**F-3 (High). The OD-3 scope misses pytest configuration and bytecode that change the catalog test's outcome.**
- Evidence: `.pytest.ini` is read by pytest 8.3.4 and is not in the OD-3 list or classifier. A `.pytest.ini` with `addopts = --deselect …` turns a failing catalog check into `1 passed, 1 deselected` under `-I` (attack B2, reproduced; the same content in `pytest.ini` behaves the same way). Sourceless `tests/*.pyc` is not in the list either and shadows an import under `-I` (attack B3, reproduced). Which modules the test imports is not stated in the plan.
- Fix (text): add `.pytest.ini`, `**/*.pyc` and `**/__pycache__/**` to the OD-3 scope and to classifier (c); state the complete list of modules and files the test reads (schema, registry, loader) and hold each of them; add a C10-style origin check for any third-party module the test imports, not only `yaml`. Verdict: **REQUEST CHANGES.**

**F-4 (High). M0 as written (D-8) removes the existing packet check for plan-named files, a regression on `main`.**
- Evidence: the current `is_plan()` includes a file named with `plan` or `phase`, and any document whose first 60 lines have a plan or phase heading. The M0 text replaces "the name and first-60-lines test for plan or phase", so a packet is only a packet with a version row or sixteen numbered headings. Attacks D1 and D2 reproduced: the current linter fails both files; M0 as written returns "not a packet" for both. The rev131 record (N-3, O-8) asked for the exclusions to be dropped, not for the inclusion to be dropped.
- Fix (text): packet = (current name and heading heuristic) **or** (version row) **or** (sixteen numbered headings). Better, default-deny: every `docs/plans/*.md` added after the cut-off is a packet unless it is on the exact-path list. Verdict: **REQUEST CHANGES.**

**F-5 (Medium). CI's diff filter drops renamed packets from both lint lists (pre-existing on `main`).**
- Evidence: the step "Validate changed plans and phases" uses `--diff-filter=AM` (changed list) and `--diff-filter=A` (added list) without `--no-renames`. Attack D4: a revised and renamed packet shows as `R086` and is listed by neither command, while with `--no-renames` the linter fails it. The classifier, by contrast, passes `--no-renames` and says why. M0's "every added or changed packet" is therefore false in CI.
- Fix: add `--no-renames` (or `--diff-filter=ACMR`) to both commands in `ci.yml`. This is a `.github/` change: the owner merges it. Verdict: **REQUEST CHANGES.**

**F-6 (Medium). Plan steps run `python3` without `-I`, so a file in `scripts/` runs in place of a standard-library module (pre-existing on `main`); D-9 is late and ambiguous.**
- Evidence: attack D8 reproduced. Plain `python3 scripts/…` puts `scripts/` first on `sys.path`; a non-held `scripts/re.py` executes. The plan steps that do this are on `main` now. D-9 places the `-I` change in D.CSB.1(d), which needs the owner's merge and follows this review; Section 2 says D-9 settles "before D.CSB.2 merges" and that a step which cannot run under `-I` is "reported, not left unchanged". Both allow the exposure to persist.
- Fix: move the `-I` change for every `python3` plan step into its own owner-merged `ci.yml` change now, not into D.CSB.1. Remove the "left unchanged" allowance: each step runs under `-I`, or the owner accepts a named residual row. Verdict: **REQUEST CHANGES.**

**F-7 (Medium). The citation rule (D-3) lets an agent satisfy the owner decision of M2 with a row the same change adds.**
- Evidence: M2 accepts a citation to "an existing row of `docs/evidence/gate-ledger.md` that contains the packet path". A row added by the same pull request is "existing" in the working tree. AGENTS says an agent's merge of a ledger row is a record only, not a decision (`AGENTS.md`, "Governing Decisions" and "Agent Merges During App Build"). Attack D5 reads as a bypass of the fail-closed rule (Section 15, "the owner chooses"). The map requirement still applies (D6), so the impact is the owner decision, not the map.
- Fix (text): the cited row must already exist at the pull request base (`git show <base>:docs/evidence/gate-ledger.md`), i.e. it was merged by the owner before this change. Verdict: **REQUEST CHANGES.**

**F-8 (Low). The 5.0.0 archive pin is self-asserted in the change that moves it.**
- Evidence: attack D10. Changing the archive and its pin in one change passes the validator. EG.CSB.2 only states the archive equals blob `8169dcda…`, and does not say the check compares to `origin/main`.
- Fix (text): EG.CSB.2 compares the archive with the blob of the standard on `origin/main` at the activation base, and records that result in `eg2-activation-review.md`. Verdict: **REQUEST CHANGES** (text; Low).

**F-9 (Low). Hardening notes on rule a0 (not bypasses).**
- `os.lstat` checks only the last path component (attack A8). Both the check and pip follow the same intermediate symlink, so the bytes agree. Recommend an explicit `os.path.realpath` containment check against the repository root, or a `O_NOFOLLOW` open where the platform has it (not on Windows). TOCTOU (attack A9) is not reachable inside one step. Verdict: **PASS** (note only).

**F-10 (Low). The accept set includes non-PEP 440 versions that pip then rejects.**
- Attack A3: `foo==1.0.zip0` and `foo==1.0.tar.gz.1` pass the checks and fail in `packaging` inside pip, so `pip install` exits non-zero. Fail-closed, so it is not a bypass. Verdict: **PASS** (note only).

**F-11 (Low). The E2 harness must check that the refusal step exists, and must run it as the workflow does.**
- The step does not exist yet (attack E-harness). A pull request that deletes or moves the step would pass a harness that only runs the step's `run:` text if it is found. Fix (text): assert exactly one step with the name, unconditional, ordered before "Install pinned lint dependencies", and run its `run:` under `bash -e {0}`, the GitHub default, not plain `bash`. Verdict: **REQUEST CHANGES** (text; Low).

**F-12 (Low, open). The result is for Python 3.11.9 and pip 25.2; CI uses Python 3.12 and an unpinned bundled pip.**
- The analysis rests on pip 25.2's source. The CI job uses `setup-python` 3.12 (`ci.yml` line 63) whose bundled pip is not pinned. Recommend the refusal step print `pip --version` and `python3 --version`, and that EG.CSB.1 run the E2 corpus on the CI pip. Also state the rule's dependence on pip's decode path (`_decode_req_file`), which the plan already cites. Verdict: **PASS** for pip 25.2; **open** for CI.

**F-13 (Low). Two plan-text ambiguities in the refusal rule.**
- (a) After comment removal the plan must strip spaces again; otherwise `foo==1.0 # c` fails the pin regex. The positive control expects it to pass. (b) The fence "a comment runs from a `#` that starts the line or follows whitespace" is correct against pip's `COMMENT_RE` (`(^|\s+)#.*$`); say so in the text. Verdict: **REQUEST CHANGES** (text; Low).

## What passed

- The refusal rule's checks a0 to a3 as written: 55 of 55 corpus variants have the expected verdict; for every accepted file pip 25.2 reads plain pins only (no options, no link). Symlinks and directories are refused; a hard link to a valid file is accepted.
- The OD-3 list as written covers `tests/**/*.py`, `conftest.py`, `pyproject.toml`, `setup.cfg`, `tox.ini`, `*.pth`, `sitecustomize.py`, `usercustomize.py`, `docs/capabilities/`, `docs/verification/units.yaml` and closure files. The gaps are listed in F-1 and F-3.
- The E2 count (36) and the catalog count (19) match the text.
- The `-I` premise for E1 holds at this head: no `tests/__init__.py`, no root `pytest.ini`, so pytest puts `tests/` on `sys.path`, not the root.
- The job has `permissions: contents: read` and no secret use, so D-5's premise (the `yamllint` and Ansible installs have no secret) holds at this head.
- The D-3 citation pattern is not an exemption from the map (D6).

## Open items for the owner

1. Decide F-1: add `scripts/requirements-lint.txt` to the OD-3 scope, and correct the D-6 rationale (CODEOWNERS is not enforced: `require_code_owner_reviews` is false and 0 approvals are required on `main`).
2. Decide F-3: add `.pytest.ini`, `*.pyc` and `__pycache__` to the OD-3 scope; the builder must list every file the catalog test reads.
3. Decide F-4: the M0 packet rule must keep the current inclusion heuristic (name, heading) as an OR with the content rule, or default-deny `docs/plans/*.md`.
4. F-5 and F-6 are `ci.yml` changes that need an owner merge: `--no-renames` on both diff commands, and `-I` on every plan `python3` step now, not in D.CSB.1.
5. F-7: decide whether the citation must cite a row that existed at the base commit (recommended).
6. F-2, F-8, F-11, F-13: text changes for the builder's EG text.
7. F-12: confirm the CI pip version; the refusal step should print it.

## Verdict

**REQUEST CHANGES** at head `8199944dd692c021c5b8981601bc53b83815e088`. The refusal rule holds for what it checks. The packet's surrounding controls do not: F-1 and F-3 let a change outside the owner hold alter the catalog test's outcome, F-2 weakens C10, and F-4 removes a packet check that exists on `main`. Nothing here approves the plan. The owner decides D-1 to D-10 by merging their rows.

## Reproduction notes

All attack corpora and demos were built in a scratch directory outside the repository and were not committed. The rule implementation used for A1 to A11 was written from the plan text. The C2 wheel and venvs are scratch-only. The git rename test (D4) used a scratch repository. No secret file was read or printed. The gh read was branch protection metadata only.
