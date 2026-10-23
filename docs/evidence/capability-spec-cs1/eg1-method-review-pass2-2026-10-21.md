<!-- Copied unchanged by the D1 Builder session from the reviewer's own file, 2026-10-21. Only this comment was added. Pass 2 of EG1 at ac730bc8: FAIL (F-11, F-12, F-13 material; F-14 counts against the term threshold). Provenance the reviewer could not verify from inside its session, confirmed by the launcher: headless claude -p process started from the Builder session's shell, session 2fdf8651-7a21-43f9-9c4e-fa2ec1740957, 33 turns, model claude-haiku-5-5 (the CLI usage report also shows a few dozen tokens of claude-haiku-4-5, a harness helper call); candidate is pull request #716. -->

# EG1 method review, pass 2 (CS-1a, deliverable D1)

Independent Reviewer record for Exit Gate EG1 of `CAPABILITY-SPEC-METHOD-PLAN`
revision 2.3.2 (plan commit `272cec4fa403e165dff04ed440809deee10f7184`). Pass 2 of
the Tier B loop under `AGENTS.md` Section 14, a Full Context Review under standard
5.0.0 Section 7. Proof class: `static`. This record is written by a headless
`claude -p` process; it is not a subagent or fork of the Builder session and shares
no context with it.

## Fields

| Field | Value |
| --- | --- |
| Role | Reviewer (independent; not the D1 Builder; not a Security Reviewer). Took part in no earlier EG1 pass |
| Harness | Claude Code, headless `claude -p` process, started from the Builder session's shell on the repository owner's instruction |
| Model | `claude-haiku-5-5` |
| Session | Headless process; session ID `UNKNOWN` (not exposed to the reviewer). Shares no context with the Builder or with pass 1; the brief is its only input |
| Candidate | Pull request #716, head `ac730bc8e5d3b5fa8aac35371ae454996836d578`. `git rev-parse HEAD` in `wt-eg1b` returned this value and `git status --short` was empty before this record was written. `VERIFIED` |
| Method blob | `cca43098db39851df7fb9aef9a0625033b77fbbc` (`git rev-parse HEAD:docs/capability-specification-method.md`). `VERIFIED` |
| Standard blob | `8169dcdade9ced443df1def69cd6fd0541961706`, equal to the baseline's recorded blob. `VERIFIED` |
| Baseline | Reproduce command run as written on the standard blob, 2026-10-21. Output: Section 2 `c8463b33...`, Section 3 `414a4132...`, Section 4 `16c8d4db...`, Section 9 `d48b64b9...`, the same four hashes as the baseline, at lines 50-81, 82-122, 123-146 and 298-317. `VERIFIED` |
| Date | 2026-10-21 |
| Independence | Reads only: the brief, the plan at `272cec4f` (Sections 5, 6, 8.1, 8.2, 13), ledger rows O99 to O101, the candidate, pass 1 record, the baseline and the standard. Wrote only this file. No cluster, credential, secret or tenant-data access. No edits, commits, pushes, PR comments, approvals or merges |

## Result summary

**EG1 result: `FAIL`.**

Threshold counts: 8 of 8 steps define inputs, outputs and a falsifiable check
(threshold met). The ownerless case fails Step 4 (threshold met). Redefined terms:
1 (`Reconcile`, F-14), against a threshold of 0 (threshold not met).

Pass 1 findings F-1 to F-9: F-1, F-2, F-3, F-4, F-5, F-7, F-8 and F-9 are closed.
F-6 is partly closed (an identity test and a kind-selection rule were added, but
both have gaps; see F-11 and F-12).

The method has three new material findings that defeat its own checks:
F-11 (duplicate functions under two features escape Steps 3, 4 and 6), F-12 (a
function's kind is never checked, so a consumer can be labelled a transformation
and skip the consumer contract), and F-13 (the frozen trace has no owner source,
so an `adopted` owner cannot be checked from it). Each has a reproducible failure
scenario in the findings table. Each is a reading of the method text; no executable
form of the method exists yet to run them against.

