# Canonical Plan, Phase, and Unit Build Standard

## Document control

| Field | Value |
| --- | --- |
| Standard ID | `VERIDEX-PLAN-STANDARD` |
| Version | `4.0.0` |
| Status | `ACTIVE` — in force from the merge of pull request #684, the activation pull request under Section 13.1, which added gate-ledger row O82. The scoped exceptions in force are those O82 records, approved by the owner's merge of that pull request and narrowed by row O83: validator enforcement of the rules of Sections 6, 9, 11, 14 and 18 (review-enforced until the exception ends); the remainder of the Section 13.1 downstream-wording exception that O83 leaves open; and the independent-ownership-review requirement of Section 11, which branch protection does not meet |
| Owner | Platform Engineering |
| Effective date | 2026-10-19T13:56:13Z, the UTC committer time of merge commit `688a7341` of pull request #684 (Section 13.1; gate-ledger row O82) |
| Supersedes | From activation (O82): `VERIDEX-PLAN-STANDARD` 3.0.0 and `docs/planning-standard.md` |
| Change authority | Repository owner through a reviewed pull request |

This document is the single source of truth for planning, building, reviewing,
verifying, and closing plans, phases, and units in this repository. It replaces
the former separate planning standard and plan-and-phase template.

The standard is tool-neutral. A human or an authorized agent running in Codex,
Claude Code, Kilo Code, Cursor, Copilot, or another compatible harness may act
as planner, builder, or reviewer. Conformance is determined by repository
artifacts and retained evidence, not by the model or tool used.

`MUST`, `MUST NOT`, `REQUIRED`, `SHOULD`, and `MAY` have their ordinary
normative meanings. When this document conflicts with a compatibility pointer,
adapter, prompt, or chat instruction, this document controls. Only the
repository owner may approve a scoped exception, and the exception MUST be
recorded with its scope, reason, expiry, and affected Exit Gates. No exception
may fabricate evidence, skip a maturity state, bypass required authorization,
or override platform safety constraints.

A change to a normative requirement, exact maturity definition, required
section, lifecycle transition, evidence field, or closure rule is a breaking
standard change and MUST increment the major version. Additive backward-
compatible guidance increments the minor version; clarifications that change no
obligation increment the patch version. Approval and effective date MUST be
recorded before this standard is represented as active.

An authorized agent is a tool invocation permitted by the repository owner and
operating within the permissions granted to that session. Authorization to
author or review text does not authorize deployment, destructive testing,
credential use, approval, merge, or closure.

## 1. Applicability and artifact authority

- Every new plan and every materially revised plan or phase MUST use the
  canonical scaffold in Section 12.
- A material revision changes scope, architecture, dependencies, invariants,
  deliverables, maturity claims, Exit Gates, risk, evidence requirements, or
  rollback. Typographical and link-only corrections are not material.
- A multi-phase plan MUST repeat all sixteen sections for every phase.
- A required section MAY say `Not applicable` only with a written reason.
- Immutable historical plans, closure records, incidents, and evidence MUST NOT
  be reformatted merely to adopt this standard. A superseding artifact links to
  the historical record.
- The parent plan owns dependency order, plan-wide invariants, the deliverable
  and Exit Gate ID registry and its scopes (Section 6), and roll-up closure.
- A unit or phase plan owns its local slices, implementation detail, tests,
  evidence, rollback, and closure criteria.
- A closure record owns the closure verdict. A status file MUST NOT be described
  as a closure record.
- The Evidence Manifest owns proof provenance. Chat history and PR summaries are
  not systems of record.
- Governing decisions belong in ADRs or the decision ledger, not duplicated in
  plans as competing authority.
- Plans MUST use repository-relative links and paths so another clean checkout
  can resolve them without the author's workstation layout.

## 2. Just-in-time phase and unit expansion

The parent plan is the dependency graph and roll-up; it is not an instruction to
pre-create packets for every future unit.

1. Expand a phase or unit only when it is the next eligible work or requires
   revalidation.
2. Create one plan packet from Section 12 and link it from the parent register.
3. Slice the work inside that packet using the actual contracts, risks, and open
   decisions discovered at expansion time.
4. Give each expanded unit exactly one register row. Multiple units MAY share a
   packet, but ranges are not permitted in the register's Unit column.
5. Update a register status only from its linked plan, status record, or closure
   record. A merged PR or green build alone does not close a unit.
6. Unit closure does not close a parent Exit Gate unless every mandatory unit
   contributing to that gate satisfies it.

The canonical register shape is:

| Unit | Packet or record | Status | Effective maturity | Last verified revision | Updated (UTC) |
| --- | --- | --- | --- | --- | --- |
| [one positive integer] | [repository-relative link] | `PLANNED` / `ACTIVE` / `BLOCKED` / `CLOSED` / `REOPENED` | [state or justified `N/A`] | [commit/digest or `Not yet verified`] | [YYYY-MM-DD or timestamp] |

`CLOSED` requires a closure record. A status record may support `ACTIVE`,
`BLOCKED`, or `REOPENED`, but MUST NOT be the sole artifact supporting
`CLOSED`. A regression changes the row to `REOPENED` and preserves the original
closure record.

## 3. Required build lifecycle

Every phase or unit MUST progress through this closed-loop lifecycle:

1. **Select.** Confirm sequence eligibility, dependencies, governing decisions,
   target, owner, and authorization boundary.
2. **Expand.** Create the packet, register row, capability inventory, small
   deliverables, Exit Gates, evidence requirements, and rollback design.
3. **Specify.** Record architecture, contracts, invariants, failure semantics,
   security boundaries, observability, and falsifiable acceptance criteria.
4. **Code.** Implement one coherent deliverable at a time with positive,
   negative, and failure-path tests. Stubs and placeholders do not qualify.
5. **Declare.** Add version-controlled GitOps resources and prove reachability
   from the owning parent `Application` or `ApplicationSet`.
6. **Reconcile.** Observe the Argo CD `Application` on the identified target and
   retain revision, sync, health, identity, and UTC evidence.
7. **Run.** Prove desired workload availability, completed Jobs, probes,
   dependencies, and ready EndpointSlices on the identified target.
8. **Verify.** Execute applicable functional, failure, retry, restart, security,
   isolation, recovery, and rollback tests against the exact deployed revision.
