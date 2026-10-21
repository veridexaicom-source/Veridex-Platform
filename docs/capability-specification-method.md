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
deliverable, Exit Gate, closure, closure record, and owner (the repository
owner). This method never uses "owner" alone for a unit; it says "owning
unit". "Capability list" is the item that
standard Section 2 step 2 names; Section 7 of this method shows how its output
can fill it.

### 2.2 Terms this method adds

| Term | Meaning in this method |
| --- | --- |
| Source | A document that states needs, such as a gap analysis, a product plan or an architecture record. |
| Source register | The list of sources one run of the method uses, each with a content address (Step 1). |
| Source need | One need stated in a source, under the source's own identifier where it has one (for example gap `F5`). |
| Feature | A user-visible or operator-visible outcome that groups one or more source needs. A feature has no owning unit; its functions do. |
| Function | One unit of behaviour that a single unit builds and runs, of exactly one function kind. Its kind is fixed by what starts it (Step 3). Two functions are the same function when they have the same feature, the same kind and the same interface (operation, subject, route, schedule or input); the method keeps only one of them. |
| Function kind | One of: **API** (a request-response operation), **event producer**, **event consumer**, **job** (scheduled or triggered batch work), **reconciliation** (compares desired and observed state and converges them), **UI** (a user-facing screen or action), **transformation** (turns one input into one output, such as a conversion or extraction). The governing plan lists "event producer or consumer" as one kind; this method splits it into two because their contracts need different fields (Step 5), and the catalog schema (D2) carries the same seven kinds. |
| Owning unit | The single unit number from `docs/verification/units.yaml` that builds and runs a function. |
| Approved | A record that binds under the `AGENTS.md` section "Governing Decisions": a decision-ledger row that the repository owner merged, or a plan whose approval such a row records. A draft plan, a proposed revision, or a ledger row that an agent merged (a record only) is not approved. |
| Owner basis | `adopted` when an approved record assigns the owning unit; `proposed` when no approved record does yet. A proposed owner is not a decision. |
| Owner source | The record that assigns the owning unit: a path and section of an approved plan, or a ledger decision ID. |
| Contract | What a function promises: its interface and its transaction, idempotency, ordering and recovery behaviour (Step 5). Either a repository path, or `open` with a reason. |
| Dependency | A directed edge from one function to another function it needs at run time or build time. |
| Listing status | Whether a feature or function is listed for use: a feature's disposition (`adopted`, `proposed`, `deferred`, `out_of_scope`, `withdrawn`) and a function's status (`active`, `deferred`, `withdrawn`). Listing status is not a maturity state, a unit state or a completion claim. |
| Trace row | One row per function that links it back to its source need and forward to the deliverables and Exit Gates that build it (Step 7). |
| Frozen trace | The set of trace rows at one named repository revision (Step 8). |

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
- **Check:** every repository file has its Git blob ID at a named commit, and
  every external document has a SHA-256 or `none` with a reason. A repository
  file without a blob ID fails, and so does any row with neither. External
  documents may have `none` because the method and the catalog never open
  them; they are cited, not read by tools. A source with approval status `proposed` or `unknown`
  can only produce features with disposition `proposed` (Step 2).

### Step 2. Enumerate features

- **Inputs:** the source register; each source's needs.
- **Do:** list each source need under its own identifier. Group needs into
  features. Give each feature a stable ID, a title, the source needs it covers,
  the source register row, and a disposition. Disposition `adopted` requires an
  approved source that adopts the need. Record `deferred`, `out_of_scope` and
  `withdrawn` with the reason the source or a decision gives.
- **Output:** the need list and the feature list.
- **Check:** every source need maps to at least one feature, and every feature
  covers at least one source need. A need with no feature, or a feature with no
  need (an orphan), fails. A feature marked `adopted` whose source is not
  `approved` fails.

### Step 3. Enumerate functions per feature

- **Inputs:** the feature list.
- **Do:** for each feature that is `adopted` or `proposed`, go through all seven
  function kinds. For each kind, either list the functions of that kind the
  feature needs, or write `none` and why. Choose a function's kind by what
  starts it: a request is an API; a delivered event is an event consumer; a
  schedule or trigger is a job; a difference between desired and observed
  state is a reconciliation; a user action on a screen is UI. A function
  whose purpose is to emit an event is an event producer, and a pure step
  that another function calls to turn one input into one output is a
  transformation. Behaviour that spans two kinds (for example: consume an
  event, convert it, emit a result) is split into one function per kind,
  linked by dependencies (Step 6). Give each function a stable ID, a title,
  its feature and its kind.
