# Review Record Chain Plan

## Document Control

| Field | Value |
| --- | --- |
| Status | `DRAFT` |
| Plan ID | `VERIDEX-REVIEW-RECORD-CHAIN` |
| Plan revision | `1` |
| Standard version | `VERIDEX-PLAN-STANDARD` `4.0.0` (`ACTIVE` from the merge of pull request #684, `VERIFIED`: standard Document control and gate-ledger rows O82 and O83 on `origin/main`) |
| Owner | Platform Engineering |
| Approver | `Pending` (adversarial Tier 2 plan review, then the repository owner) |
| Created | 2026-10-19 |
| Last revised | 2026-10-19 |
| Target | GitHub repository `veridexaicom-source/Veridex-Platform` (repository files and CI; no cluster target) |
| Governing decisions | Root `AGENTS.md`; `docs/plan-and-phase-standard.md` Sections 9, 9.1, 9.2, 11, 13.1, 14, 18; gate-ledger rows O82 (scoped exceptions A and C), O83 and O84 (split of the closed packet, merged with pull request #687); the consolidated proposed row at `docs/evidence/review-record-gate-plan/proposed-ledger-row-consolidated-draft.md` (a proposal, not in the ledger; every owner decision below marked "relayed" binds only when a ledger row merges) |
| Parent plan/register | None. Sibling plans, not parents: `docs/governance/exception-c-closure-plan.md` (`VERIDEX-EXCEPTION-C-CLOSURE`, the deadline-critical half this plan waits for) and `docs/governance/plan-id-registry-validator-plan.md` (`VERIDEX-PLAN-ID-REGISTRY`). |
| ID registry | `docs/governance/review-record-chain-plan-id-registry.yaml` (scope `RRC`) |
| Supersedes | Half of `VERIDEX-REVIEW-RECORD-GATE` (`docs/governance/review-record-gate-plan.md`, revisions 1 to 5, stopped at `BLOCKED_REVIEW_CAP` at its review pass 5 on finding P5-M1, which this plan fixes; that file is marked `SUPERSEDED`) and, through it, part of the closed packet `VERIDEX-PLAN-STANDARD-4-VALIDATORS` (revisions 1 to 2.4, stopped at `BLOCKED_REVIEW_CAP` at pass 5, row O84). Reviews of the closed packet: `docs/evidence/plan-standard-4-validators/plan-review-va1-pass1-2026-10-19.md` to `plan-review-va1-pass5-2026-10-19.md`. Reviews of the old plan: `docs/evidence/review-record-gate-plan/plan-review-rrg-pass1-2026-10-19.md` to `plan-review-rrg-pass5-2026-10-19.md`. The owner chose this split after that cap (relayed, `DOCUMENTED`). This plan starts a fresh review count: its first review is pass 1. |

Planner role: planning agent. This plan is a proposal. It is not `Specified`
until the adversarial Tier 2 plan review in `AGENTS.md` (Agent Roles) closes
every finding or reaches the review cap, and the owner approves it. Nothing in
it authorizes a build step, a `.github/` change, a branch protection change or a
merge.

# Phase RRC-1 — The review record chain

## 1. Objective

Machine-enforce the parts of standard Sections 9, 9.1, 9.2, 14 and 18 that can be
decided from git, for this plan's own gated deliverables only: every review pass is
an immutable record merged to `main` before the code pull request opens, and a pull
request that touches a gated path fails CI unless the chain for it is complete and
names the exact head. This is the second half of the old plan; the first half
(exception C and the hardened gate shell) is `VERIDEX-EXCEPTION-C-CLOSURE`, which
this plan waits for and which does not wait for this plan. No repository-wide record
procedure is created (owner decision H4 of the closed packet: that needs a
deliberate 4.1.0 standard change).

Owner decisions on record (relayed, `DOCUMENTED`, binding only when a ledger row
merges):

- "Before Plan B proceeds" (row O84), after the second split, means before the
  validator deliverable `D.RRC.2` starts: the sibling plan's shell is hardened, its
  live tests have passed and its independent security review is complete (its
  `EG.EXC.3` and `EG.EXC.4`). Drafting the contract and review before that point is
  not blocked.
- Exception A: A2 (the rules of Sections 9, 14, 18 for the gated chain) ends only
  when this plan's `EG.RRC.3` and the sibling plan's `EG.EXC.4` have both passed. A2
  expires 2026-12-11 (row O82). Exception C is not affected by this plan.
- Exception A3 includes, with expiry 2027-01-31, the byte-level combination of
  separately reviewed pull requests on a non-strict branch (Section 15) and the
  existence half of the Section 6 rule that an identifier is registered before it is
  referenced; this plan does not claim either is enforced.
- U5 is accepted as a recorded residual (sibling plan); nothing here changes that.

What this plan leaves unenforced (repeated in Section 15):

- Sections 9, 14 and 18 for every other 4.x packet (continuing exception A3).
- Byte-level combination of two green pull requests for one deliverable on a
  non-strict branch: CI does not prevent it; `RG-10` only detects it after the merge,
  in a non-required push signal.
- Session identity, reviewer model and independence cannot be proved by a script.
- The sibling plan's own files (hardening script, pin, contract): code-owner review
  only, not this chain.

### Schedule (hard where stated; dates are `ASSUMED` planner estimates except the ledger's)

Rules used: weekdays only (2026-10-19 is a Monday; every date carries its weekday);
every governed pull request after the sibling plan's branch protection is set waits
up to 2 working days for the second reviewer or the deputy (`ASSUMED`); each push of a
candidate that differs under `.github/` needs a typed authorization; on a miss the
planner proposes an extension row to the owner at once.

| Slot | Date | Content | Step owner | If missed |
| --- | --- | --- | --- | --- |
| R0 | from Mon 2026-10-26 | `D.RRC.1` contract drafted locally; plan review under way | Planner, reviewer | n/a |
| R1 | by Tue 2026-11-17 | `D.RRC.1` contract merged (after the sibling's branch protection is set on 11-12, so with the second-reviewer wait) | Builder, reviewer | A2 extension row |
| R2 | gate: sibling slot B9b, by Tue 2026-12-01 | The sibling's `EG.EXC.3` and `EG.EXC.4` are closed; only then does `D.RRC.2` start | Sibling plan | `D.RRC.2` waits |
| R3 | by Fri 2026-12-18 | `D.RRC.2` validator merged (evidence pull request plus code pull request, up to 2 days each wait) | Builder | A2 extension row |
| R4 | by Wed 2027-01-06 | `D.RRC.3` full gate merged (typed authorization naming the workflow file); the validator run over every record on `main` passes | Owner, builder | A2 extension row |
| R5 | by Fri 2027-01-15 | `D.RRC.4` review recorded; `EG.RRC.3` closes | Reviewers | A2 extension row |

What lapses or extends if this plan slips. The A2 end condition cannot be met by
2026-12-11: R2 alone is 2026-12-01 and the validator needs evidence and code pull
requests behind it. Under row O82 item (2), at the A2 expiry the owner either extends
the exception or rolls back the 4.0.0 activation by a new row; nothing happens
automatically. The planner therefore proposes at the 2026-11-20 checkpoint that the
owner pre-approve an A2 extension row to 2027-01-29, a Friday two weeks after R5. That
date is the planner's own invention (`ASSUMED`; it replaces an earlier suggestion of
2027-01-15) and the owner decides it; A3 and A4 expire 2027-01-31 whatever happens.
Exception C is unaffected by any date of this plan. No review loop is shortened to
meet a date.

## 2. Preconditions and Dependencies

- Standard 4.0.0 `ACTIVE`; exceptions A, B, C live — `VERIFIED` (rows O82, O83 on
  `origin/main`). O79 is history. Row O84 is merged.
- The consolidated draft row is not merged; the relayed decisions above are
  `DOCUMENTED` only until it merges.
- This plan depends on the sibling plan `VERIDEX-EXCEPTION-C-CLOSURE`: its shell
  workflow `.github/workflows/plan-review-gate.yml` exists and is required, its
  hardening script and strict-loader definition are in use, its branch protection and
  CODEOWNERS (including the governed-path rows for this plan's files) are in place,
  and its `EG.EXC.3` and `EG.EXC.4` are closed. That is a precondition and an Exit
  Gate ancestry check (`EG.RRC.2`), not a dependency column entry (identifiers of
  another plan cannot be cited as dependencies).
- The strict loader is defined in the sibling's contract
  (`docs/governance/exception-c-hardening-contract.md`); this plan's contract cites it
  by path and does not redefine it.
- Branch protection facts (`strict: false`, one account today, 9 required contexts)
  as recorded in the sibling plan; unchanged here.
- Section 18: this plan's own pull request, a Tier A packet, does not open before the
  ledger row acknowledging the unconfirmed findings of the sibling plan has merged.
- Rule IDs of this plan: `RG-GEN-1`, `RG-1` to `RG-11`, `RG-13`, `RG-15`. The numbers
  `RG-12` and `RG-14` belonged to the old plan and now live in the sibling plan as
  `HD-2` and `HD-3`; they are not reused.
- No dependency on any cluster component.

Identifier map from the superseded plan (the registry `alias_of` field holds only
3.x identifiers, so the mapping is recorded here and in the registry titles):

| Old identifier | This plan |
| --- | --- |
| `D.RRG.2` (record half), `EG.RRG.2` (record half) | `D.RRC.1`, `EG.RRC.1` |
| `D.RRG.4`, `EG.RRG.4` | `D.RRC.2`, `EG.RRC.2` |
| `D.RRG.5`, `EG.RRG.5` | `D.RRC.3`, `EG.RRC.3` |
| `D.RRG.6`, `EG.RRG.6` | `D.RRC.4`, `EG.RRC.4` |
| `D.RRG.1`, `D.RRG.3`, `D.RRG.7`, `D.RRG.8` and their gates | the sibling plan |

## 3. Scope

### 3.1 In Scope

- `D.RRC.1`: the record contract. `D.RRC.2`: the record validator and its tests.
  `D.RRC.3`: wiring the validator into the sibling's protected workflow and the
  required check's final behaviour. `D.RRC.4`: independent review.

### 3.2 Out of Scope

- Exception C, the hardened shell, branch protection and CODEOWNERS (sibling plan).
- Registry and identifier validation (`VERIDEX-PLAN-ID-REGISTRY`).
- Any repository-wide review-record procedure; other plans, including 3.x plans, are
  outside the trigger set.
- Editing the standard, the ledger, `AGENTS.md`, `docs/build-workflow.md`.
- Executing any pull request file in the gate.
- Any cluster or runtime change.

### 3.3 Prohibited Shortcuts

- No skip flag, no default for a missing field, no "no base" mode; a check that
  cannot run fails.
- A rule is enforced only when a mutation test fails without it.
- No `.github/` edit, push or merge, and no branch protection change by an agent,
  without the owner's own typed message naming the branch, the exact file(s) and the
  push (`AGENTS.md` Sections 12 and 16).
- Do not call a change to a MUST a "reading": a deviation is a scoped exception row.

## 4. Processes Activated

| Process | Owner | Trigger | Inputs | Outputs | Failure destination | Change |
| --- | --- | --- | --- | --- | --- | --- |
| RRC-P1 Review pass | Reviewer, separate session | Candidate branch pushed | Candidate branch | Record merged by its own evidence PR | Builder | `NEW` |
| RRC-P2 Review-record gate | The sibling's workflow `plan-review-gate.yml` | `pull_request_target` and push to `main` | Records, contract, validator from one `main` commit; pull request head as git objects | Pass or fail | PR author | `NEW` |

## 5. Invariants

1. The validator is read-only, deterministic, network-free (apart from CI fetch
   steps), wall-clock-free, and safe to rerun.
2. A missing, malformed or ambiguous input is an error, never a pass.
3. No code the gated pull request controls decides whether the gate passes: the gate
   runs one `main` commit's validator and data and reads the pull request only as git
   objects (the trust model is the sibling's).
4. A pass counts only when its record is merged to `main`; a record is never in the
   commit it reviews; merged records are immutable. A record that is invalid under the
   re-checked rules is repaired only by an owner-authorized void (`RG-13`), never by
   editing or removing it; a void never resets the pass count and never invalidates
   a later record.
5. Any byte change to a reviewed candidate invalidates its review (standard Section
   18); there is no carve-out.
6. The gate is limited to this plan's gated deliverables; it is not a repository-wide
   process.

## 6. Deliverables

| ID | Outcome | Type | Owner | Repository path | Depends on | Risk tier | Model class | Gate-test owner | Tests | Maturity transition | Exit Gate | Evidence | Rollback | Closure condition |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| D.RRC.1 | The review record, the rules and the gated-path map are defined in one contract that is not itself a plan | Contract | Platform Engineering | `docs/governance/review-record-chain-contract.md` | None | A | L | Reviewer (separate session from the D.RRC.1 author) | Static review that each rule in Section 8.4 has one ID, each deterministic Section 9, 9.1, 9.2, 14 and 18 rule is mapped or listed as a reviewer duty, the record schema and the add-time/re-check split of Section 8.2 are present, the gated map is complete (`RG-11`), and the file name has no "plan" or "phase" and no H1/H2 in its first 60 lines contains "plan" | Specified | EG.RRC.1 | Contract at merged SHA; `static` | Revert the PR | Every deterministic rule maps to a rule ID; every non-deterministic one is a reviewer duty; the map covers every gated path |
| D.RRC.2 | A validator rejects a review chain that breaks the rules and a pull request that touches a gated path without a matching passing record | Code + test | Platform Engineering | `scripts/lint-review-records.py`, `tests/test_lint_review_records.py` | D.RRC.1 | A | L | Reviewer (separate session from the D.RRC.2 builder) | Baseline pass (including a no-charter Tier B chain with four passes) plus one failing mutation per rule `RG-GEN-1`, `RG-1` to `RG-11`, `RG-13` and `RG-15`, run against temporary git repositories: record absent; stale head after a new commit or force-push (earlier commit deleted from the clone); three loops on one deliverable; abandon-and-reopen; rename of a gated file; mode-only and symlink change; plan revised on `main` after the passing record; two evidence PRs for one pass; main bytes matching no passing record (repair evidence PR must still pass); the void fixtures (a) to (d) of Section 8.2, including fixture (c), the P5-M1 trace (a defective passing record followed by a valid later loop), run both as a test and by hand; a void that tries to reset the cap; a voided `BLOCKED_*` stop still counted; a record with `different_model_from_builder: false` or a reused final-pass session; gated map missing a path; the `--draft-void` helper | Coded | EG.RRC.2 | Pytest output at merged SHA; `unit` | Revert the PR | Every rule has a failing mutation test; clean baseline passes from a clean checkout; the first `D.RRC.2` candidate descends from the merges that closed the sibling's `EG.EXC.3` and `EG.EXC.4` |
| D.RRC.3 | The validator runs in the protected workflow on every pull request and, with the check required, blocks gated changes without a record | Config + code | Platform Engineering; Repository owner | `.github/workflows/plan-review-gate.yml` | D.RRC.2 | A | L | Reviewer (separate session from the D.RRC.3 builder) | A gated pull request with no record is red; green after its records merge and the owner reruns the job; a pull request that edits the validator or the workflow is still judged by the `main` copy; the validator run over every record on `main` passes before this merges; the sibling's grep assertions on the workflow still hold; the workflow file is in this plan's gated map from this merge | Coded | EG.RRC.3 | CI runs on a mutation branch and on the merged SHA; validator output over all records; dated required-check read; `integration` | Revert the PR, with the owner-first order of Section 14.2 | Green run on `main`, red on each mutation, owner authorized the `.github/` change by typed message naming branch, file and push |
| D.RRC.4 | The validator and the wired gate are attacked by an independent reviewer and security reviewer and hold | Review record | Reviewer | `docs/evidence/review-record-chain/review-rrc-<UTC date>.md` | D.RRC.2, D.RRC.3 | A | L | Security Reviewer | Attempts: forge a snapshot; edit a merged record; reorder loops; race two evidence PRs; plant a module on the import path; inject through branch names or file names (newline, quote, option-like); oversized fetch; rerun after a validator fix lands; owner-reason reference to a row that does not bind; a malicious void, including the P5-M1 shape; a pull request adding a trigger to the protected workflow | None (a review record advances no maturity state) | EG.RRC.4 | Review report with findings, fixes, attacks; `static` and `unit` | Findings fixed forward | Every attack, result and residual risk recorded; zero open material findings; independent security pass present |

Tier and class. All are Tier A: governance validators and CI are security-controlling
paths (`AGENTS.md` Section 14) and Section 19 assigns security work Class L. Roles are
`AGENTS.md` roles (Builder, Reviewer, Security Reviewer). A demonstration attempt is
made by a Reviewer in a session separate from the Builder and from the reviewer who
raised the finding. Each `.github/` push of a candidate that differs from `main`
under `.github/`, and each agent-caused pull request event on such a branch, is an
authorization event (`AGENTS.md` Section 12).

## 7. Capability Maturity

Every material capability must be evaluated against all six cumulative states:

- **Specified:** present in the architecture.
- **Coded:** substantive source exists.
- **Declared:** GitOps manifests exist and are reachable from a parent application.
- **Reconciled:** an Argo CD `Application` exists in the target cluster.
- **Running:** desired workloads are available and Services have ready EndpointSlices.
- **Verified:** the unit-specific functional and failure tests pass with retained evidence.

### 7.1 Specified

This plan and the `D.RRC.1` contract. Not yet reviewed or approved.

### 7.2 Coded

`D.RRC.2` validator and tests and the `D.RRC.3` workflow step. None exist yet.

### 7.3 Declared

`N/A`: nothing runs in the cluster. The runtime is GitHub. Alternative proof: the
workflow file reachable from `main`.

### 7.4 Reconciled

`N/A`: no Argo CD `Application`. Alternative proof: the CI run on the merged SHA.

### 7.5 Running

`N/A`: no workload or Service. Alternative proof: the gate is green on a test pull
request with its records and red on each mutation.

### 7.6 Verified

`EG.RRC.2` (mutation tests), `EG.RRC.3` (CI) and `EG.RRC.4` (review), with retained
evidence bound to the merged SHA.

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required state | Effective maturity | Evidence |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- | --- | --- |
| Review-record gate for this plan's validators | No | No | N/A | N/A | N/A | No | `Verified` | `Not started` | None yet |

## 8. Technical Detail

### 8.1 Architecture and Ownership

- One validator `scripts/lint-review-records.py`: a single file using the standard
  library plus the pinned `pyyaml` from the sibling's
  `scripts/requirements-review-gate.txt`; no sibling imports. Platform Engineering
  owns it and the contract. The workflow, the hardening script and the CODEOWNERS
  rows are the sibling plan's.
- Rejected alternatives:

| Option | Result |
| --- | --- |
| Records in the PR description | Rejected: editable, no history, no base, no rerun on edit |
| Records committed inside the code PR | Rejected: changes the head and invalidates the review (Section 18, no carve-out) |
| Key the chain on the PR number | Rejected: a new PR resets the count |
| Reviewed commits found through `refs/pull/*` | Rejected: a force-push removes them |
| Protected `refs/review/*` or tags | Rejected: needs a credentialed ref-write path |
| One tree hash only | Rejected: no per-file scope for Delta Review |
| **Chosen:** chain keyed on (plan, deliverable, loop, slot); each record holds a snapshot of the deliverable's gated paths as `{mode, oid}`; one evidence pull request per pass merged before the code PR opens; the candidate is fetched from a validated branch only when a record is added | Later checks use records alone |

### 8.2 State and Data Model

Record path: `docs/evidence/review-record-chain/review-records/<D.RRC.n>/L<loop>-<NN>.yaml`;
void path: `.../<D.RRC.n>/V<MM>.yaml`. No PR number is in the name, so two evidence
pull requests for one `(deliverable, loop, slot)` add the same path and git refuses
the second.

Flow (the acknowledgement point is before the code PR opens, so Section 18's MUST is
met, not reinterpreted):

1. The builder pushes a candidate branch `review/<slug>` (pattern
   `^review/[a-z0-9][a-z0-9._-]{0,60}$`). No code pull request is open.
2. A reviewer in a separate session reviews the exact `candidate_sha` and writes the
   pass record.
3. The record lands through its own docs-only evidence pull request merged to `main`.
   The evidence job fetches the one named branch, checks `candidate_sha` is its tip or
   an ancestor, and recomputes the snapshot from git.
4. Steps 1 to 3 repeat until a full pass finds nothing (the passing record). Any
   open `UNCONFIRMED` finding in a security, authorization, tenant-isolation,
   secret-custody or data-loss area, or in a Tier A packet, has the owner's
   acknowledgement row in the ledger (`owner_ack_ref`) before the passing record is
   merged (`RG-5`), which is before the code PR exists.
5. Only then the author opens the code pull request with head equal to
   `candidate_sha`. The gate compares the head with the passing record.
6. Opening the code PR before the passing record merges is a deviation the reviewer
   flags (R5); the gate stays red until the record merges, so it cannot merge early.

Loops. A chain is a series of loops. A loop is a run of slots starting with a `full`
pass in slot 1 and ending when a non-voided record carries `stop: passing`. A new
record continues the highest loop while that loop's last non-voided record is not
`stop: passing`; otherwise it is slot 1 of the next loop, which must be `full`. This
is decided when the record is added (add-time only, never re-checked), so a later
void cannot make an earlier loop look open again. A loop caps at five slots (Section 9
default); continuing past the cap or after a `BLOCKED_*` stop needs an
`owner_reason_ref`. A passing stop completes a review, so a later change to the
deliverable starts a new loop with a fresh `full` pass at the new head. Whether the
reviewed bytes are the bytes on `main` is `RG-10`.

Add-time and re-check. Add-time only: `RG-2` (snapshot recomputation, `fix_paths`
equality, `delta` legality), the candidate-branch part of `RG-3`, the loop-start
decision of `RG-1`, the reference resolution of `RG-4` and `RG-5`, `RG-8` and
`RG-13`. Re-checked by `RG-9` on the non-voided chain (voided records contribute
only their slot, their non-passing `stop` and their sessions): the structural part of
`RG-1` (slot and loop numbering; the record in slot 1 of a loop is `full`, whether or
not it is later voided), the record-intrinsic parts of `RG-3`, `RG-4` (caps), `RG-5`
(field rules), `RG-6`, `RG-7` and `RG-15`. The first record of a deliverable's chain
has `fix_paths` equal to every path of its snapshot (a diff against the empty
snapshot). Because `RG-2` and the loop-start decision are not re-run, voiding a
record never invalidates a later one.

Voids (repair). A void is a separate file `V<MM>.yaml` in the deliverable's records
directory (`MM` contiguous from 1 over the chain), so it never disturbs the
contiguity of `L<loop>-<NN>` slots and may name any earlier record of the same
deliverable's chain, in any loop. It carries `voids` (the path), a `reason`, and an
`owner_reason_ref` that must name an `O<n>` ledger row, not an ADR, whose text
contains the voided record's path (an agent can author an ADR; the ledger binds only
through the owner's merge). `RG-13` accepts a void only when the named record fails
one of the re-checked rules (`RG-1` structure, `RG-3`, `RG-5`, `RG-6`, `RG-15`) as
evaluated now against the chain up to that record; a void of a valid record, or a
second void of the same record, is an error. Effects: the voided record is excluded
from the re-checked content rules; its slot still counts toward the five-slot cap of
its loop and toward the finding history; a voided record's non-passing `stop`
(`BLOCKED_OSCILLATION`, `BLOCKED_REVIEW_CAP`, `BLOCKED_BUDGET`) still takes effect for
the next slot (`RG-4`), and its reviewer session still counts as used in the loop
(`RG-15`), so a void cannot erase a stop, free a used session or reset the count.
Voiding a passing record that has a later loop does not reopen its loop and does not
affect the later loops, which stand. Voiding the latest passing record of a chain
leaves the chain without a passing latest record, so the gate stays red (`RG-9`)
until a new `full` record is added as the next slot of the still-open loop.

Hand model of the rules (run today, `VERIFIED` by a small script that models
slot structure, `RG-6` and `RG-15` by one session field each, and `RG-9`; the same
fixtures are tests in `D.RRC.2`):

| Fixture | Chain | Re-check before void | Re-check after the void |
| --- | --- | --- | --- |
| (a) defect mid-loop | `L1-01` full, a verifier-attempt session equal to the Builder's (fails `RG-6`); `L1-02` delta, `changes_requested`; `L1-03` full, `stop: passing` | `RG-6` on `L1-01` | `V01` voids `L1-01`: no errors |
| (b) defect found after the loop passed | `L1-01` as in (a); `L1-02` full, `stop: passing`, different sessions | `RG-6` on `L1-01` | `V01` voids `L1-01`: no errors; no new slot |
| (c) P5-M1: defective passing record followed by a valid later loop | `L1-01` full; `L1-02` full, `stop: passing`, reviewer session equal to `L1-01`'s (fails `RG-15`); `L2-01` full, `stop: passing`, different builder and reviewer sessions | `RG-15` on `L1-02` | `V01` voids `L1-02`: no errors (loop 1 is not reopened, loop 2 stands, the latest non-voided record `L2-01` is passing) |
| (d) the only passing record is voided | `L1-01` full; `L1-02` full, `stop: passing`, reused reviewer session | `RG-15` on `L1-02` | `V01` voids `L1-02`: `RG-9` red (latest non-voided record not passing); after `L1-03` is added as slot 3 of the open loop with a fresh reviewer session: no errors |

The git trace of fixture (c): three record files `L1-01.yaml`, `L1-02.yaml`,
`L2-01.yaml` and, after the owner's ledger row names `L1-02.yaml`, `V01.yaml` added
by an evidence pull request that touches only the records directory (`RG-8`).

A helper `scripts/lint-review-records.py --draft-void <path>` (tested in `D.RRC.2`)
prints the void file and the path for the owner's ledger text; the owner merges the
evidence pull request and the ledger row.

References. `owner_reason_ref`, `owner_ack_ref`, a registry status and a Section 15
row are resolved when the record is added, at the first-parent commit before the
commit that added the record (`git log --diff-filter=A --format=%H -n 1 -- <path>`,
then its first parent), which is deterministic across merge methods. Later chain
checks do not re-resolve them against a changed `main`.

Record fields:

```yaml
schema: 1
kind: review                  # review (a void uses the keys listed below)
plan: VERIDEX-REVIEW-RECORD-CHAIN
deliverable: D.RRC.2          # active registry entry named in the contract's gated map
loop: 1
pass: 2                       # the slot number within the loop
pass_type: delta              # full | delta
packet: {path: docs/governance/review-record-chain-plan.md, revision: "1", blob_sha: 40-hex}
candidate_branch: review/rrc-2
candidate_sha: 40-hex
snapshot:                     # every gated path of this deliverable at candidate_sha; {mode, oid}
  scripts/lint-review-records.py: {mode: "100644", oid: 40-hex}
tier: A                       # A | B | C
started_utc: 2026-12-02T10:00:00Z
reviewer: {role: tier2-reviewer, class: L, session: s-r2, independence_tier: 2, different_model_from_builder: true}
builder: {class: L, session: s-b1}
fix_paths: [scripts/lint-review-records.py]   # must equal the snapshot diff from the previous record when added
delta_scope: [scripts/lint-review-records.py, tests/test_lint_review_records.py]
attacks:
  - {target: scripts/lint-review-records.py, method: mutation, result: blocked}
tests_run: {command: "python3 -m pytest -q tests/test_lint_review_records.py", result: pass}
verdict: changes_requested    # pass | changes_requested
cost: {unit: usd, amount: 1.25}
owner_reason_ref: null        # O<n> row or ADR path; see RG-4
findings:
  - id: F1
    path: scripts/lint-review-records.py
    scope_paths: [scripts/lint-review-records.py]
    recurs_of: null
    class: material           # material | non_material | unconfirmed
    area: other               # security | authorization | tenant_isolation | secret_custody | data_loss | other
    demonstration_ref: tests/test_lint_review_records.py::test_f1
    fix_ref: null
    verifier_attempts:
      - {method: reproduce, result: confirmed, session: s-v1, utc: 2026-12-02T10:10:00Z}
    residual_risk_ref: null
    owner_ack_ref: null
stop: null                    # null | passing | BLOCKED_REVIEW_CAP | BLOCKED_BUDGET | BLOCKED_OSCILLATION | BLOCKED_FINDINGS
```

A void record uses the keys `schema`, `kind: void`, `plan`, `deliverable`, `voids`
(path), `reason`, `owner_reason_ref`, `started_utc`.

Rules from standard Sections 14 and 19 (Tier B passes beyond 3, the 50% budget rule,
the Tier A cap of 11, Tier C escalation, Delta Routing, the budget) apply only to a
plan with a `loop_charter:` block (Agent-Team profile, optional). This plan opts out
(Section 8.7), so only the Section 9, 9.1 and 9.2 rules and the Section 18 and 19
record-field rules named in `RG-5` and `RG-15` apply to its chain. Record file cap
64 KiB. The loader is the sibling plan's strict loader (events, one document, no
duplicate keys, anchors, merge keys or tags, every scalar a string, then exact field
grammars).

### 8.3 API and Event Contracts

Command line: `python3 -I <trusted>/scripts/lint-review-records.py --repo <dir>
--main-sha <sha> --head <sha> --base <sha> [--print-fetch-ref] [--draft-void
<path>]`. `--repo` is a git repository used only as data; every pull request input is
read with `git show <sha>:<path>`, `git ls-tree -r -z` and `git diff --no-renames
-z`. No pull request file is read from a working tree or executed. Exit 0 pass; each
error prints one line citing a rule ID; exit 1.

`RG-GEN-1`: `--base` and `--main-sha` are mandatory, with no default; an unresolvable
SHA is an error; base equal to head while any record or gated path is in scope is an
error. The trigger diff is the three-dot (merge-base) diff `base...head`. Every diff
uses `--no-renames` with `-z`; names under the records directory and the gated globs
are matched against fixed patterns and anything else there is an error; other names
are simply ungated.

Wiring (`D.RRC.3`). The step runs in the sibling's protected workflow, after the
hardening script, under that workflow's trust model: one `MAIN_SHA` resolved after
`git fetch origin main` for the validator, the contract, the ledger, the records and
the plan blob; the validator extracted from `MAIN_SHA` and run with the sibling's
virtual-environment interpreter under `-I`; fetches authenticated per step; no pull
request file executed. For an evidence pull request the validator, not the shell,
parses the added record names and prints one validated refspec (`--print-fetch-ref`);
bash re-checks it against
`^\+refs/heads/review/[a-z0-9][a-z0-9._-]{0,60}:refs/remotes/origin/cand/[a-z0-9][a-z0-9._-]{0,60}$`
before fetching. The push job adds `RG-10` and `RG-11` and the `main` copy of this
plan's tests. Editing the workflow file for this step is a gated change of this plan
(its file belongs to `D.RRC.3` in the gated map from the merge of `D.RRC.3`).

What stays review-enforced, honestly: between the sibling's shell merge and the merge
of `D.RRC.3`, a weakening change to the workflow is covered by code-owner review only;
the sibling's hardening script, pin and contract are not in this chain (code-owner
review only); reviewer identity and independence; a pull request not being opened
before the passing record (R5).

### 8.4 Transactions, Idempotency, and Ordering

Rules, each with at least one mutation test. Which rules run at add time and which on
every gate run is stated in Section 8.2.

1. `RG-1` Record parses (64 KiB cap, strict loader, known keys only, matching the
   Section 8.2 schema); the file name `L<loop>-<NN>.yaml` matches `loop` and `pass`;
   exactly one file per `(deliverable, loop, slot)`; `deliverable` is an `active` `D.`
   entry of the plan's registry named in the gated map; within a chain loops are
   contiguous from 1, slot numbers inside a loop are contiguous from 1 (voided records
   keep their slots), and the record in slot 1 of a loop is a `full` pass (even if
   voided later). The loop-start decision (a record is slot 1 of the next loop only
   when the highest loop's last non-voided record is `stop: passing`, otherwise it
   continues that loop) is checked when the record is added and is not re-checked.
2. `RG-2` Snapshot-derived scope (add time only). `fix_paths` equals the set of paths
   whose `{mode, oid}` differ between the previous non-voided record's snapshot and
   this one (or appear in only one), or every path of the snapshot for the first record
   of a deliverable's chain; a mode other than `100644`/`100755` (symlink `120000`,
   gitlink `160000`) is an error. When the record is added the validator recomputes
   the snapshot of the deliverable's gated paths from `candidate_sha`'s tree and
   requires an exact match. If the previous candidate is not an ancestor of this one
   or cannot be resolved (history rewritten), this pass must be `full`. A pass may be
   `delta` only when every changed path is within the findings' `scope_paths` and none
   matches the contract's default Tier A path list (the security-controlling paths of
   `AGENTS.md` Section 14, owned by the contract; a charter, if one exists, can only
   add paths).
