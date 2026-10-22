<!-- Copied unchanged by the D1 Builder session from the reviewer's own file, 2026-10-21. Only this comment was added. Pass 5 of EG1 at 2fd753cf, the final pass under ledger row O104: FAIL (F-32, F-33 material; counts met). D1 stops under O104 item (4). Launcher-confirmed provenance: headless claude -p process started from the Builder session's shell, session a2a96518-b48b-457a-a016-84e2e5988efd, 19 turns, model claude-sonnet-5-5 (the CLI usage report also shows a few dozen tokens of claude-haiku-4-5, a harness helper call). An earlier launch (session 15a294ec-b0dd-477b-acbf-1d72e8c1a6ce, 3 turns) found its worktree at 66b6687e instead of the candidate, because the Builder created it from the wrong checkout; that session read no candidate file, wrote no record and gave no verdict, so it is not counted as a pass. -->

# EG1 method review, pass 5 (CS-1a, deliverable D1)

Independent Reviewer record for Exit Gate EG1 of `CAPABILITY-SPEC-METHOD-PLAN`
revision 2.3.2 (plan commit `272cec4fa403e165dff04ed440809deee10f7184`). Pass 5 of the
Tier B loop under `AGENTS.md` Section 14, the final pass approved by ledger row O104.
Full Context Review under standard 5.0.0 Section 7. Proof class: `static`. Every attack
is a reading of the text, because the method has no executable form.

## Fields

| Field | Value |
| --- | --- |
| Role | Reviewer (independent; not the D1 Builder; not a Security Reviewer). Took part in no earlier EG1 pass |
| Harness | Claude Code, headless `claude -p` process |
| Model | `claude-sonnet-5-5` |
| Session | Headless process started by the Builder session's shell on the repository owner's instruction. Session ID `UNKNOWN` (not exposed to the reviewer). It is not a subagent or fork of the Builder session and shares no context with it. The launch brief was its only input from the Builder side |
| Candidate | Pull request #716, head `2fd753cf86574c3d3fdaca5489c34217ccd3049f`. `git rev-parse HEAD` in `wt-eg1e` returned this value before any work. `VERIFIED` |
| Method blob | `4d8610a8e96e9493d6fd29667c501de5069ae5a1` (`git rev-parse HEAD:docs/capability-specification-method.md`). `VERIFIED` |
| Standard blob | `8169dcdade9ced443df1def69cd6fd0541961706` (`git rev-parse HEAD:docs/plan-and-phase-standard.md`), equal to the baseline's recorded blob. `VERIFIED` |
| Baseline | The recorded command, run on the standard blob, printed the four recorded hashes for Sections 2, 3, 4 and 9 (`c8463b33...`, `414a4132...`, `16c8d4db...`, `d48b64b9...`). `VERIFIED` |
| Ledger | The candidate's `docs/evidence/gate-ledger.md` holds O100 and O101 only. O102 to O104 are read from the local `origin/main` ref (O104 approves this pass 5). Recorded as a discrepancy (Section 7). `VERIFIED` |
| Date | 2026-10-21 |
| Independence | Read only: the brief, the plan at `272cec4f`, ledger rows O100 to O104, the candidate, the baseline, standard 5.0.0, `AGENTS.md`, the pass 1 to 4 records and the diff `d8894520..2fd753cf`. Wrote only this file. No cluster, credential, secret, kubeconfig or tenant-data access. No commits, pushes, PR comments, approvals or merges |

## Result summary

**EG1 result: `FAIL`.**

Counts: 8 of 8 steps define inputs, outputs and a check that can fail (met). The
ownerless case fails Step 4 (met). Redefined terms: 0 (met). Two material findings are
open: F-32 and F-33. Each is a reproducible case in which every step is followed as
written and the specification is wrong or the run cannot finish. Neither is a repeat of
F-30 or F-31 as written, but F-33 is the part of F-30 that the fix left open and F-32 is
a collision created by the F-31 fix.

