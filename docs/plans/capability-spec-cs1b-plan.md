# Capability Specification Plan CS-1b (lean)

## Document Control

| Field | Value |
| --- | --- |
| Status | `DRAFT` (not reviewed, not approved; nothing in it is built) |
| Plan ID and revision | `CAPABILITY-SPEC-CS1B-PLAN` revision `1.0.0` |
| Standard version | `VERIDEX-PLAN-STANDARD` 5.0.0 (`ACTIVE`, ledger row O90) |
| Owner / approver | Platform Architecture / repository owner. Approval is the owner's merge of this plan's pull request after the independent reviews in the Review Manifest (Section 16), under `AGENTS.md` 2.1 "Plan approvals and review counts"; the accepted risk OD-1, the exception OD-2 and the hold OD-3 bind only through ledger rows the owner merges |
| Created / revised | 2026-10-21 / 2026-10-21 |
| Target | GitHub repository `veridexaicom-source/Veridex-Platform` (repository files and CI only; no cluster target) |
| Decisions / parent / ID registry | `AGENTS.md`; `docs/plan-and-phase-standard.md`; `docs/evidence/gate-ledger.md` (O90, O99, O100, O101); parent: [`CAPABILITY-SPEC-METHOD-PLAN` revision 2.3.2](../capability-specification-method-plan.md) (branch `docs/capability-spec-plan-rev2`, commit `272cec4f`), split by row O101; registry: [`capability-spec-cs1b-plan-id-registry.yaml`](capability-spec-cs1b-plan-id-registry.yaml) |
| Supersedes | CS-1b as defined by row O101 item (1): deliverables D3, D4, D5, D7, D8, properties P1 to P15 and owner decisions OD-1 to OD-5 of revision 2.3.2. Those are replaced, not built. The registered identifiers `D.CS.3` to `D.CS.8` and `EG.CS.3` to `EG.CS.8` stay registered and are never reused |

Planner role: planning agent. Provenance: revision 1.0.0 drafted by Claude
Code (Sonnet 5.5) and corrected in the same session by Claude Code (Opus 5.5)
after a planner self-check against `origin/main`; that self-check is not an
independent review. Approving this plan
authorizes the build of its deliverables only. Every action that `AGENTS.md`
Sections 4, 9, 12 and 15 reserve for the owner still needs the owner's
authorization in the session.

**Why this plan is shorter than revision 2.3.2.** Row O101 split revision 2.3.2
because the last Tier 2 and security passes left material findings, all in the
tools and CI work (P1 to P15, D3 to D5). Those findings guard a validator, a
selector and hardened CI steps that exist only to check and rank the catalog.
This plan keeps the goal, that every plan carries a capability list drawn from
one catalog, and drops the machinery: no new validator script, no selector, no
CI isolation steps, no `.github/` change and no pilot gate. The list is filled
by hand and reviewed by a person. A selector is a deferred plan with a trigger
(Section 15).

Material claim labels (inspection of `origin/main` at `1ad3d260`, 2026-10-21):

- **VERIFIED:** standard 5.0.0 Section 2 step 2 (Expand) requires a "capability
  list". No section, template field or validator defines its content.
- **VERIFIED:** `docs/build-workflow.md` Preflight has eight steps and none
  concerns capabilities. Its Closed-loop section only says to report the six
  maturity states per capability.
- **VERIFIED:** `docs/templates/plan-and-closure-template-v5.md` has the Section
  7 Capability Maturity table and no capability-list or map section.
- **VERIFIED:** row O101 splits revision 2.3.2: CS-1a (D1 method, D2 catalog)
  is approved for build; CS-1b is to be planned again with fresh builder and
  review counts "at its own tier"; every open finding of passes 11 and 12
  (R6-1 to R6-9, SEC6-1 to SEC6-3) is carried.
- **VERIFIED:** pull request #716 (CS-1a D1) is open, and rows O102 and O104
  record five EG1 review passes on it. D2 has not started (`UNKNOWN` whether
  D1 has merged).
- **DOCUMENTED:** `docs/verification/units.yaml` lists the units and their
  `state` (revision 2.3.2 Section "Material claim labels", VR-1).
- **VERIFIED:** `.github/workflows/ci.yml` (`Fast validations` job) names
  every test file it runs; no step collects `tests/` as a whole. The plan
  tests run in "Unit-test the plan linters and ingestion contracts" only when
  `.github/scripts/classify-ci-changes.sh` sets the `plan` class, and that
  classifier matches `docs/**/*.md` but not `docs/capabilities/*.yaml` or
  `docs/verification/units.yaml`. A new test therefore runs only after a
  `.github/` change (D.CSB.1).
- **VERIFIED:** `scripts/requirements-lint.txt` (PyYAML, jsonschema) is
  installed unconditionally at the start of the job, before the plan steps.
