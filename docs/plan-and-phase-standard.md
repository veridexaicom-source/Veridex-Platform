# Canonical Plan, Phase, and Unit Build Standard

## Document control

| Field | Value |
| --- | --- |
| Standard ID | `VERIDEX-PLAN-STANDARD` |
| Version | `3.0.0` |
| Status | `PROPOSED` — merging this version does not make it `ACTIVE`; it becomes `ACTIVE` only by an owner decision appended to `docs/evidence/gate-ledger.md` after the Section 11 enforcement list passes in CI |
| Owner | Platform Engineering |
| Effective date | Date of the ledger decision that marks this version `ACTIVE`; until then version 2.0.1 governs new and revised packets |
| Supersedes | `docs/planning-standard.md`; `docs/templates/plan-and-phase-template.md` |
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

- Every new plan and every materially revised plan or phase MUST use the full
  or compact canonical profile in Section 12. Profile selection is fail-closed:
  an unanswered, unknown, disputed, or failed compact-admission condition
  requires the full profile.
- A material revision changes scope, architecture, dependencies, invariants,
  deliverables, maturity claims, Exit Gates, risk, evidence requirements, or
  rollback. Typographical and link-only corrections are not material.
- A multi-phase plan using the full profile MUST repeat all sixteen sections
  for every phase. A compact packet contains exactly one unit. A full parent
  MAY link compact child-unit packets, but cumulative identifiers, dependency
  order, parent invariants, roll-up Exit Gates, and closure authority remain
  owned by the parent. A compact child numbers its single deliverable `D1`
  and its gate `EG1` locally, records the parent identifiers they map to in
  `Parent identifiers`, and cites parent deliverables it depends on as
  `parent:D<n>`. Cross-document references qualify a child identifier with the
  child packet path (for example `<path>#D1`). The parent roll-up names each
  child by path and mapped identifier. Mixing full and compact phase bodies inside one file is
  prohibited.
- A required section MAY say `Not applicable` only with a written reason.
- Immutable historical plans, closure records, incidents, and evidence MUST NOT
  be reformatted merely to adopt this standard. A superseding artifact links to
  the historical record.
- The parent plan owns dependency order, plan-wide invariants, cumulative
  deliverable and Exit Gate identifiers, and roll-up closure.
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

A unit MUST be split before approval when it has more than one independently
reversible deployment boundary, unrelated observable outcome, independently
schedulable migration, or materially changed trust boundary, or when its
deliverables can safely be deployed or rolled back separately. More than three
implementation deliverables, two deployable components, two durable-state
owners, or five material capabilities requires a written full-profile
justification.

The compact profile is permitted only for one coherent deliverable and one
rollback boundary when it introduces no new architecture, trust boundary,
migration, durable-state transition, destructive operation, or material
cross-service contract, and has no Tier A impact under Section 14. All
dependencies MUST already meet their required maturity. A protected-path change described in Section 14 requires independent
admission review. Other unambiguous compact admissions use planner attestation
plus deterministic validation; independent admission review is required on
ambiguity or dispute.

Every deliverable row MUST identify:

| Field | Requirement |
| --- | --- |
| ID | Immutable cumulative `D<n>` identifier |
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
The full-profile maturity table MUST show all six columns even when some cells
are `N/A`. A compact packet or compact closure record MAY instead show the
applicable chain plus one explicit `N/A states and reason` cell. It MUST name
every omitted state and give a capability-specific reason. A missing state, a
bare `N/A`, or an `N/A` used as affirmative proof fails validation.

Effective maturity is the highest state in the ordered chain for which every
applicable state up to that point is proved. A justified `N/A` is removed from
that capability's applicable chain; it does not become `Yes` and does not prove
any later state. A later applicable state may be `Yes` only when its own proof
and every earlier applicable state are valid. The plan MUST state its required
state before implementation; lowering it later requires a governing decision.

## 6. Numbering, dependency, and register rules

- Deliverable IDs (`D1`, `D2`, ...) and Exit Gate IDs (`EG1`, `EG2`, ...) are
  cumulative within a plan and MUST NOT restart at phase boundaries.
- Published identifiers are immutable and MUST NOT be reused.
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

A packet MAY declare one immutable Evidence Context containing plan path and
revision, tested commit, image digest when applicable, target identity, capture
window, captured-by identity, and retention. An evidence item inherits those
fields only when it names that context; item-specific values are explicit
overrides. Deterministic validation and closure rendering MUST resolve every
item to the complete provenance above and reject missing or conflicting
values. Historical flat manifests remain valid under their governing version.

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