3. `RG-3` A `stop: passing` record is a `full` pass with zero material findings,
   `verdict: pass`, at least one `attacks` entry and `tests_run.result: pass`
   (record-intrinsic, re-checked). When a record is added, `candidate_sha` is the tip
   of, or an ancestor of, the fetched candidate branch (add time only).
4. `RG-4` Caps and owner reasons. A loop has at most five slots (voids add none, but
   voided records keep theirs); a pass above the cap, and any pass after
   `BLOCKED_REVIEW_CAP`, `BLOCKED_BUDGET` or `BLOCKED_OSCILLATION` (also from a voided
   record), needs `owner_reason_ref`. A reference resolves only if it names an `O<n>`
   row in `docs/evidence/gate-ledger.md` or an existing ADR path in the tree resolved
   as in Section 8.2 (existence only; meaning is reviewer duty).
5. `RG-5` Findings. Each finding has at least one demonstration attempt (method,
   result, session, UTC) by a Reviewer in a session separate from the Builder and from
   the reviewer who raised it; a finding in a security, authorization,
   tenant-isolation, secret-custody or data-loss area needs two attempts of different
   methods; `class: material` needs a `confirmed` attempt and a `demonstration_ref`;
   `class: unconfirmed` only when no attempt confirmed it and then needs a
   `residual_risk_ref` resolving to a Section 15 row and, for a Tier A packet or a
   security-area finding, an `owner_ack_ref` resolving as in `RG-4` before a passing
   record is accepted.
