# Security pass: CAPABILITY-SPEC-CS1B-PLAN revision 1.3.2 (Review Manifest seq 7)

**Verdict: REQUEST CHANGES.** Nothing is approved. This record is not an owner approval, a ledger row, or a maturity claim.

**Scope of this verdict: revision 1.3.2 at head `93ac761d` only.** A sibling session reports that the plan head has moved to revision 1.3.3 (head `8199944d`, blob `fe0afcaea710b852c8c29676e0c2413ce593c84e`). That report is unverified by this pass. This pass did not read revision 1.3.3, so this verdict does not cover it and is stale for it.

## Record identity

| Field | Value |
| --- | --- |
| Frozen head | `93ac761d4328c225fd88572f4e70cb3c1b581a77` (confirmed with `git rev-parse HEAD`) |
| Plan file | `docs/plans/capability-spec-cs1b-plan.md`, blob `1ced3cbf4e853b11a16a0a46e36061b39b6ff94f` (confirmed with `git ls-tree HEAD`) |
| Registry | `docs/plans/capability-spec-cs1b-plan-id-registry.yaml`, blob `1cf40d4f2893033bf78e91842bc85b49b6c74846` |
| Revision 1.3.1 for diff | head `d39ae395`, blob `2ea200f15efea2377e59dccbe3dd529240164426` |
| Role | Security Reviewer (`AGENTS.md` Agent Roles; standard Section 7; plan Review Manifest seq 7) |
| Model | `claude-haiku-5-5` |
| Session | Fresh session named "Fresh security pass: CS-1b plan rev 1.3.2" (short ref `4caa54`). I could not confirm the full `local_` session id from inside the session. |
| Branch | `cs1b-sec-pass-rev132` (new on origin; this record is the only file added) |
| Date | 2026-10-22 (UTC) |

## Independence

- I did not write revisions 1.3.0, 1.3.1 or 1.3.2 and did not plan them.
- I did not perform the Tier 2 passes (seq 1, seq 2) or the earlier security passes (seq 3, seq 5, seq 6, sessions `cs1b-sec-rev130` and `cs1b-sec-rev131`). I read the rev130 and rev131 records only after forming my own view, and I treat their findings as claims I checked, not as evidence.
- I did not change any plan, repository, `.github/` or ledger content. I did not approve, merge, or write a binding ledger row.

## Scope and method

Read: `AGENTS.md` (Agent Roles, Sections 4, 9, 12, 14, 15); the whole plan at the frozen head, and `git diff d39ae395 93ac761d` for the plan; `.github/workflows/ci.yml` (job `fast-validation`, all `pip` and `python3` invocations, job `needs`); `.github/scripts/classify-ci-changes.sh`; `.github/CODEOWNERS`; `scripts/requirements-lint.txt`; `scripts/requirements-plan-tests.txt`; `ansible/requirements-python.txt`; `scripts/lint-plan-template.py` (`is_plan`, `EXCLUDED_PARTS`, `COMPATIBILITY_POINTERS`, `ARCHIVED_STANDARDS`); pip 25.2 source (`_internal/req/req_file.py`, `constructors.py`, `utils/filetypes.py`, `utils/misc.py`).

Tools (all outside the repository, in a scratch directory that is not committed):

- Windows: Python 3.11.9 with a scratch venv that has pip 25.2, PyYAML 6.0.2 (from `scripts/requirements-lint.txt`) and pytest 8.3.4 (from `scripts/requirements-plan-tests.txt`). Run with `-I`; `sys.flags.safe_path` is `True` there.
- Linux: WSL Ubuntu, Python 3.14.4, scratch venv with pip 25.2. CI uses Python 3.12, which I did not run.
- Pip drift: scratch venvs with pip 24.0, 25.0.1 and 25.3 (Windows).
- Refusal rule: my own implementation of the three checks of D.CSB.1(a) (bytes, backslash, form and archive suffix), written from the plan text.
- Pip oracle: pip's own `preprocess` / `handle_line` / `install_req_from_line`. A line counts as dangerous if it is an option line, if it carries a live option, or if pip makes a `link` or a URL, or a marker, out of it.
- Corpus: 36 E2 variants of EG.CSB.1 (revision 1.3.2 text) and 34 further adversarial variants. Each was run on pip 25.2 on Windows and Linux, and on pip 24.0, 25.0.1 and 25.3 on Windows.

