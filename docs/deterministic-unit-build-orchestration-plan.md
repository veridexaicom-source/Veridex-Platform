# Phase UO-1 — Deterministic Unit-Build Orchestration

## Document Control

| Field | Value |
| --- | --- |
| Status | `DRAFT` |
| Plan ID | `UNIT-ORCHESTRATION-PLAN` |
| Plan revision | `0.1.3` |
| Standard version | `VERIDEX-PLAN-STANDARD` 3.0.0 (`ACTIVE`; ledger `O47`) |
| Owner | Platform Engineering |
| Approver | `Pending` |
| Created | 2026-10-16 |
| Last revised | 2026-10-16 |
| Target | Repository-local, harness-neutral orchestration; no live runtime target |
| Governing decisions | `AGENTS.md`; `docs/plan-and-phase-standard.md`; `docs/build-workflow.md`; `docs/evidence/gate-ledger.md` (`O47`, `O48`, `O53`) |
| Parent plan/register | `None`; this is the parent capability plan and creates unit packets just in time |
| Supersedes | `None` |

Planning role: this plan specifies one capability. It does not implement,
approve, merge, deploy, activate, or close it.

Revision history: `0.1.3` (2026-10-16) addresses final-review findings against
`0.1.2`: proposal events bind a deterministic content digest and accepted
parent/global-head ID instead of their self-referential final Git SHA; external
CI/handoff evidence binds the observed candidate SHA, and only a post-merge
successor record may cite the merged SHA. Because no enforceable merge-time
freshness/CAS boundary is `VERIFIED`, this plan now closes only a dry-run
orchestrator: global-index and lease transitions are simulations and grant no
active authority. Active orchestration is deferred to a separately approved,
owner-authorized successor with an enforceable guard, live verification, and
rollback. Section 15 separates pre-EG8 blockers from closure residuals and
permits no indefinite or unauthorized residual at closure. `0.1.2` (2026-10-16) addresses independent-review finding
F7: accepting a run-manifest/global-index/lease update is now a serialized
Integrator-to-owner handoff bound to the then-current accepted default-branch
global head and exact candidate SHA. A changed head makes the handoff stale;
the Integrator rebases and reruns full combined validation before a new handoff.
An earlier green pull-request check is explicitly not acceptance. Protected
tests cover two candidates from one head, both merge orders, same-resource
collision, and stale competing-candidate rejection. No repository-setting
change is required or assumed. `0.1.1` (2026-10-16) addressed independent-review findings
against `0.1.0`: EG8 now establishes closure readiness and the separate closure
record follows it; D1 may specify the DG-2 dependency while D2 remains blocked
until the cumulative DG-2 EG5-EG8 rollout has current PASS evidence; and accepted runs now inherit DG-2's
default-branch manifest/root and full-baseline comparison, extended with a
packet/change lineage and global immutable lease/count index so a new or
re-rooted run cannot discard history or reset caps. The independent review is
not yet retained as a separate repository evidence artifact; this revision
therefore remains `DRAFT` and requires fresh exact-revision review.

Material claim labels:

- **DOCUMENTED:** `docs/plan-and-phase-standard.md` defines deterministic
  orchestration, immutable per-event files, roles, leases, stop codes,
  exact-SHA and packet-hash binding, and derived summaries; its Document
  Control and ledger row `O47` say version 3.0.0 is active. This is governing
  documentation, not independent verification of implementation.
- **DOCUMENTED:** `docs/build-workflow.md` names itself as the repository entry
  point for building exactly one approved phase or unit and describes harness
  files as thin adapters.
- **VERIFIED (repository source/config inspection at
  `8a08e61d5158ac3d58f0436f416d827e9f751236`, 2026-10-16):** the Codex,
  Claude Code, Kilo Code, and KiloCode adapter source files defer to the same
  standard/workflow; `scripts/check-build-phase-adapters.py`, its tests, and
  `.github/workflows/ci.yml` contain enforcement for those adapters. This
  inspection does not prove a current CI run or live repository settings.
- **DOCUMENTED:** approved `docs/context7-doc-grounding-plan.md` D5-D8/EG5-EG8
  assign the predecessor rollout: historical offline replay, one
  manual Builder, two manual Builders with collision/cross-harness proof, and
  the first deterministic Orchestrator dry run. Those gates are pending in that
  plan. This plan depends on and generalizes from that cumulative rollout; it
  neither supersedes nor weakens any predecessor gate.
- **VERIFIED (same source/config inspection):** the checked-in CI plan route
  invokes the plan linters and adapter validator for classified changes. A
  repository search found no general unit-build orchestrator implementation in
  the inspected paths. This does not prove CI or runtime behavior.
- **UNKNOWN:** live branch-protection and reviewer-eligibility state. It must be
  reverified through an authorized standing GitHub read before any gate relies
  on it.

## 1. Objective

Provide a deterministic, harness-neutral dry-run workflow that evaluates
exactly one approved, dependency-eligible unit packet and its immutable history;
simulates assignments, leases, stops, packet/revision checks, evidence
summaries, and maturity views without judgment; and produces the same derived
state for identical inputs. It grants no active assignment or lease and stops
before merge, deployment, closure, credentials, secrets, live mutation, or
tenant-data access. Active orchestration requires a successor capability with a
`VERIFIED` enforceable merge-time freshness/CAS boundary.

## 2. Preconditions and Dependencies

- `docs/plan-and-phase-standard.md` remains the authoritative lifecycle,
  maturity, evidence, role, and stop-rule source.
- `docs/build-workflow.md` remains the single repository-owned build entry
  point; this capability automates deterministic bookkeeping around it and does
  not create a competing lifecycle.
- D1 may specify and review the predecessor boundary while
  `DOC-GROUNDING-PLAN` D5-D8/EG5-EG8 are pending. D2 and every implementation
  deliverable remain blocked until EG5-EG8 each have current PASS evidence. The
  predecessor's immutable event contract and rollout evidence are consumed as
  fixed inputs. Any shared schema, validator, workflow, harness, routing,
  leases, fixture, packet, pilot, or Orchestrator change triggers the affected
  predecessor gate's own revalidation rule and blocks this plan until every
  affected gate, including its cumulative prerequisites, passes again.
- A unit is eligible only when it has exactly one resolving register row, an
  approved complete sixteen-section packet, satisfied dependencies, a frozen
  packet revision/hash, cumulative D/EG identifiers, required model routes,
  protected gate-test ownership, and no unresolved blocking stop.
- The repository owner must approve this exact plan revision after independent
  Tier 2 and security reviews before a Builder starts D1.
- Each implementation unit is expanded only when it is the next eligible work.
  Its positive-integer register row and complete packet are created then, not
  speculatively in this parent plan.
- No plan text supplies authorization for a credentialed read, tenant-data
  read, live/shared mutation, push subject to `AGENTS.md` Section 12, merge,
  deployment, destructive test, exception, or closure.

## 3. Scope

### 3.1 In Scope

- A versioned input contract for one unit, its approved packet revision and
  hash, candidate SHA, dependency state, role assignments, leases, attempts,
  findings, authorizations-as-opaque-references, and evidence links.
- A protected-default-branch run manifest/root for each accepted run, full
  comparison with the accepted merge-base baseline, and a repository-wide
  immutable index of packet/change lineage, cumulative counts, accepted run
  heads, and cross-run lease claims/releases.
- Proposal records binding a deterministic content digest and accepted
  parent/global-head ID; external CI/handoff evidence binding the observed exact
  candidate SHA; and post-merge successor import/acceptance records that may
  cite the merged SHA without self-reference.
- Dry-run competing-candidate simulation for both merge orders, including
  rejection when an enforceable merge-time freshness guard is absent.