6. `RG-6` `recurs_of` links resolve to earlier findings in the chain; a finding chain
   that appears in a third pass carries `stop: BLOCKED_OSCILLATION`. No attempt's
   `session` equals the Builder's or the reviewer's session on that pass.
7. `RG-7` Immutability: a record present at `--base` is byte-identical at head and is
   not renamed, moved or removed; its `plan`, `deliverable`, `loop` and `pass` do not
   change.
8. `RG-8` Classification from the diff (add time): a diff whose changed files are all
   review-record files (including `V<MM>.yaml`) is an evidence PR. It must add exactly
   one new `L` record that is the next slot of the chain on `--main-sha`, or exactly
   one void file that is the next `V` number; a diff that mixes record files with
   others fails; a file under the records directory not matching the name patterns is
   an error; every other diff is a code PR gated by `RG-9`. Evidence PRs need no
   record of their own.
9. `RG-9` Gate. The trigger set is the union of the globs in the contract's gated map
   for this plan, read at `--main-sha`, never from the pull request. If the three-dot
   diff (old and new names) touches none, the gate passes. If it touches any, then for
   each touched deliverable the non-voided chain on `--main-sha` must pass the
   re-checked rules of Section 8.2; its latest non-voided record must be
   `stop: passing`; its `candidate_sha` must equal `--head`; its snapshot must equal
   the head's snapshot of the deliverable's gated paths; and `packet.blob_sha` must
   equal the blob of `packet.path` at `--main-sha`. One code PR at a time per
   deliverable is intended.
