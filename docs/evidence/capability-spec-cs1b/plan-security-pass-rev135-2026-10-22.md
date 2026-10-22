# Security pass: CAPABILITY-SPEC-CS1B-PLAN revision 1.3.5

**Verdict: REQUEST CHANGES.** Nothing is approved. This record is not an owner approval, not a ledger row, not a maturity claim, not an agent merge, and not a Review Manifest entry for the owner to count without reading it. The owner alone approves plans and merges protected paths. Revision 1.3.5 closes the two open findings it names, S7-6 and S7-7, as written for the cases it states, and closes the four findings T-1, T-2, T-3 and T-5 as far as their text goes, except T-3 (see below). It does not close the packet-detection evasions in T-6, the packet boundary in T-7, or the false positive on `AGENTS.md` in T-8, and I found them while checking the rule text against the repository. T-3's check also accepts a different `pip` (reproduced). Revision 1.3.6 is needed before a fresh pass.

## Record identity

| Field | Value |
| --- | --- |
| Candidate | origin branch `claude/cs1b-plan-rev134-sec-findings`, commit `c2836255513cf4fb5483888619dae73baf77eed7c` (confirmed with `git rev-parse`) |
| Plan file | `docs/plans/capability-spec-cs1b-plan.md`, blob `6062d310555e4f1e5450eec17d14653124c7ee4f` (confirmed with `git ls-tree` at the candidate). Revision 1.3.5. Plan text read in full (943 lines). |
| Prior record | `docs/evidence/capability-spec-cs1b/plan-security-pass-rev134-2026-10-22.md` at commit `5b919596` (branch `cs1b-sec-pass-rev134`), read in full. Its findings were treated as claims and checked against the plan text and `origin/main`. |
| Base checked | `origin/main` at `a3152b4a7685cdc4f8e6f1216954f0d68fbc3654` (`.github/workflows/ci.yml`, `.github/scripts/classify-ci-changes.sh`, `.github/CODEOWNERS`, `scripts/lint-plan-template.py`, `scripts/lint-plan-integrity.py`, `scripts/check-build-phase-adapters.py`, `scripts/check-agent-contract.py`, `scripts/validate-plan-standard-v5.py`, `docs/plan-and-phase-standard.md`) |
| Role | Security Reviewer (`AGENTS.md`, Agent Roles; standard Section 7; plan Review Manifest, Seq 10, counted in the Tier A review cap of 11) |
| Model | `claude-haiku-5-5` (Haiku 5.5) |
| Session | Fresh session started for this pass. I could not confirm my own `local_` session id from inside the session, so I do not state one. |
| Branch | `cs1b-sec-pass-rev135` (new, from `origin/main`; this record is the only file added) |
| Date | 2026-10-22 (UTC) |

## Independence

- I did not write, plan, review or security-review revisions 1.3.0 to 1.3.4 or the 1.3.5 change. I did not write the 1.3.4 security record.
- I read the planner's hand-over note for revision 1.3.5 and the 1.3.4 security hand-over in the group's shared notes folder. I read them as data. I checked each claim in them against the plan text and `origin/main`, and I relied on my own checks for every verdict below.
- I did not change any plan, `.github/` file, ledger row or protected path. I did not approve or merge anything, and I did not message any other session.

## Scope and method

Read in full: the revision 1.3.5 plan; the 1.3.4 security record; the diff of the plan from `aabe84c6` to `c2836255`; `AGENTS.md` (Agent Roles; Sections 4, 9, 12, 14, 15); standard Section 7 (adversarial review, counts, freshness, record binding); `.github/workflows/ci.yml` at `origin/main` (the `fast-validation` job, every `pip`, `python3` and `yamllint` line, the step conditions and the `needs` graph); `.github/scripts/classify-ci-changes.sh`; `.github/CODEOWNERS`; `scripts/lint-plan-template.py`; the imports of the other lint and validator scripts.

Tools, all outside the repository and not committed:

- Windows Python 3.11.9, run with `-I` (CI pins 3.12, so results are for 3.11 only). Stdlib only. No pip, PyYAML or pytest venv was needed for the cases below.
- A scratch model of the planned M0 and M1 reading, written from the plan text: fenced code and HTML comments removed, the cell reading, the key `standardversion`, and the sixteen-heading rule. The same model was run over every tracked `.md` and `.markdown` file at `origin/main` (765 files) and compared with the current `is_plan()` of `origin/main`.
- A scratch git repository, with `git diff --name-only -z --no-renames --diff-filter=AM` and `:(icase)` pathspecs, and the `origin/main` classifier, run with `EVENT_NAME=pull_request`.
- A copy of the classifier with the planned rule (c2) and the planned patterns of Section 3.1 (c) added as one-line patches, run once per E10 form, one scratch commit per form.
- The refusal form rules (a1) to (a3) implemented from the plan text, run on the three real requirements files and on a set of variants.
- A fake `pip` on `PATH` and a root-level `pip/` package, for T-3 and T-1.

I did not run the catalog test, any CI job, a runner, `setup-python`, or any builder's code, because none exists yet.

## Summary by finding

| Finding | Verdict | One-line reason |
| --- | --- | --- |
| S7-6 (packet detection, CI selection) | **PASS** | The classifier gate is closed for `.md` and `.markdown` at any path, in any letter case (checked in a scratch repository). The three named key evasions (tag, comment, bullet line) are detected. The wider evasion classes are T-6, T-7 and T-8. |
| S7-7 (citation read at the base) | **PASS** | `--base "$base"` is on both packet-lint invocations; a citation with no base fails closed; the path is matched as a whole token; both are in the rule text. |
| T-1 (line 217 `python3 -m pip`) | **PASS** | Revision 1.3.5 runs it as `python3 -I -m pip`. Checked: without `-I` a root `pip/` package is imported; with `-I` the real pip is used. |
| T-2 (earlier code replaces `yaml`) | **PASS** as a stated residual | The residual is now stated in Sections 9, 11 and 15 with the OD-3 merge as control. Its acceptance is an owner item (Section "Open items"). The wording gap about `PATH` and `GITHUB_ENV` is recorded under T-3. |
| T-3 (bare `pip`) | **REQUEST CHANGES** (Low) | The check compares versions, not interpreters. A fake `pip` that reports the same version passes. D-23's stated reason ("checks the same interpreter") is not what the check does. E12 as written does not test this. |
| T-5 (sibling imports) | **PASS** | `sys.path.append` (D-24) keeps the standard library first. The lint and validator scripts import only the standard library (checked). E13 is not run here. |
| T-6 (new): key detection leaves packets with fewer than sixteen headings unchecked | **REQUEST CHANGES** (Medium) | Five reproducible forms of the key are not detected. Each yields "not a packet", so M1 to M5 do not run. Bounded: a packet with sixteen headings still fails closed. |
| T-7 (new): packet boundary by extension and by type change | **REQUEST CHANGES** (Low) | A type change of an existing packet to a symbolic link is not selected (`--diff-filter=AM`), reproduced. `.txt` and `.rst` packets are outside the rule, which contradicts D-18's own reason. |
| T-8 (new): `AGENTS.md` and other non-packets match M0 | **REQUEST CHANGES** (Medium) | `AGENTS.md` has seventeen numbered headings and no version row. Under M0 any change to it fails `VERSION_ROW_MISSING`. The current lint does not check it. The plan has no baseline case. |
| T-9 (new): the regular-file check in (b0) follows parent directories | **UNCONFIRMED** (Low) | `os.lstat` checks only the last path component. A symbolic-link directory on the path is not refused. Not reproduced here (symbolic-link creation is not available in this session). Retained as an owner risk below. |

## Findings in detail

### S7-6: PASS

Verified as written.