## Results of the refusal rule (D.CSB.1(a)), pip 25.2

**Summary.** Every one of the 36 E2 variants is refused. Both real requirements files and a pin with a trailing comment pass. In the 34 extra variants, the rule never accepts a line that pip would act on as an option, a link or a URL. The only label mismatches are two lines that the rule accepts but pip rejects as invalid (`foo-==1.0` and `foo==1.tar.1`). Neither is a security effect: pip fails the install.

| Group | Variants | Refused by | Pip effect when not refused |
| --- | --- | --- | --- |
| E2-01 to E2-09 (option, `@`, URL, hash, backslash) | 9 | a3-form (7), a2-backslash (2) | option or link |
| E2-10 (9 boundary characters) | 9 | a1-byte | option line |
| E2-19 NBSP, E2-20 UTF-8 BOM, E2-21 UTF-16 BOM | 3 | a1-byte, a1-decode | option or pin |
| E2-22 archive pins, absent and present (6) | 6 | a3-archive | `file:` link for `.zip` and `.tar.gz`; pip rejects the `.whl` name |
| E2-28 to E2-32 (PEP 263 declarations, cp037, UTF-16) | 5 | a1-coding (4), a1-decode (1) | pip reads an option line (oracle, E2-28 and E2-29); the others are refused for the same reason |
| E2-33 root `re.py` | 1 | interpreter control, see below | shadow runs without `-I` |
| E2-34, E2-35 trailing dot, absent and present | 2 | a3-form | pip makes a `file:` link to `foo==1.0.zip` on Windows in both cases (the link fails when the file is absent) |
| E2-36 trailing plus | 1 | a3-form | invalid requirement |

E2-33 (interpreter): with `python -` in a directory holding `re.py` (no `-I`), the shadow ran (exit 7). With `python -I -` it did not; the stdlib `re` loaded (exit 0). So `-I` on the refusal step is required, and the plan text has it.

Positive controls: `scripts/requirements-lint.txt`, `scripts/requirements-plan-tests.txt`, `pyyaml==6.0.2  # note`, an empty file, and a comment-only file all pass the rule. The pip oracle reads them as plain pins.

Extra attacks (all results are for pip 25.2 on Windows; the Linux run matched line for line):

- Archive suffix in other letter cases, with a space or tab before a comment, glued to `#`, bare `.tar`, `.ZIP` and `.Tar.Gz` present on disk: refused, and pip would resolve them to a local file in every present case.
- Trailing dot on a local label (`foo==1.0+local.1.`): refused. `foo==1.0+local.1` and `foo==1.tar.1`: accepted, plain; pip rejects `1.tar.1` as a version.
- `===`, `~=`, `*`, `${X}`, `!`, `_` at the end, a leading dot, a CR-LF line end, DEL, UTF-8 inside a comment, a backslash inside a comment, `coding` in a comment in any case: all refused.
- `tests==1.0`, `scripts==1.0`: accepted as plain pins. The rule checks form only (SR-3, owner item).

Drift: the same verdicts hold on pip 24.0, 25.0.1 and 25.3 for every variant. The CI pip version is not recorded in the plan and I could not check it (see S7-9).

## Attacks on the security-controlling paths (not the rule itself)

