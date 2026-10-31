# Capability Specification Plan CS-1b-A (lean)

Revision 3.3.0 answers CS-1b-A review pass 5 (`APPROVE_WITH_FIXES`) and security pass 6 (`PASS_WITH_FIXES`) on revision 3.2.0, and is written by a new planner session (see the Planner paragraph): the method must state how Section 8.7 rows join Section 8.6 gaps, who owns what in a row that names several units, and how a function with no gap is written; check 5 matches multi-word banned terms as token runs and leaves path fields unchecked; the step refuses a test or requirements file reached through a symlinked folder, and the plan-lint step refuses a listed path that is a symlink or not a regular file; the rollback order matches the repair-forward rule. Revision 3.2.0 answered CS-1b-A review pass 3 (`CHANGE_REQUEST`) and security pass 4 (`PASS_WITH_FIXES`) on revision 3.1.0: EG.CSB.0 names both source sections and expands gap ranges; the JUnit check runs inside the virtual environment with fixed thresholds; the step refuses a symlinked test or requirements file; pure moves are left unlinted except a move into `docs/plans/`; a listed plan path under a mis-cased `Docs` folder fails; Invariant 1 is limited to structured fields. Revision 3.1.0 answered CS-1b-A review pass 1 (`CHANGE_REQUEST`) and security pass 2 (`PASS_WITH_FIXES`) on revision 3.0.0, both run in top-level sessions the owner started. The catalog test now runs in a fresh virtual environment without system site-packages; the classifier matches plan paths case-insensitively; `.markdown` files are left as a stated residual; a pure move of a plan is linted as changed; check 5 names its banned words and the catalog's own lifecycle values; EG.CSB.0's re-run compares a named, normalised list. Revision 3.0.0 is CS-1b-A, the first part of the CS-1b split that the owner approved in row O124. It keeps the method (D.CSB.0) and the catalog test with its CI wiring (D.CSB.1). The plan-standard change that would make the Capability and Function Map compulsory (D.CSB.2, standard 7.0.0) moves to CS-1b-B, planned after D.CSB.1 closes, with revision 2.5.0 (`004bdb3b`) and its review records as input. The text of D.CSB.0 and D.CSB.1 is that of revision 2.5.0, which six Tier A review passes examined. Nothing in this plan is built, reviewed under its new count, or approved.

## Document Control

| Field | Value |
| --- | --- |
| Status | `DRAFT` |
| Plan ID and revision | `CAPABILITY-SPEC-CS1B-PLAN` revision 3.3.0 (CS-1b-A after the split of row O124; answers its review passes 5 and 6 on 3.2.0; revision 2.5.0 at `004bdb3b` held the whole packet) |
| Standard version | `VERIDEX-PLAN-STANDARD` 6.0.0 |
| Owner / approver | Platform Architecture / repository owner. Approval is the owner's merge of this plan's pull request after the reviews in Section 16, under `AGENTS.md` 2.1 and rows O89 and O121. Each decision binds only through the record its Decisions entry names |
| Planner / model | Planning agent, Claude Code / `claude-opus-5-5` (Claude Opus 5.5) |
| Created / revised | 2026-10-22 01:06 UTC / 2026-10-23 14:30 UTC |
| Target | GitHub repository veridexaicom-source/Veridex-Platform: repository files and CI only; no cluster target |
| Ledger rows / parent / ID registry | `AGENTS.md`; `docs/plan-and-phase-standard.md`; `docs/evidence/gate-ledger.md` rows O89, O101, O104, O105, O109 to O111, O114 to O125; review records `docs/evidence/capability-spec-cs1b/review-record-rs2-redesign-2026-10-22.md` and `review-record-planner-provenance-2026-10-23.md`; parent: `docs/evidence/capability-spec-cs1/archived-plan-rev-2.3.2-272cec4f.md`; registry: `docs/plans/capability-spec-cs1b-plan-id-registry.yaml` |
| Supersedes | Revisions 1.1.0 to 1.3.6 (not adopted; last head a79c738a) revisions 2.0.0 to 2.5.0 of this plan (last head `004bdb3b`) revision 3.0.0 (head `5fc6549a`), revision 3.1.0 (head `f2328ee7`) and revision 3.2.0 (head `3ee450c8`). D.CSB.2 and EG.CSB.2 to EG.CSB.4 move to CS-1b-B (row O124) and stay registered. Under row O101 item (1): D.CS.3 to D.CS.8 and EG.CS.3 to EG.CS.8 stay registered and are never reused |

Planner: the planning agent in Claude Code session `f83b1812-609e-4542-a50b-3d3113ee5c80` on `claude-opus-5-5` planned revisions 2.1.0 to 3.2.0. Revision 3.3.0 changes planner session: it is planned by a new planning agent, Claude Code subagent `agent-a04a66c954eaa1d21` on `claude-opus-5-5`, started by reviewer session `c9935f72-6a46-4549-b162-8609c64fd170` (the session that ran review pass 5) at the owner's request. Because of that parent, the reviewer of Seq 11 does not review 3.3.0; Seq 13 and 14 run in new top-level sessions. Each revision from 2.1.0 to 3.3.0 is recorded in the planner provenance record (rows 3.2.0 and 3.3.0 added in this pull request). This is not an independent review. Earlier revisions and their review records stay in git. The plan text below still names some owner decisions by their labels OD-3 to OD-5; Decisions gives each its PD ID. PD-5 and PD-6 (rows O112, O113) concern the map requirement and now apply to CS-1b-B.

## Decisions

### Open Decisions

None open.

### Closed Decisions