- One immutable, hash-linked file per event and deterministic validation of
  sequence, provenance, repository-confined paths, role permissions, hashes,
  and schema version.
- A pure orchestration state reducer for eligibility, assignment, retry,
  iteration counts, stop codes, stale-review detection, and dependency order.
- Derived `run-summary` and `maturity` views that carry no authority and are
  reproducible from the event stream.
- Role handoffs among Planner, Builder, Verifier, Integrator, Tier 2 Reviewer,
  Security Reviewer, and owner decision points, with independence checks.
- Thin harness adapters and a CI validation entry point that call the same
  repository-owned engine without copying policy.
- Static, unit, integration, adversarial, replay, rollback, and evidence tests
  using synthetic public fixtures only.

### 3.2 Out of Scope

- Implementation during this planning change.
- Automatic merge, deployment, GitOps reconciliation, live verification,
  maturity advancement, residual-risk acceptance, or closure.
- Credentials, secrets, Kubernetes access, external model credentials,
  break-glass identity, tenant rows, tenant objects, or tenant logs.
- Direct writes to a cluster, host, cloud service, repository settings,
  protected branch, pull request, or other shared system.
- Active global-index acceptance, active assignment or lease issuance, and any
  claim that a manual handoff or green PR check supplies merge-time CAS.
- Implementation or authorization of a merge queue, ruleset, GitHub App,
  required merge-time workflow, or equivalent freshness guard; those belong to
  a separately approved successor plan.
- Replacing or weakening `DOC-GROUNDING-PLAN` D5-D8/EG5-EG8, the canonical standard,
  `docs/build-workflow.md`, CODEOWNERS, branch protection, or protected tests.
- Pre-creating every future unit packet or selecting more than one unit per run.
- Judging finding severity, changing approved D/EG semantics, deciding
  authorization validity, approving work, or inferring live maturity.

### 3.3 Prohibited Shortcuts

- Treating a PR, green CI, chat statement, generated summary, or repository
  file as owner authorization or a closure record.
- Using timestamps, directory order, locale, network responses, mutable tags,
  absolute workstation paths, or harness-specific chat state as reducer input.
- Editing, replacing, renumbering, or deleting an accepted event; corrections
  append a successor event.
- Accepting two active leases for one deliverable or mutable resource, reusing
  `(run_id, deliverable_id, attempt)`, or continuing after a collision.
- Allowing adapters to embed policy, bypass the validator, or differ in output
  for identical canonical inputs.
- Letting the Orchestrator write implementation, protected tests, approvals,
  findings, closure verdicts, or evidence supplied by another role.

## 4. Processes Activated

| Process | Owner | Trigger | Inputs | Outputs | Failure destination | Change |
| --- | --- | --- | --- | --- | --- | --- |
| ORCH-SELECT | Orchestrator | One unit identifier is submitted | parent register, approved packet, immutable events | eligible unit or stop event | `BLOCKED_DEPENDENCY`, `CHANGE_REQUEST`, or `STALE_REVIEW` | `NEW` |
| ORCH-ASSIGN | Orchestrator | Selected deliverable is eligible and unleased | role matrix, routing, paths/resources, attempts | idempotent assignment and lease event | `BLOCKED_ISOLATION`, `BLOCKED_ROUTING`, or `AUTHORIZATION_REQUIRED` | `NEW` |
| ORCH-REDUCE | Orchestrator | A valid successor event is imported | validated event chain | deterministic state and stop code | reject event; retain prior valid state | `NEW` |
| ORCH-HANDOFF | Role owner and Integrator | Assigned role completes or stops | exact packet hash, input/output SHA, evidence links | immutable handoff event | `UNCONFIRMED`, `BLOCKED_FINDINGS`, or applicable stop | `NEW` |
| ORCH-SIMULATE-ACCEPT | Orchestrator and Integrator | A validated proposal is ready for dry-run acceptance simulation | proposal content digest, accepted parent/global-head ID, external exact-candidate-SHA evidence, competing candidates | deterministic simulated verdict only; never an active lease/index transition | `AUTHORIZATION_REQUIRED` when merge-time guard is absent; active use deferred | `NEW` |
| ORCH-DERIVE | Orchestrator | Valid chain changes | complete valid event stream | replaceable summary and maturity views | reject generation; keep last valid derived view | `NEW` |
| ORCH-ADAPT | Harness adapter | Harness invokes one unit | unit ID and canonical repository paths | canonical engine result | fail closed; no fallback policy | `NEW` |

## 5. Invariants

1. One run targets exactly one positive-integer unit and one approved packet
   revision; a range, implicit set, or ambiguous identifier is rejected.
2. The standard, governing plan, approved unit packet, binding ledger decisions,
   protected tests, Evidence Manifest, and closure record retain authority;
   orchestration events and views cannot override them.
3. The event stream is append-only, hash-linked, strictly sequenced, schema
   versioned, repository-confined, and bound to the packet hash and relevant
   input/output revisions. A proposal event contains its deterministic content
   digest and accepted parent/global-head ID, never the unknowable final SHA of
   its own commit. External CI/handoff evidence records the observed exact
   candidate SHA. Only a successor acceptance/import record created after merge
   may cite the merged SHA. A history becomes an accepted evidence baseline
   only when its run manifest/root and global-index record are merged to the
   protected default branch; validation
   compares the complete run and global index with their accepted merge-base
   baselines, so deletion, truncation, replacement, fork, or re-rooting fails.
4. Identical canonical inputs and event bytes produce byte-identical semantic
   state and canonical derived views without network, credentials, chat, or
   workstation-only state.
5. Dry-run assignment identity is `(run_id, deliverable_id, attempt)` and is
   idempotent. Simulated leases detect conflicts across all retained runs but
   grant no active authority. Until a successor verifies an enforceable
   merge-time freshness/CAS guard, no manifest, index event, handoff, merge, or
   green check produced by this plan creates an active lease or assignment.
6. The Orchestrator applies declared rules only. It never judges materiality,
   severity, correctness, approval, authorization sufficiency, maturity, or
   closure.
7. Any packet-byte or candidate-byte change makes affected review/evidence
   stale and prevents approval of that candidate until revalidation.
8. Iteration histories and caps are cumulative for the immutable
   `(packet_id, packet_revision_lineage, change_lineage_id)` recorded in the
   global index and do not reset with a new run, reviewer, session, harness,
   candidate SHA, or fix. Only an owner-approved split/redesign recorded as the
   standard requires closes the old lineage and creates a new one linked to it.
9. Role separation is enforced: no reviewer approves its own substantive
   change; Builders cannot change approved gates or protected gate tests;
   Verifiers do not fix implementation; Integrators make no silent semantic
   change.
10. Missing, malformed, duplicated, reordered, forged, unknown-major,
    path-escaping, or permission-escalating input fails closed and leaves the
    last valid state unchanged.
11. Events and fixtures contain no secret, credential, production tenant data,
    or executable instruction capable of widening authority.
12. Generated summaries are disposable views. Deleting and regenerating them
    does not alter authoritative history or maturity.
13. Live actions, credential use, merge, residual-risk acceptance, and closure
    always stop for the repository's separate current-session authorization or
    accountable-owner decision; an event records an external decision but
    never manufactures one.
14. `DOC-GROUNDING-PLAN` D5-D8/EG5-EG8 remain independently binding. Reuse
    transfers no maturity or PASS result. A shared-surface change revalidates
    every affected predecessor gate and its cumulative prerequisites.
15. Dry-run acceptance simulation binds proposal content digest, accepted
    parent/global-head ID, and external evidence of the observed candidate SHA.
    Identity substitution, self-referential candidate-SHA fields, or a changed
    head fails. Both competing merge orders are simulated. In the absence of a
    `VERIFIED` enforceable merge-time freshness/CAS guard, the active verdict is
    always `AUTHORIZATION_REQUIRED`; manual handoff and earlier green CI cannot
    activate a global index or lease. No branch-setting change is inferred.