10. `RG-10` State-based main check (from `D.RRC.3`). For each deliverable, the snapshot
    of its gated paths at `--main-sha` equals the snapshot of some non-voided
    `stop: passing` record of its chain, or is empty when the chain has no records. It
    is evaluated in the push job only, not in pull request runs, so it never blocks the
    evidence pull requests that repair it; it stays red on `main` until a record covers
    the current bytes. Repair: a review pass of the current `main` bytes (a candidate
    branch at `main`'s tip), then its evidence PR. It compares bytes only, so squash,
    rebase and merge commits are covered. It does not prevent two green pull requests
    from merging into unreviewed bytes (Section 1, A3 scope).
11. `RG-11` Map completeness (from `D.RRC.3`): every path in the Repository-path cells
    of this plan's gated deliverables (grammar: backticked repository-relative paths
    separated by commas) and the workflow file match a gated glob or a contract
    `exclusions` entry; the workflow file belongs, in the map, to `D.RRC.3` (the later
    deliverable in dependency order edits a file the sibling created); other globs are
    disjoint; `.github/CODEOWNERS` is excluded (other plans edit it; the sibling's
    guard test covers it); the validator is a single file with no repository imports
    and no `importlib`/`__import__`/`exec`/`eval`.
12. `RG-13` Void (add time), as in Section 8.2.
13. `RG-15` Record field checks from Sections 9.1, 18 and 19: `reviewer.class` is not
    lower than `builder.class` (order S, M, L); `different_model_from_builder` is
    `true`; `reviewer.independence_tier` is at least the Exit Gate minimum listed in
    the contract; the reviewer session of a final (`stop: passing`) pass is not a
    reviewer session used earlier in the same loop, voided records included.

