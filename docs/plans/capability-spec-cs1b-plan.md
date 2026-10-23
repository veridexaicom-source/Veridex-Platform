# Capability Specification Plan CS-1b (lean)

Revision 2.1.0 moves revision 2.0.0 to plan standard 6.0.0, which became active on 2026-10-22: new Document Control fields, a Decisions section, and a version shift, because 6.0.0 is now taken. The standard version this plan creates is therefore 7.0.0, and the version it archives is 6.0.0. The content is otherwise that of revision 2.0.0, which returns CS-1b to the lean design of revision 1.0.0. It fixes the defects that review found in 1.0.0, and states the CI weaknesses that predate this plan as accepted residuals instead of building defences for them here. Nothing in it is built, reviewed or approved.

## Document Control

| Field | Value |
| --- | --- |
| Status | `DRAFT` |
| Plan ID and revision | `CAPABILITY-SPEC-CS1B-PLAN` revision 2.1.0 (revision 2.0.0 moved to standard 6.0.0; lean redesign from revision 1.0.0, commit f810a00c) |
| Standard version | `VERIDEX-PLAN-STANDARD` 6.0.0 |
| Owner / approver | Platform Architecture / repository owner. Approval is the owner's merge of this plan's pull request after the reviews in Section 16, under `AGENTS.md` 2.1. Each open decision binds only through the record its Decisions entry names |
| Planner / model | Planning agent, Claude Code / `claude-opus-5-5` (Claude Opus 5.5) |
| Created / revised | 2026-10-22 01:06 UTC / 2026-10-23 00:50 UTC |
| Target | GitHub repository veridexaicom-source/Veridex-Platform: repository files and CI only; no cluster target |
| Ledger rows / parent / ID registry | `AGENTS.md`; `docs/plan-and-phase-standard.md`; `docs/evidence/gate-ledger.md` rows O90, O101, O104, O105, O109, O110, O111; review record `docs/evidence/capability-spec-cs1b/review-record-rs2-redesign-2026-10-22.md`; parent: `docs/evidence/capability-spec-cs1/archived-plan-rev-2.3.2-272cec4f.md`; registry: `docs/plans/capability-spec-cs1b-plan-id-registry.yaml` |
| Supersedes | Revisions 1.1.0 to 1.3.6 of this plan, not adopted (last head a79c738a, branch `claude/cs1b-plan-rev134-sec-findings`), and revision 2.0.0 (head `da377744`). Under row O101 item (1): D3 to D8, P1 to P15 and OD-1 to OD-5 of revision 2.3.2; D.CS.3 to D.CS.8 and EG.CS.3 to EG.CS.8 stay registered and are never reused |

Planner: revision 2.0.0 was drafted in Claude Cowork at the owner's request on 2026-10-22, with no model recorded. Revision 2.1.0 was revised and reissued in full by the planning agent in Claude Code on `claude-opus-5-5`, which takes responsibility for the whole packet as Planner (standard Section 1). This is not an independent review. Earlier revisions and their review records stay in git; this packet does not repeat them. The plan text below still names the open owner decisions by their labels OD-1 to OD-5; Decisions gives each its PD ID.

## Decisions

### Open Decisions

#### PD-5: (OD-1) Accept the risk that a wrong but well-formed map passes every tool?
- Decider: repository owner (an accepted risk needs its own ledger row)
- Needed by: D.CSB.2 merge

| Option | What it means | Ramifications (benefits, costs, risks, reversibility) |
| --- | --- | --- |
| A | Accept the risk as scoped: packets created after 7.0.0; control is reviewer reconstruction and EG.CSB.3; expiry 2027-01-31; closure when the selector plan merges or a new row extends it | Keeps the plan lean and buildable now. Relies on reviewers to catch a wrong map. Reversible by a later row or by building the selector |
| B | Do not accept; build machine checks of map content (the deferred selector) before 7.0.0 activates | Removes the risk, but brings back the tooling that 2.0.0 dropped after the 1.x design used all 11 review passes. Delays the map requirement. Hard to scope |

- Recommended: Option A — the control is concrete (reconstruction at every plan review) and the lean design depends on it. The recommendation does not decide.

#### PD-6: (OD-2) Grant a temporary exception to standard Section 8, so the READY/BLOCKED derivation is not machine-enforced?
- Decider: repository owner (only the owner approves an exception, standard Section 8)
- Needed by: D.CSB.2 merge

| Option | What it means | Ramifications (benefits, costs, risks, reversibility) |
| --- | --- | --- |
| A | Grant it as scoped: map rows and the derivation only, with structure still machine-checked; gates EG.CSB.2 and EG.CSB.3; expiry 2027-01-31; recorded in the 7.0.0 activation row | Lets 7.0.0 activate without a selector. The derivation is checked by people until expiry. Lapses by itself at expiry |
| B | No exception; D.CSB.2 machine-checks the derivation against the catalog and `units.yaml` | No exception needed, but adds a validator over two data files on a Tier A path, the machinery the lean design dropped. More review and build cost |

- Recommended: Option A — consistent with PD-5 option A; the exception is narrow and dated. The recommendation does not decide.

#### PD-7: (OD-3) Hold every pull request that changes `docs/capabilities/` or `tests/test_capability_catalog.py` for an owner merge?
- Decider: repository owner
- Needed by: D.CSB.1 merge