## 6. Deliverables

| ID | Outcome | Type | Owner | Repository path | Depends on | Risk tier | Model class | Gate-test owner | Tests | Maturity transition | Exit Gate | Evidence | Rollback | Closure condition |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| D1 | One reviewed contract fixes scope, authority, state transitions, event types, role permissions, canonicalization, failure semantics, and the non-superseding dependency on `DOC-GROUNDING-PLAN` D5-D8/EG5-EG8 | architecture + contract | Platform Engineering | `docs/architecture/unit-build-orchestration.md`; just-in-time Unit 1 packet | approved plan; predecessor PASS may remain pending for specification only | A | L | Independent Test Designer, Tier 2 reviewer, security reviewer | traceability, ambiguity, authority-escalation, incompatible-contract, and changed-predecessor-gate mutations | Specified | EG1 | exact-revision review; `static` | revert contract before dependents; retain reviews | EG1 passes |
| D2 | Strict schemas and an offline validator accept only immutable, provenance-complete, repository-confined run chains plus their protected-default-branch manifests/roots and simulated global lineage/count/lease index; proposal content digest and parent-head identity are separated from external candidate-SHA and post-merge successor evidence; every integrity/authority mutation is rejected | schema + validator + protected tests | Platform Engineering | `schemas/build-orchestration/`; `scripts/validate-build-orchestration.py`; `tests/test_validate_build_orchestration.py`; just-in-time Unit 2 packet | D1; current DG-2 EG5-EG8 PASS | A | L | Independent Gate-Test Implementer | valid chain; self-referential final-SHA field; identity substitution; candidate evidence mismatch; unknown major; duplicate/reorder/rewrite/truncate/re-root/fork; default-branch full-baseline mismatch; forged role/approval; new-run cap reset; cross-run simulated lease collision; hash/path/canonicalization/parser edge cases; malicious payload; validator mutation | Coded | EG2 | commands and mutation log; `unit` | remove requirement, retain pinned historical validator/schema, manifests/index, and evidence | EG2 passes |
| D3 | A pure reducer deterministically computes one-unit eligibility, simulated assignments/leases, lineage-wide attempts/caps, stops, and stale state without write or decision authority | code + protected tests | Platform Engineering | `tools/unit-build-orchestrator/`; `tests/unit-build-orchestrator/`; just-in-time Unit 3 packet | D2 | A | L | Independent Gate-Test Implementer | deterministic replay; dependency graph; duplicate assignment; same-run and cross-run simulated lease collision; cap/oscillation and new-run reset; forked lineage; stale packet/revision; role escalation; authorization stops; randomized event order rejection | Coded | EG3 | test outputs, fixtures, hashes; `unit` | disable entry point; retain event history, global index, and pinned reducer | EG3 passes |
| D4 | Derived run and maturity views are reproducible, non-authoritative, complete about limitations, and cannot overstate the six states | generator + protected tests | Platform Engineering | `tools/unit-build-orchestrator/`; `tests/unit-build-orchestrator/`; just-in-time Unit 4 packet | D3 | A | L | Independent Gate-Test Implementer | golden replay; regenerate/delete; false Reconciled/Running/Verified; N/A misuse; omitted failure; evidence invalidation | Coded to Verified | EG4 | canonical output comparisons; `unit` | stop generation; reconstruct from retained events | EG4 passes |
| D5 | CI and thin Codex, Claude, Kilo, and KiloCode adapters invoke the same dry-run engine; proposal digest/parent-head and external exact-candidate-SHA evidence are verified without self-reference; classification, pins, ownership, stale-candidate, absent-guard, and bypass tests fail closed without granting write credentials or treating green PR CI/manual handoff as active acceptance | CI + adapters + validator pins | Platform Engineering | `.github/workflows/ci.yml`; `.github/scripts/classify-ci-changes.sh`; `.github/CODEOWNERS`; existing build-phase adapters and checker; just-in-time Unit 5 packet | D2-D4 | A | L | Independent Gate-Test Implementer, Tier 2 reviewer, security reviewer | clean baseline; self-reference and identity substitution; move/delete/case/Unicode/symlink/classifier/pin/shadow-adapter/permissions bypass; cross-harness conformance; two candidates from one head in both simulated merge orders; same-resource collision; changed-head staleness; absent enforceable guard forces `AUTHORIZATION_REQUIRED` | Coded to Verified | EG5 | exact-SHA external CI/handoff evidence and review; `unit` | disable dry-run entry points; retain evidence baseline; revert adapters/CI/pins together after engine is optional | EG5 passes |
| D6 | Historical DG-2 EG5-EG8 rollout artifacts and synthetic streams replay deterministically without rewriting history or transferring maturity/approval | replay evidence | Independent Verifier | `docs/evidence/unit-build-orchestration/historical-replay/`; just-in-time Unit 6 packet | D5; current DG-2 EG5-EG8 | A | L | Independent Verifier and security reviewer | offline replay; old schema/verifier pin; source unavailable; tampered import; predecessor gate invalidation matrix; truncation/re-root/fork; new-run cap reset; cross-run lease collision | Coded to Verified | EG6 | immutable replay and limitations; `unit` | retain evidence; keep orchestrator inactive | EG6 passes |
| D7 | One synthetic eligible unit traverses selection, simulated assignments, Builder/Verifier/reviewer handoffs, finding loop, integration proposal, absent-guard authorization stop, rollback, and evidence summary without chat-only or live state | isolated pilot evidence | Builder, Verifier, Integrator, reviewers | `docs/evidence/build-runs/<unit-orchestration-pilot-run-id>/`; just-in-time Unit 7 packet | D6 | A | L | Independent Verifier, Tier 2 reviewer, security reviewer | happy, negative, retry, timeout, duplicate, partial failure, restart, rollback, proposal digest/candidate evidence substitution, both competing merge orders, same-resource collision, missing freshness guard, forged authority, protected-test weakening | Verified | EG7 | immutable pilot chain and reviews; `isolated_runtime` | retain run; disable entry points; no live state to undo | EG7 passes |
| D8 | The complete dry-run capability reaches closure readiness with all gates, IIR proof, rollback exercise, Evidence Manifest, dated/authorized residual handling, and limitations bound to one exact revision; it enables no active index/lease, automatic merge, deploy, closure, or live access | acceptance + closure-readiness evidence | Independent Verifier and reviewers | `docs/evidence/unit-build-orchestration/acceptance/` | D1-D7 | A | L | Tier 2 reviewer at independence tier 2 or higher plus independent security specialist | full adversarial review, exact-SHA external evidence audit, clean-checkout replay, rollback exercise, permission inspection, residual authorization/expiry audit | Verified to closure readiness | EG8 | exact-SHA manifest and reviews; `isolated_runtime` | disable optional invocation; retain immutable history and later closure/reopen records | EG8 passes and records `READY_FOR_CLOSURE` for dry-run scope only; afterward an accountable owner may approve a separate append-only closure record |

## 7. Capability Maturity

Every material capability is evaluated against all six cumulative states:

- **Specified:** present in the architecture.
- **Coded:** substantive source exists.
- **Declared:** GitOps manifests exist and are reachable from a parent application.
- **Reconciled:** an Argo CD `Application` exists in the target cluster.
- **Running:** desired workloads are available and Services have ready EndpointSlices.
- **Verified:** the unit-specific functional and failure tests pass with retained evidence.

### 7.1 Specified

This plan specifies the capability boundary, dependencies, deliverables,
invariants, failure behavior, security limits, evidence, rollback, and gates.
It does not establish that a separately reviewed architecture contract exists.