Gated deliverables, stated here for review: `D.RRC.1`, `D.RRC.2` and `D.RRC.3` (the
workflow file). Records for them precede a wired gate, so until `D.RRC.2` merges they
are written by hand and checked against the contract by the reviewer; records of
`D.RRC.2` and later are run through the merged validator. Bootstrap: before `D.RRC.3`
merges, the merged validator is run over every record on `main` and the output is
retained as `EG.RRC.3` evidence. A hand-written record found invalid is repaired by an
owner-authorized void (Section 8.2).

Reviewer duties (not machine-decidable): R1 reviewer freshness, different model and
independence tier; R2 truthfulness of `session` fields; R3 `scope_paths` are honest
and `recurs_of` reflects real recurrence; R4 a `demonstration_ref` is a command, test
or trace another reader can re-run; R5 the code pull request is not opened before the
passing record merges; R6 an `O<n>` or ADR reference actually authorizes what the
record says, and an agent-executed ledger merge is not mistaken for the owner's; R7
semantic interaction of separately reviewed pull requests; R8 the owner reruns the
gate job before merging, so the status reflects current `main`; R9 the pre-PR
Candidate Review Gate content of Section 18, if the Agent-Team profile were adopted.

Ordering: evidence pull requests are merged by the owner in pass order. A rerun is a
GitHub write, done by the owner.

