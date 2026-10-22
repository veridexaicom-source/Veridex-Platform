# Security pass: CAPABILITY-SPEC-CS1B-PLAN revision 1.3.4

**Verdict: REQUEST CHANGES.** Nothing is approved. This record is not an owner approval, not a ledger row, not a maturity claim, and not an agent merge. Seven of the nine findings of the revision 1.3.2 security record (S7-1 to S7-9) are closed as written, with the conditions stated below. S7-6 and S7-7 are not closed. Four new findings (T-1, T-2, T-3, T-5) need text or owner decisions before the plan is ready for approval.

## Record identity

| Field | Value |
| --- | --- |
| Frozen head | `aabe84c61c9646ce9d491748a0a45272d390fa22` (`git rev-parse origin/claude/cs1b-plan-rev134-sec-findings`, 2026-10-22) |
| Plan file | `docs/plans/capability-spec-cs1b-plan.md`, blob `ce31fdc3dbd777139687158c8b78baacd0946f77` (`git ls-tree`) |
| Registry | `docs/plans/capability-spec-cs1b-plan-id-registry.yaml` (in the head commit; not reviewed in depth) |
| Revision 1.3.3 base | head `8199944d`, plan blob `fe0afcaea710b852c8c29676e0c2413ce593c84e` (per the plan) |
| Files that the plan's refusal, test and lint steps read, checked identical at `origin/main` (`a3152b4a`) and at the head | `scripts/requirements-lint.txt` `aacf8356`; `scripts/requirements-plan-tests.txt` `2385e543`; `ansible/requirements-python.txt` `a77f0081`; `.github/workflows/ci.yml` `956b6270`; `.github/scripts/classify-ci-changes.sh` `2827e539`; `.github/CODEOWNERS` `a521b300`; `scripts/lint-plan-template.py` `bce2894e`; `scripts/validate-plan-standard-v5.py` `3f119572` |
| Role | Security Reviewer (`AGENTS.md`, Agent Roles; standard Section 7; plan Review Manifest, seq 9) |
| Model | `claude-haiku-5-5` (Haiku 5.5) |
| Session | Fresh session started for this pass. I could not confirm my full `local_` session id from inside the session. |
| Branch | `cs1b-sec-pass-rev134` (new; this record is the only file added) |
| Date | 2026-10-22 (UTC) |

## Independence

- I did not write or plan revisions 1.3.0 to 1.3.4, and I did not perform the Tier 2 passes or the security passes of revisions 1.3.0 to 1.3.3.
- I read the revision 1.3.2 security record (commit `f972c540`) only to check its findings S7-1 to S7-9. I treat them as claims to check, not as evidence. I did not read the revision 1.3.3 security record.
- The planner's hand-over note in the group's shared notes folder was read as data. I checked its status table against the plan text; I relied on my own checks for every verdict below.
- I did not change any plan, `.github/` file, ledger row or protected path. I did not approve or merge anything, and I did not message any other session.

## Scope and method

Read in full: the revision 1.3.4 plan (918 lines); the revision 1.3.2 security record; `AGENTS.md` (Agent Roles; Sections 4, 9, 12, 14, 15); `.github/workflows/ci.yml` at `origin/main` (job `fast-validation`, every `pip`, `python3` and `yamllint` call, the step conditions, the `needs` graph); `.github/scripts/classify-ci-changes.sh` at `origin/main`; `.github/CODEOWNERS`; the three requirements files; `scripts/lint-plan-template.py`, `scripts/lint-plan-integrity.py`, `scripts/check-agent-contract.py`, `scripts/check-build-phase-adapters.py` and `scripts/validate-plan-standard-v5.py` (imports only).

Tools, all outside the repository and not committed:

- Windows Python 3.11.9 in a scratch venv with pip 25.2, PyYAML 6.0.2 and pytest 8.3.4 (the pins of `scripts/requirements-lint.txt` and `scripts/requirements-plan-tests.txt`), run with `-I` (`sys.flags.safe_path` is true). A second scratch venv with pip 24.3.1.
- My own implementation of the refusal checks (a0) to (a3) of Section 3.1 (a), written from the plan text and run as a `python3 -I -` quoted here-document through a `bash` step wrapper.
- The `origin/main` classifier, run in scratch git repositories with `EVENT_NAME=pull_request`, `PR_BASE` and `HEAD_SHA` set.
- A minimal catalog test in a scratch repository, with checks C10, the loader refusal (b0) and the pytest command of (b1) and (b2), run against each vector of attacks A2 to A7, E3 and E7.
- A scratch copy of `scripts/lint-plan-template.py` with a `re.py` shadow (R1).