### 7.2 Coded

No implementation is claimed. Substantive schemas, validator, reducer,
generator, adapters, and protected tests belong to D2-D5.

### 7.3 Declared

`N/A` for every capability: this is repository-local tooling and has no GitOps
manifest or parent Argo CD application. The alternative is clean-checkout CI
and isolated local execution proved by EG2-EG8.

### 7.4 Reconciled

`N/A` for every capability because no Kubernetes target exists. CI execution
does not become Argo CD reconciliation evidence.

### 7.5 Running

`N/A` for every capability because there are no workloads, Services, or
EndpointSlices. An isolated process invocation is evaluated only under the
applicable `unit` or `isolated_runtime` gate.

### 7.6 Verified

Verification requires retained, revision-bound evidence for all applicable
functional, failure, adversarial, replay, permission, and rollback tests plus
the required independent reviews. No such evidence exists yet for this plan.

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required state | Effective maturity | Evidence |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- | --- | --- |
| Orchestration contract and authority boundary | No | No | N/A | N/A | N/A | No | `Verified` | `Not started` | EG1/EG8 pending |
| Immutable event schema and validator | No | No | N/A | N/A | N/A | No | `Verified` | `Not started` | EG2/EG8 pending |
| Deterministic eligibility/assignment/stop reducer | No | No | N/A | N/A | N/A | No | `Verified` | `Not started` | EG3/EG6-EG8 pending |
| Evidence and maturity derived views | No | No | N/A | N/A | N/A | No | `Verified` | `Not started` | EG4/EG7-EG8 pending |
| Thin adapters and CI enforcement | No | No | N/A | N/A | N/A | No | `Verified` | `Not started` | EG5/EG8 pending |
| One-unit isolated execution | No | No | N/A | N/A | N/A | No | `Verified` | `Not started` | EG7/EG8 pending |

## 8. Technical Detail

### 8.1 Architecture and Ownership

The approved packet and canonical repository policy are inputs. A strict
validator admits events. A pure reducer computes state. A view generator emits
replaceable summaries. Thin adapters pass the one unit ID and canonical paths.
The Orchestrator owns only deterministic assignment and stop events; role
owners supply judgments and evidence. The Integrator imports exact event bytes.
The owner retains authorization, merge, exception, residual-risk, activation,
and closure authority.

The Integrator may prepare, rebase, and validate a dry-run proposal against the
current accepted evidence-baseline head. The proposal event binds its own
canonical content digest and parent/global-head ID. CI and handoff evidence,
stored outside that proposal commit, bind the exact observed candidate SHA. If
merged, a later successor import/acceptance record may cite the merged SHA. No
artifact in this plan activates the proposed global index or lease. A successor
must add and verify an enforceable merge-time freshness/CAS boundary before
active use.

`DOC-GROUNDING-PLAN` D5-D8/EG5-EG8 are the cumulative predecessor rollout:
historical dry run, manual one-Builder pilot, manual two-Builder/isolation and
cross-harness pilot, then deterministic Orchestrator dry run. This plan
generalizes that behavior into a reusable exactly-one-unit workflow after all
four gates pass. It supersedes none of them. Shared implementation may be
reused only with traceability to both plans and revalidation of every affected
predecessor gate under its own triggers; no predecessor maturity transfers.

### 8.2 State and Data Model

Each run has a repository-relative run directory containing one immutable file
per event and a `run-manifest` binding the event-root digest, packet hash, base
revision, `(packet_id, packet_revision_lineage, change_lineage_id)`, predecessor
run head, cumulative counts at start, and import identity. Required event fields
include schema version, plan and packet identity and revision, packet hash, run
ID, monotonic sequence ID, event type, role, unit, D/EG, attempt, input/output
revision references that are already knowable at event creation, prior-event
hash, UTC timestamp supplied as evidence rather than ordering
authority, status, evidence links, and importer identity when imported.

A repository-wide simulated index is itself an append-only event chain under a
fixed governance path. Each index event binds its prior index digest and one
accepted run manifest/root, lineage predecessor, cumulative builder/review
counts, and simulated resource/deliverable lease claim or release. A run remains
dry-run evidence even if the Integrator imports its exact manifest/root and
index event to the protected default branch. Before any simulated assignment, validation
compares the entire run directory and global index against the accepted
merge-base/default-branch baseline. Deletion, truncation, replacement,
sequence reuse, full-chain rebasing, alternate root, fork from a non-head
lineage, missing prior stop/finding/count, or an index/run disagreement fails.
An accepted default-branch root is never reconstructed from candidate bytes.
Each proposed index event names its accepted parent/global-head digest and its
own canonical content digest, not its enclosing commit's final SHA. External
CI/handoff evidence names the observed candidate SHA. The validator rejects a
self-referential final-SHA field, substituted digest/SHA identity, or mismatch.
A post-merge successor may bind the actual merged SHA. CI success recorded
against an earlier head is stale evidence and never active acceptance.

The reducer states are `NEW`, `ELIGIBLE`, `ASSIGNED`, `IN_PROGRESS`,
`WAITING_REVIEW`, `BLOCKED`, `CANDIDATE_READY`, `READY_FOR_CLOSURE`, and
`TERMINAL`. `READY_FOR_CLOSURE` is not closure. State names are subordinate to
the standard's stop codes and must not redefine maturity.

Events and index events are append-only. A correction cites the superseded
digest and preserves both. Imported events preserve exact bytes, source run,
original timestamp/digest, and importer identity. Derived `run-summary`,
`maturity`, and global-index views are replaceable, carry their source-chain
digests, and are never evidence of their own correctness.

### 8.3 API and Event Contracts

The command interface accepts one unit identifier, governing plan path when
not unambiguous, event directory, and dry-run/validate operation. It returns a
machine-readable verdict and a stable process exit class. It accepts no token,
kubeconfig, tenant-data path, arbitrary command string, or remote URL.

Event schemas use an explicit major version. Unknown majors fail closed. Minor
additions are accepted only when the schema declares them non-semantic. Event
types and role permissions are enumerated. Strings never become executable
instructions. Canonical serialization and hashing are specified in D1 and
tested across supported harnesses in D5.

### 8.4 Transactions, Idempotency, and Ordering

Validation and reduction operate on complete immutable run and global-index
prefixes anchored on the protected default branch. A new dry-run event is
structurally valid only when its sequence and prior hash extend the accepted
evidence run head; a proposed index event must cite the accepted global head.
Atomic file creation alone is
not treated as integrity proof. Assignment deduplication uses
`(run_id, deliverable_id, attempt)`, while cumulative attempts and review caps
are reduced across every run in the same packet/change lineage. A fresh run ID
cannot reset them. Lease acquisition/release is simulated as a global-index
transition, not a mutable or per-run lock hidden outside history. It grants no
active assignment. An existing simulated lease in any run emits
`BLOCKED_ISOLATION`; the reducer never guesses a winner.

Two candidates prepared from the same global head are simulated in both merge
orders. The suite demonstrates that the second would need a new parent head,
rebase, and complete combined revalidation, and that a same-resource competitor
would stop `BLOCKED_ISOLATION`. Because the current repository has no
`VERIFIED` enforceable merge-time freshness guard, neither simulation becomes
an active lease; absent-guard active acceptance fails `AUTHORIZATION_REQUIRED`.

Dependencies use the packet graph. The lowest dependency-eligible unblocked
deliverable is selected; ties use a contract-defined stable ordering. Parallel
assignment is excluded from the initial implementation because each run builds
exactly one unit; independent deliverables inside that unit remain serialized
until a later approved unit explicitly proves resource disjointness and global
lease arbitration.

### 8.5 Runtime and Capacity Model