| Option | What it means | Ramifications (benefits, costs, risks, reversibility) |
| --- | --- | --- |
| A | A text hold as written, continuing row O101 item (3); expiry 2027-01-31, or earlier when code-owner review is enforced for those paths | Cheap and immediate. Relies on discipline: with one shared GitHub account, nothing proves who merged. Easy to end by a later row |
| B | Enforce it now with code-owner review in branch protection for those paths | Mechanical. Needs a branch-protection change that only the owner can make, and a second reviewer account to approve. Harder to undo quickly |

- Recommended: Option A — a text hold works now; option B is the better control and is the hold's closure condition, but it depends on an owner account change outside this plan. The recommendation does not decide.

#### PD-8: (OD-4) Accept SEC6-1 / T2-7 and the pre-existing Python steps without -I for this plan, and move them to one CI-hardening plan?
- Decider: repository owner (an accepted risk needs its own ledger row)
- Needed by: the first security pass of revision 2.1.0

| Option | What it means | Ramifications (benefits, costs, risks, reversibility) |
| --- | --- | --- |
| A | Accept them as written, expiry 2027-01-31; the CI-hardening plan of Section 15 owns the fix | This plan can proceed. The weaknesses stay on every CI step until the hardening plan lands. Ends by expiry or when the hardening plan merges |
| B | Fix them inside this plan: hash-locked install, -I on every Python step, a test-loader policy | Closes them, but brings back the 1.x CI-defence design that used all 11 review passes, and widens the `.github/` change |

- Recommended: Option A — the weaknesses predate this plan and affect every CI step, so one dedicated plan should own them. The recommendation does not decide.

#### PD-9: (OD-5) Grant a solo-developer exception, so one developer writes, runs and records EG.CSB.0 to EG.CSB.3?
- Decider: repository owner (only the owner approves an exception, standard Section 8)
- Needed by: the first review pass of revision 2.1.0

| Option | What it means | Ramifications (benefits, costs, risks, reversibility) |
| --- | --- | --- |
| A | Grant it as written: gates made mechanical; tests committed red before code; gates run in required CI; the EG.CSB.2 allowlist committed before the edit; a cold re-check after at least one day; scope this plan's exit gates only; expiry 2027-01-31 | One person can build the plan. Independence comes from CI and time-separated re-checks, which is weaker than separate authors. Section 13 stays as written |
| B | No exception; separate sessions (separate AI sessions, as this repository already uses for reviews) specify and implement each protected gate test | Meets standard Section 8 independence without an exception on security-controlling gates. Needs more sessions, and Section 13's ownership table is revised to name them |

- Recommended: Option B — the gates guard security-controlling paths, and separate sessions give real independence at little cost; option A remains workable if the owner prefers one developer. The recommendation does not decide.

### Closed Decisions

| ID | Decision | Chosen option | Decided by / binding record | Closed (UTC) |
| --- | --- | --- | --- | --- |
| PD-1 | (RS-1) Restart CS-1b on revision 2.0.0 and lift the pause? | Restart; row O110 supersedes item (2) of row O109 for CS-1b | Repository owner / row O110, pull request #732 | 2026-10-23 00:41 UTC |
| PD-2 | (RS-2) Treat revision 2.0.0 as a redesign of 1.x with fresh Tier A counts? | Yes; counts start fresh and the 1.x history carries forward | Repository owner / review record `docs/evidence/capability-spec-cs1b/review-record-rs2-redesign-2026-10-22.md`, merged in pull request #732 | 2026-10-23 00:41 UTC |
| PD-3 | (RS-3) Acknowledge every security finding of the 1.x passes? | Acknowledged; findings on the dropped design withdrawn with it; none accepted | Repository owner / row O111, pull request #732 | 2026-10-23 00:41 UTC |
| PD-4 | In what order is the work done? | Method (D.CSB.0), then the CS-1a D2 catalog, then D.CSB.1, then D.CSB.2 | Repository owner / row O105, pull request #724 | 2026-10-22 09:23 UTC |

## 1. Objective

Every new or materially revised plan packet carries a Capability and Function Map: the functions the unit owns, drawn from one catalog, each marked ready or blocked with a reason.

- The capability specification method, which says how catalog entries and the map are written, is built first (D.CSB.0, row O105).
- The catalog is checked by a test in the required Fast validations job (D.CSB.1).
- Standard 7.0.0, the template and the build workflow each name the map in one place. A plan added under `docs/plans/` that lacks it fails a structural check (D.CSB.2).
- Nobody runs a tool to produce the map. The planner fills it by hand before plan review, against a recorded repository revision. The plan reviewer reconstructs it, as a duty the 7.0.0 text states. A later Builder only confirms it is present and rechecks current dependency closure.

## 2. Preconditions and Dependencies

Row O110 restarted CS-1b on 2026-10-23 00:41 UTC (PD-1). It supersedes item (2) of the pause row O109 for CS-1b.

| Dependency | Required state | Evidence | Today |
| --- | --- | --- | --- |
| Restart of CS-1b | Owner-merged row RS-1 that withdraws or supersedes the pause proposal, as its own rollback clause allows | `docs/evidence/gate-ledger.md` | Done: row O110 (PD-1) |
| Fresh review count | Owner approval RS-2, recorded in this plan's review record, that treats 2.0.0 as a redesign. Standard Section 7: counts follow the packet, and only an owner-approved split, redesign or higher cap starts a new boundary | Review record | Done: RS-2 recorded (PD-2); the 1.x count of 11 of 11 stays on record |
| Order of work | Row O105: method (D.CSB.0), then the CS-1a D2 catalog, then D.CSB.1, then D.CSB.2 | Row O105, merged in PR #724 | Binding |
| CS-1a D2 catalog with schema and seed | Merged, its Exit Gates passed; Coded | D2 closure evidence | Not started; waits for D.CSB.0 |
| Units list | `docs/verification/units.yaml` present with unit states | File on main | Present |
| CI wiring | Every push of the D.CSB.1 branch and its merge need the owner (.github/; `AGENTS.md` Section 12 and "Agent Merges During App Build") | Session authorization | Not requested |