Limits of the tools are listed in the last section.

## Summary by finding

| Finding | Verdict | One-line reason |
| --- | --- | --- |
| S7-1 (install path, `ansible/requirements-python.txt`) | **PASS** | The refusal reads the three files; E2 37, 38, 39, 40 and 42 are refused at the named checks; E2 41 is refused at (a0); the real files pass. New issue T-1 (line 217) is separate. |
| S7-2 (`python3` lint steps without `-I`) | **PASS** | Lines 231, 235, 246, 247 and 248 are the right lines; R1 reproduces and `-I` closes it. Conditions: T-1 and T-5. |
| S7-3 (C10 blind to earlier `yaml`, `tests/__init__.py`, `conftest.py`, `meta_path`) | **PASS** (in-pytest vectors) | The C10 pre-check, the (b0) refusal and `--noconftest` each close the vectors the plan names, as shown below. The wider residual is T-2. |
| S7-4 (C10 guards `yaml` only; `tests/` shadows) | **PASS** | `--import-mode=importlib` closes the `colorsys` shadow and the `tests/yaml.py` spoof. The limit "yaml only" is stated. T-2 applies. |
| S7-5 (OD-3 scope and classifier forms) | **PASS** with a condition | The listed forms match the intended files; `.pytest.ini` is read by pytest and is now in scope. Condition: E10 must cover every pattern of Section 3.1 (c), not the ten it lists. |
| S7-6 (packet detection and CI selection) | **REQUEST CHANGES** | The lint step is never run for packets outside `docs/` or with other extensions (the classifier gate). The version key still has evasions. |
| S7-7 (citation read at the base) | **REQUEST CHANGES** | The plan does not say how the base commit reaches `lint-plan-template.py`; the CI lines that call it pass no base, so C-a to C-e cannot be run as written. |
| S7-8 (unconditional, quoted here-document, regular files) | **PASS** | Verified: a symbolic link is refused at (a0); the here-document is quoted; the plan says the step has no `if:`. |
| S7-9 (pip version) | **PASS** | Verified: pip 24.3.1 is refused at (a0); pip 25.2 passes. Condition: T-3. |
| T-1 (line 217 `python3 -m pip` without `-I`) | **REQUEST CHANGES** | A `pip/` package in the checkout is imported by that call. The refusal does not cover it. |
| T-2 (earlier job code can replace `yaml` in site-packages) | **REQUEST CHANGES** (residual text, owner decision) | C10 accepts a replaced `yaml` in site-packages. Verified: a broken catalog passes. The residual is not stated. |
| T-3 (bare `pip` and the pip-cache call) | Open item (Low) | The version check covers `python3`'s pip; the install lines call bare `pip`; the "first pip call" wording is not exact. |
| T-5 (sibling-import clause) | Open item (Low) | An explicit import path must append to `sys.path`, not prepend, or it reopens attack A10. No current script needs one. |

## Findings in detail

### S7-1: PASS

Verified on the scratch harness:

- The three real files pass: `scripts/requirements-lint.txt`, `scripts/requirements-plan-tests.txt` and `ansible/requirements-python.txt`. Positive controls pass: a comment line, `foo==1.0 # ok`, `foo==1.0+local.1`, and an empty file.
- E2 37 (`--index-url` line added to the Ansible file): refused at (a3), option line.
- E2 38 (the Ansible file replaced by a symbolic link to `scripts/requirements-lint.txt`): refused at (a0), not a regular file.
- E2 39 (`foo==1.0.whl` in the Ansible file): refused at (a3), archive suffix.
- E2 40 (`-r ansible/requirements-python.txt` added to `scripts/requirements-plan-tests.txt`): refused at (a3), option line.
- E2 41 (`python3` set to a venv with pip 24.3.1): refused at (a0), pip version. See S7-9.
- E2 42 (`# coding` comment added to the Ansible file): refused at (a1), word check.
- Extra variants, all refused at the expected check: a PEP 508 marker, `--hash` on a pin, `===`, NBSP before an option, CRLF, a `foo==1.0.zip` pin with and without the file present, `foo==1.0#x`, a tab-led option, UTF-16, `foo/bar==1.0`, a second line with `@`, a UTF-8 byte-order mark, and a backslash in a comment.

