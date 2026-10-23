# Capability Specification Plan CS-1b (lean)

Revision 2.5.0 answers review pass 5 (`CHANGE_REQUEST`) and security pass 6 (`PASS_WITH_FIXES`) on revision 2.4.0, both run in top-level sessions the owner started, and records rows O121 to O123. The main changes: the catalog test runs from an empty temporary folder and reinstalls its packages without the pip cache; the plan-lint file lists ignore letter case and include `.markdown` files and type changes; a plan never moves to a lower or unknown standard version; the rollback becomes standard 8.0.0 under standard Section 12 and archives 7.0.0; the map gains a Deliverable column so the Builder's Preflight check can be run; exceptions B, C and D must be closed or extended before activation; and the gate evidence, allowlists and pins are tightened. Revision 2.4.0 answered review pass 3 (`CHANGE_REQUEST`) and the delta security pass 4 (`PASS_WITH_FIXES`) on revision 2.3.0, and records rows O119 and O120. The main changes: the catalog test runs before any CI step that runs repository code, with the pytest environment variables cleared; the lint accepts only known standard versions, so a plan cannot escape by declaring a new or made-up one; the rollback gate EG.CSB.4 becomes protected and states what happens to 7.0.0 packets; the activation search and allowlist cover every `-v6` reference and pin; and the final review and gate-test sessions run as top-level sessions (row O120). Revision 2.3.0 answered review pass 1 (Full Context Review, `CHANGE_REQUEST`) and the security pass (`PASS_WITH_FIXES`) on revision 2.2.0, and records the owner's rulings O117 and O118 and the planner provenance record. The main changes: the catalog test runs with pytest isolation flags, the lint keeps every 6.0.0 rule for 7.0.0 plans, renamed plans are linted, the 7.0.0 activation carries the 6.0.0 activation row and its exceptions forward, rollback gets its own Exit Gate (EG.CSB.4), and the gate-test session writes the whole catalog test. Revision 2.2.0 closed the open decisions PD-5 to PD-9 (rows O112 to O116). Revision 2.1.0 moved revision 2.0.0 to plan standard 6.0.0, which became active on 2026-10-22, so the standard version this plan creates is 7.0.0 and the version it archives is 6.0.0. Revision 2.0.0 returned CS-1b to the lean design of revision 1.0.0 and states the CI weaknesses that predate this plan as accepted residuals instead of building defences for them here. Nothing in it is built, reviewed or approved.

## Document Control

| Field | Value |
| --- | --- |
| Status | `DRAFT` |
| Plan ID and revision | `CAPABILITY-SPEC-CS1B-PLAN` revision 2.5.0 (answers review pass 5 and security pass 6 on 2.4.0; lean redesign from revision 1.0.0, commit f810a00c) |
| Standard version | `VERIDEX-PLAN-STANDARD` 6.0.0 |
| Owner / approver | Platform Architecture / repository owner. Approval is the owner's merge of this plan's pull request after the reviews in Section 16, under `AGENTS.md` 2.1. Each decision binds only through the record its Decisions entry names |
| Planner / model | Planning agent, Claude Code / `claude-opus-5-5` (Claude Opus 5.5) |
| Created / revised | 2026-10-22 01:06 UTC / 2026-10-23 10:21 UTC |
| Target | GitHub repository veridexaicom-source/Veridex-Platform: repository files and CI only; no cluster target |
| Ledger rows / parent / ID registry | `AGENTS.md`; `docs/plan-and-phase-standard.md`; `docs/evidence/gate-ledger.md` rows O88, O89, O90, O101, O104, O105, O107, O109 to O123; review records `docs/evidence/capability-spec-cs1b/review-record-rs2-redesign-2026-10-22.md` and `review-record-planner-provenance-2026-10-23.md`; parent: `docs/evidence/capability-spec-cs1/archived-plan-rev-2.3.2-272cec4f.md`; registry: `docs/plans/capability-spec-cs1b-plan-id-registry.yaml` |
| Supersedes | Revisions 1.1.0 to 1.3.6 of this plan, not adopted (last head a79c738a, branch `claude/cs1b-plan-rev134-sec-findings`), revision 2.0.0 (head `da377744`), revision 2.1.0 (head `de959392`), revision 2.2.0 (head `2d270d3a`), revision 2.3.0 (head `4ae1cc97`) and revision 2.4.0 (head `b68f0f46`). Under row O101 item (1): D3 to D8, P1 to P15 and OD-1 to OD-5 of revision 2.3.2; D.CS.3 to D.CS.8 and EG.CS.3 to EG.CS.8 stay registered and are never reused |

Planner: the planning agent in Claude Code session `f83b1812-609e-4542-a50b-3d3113ee5c80` on `claude-opus-5-5` planned revisions 2.1.0 to 2.5.0; each is recorded in the planner provenance record. Revision 2.0.0 was drafted in Claude Cowork with no model recorded; revision 2.1.0 reissued its content in full under this Planner, and the owner accepted that in the planner provenance record (PD-12). This is not an independent review. Earlier revisions and their review records stay in git; this packet does not repeat them. The plan text below still names the owner decisions by their labels OD-1 to OD-5; Decisions gives each its PD ID.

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

## 1. Objective

Every new or materially revised plan packet carries a Capability and Function Map: the functions the unit owns, drawn from one catalog, each marked ready or blocked with a reason.

- The capability specification method, which says how catalog entries and the map are written, is built first (D.CSB.0, row O105).
- The catalog is checked by a test in the required Fast validations job (D.CSB.1).
- Standard 7.0.0, the template and the build workflow each name the map in one place. A plan that declares 7.0.0 and lacks it fails a structural check (D.CSB.2).
- Nobody runs a tool to produce the map. The planner fills it by hand before plan review, against a recorded repository revision. The plan reviewer reconstructs it, as a duty the 7.0.0 text states. A later Builder only confirms that the map is present and that no map row for the selected deliverable is `BLOCKED`; it never unblocks a function.

## 2. Preconditions and Dependencies

Row O110 restarted CS-1b on 2026-10-23 00:41 UTC (PD-1). It supersedes item (2) of the pause row O109 for CS-1b.

| Dependency | Required state | Evidence | Today |
| --- | --- | --- | --- |
| Restart of CS-1b | Owner-merged row RS-1 that withdraws or supersedes the pause proposal, as its own rollback clause allows | `docs/evidence/gate-ledger.md` | Done: row O110 (PD-1) |
| Fresh review count | Owner approval RS-2, recorded in this plan's review record, that treats 2.0.0 as a redesign. Standard Section 7: counts follow the packet, and only an owner-approved split, redesign or higher cap starts a new boundary | Review record | Done: RS-2 recorded (PD-2); the 1.x count of 11 of 11 stays on record |
| Order of work | Row O105: method (D.CSB.0), then the CS-1a D2 catalog, then D.CSB.1, then D.CSB.2 | Row O105, merged in PR #724 | Binding |
| CS-1a D2 catalog with schema and seed | Merged, its Exit Gates passed; Coded. Row O101 item (2) approves D2 as revision 2.3.2 specifies it: if D.CSB.0 changes anything D2's schema depends on (the function template, the trace format or the ID form), D2 needs a new owner approval before it is built | D2 closure evidence; the EG.CSB.0 record lists every such change, or none | Not started; waits for D.CSB.0 |
| Units list | `docs/verification/units.yaml` present with unit `disposition` and `state` | File on main | Present |
| Exceptions B, C and D of row O90 (carried by O107) | Before D.CSB.2 activates, one owner-merged row closes each exception by recording each item's action, or extends it; any extension covers B, C and D together. Exception D covers the identity validators that Section 13 relies on | `docs/evidence/gate-ledger.md` | B expires 2026-11-02, C and D 2026-12-11; no closing or extending row yet |
| CI wiring | Every push of the D.CSB.1 branch and its merge need the owner (.github/; `AGENTS.md` Section 12 and "Agent Merges During App Build") | Session authorization | Not requested |
| Top-level sessions | The final Full Context Review, the final security pass and every gate-test session run as separate top-level sessions the owner starts (row O120) | Session records naming each session | Not started |

Owner decisions this plan needs are in Decisions, and all are closed: PD-1 to PD-17.

## 3. Scope

### 3.1 In Scope