## 1. Step checklist (8 rows)

| Step | Inputs defined | Outputs defined | Check (quoted from the candidate) | How it fails | Result |
| --- | --- | --- | --- | --- | --- |
| 1 Pin sources | Yes: "the documents that state the needs in scope" | Yes: "the source register" | "every repository file has its Git blob ID at a named commit, and every external document has a SHA-256 or `none` with a reason. A repository file without a blob ID fails, and so does any row with neither." | A repository file row without a blob ID; a row with neither hash nor `none`. Presence only, not resolution (F-17) | Pass |
| 2 Enumerate features | Yes: source register, needs | Yes: need list, feature list | "every source need maps to at least one feature, and every feature covers at least one source need. A need with no feature, or a feature with no need (an orphan), fails. A feature marked `adopted` whose source is not `approved` fails." | An unmapped need; an orphan feature; an `adopted` feature on a `proposed` source. Does not enforce Step 1's proposed-source sentence (F-10) | Pass |
| 3 Enumerate functions per feature | Yes: feature list | Yes: function list; seven-row kind table per feature | "every `adopted` or `proposed` feature has a complete kind table (seven rows, each a function or `none` with a reason) and at least one function, or a recorded reason why it has none. Every feature ID and function ID is unique." | A missing kind row; `none` without a reason; duplicate ID. Does not test the kind choice (F-12); tests only `adopted`/`proposed` features (F-15) | Pass |
| 4 One owning unit per function | Yes: function list, `units.yaml`, approved plans and decisions | Yes: owner assignment | "each function has exactly one owning unit, and that unit exists in `units.yaml` with a state other than `WITHDRAWN`. A function with no owning unit (ownerless) fails, and so does an owning unit written as `open`... A function with two owning units fails. Owner basis `adopted` without an approved owner source fails." | Blank owner; `open`; two owners; unknown or withdrawn unit; `adopted` with no approved source. Does not test that the source assigns this function (F-13) | Pass |
| 5 Specify contracts | Yes: owned functions, interface documents | Yes: contract path or `open` with reason | "every function has a contract or `open` with a reason, and every contract that is not `open` has every field its kind requires. A missing field fails." | A listed field absent for the kind. Presence only; a path need not resolve (F-17) | Pass |
| 6 Record dependencies | Yes: owned functions, contracts | Yes: dependency edges | "every dependency names an existing function; the edges form no cycle; no edge gives a function a second owning unit; an `active` function depends on no `withdrawn` function; and no two functions are the same function (Section 2.2)." | Unknown target; cycle; second owner; `active` on `withdrawn`; duplicate under second unit. Duplicates across features are not "the same function" (F-11) | Pass (F-11) |
| 7 Build traceability | Yes: outputs of Steps 1 to 6, deliverables and Exit Gates | Yes: one trace row per function | "every function has exactly one trace row. Function, feature, source needs, source register row, owning unit and owner basis are always set and are never `open`... A missing row, a second row for one function, an empty field, or `open` in a field that must be set fails." | Missing or duplicate row; empty cell; `open` in an always-set field. Does not check trace values against Step 2 and Step 6 outputs (F-16); owner source is not a trace field (F-13) | Pass (F-13, F-16) |
| 8 Reconcile and freeze | Yes: trace, previous frozen trace, catalog | Yes: frozen trace and revision | "a rerun of Steps 1 to 7 on unchanged inputs gives the same IDs and the same mapping, or each difference is explained. An unexplained difference fails. An ID that was renumbered, reused for something else, or removed fails... A changed kind or feature fails, and so does a frozen trace with no recorded revision." | Unexplained difference; renumbered or reused ID; kind or feature change; no revision. "Explained" is judged by a human (F-22). The step name is a redefined term (F-14) | Pass (F-14, F-22) |

