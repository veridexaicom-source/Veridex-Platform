<!-- Copied unchanged by the D1 Builder session from the reviewer's own file (headless claude -p, session 842e89d4-8b46-4adb-994c-80a77e104d6a, 19 turns, claude-sonnet-5-5; the CLI usage report also shows a few dozen tokens of claude-haiku-4-5, a harness helper call), 2026-10-21. Only this comment was added. Pass 1 of EG1 at fba9ce8b: FAIL on F-1; fixes in the next commit. -->

# EG1 method review (CS-1a, deliverable D1)

Independent Reviewer record for Exit Gate EG1 of `CAPABILITY-SPEC-METHOD-PLAN`
revision 2.3.2 (commit `272cec4fa403e165dff04ed440809deee10f7184`). Tier C, one
independent pass under standard 5.0.0 Section 7. Proof class: `static`.

## Fields

| Field | Value |
| --- | --- |
| Role | Reviewer (independent; not the D1 Builder; not a Security Reviewer) |
| Harness | Claude Code, headless `claude -p` process |
| Model | `claude-sonnet-5-5` |
| Session | Headless process started from the Builder session's shell on the repository owner's instruction to build D1 and have an independent reviewer check it. Session ID not exposed to the reviewer (`UNKNOWN`) |
| Candidate | Pull request #716, head `fba9ce8b8813fb35b3ccb9bd8bed5d497e87f58d` (`git rev-parse HEAD` in `wt-eg1` returned this value; working tree clean) |
| Method blob | `0deff2f02241a3383459f6b68045ad4c4d9c21d3` (`docs/capability-specification-method.md`, `git rev-parse HEAD:...`) |
| Standard blob at the candidate | `8169dcdade9ced443df1def69cd6fd0541961706`, equal to the baseline's recorded blob |
| Baseline reproduce command | Run as written on 2026-10-21. It printed the four recorded hashes for Sections 2, 3, 4 and 9 (`c8463b33...`, `414a4132...`, `16c8d4db...`, `d48b64b9...`), and the lines found were 50-81, 82-122, 123-146 and 298-317 as recorded. `VERIFIED` |
| Date | 2026-10-21 |
| Independence | Shares no context with the Builder. Read only the brief, the plan at `272cec4f`, ledger rows O100 and O101, the candidate, the baseline and the standard. Wrote only this file. No cluster, credential or secret access |

## Result summary

**EG1 result: `FAIL`.** The threshold counts are met (8 of 8 steps; the
ownerless case fails Step 4; 0 redefined terms). The result is `FAIL` anyway
because of one material finding (F-1): the method lets an ownerless function
carry on past a failed Step 4 and appear in the trace with an `open` owner, which
defeats the assertion clause "the definitions and template require one owner".
The fix is small and local (Section 3 intro and Section 5). Re-review can be
limited to the changed text plus F-1's attack. F-2 to F-9 are not material.

## 1. Step checklist (8 rows)

| Step | Inputs defined | Outputs defined | Check (quoted) | How it fails | Result |
| --- | --- | --- | --- | --- | --- |
| 1 Pin sources | Yes: documents that state the needs | Yes: source register | "every row has a content address, or `none` with a reason. A row with neither fails." | A row with no hash and no `none`+reason. Weak point: see F-4 (`none` is not limited to external documents) | Pass |
| 2 Enumerate features | Yes: register and needs | Yes: need list, feature list | "A need with no feature, or a feature with no need (an orphan), fails. A feature marked `adopted` whose source is not `approved` fails." | An unmapped need, an orphan feature, or an `adopted` feature on a `proposed` source | Pass |
| 3 Functions per feature | Yes: feature list | Yes: function list, seven-row kind table per feature | "every `adopted` or `proposed` feature has a complete kind table (seven rows...) and at least one function, or a recorded reason why it has none... a feature with no API passes when its other kinds are recorded." | A kind row missing, or `none` with no reason | Pass |
| 4 One owner per function | Yes: function list, `units.yaml`, plans and decisions | Yes: owner assignment | "each function has exactly one owning unit, and that unit exists in `units.yaml` with a state other than `WITHDRAWN`. A function with no owning unit (ownerless) fails. A function with two owning units fails. Owner basis `adopted` without an approved owner source fails." | See Section 2 | Pass (but see F-1, F-3) |
| 5 Contracts | Yes: owned functions, interface documents | Yes: a path or `open` with reason | "every function has a contract or `open` with a reason, and every contract that is not `open` has every field its kind requires. A missing field fails." | A listed field absent for the kind (the table lists them) | Pass |
| 6 Dependencies | Yes: owned functions, contracts | Yes: edges | "every dependency names an existing function; the edges form no cycle; and no edge gives a function a second owning unit... fails." | An unknown target ID, a cycle, a function copied under a second unit | Pass (see F-6) |
| 7 Traceability | Yes: outputs of Steps 1 to 6, packet deliverables and Exit Gates | Yes: trace | "every function has exactly one trace row, and every field of every row is set or is `open` with a reason. A missing row, a second row for one function, or an empty field fails." | A missing or duplicate row, an empty cell | Pass (but see F-1) |
| 8 Reconcile and freeze | Yes: trace, previous frozen trace, catalog | Yes: frozen trace and revision | "a rerun of Steps 1 to 7 on unchanged inputs gives the same IDs and the same mapping, or each difference is explained. An unexplained difference fails. An ID that was renumbered, reused for something else, or removed fails" | An unexplained difference or an ID change | Pass (see F-5) |

