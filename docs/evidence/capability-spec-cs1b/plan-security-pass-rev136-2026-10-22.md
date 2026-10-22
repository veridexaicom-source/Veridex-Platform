# Security pass: CAPABILITY-SPEC-CS1B-PLAN revision 1.3.6

**Verdict: REQUEST CHANGES.** Nothing is approved. This record is not an owner approval, not a ledger row, not a maturity claim, not an agent merge, and not a Review Manifest entry the owner may count without reading it. The owner alone approves plans and merges protected paths.

Revision 1.3.6 closes T-3, T-7, T-8 and T-9 as the record of revision 1.3.5 stated them. T-6 is closed for the five named forms but still misses Latin lookalike letters (under T-6 below). The T-6 fix also made the declared version read raw text, which lets a hidden `5.0.0` pass the applicability check (R136-1). The plan text fails its own version-row rule (R136-2), and the "owner-merged" claim for the active-version constant does not hold (R136-3). Revision 1.3.7 is needed before a fresh pass.

## Record identity

| Field | Value |
| --- | --- |
| Candidate | origin branch `claude/cs1b-plan-rev134-sec-findings`, commit `a79c738a37b560f23884b988f18bf730bdc388df` (confirmed with `git rev-parse`) |
| Plan file | `docs/plans/capability-spec-cs1b-plan.md`, blob `63cba9e6e1607d09f1f20549c14dad51fc98caaa` (confirmed with `git ls-tree` at the candidate; 953 lines). Revision 1.3.6. Packet hash for the Review Manifest: this blob |
| Prior record | `docs/evidence/capability-spec-cs1b/plan-security-pass-rev135-2026-10-22.md` at commit `17399461` (branch `cs1b-sec-pass-rev135`), read in full. Its findings were treated as claims and checked against the plan text and the base |
| Base checked | `origin/main` at `4c53b2d3` (the head at review time). Between `a3152b4a`, the base of the rev 1.3.5 record, and `4c53b2d3`, the diff of `.github/`, `scripts/lint-plan-template.py`, `scripts/lint-plan-integrity.py`, `scripts/validate-plan-standard-v5.py`, `AGENTS.md`, `docs/plan-and-phase-standard.md` and `docs/evidence/gate-ledger.md` is empty, so the controls below are the same at both |
| Role | Security Reviewer (`AGENTS.md`, Agent Roles; standard Section 7; plan Review Manifest, Seq 11, Tier A review cap of 11) |
| Model | `claude-haiku-5-5` (Haiku 5.5) |
| Session | Fresh session started for this pass. I could not confirm my own `local_` session id from inside the session, so I do not state one |
| Branch | `cs1b-sec-pass-rev136` (new, from `origin/main`; this record is the only file added) |
| Date | 2026-10-22 (UTC) |

## Independence

- I did not write, plan, review or security-review revisions 1.3.0 to 1.3.5 or the revision 1.3.6 change. I did not write the rev 1.3.4 or rev 1.3.5 security records.
- I formed my findings from the plan text, the controls and my own probes. Only after that did I read one hand-over note in the shared notes folder (the rev 1.3.5 security hand-over), as data. It agrees with what I found on the points it names; I relied on my own checks for every verdict below.
- I did not change any plan, `.github/` file, ledger row or protected path. I did not approve or merge anything, and I did not message any other session.

## Scope and method

Read in full: the revision 1.3.6 plan (all 953 lines); the rev 1.3.5 record (all 249 lines); `AGENTS.md` (Agent Roles, Agent Merges During App Build, Sections 4, 9, 12, 14, 15, 16); standard Section 7 (adversarial review, counts, freshness, record binding); `.github/workflows/ci.yml` at `origin/main` (the `fast-validation` job from setup to the last plan step, every job's `needs` and `if`, every `pip`, `python3` and `yamllint` line, and every workflow's `pip` and `secrets.` lines); `.github/scripts/classify-ci-changes.sh` (in full); `.github/CODEOWNERS` (the entries that name plan, standard, requirements and test paths); `scripts/lint-plan-template.py` (structure, `is_plan`, `ARCHIVED_STANDARDS`); the imports of `scripts/validate-plan-standard-v5.py` (standard library only).