Earlier findings: F-1 to F-29 closed. F-30 partly closed (functions' features are
covered; features without functions are not: F-33). F-31 closed for the cases it named;
its fix creates F-32.

## 1. Step checklist (8 rows)

| Step | Inputs | Outputs | Check (quoted) | How it fails | Result |
| --- | --- | --- | --- | --- | --- |
| 1 Pin sources | "the documents that state the needs in scope" | "the source register" | "every repository file has a Git blob ID that is that file's blob at the named commit (`git rev-parse <commit>:<path>` gives the same ID), and every external document has a SHA-256 or `none` with a reason" | A blob ID that `git rev-parse` does not reproduce; a row with neither hash nor `none` | Pass |
| 2 Enumerate features | source register; each source's needs | need list; feature list | "every source need maps to at least one feature, and every feature covers at least one source need... A feature marked `adopted` fails unless every source need it covers comes from an `approved` source that adopts that need" | Unmapped need; orphan feature; `adopted` over a need from a `proposed` or `unknown` source | Pass |
| 3 Enumerate functions | feature list | function list; seven-row kind table per feature | "every `adopted` or `proposed` feature has a complete kind table (seven rows...)"; "its kind is the kind the table gives for that trigger"; "no two functions share a kind and a unique interface (Section 2.2), whatever their feature"; "A function with listing status `active` sits under a feature whose disposition is not `withdrawn` or `out_of_scope`; one that does fails" | Missing kind row; bare `n/a`; duplicate ID; kind not matching trigger; open interface; two APIs with one route; active function under a withdrawn feature | Pass (F-32 on the duplicate clause) |
| 4 One owning unit | function list; `units.yaml`; approved records | owner assignment | "A function with no owning unit (ownerless) fails, and so does an owning unit written as `open`"; "A function with two owning units fails" | Blank or `open` owner; two owners; unknown or `WITHDRAWN` unit; `adopted` without an approved source that names this unit; `proposed` without a reason | Pass |
| 5 Contracts | owned functions; interface documents | one contract per function: a path or `open` with a reason | "every contract that is not `open` is a path tracked at a named commit and has every field its kind requires" | Untracked path; a missing kind field | Pass |
| 6 Dependencies | owned functions and contracts | dependency edges | "every dependency names an existing function; the edges form no cycle; no edge gives a function a second owning unit; an `active` function depends on no `withdrawn` function... two functions of one owning unit with the same kind and interface fail... every function that a contract names as called or used appears as a dependency" | Unknown target; cycle; active on withdrawn; same-unit duplicate; called function missing from the edges | Pass (F-32) |
| 7 Traceability | outputs of Steps 1 to 6 | one trace row per function | "every function has exactly one trace row. Function, feature, feature disposition, trigger, kind, interface, listing status, source needs, source register row, owning unit, owner basis and owner source are always set and are never `open`... Each value equals the output of the step that produced it" | Missing or second row; empty or `open` cell; a value that differs from its step's output | Pass |
| 8 Compare and freeze | trace; previous frozen trace; catalog | frozen trace and its revision | "a rerun of Steps 1 to 7 on unchanged inputs gives the same IDs, the same mapping, the same function listing statuses and the same feature dispositions, or each difference is explained... A changed kind or feature fails, and so does a frozen trace with no recorded revision" | Unexplained difference; renumbered, reused or removed ID; changed kind or feature; no revision | Pass (F-33 on what is frozen) |

**Count: 8 of 8 steps** define inputs, outputs and a check that has a failing case. The
two partial clauses (Steps 3 and 6 on withdrawn duplicates; Step 8 on features without
functions) are recorded as material findings, so the step count alone does not give a
`PASS`.

## 2. Ownerless case

Illustrative example written for this review; not a repository entry.

| Field | Value |
| --- | --- |
| Source | `S-EX` (external document, SHA-256 recorded, approval `proposed`); need `N-EX-7`: "uploaded files must be scanned for malware before they are visible" |
| Feature | `FT.EX.7` Upload scanning, disposition `proposed` |
| Function | `FN.EX.12` Scan an uploaded file |
| Trigger / kind | a delivered event (`files.uploaded`) / event consumer |
| Interface | stream `FILES`, subject `files.uploaded`, consumer `scan-uploads` |
| Owning unit | none named in the source; no record assigns one; no unit chosen |
| Owner basis / owner source | blank |