**Count: 8 of 8 steps** define inputs, outputs and a check that can fail. Each
check has a failing case. Two of them (Steps 3 and 8) rely partly on a human
judging a reason, which is recorded as an accepted limitation (F-22). The count
meets the threshold.

## 2. Ownerless case

Illustrative example (written for this review; not a repository entry):

| Field | Value |
| --- | --- |
| Source need | Illustrative product plan, need `N-EX-1`: "expired share links must be purged nightly" |
| Feature | `FEAT-EX-1` Share-link retention |
| Function | `FN-EX-1` Purge expired share links |
| Kind | job (triggered by a nightly schedule) |
| Owning unit | (none chosen) |
| Owner basis / owner source | (blank) |

Apply Step 4. Inputs read: the function list, `units.yaml`, approved plans and
ledger decisions. No record names a unit for `FN-EX-1`, and no unit is chosen.

**Result: the check fails.** Rule that fails, quoted from Step 4 Check:
"A function with no owning unit (ownerless) fails." The rule "each function has
exactly one owning unit" also fails. Step 7 fails a second time on the blank owner
basis: "Function, feature, source needs, source register row, owning unit and owner
basis are always set and are never `open`." `VERIFIED` by reading the text.

Two notes. (a) Step 4's Do text tells the Builder, when no record assigns an owner,
to "name the most likely unit with owner basis `proposed`". If the Builder does
that, the check passes on a guess. That is the plan's design (plan Section 8.1
allows a proposed owner, and a proposed owner is not a decision), so the ownerless
case is a case where no unit is chosen. (b) Variant: owner basis `adopted` with
owner source `none` fails: "Owner basis `adopted` without an approved owner source
fails." Pass 1 F-1 is closed on the rule: the run stops at Step 4, and the open owner
cannot reach the trace (see attack A1).

## 3. Term table

Terms the method defines or uses that the standard (`docs/plan-and-phase-standard.md`
5.0.0) or `AGENTS.md` also defines or uses. "Standard" means the standard unless
stated.