Tools, all outside the repository and not committed:

- A stdlib-only Python model of M0 (A), M1 and the key reading, written from the plan text (raw text; cells split at `|`; first-cell markers removed; tags removed; NFKC; lower-case; a 10-entry Cyrillic and Greek `CONFUSABLES` table of my own, because the plan does not list the table; entity decoding; removal of non-ASCII-alphanumeric characters; leading digits removed). Run with `python -I`. It is a reconstruction, not the builder's code.
- The same model over every tracked `.md`, `.markdown`, `.txt` and `.rst` file at `a3152b4a` (1,032 files), and a fence-naive count of numbered headings under `docs/`.
- `git ls-tree`, `git diff` and `git ls-remote` checks, and a read of the CI and classifier text.
- No pip, PyYAML or pytest venv was run in this pass. No CI job, runner, `setup-python`, catalog test or E2 harness was run, because none exists yet.

## Summary by finding

| Finding | Verdict | One-line reason |
| --- | --- | --- |
| T-3 (bare `pip`, installation check) | **PASS** | (a0) now compares the installation (the `pip` path and the whole `pip --version` line); E12 has the three runs; the residual is named in D-22 |
| T-6 (packet key detection) | **REQUEST CHANGES** (Low) | The five named forms are detected. A Latin lookalike letter (for example dotless `ı`, U+0131) is removed rather than mapped, so the key is missed; the `CONFUSABLES` table is not in the plan |
| T-7 (packet boundary) | **PASS** | `--diff-filter=ACMT` with `--no-renames`, the `.txt` and `.rst` classes, and the `PACKET_NOT_REGULAR` refusal close both named gaps; other formats stay a stated residual |
| T-8 (`AGENTS.md` and other files matched by M0) | **PASS** | `AGENTS.md` has seventeen numbered headings (`## 0.` to `## 16.`) and no key row; rule (B) is limited to `docs/`; B0 is written |
| T-9 (symbolic-link parent directory) | **PASS** | (b0) walks each path component with `os.lstat` (the list of files it covers is in R136-6) |
| R136-1 (new) M1 reads the declared value from raw text | **REQUEST CHANGES** (Medium) | A hidden `5.0.0` before the rendered `2.0.1` passes M2 |
| R136-2 (new) Plan text fails the version-row rule it defines | **REQUEST CHANGES** (Medium) | The plan has five key rows; M1 reports `VERSION_ROW_AMBIGUOUS`; Section 15 describes the class too narrowly |
| R136-3 (new) "Owner-merged" constant rests on CODEOWNERS | **REQUEST CHANGES** (Medium) | CODEOWNERS does not gate merges (D-7); AGENTS reserves only certain paths to the owner; an agent can merge a change to the active version |
| R136-4 (new) Residuals missing from Section 15 | **REQUEST CHANGES** (Low) | A prefix word in the key cell, the case of `docs/`, and key-less files outside `docs/` are not stated |
| R136-5 (new) D-17 basis | **REQUEST CHANGES** (Low) | Variants 37 to 42 were not run on pip 24.0, 25.0.1 or 25.3; D-17 says the set is the one the corpus ran on |
| R136-6 (new) Catalog test read set and step placement | **REQUEST CHANGES** (Low) | (b0) does not list `.github/workflows/ci.yml`, which the E2 harness reads; the text does not forbid adding the catalog test to the existing step |

Cases (rule text checked against the model where a model run was possible):