9. **Harden and review.** Attack the implementation and its evidence, remediate
   findings, and obtain independent review when required by risk.
10. **Close.** Apply Section 10, write the closure record, and update the parent
    register without overstating parent maturity.

States and steps MUST NOT be skipped merely because later evidence appears to
pass. A regression or changed revision returns the affected capability to the
highest state still proved.

For a genuinely non-Kubernetes capability, `Declare`, `Reconcile`, or `Run` may
be recorded as `N/A` under Section 5 rather than performed. `N/A` is not a
skipped state and does not supply evidence for a later state.

## 4. Bite-sized deliverable contract

Each deliverable SHOULD fit in one focused, independently reviewable PR. If it
cannot be implemented, tested, and reversed independently, split it further
inside the unit or phase plan.

Every deliverable row MUST identify:

| Field | Requirement |
| --- | --- |
| ID | Immutable scoped `D.<SCOPE>.<n>` identifier claimed in the ID registry (Section 6) |
| Outcome | One observable result, not an activity description |
| Owner | Accountable component or team |
| Type and path | Contract, code, migration, test, manifest, runbook, or evidence and its intended repository path |
| Dependencies | Earlier deliverables or `None` |
| Tests | Positive, negative, and applicable failure tests |
| Maturity transition | State the deliverable can advance or validate |
| Exit Gate | Falsifiable pass threshold |
| Evidence | Required artifact and proof class |
| Rollback | Reversal or forward-repair method |
| Closure condition | Exact definition of complete |

Every deliverable also MUST carry an IIR attestation before closure:

- **Immutable:** released inputs, versions, identifiers, and retained evidence
  are pinned or content-addressed; correction creates a successor rather than
  rewriting history.
- **Idempotent:** rerunning the operation converges on the same state without
  duplicate durable effects, unintended restarts, or identifier reuse.
- **Repeatable:** a clean checkout plus declared inputs can reproduce the build
  and verification without chat context, workstation-only state, or uncaptured
  manual steps.

When one property cannot apply, the packet MUST record the reason, compensating
control, owner, and Exit Gate that accepts it. A bare assertion of “IIR” is not
evidence.

## 5. Mandatory capability maturity

Every material capability in a plan, phase, build-status record, and closure
verification MUST be evaluated using all six exact cumulative states:

- **Specified:** present in the architecture.
- **Coded:** substantive source exists.
- **Declared:** GitOps manifests exist and are reachable from a parent application.
- **Reconciled:** an Argo CD `Application` exists in the target cluster.
- **Running:** desired workloads are available and Services have ready EndpointSlices.
- **Verified:** the unit-specific functional and failure tests pass with retained evidence.

The states cannot be skipped. Repository-only inspection cannot establish
Reconciled, Running, or live Verified status. A regression, changed revision,
missing target identity, or invalid evidence demotes the capability to the
highest state still proved. `Coded`, `Declared`, `Reconciled`, and `Running` are
progress states; none is synonymous with complete or Verified.

Use `N/A` only when the state cannot apply to the capability, with a written
reason and the alternative runtime or verification mechanism. An `N/A` applies
to one capability-state intersection, not to an entire section by implication.
The maturity table MUST show all six columns even when some cells are `N/A`.

Effective maturity is the highest state in the ordered chain for which every
applicable state up to that point is proved. A justified `N/A` is removed from
that capability's applicable chain; it does not become `Yes` and does not prove
any later state. A later applicable state may be `Yes` only when its own proof
and every earlier applicable state are valid. The plan MUST state its required
state before implementation; lowering it later requires a governing decision.

## 6. Numbering, dependency, and register rules

- Deliverable and Exit Gate IDs are scoped: `D.<SCOPE>.<n>` and
  `EG.<SCOPE>.<n>`. `<SCOPE>` is a registered, stable uppercase slug for a
  component or phase (for example `D.AUTH.3`, `EG.INGEST.1`); `<n>` is a
  positive integer counted within that scope. A scope MUST NOT encode phase
  position or order.
- Every scope and every D/EG identifier MUST be claimed in the plan's
  append-only ID registry (`<plan-stem>-id-registry.yaml`) through a reviewed
  change before it is referenced in any plan, packet, evidence record, or PR. A
  new component MUST register its scope before any identifier is issued under
  it.
- Each registry entry records `id`, `title`, `scope`, `claimed_by` (the claiming
  artifact), `status` (`active` / `withdrawn`), and `alias_of` when applicable.
  Withdrawn entries remain in the registry.
- Published identifiers are immutable and MUST NOT be reused, renumbered, or
  reassigned, including after withdrawal.
- Within a scope, identifiers are contiguous; a gap is permitted only as a
  `withdrawn` registry entry.
- Identifiers published under version 3.x (`D<n>`, `EG<n>`) remain valid and are
  recorded in the registry as aliases of their scoped successors; new
  identifiers MUST NOT be issued in that format.
- Dependencies may point only to the same or an earlier phase and MUST NOT form
  cycles.
- Every deliverable MUST be assigned to one phase and covered by an Exit Gate.
- Every Exit Gate MUST map to deliverables, invariants, or maturity transitions.
- Packet Exit Gates roll up to parent Exit Gates and MUST NOT weaken them.
- Every expanded unit has one positive-integer register row, a resolving local
  link, and a status supported by the linked artifact.
- Plans and phases SHOULD use `unit-<n>-<slug>-plan.md` and
  `<plan-stem>-phases/<prefix>-<n>.md` respectively unless a governing decision
  records another stable layout.

## 7. Evidence and proof rules

Every retained evidence item MUST identify:

- plan path and revision;
- tested repository commit and image digest when applicable;
- target identity;
- UTC capture window;
- exact commands or test invocation, with secrets redacted;
- proof class;
- unedited result and verdict;
- limitations, retention, and content hash or immutable location when needed.

Allowed proof classes are `static`, `unit`, `integration`,
`isolated_runtime`, and `live_runtime`. A lower proof class MUST NOT be reported
as a higher one. Pasted operator output is acceptable only when its identity,
command, time, result, and limitations are retained.