Owner decisions this plan needs are in Decisions: PD-1 to PD-4 are closed, and PD-5 to PD-9 (OD-1 to OD-5) are open. Work that an open decision blocks does not start until it closes.

## 3. Scope

### 3.1 In Scope

- D.CSB.0 The method. `docs/capability-specification-method.md`: the eight steps, the function template, the trace format, how a unit packet uses the catalog, and how the method changes. Input: the D1 text, blob 4d8610a8 at commit 753e22e1, not approved. Fix F-32 (Step 3 duplicate-function clause against the Step 6 same-unit rule) and F-33 (a feature without functions leaves no trace row). Tier B, with its own count: 3 builder iterations and 5 review passes.
- D.CSB.1 The catalog test. `tests/test_capability_catalog.py` checks the CS-1a catalog against its schema and `docs/verification/units.yaml` (Section 8.3). CI wiring:
    - one new step in Fast validations, after "Unit-test the plan linters and ingestion contracts" and under the same condition, running `python3 -I -m pytest -q tests/test_capability_catalog.py`;
    - `docs/capabilities/*`, `docs/verification/units.yaml` and `tests/test_capability_catalog.py` added to the plan class of `.github/scripts/classify-ci-changes.sh`.
- D.CSB.2 Standard 7.0.0. The map becomes a required part of every new or materially revised packet:
    - Standard Section 2 step 2 (Expand) and Section 11 name the map. Section 7 states the plan reviewer's duty to reconstruct it. Section 7 capability rows cite catalog function IDs.
    - The template gets a required `### Capability and Function Map` subsection under Section 6 (Section 8.1 here), so the sixteen numbered headings stay.
    - `docs/build-workflow.md`, Expand: the planner fills the map before plan review. Preflight: the Builder confirms the map is present and rechecks current dependency closure, and never rewrites it.
    - `scripts/lint-plan-template.py` gets the map rule of Section 8.3, and the 6.0.0 archive is added to its archived-standards set. Mutations go in `tests/test_lint_plan_template.py`, written red before the rule they test.
    - `scripts/validate-plan-standard-v6.py` moves its pins, version snippets, archive path and activation-row text to 7.0.0, with a baseline and mutations. File names stay, so `ci.yml` needs no change in D.CSB.2.
    - The activation file set: every file that restates the version or pins standard files, found by git grep for 6.0.0 and `VERIDEX-PLAN-STANDARD` at the activation base and listed in the EG.CSB.2 record. This includes the 6.0.0 archive, `AGENTS.md`, the agent-team profile, `scripts/check-build-phase-adapters.py`, `scripts/check-agent-contract.py` and its manifest, and the activation ledger row.

### 3.2 Out of Scope

- A selector, a catalog validator script, CODEOWNERS lines, mutation branches (revision 2.3.2 D3 to D5, P1 to P15).
- The CI defences of revisions 1.3.x: the requirements-file refusal step, the pip version allowlist, the test-loader refusal, and plan detection outside `docs/plans/`. They stay on their branch as input to the CI-hardening plan (Section 15).
- Any .github/ change other than the step and classifier patterns of D.CSB.1.
- A pilot gate, machine validation of map content (OD-1), and filling the catalog for every unit.
- Any change to the maturity states, lifecycle steps, review caps or closure rules.
- Turning on code-owner review in branch protection.

### 3.3 Prohibited Shortcuts

- Do not put maturity, completion or unit-state claims in the catalog.
- Do not treat the map as approval of scope; the approved packet decides.
- Do not give a function two owners, or present a proposed owner as approved.
- Do not fill or rewrite the map during a build invocation, and do not read `READY` as permission to build.
- Do not let an agent merge a pull request that changes `docs/capabilities/` or the catalog test (OD-3), or the 7.0.0 activation.
- Do not add a rule to the standard, template or workflow beyond the map requirement and the reviewer duty; EG.CSB.2 checks it.
- Do not edit a protected gate test in the same pull request, by the same session, as the code it guards.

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
| Build Preflight map check | Builder | Every build invocation | Approved packet, current `units.yaml` and closure records | Map present; current dependency closure confirmed, or a stop | Preflight stop | `MODIFIED` |
| Catalog test | CI (Fast validations) | A change to the catalog, `units.yaml`, the test, or another plan-class path | Catalog, schema, `units.yaml` | Pass, or a named failing check | Required check failure | `NEW` |
| Map rule | `lint-plan-template.py` | Every added or changed `docs/plans/*.md` | Plan text | Pass, or a named code (Section 8.3) | Required check failure | `MODIFIED` |

## 5. Invariants

1. The catalog makes no maturity, completion or unit-state claim.
2. Every function has exactly one owning unit, which exists in `units.yaml` and, for an active function, is not `WITHDRAWN`.
3. Catalog identifiers are immutable: never renumbered, reused or removed.
4. Dependencies resolve and form no cycle.
5. The map is advice. The approved packet decides a unit's scope.
6. The 7.0.0 change adds the map requirement and the reviewer's reconstruction duty, and nothing else.
7. A pull request that changes `docs/capabilities/` or `tests/test_capability_catalog.py` is owner-merged while OD-3 binds. This is a text hold, not a mechanical lock.
8. Neither the method nor the catalog redefines the maturity states, the lifecycle or closure.
9. `READY` and `BLOCKED` describe a planning snapshot at a recorded commit. They never authorize a build; Preflight establishes current eligibility, and a Builder never rewrites an approved map.
10. A plan added under `docs/plans/` after activation declares the active standard version, so it cannot skip the map by declaring an older one.