| Case | Result |
| --- | --- |
| P1, P3, P3a, P3b, P3c, P10 (from rev 1.3.5) | Detected; each yields `VERSION_NOT_ACTIVE` for `2.0.1` (model) |
| P11 (version row in the third cell) | Detected; `VERSION_NOT_ACTIVE` (model) |
| P12 (fullwidth first letter) | Detected after NFKC; `VERSION_NOT_ACTIVE` (model) |
| P13 (Cyrillic `Ѕ` and `е`; Greek iota in `versιon`) | Detected with the table of the listed letters; `VERSION_NOT_ACTIVE` (model). The table itself is not in the plan (R136-1) |
| P14 (indented fence closer) | Detected on the raw text; `VERSION_NOT_ACTIVE` (model) |
| P15 (`<!--` in a code span) | Detected on the raw text; `VERSION_NOT_ACTIVE` (model) |
| P16 (type change to a link; `.txt`; `.rst`) | Rule text consistent (`ACMT`, `PACKET_NOT_REGULAR`, the classes). Not run (no symbolic link was created in this pass) |
| B0 (baseline) | Rule text consistent. My counts at `origin/main`: 13 files carry a key row, two of them excluded by exact path (the template and the 4.0.0 archive); three of the others would fail `VERSION_ROW_AMBIGUOUS` when changed; 30 files under `docs/` have sixteen or more numbered headings (fence-naive). The builder's B0 result is the record for the owner |
| E9, E10 | Rule text consistent. The `-I` lines named in E9 are the lines of the job as read (221, 227, 231, 235, 246 to 248, and 217 for pip) |
| E12 (three runs) | Rule text closes T-3: the directory check fails the same-line fake in another directory |
| R1, C-a to C-g, E2 variants | Not run. Rule text consistent with the earlier records |

## Findings in detail

### T-3: PASS

- (a0) requires `shutil.which("pip")`, after `os.path.realpath`, to resolve into the directory of `sys.executable`, and the whole `pip --version` line to equal the line of `python3 -I -m pip --version`. The version-only comparison of rev 1.3.5 is gone. A `pip` script earlier on `PATH` in another directory fails at the directory check, whatever line it prints (E12 (i) and (ii)).
- Checked against the job at `origin/main`: the first `pip` install is line 85 (`scripts/requirements-lint.txt`), so the planned refusal must precede it, as D.CSB.1 (a) says; `ubuntu-slim` is Linux, so the directory check compares two POSIX paths.
- ASSUMED, to be confirmed by the builder's E12 (iii) run: that on the runner `pip` and `python3` share a directory. If they do not, the step fails closed. This is not a bypass.
- Residual, stated in D-22 and Section 15: a `pip` written into the interpreter's own directory, and `PATH`, `GITHUB_PATH` and `GITHUB_ENV` changed by an earlier step. Both are the same residual; the owner accepts it (open item 1).

### T-6: REQUEST CHANGES (Low)

Closed as written for the five named forms (P11 to P15 in the table above; the raw-text reading closes X5 and X6).

Still open:

- **Latin lookalikes.** The plan removes every character that is not an ASCII letter or digit after the table, and the table covers Cyrillic and Greek letters only (D-25). A Latin letter that looks like an ASCII letter is therefore removed, not mapped. Reproduced: `| Standard versıon | 2.0.1 |` (dotless ı, U+0131) reads as `standardverson`, and `| Stand` + `ɑ` (Latin alpha, U+0251) + `rd version | 2.0.1 |` reads as `standrdversion`. Neither is a key row, so the file is not a packet (`NOT_A_PACKET`). The 16-heading fallback under `docs/` is the only bound, which is the same bound T-6 accepted. Failure scenario: a packet declares a non-active version with a Latin lookalike in the key, has fewer than sixteen numbered headings, and passes the lint with no map requirement.
- **The table.** The plan calls `CONFUSABLES` "fixed" but does not list it, and says the table lives in the validator. The reviewer cannot check its completeness from the plan. The letters of `standardversion` have several lookalikes outside the set I used (for example Greek alpha, epsilon and upsilon). The plan must list the table or the rule for building it.

Required changes: (1) match the key with a wildcard for each non-ASCII letter (replace each by one placeholder, then match `standardversion` with the placeholder allowed in any position), or list every Latin lookalike; (2) list the `CONFUSABLES` table in Section 8.3 (M0) with its source, or state the test that proves its coverage; (3) add cases for `ı` and `ɑ` to EG.CSB.2 (P13 extension), each yielding `VERSION_NOT_ACTIVE`.

### T-7: PASS