- D.CSB.0 The method. `docs/capability-specification-method.md`: the eight steps, the function template, the trace format, how a unit packet uses the catalog, and how the method changes. Input: the D1 text, blob 4d8610a8 at commit 753e22e1, not approved. Fix F-32 (Step 3 duplicate-function clause against the Step 6 same-unit rule) and F-33 (a feature without functions leaves no trace row). Tier B, with its own count: 3 builder iterations and 5 review passes.
- D.CSB.1 The catalog test. `tests/test_capability_catalog.py` checks the CS-1a catalog against its schema and `docs/verification/units.yaml` (Section 8.3). The test checks data, not builder code, so the gate-test session writes the whole file (PD-9 B); the D.CSB.1 builder writes only the CI wiring:
    - one new step in Fast validations, placed directly after "Install pinned lint dependencies" and before any step that runs repository code, under the condition of the existing plan-test steps. Only SHA-pinned actions, the held classifier script and the held lint install run before it. The step reinstalls `scripts/requirements-lint.txt` and `scripts/requirements-plan-tests.txt` (held by row O117) with `python3 -I -m pip install --disable-pip-version-check --no-cache-dir --force-reinstall`, so a restored pip cache cannot supply a package. It then copies `tests/test_capability_catalog.py` alone into a new empty temporary folder `$TMP` and, from the checkout root, runs `env -u PYTEST_ADDOPTS -u PYTEST_PLUGINS PYTEST_DISABLE_PLUGIN_AUTOLOAD=1 python3 -I -m pytest -q -p no:cacheprovider -c /dev/null --rootdir="$TMP" --noconftest --import-mode=importlib "$TMP/test_capability_catalog.py"`. The test reads the catalog, its schema and `units.yaml` from the working directory, so no file of the checkout's `tests/` package is imported;
    - `docs/capabilities/*`, `docs/verification/units.yaml` and `tests/test_capability_catalog.py` added to the plan class of `.github/scripts/classify-ci-changes.sh`;
    - in the "Validate changed plans and phases" step: `--no-renames` on both `git diff` calls, `T` added to `--diff-filter`, and the pathspecs widened to the `:(icase)` forms of `docs/*.md`, `docs/**/*.md`, `docs/*.markdown` and `docs/**/*.markdown`, so a renamed, retyped or re-cased plan is linted;
    - `scripts/requirements-plan-tests.txt` pins every package the plan-test install pulls in, at exact versions: pytest and its dependencies pluggy, iniconfig and packaging;
