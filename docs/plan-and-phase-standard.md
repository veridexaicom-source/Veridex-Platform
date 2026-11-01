# Canonical Plan, Phase, and Unit Build Standard

> **Precedence note (AOG-1).** `AGENTS.md` is now the agents operating guide (version 3.0). It ranks above this document (guide 1.2), and this document applies only where the guide is silent. A citation below of "AGENTS.md Section N" uses the numbering of AGENTS.md 2.1; read it through the "Citation redirect" table in `docs/governance/agent-entry-points.md`.

## Document control

| Field | Value |
| --- | --- |
| Standard ID | `VERIDEX-PLAN-STANDARD` |
| Version | `9.0.0` |
| Status | `ACTIVE` upon the repository owner's merge of this activation pull request; scoped exceptions are recorded only in the binding ledger rows |
| Owner | Platform Engineering |
| Approver | Repository owner, by merging the activation pull request under Section 12 |
| Created / revised | 2026-10-27 10:29 UTC / 2026-10-27 10:29 UTC |
| Effective date | UTC committer time of the owner-merged activation pull request |
| Supersedes | 7.0.0, preserved at [`archive/plan-and-phase-standard-7.0.0.md`](archive/plan-and-phase-standard-7.0.0.md); 9.0.0 keeps the template and profile files ending `-v6.md` unchanged; from activation 7.0.0 has no authority. The number 8.0.0 is not used: it belongs to the withdrawn `VERIDEX-PLAN-STANDARD-8-ACTIVATION` plan |
| Prior standard | [`archive/plan-and-phase-standard-7.0.0.md`](archive/plan-and-phase-standard-7.0.0.md) |
| Packet templates | [`templates/plan-and-closure-template-v6.md`](templates/plan-and-closure-template-v6.md) |
| Optional profile | [`governance/agent-team-execution-profile-v6.md`](governance/agent-team-execution-profile-v6.md) |

Version 9.0.0 keeps every 7.0.0 rule except one: it removes the limit of one
standard activation per calendar month. Version 7.0.0 kept every 6.0.0 packet
rule and made plan approval lighter: separate, smaller plan-review caps, finding
severities, one owner report in the plan's pull request, approval by a recorded
owner message, Tier B plan review for process-document plans, and short plans. The main document contains the rules
that every plan uses. Detailed forms live in the template file. Multi-agent
orchestration rules apply only when a packet opts into the optional
Agent-Team profile.

`MUST`, `MUST NOT`, `REQUIRED`, `SHOULD`, and `MAY` have their ordinary
normative meanings. Repository authorization rules remain in `AGENTS.md`; a
plan never authorizes a deployment, credential use, destructive test, merge,
exception, or closure.

## 1. Scope and authority

This standard governs new and materially revised plans, phases, and units.

- A material revision changes scope, architecture, dependencies, invariants,
  deliverables, maturity, Exit Gates, risk, evidence, or rollback.
- Historical plans and evidence remain unchanged. A successor links them.
- The parent plan owns the dependency graph, plan-wide invariants, identifiers,
  registers, and roll-up closure.
- A unit or phase packet owns its implementation detail, tests, evidence,
  rollback, and local closure criteria.
- A closure record owns the closure verdict. Status files, green CI, merged
  pull requests, and chat do not close work.
- Decisions belong in the repository's governing decision system. Plans link
  decisions rather than copying them as competing authority.
- Repository-resident references MUST use relative paths and resolve in a clean
  checkout. External records MAY use immutable URLs.

Use the templates linked in Document control. A required field may say `Not
applicable` only with a reason and the alternative control or proof.

Every packet's Document control records:

- **Created / revised** — the UTC date and time the packet was created and
  last revised, each written `YYYY-MM-DD HH:MM UTC`. Every revision updates
  the revised time, which is never earlier than the created time.
- **Planner / model** — the planner's identity and model. The Planner role
  MUST run on Claude Opus 5.5, model ID `claude-opus-5-5`. A packet planned
  on another model cannot be approved. If that model is unavailable,
  planning stops until it returns or the owner records an expiring
  exception in the decision ledger. This rule names the planner only: other
  roles' models stay optional provenance, and a plan reviewer may use the
  same model in a separate session.

Every packet has a `## Decisions` section with two parts:

- **Open Decisions** — decisions still to be made. Each has a `PD-<n>` ID, the
  question, its decider (the owner for anything `AGENTS.md` reserves to the
  owner), the deliverable, Exit Gate or UTC date it blocks, at least two
  options, the ramifications of each option (benefits, costs, risks, and
  how hard it is to reverse), and the recommended option with its reason.
  A recommendation is advice: it never decides, binds, or authorizes.
  Write `None open.` when there are none.
- **Closed Decisions** — decisions already made. Each records its `PD-<n>`
  ID, the question, the chosen option, who decided with the binding record
  (the decision-ledger row or its pull request where `AGENTS.md` requires
  one, otherwise the record of the choice), and the UTC date and time it
  closed. The binding record controls; the packet only points to it.
  Write `None closed.` when there are none.

A `PD-<n>` ID is unique within its packet and never reused. When a decision
is made it moves from Open to Closed with the same ID; it is never deleted.
Work that an open decision blocks does not start until that decision closes.
Write Document control and Decisions in plain Markdown with the template's
exact field names, headings and list markers: no HTML comments, raw HTML,
block quotes, link reference definitions, code fences, character entities,
backslash escapes or unusual spaces.

## 2. One-unit lifecycle

Build exactly one phase or unit per invocation. Every step is evaluated; a
step that cannot apply is recorded `N/A` with a reason and alternative proof:

1. **Select** — confirm the unit, target, owner, dependencies, decisions, risk,
   and authorization boundary.
2. **Expand** — create or refresh its packet, register row, capability list,
   deliverables, Exit Gates, evidence destinations, and rollback.
3. **Specify** — define architecture, contracts, invariants, failure behavior,
   security boundaries, observability, and falsifiable acceptance criteria.
4. **Code** — implement one independently reversible deliverable with positive,
   negative, and failure tests. Placeholders do not count.
5. **Declare** — add version-controlled desired state and prove parent
   reachability where GitOps applies.
6. **Reconcile** — retain target-bound Argo CD revision, sync, health, identity,
   and UTC evidence where applicable.
7. **Run** — prove availability, Jobs, probes, dependencies, and ready
   EndpointSlices where applicable.
8. **Verify** — run required functional, failure, retry, restart, duplicate,
   security, isolation, recovery, and rollback tests on the exact revision.
9. **Harden** — attack the change and its evidence, fix findings at the owning
   layer, and obtain the required independent reviews.
10. **Close** — apply Section 9 and create a separate closure record.

Do not omit applicable steps because later evidence passes. A regression or changed
revision returns each affected capability to the highest state still proved.

Expand packets just in time. Independent packet preparation or development MAY
run in parallel only when paths and mutable resources are disjoint. Promotion
and closure always follow the dependency graph and every recorded barrier.

## 3. Deliverables and identifiers

Each deliverable SHOULD fit one focused, independently reviewable pull request.
Split work that cannot be implemented, tested, and reversed independently.

Every deliverable records:

| Field | Required content |
| --- | --- |
| ID | Registered immutable `D.<SCOPE>.<n>` |
| Outcome | One observable result |
| Ownership | Accountable owner, owning layer, paths, and reconciler |
| Dependencies | Earlier IDs or `None` |
| Risk | Tier, security relevance, authorization boundary |
| Tests | Positive, negative, failure, retry/restart/duplicate as applicable |
| Maturity | Intended transition and required final state |
| Exit Gate | Falsifiable assertion and pass threshold |
| Evidence | Destination, proof class, validity, and revalidation triggers |
| IIR | Immutable, Idempotent, and Repeatable proof |
| Repair | Rollback or forward-repair method and verification |
| Closure | Exact completion condition |

Identifiers are registered before use in the parent plan's append-only
`<plan-stem>-id-registry.yaml`. Scopes are stable uppercase slugs. IDs are
unique, contiguous within a scope, never reused or renumbered, and remain in the
registry when withdrawn. Published 3.x identifiers remain valid aliases.
Dependencies point only to the same or an earlier phase and MUST be acyclic.
Every deliverable belongs to one phase and at least one Exit Gate.

Each parent owns one unit register. Every expanded unit has exactly one
positive-integer row with `Unit`, `Packet or record`, `Status`, `Effective
maturity`, `Last verified revision`, and `Updated (UTC)`. Status is `PLANNED`,
`ACTIVE`, `BLOCKED`, `CLOSED`, or `REOPENED`, supported by the linked packet,
status record, or closure record. `CLOSED` requires a closure record. Regression
changes status to `REOPENED` without rewriting history. Child closure does not
close a parent gate until every mandatory contributor passes.