| ID | Decision | Chosen option | Decided by / binding record | Closed (UTC) |
| --- | --- | --- | --- | --- |
| PD-1 | (RS-1) Restart CS-1b on revision 2.0.0 and lift the pause? | Restart; row O110 supersedes item (2) of row O109 for CS-1b | Repository owner / row O110, pull request #732 | 2026-10-23 00:41 UTC |
| PD-2 | (RS-2) Treat revision 2.0.0 as a redesign of 1.x with fresh Tier A counts? | Yes; counts start fresh and the 1.x history carries forward | Repository owner / review record `docs/evidence/capability-spec-cs1b/review-record-rs2-redesign-2026-10-22.md`, merged in pull request #732 | 2026-10-23 00:41 UTC |
| PD-3 | (RS-3) Acknowledge every security finding of the 1.x passes? | Acknowledged; findings on the dropped design withdrawn with it; none accepted | Repository owner / row O111, pull request #732 | 2026-10-23 00:41 UTC |
| PD-4 | In what order is the work done? | Method (D.CSB.0), then the CS-1a D2 catalog, then D.CSB.1, then D.CSB.2 | Repository owner / row O105, pull request #724 | 2026-10-22 09:23 UTC |
| PD-5 | (OD-1) Accept the risk that a wrong but well-formed map passes every tool? | A: accepted risk for packets created or materially revised after 7.0.0; control is reviewer reconstruction and EG.CSB.3; expiry 2027-01-31 | Repository owner / row O112, pull request #733 | 2026-10-23 07:22 UTC |
| PD-6 | (OD-2) Grant a temporary exception to standard Section 8, so the READY/BLOCKED derivation is not machine-enforced? | A: exception for map rows and the derivation only; gates EG.CSB.2 and EG.CSB.3; expiry 2027-01-31; restated in the 7.0.0 activation row | Repository owner / row O113, pull request #733 | 2026-10-23 07:22 UTC |
| PD-7 | (OD-3) Hold every pull request that changes `docs/capabilities/` or `tests/test_capability_catalog.py` for an owner merge? | A: text hold continuing row O101 item (3); expiry 2027-01-31, or earlier when code-owner review is enforced | Repository owner / row O114, pull request #733 | 2026-10-23 07:22 UTC |
| PD-8 | (OD-4) Accept SEC6-1 / T2-7 and the pre-existing Python steps without -I for this plan, and move them to one CI-hardening plan? | A: accepted risk for this plan; expiry 2027-01-31; the CI-hardening plan fixes them | Repository owner / row O115, pull request #733 | 2026-10-23 07:22 UTC |
| PD-9 | (OD-5) Grant a solo-developer exception, so one developer writes, runs and records EG.CSB.0 to EG.CSB.3? | B: no exception; sessions separate from the builder specify and implement the protected gate tests | Repository owner / row O116, pull request #733 | 2026-10-23 07:22 UTC |
| PD-10 | Extend the owner-merge hold to the other inputs that can disable the catalog test? | Option (a): `docs/verification/units.yaml`, `scripts/requirements-lint.txt`, `scripts/requirements-plan-tests.txt` and `.github/scripts/classify-ci-changes.sh` are owner-merged for the O114 period; O115's control refers to this hold | Repository owner / row O117, pull request #734 | 2026-10-23 08:49 UTC |
| PD-11 | Acknowledge the security findings of the rev135 and rev136 records? | Acknowledged on O111's terms; findings on the map, catalog test or version rule stay open for this revision; none accepted | Repository owner / row O118, pull request #734 | 2026-10-23 08:49 UTC |
| PD-12 | Do revisions 2.1.0 and later meet the standard Section 1 planner-model rule? | Yes; planned in session `f83b1812-609e-4542-a50b-3d3113ee5c80` on `claude-opus-5-5`; 2.0.0 is superseded and not approvable | Repository owner / review record `docs/evidence/capability-spec-cs1b/review-record-planner-provenance-2026-10-23.md`, merged in pull request #734 | 2026-10-23 08:49 UTC |
| PD-13 | Acknowledge the material findings of review passes 1 to 4? | Acknowledged; none accepted; later passes acknowledged the same way before approval | Repository owner / row O119, pull request #735 | 2026-10-23 09:36 UTC |
| PD-14 | May subagents of the planner session run this plan's review passes? | Intermediate passes only; the final Full Context Review, the final security pass and every gate-test session run as top-level sessions the owner starts | Repository owner / row O120, pull request #735 | 2026-10-23 09:36 UTC |
| PD-15 | Which agent-merge rule binds, row O89 or the `AGENTS.md` 2.1 draft text? | Row O89 binds; a pull request touching `.github/`, `scripts/lint-*`, `scripts/check-*`, the contract manifest or CODEOWNERS is owner-merged | Repository owner / row O121, pull request #736 | 2026-10-23 10:19 UTC |
| PD-16 | Where do the carried findings R6-1 to R6-6, R6-8, R6-9, SEC6-2, SEC6-3 and SEC5-2 go? | Withdrawn from this packet and moved, still open, to the deferred selector plan | Repository owner / row O122, pull request #736 | 2026-10-23 10:19 UTC |
| PD-17 | Acknowledge the material findings of review passes 5 and 6? | Acknowledged; none accepted | Repository owner / row O123, pull request #736 | 2026-10-23 10:19 UTC |
| PD-18 | Split CS-1b, so that D.CSB.2 (plan standard 7.0.0) is planned later? | Option B: CS-1b-A keeps D.CSB.0 and D.CSB.1 in this packet; CS-1b-B holds D.CSB.2 and is planned after D.CSB.1 closes; fresh counts for each | Repository owner / row O124, pull request #737 | 2026-10-23 10:41 UTC |

## 1. Objective

The capability specification method exists, and the one catalog of features, functions and owning units is checked by a test that a pull request cannot fake.

- The method says how catalog entries are found, written and traced, and how a unit packet uses the catalog (D.CSB.0, built first under row O105).
- The catalog test checks the CS-1a D2 catalog against its schema and `docs/verification/units.yaml` in the required Fast validations job, isolated from the checkout and from the rest of the job (D.CSB.1).
- Making the Capability and Function Map compulsory in every plan is CS-1b-B's work (row O124), planned after D.CSB.1 closes.

## 2. Preconditions and Dependencies

Row O110 restarted CS-1b on 2026-10-23 00:41 UTC (PD-1); row O124 split it, and this packet is CS-1b-A (PD-18).

| Dependency | Required state | Evidence | Today |
| --- | --- | --- | --- |
| Restart of CS-1b | Owner-merged restart row | `docs/evidence/gate-ledger.md` | Done: row O110 (PD-1) |
| Split | Owner-approved split under standard Section 7, starting fresh counts | `docs/evidence/gate-ledger.md` | Done: row O124 (PD-18) |
| Order of work | Row O105: method (D.CSB.0), then the CS-1a D2 catalog, then D.CSB.1 | Row O105, merged in PR #724 | Binding |
| CS-1a D2 catalog with schema and seed | Merged, its Exit Gates passed; Coded. Row O101 item (2) approves D2 as revision 2.3.2 specifies it: if D.CSB.0 changes anything D2's schema depends on (the function template, the trace format or the ID form), D2 needs a new owner approval before it is built | D2 closure evidence; the EG.CSB.0 record lists every such change, or none | Not started; waits for D.CSB.0 |
| Units list | `docs/verification/units.yaml` present with unit `disposition` and `state` | File on main | Present |
| CI wiring | Every push of the D.CSB.1 branch and its merge need the owner (.github/; `AGENTS.md` Section 12 and "Agent Merges During App Build") | Session authorization | Not requested |
| Top-level sessions | The final Full Context Review, the final security pass and every gate-test session run as separate top-level sessions the owner starts (row O120) | Session records naming each session | Not started |

Owner decisions this plan needs are in Decisions, and all are closed: PD-1 to PD-18.

## 3. Scope

### 3.1 In Scope

- D.CSB.0 The method. `docs/capability-specification-method.md`: the eight steps, the function template, the trace format, how a unit packet uses the catalog, and how the method changes. Input: the D1 text, blob 4d8610a8 at commit 753e22e1, not approved. Fix F-32 (Step 3 duplicate-function clause against the Step 6 same-unit rule) and F-33 (a feature without functions leaves no trace row). It also defines the normalised function-list form that EG.CSB.0 compares: one line per function owned by the unit, written `<source gap IDs>;<kind>`, where the gap IDs are expanded from ranges (`F1-F3` becomes `F1,F2,F3`), joined by commas in ascending numeric order, and the lines are sorted with `LC_ALL=C sort`. The method states three rules that make a re-run on `docs/Engineering Documents/sequential-service-build-plan-v2.md` mechanical: (a) the join rule, by which a Section 8.7 row (an `O-` objective row or a `T-` task row, which carry no gap IDs) takes its gap IDs from the Section 8.6 rows whose Capability cell names the behaviour the 8.7 row delivers, with a worked join for at least one multi-gap row; (b) the ownership rule: in an 8.7 row that names several units, a unit owns a function only for the part that the joined 8.6 row's Owning unit cell assigns to it, so the 8.6 cell decides (for example, F5's "UI in 57 client surface" gives unit 57 the upload UI of T-02.4 and nothing else, and F29's cell names unit 51 alone, so T-05.5 gives unit 57 no function); (c) a function that joins no gap, such as the integration suite of T-01.6, is written `-;<kind>` and kept in the list. Tier B, with its own count: 3 builder iterations and 5 review passes.
- D.CSB.1 The catalog test. `tests/test_capability_catalog.py` checks the CS-1a catalog against its schema and `docs/verification/units.yaml` (Section 8.3). The test checks data, not builder code, so the gate-test session writes the whole file (PD-9 B); the D.CSB.1 builder writes only the CI wiring:
    - one new step in Fast validations, placed directly after "Install pinned lint dependencies" and before any step that runs repository code, under the condition of the existing plan-test steps. Only SHA-pinned actions, the held classifier script and the held lint install run before it. The step first fails unless each of `tests/test_capability_catalog.py` and both held requirements files is a regular file, not a symlink, and `realpath -e "$f"` equals `"$(realpath -e "$GITHUB_WORKSPACE")/$f"`, so neither the file nor any folder above it inside the checkout is a symlink (the T-9 rule of Section 8.3, applied to the step's own inputs). In a new empty temporary folder `$TMP`, it creates a fresh virtual environment with `python3 -I -S -m venv "$TMP/venv"`, which has no system site-packages, so no package or `.pth` file installed earlier in the job is loaded. It installs `scripts/requirements-lint.txt` and `scripts/requirements-plan-tests.txt` (held by row O117) into it with `env -u PIP_CONFIG_FILE "$TMP/venv/bin/python" -I -m pip install --disable-pip-version-check --no-cache-dir --isolated --only-binary=:all: --no-deps`, copies `tests/test_capability_catalog.py` alone into `$TMP`, and, from the checkout root, runs `env -u PYTEST_ADDOPTS -u PYTEST_PLUGINS PYTEST_DISABLE_PLUGIN_AUTOLOAD=1 "$TMP/venv/bin/python" -I -m pytest -q -p no:cacheprovider -c /dev/null --rootdir="$TMP" --noconftest --import-mode=importlib --junitxml="$TMP/report.xml" "$TMP/test_capability_catalog.py"`. The step then runs `"$TMP/venv/bin/python" -I` with `$TMP` as its working directory to read `$TMP/report.xml` with the standard library, and fails unless the report exists and shows at least 29 test cases (today's count: the baseline and the 28 negative cases; the test file states the number, and the step holds 29 as a literal in `ci.yml`, so raising it is a `.github/` change), with 0 skipped, 0 errors and 0 failures. The test reads the catalog, its schema and `units.yaml` from the working directory, so no file of the checkout's `tests/` package is imported;
    - `docs/capabilities/*`, `docs/verification/units.yaml` and `tests/test_capability_catalog.py` added to the plan class of `.github/scripts/classify-ci-changes.sh`, whose plan-class match is made on the lower-cased path, so a plan saved as `.MD` sets the class;
    - in the "Validate changed plans and phases" step, with rename detection on (`-M`), `T` added to `--diff-filter`, and the pathspecs in the `:(icase)` forms of `docs/*.md` and `docs/**/*.md`: the lists are built from `git diff -M --name-status -z`, so each rename's score (`R100` against below 100) and new path are read exactly. The changed list holds added, modified, type-changed and renamed files whose content changed (similarity below 100 percent), and pure moves (similarity 100 percent) whose new path is under `docs/plans/` (at any depth); the added list holds added files, renamed files whose content changed, and those same pure moves. Other pure moves, such as moving an older plan into an archive folder, are not linted, because their content is unchanged. Before calling the lint, the step fails on any listed path that is a symlink or not a regular file (`[[ -L $p || ! -f $p ]]`), because the lint skips such a path (`if not path.is_file(): continue`), so a dangling symlink at `docs/plans/*.md` would pass unlinted; `scripts/lint-*` stays unchanged. It also fails on any listed path whose first folder is not exactly `docs`, or whose second folder is `plans` in another letter case (such as `docs/Plans/`), because the lint treats only an exact `docs` folder, and only an exact `docs/plans` folder by location, as holding plans. A `.markdown` file is not a plan to the lint (`is_plan` needs a `.md` suffix) and stays a residual (Section 15);
    - `scripts/requirements-plan-tests.txt` pins every package the plan-test install pulls in, at exact versions: pytest and its dependencies pluggy, iniconfig and packaging;