## 6. Deliverables

| ID | Outcome | Owner/layer/path | Dependencies | Risk/auth | Gate-test owner | Tests | Maturity | Exit Gate | Evidence | IIR | Repair | Closure |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| D.CSB.0 | The method is rewritten from the D1 text with F-32 and F-33 fixed, complete enough that a cold re-run on one input set gives the same function list | Platform Architecture; `docs/capability-specification-method.md` | None; built first (O105) | Tier B; not security-controlling; agent merge after review under `AGENTS.md` | Developer (OD-5) | Step heading count; worked examples for F-32 and F-33; cold re-run on unit 57 | Specified to Coded | EG.CSB.0 | `eg0-method-review.md`; static | Document only; re-runs are read-only | Revert the pull request | EG.CSB.0 `PASS` |
| D.CSB.1 | The catalog test runs in the required job whenever the catalog or the unit states change | Platform Architecture; `tests/test_capability_catalog.py`; one step in `.github/workflows/ci.yml`; three patterns in `.github/scripts/classify-ci-changes.sh` | CS-1a D2 | Tier A; owner merge and owner-authorized pushes (.github/); security pass (Section 16) | Developer (OD-5); tests committed red first | Baseline on the real catalog; 10 parametrized negative cases (EG.CSB.1) | Coded to Verified | EG.CSB.1 | `eg1-catalog-test.md`; unit | Offline, deterministic, no clock, no network | Revert the pull request (owner merge) | EG.CSB.1 `PASS` |
| D.CSB.2 | Standard 7.0.0 requires the map and the reviewer duty, and the template, workflow, validators, archive and adapters agree | Platform Architecture; the standard, its 6.0.0 archive, the template, `docs/build-workflow.md`, `scripts/lint-plan-template.py` and tests, `scripts/validate-plan-standard-v6.py` and tests, and the activation file set (Section 3.1) | D.CSB.1 | Tier A; owner merge only (standard Section 12 item 6); OD-1; OD-2; security pass (Section 16) | Developer (OD-5); mutations committed red first | Hunk allowlist script; obligation count; validator mutations; archive hash; version grep; unit 57 fixture | Specified to Coded | EG.CSB.2, EG.CSB.3 | `eg2-activation-review.md`, `eg3-dry-run-map.md`; static | One activation pull request; the archive is the exact 6.0.0 bytes | Successor pull request and ledger row (standard Section 12) | EG.CSB.2 and EG.CSB.3 `PASS`, owner merge |

All evidence files are under `docs/evidence/capability-spec-cs1b/`.

### 6.1 ID registry

Scope CSB. D.CSB.0 to D.CSB.2 and EG.CSB.0 to EG.CSB.3 are registered in `docs/plans/capability-spec-cs1b-plan-id-registry.yaml` before use. The registry is not yet on main.

### 6.2 Merge authority

| Pull request | Who merges | Why |
| --- | --- | --- |
| D.CSB.0 | Agent, after review | A document under docs/; `AGENTS.md` agent-merge rules |
| D.CSB.1 | Owner | It touches .github/ |
| D.CSB.2 | Owner only | Standard Section 12 item 6; governance validator and adapters |
| Any later change to `docs/capabilities/` or `tests/test_capability_catalog.py` | Owner | OD-3 |

## 7. Capability Maturity

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required | Effective | Evidence |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Capability specification method | No | No | N/A | N/A | N/A | N/A | Coded | Not started | D.CSB.0; EG.CSB.0 |
| Catalog test | No | No | N/A | N/A | N/A | No | Verified (unit) | Not started | D.CSB.1; EG.CSB.1 |
| Standard 7.0.0 map requirement | No | No | N/A | N/A | N/A | N/A | Coded | Not started | D.CSB.2; EG.CSB.2, EG.CSB.3 |

Specified evidence includes architecture and an independent adversarial plan-review record. Declared, Reconciled and Running are N/A: nothing is deployed, and reachability through the required Fast validations job is the alternative control. Verified is N/A for the method and the standard, which are documents and a validator edit; their Coded state is proved by source inspection and the validator's mutation tests. Whether planners use the map well is shown by the first packet after 7.0.0, not by this plan.

## Unit Register

Not applicable: a governance plan with no numbered units. When this plan merges, the planner adds its row to `docs/evidence/maturity-register.md` in that register's own table.

| Unit | Packet or record | Status | Effective maturity | Last verified revision | Updated (UTC) |
| --- | --- | --- | --- | --- | --- |
| N/A | This packet | `PLANNED` | Not started | None | 2026-10-22 |

## 8. Technical Detail

### 8.1 Architecture and Ownership

- Method (D.CSB.0): how functions are found, written and traced. Authoritative for the procedure only.
- Catalog (CS-1a D2, `docs/capabilities/`): the one list of features, functions and each function's owning unit. Authoritative for function ownership only.
- Catalog test (D.CSB.1): reads the catalog, its schema and `units.yaml`; changes nothing.
- The map: a `### Capability and Function Map` subsection inside Section 6 of each packet, one row per function the unit owns.