The canonical register is the `## Unit Register` table in the parent packet or
its single linked `<plan-stem>-unit-register.md`. Validators MUST reject duplicate
unit numbers, invalid status, unresolved links, and unsupported transitions.

## 4. Capability maturity

Evaluate every material capability against all six cumulative states:

| State | Meaning | Minimum proof |
| --- | --- | --- |
| Specified | Present in the architecture | `static` architecture inspection plus independent adversarial plan-review record |
| Coded | Substantive source exists | source inspection and applicable `unit` tests |
| Declared | GitOps manifests exist and are reachable from a parent application | rendered/reachability `static` proof |
| Reconciled | An Argo CD `Application` exists in the target cluster | `live_runtime` observation of the identified target |
| Running | Desired workloads are available and Services have ready EndpointSlices | `live_runtime` observation of the identified target |
| Verified | The unit-specific functional and failure tests pass with retained evidence | Exit-Gate proof classes |

States cannot be skipped. Repository inspection cannot prove Reconciled,
Running, or live Verified. `N/A` is allowed only when a state cannot apply to
one capability, with a reason and alternative mechanism. It does not prove a
later state. The packet states the required maturity before implementation;
lowering it later requires a governing decision.

Effective maturity is the highest state in the ordered chain for which every
applicable state up to that point is proved. A justified `N/A` is removed from
that capability's applicable chain; it does not become proved and does not prove
any later state.

## 5. Evidence

Allowed proof classes are `static`, `unit`, `integration`,
`isolated_runtime`, and `live_runtime`. Never report a lower class as a higher
one.

Every retained evidence item records:

- packet path and revision;
- tested commit and image digest when applicable;
- target identity and UTC window;
- exact sanitized invocation;
- proof class, complete safe result, sanitization metadata, and verdict;
- limitations and retention; and
- SHA-256 or immutable location when needed.

Evidence contains no secrets or production tenant data. On unexpected
discovery, apply `AGENTS.md` stop-on-discovery: do not retain, repeat, or quote
the prohibited value. Synthetic, anonymized,
or irreversibly redacted fixtures are allowed when documented. Corrections
create successor evidence; they never rewrite retained output.

Every Exit Gate states its proof class, pass threshold, evidence destination,
validity, and revalidation triggers. A changed commit, artifact, target,
material configuration, dependency contract, or acceptance method invalidates
affected evidence unless the packet defines a narrower evidenced rule.

## 6. Failure, security, observability, and IIR

Before implementation, the packet defines:

- success, retry, timeout, duplicate, partial failure, restart, and recovery;
- durable state, transaction boundaries, ordering, and reconciliation owner;
- authentication, authorization, tenant isolation, secrets, network identity,
  privacy, abuse controls, and audit custody where applicable;
- SLIs, thresholds, alerts, dashboards, and silent-failure detection; and
- rollback triggers, authority, GitOps reversal, data compatibility, in-flight
  work, and rollback verification.

Tier A and security-relevant Tier B packets identify assets, trust boundaries,
abuse cases, and named bypass tests. Applicable tests include authentication,
authorization, cross-tenant read/write, replay, injection,
production-equivalent RLS/schema, secret scanning, supply-chain pins, rollback,
and recovery. Every software-enforceable security, governance, recovery, and
evidence invariant has a negative or mutation test proving failure when broken;
human/process controls use documentary and adversarial evidence.

Stateful work and each applicable `AGENTS.md` Section 12 trigger require an
exercised recovery test with dated evidence and one authoritative restore
mechanism per data set. Required owner authorization precedes authoring or
executing trigger work; the packet grants none.

Every deliverable proves:

- **Immutable** — released inputs, artifacts, migrations, IDs, and evidence are
  pinned or content-addressed; corrections create successors.
- **Idempotent** — retries, duplicates, restarts, and repeated application
  converge without extra durable effects.
- **Repeatable** — a clean checkout plus declared inputs reproduces the build
  and verification without chat, workstation-only state, or hidden manual work.

An inapplicable IIR property requires a reason, compensating control, owner, and
accepting Exit Gate. High-risk, destructive, live, or credentialed actions still
require the separate authorization defined in `AGENTS.md`.

## 7. Adversarial review

For every material change:

1. analyze security, correctness, concurrency, recovery, idempotency,
   dependency, rollback, and evidence weaknesses;
