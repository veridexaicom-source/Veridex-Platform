<!-- Copied unchanged by the D1 Builder session from the reviewer's own file, 2026-10-21. Only this comment was added. Pass 4 of EG1 at f585ab06, the last pass under ledger row O102: FAIL (F-30, F-31 material; counts met). The reviewer's final message corrects one sentence it could not edit on disk: Section 6 should read 'Attack success: 4 of 26 attacks succeed (A6, A7, A8, A9). Three of them (A6 to A8) are F-31 and one (A9) is F-30. All four give an inconsistent or wrong specification.' Launcher-confirmed provenance: headless claude -p process started from the Builder session's shell, session 5c3c5a73-f20b-414a-b29a-7ff548c30ca7, 42 turns, model claude-haiku-5-5 (the CLI usage report also shows a few dozen tokens of claude-haiku-4-5, a harness helper call). -->

# EG1 method review, pass 4 (CS-1a, deliverable D1)

Independent Reviewer record for Exit Gate EG1 of `CAPABILITY-SPEC-METHOD-PLAN`
revision 2.3.2 (plan commit `272cec4fa403e165dff04ed440809deee10f7184`). Pass 4 of the
Tier B loop under `AGENTS.md` Section 14, the last pass under ledger row O102 on
`origin/main`. Full Context Review under standard 5.0.0 Section 7. Proof class:
`static`. Written by a fresh Claude Code headless session (`claude -p`) that is not a
subagent or fork of any Builder or earlier reviewer session. It shares no context with
them. The launch brief was its only input from the Builder side.

## Fields

| Field | Value |
| --- | --- |
| Role | Reviewer (independent; not the D1 Builder; not a Security Reviewer). Took part in no earlier EG1 pass |
| Harness | Claude Code, headless `claude -p` process |
| Model | `claude-haiku-5-5` |
| Session | Headless process; session ID `UNKNOWN` (not exposed to the reviewer) |
| Candidate | Pull request #716, head `f585ab069c3f6136e29a0e5ecaf7b6646695979f`. `git rev-parse HEAD` in `wt-eg1d` returned this value before any work. `VERIFIED` |
| Method blob | `4064da57d7ec08ad502a7eaf38dfad470da477e7` (`git rev-parse HEAD:docs/capability-specification-method.md`). `VERIFIED` |
| Standard blob | `8169dcdade9ced443df1def69cd6fd0541961706`, equal to the baseline's recorded blob. `VERIFIED` |
| Baseline | `docs/evidence/capability-spec-cs1/standard-baseline.md`: the four recorded hashes (Sections 2, 3, 4, 9) reproduced with the recorded command on the standard blob. `VERIFIED` |
| Ledger | O99 to O101 on the candidate ledger. O102 is on `origin/main` only; it is not in the candidate's `docs/evidence/gate-ledger.md`. Recorded as a discrepancy (Section 7). `VERIFIED` |
| Date | 2026-10-21 |
| Independence | Read only: the brief, the plan at `272cec4f`, ledger rows O99 to O102, the candidate, the baseline, standard 5.0.0, the pass 1 to 3 records, and the diff `cdca950b..f585ab06` (method text and the pass 3 record). Wrote only this file. No cluster, credential, secret, kubeconfig or tenant-data access. No commits, pushes, PR comments, approvals or merges |

## Result summary

**EG1 result: `FAIL`.**

Threshold counts: 8 of 8 steps define inputs, outputs and a check that can fail (met).
The ownerless case fails Step 4 (met). Redefined terms: 0 (met). Two material findings
are open: F-30 and F-31. Each is a reproducible case in which every step passes as
written and the frozen specification is wrong or inconsistent.

Pass 3 status: F-23, F-25, F-26, F-27, F-28 and F-29 are closed. F-24 is partly closed
(function listing status is fixed; feature disposition is still outside the trace). The
F-23 fix creates F-31.

## 1. Step checklist (8 rows)

