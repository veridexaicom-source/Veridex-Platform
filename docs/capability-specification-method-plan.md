# Capability Specification Method Plan

## Document Control

| Field | Value |
| --- | --- |
| Status | `DRAFT` (revision 2.0.0 is not approved; no earlier revision was approved or merged to `main`) |
| Plan ID and revision | `CAPABILITY-SPEC-METHOD-PLAN` revision `2.0.0` |
| Standard version | `VERIDEX-PLAN-STANDARD` 5.0.0 (`ACTIVE` from the merge of pull request #694, ledger row O90) |
| Owner / approver | Platform Architecture / repository owner. Approval is a binding gate-ledger row that the owner merges, after the independent Tier 2 plan review and security pass named in Section 13 |
| Created / revised | 2026-10-10 / 2026-10-21 |
| Target | GitHub repository `veridexaicom-source/Veridex-Platform` (repository files and CI only; no cluster target) |
| Decisions / parent / ID registry | `AGENTS.md`; `docs/plan-and-phase-standard.md`; `docs/evidence/gate-ledger.md` (O48, O90, O91); parent: none; registry: [`capability-specification-method-plan-id-registry.yaml`](capability-specification-method-plan-id-registry.yaml) |
| Supersedes | Revision 1.3.0 (commit `0c8f2668`, branch `docs/standard-4-plan-coordination`) and revision 1.2.0 (commit `0df6f61d`, branch `feat/wip-plans`). Neither was approved or merged; both stay in Git history |

Planner role: planning agent. Provenance: revisions 1.1.0 to 1.3.0 by earlier
planning sessions; revision 2.0.0 by Claude Code (Opus 5.5). Approving this plan
authorizes the build of its deliverables only. Each deliverable pull request still
needs its own review, and every action that `AGENTS.md` Sections 4, 9, 12 and 15
reserve for the owner still needs the owner's authorization in the session.

**What changed in 2.0.0.** The owner confirmed on 2026-10-21, in the session that
produced this revision, that the plan should add a capability function to the
build and the standard, listing the features and functions best suited to each
phase. The owner chose a staged rollout, this plan as the carrier, and the
"owned, ready and ranked" selection rule. Those are chat decisions; they bind only
when the approval row of this plan records them. The revision:

1. moves the plan to the 5.0.0 scaffold, as one phase `CS-1`;
2. keeps the 1.3.0 method (eight steps, definitions, function template, worked
   example with the baseline withheld);
3. adds a repository-wide feature and function catalog, a validator for it, and
   a selector that lists the functions best suited to one unit;
4. adds a pilot on one real unit packet, which is the trigger for a separate
   6.0.0 plan that would make the map mandatory; and
5. replaces the dead "edit the standard once, as 4.0.0" coordination with
   `DOC-GROUNDING-PLAN` by a separate 5.1.0 guidance release, published only
   after the pilot.

**Identifier mapping from 1.3.0.** 1.3.0 never reached `main`, so its identifiers
were never published and are not registered as aliases. For reviewers only: 1.3.0
deliverable 1 is now D1, its deliverable 2 is now D6, and its deliverables 3 and 4
are now D8.

Material claim labels (inspection of `origin/main` at `3896a528`, 2026-10-21):

- **VERIFIED:** standard 5.0.0 Section 2 step 2 (Expand) requires each packet to
  create a "capability list", and no section, template field or validator defines
  its content or how it is chosen (`docs/plan-and-phase-standard.md`;
  `docs/templates/plan-and-closure-template-v5.md`).
- **VERIFIED:** `docs/Engineering Documents/sequential-service-build-plan-v2.md`
  Section 8.7 maps source gaps F1 to F33 to owning units. Several rows give one
  feature more than one unit (F5: units 59, 55 and 57), several give a
  **Proposed** owner, and four have no unit scope (F22, F26, F32, F33).
- **VERIFIED:** `docs/verification/units.yaml` lists 102 units with a `state`
  field (`CLOSED`, `IN_PROGRESS`, `BLOCKED`, `NOT_STARTED`, `DEFERRED`,
  `WITHDRAWN`); `scripts/validate-verification-registry.py` passes on it.
- **VERIFIED:** `scripts/lint-plan-integrity.py` parses deliverable rows only
  with 6 or 15 columns and gate rows only with 6 or 10. The v5 template has 13
  and 11, so for a v5 plan it finds no deliverables and reports a pass without
  checking anything. See Section 15.
- **VERIFIED:** ledger row O90 records scoped exception D, expiring 2026-12-11,
  for the 5.0.0 validator requirement of Section 12 item 3. Its scope names 5.0.0
  only.
- **DOCUMENTED:** the two external Enterprise File Manager source documents named
  in the IS-1 plan Section 8.6 are read-only inputs outside this repository.
- **UNKNOWN:** whether the 5.1.0 activation in D8 can meet Section 12 item 3
  before exception D closes. See owner decision OD-3.

---

# Phase CS-1 — Phase capability map (guidance stage)

## 1. Objective

A planner or builder who expands one unit can run one command and get the
features and functions that the unit owns, which of them are ready to build now,
in a reproducible order, and why the others are blocked. The method for writing
each function's specification, the catalog that holds them, and the checks that
keep the catalog sound exist in the repository. One real unit packet has used
them, and its review says whether they are fit to become mandatory. After that,
standard 5.1.0 points to them as optional guidance.

## 2. Preconditions and Dependencies

- The owner approves this revision by a binding ledger row before any
  deliverable starts.
- Standard 5.0.0 is `ACTIVE` (O90). Before D1 starts, the builder records the
  SHA-256 of standard Sections 2, 3, 4 and 9 at the `main` commit it builds on.
  A change to the meaning of those sections before D8 merges invalidates the D1,
  D6 and D7 reviews until they are repeated; a purely editorial change does not.
- `docs/verification/units.yaml` (VR-1) is the only unit-state source the
  selector reads. VR-1 is closed (`verification-registry-vr1/closure.md`).
- D6 needs the two external source documents. If either is unavailable, D6 is
  `BLOCKED`; the IS-1 Section 8.7 table must not stand in for a raw source.
- Open owner decisions (they block only the deliverable named):
  - **OD-1, pilot unit (blocks D7).** Recommendation: unit 57 File Manager. It
    owns many features (F1 to F3, F7, F8, F24), has no packet yet, and depends on
    units that are not closed, so it exercises the blocked path of the selector.
    Alternative: unit 55 Ingestion Service, whose plan is `PROPOSED` v0.14.
  - **OD-2, fallback date for the 6.0.0 trigger (blocks D7 closure).**
    Recommendation: 2027-01-31. The separate 6.0.0 plan becomes due when D7
    closes or on that date, whichever comes first.
  - **OD-3, validator coverage for the 5.1.0 activation (blocks D8 only).**
    Section 12 item 3 applies to every later version. Either the validator
    alignment work closes exception D first, or the owner extends exception D
    to 5.1.0 in the D8 activation row. This plan does not choose. D1 to D7 do
    not depend on this decision.

## 3. Scope

### 3.1 In Scope

In: D1-D8. Out: everything listed in Section 3.2.

- A method document: definitions, the eight steps, a function template, and a
  traceability format (from 1.3.0).
- A catalog `docs/capabilities/catalog.yaml` with a JSON Schema, seeded with
  the IS-1 Section 8.7 features. Functions are added as units are expanded.
- `scripts/validate-capability-catalog.py`, with baseline and mutation tests.
- `scripts/select-phase-capabilities.py`, with fixture tests.
- CI steps in the required `Fast validations` job and CODEOWNERS lines for the
  new paths.
- A worked example with the baseline withheld, entered into the catalog.
- A pilot review of one real unit packet that used the map.
- Standard 5.1.0, after the pilot: an informative pointer in Section 2 step 2,
  an optional "Capability and Function Map" section in the template, and one
  Expand note in `docs/build-workflow.md`.

### 3.2 Out of Scope

- Making the map mandatory. That is a separate 6.0.0 plan, triggered by D7.
- Writing or building the pilot unit itself; D7 reviews its packet only.
- Filling the catalog for every unit. Each unit adds its own functions when it
  is expanded.
- Any change to the six maturity states, lifecycle steps, review caps or
  closure rules.
- An orphan-function linter beyond the validator rules in Section 8.2.
- Any work of `DOC-GROUNDING-PLAN`.

### 3.3 Prohibited Shortcuts

- Do not treat an API list as the full function inventory.
- Do not give a function two accountable owners.
- Do not treat a **Proposed** owner as an approved owner.
- Do not store maturity, status or closure claims in the catalog.
- Do not let selector output approve scope; the approved packet decides.
- Do not show the IS-1 crosswalk to the D6 deriver before the derivation is
  frozen.
- Do not infer `Reconciled`, `Running` or live `Verified` from repository files.

### 3.4 Applicability

| Area | Applies? | Reason / alternative proof |
| --- | --- | --- |
| Runtime | No | Repository files and CI only; no workload |
| Security | Yes | D3 to D5 add governance validators and CODEOWNERS lines and change CI; D8 changes the standard. These are security-controlling paths (`AGENTS.md` Section 14) |
| Tenancy | No | The catalog holds no tenant data; Section 11 adds a check that it never does |
| Migration | No | No database or data migration; Section 12 covers plan compatibility |
| Stateful work and recovery | No | No stateful component |
| Section 12 trigger | No | No trigger area. D5 pushes a change under `.github/`, which needs the owner's authorization (Section 16 preflight); D8 needs the owner's merge |
| Agent-Team | No | The optional profile is not used |

## 4. Processes Activated

| Process | Owner | Trigger | Inputs | Outputs | Failure destination | Change |
| --- | --- | --- | --- | --- | --- | --- |
| Capability expansion (lifecycle step 2) | Planner of each unit | A unit packet is created or materially revised | catalog, units registry, method | Capability and Function Map in the packet; new catalog functions | Packet review findings | `MODIFIED` (optional until 6.0.0) |
| Catalog validation | CI (`Fast validations`) | Any pull request | `docs/capabilities/catalog.yaml`, `units.yaml`, base catalog | pass, or named errors | Pull request check failure | `NEW` |
| Phase capability selection | Planner or builder | Manual, at Expand or preflight | unit number, catalog, units registry | ranked map (Markdown and JSON) | Exit code and error text | `NEW` |
| Pilot adoption review | Independent reviewer | Pilot packet approved | pilot packet, selector output, method | adoption review record | Method or tool revision | `NEW` |

## 5. Invariants

1. The catalog is not a status source. It holds no maturity, status, closure or
   date-of-completion field; unit state comes only from `units.yaml`, packets
   and closure records.
2. Every function has exactly one accountable owning unit. That unit exists in
   `units.yaml` and is not `WITHDRAWN`. Other units appear only as dependencies.
3. Catalog identifiers are immutable. They are never renumbered, reused or
   removed; a withdrawn entry stays with status `withdrawn`.
4. Every dependency resolves to a catalog function, and the dependency graph is
   acyclic.
5. The selector is deterministic, offline and read-only. The same input bytes
   give byte-identical output, and it writes no repository file.
6. Selector output is advice. A unit's scope is what its approved packet says;
   the builder builds only what the approved packet lists.
7. Neither the method nor the catalog redefines the six maturity states,
   the lifecycle steps or closure.
8. Until a separate 6.0.0 plan is activated, no validator fails a packet for a
   missing or different map.
9. Reverting any one deliverable leaves every existing plan and packet valid.

## 6. Deliverables

| ID | Outcome | Owner/layer/path | Dependencies | Risk/auth | Gate-test owner | Tests | Maturity | Exit Gate | Evidence | IIR | Repair | Closure |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| D1 | A reviewer can apply one documented eight-step method and get consistently shaped function specifications and traceability | Platform Architecture; `docs/capability-specification-method.md` | None | Tier C; no authorization | Independent reviewer (not the D1 author) | Structural checklist; missing-input negative case; ownerless-function fixture `docs/reviews/fixtures/capability-function-ownerless.md` | Specified to Coded | EG1 | `docs/evidence/capability-spec-cs1/eg1-method-review.md`; static | Text only; rerunning the checklist is repeatable | Delete the file before D7; after D7, revert through D7's rollback | EG1 `PASS` |
| D2 | The catalog contract exists and is seeded with every IS-1 Section 8.7 feature, with no functions invented | Platform Architecture; `docs/capabilities/catalog.yaml`, `docs/capabilities/catalog.schema.json`, `docs/capabilities/README.md` | D1 | Tier B; no authorization | Independent reviewer | Schema accepts the seed; every source gap F1 to F33 appears exactly once; no maturity field | Specified to Coded | EG2 | `docs/evidence/capability-spec-cs1/eg2-catalog-review.md`; static | Pure data; IDs immutable (Invariant 3) | Delete the folder (no consumer before D3) | EG2 `PASS` |
| D3 | CI rejects an unsound catalog and accepts the seed | Platform Engineering; `scripts/validate-capability-catalog.py`, `tests/test_validate_capability_catalog.py` | D2 | Tier A (governance validator); no authorization to author | Gate-test implementer independent of the D3 builder | Baseline pass; one mutation per rule of Section 8.2, each failing closed with its error code | Coded | EG3 | `docs/evidence/capability-spec-cs1/eg3-validator-run.md`; unit | Deterministic, offline, `yaml.safe_load`, pinned `pyyaml` and `jsonschema` from `scripts/requirements-lint.txt` | Revert the pull request; D5 then removes the CI step | EG3 `PASS` and the security pass of Section 11 |
| D4 | One command lists, for one unit, its owned functions as ready (ranked) or blocked (with reasons) | Platform Engineering; `scripts/select-phase-capabilities.py`, `tests/test_select_phase_capabilities.py`, `tests/fixtures/capability-selector/` | D3 | Tier A (reads governance data; output steers scope); no authorization to author | Gate-test implementer independent of the D4 builder | Ranking fixtures; blocked-reason fixtures; byte-identical rerun; unknown or withdrawn unit; invalid catalog; proposed owner flagged | Coded | EG4 | `docs/evidence/capability-spec-cs1/eg4-selector-run.md`; unit | Deterministic and read-only (Invariant 5); input hashes in the output | Revert the pull request | EG4 `PASS` and the security pass |
| D5 | The validator and both test suites run in the required `Fast validations` job, the `ID_REMOVED` check compares against the catalog at the pull request's base commit, and the new paths have a code owner | Platform Engineering; `.github/workflows/ci.yml`, `.github/CODEOWNERS` | D3, D4 | Tier A; pushing needs the owner's authorization (`AGENTS.md` Section 12, `.github/` rule); owner merge | Repository owner | CI run on the pull request head shows the new steps passing; a mutation branch shows the job failing; a branch that deletes a catalog ID fails `ID_REMOVED` | Coded | EG5 | `docs/evidence/capability-spec-cs1/eg5-ci-evidence.md`; static | Steps call repository scripts only; no new action or secret | Revert the pull request (owner merge) | EG5 `PASS` |
| D6 | With the baseline withheld, the method re-derives rename, move and copy as separate API functions plus at least one non-API function, and the selector places them correctly for unit 57 | Independent deriver; `docs/evidence/capability-spec-cs1/worked-example.md`; catalog entries | D1, D2, D4 | Tier C; no authorization (read-only external sources) | Separate comparison reviewer or the owner | Source hashes; frozen derivation; comparison; every difference explained; selector output for unit 57 retained | Coded to Verified | EG6 | worked example and comparison verdict; static | Pinned sources and method revision; rerun gives the same mapping or explains the difference | Remove the example and its catalog entries; return the method to D1 | EG6 `PASS` |
| D7 | One real unit packet used the map, and an independent review says whether the method, catalog and selector are fit to become mandatory | Independent reviewer; `docs/evidence/capability-spec-cs1/pilot-adoption-review.md` | D5, D6 | Tier C; no authorization; OD-1, OD-2 | Reviewer independent of the pilot planner | Map present (as a subsection of the packet's Section 6) and regenerated byte for byte; each listed function traced; usability findings; a go or no-go recommendation for 6.0.0 | Coded to Verified | EG7 | pilot review record; static | Record is append-only; the regeneration command is retained | A no-go recommendation is a valid result; the method returns to D1 for revision | EG7 `PASS` |
| D8 | Standard 5.1.0 points to the method and catalog as optional guidance, the template has an optional map section, and the build workflow mentions it at Expand | Platform Architecture; `docs/plan-and-phase-standard.md` (pointer only), `docs/templates/plan-and-closure-template-v5.md`, `docs/build-workflow.md`, the pins in `scripts/check-build-phase-adapters.py` and `scripts/validate-plan-standard-v5.py`, the contract manifest, ledger row | D1, D2, D3, D4, D5, D6, D7 | Tier A; activation pull request merged by the owner only (standard Section 12); OD-3; not started if D7 recommends no-go | Repository owner and an independent protected-path reviewer | Pointer resolves; the text has no `MUST`, `SHALL` or `REQUIRED`; version classified as minor; pins refreshed; all governance checks pass | Specified to Coded | EG8 | `docs/evidence/capability-spec-cs1/eg8-activation-review.md`; static | One activation pull request; pins and manifest regenerated, not hand-edited | Successor pull request and ledger row under standard Section 12 | EG8 `PASS` and the owner's merge |

### 6.1 ID registry

The scope is `CS`. D1 to D8 and EG1 to EG8 are registered as `D.CS.1` to
`D.CS.8` and `EG.CS.1` to `EG.CS.8` in
[`capability-specification-method-plan-id-registry.yaml`](capability-specification-method-plan-id-registry.yaml),
with the short forms as aliases.

## 7. Capability Maturity

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required | Effective | Evidence |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Capability specification method | No | No | N/A | N/A | N/A | No | Verified (static) | Not started | D1, D6; EG1, EG6 |
| Feature and function catalog with validator | No | No | N/A | N/A | N/A | No | Verified (static and unit) | Not started | D2, D3, D5; EG2, EG3, EG5 |
| Phase capability selector | No | No | N/A | N/A | N/A | No | Verified (unit) | Not started | D4, D6; EG4, EG6 |
| Pilot adoption | No | No | N/A | N/A | N/A | No | Verified (static) | Not started | D7; EG7 |
| Standard 5.1.0 guidance | No | No | N/A | N/A | N/A | No | Coded | Not started | D8; EG8 |

Specified evidence includes architecture and an independent adversarial
plan-review record. For every row, Declared, Reconciled and Running are `N/A`
because nothing is deployed; CI reachability through the required job (EG5)
is the alternative control. Verified here is static and unit proof only. It
says nothing about whether builders follow the guidance in practice; D7 is the
first evidence of that.

## Unit Register

Not applicable: this is a governance plan with one phase and no numbered units.
The Maturity Register row is added by the planner when this plan merges
(Planned) and filled at Specified after the plan review.

| Unit | Packet or record | Status | Effective maturity | Last verified revision | Updated (UTC) |
| --- | --- | --- | --- | --- | --- |

## 8. Technical Detail

### 8.1 Architecture and Ownership

Three parts, each with one owner:

- **Method** (`docs/capability-specification-method.md`, Platform
  Architecture): how to go from a source need to a function specification. It
  is guidance below the standard; the standard controls on conflict.
- **Catalog** (`docs/capabilities/`, Platform Architecture): the single list
  of features and functions, with each function's owning unit. Each unit's
  planner adds that unit's functions at Expand, in the unit's packet pull
  request.
- **Tools** (`scripts/validate-capability-catalog.py`,
  `scripts/select-phase-capabilities.py`, Platform Engineering): check the
  catalog and compute one unit's map. CODEOWNERS names the owner account for
  all new paths (D5).

Flow for one unit: the planner runs the selector, pastes its Markdown output
into the packet's "Capability and Function Map" section, adds missing
functions to the catalog using the method, reruns the selector, and the plan
reviewer checks that the pasted map equals a fresh run.

The eight method steps (from 1.3.0 Appendix A; the method document may use a
different decomposition only if it covers every element and records why):

| Step | Name | Output | Pass/fail check |
| --- | --- | --- | --- |
| 1 | Pin sources | source register with hashes | every entry has a content-addressed source |
| 2 | Enumerate features | features with stable IDs | every source need maps to a feature; no orphan feature |
| 3 | Enumerate functions per feature | functions of every kind | passes even when a feature has no API |
| 4 | Assign one owner per function | owner assignments | ownerless or two-owner function fails (`OWNER_REQUIRED`) |
| 5 | Specify contracts | contract per function, with transaction, idempotency, ordering and recovery | required fields for that kind present |
| 6 | Record dependencies | dependency edges | no edge adds a second owner |
| 7 | Build traceability | one trace row per function | every field set or explicitly open |
| 8 | Reconcile and freeze | frozen trace with revision | a rerun on unchanged inputs gives the same IDs and mapping, or explains each difference |

### 8.2 State and Data Model

`docs/capabilities/catalog.yaml`, schema `veridex-capability-catalog/1`:

- **Feature:** `id` (`FEAT.<SCOPE>.<n>`), `title`, `source_ids` (for example
  `[F5]`), `source` (repository path and anchor, or external document ID and
  version), `disposition` (`adopted`, `proposed`, `deferred`,
  `out_of_scope`, `withdrawn`).
- **Function:** `id` (`FN.<SCOPE>.<n>`), `title`, `feature`, `kind` (`api`,
  `event_producer`, `event_consumer`, `job`, `reconcile`, `ui`,
  `transform`), `owner_unit` (one integer), `owner_basis` (`adopted` or
  `proposed`, with `owner_source`), `depends_on` (function IDs),
  `contract` (path, or `open:` with a reason), `status` (`active`,
  `deferred`, `withdrawn`).

Validator rules, each with its own error code and mutation test:

| Code | Rule |
| --- | --- |
| `SCHEMA` | Document matches the JSON Schema; unknown keys fail |
| `DUPLICATE_ID` | Every feature and function ID is unique |
| `ID_REMOVED` | With `--base <file>`, no ID present in the base is missing or changed in kind |
| `OWNER_REQUIRED` | Every function has exactly one `owner_unit` |
| `OWNER_UNKNOWN` | The owner unit exists in `units.yaml` |
| `OWNER_WITHDRAWN` | An active function is not owned by a `WITHDRAWN` unit |
| `FEATURE_UNKNOWN` | Every function's feature exists |
| `DEPENDENCY_UNKNOWN` | Every `depends_on` entry exists |
| `DEPENDENCY_CYCLE` | The dependency graph is acyclic |
| `STATUS_FIELD` | No key named like a maturity state, `state`, `closed`, `verified` or `maturity` appears |
| `SOURCE_PATH` | A repository source path resolves inside the repository; `..`, absolute paths and symlinks out of the tree fail |
| `SEED_COVERAGE` | Each of F1 to F33 appears in exactly one feature's `source_ids` |

### 8.3 API and Event Contracts

Command:
`python3 scripts/select-phase-capabilities.py --unit <N> [--catalog <path>]
[--registry <path>] [--format markdown|json]`.

1. Validate the catalog with the D3 rules first; on failure, exit 2 and print
   the errors.
2. If unit N is unknown or `WITHDRAWN`, exit 3.
3. **Owned:** the functions with `owner_unit` N and status `active`.
4. **Ready:** an owned function is ready when every dependency owned by N is
   ready and every dependency owned by another unit M has M's state `CLOSED` in
   `units.yaml`. Otherwise it is **blocked**, with each unmet dependency, its
   owning unit and that unit's state. A closed unit does not prove that a given
   function was inside what it closed, and the catalog holds no status
   (Invariant 1), so the output labels each external dependency "met by unit
   state; confirm in unit M's closure record". The planner confirms each one.
5. **Ranked:** ready functions sort by (a) internal depth, ascending (the
   longest chain of N's own dependencies; 0 for none), then (b) unblock count,
   descending (the number of distinct other units that own an `active`
   function which depends on this one, directly or transitively), then (c) ID,
   ascending. Blocked functions sort by the number of unmet dependencies,
   ascending, then by ID.
6. Functions whose `owner_basis` is `proposed` are marked "owner not yet
   decided" in both lists.
7. Features appear with counts of their ready and blocked functions.
8. The output starts with the SHA-256 of the catalog and the registry file. It
   contains no wall-clock time, absolute path or host name.

Exit codes: 0 map produced (even if everything is blocked), 2 invalid
catalog, 3 unknown or withdrawn unit, 1 any other error.

### 8.4 Transactions, Idempotency, and Ordering

The tools only read. Running either tool twice on the same bytes gives the
same output. Catalog changes ride in the pull request of the unit that needs
them, so two units adding functions concurrently conflict as ordinary Git
merges; `DUPLICATE_ID` catches a lost conflict. The method's step 5 asks each
function's specification for its transaction, retry, duplicate, ordering and
recovery behavior where they apply.

### 8.5 Runtime and Capacity

No runtime. The catalog has a size cap of 1 MiB and the validator refuses
larger files (`SCHEMA`), so a pathological file cannot slow CI.

### 8.6 IIR Delivery

- **Immutable:** catalog IDs are never reused or removed (Invariant 3, checked
  by `ID_REMOVED` in CI against the catalog at the pull request's base commit,
  which the D5 step fetches explicitly; a missing base file fails closed except
  when the catalog is being created); reviewed evidence is never rewritten;
  corrections are new commits.
- **Idempotent:** both tools are pure functions of their input bytes; the
  selector's output carries the input hashes so a reviewer can confirm it.
- **Repeatable:** a clean checkout holds the tools, pinned dependencies,
  fixtures and evidence commands; nothing reads the network, the clock or the
  workstation.

### 8.7 Agent-Team Charter

Not applicable: this plan does not opt into the optional Agent-Team profile.
The review loop is that of standard Section 7 at the tier of each
deliverable; the plan review runs at Tier A because D3, D4, D5 and D8 are
Tier A.

## 9. Failure Model

| Failure | Durable state | Caller result | Retry/recovery owner | Reconciliation | Alert |
| --- | --- | --- | --- | --- | --- |
| Catalog edit breaks a rule | Pull request head | CI fails with the error code | Pull request author | Fix the entry and push | CI check failure |
| ID removed or renumbered | Pull request head | `ID_REMOVED` | Pull request author | Restore the ID; mark it `withdrawn` instead | CI check failure |
| Map in a packet differs from a fresh run | Packet text | Plan review finding | Unit planner | Rerun the selector and paste its output | Review finding |
| `units.yaml` state is stale | Registry file | Selector marks a function blocked (or ready) on stale data | VR-1 owner | Update the registry through its own process; the map shows the registry hash used | None; the hash shows which registry was read |
| Method fails on real material | Pilot record | EG7 records no-go; D8 does not start | Platform Architecture | Revise D1; repeat D6 and D7 | Review finding |
| A closed unit's scope did not include a dependency the map shows as met | Packet text | Planner finds it at confirmation (Section 8.3 step 4) | Unit planner | Add the missing function to the catalog under its real owner; rerun | Review finding |
| A raw source for D6 is missing | None | D6 `BLOCKED` | Platform Architecture | Stage the source with its hash | None |

## 10. Observability and SLOs

No runtime telemetry applies. The signals are CI results and review records.

| SLI | Threshold | Measurement | Alert | Dashboard |
| --- | --- | --- | --- | --- |
| Validator mutation coverage | 100% of rules in Section 8.2 | EG3 test run | CI failure | N/A |
| Selector determinism | Byte-identical across 2 runs | EG4 test | CI failure | N/A |
| Map freshness in reviewed packets | 100% equal to a fresh run | Plan review checklist | Review finding | N/A |

## 11. Security and Privacy

- **Assets and trust boundaries:** the catalog and both tools are governance
  inputs. A bad catalog could steer a unit's scope, so the tools are protected
  as governance validators: CODEOWNERS entries (D5), Tier A review and an
  independent security pass for D3, D4, D5 and D8.
- **Untrusted input:** the catalog comes from pull requests. The tools use
  `yaml.safe_load` only, cap the file size, reject unknown keys, never run or
  import catalog content, and refuse paths outside the repository
  (`SOURCE_PATH`).
- **Authority:** selector output is advice (Invariant 6). It cannot approve
  scope, waive a gate or set maturity. The `STATUS_FIELD` rule stops the
  catalog from becoming a second status source.
- **Tenancy and data:** the catalog holds names and identifiers only. The
  security pass checks that no fixture or seed entry holds tenant data,
  secrets, IP addresses or personal data.
- **Supply chain:** no new dependency; `pyyaml` and `jsonschema` stay pinned in
  `scripts/requirements-lint.txt`. D5 adds no third-party action and no secret.
- **Attacks the security pass must try (D3 to D5):** a YAML alias bomb; a
  Python-tag payload; a `../` and an absolute `source` path; a function with
  two owners written as a list; an ID silently removed; a `state: CLOSED` key
  smuggled under another name; a cycle of length one and of length three; a
  catalog edit that turns a blocked function ready without a registry change;
  and a CI edit that skips the step on pull requests.
- **Verdict binding:** each review verdict names the exact commit it read; any
  later byte makes it stale (standard Section 7).

## 12. Migration and Compatibility

- Existing plans and packets do not change. Under 5.1.0 the map section is
  optional, so no validator fails a packet without it (Invariant 8).
- 5.1.0 is a minor version under standard Section 12: it adds guidance and an
  optional section, and changes no obligation. If the reviewers find that any
  text creates an obligation, D8 stops and the change moves to the 6.0.0 plan.
- Packets approved under 5.0.0 keep their version; a packet revised after 5.1.0
  activates moves to 5.1.0 as Section 12 says, which adds nothing they must do.
- 6.0.0, if the pilot recommends it, is a separate plan with its own review,
  validators and activation pull request.

## 13. Exit Gates

| ID | Assertion | D/invariant | Maturity | Method | Proof class | Protected? / owner | Threshold | Evidence | Revalidation | Result |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| EG1 | The eight steps each define inputs, outputs and a falsifiable check; definitions and the template require one owner and cover non-API functions; nothing redefines maturity or lifecycle | D1; INV 2, 7 | Specified to Coded | Independent checklist review plus the ownerless fixture | static | No / Platform Architecture | 8 of 8 steps; fixture fails with `OWNER_REQUIRED`; zero conflicting definitions | `eg1-method-review.md` | Method text or standard Sections 2, 3, 4, 9 change | `PENDING` |
| EG2 | The schema accepts the seed; F1 to F33 each appear exactly once; no function is invented; no status field exists | D2; INV 1, 3 | Specified to Coded | Schema run plus reviewer comparison with IS-1 Section 8.7 | static | No / Platform Architecture | 33 of 33 source gaps; 0 functions without a source | `eg2-catalog-review.md` | Seed or IS-1 Section 8.7 changes | `PENDING` |
| EG3 | The validator passes the seed and fails every mutation with its own code | D3; INV 1-4 | Coded | `python3 -m pytest -q tests/test_validate_capability_catalog.py` from a clean checkout | unit | Yes / gate-test implementer independent of the builder | 12 of 12 rules have a failing mutation; baseline passes | `eg3-validator-run.md` | Validator, schema or rules change | `PENDING` |
| EG4 | The selector is deterministic, ranks and blocks exactly as Section 8.3 says, and rejects bad input with the right exit code | D4; INV 5, 6 | Coded | `python3 -m pytest -q tests/test_select_phase_capabilities.py` | unit | Yes / gate-test implementer independent of the builder | All ranking and blocked fixtures; 2 runs byte-identical; exit codes 2 and 3 seen | `eg4-selector-run.md` | Selector or Section 8.3 changes | `PENDING` |
| EG5 | The required `Fast validations` job runs the validator and both test suites on every pull request, fails on a mutation, and the new paths have a code owner | D5 | Coded | CI run on the pull request head and on a mutation branch; CODEOWNERS diff | static | Yes / repository owner | Both runs as expected; an `ID_REMOVED` failure seen; every new path of D1 to D4 owned | `eg5-ci-evidence.md` | `ci.yml` or CODEOWNERS changes | `PENDING` |
| EG6 | With the baseline withheld, the derivation has rename, move and copy as separate API functions and at least one non-API function, every difference from IS-1 Section 8.7 is explained, and the selector output for unit 57 matches Section 8.3 | D6; INV 2, 4 | Coded to Verified | Pin source hashes; apply the eight steps; freeze; reveal and compare; run the selector | static | No / separate comparison reviewer | 3 of 3 API and at least 1 non-API function; 0 unexplained differences; independence disclosed | `worked-example.md` | Method, sources, baseline or selector change | `PENDING` |
| EG7 | One real unit packet carried a map equal to a fresh selector run, each listed function traces to the catalog, each external dependency shown as met was confirmed in its unit's closure record, and an independent review records findings and a go or no-go for 6.0.0 | D7; INV 6 | Coded to Verified | Regenerate the map; trace review; usability findings | static | No / reviewer independent of the pilot planner | Map byte-identical; 100% of functions traced; 100% of met dependencies confirmed; recommendation recorded | `pilot-adoption-review.md` | Pilot packet revised | `PENDING` |
| EG8 | 5.1.0 adds only an informative pointer, an optional template section and one Expand note; it is classified minor; pins and manifest are refreshed; all governance checks pass; the owner merges it | D8; INV 7, 8 | Specified to Coded | Diff review of the activation pull request; normative-word search; checks on its head | static | Yes / owner and protected-path reviewer | 0 new obligations; all required checks `success` on the head | `eg8-activation-review.md` | Any later change to the standard or template | `PENDING` |

All evidence files are under `docs/evidence/capability-spec-cs1/`.

### Protected Gate Ownership

| Gate/path | Builder | Specification owner | Test implementer | Approver/CODEOWNER | Independence result/evidence |
| --- | --- | --- | --- | --- | --- |
| EG3 / `tests/test_validate_capability_catalog.py` | D3 builder (to be named) | Platform Architecture (this plan, Section 8.2) | Agent session separate from the D3 builder | Repository owner | `PENDING` |
| EG4 / `tests/test_select_phase_capabilities.py` | D4 builder (to be named) | Platform Architecture (this plan, Section 8.3) | Agent session separate from the D4 builder | Repository owner | `PENDING` |
| EG5 / `.github/workflows/ci.yml`, `.github/CODEOWNERS` | D5 builder (to be named) | Platform Engineering | Repository owner reads the CI runs | Repository owner | `PENDING` |
| EG8 / `docs/plan-and-phase-standard.md`, template, pins | D8 builder (to be named) | Platform Architecture | Independent protected-path reviewer | Repository owner (merge) | `PENDING` |

The owner and agents share one GitHub account, so independence is shown by
separate sessions and review records, not by account. Validators do not yet
check these identity combinations (exception D, O90).

## 14. Rollback

- **Triggers and authority:** a failed gate, a review finding of normative
  effect in D8, or the owner's order. The owner authorizes any rollback of D5
  or D8.
- **Reversal:** each deliverable is one pull request, reverted by a revert pull
  request. Order: D8 (successor pull request and ledger row under standard
  Section 12), then D5 (owner merge), then D4, D3, D2, D1. Reverting D3 without
  D5 would break CI, so D5's revert goes first or in the same pull request.
- **Data:** none. Catalog entries added by unit packets after D2 stay in Git
  history; if the catalog is removed, those packets keep their pasted maps as
  plain text.
- **In-flight work:** a unit packet under review that uses the map continues; its
  map becomes plain text with no tool behind it.
- **Verification:** from a clean checkout after the revert, all required checks
  pass, no live link points to a removed file, and the standard's version and
  status are consistent.

## 15. Residual Risks and Deferred Work

| Risk/work | Severity | Control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |
| `lint-plan-integrity.py` checks nothing for v5 plans (13- and 11-column rows), including this one | Medium | Reviewers check deliverable and gate consistency by hand; reported to the validator alignment work (exception D) | Platform Engineering | 2026-12-11 (exception D expiry) | Outside this plan |
| Guidance stays optional and may not be used | Medium | D7 pilot; OD-2 fallback date for the 6.0.0 plan | Repository owner | OD-2 date | D7 |
| A closed unit may not have delivered a function the map treats as a met dependency | Medium | Output labels each such dependency; the planner confirms it in the closure record (Section 8.3 step 4); EG7 checks the confirmations | Unit planners | 6.0.0 plan | D7 |
| Catalog covers only file-manager features at first | Low | Each unit adds its functions at Expand; the selector reports an empty map plainly | Unit planners | 6.0.0 plan | Outside this plan |
| Stale `units.yaml` gives a wrong ready list | Medium | Output names the registry hash; reviewers compare it with `main` | VR-1 owner | Ongoing | Outside this plan |
| D8 may not meet Section 12 item 3 while exception D is open | High | OD-3; D8 is `BLOCKED` until the owner decides; D1 to D7 are unaffected | Repository owner | Before D8 | D8 |
| Owner and agents share one account | Medium | Separate sessions and review records; owner merges D5 and D8 | Repository owner | Ongoing | Outside this plan |
| Mandatory adoption (6.0.0) | Deferred | Separate plan, due when D7 closes or on the OD-2 date | Platform Architecture | OD-2 date | Separate plan |

## 16. Evidence Manifest

| Evidence | D/EG | Packet rev | Proof | Commit/image | Target | UTC | Captured by | Invocation | Hash/ID | Retention | Result | Limits |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `eg1-method-review.md` | D1/EG1 | 2.0.0 | static | pending | repository | pending | independent reviewer | checklist and ownerless fixture | pending | repository lifetime | `PENDING` | structure and semantics only |
| `eg2-catalog-review.md` | D2/EG2 | 2.0.0 | static | pending | repository | pending | independent reviewer | schema run; coverage comparison | pending | repository lifetime | `PENDING` | seed only |
| `eg3-validator-run.md` | D3/EG3 | 2.0.0 | unit | pending | repository | pending | gate-test implementer | pytest command in EG3 | pending | repository lifetime | `PENDING` | structure, not meaning |
| `eg4-selector-run.md` | D4/EG4 | 2.0.0 | unit | pending | repository | pending | gate-test implementer | pytest command in EG4 | pending | repository lifetime | `PENDING` | fixtures only |
| `eg5-ci-evidence.md` | D5/EG5 | 2.0.0 | static | pending | GitHub Actions | pending | builder, read by owner | CI run IDs on head and mutation branch | pending | repository lifetime | `PENDING` | does not prove branch protection |
| `worked-example.md` | D6/EG6 | 2.0.0 | static | pending | repository plus pinned external sources | pending | deriver and comparison reviewer | eight steps; selector for unit 57 | pending | repository lifetime | `PENDING` | one feature group only |
| `pilot-adoption-review.md` | D7/EG7 | 2.0.0 | static | pending | repository | pending | independent reviewer | regeneration; trace review | pending | repository lifetime | `PENDING` | one unit only |
| `eg8-activation-review.md` | D8/EG8 | 2.0.0 | static | pending | protected `main` | pending | protected-path reviewer | diff, word search, checks on head | pending | repository lifetime | `PENDING` | guidance, not adoption |

### Review Manifest

| Seq | Counter | Role / security-pass status | Pass type | Packet hash | Candidate SHA | Reviewer / independence | Scope | Findings/status | Cost/budget | Verdict | UTC | Evidence |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |

No review of revision 2.0.0 has run. Earlier 1.x reviews are listed for
history only; they reviewed text that this revision replaces and do not count
toward this revision's cap: the coordination Tier 2 and security reviews of
1.3.0 under `docs/evidence/research-grounding-dg-1/` (2026-10-13).

### Execution authorization preflight

| Authority class | Command/resource scope | Identity | Expiry | Current-session evidence | Status |
| --- | --- | --- | --- | --- | --- |
| Push of a branch that changes `.github/` (D5) | `git push` of the D5 branch; opening its pull request | default `gh` and git identity | session | none | `AUTHORIZATION_REQUIRED` |
| Merge of D5 | owner merge of the D5 pull request | repository owner | N/A | none | `AUTHORIZATION_REQUIRED` |
| Merge of the 5.1.0 activation (D8) | owner merge only; an agent never merges it | repository owner | N/A | none | `AUTHORIZATION_REQUIRED` |
| Read of external source documents (D6) | read-only copies of the two Enterprise File Manager documents | owner's workstation | N/A | none | `AUTHORIZATION_REQUIRED` (the owner stages the copies) |

Repository references describe the planned boundary but never replace
interactive current-session authorization where `AGENTS.md` requires it.

### Closure readiness

- Exit Gates EG1 to EG8: all `PENDING`.
- Required maturity: not met (Section 7).
- Rollback: specified, not exercised.
- Residual risks: OD-1, OD-2 and OD-3 open; none authorized.
- Evidence Manifest: empty.
- Status: `OPEN`. Closure record: not created.