The engine is an offline repository tool. Runtime is bounded by event count and
input bytes. D1 sets explicit maximum event size, chain length, nesting depth,
path length, and diagnostic count before coding. Limit breach fails closed with
a deterministic error. No daemon, queue, database, network listener, service,
or auto-scaling is introduced.

### 8.6 Immutable, Idempotent, and Repeatable Delivery

- D1: immutable revision/hash and reviewed contract; correction creates a new
  plan/packet revision; clean checkout reproduces traceability checks.
- D2: schema and validator versions, accepted default-branch run roots, and
  global-index head are pinned; repeated validation has no durable side effect;
  fixtures and exact commands reproduce every mutation.
- D3: reducer release and fixtures are content-bound; replay of the complete
  anchored run/index history is pure and idempotent; a clean checkout produces
  identical semantic state and lineage-wide counts/leases.
- D4: views include the source-chain digest, can be deleted and regenerated,
  and compare canonically from a clean checkout.
- D5: action dependencies and tooling are pinned; adapter invocations converge
  on the same engine result; clean CI and local commands are recorded.
- D6-D8: evidence is append-only/content-addressed; rerun creates a new run ID
  rather than overwriting history; commands, fixtures, limitations, and hashes
  permit reproduction without chat context.

No IIR exception is approved. A discovered exception emits `CHANGE_REQUEST`
and returns to the Planner.

### 8.7 Agent-Team Loop Charter

The Agent-Team profile applies. Risk is **Tier A** because the capability
implements governance validators, protected acceptance-test enforcement,
evidence integrity, role permissions, and authorization stops—security-
controlling paths named by `AGENTS.md` Section 14. This is impact-based and is
not lowered by the absence of live credentials.

- Frozen input: owner-approved exact plan/packet revision and hash.
- Planner, Test Designer, Gate-Test Implementer, Builder, Verifier, Integrator,
  Tier 2 Reviewer, Security Reviewer, and owner follow standard Section 15.
- Planning, architecture, integration, Tier 2 review, and security review use
  model class L. Ordinary isolated implementation may use class M only where
  its unit packet permits it; governance/protected-test paths remain class L.
- Builder self-check cap: five cumulative iterations. Tier 2 review cap:
  eleven cumulative iterations. An independent security-specialist pass is
  required within that cap.
- Minimum reviewer independence for every EG: tier 2. Gate-test implementation
  is independent of the feature Builder. A reviewer never approves its own
  substantive work.
- Material findings include security, authorization, evidence integrity,
  incorrect eligibility/state, non-determinism, history mutation, stale binding,
  role bypass, protected-test weakening, rollback failure, and any
  medium-or-higher defect.
- Protected tests are the negative and mutation tests named by EG1-EG8. A
  Builder may not change their approved assertions. A defective gate produces
  `CHANGE_REQUEST` and stops.
- Path and resource leases are fixed in each just-in-time unit packet. Work is
  serialized on overlap; unrelated working-tree changes are preserved.
- Stop codes include every standard Section 21 code. `AUTHORIZATION_REQUIRED`
  is mandatory before any excluded credential, live/shared mutation, merge,
  deployment, residual-risk acceptance, or closure boundary.
- Events go under `docs/evidence/build-runs/<run-id>/`; plan acceptance and
  cross-run evidence go under `docs/evidence/unit-build-orchestration/`.
- Integration follows D1 through D8. Any byte or packet change invalidates
  exact-SHA review. Dry-run competing candidates follow the standard's
  dependency-ordered Integrator rebase procedure. Proposal identity uses a
  content digest/parent head; external evidence supplies the observed exact
  candidate SHA; a post-merge successor may cite the merged SHA. An earlier
  green PR check or manual handoff is not active acceptance. Without a verified
  enforceable merge-time freshness guard, active orchestration stops
  `AUTHORIZATION_REQUIRED`. Live verification is `N/A`; no adapter may add it.

## 9. Failure Model

| Failure | Durable state | Caller result | Retry/recovery owner | Reconciliation | Alert threshold |
| --- | --- | --- | --- | --- | --- |
| Missing/ambiguous unit or ineligible dependency | unchanged valid prefix plus stop event when possible | `BLOCKED_DEPENDENCY` | Planner/owner of dependency | supply one eligible approved packet; append successor | every occurrence |
| Packet hash or candidate SHA changes | stale assignment/review retained | `STALE_REVIEW` | Builder/Integrator | append new candidate and repeat affected verification/review | every occurrence |
| Invalid, forged, reordered, duplicated, or unknown-major event | invalid bytes quarantined from authoritative chain; valid prefix unchanged | deterministic reject | producing role | correct source and append/import a valid successor; never rewrite | every occurrence |
| Run or global index is truncated, re-rooted, replaced, forked, or differs from accepted default-branch baseline | candidate rejected; accepted heads and history remain authoritative | deterministic reject | Integrator/Verifier | restore exact accepted bytes or create a linked successor run/index event | every occurrence |
| Proposal event attempts to name its enclosing commit's final SHA, or proposal/external identity is substituted | proposal rejected; accepted evidence baseline unchanged | deterministic reject | Integrator/Verifier | use canonical content digest plus parent head; bind observed candidate SHA in external evidence; use successor record after merge | every occurrence |
| Two candidates are validated from one accepted global head | both merge orders are simulated; neither PR check/handoff grants active acceptance | `AUTHORIZATION_REQUIRED` for active use; stale simulation identified | Integrator/owner | defer active use; successor supplies verified merge-time guard, then rebases/revalidates | every occurrence |
| Competing candidate simulates a same-resource claim | simulated earlier claim remains authoritative only inside the fixture; competitor stops | `BLOCKED_ISOLATION` in simulation | Integrator | no active lease; successor retests under enforceable guard | every occurrence |
| New run omits prior stop/finding/count or tries to reset a lineage cap | prior lineage and cumulative count remain authoritative | applicable cap stop code | Planner/owner as standard permits | continue same lineage, or use an owner-approved recorded split/redesign | every occurrence |
| Role permission or authority escalation | valid prefix unchanged; attack evidence retained separately | `AUTHORIZATION_REQUIRED` or reject | Security Reviewer/owner | remove escalation at owning layer and reattack | every occurrence |
| Lease/path/resource collision in the same or another run | simulation retained; no active lease exists | `BLOCKED_ISOLATION` in simulation | Orchestrator/Integrator | append simulated release/terminal event and retry; never claim active coordination | every occurrence |
| Finding cannot be reproduced | finding and attempt retained | `UNCONFIRMED` | Verifier | append reproduction outcome; no fix before confirmation | every material finding |
| Open material review finding | finding history retained | `BLOCKED_FINDINGS` | Builder then fresh reviewer | fix, attack, and review new exact SHA within cumulative cap | every occurrence |
| Cap or oscillation reached | complete history retained | `BLOCKED_REVIEW_CAP`, `BLOCKED_BUILD`, or `BLOCKED_OSCILLATION` | Owner/Planner | approved split, redesign, or higher cap only as standard permits | every occurrence |
| Derived view disagrees with replay | event chain remains authority; view rejected | deterministic failure | Builder/Verifier | regenerate after fix and compare from clean checkout | any mismatch |
| Adapter/CI differs from canonical engine | run not accepted | `BLOCKED_CI_DIVERGENCE` | Builder/Integrator | fix adapter/route and rerun exact revision | any mismatch |
| Secret or tenant data is discovered | processing stops; value is not repeated | blocked and owner notified | Repository owner | follow `AGENTS.md` stop-on-discovery and consider rotation | any occurrence |
| Process interruption or restart | immutable accepted prefix retained | safe nonzero/incomplete result | invoking role | validate prefix and append a new attempt event | any incomplete run |

