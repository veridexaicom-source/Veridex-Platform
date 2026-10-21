# Capability Specification Method Plan

## Document Control

| Field | Value |
| --- | --- |
| Status | `DRAFT` (revision 2.2.0 is not approved; no earlier revision was approved or merged to `main`) |
| Plan ID and revision | `CAPABILITY-SPEC-METHOD-PLAN` revision `2.2.0` |
| Standard version | `VERIDEX-PLAN-STANDARD` 5.0.0 (`ACTIVE` from the merge of pull request #694, ledger row O90) |
| Owner / approver | Platform Architecture / repository owner. Approval is a binding gate-ledger row that the owner merges, after the independent reviews listed in the Review Manifest (Section 16) under standard Section 7 |
| Created / revised | 2026-10-10 / 2026-10-21 |
| Target | GitHub repository `veridexaicom-source/Veridex-Platform` (repository files and CI only; no cluster target) |
| Decisions / parent / ID registry | `AGENTS.md`; `docs/plan-and-phase-standard.md`; `docs/evidence/gate-ledger.md` (O48, O90, O91); parent: none; registry: [`capability-specification-method-plan-id-registry.yaml`](capability-specification-method-plan-id-registry.yaml) |
| Supersedes | Revisions 2.1.0 (commit `d80bf1b1`) and 2.0.0 (commit `1e67dcf1`), both in this pull request, revision 1.3.0 (commit `0c8f2668`, branch `docs/standard-4-plan-coordination`) and revision 1.2.0 (commit `0df6f61d`, branch `feat/wip-plans`). None was approved or merged; all stay in Git history |

Planner role: planning agent. Provenance: revisions 1.1.0 to 1.3.0 by earlier
planning sessions; revisions 2.0.0 to 2.2.0 by Claude Code (Opus 5.5). Approving
this plan authorizes the build of its deliverables only. Each deliverable pull
request still needs its own review, and every action that `AGENTS.md` Sections 4,
9, 12 and 15 reserve for the owner still needs the owner's authorization in the
session.

**Owner direction (2026-10-21, chat; binds only when the approval row records
it).** Add a capability function to the build and the standard that lists the
features and functions best suited to each phase; roll it out in stages
(guidance first, mandatory later through a separate 6.0.0 plan); carry it in
this plan; select by "owned, ready and ranked". After the first reviews the
owner also directed: protect the tools so that an agent cannot merge a change to
the validator together with the catalog unchecked, and drop the worked example.
After the second reviews the owner chose (option 2): an agent-merged catalog
pull request that changes ownership, status, dependencies or dispositions is
accepted as a recorded residual risk, with the checks tightened (ledger IDs
from the base ledger only, a fresh `change_ref` per change, and a cited packet
that names the function).

**Conflict reported to the owner (`AGENTS.md` Section 0).** Tier 2 review 2
(R2-2) found a conflict of instructions: standard 5.0.0 Section 7 requires an
independent review "for every material change", while the `AGENTS.md` section
"Agent Merges During App Build" makes a reviewer no condition of an agent
merge. Whether a catalog edit that changes a function's owner, status or
dependencies is "material" is a judgment this plan cannot make. The owner's
option 2 choice implies that such edits may be agent-merged, but a chat choice
does not bind. **This plan therefore keeps every catalog pull request
owner-merged until the approval row of this plan records the owner's ruling on
R2-2 and the acceptance of the residual risk** (Section 6.2). Nothing else in
this plan depends on that ruling.

**What changed in 2.2.0.** It answers Tier 2 review 2 (R2-1 to R2-19) and
security review 2 (SEC2-1 to SEC2-12) of head `d80bf1b1`, both
`REQUEST CHANGES`. The main changes: every tool and test runs in isolated
Python mode, and the pin step also pins both requirements files, checks the
installed library versions and refuses files that could shadow an import
(SEC2-1, SEC2-2, R2-3, R2-4); the fixture manifest hash is defined over the Git
tree (SEC2-3, R2-9); the Section 11 claim is reworded to what the controls
really do (SEC2-4); governed deltas are tightened and widened, and the
remaining gap is an accepted residual with an owner (SEC2-5, SEC2-6, R2-1,
R2-10); the commit line is left out of `--verify-map` (R2-5); paths may hold
single spaces so the real IS-1 path passes (SEC2-12, R2-7); unit IDs are
compared as decimal strings (R2-8); and the gates, rollback and closure terms
are aligned with the standard (R2-11 to R2-18). Section 15 lists every
disposition.

**What changed in 2.1.0.** It answers Tier 2 review 1 (F1 to F15) and security
review 1 (SEC-1 to SEC-16) of head `1e67dcf1`, both `REQUEST CHANGES`
(`docs/evidence/capability-spec-cs1/plan-review-tier2-1-2026-10-21.md`,
`plan-review-security-1-2026-10-21.md`). The main changes:

1. The tools are renamed `scripts/lint-capability-catalog.py` and
   `scripts/check-phase-capabilities.py`, so the `AGENTS.md` owner-merge rule
   covers them, and the CI step pins the SHA-256 of every tool, test and schema
   file, so changing any of them means changing `.github/`, which only the owner
   merges (SEC-1, F8; Section 8.8).
2. A strict loader contract and 24 validator rules plus one CI pin check replace
   the 12 rules, including
   duplicate keys, YAML typing, aliases, limits, governance deltas, injection-safe
   text and data hygiene (SEC-2 to SEC-9, SEC-14 to SEC-16, F3 to F6).
3. The selector's readiness rules cover every state, its ordering is numeric,
   and it can verify a pasted map (F3, SEC-10).
4. The CI base comparison is defined per event and fails closed (SEC-6, F7,
   SEC-13).
5. D6, the worked example, is withdrawn on the owner's direction; its
   identifiers stay registered as withdrawn (F9, F14, SEC-11).
6. The pilot has an owner, a start trigger and an end rule (F2).
7. D8 lists the real validator, archive and adapter work of a 5.1.0 activation
   and a stronger obligation check (F1, F10, SEC-12).

Section 15 lists every finding with its disposition.

Material claim labels (inspection of `origin/main` at `3896a528`, 2026-10-21):

- **VERIFIED:** standard 5.0.0 Section 2 step 2 (Expand) requires each packet to
  create a "capability list", and no section, template field or validator defines
  its content or how it is chosen.
- **VERIFIED:** `docs/Engineering Documents/sequential-service-build-plan-v2.md`
  Section 8.7 maps source gaps F1 to F33 to owning units. Some rows give one
  feature more than one unit (F5: units 59, 55 and 57), some give a **Proposed**
  owner, F22 and F26 are deferred with no unit scope, and F32 and F33 are out of
  scope.
- **VERIFIED:** `docs/verification/units.yaml` lists 102 units with a `state`
  field (`CLOSED`, `IN_PROGRESS`, `BLOCKED`, `NOT_STARTED`, `DEFERRED`,
  `WITHDRAWN`); `scripts/validate-verification-registry.py` passes on it. All
  102 `id` values are unquoted integers (`grep -cE "^- id: [0-9]+$"` returns
  102; no quoted id exists).
- **VERIFIED:** the IS-1 plan's repository path,
  `docs/Engineering Documents/sequential-service-build-plan-v2.md`, contains a
  space.
- **VERIFIED:** branch protection on `main` requires 0 approvals, has code-owner
  review off and `strict` off. CODEOWNERS is therefore a review aid, not a
  control.
- **VERIFIED:** the `AGENTS.md` section "Agent Merges During App Build" requires
  the owner to merge a pull request that touches `.github/`, `scripts/lint-*`,
  `scripts/check-*`, the contract manifest, CODEOWNERS or branch protection.
- **VERIFIED:** `.github/workflows/ci.yml` runs on `pull_request`, `push` to
  `main` and `workflow_dispatch`, with `permissions: contents: read`; its
  `fast-validation` job checks out with `fetch-depth: 0`, skips draft pull
  requests, and gates several steps on a path classifier.
- **VERIFIED:** `yaml.safe_load` keeps the last of two duplicate keys and loads
  `057` as 47, `0x39` as 57, `1:30` as 90, `1_0` as 10 and `yes` as `True`
  (PyYAML 6.0.2, run 2026-10-21). `scripts/generate-verification-dashboard.py`
  already defines `_UniqueKeyLoader` to reject duplicate keys. Security
  review 2 also found (VERIFIED in its record) that 3,000-deep flow nesting
  raises `RecursionError` inside PyYAML's composer, before any check on the
  composed tree can run, and that `python3 scripts/<tool>.py` puts `scripts/`
  first on the import path, so a file such as `scripts/yaml.py` shadows PyYAML
  unless Python runs in isolated mode.
- **VERIFIED:** the `fast-validation` job installs
  `scripts/requirements-lint.txt`; no `conftest.py`, `pytest.ini`,
  `pyproject.toml`, `tox.ini` or `setup.cfg` exists in the repository today.
- **VERIFIED:** `scripts/validate-plan-standard-v5.py` requires the literal
  version `5.0.0`, the 4.0.0 archive, exactly 16 numbered packet headings in the
  template, and one ledger row with a fixed activation text.
- **VERIFIED:** `scripts/lint-plan-integrity.py` reads deliverable rows of 6 or
  15 columns and gate rows of 6 or 10. Each 13-column v5 deliverable row is
  rejected with an error, but when no row parses the function returns no errors,
  so a v5 plan passes without being checked.
- **VERIFIED:** ledger row O90 records scoped exception D, expiring 2026-12-11,
  for the 5.0.0 validator requirement of Section 12 item 3; its scope names
  5.0.0 only.
- **UNKNOWN:** whether the 5.1.0 activation in D8 can meet Section 12 item 3
  before exception D closes. See owner decision OD-3.

---

# Phase CS-1 — Phase capability map (guidance stage)

## 1. Objective

A planner or builder who expands one unit can run one command and get the
features and functions that the unit owns, which of them are ready to build now,
in a reproducible order, and why the others are blocked. The method for writing
each function's specification, the catalog that holds them, and the checks that
keep the catalog sound exist in the repository, and no one can change those
checks without the owner's merge. One real unit packet has used them, and its
review says whether they are fit to become mandatory. After that, standard 5.1.0
points to them as optional guidance.

## 2. Preconditions and Dependencies

- The owner approves this revision by a binding ledger row before any
  deliverable starts.
- Standard 5.0.0 is `ACTIVE` (O90). Before D1 starts, the builder records the
  SHA-256 of standard Sections 2, 3, 4 and 9 at the `main` commit it builds on.
  A change to the meaning of those sections before D8 merges invalidates the D1
  and D7 reviews until they are repeated; a purely editorial change does not.
  D8's own pointer in Section 2 is exempt from this rule.
- `docs/verification/units.yaml` (VR-1, closed) is the only unit-state source
  the selector reads.
- **Pilot packet (precondition of D7).** The planner of the pilot unit named by
  OD-1 writes that unit's packet, including a Capability and Function Map made
  with the selector, as ordinary work under that unit's own plan. It may start
  once D5 merges. It is not a deliverable of this plan, and this plan grants it
  no authority.
- Open owner decisions (each blocks only the deliverable named):
  - **OD-1, pilot unit and its planner (blocks D7).** The owner names both.
    Recommendation: unit 57 File Manager. It owns many features (F1 to F3, F7,
    F8, F24), has no packet yet, and depends on units that are not closed, so it
    exercises the blocked path of the selector. Alternative: unit 55 Ingestion
    Service. The pilot planner is a planning session that is not the D7
    reviewer.
  - **OD-2, end date for the pilot (blocks D7 closure).** Recommendation:
    2027-01-31. If no approved pilot packet exists by then, EG7 is `BLOCKED`,
    D8 does not start, the plan's closure record gives the verdict `BLOCKED`
    with the reason, and the owner decides whether a 6.0.0 plan proceeds without
    pilot evidence.
  - **OD-4, ruling on the review conflict R2-2 and acceptance of the governed
    catalog-edit residual (blocks agent merges of catalog pull requests only).**
    The owner's chat choice (option 2) is recorded above; the approval row of
    this plan records the ruling and the acceptance, with an expiry. Until it
    merges, every catalog pull request is owner-merged.
  - **OD-5, scope confirmation (R2-19).** The owner confirms in the approval row
    that the validator's full rule set, `--verify-map`, JSON output and
    `DATA_HYGIENE` over fixtures are in scope. Recommendation: keep them; they
    carry the owner's direction to protect the tools and the security findings.
  - **OD-3, validator coverage for the 5.1.0 activation (blocks D8 only).**
    Section 12 item 3 applies to every later version. Either the validator
    alignment work closes exception D first, or the owner extends exception D
    to 5.1.0 in the D8 activation row. This plan does not choose. D1 to D7 do
    not depend on this decision and are no proof for D8.

## 3. Scope

### 3.1 In Scope

In: D1-D5, D7, D8. Out: everything listed in Section 3.2.

- A method document: definitions, the eight steps, a function template, and a
  traceability format.
- A catalog `docs/capabilities/catalog.yaml` with a JSON Schema, seeded with
  the IS-1 Section 8.7 features. The seed is needed so that the pilot has
  real entries to select from. Functions are added as units are expanded.
- `scripts/lint-capability-catalog.py`, with baseline and mutation tests.
- `scripts/check-phase-capabilities.py`, with fixture tests and a map
  verification mode.
- CI steps in the required `Fast validations` job that pin every tool, test and
  schema file by SHA-256, and CODEOWNERS lines for the new paths.
- A pilot review of one real unit packet that used the map.
- Standard 5.1.0, after the pilot: an informative pointer in Section 2 step 2,
  an optional map subsection in the template, one Expand note in
  `docs/build-workflow.md`, and the validator and adapter changes that a 5.1.0
  activation needs.

### 3.2 Out of Scope

- The worked example (former D6), withdrawn in 2.1.0.
- Making the map mandatory. That is a separate 6.0.0 plan, triggered by D7.
- Writing or building the pilot unit itself; D7 reviews its packet only.
- Filling the catalog for every unit. Each unit adds its own functions when it
  is expanded.
- Any change to the six maturity states, lifecycle steps, review caps or
  closure rules.
- Turning on code-owner review or approvals in branch protection (an owner
  setting; Section 15).
- Hash-pinned (`--require-hashes`) Python requirements (Section 15).
- Any work of `DOC-GROUNDING-PLAN`.

### 3.3 Prohibited Shortcuts

- Do not treat an API list as the full function inventory.
- Do not give a function two accountable owners.
- Do not treat a **Proposed** owner as an approved owner.
- Do not put maturity, completion or unit-state claims in the catalog.
- Do not let selector output approve scope; the approved packet decides.
- Do not load YAML with `yaml.load`, `yaml.safe_load` or any loader other than
  the one in Section 8.2.
- Do not run a tool or test outside isolated Python mode (Section 8.8).
- Do not gate a new CI step on the path classifier or pass it untrusted values
  inline.
- Do not agent-merge a catalog pull request before D5 merges, or before OD-4
  binds.
- Do not infer `Reconciled`, `Running` or live `Verified` from repository files.

### 3.4 Applicability

| Area | Applies? | Reason / alternative proof |
| --- | --- | --- |
| Runtime | No | Repository files and CI only; no workload |
| Security | Yes | D3 to D5 add governance validators, CI pins and CODEOWNERS lines; D8 changes the standard and its validator. These are security-controlling paths (`AGENTS.md` Section 14) |
| Tenancy | No | The catalog holds no tenant data; the `DATA_HYGIENE` rule enforces it |
| Migration | No | No database or data migration; Section 12 covers plan compatibility |
| Stateful work and recovery | No | No stateful component |
| Section 12 trigger | No | No trigger area. Every push of the D5 branch changes `.github/` and needs the owner's authorization (Section 16 preflight); D3, D4, D5 and D8 are owner-merged |
| Agent-Team | No | The optional profile is not used |

## 4. Processes Activated

| Process | Owner | Trigger | Inputs | Outputs | Failure destination | Change |
| --- | --- | --- | --- | --- | --- | --- |
| Capability expansion (lifecycle step 2) | Planner of each unit | A unit packet is created or materially revised | catalog, units registry, method | Capability and Function Map in the packet; new catalog functions | Packet review findings | `MODIFIED` (optional until 6.0.0) |
| Catalog validation | CI (`Fast validations`) | Every non-draft pull request, every push to `main`, every manual run | catalog, schema, `units.yaml`, base catalog | pass, or named error codes | Required check failure | `NEW` |
| Tool integrity check | CI (`Fast validations`) | Same as above | SHA-256 literals in `ci.yml` | pass, or `PIN_MISMATCH` | Required check failure | `NEW` |
| Phase capability selection | Planner or builder | Manual, at Expand or preflight | unit number, catalog, units registry | ranked map (Markdown and JSON) | Exit code and error text | `NEW` |
| Map verification | Plan reviewer | Packet review | pasted map, current inputs | match or mismatch report | Review finding | `NEW` |
| Pilot adoption review | Independent reviewer | Pilot packet approved | pilot packet, selector output, method | adoption review record | Method or tool revision | `NEW` |

## 5. Invariants

1. The catalog makes no maturity, completion or unit-state claim. Its only
   lifecycle fields are a feature's `disposition` and a function's `status`,
   which say whether an entry is listed, not how far it is built. Unit state
   comes only from `units.yaml`, packets and closure records.
2. Every function has exactly one accountable owning unit. That unit exists in
   `units.yaml` and is not `WITHDRAWN`. Other units appear only as dependencies.
3. Catalog identifiers are immutable. They are never renumbered, reused or
   removed, and an entry's `kind` and `feature` never change; a withdrawn entry
   stays with status `withdrawn`.
4. Every dependency resolves to a catalog function, and the dependency graph is
   acyclic.
5. A governed change (Section 8.2, `GOVERNANCE_DELTA`) cites a decision that
   already existed before the change, or a packet revision in the same change
   that names the function. Whether the cited record really decides the change
   is checked by a human only when the owner merges; on an agent merge it is an
   accepted residual (OD-4, Section 15).
6. The selector is deterministic, offline and read-only. The same input bytes
   give byte-identical output apart from the informational `commit:` line, and
   it writes no repository file.
7. Selector output is advice. A unit's scope is what its approved packet says;
   the builder builds only what the approved packet lists.
8. The validator, selector, their tests, fixtures, the schema and both
   requirements files cannot change, and no file that could shadow their imports
   can be added, unless `.github/workflows/ci.yml` changes in the same pull
   request. `AGENTS.md` reserves such pull requests to the owner; GitHub itself
   does not enforce that (Section 15).
9. Neither the method nor the catalog redefines the six maturity states, the
   lifecycle steps or closure.
10. Until a separate 6.0.0 plan is activated, no validator fails a packet for a
    missing or different map.
11. Reverting any one deliverable, in the order of Section 14, leaves CI green,
    and the revert pull request lists every packet link it breaks.

## 6. Deliverables

| ID | Outcome | Owner/layer/path | Dependencies | Risk/auth | Gate-test owner | Tests | Maturity | Exit Gate | Evidence | IIR | Repair | Closure |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| D1 | A reviewer can apply one documented eight-step method and get consistently shaped function specifications and traceability | Platform Architecture; `docs/capability-specification-method.md`, `docs/reviews/fixtures/capability-function-ownerless.md` | None | Tier C; agent merge allowed under `AGENTS.md` | Independent reviewer (not the D1 author) | Structural checklist; missing-input negative case; ownerless-function fixture | Specified to Coded | EG1 | `docs/evidence/capability-spec-cs1/eg1-method-review.md`; static | Text only; rerunning the checklist is repeatable | Delete the files before D8; after D8, revert through D8's rollback | EG1 `PASS` |
| D2 | The catalog contract exists and is seeded with every IS-1 Section 8.7 feature, with no functions invented | Platform Architecture; `docs/capabilities/catalog.yaml`, `docs/capabilities/catalog.schema.json`, `docs/capabilities/README.md` | D1 | Tier B (governance input); owner merge (no required check covers the catalog until D5) | Independent reviewer | Schema accepts the seed; each source gap F1 to F33 appears at least once, cited by its real repository path; no maturity field | Specified to Coded | EG2 | `docs/evidence/capability-spec-cs1/eg2-catalog-review.md`; static | Pure data; IDs immutable (Invariant 3) | Delete the folder (no consumer before D3) | EG2 `PASS` |
| D3 | The validator rejects an unsound catalog with a named code and accepts the seed | Platform Engineering; `scripts/lint-capability-catalog.py`, `tests/test_lint_capability_catalog.py`, `tests/fixtures/capability-catalog/` | D2 | Tier A; owner merge (`scripts/lint-*`) | Gate-test implementer in a session separate from the D3 builder | Baseline pass; one mutation per rule of Section 8.2, each failing with its code; no traceback on any mutation; run in isolated mode (Section 8.8) | Coded | EG3 | `docs/evidence/capability-spec-cs1/eg3-validator-run.md`; unit | Deterministic, offline, Section 8.2 loader, pinned `pyyaml` and `jsonschema` | Revert after D5's step is reverted or in the same pull request | EG3 `PASS` and the security pass |
| D4 | One command lists, for one unit, its owned functions as ready (ranked) or blocked (with reasons), and can verify a pasted map | Platform Engineering; `scripts/check-phase-capabilities.py`, `tests/test_check_phase_capabilities.py`, `tests/fixtures/capability-selector/` | D3 | Tier A; owner merge (`scripts/check-*`) | Gate-test implementer in a session separate from the D4 builder | Ranking, readiness-state and blocked-reason fixtures; byte-identical rerun; every exit code; injection strings rendered inert; `--verify-map` match and mismatch | Coded | EG4 | `docs/evidence/capability-spec-cs1/eg4-selector-run.md`; unit | Deterministic and read-only (Invariant 6); input and tool hashes in the output | Revert after D5's step is reverted or in the same pull request | EG4 `PASS` and the security pass |
| D5 | The required `Fast validations` job checks the tool pins, runs the validator with the base comparison and both test suites on every event, unconditionally, and the new paths have a code owner | Platform Engineering; `.github/workflows/ci.yml`, `.github/CODEOWNERS` | D3, D4 | Tier A; every push needs the owner's authorization (`AGENTS.md` Section 12, `.github/` rule); owner merge | Repository owner; mutation branch written in a session separate from the D5 builder | CI on the pull request head passes; the mutation branches of EG5 each fail with the expected code | Coded | EG5 | `docs/evidence/capability-spec-cs1/eg5-ci-evidence.md` with committed log excerpts and their SHA-256; static | Steps call repository scripts only; no new action, secret or permission; values passed through `env:` | Revert the pull request (owner merge), before reverting D3 or D4 | EG5 `PASS` and the security pass |
| D6 | Withdrawn in revision 2.1.0 on the owner's direction (was: worked example with the baseline withheld) | None | None | None | None | None | None | None (withdrawn) | None | None | None | Withdrawn; identifiers stay registered |
| D7 | One real unit packet used the map, and an independent review says whether the method, catalog and selector are fit to become mandatory | Independent reviewer; `docs/evidence/capability-spec-cs1/pilot-adoption-review.md` | D4, D5 | Tier C; agent merge allowed under `AGENTS.md`; OD-1, OD-2; pilot packet precondition (Section 2) | Reviewer independent of the pilot planner | `--verify-map` passes on the packet's map; each listed function traced; each dependency shown as met confirmed in its unit's closure record; the minimum content of EG7; usability findings; a go or no-go recommendation | Coded to Verified | EG7 | pilot review record; static | Record is append-only; the verification command is retained | A no-go is a valid result; the method returns to D1 for revision | EG7 `PASS`, or `BLOCKED` under OD-2 |
| D8 | Standard 5.1.0 points to the method and catalog as optional guidance, the template has an optional map subsection, the build workflow mentions it at Expand, and every validator, pin, archive and adapter is updated for 5.1.0 | Platform Architecture; `docs/plan-and-phase-standard.md`, `docs/archive/plan-and-phase-standard-5.0.0.md`, `docs/templates/plan-and-closure-template-v5.md`, `docs/build-workflow.md`, `AGENTS.md` and adapters where they restate the version, `scripts/validate-plan-standard-v5.py` and its tests, `scripts/check-build-phase-adapters.py`, the contract manifest, ledger row (which also states every optional-profile role it preserves, standard Section 12 item 5) | D1, D2, D3, D4, D5, D7 | Tier A; owner merge only, never an agent (standard Section 12 item 6); OD-3; not started on a no-go from D7 | Repository owner and an independent protected-path reviewer | See EG8: validator mutations for the new version and archive, optional subsection present and absent both pass, obligation checklist, adversarial insertion test | Specified to Coded | EG8 | `docs/evidence/capability-spec-cs1/eg8-activation-review.md`; static | One activation pull request; pins and manifest regenerated, not hand-edited | Successor pull request and ledger row under standard Section 12 | EG8 `PASS` and the owner's merge |

### 6.1 ID registry

The scope is `CS`. D1 to D8 and EG1 to EG8 are registered as `D.CS.1` to
`D.CS.8` and `EG.CS.1` to `EG.CS.8` in
[`capability-specification-method-plan-id-registry.yaml`](capability-specification-method-plan-id-registry.yaml),
with the short forms as aliases. `D.CS.6` and `EG.CS.6` have status
`withdrawn` and are never reused.

### 6.2 Merge authority

| Deliverable | Who merges | Why |
| --- | --- | --- |
| D1, D7 | Agent allowed under "Agent Merges During App Build", or the owner | Documentation and review records |
| D2 (catalog seed) | Owner | No required check covers the catalog until D5 merges (R2-6) |
| D3, D4 | Owner | Paths match `scripts/lint-*` and `scripts/check-*` |
| D5 (CI and CODEOWNERS) | Owner | Touches `.github/` and CODEOWNERS |
| D8 (5.1.0 activation) | Owner only | Standard Section 12 item 6 |
| Later catalog-only pull requests | Owner, until both D5 has merged and OD-4 binds; after that, an agent under "Agent Merges During App Build" or the owner | The pinned validator in the required check decides. A pull request that also edits a pinned file, or adds a file the pin step refuses, fails unless it edits `.github/`, which `AGENTS.md` reserves to the owner. A governed change merged by an agent has no human check of its cited record: the accepted residual of OD-4 |

## 7. Capability Maturity

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required | Effective | Evidence |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Capability specification method | No | No | N/A | N/A | N/A | No | Verified (static) | Not started | D1, D7; EG1, EG7 |
| Feature and function catalog with validator and pins | No | No | N/A | N/A | N/A | No | Verified (static and unit) | Not started | D2, D3, D5; EG2, EG3, EG5 |
| Phase capability selector | No | No | N/A | N/A | N/A | No | Verified (unit) | Not started | D4, D7; EG4, EG7 |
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
When this plan merges, the planner adds one row to
`docs/evidence/maturity-register.md` in that register's own table (Unit /
component, Planned, Specified, Coded, Declared, Reconciled, Running, Verified),
with the plan link in Planned; Specified is filled with the plan-review record
and the approval row after the owner approves.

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
  request. The catalog is authoritative for function ownership only;
  component owners in `units.yaml` are a separate VR-1 record and are not
  compared.