| Claim | Minimum acceptable proof |
| --- | --- |
| Specified | `static` architecture inspection |
| Coded | `static` source inspection plus applicable `unit` results |
| Declared | `static` rendered/reachability inspection |
| Reconciled | `live_runtime` observation of the identified Argo CD target |
| Running | `live_runtime` workload and EndpointSlice observation |
| Verified | Proof classes required by the unit's Exit Gates; live behavior requires `live_runtime` |

Evidence MUST contain no secrets or production tenant data. Synthetic,
anonymized, or irreversibly redacted fixtures MAY be retained when their origin
and transformation are documented. Large external evidence uses a pointer
containing its location, SHA-256, access constraints, and retention.
Evidence is immutable when it is committed under an append-only path or points
to content-addressed retained output. Editing old output in place invalidates
it; a correction creates a new artifact linked to the superseded one.

Every Exit Gate MUST define evidence validity and revalidation triggers. Unless
the plan states a narrower rule, a changed tested commit, image digest, target
identity, material configuration, dependency contract, or acceptance method
invalidates affected runtime evidence. Live observations are evidence of their
recorded window, not a timeless guarantee. Invalidation changes the affected
status to `REOPENED` or `BLOCKED`, identifies dependent gates, and requires new
evidence before closure can be restored.

## 8. Failure, security, observability, and rollback design

Before implementation, the packet MUST define:

- success, retry, timeout, duplicate, partial-failure, restart, and recovery
  behavior;
- durable state and the owner of reconciliation;
- authentication, authorization, tenant isolation, secrets, network identity,
  privacy, abuse controls, and audit custody as applicable;
- SLIs, thresholds, alerts, dashboards, and detection of silent failure;
- rollback triggers, authority, application/GitOps reversal, database and data
  handling, in-flight work, and rollback verification.

High-risk, destructive, or irreversible operations require the repository's
separate authorization rules. A plan documents such work but does not itself
authorize execution.

## 9. Adversarial hardening and independent review

Run the repository hardening loop over code, tests, manifests, automation,
policy, and evidence:

1. Analyze for concrete security, correctness, concurrency, recovery,
   idempotency, dependency, and evidence weaknesses.
2. Fix each finding at the owning layer.
3. Attack the fix directly; rerunning only the happy path is insufficient.
4. Re-identify weaknesses introduced or exposed by the fix.
5. Stop when a Full Context Review (Section 9.1) finds nothing new, or after
   five iterations. A packet that
   opts into the Agent-Team profile applies the tier caps, economic budgets and
   stop codes in Sections 14, 18 and 21 instead of the five-iteration default;
   those sections assign caps, budgets and actors and do not redefine the loop.
   The iteration count and finding history belong to the packet and its change,
   not to a reviewer or session: they are cumulative across reviewers, candidate
   SHAs and findings returned to the Builder (`BLOCKED_FINDINGS` in an
   Agent-Team packet), and a new reviewer does not reset them. Builder
   self-check iterations and independent-review iterations are counted
   separately, each against its own cap. A split or redesign counts only when
   the owner approves it in a decision recorded in an ADR or the decision ledger
   (a PR body or comment is not a system of record, Section 1) and it materially
   changes the packet's deliverables, architecture, or Exit Gates (Section 1);
   correcting wording or fixing review findings is a packet correction, not a
   redesign, and continues the same count. An approved split or redesign closes
   the originating packet's history with a recorded stop reason and creates new
   packets, each with its own count; each new plan links the closed record and
   its review evidence. At the cap, stop and report every remaining finding
   (`BLOCKED_REVIEW_CAP` in an Agent-Team packet) and do not silently close
   through it. Exhausting the packet's economic budget (Section 14) stops the
   loop in the same way (`BLOCKED_BUDGET` in an Agent-Team packet). A repository
   owner may explicitly authorize a higher cap or budget for one recorded
   review; that exception does not change the default or erase prior history.

Every iteration record MUST identify the finding, affected path/section, fix,
attack or mutation attempted, result, remaining risk, and the UTC time the
iteration began. “No finding” is a
valid terminal pass only after the full changed surface and its enforcement
have been reconsidered.

The reviewer role is tool-neutral but independent: a reviewer MUST NOT approve
its own substantive change. Higher-risk work SHOULD use a separate model,
context, restricted runtime, or human reviewer and record the independence tier.

| Tier | Independence |
| --- | --- |
| 0 | Same author and context; useful for self-check only, never approval |
| 1 | Separate context using the same model/tool |
| 2 | Different model or independent external reviewer |
| 3 | Restricted verifier runtime with no implementation write permission |
| 4 | Accountable human or external control authority |

The plan states the minimum tier for each high-risk Exit Gate. Review evidence
records the reviewer identity or role, tier, revision reviewed, UTC time, and
verdict.

### 9.1 Full Context Review and Delta Review

Every review loop distinguishes two pass types:

- **Full Context Review.** The first pass and the final pass of every review
  loop MUST review the frozen packet, the complete candidate diff, the retained
  evidence, and the full finding history. The final pass MUST be performed by a
  fresh reviewer on the exact candidate SHA proposed for the PR.
- **Delta Review.** Passes between the first and final pass MAY review only the
  delta scope: the fix diff; every caller, dependent, and consumer of the
  changed symbols, contracts, schemas, or configuration; and every Exit Gate and
  invariant linked to the finding being fixed. Each Delta Review MUST attack the
  fix, not only rerun the happy path.

A Delta Review is not permitted, and the next pass MUST be a Full Context
Review, when a fix changes paths outside the originating finding's recorded
scope; changes a Tier A path or Tier A impact area (Section 14); or changes a
protected gate test, migration, or security control.

A material finding in the final Full Context Review returns the candidate to the
loop under the same count, cap, and budget; the next final pass is again a Full
Context Review. Every iteration record states its pass type and, for a Delta
Review, the delta scope reviewed.

A review loop reaches a passing stop (Section 9 step 5, Section 18) only when
its last pass is a Full Context Review on the exact candidate SHA. A run of
Delta Reviews that find nothing, or only non-material findings, never ends the
loop by itself. The blocking stops (cap, budget, oscillation) need no Full
Context Review.

### 9.2 Materiality