**Count: 8 of 8 steps** define inputs, outputs and a check that can fail. The
step names, outputs and checks cover plan Section 8.1's table. Step 1 adds a
`none` option that the plan's check ("every entry has a content-addressed
source") does not have, and the method does not record why (F-4).

## 2. Ownerless case

Example (written for this review). Source need: a product plan says "expired
share links must be purged nightly". The plan names no unit, no ledger row or
plan assigns it, and the Builder chooses no unit.

| Field | Value |
| --- | --- |
| Function | `FN.X.1` Purge expired share links |
| Kind | job |
| Owning unit | (none chosen) |
| Owner basis / owner source | (blank) |

Apply Step 4: inputs read (the function list, `units.yaml`, plans and ledger
decisions); no record assigns an owner, and the Builder declined to name a
"most likely" unit with owner basis `proposed`. The check fails on this rule,
quoted: "A function with no owning unit (ownerless) fails", and also on "each
function has exactly one owning unit". Variant: writing owner basis `adopted`
with owner source `none` fails "Owner basis `adopted` without an approved owner
source fails".

Result: **the check fails. `VERIFIED` by reading the text.** Note the Step 4
"Do" text steers the Builder to name a `proposed` unit rather than leave it
blank; the check then passes on a guess. That matches the plan (a proposed owner
is allowed, and is not a decision). The method's own next step is where the
hole is: see F-1.

## 3. Term table

Terms the method defines or uses that the standard (`docs/plan-and-phase-standard.md`
5.0.0) or `AGENTS.md` also defines or uses as defined terms.

| Term | Standard / AGENTS meaning | Method meaning | Redefined? |
| --- | --- | --- | --- |
| capability, material capability | Standard Section 4: each material capability is evaluated against six maturity states | Listed as used unchanged (Section 2.1). "Capability list" is the Section 2 step 2 item. The map "can serve as the packet's capability list" (Section 7) | No. Note: if a map fills the capability list, its functions may become material capabilities in that packet; the method makes no claim about that |
| six maturity states, effective maturity | Standard Section 4 | Named only; Sections 1, 6 and 8 disclaim any maturity claim | No |
| plan, phase, unit | Standard Sections 1 to 3; unit is a positive-integer register row; `units.yaml` is VR-1 | "Owning unit": the unit number from `units.yaml` | No |
| packet, deliverable, Exit Gate | Standard Sections 1 to 3 | Used the same way in Section 7 and the trace format | No |
| proof class, evidence, risk tier | Standard Sections 5 and 10 | Listed as unchanged; not used. Not covered by the baseline hashes | No (F-7) |
| closure, closure record | Standard Section 9 | Used in Section 7 item 4 ("the other unit's closure record") | No |
| owner | `AGENTS.md` Section 16: the repository owner. Standard Document control: the owner of the document | Section 2.1: unchanged. But Step 4's title ("Assign one owner per function") and Section 2.2 ("A feature has no owner; its functions do") use bare "owner" for the owning unit. Compound terms "owner basis", "owner source" are defined | Not defined anew, but collides in use (F-2) |
| approved / approval | `AGENTS.md` Governing Decisions: a decision binds only as a ledger row the owner merges; an agent-merged row is a record. Standard Section 12: plan approval | "approved" is used in Steps 1, 2 and 4 and in "Owner basis" without a definition | No, but undefined (F-3) |
| status / state | `units.yaml` units have `state`; standard has register `Status` | "Listing status" is separate and Section 2.2 says it is not a maturity, unit or completion state | No |
| `deferred`, `withdrawn` | `units.yaml` unit states `DEFERRED`, `WITHDRAWN`; ID registry `withdrawn` | Listing status values, lowercase; withdrawn keeps its ID, as in the standard's registry rule | No |
| dependency | Standard Section 3: dependency graph of deliverables, acyclic | Edge between functions; acyclic (Step 6) | No (different object, same acyclic rule) |
| contract | Standard Section 5 "dependency contract"; `AGENTS.md` "operating contract" | A function's promised interface and behaviour | No |
| tier / Tier C | Standard Section 7 | Not used | n/a |
| capability list vs "function" | Standard has no "function" or "feature" definition | Defined by the method | No (`VERIFIED` by grep of the standard) |
| feature | `AGENTS.md` uses "feature" only in prose; the standard uses "feature Builder" | Defined in Section 2.2 | No |