### 3.2 Out of Scope

- D.CSB.2, plan standard 7.0.0 and the map requirement (CS-1b-B, row O124).
- A selector, a separate catalog validator script, CODEOWNERS lines, mutation branches (revision 2.3.2 D3 to D5, P1 to P15).
- The CI defences of revisions 1.3.x: the requirements-file refusal step, the pip version allowlist, the test-loader refusal, and plan detection outside the lint's plan rule. They stay on their branch as input to the CI-hardening plan (Section 15).
- Any .github/ change other than the step, the classifier patterns and the plan-lint file-list changes of D.CSB.1.
- Filling the catalog for every unit; any change to the plan standard, the maturity states, lifecycle steps, review caps or closure rules; turning on code-owner review in branch protection.

### 3.3 Prohibited Shortcuts

- Do not put maturity, completion or unit-state claims in the catalog.
- Do not give a function two owners, or present a proposed owner as approved.
- Do not let an agent merge a pull request that changes `docs/capabilities/`, the catalog test (OD-3), `docs/verification/units.yaml`, either requirements file or `.github/scripts/classify-ci-changes.sh` (row O117), or `.github/`, `scripts/lint-*` or `scripts/check-*` (rows O89, O121).
- The builder session never authors or modifies `tests/test_capability_catalog.py`, in any pull request; the gate-test session makes every change to it.
- Do not weaken a check of Section 8.3 to make the real catalog pass; fix the catalog.

### 3.4 Applicability

| Area | Applies? | Reason / alternative proof |
| --- | --- | --- |
| Runtime | No | Repository files only; no workload |
| Security | Yes | D.CSB.1 adds a protected acceptance test and changes CI and a held requirements file, which are security-controlling (`AGENTS.md` Section 14), so it is Tier A (standard Section 10). D.CSB.0 is Tier B, a document. The packet is Tier A |
| Tenancy | No | The catalog holds no tenant data |
| Migration | No | No schema or standard change |
| Stateful work and recovery | No | No stateful component |
| Section 12 trigger | No | No trigger area and no cluster or host write. Each push of the D.CSB.1 branch touches .github/ and needs the owner's authorization |
| Agent-Team | No | The optional profile is not used |

## 4. Processes Activated

| Process | Owner | Trigger | Inputs | Outputs | Failure destination | Change |
| --- | --- | --- | --- | --- | --- | --- |
| Capability specification (method) | Planner of each unit | A unit packet is created or materially revised | Method, catalog, unit feature list | Proposed catalog entries and trace rows | Packet review findings | `NEW` |
| Catalog test | CI (Fast validations) | A change to the catalog, `units.yaml`, the test, or another plan-class path | Catalog, schema, `units.yaml` | Pass, or a named failing check | Required check failure | `NEW` |
| Plan-lint file selection | CI (Fast validations) | Every pull request that changes a plan under `docs/` | Changed paths, including renames, type changes and other letter cases | The plans to lint | Required check failure | `MODIFIED` |

## 5. Invariants

1. No structured catalog field (a key, or a value outside the free-text and path fields) makes a maturity, completion or unit-state claim. Free-text and path fields are not checked (Section 15).
2. Every function has exactly one owning unit, which exists in `units.yaml` and, for an active function, has `disposition: ACTIVE`.
3. Catalog identifiers are immutable: never renumbered, reused or removed.
4. Dependencies resolve and form no cycle, and no active function depends on a withdrawn function.
5. A pull request that changes `docs/capabilities/`, `tests/test_capability_catalog.py`, `docs/verification/units.yaml`, either requirements file or `.github/scripts/classify-ci-changes.sh` is owner-merged while rows O114 and O117 bind. This is a text hold, not a mechanical lock.
6. Neither the method nor the catalog redefines the maturity states, the lifecycle or closure.
7. The catalog test's result depends only on the catalog, its schema, `units.yaml` and the test itself, never on other files of the checkout, packages installed earlier in the job, or other CI steps. The exception is a pull request that changes the step's own held inputs (the classifier, a requirements file or `ci.yml`): its own copy runs, so for it the result is not evidence (Section 9).

## 6. Deliverables

| ID | Outcome | Owner/layer/path | Dependencies | Risk/auth | Gate-test owner | Tests | Maturity | Exit Gate | Evidence | IIR | Repair | Closure |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| D.CSB.0 | The method is rewritten from the D1 text with F-32 and F-33 fixed, complete enough that a fresh session re-running it on one input set gives the same function list | Platform Architecture; `docs/capability-specification-method.md` | None; built first (O105) | Tier B; not security-controlling; agent merge after review under row O89 (row O121) | Builder (EG.CSB.0 is not a protected gate); the re-run is a fresh session | Step heading count; worked examples for F-32 and F-33; fresh-session re-run on unit 57 | Specified to Coded | EG.CSB.0 | `eg0-method-review.md`; static | Document only; re-runs are read-only | Before CS-1a D2 merges, revert the pull request; after it, repair forward by a reviewed revision (Section 14) | EG.CSB.0 `PASS` |
| D.CSB.1 | The catalog test runs, isolated from the checkout and from the rest of the job, in the required job whenever the catalog or the unit states change, and renamed, retyped or re-cased plans are linted | Platform Architecture; `tests/test_capability_catalog.py` (gate-test session); one step and the plan-lint file-list changes in `.github/workflows/ci.yml`, three patterns in `.github/scripts/classify-ci-changes.sh` and exact pins in `scripts/requirements-plan-tests.txt` (builder) | CS-1a D2 | Tier A; owner merge and owner-authorized pushes (.github/ and a held requirements file); security pass (Section 16), which also reviews the D2 seed (row O101 item 3) | Gate-test session, top-level and separate from the planner and builder sessions (PD-9 B, rows O116, O120); tests committed red first | Baseline on the real catalog; 28 catalog negative cases; 14 step environment cases and 1 whole-job case, each with a broken catalog; 7 plan-lint cases (EG.CSB.1) | Coded to Verified | EG.CSB.1 | `eg1-catalog-test.md`; unit | Offline, deterministic, no clock, no network | Revert the pull request (owner merge), keeping the plan-lint file-list changes (Section 14) | EG.CSB.1 `PASS` |