| Step | Inputs | Outputs | Check (quoted) | How it fails | Result |
| --- | --- | --- | --- | --- | --- |
| 1 Pin sources | "the documents that state the needs in scope" | "the source register" | "every repository file has a Git blob ID that is that file's blob at the named commit (`git rev-parse <commit>:<path>` gives the same ID), and every external document has a SHA-256 or `none` with a reason" | Blob ID not reproduced; a row with neither hash nor `none` | Pass |
| 2 Enumerate features | source register; each source's needs | need list; feature list | "every source need maps to at least one feature... A feature marked `adopted` fails unless every source need it covers comes from an `approved` source that adopts that need" | Unmapped need; orphan feature; `adopted` on a need from a non-approved source | Pass |
| 3 Enumerate functions per feature | feature list | function list; seven-row kind table per feature | "every function has an interface, never `open`, and no two functions share a kind and an interface" | Missing kind row; `none` with no reason; duplicate ID; kind not matching trigger; `active` under `withdrawn` or `out_of_scope`. The no-two-share rule fails legitimate functions that share a subject, schedule or caller (F-31) | Pass (F-31) |
| 4 One owning unit per function | function list; `units.yaml`; approved records | owner assignment | "A function with no owning unit (ownerless) fails, and so does an owning unit written as `open`" | Blank owner; `open`; two owners; unknown or `WITHDRAWN` unit; `adopted` without an approved source naming this unit; `proposed` without a reason | Pass |
| 5 Specify contracts | owned functions; interface documents | contract per function: a path or `open` with reason | "every contract that is not `open` is a path tracked at a named commit and has every field its kind requires" | Untracked path; missing kind field | Pass |
| 6 Record dependencies | owned functions and contracts | dependency edges | "every function that a contract names as called or used appears as a dependency of the function whose contract names it"; "no two functions are the same function (Section 2.2)" | Unknown target; cycle; `active` on `withdrawn`; missing called function. The duplicate clause fires on any shared kind and interface (F-31) | Pass (F-31) |
| 7 Build traceability | outputs of Steps 1 to 6 | one trace row per function | "Function, feature, trigger, kind, interface, listing status, source needs, source register row, owning unit, owner basis and owner source are always set... Each value equals the output of the step that produced it" | Missing or second row; empty or `open` cell; differing value. Feature disposition has no column and no check (F-30) | Pass (F-30) |
| 8 Compare and freeze | trace; previous frozen trace; catalog | frozen trace and revision | "Explain every difference, including every change of listing status or disposition"; "a rerun of Steps 1 to 7 on unchanged inputs gives the same IDs, the same mapping and the same listing statuses" | A feature disposition change leaves no trace difference, so the rerun cannot show it (F-30) | Pass (F-30) |

**Count: 8 of 8 steps** define inputs, outputs and a check that has a failing case.
The three partial clauses (Step 3 and Step 6 duplicate rule; Step 7 and Step 8 feature
disposition) are recorded as material findings below, so the step count does not by
itself give a PASS.

## 2. Ownerless case

Illustrative example, written for this review; not a repository entry:

| Field | Value |
| --- | --- |
| Source | `S-EX` (external, SHA-256 recorded), need `N-EX-4`: "service-account keys older than 90 days must be revoked automatically" |
| Feature | `FT.EX.4` Key hygiene, disposition `proposed` |
| Function | `FN.EX.9` Revoke aged service-account keys |
| Trigger / kind | a schedule / job |
| Interface | `schedule: key-age-sweep` |
| Owning unit | none named; no record assigns one |
| Owner basis / owner source | blank |

Apply Step 4. Inputs read: the function list, `units.yaml`, approved plans and ledger
decisions. No record names a unit for `FN.EX.9`.

**Result: the check fails.** Quoted rule: "A function with no owning unit (ownerless)
fails, and so does an owning unit written as `open`." Variants: `Owning unit: open`
fails by the same sentence. Owner basis `adopted` with owner source `none` fails "Owner
basis `adopted` fails unless its owner source is approved and names this unit". Step 7
rejects the row ("always set and are never `open`"). Section 3's introduction says a
failed check "cannot be waived by recording it", so the run stops at Step 4. The only
way through is the stated one: name a unit with owner basis `proposed` and a reason.
`VERIFIED` by reading the text.

