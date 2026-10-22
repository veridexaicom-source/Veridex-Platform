<!-- Copied unchanged by the D1 Builder session from the reviewer's own file, 2026-10-21. Only this comment was added. Pass 3 of EG1 at cdca950b: FAIL (F-23, F-24 material; counts met). Launcher-confirmed provenance: headless claude -p process started from the Builder session's shell, session 66f6f044-0029-486d-8e43-24d20166f705, 21 turns, model claude-sonnet-5-5 (the CLI usage report also shows a few dozen tokens of claude-haiku-4-5, a harness helper call). The reviewer reports two cosmetic slips it could not fix (a doubled word in Section 2; Section 6 says 5 of 26 attacks succeeded where it means 4 of 26). -->

# EG1 method review, pass 3 (CS-1a, deliverable D1)

Independent Reviewer record for Exit Gate EG1 of `CAPABILITY-SPEC-METHOD-PLAN`
revision 2.3.2 (plan commit `272cec4fa403e165dff04ed440809deee10f7184`). Pass 3 of at
most 5 of the Tier B loop under `AGENTS.md` Section 14, a Full Context Review under
standard 5.0.0 Section 7. Proof class: `static`. Written by a headless `claude -p`
process started from the Builder session's shell on the repository owner's
instruction; it is not a subagent or fork of the Builder session and shares no context
with it. The brief was its only input from the Builder.

## Fields

| Field | Value |
| --- | --- |
| Role | Reviewer (independent; not the D1 Builder; not a Security Reviewer). Took part in no earlier EG1 pass |
| Harness | Claude Code, headless `claude -p` process |
| Model | `claude-sonnet-5-5` |
| Session | Headless process; session ID `UNKNOWN` (not exposed to the reviewer) |
| Candidate | Pull request #716, head `cdca950b42287aed560bc072b9c7548937019f4c`. `git rev-parse HEAD` in `wt-eg1c` returned this value before any work. `VERIFIED` |
| Method blob | `ece56f64d47fc55a1d5ae93bc6f10a4e79d19bac` (`git rev-parse HEAD:docs/capability-specification-method.md`). `VERIFIED` |
| Standard blob | `8169dcdade9ced443df1def69cd6fd0541961706` (`git rev-parse HEAD:docs/plan-and-phase-standard.md`), equal to the baseline's recorded blob. `VERIFIED` |
| Baseline | The reproduce command run as written on the standard blob gave Section 2 `c8463b33...6038` (lines 50-81), Section 3 `414a4132...1236` (82-122), Section 4 `16c8d4db...6b23` (123-146), Section 9 `d48b64b9...0bc79` (298-317): the four recorded hashes. `VERIFIED` |
| Date | 2026-10-21 |
| Independence | Read only: the brief, the plan at `272cec4f`, ledger rows O100 and O101, the candidate, the baseline, the standard, the pass 1 and pass 2 records and the diff `ac730bc8..cdca950b`. Wrote only this file. No cluster, credential, secret or tenant-data access. No edits to other files, commits, pushes, PR comments, approvals or merges |

## Result summary

**EG1 result: `FAIL`.**

Threshold counts: 8 of 8 steps define inputs, outputs and a check that can fail (met).
The ownerless case fails Step 4 (met). Redefined terms: 0 (met). Two material
findings are open (F-23, F-24); each is a reproducible case in which following the
steps as written gives an inconsistent specification and a clause of a check cannot
fail on recorded data.

Earlier findings: all 9 of pass 1 and all 12 of pass 2 are closed, except pass 2 F-11,
which is partly closed (its fix needs a recorded interface; see F-23). Each of the
fixes the Builder made was read against the candidate text, not taken from its
description.

## 1. Step checklist (8 rows)

