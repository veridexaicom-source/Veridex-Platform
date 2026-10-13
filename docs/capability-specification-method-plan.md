# Capability Specification Method Plan

## Document Control

| Field | Value |
| --- | --- |
| Status | `PROPOSED` |
| Plan ID | `CAPABILITY-SPEC-METHOD-PLAN` |
| Plan revision | `1.3.0` |
| Standard version | `VERIDEX-PLAN-STANDARD` 3.0.0 (`ACTIVE`; ledger O47); Phase CS-3 publishes into the standard 4.0.0 candidate built by `DOC-GROUNDING-PLAN` (see "Coordination with standard 4.0.0") |
| Profile | `Full` |
| Owner | Platform Architecture |
| Approver | Repository owner, pending |
| Created | 2026-10-10 |
| Last revised | 2026-10-13 |
| Target | Repository documentation; no runtime target |
| Governing decisions | `AGENTS.md`; `docs/plan-and-phase-standard.md`; `docs/evidence/gate-ledger.md` (`O47`, `O48`); repository-owner approval of this plan |
| Parent plan/register | None |
| Supersedes | None |

This plan introduces a standalone method document. It does not itself change
the six maturity states, build lifecycle, or closure rules in
`docs/plan-and-phase-standard.md`. Its only edit to the standard is one
informative pointer hunk, carried inside the standard 4.0.0 candidate.

Material claim labels used below:

- **VERIFIED (2026-10-13 repository and Git inspection):**
  `docs/plan-and-phase-standard.md` 3.0.0 is `ACTIVE` on `main` at
  `cc09f9f7f9d8c8a6dd012461738712a87551a468` (ledger O47); its whole-file
  SHA-256 there is
  `ef9e624fb9f2f06acd8e7a4b3964257c979528d7c301c48871c5de002da861b3`, the
  value pinned as `STANDARD_SHA256` in `scripts/check-build-phase-adapters.py`.
  Any edit to the standard therefore fails CI until that pin is bumped in the
  same change.
- **VERIFIED (same inspection):** `docs/context7-doc-grounding-plan.md`
  (`DOC-GROUNDING-PLAN`) proposes standard 4.0.0 in its deliverable 1, which
  edits the same file.
- **DOCUMENTED:** the current F1-F33 crosswalk and rename/move/copy requirements
  are in `docs/Engineering Documents/sequential-service-build-plan-v2.md`.
- **UNKNOWN:** live branch protection and reviewer eligibility have not been
  verified through GitHub.

Approval decision for this revision: P3 may add an **informative pointer only**.
Making the method mandatory is deferred until one real unit has used it and a
separate, independently reviewed plan classifies and authorizes the normative
standard change.

Revision history: `1.1.0` initial. `1.2.0` (2026-10-11): added non-normative
eight-step reference decomposition (Appendix A); replaced brittle whole-file
hash invalidation with semantic-section pinning; replaced placeholder SLO/SLI
tables with honest review-checklist metrics; added an explicit contingency for
the no-eligible-approver case in P3; clarified that P3 `Verified` is static
governance proof only. No normative scope change. `1.3.0` (2026-10-13):
coordinates with `DOC-GROUNDING-PLAN` so the standard is edited once, as
4.0.0: Phase CS-3 now contributes its pointer as a separately reviewed hunk of
the 4.0.0 candidate instead of a standalone clarification-level revision;
corrects the stale `PROPOSED` and untracked-standard claims (3.0.0 is
`ACTIVE`, O47); renames the phases to `CS-1`..`CS-3` so
`scripts/lint-plan-integrity.py` can check them; removes prose references to
another plan's deliverable and gate IDs that the linter read as dangling.
Same revision, after the coordination Tier 2 review (REQUEST CHANGES) and
security review of `667e2da2`: the coordination ledger row is an owned step
before CS-1 (F3); EG4 re-compares the method's dependent standard sections
against the candidate and repeats P1/P2 review when they changed (F4);
version wording follows the standard's change rule and the decoupled case
names its pin owner (F6); the pointer text is frozen by hash before the
candidate is built and is also read by the grounding plan's Tier A
reviewers (R1); both exact plan revisions are bound in the candidate record
(R5); duplicate `Verified` wording merged (F10). Round 2: the freeze record is
committed before the candidate starts and names a fixed reconstruction
command; the repeated P1/P2 review has a named record and trigger. Round 3:
the quote check is worded as what a reviewer can see; the freeze and
repeat-review records are in deliverable 3's paths and the Evidence
Manifest. Phase headings `CS-1`,
`CS-2` and `CS-3` are the phases called P1, P2 and P3 in the prose (F11).

## Deliverables register

Every deliverable row lives here so each phase can list only its own IDs.

| ID | Outcome | Type | Owner | Repository path | Depends on | Risk tier | Model class | Gate-test owner | Tests | Maturity transition | Exit Gate | Evidence | Rollback | Closure condition |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| D1 | A reviewer can apply one documented eight-step method and produce consistently shaped function specifications and traceability | documentation | Platform Architecture | `docs/capability-specification-method.md` | None | C (standard Section 14) | S | Tier 1 or higher independent review role | structural check; missing-input negative check; reproducible ownerless-function fixture | Specified to Coded | EG1, EG2 | draft and review record; `static` | remove the new file before P3, or revert it together with downstream references after P3 | EG1 and EG2 pass |
| D2 | A retained worked example independently derives and compares three API functions and at least one non-API function | review evidence | Tier 1+ independent review role | `docs/reviews/capability-specification-method-worked-example.md` | D1 | C (standard Section 14) | S | separate Tier 1+ reviewer or repository owner | four-function coverage; raw-source provenance; withheld-baseline comparison; unexplained-difference negative check | Coded to Verified | EG3 | worked example and verdict; `static` | remove the example and return method to P1 for revision | EG3 passes |
| D3 | The standard 4.0.0 candidate contains one resolving, explicitly informative pointer hunk to the validated method, reviewed separately from the candidate's other hunks | governance documentation | Platform Architecture | `docs/plan-and-phase-standard.md` (pointer hunk only, inside the grounding plan's 4.0.0 candidate); `docs/reviews/capability-specification-method-p3-pointer-freeze.md` (committed before the candidate); `docs/reviews/capability-specification-method-p1-review-4.0.0.md` (when the repeat review is required) | D1, D2 | C (standard Section 14) for the hunk, escalating if review finds normative effect; the combined candidate is reviewed at the grounding plan's Tier A | S | eligible independent protected-path reviewer | frozen pointer text (SHA-256) committed in the freeze record before the candidate; link resolution; non-normative boundary check; mechanical hunk isolation; semantic-section re-comparison | Specified to Coded | EG4 | SHA-bound independent review; `static` | revert the pointer hunk through a reviewed successor change under the standard's version rules | EG4 passes |
| D4 | Informative publication and classification are retained as an append-only decision | decision record | Platform Architecture | `docs/evidence/gate-ledger.md` (the single ledger under O48) | D3 | C (standard Section 14) | S | Tier 1+ independent reviewer | append-only and exact-revision checks | Specified to Coded | EG5 | ledger diff and review; `static` | append a superseding reversal; do not rewrite the original decision | EG5 passes |

