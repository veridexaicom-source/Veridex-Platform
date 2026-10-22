<!-- Saved verbatim by the planner session from the security reviewer's final report (independent subagent session), 2026-10-21. Only this comment was added. The subagent transcript shows 48 turns on `claude-sonnet-5-5` (plus the one hand-off line from the Opus planner), matching the model id the report states. -->

## Security Review Record: security pass 3 of CAPABILITY-SPEC-METHOD-PLAN 2.2.0

| Field | Value |
| --- | --- |
| Role | Security Reviewer (security pass 3), independent of the planner (Opus 5.5) and of the parallel Tier 2 reviewer |
| Model id | `claude-sonnet-5-5` (the id I am running as; same model as security passes 1 and 2, so not a different model) |
| Pull request | #710 (draft), branch `docs/capability-spec-plan-rev2` |
| Exact head | `085db2a956d37f21bc2c9b494308f6e70ec281fe` |
| Date | 2026-10-21 |
| Scope | `docs/capability-specification-method-plan.md` (revision 2.2.0) read from Git at the head, plus the security pass 2 record. Governing files read from `origin/main`: `AGENTS.md` (the "Agent Merges During App Build" carve-out and Sections 4, 8, 12, 14), `.github/workflows/ci.yml` (the whole `fast-validation` job: triggers, `if:`, permissions, setup-python, every `pip install`, checkout depth), `.github/scripts/classify-ci-changes.sh`, `.github/CODEOWNERS`, `scripts/requirements-lint.txt`, `scripts/requirements-plan-tests.txt`, `ansible/requirements-python.txt`, and live branch protection (`gh api`, read-only). |
| Not touched | No edits, commits, pushes, comments, approvals or merges. No secrets, kubeconfig or cluster. No secret value was seen. Local Python experiments only, in my own scratch directory (Python 3.11.9, PyYAML 6.0.2, pytest 7.4.3), never in the repository. |

### Verified facts the verdict rests on
- VERIFIED (`gh api`): `main` requires 9 checks including `Fast validations`; `required_approving_review_count` is 0; `require_code_owner_reviews` is false; `strict` is false; `enforce_admins` is true.
- VERIFIED (`ci.yml`): triggers are `pull_request` [opened, synchronize, reopened, ready_for_review], `push` to `main`, and `workflow_dispatch`. The job skips drafts and uses `fetch-depth: 0`. Python is 3.12 from setup-python.
- VERIFIED (`ci.yml`): the one job runs several other installs into the same interpreter. `pip install yamllint` is unpinned (conditional on the `yaml` filter). `pip install -r ansible/requirements-python.txt` is conditional on the `ansible` filter (any `ansible/*` change). `pip install -r scripts/requirements-plan-tests.txt` (pytest) is conditional on the `plan` filter. No `venv` is used.
- VERIFIED (`AGENTS.md`): `ansible/`, `docs/capabilities/`, `tests/` and `docs/evidence/gate-ledger.md` are not owner-merge triggers.
- VERIFIED (`classify-ci-changes.sh`): `ansible/*` sets `hit[ansible]`, which runs "Install Ansible".
- VERIFIED (experiment, `python -P`, `--noconftest`, `--import-mode=importlib`): a root `conftest.py` and a root `yaml.py` were not loaded.
- VERIFIED (experiment): with `-I`, user site-packages are dropped (pytest became unimportable on my workstation, where it sits in user site-packages). This matches the plan's own `ASSUMED` note.
- VERIFIED (experiment): `yaml.safe_load("id: |\n  FN.CS.1\n")` gives `'FN.CS.1\n'`. `re.match(r'^FN\.[A-Z]{2,6}\.[1-9][0-9]{0,4}$', ...)` accepts it; `re.fullmatch` rejects it.
- VERIFIED (experiment): of 2,000 random hex strings each of 32, 40 and 64 characters, none reached 4.0 bits per character (maximum 3.96). Random 32-character base64 strings all did (minimum 4.11).
- VERIFIED (experiment): the event-stream walk with the 8-level and 100,000-event cuts holds on hostile input. Depth cut: 1 MiB of `[` takes 0.1 s. Event cut: flow list 1.3 s, flow map 1.4 s, 250k-line block list 3.7 s. A 5,000-deep unterminated `[` run to completion without the cut takes 8.3 s, so the cut must stay in the walk.

### SEC2-1 to SEC2-12 and open SEC findings