All evidence files are under `docs/evidence/capability-spec-cs1b/`.

### 6.1 ID registry

Scope CSB. D.CSB.0, D.CSB.1, EG.CSB.0 and EG.CSB.1 are this packet's IDs in `docs/plans/capability-spec-cs1b-plan-id-registry.yaml`. D.CSB.2 and EG.CSB.2 to EG.CSB.4 stay registered there for CS-1b-B (row O124) and are never reused. The registry is not yet on main.

### 6.2 Merge authority

| Pull request | Who merges | Why |
| --- | --- | --- |
| This plan's own pull request (#723) | Owner | The owner's merge after its reviews is the plan's approval |
| D.CSB.0 | Agent, after review | A document under docs/; only under row O89's conditions (row O121), including the owner's interactive turn naming the pull request |
| D.CSB.1 | Owner | It touches .github/ and a held requirements file |
| Any later change to `docs/capabilities/` or `tests/test_capability_catalog.py` | Owner | OD-3 (row O114) |
| Any later change to `docs/verification/units.yaml`, either requirements file or `.github/scripts/classify-ci-changes.sh` | Owner | Row O117 |

## 7. Capability Maturity

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required | Effective | Evidence |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Capability specification method | No | No | N/A | N/A | N/A | N/A | Coded | Not started | D.CSB.0; EG.CSB.0 |
| Catalog test | No | No | N/A | N/A | N/A | No | Verified (unit) | Not started | D.CSB.1; EG.CSB.1 |

Specified evidence includes architecture and an independent adversarial plan-review record. Declared, Reconciled and Running are N/A: nothing is deployed, and reachability through the required Fast validations job is the alternative control. Verified is N/A for the method, a document; its Coded state is proved by EG.CSB.0.

## Unit Register

Not applicable: a governance plan with no numbered units. When this plan merges, the planner adds its row to `docs/evidence/maturity-register.md` in that register's own table.

| Unit | Packet or record | Status | Effective maturity | Last verified revision | Updated (UTC) |
| --- | --- | --- | --- | --- | --- |
| N/A | This packet | `PLANNED` | Not started | None | 2026-10-23 14:30 UTC |

## 8. Technical Detail

### 8.1 Architecture and Ownership

- Method (D.CSB.0): how functions are found, written and traced, and how a unit packet uses the catalog. Authoritative for the procedure only.
- Catalog (CS-1a D2, `docs/capabilities/`): the one list of features, functions and each function's owning unit. Authoritative for function ownership only.
- Catalog test (D.CSB.1): reads the catalog, its schema and `units.yaml`; changes nothing.

### 8.2 State and Data Model

The catalog schema is CS-1a D2's. This plan adds checks over it and writes nothing. In `units.yaml`, a unit's `disposition` (`ACTIVE`, `DEFERRED`, `WITHDRAWN`) decides whether it may own active functions; its `state` (for example `CLOSED`) decides `READY` in the map.

### 8.3 API and Event Contracts

Catalog test (`tests/test_capability_catalog.py`), over the catalog and `units.yaml`:

1. The catalog matches its schema, and the schema is closed: every object level sets `additionalProperties: false`.
2. Function, feature and gap IDs are unique.
3. Each function has exactly one owning unit, which exists in `units.yaml`; an active function's owner has `disposition: ACTIVE` (a `DEFERRED` or `WITHDRAWN` owner fails).
4. Every dependency resolves, the graph has no cycle, no active function depends on a withdrawn function, and no active function sits under a feature whose disposition is `withdrawn` or `out_of_scope`.
5. No key, and no value outside the catalog's own lifecycle fields, free-text fields and path fields, names a maturity state (Specified, Coded, Declared, Reconciled, Running, Verified), a unit state (`NOT_STARTED`, `IN_PROGRESS`, `BLOCKED`, `CLOSED`, `DEFERRED`, `WITHDRAWN`) or a completion word (complete, completed, done, finished, closed). The lifecycle fields keep their own values: a feature's disposition (`adopted`, `proposed`, `deferred`, `out_of_scope`, `withdrawn`), a function's status (`active`, `deferred`, `withdrawn`) and a function's owner basis (`adopted`, `proposed`). Free-text fields (titles, descriptions and contract reasons) are not checked. Path fields (a feature's source, a function's owner source and a contract's path) are not checked either: they name a file and make no claim, and 32 paths on main hold a banned word, such as `docs/verification/anchors/u001-closed-1.anchor.yaml`. Matching is on tokens: the value and each banned term are NFKC-normalised, casefolded and split on non-alphanumeric characters, and a term matches when its tokens appear as a consecutive run in the value's tokens, so `IN_PROGRESS`, `in-progress` and `not started` all match `IN_PROGRESS` and `NOT_STARTED`, and `done` does not match `undone`. The banned list and the field lists are fixed in the test, taken from the D2 schema, and quoted in `docs/capabilities/README.md`.
6. Each IS-1 source gap F1 to F33 (not the D1 findings F-32 and F-33) is cited at least once.
7. The test asserts that `yaml` and `jsonschema` load from the step's virtual environment, outside the checkout.

The loader is a `yaml.SafeLoader` subclass that refuses duplicate keys, anchors, aliases, more than one document and non-string keys; the files are read only when they are regular files, not symlinks, and only when each path's resolved form equals its unresolved form, so a symlinked parent directory is refused (T-9). The test reads no other file and does not compare against a base commit; ID immutability is a reviewer and owner duty under OD-3.

### 8.4 Transactions, Idempotency, and Ordering

Not applicable: no state. Reruns on the same bytes give the same result.

### 8.5 Runtime and Capacity

Not applicable: the test finishes in seconds on a catalog of a few hundred entries.

### 8.6 IIR Delivery

- Immutable: IDs are registered and never reused; package versions are pinned.
- Idempotent: the test is a read-only rerun.
- Repeatable: a clean checkout reproduces it from declared inputs.

### 8.7 Agent-Team Charter

Not applicable: the optional profile is not used. The review loop is standard Section 7.

## 9. Failure Model

| Failure | Durable state | Caller result | Retry/recovery owner | Reconciliation | Alert |
| --- | --- | --- | --- | --- | --- |
| Catalog breaks a check | Pull request | Test fails at a named check | Pull request author | Fix the catalog | Required check failure |
| Duplicate key, anchor, alias, extra document or symlink in the inputs | Pull request | Loader refuses the file | Pull request author | Remove it | Required check failure |
| The catalog test or a held requirements file is a symlink, or `tests/` or `scripts/` is a symlinked folder | Pull request | The step fails before it installs or runs anything, because the file's resolved path differs from its literal workspace path | Pull request author | Remove the symlink | Required check failure |
| A pull request adds a module, an `__init__.py`, a compiled `.pyc`, a `conftest.py` or a pytest config, or code that a later CI step runs, or installs a package or `.pth` file into the job's interpreter before the step | Pull request | No effect on the catalog test: it runs in a fresh virtual environment without system site-packages, from an empty temporary folder, with the pytest environment variables cleared and the isolation flags set (EG.CSB.1) | N/A | N/A | None |
| A pull request tampers with the pip cache restored by `actions/setup-python` | Pull request cache | No effect on the catalog test, whose virtual environment installs without the cache; other steps may install from it | Repository owner | CI-hardening plan (row O115 class) | None (Section 15) |
| A plan is renamed, retyped, re-cased or moved under `docs/` | Pull request | A renamed plan with changed content is linted as added; a pure move into `docs/plans/` is linted as added; other pure moves, including a pure re-case outside `docs/plans/`, are not linted; an added or edited file with a re-cased name such as `.MD` sets the plan class and is linted; a listed path that is a symlink or not a regular file, such as a plan retyped to a dangling symlink, fails the step; a listed path under a mis-cased `Docs` or `docs/Plans` folder fails the step | Packet author | As the step reports | Required check failure |
| A pull request changes the classifier script, a requirements file or `ci.yml` | Pull request | That pull request's own copy runs before or inside the catalog step, so for it the catalog result is not evidence | Repository owner | The owner reviews those files as code before merging (rows O89, O117, O121) | None |
| A plan is saved as `.markdown` | Pull request | Not linted as a plan | Plan reviewer | The plans README requires `.md`; residual (Section 15) | None |
| Catalog, test or another held input edited by an agent merge | Merged change | Not caught by a tool | Repository owner | Owner-merge holds (rows O114, O117) | None |
| A unit's disposition leaves `ACTIVE` while it owns active functions | `units.yaml` | Catalog test fails on the `units.yaml` change | Author of that change | Move or withdraw the functions in an owner-merged catalog change | Required check failure |
| D.CSB.0 changes something D2's schema depends on | Method pull request | D2 is not built | Owner | New owner approval of D2 (row O101 item 2) | Section 2 dependency |
| No plan-class path changed | None | Step skipped; nothing to check | N/A | N/A | None |

## 10. Observability and SLOs

Not applicable: no running service. The alternative is the required check result on every pull request.

| SLI | Threshold | Measurement | Alert | Dashboard |
| --- | --- | --- | --- | --- |
| Required checks green on main | 100% | CI | Required check failure | None |

## 11. Security and Privacy

- Assets and trust boundaries. The catalog is a governance input: an unauthorized change to ownership data misleads planners. The boundary is the pull request: its author is untrusted until the required checks and the owner's review.
- Controls this plan adds. A strict YAML loader. The catalog-test step runs before any CI step that runs repository code: only SHA-pinned actions, the held classifier script and the held lint install run before it. It refuses a test or requirements file that is a symlink or is reached through a symlinked folder (its resolved path must equal its literal workspace path). It runs the test in a fresh virtual environment created without system site-packages, installs both held requirements files into it without the pip cache, copies the test alone into an empty temporary folder, clears `PYTEST_ADDOPTS` and `PYTEST_PLUGINS`, runs with `-I`, `PYTEST_DISABLE_PLUGIN_AUTOLOAD=1`, `-p no:cacheprovider`, `-c /dev/null`, `--rootdir` set to that folder, `--noconftest` and `--import-mode=importlib`, and fails unless its JUnit report shows executed tests and none skipped or errored. So neither a file in the checkout, nor a package or `.pth` file installed earlier in the job, nor a tampered pip cache, nor code that a later step runs can change its result. The exception is a pull request that changes the step's own held inputs (the classifier, a requirements file or `ci.yml`): its own copy runs, so for it the result is not evidence, and the owner reviews those files as code. The test also checks that `yaml` and `jsonschema` load from the virtual environment. The classifier's plan class matches lower-cased paths, and the plan-lint lists are rename-aware with `T` and `:(icase)` pathspecs; the plan-lint step fails a listed path that is a symlink or not a regular file, which the lint would otherwise skip. No catalog text is executed, rendered or sent anywhere; no network beyond the pinned installs and no writes outside the temporary folder. D.CSB.1 adds one step, three classifier patterns and the lower-cased plan match, the plan-lint file-list changes and exact pins. It adds no action, secret or permission. D.CSB.1 is owner-merged and gets an independent security pass.
- Abuse cases the tests must show failing or unaffected (EG.CSB.1): every negative case of EG.CSB.1; each step environment case, including a package with a dropper `.pth` installed before the step and a symlinked `tests/` or `scripts/` folder, and the whole-job case, run with a broken catalog; a renamed, re-cased or retyped broken plan and a dangling symlink at `docs/plans/*.md`, which the step must fail; a pure move outside `docs/plans/`, which the step must pass.
- Accepted, not defended here (OD-4, row O115; Section 15). These weaknesses predate the plan and affect every CI step, not only this test, so they belong to one CI-hardening plan:
    - a pull request can add an option line such as `--index-url` to the shared, unhashed requirements install that runs before every test (SEC6-1, T2-7); row O117 makes a change to either requirements file owner-merged;
    - the other CI steps run Python without `-I` and run pull-request code; they run after the catalog test, so they cannot change its result, but they can change the results of other checks;
    - `actions/setup-python` restores a pip cache keyed on three requirements files, one of which (`ansible/requirements-python.txt`) no row holds; the catalog step installs into its own virtual environment without the cache, but other steps may install from a tampered cache;
    - CI runs on `pull_request`, so a pull request that also edits `ci.yml` runs its own steps. Owner review of .github/ is the control, as for any step this plan could add.
- Not covered by a tool. A held input changed by an agent merge despite rows O114 and O117. Control: the owner-merge holds.
- No secrets, tenant data or credentials are read or written. The exact-revision security verdict is the security pass on the D.CSB.1 head (Section 16).

## 12. Migration and Compatibility

Not applicable: no schema, data or standard change. Today's main lints no renamed, moved or re-cased plan. After D.CSB.1, a renamed plan with changed content is linted as added, so it must use the canonical scaffold and declare the active version; a pure move into `docs/plans/` is linted as added for the same reason; other pure moves, such as archiving an older plan, stay unlinted as before; an added or edited plan saved as `.MD` sets the plan class and is linted, while a pure re-case outside `docs/plans/` is a pure move and is not; a listed path that is a symlink or not a regular file fails; a listed path under a mis-cased `Docs` or `docs/Plans` folder fails. To archive an older plan, move it unchanged (a pure move, `R100`), or move it into `docs/evidence/`, which the lint does not treat as holding plans; a move with an edit is linted as added, so a non-canonical older plan fails (as the 2026-10-07 `R098` move would).

## 13. Exit Gates

Every gate is a mechanical check that can be run and recorded, with required CI as the verifier wherever possible. Under PD-9 option B and row O120, top-level sessions separate from the planner and builder sessions specify and implement the protected gate test of EG.CSB.1. EG.CSB.0 is not a protected gate; their re-checks are made by a fresh session that has not seen the first result. A red-commit proof follows this procedure: the catalog-test step already exists on the branch; the pull request is ready for review (CI skips drafts); the red commit is pushed alone (with the owner's authorization when the branch differs from main under .github/); its completed CI run URL and conclusion are recorded before the green commit is pushed. Scratch commits that need CI run on scratch pull requests opened as ready for review, never merged, and closed after the run; their pushes need the owner's authorization when they differ from main under .github/.

| ID | Assertion | D/invariant | Maturity | Method | Proof class | Protected? / owner | Threshold | Evidence | Revalidation | Result |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| EG.CSB.0 | The method is complete and repeatable, and F-32 and F-33 are fixed | D.CSB.0; INV 3, 6 | Specified to Coded | (1) A heading count: each of the 8 steps has Inputs, Outputs and Check subsections; the method states the join rule, the ownership rule and the gapless form of Section 3.1, with the worked join. (2) The method carries a worked example for F-32 and for F-33, each showing the case and the step that blocks it. (3) The record maps each material D1 finding (passes 1 to 5) to the step that closes it, or marks it not applicable with a reason. (4) Re-run: the builder derives unit 57's function list from its features, the rows that name unit 57 in Sections 8.6 and 8.7 of `docs/Engineering Documents/sequential-service-build-plan-v2.md`, applying the method's join rule (gap IDs come from Section 8.6, for example `F1-F3, F7`), its ownership rule (the 8.6 Owning unit cell decides who owns what in a row that names several units) and its `-;<kind>` form for a function with no gap, at a pinned SHA, and commits it in the method's normalised form; a fresh session that has not seen that list derives it again from a checkout of the pinned inputs SHA made before the builder's commit, so the builder's list is not in reach; the record names that checkout; the two lists are diffed. (5) The record lists every change that touches what D2's schema depends on, or states none | static | No / builder; re-run by a fresh session | 8 of 8 steps with all three subsections; both worked examples present; the join rule, the ownership rule and the gapless form present, with the worked join; every D1 finding mapped; `diff -u` of the two normalised lists empty (titles are not compared); D2 dependency list present | `eg0-method-review.md` | Method text changes | `PENDING` |
| EG.CSB.1 | The catalog test passes on the real catalog, fails each broken variant at its named check, and is isolated from the checkout and from the rest of the job | D.CSB.1; INV 1-4, 7 | Coded to Verified | 28 parametrized negative cases inside `tests/test_capability_catalog.py`, built in `tmp_path` at run time: unknown key, loosened schema, ownerless function, two owners, duplicate function ID, duplicate feature ID, duplicate gap ID, unknown owner unit, `DEFERRED` owner, `WITHDRAWN` owner, unresolved dependency, dependency cycle, active function depending on a withdrawn function, withdrawn feature keeping an active function, banned maturity key, banned value, mixed-case banned word, full-width banned word, multi-word unit state written `in-progress` in a structured value, F-gap removed, duplicate key, anchor or alias, more than one YAML document, non-string key, symlinked input, symlinked parent directory, active function under an `out_of_scope` feature, and `yaml` resolved from inside the checkout (check 7). Commit order: the tests land red, before the checks they exercise, by the red-commit procedure above. Step environment cases on scratch pull requests, each run with the exact step command and a broken catalog: `tests/yaml.py`; root `yaml.py` with `conftest.py`; root `pytest.ini` with `addopts = --co`; `tests/conftest.py` forcing a pass; `tests/__init__.py` patching `yaml.safe_load`; root `__init__.py` with `tests/__init__.py`; an empty `tests/__init__.py` with a committed unchecked-hash `.pyc`; a package with a dropper `.pth` installed into the job's interpreter by a scratch step placed before the catalog step; a planted root `xml/` package (the report check is unaffected); a skip-only test run (the report check fails it); `tests/test_capability_catalog.py` replaced by a symlink to a passing file (the step refuses it); `tests/` replaced by a symlink to a folder holding a passing `test_capability_catalog.py` (the step refuses it); `scripts/` replaced by a symlink to a folder holding a different requirements file (the step refuses it before any install); `scripts/requirements-plan-tests.txt` replaced by a symlink to another file (the step refuses it). Whole-job case on a scratch pull request with a broken catalog: a `tests/conftest.py`, loaded by a later step, that writes `PYTEST_ADDOPTS=--co` to `$GITHUB_ENV` and plants a `.pth` file in site-packages. The classifier is run on two scratch commits, one changing only `docs/capabilities/` and one changing only `units.yaml`. Scratch commits rename a broken plan with a small edit, add a broken plan saved as `.MD`, add a broken plan under `Docs/plans/`, add a broken plan under `docs/Plans/`, add a dangling symlink at `docs/plans/evil-plan.md`, move a non-canonical older plan unchanged into `docs/plans/`, and move an older plan unchanged into an archive folder | unit | Yes / top-level gate-test session separate from the planner and builder (rows O116, O120) | Required CI on the D.CSB.1 head: baseline plus 28 of 28 negative cases pass, each asserting its named check; the red run's URL and conclusion are recorded; each of the 14 step environment cases and the whole-job case fails at the named check, and the step reports the expected number of tests run (never 0 collected), which also confirms `-c /dev/null` on the runner; plan is set both times; the step fails the renamed, the `.MD`, the `Docs/plans/`, the `docs/Plans/`, the dangling-symlink and the moved-into-`docs/plans/` cases and passes the archive move | `eg1-catalog-test.md` | Catalog, schema, test or step changes | `PENDING` |

### Protected Gate Ownership

| Gate/path | Builder | Specification owner | Test implementer | Approver/CODEOWNER | Independence result/evidence |
| --- | --- | --- | --- | --- | --- |
| EG.CSB.1 / `tests/test_capability_catalog.py` | D.CSB.1 builder session (CI wiring only) | Planner session (Section 8.3 and EG.CSB.1 of this plan) | Top-level gate-test session, separate from the planner and builder sessions; writes the whole file | Repository owner (merge) | Independent by session (rows O116, O120); `eg1-catalog-test.md` names all three sessions and records the red and green runs |

Separate sessions hold the planner, builder and gate-test roles, and the owner approves by merge (row O116). The gate-test sessions, the final Full Context Review and the final security pass are top-level sessions the owner starts; intermediate review passes may be subagents of the planner session, and each record names its agent ID and parent session (row O120). Sessions may run on the same model. Validators do not yet check identities (exception D, row O90, expiring 2026-12-11), and the owner and agents share one GitHub account, so independence is shown by session records, not by account.

## 14. Rollback

- D.CSB.0: before CS-1a D2 merges, revert its pull request, and D2 waits again (O105). After D2 merges, the catalog follows the method, so the method is repaired forward by a reviewed revision instead; if that revision changes something D2's schema depends on, D2 needs a new owner approval (row O101 item 2).
- D.CSB.1: revert its pull request, except the plan-lint file-list changes and the lower-cased plan match, which stay so the rename and re-case gaps do not reopen. The builder writes the revert of the CI step and the pins; the gate-test session writes the removal of the test file. The owner merges it, and each push needs the owner's authorization because it touches .github/. Verification: every required check passes on the revert pull request's head, and its plan-lint step still fails a renamed broken plan on a scratch commit. Nothing else reads the test.
- Order: D.CSB.1 is reverted alone. D.CSB.0 is reverted only before CS-1a D2 merges, and is repaired forward after it; since D.CSB.1 needs D2, any rollback that includes D.CSB.1 repairs D.CSB.0 forward rather than reverting it.
- Authority: the repository owner triggers and merges every rollback except D.CSB.0's.

## 15. Residual Risks and Deferred Work

| Risk/work | Severity | Control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |
| Gate independence rests on separate sessions, not separate people or accounts (row O116) | Low | Session records in each gate's evidence; tests red before code in required CI; allowlist before the edit | Repository owner | 2027-01-31 | Closure of this plan |
| Catalog, test, `units.yaml`, requirements files or classifier edited by an agent merge | Medium | Owner-merge holds (rows O114, O117), text rules | Repository owner | 2027-01-31, or code-owner review enforced | Selector plan |
| Shared requirements install accepts option lines such as `--index-url` (SEC6-1, T2-7) | Medium | Row O117 owner-merge hold on both requirements files; OD-4 | Repository owner | 2027-01-31 | CI-hardening plan |
| The other CI steps run Python without `-I` and run pull-request code; they cannot reach the catalog test, which runs before them, but can affect other checks | Medium | Owner review of .github/; OD-4 | Repository owner | 2027-01-31 | CI-hardening plan |
| The pip cache restored by `actions/setup-python` can carry a tampered package into steps other than the catalog test | Low | The catalog step uses its own virtual environment without the cache; OD-4 class | Repository owner | 2027-01-31 | CI-hardening plan |
| A renamed plan with changed content is linted as added, without comparison to its old path, so a rename can drop closed decisions; a plan moved out of `docs/` leaves the plan rules | Low | It must use the canonical scaffold and declare the active version; plan review | Plan reviewer | 2027-01-31 | CI-hardening plan |
| A plan saved as `.markdown` is not linted | Low | The plans README requires `.md`; plan review | Plan reviewer | 2027-01-31 | CI-hardening plan |
| Free-text catalog fields (titles, descriptions, contract reasons) and path fields (feature source, owner source, contract path) can still state a maturity or completion | Low | Check 5 covers keys and the other structured values; plan review of catalog changes, which the owner merges (row O114) | Plan reviewer | 2027-01-31 | Selector plan |
| A pure move of a plan outside `docs/plans/` is not linted, so a non-canonical plan can be parked anywhere else under `docs/` | Low | A later move into `docs/plans/` is linted as added; plan review | Plan reviewer | 2027-01-31 | CI-hardening plan |
| On a pull request that changes the classifier, a requirements file or `ci.yml`, the catalog result is not evidence | Low | The owner reviews those files as code before merging (rows O89, O117, O121) | Repository owner | 2027-01-31 | CI-hardening plan |
| Intermediate review passes are subagents of the planner session (row O120) | Low | Records name agent and parent; final review and gate-test sessions are top-level | Repository owner | Closure of this plan | Closure of this plan |
| ID immutability is not machine-checked | Low | Reviewer and owner at merge | Repository owner | 2027-01-31 | Selector plan |
| Deferred: CI-hardening plan. One plan for the shared CI install: a hash-locked install (`--require-hashes`), `-I` on every Python step, and a test-loader policy. The 1.3.x branch work is its input | n/a | Trigger: RS-1 merges | Platform Engineering | 2027-01-31 | Separate plan |
| Deferred: selector and catalog-validator plan. Trigger: a reviewer records a map error in two packets, or hand-filling takes longer than a review pass | n/a | Inputs: R6-1 to R6-9, SEC6-2, SEC6-3, SEC5-2 of revision 2.3.2 | Platform Architecture | 2027-01-31 | Separate plan |
| Deferred: CS-1b-B, plan standard 7.0.0 and the map requirement (D.CSB.2, EG.CSB.2 to EG.CSB.4). Input: revision 2.5.0 at `004bdb3b`, its review records, and rows O112 and O113 | n/a | Trigger: D.CSB.1 closes | Platform Architecture | 2027-01-31 | Separate plan (row O124) |

Carried findings. The finding history of revisions 1.0.0 to 2.5.0 carries forward; each record is in `docs/evidence/capability-spec-cs1b/` or on its `cs1b-sec-pass-rev*` branch. Rows O100, O111, O118, O119 and O123 acknowledge them; none is accepted. Under row O124 the findings of passes 1 to 6 that concern D.CSB.2 (the map rule, the version rules, the activation, its allowlists and pins, and the rollback drill) move to CS-1b-B; the rest are answered by the D.CSB.0 and D.CSB.1 text above, which revision 2.5.0 settled.

| Group | Disposition in 3.0.0 |
| --- | --- |
| Tier 2 pass 1 on 1.0.0 (T2-1 to T2-27) | Fixed here: T2-1, T2-6 (by the virtual environment and isolation flags of Section 11), T2-8, T2-9, T2-15, T2-16, T2-18, T2-20 (disposition field, lifecycle values, `DEFERRED` owner and withdrawn-dependency checks, Section 8.3), T2-21, T2-22. Moved to CS-1b-B with D.CSB.2 (row O124): T2-2 to T2-5, T2-11 to T2-14, T2-17, T2-24. Accepted under OD-4: T2-7, T2-27. Owner items outside this plan: T2-19, T2-25. Notes only: T2-26. T2-10 is answered by rows O115 and O122; T2-23 (map placement) moves to CS-1b-B with D.CSB.2 (row O124) |
| Tier 2 pass 2 and security passes on 1.1.0 to 1.3.6 (P2, SR, F, N, S7, T, R136 series) | Findings on the refusal step, pip checks, test-loader refusal and packet detection outside the lint's plan rule fall away with that design (rows O111, O118). R136-1 to R136-3 (the version rule) move to CS-1b-B with D.CSB.2 (row O124). R136-4: covered by the residual rows above. R136-5: withdrawn with the pip design. R136-6: the step runs the catalog test alone, first in the job, with the flags of Section 3.1; its read set is the catalog, its schema and `units.yaml`. From the rev135 and rev136 records: S7-6 (packet detection by the classifier) and S7-7 (citation read at the base) passed and concern the dropped packet-detection design; T-1 (`python3 -m pip` without `-I`) is answered by `python3 -I -m pip` in the step; T-2 (earlier code replaces `yaml`) is answered by running the step first in the job and by check 7; T-3 (a fake `pip` on the path) is answered because nothing runs before the step except SHA-pinned actions and held inputs; T-5 (sibling imports) does not apply, because the test imports only the standard library, PyYAML and jsonschema; T-6 and T-8 (packet key detection and `AGENTS.md` matching) move to CS-1b-B with the map rule (row O124); T-7 (type change to a symbolic link) is answered by the loader's symlink refusal for inputs and, for plan files, by the plan-lint step's refusal of a listed path that is a symlink or not a regular file (revision 3.3.0, security pass 6 F2); T-9 (symbolic-link parent directory) is answered by refusing an input whose resolved path differs from its path, and the step applies the same rule to the test and both requirements files (revision 3.3.0, F1) |
| Carried by row O101 from revision 2.3.2 | SEC6-1 under OD-4; R6-7 is settled by catalog check 3 and EG.CSB.1; R6-1 to R6-6, R6-8, R6-9, SEC6-2, SEC6-3 and SEC5-2 moved, still open, to the deferred selector plan by row O122; none accepted |

## 16. Evidence Manifest

| Evidence | D/EG | Packet rev | Proof | Commit/image | Target | UTC | Captured by | Invocation | Hash/ID | Retention | Result | Limits |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `eg0-method-review.md` | D.CSB.0/EG.CSB.0 | 3.3.0 | static | pending | repository | pending | builder; fresh re-run session | heading count; F-32 and F-33 examples; D1 finding map; re-run diff; D2 dependency list | pending | repository lifetime | `PENDING` | one unit |
| `eg1-catalog-test.md` | D.CSB.1/EG.CSB.1 | 3.3.0 | unit | pending | GitHub Actions, Python 3.12 | pending | gate-test session; CI run links | the step command of Section 3.1 on the red and green commits; step environment, whole-job, classifier and rename scratch pull requests | pending | repository lifetime | `PENDING` | form only, not meaning |

### Review Manifest

Revisions 2.0.0 to 2.5.0 used Tier A review passes 1 to 6 and four builder revisions (Seq 1 to 6, kept below as history). Row O124 split the packet: CS-1b-A starts fresh Tier A counts at revision 3.0.0, with 5 builder iterations and 11 review passes. Pass 1 and the final pass are Full Context Reviews. One security pass is reserved for the plan and one for D.CSB.1, which also reviews the D2 seed (row O101 item 3). D.CSB.0 keeps its own Tier B count (3 / 5). The Packet hash column records the plan file's git blob at the reviewed commit.

| Seq | Counter | Role / security-pass status | Pass type | Packet hash | Candidate SHA | Reviewer / independence | Scope | Findings/status | Cost/budget | Verdict | UTC | Evidence |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | Tier A review pass 1 of 11 | Reviewer (Tier 2); subagent `agent-a46bc81aa45a386c5` of the planner session | Full Context Review | plan blob `c8678bd936e9df8b073ef2479cd606a38a8a8571` | `2d270d3a` | Took part in no earlier pass; not the planner | Revision 2.2.0 and the carried findings | 15 material, 6 optional; answered in 2.3.0; acknowledged by row O119 | N/A | `CHANGE_REQUEST` | 2026-10-23 | `plan-review-rev220-pass1-2026-10-23.md` |
| 2 | Tier A review pass 2 of 11 | Security Reviewer (required plan pass); subagent `agent-a8d8271837726748b` of the planner session | Full security pass | plan blob `c8678bd936e9df8b073ef2479cd606a38a8a8571` | `2d270d3a` | Separate from Seq 1 and the planner | Revision 2.2.0 | 11 material; answered in 2.3.0; M2 decided by row O117; acknowledged by row O119 | N/A | `PASS_WITH_FIXES` | 2026-10-23 | `plan-security-pass-rev220-2026-10-23.md` |
| 3 | Tier A review pass 3 of 11 | Reviewer (Tier 2); subagent `agent-abb4b77f1572eceb9` of the planner session | Full Context Review | plan blob `61c3b6e59273e475d3b5d094491e182252d5903f` | `4ae1cc97` | Took part in no earlier pass; not the planner | Revision 2.3.0 | 2 High, 11 Medium/Low; answered in 2.4.0; acknowledged by row O119 | N/A | `CHANGE_REQUEST` | 2026-10-23 | `plan-review-rev230-pass3-2026-10-23.md` |
| 4 | Tier A review pass 4 of 11 | Security Reviewer; subagent `agent-ab71474154dec0fbb` of the planner session | Delta security pass | plan blob `61c3b6e59273e475d3b5d094491e182252d5903f` | `4ae1cc97` | Separate from Seq 3 and the planner | Revision 2.3.0 security fixes | 2 Medium, 5 Low; answered in 2.4.0; acknowledged by row O119 | N/A | `PASS_WITH_FIXES` | 2026-10-23 | `plan-security-pass-rev230-pass4-2026-10-23.md` |
| 5 | Tier A review pass 5 of 11 | Reviewer (Tier 2); top-level session `1a4eacb7-45b3-454f-878d-be3820c3541c` the owner started (row O120) | Full Context Review | plan blob `a314bd89ea3862b4c862baa48285b13e3d8678a8` | `b68f0f46` | No part in Seq 1 to 4; not the planner | Revision 2.4.0 | 12 material; answered in 2.5.0; F10 decided by row O122; acknowledged by row O123 | N/A | `CHANGE_REQUEST` | 2026-10-23 | `plan-review-rev240-pass5-2026-10-23.md` |
| 6 | Tier A review pass 6 of 11 | Security Reviewer; top-level session `282aca0e-744c-43cf-a3ca-bb14d6deb443` the owner started (row O120) | Full security pass | plan blob `a314bd89ea3862b4c862baa48285b13e3d8678a8` | `b68f0f46` | Separate from Seq 5 and the planner | Revision 2.4.0 | 1 Medium, 7 Low; answered in 2.5.0; the agent-merge conflict decided by row O121; acknowledged by row O123 | N/A | `PASS_WITH_FIXES` | 2026-10-23 | `plan-security-pass-rev240-pass6-2026-10-23.md` |
| 7 | CS-1b-A review pass 1 of 11 | Reviewer (Tier 2); top-level session `cc614d65-b617-4411-ab5f-a3848046a694` the owner started (row O120) | Full Context Review | plan blob `ed88247bb24c5787a3d2feff679c059974a43fb7` | `5fc6549a` | No part in Seq 1 to 6; not the planner | Revision 3.0.0 | 4 Medium, 4 Low; answered in 3.1.0 | N/A | `CHANGE_REQUEST` | 2026-10-23 | `plan-review-rev300-csb-a-pass1-2026-10-23.md` |
| 8 | CS-1b-A review pass 2 of 11 | Security Reviewer; top-level session `6c72a726-41e0-4255-9aeb-3a09f33a63b4` the owner started (row O120) | Full security pass | plan blob `ed88247bb24c5787a3d2feff679c059974a43fb7` | `5fc6549a` | Separate from Seq 7 and the planner | Revision 3.0.0 | 1 Medium, 4 Low; answered in 3.1.0 | N/A | `PASS_WITH_FIXES` | 2026-10-23 | `plan-security-pass-rev300-csb-a-pass2-2026-10-23.md` |
| 9 | CS-1b-A review pass 3 of 11 | Reviewer (Tier 2); top-level session `88b0c92b-febb-402b-b96a-307111c12cf1` the owner started (row O120) | Full Context Review | plan blob `2182c6d35b7767a26fd47ebae248bde79878f661` | `f2328ee7` | No part in Seq 1 to 8; not the planner | Revision 3.1.0 | 1 Medium, 7 Low; answered in 3.2.0 | N/A | `CHANGE_REQUEST` | 2026-10-23 | `plan-review-rev310-csb-a-pass3-2026-10-23.md` |
| 10 | CS-1b-A review pass 4 of 11 | Security Reviewer; top-level session `beaeb70d-357b-4edf-983d-0a6129e5ee62` the owner started (row O120) | Full security pass | plan blob `2182c6d35b7767a26fd47ebae248bde79878f661` | `f2328ee7` | Separate from Seq 9 and the planner | Revision 3.1.0 | 4 Low; answered in 3.2.0 | N/A | `PASS_WITH_FIXES` | 2026-10-23 | `plan-security-pass-rev310-csb-a-pass4-2026-10-23.md` |
| 11 | CS-1b-A review pass 5 of 11 | Reviewer (Tier 2); top-level session `c9935f72-6a46-4549-b162-8609c64fd170` the owner started (row O120) | Full Context Review | plan blob `5d3b783b16510bdad26d4a240dd264a74e8bf6a7` | `3ee450c8` | No part in Seq 1 to 10; not the planner of 3.2.0 | Revision 3.2.0 | 5 Low (L1 to L5); answered in 3.3.0 | N/A | `APPROVE_WITH_FIXES` | 2026-10-23 | `plan-review-rev320-csb-a-pass5-2026-10-23.md` |
| 12 | CS-1b-A review pass 6 of 11 | Security Reviewer; top-level session `59a7bfe8-8e8c-4edc-b3bb-3817b964dd76` the owner started (row O120) | Full security pass | plan blob `5d3b783b16510bdad26d4a240dd264a74e8bf6a7` | `3ee450c8` | Separate from Seq 11 and the planner | Revision 3.2.0 | 2 Low (F1, F2); answered in 3.3.0 | N/A | `PASS_WITH_FIXES` | 2026-10-23 | `plan-security-pass-rev320-csb-a-pass6-2026-10-23.md` |
| 13 | CS-1b-A review pass 7 of 11 | Reviewer (Tier 2); top-level session the owner starts (row O120) | Full Context Review | pending | pending | No part in Seq 1 to 12; not the planner; not session `c9935f72-6a46-4549-b162-8609c64fd170`, which started the 3.3.0 planner | Revision 3.3.0 | pending | N/A | `PENDING` | pending | pending |
| 14 | CS-1b-A review pass 8 of 11 | Security Reviewer; top-level session the owner starts (row O120) | Full security pass | pending | pending | Separate from Seq 13 and the planner | Revision 3.3.0 | pending | N/A | `PENDING` | pending | pending |

CS-1b-A is at builder revision 4 of 5 under row O124 (3.3.0 answers Seq 11 and 12, which were not clean, so neither was the final pass). Seq 13 and 14 run as top-level sessions on the exact 3.3.0 commit so that, if clean, they serve as the final Full Context Review and the final security pass (row O120). Budget left after Seq 14: one builder revision and three review passes, one of which is the security pass reserved for the D.CSB.1 head (it also reviews the D2 seed). D.CSB.0 keeps its own Tier B count of 3 builder iterations and 5 review passes; its passes 4 and 5 each need a recorded owner-approved reason (standard Section 7). Standard Section 8 forbids an exception that overrides a security constraint, so the security pass is not waivable.

### Execution authorization preflight

| Authority class | Command/resource scope | Identity | Expiry | Current-session evidence | Status |
| --- | --- | --- | --- | --- | --- |
| Restart row RS-1 and redesign approval RS-2 | owner merge | repository owner | N/A | row O110 and the RS-2 record, merged in pull request #732 | `PRESENT` |
| Merge of any pull request that changes `docs/capabilities/`, the catalog test, `units.yaml`, either requirements file or the CI classifier script | owner merge | repository owner | N/A | none | `AUTHORIZATION_REQUIRED` |
| Every push of the D.CSB.1 branch, its revert branch, and the scratch branches built on it for EG.CSB.1 (each differs from main under .github/), and opening the scratch pull requests that run CI on them | each push or scratch pull request, or a class the owner names | repository owner | per message | none | `AUTHORIZATION_REQUIRED` |
| Merge of D.CSB.1, and of its revert | owner merge (.github/) | repository owner | N/A | none | `AUTHORIZATION_REQUIRED` |
| Agent merge of D.CSB.0 under row O89 (confirmed by row O121) | the owner's interactive turn naming the pull request, and O89's other conditions | repository owner | per pull request | none | `AUTHORIZATION_REQUIRED` |
| Acknowledgement of review passes 5 and 6 (row O119 item 4) | owner merge | repository owner | N/A | row O123, pull request #736 | `PRESENT` |
| Starting the top-level sessions for review passes Seq 13 and 14 on the exact 3.3.0 commit, for the D.CSB.1-head security pass and for the gate-test session (row O120) | the owner opens each session | repository owner | per session | none | `AUTHORIZATION_REQUIRED` |
| Acknowledgement of review passes 7 and 8 (row O119 item 4) | owner merge | repository owner | N/A | row O125, pull request #738 | `PRESENT` |
| Acknowledgement of review passes Seq 9 to 12, and of every later pass, before approval (row O119 item 4) | owner-merged ledger row | repository owner | N/A | none | `AUTHORIZATION_REQUIRED` |
| A new owner approval of CS-1a D2 if D.CSB.0 changes something D2's schema depends on (row O101 item 2) | owner-merged ledger row | repository owner | before D2 is built | none | `AUTHORIZATION_REQUIRED` |
| Action before the 2027-01-31 expiries of rows O114, O115 and O117 | extension rows, or confirmation that the deferred plans have landed | repository owner | 2027-01-31 | none | `AUTHORIZATION_REQUIRED` |

Repository references describe the planned boundary but never replace interactive current-session authorization where `AGENTS.md` requires it.

### Closure readiness

- Exit Gates EG.CSB.0 and EG.CSB.1: `PENDING`.
- Required maturity: not met (Section 7).
- Rollback: specified, not exercised.
- Residual risks: listed in Section 15. Every owner decision is closed (PD-1 to PD-18).
- Closure record: not created.