**Count: 0 redefined terms.** Searched the standard and `AGENTS.md` for
feature, function, trace, frozen, contract, adopted, proposed, deferred,
disposition, source (grep, 2026-10-21); no definition conflicts with Section 2.2.

## 4. Other checks

| Check | Result |
| --- | --- |
| Template and definitions require exactly one owning unit | Yes. Section 2.2 ("The single unit number"), Step 4, Section 4 template row `<one unit number>`. The trace format (Section 5) does not (F-1) |
| Covers non-API functions | Yes. Seven kinds with kind fields; Step 3 check "does not depend on APIs"; the Section 3 intro and template carry all kinds |
| No obligation for packets (plan Invariant 10) | Mostly. Status line says optional; Section 7 ends "The map is advice... an approved packet with no map is not defective". Section 7 items 1 to 4 are written as imperatives without a lead-in (F-8) |
| No maturity claim (Invariant 1, Invariant 9) | Yes. Sections 1, 2.2 (listing status), 6 and 8 disclaim it. The Document control "approved for build by O101" is a build approval, not a maturity state |
| Matches plan Section 8.1's eight steps | Yes: same count, order, outputs and checks. Differences: Step 1 `none` option (F-4); added detail in each Do. Decomposition is the same, so no extra recording is required beyond F-4 |
| Seven-kind reading against plan Section 8.2 | Plan 8.2 lists "API, event producer or consumer, job, reconciliation, UI, transformation". That text reads as six kinds or seven. The method's seven (producer and consumer separate) is reasonable: the two have different required fields, and the plan's Section 8.1 says "functions of every kind". Accepted. The reading is not recorded as a choice, and D2's schema enum must carry the same seven (F-9) |
| Baseline | Hashes reproduce (see Fields) |
| Links and paths | The relative links in Document control resolve from `docs/`; the plan link is a commit URL, which the standard allows |

## 5. Findings

| ID | Severity | Material | Location | Finding | Required fix |
| --- | --- | --- | --- | --- | --- |
| F-1 | High | **Yes** | Section 3 intro; Section 5 | (a) "A failed check stops the run at that step until the cause is fixed **or recorded**" lets a run continue past a failed check, with nothing saying what recording means. (b) Section 5 says write `open: <reason>` "in any field that is not yet known", and Step 7 accepts `open` in every field. Together an ownerless function (Step 4 fails, "recorded") can reach the trace with `Owning unit` = `open` and be frozen. The template (Section 4) requires one owner; the trace format does not | Remove "or recorded", or define it: a function that fails Step 4 stays out of the trace and the frozen set, and is listed in a separate "unresolved" list. In Section 5 state that `Function`, `Feature`, `Owning unit` and `Owner basis` may never be `open`. Add: a trace row whose owner basis is `proposed` must name a unit |
| F-2 | Low | No | Step 4 title; Section 2.2 Feature row | Bare "owner" means the owning unit, while Section 2.1 and `AGENTS.md` Section 16 use "owner" for the repository owner (human only). This is the term the repository protects most | Say "owning unit" in those two places (and "Assign one owning unit per function"). Keep compound terms |
| F-3 | Medium | No | Steps 1, 2, 4; Section 2.2 | "approved" source, plan or record is undefined. A reader can count a draft plan, or a ledger row an agent merged (a record only, `AGENTS.md` Governing Decisions), as approval for `adopted`. This makes the Step 4 check on `adopted` hard to falsify | Define: approved = a plan or ledger row that binds under `AGENTS.md` Governing Decisions and the standard's approval rule; an agent-merged ledger row is `proposed` |
| F-4 | Low | No | Step 1 Do and Check | Check allows `none` with a reason for any row; the Do text limits `none` to external documents. A repository file can then skip its blob ID. The plan's check is "every entry has a content-addressed source" and the method does not record why it differs | Limit `none` to external documents in the Check; add one sentence on why (the catalog never opens external references) |
| F-5 | Low | No | Step 8; Steps 2, 3, 6 | Checks omit rules the plan will impose on the catalog: an entry's kind and feature never change (Invariant 3; Step 8 lets a "correction" explain a change); IDs are unique; an active function depends on no withdrawn function; Step 8 output requires a revision, but no check fails if it is missing. A spec that passes all steps can be rejected later | Add these to the Step 8, Step 3 and Step 6 checks |
| F-6 | Low | No | Steps 3, 4, 6 | "Function" has no identity test and no rule for behaviour of two kinds (for example consume an event, transform, emit). Step 4 tells the Builder to split a function by unit, and Step 6 fails "a duplicated function under a second unit", but nothing says when two functions are the same | Add: a function with two kinds is split into one per kind (same or different unit, linked by a dependency); two functions are the same when kind and contract subject match |
| F-7 | Low | No | Section 2.1; baseline | The method keeps "proof class, evidence, risk tier" unchanged, but those come from standard Sections 5 and 10, which the baseline does not hash | Hash Sections 5 and 10, or drop those terms from Section 2.1 |
| F-8 | Low | No | Section 7 | Items 1 to 4 read as steps every packet takes. The status line and the last paragraph say they do not | Start with "A packet that uses this method does the following" |
| F-9 | Info | No | Section 2.2 kinds; Section 4 | The seven-kind reading is not recorded as a choice. The template omits the plan's optional `change_ref` (fine: CS-1b's) | Add a sentence that the catalog schema (D2) must carry the same seven kinds; note that `change_ref` is catalog-only |