| # | Attack | Result |
| --- | --- | --- |
| A1 | `tests/yaml.py` shadow with `__file__` set to site-packages, run with `python -I -m pytest` (prepend mode) | **Refused by C10.** The catalog test fails; C10 fails before the shadow is imported. |
| A2 | `conftest.py` puts a fake `yaml` in `sys.modules` (with `__file__` = the real origin, found by `PathFinder.find_spec`) | **C10 passes and the catalog test passes** (with a catalog whose real content fails). Breaks C10's stated claim. See S7-3. |
| A3 | `tests/__init__.py` does the same injection | **C10 and the catalog test pass.** Still passes with `--noconftest --import-mode=importlib -c <empty>`. See S7-3. |
| A4 | `conftest.py` installs a `sys.meta_path` finder that loads a fake `yaml`; C10 uses `PathFinder`, which does not consult `meta_path` | **C10 passes and the catalog test passes.** See S7-3. |
| A5 | `conftest.py` marks `test_catalog` as skipped | Exit 0 with "1 skipped". Vacuous pass. With `--noconftest -c <empty>` the catalog test runs and fails as it should. See S7-4 and S7-5. |
| A6 | `.pytest.ini` with `addopts = --deselect ...catalog` | Exit 0 with "1 deselected". pytest 8.3.4 reads `.pytest.ini`; it is not in the OD-3 scope. With `-c <empty>` the test runs. See S7-5. |
| A7 | `tests/colorsys.py` shadow of a stdlib module the test process has not yet loaded | **Shadowed** under default prepend mode. Under `--import-mode=importlib` it is not. C10 guards `yaml` only. See S7-4. |
| A8 | Shadow of `yaml`'s own stdlib dependencies (`tests/datetime.py`, `base64`, `binascii`) | Not shadowed in this run (already loaded). Not exploited. |
| A9 | `ansible/requirements-python.txt` with `--index-url http://<host>/simple` and an explicit `pyyaml==<other version>` (line 167 of `ci.yml`, same job, runs before the plan steps, no refusal) | **pip honours the option.** A dry run with a closed local index shows `Looking in indexes: http://127.0.0.1:9/simple`. Without the option line pip would install `PyYAML-6.0.3` from PyPI. So a file that the refusal does not read can install a replacement `yaml` into site-packages, which C10 accepts. See S7-1. |
| A10 | `scripts/re.py` containing `raise SystemExit(0)`, next to a copy of `lint-plan-template.py` (run as `python3 scripts/lint-plan-template.py`, as CI does) | **Exit 0 with no output**, for a packet that fails the real lint (exit 1). With `python -I` the real lint runs and fails. See S7-2. |
| A11 | Packet detection (model of M0 and M1 as written): bold key `**Standard version**` with no headings; bold key with undotted headings (`## 1 Objective`); `<span>` around the key | **Not a packet; no check runs** (by the model; the implementation does not exist yet). See S7-6. |
| A12 | CI selection (`git -c core.quotePath=false diff --name-only -- 'docs/*.md' 'docs/**/*.md'`) over `docs/plans/b.MD`, `docs/plans/e.markdown`, `plans/d.md` | **Not selected.** `docs/plans/f.md` and `docs/x/y/c.md` are selected. See S7-6. |
| A13 | Copy of the standard at `docs/evidence/`, declaring `2.0.1` with no map | Caught as `VERSION_NOT_ACTIVE` by M2, if M0 detects it (a plain key row is detected). The exact-path exclusion cannot be spoofed by a same-named file elsewhere (N-3 answer below). |
| A14 | A symlink named `docs/evidence/x.md` to `docs/archive/plan-and-phase-standard-4.0.0.md` (resolves to an excluded path) | Not a packet; no gain, because the archive is a pinned non-packet. Not a bypass. |
| A15 | A changed packet declaring `5.0.0` and citing `O90` (or any token-shaped text) in its `Standard version` value | M2 passes on the citation alone; M3 applies only to a packet that declares the active version, so the map is not required. See S7-7. |
| A16 | Pin `foo==1.0.zip.` with `foo==1.0.zip` on disk, on Windows | pip makes a `file:` link to the archive name, which installs from the file when it is present. The version rule refuses the line. |

## Answers to the review questions