- **Tools** (`scripts/lint-capability-catalog.py`,
  `scripts/check-phase-capabilities.py`, Platform Engineering): check the
  catalog and compute one unit's map. They are protected by the pins of
  Section 8.8 and by the owner-merge rule.

Flow for one unit: the planner runs the selector, pastes its Markdown output
into a subsection of the packet's Section 6 named "Capability and Function
Map", adds missing functions to the catalog using the method, reruns the
selector, and confirms each dependency shown as met in that unit's closure
record. The plan reviewer runs `--verify-map` on the packet and records the
result.

The eight method steps (the method document may use a different decomposition
only if it covers every element and records why):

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

**Loader contract (both tools, and the selector's read of `units.yaml`).**
Read the file as bytes; refuse more than 1 MiB. For the catalog and the
fixtures, refuse any byte other than printable ASCII (0x20 to 0x7E) and LF;
this also closes comments and invisible or bidirectional control characters.
For `units.yaml`, decode as strict UTF-8 and refuse a byte-order mark or a NUL.
Before composing, walk the `yaml.parse` event stream: refuse an anchor, alias
or explicit tag, more than one document, nesting deeper than 8 or more than
100,000 events. Only then compose with a `yaml.SafeLoader` subclass, reusing
the `_UniqueKeyLoader` pattern of `scripts/generate-verification-dashboard.py`,
whose resolvers are replaced so that integers resolve only for
`^[1-9][0-9]{0,2}$` and every other plain scalar stays a string (so `057`,
`0x39`, `1:30`, `1_0`, `1.5`, `.inf`, `~`, `null`, `2026-10-21`, `yes` and `on`
are not numbers, nulls, dates or booleans), and that rejects a duplicate key,
a non-string key, a merge key `<<` and a value key `=` at every level. Each
refusal has a named code (Section 8.2 table), never a traceback. Every pattern
uses `[0-9]`, never `\d`. Unit IDs in `units.yaml` are unquoted integers today
(VERIFIED, 102 of 102); `owner_unit`, the selector's `--unit` and those IDs are
compared as integers, and a unit ID that does not load as an integer is an
error.

**Catalog** (`docs/capabilities/catalog.yaml`, schema
`veridex-capability-catalog/1`, `additionalProperties: false` at every level):

- **Feature:** `id` (`FEAT.<SCOPE>.<n>`), `title`, `source_ids` (each
  `^F[1-9][0-9]{0,2}$`, for example `[F5]`), `source` (a repository path, or an
  external reference matching `^EXT:[A-Za-z0-9._-]{1,64}@[A-Za-z0-9._-]{1,32}$`),
  `disposition` (`adopted`, `proposed`, `deferred`, `out_of_scope`,
  `withdrawn`), and `change_ref` (optional, as for functions).
- **Function:** `id` (`FN.<SCOPE>.<n>`), `title`, `feature`, `kind` (`api`,
  `event_producer`, `event_consumer`, `job`, `reconcile`, `ui`,
  `transform`), `owner_unit` (one integer), `owner_basis` (`adopted` or
  `proposed`), `owner_source` (a ledger row ID `O<n>` or a repository path),
  `depends_on` (function IDs), `contract` (a repository path, or `open:`
  followed by a reason), `status` (`active`, `deferred`, `withdrawn`), and `change_ref`
  (optional; a ledger row ID or a repository path to a packet revision).
- `<SCOPE>` is `[A-Z]{2,6}` and `<n>` is `[1-9][0-9]{0,4}`. IDs sort by scope,
  then by the number as an integer.
- Limits: at most 5,000 functions, 1,000 features and 20,000 dependency edges.
- Free text (`title`, the reason after `open:`) is printable ASCII (0x20 to
  0x7E), 1 to 200 characters, contains no `|`, backtick, `<` or `>`, and does
  not start with `:` or `-`.

**Validator rules.** The validator holds these rules in code; the schema file is
a second line, and the validator also checks that the schema keeps
`additionalProperties: false` and the enumerations above. Rules run in the order
listed; a schema-level failure stops later rules, and each mutation test asserts
the first code reported.

| Code | Rule |
| --- | --- |
| `ENCODING` | Size and byte rules of the loader contract (printable ASCII and LF only in the catalog and fixtures; strict UTF-8, no BOM or NUL in `units.yaml`) |
| `YAML_ALIAS` | No anchor, alias, explicit tag, merge key `<<`, value key `=` or second document |
| `DUPLICATE_KEY` | No duplicate or non-string mapping key at any level |
| `LIMITS` | Depth and event limits (checked on the event stream before composing), then function, feature and edge limits |
| `SCHEMA` | Document matches the schema; unknown keys fail; `owner_unit` is an integer, not a list, string, float or boolean |
| `SCHEMA_INTEGRITY` | The schema file still closes every object and keeps the enumerations |
| `TEXT` | Free-text fields meet the character and length rules; `source_ids` and `EXT:` references match their patterns |
| `DATA_HYGIENE` | Best effort (Section 15). In any value of the catalog or of the two fixture folders: no IPv4 literal (dotted, or a single decimal or hexadecimal number above 16,777,215 next to the word "ip"), no IPv6 literal, no email address (including `at`/`dot` spellings), no URL with credentials, no drive-letter or home-directory path, no `-----BEGIN`, none of the token prefixes `ghp_`, `gho_`, `ghs_`, `github_pat_`, `AKIA`, `ASIA`, `xox`, `sk-`, `AIza`, `eyJ`, and no run of 32 or more characters from `[A-Za-z0-9+/=_-]` with Shannon entropy of 4.0 bits per character or more. The only exemption is a line of an expected selector output that starts with `sha256:` followed by exactly 64 lowercase hexadecimal characters |
| `DUPLICATE_ID` | Every feature and function ID is unique |
| `ID_REMOVED` | Every ID in the base catalog is present in the head catalog |
| `FROZEN_FIELD` | `kind` and `feature` of an existing ID did not change |
| `GOVERNANCE_DELTA` | Governed changes are: for an existing function, any change to `owner_unit`, `owner_basis`, `status`, `contract` or any `depends_on` edge; a new function with `owner_basis: adopted`; and for an existing feature, any change to `disposition` or `source`. Each governed change carries a `change_ref` on the changed entry that (a) differs from that entry's `change_ref` in the base catalog, and (b) is either a ledger row ID present in the **base** commit's `docs/evidence/gate-ledger.md`, or the path of a file under `docs/` that the same change modifies (`git diff --name-only <base> HEAD`) and whose head content contains the changed entry's ID. Every delta, including `title` and `source_ids` changes, is printed for the reviewer. Whether the cited record decides the change is not machine-checked (OD-4, Section 15) |
| `OWNER_REQUIRED` | Every function has exactly one `owner_unit` |
| `OWNER_UNKNOWN` | The owner unit exists in `units.yaml` |
| `OWNER_WITHDRAWN` | An active function is not owned by a `WITHDRAWN` unit |
| `OWNER_SOURCE` | `owner_source` resolves: a ledger ID present in `docs/evidence/gate-ledger.md`, or a repository path under `docs/`. The rule proves the record exists, not that it decides the ownership; that is a review item (Section 15) |
| `FEATURE_UNKNOWN` | Every function's feature exists |
| `FEATURE_INACTIVE` | An active function's feature is not `withdrawn` or `out_of_scope` |
| `DEPENDENCY_UNKNOWN` | Every `depends_on` entry exists |
| `DEPENDENCY_INACTIVE` | An active function does not depend on a `withdrawn` function |
| `DEPENDENCY_CYCLE` | The graph is acyclic, including self-edges (checked iteratively) |
| `MATURITY_FIELD` | No key or enumeration value names a maturity state, a unit state or a completion claim (the closed schema is the main control; this rule names the banned words for clear errors) |
| `PATH` | Every repository path in `source`, `owner_source`, `contract` or `change_ref` matches `^[A-Za-z0-9._/ -]+$`; has no empty, `.` or `..` segment, no leading `/`, no segment that starts with `-` or a space or ends with a space, and no two spaces in a row; matches a `git ls-files -z` entry byte for byte (exact case); and is not a symlink (mode `120000` in `git ls-files -s`). Every path given to `git` follows `--`. External `EXT:` references are never opened. Single spaces are allowed because the IS-1 plan's real path, `docs/Engineering Documents/...`, has one |
| `SEED_COVERAGE` | Each of F1 to F33 appears in at least one feature's `source_ids` |
| `PIN_MISMATCH` | Run by the CI step, not the validator: the SHA-256 of each pinned file equals its literal in `ci.yml` (Section 8.8) |

Any unexpected exception ends with exit code 1 and the code `INTERNAL`, with no
traceback and no catalog value printed. Every line the validator prints starts
with the fixed prefix `capability-catalog:`, a space and a code; any catalog value it
quotes is passed through Python `ascii()` and cut to 120 characters, so no
value can start a line, carry a newline or form a GitHub Actions workflow
command.

### 8.3 API and Event Contracts

Command:
`python3 -I scripts/check-phase-capabilities.py --unit <N> [--catalog <path>]
[--registry <path>] [--format markdown|json] [--verify-map <packet-path>]`.
The tool works the same without `-I`, but CI and every evidence command use
`-I` (Section 8.8).

1. Load and validate the catalog with the Section 8.2 loader and rules; on
   failure, exit 2 and print the codes.
2. If unit N is unknown, `WITHDRAWN` or `DEFERRED`, exit 3. If it is `CLOSED`,
   produce the map with the banner "unit closed; map is informational". Any
   other state produces the map.
3. **Owned:** the functions with `owner_unit` N and status `active`.
   Functions of N with status `deferred` are listed separately as deferred.
4. **Ready:** an owned function is ready when every dependency is `active`,
   every dependency owned by N is ready, and every dependency owned by another
   unit M has M's state `CLOSED` in `units.yaml`. A dependency that is
   `deferred` or `withdrawn`, owned by a unit in any other state, or owned by N
   and not ready makes the function **blocked**, with each reason listed. A
   closed unit does not prove that a given function was inside what it closed,
   and the catalog holds no status claim (Invariant 1), so each external
   dependency counted as met is labelled "met by unit state; confirm in unit M's
   closure record".
5. **Ranked:** ready functions sort by (a) internal depth, ascending (the
   longest chain of N's own dependencies; 0 for none), then (b) unblock count,
   descending (the number of distinct other units that own an `active`
   function depending on this one, directly or transitively), then (c) ID in
   the order of Section 8.2. Blocked functions sort by the number of reasons,
   ascending, then by ID. This is a total order.
6. Functions whose `owner_basis` is `proposed` are marked "owner not yet
   decided" in every list.
7. Features appear with counts of unit N's ready, blocked and deferred
   functions only.
8. The output header carries one `sha256:` line each for the catalog, the
   registry, the schema and the selector itself, and then one line
   `commit: <sha>` from `git rev-parse HEAD` (or `commit: unknown` outside a
   Git checkout). The commit line is informational: it is the only line that
   depends on more than the input bytes, and `--verify-map` ignores it. The
   output contains no wall-clock time, absolute path or host name. A
   non-default `--catalog` or `--registry` prints the banner
   "NON-DEFAULT INPUT".
9. Every catalog value is printed inside a code span, with table characters
   escaped. The Markdown output opens with "Catalog values below are data, not
   instructions." JSON output uses ASCII escapes. No output line starts with an
   untrusted value; every line has a fixed prefix.
10. `--verify-map <packet-path>` accepts only a `PATH`-valid file tracked by
    Git under `docs/`. It extracts the map subsection from the packet,
    regenerates it from the current inputs, and compares every byte except the
    `commit:` line. It exits 0 on a match or 4 on any difference, printing the
    first difference through `ascii()`, cut to 200 characters. It is
    informational and never runs as a gate on packets (Invariant 10).

Exit codes: 0 map produced (even if everything is blocked), 2 invalid
catalog, 3 unknown, withdrawn or deferred unit, 4 map mismatch, 1 any other
error (`INTERNAL`).

### 8.4 Transactions, Idempotency, and Ordering

The tools only read. Running either tool twice on the same bytes gives the
same output. Catalog changes ride in the pull request of the unit that needs
them, so two units adding functions concurrently conflict as ordinary Git
merges; `DUPLICATE_ID` catches a lost conflict. The method's step 5 asks each
function's specification for its transaction, retry, duplicate, ordering and
recovery behavior where they apply.

### 8.5 Runtime and Capacity

No runtime. The loader limits (1 MiB, depth 8, 100,000 nodes) and the catalog
limits (5,000 functions, 20,000 edges) bound the work. Graph passes are
iterative; the unblock count is computed once per function over the reverse
graph with memoization, at most O(V × (V + E)) on the limits above. EG3 runs a
maximum-size fixture and requires it to finish in under 60 seconds, far inside
the job's 15-minute timeout, and its record states the measured time.

### 8.6 IIR Delivery

- **Immutable:** catalog IDs are never reused or removed (Invariant 3,
  `ID_REMOVED` and `FROZEN_FIELD`); reviewed evidence is never rewritten;
  corrections are new commits.
- **Idempotent:** both tools are pure functions of their input bytes; the
  selector's output carries the input and tool hashes so a reviewer can
  confirm it.
- **Repeatable:** a clean checkout holds the tools, pinned dependencies,
  fixtures and evidence commands; nothing reads the network, the clock or the
  workstation.

### 8.7 Agent-Team Charter

Not applicable: this plan does not opt into the optional Agent-Team profile.
The review loop is that of standard Section 7 at the tier of each
deliverable; the plan review runs at Tier A because D3, D4, D5 and D8 are
Tier A.

### 8.8 CI contract and tool pins (D5)

The D5 steps sit in the `fast-validation` job. They have no `if:` condition
and no path filter, so they run on every event that runs the job: non-draft
pull requests, pushes to `main` and manual runs. Draft pull requests skip the
whole job today, as all other fast validations do.

1. **Pin check.** All hashes are taken from Git objects at the checked-out
   commit, never from the working tree.
   - Per file: the step holds, as literals, the SHA-256 of
     `git cat-file blob HEAD:<path>` for `scripts/lint-capability-catalog.py`,
     `scripts/check-phase-capabilities.py`,
     `tests/test_lint_capability_catalog.py`,
     `tests/test_check_phase_capabilities.py`,
     `docs/capabilities/catalog.schema.json`,
     `scripts/requirements-lint.txt` and `scripts/requirements-plan-tests.txt`.
   - Fixture manifest: the SHA-256 of the output of
     `git ls-tree -r HEAD -- tests/fixtures/capability-catalog tests/fixtures/capability-selector`,
     which lists mode, type, blob ID and path of every file, so an added,
     removed, renamed or changed file changes the hash. Any entry with a mode
     other than `100644` fails.
   - Refused files: the step fails if Git tracks any file in the repository
     root, `scripts/` or `tests/` named `conftest.py`, `pytest.ini`,
     `pyproject.toml`, `tox.ini`, `setup.cfg`, `sitecustomize.py`,
     `usercustomize.py`, or `yaml*`, `_yaml*`, `jsonschema*`, `referencing*`,
     `attrs*`, `rpds*`, `pytest*` or `typing_extensions*` with a `.py` suffix
     or as a directory.
   - Installed versions: before running the tools, the step checks with
     `importlib.metadata` that the installed `pyyaml`, `jsonschema` and
     `pytest` versions equal those in the pinned requirements files.
   - Any difference fails with `PIN_MISMATCH`. A pull request that changes a
     pinned file, adds a refused file or changes a dependency version must
     therefore change `ci.yml`. `AGENTS.md` reserves such a pull request to the
     owner; GitHub does not enforce that (Section 15). Because both
     requirements files are pinned, any later dependency bump for other linters
     also needs the owner's merge.
2. **Base catalog.** Values reach the script only through `env:`, never inline
   in `run:`.
   - Every SHA received through `env:` must match `^[0-9a-f]{40}$` before use.
   - Pull request: the step asserts that the checked-out commit is a merge
     commit with exactly two parents; the base is its first parent; the step
     also compares against `github.event.pull_request.base.sha`. Both must pass.
   - Push to `main`: the base is `github.event.before`; an all-zero value fails.
     A push that carries several commits is compared as one net change.
   - Manual run: `ID_REMOVED`, `FROZEN_FIELD` and `GOVERNANCE_DELTA` are skipped
     and the log says so; every other rule runs.
   - The step asserts the base commit exists (`git cat-file -e <sha>^{commit}`)
     and that both base and head contain `docs/capabilities/catalog.yaml`;
     anything else fails. There is no exemption for creating the catalog,
     because D2 merges it before D5 adds the step.
   - The base file is written with `git show <sha>:docs/capabilities/catalog.yaml`
     into `$RUNNER_TEMP` and passed with `--base`; the base commit is passed with
     `--base-commit` for the `GOVERNANCE_DELTA` diff.
3. **Runs.** Every run uses isolated Python mode, so neither the script
   directory, the current directory, user site-packages nor `PYTHON*`
   variables can change what is imported:
   `python3 -I scripts/lint-capability-catalog.py` with literal default
   arguments plus `--base` and `--base-commit`; then
   `python3 -I -m pytest -p no:cacheprovider --noconftest --import-mode=importlib -c /dev/null --rootdir . tests/test_lint_capability_catalog.py tests/test_check_phase_capabilities.py`.
   The test files load the tools by file path (`importlib.util`), not through
   `sys.path`. Planner checks on 2026-10-21 (Python 3.11.9, scratch directory,
   VERIFIED): without a flag, a `scripts/yaml.py` shadows PyYAML; `-P` blocks
   it; under pytest a `tests/yaml.py` still shadows PyYAML with `-P` alone,
   and `--import-mode=importlib` blocks it. `-I` also turns off user
   site-packages: in CI, `setup-python` installs into the interpreter's own
   site-packages (`ASSUMED` until the D5 run proves it); on a workstation where
   the libraries sit in user site-packages, local evidence commands use `-P`
   instead of `-I`, or a virtual environment.

Evidence for EG5 is committed log excerpts with their SHA-256, because CI run
logs expire.

## 9. Failure Model

| Failure | Durable state | Caller result | Retry/recovery owner | Reconciliation | Alert |
| --- | --- | --- | --- | --- | --- |
| Catalog edit breaks a rule | Pull request head | Required check fails with the error code | Pull request author | Fix the entry and push | CI check failure |
| Tool, test or schema edited without the pin | Pull request head | `PIN_MISMATCH` | Pull request author | Revert the edit, or raise it with the owner as a `.github/` change | CI check failure |
| ID removed, kind or feature changed | Pull request head | `ID_REMOVED` or `FROZEN_FIELD` | Pull request author | Restore; mark `withdrawn` instead | CI check failure |
| Owner, status or dependency changed without a decision | Pull request head | `GOVERNANCE_DELTA` | Pull request author | Add a `change_ref` to the decision or packet revision | CI check failure |
| Hostile YAML (bomb, deep nesting, odd encoding) | Pull request head | `ENCODING`, `YAML_ALIAS` or `LIMITS`, never a hang or traceback | Pull request author | Remove the construct | CI check failure |
| Map in a packet differs from a fresh run | Packet text | `--verify-map` exit 4; plan review finding | Unit planner | Rerun the selector and paste its output | Review finding |
| `units.yaml` state is stale | Registry file | Selector marks functions on stale data | VR-1 owner | Update the registry through its own process; the map shows the registry hash | None; the hash shows which registry was read |
| A closed unit did not deliver a function the map counts as met | Packet text | Planner finds it at confirmation (Section 8.3 step 4) | Unit planner | Add the missing function under its real owner; rerun | Review finding |
| Method fails on real material | Pilot record | EG7 records no-go; D8 does not start | Platform Architecture | Revise D1; repeat D7 | Review finding |
| No pilot packet by the OD-2 date | None | EG7 `BLOCKED`; the closure record's verdict is `BLOCKED` | Repository owner | Owner decides on 6.0.0 | None |
| A file that shadows an import, or a dependency bump, without the owner | Pull request head | `PIN_MISMATCH` (refused file or version mismatch) | Pull request author | Remove the file or raise the bump with the owner as a `.github/` change | CI check failure |

## 10. Observability and SLOs

No runtime telemetry applies. The signals are CI results and review records.

| SLI | Threshold | Measurement | Alert | Dashboard |
| --- | --- | --- | --- | --- |
| Validator mutation coverage | 100% of the validator's rules in Section 8.2 (`PIN_MISMATCH` is covered by EG5) | EG3 test run | CI failure | N/A |
| Hostile-input handling | 0 tracebacks, 0 hangs over the mutation set | EG3 test run | CI failure | N/A |
| Selector determinism | Byte-identical across 2 runs | EG4 test | CI failure | N/A |
| Map freshness in reviewed packets | 100% `--verify-map` exit 0 | Plan review records | Review finding | N/A |

## 11. Security and Privacy

- **Assets and trust boundaries:** the catalog, the schema and both tools are
  governance inputs; a bad catalog could steer a unit's scope. Pull requests,
  including agent pull requests, are untrusted input.
- **The control against unchecked changes (owner direction).** Branch
  protection does not enforce code-owner review (VERIFIED), so CODEOWNERS is a
  review aid only, and GitHub itself does not stop an agent from merging any
  pull request. What the plan adds is this: the tools are named under
  `scripts/lint-*` and `scripts/check-*`, which `AGENTS.md` reserves to the
  owner; the CI step pins every tool, test, fixture set, the schema and both
  requirements files, refuses files that could shadow an import, checks the
  installed library versions, and runs everything in isolated Python mode; and
  the required check runs the pinned validator on every catalog change. So a
  pull request that changes the validator, its inputs or its imports together
  with the catalog **cannot pass the required check unless it also edits
  `.github/`**, which `AGENTS.md` reserves to the owner. The pins turn a silent
  tool change into a visible `.github/` change; the merge itself is stopped by
  the `AGENTS.md` rule, not by GitHub. The mechanical lock would be code-owner
  review in branch protection for `/.github/`, `/scripts/lint-*`,
  `/scripts/check-*`, `/tests/*capability*` and `/docs/capabilities/`, an owner
  setting outside this plan (Section 15).
- **Untrusted parsing:** the loader contract of Section 8.2 (strict UTF-8, no
  aliases or tags, no duplicate keys, strict integers, size, depth and node
  limits) and an exception wrapper that never prints a traceback.
- **Governance manipulation:** `ID_REMOVED`, `FROZEN_FIELD` and
  `GOVERNANCE_DELTA` stop a catalog edit from silently turning a blocked
  function ready, moving a function to another owner, adding an adopted
  function, changing a feature's disposition, or reusing an ID: each such
  change must cite a ledger row that existed before it, or a packet in the same
  change that names the entry, with a fresh `change_ref`. They do not prove
  that the cited record decides the change. When the owner merges, the printed
  delta is a mandatory review item; when an agent merges (only after OD-4
  binds), nobody checks it, which is the accepted residual of OD-4.
  `OWNER_SOURCE` stops a proposed owner from being presented as adopted
  without a source.
- **Authority:** selector output is advice (Invariant 7). It cannot approve
  scope, waive a gate or set maturity.
- **Injection:** free text is limited to a safe character set; output puts
  catalog values in code spans, labels them as data, escapes table
  characters, and never starts a log line with them, which blocks Markdown,
  prompt and GitHub Actions workflow-command injection.
- **Tenancy and data:** `DATA_HYGIENE` rejects addresses, emails, paths,
  keys, tokens and high-entropy strings in the catalog and fixtures.
- **Paths:** `PATH` allows a strict character set, exact-case Git paths and no
  symlinks; external references are never opened.
- **Supply chain:** no new dependency; `pyyaml`, `jsonschema` and `pytest` stay
  pinned by version in the two requirements files, which are themselves pinned
  by SHA-256 in the CI step, and the installed versions are checked before the
  tools run (hash-pinned installs are a residual risk). D5 adds no third-party
  action, secret or permission, and passes values through `env:`.
- **Attacks the security pass must try.** Unit-test attacks (EG3 and EG4, one
  mutation test each): the 9-level alias bomb; 3,000- and 10,000-deep nesting;
  a 10,000-function chain; a `!!python/object` tag; a merge key `<<`, a value
  key `=` and two documents; UTF-16, BOM, NUL, an invalid byte, a non-ASCII
  character and a bidirectional control character in a comment; two
  `owner_unit` keys; `owner_unit` as `057`, `1:30`, `0x39`, `"57"`, `true`,
  `57.0`, `.inf`, `~`, `on`, a date and a list; a non-ASCII digit in an ID;
  `../`, absolute, backslash, drive-letter, case-changed, double-space,
  leading-`-` and symlinked paths; the real IS-1 path with its space (must
  pass); a status word under a new key; a blocked function made ready by
  deleting an edge, by moving the owner, or by setting a dependency
  `deferred`; `proposed` changed to `adopted`; a new `adopted` function; a
  feature disposition change; each governed change with no `change_ref`, with
  an unchanged `change_ref`, with a ledger ID that exists only in the head
  ledger, and with a `docs/` file edit that does not name the entry; an ID
  removed or reused with a new kind; a title with a newline, `::error::`, an
  ANSI escape and "ignore previous instructions", in both selector and
  validator output; an IP address (dotted and decimal), an email (plain and
  spelled out), a token and a high-entropy string in a title, and a `sha256:`
  line outside its allowed position; `--verify-map` pointed outside `docs/`;
  and the commit line changing between two commits (must still verify).
  CI-level attacks (EG5 mutation branches): see EG5.
- **Verdict binding:** each review verdict names the exact commit it read; any
  later byte makes it stale (standard Section 7). A second security pass runs on
  the D3 to D5 code and on the D8 activation diff.

## 12. Migration and Compatibility

- Existing plans and packets do not change. Under 5.1.0 the map subsection is
  optional, so no validator fails a packet without it (Invariant 10).
- The template's map section is an unnumbered `###` subsection of Section 6, so
  the 16 numbered packet headings, which `validate-plan-standard-v5.py` checks,
  do not change. EG8 tests a packet with and without it.
- 5.1.0 is a minor version under standard Section 12: it adds guidance and an
  optional subsection, and changes no obligation. Standard 5.0.0 Section 2 step
  2 already requires each packet to create a "capability list" without
  defining its content. 5.1.0 does not define that content either: it offers
  the map as one way to produce the list, and a packet that produces its list
  another way still meets step 2. So no required field, and no required
  content of a field, changes. If the reviewers find that any text makes the
  map the definition of the list, or creates any other obligation, D8 stops
  and the change moves to the 6.0.0 plan.
- The 5.1.0 activation follows standard Section 12 in full: it archives the
  exact 5.0.0 bytes at `docs/archive/plan-and-phase-standard-5.0.0.md`, changes
  the bundle validator's version, archive and activation-row checks with
  mutation tests, updates every document that restates the version, and
  re-points the standard's sentence on which version stays active before the
  merge to 5.0.0.
- Packets approved under 5.0.0 keep their version; a packet revised after 5.1.0
  activates moves to 5.1.0 as Section 12 says, which adds nothing they must do.
- 6.0.0, if the pilot recommends it, is a separate plan with its own review,
  validators and activation pull request.

## 13. Exit Gates

| ID | Assertion | D/invariant | Maturity | Method | Proof class | Protected? / owner | Threshold | Evidence | Revalidation | Result |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| EG1 | The eight steps each define inputs, outputs and a falsifiable check; definitions and the template require one owner and cover non-API functions; nothing redefines maturity or lifecycle | D1; INV 2, 9 | Specified to Coded | Independent checklist review; ownerless fixture; a list of every term the method defines compared with the standard's terms | static | No / Platform Architecture | 8 of 8 steps; fixture fails with `OWNER_REQUIRED`; 0 terms that redefine a standard term | `eg1-method-review.md` | Method text or standard Sections 2, 3, 4, 9 change | `PENDING` |
| EG2 | The schema accepts the seed; F1 to F33 each appear at least once; no function is invented; no maturity, completion or unit-state field exists | D2; INV 1, 3 | Specified to Coded | Schema run plus reviewer comparison with IS-1 Section 8.7 | static | No / Platform Architecture | 33 of 33 source gaps; 0 functions without a source; 0 banned fields | `eg2-catalog-review.md` | Seed or IS-1 Section 8.7 changes | `PENDING` |
| EG3 | The validator passes the seed, fails every mutation with the expected first code, and never hangs or prints a traceback | D3; INV 1-5 | Coded | The Section 8.8 pytest command for `tests/test_lint_capability_catalog.py`, from a clean checkout | unit | Yes / gate-test implementer separate from the builder | Every validator rule of Section 8.2 has at least one failing mutation; every unit-test attack of Section 11 has a test; maximum-size fixture finishes under 60 seconds, measured time recorded | `eg3-validator-run.md` | Validator, schema or rules change | `PENDING` |
| EG4 | The selector is deterministic, follows Section 8.3 for every state and ordering case, renders hostile text inert, and `--verify-map` detects a one-byte difference but ignores the commit line | D4; INV 6, 7 | Coded | The Section 8.8 pytest command for `tests/test_check_phase_capabilities.py` | unit | Yes / gate-test implementer separate from the builder | All fixtures; 2 runs byte-identical; output at two commits differs only in the `commit:` line and still verifies; exit codes 0 to 4 each seen | `eg4-selector-run.md` | Selector or Section 8.3 changes | `PENDING` |
| EG5 | The required job checks the pins and runs the validator, base comparison and both suites unconditionally, in isolated mode, and fails on each named mutation branch | D5; INV 8, 11 | Coded | CI on the pull request head and on 11 mutation branches written by a session separate from the D5 builder, each based on the D5 branch and changing nothing under `.github/` beyond it (pushing them still needs the owner's authorization while D5 is unmerged; Section 16): (1) the validator and the catalog edited together; (2) the schema edited; (3) a test edited; (4) a fixture file added; (5) `scripts/yaml.py` added; (6) `tests/yaml.py` added; (7) `tests/conftest.py` added; (8) a version changed in `scripts/requirements-lint.txt`; (9) a catalog ID removed; (10) the catalog deleted; (11) the catalog renamed. A skipped or removed step cannot be caught by CI, because it is itself a `.github/` change: it is checked statically on D5's diff and on every later `ci.yml` change the owner merges | static | Yes / repository owner | Head passes; 11 of 11 branches fail with the expected code; 0 `if:` and 0 inline untrusted values on the new steps | `eg5-ci-evidence.md` | `ci.yml`, CODEOWNERS or a pinned file changes | `PENDING` |
| EG6 | Withdrawn in revision 2.1.0 (was: worked example) | D6 | None | None | static | No / None | None | None | None | `WITHDRAWN` |
| EG7 | One real unit packet carried a map that `--verify-map` accepts, each listed function traces to the catalog, each dependency counted as met was confirmed in its unit's closure record, and an independent review records findings and a go or no-go for 6.0.0 | D7; INV 7 | Coded to Verified | `--verify-map`; trace review; usability findings | static | No / reviewer independent of the pilot planner | Exit 0; at least 1 ready and 1 blocked function and at least 1 order decided by unblock count, or a recorded reason why the unit has none; 100% of functions traced; 100% of met dependencies confirmed; recommendation recorded | `pilot-adoption-review.md` | Pilot packet revised | `PENDING` |
| EG8 | 5.1.0 adds only an informative pointer, an optional unnumbered subsection and one Expand note; every validator, archive and adapter change passes with mutations; no sentence creates an obligation; the owner merges it | D8; INV 9, 10 | Specified to Coded | Diff review; obligation checklist (no sentence assigns a duty to a role, sets a condition for approval or uses "must", "shall", "required", "needs to", "is to" or "do not"); an adversarial insertion test: a session separate from the D8 builder writes 3 variants of the D8 text, each hiding one obligation in a different form (a duty for a role, a condition for approval, an implied requirement without a keyword), and the reviewer must find each; packet fixtures with and without the subsection; checks on the head | static | Yes / owner and protected-path reviewer | 0 obligations in the D8 text; 3 of 3 hidden obligations found; both fixtures pass; all required checks `success` on the head | `eg8-activation-review.md` | Any later change to the standard or template | `PENDING` |

All evidence files are under `docs/evidence/capability-spec-cs1/`.

### Protected Gate Ownership

| Gate/path | Builder | Specification owner | Test implementer | Approver/CODEOWNER | Independence result/evidence |
| --- | --- | --- | --- | --- | --- |
| EG3 / `tests/test_lint_capability_catalog.py` | D3 builder (to be named) | Platform Architecture (this plan, Section 8.2) | Agent session separate from the D3 builder | Repository owner (merge) | `PENDING` |
| EG4 / `tests/test_check_phase_capabilities.py` | D4 builder (to be named) | Platform Architecture (this plan, Section 8.3) | Agent session separate from the D4 builder | Repository owner (merge) | `PENDING` |
| EG5 / `.github/workflows/ci.yml`, `.github/CODEOWNERS` | D5 builder (to be named) | Platform Engineering (this plan, Section 8.8) | Session separate from the D5 builder writes the mutation branches | Repository owner (merge) | `PENDING` |
| EG8 / standard, template, bundle validator, pins | D8 builder (to be named) | Platform Architecture | Independent protected-path reviewer | Repository owner (merge) | `PENDING` |

The owner and agents share one GitHub account, so independence is shown by
separate sessions, models where practical, and review records, not by account.
Validators do not yet check these identity combinations (exception D, O90).

## 14. Rollback

- **Triggers and authority:** a failed gate, a review finding of normative
  effect in D8, or the owner's order. The owner authorizes and merges any
  rollback of D3, D4, D5 or D8.
- **Reversal:** each deliverable is one pull request, reverted by a revert pull
  request. Order: D8 (successor pull request and ledger row under standard
  Section 12), then D5, then D4 and D3, then D2 and D1. D7 is a review record:
  it is never reverted, and a later record supersedes it. Reverting D3 or D4
  while D5's step still runs breaks the required check, so D5's revert goes
  first or in the same pull request.
- **Data:** none. Catalog entries added by unit packets after D2 stay in Git
  history; if the catalog is removed, those packets keep their pasted maps as
  plain text, and the revert pull request lists every packet whose map refers
  to a removed catalog ID.
- **In-flight work:** a unit packet under review that uses the map continues; its
  map becomes plain text with no tool behind it.
- **Verification:** from a clean checkout after the revert, all required checks
  pass, no live link points to a removed file, and the standard's version and
  status are consistent.

## 15. Residual Risks and Deferred Work

| Risk/work | Severity | Control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |
| Branch protection does not enforce code-owner review or approvals (O90 records it for the standard), so GitHub does not stop an agent from merging a `.github/` or tool change; only the `AGENTS.md` rule does | High | Owner-merge naming, SHA-256 pins, refused files, version check and isolated mode (Section 11), which make any such change a visible `.github/` change; closing it is an owner setting outside this plan (code-owner review on the paths listed in Section 11) | Repository owner | 2026-12-11 (exception D expiry) | Outside this plan |
| **Accepted residual (OD-4, owner's option 2, 2026-10-21; binds only when the approval row records it):** once D5 has merged and OD-4 binds, an agent may merge a catalog pull request with a governed change; the validator proves that its `change_ref` is fresh and that the cited ledger row existed before, or that the cited packet names the entry, but nobody checks that the cited record decides the change, and an agent can write that packet itself | Medium | Tightened `GOVERNANCE_DELTA` (Section 8.2); every delta printed in the CI log; the owner may halt agent merges at any time (`AGENTS.md`) | Repository owner | 6.0.0 plan, or the end of the agent-merge period, whichever is first | Outside this plan |
| `DATA_HYGIENE` is best effort: it cannot recognise personal names, tenant IDs or internal host names | Medium | ASCII-only catalog, pattern list, entropy rule and the `TEXT` rule; reviewers of owner-merged pull requests | Platform Engineering | 6.0.0 plan | Outside this plan |
| The plan's ID registry is not checked by any validator (R2-17) | Low | Reviewer checks registry consistency by hand on every plan revision | Platform Engineering | 2026-12-11 (validator alignment, exception D) | Outside this plan |
| `-I` in CI assumes the libraries sit in the interpreter's own site-packages | Low | The pin step's version check fails if they cannot be imported; D5's first CI run proves it | Platform Engineering | D5 | D5 |
| `lint-plan-integrity.py` rejects every 13-column row and then, finding no deliverables, returns no errors, so v5 plans pass unchecked (this plan included) | Medium | Reviewers check deliverable and gate consistency by hand; reported to the validator alignment work | Platform Engineering | 2026-12-11 | Outside this plan |
| Guidance stays optional and may not be used | Medium | D7 pilot; OD-2 end date | Repository owner | OD-2 date | D7 |
| A closed unit may not have delivered a function the map counts as met | Medium | Output labels each one; the planner confirms it in the closure record; EG7 checks the confirmations | Unit planners | 6.0.0 plan | D7 |
| Catalog covers only file-manager features at first | Low | Each unit adds its functions at Expand; the selector reports an empty map plainly | Unit planners | 6.0.0 plan | Outside this plan |
| Stale `units.yaml` gives a wrong ready list | Medium | Output names the registry hash; reviewers compare it with `main` | VR-1 owner | Ongoing | Outside this plan |
| D8 may not meet Section 12 item 3 while exception D is open | High | OD-3; D8 is `BLOCKED` until the owner decides; D1 to D7 are unaffected | Repository owner | Before D8 | D8 |
| Owner and agents share one account | Medium | Separate sessions and review records; owner merges D3, D4, D5 and D8 | Repository owner | Ongoing | Outside this plan |
| `OWNER_SOURCE` and `GOVERNANCE_DELTA` prove that a cited record exists or changed, not that it decides the ownership or the change | Medium | The validator prints every delta and source; on an owner merge the owner checks the cited record's content; on an agent merge see the accepted residual above | Repository owner | 6.0.0 plan | Outside this plan |
| Python requirements are pinned by version, not hash | Low | Versions pinned; a hash-pinned change is a separate owner-merged change | Platform Engineering | 6.0.0 plan | Outside this plan |
| Draft pull requests skip `Fast validations`, so a catalog error shows only when the pull request is marked ready | Low | Same as every other fast validation; the required check runs before any merge | Platform Engineering | Ongoing | Outside this plan |
| Mandatory adoption (6.0.0) | Deferred | Separate plan, due when D7 closes or on the OD-2 date | Platform Architecture | OD-2 date | Separate plan |

**Disposition of review 1 findings** (Tier 2 F1 to F15; security SEC-1 to
SEC-16), each to be re-checked by review 2:

| Finding | Disposition in 2.1.0 |
| --- | --- |
| F1, SEC-12 | D8 paths, tests and EG8 list the bundle-validator, archive, adapter and wording changes; map subsection is unnumbered; Section 2 exemption; owner-only merge (Sections 6, 12, 13) |
| F2 | Pilot packet precondition with owner and start trigger; OD-2 end rule (Section 2, D7, Section 9) |
| F3 | Readiness defined for every dependency status and unit state; numeric ID order; feature counts scoped to unit N; `DEPENDENCY_INACTIVE` (Sections 8.2, 8.3) |
| F4, SEC-15 (status) | Invariant 1 reworded; `MATURITY_FIELD` replaces `STATUS_FIELD`; EG2 threshold aligned |
| F5 | `SEED_COVERAGE` is "at least once" |
| F6 | `DUPLICATE_KEY`, `OWNER_SOURCE`, `PATH` on `contract`, `FEATURE_INACTIVE`, `FROZEN_FIELD`, `GOVERNANCE_DELTA`; rule order and first-code testing defined |
| F7, SEC-6, SEC-13 | Section 8.8: no `if:`, per-event base, fail closed, no creation exemption, `env:` only, committed evidence, independent mutation branches, per-push authorization |
| F8, SEC-1 | Tool names under `scripts/lint-*` and `scripts/check-*`; SHA-256 pins in `ci.yml`; merge authority table (Section 6.2); residual-risk row |
| F9, SEC-11, F14 (D6) | D6 withdrawn on the owner's direction |
| F10 | EG8 obligation checklist and adversarial insertion test |
| F11 | Document Control points to the Review Manifest and standard Section 7 |
| F12 | Unit Register section states the Maturity Register row and its columns |
| F13 | Integrity-lint mechanism corrected (claim labels and this table) |
| F14 (seed) | Seed kept: the pilot needs real entries (Section 3.1) |
| F15 | Rollback states D5 first for D3 or D4, and lists packets referring to removed IDs (Section 14) |
| SEC-2 | Loader contract (Section 8.2); YAML typing claims now VERIFIED |
| SEC-3 | `YAML_ALIAS`, `LIMITS`, iterative graph work, `INTERNAL` wrapper |
| SEC-4 | Schema pinned; `SCHEMA_INTEGRITY`; literal CI arguments; non-default input banner |
| SEC-5 | `FROZEN_FIELD`, `GOVERNANCE_DELTA` with `change_ref`, printed delta |
| SEC-7 | `OWNER_SOURCE`; `proposed` to `adopted` is a governance delta; catalog authoritative for function ownership only |
| SEC-8 | `TEXT` rule; code spans, data label, fixed line prefix, ASCII JSON |
| SEC-9 | `DATA_HYGIENE` rule over catalog and fixtures |
| SEC-10 | `--verify-map`; header binds selector, schema, catalog, registry and commit |
| SEC-14 | `PATH` rule |
| SEC-15 (digits, order, types) | `[0-9]` patterns; numeric sort; `owner_unit` type rules |
| SEC-16 | Limits bound the graph work; rule order for first-code tests; hash-pinned requirements a residual risk |

**Disposition of review 2 findings** (Tier 2 R2-1 to R2-19; security SEC2-1 to
SEC2-12), each to be re-checked by review 3:

| Finding | Disposition in 2.2.0 |
| --- | --- |
| R2-1, SEC2-5 | Owner's option 2: `GOVERNANCE_DELTA` tightened (base-ledger IDs only, fresh `change_ref`, cited packet must contain the entry's ID); the remaining gap is an accepted residual with the owner as owner (OD-4, Section 15); catalog pull requests stay owner-merged until D5 merges and OD-4 binds (Section 6.2); Section 11 and Invariant 5 reworded |
| R2-2 | Reported to the owner as a conflict of instructions (Document Control); held: no catalog agent merge until the approval row records the owner's ruling (OD-4) |
| R2-3, SEC2-2 | Both requirements files pinned; installed versions checked (Section 8.8 step 1) |
| R2-4, SEC2-1 | Isolated mode for every run, `--import-mode=importlib`, refused shadow and config files, EG5 branches 5 to 8; planner experiments recorded (Section 8.8 step 3) |
| R2-5 | Commit on its own informational line, ignored by `--verify-map`; Invariant 6 and EG4 updated |
| R2-6 | D2 owner-merged; no catalog agent merge before D5 (Section 6.2, Section 3.3) |
| R2-7, SEC2-12 | `PATH` allows single inner spaces, refuses leading `-`, requires `--` before paths given to `git`; the real IS-1 path is a required passing test |
| R2-8 | Rejected: its VERIFIED claim is wrong; all 102 `units.yaml` IDs are unquoted integers (claim labels). The comparison is still stated: integers on both sides, and a non-integer unit ID is an error |
| R2-9, SEC2-3 | Fixture manifest defined over `git ls-tree` (mode, blob ID, path); per-file hashes from Git objects; mode other than `100644` fails |
| R2-10, SEC2-6 | New adopted functions, feature `disposition` and `source`, and function `contract` changes are governed |
| R2-11 | Section 12 analysis: 5.1.0 does not define the content of the required "capability list"; D8 ledger row states preserved optional-profile roles (item 5) |
| R2-12 | EG5 lists 11 mutation branches including the owner's case; EG3 covers unit-test attacks only; CI-level cases in EG5 |
| R2-13 | EG7 minimum content; EG8 uses 3 variants written by a session separate from the D8 builder |
| R2-14 | 60-second threshold aligned in Section 8.5 and EG3; SLI wording excludes `PIN_MISMATCH` |
| R2-15 | `BLOCKED` replaces `PARTIAL`; OD-1 has the owner name the pilot planner |
| R2-16 | D7 is never reverted; Invariant 11 limited to CI and listed broken links |
| R2-17 | Residual risk row for the unchecked ID registry |
| R2-18 | D7 depends on D4 and D5 |
| R2-19 | OD-5 asks the owner to confirm the scope in the approval row; recommendation to keep |
| SEC2-4 | Section 11 and Invariant 8 say what the pins do and that GitHub does not enforce the owner-merge rule; Section 15 row kept High |
| SEC2-7 | Validator output rule (fixed prefix, `ascii()`, 120 characters); `source_ids` and `EXT:` patterns |
| SEC2-8 | Raw ASCII-only rule closes comments and control characters; thresholds and token prefixes listed; single `sha256:` exemption; best-effort residual |
| SEC2-9 | Event-stream depth and count before composing; named codes for `<<`, `=`, second document; YAML 1.1 values in tests |
| SEC2-10 | SHA pattern check, two-parent assertion, net-range note |
| SEC2-11 | `--verify-map` limited to tracked `docs/` files; output through `ascii()`, 200 characters |

## 16. Evidence Manifest

| Evidence | D/EG | Packet rev | Proof | Commit/image | Target | UTC | Captured by | Invocation | Hash/ID | Retention | Result | Limits |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `eg1-method-review.md` | D1/EG1 | 2.2.0 | static | pending | repository | pending | independent reviewer | checklist and ownerless fixture | pending | repository lifetime | `PENDING` | structure and semantics only |
| `eg2-catalog-review.md` | D2/EG2 | 2.2.0 | static | pending | repository | pending | independent reviewer | schema run; coverage comparison | pending | repository lifetime | `PENDING` | seed only |
| `eg3-validator-run.md` | D3/EG3 | 2.2.0 | unit | pending | repository | pending | gate-test implementer | pytest command in EG3 | pending | repository lifetime | `PENDING` | structure, not meaning |
| `eg4-selector-run.md` | D4/EG4 | 2.2.0 | unit | pending | repository | pending | gate-test implementer | pytest command in EG4 | pending | repository lifetime | `PENDING` | fixtures only |
| `eg5-ci-evidence.md` | D5/EG5 | 2.2.0 | static | pending | GitHub Actions | pending | builder, read by owner | committed log excerpts with SHA-256 | pending | repository lifetime | `PENDING` | does not prove branch protection |
| `pilot-adoption-review.md` | D7/EG7 | 2.2.0 | static | pending | repository | pending | independent reviewer | `--verify-map`; trace review | pending | repository lifetime | `PENDING` | one unit only |
| `eg8-activation-review.md` | D8/EG8 | 2.2.0 | static | pending | protected `main` | pending | protected-path reviewer | diff, checklist, insertion test, checks on head | pending | repository lifetime | `PENDING` | guidance, not adoption |

### Review Manifest

| Seq | Counter | Role / security-pass status | Pass type | Packet hash | Candidate SHA | Reviewer / independence | Scope | Findings/status | Cost/budget | Verdict | UTC | Evidence |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | Tier 2 pass 1 | Reviewer (Tier 2) | Full plan review | blob `fc7248ab` | `1e67dcf1` | Subagent session separate from the planner; `claude-sonnet-5-5` (transcript-verified; planner Opus 5.5) | Revision 2.0.0, whole plan and registry | F1 to F15 (2 High, 8 Medium, 5 Low); dispositions in Section 15 | N/A | `REQUEST CHANGES` | 2026-10-21 | [plan-review-tier2-1-2026-10-21.md](evidence/capability-spec-cs1/plan-review-tier2-1-2026-10-21.md) |
| 2 | Security pass 1 | Security Reviewer | Full security pass | blob `fc7248ab` | `1e67dcf1` | Subagent session separate from the planner and from pass 1; `claude-sonnet-5-5` (transcript-verified; the report's "Fable 5.1" is wrong), so not a different model from pass 1 | Revision 2.0.0, security design | SEC-1 to SEC-16 (2 High, 9 Medium, 5 Low); dispositions in Section 15 | N/A | `REQUEST CHANGES` | 2026-10-21 | [plan-review-security-1-2026-10-21.md](evidence/capability-spec-cs1/plan-review-security-1-2026-10-21.md) |

| 3 | Tier 2 pass 2 | Reviewer (Tier 2) | Full plan review and pass-1 check | blob `4292a8c1` | `d80bf1b1` | Subagent session separate from the planner and from passes 1, 2 and 4; `claude-haiku-5-5` (transcript-verified, 71 turns) | Revision 2.1.0, whole plan and registry | R2-1 to R2-19 (5 High, 9 Medium, 5 Low; R2-2 is a conflict reported to the owner, R2-8 rejected with evidence); dispositions in Section 15 | N/A | `REQUEST CHANGES` | 2026-10-21 | [plan-review-tier2-2-2026-10-21.md](evidence/capability-spec-cs1/plan-review-tier2-2-2026-10-21.md) |
| 4 | Security pass 2 | Security Reviewer | Full security pass and pass-1 check | blob `4292a8c1` | `d80bf1b1` | Subagent session separate from the planner and from pass 3; `claude-sonnet-5-5` (transcript-verified, 36 turns), the same model as passes 1 and 2 | Revision 2.1.0, security design | SEC2-1 to SEC2-12 (2 High, 6 Medium, 4 Low); dispositions in Section 15 | N/A | `REQUEST CHANGES` | 2026-10-21 | [plan-review-security-2-2026-10-21.md](evidence/capability-spec-cs1/plan-review-security-2-2026-10-21.md) |

Review 3 of revision 2.2.0 (Tier 2 and security) is owed. The Tier A cap of
standard Section 7 applies and counts carry forward (4 passes used).

### Execution authorization preflight

| Authority class | Command/resource scope | Identity | Expiry | Current-session evidence | Status |
| --- | --- | --- | --- | --- | --- |
| Push of a branch that changes `.github/` (D5) | every `git push` of the D5 branch and the mutation branches, and opening their pull requests; renewed in each session, or covering a push class the owner names | default `gh` and git identity | session | none | `AUTHORIZATION_REQUIRED` |
| Merge of D3, D4 and D5 | owner merge | repository owner | N/A | none | `AUTHORIZATION_REQUIRED` |
| Merge of the 5.1.0 activation (D8) | owner merge only; an agent never merges it | repository owner | N/A | none | `AUTHORIZATION_REQUIRED` |

Repository references describe the planned boundary but never replace
interactive current-session authorization where `AGENTS.md` requires it.

### Closure readiness

- Exit Gates EG1 to EG5, EG7 and EG8: `PENDING`; EG6 withdrawn.
- Required maturity: not met (Section 7).
- Rollback: specified, not exercised.
- Residual risks: OD-1 to OD-5 open; none authorized; the accepted residual of
  OD-4 binds only through the approval row.
- Evidence Manifest: empty.
- Status: `OPEN`. Closure record: not created.