This section is the single authoritative hardening loop for code, tests,
manifests, automation, policy, and evidence. Builder self-check, independent
verification, Tier 2 adversarial review, Candidate Review, and security review
are stages of this loop; they are not additional copies of it. Sections 14 and
18 assign actors, independence, and tier caps without redefining the loop.

1. Analyze for concrete security, correctness, concurrency, recovery,
   idempotency, dependency, and evidence weaknesses.
2. Fix each finding at the owning layer.
3. Attack the fix directly; rerunning only the happy path is insufficient.
4. Re-identify weaknesses introduced or exposed by the fix.
5. Stop when a full fresh pass finds nothing material, or after five
   iterations. A packet that opts into the Agent-Team profile applies the tier
   caps and stop codes in Sections 14, 18 and 21 instead of the five-iteration
   default; those sections assign caps and actors and do not redefine the loop.
   The iteration count and finding history belong to the packet and its
   change, not to a reviewer or session: they are cumulative across reviewers,
   candidate SHAs and `BLOCKED_FINDINGS` returns, and a new reviewer does not
   reset them. At a cap, report every remaining finding and do not silently
   close through it. A repository owner may explicitly authorize a higher cap for one
   recorded review; that exception does not change the default or erase prior
   history.

Every iteration record MUST identify the finding, affected path/section, fix,
attack or mutation attempted, result, and remaining risk. “No finding” is a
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

- the selected full or compact profile, compact-admission rules, and exact
  maturity definitions;
- cumulative, unique, contiguous D/EG identifiers and valid dependencies;
- phase ownership and Exit Gate coverage;
- one row per expanded unit, resolving links, and supported closure claims;
- required evidence fields and allowed proof classes;
- PR maturity claims backed by target-bound evidence; and
- compatibility pointers that contain no independent policy.

Validator tests MUST include full and compact passing fixtures and mutations
for a compact packet with a trust-boundary change, migration, multiple rollback
boundaries, missing maturity state or `N/A` reason, unresolved evidence
context, protected-path downgrade without independent review, and a weakened
protected gate.

Every validator change MUST include a passing baseline and at least one
mutation/negative test proving that the new rule fails closed. Validators MUST
produce the same result from a clean checkout with the same inputs, MUST NOT
depend on chat state, local absolute paths, wall-clock ordering, or network
availability unless the check is explicitly a live proof, and MUST be safe to
rerun without changing repository or target state.

Branch protection MUST require these checks and independent ownership review
for changes to this standard, its validators, or governance adapters.

## 12. Canonical plan and phase profiles

Use the full profile in Section 12.1 unless every compact-admission condition
in Section 4 is affirmatively satisfied. In a multi-phase full plan, repeat
Sections 1–16 for every phase while keeping D/EG numbering cumulative. Replace
every placeholder; do not delete required sections.

### 12.1 Full canonical scaffold

```markdown
# [Plan or Phase Name]

## Document Control

| Field | Value |
| --- | --- |
| Status | `DRAFT` / `PROPOSED` / `APPROVED` / `ACTIVE` / `COMPLETE` / `SUPERSEDED` |
| Plan ID | [stable repository-unique identifier] |
| Plan revision | [version or immutable revision] |
| Standard version | `VERIDEX-PLAN-STANDARD` 3.0.0 |
| Profile | `Full` |
| Owner | [accountable owner] |
| Approver | [approval authority or `Pending`] |
| Created | [YYYY-MM-DD] |
| Last revised | [YYYY-MM-DD] |
| Target | [environment or `Not applicable`] |
| Governing decisions | [references] |
| Parent plan/register | [reference or `None`] |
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
| D1 | [observable result] | [type] | [owner] | [path] | [IDs or `None`] | [A/B/C] | [S/M/L] | [independent role] | [tests] | [state] | [EG] | [artifact/proof class] | [method] | [condition] |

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
materiality rubric, reviewer tier, stop codes, authorization boundaries,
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
| EG1 | [falsifiable assertion] | [D/INV] | [state] | [test/probe] | [proof class] | [threshold] | [path] | [revision/target/config/dependency triggers] | `PENDING` / `PASS` / `FAIL` / `BLOCKED` |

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

### 12.2 Compact canonical scaffold

Use this profile for exactly one unit and one coherent deliverable only after
the fail-closed admission in Section 4 passes.

```markdown
# [Compact Unit Name]

## Document Control