| Term | Standard / AGENTS meaning | Method meaning | Redefined? |
| --- | --- | --- | --- |
| capability, material capability | Section 4: each material capability is evaluated against six cumulative states | Listed as used unchanged (Section 2.1) | No |
| six maturity states; effective maturity | Section 4 | Named only; Sections 1, 2.2, 6 and 8 disclaim any maturity claim. No state claim found in the method (grep) | No |
| plan, phase, packet, deliverable, Exit Gate | Sections 1 to 3 | Used unchanged in Step 7 and Section 7 | No |
| unit | Section 2 (one phase or unit); Section 3 (each parent owns one unit register; positive-integer row) | "Owning unit" = the unit number from `units.yaml` (VR-1 register). The standard's own unit states (`PLANNED`, `ACTIVE`, `BLOCKED`, `CLOSED`, `REOPENED`) differ from the states the method reads from `units.yaml` (for example `WITHDRAWN`). The method does not say which register governs | No (note F-20) |
| owner, repository owner | `AGENTS.md` Section 16: the repository owner (human only). Standard Section 2 step 1 ("confirm the unit, target, owner...") and Section 3 ("Accountable owner") use "owner" for a unit's or deliverable's accountable owner | Section 2.1 says "owner (the repository owner)" keeps the standard's meaning and that the method never uses "owner" alone for a unit. Document control `Owner | Platform Architecture` is the document owner, as in the standard's own header | No, but the claim in Section 2.1 misstates the standard (F-19) |
| owning unit; owner basis; owner source | Not in the standard | Defined in Section 2.2 and used in Steps 4 and 7 | No (method-only terms) |
| closure, closure record | Section 9 | Used in Section 7 item 4 ("the other unit's closure record") | No |
| capability list | Section 2 step 2 ("create or refresh its packet, register row, capability list..."); every packet's Expand step | Section 2.1: the item that step 2 names. Section 7: the map "can serve as the packet's capability list" and "an approved packet with no map is not defective under standard 5.0.0" | No, but Section 7's sentence can be read as making the capability list optional (F-18) |
| reconcile; reconciliation; reconciler; Reconciled | Section 2 step 6: "**Reconcile** — retain target-bound Argo CD revision, sync, health, identity, and UTC evidence". Section 4 maturity state Reconciled (Argo CD `Application` exists). Section 3: deliverable "reconciler". Section 2 (packet defines a "reconciliation owner") | Step 8 is named "Reconcile and freeze" and means compare the trace with the previous frozen trace and the catalog. The function kind "reconciliation" means compare desired with observed state and converge them (a GitOps-like sense, consistent with the standard) | **Yes, in use** (Step 8 name and check). Counted as 1 redefined term (F-14) |
| approved; approval | `AGENTS.md` Governing Decisions: a decision binds only as a ledger row the owner merges; an agent-merged row is a record. Standard Section 12 and Section 7: owner-approved actions | Defined in Section 2.2 as a binding record, citing AGENTS. Consistent with AGENTS. The method adds no new authority | No (defined by reference to AGENTS) |
| dependency | Section 3: deliverable and phase dependencies, "point only to the same or an earlier phase and MUST be acyclic" | A directed edge between functions; acyclic (Step 6). No phase ordering | No, but same word and a different object (F-20) |
| contract | Standard evidence section, line 171: "dependency contract"; `AGENTS.md`: "operating contract" | "What a function promises" (Section 2.2) | No, same word family (F-20) |
| source; source inspection | Section 4 (Coded): "Substantive source exists"; Section 5: "source inspection" (code) | "Source": a document that states needs (Section 2.2) | No, the standard's "source" is code, the method's is a document (F-20) |
| feature | `AGENTS.md`: prose only. Standard: "feature Builder" (a role) | Defined in Section 2.2 as a group of source needs | No (F-20, word collision only) |
| status; state; listing status | Standard: unit register `Status`; maturity states | "Listing status" (Section 2.2), with the stated rule that it is not a maturity state, unit state or completion claim | No |
| `deferred`, `withdrawn` | Standard Section 3: an ID "remains in the registry when withdrawn". VR-1: unit states `DEFERRED`, `WITHDRAWN` | Lowercase listing-status values (Section 2.2) and Step 8's "a withdrawn item keeps its ID" | No |
| proof class; evidence; risk tier | Standard Sections 5 and 10 | Removed from Section 2.1 in this candidate; not used in the method (grep) | No (pass 1 F-7 closed) |

**Count: 0 terms redefined by definition. 1 term redefined in use: `reconcile`
(Step 8), which the standard defines as the Argo CD activity of its Section 2
step 6.** Searched the standard and `AGENTS.md` (grep, 2026-10-21) for feature,
function, trace, frozen, contract, adopted, proposed, deferred, disposition,
source, approval and reconcile. The threshold is 0 redefined terms, so the count
does not meet it.

## 4. Other checks