The install path is closed for the three files, with the residual the plan states: the `yamllint` install at CI line 162 names no file and is unpinned. I checked the `yamllint` 1.38.0 metadata on the index I could reach: it requires `pyyaml` with no version bound and adds `pathspec>=1.0.0`, so that install does not replace the pinned PyYAML. That check is for one version only. Installing with `pip` from line 85 onward is after the refusal. The one install the refusal does not cover in substance is line 217, which is T-1.

### S7-2: PASS (conditions T-1 and T-5)

- The five lines that enforce the packet rules are at `ci.yml` lines 231 (`check-build-phase-adapters.py --strict`), 235 (`check-agent-contract.py`), 246 and 247 (`lint-plan-template.py`) and 248 (`lint-plan-integrity.py`). The plan names these lines correctly. Line 227 already has `-I`.
- R1 reproduced on the real `lint-plan-template.py` with a `scripts/re.py` that exits 0, on a packet the real lint rejects (control: exit 1 with no shadow). Without `-I` the run exits 0 silently; with `-I` it exits 1 with the real messages. The CI command shape is the one that fails silently.
- The three lint scripts import only the standard library (verified), so `-I` breaks nothing today.

### S7-3: PASS (in-pytest vectors)

Each row is one run of the catalog test in a scratch repository with a broken catalog (unknown owner), unless a valid catalog is stated.

| Vector | Carrier | Without the flags or (b0) | With the plan's flags and (b0) |
| --- | --- | --- | --- |
| A2 (`yaml` placed in `sys.modules`) | `conftest.py` | Fails at C10 (pre-check) | Refused at (b0) |
| A4 (`meta_path` loader, `yaml` not in `sys.modules`) | `conftest.py` | **Passes** (attack succeeds) | Closed by `--noconftest`; refused at (b0) |
| A3 (`meta_path` loader) | `tests/__init__.py` | **Passes** | `--noconftest --import-mode=importlib` does not stop it (confirmed); refused at (b0) |
| E7 (`import yaml` before C10) | test file | Fails under the name `C10 yaml_from_site_packages` | Same |

Conclusions: the C10 pre-check closes the `sys.modules` vector without help; `--noconftest` closes the `conftest.py` loader; the (b0) refusal of `tests/__init__.py` is the only control for the `tests/__init__.py` loader. The plan's claim that the refusal is needed for A3 is correct. The residual outside these in-pytest vectors is T-2.

### S7-4: PASS

- A7 (a `tests/colorsys.py` shadow of a standard module the test imports): with default prepend mode the shadow is used and the test fails; with `--import-mode=importlib` the standard module is used and the test passes.
- E3 (a `tests/yaml.py` that sets `__file__` to a site-packages path): with prepend mode C10 fails, because the origin found on `sys.path` is in `tests/`; with importlib mode the real module is used.
- A5 (a `conftest.py` that skips the test): without `--noconftest` the run gives "1 skipped"; with the flags the test runs and fails. A6 (`.pytest.ini` that deselects the test): without `-c` the run gives "1 deselected"; with `-c <empty>` the test runs and fails. Step (b2) (exactly one test passed, no skipped or deselected test) rejects both vacuous results; the flags close both vectors.

### S7-5: PASS (condition)

The plan's OD-3 and classifier forms match the files they name. Bash `[[ == ]]` lets `*` match `/`, so `tests/*.py` matches `tests/sub/x.py` as well, and the second form is redundant but harmless. `.pytest.ini` and `*/.pytest.ini` are now in scope, and A6 shows why. The classifier pattern lists in Section 3.1 (c) add the forms; the set of files is the one in Section 2.

Condition: E10 lists ten forms. Section 3.1 (c) and Section 2 name more (`setup.cfg`, `tox.ini`, `*.pth`, `usercustomize.py`, `docs/evidence/unit-*/closure*.md`, `docs/capabilities/*`, `tests/test_capability_catalog.py`). The builder must run one scratch commit per form of every pattern in (c), and E10 must say so.

### S7-6: REQUEST CHANGES