## Coordination with standard 4.0.0

The repository owner decided on 2026-10-13, in the session that produced this
revision, that the standard is edited once, as version 4.0.0, combining this
plan's pointer with `DOC-GROUNDING-PLAN`. That chat decision binds only once it
is recorded as a ledger row under the `AGENTS.md` ledger-binding rule; until
then this section is a planning proposal. The coordinated order is:

0. **Coordination row (owned step).** The Planner drafts and the repository
   owner merges a ledger-only pull request appending one row whose "Decided
   by" cell quotes the owner's own dated message naming the single-4.0.0
   decision (clause (c) of the binding rule); the reviewer checks that the
   quotation names the decision and is dated, and the owner reads the row
   before merging it. It may be the row that approves
   this revision and the grounding plan's revision. It merges before Phase
   CS-1 starts; this plan's Document Control then cites its ID.
1. `AGENT-CONTRACT-PLAN` deliverable 6 (`scripts/check-agent-contract.py`, its
   test and manifest) is merged. It is a precondition of the grounding plan,
   not of this plan.
2. Phases CS-1 and CS-2 close with closure records. They edit no pinned file
   and may proceed in parallel with step 1.
3. `DOC-GROUNDING-PLAN` deliverable 1 builds the 4.0.0 candidate. Phase CS-3
   supplies one pointer hunk inside that candidate. Deliverable 1 of the
   grounding plan owns every other hunk of the standard, the version and
   document-control change, `AGENTS.md`, and the one bump of the
   `STANDARD_SHA256` and `AGENTS_SHA256` pins. Before the candidate is
   built, the freeze record
   `docs/reviews/capability-specification-method-p3-pointer-freeze.md` is
   committed to `main`, holding the exact pointer text and its SHA-256; the
   candidate must contain it byte for byte. The reviewer re-runs a fixed
   reconstruction: apply the grounding plan's declared hunks to the base copy
   of the standard, `git diff --no-index` that result against the candidate's
   standard, and compare the SHA-256 of the remaining added text with the
   frozen value. This plan's EG4 and
   the grounding plan's EG1 bind to the same candidate SHA, the grounding
   plan's Tier 2 and security reviewers also read the pointer hunk, and the
   candidate record names the exact revision and blob SHA of both plans (a
   later change to either plan is a new review).
4. After that candidate merges, this plan's deliverable 4 appends its own
   ledger row. The pointer is informative before and after 4.0.0 activation;
   activation is decided only by the grounding plan's activation decision.

If the grounding plan's deliverable 1 is rejected, withdrawn, or not approved,
Phase CS-3 is `BLOCKED`. Publishing the pointer alone needs a new owner
decision recorded in the ledger; that revision's version is set by the
standard's change rule (adding informative guidance is an additive, minor
increment), and its own pull request bumps the `STANDARD_SHA256` pin.

---

# Phase CS-1 — Specify the Capability Specification Method (P1)

## Document Control

| Field | Value |
| --- | --- |
| Status | `PROPOSED` |
| Plan ID | `CAPABILITY-SPEC-METHOD-P1` |
| Plan revision | `1.3.0` |
| Standard version | `VERIDEX-PLAN-STANDARD` 3.0.0 (`ACTIVE`; ledger O47) |
| Profile | `Full` |
| Owner | Platform Architecture |
| Approver | Repository owner, pending |
| Created | 2026-10-10 |
| Last revised | 2026-10-13 |
| Target | Repository documentation; no runtime target |
| Governing decisions | Parent document control above |
| Parent plan/register | `docs/capability-specification-method-plan.md` |
| Supersedes | None |

## 1. Objective

Create `docs/capability-specification-method.md` as a self-contained,
deterministic method for expanding a capability inventory into features,
single-owner functions, contracts, traceability, and falsifiable checks.

## 2. Preconditions and Dependencies

- The repository owner approves this plan before implementation.
- `docs/plan-and-phase-standard.md` 3.0.0 (`ACTIVE`, O47) is the controlling
  design constraint.
- At P1 start, record the standard path, recorded version, Git status, and
  containing commit SHA, plus the SHA-256 of the semantic sections the method
  depends on (the six maturity states, lifecycle/build-workflow steps, closure
  and review rules). The whole-file SHA-256 observed on 2026-10-13 at
  `cc09f9f7` is
  `ef9e624fb9f2f06acd8e7a4b3964257c979528d7c301c48871c5de002da861b3`;
  whole-file hashing is for provenance only. A change to a semantic section the
  method depends on invalidates the P1 review and dependent P2 evidence until
  they are repeated; a purely editorial change (formatting, spelling,
  whitespace, document-control fields) does not. The 4.0.0 candidate is built
  only after P2 closes and changes the lifecycle and evidence sections the
  method depends on, so Phase CS-3's EG4 re-compares those sections at the
  candidate; where their meaning for the method changed, the P1 review and
  dependent P2 evidence are repeated against the candidate before EG4 passes,
  recorded in `docs/reviews/capability-specification-method-p1-review-4.0.0.md`
  under the existing EG1-EG3 trigger "governing standard changes".
- P1 does not edit the standard or any pinned file.

## 3. Scope

### 3.1 In Scope