2. fix findings at the owning layer;
3. attack each fix directly;
4. look for new weaknesses introduced by the fix; and
5. stop on a clean independent Full Context Review or the applicable cap.

Builder and independent-review counts are separate, and plan review and build
review have separate caps. Plan review, before approval: Tier A up to 3 review
passes and 2 Planner revisions; Tier B up to 2 passes and 1 revision; Tier C 1
pass and no revision. Every Planner revision gets a review pass, so a plan is
approved only at a revision that a pass reviewed. For Tier A, the security role
reviews the first pass and confirms, in the final pass, that each security
finding it raised is resolved or proposed for acceptance; those security passes
are inside the plan-review cap. A Tier C plan escalated to Tier B keeps its
count and continues to the Tier B cap. Build review, of the candidate: Tier A 5
builder / 11 review, Tier B 3 / 5, and Tier C 1 / 1. Tier B pass 4 or 5 needs a recorded owner-approved reason. Every required security-specialist pass
is inside the applicable review cap but performed by its separate role; cap or
budget exhaustion never removes it, so reserve a pass or stop before
exhaustion. The counts follow the packet across sessions and reviewers. A packet
correction does not reset it. At a plan-review cap, the Planner stops and the
owner decides from the owner report below: approve the last reviewed revision
with the open findings accepted, allow one more revision and pass, or drop the
plan. For "approve with the open findings accepted", the Planner drafts one
acceptance row per open material finding in the plan's pull request, and the
owner's merge of that pull request binds them. At a build-review cap, stop and
report every open finding; only an owner-approved recorded split, redesign, or
higher cap creates a new boundary.

The first and final pass are Full Context Reviews of the frozen packet, complete
candidate diff, evidence, and finding history. Intermediate Delta Reviews MAY
cover the fix and every affected caller, consumer, contract, gate, and
invariant. The next pass MUST be full when a fix expands scope, touches a Tier A
area, or changes a protected gate, migration, or security control. Any byte or
packet change makes the verdict stale. The final Full Context Review uses a
fresh reviewer on the exact candidate and frozen packet. Fresh means it took
part in no earlier review pass for that change and authored none of the packet,
implementation, reviewed tests, or fixes. Unavailability needs a binding,
expiring owner exception.

A reviewer is a separate session from the Builder; the security reviewer is
separate from both when practical. Records bind identity/session, independence,
packet hash, and candidate SHA. Specified maturity requires an adversarial
plan-review record. A reviewer does not approve its own substantive change.
Every finding carries one severity, set by the reviewer who raised it:

- **high**: a reachable failure that breaks a security control, authorization,
  tenancy, secrets custody, data integrity or recovery, or an Exit Gate;
- **medium**: a reproducible violation of an invariant, trust boundary, or
  `MUST` that is limited in reach or has a workaround;
- **low**: a weakness or ambiguity with no concrete failure scenario; and
- **info**: wording or a note that needs no change.

A finding about security, authorization, tenancy, secrets, data loss, or a
Section 12 trigger is at least medium. Only the reviewer who raised a finding,
or a later reviewer, may lower its severity, with the reason in its review
record. A material finding is high or medium and must state a reproducible
failure scenario that violates an Exit Gate, invariant, trust boundary, security
control, or `MUST`; only a material finding blocks. Low and info findings are
listed in the owner report and do not block. A missing required gate is itself
a material planning defect. Unreproduced findings are retained as
`UNCONFIRMED` risks with an owner and expiry; an `UNCONFIRMED` finding rated
high still blocks until the owner accepts it. A material finding cannot close
until resolved or explicitly accepted.

For a plan, the owner's approval (`AGENTS.md`, Plan approvals and review
counts) acknowledges every finding in the owner report as the approval record
copies it; no separate acknowledgement row is needed. An approval whose report
lists an open material finding takes effect only when each acceptance row for
it binds.
For a build candidate, before PR opening, the human owner acknowledges every
Tier A material finding and every finding involving security, authorization,
tenancy, secrets, or data loss as a binding decision-ledger row. Acceptance is
always a binding decision-ledger row, added in the same pull request as the
plan or candidate it concerns; it names finding, scope, owner, expiry,
compensating control, and closure condition.