| Step | Inputs | Outputs | Check (quoted) | How it fails | Result |
| --- | --- | --- | --- | --- | --- |
| 1 Pin sources | "the documents that state the needs in scope" | "the source register" | "every repository file has a Git blob ID that is that file's blob at the named commit (`git rev-parse <commit>:<path>` gives the same ID), and every external document has a SHA-256 or `none` with a reason" | A repository file with no blob ID or a blob ID that `git rev-parse` does not reproduce; a row with neither hash nor `none` | Pass |
| 2 Enumerate features | source register; each source's needs | need list; feature list | "every source need maps to at least one feature, and every feature covers at least one source need... A feature marked `adopted` whose source is not `approved` fails" | An unmapped need; an orphan feature; `adopted` on a non-approved source. The Check says "source" in the singular (F-27) | Pass |
| 3 Enumerate functions per feature | feature list | function list; seven-row kind table per feature | "every `adopted` or `proposed` feature has a complete kind table (seven rows...)... its kind is the kind the table gives for that trigger; a function recorded under another kind... fails, and so does a transformation that writes state or emits an event... a bare `n/a` fails" | Missing kind row; `none` with no reason; duplicate ID; kind not matching the trigger; `active` function under a `withdrawn` or `out_of_scope` feature. No kind exists for a side-effecting call (F-25); the trigger itself is self-declared (F-26) | Pass |
| 4 One owning unit per function | function list; `units.yaml`; approved plans and decisions | owner assignment | "each function has exactly one owning unit, and that unit exists in `units.yaml` with a state other than `WITHDRAWN`. A function with no owning unit (ownerless) fails, and so does an owning unit written as `open`... Owner basis `adopted` fails unless its owner source is approved and names this unit for the function, its feature or its source need. Owner basis `proposed` fails without a reason" | Blank owner; `open`; two owners; unknown or `WITHDRAWN` unit; `adopted` with an unapproved or unrelated source; `proposed` with no reason | Pass |
| 5 Specify contracts | owned functions; interface documents | contract per function: a path, or `open` with a reason | "every function has a contract or `open` with a reason, and every contract that is not `open` is a path tracked at a named commit and has every field its kind requires" | Untracked path; a field of the kind's table missing | Pass |
| 6 Record dependencies | owned functions and contracts | dependency edges | "every dependency names an existing function; the edges form no cycle; no edge gives a function a second owning unit; an `active` function depends on no `withdrawn` function; and no two functions are the same function (Section 2.2)..." | Unknown target; cycle; `active` on `withdrawn`. The duplicate clause needs an interface that no step records when the contract is `open` (F-23) | Pass (F-23) |
| 7 Build traceability | outputs of Steps 1 to 6; deliverables and Exit Gates | one trace row per function | "every function has exactly one trace row... always set and are never `open`... Each value equals the output of the step that produced it... A missing row, a second row..., an empty field, `open` in a field that must be set, or a value that differs from its step's output fails" | Missing or second row; empty cell; `open` in an always-set cell; a value that differs from its step. Listing status is in no trace column (F-24) | Pass (F-24) |
| 8 Compare and freeze | trace; previous frozen trace; catalog | frozen trace and revision | "a rerun of Steps 1 to 7 on unchanged inputs gives the same IDs and the same mapping, or each difference is explained. A reviewer judges each explanation... A changed kind or feature fails, and so does a frozen trace with no recorded revision" | Unexplained difference; renumbered, reused or removed ID; kind or feature change; no revision. A change of listing status or disposition is not visible in the trace, so no difference arises (F-24) | Pass (F-24) |

**Count: 8 of 8 steps** define inputs, outputs and a check that has a failing case.
The two partial clauses (Step 6 duplicates, Step 8 status change) are recorded as
material findings below, so the step count does not by itself give a PASS.

## 2. Ownerless case

Illustrative example, written for this review; not a repository entry:

| Field | Value |
| --- | --- |
| Source | `S-EX` (external, SHA-256 recorded), need `N-EX-4`: "service-account keys older than 90 days must be revoked automatically" |
| Feature | `FT.EX.4` Key hygiene, disposition `proposed` |
| Function | `FN.EX.9` Revoke aged service-account keys |
| Trigger / kind | a schedule / job |
| Owning unit | none named; no record assigns one; no unit is chosen |
| Owner basis / owner source | blank |

Apply Step 4. Inputs read: the function list, `units.yaml`, approved plans and ledger
decisions. No record names a unit for `FN.EX.9`.