- **Output:** the function list and, per feature, a kind table with seven rows.
- **Check:** every `adopted` or `proposed` feature has a complete kind table
  (seven rows, each a function or `none` with a reason) and at least one
  function, or a recorded reason why it has none. Every feature ID and function
  ID is unique. The check does not depend on APIs: a feature with no API
  passes when its other kinds are recorded.

### Step 4. Assign one owning unit per function

- **Inputs:** the function list; `docs/verification/units.yaml`; approved plans
  and ledger decisions that assign work to units.
- **Do:** give each function exactly one owning unit, an owner basis and an
  owner source. If two units could own a function, split it into one function
  per unit, linked by a dependency (Step 6), or choose one unit and record why.
  If no record assigns an owner, name the most likely unit with owner basis
  `proposed`.
- **Output:** the owner assignment for each function.
- **Check:** each function has exactly one owning unit, and that unit exists in
  `units.yaml` with a state other than `WITHDRAWN`. A function with no owning
  unit (ownerless) fails, and so does an owning unit written as `open`: if
  no record assigns a unit, the function gets a `proposed` owner, never none. A function with two owning units fails. Owner basis
  `adopted` without an approved owner source fails.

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
  contract that is not `open` has every field its kind requires. A missing
  field fails.

### Step 6. Record dependencies

- **Inputs:** the owned functions and their contracts.
- **Do:** for each function, list the functions it depends on, by ID. Where a
  function needs behaviour that another unit owns, record a dependency on that
  unit's function; never copy the function into the depending unit.
- **Output:** the dependency edges.
- **Check:** every dependency names an existing function; the edges form no
  cycle; no edge gives a function a second owning unit; an `active` function
  depends on no `withdrawn` function; and no two functions are the same
  function (Section 2.2). A dependency on an unknown or withdrawn function, a
  cycle, or a duplicated function under a second unit fails.

### Step 7. Build traceability

- **Inputs:** the outputs of Steps 1 to 6; the packet's deliverables and Exit
  Gates, where they exist.
- **Do:** write one trace row per function in the format of Section 5.
- **Output:** the trace.
- **Check:** every function has exactly one trace row. Function, feature,
  source needs, source register row, owning unit and owner basis are always
  set and are never `open`. Contract, deliverables and Exit Gates are set or
  `open` with a reason, and dependencies are listed or `none`. A missing row,
  a second row for one function, an empty field, or `open` in a field that
  must be set fails.

### Step 8. Reconcile and freeze

- **Inputs:** the trace; the previous frozen trace for the same scope, if any;
  the catalog in `docs/capabilities/` once it exists.
- **Do:** compare the trace with the previous frozen trace and the catalog.
  Explain every difference: a new need, a changed source, a decision, or a
  correction. A function's kind and feature never change, even as a
  correction: the old function is withdrawn and a new one is added. Record
  the repository revision the trace is frozen at.
- **Output:** the frozen trace and its revision.
- **Check:** a rerun of Steps 1 to 7 on unchanged inputs gives the same IDs and
  the same mapping, or each difference is explained. An unexplained difference
  fails. An ID that was renumbered, reused for something else, or removed
  fails; a withdrawn item keeps its ID with listing status `withdrawn`. A
  changed kind or feature fails, and so does a frozen trace with no recorded
  revision.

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
| Kind | <API, event producer, event consumer, job, reconciliation, UI or transformation> |
| Owning unit | <exactly one unit number; never open> |
| Owner basis / owner source | <adopted or proposed> / <path and section, or ledger decision ID> |
| Listing status | <active, deferred or withdrawn> |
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

| Function | Feature | Source needs | Source register row | Owning unit | Owner basis | Contract | Dependencies | Deliverables | Exit Gates |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `<function ID>` | `<feature ID>` | `<need IDs>` | `<source ID>` | `<unit>` | `<adopted or proposed>` | `<path or open>` | `<function IDs or none>` | `<packet deliverable IDs or open>` | `<packet Exit Gate IDs or open>` |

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

The map is advice. The approved packet decides the unit's scope, and an
approved packet with no map is not defective under standard 5.0.0.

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