- **VERIFIED:** standard Section 2 step 2 has Expand create or refresh the
  packet, and `docs/build-workflow.md` Preflight steps 3 and 4 require an
  approved packet revision and say a packet change invalidates the build input.
  So the map is filled during planning Expand, never during a build invocation.
- **VERIFIED:** `scripts/validate-plan-standard-v5.py` is the activation
  bundle validator: it pins the standard, the archive, the template and the
  profile by SHA-256, and checks required snippets (version, archive path,
  activation row text) and the sixteen packet headings of the template. It
  does not read individual plans. The per-plan check is
  `scripts/lint-plan-template.py`, which CI runs on every changed `docs/*.md`
  and `docs/**/*.md` and, with `--require-canonical`, on every added one; it
  detects the `| Standard version |` field but does not read its value today.
- **UNKNOWN:** the full set of edits `check-build-phase-adapters.py` and the
  contract manifest need for 6.0.0. D.CSB.2's first step is to read them.

---

## 1. Objective

Every new or materially revised plan packet carries a Capability and Function
Map: the functions the unit owns, drawn from one catalog, each marked ready or
blocked with a reason. The catalog is checked by a test in the required `Fast
validations` job. The standard, the template and the build workflow
each name the map in one place, and a packet without it fails a structural
check. Nobody runs a tool to produce the map; the planner fills it by hand,
before plan review and approval, against a recorded repository revision. The
plan reviewer reconstructs it. A later Builder only confirms it is present and
rechecks current dependency closure.

## 2. Preconditions and Dependencies