- D.CSB.2 Standard 7.0.0. The map becomes a required part of every new or materially revised packet:
    - Standard Section 2 step 2 (Expand) and Section 11 name the map. Section 7 states the plan reviewer's duty to reconstruct it.
    - The template gets a required `### Capability and Function Map` subsection under Section 6 (Section 8.1 here), so the sixteen numbered headings stay. As at 6.0.0 (row O107), the 6.0.0 template and profile files are frozen and `-v7` copies are created; the bundle validator's pins move to the `-v7` files.
    - `docs/build-workflow.md`, Expand: the planner fills the map before plan review. Preflight: the Builder confirms that the map is present and that no map row for the selected deliverable is `BLOCKED`; Preflight can only stop a build and never unblocks a function.
    - `scripts/lint-plan-template.py`:
        - Known versions. The lint holds a closed set of known standard versions, `KNOWN_VERSIONS`: the archived versions and the active one. A visible Standard version cell that names version 6.0.0 or later must be exactly one known version, or it fails (`VERSION_UNKNOWN`). A changed plan whose base declared 6.0.0 or later keeps its base version, or moves to the active version only when the active version is later than its base version; it never moves to a lower version (`VERSION_CHANGE`). This replaces today's "must keep declaring" rule without opening it to new, made-up or lower versions.
        - Every rule keyed today to the literal "6.0.0" applies to every plan that declares a known version of 6.0.0 or later: the Planner / model, Created / revised and Decisions markers and values, the plain-region and hidden-decision checks, the base comparison, and the exact-spelling, ASCII/NFKC and loose-spelling checks (today at lines 252 and 526 to 530), which accept any known version written exactly.
        - The map rule of Section 8.3 is added; the 6.0.0 archive is added to `ARCHIVED_STANDARDS`; `CANONICAL_TEMPLATE` moves to the `-v7` template, so the new template is linted. The template and the standard's scaffold are checked for the map heading, placement and columns only, because their placeholders are not real SHAs or rows.
        - Mutations go in `tests/test_lint_plan_template.py`, written red before the rule they test.
    - `scripts/validate-plan-standard-v6.py` adds pins for the 7.0.0 standard and the `-v7` template and profile, keeps every existing pin, and moves the `-v6` template, the `-v6` profile and the 6.0.0 archive into its historical pins, so the frozen files cannot change. It moves its version snippets, archive path and activation-row text to 7.0.0, adds row O107 to `PRIOR_ACTIVATION_ROWS` and keeps the O90 pin. It parses `lint-plan-template.py` with `ast`, without importing it, and requires: exactly one binding of `CURRENT_VERSION` in any form (assignment, annotated or augmented assignment, walrus, `for` or `with` target, import alias, `global` or `del`), a module-level assignment of a string literal equal to the active version in the standard's Document Control; `KNOWN_VERSIONS` bound the same way to a literal equal to the archived and active versions; and no use of `globals`, `vars`, `setattr`, `exec`, `eval` or `__dict__` in the lint. Each change has a baseline and a mutation. File names stay, so `ci.yml` needs no change in D.CSB.2.
    - The 7.0.0 activation row restates whichever of exceptions B, C and D of row O90 are still in force after the Section 2 row that closes or extends them, with the expiries that row sets, and the exception of row O113, and states the optional-profile roles it preserves.
    - The activation file set: every file that restates the version, points to a `-v6` file or pins a 6.0.0 file by hash, found by the searches of EG.CSB.2 (5) at the activation base and listed in the EG.CSB.2 record. The 6.0.0 activation (pull request #728) changed 22 files; this set includes at least the 6.0.0 archive, `AGENTS.md`, the agent-team profile, `docs/plans/README.md`, `docs/build-workflow.md`, `scripts/check-build-phase-adapters.py`, `scripts/check-agent-contract.py` and its manifest, `scripts/lint-plan-template.py`, `tests/test_check_agent_contract.py`, `tests/test_build_phase_adapters.py`, and the activation ledger row.

### 3.2 Out of Scope

- A selector, a separate catalog validator script, CODEOWNERS lines, mutation branches (revision 2.3.2 D3 to D5, P1 to P15).
- The CI defences of revisions 1.3.x: the requirements-file refusal step, the pip version allowlist, the test-loader refusal, and plan detection outside the lint's plan rule. They stay on their branch as input to the CI-hardening plan (Section 15).
- Any .github/ change other than the step, the classifier patterns and the `--no-renames` change of D.CSB.1. The ci.yml step name "Validate Standard 6.0.0 activation bundle" is not renamed; EG.CSB.2 (5) lists it as a historical mention.
- A rule that Section 7 capability rows cite catalog function IDs.
- A pilot gate, machine validation of map content (OD-1), and filling the catalog for every unit.
- Any change to the maturity states, lifecycle steps, review caps or closure rules.
- Turning on code-owner review in branch protection.

### 3.3 Prohibited Shortcuts

- Do not put maturity, completion or unit-state claims in the catalog.
- Do not treat the map as approval of scope; the approved packet decides.
- Do not give a function two owners, or present a proposed owner as approved.
- Do not fill or rewrite the map during a build invocation, do not read `READY` as permission to build, and do not start a `BLOCKED` function before a packet revision marks it `READY`.
- Do not let an agent merge a pull request that changes `docs/capabilities/`, the catalog test (OD-3), `docs/verification/units.yaml`, either requirements file or the CI classifier script (row O117), or `scripts/lint-*` or `scripts/check-*` (rows O89, O121), or the 7.0.0 activation.
- Do not add a rule to the standard, template, workflow or `AGENTS.md` beyond the three duties of Invariant 6; EG.CSB.2 checks it.
- The builder session never authors or modifies the protected test files, in any pull request: `tests/test_capability_catalog.py`, `tests/test_lint_plan_template.py`, `tests/test_validate_plan_standard_v6.py`, `tests/test_check_agent_contract.py` and `tests/test_build_phase_adapters.py`. The gate-test session makes every change to them, including the test part of a rollback.

### 3.4 Applicability

| Area | Applies? | Reason / alternative proof |
| --- | --- | --- |
| Runtime | No | Repository files only; no workload |
| Security | Yes | D.CSB.1 adds a protected acceptance test and a CI classifier change, and D.CSB.2 changes the standard, a governance validator and adapters. Both are security-controlling (`AGENTS.md` Section 14), so both are Tier A (standard Section 10). D.CSB.0 is Tier B, a document. The packet is Tier A |
| Tenancy | No | The catalog holds no tenant data |
| Migration | No | Section 12 covers plan compatibility |
| Stateful work and recovery | No | No stateful component |
| Section 12 trigger | No | No trigger area and no cluster or host write. Each push of the D.CSB.1 branch touches .github/ and needs the owner's authorization |
| Agent-Team | No | The optional profile is not used |

## 4. Processes Activated

| Process | Owner | Trigger | Inputs | Outputs | Failure destination | Change |
| --- | --- | --- | --- | --- | --- | --- |
| Capability specification (method) | Planner of each unit | A unit packet is created or materially revised | Method, catalog, unit feature list | Proposed catalog entries and trace rows | Packet review findings | `NEW` |
| Capability expansion (lifecycle step 2) | Planner of each unit | Before packet review and approval | Catalog and `units.yaml` at a recorded commit | The map, with that commit SHA | Packet review findings | `MODIFIED` |
| Map review | Plan reviewer | Packet review | Packet, catalog, `units.yaml` at the same commit | Reconstructed map; finding or none | Review finding | `MODIFIED` |
| Build Preflight map check | Builder | Every build invocation | Approved packet | Map present and no map row for the selected deliverable `BLOCKED`, or a stop | Preflight stop | `MODIFIED` |
| Catalog test | CI (Fast validations) | A change to the catalog, `units.yaml`, the test, or another plan-class path | Catalog, schema, `units.yaml` | Pass, or a named failing check | Required check failure | `NEW` |
| Map rule | `lint-plan-template.py` | Every added or changed file the lint treats as a plan | Plan text | Pass, or a named code (Section 8.3) | Required check failure | `MODIFIED` |

## 5. Invariants

1. The catalog makes no maturity, completion or unit-state claim.
2. Every function has exactly one owning unit, which exists in `units.yaml` and, for an active function, has `disposition: ACTIVE`.
3. Catalog identifiers are immutable: never renumbered, reused or removed.
4. Dependencies resolve and form no cycle, and no active function depends on a withdrawn function.
5. The map is advice. The approved packet decides a unit's scope.
6. The 7.0.0 change adds three duties and nothing else: the map requirement, the plan reviewer's reconstruction duty, and the Builder's Preflight check that the map is present and that no map row for the selected deliverable is `BLOCKED`.
7. A pull request that changes `docs/capabilities/`, `tests/test_capability_catalog.py`, `docs/verification/units.yaml`, either requirements file or `.github/scripts/classify-ci-changes.sh` is owner-merged while rows O114 and O117 bind. This is a text hold, not a mechanical lock.
8. Neither the method nor the catalog redefines the maturity states, the lifecycle or closure.
9. `READY` and `BLOCKED` describe a planning snapshot at a recorded commit. They never authorize a build. Preflight can only stop a build; only a packet revision under review changes a `BLOCKED` function to `READY`, and a Builder never rewrites an approved map.
10. A plan added after activation declares the active standard version; a plan that declared 6.0.0 or later declares only that same version or the active one; and any version cell of 6.0.0 or later names a known version. So no plan skips the map or the 6.0.0 fields by declaring an older, newer or made-up version.

## 6. Deliverables

| ID | Outcome | Owner/layer/path | Dependencies | Risk/auth | Gate-test owner | Tests | Maturity | Exit Gate | Evidence | IIR | Repair | Closure |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| D.CSB.0 | The method is rewritten from the D1 text with F-32 and F-33 fixed, complete enough that a fresh session re-running it on one input set gives the same function list | Platform Architecture; `docs/capability-specification-method.md` | None; built first (O105) | Tier B; not security-controlling; agent merge after review under `AGENTS.md` | Builder (EG.CSB.0 is not a protected gate); the re-run is a fresh session | Step heading count; worked examples for F-32 and F-33; fresh-session re-run on unit 57 | Specified to Coded | EG.CSB.0 | `eg0-method-review.md`; static | Document only; re-runs are read-only | Revert the pull request | EG.CSB.0 `PASS` |
| D.CSB.1 | The catalog test runs, isolated from the checkout and from the rest of the job, in the required job whenever the catalog or the unit states change, and renamed, retyped or re-cased plans are linted | Platform Architecture; `tests/test_capability_catalog.py` (gate-test session); one step and the plan-lint file-list changes in `.github/workflows/ci.yml`, three patterns in `.github/scripts/classify-ci-changes.sh` and exact pins in `scripts/requirements-plan-tests.txt` (builder) | CS-1a D2 | Tier A; owner merge and owner-authorized pushes (.github/ and a held requirements file); security pass (Section 16), which also reviews the D2 seed (row O101 item 3) | Gate-test session, top-level and separate from the planner and builder sessions (PD-9 B, rows O116, O120); tests committed red first | Baseline on the real catalog; 25 catalog negative cases; 7 step environment cases and 1 whole-job case, each with a broken catalog; 1 rename case (EG.CSB.1) | Coded to Verified | EG.CSB.1 | `eg1-catalog-test.md`; unit | Offline, deterministic, no clock, no network | Revert the pull request (owner merge), keeping the plan-lint file-list changes (Section 14) | EG.CSB.1 `PASS` |
| D.CSB.2 | Standard 7.0.0 requires the map and the two other duties of Invariant 6, keeps every 6.0.0 rule, and the template, workflow, validators, archive and adapters agree | Platform Architecture; the standard, its 6.0.0 archive, the `-v7` template and profile, `docs/build-workflow.md`, `scripts/lint-plan-template.py` and tests, `scripts/validate-plan-standard-v6.py` and tests, and the activation file set (Section 3.1) | D.CSB.1 | Tier A; owner merge only (standard Section 12 item 6); OD-1; OD-2; security pass (Section 16) | Gate-test session, top-level and separate from the planner and builder sessions (PD-9 B, rows O116, O120), for EG.CSB.2 and EG.CSB.4; mutations committed red first | Line allowlist script; obligation count; lint and validator mutations; archive hash; scoped version search; unit 57 fixture; rollback drill | Specified to Coded | EG.CSB.2, EG.CSB.3, EG.CSB.4 | `eg2-activation-review.md`, `eg3-dry-run-map.md`, `eg4-rollback-drill.md`; static | One activation pull request; the archive is the exact 6.0.0 bytes | Successor pull request and ledger row (standard Section 12; Section 14) | EG.CSB.2 to EG.CSB.4 `PASS`, owner merge |

All evidence files are under `docs/evidence/capability-spec-cs1b/`.

### 6.1 ID registry

Scope CSB. D.CSB.0 to D.CSB.2 and EG.CSB.0 to EG.CSB.4 are registered in `docs/plans/capability-spec-cs1b-plan-id-registry.yaml` before use. The registry is not yet on main.

### 6.2 Merge authority

| Pull request | Who merges | Why |
| --- | --- | --- |
| D.CSB.0 | Agent, after review | A document under docs/; only under row O89's conditions (row O121), including the owner's interactive turn naming the pull request |
| D.CSB.1 | Owner | It touches .github/ |
| D.CSB.2 | Owner only | Standard Section 12 item 6; governance validator and adapters |
| Any later change to `docs/capabilities/` or `tests/test_capability_catalog.py` | Owner | OD-3 (row O114) |
| Any later change to `docs/verification/units.yaml`, either requirements file or `.github/scripts/classify-ci-changes.sh` | Owner | Row O117 |

## 7. Capability Maturity

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required | Effective | Evidence |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Capability specification method | No | No | N/A | N/A | N/A | N/A | Coded | Not started | D.CSB.0; EG.CSB.0 |
| Catalog test | No | No | N/A | N/A | N/A | No | Verified (unit) | Not started | D.CSB.1; EG.CSB.1 |
| Standard 7.0.0 map requirement | No | No | N/A | N/A | N/A | N/A | Coded | Not started | D.CSB.2; EG.CSB.2, EG.CSB.3, EG.CSB.4 |

Specified evidence includes architecture and an independent adversarial plan-review record. Declared, Reconciled and Running are N/A: nothing is deployed, and reachability through the required Fast validations job is the alternative control. Verified is N/A for the method and the standard, which are documents and a validator edit; their Coded state is proved by source inspection and the validator's mutation tests. Whether planners use the map well is shown by the first packet after 7.0.0, not by this plan.

## Unit Register

Not applicable: a governance plan with no numbered units. When this plan merges, the planner adds its row to `docs/evidence/maturity-register.md` in that register's own table.

| Unit | Packet or record | Status | Effective maturity | Last verified revision | Updated (UTC) |
| --- | --- | --- | --- | --- | --- |
| N/A | This packet | `PLANNED` | Not started | None | 2026-10-23 10:21 UTC |

## 8. Technical Detail

### 8.1 Architecture and Ownership

- Method (D.CSB.0): how functions are found, written and traced. Authoritative for the procedure only.
- Catalog (CS-1a D2, `docs/capabilities/`): the one list of features, functions and each function's owning unit. Authoritative for function ownership only.
- Catalog test (D.CSB.1): reads the catalog, its schema and `units.yaml`; changes nothing.
- The map: a `### Capability and Function Map` subsection inside Section 6 of each packet, one row per function the unit owns, naming the deliverable it belongs to.

| Column | Content |
| --- | --- |
| Function ID | Catalog ID, or `NEW` with the entry added in the same pull request |
| Title and kind | From the catalog |
| Owner unit and basis | From the catalog; proposed is shown as proposed |
| Source gap | The IS-1 feature or gap it serves |
| Deliverable | The packet deliverable ID (`D.<SCOPE>.<n>`) that builds the function, or `N/A` with a reason when no deliverable of this packet builds it |
| Ready now? | Written `READY`, or `BLOCKED: <reason>`. `READY` only when the owner basis is adopted, every dependency is active, every dependency owned by another unit has an owning unit that is `CLOSED` in `units.yaml` with its closure record linked, and every dependency owned by this unit is itself `READY`. Same-unit dependencies add an ordering note. Otherwise `BLOCKED`, naming the unmet condition |

The map records the commit SHAs used for `catalog.yaml` and `units.yaml`; `READY` and `BLOCKED` describe that snapshot. A changed ownership or dependency graph needs a packet revision and renewed review. A dependency that later becomes `CLOSED` does not unblock a function by itself: a packet revision under review marks it `READY`, and Preflight never unblocks. A plan that owns no product function writes N/A under the heading with a one-line reason.

| Lifecycle point | Map treatment |
| --- | --- |
| Select | Identify the unit, its ownership boundary and dependencies |
| Planning Expand | Planner fills the map at recorded SHAs and proposes missing catalog entries (owner-merged) |
| Plan review | Independent reviewer reconstructs the map from the same SHAs |
| Build Preflight | Builder confirms that the map is present and that no map row for the selected deliverable is `BLOCKED`; a `BLOCKED` function stops the build until a packet revision marks it `READY` |
| Close | The closure record copies the maturity table and function IDs; no new map state |

### 8.2 State and Data Model

The catalog schema is CS-1a D2's. This plan adds checks over it and writes nothing. In `units.yaml`, a unit's `disposition` (`ACTIVE`, `DEFERRED`, `WITHDRAWN`) decides whether it may own active functions; its `state` (for example `CLOSED`) decides `READY` in the map.

### 8.3 API and Event Contracts

Catalog test (`tests/test_capability_catalog.py`), over the catalog and `units.yaml`:

1. The catalog matches its schema, and the schema is closed: every object level sets `additionalProperties: false`.
2. Function, feature and gap IDs are unique.
3. Each function has exactly one owning unit, which exists in `units.yaml`; an active function's owner has `disposition: ACTIVE` (a `DEFERRED` or `WITHDRAWN` owner fails).
4. Every dependency resolves, the graph has no cycle, no active function depends on a withdrawn function, and no withdrawn feature keeps an active function.
5. No key or value names a maturity state, unit state or completion. Matching uses NFKC normalisation and casefolding. The banned list is fixed in the test and quoted in `docs/capabilities/README.md`.
6. Each IS-1 source gap F1 to F33 (not the D1 findings F-32 and F-33) is cited at least once.
7. The test asserts that `yaml` and `jsonschema` load from the installed site-packages, outside the checkout.

The loader is a `yaml.SafeLoader` subclass that refuses duplicate keys, anchors, aliases, more than one document and non-string keys; the files are read only when they are regular files, not symlinks. The test reads no other file and does not compare against a base commit; ID immutability is a reviewer and owner duty under OD-3.

Map rule (`scripts/lint-plan-template.py`), for each added or changed file the lint treats as a plan (its `is_plan`), reading visible text only (its `visible`, so text inside comments or code fences never counts):

| Check | Code on failure |
| --- | --- |
| A file the lint treats as a plan, whose raw text has a Standard version row of 6.0.0 or later, has exactly one such row in its visible Document Control | `VERSION_ROW_MISSING` (none visible) / `VERSION_ROW_AMBIGUOUS` (more than one) |
| Every visible Standard version cell naming version 6.0.0 or later is exactly one known version | `VERSION_UNKNOWN` |
| An added file declares the active version, read from that visible cell only | `VERSION_NOT_ACTIVE` |
| A changed file whose base declared 6.0.0 or later keeps that version, or moves to the active version only when it is later; never to a lower version | `VERSION_CHANGE` |
| A file declaring 7.0.0 has the map heading | `MAP_MISSING` |
| The heading sits inside Section 6 | `MAP_MISPLACED` |
| A table follows it with the six columns above, the "Ready now?" cell written `READY` or `BLOCKED: <reason>`, and at least one data row, or N/A and a non-empty reason | `MAP_COLUMNS` / `MAP_EMPTY` / `MAP_NA_REASON` |
| The map states the two 40-character commit SHAs it was filled at | `MAP_SHA` |

The 6.0.0 activation (pull request #728) already makes `lint-plan-template.py` require a newly added plan to declare the current version, under every `docs/` path, and keep declaring 6.0.0 once it has; D.CSB.2 extends those checks instead of adding second ones. `VERSION_ROW_AMBIGUOUS` applies only to plans of 6.0.0 or later, because two older plans (`docs/agent-contract-consolidation-plan.md` and `docs/context7-doc-grounding-plan.md`) have two version rows each. A renamed, retyped or re-cased plan under `docs/` is linted as added, so it must declare the active version; this fails closed. A rename is not compared with the old path, so it drops the base comparison, and a plan moved out of `docs/` leaves the plan rules; both are residuals in Section 15. The template and the standard's scaffold are checked for the map heading, placement and columns only.

### 8.4 Transactions, Idempotency, and Ordering

Not applicable: no state. Reruns on the same bytes give the same result.

### 8.5 Runtime and Capacity

Not applicable: the test and the lint finish in seconds on a catalog of a few hundred entries.

### 8.6 IIR Delivery

- Immutable: the 6.0.0 archive is the exact released bytes; IDs are registered and never reused.
- Idempotent: the test and the map rule are read-only reruns.
- Repeatable: a clean checkout reproduces both from declared inputs.

### 8.7 Agent-Team Charter

Not applicable: the optional profile is not used. The review loop is standard Section 7.

## 9. Failure Model

| Failure | Durable state | Caller result | Retry/recovery owner | Reconciliation | Alert |
| --- | --- | --- | --- | --- | --- |
| Catalog breaks a check | Pull request | Test fails at a named check | Pull request author | Fix the catalog | Required check failure |
| Duplicate key, anchor, alias, extra document or symlink in the inputs | Pull request | Loader refuses the file | Pull request author | Remove it | Required check failure |
| A pull request adds a module, an `__init__.py`, a compiled `.pyc`, a `conftest.py`, a pytest config, or code that a later CI step runs | Pull request | No effect on the catalog test: it runs before any step that runs repository code, from an empty temporary folder, with the pytest environment variables cleared and the isolation flags set (EG.CSB.1) | N/A | N/A | None |
| A pull request tampers with the pip cache restored by `actions/setup-python` | Pull request cache | No effect on the catalog test, whose step reinstalls both requirements files without the cache; other steps may install from it | Repository owner | CI-hardening plan (row O115 class) | None (Section 15) |
| A 7.0.0 plan lacks, misplaces or empties the map, or omits its SHAs | Pull request | `MAP_MISSING`, `MAP_MISPLACED`, `MAP_EMPTY` or `MAP_SHA` | Packet author | Fix the map | Required check failure |
| A new plan declares an older version; a plan moves to a lower version; a version cell names an unknown version such as 7.0.1 or 8.0.0 | Pull request | `VERSION_NOT_ACTIVE`, `VERSION_CHANGE` or `VERSION_UNKNOWN` | Packet author | Declare a known, allowed version | Required check failure |
| A plan is renamed, retyped or re-cased under `docs/` | Pull request | Linted as added (`--no-renames`, `T`, `:(icase)` pathspecs) | Packet author | Declare the active version | Required check failure |
| Map wrong but well-formed | Packet | Not caught by a tool | Plan reviewer | Reconstruction finding (OD-1) | None |
| Catalog, test or another held input edited by an agent merge | Merged change | Not caught by a tool | Repository owner | Owner-merge holds (rows O114, O117) | None |
| Ownership or dependency graph changes after approval | Approved packet | Map is stale | Planner | Packet revision and renewed review | None |
| A dependency becomes `CLOSED` after approval | Approved packet | The function stays `BLOCKED` | Planner | Packet revision under review marks it `READY` | None |
| Builder starts a `BLOCKED` function, or rewrites the map | Packet | Build input invalidated | Builder, then reviewer | Stop; revise the packet under review | Preflight stop |
| A unit's disposition leaves `ACTIVE` while it owns active functions | `units.yaml` | Catalog test fails on the `units.yaml` change | Author of that change | Move or withdraw the functions in an owner-merged catalog change | Required check failure |
| D.CSB.0 changes something D2's schema depends on | Method pull request | D2 is not built | Owner | New owner approval of D2 (row O101 item 2) | Section 2 dependency |
| No plan-class path changed | None | Step skipped; nothing to check | N/A | N/A | None |

## 10. Observability and SLOs

Not applicable: no running service. The alternative is the required check result on every pull request.

| SLI | Threshold | Measurement | Alert | Dashboard |
| --- | --- | --- | --- | --- |
| Required checks green on main | 100% | CI | Required check failure | None |

## 11. Security and Privacy

- Assets and trust boundaries. The catalog and the standard are governance inputs. An unauthorized change to ownership data misleads planners. An unauthorized change to the standard or its validator weakens every later plan. The boundary is the pull request: its author is untrusted until the required checks and the owner's review.
- Controls this plan adds. A strict YAML loader. The catalog-test step runs before any CI step that runs repository code: only SHA-pinned actions, the held classifier script and the held lint install run before it. It reinstalls both held requirements files without the pip cache, copies the test alone into an empty temporary folder, clears `PYTEST_ADDOPTS` and `PYTEST_PLUGINS`, and runs with `-I`, `PYTEST_DISABLE_PLUGIN_AUTOLOAD=1`, `-p no:cacheprovider`, `-c /dev/null`, `--rootdir` set to that folder, `--noconftest` and `--import-mode=importlib`. So neither a module, `__init__.py`, compiled file, `conftest.py` or pytest config file in the checkout, nor code that a later step runs, nor a tampered pip cache can change its result. The test also checks that `yaml` and `jsonschema` load from site-packages. The plan-lint file lists use `--no-renames`, `T` and `:(icase)` pathspecs that include `.markdown`. No catalog text is executed, rendered or sent anywhere; no network beyond the pinned installs and no writes. D.CSB.1 adds one step, three classifier patterns, the file-list changes and exact pins. It adds no action, secret or permission. D.CSB.1 and D.CSB.2 are owner-merged and get an independent security pass.
- Abuse cases the tests must show failing or unaffected (EG.CSB.1, EG.CSB.2, EG.CSB.4): every negative case of EG.CSB.1; each step environment case and the whole-job case, run with a broken catalog; a renamed, retyped or re-cased plan; a new plan declaring 6.0.0 after activation; a 7.0.0 plan without the map, with it misplaced, empty, without SHAs, without a Deliverable column, or with N/A and no reason; a 7.0.0 plan missing a 6.0.0 marker, hiding a decision line, or deleting, reopening or re-wording a closed decision; a move to a lower or unknown version; a 6.0.0 plan without the map (must pass); a version mismatch in the bundle; any extra binding or dynamic rebinding of `CURRENT_VERSION` or `KNOWN_VERSIONS`; an edited row O107; a changed frozen `-v6` file.
- Accepted, not defended here (OD-4, row O115; Section 15). These weaknesses predate the plan and affect every CI step, not only this test, so they belong to one CI-hardening plan:
    - a pull request can add an option line such as `--index-url` to the shared, unhashed requirements install that runs before every test (SEC6-1, T2-7); row O117 makes a change to either requirements file owner-merged;
    - the other CI steps run Python without `-I` and run pull-request code; they run after the catalog test, so they cannot change its result, but they can change the results of other checks;
    - `actions/setup-python` restores a pip cache keyed on three requirements files, one of which (`ansible/requirements-python.txt`) no row holds; the catalog step reinstalls its packages without the cache, but other steps may install from a tampered cache;
    - CI runs on `pull_request`, so a pull request that also edits `ci.yml` runs its own steps. Owner review of .github/ is the control, as for any step this plan could add.
- Not covered by a tool. A wrong but well-formed map; a held input changed by an agent merge despite rows O114 and O117. Controls: reviewer reconstruction and the owner-merge holds.
- No secrets, tenant data or credentials are read or written. The exact-revision security verdict is the security pass on the D.CSB.1 and D.CSB.2 heads (Section 16).

## 12. Migration and Compatibility

- Existing plans do not change. The map is required only for a packet created or materially revised after 7.0.0 activates; other packets keep the version in force at their latest approval (standard Section 12).
- 7.0.0 is a major version because it adds a required packet field. It adds the three duties of Invariant 6 and nothing else.
- The map is an unnumbered ### under Section 6, so the sixteen numbered headings that both validators check stay.
- The map rule decides by the plan's own visible Standard version cell. Plans approved under 6.0.0 keep passing without the map and keep every 6.0.0 rule. A plan that declared 6.0.0 may move to 7.0.0 on material revision; it never moves to a lower or unknown version.
- Before activation the active version is 6.0.0, so this packet itself, declaring 6.0.0, passes.
- The activation follows standard Section 12 in full: archive the exact 6.0.0 bytes (blob `b89cb718dbdb27869e21f1bcd8f68a2344288328`, as merged in commit `0a94f45601cea6767a34d5a7c27f2df71335235d`), freeze the `-v6` template and profile and create `-v7` copies, update the validators with mutation tests, update every document in the activation file set, and restate in the ledger row the exceptions still in force after the Section 2 row on B, C and D, the O113 exception and the optional-profile roles it preserves. It happens only after that Section 2 row.

## 13. Exit Gates

Every gate is a mechanical check that can be run and recorded, with required CI as the verifier wherever possible. Under PD-9 option B and row O120, top-level sessions separate from the planner and builder sessions specify and implement the protected gate tests of EG.CSB.1, EG.CSB.2 and EG.CSB.4. EG.CSB.0 and EG.CSB.3 are not protected gates; their re-checks are made by a fresh session that has not seen the first result. A red-commit proof follows this procedure: the catalog-test step already exists on the branch; the pull request is ready for review (CI skips drafts); the red commit is pushed alone (with the owner's authorization when the branch differs from main under .github/); its completed CI run URL and conclusion are recorded before the green commit is pushed. Scratch commits that need CI run on scratch pull requests opened as ready for review, never merged, and closed after the run; their pushes need the owner's authorization when they differ from main under .github/.

| ID | Assertion | D/invariant | Maturity | Method | Proof class | Protected? / owner | Threshold | Evidence | Revalidation | Result |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| EG.CSB.0 | The method is complete and repeatable, and F-32 and F-33 are fixed | D.CSB.0; INV 3, 5, 8 | Specified to Coded | (1) A heading count: each of the 8 steps has Inputs, Outputs and Check subsections. (2) The method carries a worked example for F-32 and for F-33, each showing the case and the step that blocks it. (3) The record maps each material D1 finding (passes 1 to 5) to the step that closes it, or marks it not applicable with a reason. (4) Re-run: the builder derives unit 57's function list from its feature list at a pinned SHA and commits it; a fresh session that has not seen that list derives it again from a checkout of the pinned inputs SHA made before the builder's commit, so the builder's list is not in reach; the record names that checkout; the two lists are diffed. (5) The record lists every change that touches what D2's schema depends on, or states none | static | No / builder; re-run by a fresh session | 8 of 8 steps with all three subsections; both worked examples present; every D1 finding mapped; re-run diff empty; D2 dependency list present | `eg0-method-review.md` | Method text changes | `PENDING` |
| EG.CSB.1 | The catalog test passes on the real catalog, fails each broken variant at its named check, and is isolated from the checkout and from the rest of the job | D.CSB.1; INV 1-4 | Coded to Verified | 25 parametrized negative cases inside `tests/test_capability_catalog.py`, built in `tmp_path` at run time: unknown key, loosened schema, ownerless function, two owners, duplicate function ID, duplicate feature ID, duplicate gap ID, unknown owner unit, `DEFERRED` owner, `WITHDRAWN` owner, unresolved dependency, dependency cycle, active function depending on a withdrawn function, withdrawn feature keeping an active function, banned maturity key, banned value, mixed-case banned word, full-width banned word, F-gap removed, duplicate key, anchor or alias, more than one YAML document, non-string key, symlinked input, and `yaml` resolved from inside the checkout (check 7). Commit order: the tests land red, before the checks they exercise, by the red-commit procedure above. Step environment cases on scratch pull requests, each run with the exact step command and a broken catalog: `tests/yaml.py`; root `yaml.py` with `conftest.py`; root `pytest.ini` with `addopts = --co`; `tests/conftest.py` forcing a pass; `tests/__init__.py` patching `yaml.safe_load`; root `__init__.py` with `tests/__init__.py`; an empty `tests/__init__.py` with a committed unchecked-hash `.pyc`. Whole-job case on a scratch pull request with a broken catalog: a `tests/conftest.py`, loaded by a later step, that writes `PYTEST_ADDOPTS=--co` to `$GITHUB_ENV` and plants a `.pth` file in site-packages. The classifier is run on two scratch commits, one changing only `docs/capabilities/` and one changing only `units.yaml`. Scratch commits rename a plan with a small edit, re-case it to `.MD`, and rename it to `.markdown`; the step's file lists include each | unit | Yes / top-level gate-test session separate from the planner and builder (rows O116, O120) | Required CI on the D.CSB.1 head: baseline plus 25 of 25 negative cases pass, each asserting its named check; the red run's URL and conclusion are recorded; each of the 7 step environment cases and the whole-job case fails at the named check, and the step reports the expected number of tests run (never 0 collected), which also confirms `-c /dev/null` on the runner; plan is set both times; every renamed plan is listed | `eg1-catalog-test.md` | Catalog, schema, test or step changes | `PENDING` |
| EG.CSB.2 | 7.0.0 adds the three duties of Invariant 6 and nothing else, keeps every 6.0.0 rule, and validators, archive and adapters agree | D.CSB.2; INV 6, 8, 10 | Specified to Coded | (1) Line allowlist: before the builder edits, the gate-test session commits, per file, every line that may be removed and every exact line that may be added, for every non-code file in the activation file set: at least the standard; the `-v7` template, diffed against the `-v6` template; the `-v7` agent-team profile, diffed against the `-v6` profile; `docs/build-workflow.md`; `docs/plans/README.md`; `AGENTS.md`; the agent-contract manifest; and every adapter in the set. Allowed standard hunks: the intro paragraph, Document Control (version, supersedes, prior standard, templates, profile), Section 2 step 2, one Section 7 sentence, the Section 11 map bullet, the Section 11 template and profile link lines, and the Section 12 version sentences. A script word-diffs each file against its 6.0.0 base and fails on any removed or added line outside the list. (2) Obligation count: added sentences, whitespace-squashed and matched case-insensitively, that contain must, shall, should, require, requires, required, needs to, is to, will, never, always, only, cannot, may not or do not, or that start with an imperative verb, equal the allowlisted sentences. (3) Mutation tests, written red before the rules: every code of Section 8.3, including `VERSION_ROW_MISSING` for a hidden version row and `MAP_COLUMNS` for a missing Deliverable column; versions 7.0.1, 8.0.0, 6.0.1 and 7.0.0-rc (each `VERSION_UNKNOWN`); a 7.0.0 plan changed to 6.0.0 (`VERSION_CHANGE`); a loosely spelled 7.0.0; a 7.0.0 plan missing each 6.0.0 marker; a 7.0.0 plan hiding a decision line; a 6.0.0 plan and a 7.0.0 plan each deleting, reopening or re-wording a closed decision, or with a revised time that does not move forward; an unedited 6.0.0 plan passing after `CURRENT_VERSION` moves; a 6.0.0 plan without a map (passes); the `-v7` template and the standard's scaffold passing the columns-only map check with placeholders; a bundle version mismatch; each extra binding form of `CURRENT_VERSION` and `KNOWN_VERSIONS`, `globals`, `setattr` and `exec` in the lint, and a changed value; an edited row O107; a changed `-v6` template, `-v6` profile or 6.0.0 archive. (4) `git hash-object` of the archive equals blob `b89cb718dbdb27869e21f1bcd8f68a2344288328`. (5) Before the edit, the gate-test session runs two searches at the activation base, outside `docs/evidence/`, `docs/archive/` and plans that declare 6.0.0: every line containing `6.0.0`, `-v6` or `v6.md`; and every occurrence of the SHA-256 of the 6.0.0 standard, the `-v6` template and the `-v6` profile. It commits the historical list, each entry with one reason class: unrelated version string, file name that stays, frozen file, or CI step label. After the edit, every match is in the activation file set or on that list | static | Yes / top-level gate-test session separate from the planner and builder (rows O116, O120) | Allowlist script passes for every file; obligation count equal; every mutation fails with its code; archive hash equal; every match listed with its reason class; all required checks success | `eg2-activation-review.md` | Any later change to the standard, template or validators | `PENDING` |
| EG.CSB.3 | A hand-written map for one real unit follows the written rules, row by row | D.CSB.2; INV 5, 9 | Specified to Coded | Order: D2 seed merged, then unit 57 (File Manager) catalog entries merged, then the dry run, before activation. The builder fills unit 57's map at pinned SHAs; every `READY` or `BLOCKED` cites the catalog line and `units.yaml` line for each condition, and every row names its deliverable. The unit, or a written variant, must include a same-unit dependency, a dependency on another unit that is not `CLOSED`, and a proposed owner. The map is added as a fixture at `tests/fixtures/capability-map/unit57-map.md`, outside the protected test files, and the map rule must pass it. A fresh session re-derives each row from a checkout of the same SHAs made before the builder's commit, so the builder's map is not in reach, and the record names that checkout | static | No / builder; re-derived by a fresh session | Every condition cites a line at the SHAs; the fixture passes the map rule; the two maps agree on every row, or each difference is fixed in the template text and the dry run repeated; go or no-go recorded | `eg3-dry-run-map.md` | Template map text changes | `PENDING` |
| EG.CSB.4 | The rollback of Section 14 (standard 8.0.0) restores the 6.0.0 rules without the map, keeps every 6.0.0 rule, archives 7.0.0 and keeps 7.0.0 packets valid | D.CSB.2; INV 10 | Specified to Coded | On a scratch pull request from the D.CSB.2 head, apply the rollback of Section 14 and run every required validator. The gate-test session writes the fixtures and the test part of the rollback. Fixtures: a 6.0.0 plan passes; a 7.0.0 plan without a map fails `MAP_MISSING`; a 7.0.0 plan missing a 6.0.0 marker fails; a revised 7.0.0 plan that keeps 7.0.0 passes; a 7.0.0 plan changed to 6.0.0 fails (`VERSION_CHANGE`); a new plan declaring 8.0.0 without a map passes; a renamed 7.0.0 plan declaring 8.0.0 passes; a plan declaring 9.0.0 fails (`VERSION_UNKNOWN`); the 7.0.0 archive's blob equals the activated 7.0.0 standard's blob; a second binding of `CURRENT_VERSION` fails | static | Yes / top-level gate-test session separate from the planner and builder (rows O116, O120) | Required validators pass on the rollback head; the ten fixtures behave as stated | `eg4-rollback-drill.md` | Any change to D.CSB.2 | `PENDING` |

### Protected Gate Ownership

| Gate/path | Builder | Specification owner | Test implementer | Approver/CODEOWNER | Independence result/evidence |
| --- | --- | --- | --- | --- | --- |
| EG.CSB.1 / `tests/test_capability_catalog.py` | D.CSB.1 builder session (CI wiring only) | Planner session (Section 8.3 and EG.CSB.1 of this plan) | Top-level gate-test session, separate from the planner and builder sessions; writes the whole file | Repository owner (merge) | Independent by session (rows O116, O120); `eg1-catalog-test.md` names all three sessions and records the red and green runs |
| EG.CSB.2 / `tests/test_lint_plan_template.py`, `tests/test_validate_plan_standard_v6.py`, `tests/test_check_agent_contract.py`, `tests/test_build_phase_adapters.py` | D.CSB.2 builder session | Planner session (Section 8.3 and EG.CSB.2 of this plan) | Top-level gate-test session, separate from the planner and builder sessions | Repository owner (merge) | Independent by session (rows O116, O120); `eg2-activation-review.md` names all three sessions and records the red and green runs |
| EG.CSB.2 / standard, template, validators, adapters | D.CSB.2 builder session | Planner session (EG.CSB.2 of this plan) | Top-level gate-test session, which commits the line allowlist before the edit | Repository owner (merge) | Independent by session (rows O116, O120); recorded in `eg2-activation-review.md` |
| EG.CSB.4 / rollback fixtures and the test part of the rollback | D.CSB.2 builder session (non-test part of the rollback) | Planner session (Section 14 and EG.CSB.4 of this plan) | Top-level gate-test session, separate from the planner and builder sessions | Repository owner (merge) | Independent by session (rows O116, O120); recorded in `eg4-rollback-drill.md` |

Separate sessions hold the planner, builder and gate-test roles, and the owner approves by merge (row O116). The gate-test sessions, the final Full Context Review and the final security pass are top-level sessions the owner starts; intermediate review passes may be subagents of the planner session, and each record names its agent ID and parent session (row O120). Sessions may run on the same model. Validators do not yet check identities (exception D, row O90, expiring 2026-12-11), and the owner and agents share one GitHub account, so independence is shown by session records, not by account.

## 14. Rollback

- D.CSB.0: revert its pull request. D2 then waits again (O105).
- D.CSB.1: revert its pull request, except the plan-lint file-list changes (`--no-renames`, `T` and the `:(icase)` and `.markdown` pathspecs), which stay so the rename gap does not reopen. The owner merges it, and each push needs the owner's authorization because it touches .github/. Nothing else reads the test.
- D.CSB.2: before activation, withdraw the pull request. After activation, rollback is a reviewed successor version under standard Section 12, because removing a required packet field is a major change: standard 8.0.0, whose text is the 6.0.0 text with its version fields updated. One pull request archives the exact 7.0.0 bytes, restores the 6.0.0 template and workflow content as the `-v8` files, and moves the validator pins. Kept parts: the lint's known-version set, then holding 6.0.0, 7.0.0 and 8.0.0; every 6.0.0 rule for plans of 6.0.0 or later; `VERSION_CHANGE` (never lower) and `VERSION_UNKNOWN`; the map rule for 7.0.0 plans; and the validator's `CURRENT_VERSION` and `KNOWN_VERSIONS` checks, with `CURRENT_VERSION` set to 8.0.0. The tests of the kept parts are kept, and the gate-test session makes the test part of the change. A ledger row activates 8.0.0, supersedes the 7.0.0 activation row and keeps it. Packets written under 7.0.0 keep 7.0.0 and their map; new plans declare 8.0.0 and need no map. EG.CSB.4 drills this before activation.
- Order: D.CSB.2 first, then D.CSB.1, then D.CSB.0. D.CSB.2 does not read the catalog test, so each can be reverted alone.
- Authority: the repository owner triggers and merges every rollback except D.CSB.0's.

## 15. Residual Risks and Deferred Work

| Risk/work | Severity | Control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |
| Gate independence rests on separate sessions, not separate people or accounts (row O116) | Low | Session records in each gate's evidence; tests red before code in required CI; allowlist before the edit | Repository owner | 2027-01-31 | Closure of this plan |
| Exceptions B, C and D (O90, O107) expire 2026-11-02 and 2026-12-11; exception D covers the identity validators | Medium | Activation only after an owner row closes or extends B, C and D together (Section 2) | Repository owner | 2026-11-02 | D.CSB.2 activation |
| Map content is not machine-checked (OD-1; exception OD-2) | Medium | Reviewer reconstructs the map from the same commit, as a 7.0.0 duty; EG.CSB.3 | Repository owner | 2027-01-31 | Selector plan |
| Catalog, test, `units.yaml`, requirements files or classifier edited by an agent merge | Medium | Owner-merge holds (rows O114, O117), text rules | Repository owner | 2027-01-31, or code-owner review enforced | Selector plan |
| Shared requirements install accepts option lines such as `--index-url` (SEC6-1, T2-7) | Medium | Row O117 owner-merge hold on both requirements files; OD-4 | Repository owner | 2027-01-31 | CI-hardening plan |
| The other CI steps run Python without `-I` and run pull-request code; they cannot reach the catalog test, which runs before them, but can affect other checks | Medium | Owner review of .github/; OD-4 | Repository owner | 2027-01-31 | CI-hardening plan |
| The pip cache restored by `actions/setup-python` can carry a tampered package into steps other than the catalog test | Low | The catalog step reinstalls without the cache; OD-4 class | Repository owner | 2027-01-31 | CI-hardening plan |
| A renamed plan is linted as added, without comparison to its old path, so a rename can drop closed decisions; a plan moved out of `docs/` leaves the plan rules | Low | It must declare the active version; plan review | Plan reviewer | 2027-01-31 | First packet after 7.0.0 |
| Intermediate review passes are subagents of the planner session (row O120) | Low | Records name agent and parent; final review and gate-test sessions are top-level | Repository owner | Closure of this plan | Closure of this plan |
| After activation, the map rule lives in `lint-plan-template.py` | Low | Row O121: a pull request touching `scripts/lint-*` or `scripts/check-*` is owner-merged; the validator's `CURRENT_VERSION` and `KNOWN_VERSIONS` checks | Repository owner | 2027-01-31 | Closure of this plan |
| A material revision that keeps an old version skips the map rule | Low | Plan review | Plan reviewer | 2027-01-31 | First packet after 7.0.0 |
| No pilot before the map is required | Medium | EG.CSB.3; the first packet after 7.0.0 is reviewed for usability; a no-go reopens the template text by a successor change | Platform Architecture | 2027-01-31 | First packet after 7.0.0 |
| ID immutability is not machine-checked | Low | Reviewer and owner at merge | Repository owner | 2027-01-31 | Selector plan |
| `READY` goes stale, or is read as permission to build | Low | Snapshot SHAs; Invariant 9; Preflight stops only | Planner and Builder | None | First packet after 7.0.0 |
| At 2027-01-31 rows O112 to O115 and O117 expire; with O113 lapsed, an active 7.0.0 would breach its own Section 8 | Medium | The owner extends them by row, or the selector and CI-hardening plans land first (Execution authorization preflight) | Repository owner | 2027-01-31 | Owner decision |
| Deferred: CI-hardening plan. One plan for the shared CI install: a hash-locked install (`--require-hashes`), `-I` on every Python step, and a test-loader policy. The 1.3.x branch work is its input | n/a | Trigger: RS-1 merges | Platform Engineering | 2027-01-31 | Separate plan |
| Deferred: selector and catalog-validator plan. Trigger: a reviewer records a map error in two packets, or hand-filling takes longer than a review pass | n/a | Inputs: R6-1 to R6-9, SEC6-2, SEC6-3, SEC5-2 of revision 2.3.2 | Platform Architecture | 2027-01-31 | Separate plan |

Carried findings. The finding history of revisions 1.0.0 to 1.3.6 carries forward under RS-2; each record is in `docs/evidence/capability-spec-cs1b/` or on its `cs1b-sec-pass-rev*` branch. Rows O100, O111, O118, O119 and O123 acknowledge them; none is accepted.

| Group | Disposition in 2.5.0 |
| --- | --- |
| Tier 2 pass 1 on 1.0.0 (T2-1 to T2-27) | Fixed: T2-1, T2-2, T2-3, T2-4, T2-5, T2-6 (now by the isolation flags of Section 11, not by `-I` alone), T2-8, T2-9, T2-11, T2-12, T2-13 and T2-20 (disposition field, `DEFERRED` owner and withdrawn-dependency checks, Section 8.3), T2-14, T2-15, T2-16, T2-17, T2-18, T2-21, T2-22, T2-24. Accepted under OD-4: T2-7, T2-27. Owner items outside this plan: T2-19, T2-25. Notes only: T2-26. To confirm at review: T2-10, T2-23 |
| Tier 2 pass 2 and security passes on 1.1.0 to 1.3.6 (P2, SR, F, N, S7, T, R136 series) | Findings on the refusal step, pip checks, test-loader refusal and packet detection outside the lint's plan rule fall away with that design (rows O111, O118). R136-1: the version is read from visible text only (Section 8.3). R136-2: this plan has one Standard version row, and the rule counts visible rows only. R136-3: the bundle validator parses the lint and checks its single `CURRENT_VERSION` assignment against the standard (Section 3.1), so an agent-merged change to the constant fails CI. R136-4: covered by the residual rows above. R136-5: withdrawn with the pip design. R136-6: the step runs the catalog test alone, first in the job, with the flags of Section 3.1; its read set is the catalog, its schema and `units.yaml`. From the rev135 and rev136 records: S7-6 (packet detection by the classifier) and S7-7 (citation read at the base) passed and concern the dropped packet-detection design; T-1 (`python3 -m pip` without `-I`) is answered by `python3 -I -m pip` in the step; T-2 (earlier code replaces `yaml`) is answered by running the step first in the job and by check 7; T-3 (a fake `pip` on the path) is answered because nothing runs before the step except SHA-pinned actions and held inputs; T-5 (sibling imports) does not apply, because the test imports only the standard library, PyYAML and jsonschema; T-6 and T-8 (packet key detection and `AGENTS.md` matching) fall away with the dropped key design, because the map rule uses the lint's `is_plan`; T-7 (type change to a symbolic link) is answered by the loader's symlink refusal for inputs and stays a residual for plan files; T-9 (symbolic-link parent directory) is answered by refusing an input whose resolved path differs from its path |
| Carried by row O101 from revision 2.3.2 | SEC6-1 under OD-4; R6-7 is settled by catalog check 3 and EG.CSB.1; R6-1 to R6-6, R6-8, R6-9, SEC6-2, SEC6-3 and SEC5-2 moved, still open, to the deferred selector plan by row O122; none accepted |

## 16. Evidence Manifest

| Evidence | D/EG | Packet rev | Proof | Commit/image | Target | UTC | Captured by | Invocation | Hash/ID | Retention | Result | Limits |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `eg0-method-review.md` | D.CSB.0/EG.CSB.0 | 2.5.0 | static | pending | repository | pending | builder; fresh re-run session | heading count; F-32 and F-33 examples; D1 finding map; re-run diff; D2 dependency list | pending | repository lifetime | `PENDING` | one unit |
| `eg1-catalog-test.md` | D.CSB.1/EG.CSB.1 | 2.5.0 | unit | pending | GitHub Actions, Python 3.12 | pending | gate-test session; CI run links | the step command of Section 3.1 on the red and green commits; step environment, whole-job, classifier and rename scratch pull requests | pending | repository lifetime | `PENDING` | form only, not meaning |
| `eg2-activation-review.md` | D.CSB.2/EG.CSB.2 | 2.5.0 | static | pending | D.CSB.2 pull request head | pending | gate-test session and builder; CI run links | allowlist script; obligation count; lint and validator mutations; archive hash; scoped search; checks on head | pending | repository lifetime | `PENDING` | independent by session (row O116) |
| `eg3-dry-run-map.md` | D.CSB.2/EG.CSB.3 | 2.5.0 | static | pending | repository | pending | builder; fresh re-derivation session | unit 57 map with cited lines; fixture run; fresh re-derivation | pending | repository lifetime | `PENDING` | one unit |
| `eg4-rollback-drill.md` | D.CSB.2/EG.CSB.4 | 2.5.0 | static | pending | scratch pull request from the D.CSB.2 head | pending | gate-test session; CI run link | rollback applied; required validators; ten fixtures | pending | repository lifetime | `PENDING` | drill, not a live rollback |

### Review Manifest

Counts start fresh for revision 2.0.0 and its revisions: the owner's RS-2 approval is in the review record (PD-2). Tier A cap: 5 builder iterations and 11 review passes. Pass 1 and the final pass are Full Context Reviews. One security pass is reserved for each of the plan, D.CSB.1 and D.CSB.2; the D.CSB.1 security pass also reviews the D2 seed (row O101 item 3). D.CSB.0 keeps its own Tier B count (3 / 5).

| Seq | Counter | Role / security-pass status | Pass type | Packet hash | Candidate SHA | Reviewer / independence | Scope | Findings/status | Cost/budget | Verdict | UTC | Evidence |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | Tier A review pass 1 of 11 | Reviewer (Tier 2); subagent `agent-a46bc81aa45a386c5` of the planner session | Full Context Review | plan blob `c8678bd936e9df8b073ef2479cd606a38a8a8571` | `2d270d3a` | Took part in no earlier pass; not the planner | Revision 2.2.0 and the carried findings | 15 material, 6 optional; answered in 2.3.0; acknowledged by row O119 | N/A | `CHANGE_REQUEST` | 2026-10-23 | `plan-review-rev220-pass1-2026-10-23.md` |
| 2 | Tier A review pass 2 of 11 | Security Reviewer (required plan pass); subagent `agent-a8d8271837726748b` of the planner session | Full security pass | plan blob `c8678bd936e9df8b073ef2479cd606a38a8a8571` | `2d270d3a` | Separate from Seq 1 and the planner | Revision 2.2.0 | 11 material; answered in 2.3.0; M2 decided by row O117; acknowledged by row O119 | N/A | `PASS_WITH_FIXES` | 2026-10-23 | `plan-security-pass-rev220-2026-10-23.md` |
| 3 | Tier A review pass 3 of 11 | Reviewer (Tier 2); subagent `agent-abb4b77f1572eceb9` of the planner session | Full Context Review | plan blob `61c3b6e59273e475d3b5d094491e182252d5903f` | `4ae1cc97` | Took part in no earlier pass; not the planner | Revision 2.3.0 | 2 High, 11 Medium/Low; answered in 2.4.0; acknowledged by row O119 | N/A | `CHANGE_REQUEST` | 2026-10-23 | `plan-review-rev230-pass3-2026-10-23.md` |
| 4 | Tier A review pass 4 of 11 | Security Reviewer; subagent `agent-ab71474154dec0fbb` of the planner session | Delta security pass | plan blob `61c3b6e59273e475d3b5d094491e182252d5903f` | `4ae1cc97` | Separate from Seq 3 and the planner | Revision 2.3.0 security fixes | 2 Medium, 5 Low; answered in 2.4.0; acknowledged by row O119 | N/A | `PASS_WITH_FIXES` | 2026-10-23 | `plan-security-pass-rev230-pass4-2026-10-23.md` |
| 5 | Tier A review pass 5 of 11 | Reviewer (Tier 2); top-level session `1a4eacb7-45b3-454f-878d-be3820c3541c` the owner started (row O120) | Full Context Review | plan blob `a314bd89ea3862b4c862baa48285b13e3d8678a8` | `b68f0f46` | No part in Seq 1 to 4; not the planner | Revision 2.4.0 | 12 material; answered in 2.5.0; F10 decided by row O122; acknowledged by row O123 | N/A | `CHANGE_REQUEST` | 2026-10-23 | `plan-review-rev240-pass5-2026-10-23.md` |
| 6 | Tier A review pass 6 of 11 | Security Reviewer; top-level session `282aca0e-744c-43cf-a3ca-bb14d6deb443` the owner started (row O120) | Full security pass | plan blob `a314bd89ea3862b4c862baa48285b13e3d8678a8` | `b68f0f46` | Separate from Seq 5 and the planner | Revision 2.4.0 | 1 Medium, 7 Low; answered in 2.5.0; the agent-merge conflict decided by row O121; acknowledged by row O123 | N/A | `PASS_WITH_FIXES` | 2026-10-23 | `plan-security-pass-rev240-pass6-2026-10-23.md` |
| 7 | Tier A review pass 7 of 11 | Reviewer (Tier 2); top-level session the owner starts (row O120) | Full Context Review | pending | pending | No part in Seq 1 to 6; not the planner | Revision 2.5.0 | pending | N/A | `PENDING` | pending | pending |
| 8 | Tier A review pass 8 of 11 | Security Reviewer; top-level session the owner starts (row O120) | Full security pass | pending | pending | Separate from Seq 7 and the planner | Revision 2.5.0 | pending | N/A | `PENDING` | pending | pending |

The plan is at builder revision 4 of 5 under RS-2: a builder revision is each plan revision that answers review findings (2.3.0 answered Seq 1 and 2; 2.4.0 answered Seq 3 and 4; 2.5.0 answers Seq 5 and 6). One builder revision remains; at the cap the plan stops and reports every open finding to the owner (standard Section 7). The Packet hash column records the plan file's git blob at the reviewed commit. Seq 7 and 8 run as top-level sessions so that, if clean, they serve as the final Full Context Review and the final security pass (row O120). Standard Section 8 forbids an exception that overrides a security constraint, so the security pass is not waivable.

### Execution authorization preflight

| Authority class | Command/resource scope | Identity | Expiry | Current-session evidence | Status |
| --- | --- | --- | --- | --- | --- |
| Restart row RS-1 and redesign approval RS-2 | owner merge | repository owner | N/A | row O110 and the RS-2 record, merged in pull request #732 | `PRESENT` |
| Merge of any pull request that changes `docs/capabilities/`, the catalog test, `units.yaml`, either requirements file or the CI classifier script | owner merge | repository owner | N/A | none | `AUTHORIZATION_REQUIRED` |
| Every push of the D.CSB.1 branch, its revert branch, and the scratch branches built on it for EG.CSB.1 (each differs from main under .github/) | each push, or a push class the owner names | repository owner | per message | none | `AUTHORIZATION_REQUIRED` |
| Merge of D.CSB.1, and of its revert | owner merge (.github/) | repository owner | N/A | none | `AUTHORIZATION_REQUIRED` |
| Merge of the 7.0.0 activation (D.CSB.2) | owner merge only; an agent never merges it | repository owner | N/A | none | `AUTHORIZATION_REQUIRED` |
| D.CSB.2 rollback: the successor pull request and its ledger row | owner merge only | repository owner | N/A | none | `AUTHORIZATION_REQUIRED` |
| Action before the 2027-01-31 expiries of rows O112 to O115 and O117 | extension rows, or confirmation that the deferred plans have landed | repository owner | 2027-01-31 | none | `AUTHORIZATION_REQUIRED` |
| Closing or extending exceptions B, C and D (rows O90, O107) before D.CSB.2 activates | one owner-merged ledger row covering all three | repository owner | 2026-11-02 | none | `AUTHORIZATION_REQUIRED` |
| Agent merge of D.CSB.0 under row O89 (confirmed by row O121) | the owner's interactive turn naming the pull request, and O89's other conditions | repository owner | per pull request | none | `AUTHORIZATION_REQUIRED` |
| Acknowledgement of review passes 5 and 6 (row O119 item 4) | owner merge | repository owner | N/A | row O123, pull request #736 | `PRESENT` |
| Starting the top-level sessions for review passes 7 and 8 and for every gate-test session (row O120) | the owner opens each session | repository owner | per session | none | `AUTHORIZATION_REQUIRED` |

Repository references describe the planned boundary but never replace interactive current-session authorization where `AGENTS.md` requires it.

### Closure readiness

- Exit Gates EG.CSB.0 to EG.CSB.4: `PENDING`.
- Required maturity: not met (Section 7).
- Rollback: specified; drilled by EG.CSB.4, a protected gate, before activation.
- Residual risks: listed in Section 15. Every owner decision is closed (PD-1 to PD-17).
- Closure record: not created.