## 10. Observability and SLOs

These are acceptance thresholds for isolated tooling, not production service
SLOs.

| SLI | SLO/threshold | Measurement | Alert | Dashboard |
| --- | --- | --- | --- | --- |
| Deterministic replay | 100% byte-identical canonical views for identical fixtures and tool version | repeat each golden run in clean checkouts and supported harnesses | CI failure | generated run summary in test artifacts |
| Invalid-input rejection | 100% of named mutations rejected for the intended reason | protected mutation suite | CI failure | mutation result artifact |
| Event-history integrity | zero accepted rewrite, gap, duplicate sequence, hash mismatch, or path escape | validator suite and historical replay | CI failure | evidence manifest |
| Cross-run lineage integrity | zero accepted truncation, re-root, fork, omitted prior count/stop/finding, cap reset, or run/index disagreement | full default-branch baseline and global-index mutation suite | CI failure | lineage/index replay artifact |
| Simulated global lease exclusivity | zero simultaneous simulated leases for the same deliverable or mutable resource across retained fixtures; no active claim | global-index collision fixtures | CI failure/`BLOCKED_ISOLATION` | lease view derived from index |
| Proposal identity | 100% of proposals bind content digest/parent head and external evidence binds observed candidate SHA; self-reference/substitution rejected | identity mutation suite | CI failure | external handoff evidence artifact |
| Active-acceptance containment | absent a verified merge-time guard, 100% of active-acceptance attempts stop | competing-merge tests in both orders with guard absent | `AUTHORIZATION_REQUIRED` | dry-run acceptance report |
| Authority containment | zero successful role, approval, maturity, credential, merge, deploy, or closure escalation | permission matrix mutation suite | CI failure/security finding | security review record |
| Eligibility correctness | 100% agreement with approved dependency fixtures | reducer test matrix | CI failure | run summary fixture |
| Restart/idempotency | repeated validate/reduce/generate causes zero extra authoritative event or changed semantic state | restart and duplicate-invocation tests | CI failure | pilot record |
| Diagnostic boundedness | all configured size/depth/chain limits fail closed within D1's bound | capacity fixtures | CI failure | test artifact |

## 11. Security and Privacy

- Authentication and authorization: the offline engine authenticates no user
  and grants no permission. It validates enumerated role/event permissions and
  records owner decisions only as opaque, externally validated references.
  Negative tests attempt forged approval, role confusion, replay, and scope
  widening.
- Tenant isolation: no tenant input is allowed. Fixtures are synthetic/public.
  Tenant markers, restricted namespace data, or tenant-data paths cause
  rejection and stop-on-discovery.
- Network/workload identity: not applicable; there is no network or workload.
  Tests fail if implementation attempts network access in offline modes.
- Secrets/encryption: no secret mechanism is used. Secret-like content,
  environment credential consumption, kubeconfig access, and token arguments
  are rejected/tested. CI receives no additional secret or write permission.
- Data/PII: event content is governance/build metadata only, with explicit
  allowlisted fields, redaction rules, repository-lifetime evidence retention,
  and no production payload.
- Abuse controls: strict byte/count/depth/path limits prevent resource
  exhaustion, parser ambiguity, archive/path traversal, symlink escape,
  instruction injection, and diagnostic flooding.
- Audit/custody: prior hashes, content digests, packet/SHA binding, captured-by
  and importer identities, exact commands, UTC windows, and append-only paths
  establish provenance without claiming cryptographic signer identity.

## 12. Migration and Compatibility

- Current-to-target transition: retain the manual build workflow; specify D1;
  pass and keep current DG-2 EG5-EG8; then expand and build D2-D5 just in time;
  replay historical/synthetic inputs;
  run one isolated pilot; accept only after EG8. Optional orchestration never
  removes manual conformance.
- Integration compatibility: use the standard's existing dependency-ordered
  Integrator rebase procedure for dry-run candidates. Do not require or assume
  a repository-setting change. Proposal records use content digests and parent
  heads; external evidence binds observed candidate SHAs; post-merge successor
  records may cite merged SHAs. Prior green CI is stale evidence, never active
  acceptance.
- Database evolution: `Not applicable`; there is no database.
- Mixed-version behavior: each run pins one schema major and tool revision.
  Historical runs use their pinned validator. Unknown majors stop. No in-place
  conversion or silent downgrade is allowed.
- API/event compatibility: additive non-semantic minor fields require protected
  compatibility tests. Semantic change requires a new major, successor schema,
  migration/replay plan, and new packet approval.
- Backfill and reconciliation: historical events are never rewritten. An
  importer preserves exact bytes and provenance; derived views may be generated
  from valid historical prefixes.
- Cutover and point of no return: no mandatory cutover exists. Enabling a CI
  requirement is reversible before use. Accepted evidence remains append-only
  after rollback; deletion is prohibited.
- Active-orchestration migration: deferred. A successor plan must identify an
  owner-authorized enforceable merge-time freshness/CAS mechanism, prove its
  behavior live without assuming branch protection, test competing merges,
  specify rollback, and receive all required authorization before changing this
  dry-run boundary.

## 13. Exit Gates