**(1) N-1, the C10 origin check and the OD-3 scope.**
- A `tests/yaml.py` shadow cannot pass C10 (A1). Its origin is under `tests/`.
- `tests/__init__.py`, `conftest.py` and a `meta_path` hook can pass C10 and change the catalog test, because they run before C10 and can put a `yaml` object in `sys.modules` or in the import path that `import yaml` uses (A2 to A4). The plan's statement that "a module that sets its own `__file__` cannot pass, because the origin is found from `sys.path` before the import" holds only for shadows found on `sys.path`. It does not hold for code that runs earlier in the same process.
- A `pytest.ini` (or `.pytest.ini`) can deselect the test (A6). `conftest.py` can skip it (A5). `-c <empty>` and `--noconftest` remove both (checked).
- The OD-3 list is incomplete and its classifier patterns are wrong as written (S7-5).

**(2) N-2, the version regex and the trailing dot.** The regex ending in a letter or digit, with the suffix check after lower-casing, refuses every archive-resolving line that I tried, including `foo==1.0.zip.` on Windows (A16). Pip 25.2 resolves exactly the twelve suffixes listed on both Windows and Linux. The rule's accepted set contains no line that pip resolves as an archive. **PASS** (finding 1).

**(3) N-3, M0 replacing `is_plan()`.**
- Exact-path exclusions are sound against spoofing. A file at the same name in another directory has a different resolved path, so it is not excluded, and a copy of the standard under `docs/evidence/` is a packet (A13). The three new EG.CSB.2 cases are the right ones.
- But M0 detection is keyed to formatting that a packet author can change without changing the packet (A11), and the CI selection does not cover every packet location (A12). See S7-6.
- The `planning-standard.md` name exclusion is removed as the text says. `docs/planning-standard.md` is a one-line pointer with no key row and no headings, so it is not a packet. No other change follows.

**(4) D.CSB.1(a) as it now reads.** The three checks are sound against every variant in the E2 list, and both positive controls pass, on pip 25.2 on Windows and Linux (and on the other pip versions for the 36 variants). The `-I` here-document requirement is needed and stated (E2-33). **PASS for the rule.** The rule does not close the install path of the job: see S7-1.

**(5) Changes since `d39ae395`.** The diff matches the text: C10 wording; OD-3 scope extended to `tests/**/*.py`, `conftest.py`, `pytest.ini`, `pyproject.toml`, `setup.cfg`, `tox.ini`, `*.pth`, `sitecustomize.py`, `usercustomize.py` and `scripts/requirements-plan-tests.txt`; classifier (c) extended to the OD-3 scope; the N-2 regex; M0 replacing `is_plan()`; three EG.CSB.2 cases; EG.CSB.1 gains E3 and the count 36. The changes answer N-1 to N-3 in part. The gaps they leave are the findings below.

## Findings

Each finding states a failure scenario. Verdicts are PASS or REQUEST CHANGES.

**1. PASS. N-2, the version rule.** Failure scenarios tried: `foo==1.0.zip.` with the file on disk (Windows), `foo==1.0.ZIP` and `foo==1.0.Tar.Gz` on disk, `foo==1.0.zip ` and `foo==1.0.zip<TAB>#c`, `foo==1.0+local.1.`. All refused, and pip resolves the first and the mixed-case ones to the archive. `foo==1.0+local.1` and `foo==1.tar.1` are accepted and are not archives. Open for the implementation: compare the suffix on the text after comment removal and trailing spaces, as the plan says.

**2. PASS. D.CSB.1(a) rule and E2 variants.** All 36 E2 variants are refused by the check the plan names, the positive controls pass, and the interpreter variant needs `-I` (run). Verified on pip 25.2 (Windows, Linux) and the rule's verdicts are unchanged on pip 24.0, 25.0.1 and 25.3. Open: the install-path gap in finding 4 is outside the rule.