- Eight ordered method steps, each with inputs, outputs, and a pass/fail check.
  Appendix A gives the reference decomposition (non-normative); drafters may use
  a different decomposition only if every Appendix A element is covered and the
  divergence is recorded in the method document.
- Definitions for feature, function, unit owner, dependency, orphan function,
  and traceability.
- A function-specification template and traceability format.
- Rules preventing the method from redefining lifecycle or maturity.

### 3.2 Out of Scope

- Editing `docs/plan-and-phase-standard.md` or the decision ledger.
- Implementing a linter.
- Specifying or building a product unit.

### 3.3 Prohibited Shortcuts

- Do not treat an API list as a complete function inventory.
- Do not assign joint accountability to multiple units.
- Do not infer `Reconciled`, `Running`, or live `Verified` from repository
  artifacts.
- Do not duplicate or rename the standard's six maturity states.

## 4. Processes Activated

| Process | Owner | Trigger | Inputs | Outputs | Failure destination | Change |
| --- | --- | --- | --- | --- | --- | --- |
| Method drafting | Platform Architecture | P1 approval | standard, source plans, definitions below | method document | P1 review findings | `NEW` |
| Static conformance review | Review role | draft ready | draft and this packet | pass/fail findings | draft correction | `NEW` |

## 5. Invariants

1. A feature is a user-visible capability or outcome.
2. A function is one independently specifiable operation within a feature,
   including an API operation, event producer or consumer, scheduled job,
   reconciliation action, UI action, or data transformation.
3. Every function has exactly one accountable unit owner; participating units
   are recorded as dependencies and do not dilute accountability.
4. Every function traces to a source need, owning feature, contract, tests,
   deliverable, and Exit Gate, or explicitly records why a field is not yet
   assigned.
5. The method extends capability-inventory expansion only and cannot override
   the governing standard.

## 6. Deliverables

D1. The full rows are in the parent deliverables register.

## 7. Capability Maturity

- **Specified:** present in the architecture.
- **Coded:** substantive source exists.
- **Declared:** GitOps manifests exist and are reachable from a parent application.
- **Reconciled:** an Argo CD `Application` exists in the target cluster.
- **Running:** desired workloads are available and Services have ready EndpointSlices.
- **Verified:** the unit-specific functional and failure tests pass with retained evidence.

### 7.1 Specified

The method defines its vocabulary, sequence, input/output contracts, failure
conditions, ownership rule, traceability schema, and boundary with the standard.

### 7.2 Coded

The substantive source is the completed Markdown method document.

### 7.3 Declared

Not applicable: this is repository documentation with no GitOps resource.

### 7.4 Reconciled

Not applicable: no Argo CD application or runtime target exists for the method.

### 7.5 Running

Not applicable: the method has no workload, Service, or EndpointSlice.

### 7.6 Verified

Static review proves structural completeness; practical validation is reserved
for P2. P1 cannot claim that the method is operationally proven.

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required state | Effective maturity | Evidence |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- | --- | --- |
| Capability specification method | No | No | N/A | N/A | N/A | No | `Coded` | `Not started` | D1/EG1-EG2 evidence |

## 8. Technical Detail

### 8.1 Architecture and Ownership

The method is a subordinate guidance document. Platform Architecture owns it;
the planning standard remains authoritative. Functions have one accountable
unit owner and may list multiple upstream or downstream dependencies.

### 8.2 State and Data Model

The traceability record uses stable feature and function identifiers. It must
preserve source identifiers rather than renumbering or silently combining them.

### 8.3 API and Event Contracts

The function template must support API, event, job, reconciliation, UI, and
transformation contracts without assuming that every function has an endpoint.

### 8.4 Transactions, Idempotency, and Ordering

The method must ask for transaction, retry, duplicate, ordering, and recovery
semantics when applicable. Reapplying the method to unchanged inputs must not
create new identifiers or ownership assignments without an explained decision.

### 8.5 Runtime and Capacity Model

Not applicable: the deliverable is documentation. The method must nevertheless
prompt runtime and capacity analysis for functions to which they apply.

### 8.6 Immutable, Idempotent, and Repeatable Delivery

- Immutable: released identifiers and reviewed evidence are not reused or
  rewritten; corrections create a successor revision.
- Idempotent: repeating the derivation with unchanged inputs preserves IDs and
  mappings unless the result records a reasoned difference.
- Repeatable: a clean checkout contains the method, source inputs, commands,
  and retained evidence required to repeat the check.

### 8.7 Agent-Team Loop Charter

Not applicable: this plan does not opt into the optional Agent-Team Execution
Profile. Ordinary independent review requirements still apply.

## 9. Failure Model

| Failure | Durable state | Caller result | Retry/recovery owner | Reconciliation | Alert threshold |
| --- | --- | --- | --- | --- | --- |
| Missing input/output/check in a step | incomplete draft | EG1 fails | author | add missing field and rerun review | any occurrence |
| Function lacks one accountable owner | unresolved trace row | EG2 fails | planner/owner | record one owner or an explicit open decision | any occurrence |
| Method conflicts with standard | rejected draft | P1 blocked | Platform Architecture | remove conflict; standard controls | any normative conflict |

## 10. Observability and SLOs

This is a documentation deliverable with no runtime telemetry. The only
meaningful signals are the review-checklist metrics below, restating EG1/EG2;
no dashboard, alerting, or SLI telemetry applies.

| Checklist metric | Target | Source of truth |
| --- | --- | --- |
| Steps containing input, output, pass/fail check | 8/8 | EG1 review record |
| Required template fields represented | 100% | EG2 review record |

## 11. Security and Privacy

- Authentication and authorization: no runtime change; templates must require
  applicable authorization and negative-test fields.
- Tenant isolation: templates must require ownership and isolation assertions
  when tenant data is involved.
- Network/workload identity: not applicable to this documentation change.
- Secrets/encryption: examples must contain no secrets or production data.
- Data/PII: use synthetic examples only.
- Abuse controls: the template must expose applicable limits and misuse cases.
- Audit/custody: reviewed revisions and findings remain version controlled.

## 12. Migration and Compatibility

- Current-to-target transition: add a new standalone file; no existing plan is
  automatically migrated.
- Database evolution: not applicable.
- Mixed-version behavior: existing plans remain governed by their recorded
  standard; the method remains optional after P3's informative pointer.