- The selection uses `--diff-filter=ACMT` with `--no-renames` and `:(icase)` pathspecs for `.md`, `.markdown`, `.txt` and `.rst` (Section 3.1 item (e)); the classifier sets `plan` for the same classes (c2). A type change to a link is selected; M0 refuses a non-regular packet path with `os.lstat` before reading it.
- A rename is selected as an addition under `--no-renames`.
- Residual: packets in other formats (for example `.adoc`, `.mdx` or `.html`) are outside the rule. Section 15 states it for the owner's decision on the standard.

### T-8: PASS

- `AGENTS.md` has seventeen numbered headings, `## 0.` to `## 16.` (checked against `origin/main`), and no key row. Rule (A) does not match it; rule (B) applies only under `docs/`, so it is not a packet and a change to it passes the lint.
- B0 is written in EG.CSB.2 and in Section 15, with the counts above, for the owner to accept or fix.
- Notes for the B0 record and Section 15 (in R136-4): the `docs/` test is case-sensitive, and a key-less file outside `docs/` with sixteen headings is not checked.

### T-9: PASS

- (b0) walks each component from the repository root down to each file it names, with `os.lstat`, and requires each component to be a real directory and the last to be a regular file. This closes the symbolic-link parent directory that the rev 1.3.5 record left UNCONFIRMED.
- The list of files that the walk covers is incomplete (R136-6).

### R136-1: M1 reads the declared value from raw text (REQUEST CHANGES, Medium, new)

D-25 reads M0 (A) on the raw text, and M1 says the value is "read in the same way". So the declared token is the first `MAJOR.MINOR.PATCH` in the raw value cell, including text inside an HTML comment or a hidden tag. Reproduced with the model (the control `| Standard version | 2.0.1 |` gives `VERSION_NOT_ACTIVE`):

| Input (version row, then fifteen numbered headings) | Model result | Rendered value |
| --- | --- | --- |
| `\| Standard version \| <!-- 5.0.0 -->2.0.1 \|` | `PASS_M2` (declares 5.0.0) | `2.0.1` |
| `\| Standard version \| <span hidden>5.0.0</span>2.0.1 \|` | `PASS_M2` (declares 5.0.0) | `2.0.1` |
| `- Standard version: <!-- 5.0.0 -->2.0.1` | `PASS_M2` (declares 5.0.0) | `2.0.1` |
| `\| Standard version \| 5.0.0 \| 2.0.1 \|` with an escaped pipe in the key cell (`Standard version \| 5.0.0`, then `2.0.1`) | `PASS_M2` (declares 5.0.0) | two cells, the first reading `Standard version \| 5.0.0` |

Failure scenario: a packet that declares `2.0.1`, which is not active, passes M2 with no transition row because its raw value hides `5.0.0`. A reader of the rendered packet sees `2.0.1`. M3 still requires the map, so the harm is the applicability rule, which is a control of Section 8.3 M2 and fails open here. This is a regression that the T-6 fix introduced.

Required changes: read the declared value from the same normalised text as the key (remove HTML comments and tags, decode entities, and treat `\|` as a literal pipe, as GFM does), then take the first token; or fail closed with a named code when the raw value cell contains `<`, `&` or `\|`. Add EG.CSB.2 cases for the four inputs above, each yielding `VERSION_NOT_ACTIVE` for `2.0.1` or a named refusal.

### R136-2: The plan text fails the version-row rule (REQUEST CHANGES, Medium, new)

Run on plan blob `63cba9e6`, the model returns `VERSION_ROW_AMBIGUOUS` with five key rows, at lines 9, 119, 381, 768 and 786:

- line 9 is the real Document Control row;
- lines 119, 381, 768 and 786 are prose that quotes the key inside a pipe line (for example "detects the `| Standard version |` field"), or a code span at the start of a cell.

Once D.CSB.2 is active, every later change to this plan fails the required check, and the same happens to any document that quotes the key in a cell. At `origin/main` three files already fail this way when changed (`docs/agent-contract-consolidation-plan.md`, `docs/context7-doc-grounding-plan.md` and the agent-contract eg3 record). Section 15 names only "a sentence that begins with `Standard version`". The real class is wider: any line with a pipe, and any no-pipe line, in which some cell's normalised text begins with the key, including a code span in running text.