**(a) The lint step does not run for most packets (classifier gate).** The "Validate changed plans and phases" step (`ci.yml` lines 237 to 248) has `if: steps.filter.outputs.all == 'true' || steps.filter.outputs.plan == 'true'` (line 238). The `plan` class is set by `classify-ci-changes.sh` line 38, which lists `docs/*.md` and `docs/**/*.md` (and other paths that are not packets). I ran the `origin/main` classifier in scratch repositories, one changed file per run, with `EVENT_NAME=pull_request`:

| Changed file | `plan` class | Lint step runs? |
| --- | --- | --- |
| `docs/plans/c.md` | true | yes |
| `docs/plans/x/y.md` | true | yes |
| `plans/d.md` | not set | **no** |
| `docs/plans/b.MD` | not set | **no** |
| `docs/plans/e.markdown` | not set | **no** |
| `docs/plans/f.Md` | not set | **no** |

The plan's change list does not touch this gate. Section 3.1 (c) adds only the capability and OD-3 patterns. Section 3.1 (e) changes the git pathspecs inside the step, which runs only after the gate. So a packet outside `docs/`, or with an upper-case or `.markdown` extension, is never linted unless another `plan`-class path changes in the same pull request. Cases P6 and P7 would pass in a scratch repository that calls the lint directly, and fail in CI. The planner's text makes the CI selection look complete ("CI selects `*.md` and `*.markdown` in any letter case, anywhere in the repository"); it is not, because the step is never reached. The 1.3.2 record's test (A12) checked the pathspec only and missed the gate.

Case P8 (a rename within `docs/plans/`) is selected because both sides are in `docs/`. A new packet at `plans/y.md`, with no change under `docs/`, is not selected.