**Result: the check fails.** Rule that fails, quoted from Step 4: "A function with no
owning unit (ownerless) fails." The first clause "each function has exactly one owning
unit" fails with it. Variants: `Owning unit: open` fails "an owning unit written as
`open`" fails. Owner basis `adopted` with owner source `none` fails "Owner basis
`adopted` fails unless its owner source is approved and names this unit". Step 7
would also reject the row ("always set and are never `open`"), and Section 3's
introduction says a failed check "cannot be waived by recording it", so the run stops
at Step 4. The only way through is the stated one: name a unit with owner basis
`proposed` and a reason, which is a guess that is labelled as one. `VERIFIED` by
reading the text.

## 3. Term table

Terms the method defines or uses that the standard (5.0.0) or `AGENTS.md` also defines
or uses. Searched for (grep of the standard, 2026-10-21): compare, frozen, freeze,
trace, trigger, feature, function, disposition, adopted, proposed, approved, listing,
job, reconcil, contract, capability list.

| Term | Standard / `AGENTS.md` meaning | Method meaning | Redefined? |
| --- | --- | --- | --- |
| capability, material capability | Section 4: evaluated against six cumulative states | Listed unchanged (Section 2.1) | No |
| six maturity states; effective maturity | Section 4 | Named only; no state claim in the method (Sections 1, 2.2, 6, 8) | No |
| plan, phase, unit, packet, deliverable, Exit Gate | Sections 1 to 3 | Listed unchanged; used so in Step 7 and Section 7 | No |
| closure, closure record | Section 9 | Listed unchanged; Section 7 item 4 | No |
| owner | `AGENTS.md` Section 16 (repository owner, human only); standard Section 2 step 1 and Section 3 (accountable owner of a unit or deliverable) | Section 2.1 states both senses are kept and that "owner" alone never means the unit that builds a function ("owning unit") | No (pass 2 F-19 closed) |
| owning unit; owner basis; owner source | Not in the standard | Defined in Section 2.2 | No |
| Reconcile (lifecycle step 6), Reconciled | Section 2 step 6: Argo CD revision, sync, health evidence; Section 4 state Reconciled | Step 8 renamed "Compare and freeze"; Section 2.2 "Compare" records why; Section 2.1 says the function kind "reconciliation" is unrelated to the lifecycle step and the state | No (pass 2 F-14 closed) |
| reconciliation (kind) | Section 3 "reconciler"; Section 4 durable-state "reconciliation owner" (runtime convergence) | Kind: compare desired and observed state and converge | No (consistent sense) |
| approved; approval | `AGENTS.md` Governing Decisions: a ledger row the owner merges binds; an agent-merged row is a record | Section 2.2 "Approved" cites that section and treats an agent-merged row as not approved | No |
| capability list | Section 2 step 2 | Section 2.1: the item that step names; Section 7: the map is one form of it; a packet without a map still carries the list | No |
| source | Section 4 and 5: code ("source exists", "source inspection") | Section 2.2: a document that states needs; Section 2.1 states the difference | No |
| dependency | Section 3: ordering between deliverables and phases, acyclic | Edge between functions (Step 6); Section 2.1 states the difference | No |
| contract | Standard "dependency contract" between units; `AGENTS.md` "operating contract" | A function's promise (Section 2.2); Section 2.1 states the difference | No |
| unit state | Standard unit register status values | Method reads `units.yaml` states; Section 2.1 says these are not the register values, which still govern packets | No |
| frozen | Section 7 "frozen packet" (the packet as fixed for review) | "Frozen trace": the trace at one named revision (Section 2.2). A new compound, not a redefinition; not named in Section 2.1 (F-28) | No |
| trigger | `AGENTS.md` Section 12 "trigger" (a high-risk operation area) | A function trigger (Section 2.2); not named in Section 2.1 (F-28) | No |
| job | Section 2 step 7 "Jobs" (Kubernetes) | A function kind for batch work; may be implemented as one; not named in Section 2.1 (F-28) | No |
| feature | Section 7: "feature Builder" (a role) | A group of source needs (Section 2.2) | No |
| function, trace, disposition, listing status | Not defined by the standard (grep found none) | Defined by the method; listing status is stated to be no maturity, unit-state or completion claim | No |
| deferred, withdrawn | Section 3 registry: withdrawn IDs remain; `units.yaml` unit states `DEFERRED`, `WITHDRAWN` | Lowercase listing-status values; a withdrawn item keeps its ID | No |