A finding is material only when it states a concrete failure scenario,
demonstrated, that directly violates a defined Exit Gate or invariant, or
breaches a trust boundary, security control, or `MUST` requirement of this
standard. In an Agent-Team packet the Verifier (Section 18) reproduces or
demonstrates the finding. In any other review, the demonstration is a retained
command, test, or step-by-step trace that a reader other than the finding's
reviewer can re-execute against the exact candidate SHA; the reviewer's own
assertion is not a demonstration. Category labels alone, such as “correctness”
or “concurrency”, do not constitute materiality.

When a concrete failure scenario violates no defined Exit Gate or invariant
because the plan omits one, the finding is material and is also raised as a
`CHANGE_REQUEST` to the Planner (Section 17.1). A finding that meets neither
condition is non-material. Outside an Agent-Team packet, a finding that cannot
be demonstrated is handled as an `UNCONFIRMED` finding under Section 18, with the
same residual-risk record and owner acknowledgement.

## 10. Closure rule

A phase or unit closes only when:

- every mandatory Exit Gate passes at its required proof class;
- every material capability reaches its required maturity state;
- rollback or forward repair is viable and tested to the required risk level;
- residual risks are explicit, owned, dated, and authorized;
- the Evidence Manifest is complete and bound to the tested revision;
- the closure record states what the evidence does not prove; and
- no unresolved regression invalidates the result.

Closure of a child unit MUST NOT be represented as closure of its parent phase,
deliverable, or Exit Gate unless all parent conditions are independently met.

A closure record MUST contain: artifact and plan identity; tested revision;
target identity; capability-maturity table; Exit Gate results; Evidence
Manifest; rollback result; hardening/review record; authorized residual risks;
limitations; UTC verdict; and accountable approver. Closure records are
append-only. Reopening creates a new status/reopen record and never rewrites the
original verdict.

## 11. Machine enforcement

Repository validation MUST enforce every deterministic rule before this
standard is marked `ACTIVE`, including:

- all sixteen required sections and exact maturity definitions;
- registered, scoped, unique, never-reused D/EG identifiers (contiguous within
  each scope) and valid dependencies;
- phase ownership and Exit Gate coverage;
- one row per expanded unit, resolving links, and supported closure claims;
- required evidence fields and allowed proof classes;
- review iteration records that carry pass type, delta scope, measured cost, and
  Verifier attempts, and loops that stop at the declared iteration cap or
  economic budget;
- PR maturity claims backed by target-bound evidence; and
- compatibility pointers that contain no independent policy.

Every validator change MUST include a passing baseline and at least one
mutation/negative test proving that the new rule fails closed. Validators MUST
produce the same result from a clean checkout with the same inputs, MUST NOT
depend on chat state, local absolute paths, wall-clock ordering, or network
availability unless the check is explicitly a live proof, and MUST be safe to
rerun without changing repository or target state.

Branch protection MUST require these checks and independent ownership review
for changes to this standard, its validators, or governance adapters.

## 12. Canonical plan and phase scaffold

Copy the block below for every new plan. In a multi-phase plan, repeat Sections
1–16 for every phase while issuing D/EG identifiers only from the plan's ID
registry (Section 6). Replace every placeholder; do not delete required
sections.