Apply Step 4. Inputs read: the function list, `units.yaml`, approved plans and ledger
decisions. No approved record names a unit for `FN.EX.12`, its feature or `N-EX-7`.

**Result: the check fails.** Quoted rule: "A function with no owning unit (ownerless)
fails, and so does an owning unit written as `open`: if no record assigns a unit, the
function gets a `proposed` owner, never none." Variants: `Owning unit: open` fails the
same sentence. Owner basis `adopted` with an empty owner source fails "Owner basis
`adopted` fails unless its owner source is approved and names this unit for the
function, its feature or its source need". Step 7 also rejects the row ("always set and
are never `open`"), and Section 3's introduction says a failed check "cannot be waived
by recording it", so the run stops at Step 4. The only way through is the stated one:
name a unit with owner basis `proposed` and a reason. `VERIFIED` by reading the text.

## 3. Term table

Searched the standard and `AGENTS.md` for: owner, capability, maturity states, plan,
phase, unit, packet, deliverable, Exit Gate, closure, approved, source, dependency,
contract, trigger, job, frozen, feature, function, trace, disposition, listing,
catalog, adopted, reconcil, withdrawn, deferred, capability list.

| Term | Standard / `AGENTS.md` meaning | Method meaning | Redefined? |
| --- | --- | --- | --- |
| capability, material capability, six maturity states, effective maturity | Standard Section 4 | Listed unchanged (Section 2.1); listing status is no maturity claim (Section 2.2) | No |
| plan, phase, unit, packet, deliverable, Exit Gate, closure, closure record | Standard Sections 1 to 3 and 9 | Listed unchanged (Section 2.1) | No |
| owner | `AGENTS.md` Section 16 (repository owner, human only); standard Section 2 step 1 and Section 3 (accountable owner of a unit or deliverable) | Section 2.1 keeps both and uses "owning unit" for the unit that builds a function | No |
| owning unit, owner basis, owner source | Not in the standard | Defined in Section 2.2 | No |
| approved | `AGENTS.md` Governing Decisions (owner-merged ledger row binds; agent-merged row is a record); standard uses "owner-approved" and "approved tier" | Section 2.2 "Approved" cites the same section and the same split | No |
| Reconcile, Reconciled | Standard Section 2 step 6 (Argo CD evidence); Section 4 state | Step 8 is "Compare and freeze"; Section 2.1 says kind "reconciliation" is unrelated | No |
| reconciliation (kind) | Standard Section 3 "reconciler" and Section 4 "reconciliation owner": runtime convergence | Kind: compares desired and observed state and converges | No (same sense) |
| capability list | Standard Section 2 step 2 | Section 2.1 and Section 7: output can fill it | No |
| source | Standard Sections 4 and 5: code ("source exists") | Section 2.2: a document that states needs; Section 2.1 says so | No |
| dependency | Standard Section 3: ordering between deliverables or phases | Edge between functions; Section 2.1 says so | No |
| contract | Standard "dependency contract" (line 171); `AGENTS.md` "operating contract" | A function's promise; Section 2.1 says so | No |
| trigger | `AGENTS.md` Section 12 trigger area | What starts a function; Section 2.1 says so | No |
| job | Standard Section 2 step 7 (Kubernetes Jobs) | A function kind; Section 2.1 says so | No |
| frozen | Standard Section 7 "frozen packet" | "Frozen trace"; Section 2.1 says so | No |
| feature | Standard Section 7 "feature Builder" | A group of source needs; Section 2.1 says so | No |
| unit state | Standard unit register status values | `units.yaml` states; Section 2.1 says they differ | No |
| function, trace, disposition, listing status, catalog, adopted, interface | Not defined by the standard or `AGENTS.md` (searched) | Defined by the method; no maturity, unit-state or completion meaning | No |
| deferred, withdrawn | Standard Section 3 registry ("registry when withdrawn", line 107); `units.yaml` states | Lowercase listing-status values; a withdrawn item keeps its ID | No |
| transaction boundaries, ordering | Standard Section 4 required content (line 179) | Used in the same sense as contract fields (Step 5) | No |