**Count: 0 terms redefined.** The Step 8 rename and the Section 2.1 disclaimers close
pass 2 F-14 and F-20. Threshold 0: met.

## 4. Other checks

| Check | Result |
| --- | --- |
| Template and definitions require exactly one owning unit | Yes. Section 2.2 "Owning unit" ("the single unit number"), Step 4, Section 4 template ("exactly one unit number; never open"), Section 5 (only Contract, Deliverables, Exit Gates may be `open`), Step 7 (owning unit and owner source always set). Owner basis `adopted` must name this unit |
| Covers non-API functions | Yes. Seven kinds, each with kind-specific fields (Step 5), a trigger-to-kind table (Step 3), and "a feature with no API passes when its other kinds are recorded". Gaps in non-API coverage are F-25 and F-26 (non-material) |
| No obligation for packets (plan Invariant 10) | Yes. Status line "Optional for every plan and packet"; Section 7 opens "A packet that chooses to use this method"; the last paragraph says a packet without a map still carries the capability list and "no validator fails a packet for having no map". Pass 2 F-18 closed |
| No maturity claim (plan Invariants 1 and 9) | Yes. Sections 1, 2.2, 6 and 8 disclaim it; listing status is excluded from maturity. "Approved for build by ledger row O101" is a build approval; O101 item (5) allows Specified only with the review records and sets no later state |
| Matches plan Section 8.1's eight steps | Yes: same count, order, outputs and check meaning. Recorded differences: Step 4 reads "owning unit"; Step 8 is "Compare and freeze" (Section 2.2 "Compare" gives the reason); Step 1 limits `none` to external documents and says why. Decomposition is the same |
| Seven kinds against plan Section 8.2 | Plan 8.2 lists "API, event producer or consumer, job, reconciliation, UI, transformation", which can be read as six kinds. The method splits producer and consumer, records the reason (different fields in Step 5) and says the D2 schema carries the same seven. Judged a sound reading that covers every plan element. The owner should accept it explicitly, because the plan text is ambiguous and D2's enum must match |
| Baseline hashes | Reproduce as recorded (Fields) |
| Ledger references | O100 and O101 exist at `HEAD`. Section 6's statement that the owner merges every `docs/capabilities/` change until the CS-1b CI step exists matches O101 item (3) |

## 5. Findings

### 5.1 Earlier findings, status at this candidate

| ID | Status | Evidence in the candidate |
| --- | --- | --- |
| Pass 1 F-1 | Closed | Section 3 intro: "A failure cannot be waived by recording it"; Section 5 limits `open`; Step 4 gives a `proposed` owner "never none"; Step 7 "never `open`" |
| Pass 1 F-2 | Closed | Step 4 title "owning unit"; Feature row "no owning unit" |
| Pass 1 F-3 | Closed | Section 2.2 "Approved" |
| Pass 1 F-4 | Closed | Step 1 Check limits `none` to external documents |
| Pass 1 F-5 | Closed | Step 3 unique IDs; Step 6 active-on-withdrawn; Step 8 kind, feature, revision |
| Pass 1 F-6 | Closed (see F-23 for the residual of the identity test) | Section 2.2 "Function"; Step 3 split rule |
| Pass 1 F-7 | Closed | Section 2.1 no longer lists proof class, evidence, risk tier |
| Pass 1 F-8 | Closed | Section 7 "A packet that chooses to use this method" |
| Pass 1 F-9 | Closed | Section 2.2 "Function kind"; Section 4 note on `change_ref` |
| Pass 2 F-10 | Closed | Step 1 "never `adopted`"; Step 2 Check states the allowed dispositions |
| Pass 2 F-11 | **Partly closed** | Sameness is now "same kind and same interface", and Step 6 applies it across features. But the interface is recorded nowhere before the contract exists (F-23) |
| Pass 2 F-12 | Closed | Step 3 records a trigger, gives a trigger-to-kind table, and fails a mismatch. Residuals F-25, F-26 (non-material) |
| Pass 2 F-13 | Closed | Owner source in the trace (Section 5) and Step 7; Step 4 requires it to name this unit for the function, feature or need; `proposed` needs a reason |
| Pass 2 F-14 | Closed | Step 8 "Compare and freeze"; Section 2.1 reconciliation sentence |
| Pass 2 F-15 | Closed | Step 3 Check on `active` under `withdrawn` or `out_of_scope` |
| Pass 2 F-16 | Closed | Step 7 "Each value equals the output of the step that produced it" |
| Pass 2 F-17 | Closed | Step 1 `git rev-parse <commit>:<path>`; Step 5 "path tracked at a named commit" |
| Pass 2 F-18 | Closed | Section 7 last paragraph |
| Pass 2 F-19 | Closed | Section 2.1 states both senses of "owner" |
| Pass 2 F-20 | Closed | Section 2.1 sentences on source, dependency, contract, unit states |
| Pass 2 F-21 | Closed | Covered by F-13 |
| Pass 2 F-22 | Closed | Step 3 and Step 8 Checks: a reviewer judges the reason; a bare `n/a` or "updated" fails |