| ID | Status | Evidence |
| --- | --- | --- |
| SEC2-1 | Partly closed | Shadowing from repository files is closed. `-I`/`-P`, `--noconftest`, `--import-mode=importlib` and `-c /dev/null` blocked the repo `conftest.py`, `yaml.py` and `dist-info` in my runs. The refused-file list is complete for files that matter when the repo is not on `sys.path`. Not closed: what is already in site-packages can be changed by the other install steps in the same job. See SEC3-1. |
| SEC2-2 | Partly closed | Both requirements files are SHA-256 pinned. But the version check covers only 3 packages, can be spoofed by a package that declares the same name and version, and the pytest install is conditional (SEC3-1). Transitive pins (attrs, referencing, rpds-py, pluggy, iniconfig, packaging) are not checked. |
| SEC2-3 | Closed (note) | The manifest is defined over `git ls-tree -r` (mode, blob, path), with per-file blob hashes and a mode `100644` rule. Note SEC3-7 on working-tree bytes versus blob bytes. |
| SEC2-4 | Closed | Section 11, Invariant 8 and Section 15 row 1 now say that GitHub does not enforce the owner-merge rule. The wording of Invariant 8 still overclaims until SEC3-1 is fixed. |
| SEC2-5 | Partly closed | The base-ledger rule, fresh `change_ref` and packet-must-name-the-entry are written. All three are weak as written. See SEC3-2. |
| SEC2-6 | Closed (note) | A new `adopted` function, feature `disposition` and `source`, and function `contract` are now governed. New `proposed` functions, feature additions, `title` and `source_ids` stay ungoverned. They are printed, and the selector marks `proposed` owners as undecided. Non-material. |
| SEC2-7 | Partly closed | The validator output rule, `EXT:` and `source_ids` regexes are present. They use `^...$`, which accepts a trailing LF (SEC3-3). |
| SEC2-8 | Partly closed | Thresholds and a prefix list are present, and the ASCII-only rule closes comments. Hex secrets evade the entropy rule (SEC3-4). |
| SEC2-9 | Closed | The event-stream walk, named codes for `<<`, `=` and second document, and the YAML 1.1 mutation list are present. Performance verified above. |
| SEC2-10 | Closed (note) | The SHA regex, two-parent assertion and net-range note are present. The manual-run path is handled in SEC3-5. |
| SEC2-11 | Closed | `--verify-map` is limited to a `PATH`-valid tracked `docs/` file, printed through `ascii()` and cut to 200 characters. |
| SEC2-12 | Closed | Single inner spaces are allowed, a leading `-` is refused, `--` is required before paths, and the real IS-1 path is a required passing test. |
| SEC-1 | Partly closed | Follows SEC2-1 and SEC2-2 (SEC3-1). |
| SEC-5, SEC-7 | Partly closed | Follows SEC2-5 (SEC3-2). |
| SEC-8 | Partly closed | Follows SEC2-7 (SEC3-3). |
| SEC-9 | Partly closed | Follows SEC2-8 (SEC3-4). |
| SEC-14 | Closed | See SEC2-12. |
| Other SEC (2, 3, 4, 6, 10 to 13, 15, 16) | Closed | As recorded in pass 2; nothing in 2.2.0 reopens them. |

### New findings