- **CS-1a D1 and D2** (method and catalog with schema and seed) are merged
  with their Exit Gates passed. D1 (#716) is open; D2 has not started. This
  plan builds nothing until both merge. Required maturity: Coded.
- **Owner approval** of this plan: the owner merges this plan's pull request
  after its reviews (`AGENTS.md` 2.1 needs no ledger row for a plan approval).
  OD-1 (an accepted risk) and OD-2 (an exception) still need ledger rows, and
  OD-3 is recorded in the same pull request so that later sessions can rely
  on it. Row O100 already acknowledges the findings of passes 1 to 12 of
  revision 2.3.2, so no new acknowledgement row is needed for the findings
  carried here.
- **Owner answers (chat, 2026-10-21; bind only when the rows merge).** The
  owner accepted every recommendation: OD-1 accepted, OD-2 approved, OD-3
  confirmed, each as written below. The rows are drafted after the
  independent reviews of this revision, so that they cite the reviewed text.
- **CI wiring needs the owner.** D.CSB.1 adds two lines under `.github/`
  (Section 3.1). Every push of that branch needs the owner's authorization in
  the session (`AGENTS.md` Section 12), and the owner merges it (`AGENTS.md`
  "Agent Merges During App Build").
- Owner decisions (each blocks only what is named):
  - **OD-1, operational risk of an unchecked map (blocks D2).** Finding: no
    tool checks that a map is right, only that its heading exists, so a wrong
    but well-formed map can pass every check. Scope: all packets created after
    the 6.0.0 activation. Owner: repository owner. Expiry: 2027-01-31.
    Compensating control: the independent plan reviewer reconstructs the map
    at every packet review, and EG.CSB.3. Closure condition: the selector plan
    of Section 15 merges, or the owner extends the expiry in a new row.
  - **OD-2, temporary Section 8 and Section 12 item 3 exception (blocks D2).**
    Standard Section 8 requires every deterministic rule to be
    machine-enforced before a version is active; the derivation of
    READY and BLOCKED is deterministic, and this plan does not enforce it.
    The heading check is structural presence only and is not presented as
    compliance with semantic enforcement. The owner accepts a temporary
    exception from machine enforcement of map-content correctness. Scope: map
    rows and the READY/BLOCKED derivation only; structural presence stays
    machine-enforced. Compensating controls: independent reconstruction at
    plan review, and EG.CSB.3. Expiry: 2027-01-31. Closure: selector or
    content validation is activated, or a new binding decision extends or
    replaces the exception. The exception is recorded in the 6.0.0
    activation row (standard Section 8: only the owner approves an exception,
    with scope, reason, expiry, gates, decision and closure event).
  - **OD-3, catalog change hold (blocks agent merges of pull requests that
    change `docs/capabilities/`).** Every pull request that changes
    `docs/capabilities/` is merged by the owner (row O101 item 3 holds this
    a CI step exists). The hold also covers any later pull request that
    changes `tests/test_capability_catalog.py`, so the test cannot be
    weakened by an agent merge. D.CSB.1 adds that CI step, but the hold continues
    after it, because the test checks form, not whether a change is
    authorized. D.CSB.1 is owner-merged anyway because it touches `.github/`.
    The owner confirms that the hold stays in force until the selector plan
    merges or code-owner review is turned on for `docs/capabilities/`.

## 3. Scope

### 3.1 In Scope

- **D.CSB.1** A catalog test, `tests/test_capability_catalog.py`, that checks
  the CS-1a catalog against its schema and against `docs/verification/units.yaml`,
  and the smallest CI wiring that runs it: the file added to the pytest list
  of "Unit-test the plan linters and ingestion contracts" in
  `.github/workflows/ci.yml`, and `docs/capabilities/*`,
  `docs/verification/units.yaml` and `tests/test_capability_catalog.py` added
  to the `plan` class of `.github/scripts/classify-ci-changes.sh`, so the test
  runs when the catalog or the unit states change.
- **D.CSB.2** Standard 6.0.0: the Capability and Function Map becomes a
  required part of every new or materially revised packet.
  - Standard Section 2 step 2 (Expand) and Section 11 name the map; Section
    7's capability rows cite catalog function IDs.
  - The template gets a required map subsection (an unnumbered `###` under
    Section 6, so the sixteen numbered headings stay) with the minimum
    content of Section 8.1.
  - `docs/build-workflow.md` gets two changes. Expand: a planner who creates
    or materially revises a packet fills the map before plan review and
    approval. Preflight: the Builder confirms the approved packet carries the
    map and separately rechecks current dependency closure; the Builder does
    not rewrite an approved map.
  - `scripts/lint-plan-template.py` (the per-plan check) reads the
    `Standard version` value and, for a plan that declares 6.0.0, requires the
    map heading; a map that says `N/A` must give a reason (Section 8.1).
    Plans that declare 5.0.0 or earlier are not affected. Mutations go in
    `tests/test_lint_plan_template.py`, written by a session separate from the
    builder.
  - `scripts/validate-plan-standard-v5.py` (the bundle validator) moves its
    pins, version snippets, archive path and activation-row text to 6.0.0,
    with a baseline and mutations. It keeps its file name, and so does the
    template, so that `ci.yml` and the classifier need no change in D.CSB.2.
  - The archive of 5.0.0, `scripts/check-build-phase-adapters.py`, the contract
    manifest, adapters that restate the version, and the activation ledger row,
    which states the optional-profile roles it preserves.

### 3.2 Out of Scope

- A selector, a catalog validator script, CI isolation or pin steps, CODEOWNERS
  lines, mutation branches (revision 2.3.2 D3, D4, D5, P1 to P15), and any
  `.github/` change other than the two lines of D.CSB.1.
- A pilot gate. The first packet written after 6.0.0 is the trial (Section 15).
- Machine validation of the map's content (OD-1; Section 15).
- Filling the catalog for every unit; each unit's planner adds its own
  functions.
- Any change to the six maturity states, the lifecycle steps, the review caps
  or closure rules.
- Turning on code-owner review in branch protection.

### 3.3 Prohibited Shortcuts

- Do not put maturity, completion or unit-state claims in the catalog.
- Do not treat the map as approval of scope; the approved packet decides.
- Do not give a function two owners or present a **Proposed** owner as approved.
- Do not fill or rewrite the map during a build invocation, and do not read
  `READY` as permission to build.
- Do not let an agent merge a pull request that changes `docs/capabilities/`
  (OD-3) or the 6.0.0 activation.
- Do not add a rule to the standard, template or workflow beyond the map
  requirement of Section 3.1; EG.CSB.2 checks it.
- Do not edit a protected gate test in the same pull request as the code it
  guards, by the same session.

### 3.4 Applicability

| Area | Applies? | Reason / alternative proof |
| --- | --- | --- |
| Runtime | No | Repository files only; no workload |
| Security | Yes | D2 changes the standard, a governance validator and its adapters (security-controlling paths, `AGENTS.md` Section 14); D1 is a test over data that guides ownership. Tier A for D2 and Tier B for D1, so the plan is Tier A |
| Tenancy | No | The catalog holds no tenant data |
| Migration | No | Section 12 covers plan compatibility |
| Stateful work and recovery | No | No stateful component |
| Section 12 trigger | No | No trigger area and no cluster or host write. D.CSB.1 touches `.github/`, so each push of its branch is a mutation that needs the owner's authorization (`AGENTS.md` Section 12) |
| Agent-Team | No | The optional profile is not used |

## 4. Processes Activated

| Process | Owner | Trigger | Inputs | Outputs | Failure destination | Change |
| --- | --- | --- | --- | --- | --- | --- |
| Capability expansion (lifecycle step 2) | Planner of each unit | A unit packet is created or materially revised, before review and approval | catalog and `units.yaml` at a recorded commit, method | The map in the packet with that commit SHA; proposed catalog functions | Packet review findings | `MODIFIED` |
| Build Preflight map check | Builder | Every build invocation | approved packet, current `units.yaml` and closure records | map present; current dependency closure confirmed or a stop | Preflight stop | `MODIFIED` |
| Catalog test | CI (`Fast validations`, plan steps) | A change to the catalog, `units.yaml`, the test, or any other `plan`-class path | catalog, schema, `units.yaml` | pass, or a named failing check | Required check failure | `NEW` |
| Map presence check | `lint-plan-template.py` | Every changed or added plan under `docs/` that declares 6.0.0 | plan text | pass, or `MAP_MISSING` | Required check failure | `MODIFIED` |
| Map review | Plan reviewer | Packet review | packet, catalog, `units.yaml` | finding or none | Review finding | `MODIFIED` |

## 5. Invariants

1. The catalog makes no maturity, completion or unit-state claim.
2. Every function has exactly one owning unit, which exists in `units.yaml` and
   is not `WITHDRAWN`.
3. Catalog identifiers are immutable: never renumbered, reused or removed.
4. Dependencies resolve and form no cycle.
5. The map is advice. The approved packet decides a unit's scope.
6. The 6.0.0 change adds the map requirement and nothing else.
7. A pull request that changes `docs/capabilities/` or
   `tests/test_capability_catalog.py` is owner-merged until OD-3 ends (a text
   hold, not a mechanical lock).
8. Neither the method nor the catalog redefines the maturity states, the
   lifecycle or closure.
9. `READY` and `BLOCKED` describe a planning snapshot at a recorded commit.
   They never authorize build execution; Preflight establishes current
   eligibility, and a Builder never rewrites an approved map.

## 6. Deliverables

| ID | Outcome | Owner/layer/path | Dependencies | Risk/auth | Gate-test owner | Tests | Maturity | Exit Gate | Evidence | IIR | Repair | Closure |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| D.CSB.1 | The catalog is checked by a test that runs in the required job whenever the catalog or the unit states change | Platform Architecture; `tests/test_capability_catalog.py`, one line of `.github/workflows/ci.yml`, one pattern line of `.github/scripts/classify-ci-changes.sh` | CS-1a D2 | Tier B; owner merge and owner-authorized pushes (`.github/`); independent review; the security pass of D.CSB.2 also reads the two CI lines | Session separate from the D.CSB.1 builder | Baseline on the real catalog; the mutations of EG.CSB.1 | Coded to Verified | EG.CSB.1 | `docs/evidence/capability-spec-cs1b/eg1-catalog-test.md`; unit | Offline, deterministic, no clock, no network | Revert the pull request (owner merge) | EG.CSB.1 `PASS` |
| D.CSB.2 | Standard 6.0.0 requires the map in every new or materially revised packet, and the template, workflow, validator, archive and adapters agree | Platform Architecture; `docs/plan-and-phase-standard.md`, `docs/archive/plan-and-phase-standard-5.0.0.md`, `docs/templates/plan-and-closure-template-v5.md`, `docs/build-workflow.md`, `scripts/lint-plan-template.py` and its tests, `scripts/validate-plan-standard-v5.py` and its tests, `scripts/check-build-phase-adapters.py`, the contract manifest, adapters and `AGENTS.md` where they restate the version, the activation ledger row | D.CSB.1 | Tier A; owner merge only (standard Section 12 item 6); OD-1; OD-2; independent security pass | Protected-path reviewer separate from the D.CSB.2 builder | Validator baseline and mutations; obligation check; insertion test; dry-run map | Specified to Coded | EG.CSB.2, EG.CSB.3 | `docs/evidence/capability-spec-cs1b/eg2-activation-review.md`, `eg3-dry-run-map.md`; static | One activation pull request; archive is the exact 5.0.0 bytes | Successor pull request and ledger row (standard Section 12) | EG.CSB.2 and EG.CSB.3 `PASS`, security pass, and the owner's merge |

### 6.1 ID registry

Scope `CSB`. D.CSB.1, D.CSB.2 and EG.CSB.1 to EG.CSB.3 are registered in
[`capability-spec-cs1b-plan-id-registry.yaml`](capability-spec-cs1b-plan-id-registry.yaml).

### 6.2 Merge authority

| Pull request | Who merges | Why |
| --- | --- | --- |
| D.CSB.1 | Owner | It touches `.github/` (`AGENTS.md` "Agent Merges During App Build") |
| D.CSB.2 | Owner only | Standard Section 12 item 6; touches a governance validator and adapters |
| Any later pull request that changes `docs/capabilities/` or `tests/test_capability_catalog.py` | Owner (OD-3) | The hold of row O101 item 3, continued |

## 7. Capability Maturity

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required | Effective | Evidence |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Catalog test | No | No | N/A | N/A | N/A | No | Verified (unit) | Not started | D.CSB.1; EG.CSB.1 |
| Standard 6.0.0 map requirement | No | No | N/A | N/A | N/A | No | Coded | Not started | D.CSB.2; EG.CSB.2, EG.CSB.3 |

Specified evidence includes architecture and an independent adversarial
plan-review record. Declared, Reconciled and Running are `N/A`: nothing is
deployed, and reachability through the required `Fast validations` job (D.CSB.1, and
`lint-plan-template.py` for D.CSB.2) is the alternative control. D.CSB.2 holds
documents and a validator edit; its Coded state is proved by source inspection
and the validator's mutation tests. Whether builders use the map is shown by
the first packet after 6.0.0, not by this plan.

## Unit Register

Not applicable: a governance plan with no numbered units. When this plan
merges, the planner adds its rows to `docs/evidence/maturity-register.md` in
that register's own table.

| Unit | Packet or record | Status | Effective maturity | Last verified revision | Updated (UTC) |
| --- | --- | --- | --- | --- | --- |

## 8. Technical Detail

### 8.1 Architecture and Ownership

- **Catalog** (CS-1a D2, `docs/capabilities/`): the one list of features and
  functions and each function's owning unit. Authoritative for function
  ownership only.
- **Catalog test** (D.CSB.1): reads the catalog, its schema and `units.yaml`
  with safe loading; changes nothing.
- **The map**, a subsection of Section 6 of each packet named "Capability and
  Function Map", one row per function the unit owns:

| Column | Content |
| --- | --- |
| Function ID | catalog ID, or `NEW` with the entry added in the same pull request |
| Title and kind | from the catalog |
| Owner unit and basis | from the catalog; `proposed` is shown as proposed |
| Source gap | the IS-1 feature or gap it serves |
| Ready now? | `READY` only when the owner basis is `adopted`, every dependency is `active`, and every dependency owned by another unit has an owning unit that is `CLOSED` in `units.yaml`, with its closure record linked. Dependencies owned by this unit do not require the unit to be closed; they are recorded as **internal ordering** constraints (which function first). Otherwise `BLOCKED`, naming the unmet condition |

  **Snapshot and staleness.** The map records the repository revision (commit
  SHA) used for `catalog.yaml` and `units.yaml`. `READY` and `BLOCKED` describe
  that planning snapshot; they do not authorize build execution. Build
  Preflight checks current dependency evidence. A changed ownership or
  dependency graph requires a packet revision and renewed review; a
  dependency moving from open to `CLOSED` does not require the map to be
  rewritten, because Preflight establishes current build eligibility.

  A unit with no catalog entries states that and adds its functions with the
  method. A plan that owns no product function (a governance, standard or
  infrastructure plan) writes `N/A` under the heading with a one-line reason;
  the presence check accepts that and a reviewer checks the reason. The Section 7 capability rows cite these function IDs.
- **Flow for one unit.** During planning Expand, before packet review and
  approval, the planner reads the catalog and `units.yaml`, fills the map,
  and proposes any missing catalog entries (an owner-merged change). The
  independent plan reviewer rebuilds the map from the same revision-bound
  inputs. During a later build invocation, Preflight confirms that the
  approved packet carries the map and separately verifies current dependency
  closure; the Builder does not rewrite the approved map.

| Lifecycle point | Governing artifact | Map treatment |
| --- | --- | --- |
| Select | Standard Section 2; build workflow | Identify the unit, ownership boundary and dependencies; do not edit an approved packet |
| Planning Expand | Unit plan | Planner fills the revision-bound map and proposes missing catalog entries |
| Plan review | Unit plan and review record | Independent reviewer reconstructs the map from the same pinned inputs |
| Build Preflight | Build workflow | Builder confirms the approved map exists and separately verifies current dependency closure |
| Specify to Verify | Unit plan Section 7 | Each kept function has a maturity row citing its catalog ID |
| Close | Closure record | Copy the maturity table and function IDs; add no new map state |

### 8.2 State and Data Model

The catalog schema is CS-1a D2's. This plan adds only checks over it
(Section 8.3 lists them). The test never writes.

### 8.3 API and Event Contracts

`tests/test_capability_catalog.py` checks, over the catalog and `units.yaml`:

1. the catalog matches its closed schema;
2. IDs are unique;
3. each function has exactly one owning unit, and that unit exists in
   `units.yaml` and, for an `active` function, is not `WITHDRAWN`;
4. every dependency resolves and the graph has no cycle;
5. no key or value names a maturity state, unit state or completion (the
   banned list is fixed in the test and quoted in `docs/capabilities/README.md`);
6. each of F1 to F33 is cited at least once.

It uses `yaml.safe_load`, refuses duplicate keys and anchors, and reads no file
other than the catalog, its schema and `units.yaml`. It does not compare
against a base commit; ID immutability (invariant 3) is a reviewer and owner
duty under OD-3.

### 8.4 Transactions, Idempotency, and Ordering

Not applicable: no state. Reruns on the same bytes give the same result.

### 8.5 Runtime and Capacity

Not applicable: the test finishes in seconds on a catalog of a few hundred
entries.

### 8.6 IIR Delivery

- Immutable: the archive of 5.0.0 is the exact released bytes; IDs are
  registered and never reused.
- Idempotent: the test and the heading check are read-only reruns.
- Repeatable: a clean checkout reproduces both from declared inputs.

### 8.7 Agent-Team Charter

Not applicable: the optional profile is not used. The review loop is standard
Section 7.

## 9. Failure Model

| Failure | Durable state | Caller result | Retry/recovery owner | Reconciliation | Alert |
| --- | --- | --- | --- | --- | --- |
| Catalog breaks a check | Pull request | Test fails | Pull request author | Fix the catalog | Required check failure |
| Map missing from a 6.0.0 packet | Pull request | `MAP_MISSING` | Packet author | Add the map | Required check failure |
| Map wrong but present | Packet | Not caught by a tool | Plan reviewer | Review finding (OD-1) | None |
| Catalog and test edited together by an agent | Merged change | Not caught by a tool; the pull request changes `docs/capabilities/`, so it is owner-merged | Repository owner | Owner-merge hold (OD-3) | None |
| Dependency graph or ownership changes after the map is approved | Approved packet | Map is stale | Planner | Packet revision and renewed review (Section 8.1) | None |
| Dependency moves from open to `CLOSED` after approval | Approved packet | Map still says `BLOCKED` | Builder | Preflight checks current closure; no rewrite | Preflight stop or pass |
| Builder rewrites the approved map | Packet | Build input invalidated | Builder, then reviewer | Stop; revise the packet under review | Preflight stop |
| A unit becomes `WITHDRAWN` while it still owns active functions | `units.yaml` | Catalog test fails on the `units.yaml` change (the classifier now includes it) | Author of the `units.yaml` change | Move or withdraw the functions in an owner-merged catalog change | Required check failure |
| The CI step is skipped because no `plan`-class path changed | None | No run, and none is needed: neither the catalog nor `units.yaml` changed | n/a | n/a | None |

## 10. Observability and SLOs

Not applicable: no running service. The alternative is the required check
result on every pull request.

| SLI | Threshold | Measurement | Alert | Dashboard |
| --- | --- | --- | --- | --- |
| Required checks green on `main` | 100% | CI | Required check failure | None |

## 11. Security and Privacy

- **Assets and boundary.** The catalog and the standard are governance inputs.
  An unauthorized change to ownership data misleads planners; an unauthorized
  change to the standard or its validator weakens every later plan.
- **Controls.** Safe YAML loading only; no catalog text is executed, rendered
  as markup or sent anywhere; the test makes no network call and writes
  nothing. D.CSB.1 adds one test-file name to an existing step and three path
  patterns to the classifier; it adds no action, secret, permission or
  install. D.CSB.1 and D.CSB.2 are owner-merged, and D.CSB.2 is independently
  security reviewed.
- **Attacks the tests must show failing** (EG.CSB.1, EG.CSB.2): an unknown
  schema key; an ownerless function; two owners; an owner that is unknown or
  `WITHDRAWN`; a dependency cycle; a banned maturity key; a removed F-gap; a
  duplicate YAML key; a 6.0.0 plan without the map heading; a 6.0.0 plan
  with `N/A` and no reason; a 5.0.0 plan without the map (must pass); a
  version string mismatch in the bundle.
- **Not covered by a tool (residual, Section 15).** An agent-merged change to
  the catalog together with its test; a record-only ledger row; a wrong but
  well-formed map. Controls are the OD-3 hold and the plan review.
- No secrets, tenant data or credentials are read or written.

## 12. Migration and Compatibility

- Existing plans and packets do not change. The map is required only for a
  packet created or materially revised after the 6.0.0 activation; other
  packets keep the version in force at their latest approval (standard
  Section 12).
- 6.0.0 is a major version because a required packet field changes the
  standard (Section 12). It adds the map requirement and nothing else
  (Invariant 6).
- The template's map is an unnumbered `###` under Section 6, so the sixteen
  numbered headings that `validate-plan-standard-v5.py` and
  `lint-plan-template.py` check stay.
- `lint-plan-template.py` decides by the plan's own `Standard version` value,
  so plans approved under 5.0.0 keep passing without the map.
- The activation follows standard Section 12 in full: archive the exact 5.0.0
  bytes, update the validator's version and activation checks with mutation
  tests, update every document that restates the version, and state in the
  ledger row the optional-profile roles it preserves.

## 13. Exit Gates

| ID | Assertion | D/invariant | Maturity | Method | Proof class | Protected? / owner | Threshold | Evidence | Revalidation | Result |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| EG.CSB.1 | The catalog test passes on the real catalog and fails each broken variant at its named check | D.CSB.1; INV 1-4 | Coded to Verified | `pytest tests/test_capability_catalog.py` on the real catalog; 8 variants generated in a temporary directory, never committed: unknown key, ownerless function, two owners, unknown owner unit, `WITHDRAWN` owner unit, dependency cycle, banned maturity key, F-gap removed | unit | Yes / gate-test session separate from the builder | Baseline passes; 8 of 8 variants fail, each at its named check; the CI log of the D.CSB.1 head shows the file run; the classifier, run locally on a scratch commit that changes only `docs/capabilities/` and on one that changes only `units.yaml`, sets `plan` both times | `eg1-catalog-test.md` | Catalog, schema or test changes | `PENDING` |
| EG.CSB.2 | 6.0.0 adds the map requirement and no other obligation; the validator, archive, adapters and ledger row agree | D.CSB.2; INV 6, 8 | Specified to Coded | Diff review; list every new sentence containing "must", "shall", "required", "needs to", "is to" or "do not" and trace each to the map requirement; insertion test with 3 variants written by a session separate from the builder, each hiding one extra obligation (a duty, a condition, an implied requirement without a keyword); `lint-plan-template.py` baseline and mutations (a 6.0.0 plan without the map heading fails `MAP_MISSING`; with it passes; with `N/A` and a reason passes; with `N/A` and no reason fails; a 5.0.0 plan without it passes); bundle validator baseline and mutations (wrong version string fails; changed pinned file fails); archive equals the 5.0.0 blob; role-preservation check of the ledger row; all required checks on the head | static | Yes / owner and protected-path reviewer | 0 obligations beyond the map; 3 of 3 insertions found; mutations fail as listed; archive bytes equal; roles stated; all required checks `success` | `eg2-activation-review.md` | Any later change to the standard or template | `PENDING` |
| EG.CSB.3 | A map written by hand for one real unit can be reproduced by an independent reviewer from the catalog and `units.yaml` at one pinned commit | D.CSB.2; INV 5, 9 | Specified to Coded | Dry run, before the activation merges: a planner fills the map for one unit with catalog entries (unit 57 File Manager is the candidate) and records the commit SHA; a reviewer who did not see that map checks out the same SHA and fills it independently from the two files and the template. The unit chosen, or a written variant of it, must contain at least one function that depends on another function of the same unit (the internal ordering case), one dependency on another unit that is not `CLOSED`, and one `proposed` owner | static | No / reviewer independent of the planner | Both maps cite the same SHA; READY and BLOCKED agree on 100% of rows, including the internal ordering case, which must be `READY` with an ordering note when its other conditions hold; or each difference is explained and the template text fixed; a go or no-go is recorded | `eg3-dry-run-map.md` | Template map text changes | `PENDING` |

All evidence files are under `docs/evidence/capability-spec-cs1b/`.

### Protected Gate Ownership

| Gate/path | Builder | Specification owner | Test implementer | Approver/CODEOWNER | Independence result/evidence |
| --- | --- | --- | --- | --- | --- |
| EG.CSB.1 / `tests/test_capability_catalog.py` | D.CSB.1 builder (to be named) | Platform Architecture | Session separate from the D.CSB.1 builder | Repository owner (merge) | `PENDING` |
| EG.CSB.2 / `tests/test_lint_plan_template.py`, `tests/test_validate_plan_standard_v5.py` | D.CSB.2 builder (to be named) | Platform Architecture | Session separate from the D.CSB.2 builder | Repository owner (merge) | `PENDING` |
| EG.CSB.2 / standard, template, validators, adapters | D.CSB.2 builder (to be named) | Platform Architecture | Protected-path reviewer separate from the builder | Repository owner (merge) | `PENDING` |

The owner and agents may share one GitHub account, so independence is shown by
separate sessions, models where practical, and review records. Validators do
not yet check these identity combinations (exception D, O90).

## 14. Rollback

- **D.CSB.1:** revert its pull request (owner merge; each push needs the
  owner's authorization because it touches `.github/`). Nothing else reads
  the test.
- **D.CSB.2:** after the activation, rollback is a reviewed successor decision
  and change (standard Section 12): a pull request that restores the 5.0.0
  text from the archive, reverts the validator and adapter changes, and a
  ledger row that supersedes the activation row. Packets created under 6.0.0
  keep their map section; the 5.0.0 validator ignores it. Verification: the
  required checks pass on the revert head and a 5.0.0 packet fixture passes.
- Before the activation merges, withdraw the pull request.
- Revert order: D.CSB.2 first, then D.CSB.1. Either can be reverted alone:
  D.CSB.2 does not read the catalog test.

## 15. Residual Risks and Deferred Work

| Risk/work | Severity | Control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |
| Map content is not machine-checked (OD-1; exception OD-2) | Medium | Plan reviewer reconstructs the map from the same commit; EG.CSB.3 dry run | Repository owner | 2027-01-31 | Selector plan |
| Catalog and test edited together by an agent merge; a record-only ledger row can stand as authority | Medium | Owner-merge hold on `docs/capabilities/` (OD-3), a text rule that nothing enforces mechanically | Repository owner | Ends when the selector plan merges or code-owner review is on for `docs/capabilities/` | Selector plan |
| No pilot before the map is required | Medium | EG.CSB.3 dry run; the first packet after 6.0.0 is reviewed for map usability; a no-go there reopens the template text by a successor change | Platform Architecture | 2027-01-31 | First packet after 6.0.0 |
| The CI wiring of D.CSB.1 is a `.github/` change, so it costs owner-authorized pushes and an owner merge | Low | Kept to one test-file name and three classifier patterns | Repository owner | n/a | D.CSB.1 |
| `lint-plan-integrity.py` checks nothing for v5 plans (it parses only the old table widths; the 13- and 11-column v5 tables are skipped) | Low | Known gap; the heading check of D.CSB.2 does not depend on it | Platform Engineering | Outside this plan | Row O90 validators |
| `READY` goes stale, or a reviewer reads it as permission to build | Low | Snapshot SHA in the map; Invariant 9; Preflight rechecks closure | Planner and Builder | n/a | First packet after 6.0.0 |
| ID immutability and base comparison are not machine-checked (revision 2.3.2 P4 dropped) | Low | Reviewer and owner at merge | Repository owner | Selector plan | Selector plan |
| **Deferred: selector and catalog validator CI plan.** Trigger: a plan reviewer or builder records a map error in two packets, or hand-filling takes longer than a reviewer's pass; the plan must be designed against real code with its own reviews | n/a | Findings R6-1 to R6-9, SEC6-1 to SEC6-3 and SEC5-2 of revision 2.3.2 are inputs to it | Platform Architecture | 2027-01-31 | Separate plan |

**Disposition of the findings carried by row O101 (ASSUMED until the plan
review confirms each).** SEC6-1, SEC6-2, SEC6-3, R6-1, R6-2, R6-3, R6-6 and
R6-8 concern properties P1 to P15 and the CI isolation steps (D3 to D5), which
this plan does not build; they move to the deferred plan above. R6-7 (a
`WITHDRAWN` owner unit) is settled in Section 8.3 check 3 and EG.CSB.1. R6-4,
R6-5 and R6-9 concern the text of revision 2.3.2 and do not apply here.

## 16. Evidence Manifest

| Evidence | D/EG | Packet rev | Proof | Commit/image | Target | UTC | Captured by | Invocation | Hash/ID | Retention | Result | Limits |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `eg1-catalog-test.md` | D.CSB.1/EG.CSB.1 | 1.0.0 | unit | pending | GitHub Actions, Python 3.12 | pending | gate-test implementer | `pytest tests/test_capability_catalog.py`; 8 variants | pending | repository lifetime | `PENDING` | form only, not meaning |
| `eg2-activation-review.md` | D.CSB.2/EG.CSB.2 | 1.0.0 | static | pending | protected `main` | pending | protected-path reviewer | diff, checklist, insertion test, validator mutations, checks on head | pending | repository lifetime | `PENDING` | document and validator edits only |
| `eg3-dry-run-map.md` | D.CSB.2/EG.CSB.3 | 1.0.0 | static | pending | repository | pending | independent reviewer | two independent maps at one commit SHA compared | pending | repository lifetime | `PENDING` | one unit only |

### Review Manifest

| Seq | Counter | Role / security-pass status | Pass type | Packet hash | Candidate SHA | Reviewer / independence | Scope | Findings/status | Cost/budget | Verdict | UTC | Evidence |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | Tier 2 pass 1 (Tier A cap 11) | Reviewer (Tier 2) | Full Context Review | pending | pending | Fresh session, not the planner | Revision 1.0.0 | pending | N/A | `PENDING` | pending | pending |
| 2 | Security pass 1 | Security Reviewer | Full security pass | pending | pending | Fresh session, separate from Seq 1 and the planner | Revision 1.0.0 | pending | N/A | `PENDING` | pending | pending |

Counts start fresh for this packet (row O101 item 1). Passes 1 to 12 of
revision 2.3.2 belong to the parent plan and are listed in its Review Manifest;
their open findings are carried as Section 15 states. The plan stays at
builder revision 1 of 5.

### Execution authorization preflight

| Authority class | Command/resource scope | Identity | Expiry | Current-session evidence | Status |
| --- | --- | --- | --- | --- | --- |
| Merge of any pull request that changes `docs/capabilities/` | owner merge | repository owner | N/A | none | `AUTHORIZATION_REQUIRED` |
| Merge of the 6.0.0 activation (D.CSB.2) | owner merge only; an agent never merges it | repository owner | N/A | none | `AUTHORIZATION_REQUIRED` |
| Every push of the D.CSB.1 branch (it differs from `main` under `.github/`) | each such push, or a push class the owner names | repository owner | per message | none | `AUTHORIZATION_REQUIRED` |
| Merge of D.CSB.1 | owner merge (`.github/`) | repository owner | N/A | none | `AUTHORIZATION_REQUIRED` |

Repository references describe the planned boundary but never replace
interactive current-session authorization where `AGENTS.md` requires it.

### Closure readiness

- Exit Gates EG.CSB.1 to EG.CSB.3: `PENDING`.
- Required maturity: not met (Section 7).
- Rollback: specified, not exercised.
- Residual risks: listed in Section 15; OD-1 to OD-3 await the owner, and OD-2
  is an exception that only the owner can approve.
- Closure record: not created.