## 3. Term table

Searched the standard (5.0.0) and `AGENTS.md` for: compare, frozen, freeze, trace,
trigger, feature, function, disposition, adopted, proposed, approved, listing, job,
reconcil, contract, capability list, source, dependency, owner.

| Term | Standard / `AGENTS.md` meaning | Method meaning | Redefined? |
| --- | --- | --- | --- |
| capability, material capability; six maturity states; effective maturity | Standard Section 4 | Listed unchanged (Section 2.1); no state claim in the method | No |
| plan, phase, unit, packet, deliverable, Exit Gate, closure, closure record | Standard Sections 1 to 3, 9 | Listed unchanged (Section 2.1) | No |
| owner | `AGENTS.md` Section 16 (repository owner); standard Section 2 step 1 and Section 3 (accountable owner of a unit or deliverable) | Section 2.1 keeps both senses and uses "owning unit" for the builder of a function | No |
| owning unit; owner basis; owner source | Not in the standard | Defined in Section 2.2 | No |
| Reconcile (lifecycle step), Reconciled | Standard Section 2 step 6 (Argo CD evidence); Section 4 state | Step 8 renamed "Compare and freeze"; Section 2.1 says the kind "reconciliation" is unrelated | No |
| reconciliation (kind) | Standard Section 3 "reconciler"; Section 4 "reconciliation owner" (runtime convergence) | Kind: compare desired and observed state and converge | No (consistent sense) |
| approved; approval | `AGENTS.md` Governing Decisions: an owner-merged ledger row binds; an agent-merged row is a record | Section 2.2 "Approved" cites that section | No |
| capability list | Standard Section 2 step 2 | Section 2.1 and Section 7 | No |
| source | Standard Sections 4 and 5: code ("source exists") | Section 2.2: a document that states needs; Section 2.1 states the difference | No |
| dependency | Standard Section 3: ordering between deliverables and phases | Edge between functions (Step 6); Section 2.1 states the difference | No |
| contract | Standard "dependency contract" between units; `AGENTS.md` "operating contract" | A function's promise (Section 2.2); Section 2.1 states the difference | No |
| unit state | Standard unit register status values | `units.yaml` states; Section 2.1 says they are not the register values | No |
| frozen | Standard Section 7 "frozen packet" | "Frozen trace" (Section 2.2); Section 2.1 states the difference | No |
| trigger | `AGENTS.md` Section 12 "trigger" (high-risk area) | Function trigger (Section 2.2); Section 2.1 states the difference | No |
| job | Standard Section 2 step 7 "Jobs" (Kubernetes) | Function kind; Section 2.1 states the difference | No |
| feature | Standard Section 7 "feature Builder" (a role) | Group of source needs (Section 2.2); Section 2.1 states the difference | No |
| function, trace, disposition, listing status | Not in the standard (grep found none) | Defined by the method; listing status is no maturity, unit-state or completion claim | No |
| deferred, withdrawn | Standard Section 3 registry; `units.yaml` states | Lowercase listing-status values; a withdrawn item keeps its ID | No |

**Count: 0 terms redefined.** Pass 2 F-14, F-19 and F-20 and pass 3 F-28 are closed.

## 4. Other checks