- API/event compatibility: not applicable to the document itself.
- Backfill and reconciliation: none in P1.
- Cutover and point of no return: none; deletion is reversible before P3.

## 13. Exit Gates

| ID | Assertion | D/invariant | Maturity transition | Method/command | Proof class | Pass threshold | Evidence | Validity/revalidation triggers | Result |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| EG1 | All eight steps define explicit inputs, outputs, and falsifiable pass/fail checks | D1/INV5 | Specified to Coded | independent checklist review | static | 8 of 8 pass with no placeholder | `docs/reviews/capability-specification-method-p1-review.md` | method content or governing standard changes | `PENDING` |
| EG2 | Definitions, function template, and traceability schema enforce one accountable owner and represent non-API operations without redefining lifecycle or maturity | D1/INV1-INV5 | Coded | Tier 1+ semantic review plus the ownerless fixture defined below | static | all required fields present; fixture fails for `OWNER_REQUIRED` with no generated trace row; zero conflicting definitions | `docs/reviews/capability-specification-method-p1-review.md` | definitions, schema, fixture, or standard changes | `PENDING` |

EG2's planned negative fixture is
`docs/reviews/fixtures/capability-function-ownerless.md`, owned by Platform
Architecture. It contains one otherwise-complete function with the accountable
owner omitted. The review record must contain the exact invocation, nonzero or
explicit failing verdict, `OWNER_REQUIRED` result, and proof that no trace row
was accepted. Until the method defines an executable validator, the invocation
is the named manual checklist procedure and its completed checklist is retained
verbatim; it must not be represented as automated output.

## 14. Rollback

### 14.1 Triggers and Authority

The repository owner may order rollback for conflict, ambiguity, or failed
review.

### 14.2 Application and GitOps Reversal

Remove `docs/capability-specification-method.md`; no GitOps action exists.

### 14.3 Database and Data Handling

Not applicable.

### 14.4 Event, Workflow, and Object Handling

Not applicable.

### 14.5 Rollback Verification

Confirm the file is absent and no repository reference exists. After P3, use
P3's coordinated rollback instead of deleting the file alone.

## 15. Residual Risks and Deferred Work

| Risk/work | Severity | Temporary control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |
| Method may look complete but fail on real source material | Medium | P2 is mandatory before P3 | Platform Architecture | Before P3 | P2 |
| Orphan-function linter | Low | manual traceability review | Platform Architecture | after first real unit adoption | separate future plan |

## 16. Evidence Manifest

| Evidence | D/EG | Plan revision | Proof class | Tested commit | Image digest | Target identity | UTC window | Captured by | Commands | SHA-256/immutable ID | Retention | Result | Limitations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `docs/reviews/capability-specification-method-p1-review.md` | D1/EG1-EG2 | 1.3.0 | static | pending | N/A | repository checkout plus pinned standard hash | pending | Tier 1+ independent reviewer | canonical-plan linter and exact checklist/fixture invocation retained in evidence | pending | repository lifetime | `PENDING` | proves document structure and semantics, not use on a real unit |

### Closure Readiness and Verdict Reference

- Mandatory Exit Gates: EG1-EG2 pending.
- Required capability maturity: not met.
- Rollback viability: specified, not yet exercised.
- Residual-risk authorization: pending.
- Evidence Manifest: incomplete.
- Readiness: `OPEN`.
- Closure record: `Not yet created`.
- Closure verdict/UTC/approver: not established.

---

# Phase CS-2 — Validate the Method with API and Non-API Functions (P2)

## Document Control

| Field | Value |
| --- | --- |
| Status | `PROPOSED` |
| Plan ID | `CAPABILITY-SPEC-METHOD-P2` |
| Plan revision | `1.3.0` |
| Standard version | `VERIDEX-PLAN-STANDARD` 3.0.0 (`ACTIVE`; ledger O47) |
| Profile | `Full` |
| Owner | Platform Architecture |
| Approver | Repository owner, pending |
| Created | 2026-10-10 |
| Last revised | 2026-10-13 |
| Target | Repository documentation; no runtime target |
| Governing decisions | P1-approved method revision |
| Parent plan/register | `docs/capability-specification-method-plan.md` |
| Supersedes | None |

## 1. Objective

Demonstrate that the P1 method can independently re-derive rename, move, and
copy as individual API functions plus at least one non-API operation, and
explain every difference from the documented F1-F3/F7 and T-01.1-T-01.3 mappings and the parent plan's deliverable 7
and Exit Gate 7 rows.

## 2. Preconditions and Dependencies

- P1 EG1 and EG2 pass against a fixed method revision.
- The raw inputs are the two external, read-only source documents identified in
  `docs/Engineering Documents/sequential-service-build-plan-v2.md` Section 8.6:
  `DOC-INTEL-FILEMGR-GAP-001` v1.0 and
  `DOC-INTEL-FILEMGR-PLAN-001` v1.1. Before work begins, copies are staged at a
  review-evidence location, their SHA-256 values are recorded, and provenance
  and access constraints are retained. If either source is unavailable, P2 is
  `BLOCKED`; the derived v2 table must not substitute for a raw source.
- The comparison baseline is the pinned revision of
  `docs/Engineering Documents/sequential-service-build-plan-v2.md` and is
  withheld from the deriver until the derivation is frozen.
- The derivation role must not have authored the v2 crosswalk. Prior exposure
  to it is disclosed. If unexposed personnel are unavailable, label the work
  “independent re-derivation with baseline withheld,” not “blind.”

## 3. Scope

### 3.1 In Scope

- Rename, move, and copy API operations.
- At least one raw-source-supported non-API operation, preferring orphan-object
  reconciliation or an outbox relay/consumer when the pinned sources support
  one; otherwise the derivation records and uses another reconciliation, event
  consumer, scheduled job, UI action, or transformation from those sources.
- Source-to-feature-to-function-to-owner-to-contract-to-test-to-D/EG mapping.
- Differences, ambiguities, and method defects.

### 3.2 Out of Scope

- Rewriting the F1-F33 table.
- Building unit 57 or changing its contracts.
- Soft delete, restore, folder hierarchy, or ZIP download except where needed
  to explain a source grouping.