## 6. Attacks tried

Goal: follow every step and still reach an inconsistent or wrong specification.

| # | Attack | Result |
| --- | --- | --- |
| A1 | Step 4 fails for an ownerless function; "record" the failure; carry on to Step 7 with `Owning unit: open: pending` | **Succeeds** (F-1). Step 7 accepts it, Step 8 freezes it |
| A2 | Name any unit with owner basis `proposed` | Passes by design (plan allows it; a proposed owner is not a decision). Not a defect, but F-3 shows how `proposed` can be turned into `adopted` |
| A3 | Back `adopted` with an agent-merged ledger row or a draft plan | Passes, since "approved" is undefined (F-3) |
| A4 | Give a repository file content address `none: copy not held` | Passes the Step 1 check (F-4) |
| A5 | Two functions with different IDs and titles for one behaviour, under two units | Passes Steps 4 and 6; no identity test (F-6) |
| A6 | Label an event consumer as a `transformation` to avoid the consumer fields | Passes Step 5: no rule picks a kind (F-6) |
| A7 | Write `none: n/a` for six kinds in Step 3 | Passes: the check tests presence of a reason, not its quality. Accepted limitation, a human reviewer judges |
| A8 | Change a function's kind between two frozen traces and call it a correction | Passes Step 8 (F-5) |
| A9 | Active function depends on a withdrawn function | Passes Step 6 (F-5) |
| A10 | Owner is a `CLOSED` unit | Passes; the plan's Invariant 2 only excludes `WITHDRAWN` units. Residual for the selector, not the method |
| A11 | Treat Section 7 as an obligation on all packets | The text does not forbid reading it so; F-8 only. The status line and last paragraph defeat the reading |
| A12 | Make a maturity claim through "Listing status: active" | Fails: Section 2.2 says listing status is not a maturity state |
| A13 | Reuse an ID after withdrawal | Fails Step 8 ("an ID that was ... reused ... fails") |
| A14 | Two owners in the template | Fails Step 4 and the template says "one unit number" |
| A15 | Stale baseline: change a baselined standard section | Hashes then differ; Section 8 sends it to a reviewer. Works as designed |

## 7. Left open

- F-1 (material) must be fixed and re-reviewed before the EG1 result can be `PASS`.
- F-2 to F-9 may be closed in the same revision or accepted by the owner. None changes the threshold counts.
- Nothing in this review checks the D2 catalog, the seed or any tool; they are not in this candidate. The Section 6 and Section 7 text that mentions the catalog was checked against plan Section 8.2 only.
- A hash match shows bytes, not meaning (baseline Limits); this review did not judge the standard sections' meaning beyond the terms in Section 3.
- This is a single Tier C pass. A material finding escalates the work to the full loop under `AGENTS.md` Section 14; that decision is the owner's.

## 8. EG1 result

| Threshold | Required | Found |
| --- | --- | --- |
| Steps with inputs, outputs and a falsifiable check | 8 of 8 | 8 of 8 |
| Ownerless case fails Step 4 | Yes | Yes |
| Redefined terms | 0 | 0 |
| Material findings open | (none allowed by this reviewer for PASS) | 1 (F-1) |

**EG1 result: `FAIL`** (counts met; F-1 defeats the owner clause of the assertion).
Role: Reviewer. This record sets no maturity state.