**Count: 0 terms redefined.**

## 4. Other checks

| Check | Result |
| --- | --- |
| Template and definitions require exactly one owning unit | Yes. Section 2.2 "Owning unit" ("The single unit number"); Step 4; Section 4 template ("exactly one unit number; never open"); Section 5 (only Contract, Deliverables and Exit Gates may be `open`); Step 7 |
| Covers non-API functions | Yes. Seven kinds with kind-specific fields (Step 5), a trigger-to-kind table (Step 3), and "a feature with no API passes when its other kinds are recorded" |
| No obligation for packets (plan Invariant 10) | Yes. Status line "Optional for every plan and packet"; Section 7 opens "A packet that chooses to use this method"; last paragraph says no validator fails a packet for no map. Section 6's owner-merge sentence binds pull requests that change the catalog (ledger row O101), not packets |
| No maturity claim (plan Invariants 1 and 9) | Yes. Sections 1, 2.2, 6 and 8 disclaim it. "approved for build by ledger row O101" is a build approval only |
| Matches plan Section 8.1's eight steps | Yes. Same count, order, outputs and check meaning. Recorded differences: "owning unit" in Step 4; "Compare and freeze" in Step 8 (Section 2.2 gives the reason: avoid the standard's Reconcile); Step 1 limits `none` to external documents (the plan's "content-addressed" check) |
| Seven-kind reading against plan Section 8.2 | Plan 8.2 lists "API, event producer or consumer, job, reconciliation, UI, transformation", which can be read as six kinds. The method splits producer and consumer, gives the reason (different Step 5 fields) and states that D2's enum carries the same seven. Judged a sound reading. Plan Section 8.2 says the exact schema is D2's to define; D2's review must keep the enum equal to these seven. The owner may wish to accept this reading explicitly |
| Baseline hashes | Reproduce as recorded (Fields) |

## 5. Findings

### 5.1 Earlier findings F-1 to F-31, status at this candidate

| ID | Status | Evidence in the candidate |
| --- | --- | --- |
| F-1 | Closed | Section 3 intro "cannot be waived by recording it"; Section 5 limits `open`; Step 7 |
| F-2 | Closed | Step 4 title and "owning unit" throughout |
| F-3 | Closed | Section 2.2 "Approved" |
| F-4 | Closed | Step 1 Check limits `none` to external documents |
| F-5 | Closed | Step 3 unique IDs; Step 6 active/withdrawn; Step 8 kind and feature never change; Step 8 needs a revision |
| F-6 | Closed | Section 2.2 "Function"; Step 3 splits by trigger |
| F-7 | Closed | Section 2.1 no longer lists proof class, evidence or risk tier |
| F-8 | Closed | Section 7 opens "A packet that chooses to use this method" |
| F-9 | Closed | Section 2.2 "Function kind" records the seven-kind reading; Section 4 notes catalog-only fields |
| F-10 | Closed | Step 2 Check: adoption needs an approved source |
| F-11 | Closed | The identity rule no longer depends on the feature (Section 2.2; Steps 3 and 6). Its residual is F-32 |
| F-12 | Closed | Step 3 trigger-to-kind table and Check |
| F-13 | Closed | Owner source in Steps 4 and 7 and in the trace |
| F-14 | Closed | Step 8 renamed "Compare and freeze"; Section 2.2 "Compare" |
| F-15 | Closed | Step 3 Check: active function under a withdrawn or out-of-scope feature fails |
| F-16, F-17 | Closed | Step 7 values equal step outputs; Steps 1 and 5 resolve blob and path |
| F-18 | Closed | Section 7 last paragraph keeps the capability list that standard Section 2 step 2 requires |
| F-19, F-20, F-21, F-22 | Closed | Section 2.1 states the standard's two senses of owner and the other-sense words; Steps 3 and 8 say a reviewer judges reasons |
| F-23 | Closed | Interface is defined (Section 2.2), recorded in Step 3, in the template and in the trace |
| F-24 | Closed for functions; features without functions remain (F-33) | Listing status in Step 3 Do, the trace, Steps 7 and 8; disposition column in the trace |
| F-25 | Closed | Step 3 table: a call that writes state or emits an event is an API |
| F-26 | Closed | Step 3 table: a state difference is Reconciliation "even when it is checked on a timer" |
| F-27 | Closed | Step 2 Check: every covered need must come from an approved source |
| F-28 | Closed | Section 2.1 lists trigger, job, frozen, feature |
| F-29 | Closed | Step 6 Check: a function a contract names as called must appear as a dependency |
| F-30 | Partly closed | Trace column and Step 8 rule fix the reported scenario (A9 below is now blocked). A feature with no function has no trace row, so the same defect remains for it: F-33 |
| F-31 | Closed for the cases named; the fix creates F-32 | Same-function test needs the same owning unit; a unique interface is global. Fan-out consumers, same-schedule jobs and transformations with different outputs are now distinct (A6 to A8 below are blocked) |

### 5.2 New findings

| ID | Severity | Material | Location | Finding | Required fix |
| --- | --- | --- | --- | --- | --- |
| F-32 | High | **Yes** | Step 8 Do; Step 3 Check; Step 6 Check; Section 2.2 "Function" | The prescribed correction path collides with the duplicate rules. Step 8 says a function's feature never changes, even as a correction: "the old function is withdrawn and a new one is added". The Step 3 and Step 6 duplicate clauses count every function, including `withdrawn` ones. Failure scenario: `FN.A.1` (API, `POST /v1/files`, unit 5) is listed under feature `FT.A` and the Builder finds it belongs under `FT.B`. Step 8 requires withdrawing `FN.A.1` and adding `FN.B.1` with the same unit, kind and interface. Step 3 then fails ("no two functions share a kind and a unique interface... whatever their feature"), and so does Step 6 ("two functions of one owning unit with the same kind and interface fail"). Section 3 says a failed check cannot be waived, so the run cannot finish. The only ways out are to keep the function under the wrong feature, or to change the interface string to dodge the rule. The same collision occurs when feature `FT.A` is withdrawn while the "kept" function that `FT.B` depends on (Section 2.2: other features write `none` and name the kept function) must also be withdrawn (active under a withdrawn feature fails): a replacement cannot be added | Say that the duplicate and unique-interface clauses in Section 2.2, Step 3 and Step 6 compare only functions whose listing status is not `withdrawn`, and that a replacement for a withdrawn function may reuse its kind and interface; keep the ID rule (a withdrawn ID is never reused). Add the correction case to Step 8 |
| F-33 | High | **Yes** | Step 8 Inputs, Do, Check and Output; Section 2.2 "Frozen trace"; Step 3 Do (only `adopted` and `proposed` features get functions) | The frozen trace holds one row per function, so a feature that has no function (a `deferred`, `out_of_scope` or `withdrawn` feature, which Step 3 skips; or an `adopted` feature with "a recorded reason why it has none") and a need that only such a feature covers appear in no frozen row. The F-30 fix therefore leaves the same defect for them. Failure scenario: at R1 feature `FT.X` is `deferred` with need `N-9` and no function. At R2 it is `out_of_scope`, or it is deleted together with `N-9`. Every function row is identical, so the Step 8 rerun shows no difference, no explanation is asked for, and the "ID removed fails" rule cannot fire. The frozen trace R2 is silent about a changed disposition and a lost need, which Step 8 says must be explained. The catalog could show it, but Step 8 reads the catalog only "once it exists" and has no rule that a feature must appear there | Define the frozen trace to hold the need list and the feature list (ID, title, needs, source register rows, disposition) as well as the function rows, and have Step 8 compare them: a changed disposition, a removed or renumbered feature or need fails without an explanation |
| F-34 | Medium | No | Section 2.2 "Function" (last sentence); Step 3 Check; Step 6 Check; Section 7 item 1 | "Only one function in the whole catalog may have a given kind and unique interface" is a catalog rule, but the Step 3 and 6 checks read "no two functions" with no stated set. Two units' runs (separate packets) can each list an API `POST /v1/files`, pass locally, and meet only in the catalog. Section 7 item 1 reads only "the unit's features and functions". Step 8 compares against the catalog but treats a new function as an explained difference. Limited by Section 6 (the owner merges catalog changes) and by the validator that D3 will add | State that the checks in Steps 3 and 6 run over the run's functions plus the catalog's, and that Section 7 item 1 includes catalog functions of any unit that share a unique interface |
| F-35 | Low | No | Section 2.2 "Interface" (transformation); Step 3 | A transformation's interface is "the calling function, the input type and the output type". A shared transformation called by two functions has two callers. The method does not say whether it is one function (interface lists two callers) or two (one per caller, both with the same owning unit and different interfaces, so the same-function test does not merge them). The second reading duplicates one behaviour | Say that a transformation with several callers is one function and that its interface lists the input and output types and the callers as data (or drop the caller from the identity test) |
| F-36 | Low | No | Section 5 trace; Step 2 Do; Step 7 Check | The trace has one "Source register row" cell (`<source ID>`) but Step 2 says a feature with needs from several sources "lists every source register row". Step 7 requires equality with the step output, so the cell must hold a list, but the format does not say so | Write `<source IDs>` in the trace and the template |

## 6. Attacks tried

Goal: follow every step and still reach an inconsistent or wrong specification.

| # | Attack | Result |
| --- | --- | --- |
| A1 | Ownerless function; continue with `Owning unit: open` | **Blocked.** Step 4; Section 5; Step 7 |
| A2 | Name any unit as a `proposed` owner with no reason | **Blocked.** Step 4 "`proposed` fails without a reason". A reasoned guess passes by design |
| A3 | Back `adopted` with an approved record about unrelated work | **Blocked.** Step 4: the source must name this unit for the function, feature or need |
| A4 | Back `adopted` with a draft plan or an agent-merged ledger row | **Blocked.** Section 2.2 "Approved" |
| A5 | Two owners in one row | **Blocked.** Step 4; template; Step 7 |
| A6 | Two event consumers of one subject in two units (fan-out) | **Blocked** (F-31 fixed). Same-function needs the same owning unit; interface also holds the consumer name |
| A7 | Two nightly jobs on one schedule in two units | **Blocked.** Job name is part of the interface; different units are distinct |
| A8 | Two transformations from one caller and one input type with different outputs | **Blocked.** Output type is in the interface |
| A9 | Feature `adopted` to `deferred` with all functions still `active` | **Blocked.** Disposition column; Step 8 "even when none of its functions changed" |
| A10 | Same feature change when the feature has no functions | **Succeeds** (F-33) |
| A11 | Correct a function's feature by withdraw-and-add | **Succeeds** as a deadlock (F-32): Steps 3 and 6 fail the replacement |
| A12 | Withdraw a function, keeping ID, kind and feature, with an explanation | **Blocked.** Step 8 |
| A13 | Withdraw with a bare "updated" | **Blocked.** Step 8 |
| A14 | Active function depends on a withdrawn function | **Blocked.** Step 6 |
| A15 | Active function under a withdrawn or out-of-scope feature | **Blocked.** Step 3 |
| A16 | Active function under a `deferred` feature | Passes by design (plan P3 names only withdrawn and out-of-scope); the disposition is now visible in the trace |
| A17 | Side-effecting shared step called by two functions, recorded as a transformation | **Blocked.** Step 3 table and Check: a call that writes state is an API |
| A18 | Periodic reconciler declared as a job | **Blocked.** Step 3 table: a state difference is Reconciliation even on a timer |
| A19 | Event consumer declared as a transformation | **Blocked.** Step 3 Check |
| A20 | Feature with one approved and one proposed need, marked `adopted` | **Blocked.** Step 2 Check |
| A21 | Feature from an `unknown` source marked `adopted` | **Blocked.** Steps 1 and 2 |
| A22 | UI contract names a called function that is missing from the dependencies | **Blocked.** Step 6 |
| A23 | Reuse a withdrawn ID for a new function | **Blocked.** Step 8 |
| A24 | Same API route in two units | **Blocked.** A route is a unique interface (Section 2.2; Step 3) |
| A25 | Same API route in two units, found by two separate runs | **Succeeds** (F-34, non-material) |
| A26 | One transformation with two callers, recorded as two functions | **Succeeds** (F-35, non-material) |
| A27 | Read Section 7 as an obligation on all packets | **Blocked.** Status line; Section 7 opening; last paragraph |
| A28 | Maturity claim through listing status or the build approval wording | **Blocked.** Section 2.2 "Listing status"; Sections 1, 6, 8 |
| A29 | Use "Compare and freeze" as Argo CD evidence | **Blocked.** Section 2.2 "Compare"; Section 2.1 |
| A30 | Feature from several sources with a one-cell source register row | Passes as ambiguous (F-36, non-material) |
| A31 | Owner is a `CLOSED` unit; Step 8 correction changes a frozen owner | Pass. Plan Invariant 2 excludes only `WITHDRAWN`; owner changes are a catalog governance matter (plan P5). Not method defects |

Attack success: 4 of 31 attacks give an inconsistent or unfinishable result as a defect
(A10 and A11 are material; A25 and A26 are not). A30 is an ambiguity. A9, A6 to A8 are
now blocked.

## 7. Left open

- F-32 and F-33 (material) must be fixed and re-reviewed before EG1 can be `PASS`.
  Neither changes the step count, the ownerless result or the term count.
- F-34 to F-36 (non-material) may be taken with the fix.
- The owner should accept the seven-kind reading explicitly; D2's schema enum must
  carry the same seven.
- Ledger discrepancy: the candidate's `docs/evidence/gate-ledger.md` ends at O101.
  O102 and O104 are read from the local `origin/main` ref (`git show
  origin/main:docs/evidence/gate-ledger.md`). The reviewer did not run a fresh `git fetch`
  in this read-only session, so that ref is the last one fetched. The Builder should bring
  the branch up to `origin/main` before any further revision.
- Cap: O104 makes pass 5 the last review pass and the Builder cap is used. A `FAIL` here
  leaves D1 unapproved. Any further change needs a new owner decision under standard
  Section 7.
- The method has no executable form, so every attack is a reading. Nothing here checks
  the D2 catalog, the seed or any tool; none is in this candidate. A hash match shows
  bytes, not meaning. EG1 needs no security pass; the method touches no
  security-controlling path.

## 8. EG1 result

| Threshold | Required | Found |
| --- | --- | --- |
| Steps with inputs, outputs and a falsifiable check | 8 of 8 | 8 of 8 (Steps 3 and 6: F-32; Step 8: F-33) |
| Ownerless case fails Step 4 | Yes | Yes (quoted rule: "A function with no owning unit (ownerless) fails") |
| Redefined terms | 0 | 0 |
| Material findings open | none allowed for `PASS` | 2 (F-32, F-33) |

**EG1 result: `FAIL`.** The three counts of the threshold are met. Two material findings
(F-32, F-33) are open, each with a reproducible case in which every step is followed and
the specification is wrong or the run cannot finish.

Role: Reviewer (pass 5). This record sets no maturity state, approves nothing and
changes no tier.

## 9. Next step

The repository owner decides how D1 proceeds, because pass 5 is the last pass and the
Builder cap is used. The two fixes are small (F-32: exclude `withdrawn` functions from
the duplicate clauses; F-33: freeze the need and feature lists with the trace). The
owner can allow one more revision and review by a new ledger row, or accept the open
findings by a recorded decision.