### 3.3 Prohibited Shortcuts

- Do not expose or copy the grouped v2 row before freezing the derivation.
- Do not suppress differences to force a match.
- Do not treat a proposed owner as an approved owner.

## 4. Processes Activated

| Process | Owner | Trigger | Inputs | Outputs | Failure destination | Change |
| --- | --- | --- | --- | --- | --- | --- |
| Baseline-withheld derivation | Tier 1+ review role that did not author the v2 crosswalk | P1 closes and raw sources are pinned | pinned raw sources and method; no v2 crosswalk | at least four function records including one non-API operation | discrepancy review | `NEW` |
| Baseline comparison | separate Tier 1+ review role or repository owner | frozen derivation complete | derivation and pinned v2 baseline | match/difference verdict | P1 revision or explicit explanation | `NEW` |

## 5. Invariants

1. Each of rename, move, and copy is represented separately.
2. At least one non-API operation is represented with its trigger, state,
   retry/recovery owner, failure destination, and observable result.
3. Unit 57 is one accountable owner only if the pinned source supports it.
4. PostgreSQL/object-state convergence, transactional outbox behavior,
   tenant-scoped idempotency, orphan prevention, and checksum requirements are
   preserved where applicable.
5. Differences are evidence, not automatically defects.

## 6. Deliverables

D2. The full rows are in the parent deliverables register.

## 7. Capability Maturity

- **Specified:** present in the architecture.
- **Coded:** substantive source exists.
- **Declared:** GitOps manifests exist and are reachable from a parent application.
- **Reconciled:** an Argo CD `Application` exists in the target cluster.
- **Running:** desired workloads are available and Services have ready EndpointSlices.
- **Verified:** the unit-specific functional and failure tests pass with retained evidence.

### 7.1 Specified

P1 supplies the fixed method; this phase supplies fixed inputs and comparison
criteria.

### 7.2 Coded

The method document exists at the reviewed P1 revision.

### 7.3 Declared

Not applicable: no GitOps resource.

### 7.4 Reconciled

Not applicable: no Argo CD target.

### 7.5 Running

Not applicable: no workload.

### 7.6 Verified

The retained worked example demonstrates repeatable application to actual
repository source material, with explained differences.

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required state | Effective maturity | Evidence |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- | --- | --- |
| Capability specification method | Yes | Yes | N/A | N/A | N/A | No | `Verified` | `Coded` | D1 evidence; D2/EG3 pending |

## 8. Technical Detail

### 8.1 Architecture and Ownership

The example tests the method, not unit 57. The evidence records the derivation
author and comparison reviewer separately. Both must meet Tier 1 or higher
relative to the work they review; Tier 0 self-check cannot approve a gate.

### 8.2 State and Data Model

The evidence preserves F, T, D, EG, and unit identifiers verbatim and records
one row per derived function, including one non-API operation.

### 8.3 API and Event Contracts

The comparison includes the documented rename endpoint, move endpoint, copy
endpoint/new registry identity, and applicable domain events.

### 8.4 Transactions, Idempotency, and Ordering

The derivation must surface transactional outbox, tenant-scoped idempotency,
failure convergence, orphan prevention, and moved/copied checksum assertions.

### 8.5 Runtime and Capacity Model

No runtime is exercised. Any runtime claims remain `DOCUMENTED`, not live
verified.

### 8.6 Immutable, Idempotent, and Repeatable Delivery

The evidence pins the source and method revisions, records exact commands, and
uses stable identifiers. Repeating against the same inputs must produce the
same mappings or explain the difference.

### 8.7 Agent-Team Loop Charter

Not applicable: the optional profile is not used. Under the standard's Tier C
rule, one independent pass is allowed. A material finding returns the method to
P1 and escalates the affected work to the full hardening loop. After three
material P1/P2 cycles without convergence, work stops for a repository-owner
decision; no gate passes through the disagreement. Every material P1 revision
invalidates prior P1 review and all dependent P2 evidence.

## 9. Failure Model

| Failure | Durable state | Caller result | Retry/recovery owner | Reconciliation | Alert threshold |
| --- | --- | --- | --- | --- | --- |
| A function is omitted or merged | incomplete evidence | EG3 fails | derivation author | repeat from pinned inputs | any omission |
| Difference is unexplained | open discrepancy | EG3 fails | Platform Architecture | revise method or record justified mapping | any unexplained difference |
| Baseline changes mid-review | invalid evidence | EG3 blocked | reviewer | repin and repeat | any revision mismatch |
| Raw source is unavailable or unpinned | no valid derivation | EG3 blocked | Platform Architecture | stage both sources and record provenance/hashes | any missing source/hash |
| Three material revision cycles do not converge | retained open findings | P2 blocked | repository owner | decide scope, method, or termination in a recorded decision | third material cycle |

## 10. Observability and SLOs

Validation evidence only; no runtime telemetry. The checklist metrics below
restate EG3 and are measured solely in the EG3 review record.

| Checklist metric | Target | Source of truth |
| --- | --- | --- |
| Function coverage | 3/3 named API functions and at least 1/1 non-API function | EG3 evidence |
| Difference disposition | 100% explained | EG3 comparison table |

## 11. Security and Privacy

- No credentials, tenant data, or production evidence is used.
- Tenant-scoped authorization and cross-tenant negative tests must appear in
  derived specifications when required by the source.
- Other runtime security controls are not exercised in this phase.

## 12. Migration and Compatibility

- Current-to-target transition: none; this is validation evidence.
- Database evolution: not applicable.
- Mixed-version behavior: evidence pins both method and source revisions.
- API/event compatibility: documented contracts are compared but not changed.
- Backfill and reconciliation: not applicable.
- Cutover and point of no return: none.

## 13. Exit Gates

| ID | Assertion | D/invariant | Maturity transition | Method/command | Proof class | Pass threshold | Evidence | Validity/revalidation triggers | Result |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| EG3 | From pinned raw sources with the v2 baseline withheld, the method independently derives separate rename, move, and copy functions plus at least one non-API function, then matches the pinned baseline or explains every difference without weakening constraints | D2/INV1-INV5 | Coded to Verified | record raw-source hashes; apply the eight steps; freeze derivation; reveal and compare pinned v2 baseline | static | 3/3 API functions and at least 1/1 non-API function; 100% source and constraint traceability; zero unexplained differences; independence disclosures complete | `docs/reviews/capability-specification-method-worked-example.md` | method, either raw source/hash, baseline, definitions, reviewer independence, or comparison criteria change | `PENDING` |