| Field | Value |
| --- | --- |
| Status | `DRAFT` / `PROPOSED` / `APPROVED` / `ACTIVE` / `COMPLETE` / `SUPERSEDED` |
| Plan ID | [stable repository-unique identifier] |
| Plan revision | [version or immutable revision] |
| Standard version | `VERIDEX-PLAN-STANDARD` 3.0.0 |
| Profile | `Compact` |
| Compact admission | `PASS` — [checklist evidence] |
| Risk tier | `B` |
| Agent-Team profile | [`Not used` or `Used`] |
| Protected-path review | [`Independent: <review reference>` or `N/A: <reason>`] |
| Owner | [accountable owner] |
| Approver | [approval authority or `Pending`] |
| Created / revised | [YYYY-MM-DD / YYYY-MM-DD] |
| Parent plan/register | [reference or `None`] |
| Parent identifiers | [`Parent D<n> / EG<n>` mapping this packet's D1/EG1, or `None`] |

Risk tier is `B` or `C`; Tier A work MUST use the full profile (Section 14).

Each Document Control and checklist row appears exactly once, with
case, spacing and invisible-character variants of a label counting as the same
label. Evidence cells are concrete, never placeholders, and a deliverable table
holds exactly one row, `D1`. The Evidence
Context line appears exactly once, on one line, and every evidence row cites
its context ID.

### Compact Loop Charter

[When Agent-Team profile is `Used`, one line per term as `term: value` for:
frozen packet revision, risk tier, model classes, protected gate tests, path
ownership, loop caps, reviewer tier, stop codes, authorization boundaries.
Otherwise `Not applicable — <reason>`.]

### Compact Admission Checklist

| Condition | Required answer | Evidence |
| --- | --- | --- |
| Deliverables | `One` | [D1] |
| Rollback boundaries | `One` | [boundary] |
| New architecture | `No` | [inspection] |
| Trust-boundary change | `No` | [inspection] |
| Migration | `No` | [inspection] |
| Durable-state transition | `No` | [inspection] |
| Destructive operation | `No` | [inspection] |
| Material cross-service contract | `No` | [inspection] |
| Dependencies at required maturity | `Yes` | [evidence] |
| Tier A impact (Section 14) | `No` | [inspection] |

## 1. Objective and Scope

- Outcome: [one observable result].
- In scope: [included work].
- Out of scope: [excluded work].
- Admission basis: one deliverable, one rollback boundary, no new architecture,
  trust boundary, migration, durable-state transition, destructive operation,
  or material cross-service contract; dependencies already meet required
  maturity.

## 2. Preconditions and Invariants

- Preconditions: [dependency and required maturity].
- Invariant: [claim] — negative test or alternative validation: [method].

## 3. Deliverables

| ID | Outcome | Owner | Type/path | Dependencies | Tests | Maturity transition | Exit Gate | Evidence | Rollback | Closure condition |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| D1 | [observable result] | [owner] | [type/path] | `None` | [positive, named negative, applicable failure test] | [state] | EG1 | [artifact/proof class] | [one boundary] | [condition] |

## 4. Capability Maturity

- **Specified:** present in the architecture.
- **Coded:** substantive source exists.
- **Declared:** GitOps manifests exist and are reachable from a parent application.
- **Reconciled:** an Argo CD `Application` exists in the target cluster.
- **Running:** desired workloads are available and Services have ready EndpointSlices.
- **Verified:** the unit-specific functional and failure tests pass with retained evidence.

| Capability | Applicable chain | Required state | Effective maturity | N/A states and reason | Evidence |
| --- | --- | --- | --- | --- | --- |
| [capability] | [ordered applicable states] | [state] | [state] | [`<State>: <reason>; ...` naming every omitted state, or `None`] | [paths] |

## 5. Failure, Security, Risks, and Rollback

- Failure/retry/recovery: [affected behavior and owner].
- Security/privacy: [affected boundary or unchanged referenced control].
- Observability: [signal and threshold, or justified N/A].
- Rollback trigger/authority/method/verification: [details].
- Residual risk: [risk, owner, expiry, authorization, or `None`].

## 6. Exit Gates

| ID | Assertion | D/invariant | Maturity transition | Method/command | Proof class | Pass threshold | Evidence | Validity/revalidation triggers | Result |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| EG1 | [falsifiable assertion] | D1/[invariant] | [state] | [test/probe] | [proof class] | [threshold] | [path] | [triggers] | `PENDING` / `PASS` / `FAIL` / `BLOCKED` |

## 7. Evidence Manifest

Evidence Context: [context ID] — plan revision=[value]; tested commit=[value]; image digest=[value or N/A]; target identity=[value or N/A]; UTC window=[value]; captured by=[value]; retention=[value]

| Evidence | D/EG | Context | Proof class | Commands | SHA-256/immutable ID | Result | Limitations/overrides |
| --- | --- | --- | --- | --- | --- | --- | --- |
| [path] | D1/EG1 | [context ID] | [class] | [invocation] | [hash/ID] | `PASS` / `FAIL` / `PARTIAL` | [limits/overrides] |

- Mandatory Exit Gates: [results].
- Required maturity: [met/not met].
- Rollback viability: [result/evidence].
- Readiness: `OPEN` / `BLOCKED` / `READY_FOR_CLOSURE`.
- Closure record: [path or `Not yet created`].
```

### 12.3 Canonical closure-record scaffolds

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

A compact closure record MAY replace the full capability table with the
compact table from Section 12.2 and MAY use the packet's resolved Evidence
Context. It MUST otherwise contain every field and subsection above, including
review independence, Gate results, rollback, residual risks, limitations, and
the accountable verdict.

## 13. Compatibility paths

`docs/planning-standard.md` remains as a pointer only, because released plans
cite it. It MUST NOT contain independent requirements. The former
`docs/templates/plan-and-phase-template.md` remains a compatibility pointer;
its authoritative full and compact scaffolds are in Section 12. New policy and
scaffold changes belong only in this document.

### 13.1 Version transition and rollback

- A packet approved under 2.0.x remains governed by 2.0.x for that approved
  revision. Its first material revision after this version is `ACTIVE` uses
  this version.
- A review begun before activation continues under the review cap in force
  when it began. Its iteration history and count carry over and are not reset.
- The validators reject `Profile: Compact` while this standard's Status is not
  `ACTIVE`, so no compact packet can pass CI before activation, and the
  Section 12.2 scaffold is inert until then.
- Reverting this version after any compact packet has merged requires the same
  change to convert each such packet to the full profile, or to mark it
  `SUPERSEDED` with a link to its replacement, so no merged packet fails the
  restored validators.

## 14. Agent-Team risk tiers

The Agent-Team Execution Profile is optional. Human and single-agent execution
remain conformant when they satisfy Sections 1–13. A packet opts into this
profile through Section 8.7 of its plan.

Tier A MUST use the full profile. Tier B and material Tier C work MAY use the
compact profile only after Section 4 admission passes, declaring its tier and
Agent-Team profile in the compact Document Control and, when the Agent-Team
profile is used, its Loop Charter in the compact scaffold. Tier C work that creates
or materially revises no plan or phase MAY continue to use only a PR
description. Profile changes representation depth, not maturity truth,
evidence integrity, independent approval, rollback, or closure requirements.

| Risk tier | Typical scope | Builder self-check | Tier 2 adversarial review | Security review |
| --- | --- | ---: | ---: | --- |
| A | Authentication, authorization and tenancy, secret custody, durable-data persistence, migrations, CRDs and operators, cluster networking and network security, control plane and etcd, destructive recovery | Up to 5 iterations | Up to 11 iterations | Independent security-specialist pass required |
| B | Core services, APIs, business logic, non-destructive GitOps inside established boundaries | Up to 3 iterations | Up to 5 iterations | Required when security-relevant |
| C | Documentation, mechanical renames, low-risk tests or CI metadata | One pass | One independent pass; any material finding escalates to the Section 9 loop with the Tier B cap | Triggered by affected controls |

Tier A is determined by impact: creating or materially changing authentication
outcomes, authorization or privilege, tenant isolation or RLS, secret custody,
durable-data invariants and persistence, migrations, PV migration, stateful
failover, backup/restore, destructive recovery, CRD or operator behavior,
cluster networking (CNI, MTU, routing, ingress exposure), network security or
workload identity, control plane or etcd, or protected acceptance-test
semantics. Every high-risk trigger in the repository operating contract is
Tier A. Paths implementing those controls create a Tier A presumption.

#### Protected path patterns

A deliverable whose path matches any pattern below has a Tier A presumption.
The validators read this list and fail closed if it is missing or empty. A
compact packet with a matching path MUST carry `Independent: <reference>` as
its protected-path review; `N/A` is rejected. Patterns use `**` for any depth
and `*` within one path segment, match case-insensitively, and also match
everything beneath a directory they match.

- `ansible/**`
- `.github/**`
- `.claude/**`
- `AGENTS.md`
- `CLAUDE.md`
- `docs/plan-and-phase-standard.md`
- `docs/planning-standard.md`
- `docs/build-workflow.md`
- `scripts/lint-plan-*`
- `scripts/lint_plan_*`
- `scripts/lint-pr-governance.py`
- `scripts/check-build-phase-adapters.py`
- `gitops/bootstrap/**`
- `gitops/policies/**`
- `gitops/secrets/**`
- `kubernetes/cluster/**`
- `kubernetes/infrastructure/**`
- `kubernetes/platform/databases/**`
- `.sops.yaml`
- `**/*.sops.*`
- `**/*.enc.*`
- `**/migrations/**`
- `**/cilium/**`
- `**/*netpol*`
- `**/*network-polic*`
- `**/*rbac*`
- `**/*crd*`
- `**/*auth*`
- `**/*cnpg*`
- `**/*etcd*`
- `**/*longhorn*`
- `**/*nats*`
- `**/*redis*`
- `**/*minio*`
- `**/*temporal*`
- `**/*traefik*`
- `**/*migration*`
- `**/*cilium*`
- `**/*secret*`
- `**/*credential*`
- `**/*tenant*`
- `**/*kyverno*`
- `**/*k3s*`
- `**/*operator*`
- `**/*sops*`

#### Protected keywords

A compact deliverable row that names any word below, in any cell, is treated as
touching a protected path even when no path is given. The validators read this
list as well.

- `ansible`
- `cilium`
- `etcd`
- `cnpg`
- `longhorn`
- `rbac`
- `sops`
- `secret`
- `credential`
- `migration`
- `crd`
- `operator`
- `rls`
- `tenant`
- `netpol`
- `k3s`
- `kyverno`
- `traefik`
- `nats`
- `minio`
- `redis`
- `temporal`

A presumption is rebutted only by a recorded rebuttal in the plan, supported
by independent evidence (reviewer independence tier 2 or higher) that
enforcement and the boundary are unchanged and protected tests are not
weakened. A rebuttal assigns Tier B; it is not a tier lowering. Once a tier has
been assigned by an approved plan, a ledger decision, or a reviewer, lowering
it, including by a new rebuttal, requires a recorded owner-approved governing
decision. Any reviewer may raise risk, and a raise stands until the owner
decides otherwise.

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

Each run uses one immutable file per event under a run-specific evidence path.
A shared mutable run log is prohibited. Each event contains schema version,
plan/packet revision, run and sequence IDs, role, D/EG, input/output SHA, packet
hash, UTC time, status, prior-event hash, and evidence links.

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

- a complete fresh pass finds zero material findings;
- two consecutive passes produce only non-material findings;
- the same finding returns after two fixes (`BLOCKED_OSCILLATION`); or
- the Section 14 tier cap is exhausted (`BLOCKED_REVIEW_CAP`).

Security, correctness, data-loss, concurrency, recovery, authorization,
isolation, rollback, evidence-integrity, and medium-or-higher findings are
material. A Low finding is deferrable only when it affects no invariant, Exit
Gate, trust boundary, maturity claim, rollback, or required evidence.

A Tier B packet that reaches five iterations with a material finding MUST stop.
Continuing requires a recorded unit split, redesign, packet correction, or
owner-approved escalation. The prior history and count remain authoritative.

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
use Class L. The reviewer is a different model and is never weaker than the
Builder. Tier A security review uses a security-qualified Class L route. Two
failed self-checks or one confirmed material review defect escalates the Builder
one class for the remainder of the deliverable. Mid-deliverable downgrade is
prohibited.

Actual mappings live in a separately owned, validated routing file. Missing or
unavailable mappings block or use an explicitly approved equal/stronger route;
they never silently downgrade. Model credentials never appear in the mapping.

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
| `CHANGE_REQUEST` | Gate or approved semantics are defective/infeasible |
| `BLOCKED_ISOLATION` | Parallel path/resource collision exists |
| `BLOCKED_BUILD` | Builder self-check cap is reached |
| `UNCONFIRMED` | Finding cannot yet be reproduced |
| `BLOCKED_OSCILLATION` | Same finding returns after two fixes |
| `BLOCKED_FINDINGS` | A reviewer returned open material findings to the Builder before any cap; the candidate cannot be approved until a fresh review of a new exact SHA passes. The iteration count carries over (Section 9) |
| `BLOCKED_REVIEW_CAP` | The applicable tier review cap ends with material findings |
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