**3. PASS (conditional). N-3, exact-path exclusions.** The exclusion compares resolved paths to the three exact files, so a same-named file in another directory is not excluded (A13). The condition: the implementation must keep the exact comparison (not a name or a path tail) and must not weaken it to a substring test. Findings 6 cover the detection gaps that remain.

**4. REQUEST CHANGES. S7-1 (High; carried as F-11 / SR-8, escalated).** `ci.yml` line 167 (`pip install -r ansible/requirements-python.txt`) and line 162 (`pip install yamllint`) run in the same `fast-validation` job, after the refusal step of D.CSB.1(a) is placed and before the plan steps. The refusal reads only the two plan requirements files. A pull request that changes `ansible/requirements-python.txt` (the classifier sets `ansible` for `ansible/*`) can add `--index-url` and a `pyyaml==` pin that differs from the installed 6.0.2, and pip installs a replacement `yaml` into site-packages outside the repository (A9). C10 accepts a site-packages origin, so the catalog test then imports the replacement. The change is in a file that is not in CODEOWNERS and not in the OD-3 scope, and the plan job runs in the same job when the PR also changes `docs/`. This escalates the rev130 F-11 from Medium: the one catalog check the plan builds to protect the test is the one that the install defeats.
- Fix: refuse `ansible/requirements-python.txt` with the same three checks (or place a refusal before every `pip` call in the job, including line 162 with a pinned yamllint). Add an E2 variant on that file. State in D.CSB.1(a) which files the job installs.