```markdown
# [Plan or Phase Name]

## Document Control

| Field | Value |
| --- | --- |
| Status | `DRAFT` / `PROPOSED` / `APPROVED` / `ACTIVE` / `COMPLETE` / `SUPERSEDED` |
| Plan ID | [stable repository-unique identifier] |
| Plan revision | [version or immutable revision] |
| Standard version | `VERIDEX-PLAN-STANDARD` version used |
| Owner | [accountable owner] |
| Approver | [approval authority or `Pending`] |
| Created | [YYYY-MM-DD] |
| Last revised | [YYYY-MM-DD] |
| Target | [environment or `Not applicable`] |
| Governing decisions | [references] |
| Parent plan/register | [reference or `None`] |
| ID registry | [repository-relative path to `<plan-stem>-id-registry.yaml`] |
| Supersedes | [reference or `None`] |

## 1. Objective

[Observable capability or outcome.]

## 2. Preconditions and Dependencies

- [Dependency and required maturity state.]

## 3. Scope

### 3.1 In Scope

- [Included work.]

### 3.2 Out of Scope

- [Excluded work and its owner.]

### 3.3 Prohibited Shortcuts

- [Shortcut that would violate an invariant or produce false evidence.]

## 4. Processes Activated

| Process | Owner | Trigger | Inputs | Outputs | Failure destination | Change |
| --- | --- | --- | --- | --- | --- | --- |
| [ID/name] | [owner] | [trigger] | [contract] | [contract] | [retry/DLQ/manual] | `NEW` / `MODIFIED` / `MIGRATED` |

## 5. Invariants

1. [Invariant preserved through success, failure, retry, rollback, and recovery.]

## 6. Deliverables

| ID | Outcome | Type | Owner | Repository path | Depends on | Risk tier | Model class | Gate-test owner | Tests | Maturity transition | Exit Gate | Evidence | Rollback | Closure condition |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| D.<SCOPE>.1 | [observable result] | [type] | [owner] | [path] | [IDs or `None`] | [A/B/C] | [S/M/L] | [independent role] | [tests] | [state] | [EG] | [artifact/proof class] | [method] | [condition] |

## 7. Capability Maturity

Every material capability must be evaluated against all six cumulative states:

- **Specified:** present in the architecture.
- **Coded:** substantive source exists.
- **Declared:** GitOps manifests exist and are reachable from a parent application.
- **Reconciled:** an Argo CD `Application` exists in the target cluster.
- **Running:** desired workloads are available and Services have ready EndpointSlices.
- **Verified:** the unit-specific functional and failure tests pass with retained evidence.

### 7.1 Specified

[Architecture, behavior, boundaries, dependencies, invariants, failure semantics, and acceptance criteria.]

### 7.2 Coded

[Substantive source, contracts, migrations, and tests.]

### 7.3 Declared

[GitOps manifests and reachable parent application path.]

### 7.4 Reconciled

[Target identity, Argo application, revision, sync/health, and UTC observation—or justified N/A.]

### 7.5 Running

[Availability, Jobs, EndpointSlices, probes, dependencies, and reachability—or justified N/A.]

### 7.6 Verified

[Retained functional and failure evidence bound to the tested revision.]

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required state | Effective maturity | Evidence |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- | --- | --- |
| [Capability] | No | No | No | No | No | No | `Verified` | `Not started` | [evidence] |

## 8. Technical Detail

### 8.1 Architecture and Ownership

[Components, boundaries, ownership, decisions, and rejected alternatives.]

### 8.2 State and Data Model

[State machine, SQL/RLS, object layout, retention, and lifecycle.]

### 8.3 API and Event Contracts

[Schemas, versioning, compatibility, and generated clients.]

### 8.4 Transactions, Idempotency, and Ordering

[Transaction boundaries, keys, deduplication, concurrency, and ordering.]

### 8.5 Runtime and Capacity Model

[Resources, admission control, backpressure, scaling, and capacity.]

### 8.6 Immutable, Idempotent, and Repeatable Delivery

[For every deliverable: pins/content identity, safe rerun behavior, clean-build
reproduction command, evidence, and any justified exception.]

### 8.7 Agent-Team Loop Charter

[When the Agent-Team profile is used: frozen packet revision, risk tier, model
classes, protected gate tests, path ownership, resource leases, loop caps,
materiality rubric, reviewer tier, economic review budget and cost unit,
delta-review scope rules, stop codes, authorization boundaries,
event/evidence locations, integration order, and live-verification rules. Say
`Not applicable` with a reason when the profile is not used.]

Label material claims `VERIFIED`, `DOCUMENTED`, `ASSUMED`, or `UNKNOWN`.

## 9. Failure Model

| Failure | Durable state | Caller result | Retry/recovery owner | Reconciliation | Alert threshold |
| --- | --- | --- | --- | --- | --- |
| [Failure] | [state] | [result] | [owner] | [mechanism] | [threshold] |

## 10. Observability and SLOs

| SLI | SLO/threshold | Measurement | Alert | Dashboard |
| --- | --- | --- | --- | --- |
| [indicator] | [target] | [metric/query] | [rule] | [location] |

## 11. Security and Privacy

- Authentication and authorization: [controls and negative tests].
- Tenant isolation: [RLS/store filters/adversarial proof].
- Network/workload identity: [policies and TLS/mTLS].
- Secrets/encryption: [mechanism and rotation].
- Data/PII: [classification, redaction, and retention].
- Abuse controls: [limits and tests].
- Audit/custody: [events and integrity].

## 12. Migration and Compatibility

- Current-to-target transition: [steps].
- Database evolution: [expand/migrate/contract].
- Mixed-version behavior: [supported combinations].
- API/event compatibility: [policy/tests].
- Backfill and reconciliation: [method].
- Cutover and point of no return: [details].

## 13. Exit Gates

| ID | Assertion | D/invariant | Maturity transition | Method/command | Proof class | Pass threshold | Evidence | Validity/revalidation triggers | Result |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| EG.<SCOPE>.1 | [falsifiable assertion] | [D/INV] | [state] | [test/probe] | [proof class] | [threshold] | [path] | [revision/target/config/dependency triggers] | `PENDING` / `PASS` / `FAIL` / `BLOCKED` |

## 14. Rollback

### 14.1 Triggers and Authority

[Conditions and authorizer.]

### 14.2 Application and GitOps Reversal

[Version-controlled reversal.]

### 14.3 Database and Data Handling

[Forward repair, compatibility, backups, and destructive boundary.]

### 14.4 Event, Workflow, and Object Handling

[Treatment of in-flight and durable work.]

### 14.5 Rollback Verification

[Checks proving restoration without data loss or unsafe drift.]

## 15. Residual Risks and Deferred Work

| Risk/work | Severity | Temporary control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |
| [item] | [severity] | [control] | [owner] | [date] | [phase] |

## 16. Evidence Manifest

| Evidence | D/EG | Plan revision | Proof class | Tested commit | Image digest | Target identity | UTC window | Captured by | Commands | SHA-256/immutable ID | Retention | Result | Limitations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| [path] | [IDs] | [revision] | [class] | [SHA] | [digest/N/A] | [target] | [time] | [agent/operator/system] | [invocation] | [hash/ID] | [period] | `PASS` / `FAIL` / `PARTIAL` | [limits] |

### Closure Readiness and Verdict Reference

- Mandatory Exit Gates: [PASS/FAIL and references]
- Required capability maturity: [met/not met]
- Rollback viability: [result and evidence]
- Residual-risk authorization: [decision reference]
- Evidence Manifest: [complete/incomplete]
- Readiness: `OPEN` / `BLOCKED` / `READY_FOR_CLOSURE`
- Closure record: [repository-relative path or `Not yet created`]
- Closure verdict/UTC/approver: [copied from the closure record, never inferred]
```

### 12.1 Canonical closure-record scaffold

Create a separate append-only closure record when closure is attempted:

```markdown
# [Plan/phase/unit ID] Closure Record

| Field | Value |
| --- | --- |
| Artifact and plan revision | [path, ID, revision, standard version] |
| Tested repository revision | [commit and image digests] |
| Target identity | [identity or justified N/A] |
| Verification window | [UTC start/end] |
| Closure authority | [accountable approver] |
| Reviewer independence | [tier and identity/role] |
| Prior closure/reopen record | [path or None] |

## Capability maturity

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required state | Effective maturity | Evidence |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- | --- | --- |
| [capability] | Yes/No/N/A | Yes/No/N/A | Yes/No/N/A | Yes/No/N/A | Yes/No/N/A | Yes/No/N/A | [state] | [state] | [paths] |

## Exit Gate results

[Every mandatory EG, method, proof class, result, and evidence link.]

## Evidence Manifest

[Complete manifest using the Section 12 schema.]

## Rollback or forward-repair result

[Exercise, result, evidence, and limits.]

## Adversarial hardening and review

[Iterations, findings, fixes, attacks, reviewer, revision, and residual risk.]

## Residual risks and authorization

[Risk, owner, expiry, approving decision, and closure condition.]

## Known limitations

[What this record does not prove.]

## Verdict

`PASS` / `FAIL` / `BLOCKED` — [reason]

Verdict UTC: [timestamp]
Approver: [accountable identity]
```

A plan may say `READY_FOR_CLOSURE`; only this separate record may establish a
dated closure verdict. A failed or blocked attempt is retained and does not
consume or rewrite a prior verdict.

## 13. Compatibility paths