## 14. Rollback

### 14.1 Triggers and Authority

EG3 failure triggers rollback to P1 under Platform Architecture ownership.

### 14.2 Application and GitOps Reversal

Remove the failed worked-example draft; no GitOps action exists.

### 14.3 Database and Data Handling

Not applicable.

### 14.4 Event, Workflow, and Object Handling

Not applicable.

### 14.5 Rollback Verification

Confirm no P3 pointer or ledger entry represents the method as adopted.

## 15. Residual Risks and Deferred Work

| Risk/work | Severity | Temporary control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |
| One example may not expose every method defect | Medium | require first real-unit use before linter planning | Platform Architecture | after first real unit adoption | separate future plan |

## 16. Evidence Manifest

| Evidence | D/EG | Plan revision | Proof class | Tested commit | Image digest | Target identity | UTC window | Captured by | Commands | SHA-256/immutable ID | Retention | Result | Limitations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `docs/reviews/capability-specification-method-worked-example.md` | D2/EG3 | 1.3.0 | static | pending | N/A | repository checkout plus two content-hashed raw sources | pending | Tier 1+ derivation and comparison roles | exact source-hash, derivation, freeze, and comparison invocations retained in evidence | pending | repository lifetime | `PENDING` | validates four or more functions, not every capability shape |

### Closure Readiness and Verdict Reference

- Mandatory Exit Gates: EG3 pending.
- Required capability maturity: not met.
- Rollback viability: specified, not yet exercised.
- Residual-risk authorization: pending.
- Evidence Manifest: incomplete.
- Readiness: `OPEN`.
- Closure record: `Not yet created`.
- Closure verdict/UTC/approver: not established.

---

# Phase CS-3 — Publish an Informative Reference in Standard 4.0.0 (P3)

## Document Control

| Field | Value |
| --- | --- |
| Status | `PROPOSED` |
| Plan ID | `CAPABILITY-SPEC-METHOD-P3` |
| Plan revision | `1.3.0` |
| Standard version | `VERIDEX-PLAN-STANDARD` 3.0.0 (`ACTIVE`; ledger O47) |
| Profile | `Full` |
| Owner | Platform Architecture |
| Approver | Repository owner through reviewed change, pending |
| Created | 2026-10-10 |
| Last revised | 2026-10-13 |
| Target | The standard 4.0.0 candidate built by `DOC-GROUNDING-PLAN` deliverable 1, then the protected default branch |
| Governing decisions | P1 and P2 closure records; standard change-control rules; the owner's single-4.0.0 decision once recorded in `docs/evidence/gate-ledger.md` |
| Parent plan/register | `docs/capability-specification-method-plan.md` |
| Supersedes | None |

## 1. Objective

After P1 and P2 pass, contribute one explicitly informative pointer hunk from
the capability-inventory portion of `docs/plan-and-phase-standard.md` to the
standalone method, inside the standard 4.0.0 candidate, and append the
publication decision to the decision ledger. This phase does not make the
method mandatory and does not itself change the standard's version: the 4.0.0
version change is classified and owned by `DOC-GROUNDING-PLAN` deliverable 1,
and the pointer hunk must not be the reason for any version increment.

## 2. Preconditions and Dependencies

- P1 and P2 have closure records with passing mandatory gates.
- `DOC-GROUNDING-PLAN` is approved at a revision whose deliverable 1 names this
  phase's pointer hunk, and its deliverable 1 candidate is being built.
- Standard 3.0.0 is `ACTIVE` on `main` (VERIFIED 2026-10-13, O47); the
  candidate's base is recorded.