| Column | Content |
| --- | --- |
| Function ID | Catalog ID, or `NEW` with the entry added in the same pull request |
| Title and kind | From the catalog |
| Owner unit and basis | From the catalog; proposed is shown as proposed |
| Source gap | The IS-1 feature or gap it serves |
| Ready now? | `READY` only when the owner basis is adopted, every dependency is active, every dependency owned by another unit has an owning unit that is `CLOSED` in `units.yaml` with its closure record linked, and every dependency owned by this unit is itself `READY`. Same-unit dependencies add an ordering note. Otherwise `BLOCKED`, naming the unmet condition |

The map records the commit SHA used for `catalog.yaml` and `units.yaml`; `READY` and `BLOCKED` describe that snapshot. A changed ownership or dependency graph needs a packet revision and renewed review. A dependency that later becomes `CLOSED` needs no rewrite, because Preflight checks current closure. A plan that owns no product function writes N/A under the heading with a one-line reason.

| Lifecycle point | Map treatment |
| --- | --- |
| Select | Identify the unit, its ownership boundary and dependencies |
| Planning Expand | Planner fills the map at a recorded SHA and proposes missing catalog entries (owner-merged) |
| Plan review | Independent reviewer reconstructs the map from the same SHA |
| Build Preflight | Builder confirms the map exists and checks current closure; a `BLOCKED` function stops the build until the packet is revised |
| Specify to Verify | Each kept function has a Section 7 row citing its catalog ID |
| Close | The closure record copies the maturity table and function IDs; no new map state |

### 8.2 State and Data Model

The catalog schema is CS-1a D2's. This plan adds checks over it and writes nothing.

### 8.3 API and Event Contracts

Catalog test (`tests/test_capability_catalog.py`), over the catalog and `units.yaml`:

1. The catalog matches its closed schema.
2. IDs are unique.
3. Each function has exactly one owning unit, which exists in `units.yaml` and, for an active function, is not `WITHDRAWN`.
4. Every dependency resolves and the graph has no cycle.
5. No key or value names a maturity state, unit state or completion. The banned list is fixed in the test and quoted in `docs/capabilities/README.md`.
6. Each of F1 to F33 is cited at least once.

The loader is a `yaml.SafeLoader` subclass that refuses duplicate keys, anchors and aliases. The test reads no other file and does not compare against a base commit; ID immutability is a reviewer and owner duty under OD-3.

Map rule (`scripts/lint-plan-template.py`), for each added or changed file matching `docs/plans/*.md`, except `README.md`:

| Check | Code on failure |
| --- | --- |
| The Document Control table has exactly one Standard version row | `VERSION_ROW_MISSING` / `VERSION_ROW_AMBIGUOUS` |
| An added file declares the active version, read from that cell only | `VERSION_NOT_ACTIVE` |
| A file declaring 7.0.0 has the map heading | `MAP_MISSING` |
| The heading sits inside Section 6 | `MAP_MISPLACED` |
| A table follows it with the five columns above, or N/A and a non-empty reason | `MAP_COLUMNS` / `MAP_NA_REASON` |