| Check | Result |
| --- | --- |
| Template and definitions require exactly one owning unit | Yes. Section 2.2 "Owning unit" ("the single unit number"); Step 4 ("exactly one owning unit"); Section 4 template ("exactly one unit number; never open"); Section 5 (only Contract, Deliverables and Exit Gates may be `open`). The trace does not carry owner source, so an `adopted` owner cannot be checked from it (F-13) |
| Covers non-API functions | Yes. Seven kinds, each with kind-specific fields (Step 5); Step 3 check "does not depend on APIs". The kind choice itself is not checked (F-12) |
| Exactly seven kinds versus plan Section 8.2 | Plan 8.2 lists "API, event producer or consumer, job, reconciliation, UI, transformation" (six items, with producer-or-consumer as one). The method's seven are recorded in Section 2.2 with the reason (different fields in Step 5), and the method says the D2 schema carries the same seven. Judged acceptable as a reading. Because the owner approved revision 2.3.2 text (ledger row O101 item 2), the owner should accept this reading explicitly. Pass 1 F-9 closed |
| No obligation for packets (plan Invariant 10) | Mostly. The status line says "Optional for every plan and packet"; Section 7 opens "A packet that chooses to use this method does the following". Residual: the sentence "an approved packet with no map is not defective under standard 5.0.0" is not qualified by standard Section 2 step 2's capability-list requirement (F-18). Plan Invariant 10 is satisfied |
| No maturity claim (plan Invariants 1 and 9) | Yes. Sections 1, 2.2 (listing status), 6 and 8.1 disclaim it. The method names no state as achieved. The Document control "approved for build by ledger row O101" is a build approval, not a maturity state |
| Matches plan Section 8.1's eight steps | Yes, with a rename: Step 4 is "Assign one owning unit per function" (plan: "Assign one owner per function"). Same count, order, inputs, outputs and check meaning; Step 1 `none` option justified in its Check (pass 1 F-4 closed). Step 8's name "Reconcile" is the redefined term (F-14) |
| Baseline hashes | Reproduce as recorded (Fields) |
| Links and paths | Relative links in Document control resolve from `docs/`. The plan link is a commit URL, which the standard permits. Not re-checked beyond that |

## 5. Findings

Pass 1 findings, status at this candidate:

| Pass 1 ID | Status | Evidence in the candidate |
| --- | --- | --- |
| F-1 (High, material) | **Closed** | Section 3 intro: "A failure cannot be waived by recording it"; Section 5 limits `open` to Contract, Deliverables and Exit Gates; Step 7: owning unit and owner basis "never `open`"; Step 4: "if no record assigns a unit, the function gets a `proposed` owner, never none" |
| F-2 (Low) | **Closed** | Step 4 title "Assign one owning unit per function"; Section 2.2 Feature row "has no owning unit" |
| F-3 (Medium) | **Closed** | Section 2.2 "Approved" row defines the term against AGENTS Governing Decisions |
| F-4 (Low) | **Closed** | Step 1 Check limits `none` to external documents and gives the reason ("the method and the catalog never open them") |
| F-5 (Low) | **Closed** | Step 8: kind and feature never change; Step 3: IDs unique; Step 6: active depends on no withdrawn; Step 8: frozen trace needs a revision |
| F-6 (Low) | **Partly closed** | Section 2.2 "Function" adds an identity test and a kind-selection rule. The identity test is keyed to feature (F-11); the kind rule is not checked (F-12) |
| F-7 (Low) | **Closed** | Section 2.1 no longer lists proof class, evidence or risk tier |
| F-8 (Low) | **Closed** | Section 7 opens "A packet that chooses to use this method does the following" |
| F-9 (Info) | **Closed** | Section 2.2 records the seven-kind reading; Section 4 notes `change_ref` is catalog-only |

New findings in this pass:

| ID | Severity | Material | Location | Finding | Required fix |
| --- | --- | --- | --- | --- | --- |
| F-11 | High | **Yes** | Section 2.2 "Function" definition; Step 6 Check | "Same function" requires "the same feature". Step 2 lets a need map to more than one feature, and no step checks duplicates across features. Failure scenario: need `N-EX-2` is mapped to feature `F5` and to feature `F9`. The Builder writes `FN-A` (feature F5, kind API, route `/share`, unit 5) and `FN-B` (feature F9, kind API, route `/share`, unit 7). They are not "the same function", so Step 6's duplicate rule does not fire. Each has one owner, so Steps 3, 4, 6, 7 and 8 pass. The frozen trace records two owners for one route. This defeats the intent of pass 1 F-6 | Define sameness without the feature: same kind and same interface. Add to Step 3 Check: "no two functions share a kind and interface across features". Add to Step 2 Check: a need that maps to two `adopted` or `proposed` features is recorded and resolved |
| F-12 | High | **Yes** | Step 3 Do and Check | The kind is "chosen by what starts it" (Step 3 Do), but no check tests the choice. Failure scenario: `FN-C` "on `OrderPaid` event, update the ledger" is recorded as `transformation`. Step 3 Check passes (complete table, unique IDs). Step 5 requires only transformation fields (input, output, determinism, bad input) and passes. No idempotency key, duplicate handling or failing-message rule is required, although `AGENTS.md` Section 7 requires consumers to be idempotent and to assume at-least-once delivery | Step 3 Do: record a `trigger` for each function (the start condition named in Step 3's list: request, delivered event, schedule, desired-versus-observed difference, user action, emit, or a called pure step). Step 3 Check: fail when the trigger does not match the kind |
| F-13 | Medium | **Yes** | Section 5 trace format; Step 7 always-set list; Step 4 Check | (a) The trace has no owner-source column. Step 7 lists owning unit and owner basis as always set, not owner source. A frozen trace therefore cannot show that an `adopted` owner has a source. (b) Step 4 requires only that the owner source be "approved". It does not require the source to name the function. Failure scenario: `FN-D` is `adopted` on unit 7, citing an approved ledger row about unrelated work. Step 4 passes. (c) A `proposed` owner needs no stated reason, so the "most likely unit" (Step 4 Do) can be a guess that the trace cannot explain | Add an owner-source column to Section 5 and to Step 7's always-set list. Step 4 Check: the owner source must name the function ID or its feature ID and the unit number. Require a one-line reason for every `proposed` owner in the trace |
| F-14 | Medium | No (counts toward the redefined-term threshold) | Step 8 heading and Do; Section 2.2 "Function kind" | `Reconcile` is redefined in use. Standard Section 2 step 6 defines "Reconcile" as the Argo CD revision, sync and health evidence activity. Step 8 "Reconcile and freeze" means compare with the previous trace and the catalog. This makes 1 redefined term against a threshold of 0 | Rename Step 8 to "Compare and freeze" and record the rename as a decomposition under plan Section 8.1 ("the method document may decompose differently ... and records why"). Add one sentence in Section 2.2 that the function kind "reconciliation" is a function kind, not the standard's Step 6 |
| F-15 | Medium | No | Step 3 Check; Step 6 Check | Step 3 applies only to `adopted` and `proposed` features. Nothing stops an `active` function under a `withdrawn` or `out_of_scope` feature. Failure scenario: feature `F7` is `withdrawn`; its functions stay `active` and owned; every step passes. Plan P3 (validator) forbids this, so the method's EG1 checks do not match the catalog they feed | Add to Step 3 or Step 6 Check: a function's listing status must agree with its feature's disposition (no `active` function under a `withdrawn` or `out_of_scope` feature) |
| F-10 | Medium | No | Step 1 Check, last sentence; Step 2 Do and Check | Step 1 says a `proposed` or `unknown` source "can only produce features with disposition `proposed`". Step 2's Check does not test this, and its Do allows `deferred`, `out_of_scope` or `withdrawn` from any source. Failure scenario: a feature from an `unknown` source with disposition `deferred` passes Step 2, against Step 1's stated rule. Adoption is still guarded (Step 2 tests `adopted`), so the scope effect is limited | Add to Step 2 Check: "a feature whose source is `proposed` or `unknown` has disposition `proposed`", or remove the sentence from Step 1 and state the rule as applying only to adoption |
| F-16 | Low | No | Step 7 Check | Step 7 does not check trace values against the Step 2 and Step 6 outputs. Failure scenario: a row lists `Dependencies: none` for a function with a Step 6 edge; or a wrong source need. Step 7 passes. Only a Step 8 rerun can catch it, and Step 8 accepts an explained difference | Step 7 Check: source needs equal the Step 2 mapping; dependencies equal the Step 6 edges |
| F-17 | Low | No | Step 1 Check; Step 5 Check | Presence checks only. A blob ID that belongs to another file, or a contract path that does not exist at the named commit, passes | Step 1 Check: the blob ID resolves at the named commit. Step 5 Check: a contract path is tracked at that commit |
| F-18 | Low | No | Section 7, last paragraph | "An approved packet with no map is not defective under standard 5.0.0" can be read as making the capability list optional. Standard Section 2 step 2 requires a capability list in Expand. Plan Invariant 10 bars only a validator from failing a packet for a missing map | Replace with: "A packet with no map still carries the capability list that standard Section 2 step 2 requires. The map is one form of that list" |
| F-19 | Low | No | Section 2.1 | Section 2.1 says "owner (the repository owner)" keeps the standard's meaning. Standard Section 2 step 1 and Section 3 use "owner" for a unit's or deliverable's accountable owner. The statement misstates the standard | State the standard's uses precisely: "The standard also uses 'owner' for the accountable owner of a unit or deliverable; this method says 'owning unit' for a function's owner" |
| F-20 | Low | No | Section 2.2 "Source", "Contract", "Dependency"; Section 3 unit register | Same words used in other senses by the standard: "source" (code, Section 4 and 5), "dependency contract" (standard line 171), dependencies between phases (Section 3). The method does not say the senses differ. Also the method's unit states come from `units.yaml` and differ from the standard's register states, without a statement of which governs | Add one sentence per term that the standard's sense differs. Add one sentence on which unit register the method reads |
| F-21 | Info | No | Section 2.2 "Owner basis" | Duplicate of part (c) of F-13 (no reason for `proposed`). Covered there | None beyond F-13 |
| F-22 | Info | No | Step 3 Check; Step 8 Check | Accepted limitation. "`none` with a reason" and "each difference is explained" test presence only, so "`none: n/a`" passes (attack A7). The method's own rule that a human judges the reason is not written in the Check text | Add to Step 3 and Step 8 Checks: "a reviewer judges the reason; a bare `n/a` fails" |

Pass 1 F-6 is partly closed because of F-11 and F-12. F-13 is the owner-source
gap that pass 1 did not raise (pass 1 F-1 asked only that the trace not hold an
open owner).

## 6. Attacks tried

Goal: follow every step and still reach an inconsistent or wrong specification.
Attacks are run by reading the candidate's text, because the method has no executable
form yet. Results are therefore `VERIFIED` by reading, not by running.

| # | Attack | Result |
| --- | --- | --- |
| A1 | Step 4 fails for an ownerless function; "record" it; carry on with `Owning unit: open: pending` | **Blocked.** Section 3 intro ("A failure cannot be waived by recording it"); Section 5 (`open` only in Contract, Deliverables, Exit Gates); Step 7 ("never `open`") |
| A2 | Name any unit with owner basis `proposed` (a guess) | Passes by design (plan allows a proposed owner). Residual: no reason is recorded (F-13 c) |
| A3 | Back `adopted` with an approved ledger row that is about unrelated work | **Succeeds** (F-13 b). Step 4 requires only that the source be approved |
| A4 | Give a repository file the owner-or-content address `none: copy not held` | **Blocked.** Step 1 Check: "A repository file without a blob ID fails" (pass 1 F-4 closed) |
| A5 | Same route, same kind, two features (F5, F9), two units | **Succeeds** (F-11). Not "the same function"; no step checks across features |
| A6 | Label an event consumer as `transformation` to avoid consumer fields | **Succeeds** (F-12). Step 3 does not check the kind; Step 5 passes with transformation fields only |
| A7 | Write `none: n/a` for six kinds in Step 3 | Passes. The check tests presence, not quality (F-22). Accepted limitation pending a human reviewer |
| A8 | Change a function's kind between two frozen traces and call it a correction | **Blocked.** Step 8: "A changed kind or feature fails" |
| A9 | An `active` function depends on a `withdrawn` function | **Blocked.** Step 6: "an `active` function depends on no `withdrawn` function" |
| A10 | Owner is a `CLOSED` unit | Passes. Plan Invariant 2 excludes only `WITHDRAWN`. Residual for the selector, not this method |
| A11 | Read Section 7 as an obligation on all packets | **Blocked** by text: status line "Optional" and "A packet that chooses to use this method". Residual wording in F-18 |
| A12 | Make a maturity claim through "Listing status: active" | **Blocked.** Section 2.2: listing status "is not a maturity state, a unit state or a completion claim" |
| A13 | Reuse a function ID after withdrawal | **Blocked.** Step 8: an ID "reused for something else ... fails" |
| A14 | Two owners in the template | **Blocked.** Template: "exactly one unit number; never open"; Step 4 |
| A15 | An `active` function under a `withdrawn` feature | **Succeeds** (F-15). Step 3 checks only `adopted` and `proposed` features |
| A16 | Trace row shows `Dependencies: none` for a function with a Step 6 edge | **Succeeds** at Step 7 (F-16). Caught only by a Step 8 rerun, which accepts explained differences |
| A17 | Source register row cites the blob ID of a different file | **Succeeds** (F-17). The Check tests presence only |
| A18 | A feature from an `unknown` source with disposition `deferred` | **Succeeds** against Step 1's stated rule (F-10). Scope effect limited (no adoption) |
| A19 | Step 8 "correction" changes a frozen owning unit from 5 to 7 | Passes. Step 8 forbids only kind and feature changes; owner changes are a catalog governance matter under plan P5. Residual, not a method defect |
| A20 | Approved packet with no map and no other capability list | Passes Section 7's text (F-18). Standard Section 2 step 2 still requires a capability list. The method's sentence reads as if none is needed |
| A21 | Use `Reconcile` in Step 8 to claim an Argo CD state | **Blocked** in practice: Step 8 says it compares traces. Residual name clash (F-14) |

Attack success: 7 of 21 attacks succeed or pass a rule the method states (A3, A5,
A6, A15, A16, A17, A18). A7 and A20 pass by design and are recorded as limitations.
The three material successes are A3 (F-13), A5 (F-11) and A6 (F-12).

## 7. Left open

- F-11, F-12 and F-13 (material) must be fixed and re-reviewed before the EG1 result can be `PASS`. F-14 must be fixed to meet the redefined-term threshold.
- F-10, F-15 to F-20 and F-22 may be closed in the same revision or accepted by the owner. None changes the step count or the ownerless result. F-14 changes the redefined-term count.
- Nothing here checks the D2 catalog, the seed or any tool; none is in this candidate. The Section 6 and Section 7 catalog text was read against plan Section 8.2 and 8.1 only.
- The method has no executable form, so every attack is a reading. A hash match shows bytes, not meaning (baseline Limits). This review did not judge standard Sections 2, 3, 4 and 9 beyond the terms in Section 3.
- This record uses the Tier B loop cap rules. The owner decides the cap count for the next pass (AGENTS Section 14; standard Section 7). This brief requires no security pass for EG1; the method touches no security-controlling path.
- The seven-kind reading (Section 4) is judged acceptable but needs the owner's explicit acceptance, because revision 2.3.2 Section 8.2 lists six items.

## 8. EG1 result

| Threshold | Required | Found |
| --- | --- | --- |
| Steps with inputs, outputs and a falsifiable check | 8 of 8 | 8 of 8 |
| Ownerless case fails Step 4 | Yes | Yes (quoted rule: "A function with no owning unit (ownerless) fails") |
| Redefined terms | 0 | 1 (`reconcile`, F-14, in use) |
| Material findings open | none allowed for PASS | 3 (F-11, F-12, F-13) |

**EG1 result: `FAIL`.** Counts met for steps and the ownerless case. The redefined-term
count (1, F-14) and three material findings (F-11, F-12, F-13) defeat the result.

Role: Reviewer (pass 2). This record sets no maturity state, approves nothing and
changes no tier.

## 9. Next step

The Builder revises the method to fix F-11, F-12, F-13 and F-14, and to decide on
F-10, F-15 to F-20 and F-22. A fresh reviewer then re-checks the changed text and
attacks A3, A5, A6, A15 to A18. The owner decides whether another pass is within the
Tier B cap.