| ID | Severity | Material? | Location | Finding | Required fix |
| --- | --- | --- | --- | --- | --- |
| SEC3-1 | High | Yes (Invariant 8 and the owner's direction are false as written) | 8.8 steps 1 and 3; Invariant 8; Section 11; Section 15 SEC2-1/2 rows | The pin step covers the repository, but the interpreter's site-packages are shared with other install steps of the same job. An agent can edit `ansible/requirements-python.txt` (not an owner-merge path) to add a package or a local-path requirement such as `./x`. `pip` then runs that package's setup code in CI and can install a `.pth` file (runs even under `-I`), a pytest `pytest11` entry-point plugin (pytest autoloads these), or replacement `yaml` or `jsonschema` code that declares `PyYAML 6.0.2`. The `importlib.metadata` version check reads the same metadata and passes. The unpinned `pip install yamllint` is a smaller upstream-only variant. The plan does not state where the D5 steps sit relative to those installs. Also, pytest is installed only under the `plan` filter, so the unconditional D5 pytest step has no unconditional install and the version check has nothing to read. | Run every D5 command from a dedicated virtualenv created in a D5 step before any other install, built with `pip install --no-cache-dir -r` from only the two pinned requirements files. Fix the step order in the plan. Set `PYTEST_DISABLE_PLUGIN_AUTOLOAD=1`. Compare `pip freeze` (all packages, including transitive ones) with a pinned literal list instead of three `importlib.metadata` versions. Run the pin script itself with `-I`. Make the tests start the tools with `-I`. Add an EG5 mutation branch that adds a local-path package or `.pth` to `ansible/requirements-python.txt` and must fail. Reword Invariant 8 and Section 11. |
| SEC3-2 | Medium | Yes (the tightened control is ineffective) | 8.2 `GOVERNANCE_DELTA`; Section 15 OD-4 row | (a) The "packet" option is vacuous. `docs/capabilities/catalog.yaml` is under `docs/`, is modified by the same change and contains the entry ID, so `change_ref: docs/capabilities/catalog.yaml` always passes. Any docs file that already names the ID and gets a one-byte edit passes too. (b) Substring matching: `FN.CS.1` is found inside `FN.CS.10`. (c) "ID present in the base ledger" has no parse rule, so `O1` can match `O10` or any mention. (d) "Differs from the base value" lets a value toggle O1, O2, O1 across successive pull requests, so "fresh" is not true. (e) Two-step self-supply: one agent-merged, record-only ledger-row pull request, then a catalog pull request citing it. The base-ledger rule does not stop it, and Section 15 does not record it. | Define "names the entry" as an added line (from `git diff -U0 <base> HEAD -- <path>`) containing the ID with a non-digit boundary. Exclude `docs/capabilities/`, the schema and fixtures as cited packets. Take a ledger ID only from the first cell of a decision-table row of the base ledger. For ledger IDs require the number to be greater than the entry's base `change_ref`, or print the repeat. Record the (e) route in Section 15. |
| SEC3-3 | Medium | Yes (the output-injection claim is false for IDs and paths) | 8.2 patterns; 8.3 step 9; loader contract | The catalog allows LF, and nothing forbids YAML block scalars. A value `|` followed by `FN.CS.1` loads as `'FN.CS.1\n'` and passes every `^...$` pattern (VERIFIED), because Python `$` accepts a trailing LF. The ID differs from `FN.CS.1` (identity and `ID_REMOVED` confusion). The selector prints it in a code span, which a newline can break, so the claim "no output line starts with an untrusted value" fails. | Match with `re.fullmatch` or `\Z`, and reject any LF or block or folded scalar style (event `style` of `\|` or `>`) in every scalar. Add a mutation test for an ID, `EXT:` value, `source_ids`, path and `change_ref` with a trailing LF. |
| SEC3-4 | Medium | No (best effort recorded in Section 15) | 8.2 `DATA_HYGIENE` | A hex secret of 32, 40 or 64 characters never reaches 4.0 bits per character (0 of 2,000 each, maximum 3.96), so the entropy rule misses hex keys. The `sha256:` exemption is not needed for 64-hex fixtures, and as an exemption it is a hole where a secret can be placed. Its wording ("a line that starts with `sha256:`") also conflicts with 8.3 step 8, where every line has a fixed label prefix. | Add a rule that rejects any run of 32 or more `[0-9a-f]` characters, with one anchored exemption on the exact full-line form of the header that 8.3 step 8 defines (whole line matched, nothing appended). |
| SEC3-5 | Medium | No (assumption not proved; fix is cheap) | 8.8 step 2 (manual run) | A manual run skips `ID_REMOVED`, `FROZEN_FIELD` and `GOVERNANCE_DELTA`. A `workflow_dispatch` run on a pull request branch creates a check run named `Fast validations` on the head commit. ASSUMED: GitHub's required-check evaluation takes the latest run of that name, so a green dispatch run could stand in for a failed pull request run. Starting it is a Section 12 mutation needing owner authorization, which narrows but does not remove the risk. | Do not skip. Use `git merge-base origin/main HEAD` as the base on manual runs, so all rules run. |
| SEC3-6 | Low | No | 6.2; 3.3; OD-4; Section 15 | The OD-4 hold is text only. Nothing mechanical stops an agent from merging a catalog pull request: no owner-merge trigger in `AGENTS.md` matches `docs/capabilities/`, `tests/*capability*` or `scripts/requirements-*`, and code-owner review is off. The plan is an unapproved draft, so the "Do not agent-merge" line binds nothing yet. OD-4 binds at the same approval row as the plan, so the effective hold is "until D5 merges". Section 15 does not say the hold is text-only. | State in Section 15 that the hold is text only and who owns it. Consider an owner-merged `AGENTS.md` carve-out line for `docs/capabilities/`, `tests/*capability*` and `scripts/requirements-*`. That edit is owner-only. |
| SEC3-7 | Low | No | 8.8 step 1 | Hashes are taken from Git blobs, but the tools and tests run from working-tree bytes. A committed `.gitattributes` using `ident`, `eol` or `working-tree-encoding` can make the executed bytes differ from the hashed bytes. `.gitattributes` is not pinned. | Pin `.gitattributes` by SHA-256, or fail if `git check-attr -a` reports any attribute on a pinned path. |
| SEC3-8 | Low | No | 8.2 `OWNER_SOURCE`, `OWNER_UNKNOWN`, `OWNER_WITHDRAWN`; 8.3 readiness | These rules and the selector read the head `gate-ledger.md` and head `units.yaml`. The same pull request can add a ledger row, add a unit or flip a unit to `CLOSED`, which satisfies them or makes functions ready. Section 15 records that `OWNER_SOURCE` proves existence only, not that this can be supplied by the same change. Selector output is advice (Invariant 7). | Resolve a new or changed `owner_source` against the base ledger as `change_ref` does, and record the `units.yaml` route as advice-only. |
| SEC3-9 | Low | No | 8.8; D8; Section 15 | (a) `ci.yml` concurrency can drop a pending `push` run, so the post-merge net check is detective and lossy. (b) With `strict` off, two individually valid catalog pull requests are checked only on their own merge refs. (c) After D8, the standard points to a method document that D1 allows an agent to merge and later edit without review. (d) Validator, git and pytest stderr must be captured and never echoed raw. | Record (a) to (c) in Section 15. For (c) pin the method document in the D8 pointer or make later edits owner-merged. State in 8.2 that the validator catches `git` stderr and never prints it. |

### Attacks tried and results

| # | Attack | Result |
| --- | --- | --- |
| 1 | (a) Add `conftest.py`, root `yaml.py`, a `dist-info` directory in the repo | Blocked under `-P`/`-I` with `--noconftest`, `--import-mode=importlib`. `-c` with no `-I` adds the current directory only for plain `python -c`; not used in CI. |
| 2 | (a) Add `.pth`, a pytest entry-point plugin or a fake-version package via another pip step | Succeeds in design (SEC3-1). Not blocked by `-I`, the refused list or the version check. |
| 3 | (a) Refused-file list completeness | Complete for what matters with `-I`; subdirectories are not listed but are not on `sys.path`. No existing repo file matches the globs, so D5's own CI will not fail on them (VERIFIED, `git ls-tree` of `origin/main`). |
| 4 | (a) Version check soundness | Unsound against a same-name, same-version package (SEC3-1). Transitive pins are unchecked. |
| 5 | (b) Cite the catalog itself, or any docs file already naming the ID, as the packet | Passes (SEC3-2a). |
| 6 | (b) Substring ID, `O1` against `O10`, toggled `change_ref`, two-step ledger row | All pass (SEC3-2b to e). |
| 7 | (b) `units.yaml` flip, new unit or new ledger row in the same pull request | Satisfies `OWNER_*` rules and selector readiness (SEC3-8). |
| 8 | (b) Is `git diff --name-only <base> HEAD` enough offline? | It works with `fetch-depth: 0`, but only names files. Added-line checking needs `git diff -U0`, which is also offline. |
| 9 | (c) Agent merges a catalog pull request before OD-4 binds | Nothing mechanical stops it (SEC3-6). |
| 10 | (d) Block-scalar LF, event limits, resolver replacement | LF passes `^...$` (SEC3-3). Event limits and timing hold. Replaced resolvers keep `057`, `1.5`, `on` and so on as strings (consistent with pass 2). |
| 11 | (d) `DATA_HYGIENE` with hex secrets, and the `sha256:` exemption | Hex evades; the exemption is unneeded and is itself a hole (SEC3-4). |
| 12 | (d) `PATH` with spaces, validator output prefix, `--verify-map` | Hold. The prefix, `ascii()` and the 120/200-character caps are sound. Stderr from child processes is unaddressed (SEC3-9d). |
| 13 | (e) Per-event base, two-parent and SHA assertions | Hold on pull request and push. No fail-open found. The manual run weakens the check (SEC3-5). |
| 14 | (f) D8 | Owner-only merge, obligation checklist and the insertion test are adequate. The method document later changed by an agent is the one gap (SEC3-9c). |
| 15 | (f) The ready_for_review trigger | Present in the `on:` types, so drafts marked ready do run the job. No issue. |

### Left open
- SEC3-1, SEC3-2 and SEC3-3 (material) and SEC3-4 to SEC3-9.
- Not recorded in Section 15 and should be: the install-step shared-environment gap (until SEC3-1 is fixed); the two-step self-supplied ledger row; the head-ledger and head-`units.yaml` self-supply route; the OD-4 hold being text only; the manual-run weakening; the lossy post-merge run. Section 15's "Disposition of review 2" rows for SEC2-1, SEC2-2 and SEC2-5 claim closure that the design does not yet deliver.
- Recorded honestly: no code-owner enforcement (High), the accepted OD-4 residual (the plan says nobody checks the cited record, which is accurate), `DATA_HYGIENE` best effort, unhashed requirements, D8 against exception D (OD-3), and the `-I` site-packages assumption.

### Positive observations
- The owner's direction is taken seriously: tool names under the carve-out, per-file and tree-manifest pins, refused shadow files, isolated mode, per-event bases, a base-ledger rule and a hold on agent merges of catalog pull requests.
- The planner's own experiments (`-P`, `--import-mode=importlib`) matched mine. The loader spec is concrete and its performance claims hold. The conflict R2-2 is reported to the owner instead of being decided in the plan.
- Section 15 maps every SEC and SEC2 finding and keeps the branch-protection gap at High.

**Verdict: REQUEST CHANGES**