Files outside `docs/plans/` are not checked by this rule. The plans README already makes `docs/plans/` the one folder for new plans, so a plan added elsewhere is a review finding (Section 15). The 6.0.0 activation (pull request #728) already makes `lint-plan-template.py` require a newly added plan to declare the current version; D.CSB.2 extends that check for `VERSION_NOT_ACTIVE` instead of adding a second one.

### 8.4 Transactions, Idempotency, and Ordering

Not applicable: no state. Reruns on the same bytes give the same result.

8.5 Runtime and Capacity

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
| Duplicate key or anchor in the catalog | Pull request | Loader refuses the file | Pull request author | Remove it | Required check failure |
| A 7.0.0 plan in `docs/plans/` lacks or misplaces the map | Pull request | `MAP_MISSING` or `MAP_MISPLACED` | Packet author | Add or move the map | Required check failure |
| A new plan in `docs/plans/` declares an older version | Pull request | `VERSION_NOT_ACTIVE` | Packet author | Declare the active version | Required check failure |
| A plan is added outside `docs/plans/` | Pull request | Not caught by a tool | Plan reviewer | Review finding; move the file | None (Section 15) |
| Map wrong but well-formed | Packet | Not caught by a tool | Plan reviewer | Reconstruction finding (OD-1) | None |
| Catalog and test edited together by an agent | Merged change | Not caught by a tool | Repository owner | Owner-merge hold (OD-3) | None |
| Ownership or dependency graph changes after approval | Approved packet | Map is stale | Planner | Packet revision and renewed review | None |
| A dependency becomes `CLOSED` after approval | Approved packet | Map still says `BLOCKED` | Builder | Preflight checks current closure; no rewrite | Preflight result |
| Builder starts a `BLOCKED` function, or rewrites the map | Packet | Build input invalidated | Builder, then reviewer | Stop; revise the packet under review | Preflight stop |
| A unit becomes `WITHDRAWN` while it owns active functions | `units.yaml` | Catalog test fails on the `units.yaml` change | Author of that change | Move or withdraw the functions in an owner-merged catalog change | Required check failure |
| No plan-class path changed | None | Step skipped; nothing to check | N/A | N/A | None |

## 10. Observability and SLOs

Not applicable: no running service. The alternative is the required check result on every pull request.

| SLI | Threshold | Measurement | Alert | Dashboard |
| --- | --- | --- | --- | --- |
| Required checks green on main | 100% | CI | Required check failure | None |

## 11. Security and Privacy

- Assets and trust boundaries. The catalog and the standard are governance inputs. An unauthorized change to ownership data misleads planners. An unauthorized change to the standard or its validator weakens every later plan. The boundary is the pull request: its author is untrusted until the required checks and the owner's review.
- Controls this plan adds. A strict YAML loader; `-I` on the catalog-test step, so the checkout's root cannot shadow PyYAML; no catalog text is executed, rendered or sent anywhere; no network and no writes. D.CSB.1 adds one step, which runs an existing interpreter on one test file, and three classifier patterns. It adds no action, secret, permission or install. D.CSB.1 and D.CSB.2 are owner-merged and get an independent security pass.
- Abuse cases the tests must show failing (EG.CSB.1, EG.CSB.2): an unknown schema key; an ownerless function; two owners; an unknown or `WITHDRAWN` owner; a dependency cycle; a banned maturity key; a removed F-gap; a duplicate YAML key; an anchor or alias; a new `docs/plans/` file declaring 6.0.0 after activation; a 7.0.0 plan without the map, with it misplaced, or with N/A and no reason; a 6.0.0 plan without the map (must pass); a version mismatch in the bundle.
- Accepted, not defended here (OD-4; Section 15). These weaknesses predate the plan and affect every CI step, not only this test, so they belong to one CI-hardening plan:
    - a pull request can add an option line such as `--index-url` to the shared, unhashed requirements install that runs before every test (SEC6-1, T2-7);
    - earlier steps run Python without `-I`, and code that runs before a test (`conftest.py`, a package `__init__.py`) can replace a module;
    - CI runs on `pull_request`, so a pull request that also edits `ci.yml` runs its own steps. Owner review of .github/ is the control, as for any step this plan could add.
- Not covered by a tool. A wrong but well-formed map; a catalog and test changed together by an agent merge; a plan added outside `docs/plans/`. Controls: reviewer reconstruction, the OD-3 hold and plan review.
- No secrets, tenant data or credentials are read or written. The exact-revision security verdict is the security pass on the D.CSB.1 and D.CSB.2 heads (Section 16).

## 12. Migration and Compatibility

- Existing plans do not change. The map is required only for a packet created or materially revised after 7.0.0 activates; other packets keep the version in force at their latest approval (standard Section 12).
- 7.0.0 is a major version because it adds a required packet field. It adds the map requirement and the reviewer duty and nothing else (Invariant 6).
- The map is an unnumbered ### under Section 6, so the sixteen numbered headings that both validators check stay.
- The map rule decides by the plan's own Standard version cell. Plans approved under 6.0.0 keep passing without the map, except that a newly added `docs/plans/` file must declare the active version.
- Before activation the active version is 6.0.0, so this packet itself, declaring 6.0.0, passes.
- The activation follows standard Section 12 in full: archive the exact 6.0.0 bytes, update the validators with mutation tests, update every document in the activation file set, and state in the ledger row the optional-profile roles it preserves.

## 13. Exit Gates

One developer builds and verifies this plan, so every gate is a mechanical check that one person can run and record, with required CI as the verifier wherever possible. No gate needs a second person (OD-5).

| ID | Assertion | D/invariant | Maturity | Method | Proof class | Protected? / owner | Threshold | Evidence | Revalidation | Result |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| EG.CSB.0 | The method is complete and repeatable, and F-32 and F-33 are fixed | D.CSB.0; INV 3, 5, 8 | Specified to Coded | (1) A heading count: each of the 8 steps has Inputs, Outputs and Check subsections. (2) The method carries a worked example for F-32 and for F-33, each showing the case and the step that blocks it. (3) The record maps each material D1 finding (passes 1 to 5) to the step that closes it, or marks it not applicable with a reason. (4) Cold re-run: the developer derives unit 57's function list from its feature list at a pinned SHA, commits it, and re-derives it at least one day later from the inputs alone; the two lists are diffed | static | No / developer | 8 of 8 steps with all three subsections; both worked examples present; every D1 finding mapped; re-run diff empty | `eg0-method-review.md` | Method text changes | `PENDING` |
| EG.CSB.1 | The catalog test passes on the real catalog and fails each broken variant at its named check | D.CSB.1; INV 1-4 | Coded to Verified | The 10 broken variants are parametrized negative cases inside `tests/test_capability_catalog.py`, built in `tmp_path` at run time: unknown key, ownerless function, two owners, unknown owner unit, `WITHDRAWN` owner unit, dependency cycle, banned maturity key, F-gap removed, duplicate key, anchor or alias. Commit order: the tests land red, before the checks they exercise, so each is shown able to fail. The classifier script is run on two scratch commits, one changing only `docs/capabilities/` and one changing only `units.yaml` | unit | Yes / developer (OD-5) | Required CI on the D.CSB.1 head: baseline plus 10 of 10 negative cases pass, each asserting its named check; the red commit's CI run shows them failing; plan is set both times | `eg1-catalog-test.md` | Catalog, schema, test or step changes | `PENDING` |
| EG.CSB.2 | 7.0.0 adds the map requirement and the reviewer duty and nothing else; validators, archive and adapters agree | D.CSB.2; INV 6, 8, 10 | Specified to Coded | (1) Hunk allowlist: before editing the standard, the developer commits a list of the only sections that may change (version fields, Section 2 step 2, one Section 7 sentence, one Section 11 bullet) and the exact new sentences. A script diffs the 6.0.0 archive against 7.0.0 and fails on any hunk outside the list. (2) Obligation count: added lines containing must, shall, should, required, needs to, is to, will, never, always, only, cannot, may not or do not must equal the allowlisted sentences. (3) Map-rule and bundle-validator mutation tests, written red before the rules, for every code of Section 8.3 and a 6.0.0 plan without a map (passes). (4) `git hash-object` of the archive equals the 6.0.0 blob. (5) git grep for 6.0.0 and `VERIDEX-PLAN-STANDARD`: every remaining match is on the record's list of historical mentions | static | Yes / developer (OD-5) | Allowlist script passes; obligation count equal; every mutation fails with its code; archive hash equal; every match listed; all required checks success | `eg2-activation-review.md` | Any later change to the standard, template or validators | `PENDING` |
| EG.CSB.3 | A hand-written map for one real unit follows the written rules, row by row | D.CSB.2; INV 5, 9 | Specified to Coded | Order: D2 seed merged, then unit 57 (File Manager) catalog entries merged, then the dry run, before activation. The developer fills unit 57's map at a pinned SHA; every `READY` or `BLOCKED` cites the catalog line and `units.yaml` line for each condition. The unit, or a written variant, must include a same-unit dependency, a dependency on another unit that is not `CLOSED`, and a proposed owner. The map is added as a fixture that the map rule must pass. A cold re-check at least one day later re-derives each row from the cited lines | static | No / developer | Every condition cites a line at the SHA; the fixture passes the map rule; the re-check finds no difference, or each is fixed in the template text and the dry run repeated; go or no-go recorded | `eg3-dry-run-map.md` | Template map text changes | `PENDING` |

### Protected Gate Ownership

| Gate/path | Builder | Specification owner | Test implementer | Approver/CODEOWNER | Independence result/evidence |
| --- | --- | --- | --- | --- | --- |
| EG.CSB.1 / `tests/test_capability_catalog.py` | Developer | Developer | Developer | Repository owner (merge) | Not independent; OD-5. Control: red-then-green commits in required CI |
| EG.CSB.2 / `tests/test_lint_plan_template.py`, `tests/test_validate_plan_standard_v6.py` | Developer | Developer | Developer | Repository owner (merge) | Not independent; OD-5. Control: red-then-green commits in required CI |
| EG.CSB.2 / standard, template, validators, adapters | Developer | Developer | Developer | Repository owner (merge) | Not independent; OD-5. Control: hunk allowlist committed before the edit |

One developer holds every role. Standard Section 8 requires these roles to be held by different people and validators to reject the combination. Validators do not yet check identities (exception D, row O90), and OD-5 is the owner's exception for this plan's gates.

## 14. Rollback

- D.CSB.0: revert its pull request. D2 then waits again (O105).
- D.CSB.1: revert its pull request. The owner merges it, and each push needs the owner's authorization because it touches .github/. Nothing else reads the test.
- D.CSB.2: before activation, withdraw the pull request. After activation, rollback is a reviewed successor decision and change (standard Section 12): a pull request that restores the 6.0.0 text from the archive and reverts the validator and adapter changes, and a ledger row that supersedes the activation row. Packets written under 7.0.0 keep their map; the 6.0.0 validator ignores it. Verification: required checks pass on the revert head and a 6.0.0 packet fixture passes.
- Order: D.CSB.2 first, then D.CSB.1, then D.CSB.0. D.CSB.2 does not read the catalog test, so each can be reverted alone.
- Authority: the repository owner triggers and merges every rollback except D.CSB.0's.

## 15. Residual Risks and Deferred Work

| Risk/work | Severity | Control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |
| Exit gates are not independently verified (OD-5): one developer's blind spot can pass every gate | Medium | Mechanical gates in required CI; tests red before code; allowlist before the edit; cold re-check after at least one day | Repository owner | 2027-01-31 | Closure of this plan |
| Map content is not machine-checked (OD-1; exception OD-2) | Medium | Reviewer reconstructs the map from the same commit, as a 7.0.0 duty; EG.CSB.3 | Repository owner | 2027-01-31 | Selector plan |
| Catalog and test edited together by an agent merge | Medium | OD-3 owner-merge hold, a text rule | Repository owner | 2027-01-31, or code-owner review enforced | Selector plan |
| Shared requirements install accepts option lines such as `--index-url` (SEC6-1, T2-7) | Medium | Owner review of requirements changes; OD-4 | Repository owner | 2027-01-31 | CI-hardening plan |
| Pre-existing Python steps without `-I`, and code that runs before a test (`conftest.py`, package `__init__.py`) | Medium | Owner review; `-I` on this plan's own step; OD-4 | Repository owner | 2027-01-31 | CI-hardening plan |
| A plan added outside `docs/plans/`, or a material revision that keeps an old version, skips the map rule | Low | Plans README; plan review | Plan reviewer | 2027-01-31 | First packet after 7.0.0 |
| No pilot before the map is required | Medium | EG.CSB.3; the first packet after 7.0.0 is reviewed for usability; a no-go reopens the template text by a successor change | Platform Architecture | 2027-01-31 | First packet after 7.0.0 |
| ID immutability is not machine-checked | Low | Reviewer and owner at merge | Repository owner | 2027-01-31 | Selector plan |
| `READY` goes stale, or is read as permission to build | Low | Snapshot SHA; Invariant 9; Preflight | Planner and Builder | None | First packet after 7.0.0 |
| Deferred: CI-hardening plan. One plan for the shared CI install: a hash-locked install (`--require-hashes`), `-I` on every Python step, and a test-loader policy. The 1.3.x branch work is its input | n/a | Trigger: RS-1 merges | Platform Engineering | 2027-01-31 | Separate plan |
| Deferred: selector and catalog-validator plan. Trigger: a reviewer records a map error in two packets, or hand-filling takes longer than a review pass | n/a | Inputs: R6-1 to R6-9, SEC6-2, SEC6-3, SEC5-2 of revision 2.3.2 | Platform Architecture | 2027-01-31 | Separate plan |

Carried findings. The finding history of revisions 1.0.0 to 1.3.6 carries forward under RS-2; each record is in `docs/evidence/capability-spec-cs1b/` or on its `cs1b-sec-pass-rev*` branch.

| Group | Disposition in 2.0.0 |
| --- | --- |
| Tier 2 pass 1 on 1.0.0 (T2-1 to T2-27) | Fixed here: T2-1, T2-2, T2-3, T2-4, T2-5, T2-6, T2-8, T2-9, T2-11, T2-12, T2-15, T2-16, T2-17, T2-14, T2-18, T2-21, T2-22, T2-24. Accepted under OD-4: T2-7, T2-27. Owner items outside this plan: T2-19, T2-25. Notes only: T2-26. To confirm at review: T2-10, T2-13, T2-20, T2-23 |
| Tier 2 pass 2 and security passes on 1.1.0 to 1.3.6 (P2, SR, F, N, S7, T, R136 series) | Findings on the refusal step, pip checks, test-loader refusal and packet detection outside `docs/plans/` fall away with that design, and RS-3 acknowledges them as withdrawn. Findings on the map, the catalog test or the version rule are rechecked by the first review pass of 2.0.0 |
| Carried by row O101 from revision 2.3.2 | SEC6-1 under OD-4; the rest are inputs to the selector plan; R6-7 is settled by catalog check 3 and EG.CSB.1 |

## 16. Evidence Manifest

| Evidence | D/EG | Packet rev | Proof | Commit/image | Target | UTC | Captured by | Invocation | Hash/ID | Retention | Result | Limits |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `eg0-method-review.md` | D.CSB.0/EG.CSB.0 | 2.1.0 | static | pending | repository | pending | developer | heading count; F-32 and F-33 examples; D1 finding map; cold re-run diff | pending | repository lifetime | `PENDING` | one unit; not independent (OD-5) |
| `eg1-catalog-test.md` | D.CSB.1/EG.CSB.1 | 2.1.0 | unit | pending | GitHub Actions, Python 3.12 | pending | developer; CI run links | `python3 -I -m pytest -q tests/test_capability_catalog.py` on the red and green commits; classifier on two scratch commits | pending | repository lifetime | `PENDING` | form only, not meaning |
| `eg2-activation-review.md` | D.CSB.2/EG.CSB.2 | 2.1.0 | static | pending | protected main | pending | developer; CI run links | allowlist script; obligation count; validator mutations; archive hash; version grep; checks on head | pending | repository lifetime | `PENDING` | not independent (OD-5) |
| `eg3-dry-run-map.md` | D.CSB.2/EG.CSB.3 | 2.1.0 | static | pending | repository | pending | developer | unit 57 map with cited lines; fixture run; cold re-check | pending | repository lifetime | `PENDING` | one unit; not independent (OD-5) |

### Review Manifest

Counts start fresh for revision 2.0.0 and its revisions: the owner's RS-2 approval is in the review record (PD-2). Tier A cap: 5 builder iterations and 11 review passes. Pass 1 and the final pass are Full Context Reviews. One security pass is reserved for each of the plan, D.CSB.1 and D.CSB.2. D.CSB.0 keeps its own Tier B count (3 / 5).

| Seq | Counter | Role / security-pass status | Pass type | Packet hash | Candidate SHA | Reviewer / independence | Scope | Findings/status | Cost/budget | Verdict | UTC | Evidence |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | Tier A review pass 1 of 11 | Reviewer (Tier 2) | Full Context Review | pending | pending | Fresh session; no part in any 1.x pass; not the planner | Revision 2.1.0 and the carried findings | pending | N/A | `PENDING` | pending | pending |
| 2 | Tier A review pass 2 of 11 | Security Reviewer (required) | Full security pass | pending | pending | Fresh session, separate from Seq 1 and the planner | Revision 2.1.0 | pending | N/A | `PENDING` | pending | pending |

The plan is at builder revision 1 of 5 under RS-2. OD-5 covers the exit gates only. The plan review and security pass above are standard Section 7 requirements outside it. A solo developer meets them with separate AI review sessions, as this repository already does, or needs a further owner decision. Standard Section 8 forbids an exception that overrides a security constraint, so the security pass may not be waivable.

### Execution authorization preflight

| Authority class | Command/resource scope | Identity | Expiry | Current-session evidence | Status |
| --- | --- | --- | --- | --- | --- |
| Restart row RS-1 and redesign approval RS-2 | owner merge | repository owner | N/A | row O110 and the RS-2 record, merged in pull request #732 | `PRESENT` |
| Merge of any pull request that changes `docs/capabilities/` or the catalog test | owner merge | repository owner | N/A | none | `AUTHORIZATION_REQUIRED` |
| Every push of the D.CSB.1 branch (it differs from main under .github/) | each push, or a push class the owner names | repository owner | per message | none | `AUTHORIZATION_REQUIRED` |
| Merge of D.CSB.1 | owner merge (.github/) | repository owner | N/A | none | `AUTHORIZATION_REQUIRED` |
| Merge of the 7.0.0 activation (D.CSB.2) | owner merge only; an agent never merges it | repository owner | N/A | none | `AUTHORIZATION_REQUIRED` |

Repository references describe the planned boundary but never replace interactive current-session authorization where `AGENTS.md` requires it.

### Closure readiness

- Exit Gates EG.CSB.0 to EG.CSB.3: `PENDING`.
- Required maturity: not met (Section 7).
- Rollback: specified, not exercised.
- Residual risks: listed in Section 15. RS-1 to RS-3 are closed (PD-1 to PD-3); OD-1 to OD-5 (PD-5 to PD-9) await the owner.
- Closure record: not created.