| Check | Result |
| --- | --- |
| Exactly one owning unit | Yes. Section 2.2 "Owning unit" ("the single unit number"); Step 4; Section 4 template; Section 5 (only Contract, Deliverables and Exit Gates may be `open`); Step 7 |
| Covers non-API functions | Yes. Seven kinds, each with kind-specific fields (Step 5), a trigger-to-kind table (Step 3), and "a feature with no API passes when its other kinds are recorded". Pass 3 F-25 is closed: a side-effecting call is an API, and the table says so |
| No obligation for packets (plan Invariant 10) | Yes. Status line "Optional for every plan and packet"; Section 7 opens "A packet that chooses to use this method"; last paragraph |
| No maturity claim (plan Invariants 1 and 9) | Yes. Sections 1, 2.2, 6 and 8 disclaim it. "Approved for build by ledger row O101" is a build approval only |
| Matches plan Section 8.1's eight steps | Yes: same count, order, outputs and check meaning. Recorded differences: "owning unit" in Step 4; "Compare and freeze" in Step 8 (Section 2.2 gives the reason); `none` limited to external sources in Step 1 |
| Seven kinds against plan Section 8.2 | Plan 8.2 lists "API, event producer or consumer, job, reconciliation, UI, transformation", which reads as six kinds. The method splits producer and consumer, gives the reason (different Step 5 fields) and says D2 carries the same seven. Judged a sound reading. The owner should accept it explicitly, because the plan text is ambiguous and D2's enum must match |
| Baseline hashes | Reproduce as recorded (Fields) |
| Ledger references | O99 to O101 on the candidate. O102 on `origin/main` only (Section 7). Section 6's statement that the owner merges every `docs/capabilities/` change matches O101 item (3) |

## 5. Findings

### 5.1 Pass 1 to 3 findings, status at this candidate

| ID | Status | Evidence in the candidate |
| --- | --- | --- |
| Pass 1 F-1 to F-9 | Closed | As recorded in pass 1; re-read at this candidate |
| Pass 2 F-10 | Closed | Step 1 and Step 2 Check |
| Pass 2 F-11 | Closed in intent; the fix creates F-31 | Sameness is "same kind and same recorded interface" (Section 2.2). Step 3 records the interface |
| Pass 2 F-12 | Closed | Step 3 trigger-to-kind table; Step 3 Check on mismatch |
| Pass 2 F-13 | Closed | Owner source in Steps 4 and 7 and in the trace |
| Pass 2 F-14 to F-22 | Closed | As recorded in pass 2 and pass 3 Section 3 |
| Pass 3 F-23 | **Closed** | Step 3 Do and Check require an interface, never `open`; the template and Section 5 carry it; Step 6 and Step 7 use it. The duplicate rule now has data to compare. Residual: F-31 |
| Pass 3 F-24 | **Partly closed** | Function listing status is in Step 3 Do, the Section 5 trace, Step 7 and Step 8. Feature disposition is named in Step 2 Do and Step 8 but has no trace column and no check. Remains: F-30 |
| Pass 3 F-25 | Closed | Step 3 table: "A request, including a call from another function that writes state or emits an event" is API |
| Pass 3 F-26 | Closed | Step 3 table: "even when it is checked on a timer" is Reconciliation, and the Job row excludes state differences |
| Pass 3 F-27 | Closed | Step 2 Check: "every source need it covers comes from an `approved` source" |
| Pass 3 F-28 | Closed | Section 2.1 lists trigger, job, frozen and feature |
| Pass 3 F-29 | Closed | Step 6 Check: a function a contract names as called must appear as a dependency |

### 5.2 New findings