### 8.5 Runtime and Capacity Model

A few small files and bounded `git` read commands per run (`ASSUMED`; measured at
`D.RRC.2`); one single-ref fetch for an evidence pull request. Caps: 64 KiB per
record, 10-minute job timeout (the sibling's).

### 8.6 Immutable, Idempotent, and Repeatable Delivery

- Immutable: records append-only; dependencies in the sibling's
  `scripts/requirements-review-gate.txt`.
- Idempotent: the validator only reads git objects and files; reruns give the same
  result for the same `MAIN_SHA`.
- Repeatable: `python3 -I scripts/lint-review-records.py --repo . --main-sha
  origin/main --base origin/main --head HEAD` and
  `python3 -m pytest -q tests/test_lint_review_records.py` from a clean checkout with
  history.

### 8.7 Agent-Team Loop Charter

`Not applicable`: the Agent-Team profile is not used, so there is no
`loop_charter:` block. The Section 9 default of five independent review passes
applies, with up to 5 builder self-check iterations and an independent security
pass (`AGENTS.md` Section 14). Builder, Tier 2 reviewer and security reviewer run
in separate sessions.

Label material claims `VERIFIED`, `DOCUMENTED`, `ASSUMED`, or `UNKNOWN`.

## 9. Failure Model

| Failure | Durable state | Caller result | Retry/recovery owner | Reconciliation | Alert threshold |
| --- | --- | --- | --- | --- | --- |
| This plan slips past the A2 expiry | Exception A2 only | A2 lapses 2026-12-11; at the expiry the owner extends or rolls back the 4.0.0 activation (O82 item 2); exception C is unaffected | Planner, owner | A2 extension row proposed at the 2026-11-20 checkpoint | Any missed slot R1 to R5 |
| A PR touches a gated path with no record, an old head, or a stale packet | PR branch | `RG-9` fails | PR author | Review the new head; land the record; owner reruns | Any occurrence |
| Force-push removes the previous candidate | PR branch | Next pass forced `full`; chain validates from snapshots | Reviewer | Review the new head | Any occurrence |
| A new PR or branch is opened to reset the count | PR branch | `RG-1` and `RG-4` continue the chain | Reviewer | Owner records a ledger row beyond the cap | Any occurrence |
| Two evidence PRs for one pass | PR branch | Same path: git conflict, then `RG-8` | Second author | Rebase and renumber | Any occurrence |
| A merged record is edited, moved or removed | `main` if merged | `RG-7` fails | PR author | Restore; correct by a void or a new record | Any occurrence |
| Gated bytes on `main` match no passing record, including two green PRs merged together | `main` | Push job `RG-10` red; pull request runs unaffected, so the repair evidence PR can merge | Reviewer, owner | A review pass of the current `main` bytes, then its evidence PR | Any occurrence |
| A hand-written record is invalid, in an open or a closed loop, or is a passing record followed by a valid later loop | `main` | Chain fails a re-checked rule | Owner | Owner-authorized void file (`RG-13`); fixtures (a) to (d) show the chain turning green with no re-run of `RG-2` and no loop reopened, except fixture (d) which needs a new full record | Any occurrence |
| Validator false reject once the check is required | Every open PR | Every PR blocked (the sibling's workflow has no path filter) | Repository owner | The sibling's Section 14.2 order: remove the required check first, merge the fix with its records loop, restore | Any occurrence |
| A gated validator or test is reverted once the check is required | The reverted pull request | `RG-9` red: the head snapshot matches no latest passing record | Repository owner | Section 14.2 owner-first order, or a review loop of the reverted bytes | Any occurrence |
| Base, main or head SHA cannot be resolved | None | `RG-GEN-1` fails closed | Platform Engineering | Fix the event inputs | Any occurrence |
| Oversized or malformed input, oversized fetch | None | Rejected or job times out; fails closed | PR author | Reduce input | Cap reached |

## 10. Observability and SLOs

| SLI | SLO/threshold | Measurement | Alert | Dashboard |
| --- | --- | --- | --- | --- |
| Record gate pass on `main` | 100% | The push job (`RG-10`, `RG-11`) on every push to `main`; a watched signal, not a required check | A red push run is a defect to repair by a new record or fix; the owner watches it | GitHub Actions |
| Mutation coverage | Every rule ID has a failing test | Pytest count | A rule with no test | CI log |

No cluster metrics apply.

## 11. Security and Privacy

- Authentication and authorization: the gate grants nothing; the workflow token and
  trust model are the sibling's (read-only).
- Tenant isolation: not applicable; no tenant data is read.
- Data: records hold identifiers, paths, object ids, session labels, costs and
  timestamps only; unknown fields are rejected.
- Abuse controls: strict YAML loader, size caps, repository-relative paths, `-z`
  name parsing against fixed patterns, git object names validated as 40 hex, branch
  names validated by pattern, no pull request text as input.
- Audit and custody: append-only records in Git; `RG-7`, `RG-10` and `RG-13` as
  integrity checks.

## 12. Migration and Compatibility

- Order: `D.RRC.1`; then, after the sibling's `EG.EXC.3` and `EG.EXC.4`, `D.RRC.2`,
  `D.RRC.3` and `D.RRC.4`.
- Mixed-version behaviour: the gate covers only this plan's gated paths; other plans
  and 3.x plans are untouched.
- No database or API change; no backfill; each pull request reverts cleanly (rollback
  of the workflow follows Section 14.2).

## 13. Exit Gates

| ID | Assertion | D/invariant | Maturity transition | Method/command | Proof class | Pass threshold | Evidence | Validity/revalidation triggers | Result |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| EG.RRC.1 | Every deterministic Section 9, 9.1, 9.2, 14, 18 rule maps to one contract rule ID, every non-deterministic one is a reviewer duty, the schema and the add-time/re-check split are present, the gated map is complete, and the contract is not a plan | D.RRC.1 | Specified | Static review of the contract against the standard and Section 8.4; `RG-11` run on the real contract; a direct check that `is_plan` is false for the file (an import of `lint-plan-template.py`) | static | Zero unmapped rules; map covers every gated path; `is_plan` false. Minimum independence tier 2 | `docs/governance/review-record-chain-contract.md` | Standard or contract change | `PENDING` |
| EG.RRC.2 | The validator accepts clean chains and rejects a mutation of each rule, and was started only after the sibling's hardening gates closed | D.RRC.2 | Coded | `python3 -m pytest -q tests/test_lint_review_records.py`; `git merge-base --is-ancestor` of the merge commits of the sibling's `EG.EXC.3` and `EG.EXC.4` evidence against the first `D.RRC.2` candidate | unit | Baseline passes; one failing mutation per rule `RG-GEN-1`, `RG-1` to `RG-11`, `RG-13` and `RG-15`, each citing its ID; the three-loop, force-push, abandon-and-reopen, rename, mode-only, plan-revised, two-evidence-PRs and main-bytes (with a repair evidence PR passing) fixtures behave as Sections 8.2 and 8.4 state; fixtures (a) to (d) of Section 8.2 give the results of the hand model, including (c); a cap-reset attempt and a voided `BLOCKED_*` stop are rejected or counted as stated; a passing record with `different_model_from_builder: false` or a reused final-pass session is rejected; ancestry holds. Minimum independence tier 1 | Pytest output at the merged SHA | Validator or contract change | `PENDING` |
| EG.RRC.3 | The wired gate blocks a gated PR without a record, cannot be replaced by a PR, and the required check holds with the record gate active | D.RRC.3 | Coded | CI runs on a mutation branch and the merged SHA; the validator over every record on `main`; the sibling's workflow grep list run again on the final workflow; dated read of `required_status_checks` | integration | Red on each mutation and on the unrecorded gated PR, green after the record; every grep holds; `plan-review-gate` listed as required with the GitHub Actions source; the sibling's `EG.EXC.4` has passed (this gate with it ends exception A2). Minimum independence tier 1 | CI links, validator output, API output, owner authorization references | Workflow or branch protection change | `PENDING` |
| EG.RRC.4 | An independent reviewer and security reviewer attacked the validator and the wired gate and no material finding is open | D.RRC.4 | None | Review record per Section 9 | static | Every attack, result and residual risk recorded; zero open material findings. Minimum independence tier 2 | `docs/evidence/review-record-chain/review-rrc-<UTC date>.md` | Any validator or workflow change after the review | `PENDING` |

## 14. Rollback

### 14.1 Triggers and Authority

A false reject on `main`, an escaped invalid input, or a record gate that blocks every
pull request. The repository owner authorizes any rollback.

### 14.2 Application and GitOps Reversal

The sibling's workflow is a required check; the sibling's Section 14.2 order applies:
the owner removes the required check first, then the revert or fix merges, then the
owner restores the check and records any needed ledger row the same day. Once
`D.RRC.3` is required, a revert of `D.RRC.1` or `D.RRC.2` is not a normal revert: the
reverted bytes match no latest passing record, so `RG-9` is red on that pull request;
use the same owner-first order, or run a review loop of the reverted bytes first.
Before `D.RRC.3` merges those reverts are normal. If `D.RRC.3` is reverted, exception
A2 has not ended and no ledger row is needed; if it had ended, a new ledger exception
row comes first. An agent changes none of these settings.

### 14.3 Database and Data Handling

None. A record merged by mistake is corrected by a void or a new record; history keeps
the original.

### 14.4 Event, Workflow, and Object Handling

None. Runs in flight finish on the old workflow.

### 14.5 Rollback Verification

After a revert, `python3 -m pytest -q tests` and the remaining validators pass on the
reverted tree, and a dated read of branch protection shows which required contexts
remain.

## 15. Residual Risks and Deferred Work

| Risk/work | Severity | Temporary control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |
| Exception A2 lapses on 2026-12-11 because this plan cannot finish in time | High | Planner proposes at the 2026-11-20 checkpoint that the owner pre-approve an A2 extension row to 2027-01-29 (the planner's own invention, `ASSUMED`, owner decides); A3 and A4 expire 2027-01-31 | Repository owner | 2026-12-11 | Owner decision |
| The consolidated draft row is not merged; relayed decisions bind only through a ledger row; the ID is chosen when drafting and re-checked by the owner at merge | Medium | Authority `DOCUMENTED` only | Repository owner | Before plan approval | Owner action |
| Under `strict: false` two separately green PRs for one deliverable can combine on `main` into bytes no reviewer saw (standard Section 18); CI does not prevent it; `RG-10` is a non-required push signal; strict mode was rejected 2026-10-05 | Medium | Added to A3's scope in the proposed row with expiry 2027-01-31 (relayed owner decision, formally documented accepted exception); R8 (owner reruns before merging), one code PR at a time per deliverable, the `RG-10` push job watched by the owner | Repository owner | 2027-01-31 | Deferred |
| Review-loop rules stay review-enforced for every other 4.x packet; the sibling's files are covered by code-owner review only | Medium | Scoped exceptions A3 and A4 in the proposed row, expiry 2027-01-31 or a 4.1.0 change | Repository owner | 2027-01-31 | Deferred |
| Reviewer freshness, different model and session truthfulness cannot be proved by a script | Medium | Reviewer duties R1 to R4 | Repository owner | Until a verifiable identity source exists | Deferred |
| Typed authorizations for the `.github/` push of the `D.RRC.3` candidate, agent-caused pull request events on that branch, and the final required-check state (owner actions) | High | Each waits for a typed message naming branch, exact file and push | Repository owner | At `D.RRC.3` | Owner action |
| Semantic interaction of separately reviewed PRs with no byte conflict | Low | Reviewer duty R7 | Reviewer | First real use | Deferred |
| PR-head tests are not run in CI (only the reviewer's `tests_run`) | Low | `main`-copy tests run on every push | Platform Engineering | Deferred | Deferred |
| Later maintenance of a gated validator needs a new review loop | Low | Stated in Section 8.2 | Repository owner | First change | Deferred |

## 16. Evidence Manifest

| Evidence | D/EG | Plan revision | Proof class | Tested commit | Image digest | Target identity | UTC window | Captured by | Commands | SHA-256/immutable ID | Retention | Result | Limitations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| None yet | D.RRC.1 to D.RRC.4, EG.RRC.1 to EG.RRC.4 | 1 | static | Not yet verified | N/A | Not applicable | Not yet | Not yet | Not yet | Not yet | Repository history | `PARTIAL` | Plan only; no build has started |

### Closure Readiness and Verdict Reference

- Mandatory Exit Gates: all `PENDING`
- Required capability maturity: not met
- Rollback viability: not yet tested
- Residual-risk authorization: not yet requested
- Evidence Manifest: incomplete
- Readiness: `OPEN`
- Closure record: Not yet created
- Closure verdict/UTC/approver: Not yet