### 5.2 New findings

| ID | Severity | Material | Location | Finding | Required fix |
| --- | --- | --- | --- | --- | --- |
| F-23 | High | **Yes** | Section 2.2 "Function"; Step 3 Do; Step 6 Check; Section 4 template; Section 5 trace | The duplicate test is "same kind and same interface (the operation, subject, route, schedule or input that starts them)". No step records the interface. Step 3 records a trigger, which the template and Section 2.2 give only as a category (`request`, `delivered event`...). The specific route, subject or schedule exists only inside the Step 5 contract, and the contract may be `open`. Failure scenario: need `N-EX-7` is covered by features `FT.A` and `FT.B`. The Builder writes `FN.A.1` (API, unit 5) and `FN.B.1` (API, unit 7), both for `POST /share`, both with contract `open: not designed yet`, which is the normal state for functions seeded from a gap list. Step 6's duplicate clause has no recorded interface to compare, so it cannot fail. Steps 3, 4, 7 and 8 pass. The frozen trace holds two owners for one route, which is the inconsistency pass 2 F-11 was raised for. Step 8 may catch it later only if someone writes the contracts and reruns Step 6 | Add a required `Interface` field to Step 3's Do (the operation and path, subject, schedule or input that starts the function), to the template and to the trace row; list it among the always-set, never-`open` cells in Step 7; have Step 6 and Step 8 compare it. Keep Section 2.2's identity test unchanged |
| F-24 | Medium | **Yes** | Section 5 trace; Step 7 Check; Step 8 Check; Step 3 Do | Listing status (a function's `active`, `deferred`, `withdrawn`; a feature's disposition) is set by no step's Do and is in no trace column, yet Step 6 and Step 3 checks and Step 8's "a withdrawn item keeps its ID with listing status `withdrawn`" depend on it. Step 8 compares "IDs and the mapping" of the trace. Failure scenario: at revision R1 `FN.EX.2` is `active`. At R2 the Builder sets it `withdrawn` (or its feature `withdrawn`), keeping the ID, kind and feature, as Step 8 requires. Every trace column is identical, so the rerun shows no difference, nothing needs explaining, the check passes, and the new frozen trace is indistinguishable from the old one. A withdrawal, which plan P5 treats as a governed change, leaves no explained difference, and a reader of the frozen trace cannot tell a live function from a withdrawn one | Add listing status (function) and feature disposition to Step 3's Do and Step 2's Do respectively; add a `Listing status` column to the trace; list it among the always-set cells in Step 7 and in the values Step 7 checks against their step; make Step 8 count a status or disposition change as a difference that needs an explanation |
| F-25 | Medium | No | Step 3 table and Do | No kind exists for a function that another function calls and that writes state or emits nothing pure. Section 3's split rule creates such a part ("a side effect when called as a transformation... split into one function per trigger") but its trigger "a call from another function" gives a kind only "with no side effect". A shared write step called by two functions then has no valid kind, so the run stalls at Step 3 or the Builder relabels the trigger to get a kind (for example as a `request`). This fails honestly rather than giving a wrong specification, so it is not material, but the method cannot express the case | Say what such a function is: for example fold the write into its caller, or give a side-effecting call a stated kind (job or API) with its own interface |
| F-26 | Low | No | Step 3 table | A periodic reconciler fits two rows (schedule gives Job; difference of states gives Reconciliation). The trigger is declared by the Builder, so the choice decides which Step 5 fields are required (Job: timeout, retry, overlap; Reconciliation: desired and observed state sources). Nothing says which row wins, and the Check does not say who judges that the declared trigger is the real one | Add a precedence sentence (a function whose trigger is a state difference is a reconciliation, even if run on a timer) and say that the reviewer judges the trigger against the contract |
| F-27 | Low | No | Step 2 Do and Check | Do says an adopted disposition needs "an approved source that adopts the need" (per need). The Check says "a feature marked `adopted` whose source is not `approved` fails" (singular source), and the feature and trace record one "source register row". A feature that covers a need from an approved source and a need from a proposed source can pass the Check as written. The Do rule is correct and a careful reviewer applies it | Word the Check per need: every need covered by an `adopted` feature comes from an approved source; allow more than one source row per feature or require one source per feature |
| F-28 | Low | No | Section 2.1 | Words "trigger" (`AGENTS.md` Section 12), "job" (standard Section 2 step 7), "frozen" (standard Section 7 "frozen packet") and "feature" (standard "feature Builder") carry other senses in the repository and are not in the Section 2.1 list of words with another sense. No term is redefined; the list is incomplete | Add them to the Section 2.1 sentence |
| F-29 | Low | No | Section 4 template "Kind-specific fields"; Step 5 UI row | The UI contract lists "the functions it calls". Nothing requires those to equal the Step 6 dependency edges of that UI function, so the two can disagree and both pass | Add to Step 6 or Step 7: a function named in a contract as called must appear as a dependency |