| ID | Severity | Material | Location | Finding | Required fix |
| --- | --- | --- | --- | --- | --- |
| F-30 | High | **Yes** | Step 2 Do; Step 3 Check (active under withdrawn or out_of_scope); Section 5 trace; Step 7 Check; Step 8 Check | Feature disposition is not recorded in the trace, and no check compares it across runs. Failure scenario: at revision R1 feature `FT.C` is `adopted` with functions `FN.C.1` (`active`) and `FN.C.2` (`active`). At R2 the Builder changes `FT.C` to `deferred` with a reason. This is allowed: Step 3 fails `active` functions only under `withdrawn` or `out_of_scope`. Both functions stay `active` and every trace column is unchanged. Step 8 says to explain every change of disposition, but the rerun sees no difference, so nothing prompts an explanation. The frozen trace then shows two active functions under a deferred feature with no record of the change. Step 8's "same listing statuses" also passes, because only function statuses are compared | Add a `Feature disposition` column to the trace; list it in Step 7's always-set cells and in its value-equals-step rule; have Step 8 count a change of feature disposition as a difference that needs an explanation |
| F-31 | High | **Yes** | Section 2.2 "Function"; Step 3 Check; Step 6 Check; Section 2.2 "Interface" | The identity rule treats two functions as one when they share a kind and an interface. Interfaces are a stream and subject for consumers and producers, a schedule or trigger name for jobs, and a caller and input type for transformations. Several legitimate functions share these. Failure scenario: a document-uploaded subject `docs.uploaded` is consumed by `FN.A.3` (event consumer, unit 5, indexing) and `FN.B.4` (event consumer, unit 7, billing meter). Both have interface `docs.uploaded`. Step 3's Check says "no two functions share a kind and an interface" and fails. To continue, Section 2.2 says "the method keeps only one of them" and the other feature writes `none` "naming the kept function". Keeping `FN.A.3` leaves unit 7 with no consumer in the trace. Step 4 then assigns no owner to unit 7's behaviour and the trace is wrong. Same result for two nightly jobs on schedule `nightly` in units 5 and 9, and for two transformations from one caller on one input type with different outputs. The F-23 fix made this collapse possible. Step 6's duplicate clause applies the same rule across features | Make the identity test narrower: the operation, subject, schedule or input and the output (for transformations), plus the kind, with a function-level name where two units consume one subject. Or state that shared interfaces are allowed for distinct functions with different owning units and dependencies, and remove the rule that keeps only one. Keep the duplicate check for the case it targets (the same function listed under two features) and say which fields define it |

## 6. Attacks tried

Goal: follow every step and still reach an inconsistent or wrong specification.
Attacks are run by reading the candidate's text, because the method has no executable
form. Results are `VERIFIED` by reading, not by running.

| # | Attack | Result |
| --- | --- | --- |
| A1 | Step 4 fails for an ownerless function; continue with `Owning unit: open` | **Blocked.** Step 4; Section 5 (`open` only in Contract, Deliverables, Exit Gates); Step 7 |
| A2 | Name any unit as a `proposed` owner with no reason | **Blocked.** Step 4: "`proposed` fails without a reason". A reasoned guess passes by design |
| A3 | Back `adopted` with an approved record about unrelated work | **Blocked.** Step 4: the owner source must name this unit for the function, feature or need |
| A4 | Back `adopted` with an agent-merged ledger row or a draft plan | **Blocked.** Section 2.2 "Approved" |
| A5 | Same route, same kind, two features and two units, contracts open (pass 3 A5) | **Blocked.** Step 3 records the interface; the duplicate rule and the Step 3 Check compare it |
| A6 | Two event consumers of one subject, in two units, both legitimate (fan-out) | **Succeeds** (F-31). Step 3 fails or the method collapses them, and unit 7's function is lost |
| A7 | Two nightly jobs on one schedule name, in two units | **Succeeds** (F-31) for the same reason |
| A8 | Two transformations from one caller on one input type with different outputs | **Succeeds** (F-31): the interface is caller and input only |
| A9 | Feature disposition changed `adopted` to `deferred` between frozen traces, with no trace difference | **Succeeds** (F-30) |
| A10 | Withdraw a function, keeping ID, kind and feature, with an explanation | **Blocked.** Step 8 (listing status is a trace column) |
| A11 | Withdraw a function with no explanation | **Blocked.** Step 8 requires an explanation for every listing-status change |
| A12 | Active function depends on a withdrawn function | **Blocked.** Step 6 |
| A13 | Active function under a withdrawn or out-of-scope feature | **Blocked.** Step 3 Check |
| A14 | Active function under a `deferred` feature | Passes by design: the rule names only `withdrawn` and `out_of_scope`. Its visibility is part of F-30 |
| A15 | Side-effecting shared write step called by two functions | **Blocked.** Step 3 table: a call that writes state is an API |
| A16 | Periodic reconciler declared as a job | **Blocked.** Step 3 table: a state difference is Reconciliation even on a timer |
| A17 | Feature from an `unknown` source adopted | **Blocked.** Steps 1 and 2 |
| A18 | Feature covering one approved need and one proposed need, adopted | **Blocked.** Step 2 Check: "every source need it covers comes from an `approved` source" |
| A19 | UI contract names a called function absent from dependencies | **Blocked.** Step 6 Check |
| A20 | Reuse a function ID after withdrawal | **Blocked.** Step 8 |
| A21 | Two owners in the template or trace | **Blocked.** Template; Step 4; Step 7 |
| A22 | Read Section 7 as an obligation on all packets | **Blocked.** Status line; Section 7 opening; last paragraph |
| A23 | Maturity claim through listing status | **Blocked.** Section 2.2 "Listing status" |
| A24 | "Compare and freeze" used to claim Argo CD evidence | **Blocked.** Section 2.2 "Compare"; Section 2.1 |
| A25 | Owner is a `CLOSED` unit | Passes; plan Invariant 2 excludes only `WITHDRAWN`. Not a method defect |
| A26 | Step 8 correction changes a frozen owning unit | Passes at Step 8 (only kind and feature are barred). Owner changes are a catalog governance matter (plan P5). Not a method defect |