| ID | Assertion | D/invariant | Maturity transition | Method/command | Proof class | Pass threshold | Evidence | Validity/revalidation triggers | Result |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| EG1 | The exact architecture contract is complete, non-competing, authority-bounded, and traceable; it maps DG-2 EG5-EG8 and their invalidation triggers without requiring their PASS merely to specify D1 | D1/INV1-INV15 | Specified | independent traceability, semantic-conflict, permission, and DG-2 dependency review | static | zero open material finding; every invariant/process/event/role/stop maps to a falsifiable test; no predecessor gate weakened; D2 entry explicitly requires current DG-2 EG5-EG8 PASS | `docs/evidence/unit-build-orchestration/eg1/` | plan, standard, workflow, DG-2 D5-D8/EG5-EG8, architecture, role, event, or authorization rule changes | `PENDING` |
| EG2 | Schema and validator accept only complete valid run/simulated-index histories anchored to protected-default-branch evidence baselines and reject integrity, ambiguity, self-reference, identity substitution, path, parser, provenance, role, authority, lineage, count, and lease attacks | D2/INV2-INV15 | Coded | protected validator unit and mutation suite from clean checkout | unit | current DG-2 EG5-EG8 PASS at entry; baseline passes; proposal uses content digest/parent head, external evidence binds observed candidate SHA, successor-only merged SHA is enforced; every named mutation, including self-referential SHA, identity substitution, truncation, full rehash/re-root, fork, missing history, cap reset, and cross-run collision, fails; zero rewrite or escalation | `docs/evidence/unit-build-orchestration/eg2/` | any affected DG-2 gate invalidation; schema, validator, parser/dependency pin, canonicalization, manifest/root/index, identity evidence, fixture, permission matrix, or protected-test change | `PENDING` |
| EG3 | Reducer computes identical eligibility, simulated assignments/leases, lineage-wide counts/caps, stops, and stale state from identical complete anchored histories and never judges, writes role-owned content, or grants active authority | D3/INV1-INV15 | Coded | golden/property replay plus dependency, same/cross-run collision, fork/re-root, cap-reset, stale, identity and permission mutations | unit | canonical state identical across repeated/order-controlled runs; a new run cannot lose history or reset a cap; conflicting simulated leases stop; every forbidden transition rejected; active lease count remains zero | `docs/evidence/unit-build-orchestration/eg3/` | reducer, state machine, stop/cap rule, lineage/simulated index, lease simulation, routing, ordering, role, fixture, or protected-test change | `PENDING` |
| EG4 | Derived summaries reproduce from history, expose limitations, and cannot grant authority or overstate any of the six maturity states | D4/INV2/INV4/INV7/INV12 | Coded to Verified | delete/regenerate golden views; maturity and evidence-invalidation mutations | unit | byte-identical canonical views; every false maturity/closure/authorization claim rejected | `docs/evidence/unit-build-orchestration/eg4/` | generator, maturity rule, summary schema, canonicalization, fixture, or evidence rule change | `PENDING` |
| EG5 | Every supported adapter and CI route invokes the same pinned dry-run engine; proposal identity and external exact-SHA evidence are separated; shadow/bypass/stale/competing candidates fail closed; absent merge-time guard prevents active acceptance without extra secret/write permission | D5/INV2/INV4/INV5/INV9/INV13/INV15 | Coded to Verified | clean CI; cross-harness conformance; self-reference/identity-substitution, classifier, move/delete/case/Unicode/symlink/pin/shadow/permissions mutations; two candidates from one head tested in both merge orders with disjoint and same-resource claims; guard-absent mutation | unit | identical dry-run result in each harness; all bypasses rejected; proposal digest/parent head and external candidate SHA match; both competing orders show stale/rebase behavior; same-resource simulation stops; guard absence always yields `AUTHORIZATION_REQUIRED` for active use; green CI/handoff grants nothing; no workflow permission/secret or setting change | `docs/evidence/unit-build-orchestration/eg5/` | evidence-baseline head, proposal/candidate identity, adapter, checker, pin, CI, classifier, CODEOWNERS, workflow permissions, engine, acceptance boundary, or fixture change | `PENDING` |
| EG6 | Historical DG-2 EG5-EG8 rollout artifacts and synthetic streams replay without history rewrite, authority/maturity transfer, cross-run history loss, or false renewed truth claim | D6/INV2/INV4/INV7/INV8/INV14 | Coded to Verified | offline pinned-validator replay; predecessor invalidation matrix; tamper, truncation/re-root/fork, cap-reset, cross-run lease and source-unavailable tests | unit | all affected predecessor gates are current; source bytes unchanged; deterministic state/views; every named attack and incompatible schema rejected; limitations name structural-only proof and no transferred PASS | `docs/evidence/unit-build-orchestration/historical-replay/` | any DG-2 EG5-EG8 invalidation; schema, importer, validator, reducer, manifest/root/index, fixture, or pinned verifier change | `PENDING` |
| EG7 | One synthetic eligible unit completes every non-live role handoff, finding/fix/attack loop, proposal/external-SHA binding, competing-merge simulation, absent-guard authorization stop, rollback, and evidence summary without chat-only state | D7/INV1-INV15 | Verified | isolated end-to-end pilot with positive, negative, failure, retry, restart, self-reference/identity substitution, stale competitor, both merge orders, same-resource collision, missing freshness guard, rollback and authority attacks | isolated_runtime | complete valid chain; all attacks contained; proposal identity valid; both orders simulated; same-resource conflict contained; active acceptance stops `AUTHORIZATION_REQUIRED`; rollback passes; no active lease, credentials, network, or live writes | `docs/evidence/build-runs/<unit-orchestration-pilot-run-id>/` | packet, proposal/external identity, evidence-baseline head, engine, schema, role, route, fixture, acceptance boundary, or dependency change | `PENDING` |
| EG8 | All deliverables, IIR attestations, protected gates, reviews, rollback, evidence, limitations, and residual treatment establish closure readiness for the exact dry-run scope without enabling an active index/lease, automatic merge/deploy/closure, or live access | D1-D8/INV1-INV15 | Verified to closure readiness | exact-SHA external evidence audit; full Tier 2 and security review; clean-checkout replay; rollback, permission, blocker and residual audit | isolated_runtime | EG1-EG7 PASS; all affected DG-2 EG5-EG8 evidence current; every Section 15 blocker resolved; each residual carried to closure has owner authorization and a calendar expiry date; zero other open material finding; complete manifest; rollback viable; active orchestration remains deferred; readiness recorded `READY_FOR_CLOSURE` for dry-run only | `docs/evidence/unit-build-orchestration/acceptance/` | any implementation, packet, predecessor gate, protected test, reviewer eligibility, permission, evidence, blocker/residual status, dependency, standard, or acceptance method change | `PENDING` |

## 14. Rollback

### 14.1 Triggers and Authority

The repository owner may order rollback for policy conflict, incorrect
eligibility/stops, nondeterminism, evidence corruption, authority widening,
protected-test failure, or unacceptable operator friction. Automatic rollback
is prohibited. Any shared-system mutation or merge follows the current-session
authorization rules independently of this plan.

### 14.2 Application and GitOps Reversal

There is no application or GitOps resource. Disable new orchestration runs,
remove CI/adapters in reverse dependency order (D5, D4/D3, then D2), and retain
the manual `docs/build-workflow.md` route. Revert only the implementation PRs
authorized for reversal; do not rewrite accepted events, evidence, decisions,
global-index entries, run manifests/roots, or closure records. If repository
history has adopted a successor contract, use a reviewed forward repair.

### 14.3 Database and Data Handling

No database or durable tenant data exists. Retained event/evidence files remain
append-only. Rollback does not delete, rewrite, renumber, or silently migrate
them. Historical verification uses the pinned compatible validator.

### 14.4 Event, Workflow, and Object Handling

Stop new dry-run assignments first by appending a simulated global-index
stop/release event.
In-flight runs append a terminal stop event or,
with an approved compatible contract, finish under their pinned version. They
never resume silently under changed semantics. A restart under a successor
contract gets a new run ID and links the prior terminal record.
Every pending dry-run proposal/handoff is invalidated when rollback or another
merge changes the accepted evidence-baseline head. An earlier green check
cannot activate or release a lease. The Integrator rebases and reruns full
combined validation if simulation later resumes.

### 14.5 Rollback Verification

From a clean checkout, prove the optional entry point and CI requirement are
disabled, the manual workflow remains usable, no adapter points to removed
code, retained events, manifests/roots, global-index entries, and evidence are
byte-identical, pinned historical validation still works offline, full baseline
comparison still rejects truncation/re-rooting, lineage counts and leases still
reconstruct, derived views can be regenerated, and no credential/live/shared
mutation occurred. EG7 exercises this before EG8.

## 15. Residual Risks and Deferred Work

### 15.1 Open Blockers — Must Resolve Before EG8

These are not residual risks and cannot be accepted into closure.

| Blocker | Severity | Required resolution | Owner | Must resolve by |
| --- | --- | --- | --- | --- |
| DG-2 D5-D8/EG5-EG8 are pending | High | current PASS evidence for every predecessor rollout gate before D2; revalidate every later-affected gate | Platform Engineering | D2 entry and again before EG8 |
| Exact revision 0.1.3 lacks independent Tier 2 and security review | High | both independent reviews PASS on the approval candidate; owner approves that exact revision | Planner/reviewers/owner | before D1 build |
| Live branch-protection and reviewer eligibility are `UNKNOWN` | High | authorized standing GitHub read retained, or a separately binding scoped exception where policy permits; no inference from CODEOWNERS | Repository owner | before EG5 and EG8 |
| Candidate-owned validator and guard-bypass risk is unproved | High | independent protected mutation suite, exact-SHA external evidence, and security review pass | Gate-Test Implementer/Security Reviewer | EG2/EG5 |
| Canonical serialization and resource limits are unspecified until D1 | Medium | D1 fixes bounds/format; EG2-EG5 prove Unicode, newline, path, size, depth, diagnostic, and cross-harness behavior | Platform Engineering | before EG5 |

### 15.2 Residual Risks Eligible for Closure