- Branch protection, CODEOWNERS behavior and an eligible independent reviewer
  are verified through GitHub for the candidate, or a scoped ledger exception
  covering the candidate records the gap and its exact-SHA compensating review
  (the same evidence the grounding plan's EG3 requires).
- The pointer is informative and creates no obligation. Independent review must
  confirm that its wording uses no normative term and does not make method
  compliance an admission, gate, maturity, evidence, or closure condition.
- Normative adoption remains out of scope until one real unit uses the method
  and a separate plan authorizes the standard change and version treatment.

## 3. Scope

### 3.1 In Scope

- One pointer hunk in the standard's Sections 2-3 capability-inventory context,
  identified separately in the candidate's review record.
- One append-only decision-ledger entry recording informative publication.
- Independent protected-path review of the pointer hunk at the candidate SHA.

### 3.2 Out of Scope

- Copying method content into the standard.
- Changing maturity states, lifecycle steps, closure rules, or historical
  evidence.
- Changing the standard's version, status, or document control, and bumping
  any validator pin; these belong to `DOC-GROUNDING-PLAN` deliverable 1.
- Implementing the orphan-function linter.
- Making the method mandatory or using it as a closure condition.

### 3.3 Prohibited Shortcuts

- Do not call a normative requirement “link-only.”
- Do not edit an old ledger decision in place.
- Do not treat local tests as proof of remote branch protection or merge.
- Do not reuse the grounding plan's review of its own hunks as the review of
  this pointer hunk; each hunk is checked against its own gate.

## 4. Processes Activated

| Process | Owner | Trigger | Inputs | Outputs | Failure destination | Change |
| --- | --- | --- | --- | --- | --- | --- |
| Informative-boundary classification | Tier 1+ independent review role | P1/P2 close and the 4.0.0 candidate exists | pointer hunk and standard policy | verdict that the hunk is informative and adds no obligation | repository owner | `MODIFIED` |
| Protected-path review | eligible independent reviewer under verified repository controls | exact candidate revision ready | candidate diff, pointer hunk, P1/P2 evidence | SHA-bound verdict | remediation or `BLOCKED` when no eligible approver exists | `MODIFIED` |
| Ledger append | Platform Architecture | candidate merged | verdict and classification | immutable decision row | correction by successor row | `NEW` |

## 5. Invariants

1. The standalone document remains subordinate to the standard.
2. The pointer neither duplicates nor alters the exact maturity definitions.
3. The pointer hunk adds no normative effect; the 4.0.0 version change is
   justified solely by the grounding plan's own hunks.
4. The ledger is append-only and identifies the exact reviewed revision.
5. No author approves their own substantive protected-path change.
6. The pointer is informative only and cannot satisfy or alter an Exit Gate.

## 6. Deliverables

D3-D4. The full rows are in the parent deliverables register.

## 7. Capability Maturity

- **Specified:** present in the architecture.
- **Coded:** substantive source exists.
- **Declared:** GitOps manifests exist and are reachable from a parent application.
- **Reconciled:** an Argo CD `Application` exists in the target cluster.
- **Running:** desired workloads are available and Services have ready EndpointSlices.
- **Verified:** the unit-specific functional and failure tests pass with retained evidence.

### 7.1 Specified

P1 method, P2 validation, pointer semantics, and ledger decision are fixed to
reviewed revisions.

### 7.2 Coded

For this documentation capability, substantive repository text exists in all
planned locations.

### 7.3 Declared

Not applicable: no GitOps manifest.

### 7.4 Reconciled

Not applicable: no Argo CD application.

### 7.5 Running

Not applicable: no workload.

### 7.6 Verified

Independent review proves the exact protected-path revision satisfies P1-P3
without changing lifecycle or maturity semantics. `Verified` here is a static
governance proof only (the pointer resolves, its wording is non-normative, it
is the frozen text, and an eligible approval binds the exact SHA); it asserts
nothing about runtime behavior or the method's operational value, which
remains open until first real-unit use.

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required state | Effective maturity | Evidence |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- | --- | --- |
| Adopted capability specification method | Yes | No | N/A | N/A | N/A | No | `Verified` | `Specified` | D1-D4 and EG1-EG5 evidence |

## 8. Technical Detail

### 8.1 Architecture and Ownership

The standard owns the lifecycle and maturity model. The method supplies optional
detailed capability-inventory expansion guidance. The ledger owns the
informative-publication decision.

### 8.2 State and Data Model

The pointer uses a repository-relative path. The decision row records date,
rationale, disposition, authority, reviewed revision, and version impact.

### 8.3 API and Event Contracts

Not applicable.

### 8.4 Transactions, Idempotency, and Ordering

P3 follows P2. A rerun must not append duplicate publication decisions; a later
change appends a successor decision.

### 8.5 Runtime and Capacity Model

Not applicable.

### 8.6 Immutable, Idempotent, and Repeatable Delivery

The reviewed commit and evidence hashes are pinned. Link and semantic checks
run from a clean checkout. Ledger correction uses a successor row.

### 8.7 Agent-Team Loop Charter

Not applicable: the optional profile is not used. Independent protected-path
review remains mandatory. Method and semantic review require Tier 1 or higher.
Repository approval must also satisfy the live CODEOWNERS and branch-protection
rules verified for the candidate revision. If no eligible approver exists, P3
is `BLOCKED`; Tier 0 self-review and an ineligible approval cannot substitute.
Contingency when no eligible approver exists in practice: the repository owner
may either (a) appoint an external reviewer meeting the tier requirement and
record the appointment in the ledger, or (b) record a decision deferring P3
indefinitely, leaving the P2-validated method usable as unreferenced
documentation. Option (b) in no way closes P3 or weakens EG4/EG5; it stops the
queue rather than bending the review rule.

## 9. Failure Model

| Failure | Durable state | Caller result | Retry/recovery owner | Reconciliation | Alert threshold |
| --- | --- | --- | --- | --- | --- |
| The grounding plan's deliverable 1 is rejected, withdrawn, or not approved | P3 blocked | no edit/merge | repository owner | wait, or record a new decision to publish the pointer alone as its own reviewed revision (version set by the standard's change rule; its pull request bumps the pin) | any occurrence |
| Pointer hunk adds an obligation | rejected candidate | EG4 fails | Platform Architecture | reword the hunk as informative; never use it to justify a version change | any occurrence |
| Candidate changes after the pointer review (rebase, squash or new commit touching the standard) | stale verdict | EG4 blocked | reviewer | repeat the hunk review on the new SHA | any byte change to the standard |
| Reviewer is not independent or eligible | invalid verdict | EG4/EG5 blocked | repository owner | assign eligible reviewer | any occurrence |
| Method is removed while pointer remains | broken governance reference | EG4 fails/reopen | Platform Architecture | restore method or revert pointer | any broken link |

## 10. Observability and SLOs

Governance-only change; no runtime telemetry. The checks below are executed
once, from a clean checkout, as part of EG4/EG5 review rather than
continuously.

| Check | Target | Enforcement point |
| --- | --- | --- |
| Reference integrity (link resolves) | 100% | clean-checkout link check in EG4 |
| Semantic boundary (zero lifecycle/maturity redefinitions) | zero | independent diff review in EG4 |
| Review validity (eligible independent verdict on exact SHA) | exactly one | GitHub/review evidence; merge is blocked without it |

## 11. Security and Privacy

- Protected-path and CODEOWNER controls are verified rather than assumed.
- No secrets or production data enter evidence.
- No runtime authentication, tenant, network, or data controls change.
- Reviewer independence and evidence custody are recorded.

## 12. Migration and Compatibility

- Current-to-target transition: the validated optional method becomes
  informatively referenced guidance and remains non-normative.
- Database evolution: not applicable.
- Mixed-version behavior: historical plans remain under their governing
  revisions; no historical evidence is reformatted.
- API/event compatibility: not applicable.
- Backfill and reconciliation: existing plans are not automatically backfilled.
- Cutover and point of no return: merge of the reviewed 4.0.0 candidate. The
  pointer is informative while 4.0.0 awaits activation and remains informative
  after it; reversible by a reviewed successor change.

## 13. Exit Gates