`docs/planning-standard.md` remains as a pointer only, because released plans
cite it. It MUST NOT contain independent requirements. The former
`docs/templates/plan-and-phase-template.md` was removed in version 2.0.1; its
scaffold is Section 12. New policy and scaffold changes
belong only in this document.

### 13.1 Version transition

- A later version takes effect at the UTC committer time of the merge commit,
  on the protected default branch, of the activation pull request that sets its
  Status to `ACTIVE`; the Effective date in Document control is that commit's
  date. Merging a version with Status `PENDING ACTIVATION` does not put it in
  force. The activation pull request adds the binding gate-ledger row, contains
  the validator alignment Section 11 requires, and updates every document that
  restates a rule of that version (at least `docs/build-workflow.md` and the
  Tier B wording of `AGENTS.md` Section 14) in the same change.
- A packet is governed by the version in force at its most recent approval;
  an unapproved packet is governed by the latest version in force. Its next
  approval, including approval of a revision of any size, moves it to the
  version then in force.
- A review is governed by the version in force when its first iteration on a
  candidate SHA began, and that review continues to its verdict under the review
  cap of that version, whatever happens to the packet's version meanwhile.
- A review begun after a later version takes effect uses the later version's
  cap, and the packet's iteration history and count carry over and are not
  reset. If the carried count already meets or exceeds the later cap, the
  packet stops under Section 18 and the owner decides.
- Version 4.0.0 changes the D/EG identifier format (Section 6). A packet moving
  to 4.0.0 at its next approval MUST register its scopes and existing
  identifiers in the ID registry, recording each 3.x identifier as an alias. It
  MUST NOT renumber published identifiers, and retained evidence citing a 3.x
  identifier remains valid through its alias.
- A review begun under version 3.0.0 finishes under the 3.0.0 caps, routing, and
  materiality rules. The 4.0.0 economic budget, Delta Review, Delta Routing,
  materiality, and `UNCONFIRMED` rules apply from the first review begun after
  4.0.0 takes effect; a packet moving to 4.0.0 declares its budget in its Loop
  Charter at that approval.

## 14. Agent-Team risk tiers

The Agent-Team Execution Profile is optional. Human and single-agent execution
remain conformant when they satisfy Sections 1–13. A packet opts into this
profile through Section 8.7 of its plan.

All tiers retain the complete sixteen-section plan structure. Tier changes
depth, model class, review effort, security assurance, and proof—not required
sections.

| Risk tier | Typical scope | Builder self-check | Tier 2 adversarial review | Economic budget | Security review |
| --- | --- | ---: | ---: | --- | --- |
| A | Authentication, authorization and tenancy, secret custody, durable-data persistence, migrations, CRDs and operators, cluster networking and network security, control plane and etcd, destructive recovery | Up to 5 iterations | Up to 11 iterations | Per-packet maximum declared in the Loop Charter; exhaustion stops for an owner decision and never shortens the security pass | Independent security-specialist pass required |
| B | Core services, APIs, business logic, non-destructive GitOps inside established boundaries | Up to 3 iterations | Up to 5 iterations; passes beyond 3 require a recorded owner-approved reason | Per-packet maximum declared in the Loop Charter; the loop stops at 5 passes or the budget, whichever is reached first; spending beyond 50% requires a recorded owner-approved reason | Required when security-relevant |
| C | Documentation, mechanical renames, low-risk tests or CI metadata | One pass | One independent pass; any material finding escalates to the Section 9 loop with the Tier B cap | Per-packet maximum declared in the Loop Charter; escalation adopts the Tier B rule | Triggered by affected controls |

**Economic budget.** Every Agent-Team packet MUST declare in its Loop Charter
(Section 8.7) a maximum review budget for the packet, expressed in USD at the
prices recorded in the routing file (Section 19) or in tokens per named route.
Every self-check, review, and Verifier event records its measured cost. The loop
stops at the iteration cap or the budget, whichever is reached first. Budget
exhaustion before the loop reaches a passing stop condition (Section 18) stops
with `BLOCKED_BUDGET`, reports every remaining finding, and never closes
silently. A Tier A packet that exhausts its budget stops for an owner decision;
budget exhaustion never removes or shortens the required security-specialist
pass. Raising a budget requires a recorded owner-approved decision.

**Tier B passes beyond 3.** A Tier B packet MUST NOT start a fourth or fifth
Tier 2 review pass unless the owner records an approved reason for that pass in
an ADR or the decision ledger. The same recorded approval is required before a
Tier B packet spends more than 50% of its economic budget.

Tier A is determined by impact: creating or materially changing authentication
outcomes, authorization or privilege, tenant isolation or RLS, secret custody,
durable-data invariants and persistence, migrations, PV migration, stateful
failover, backup/restore, destructive recovery, cluster-scoped deletions,
CRD or operator behavior,
cluster networking (CNI, MTU, routing, ingress exposure), network security or
workload identity, control plane or etcd, or protected acceptance-test
semantics. Every high-risk trigger in the repository operating contract
(`.claude/CLAUDE.md` Section 12) is Tier A. Paths implementing those controls
create a Tier A presumption. Only that path presumption can be rebutted; an
impact-based Tier A classification cannot.

A presumption is rebutted only by a recorded rebuttal in the plan, supported by
independent evidence (reviewer independence tier 2 or higher) that enforcement
and the boundary are unchanged and protected tests are not weakened. A rebuttal
assigns Tier B; it is not a tier lowering. Once a tier has been assigned by an
approved plan, a ledger decision, or a reviewer, lowering it, including by a new
rebuttal, requires a recorded owner-approved governing decision. Any reviewer
may raise risk, and a raise stands until the owner decides otherwise. Tier C
may use only a PR description when it does not create or materially revise a
plan or phase.

## 15. Agent-Team roles, authorship, and permissions