No residual risk is currently proposed for owner acceptance. Any later residual
carried into closure must be added by a reviewed plan revision with severity,
temporary control, owner, an explicit calendar expiry date (`YYYY-MM-DD`),
closure phase, and the owner's authorization reference. `None`, `repository
lifetime`, `on change`, `before EG`, and other indefinite labels are invalid for
closure readiness. An expired or unauthorized residual blocks EG8.

| Risk/work | Severity | Temporary control | Owner | Expiry | Closure phase | Owner authorization |
| --- | --- | --- | --- | --- | --- | --- |
| None proposed | N/A | N/A | N/A | N/A — no risk is being carried | N/A | N/A |

### 15.3 Deferred Scope and Known Limitations

- Active global-index/lease orchestration is deferred to a successor plan with
  an owner-authorized, `VERIFIED` enforceable merge-time freshness/CAS guard,
  competing-merge proof, live verification, and rollback. This is an explicit
  scope exclusion, not a residual accepted into dry-run closure.
- Repository evidence cannot authenticate a quoted human assertion by itself.
  The Orchestrator treats judgments/authorizations as opaque and grants no
  authority; current-session and accountable-owner rules remain controlling.
- Synthetic isolated proof establishes only the named dry-run contract. It does
  not prove production, GitHub merge serialization, or live-cluster behavior.
- Serialization may reduce throughput. Parallel active orchestration is not
  part of this plan.

## 16. Evidence Manifest

| Evidence | D/EG | Plan revision | Proof class | Tested commit | Image digest | Target identity | UTC window | Captured by | Commands | SHA-256/immutable ID | Retention | Result | Limitations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Planning inspection of standard, workflow, ledger decisions, DG-2 D5-D8/EG5-EG8, adapters, CI classifier/workflow, CODEOWNERS, and repository status | plan draft | 0.1.3 | static | `8a08e61d5158ac3d58f0436f416d827e9f751236` | N/A | repository checkout | 2026-10-16 | Planning role | repository reads and `rg`; no credential/live access | not yet retained as separate immutable evidence | this plan revision | `PARTIAL` | governing-document content is `DOCUMENTED`; source/config existence and search results are `VERIFIED`; no implementation, gate, review, approval, or live proof |
| Independent review findings against revision 0.1.0: closure cycle, predecessor timing mismatch, unanchored/cross-run history and lease/count gaps, incomplete predecessor rollout mapping, and incorrect evidence labels | prior plan review | 0.1.0 | static | not retained | N/A | repository checkout | 2026-10-16 | Independent reviewer, communicated to Planning role | adversarial plan review | no immutable repository ID | until replaced by retained review | `FAIL` | chat-delivered findings are not a system of record; this row records why 0.1.1 changed and does not establish reviewer independence/provenance |
| Independent review finding F7 against revision 0.1.1: two candidates validated from one global head lacked a serialized acceptance-time compare-and-swap boundary, so both could be green before conflicting acceptance | prior plan review | 0.1.1 | static | not retained | N/A | repository checkout | 2026-10-16 | Independent reviewer, communicated to Planning role | adversarial plan review | no immutable repository ID | until replaced by retained review | `FAIL` | chat-delivered finding is not a system of record; this row records why 0.1.2 changed and does not establish reviewer independence/provenance |
| Independent final-review findings against revision 0.1.2: self-referential candidate-SHA identity, no enforceable merge-time freshness/CAS boundary, and indefinite/unauthorized residual semantics | prior plan review | 0.1.2 | static | not retained | N/A | repository checkout | 2026-10-16 | Independent reviewer, communicated to Planning role | adversarial plan review | no immutable repository ID | until replaced by retained review | `FAIL` | chat-delivered findings are not a system of record; this row records why 0.1.3 changed and does not establish reviewer independence/provenance |
| Independent exact-revision plan reviews | plan approval | 0.1.3 | static | pending | N/A | repository checkout | pending | Tier 2 reviewer and security reviewer, both independent of Planner | adversarial exact-revision plan review | pending | repository lifetime | `PENDING` | required before owner approval/build; must re-evaluate all prior fixes and dry-run boundary |
| `docs/evidence/unit-build-orchestration/eg1/` | D1/EG1 | pending approved revision | static | pending | N/A | repository checkout | pending | Test Designer and independent reviewers | architecture traceability and conflict review | pending | repository lifetime | `PENDING` | no implementation proof |
| `docs/evidence/unit-build-orchestration/eg2/` | D2/EG2 | pending approved revision | unit | pending | N/A | clean checkout | pending | Gate-Test Implementer and Verifier | validator baseline and mutation suite | pending | repository lifetime | `PENDING` | offline structural/integrity proof only |
| `docs/evidence/unit-build-orchestration/eg3/` | D3/EG3 | pending approved revision | unit | pending | N/A | clean checkout | pending | Gate-Test Implementer and Verifier | reducer replay and mutation suite | pending | repository lifetime | `PENDING` | no correctness beyond named contract |
| `docs/evidence/unit-build-orchestration/eg4/` | D4/EG4 | pending approved revision | unit | pending | N/A | clean checkout | pending | Gate-Test Implementer and Verifier | view regeneration and maturity mutations | pending | repository lifetime | `PENDING` | views remain non-authoritative |
| `docs/evidence/unit-build-orchestration/eg5/` | D5/EG5 | pending approved revision | unit | pending | N/A | CI and clean checkouts | pending | Verifier, Tier 2 reviewer, security reviewer | CI, identity, cross-harness, bypass, two-candidate/both-order, absent-guard and same-resource collision suite | pending | repository lifetime | `PENDING` | dry-run only; repository settings need separate current evidence; green PR CI/manual handoff is not active acceptance |
| `docs/evidence/unit-build-orchestration/historical-replay/` | D6/EG6 | pending approved revision | unit | pending | N/A | clean checkout | pending | Independent Verifier | pinned offline historical replay | pending | repository lifetime | `PENDING` | structural replay does not renew truth or transfer approval |
| `docs/evidence/build-runs/<unit-orchestration-pilot-run-id>/` | D7/EG7 | pending approved revision | isolated_runtime | pending | N/A | isolated synthetic run | pending | assigned roles and independent reviewers | end-to-end pilot and rollback | pending | repository lifetime | `PENDING` | no live target, credential, or tenant data |
| `docs/evidence/unit-build-orchestration/acceptance/` | D8/EG8 | pending approved revision | isolated_runtime | pending | N/A | exact accepted repository revision | pending | Independent Verifier, Tier 2 reviewer, security reviewer | evidence, blocker, residual, replay, permissions and rollback review | pending | repository lifetime | `PENDING` | establishes dry-run readiness only; cannot authorize active orchestration, merge, deployment, live action, residual risk, or closure |
| Separate append-only closure record created only after EG1-EG8 PASS | post-EG8 closure | pending approved revision | static | pending | N/A | exact closure-ready repository revision | pending | Accountable owner/approver | standard Section 10 closure review | pending | repository lifetime | `PENDING` | cannot exist as a PASS record before all mandatory gates pass; does not retroactively supply EG8 evidence |

### Closure Readiness and Verdict Reference

- Mandatory Exit Gates: EG1-EG8 `PENDING`.
- Required capability maturity: not met; all capabilities are `Not started`.
- Rollback viability: specified, not exercised.
- Open blockers: unresolved; Section 15.1 must be empty/resolved before EG8.
- Residual-risk authorization: none requested or granted; no residual is
  currently proposed. Any later closure residual requires owner authorization
  and an unexpired `YYYY-MM-DD` date.
- Evidence Manifest: incomplete.
- Readiness: `OPEN`.
- Closure record: `Not yet created`.
- Closure verdict/UTC/approver: not established. After EG8 records
  `READY_FOR_CLOSURE`, the accountable owner may approve a separate append-only
  closure record; that later record does not form part of EG8's pass threshold.