| ID | Assertion | D/invariant | Maturity transition | Method/command | Proof class | Pass threshold | Evidence | Validity/revalidation triggers | Result |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| EG4 | The exact 4.0.0 candidate revision first establishes the pointer hunk (`Coded`), then verifies that it resolves, is informative, equals the frozen pointer text, is the only change attributable to this phase, carries no normative effect, and has eligible independent approval; the method's dependent standard sections are re-compared at the candidate and P1/P2 review repeated where their meaning changed | D3/INV1-INV6 | Specified to Coded to Verified | clean-checkout link check; mechanical hunk isolation (the standard's diff from the candidate base minus the grounding plan's declared hunks equals the frozen pointer text, and its SHA-256 matches); normative-language check; semantic-section re-comparison; GitHub protection/reviewer verification or the scoped exception | static | all checks pass; one eligible independent SHA-bound approval; zero unresolved findings; zero bytes attributed to this phase outside the pointer hunk; zero gate or closure dependency on the method | `docs/reviews/capability-specification-method-p3-review.md` | candidate SHA, standard, method, protection, or reviewer eligibility changes | `PENDING` |
| EG5 | The append-only ledger text is first created (`Coded`), then verified to record informative publication, classification, authority, and exact revision without rewriting history | D4/INV4/INV6 | Specified to Coded to Verified | ledger diff and semantic review | static | one complete new decision; zero modified historical decisions; no mandatory-adoption claim | `docs/reviews/capability-specification-method-p3-review.md` | ledger or candidate SHA changes | `PENDING` |

## 14. Rollback

### 14.1 Triggers and Authority

The repository owner authorizes rollback after a broken reference, material
method defect, incorrect version classification, or invalid review.

### 14.2 Application and GitOps Reversal

Revert the pointer hunk through a reviewed successor change to the standard,
whose version is set by the standard's change rule for the actual effect,
with the pin bump that change requires in the same pull request. There is no
GitOps action.

### 14.3 Database and Data Handling

Not applicable.

### 14.4 Event, Workflow, and Object Handling

Append a superseding ledger decision; never delete or rewrite the adoption
record. Remove the standalone method only after all references are removed.

### 14.5 Rollback Verification

From a clean checkout, confirm no live reference points to the removed method,
the standard version/status is internally consistent, and the successor ledger
decision links the reverted revision.

## 15. Residual Risks and Deferred Work

| Risk/work | Severity | Temporary control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |
| Orphan-function enforcement remains manual | Medium | review every traceability table for unowned/untraced functions | Platform Architecture | after the method is used on one real unit | separately planned linter |
| Remote protection state can drift after review | Medium | bind verdict to candidate SHA and revalidate before merge | Repository owner | merge | P3 |
| Coupling to the grounding plan delays publication of the pointer | Medium | owner may decouple by a recorded decision (own reviewed revision; version per the standard's change rule; that pull request bumps the pin) | Repository owner | before P3 builds | P3 |

The orphan-function linter is deliberately deferred. It becomes eligible for a
new plan only after one real unit uses the informatively published method and its review records
stable, machine-checkable orphan criteria. That future plan must define parser
scope, false-positive handling, fixtures, CI integration, and rollback; this
plan authorizes none of those changes.

Normative adoption is also deferred. After one real unit uses the informative
method, a separate plan must evaluate the trial evidence, usability, consistency,
and residual ambiguity; classify the standard change; define its version impact;
and obtain independent protected-path approval.

## 16. Evidence Manifest

| Evidence | D/EG | Plan revision | Proof class | Tested commit | Image digest | Target identity | UTC window | Captured by | Commands | SHA-256/immutable ID | Retention | Result | Limitations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `docs/reviews/capability-specification-method-p3-pointer-freeze.md` | D3/EG4 | 1.3.0 | static | pending | N/A | `main` before the candidate | pending | Platform Architecture, checked by the EG4 reviewer | exact pointer text and its SHA-256; fixed reconstruction command | pending | repository lifetime | `PENDING` | guarantees the pointer bytes only |
| `docs/reviews/capability-specification-method-p1-review-4.0.0.md` | D1-D2/EG1-EG3 (repeat) | 1.3.0 | static | pending | N/A | the 4.0.0 candidate | pending | Tier 1+ independent reviewer | semantic-section re-comparison; repeated checklist and fixture | pending | repository lifetime | `PENDING` | required only where the candidate changed a dependent section's meaning |
| `docs/reviews/capability-specification-method-p3-review.md` | D3-D4/EG4-EG5 | 1.3.0 | static | pending | N/A | protected default branch and candidate revision | pending | eligible independent reviewer, Tier 1+ and repository-eligible | exact link, normative-language, version-policy, ledger-diff, and repository-control invocations retained in evidence | pending | repository lifetime | `PENDING` | static governance proof; no runtime or normative-adoption claim |

### Closure Readiness and Verdict Reference

- Mandatory Exit Gates: EG4-EG5 pending.
- Required capability maturity: not met.
- Rollback viability: specified, not yet exercised.
- Residual-risk authorization: pending.
- Evidence Manifest: incomplete.
- Readiness: `OPEN`.
- Closure record: `Not yet created`.
- Closure verdict/UTC/approver: not established.

---

# Appendix A — Reference Decomposition of the Eight Method Steps (non-normative)

Shared reference shape for drafters and EG1 reviewers. An alternate
decomposition is permitted when it covers every element below and records its
divergence in the method document (P1 §3.1).

| Step | Name | Inputs | Outputs | Pass/fail check (shape) |
| --- | --- | --- | --- | --- |
| 1 | Fix capability inventory and source pins | capability inventory; source documents with hashes | pinned source register | every inventory entry has an identified, content-addressed source |
| 2 | Enumerate features | source register | feature list with stable IDs | every source need maps to at least one feature; no orphan feature |
| 3 | Enumerate functions per feature | feature list | function list (API, event, job, reconciliation, UI, transformation) | check passes even when zero API operations exist |
| 4 | Assign exactly one accountable unit owner per function | function list; unit registry | owner assignments | ownerless or multi-owner function fails (`OWNER_REQUIRED`) |
| 5 | Specify contracts | owned functions | contract entries per function (incl. transaction, idempotency, ordering, recovery) | contract type valid; required fields present for that type |
| 6 | Record dependencies | owned functions | dependency edges | dependencies do not introduce a second accountable owner |
| 7 | Build traceability rows | all of the above; tests; D/EG targets | one trace row per function | every field assigned or explicitly open |
| 8 | Reconcile and freeze | trace table | frozen trace table with revision ID | rerun on unchanged inputs reproduces IDs and mappings, or each difference records a reasoned explanation |