Attack success: 5 attacks succeed (A6, A7, A8, A9, plus the duplicate-rule case in
A6 and A7 counted once each under F-31). The two that give an inconsistent
specification are F-31 (A6 to A8) and F-30 (A9).

## 7. Left open

- F-30 and F-31 (material) must be fixed and re-reviewed before EG1 can be `PASS`.
  Neither changes the step count, the ownerless result or the term count.
- F-24's residual is F-30. Pass 3 F-24 is not closed until F-30 is.
- The owner should accept the seven-kind reading explicitly (plan Section 8.2 lists
  "event producer or consumer"); D2's schema enum must carry the same seven.
- Ledger discrepancy: O102 (pass 4 approval, Tier B cap raised to 4 builder revisions)
  is on `origin/main` only and is not in the candidate's `docs/evidence/gate-ledger.md`.
  The reviewer reads O102 from `origin/main` for this record; the Builder should bring
  the candidate up to `origin/main` before any further revision. `VERIFIED` by `git show
  origin/main:docs/evidence/gate-ledger.md`.
- Nothing here checks the D2 catalog, the seed or any tool; none is in this candidate.
  A hash match shows bytes, not meaning. This review did not judge standard Sections 2,
  3, 4 and 9 beyond the terms in Section 3.
- The method has no executable form, so every attack is a reading. EG1 requires no
  security pass; the method touches no security-controlling path.
- Cap: O102 makes pass 4 the last pass. A FAIL here leaves D1 unapproved. Any further
  change needs an owner decision under standard Section 7, and the owner decides whether
  a new ledger row allows more passes.

## 8. EG1 result

| Threshold | Required | Found |
| --- | --- | --- |
| Steps with inputs, outputs and a falsifiable check | 8 of 8 | 8 of 8 (Step 3 and Step 6 duplicate rule: F-31; Step 7 and Step 8 disposition: F-30) |
| Ownerless case fails Step 4 | Yes | Yes (quoted rule: "A function with no owning unit (ownerless) fails") |
| Redefined terms | 0 | 0 |
| Material findings open | none allowed for PASS | 2 (F-30, F-31) |

**EG1 result: `FAIL`.** The three counts of the threshold are met. Two material
findings (F-30, F-31) are open, each with a reproducible case in which every step passes
and the specification is wrong or inconsistent.

Role: Reviewer (pass 4). This record sets no maturity state, approves nothing and
changes no tier.

## 9. Next step

The repository owner decides how D1 proceeds under O102, which is the last pass it
allows. The Builder brings the candidate up to `origin/main` and fixes F-30 and F-31
(and any of F-24 residual and F-25 to F-29 that the owner keeps open). The owner then
decides whether a further pass is allowed by a new ledger row.