Required changes: (1) reword the quoted fragments in this plan so that none is a cell that begins with the key outside the version row; (2) add an EG.CSB.2 case that runs M0 over this plan text at its revision and requires exactly one key row; (3) state the real class in Section 15, or change the key reading so that a code span does not count (the planner's choice, recorded in D-19 or D-25).

### R136-3: The active-version constant is "owner-merged" only by CODEOWNERS (REQUEST CHANGES, Medium, new)

Section 8.3 M2 says the active version is the constant `ACTIVE_STANDARD_VERSION` in `scripts/lint-plan-template.py` and that "that script is in `.github/CODEOWNERS`, so a change to the constant is owner-merged". That is not a control today:

- `.github/CODEOWNERS` line 11 covers `/scripts/lint-plan-*.py`, but code-owner review is off. The plan says so itself (D-7; Section 15, row 2: branch protection on `main` requires no approval and no code-owner review).
- `AGENTS.md`, Agent Merges During App Build, reserves to the owner only a pull request that changes branch protection, `.github/workflows/`, or that section. `scripts/lint-plan-template.py` is none of these, so an agent may merge a change to the constant after its checks pass.
- The OD-3 scope (Section 2) lists catalog paths only, so the hold does not reach this file.

Failure scenario: a pull request sets `ACTIVE_STANDARD_VERSION` to a value that the packet under review declares, or relaxes M2, and an agent merges it after the required checks pass. The plan's D.CSB.2 merge is owner-only (Section 6.2), but later changes to the constant are not.

Required changes: state the true control (for example, that a change to the constant needs an owner merge by a ledger row, or that it is held under the Tier A loop and the security pass), and either add a binding hold for `scripts/lint-plan-template.py` and `scripts/validate-plan-standard-v5.py` (an owner row) or say that the constant is not held. Section 15 needs the matching row.

### R136-4: Residuals missing from Section 15 (REQUEST CHANGES, Low, new)

Three evasions follow from the rule as written. Each yields "not a packet" and no map check. None is in Section 15 in this form (P5 covers "neither the key nor sixteen numbered headings").

- A prefix in the key cell: `| Declared standard version | 2.0.1 |` and `| Target standard version | 2.0.1 |` give `NOT_A_PACKET` (model). The start-of-cell reading is D-19's choice; the consequence is not stated.
- The case of `docs/`: rule (B) is written "under `docs/`", but the selection is `:(icase)`. A key-less file in `Docs/plans/` with sixteen headings is not a packet, and a key-less file outside `docs/` with sixteen headings is not a packet either.
- Heading forms that are not ATX (`#` headings): HTML `<h2>` and setext headings are not counted by rule (B). The residual is the same as P5.

Required changes: add these three to Section 15 as residuals with an owner, or extend the rule (for example, match `docs/` without regard to case, and count HTML and setext headings). The rule for `docs/` case should match the selection.

### R136-5: The basis of the pip set (REQUEST CHANGES, Low, new)

D-17 says the set `24.0`, `25.0.1`, `25.2`, `25.3` is "the versions on which the E2 corpus of the security pass was run". That is true for variants 1 to 36: the rev 1.3.2 record ran them on pip 24.0, 25.0.1, 25.2 and 25.3 (Windows). It is not true for variants 37 to 42, which the rev 1.3.4 record (line 156) says "have not been run on any of these versions by any pass yet; the builder should run them on each". Section 13 and EG.CSB.1 do not require that run, and D-17 does not say so.

Required changes: state in D-17 which variants ran on which version; require in EG.CSB.1 that variants 37 to 42 run on each member of the set (and on 24.3.1, which must be refused), with the results recorded in `eg1-catalog-test.md`. This does not change the set.

### R136-6: The catalog test's read set and step placement (REQUEST CHANGES, Low, new)

- (b0) lists the files the test walks as `docs/capabilities/` and `docs/verification/units.yaml`. The harness of EG.CSB.1 has the catalog test load `.github/workflows/ci.yml` and run the refusal step's `run:` text with `bash`. The walk does not name `.github/workflows/ci.yml`. The owner merge of `.github/` changes (D-10) is the control for a change to the file itself, but the walk should cover every file the test reads, as its own rule says.
- Section 3.1 (b) calls the catalog test "three parts of one test step, under the same plan condition as the step 'Unit-test the plan linters...'", and item (d) adds `-I` to that existing step. Nothing forbids adding `tests/test_capability_catalog.py` to the existing step, where neither the refusal of (b0) nor the flags of (b1) would apply. E4, E5, E6 and E8 would then test nothing.

Required changes: (1) list `.github/workflows/ci.yml` in the walk of (b0) (and in the `scripts/requirements-*.txt` set if the harness reads them); (2) add one sentence to (b): "The catalog test runs only in its own step; it is never listed in the step 'Unit-test the plan linters and ingestion contracts'."

## Open items for the owner

1. **Acceptance of the T-2 residual** (earlier code can change the Python environment; C10 accepts a replaced `yaml`; the OD-3 merge is the control), including `PATH`, `GITHUB_PATH` and `GITHUB_ENV` (rev 1.3.5 open item 1). Needs its own row with an expiry.
2. **R136-3:** the true control for the active-version constant, and whether `scripts/lint-plan-template.py` and `scripts/validate-plan-standard-v5.py` get an owner-merge hold.
3. **T-9 walk scope and the `.github/` read set** (R136-6): owner view on whether `ci.yml` joins the walk.
4. **Packet-format residual** (T-7): whether the standard names `.md`, `.markdown`, `.txt` and `.rst` as the only packet formats.
5. **B0 list:** the owner accepts the files that rule (B) newly matches, or requires fixes (the counts above; the builder's record is the source).
6. **`-I` for the pre-existing `python3` steps** of the job (lines 90, 91, 96, 100 to 105, 113, 114, 123, 124, 132, 133, 141, 142, 151, 152, 156, 157, 176 to 178, 183, 190, 195, 196), which run before the plan steps without `-I` (T2-27). Section 15 defers them to an owner row. This record did not change that deferral.
7. **yamllint pin** (D-11 residual) and **ansible-core 2.21.4 metadata** (UNKNOWN in Section 15).
8. **CODEOWNERS for the OD-3 scope** (rev 1.3.5 open item 5): not changed by rev 1.3.6; still an owner item.
9. **Review Manifest:** this pass is Seq 11 and its verdict is REQUEST CHANGES, so revision 1.3.7 needs a fresh security pass by a session that did not write it. Any byte change makes this verdict stale (standard Section 7).

## Recommendation

Do not approve or merge revision 1.3.6. Ask the planner for revision 1.3.7 that:

- R136-1: reads the declared value from the normalised text (or fails closed on markup in the value cell), with the four cases above;
- T-6: adds the wildcard or Latin lookalikes, lists the `CONFUSABLES` table, and adds `ı` and `ɑ` cases;
- R136-2: rewords the five fragments of this plan and adds the self-check case;
- R136-3: states the real control for `ACTIVE_STANDARD_VERSION` and adds the owner row, or drops the claim;
- R136-4, R136-5 and R136-6: the Section 15 rows, the D-17 basis with the 37 to 42 run, and the (b0) walk and step-placement sentence.

Then a fresh security pass of the new head by a session that did not write it.

## Limits

- Python only, with the standard library: no pip, PyYAML or pytest run in this pass. The CI pin is Python 3.12; the probes ran on the local interpreter. The M0 model is written from the plan text and is not the builder's code. Its `CONFUSABLES` table is my own (10 entries), so results for the confusable letters show the stated scope, not the builder's table.
- Symbolic links were not created in this pass, so P16 and the T-9 walk were checked by reading the rule, not by running it.
- The E2 harness reads the `ci.yml` of the pull request's head, so the test checks the step the pull request itself runs. The owner merge of `.github/` changes (D-10) is the control for that.
- The runner's file permissions and whether `pip` and `python3` share a directory on the runner are ASSUMED.
- No secret file, tenant data or credential was read. Scratch files are outside the repository and are not committed.