The Planner MUST put one owner report in the plan's pull request description
and keep it current until approval. It has two parts: first, every finding from
the reviews, ordered from most to least severe, each with its ID, severity, the
failure it describes, whether it is resolved, open, or proposed for acceptance,
and a link to the review record that raised it, with severity and status copied
from those records; second, every open decision, each with its options, the
ramifications of each option, and the recommended option with its reason. The
owner acknowledges findings and records decisions from this report, and the
approval record copies the report as it stands at approval.

The plan review confirms from session provenance that the Planner ran on
`claude-opus-5-5`, that every open decision gives real options, their
ramifications, and a recommendation, and that every closed decision cites a
binding record that exists and binds (an owner-merged ledger row where
`AGENTS.md` requires one).

Tier A and security-controlling paths require an independent security review.
The optional Agent-Team profile defines stricter roles, tier caps, budgets,
model classes, review routing, and stop codes without weakening this section. A
packet that opts into the profile uses the plan-review caps above for its plan
review; the profile's cap table governs its build review.

## 8. Machine enforcement

Machine-enforce every deterministic rule before this version becomes active.
Validators prove structure and binding, not semantic truth:

- required packet and closure fields;
- exact maturity states and allowed proof classes;
- registered, unique, immutable identifiers and acyclic dependencies;
- register links and supported closure claims;
- evidence fields and revision/target binding;
- review counts, pass type, stale-verdict detection, and applicable caps;
- declared risk enums, protected-gate ownership fields, distinct declared
  reviewer identities, resolvable immutable evidence/authorization references,
  required stage records, and mutation-test results;
- compatibility pointers that contain no independent policy; and
- the Section 1 packet fields: UTC created and revised times, the declared
  planner model, and the structure of open and closed decisions; and,
  against the plan's previous revision, that no decision ID is deleted or
  reused, no closed decision reopens, and the revised time moves forward.

Independent review or live evidence proves production equivalence, actual
independence, the planner's actual model, valid current-session
authorization, and recovery behavior.

Every validator change includes a passing baseline and a mutation that proves
the new rule fails closed. Validators are deterministic, offline unless the
check is explicitly live, safe to rerun, and independent of chat, absolute
paths, mutable wall-clock order, and undeclared workstation state.

Protected auth, tenancy, RLS, data-loss, migration, retry/idempotency,
backup/recovery, rollback, governance, and evidence gates require: a
specification owner independent of the feature Builder; a gate-test implementer
independent of both for Tier A and security-controlling gates; and an eligible
approver independent of the feature Builder and gate-test implementer. The
feature Builder MUST NOT author or modify the protected executable gate test.
Validators MUST reject those forbidden identity combinations. Branch protection MUST require these checks and independent
ownership review for this standard, validators, and adapters. Only the human
owner approves an exception, with scope, reason, expiry, gates, decision, and
closure event. No exception may fabricate evidence, skip maturity, bypass
authorization, or override safety/security constraints.

## 9. Closure

A phase or unit closes only when:

- every mandatory Exit Gate passes at its required proof class;
- every material capability reaches its required maturity;
- rollback or forward repair is viable and tested to the required risk;
- residual risks are explicit, owned, dated, and authorized;
- the Evidence Manifest is complete and revision-bound;
- the final independent review applies to the exact candidate;
- limitations state what the evidence does not prove; and
- no regression invalidates the result.

The separate append-only closure record contains identity, packet revision,
tested revision and target, maturity table, Exit Gate results, Evidence
Manifest, repair result, review record, authorized residual risks, limitations,
UTC verdict, and human repository-owner approval. Agents may draft technical
verdicts but cannot authorize closure or residual-risk acceptance. Child closure never implies parent
closure. A reopen record preserves rather than edits the earlier verdict.

## 10. Risk tiers

| Tier | Typical scope | Review requirement |
| --- | --- | --- |
| A | Auth, authorization, tenancy, secrets, durable data, migrations, recovery, CRDs/operators, networking, control plane, protected security/evidence gates | Plan: up to 3 review passes and 2 revisions, with the security role in the first and final pass. Build: up to 5 builder and 11 review iterations; independent security review required |
| B | Core services, APIs, business logic, established non-destructive GitOps boundaries, repository process documents | Plan: up to 2 review passes and 1 revision. Build: up to 3 builder iterations and 5 review iterations; security review when relevant |
| C | Documentation, mechanical changes, low-risk tests or metadata | One independent pass for the plan and one for the build; any material finding escalates to Tier B, keeping the count |