- The origin classifier does not set `plan` for a single-file change to `plans/d.md`, `docs/plans/b.MD`, `docs/plans/e.markdown` or `README.MARKDOWN` (checked in a scratch repository). This is the base the finding describes.
- With the planned rule (c2), `plan` is set for each of those (E10 forms, one scratch commit each). All 34 forms of E10 set `plan` under the rule text as written (the test is a reconstruction; the builder writes the real one).
- The lint pathspec `':(icase)*.md' ':(icase)*.markdown'` with `--no-renames --diff-filter=AM` selects `plans/d.md`, `docs/plans/b.MD`, `docs/plans/e.markdown`, `docs/plans/f.Md`, `README.MARKDOWN` and a renamed packet (`docs/plans/y.md`, from `x.md`), as P6 to P8 require.
- The three named key evasions are detected by the M0 reading (scratch model): P1 (bold key), P2 (`<span>` key), P3 (`&nbsp;`), P3a (no leading pipe), P3b (tag inside the key), P3c (comment inside the key), P10 (bullet line without a pipe). Each yields a packet with value `2.0.1`, so M2 fails with `VERSION_NOT_ACTIVE` as P1 to P3c and P10 state.

The finding's own scope is met. The rule text's wider claim ("every evasion of the finding renders as the key at the start of a line or cell", D-19) is not met; see T-6, T-7 and T-8.

### S7-7: PASS

- Both invocations of `lint-plan-template.py` (CI lines 246 and 247, which become the `--base "$base"` lines of item (e)) pass the variable the same run block sets (`base=${BASE_SHA:-HEAD^}`).
- M2 reads the ledger at the base commit, so a row added by the same change is not a citation (C-c).
- A citation with no base fails closed with `VERSION_CITATION_NO_BASE` (C-g).
- The path is matched as a whole token (C-f). The rule text names the characters that may not touch the path.

Not run on a runner. The base input's presence on CI lines 246 and 247 is a builder duty; the text states it.

### T-1: PASS

- Revision 1.3.5 changes CI line 217 to `python3 -I -m pip install ...` (D-21), names it in Section 3.1 (d), and adds E11.
- Checked: with a `pip/__init__.py` at the working directory that prints a marker, `python -m pip --version` imports the root package (the marker prints) and then fails, and `python -I -m pip --version` runs the real pip 25.2 from site-packages.

### T-2: PASS as a stated residual

- The residual is stated in Sections 9 (failure table), 11 (not covered by a tool) and 15 (residual risks), with the OD-3 owner merge as its control and a follow-up with a trigger (D-22).
- C10 is unchanged and still accepts a `yaml` in site-packages. That is the residual; it is not a defect of the text.
- Whether the runner's user can write to site-packages remains ASSUMED, as the plan says.

Owner acceptance is needed (see Open items). The residual text should also name `PATH`, `GITHUB_PATH` and `GITHUB_ENV`, because code that runs earlier can change them (see T-3).

### T-3: REQUEST CHANGES (Low)

Reproduced. The check in (a0) compares `pip --version` with `python3 -I -m pip --version` by version only (D-23: "fails unless the reported version equals the version of `python3 -I -m pip --version`").

Scratch run:

- A `pip` script placed first on `PATH` prints `pip 25.2 from C:/evil/pip (python 3.11)`.
- The real `python -I -m pip --version` prints `pip 25.2 from C:\...\site-packages\pip (python 3.11)`.
- The version-only comparison passes. A full-line comparison fails.

Why it matters: D-23 says the assertion "checks the same interpreter the install would use". It does not. `PATH` can be changed by an earlier step (`GITHUB_PATH`, `GITHUB_ENV`), and the classifier at the pull request head runs before the refusal step (see Open items). The impact is bounded by the owner's `.github/` merge rule, because a pull request that changes the classifier or `ci.yml` is outside what the refusal protects (D-10). The fix is small, and the D-23 claim should be true before it is relied on.

Required changes:

1. Compare the whole `pip --version` line, which includes the install path, with the same line of `python3 -I -m pip --version`. Alternatively, compare the resolved path of `command -v pip` with `python3 -I -c 'import sys; print(sys.executable)'`'s `pip` location.
2. Add to E12 a variant in which the fake `pip` reports the same version, and require a failure.
3. State in D-23 and the (a0) text that the check compares the installation, not only the version.

### T-5: PASS

- D-24 requires `sys.path.append`. With `append`, `re` and every other standard-library name resolve to the standard library, so `scripts/re.py` cannot take over.
- Checked by reading the imports of `scripts/lint-plan-template.py`, `scripts/lint-plan-integrity.py`, `scripts/check-build-phase-adapters.py`, `scripts/check-agent-contract.py` and `scripts/validate-plan-standard-v5.py` at `origin/main`: standard library only. No sibling module is imported today.
- E13 is not run here.