Fix needed (planner's choice of mechanism): the classifier must set `plan` for `*.md` and `*.markdown` in any letter case, anywhere, in both pattern forms, and E10 must include P6, P7 and P8 forms as classifier cases.

**(b) The version key has evasions.** I ran a scratch model of the planned M0 and M1 (key after `html.unescape`, all non-letter and non-digit characters removed, the key is `standardversion`, and the row must contain `|`):

| Packet text (the version row or line) | Detected by (A)? | Renders as |
| --- | --- | --- |
| `| Standard version | 2.0.1 |` | yes | Standard version |
| `| <span>Standard version</span> | 2.0.1 |` | yes | Standard version |
| `| **Standard version** | 2.0.1 |`, `Standard&nbsp;version`, and no leading pipe | yes | Standard version |
| `| <span>Standard</span> version | 2.0.1 |` | **no** | Standard version |
| `| Standard<!-- x --> version | 2.0.1 |` | **no** | Standard version |
| `- Standard version: 2.0.1` (no pipe) | **no** | Standard version |

With fewer than sixteen numbered headings, a packet with any of the undetected forms is not checked at all, although each renders as the key. That is the P5 boundary, and the plan's stated residual ("a file with neither the key nor sixteen headings") does not cover a key that is present but hidden.

Fix needed: strip HTML tags and comments from each cell before normalising (or normalise the rendered text), and accept the key in any line outside code, not only in a pipe row. Add P-cases for the three evasions in the table above.

### S7-7: REQUEST CHANGES

M2 reads `docs/evidence/gate-ledger.md` "at the base commit of the diff (`git show <base>:...`)". The plan does not say how `lint-plan-template.py` receives the base commit. The CI line that runs it (line 246 and 247) passes only the file list. `$base` exists in lines 243 to 245 only. The H8 class covers "the `-I` and selection lines", so the implementer has no specified way to pass the base, and nothing says what the script does without it. If the base is read from the working tree, the gap the finding describes returns. C-a to C-e cannot run as written, because the harness has no defined base input.

Fix needed: specify the base input (for example `--base "$base"` on the lines that call the script), state that the script fails closed when it is absent, and state that the citation must match the packet path as a whole token, not as a substring. The substring form is weaker: a row that names `docs/plans/a.md.old` would cite `docs/plans/a.md` (Low, same fix).

### S7-8: PASS

- The step has no `if:` in the plan text, so it runs whatever the classifier sets. Verified against the plan at Section 3.1 (a).
- The here-document is quoted (`<<'EOF'`); my wrapper used the same form and the checker text was not expanded by the shell.
- Each path is checked with `os.lstat` and `stat.S_ISREG` before it is read; the symbolic link in E2 38 is refused at (a0).

### S7-9: PASS (condition T-3)

- E2 41 (pip 24.3.1): refused at (a0). pip 25.2: passes.
- The allowed set `24.0`, `25.0.1`, `25.2`, `25.3` matches the versions on which the 1.3.2 record ran its 36 variants (24.0, 25.0.1, 25.2, 25.3). The six new variants (37 to 42) have not been run on any of these versions by any pass yet; the builder should run them on each.
- CI's pip version is unknown to me (UNKNOWN). The fail-closed assertion is the right shape.

## New findings

### T-1 (Medium): line 217 runs `python3 -m pip` without `-I`

`ci.yml` line 217 (step "Install plan-test dependencies") is `python3 -m pip install --disable-pip-version-check -r scripts/requirements-plan-tests.txt`, under the plan condition. Without `-I`, `python3 -m` puts the working directory (the repository root) first on `sys.path`, so a `pip/` package in the checkout is imported in place of pip. I verified this: with a scratch `pip/__init__.py` that prints a marker, `python3 -m pip --version` runs the marker's code; with `-I` the real pip 25.2 from site-packages is used.

Consequences: a pull request can run code in that step; the pip-version assertion (a0) runs under `-I` and does not cover this import; and the plan's sentence that every later `pip` call is behind the refusal is not exact for this call. Section 3.1 (d) names the pytest step and "the `python3` steps under the same condition" without naming line 217, and E9 would count `python3 -m pip` lines but not `python3 -I -m pip`.

Fix needed: name line 217 in Section 3.1 (d) and in E9; run it as `python3 -I -m pip install ...` (or as the bare `pip` command, once T-3 is settled). Add a case to E9 or EG.CSB.1 in which a `pip/` package sits at the repository root, and the step must install from site-packages.

Severity note: a pull request can already run code in this job through checkout scripts (see T-2), so the marginal gain is small. The plan's wording is what needs to be exact.

### T-2 (Medium): code that runs before the catalog test can replace `yaml`; the residual is not stated

Several unconditional steps run checkout scripts before the plan tests (for example `ci.yml` line 90, `python3 scripts/lint-provider-drift.py`, and the steps from line 96 on). A pull request controls those scripts. A script can write into the job's Python environment. I verified this on a copy of the scratch venv: with `yaml/__init__.py` in site-packages replaced by a `safe_load` that returns an empty catalog, the catalog test **passes** with a broken catalog (unknown owner). The untouched venv fails it. C10 accepts the replaced module, because its origin is in site-packages and outside the repository. A `.pth` file in site-packages would also run before C10, because Python's `site` processes `.pth` files at startup (not tested here).

The plan says C10 "guards `yaml` only" and that the claim is limited to that. It does not say the claim excludes code that ran earlier in the same job, and the vector is not in Section 11 or 15. Whether the job user can write to the Python environment on the runner is ASSUMED, not verified here.

Today's control is the owner-merge hold (OD-3): a pull request that changes the catalog or its test is held for the owner, and the owner reads the diff. That control is outside the test. The plan should say so.

Owner decision needed (choose one): (i) state this residual in Section 11 and Section 15, with the OD-3 owner merge as its control; or (ii) move the catalog test before any checkout script runs (for example, the test step first after checkout, with a separate Python environment created before any script), or give it its own job that runs no checkout script. Recommendation: (i) now, and (ii) as a follow-up plan with a trigger.

### T-3 (Low, open item): which pip, and the "first pip call" wording

- The install lines call the bare `pip` command (lines 85, 162 and 167). The version assertion (a0) checks `pip.__version__` of `python3`'s pip. The two are the same interpreter in CI only if `pip` on `PATH` belongs to the `python3` that `setup-python` installed. I did not verify that on a runner (ASSUMED). Fix: assert `pip --version` as well, or call the installs as `python3 -I -m pip` (see T-1).
- The plan says the refusal is "the first `pip` call of the job". `actions/setup-python` with `cache: pip` runs `pip cache dir` during the "Set up Python" step at line 60, before the refusal. I read the action's source at the pinned commit (`src/cache-distributions/pip-cache.ts`). That call installs nothing and runs the bare script, so no checkout code is imported. The security property holds, but the text should say "the first `pip install`", and E9 must not treat the action's call as a violation.

### T-5 (Low, open item): explicit import paths must append

Section 3.1 (e) allows "an explicit import path inside that script" for a script that needs a sibling module from `scripts/`. A `sys.path.insert(0, ...)` puts `scripts/` ahead of the standard library, which reopens attack A10 (`scripts/re.py`). No current script needs a sibling module (verified). Fix: state that any such path is appended after the standard library, and add an R1-style case for it.

## Attack and check results (summary)

| Area | Cases run | Result |
| --- | --- | --- |
| Refusal (a0) to (a3) | Real files (3); E2 37, 38, 39, 40, 41, 42; 18 extra variants (14 refused, 4 positive controls pass) | All as expected |
| Refusal, pip set | pip 25.2 (venv); pip 24.3.1 (venv) | 25.2 passes; 24.3.1 refused at (a0) |
| Catalog test loaders | A2, A3, A4, A5, A6, A7, E3, E7 (each with and without the flags or (b0)) | As stated above |
| Site-packages replacement (T-2) | `yaml/__init__.py` replaced in a copy of the venv | **Passes** with broken catalog (control fails) |
| `pip/` at repository root (T-1) | `python3 -m pip` with and without `-I` | Without `-I` the root package runs; with `-I` it does not |
| Classifier gate (S7-6) | `origin/main` classifier, six packet paths | Lint skipped for four of six |
| M0 version key (S7-6) | Six key forms, plus the fifteen-heading boundary | Three evasions (table above) |
| R1 (S7-2) | Real lint script with `scripts/re.py` | Silent pass without `-I`; real failure with `-I` |
| `-I` sibling imports (T-5) | Three lint scripts | Standard library only |
| yamllint and ansible-core metadata | yamllint 1.38.0 (index); ansible-core 2.21.4 | yamllint: no PyYAML bound. ansible-core: **UNKNOWN** (the index I could reach tops out at 2.19.14, so 2.21.4 could not be read) |

## Open items for the owner

1. **T-2** (residual text and a choice): state the earlier-code residual in Section 11 and 15 with the OD-3 owner merge as its control, or require the catalog test to run before any checkout script (or in a job with none).
2. **Decision rows D-1 to D-17** remain proposals; the owner merges them or changes them (plan Section 2). This pass gives no view on whether they should bind, beyond the findings above.
3. **yamllint pin** (residual of D-11, Section 15): unchanged, and this pass found no PyYAML effect for the version checked.
4. **ansible-core 2.21.4**: whether its metadata bounds PyYAML so that line 167 could replace the pinned `yaml` (UNKNOWN here; the builder or owner should check on a network that can reach the pinned version).
5. **Review Manifest**: this pass is seq 9 in the planner's table. The owner decides whether it counts toward the Tier A cap.

## Recommendation

Do not approve or merge revision 1.3.4. Ask the planner for revision 1.3.5 that closes:

- S7-6: the classifier gate (packet forms, both pattern forms, E10 cases P6 to P8) and the version-key evasions (three cases);
- S7-7: the base input and fail-closed behaviour, and an exact-token citation match;
- T-1: line 217 named in Section 3.1 (d) and E9, run with `-I`;
- T-2: the residual stated in Sections 11 and 15 (or the owner's chosen control);
- T-3: the bare `pip` check and the "first `pip install`" wording;
- T-5: append-only sibling paths.

Then a fresh security pass of the new head, by a session that did not write it. S7-1, S7-2, S7-3, S7-4, S7-5, S7-8 and S7-9 are closed as written, with the conditions above.

## Limits

- No CI run. I did not run a runner, `setup-python` or the real pipeline. The scratch harnesses use Python 3.11 (CI pins 3.12) and a Windows scratch venv.
- Pip versions run: 25.2 and 24.3.1 in this pass. The 1.3.2 record's runs on 24.0, 25.0.1 and 25.3 are not repeated here. Attacks 1 to 36 of the E2 corpus were not re-run; the (a1) to (a3) text is unchanged from revision 1.3.2 (checked by diff), so the 1.3.2 results still apply to it.
- The planned M1, M2 and M3 rules, the planned catalog test and the planned P- and C-cases do not exist. I tested the version-key normalisation and the classifier as written in the plan, not an implementation. C-a to C-e and P1 to P5, P9 were not run.
- The C10 harness is a minimal stand-in written from the plan text, not the catalog test.
- The runner's file permissions (T-2) and the `pip` on `PATH` (T-3) are ASSUMED; I did not verify them on a runner.
- No secret file, tenant data or credential was read. The scratch files are outside the repository and are not committed.