Impact determines tier. A reviewer may raise it. Lowering an approved tier
requires an owner-approved governing decision. A path-based Tier A presumption
may be rebutted only by independent evidence that enforcement, trust boundaries,
and protected tests are unchanged; the result is Tier B, never Tier C.

Every `AGENTS.md` Section 12 trigger and every security-controlling path is
Tier A, including networking/Cilium, etcd, named stateful persistence, PV
migration, CRDs/operators, cluster-scoped deletion, stateful failover,
auth/secrets, and the controls enumerated by `AGENTS.md` Section 14.

One exception applies to plan review only. A plan whose deliverables change
only repository process documents is Tier B for its plan review. It does not
qualify, and stays Tier A, when any deliverable changes: `AGENTS.md` Section 0,
4, 8, 12, 14 or 16, Governing Decisions, or Agent Merges; Section 7, 10 or 12
of this standard; any file under `scripts/` or `.github/`; the agent-contract
manifest; any pin; or any live security control (RBAC, RLS, admission policy,
TLS, network policy, workload identity, secrets custody, CODEOWNERS, or branch
protection). A plan that moves a pin never qualifies. Plans that together
change one control are tiered as one plan, so splitting a change cannot lower
its tier. A plan with a Section 12 trigger never qualifies.

## 11. Required artifacts

Use [`templates/plan-and-closure-template-v6.md`](templates/plan-and-closure-template-v6.md)
for:

- document control, including created and revised times and the planner model;
- the Decisions section, split into open and closed decisions;
- the sixteen-section plan, phase, or unit packet;
- the capability-maturity table;
- deliverable and Exit Gate tables;
- the Evidence Manifest; and
- the separate closure record.

Version 7.0.0 does not change the packet scaffold. A packet's Standard version
row names the scaffold it follows, so a packet written on this template keeps
declaring `VERIDEX-PLAN-STANDARD` 6.0.0 there until a later version changes the
template; its review and approval follow the version in force. The template and
profile headers that say `ACTIVE` with Standard 6.0.0 are read as the scaffold
of the version in force.

Store each new plan, phase, or unit packet as
`docs/plans/<plan-id-in-lower-case>.md` ([`plans/README.md`](plans/README.md));
its review records and other evidence go in `docs/evidence/<plan-name>/`.
Plans written before that folder existed stay where they are.

Use [`governance/agent-team-execution-profile-v6.md`](governance/agent-team-execution-profile-v6.md)
only when the packet explicitly opts into that profile. Otherwise Sections
1–10 and 12 govern without orchestration, model-routing, or economic-budget
requirements.

Keep a plan short; about 150 lines is the target. Any tier MAY mark a template
section that truly does not apply `N/A` in one line, with a reason and
alternative proof. Security, stateful, migration, recovery, tenancy, or
Section 12 triggers disable this shortcut for the sections they touch.
Section 12 and security-controlling paths classify as Tier A; the plan-review
exception of Section 10 never applies to them. Revision history holds one line per
revision; review detail lives in the review records, not the plan.

## 12. Versioning and activation

A normative requirement, maturity definition, lifecycle transition, evidence
field, required packet/closure field, or closure rule change increments the
major version. Compatible guidance increments the minor version. A clarification
that changes no obligation increments the patch version.

A later version becomes active only when one activation pull request:

1. sets its status to `ACTIVE`; effective time is automatically the UTC
   committer time of that merge on the protected default branch;
2. appends the binding decision-ledger row;
3. includes every validator required by Section 8 with passing mutations;
4. updates `docs/build-workflow.md`, `AGENTS.md`, adapters, and every document
   that restates a changed rule;
5. explicitly preserves/adopts every optional-profile role in its binding row;
   and
6. is independently reviewed and merged by the repository owner.

Before that merge, this file has no authority and 7.0.0 remains active. The
owner's merge is the activation event; an agent MUST NOT merge this activation
pull request.
Packets use the version in force at their latest approval. An unchanged
candidate review finishes under the version in force at its first pass. A
material packet or candidate revision after activation moves to 9.0.0 unless a
recorded transition exception says otherwise; counts and finding history carry
forward rather than reset. Historical identifiers and
evidence remain valid through registered aliases and explicit provenance.

A version may be activated at any time; there is no limit on how many
activations happen in a month. Each activation still meets every step above.
An approved packet that is being built, not revised, keeps the
version it was approved under through build and closure.

Rollback of an activated standard is a reviewed successor decision and change;
do not erase or rewrite the activation record.
