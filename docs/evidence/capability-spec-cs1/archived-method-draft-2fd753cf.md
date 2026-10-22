<!-- ARCHIVED RECORD, NOT ADOPTED. Byte copy of docs/capability-specification-method.md at commit 2fd753cf (draft pull request #716, closed unmerged on 2026-10-22). Only this comment was added. EG1 review pass 5 failed (F-32, F-33), so D1 stopped for good under row O104 item (4). This is not the repository's capability specification method and nothing may cite it as one. It is kept so that packet CS-1b can start from it. -->

# Capability Specification Method

## Document control

| Field | Value |
| --- | --- |
| Method ID | `CAPABILITY-SPEC-METHOD` |
| Version | `1.0.0` |
| Status | Guidance. Optional for every plan and packet until a separate 6.0.0 plan of the standard says otherwise |
| Owner | Platform Architecture |
| Governing plan | `CAPABILITY-SPEC-METHOD-PLAN` revision 2.3.2, deliverable D1, Exit Gate EG1 ([commit `272cec4f`](https://github.com/veridexaicom-source/Veridex-Platform/blob/272cec4fa403e165dff04ed440809deee10f7184/docs/capability-specification-method-plan.md)); approved for build by ledger row O101 |
| Standard baseline | [`evidence/capability-spec-cs1/standard-baseline.md`](evidence/capability-spec-cs1/standard-baseline.md) (standard 5.0.0, Sections 2, 3, 4 and 9) |
| Authority | Below [`plan-and-phase-standard.md`](plan-and-phase-standard.md) and [`../AGENTS.md`](../AGENTS.md). If this method conflicts with either, they control, and the conflict is reported |

## 1. Purpose

Standard 5.0.0 Section 2 step 2 (Expand) asks each packet for a "capability
list" but does not say what goes in it or how to choose it. This method is one
way to produce that content. It takes the needs written in source documents
and turns them into **features** and **functions**, each function with exactly
one owning unit, a contract and its dependencies. It also produces a trace from
every function back to the need it serves.

The method gives advice. It never approves scope: the approved packet decides
what a unit builds. It also makes no maturity claim. How far a function is
built is shown only by the maturity evidence of the packet that builds it.

## 2. Terms

### 2.1 Standard terms used unchanged

These terms keep the exact meaning that `docs/plan-and-phase-standard.md` and
`AGENTS.md` give them, and this method does not redefine them: capability,
material capability, the six maturity states (Specified, Coded, Declared,
Reconciled, Running, Verified), effective maturity, plan, phase, unit, packet,
deliverable, Exit Gate, closure and closure record. The standard uses
"owner" for the repository owner and for the accountable owner of a unit or
deliverable; this method keeps both meanings and never uses "owner" alone for
the unit that builds a function, which it calls the "owning unit".

Some words this method uses also appear in the standard with another sense.
Here they always carry the sense of Section 2.2: "source" means a document
that states needs, not source code; "dependency" means an edge between two
functions, not an ordering between deliverables or phases; "contract" means a
function's promise, not the standard's dependency contracts between units;
"trigger" means what starts a function, not a Section 12 trigger area of
`AGENTS.md`; "job" is a function kind, not a Kubernetes Job; "frozen" applies
to a trace, not to the standard's frozen packet; and "feature" means a group
of source needs, not a feature branch or a feature Builder.
The unit states this method reads (`WITHDRAWN` and the others) are those of
`docs/verification/units.yaml`; they are not the standard's unit register
status values, which still govern packets. The function kind
"reconciliation" names runtime behaviour that a unit builds; it is unrelated
to the standard's lifecycle step Reconcile and maturity state Reconciled.

"Capability list" is the item that standard Section 2 step 2 names; Section 7
of this method shows how its output can fill it.

### 2.2 Terms this method adds

| Term | Meaning in this method |
| --- | --- |
| Source | A document that states needs, such as a gap analysis, a product plan or an architecture record. |
| Source register | The list of sources one run of the method uses, each with a content address (Step 1). |
| Source need | One need stated in a source, under the source's own identifier where it has one (for example gap `F5`). |
| Feature | A user-visible or operator-visible outcome that groups one or more source needs. A feature has no owning unit; its functions do. |
| Function | One unit of behaviour that a single unit builds and runs, of exactly one function kind. Its kind is fixed by its trigger (Step 3). Two functions are the same function when they have the same owning unit, the same kind and the same recorded interface (Step 3), whatever feature they are listed under; the method keeps only one of them, under one feature, and any other feature that needs it writes `none` for that kind in Step 3, naming the kept function as the reason. Functions of different units may share an interface (for example, two units consuming one event subject, or two units with jobs on the same schedule) and stay distinct, except for a **unique interface**: an API's operation and path, a UI's route and action, or a reconciliation's desired-state object. Only one function in the whole catalog may have a given kind and unique interface. |
| Trigger | What starts a function: a request, a delivered event, a schedule or trigger, a difference between desired and observed state, a user action on a screen, the need to announce a change by emitting an event, or a call from another function. |
| Interface | The exact thing that starts one function and names it, recorded in Step 3: for an API, its operation and path, or its operation name when another function calls it directly; for an event consumer, its stream, subject and consumer name; for an event producer, its stream, subject and the change it announces; for a job, its job name and schedule or trigger; for a reconciliation, the desired-state object it converges; for UI, its route and action; for a transformation, the calling function, the input type and the output type. |
| Function kind | One of: **API** (a request-response operation), **event producer**, **event consumer**, **job** (scheduled or triggered batch work), **reconciliation** (compares desired and observed state and converges them), **UI** (a user-facing screen or action), **transformation** (turns one input into one output, such as a conversion or extraction). The governing plan lists "event producer or consumer" as one kind; this method splits it into two because their contracts need different fields (Step 5), and the catalog schema (D2) carries the same seven kinds. |
| Owning unit | The single unit number from `docs/verification/units.yaml` that builds and runs a function. |
| Approved | A record that binds under the `AGENTS.md` section "Governing Decisions": a decision-ledger row that the repository owner merged, or a plan whose approval such a row records. A draft plan, a proposed revision, or a ledger row that an agent merged (a record only) is not approved. |
| Owner basis | `adopted` when an approved record assigns the owning unit; `proposed` when no approved record does yet. A proposed owner is not a decision. |
| Owner source | For owner basis `adopted`: the approved record and the place in it that assigns the owning unit (a path and section of an approved plan, or a ledger decision ID). For `proposed`: the reason that unit is the most likely owner. |
| Contract | What a function promises: its interface and its transaction, idempotency, ordering and recovery behaviour (Step 5). Either a repository path, or `open` with a reason. |
| Dependency | A directed edge from one function to another function it needs at run time or build time. |
| Listing status | Whether a feature or function is listed for use: a feature's disposition (`adopted`, `proposed`, `deferred`, `out_of_scope`, `withdrawn`) and a function's status (`active`, `deferred`, `withdrawn`). Listing status is not a maturity state, a unit state or a completion claim. |
| Trace row | One row per function that links it back to its source need and forward to the deliverables and Exit Gates that build it (Step 7). |
| Frozen trace | The set of trace rows at one named repository revision (Step 8). |
| Compare | Step 8's check of a trace against the previous frozen trace and the catalog. The governing plan names Step 8 "Reconcile and freeze"; this method calls it "Compare and freeze" so that it does not reuse the standard's lifecycle step Reconcile, which means Argo CD evidence. |

## 3. The eight steps

Run the steps in order. Each step names its inputs and outputs and ends with a
check that passes or fails. A failed check stops the run at that step until the
cause is fixed. A failure cannot be waived by recording it: a later step never
starts from a failed one.

### Step 1. Pin sources

- **Inputs:** the documents that state the needs in scope.
- **Do:** give each source one register row: a source ID, a repository path or
  an external reference, a content address, the revision, and an approval
  status. For a repository file the content address is its Git blob ID at a
  named commit. For an external document it is the SHA-256 of the exact copy
  read, or `none` with the reason the copy cannot be held. Approval status is
  `approved` (name the approving record), `proposed` or `unknown`.
- **Output:** the source register.
- **Check:** every repository file has a Git blob ID that is that file's blob
  at the named commit (`git rev-parse <commit>:<path>` gives the same ID), and
  every external document has a SHA-256 or `none` with a reason. A repository
  file without a blob ID, or with a blob ID that does not match, fails, and so
  does any row with neither. External documents may have `none` because the
  method and the catalog never open them; they are cited, not read by tools. A
  source with approval status `proposed` or `unknown` never produces a feature
  with disposition `adopted` (Step 2).

### Step 2. Enumerate features

- **Inputs:** the source register; each source's needs.
- **Do:** list each source need under its own identifier. Group needs into
  features. Give each feature a stable ID, a title, the source needs it covers,
  the source register row of each of those needs, and a disposition. Disposition `adopted` requires an
  approved source that adopts the need. Record `deferred`, `out_of_scope` and
  `withdrawn` with the reason the source or a decision gives.
- **Output:** the need list and the feature list.
- **Check:** every source need maps to at least one feature, and every feature
  covers at least one source need. A need with no feature, or a feature with no
  need (an orphan), fails. A feature marked `adopted` fails unless every
  source need it covers comes from an `approved` source that adopts that
  need; a feature with any need from a `proposed` or `unknown` source may be
  `proposed`, `deferred`, `out_of_scope` or `withdrawn`, never `adopted`. A
  feature that covers needs from more than one source lists every source
  register row.

### Step 3. Enumerate functions per feature

- **Inputs:** the feature list.
- **Do:** for each feature that is `adopted` or `proposed`, go through all seven
  function kinds. For each kind, either list the functions of that kind the
  feature needs, or write `none` and why. Record each function's trigger and
  take its kind from this table:

  | Trigger | Kind |
  | --- | --- |
  | A request, including a call from another function that writes state or emits an event | API |
  | A delivered event | Event consumer |
  | A schedule or a trigger that is not a request, an event, a user action or a difference between desired and observed state | Job |
  | A difference between desired and observed state, even when it is checked on a timer | Reconciliation |
  | A user action on a screen | UI |
  | The need to announce a change by emitting an event | Event producer |
  | A call from another function, with no side effect (it writes no state and emits nothing) | Transformation |

  Behaviour that has two triggers (for example: consume an event, convert it,
  then store or emit the result) is split into one function per trigger,
  linked by dependencies (Step 6). Give each function a stable ID, a title,
  its feature, its trigger, its kind, its interface (Section 2.2) and its
  listing status: `active`, or `deferred` or `withdrawn` with a reason.
- **Output:** the function list (ID, title, feature, trigger, kind, interface,
  listing status) and, per feature, a kind table with seven rows.
- **Check:** every `adopted` or `proposed` feature has a complete kind table
  (seven rows, each a function or `none` with a reason) and at least one
  function, or a recorded reason why it has none. Every feature ID and function
  ID is unique. Every function has one trigger, and its kind is the kind the
  table gives for that trigger; a function recorded under another kind (for
  example, an event consumer recorded as a transformation) fails, and so does
  a transformation that writes state or emits an event. A reviewer judges the
  recorded trigger against the function's described behaviour. Every function
  has an interface, never `open`, and no two functions share a kind and a
  unique interface (Section 2.2), whatever their feature. Every function has a listing status, and `deferred` or
  `withdrawn` has a reason. A function with
  listing status `active` sits under a feature whose disposition is not
  `withdrawn` or `out_of_scope`; one that does fails. A reviewer judges each
  `none` reason: it must name why the feature needs no function of that kind,
  and a bare `n/a` fails. The check does not depend on APIs: a feature with no
  API passes when its other kinds are recorded.

### Step 4. Assign one owning unit per function

- **Inputs:** the function list; `docs/verification/units.yaml`; approved plans
  and ledger decisions that assign work to units.
- **Do:** give each function exactly one owning unit, an owner basis and an
  owner source. For owner basis `adopted`, the owner source is the approved
  record and the place in it that assigns this function, its feature or the
  source need it serves to that unit. For `proposed`, the owner source is the
  reason that unit is the most likely owner. If two units could own a
  function, split it into one function per unit, each with its own interface,
  linked by a dependency (Step 6), or choose one unit and record why. If no
  record assigns an owner, name the most likely unit with owner basis
  `proposed`.
- **Output:** the owner assignment for each function.
- **Check:** each function has exactly one owning unit, and that unit exists in
  `units.yaml` with a state other than `WITHDRAWN`. A function with no owning
  unit (ownerless) fails, and so does an owning unit written as `open`: if no
  record assigns a unit, the function gets a `proposed` owner, never none. A
  function with two owning units fails. Owner basis `adopted` fails unless its
  owner source is approved and names this unit for the function, its feature
  or its source need. Owner basis `proposed` fails without a reason.

### Step 5. Specify contracts

- **Inputs:** the owned function list; existing interface documents.
- **Do:** write each function's contract with the fields that every kind needs
  plus the fields of its kind (table below), or mark the contract `open` and
  give the reason.

  | Kind | Kind-specific fields |
  | --- | --- |
  | All kinds | Transaction boundary (what commits together); idempotency (what a repeat does); ordering (what order is assumed or guaranteed); recovery (what happens after a crash or restart, and who retries) |
  | API | Operation and path; inputs; outputs; errors; authentication and authorization; tenant scope |
  | Event producer | Subject or stream; payload schema; when it is emitted relative to the transaction; delivery assumption |
  | Event consumer | Subscription; idempotency key; duplicate handling; handling of a message that keeps failing. Consumers assume at-least-once delivery, never exactly-once (`AGENTS.md` Section 7) |
  | Job | Trigger or schedule; timeout; retry; overlap rule (what happens if a run is still going) |
  | Reconciliation | Desired-state source; observed-state source; how it converges; what it does on drift |
  | UI | Route or entry point; user actions; the functions it calls; accessibility target |
  | Transformation | Input; output; determinism; behaviour on bad input |

- **Output:** one contract per function: a repository path, or `open` with a
  reason.
- **Check:** every function has a contract or `open` with a reason, and every
  contract that is not `open` is a path tracked at a named commit and has every
  field its kind requires. A path that is not tracked at that commit, or a
  missing field, fails.

### Step 6. Record dependencies

- **Inputs:** the owned functions and their contracts.
- **Do:** for each function, list the functions it depends on, by ID. Where a
  function needs behaviour that another unit owns, record a dependency on that
  unit's function; never copy the function into the depending unit.
- **Output:** the dependency edges.
- **Check:** every dependency names an existing function; the edges form no
  cycle; no edge gives a function a second owning unit; an `active` function
  depends on no `withdrawn` function; no two functions are the same
  function (Section 2.2): two functions of one owning unit with the same kind
  and interface fail, under the same feature or under different features,
  and two functions of any units with the same kind and unique interface
  fail;
  and every function that a contract names as called or used appears as a
  dependency of the function whose contract names it. A dependency on an
  unknown or withdrawn function, a cycle, a duplicated function, or a called
  function missing from the dependencies fails. Functions of different units
  that share an interface that is not unique (such as one event subject) pass.

### Step 7. Build traceability

- **Inputs:** the outputs of Steps 1 to 6; the packet's deliverables and Exit
  Gates, where they exist.
- **Do:** write one trace row per function in the format of Section 5.
- **Output:** the trace.
- **Check:** every function has exactly one trace row. Function, feature,
  feature disposition, trigger, kind, interface, listing status, source needs, source register row, owning unit, owner basis and owner
  source are always set and are never `open`. Contract, deliverables and Exit
  Gates are set or `open` with a reason, and dependencies are listed or
  `none`. Each value equals the output of the step that produced it: trigger,
  kind, interface, listing status and feature from Step 3, feature disposition
  and source needs from Step 2, owner fields from Step 4,
  contract from Step 5, dependencies from Step 6. A missing row, a second row
  for one function, an empty field, `open` in a field that must be set, or a
  value that differs from its step's output fails.

### Step 8. Compare and freeze

- **Inputs:** the trace; the previous frozen trace for the same scope, if any;
  the catalog in `docs/capabilities/` once it exists.
- **Do:** compare the trace with the previous frozen trace and the catalog.
  Explain every difference, including every change of a function's listing
  status or a feature's disposition: a new need, a changed source, a decision, or a correction. A function's kind and feature never change, even as a
  correction: the old function is withdrawn and a new one is added. Record
  the repository revision the trace is frozen at.
- **Output:** the frozen trace and its revision.
- **Check:** a rerun of Steps 1 to 7 on unchanged inputs gives the same IDs,
  the same mapping, the same function listing statuses and the same feature
  dispositions, or each difference is explained. A feature whose disposition
  changed is a difference even when none of its functions changed. A reviewer judges each
  explanation: it must name the new need, changed source, decision or
  correction, and a bare "updated" fails. An unexplained difference fails. An
  ID that was renumbered, reused for something else, or removed fails; a
  withdrawn item keeps its ID with listing status `withdrawn`. A changed kind
  or feature fails, and so does a frozen trace with no recorded revision.

## 4. Function template

Copy this block for each function. Field names in the catalog are fixed by the
catalog's own schema; this template carries the same content in prose form.
The catalog may hold fields that only its tools use (such as a change
reference); they are not part of the method.

```markdown
#### <function ID>: <title>

| Field | Value |
| --- | --- |
| Feature | <feature ID> |
| Trigger | <request, delivered event, schedule or trigger, state difference, user action, announce a change, or call from another function> |
| Kind | <the kind Step 3's table gives for the trigger> |
| Interface | <the exact operation and path (or operation name for a direct call); stream, subject and consumer name; stream, subject and announced change; job name and schedule; desired-state object; route and action; or caller, input type and output type; never open> |
| Owning unit | <exactly one unit number; never open> |
| Owner basis / owner source | <adopted: approved record and the place that assigns it> or <proposed: the reason> |
| Listing status | <active, or deferred or withdrawn with the reason> |
| Source needs | <source need IDs> |
| Contract | <repository path, or "open: <reason>"> |
| Transaction boundary | <what commits together> |
| Idempotency | <what a repeat does> |
| Ordering | <assumed or guaranteed order> |
| Recovery | <after a crash or restart; who retries> |
| Kind-specific fields | <the fields Step 5 lists for this kind> |
| Dependencies | <function IDs, or "none"> |
```

## 5. Traceability format

One row per function. Only the Contract, Deliverables and Exit Gates cells may
hold `open: <reason>`; every other cell is always set, and an empty cell fails
Step 7.

| Function | Feature | Feature disposition | Trigger | Kind | Interface | Listing status | Source needs | Source register row | Owning unit | Owner basis | Owner source | Contract | Dependencies | Deliverables | Exit Gates |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `<function ID>` | `<feature ID>` | `<adopted, proposed, deferred, out_of_scope or withdrawn>` | `<trigger>` | `<kind>` | `<interface>` | `<active, deferred or withdrawn>` | `<need IDs>` | `<source ID>` | `<unit>` | `<adopted or proposed>` | `<record and place, or reason>` | `<path or open>` | `<function IDs or none>` | `<packet deliverable IDs or open>` | `<packet Exit Gate IDs or open>` |

## 6. The catalog

The catalog in `docs/capabilities/` (deliverable D2 of the governing plan)
holds the features and functions that runs of this method produce, so that
every unit reads the same list. The catalog's schema fixes the field names.
The catalog never holds a maturity, completion or unit-state claim; listing
status (Section 2.2) is the only lifecycle field it carries.

Until the catalog's validator and its required CI check exist (packet CS-1b of
the governing plan), nothing checks the catalog mechanically. Until then the
repository owner merges every pull request that changes `docs/capabilities/`
(ledger row O101).

## 7. Using the method in a unit packet

A packet that chooses to use this method does the following when it is
created or materially revised (standard Section 2 step 2):

1. Read the catalog entries for the unit's features and functions.
2. Run the eight steps for any source need of the unit that the catalog does
   not cover yet, and add the new features and functions to the catalog in the
   same pull request as the packet.
3. Put the result in a subsection of the packet's Section 6 named "Capability
   and Function Map": the functions the unit owns, the dependencies on other
   units' functions, and the trace rows. This map can serve as the packet's
   capability list.
4. For each dependency on another unit's function, write down how the packet
   will confirm that function is built: by the other unit's closure record,
   not by the catalog.

The map is advice, and the approved packet decides the unit's scope. A packet
that does not use this method still carries the capability list that standard
Section 2 step 2 requires; the map is one way to write that list, and no
validator fails a packet for having no map.

## 8. Changing this method

- A change to the meaning of a step, a check, a term or the template is a new
  version of this method and repeats the EG1 review. An editorial change
  (spelling, wording with the same meaning, links) does not.
- If a hash in the standard baseline stops matching the standard, a reviewer
  decides whether the change is editorial or one of meaning. A change of
  meaning repeats the EG1 review before this method is used again.
- This method never changes the standard's maturity states, lifecycle, review
  or closure rules. A proposal that needs such a change goes to a plan for the
  standard.