**5. REQUEST CHANGES. S7-2 (High; new).** `ci.yml` lines 246 to 248 run `python3 scripts/lint-plan-template.py` and `python3 scripts/lint-plan-integrity.py` without `-I`, so `scripts/` is first on `sys.path` and a file `scripts/re.py` is imported in place of the stdlib module. A one-line `re.py` that exits 0 makes both checks pass silently (A10, run against a copy of the real lint). `scripts/` is in no CODEOWNERS line for these lint scripts and in no classifier pattern, so the file looks harmless in review; under `AGENTS.md` 2.1 an agent may merge when the required checks pass. D.CSB.2's M0 to M5 depend on these steps, so the map requirement can be switched off by a file the plan does not protect. The same is true of `check-build-phase-adapters.py` (line 231) and `check-agent-contract.py` (line 235), and of the `python3 -m pytest` step (line 221), which imports from the repository root.
- Fix: run the lint steps that enforce D.CSB.2 under `python3 -I` (it is a step-line change in D.CSB.2's scope, because D.CSB.2 is what makes M0 to M5 binding). Record the pre-existing `-I` gap for the other steps as an owner item with an expiry (T2-27), not as an accepted residual.

**6. REQUEST CHANGES. S7-3 (Medium; N-1 residual).** C10 is performed in-process, after code that may already have run in the same pytest process: `conftest.py` (A2, A4), `tests/__init__.py` (A3), and a `meta_path` hook. Each passes C10 and the catalog test. `--noconftest` removes the first; it does not remove `tests/__init__.py` (A3, checked with `--import-mode=importlib`). The plan's claim that the origin check defeats a shadow whose `__file__` is set is true only for `sys.path` shadows.
- Fix (structural, because an in-process check cannot see code that already ran): (a) the CI step fails if any of `conftest.py`, `tests/__init__.py`, `pytest.ini`, `.pytest.ini`, `pyproject.toml`, `setup.cfg`, `tox.ini`, `*.pth`, `sitecustomize.py`, `usercustomize.py` exists in the test scope (or runs the test from a copy with only the two catalog files); (b) C10 asserts `"yaml" not in sys.modules` before the origin lookup; (c) the step runs `python3 -I -m pytest --noconftest --import-mode=importlib -c <file> --rootdir . tests/test_capability_catalog.py`. (c) was checked against A2, A5 and A6; the rest is a design fix.

**7. REQUEST CHANGES. S7-4 (Medium; new).** The plan says for D.CSB.1(b) that "a module in `tests/` is refused by C10 before it is imported". C10 checks `yaml` only. Under default prepend mode a `tests/<module>.py` shadows any module the test process imports for the first time after collection starts (A7: `colorsys` was shadowed; `importlib` mode did not shadow it). The catalog test is not written yet; it is expected to import `yaml` (guarded) and stdlib modules only, but the plan does not list its imports, so the claim is not checked.
- Fix: add `--import-mode=importlib` to the step (checked: it stops A7 and A1), and state the claim as "C10 guards `yaml`; `--import-mode=importlib` keeps `tests/` off `sys.path`". Add a test that places a shadow in `tests/` for a second module and expects failure.

**8. REQUEST CHANGES. S7-5 (Medium; N-1 fix (b) incomplete).** The OD-3 scope and the classifier patterns of Section 3.1 (c) do not cover the files they name:
- `.pytest.ini` is read by pytest 8.3.4 (A6) and is not in the OD-3 scope.
- The classifier is bash `[[ == ]]` (checked). `tests/**/*.py` matches `tests/sub/x.py` but not `tests/test_x.py` or `tests/conftest.py`. `pytest.ini` and `conftest.py` match only at the root unless written `*/pytest.ini` and `*conftest.py`. A literal implementation of "the files of the OD-3 scope" therefore misses `tests/__init__.py` and `tests/conftest.py`, and a PR that changes only those does not run the catalog test.
- The OD-3 scope relies on the owner-merge hold alone; the plan states this, but the classifier gap also means no CI run.
- Fix: list each pattern in both forms (`tests/*.py` and `tests/**/*.py`; `conftest.py` and `*/conftest.py`; `pytest.ini` and `*/pytest.ini`; likewise `.pytest.ini`); add a commit-level test of the classifier with one scratch commit per file form.

**9. REQUEST CHANGES. S7-6 (Medium; N-3 residual, carried as F-9 / SR-9).** Packet detection and CI selection leave packets unchecked:
- M0 keys on the exact row text (M1 removes backticks and spaces, not `*` or HTML). `**Standard version**` or `<span>Standard version</span>` with undotted headings (`## 1 Objective`) is not a packet, and no check runs (A11).
- `ci.yml` line 244 selects only `docs/*.md` and `docs/**/*.md` by git pathspec. `.MD` and `.markdown` files, and any packet outside `docs/`, are never passed to the lint (A12, checked with git).
- The plan's packet definition ("has a Document Control row whose first cell is the key ... or carries all sixteen numbered headings") is therefore evadable by formatting alone.
- Fix: detect packets by a loose rule (case-insensitive `standard version` in any table row outside code fences; any heading matching `^#{1,6}\s*\d{1,2}\.?\s`); select `*.md` case-insensitively in CI, or state that plans outside `docs/` are refused; add EG.CSB.2 cases for each evasion above.

**10. REQUEST CHANGES. S7-7 (Medium; carried as F-7 / SR-5, not changed by 1.3.2).** A changed packet that declares any non-active version and cites any token (`O90`, or an ID that does not exist) passes M2, and M3 does not run for it, because M3 applies only to packets that declare the active version (A15). A materially revised packet can therefore avoid the map requirement of D.CSB.2 with one line. The citation is not verified by any check; the text says the reviewer does that.
- Fix: verify the citation mechanically (the ID exists in `docs/evidence/gate-ledger.md`, is a transition row, and names the packet), or apply M3 to every changed packet that is not on a listed exception. Owner item: which rule (plan Section 15 already asks for it).

**11. REQUEST CHANGES. S7-8 (Low; N-5 open).** The plan does not say that the refusal step is unconditional (no `if:`; the install it guards at line 83 is unconditional), does not require a quoted here-document delimiter (`<<'EOF'`, so the checker text is not expanded by the shell), and does not refuse non-regular files (`os.lstat` / `stat.S_ISREG`) before reading. None is exploitable in the checks I ran (git stores no FIFOs; a symlink to a device hangs the read, which is a denial of service bounded by the 15-minute job timeout). They are implementation choices that the plan leaves open.
- Fix: state the three choices in D.CSB.1(a).

**12. PASS with an open item. S7-9 (Low; new).** Pip drift: the rule's verdicts are the same on pip 24.0, 25.0.1, 25.2 and 25.3 (Windows) and on pip 25.2 (Linux, Python 3.14). The CI pip version is not recorded in the plan and I could not confirm it (ASSUMED: the Python that `actions/setup-python` installs ships its own pip, and I did not check which one). The result is therefore UNKNOWN for CI, not PASS.
- Fix (owner decision, `ci.yml`): the refusal step asserts a tested pip version (`python3 -I -c "import pip,sys; sys.exit(pip.__version__ not in ('24.0','25.0.1','25.2','25.3'))"`) or the pip version is pinned.

## Carried findings: status at this head

| Finding | Status at `93ac761d` | This pass |
| --- | --- | --- |
| F-1, F-2, F-3, F-5, F-8, F-13 (rev131 closure list) | closed by 1.3.1 | not re-checked beyond the rule tests above |
| F-4 (hold scope) | partly answered by 1.3.2 | finding 8 (S7-5) |
| F-6 (closure residual) | open; owner decision | not re-checked |
| F-7 (M2 citation) | open | finding 10 (S7-7) |
| F-9 (M0 evasion) | open | finding 9 (S7-6) |
| F-10 (4.0.0 archive pin) | open | not re-checked |
| F-11 (ansible and yamllint installs) | open | finding 4 (S7-1), escalated |
| N-1 | partly answered | findings 6, 7, 8 |
| N-2 | answered | finding 1, PASS |
| N-3 | partly answered | findings 3 (PASS, conditional), 9 |
| N-4 | open (E2 expected results) | not re-checked; my corpus gives each variant an expected result |
| N-5 | open | finding 11 |
| N-6 | open (M0/M1 version row, two rows) | not re-checked; relates to finding 9 |
| N-7 | open (record text) | not re-checked |
| SR-3 (package names) | open, owner item | `tests==1.0` and `scripts==1.0` pass the form check (see the extra attacks) |

## Open items for the owner

1. Finding 4 (S7-1): the Ansible and yamllint installs in the same job. Fix in the plan, or record an accepted residual with an expiry. A residual is not recommended: the install path is the one the plan says it closes.
2. Finding 5 (S7-2): whether the plan lint steps run under `python3 -I` as part of D.CSB.2 (recommended), and whether the other unisolated plan steps (T2-27) get a dated owner row.
3. Finding 10 (S7-7): the M2 citation rule, and whether M3 applies to every changed packet (plan Section 15 asks for this).
4. Finding 8 (S7-5) and the OD-3 row: whether the expanded scope is OD-3 or a new row. The scope needs the `.pytest.ini` entry and the classifier pattern forms.
5. Finding 12 (S7-9): pip version assertion or pin in CI.
6. Carried items not re-checked in this pass: F-6, F-10, N-4, N-6, N-7 and SR-3.

## Limits

- No CI run. The corpus ran with pip's own functions, not through a runner's `pip` executable. The pip oracle is parse-level, plus the dry-run index check in A9. I did not perform an end-to-end install against an attacker index.
- Python 3.11 (Windows) and 3.14 (WSL) were used; CI pins Python 3.12. pytest 8.3.4 matches CI. The CI pip version is unknown.
- The C10 tests use a catalog stub, not the real catalog (which the plan has not built).
- The `planned M0` checks were run against a model written from the plan text, not against an implementation; the implementation does not exist yet.
- The two real requirements files passed the rule. The rule is not evidence of meaning; SR-3 stays an owner item.
- No secret file was read.

## Recommendation

Do not merge D.CSB.1 or D.CSB.2 on this text. Next step (owner): decide the open items above, then ask the planner for a revision that closes findings 4, 5, 6, 8, 9 and 10 with text and E2/EG cases. Findings 7 and 11 can go in the same revision. Nothing in this record approves the plan or any ledger row.