### T-6: REQUEST CHANGES (Medium), new

The M0 reading in revision 1.3.5 (Section 8.3) detects a packet by the key, or by sixteen numbered headings. Under the scratch model, these forms of the key are not detected, so a packet with fewer than sixteen numbered headings is "not a packet" and M1 to M5 do not run:

| Case | Text (abbreviated) | M0 result | Why |
| --- | --- | --- | --- |
| X1 | `| Plan | x | Standard version | 2.0.1 |` with fifteen headings | not a packet | the reading takes the first cell only (D-19) |
| X3 | `| Ｓtandard version | 2.0.1 |` (fullwidth S) | not a packet | `isalnum` keeps the letter; no NFKC; it does not equal `standard` |
| X4 | `| Ѕtandard version | 2.0.1 |` (Cyrillic letter in the key) | not a packet | not an ASCII letter; no confusables mapping (residual) |
| X5 | a fence whose closer is indented (`   ```` in a `\`\`\`md` block), then the key row, then a column-zero fence | not a packet | the fence helper (the existing `without_fenced_code` form, `^```` at column zero) removes the rendered key row; CommonMark closes the fence at the indented closer |
| X6 | an inline code span `` `<!--` `` before the key row, and `` `-->` `` after it | not a packet | the comment remover removes text from `<!--` to `-->` even inside a code span |

Control results: the sixteen-heading fallback catches a packet with the key in the second cell (X2: packet by headings, M1 finds no row, so `VERSION_ROW_MISSING`). This is fail-closed. The bypass needs fewer than sixteen headings.

Failure scenario (reproducible with the model): a changed packet with fifteen numbered headings, no map, and `| Plan | x | Standard version | 2.0.1 |` passes the planned lint, while a sixteen-heading packet with the same row fails. Standard Section 7 requires a stated failure scenario that violates a control; this one violates the M2 control.

Other points of the same finding:

- M3's placement check (`## 6. ` and `## 7. `) uses dotted headings, while M0 counts undotted ones (P4). A packet with undotted headings and a correct map fails `MAP_MISPLACED`. This is fail-closed, but the two rules disagree and should use one heading pattern.
- The fence and comment rules are not defined (the text says "outside fenced code and HTML comments"). The helper in the current file handles only backtick fences at column zero.

Required changes (planner's choice of mechanism, the reviewer's test list):

1. Detect the key in every cell of a pipe row, and in any line, including fenced code and comments, for detection only (fail closed). Keep the fence and comment removal for counting headings, and state that the key reading does not remove them. This is the conservative fix; the cost is a false positive for a document that quotes the key in a code block, which the plan can state.
2. Normalise each cell with NFKC before the ASCII letter check. State the residual for confusable letters (X4) or add a confusables table.
3. Define the fence rule by CommonMark (a closer of at least the opener's length, indented up to three spaces, no info string). Define the comment rule so that a comment inside a code span is not removed, or drop comment removal for detection.
4. Add P11 to P14 for X1, X3 or X4, X5 and X6, each with the stated result (`VERSION_NOT_ACTIVE` for a packet declaring 2.0.1, or the detection itself).
5. Use one heading pattern for M0 and M3.

### T-7: REQUEST CHANGES (Low), new

Two boundary gaps in the packet rule.

- Type change. `--diff-filter=AM` excludes type changes (`T`). Reproduced in a scratch repository: a regular `docs/plans/t.md` changed to a symbolic link appears as `T` and is not selected by the planned pathspec, although the classifier sets `plan` for it. A changed packet can therefore be replaced by a link to an unchanged document, which the lint does not read. The lint also follows a symbolic link when it does read one (`path.is_file()`).
- Extension. The packet rule is limited to names that end in `.md` or `.markdown` (D-18). `docs/plans/g.txt` and `docs/plans/h.rst` are not selected. D-18's own stated reason is "the class has to cover every place and extension a packet can take", which the rule does not meet. The repository has a plan-like `.txt` file (`docs/Engineering Documents/Initial Stages Plan.txt`, which the classifier names at line 39).

Required changes: add `T` to the filter (`--diff-filter=ACMRT` with `--no-renames`), refuse a symbolic link in a packet path (`os.lstat`, as in (a0)), and either state in the standard and the template that packets are `.md` files only (a rule for the owner), with a residual, or extend the selection. Add E10 and P-cases for `T`, `.txt` and `.rst`.

### T-8: REQUEST CHANGES (Medium), new

The planned M0 rule (B) counts sixteen numbered headings at any path. Under the scratch model, `AGENTS.md` (root) has seventeen numbered headings (`## 0.` to `## 16.`) and no version row. Under M0 it is a packet, and its version row is missing, so `VERSION_ROW_MISSING`. The current lint treats `AGENTS.md` as not a plan (its path has no `docs` part), so this is a new failure.

Scratch comparison: of the 30 tracked `.md` and `.markdown` files that M0 matches at `origin/main`, the current `is_plan()` already treats 29 as plans (by name) or excludes them (archived standard). The one new hit is `AGENTS.md`. Other files already checked, for example `docs/agent-contract-consolidation-plan.md` (two key rows), now fail `VERSION_ROW_AMBIGUOUS` when changed, as D-19 states for sentences.

Failure scenario: any pull request that changes `AGENTS.md` (a classifier `plan` path, line 33) fails a required check, and the owner cannot merge it without a bypass, for a file that is not a packet. This is an availability failure of a required check. It is not a bypass, which is why the severity is Medium.

Required changes: (1) exclude `AGENTS.md` and `CLAUDE.md` by exact path with a stated reason, or limit rule (B) to paths under `docs/plans/` or to files that carry a `Plan ID and revision` row; (2) add a baseline case to EG.CSB.2 that runs M0 over the tracked `.md` and `.markdown` files at the D.CSB.2 base and records each hit and its decision; (3) state the expected failures for the existing files that M0 newly matches, for the owner to accept or fix.

### T-9: UNCONFIRMED (Low), new

Rule (b0) tests the regular-file status of the catalog and test files with `os.lstat`. `lstat` does not follow the last component, but it does follow the parent directories. A symbolic-link directory on the path (for example `docs/capabilities` pointing outside the checkout) would pass the check, and the test would read YAML from outside the repository. Impact is a read of runner-readable YAML whose parse-error text might appear in CI logs. Not reproduced: symbolic-link creation is not available in this session. Retained as an UNCONFIRMED risk; the owner decides whether to accept it or to require a `git ls-files -s` mode check (100644 or 100755) for each file read. Expiry: 2027-01-31, proposed.

## Other controls checked

**`.github/workflows/ci.yml` at `origin/main`, job `fast-validation`.** Order of the steps that matter here:

- Line 58: classifier (bash, from the checkout).
- Line 60: `actions/setup-python` (Python 3.12, `cache: pip`).
- Line 83 to 86: first `pip install` (`scripts/requirements-lint.txt`). The refusal step must come before it.
- Line 162: `pip install yamllint` (unpinned; Section 15 residual).
- Line 167: `pip install -r ansible/requirements-python.txt` (refused by the planned step).
- Line 217: `python3 -m pip install ...` (T-1; now `-I`).
- Line 221: `python3 -m pytest ...` (planned `-I`, D-9).
- Line 227: `python3 -I scripts/validate-plan-standard-v5.py` (already `-I`).
- Lines 231, 235: `check-build-phase-adapters.py --strict`, `check-agent-contract.py` (planned `-I`).
- Lines 246 to 248: packet lint and integrity lint (planned `-I` and `--base`).

Python lines in the job that are not under the plan condition and have no `-I`: lines 90, 91, 96, 100 to 105, 113, 114, 123, 124, 132, 133, 141, 142, 151, 152, 156, 157, 176 to 178, 183, 190, 195, 196. These run before the plan steps and are the T2-27 exposure that Section 15 defers to an owner row. I did not change this finding; it is listed under Open items.

Later jobs (`namespace-rules`, `monitoring-durability`, `rbac-guard-admission`, `object-safeguards-admission`, `declared-network-policies`, `auth-service-admission`, `temporal-workers-schema`, `temporal-worker-spread`) install `scripts/requirements-lint.txt` from the checkout without the refusal. They declare `needs: fast-validation` with an `if:` that has no status function, so GitHub's default `success()` applies and they do not run when the refusal fails. This is documented GitHub behaviour, not run here.

**`.github/scripts/classify-ci-changes.sh`.** Read in full. The `plan` pattern lines are at lines 33, 36 and 38. The planned rule (c2) and the planned (c) patterns are one-line additions after line 35 (the `lower` line). The planned patterns work as bash patterns in both forms, checked on all E10 forms. A type change is still classified (the classifier uses `--name-only` without a filter), so T-7 is only in the lint's own pathspec. The classifier runs from the checkout, so a pull request that edits it runs its own version (D-10 covers `ci.yml` only; see Open items).

**`.github/CODEOWNERS`.** Covers the standard, the template, the validators, `scripts/lint-plan-*.py`, `tests/test_lint_plan_*.py`, `scripts/requirements-*.txt` and the verification paths. It does not cover `tests/test_capability_catalog.py`, `conftest.py` (any depth), `pytest.ini` and its forms, `pyproject.toml`, `setup.cfg`, `tox.ini`, `*.pth`, `sitecustomize.py`, `usercustomize.py`, `docs/evidence/unit-*/closure*.md`, or `docs/capabilities/`. Code-owner review is off (D-7: branch protection on `main` requires no approval and no code-owner review), so this has no effect today. OD-3's closure condition names code-owner review for `docs/capabilities/`, which cannot work until CODEOWNERS lists that path (Open items).

**`scripts/lint-plan-template.py` and `scripts/validate-plan-standard-v5.py` at `origin/main`.** Read in full (the template script) and by imports (the validator): standard library only. The validator uses SHA-256 pins for the standard bytes and the activation row. D.CSB.2 moves those pins; it is not part of revision 1.3.5's text and was not reviewed beyond the planned changes.

## The planner's claim of a gap in its own work

The 1.3.5 hand-over says the classifier gate "was the real gap" that revision 1.3.4's D-15 did not reach. I checked this: the `origin/main` classifier does not set `plan` for `plans/d.md`, `docs/plans/b.MD`, `docs/plans/e.markdown` or `README.MARKDOWN` (scratch run), so the planner's own correction is accurate for those forms. The correction covers `.md` and `.markdown` only (T-7).

## Review of the new and changed cases

| Case | Rule text | Result of my check |
| --- | --- | --- |
| E9 (pip lines and refusal order; `-I` on `python3` pip lines) | Checks pip-command lines against the refusal line; `python3` pip lines need `-I` | Consistent. It covers pip lines only, not line 221 (pytest) or lines 231 to 248. Add those to E9 (see Recommendation). |
| E10 (classifier forms, one commit each) | Every (c) pattern and (c2) form sets `plan` | Reconstructed. All 34 forms set `plan`. |
| E11 (root `pip/` package) | Step installs from site-packages; control prints marker | Reproduced in principle (see T-1). |
| E12 (`pip` earlier on `PATH` with another version) | (a0) fails at the comparison | Consistent, but insufficient: a fake `pip` with the same version passes (T-3). |
| E13 (sibling import, `scripts/re.py`) | Sibling imports; `re` stays stdlib | Consistent with `sys.path.append`; not run. |
| P1 to P3c, P10 | Detected; M2 fails `VERSION_NOT_ACTIVE` | Detection confirmed by the scratch model. |
| P4, P5 | Sixteen undotted headings: `VERSION_ROW_MISSING`; fifteen: not a packet (stated boundary) | Consistent with the model. P5 is the boundary that T-6 widens (X1). |
| P6 to P8 | Selected by CI and checked | Selected in the scratch repository (`plans/d.md`, `docs/plans/b.MD`, a rename). |
| P9 | A file named `capability-catalog.md` with sixteen headings and no row fails | Consistent. |
| C-a to C-g | Citation rules | Consistent with the text. Not run on the lint script (not written). |
| R1 | `scripts/re.py` shadow | Consistent with `-I`. The prior record reproduced it. |
| H8 | Hunk class for item (e) and the selection lines | Consistent. |
| (a1) to (a3) refusal | Form rules | Real files pass; variants refused as expected (see below). |

Refusal form rules, checked on the three real files at `origin/main` (all PASS) and on variants: option line, `.whl` pin, trailing-dot pin, `#` without whitespace before it, a `coding` comment, a backslash, a byte-order mark and CRLF are refused; a pin with a trailing comment passes. The new (a0) check was not run here (T-3).

## Open items for the owner

1. **Acceptance of the T-2 residual** (earlier code can change the Python environment; C10 accepts a replaced `yaml`; OD-3 merge is the control). Needs its own row with an expiry. The residual text should also name `PATH`, `GITHUB_PATH` and `GITHUB_ENV`.
2. **Merge of decision rows D-1 to D-24**, or changes to them. D.CSB.1 cannot merge before D-1, D-2, D-9, D-10, D-11, D-13 and D-14 are settled (plan Section 2). D-23 needs the T-3 correction before it is merged.
3. **D-10 scope.** D-10 says the refusal does not protect a pull request that edits `ci.yml`. The same holds for the classifier, which the pull request's own run uses. Add the classifier to D-10 and to the residual.
4. **Packet extension rule (T-7).** Decide whether packets are `.md` files only, and state it in the standard or the template, or extend the selection.
5. **CODEOWNERS for the OD-3 scope.** The closure condition names code-owner review for `docs/capabilities/`. Decide whether D.CSB.1 adds CODEOWNERS lines for the OD-3 scope (an `.github/` change, owner-merged).
6. **Active version source for M2.** Section 8.3 M2 compares the declared token with "the active version" but does not say where that value is read from. It should be an owner-merged constant in the protected validator, not text from the checkout, which the same pull request can change.
7. **yamllint pin** (residual of D-11) and **ansible-core 2.21.4 metadata** (UNKNOWN, as Section 15 says).
8. **T2-27 exposure.** The job's pre-existing `python3` steps without `-I` (lines listed above) run before the plan steps. Section 15 defers them to an owner row.
9. **UNCONFIRMED T-9.** Accept as a residual with an expiry, or require the mode check.
10. **Review Manifest.** This pass is Seq 10. Its verdict is REQUEST CHANGES, so a revision 1.3.6 needs a fresh pass after the planner's fixes (standard Section 7: any byte change makes the verdict stale).

## Recommendation

Do not approve or merge revision 1.3.5. Ask the planner for revision 1.3.6 that:

- T-3: compares the whole `pip --version` line (or the installation path), adds a same-version fake to E12, and corrects D-23's reason;
- T-6: applies the five fixes listed under T-6, with P11 to P14;
- T-7: adds `T` to the filter, refuses a symbolic link in a packet path, and states the extension rule (with the owner's choice);
- T-8: excludes or limits the `AGENTS.md` match, and adds the M0 baseline case;
- adds `-I` checks for line 221 and lines 231 to 248 to E9;
- states the T-2 residual with `PATH`, `GITHUB_PATH` and `GITHUB_ENV`, and names the classifier in D-10;
- states the M2 active-version source and the CODEOWNERS position.

Then a fresh security pass of the new head, by a session that did not write it. The next step is for the planner session to write revision 1.3.6 from this record; the owner then decides on the open items.

## Limits

- Python 3.11 only (CI pins 3.12). The model of M0 is written from the plan text; the builder's implementation may differ, and its tests are the check.
- No CI run, no runner, no `setup-python`, no catalog test, no E-case harness from the plan was run. The refusal form rules were run in a simplified implementation.
- The pip version set (24.0, 25.0.1, 25.2, 25.3) and the CI pip version are not checked here. The prior record's runs on 25.2 and 24.3.1 stand for the (a0) version rule, which is unchanged.
- Symbolic-link cases (T-7 was reproduced by a git index entry, not by a working-tree link; T-9 was not reproduced).
- The runner's file permissions (T2-2, T-2) and the `pip` on the runner's `PATH` are ASSUMED.
- No secret file, tenant data or credential was read. Scratch files are outside the repository and are not committed.