## 6. Attacks tried

Goal: follow every step and still reach an inconsistent or wrong specification.
Attacks are run by reading the candidate's text, because the method has no executable
form yet. Results are `VERIFIED` by reading, not by running.

| # | Attack | Result |
| --- | --- | --- |
| A1 | Step 4 fails for an ownerless function; record the failure and carry on with `Owning unit: open` | **Blocked.** Section 3 intro; Section 5 (`open` only in Contract, Deliverables, Exit Gates); Step 7 |
| A2 | Name any unit as a `proposed` owner with no reason | **Blocked.** Step 4: "`proposed` fails without a reason". A reasoned guess passes by design (plan allows a proposed owner; it is not a decision) |
| A3 | Back `adopted` with an approved record about unrelated work | **Blocked.** Step 4: the owner source must name this unit for the function, its feature or its source need |
| A4 | Back `adopted` with an agent-merged ledger row or a draft plan | **Blocked.** Section 2.2 "Approved" |
| A5 | Same route, same kind, two features and two units, contracts open | **Succeeds** (F-23). The interface is not recorded |
| A6 | Same as A5 with contracts written | Blocked in principle: Step 6 compares kind and interface, but only by reading the contracts (see F-23) |
| A7 | Label an event consumer as a transformation | **Blocked.** Step 3: trigger recorded, kind must match the table, a transformation that writes state fails. The Builder can still declare a false trigger (F-26 residual); a reviewer judges |
| A8 | Declare a periodic reconciler as a job to skip reconciliation fields | **Succeeds** (F-26) |
| A9 | Write `none: n/a` for six kinds | **Blocked.** "a bare `n/a` fails"; a reviewer judges each reason |
| A10 | Change a function's kind between frozen traces and call it a correction | **Blocked.** Step 8: "A changed kind or feature fails" |
| A11 | Withdraw a function, keeping ID, kind and feature, with no explanation | **Succeeds** (F-24). The trace has no status column, so the rerun shows no difference |
| A12 | Active function depends on a withdrawn function | **Blocked.** Step 6 |
| A13 | Active function under a withdrawn or out-of-scope feature | **Blocked.** Step 3 Check |
| A14 | Trace row says `Dependencies: none` for a function with an edge | **Blocked.** Step 7: values equal their step's output |
| A15 | Source register row cites the blob ID of another file, or a contract path that is not tracked | **Blocked.** Step 1 (`git rev-parse` gives the same ID) and Step 5 |
| A16 | Feature from an `unknown` source with disposition `adopted` | **Blocked.** Steps 1 and 2 |
| A17 | Feature covering one approved-source need and one proposed-source need, adopted on the approved row | Passes the Check as worded (F-27); the Do rule says "approved source that adopts the need" and blocks it for a careful reviewer |
| A18 | A shared write step that two functions call, as one function | Method stalls: no kind (F-25) |
| A19 | UI contract names a called function that is not among its dependencies | **Succeeds** (F-29) |
| A20 | Reuse a function ID after withdrawal | **Blocked.** Step 8 |
| A21 | Two owners in the template | **Blocked.** Template, Step 4 |
| A22 | Read Section 7 as an obligation on all packets, or the map as replacing the capability list | **Blocked.** Status line; "A packet that chooses to use this method"; last paragraph |
| A23 | Make a maturity claim through listing status | **Blocked.** Section 2.2 "Listing status" |
| A24 | Use "Compare and freeze" to claim Argo CD evidence | **Blocked.** Section 2.2 "Compare"; Section 2.1 |
| A25 | Owner is a `CLOSED` unit | Passes; plan Invariant 2 excludes only `WITHDRAWN`. Not a method defect |
| A26 | Step 8 "correction" changes a frozen owning unit | Passes at Step 8 (only kind and feature are barred). Owner changes are a catalog governance matter (plan P5); not a method defect |