| Role | Authoritative output | Must not do |
| --- | --- | --- |
| Owner | Scoped authorization, exceptions, merge and closure decisions | Fabricate or rewrite technical evidence |
| Planner | Objective, D/EG definitions, dependencies, tier, model class and Loop Charter | Implement or verify its own packet |
| Tier 2 Plan Reviewer | Plan findings and exact-revision verdict | Approve its own authored plan |
| Test Designer | Falsifiable acceptance-test specification derived from each EG | Implement the feature under test |
| Gate-Test Implementer | Protected executable acceptance tests for Tier A and material Tier B gates | Weaken the approved assertion or implement the feature |
| Orchestrator | Assignment and stop events from deterministic rules | Judge severity/materiality, change code/gates, infer maturity, use target credentials, approve or merge |
| Builder | Scoped implementation, internal tests and IIR proof | Change D/EG semantics or protected gate tests |
| Verifier | Finding reproduction, independent execution and evidence | Fix implementation or approve it |
| Integrator | Dependency-ordered rebases, candidate SHA and combined-check report | Make silent semantic changes or waive findings |
| Tier 2 Adversarial Reviewer | Concrete findings, attacks and SHA-bound verdict | Modify implementation or review its own change |
| PR Reviewer/CODEOWNER | GitHub review of the exact CI-tested SHA | Approve an ineligible self-authored change |
| Security Reviewer | Threat-model and control-bypass findings | Lower security requirements |

A Builder may author ordinary implementation tests. It may not be the sole
author or approver of the protected acceptance test that closes its deliverable.
Gate-test and governance-validator paths require independent CODEOWNER review.
Live branch protection and reviewer eligibility remain `UNKNOWN` until verified
through the GitHub API.

## 16. Deterministic orchestration and execution state

The Orchestrator is the least-judgmental component. It reads the approved
packet and immutable event history, calculates eligibility, issues assignments,
counts iterations, applies stop rules, checks SHA/hash equality, and waits for
authorized decisions. It does not decide inputs supplied by other roles.

Each run uses one immutable file per event under a run-specific evidence path. A
shared mutable run log is prohibited. Each event contains schema version,
plan/packet revision, run and sequence IDs, role, D/EG, input/output SHA, packet
hash, UTC time, status, pass type and delta scope for review events, measured
cost, prior-event hash, and evidence links.

The Orchestrator emits event payloads as immutable workflow artifacts and has no
general repository push permission. The Integrator imports their exact bytes,
preserving `captured_by`, source run, original timestamp, digest, and importer
identity. CI verifies the imported digest. Generated `run-summary.yaml` and
`maturity.yaml` files are derived, replaceable views and never authority.

Assignments are idempotent by `(run_id, deliverable_id, attempt)`. One active
lease exists per deliverable and mutable resource. Identical event streams MUST
produce identical derived state without chat context, network access, or
workstation-only information.

## 17. Planning, build, integration, and live-verification loops

### 17.1 Planning loop

The Planner writes D/EG definitions, protected-test specifications, risk/model
assignments, proof thresholds, resource isolation, rollback, IIR requirements,
and the Loop Charter. A Tier 2 Plan Reviewer attacks the packet. The owner
approves the final revision. The approved packet becomes fixed build input.

A Builder that discovers a defective or impossible gate emits a
`CHANGE_REQUEST` and stops. Only the Planner may revise the packet. The new
revision receives independent review and owner approval before building resumes.

### 17.2 Eligibility and parallel execution

The Orchestrator selects the lowest dependency-eligible unblocked deliverable.
Parallel work is allowed only when deliverables have disjoint repository paths,
migrations, generated outputs, ports, databases, namespaces, caches, queues,
buckets, fixtures, and external test resources. Neither may consume behavior
still under review. A collision cancels parallelism and forces serialization.
Speculative pre-building is prohibited by default.

### 17.3 Build and verification

The Builder implements one scoped deliverable in an isolated worktree, writes
positive/negative/failure tests, records IIR proof, and runs its tier-bounded
self-check. The Verifier independently reruns applicable static, unit and
integration gates and confirms review findings before any fix is attempted.

### 17.4 Integration and PR boundaries

One focused PR per deliverable is the default. PRs merge in dependency order.
The Integrator rebases dependent PRs and reruns combined checks after each
merge. Multiple deliverables may share one PR only when the approved packet
declares them inseparable and assigns one rollback boundary.

The Integrator resolves textual conflicts without changing approved intent.
Semantic conflict produces `CHANGE_REQUEST`. Evidence collected before rebase
or integration does not automatically apply to the new candidate SHA.

### 17.5 Post-merge live verification

After the owner reports a merge, a proven read-only Verifier records target
identity and collects Reconciled, Running and live Verified evidence. Any
destructive, credentialed, or failure-inducing action stops for explicit scoped
authorization. Closure remains governed by Section 10.

## 18. Tier 2 adversarial review and PR gates

As the independent stage of the Section 9 loop, after Builder self-check and
verification a fresh Tier 2 reviewer on a different model examines the frozen
packet, exact candidate diff, evidence, and prior finding history. The reviewer
must not be a lower capability class than the Builder.

Each iteration:

1. reports concrete failure scenarios, severity, invariant/gate impact and path;
2. asks the Verifier to reproduce or demonstrate each material finding;
3. returns confirmed findings to the Builder at the owning layer;
4. attacks each fix rather than only rerunning the happy path; and
5. records finding, reproduction, fix, attack, result, SHA and residual risk.

Stop on the first applicable condition:

- a complete fresh Full Context Review (Section 9.1) finds zero material
  findings;
- two consecutive passes produce only non-material findings, the second being a
  Full Context Review on the exact candidate SHA (Section 9.1);
- the same finding returns after two fixes (`BLOCKED_OSCILLATION`);
- the Section 14 tier cap is exhausted (`BLOCKED_REVIEW_CAP`); or
- the packet's Section 14 economic budget is exhausted (`BLOCKED_BUDGET`).

Materiality is defined in Section 9.2. Security, correctness, data-loss,
concurrency, recovery, authorization, isolation, rollback, evidence-integrity,
and medium-or-higher findings are material when they meet that definition; a
category or severity label alone does not make a finding material. A Low finding
is deferrable only when it affects no invariant, Exit Gate, trust boundary,
maturity claim, rollback, or required evidence.

A Tier B packet runs at most three Tier 2 review passes unless the owner records
an approved reason for each further pass; the same applies before it spends more
than 50% of its economic budget (Section 14). A Tier B packet that reaches five
passes with a material finding, or exhausts its economic budget before a passing
stop condition, MUST stop (`BLOCKED_REVIEW_CAP` or `BLOCKED_BUDGET`). Continuing
requires an owner-approved unit split or redesign (Section 9), or an
owner-approved higher cap or budget. A packet correction continues the same
count. The originating packet's history and count remain authoritative for that
packet. Open material findings returned to the Builder before the cap
(`BLOCKED_FINDINGS`) are not terminal: the Builder fixes them and a fresh review
of the new exact SHA continues the same count.