Attack success: 5 of 26 succeed or pass a rule as worded (A5, A8, A11, A19, A18
stalls; A17 only by a loose reading). The two that give an inconsistent specification
are A5 (F-23) and A11 (F-24).

## 7. Left open

- F-23 and F-24 (material) must be fixed and re-reviewed before EG1 can be `PASS`.
  Neither changes the step count, the ownerless result or the term count.
- F-25 to F-29 may be closed in the same revision or accepted by the owner.
- The owner should accept the seven-kind reading explicitly (plan Section 8.2 lists
  "event producer or consumer"); D2's schema enum must carry the same seven.
- Nothing here checks the D2 catalog, the seed or any tool; none is in this
  candidate. A hash match shows bytes, not meaning (baseline Limits). This review did
  not judge standard Sections 2, 3, 4 and 9 beyond the terms in Section 3.
- The method has no executable form, so every attack is a reading. This brief
  requires no security pass for EG1; the method touches no security-controlling path.
- Cap: this is pass 3 of at most 5, and the Builder has used its last of 3 revisions.
  Another builder revision needs an owner decision under standard Section 7.

## 8. EG1 result

| Threshold | Required | Found |
| --- | --- | --- |
| Steps with inputs, outputs and a falsifiable check | 8 of 8 | 8 of 8 (Step 6 duplicate clause and Step 8 status change are partly unfalsifiable: F-23, F-24) |
| Ownerless case fails Step 4 | Yes | Yes (quoted rule: "A function with no owning unit (ownerless) fails") |
| Redefined terms | 0 | 0 |
| Material findings open | none allowed for PASS | 2 (F-23, F-24) |

**EG1 result: `FAIL`.** The three counts of the threshold are met. Two material
findings (F-23, F-24) are open, each with a reproducible case in which every step
passes and the specification is inconsistent.

Role: Reviewer (pass 3). This record sets no maturity state, approves nothing and
changes no tier.

## 9. Next step

The repository owner decides whether the Builder gets one more revision of
`docs/capability-specification-method.md` for F-23 and F-24 (and F-25 to F-29 as the
owner chooses). A fresh Reviewer then re-checks the changed text and attacks A5, A11,
A17 to A19.