**Unconfirmed findings.** The Verifier makes one reproduction or demonstration
attempt per Tier 2 finding; a finding in security, authorization, tenant
isolation, secret-custody, or data-loss areas receives two attempts using
different methods, the second by a different Verifier session where one is
available. The Verifier is a different session from the Builder and from the
reviewer who raised the finding. A finding not reproduced or demonstrated within
its attempts is classified `UNCONFIRMED`. An `UNCONFIRMED` finding does not count
as material and does not consume a review iteration; apart from the
acknowledgement below, it does not block PR opening. It MUST be recorded as a
residual risk in Section 15 with an owner and expiry, and it becomes material,
under the same count, cap, and budget, if later reproduced or demonstrated. The
owner MUST acknowledge each open `UNCONFIRMED` finding in the decision ledger
before the PR opens when the packet is Tier A, or when the finding is in a
security, authorization, tenant-isolation, secret-custody, or data-loss area of
any tier. Every attempt records its method, result, and UTC time.

A pre-PR Candidate Review Gate checks scope traceability, protected gates,
Verifier reruns, secrets/pins, rollback, IIR, over-design and security assurance.
Only a clean exact-SHA verdict permits opening the PR. GitHub CI and a separate
eligible PR Reviewer then review the exact GitHub SHA. Any byte or packet change
invalidates both reviews. No review claims perfect correctness.

## 19. Model capability routing

The standard names capability classes, not vendors or model products:

| Class | Work |
| --- | --- |
| S | Deterministic bookkeeping, formatting and tightly scoped mechanical work |
| M | Ordinary implementation and test work |
| L | Architecture, planning, integration, migrations, security, complex debugging and adversarial review |

The Planner assigns the minimum class. Planning and Tier 2 adversarial review
use Class L, except as Delta Routing permits below. The reviewer is a different
model and is never weaker than the Builder. Tier A security review uses a
security-qualified Class L route. Two failed self-checks or one confirmed
material review defect escalates the Builder one class for the remainder of the
deliverable. Mid-deliverable downgrade of the Builder is prohibited.

**Delta Routing.** For Tier B packets, the initial and final Full Context
Reviews (Section 9.1) MUST be Class L. Intermediate Delta Reviews that verify
specific fixes MAY be routed to Class M, provided the delta reviewer is a
different model from the Builder and is never a lower class than the Builder's
current class. A Delta Review that confirms a material defect routes the next
pass to Class L. Tier A packets use Class L for every review pass.

Actual mappings live in a separately owned, validated routing file. Missing or
unavailable mappings block or use an explicitly approved equal/stronger route;
they never silently downgrade. Each route records the unit price used to measure
the economic budget (Section 14). Model credentials never appear in the mapping.

## 20. Over-design and security assurance

Every changed artifact must trace to a deliverable or Exit Gate. An abstraction
is justified only by a named invariant, trust/security boundary, compatibility
or generated contract, or test seam required by an Exit Gate. A single use is
not an automatic failure. Unplanned features, options and unrelated refactors
fail scope review.

Tier A and security-relevant Tier B packets identify assets, trust boundaries,
abuse cases, and named bypass tests. Applicable tests cover authentication,
authorization, cross-tenant read/write, replay, injection, production-equivalent
RLS policies, secret scanning, dependencies, static analysis, supply-chain pins,
rollback and recovery. Tier A includes an independent security-specialist pass
inside the eleven-iteration cap.

Evidence records each attempted attack, conditions, result and limitation. It
must not claim a system is generally “secure.” Live security and destructive
tests require explicit owner authorization.

Every software-enforceable invariant MUST map to a named negative test that
demonstrates rejection, containment, or safe failure when violation is
technically inducible. A non-executable invariant uses a named alternative
validation with a written reason. Protected gates for authentication,
authorization, tenant isolation, RLS, data-loss prevention, migrations,
retry/idempotency, backup/recovery, rollback, governance validation, and
evidence integrity MUST include a targeted mutation proving that the gate fails
when its protected behavior is broken.

## 21. Agent-Team stop codes and rollout

| Code | Trigger |
| --- | --- |
| `PLANNING_BLOCKED` | Planning does not converge within its approved cap |
| `BLOCKED_DEPENDENCY` | No deliverable is eligible |
| `CHANGE_REQUEST` | Gate or approved semantics are defective/infeasible, or a material finding exposes a missing invariant (Section 9.2) |
| `BLOCKED_ISOLATION` | Parallel path/resource collision exists |
| `BLOCKED_BUILD` | Builder self-check cap is reached |
| `UNCONFIRMED` | Finding not reproduced or demonstrated within its allowed Verifier attempts (Section 18); not material, consumes no iteration, recorded as a residual risk |
| `BLOCKED_OSCILLATION` | Same finding returns after two fixes |
| `BLOCKED_FINDINGS` | A reviewer returned open material findings to the Builder before the applicable cap; the candidate cannot be approved until a fresh review of a new exact SHA passes. The iteration count carries over (Section 9) |
| `BLOCKED_REVIEW_CAP` | The applicable tier review cap ends with material findings |
| `BLOCKED_BUDGET` | The packet's economic budget (Section 14) is exhausted before the review loop reaches a passing stop condition (Section 18), including before the final Full Context Review |
| `STALE_REVIEW` | Candidate SHA or packet hash changed |
| `BLOCKED_CI_DIVERGENCE` | CI contradicts retained local verification |
| `FAIL_WRONG_TARGET` | Live target identity mismatches |
| `AUTHORIZATION_REQUIRED` | Required scoped authority is absent |
| `BLOCKED_ROUTING` | Required model class is unavailable |

Rollout is mandatory and sequential: validator/schema dry run on a historical
packet; manual one-Builder pilot; manual two-Builder pilot on proven independent
deliverables; deterministic Orchestrator in dry-run mode; then optional active
orchestration. Merge, destructive authorization, exception and closure authority
remain with the owner throughout.
