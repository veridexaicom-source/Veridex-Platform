# Review Record Gate and Independent Review Plan

## Document Control

| Field | Value |
| --- | --- |
| Status | `DRAFT` |
| Plan ID | `VERIDEX-REVIEW-RECORD-GATE` |
| Plan revision | `1` |
| Standard version | `VERIDEX-PLAN-STANDARD` `4.0.0` (`ACTIVE` from the merge of pull request #684, `VERIFIED`: standard Document control and gate-ledger rows O82 and O83 on `origin/main` `d643602e`) |
| Owner | Platform Engineering |
| Approver | `Pending` (adversarial Tier 2 plan review, then the repository owner) |
| Created | 2026-10-19 |
| Last revised | 2026-10-19 |
| Target | GitHub repository `veridexaicom-source/Veridex-Platform` (repository files, CI and repository settings; no cluster target) |
| Governing decisions | Root `AGENTS.md`; `docs/plan-and-phase-standard.md` Sections 9, 9.1, 9.2, 11, 13.1, 14, 18; gate-ledger rows O82 (scoped exceptions A and C) and O83; proposed row O84 (split, U1 acknowledgement, schedule priority; pull request #687, not merged, `UNKNOWN` until it merges) |
| Parent plan/register | None. Sibling plan: `docs/governance/plan-id-registry-validator-plan.md` (`VERIDEX-PLAN-ID-REGISTRY`). No dependency in either direction (Section 2). |
| ID registry | `docs/governance/review-record-gate-plan-id-registry.yaml` (scope `RRG`) |
| Supersedes | Part of the closed packet `VERIDEX-PLAN-STANDARD-4-VALIDATORS` (revisions 1 to 2.4, pull request #679, stopped at `BLOCKED_REVIEW_CAP` at review pass 5; history is a record, not edited). Its reviews: `docs/evidence/plan-standard-4-validators/plan-review-va1-pass1-2026-10-19.md` to `plan-review-va1-pass5-2026-10-19.md` (also at commit `0df6f61d` on `feat/wip-plans`). This plan starts a fresh review count at revision 1 (owner-approved split, proposed row O84). |

Planner role: planning agent. This plan is a proposal. It is not `Specified`
until the adversarial Tier 2 plan review in `AGENTS.md` (Agent Roles) closes
every finding or reaches the review cap, and the owner approves it. Nothing in
it authorizes a build step, a `.github/` change, a branch protection change or a
merge.

# Phase RRG-1 — Independent review closure and the review-record gate

## 1. Objective

Two outcomes, in this order of priority.

**Primary, time-boxed (`D.RRG.1`): close scoped exception C before 2026-12-11.**
Exception C (row O82, item 4) says Section 11 requires branch protection to
require independent ownership review for changes to the standard, its validators
and the governance adapters, that today it does not (required approving reviews
0, code-owner review off, one account), and that if the gap is not closed by
2026-12-11 the exception lapses and the standard, validators and adapters revert
to an unapproved state. The owner states a lapse is unacceptable (proposed row
O84). This plan says honestly what closes the gap and who does it:

- Code cannot supply independence. What closes it is an owner action pair:
  (1) a second eligible reviewer, meaning a second human or GitHub account that
  is not the account authoring the change, with access to the repository and
  listed as a code owner of the governed paths; and (2) branch protection on
  `main` requiring a pull request review with code-owner review and at least one
  approval. Both are the repository owner's. The plan's part is to define the
  steps, the evidence, the test and the dates, to prepare the CODEOWNERS change
  (itself a `.github/` edit needing the owner's typed authorization) and to
  record the result.
- The closure test is a dated read of branch protection plus a live blocked-merge
  test on a governed path (Section 13, `EG.RRG.1`).

**Second (`D.RRG.2` to `D.RRG.6`): a review-record gate for this plan's own
validators.** For the validator files this plan creates, a pull request that
touches them fails CI unless the review chain for them is complete: immutable
records of each review pass, merged to `main` before the code pull request opens,
that name the exact head. This implements the machine-checkable parts of
Sections 9, 9.1, 9.2, 14 and 18 for that gated chain only (owner decision H4 of
the closed packet: no repository-wide record procedure without a deliberate
4.1.0 standard change). It also hardens against the unconfirmed finding U1
(Section 8.3) and requires an independent security review of that hardening
before the validator is built.

What this plan leaves unenforced (stated once, repeated in Section 15):

- For every other 4.x packet, Sections 9, 14 and 18 stay review-enforced.
- Session identity, reviewer model and independence of the reviewer cannot be
  proved by a script.
- Reviewer-visible semantic interaction between separately reviewed pull
  requests on a non-strict branch.
- Setting required status checks and branch protection (owner actions).

Exception A (rules no validator checks): the sibling plan restates its Section 6
part. This plan's gate ends A2 for the gated chain when `D.RRG.5` is merged with
a green run on `main` (proposal text in the sibling plan, Section 1).

Proposed definition of "unapproved state" for exception C (row O82 leaves the
definition to a later row and invites this revision to propose one). Proposal for
the owner to merge as a ledger row, not a ledger edit: "If exception C lapses,
the standard, its validators and the governance adapters are `unapproved` until a
valid independent review is completed: (a) no capability may advance a maturity
state on evidence produced by those validators; (b) any new plan that declares
standard 4.0.0 needs the owner's typed acknowledgement recorded in the ledger
before it is marked `Specified`; (c) the Status of the standard is changed by a
reviewed pull request to say so. The components keep running in CI. The state
ends when the evidence of `EG.RRG.1` is recorded." The wording is the planner's
proposal.

### Schedule (hard; dates are `ASSUMED` planner estimates except the ledger's)

| Slot | Date | Content | Owner of the step |
| --- | --- | --- | --- |
| B0 | from 2026-10-20 | Owner-side onboarding for `D.RRG.1` may start now (a setting change or an invitation is not builder work); no closure is claimed before this plan is `Specified` | Repository owner |
| B1 | by 2026-10-26 | Owner decides route and designates the second reviewer (`OD-B1`, `OD-B2`) | Repository owner |
| B2 | by 2026-10-30 | Plan review closed and owner approval | Reviewer, owner |
| B3 | by 2026-11-06 | Second reviewer account has accepted access; CODEOWNERS pull request (own PR, typed authorization naming file and push) merged; `D.RRG.2` contract merged | Owner, builder |
| B4 | by 2026-11-13 | Owner sets branch protection; dated read recorded | Repository owner |
| B5 | by 2026-11-17 | Live blocked-merge test done; `D.RRG.3` hardening spec reviewed by an independent security reviewer with no open material finding | Owner, security reviewer |
| B6 | **2026-11-20 checkpoint** | On track means: `D.RRG.1` closed (`EG.RRG.1` met), `D.RRG.2` merged, `D.RRG.3` security review closed, `D.RRG.4` pass 1 record merged. If `D.RRG.1` is not closed the planner proposes at once a ledger row (extension or definition of "unapproved") for the owner | Planner |
| B7 | by 2026-11-27 | `D.RRG.4` merged | Builder |
| B8 | by 2026-12-01 | `D.RRG.5` workflow merged (typed authorization naming `.github/workflows/plan-review-gate.yml`) | Owner, builder |
| B9 | by 2026-12-03 | Live U1 test (typed authorization naming the test branch, workflow file and push); owner sets the required check after a proven green run | Owner |
| B10 | by 2026-12-08 | `D.RRG.6` review recorded | Reviewers |
| B11 | **2026-12-11** | Ledger expiry of exceptions A and C | n/a |

Three days of slack. `D.RRG.1` is last-day-safe by 2026-12-04: after that the
planner proposes the lapse-handling row. No review loop is shortened to meet a
date. Each review pass costs one small evidence pull request (Section 8.2);
estimates assume that overhead.

## 2. Preconditions and Dependencies

- Standard 4.0.0 `ACTIVE`; exceptions A, B, C live — `VERIFIED` (rows O82, O83 on
  `origin/main`). O79 is history and is not cited as governing.
- Proposed row O84 (pull request #687) is not merged: the split and U1
  acknowledgement are `DOCUMENTED` (owner message relayed to the planner,
  2026-10-19, `UNKNOWN` whether typed) until it merges.
- Branch protection on `main` — `VERIFIED` by the earlier packet's pass 4 reader
  at ~2026-10-19 11:20 UTC (not re-read by this planner): `strict: false`, 9
  required contexts, none for plans; `require_code_owner_reviews: false`;
  `required_approving_review_count: 0`; `enforce_admins: true`; merge, squash and
  rebase all allowed. Current values are `UNKNOWN` until `EG.RRG.1` reads them.
- `.github/CODEOWNERS` lists the single account for the standard, `AGENTS.md`,
  `docs/governance/`, `/scripts/lint-plan-*.py`, the build-phase adapters, the
  agent-contract checker and `.github/` — `VERIFIED` (read on `origin/main`).
  It does not list `scripts/lint-review-records.py`, the new tests or the new
  evidence directory.
- With one account, GitHub does not let an author approve their own pull request
  (`DOCUMENTED`, GitHub docs), so required code-owner review cannot be satisfied
  usefully by one account (`ASSUMED` one account). `D.RRG.1` therefore needs the
  second account.
- Whether branch protection can require code-owner review only for owned paths
  without also requiring one approval on every pull request is `UNKNOWN` (GitHub
  nests the code-owner option under required approvals). `OD-B2` asks the owner
  to read the settings page and accept the operational cost either way.
- A pull request cannot run a same-named required check from a workflow it adds
  with certainty of being ignored: this is `UNCONFIRMED` finding U1 of the closed
  packet, acknowledged in proposed row O84, and addressed in Section 8.3 and
  `D.RRG.3`.
- Dependencies on the sibling plan: none. The gate reads this plan's registry
  as data and does not need the sibling's registry validator. `D.RRG.1`,
  `D.RRG.2` have no dependency at all, so the primary deliverable starts
  immediately.
- No dependency on any cluster component.

## 3. Scope

### 3.1 In Scope

- `D.RRG.1`: closing exception C (owner actions, CODEOWNERS change, evidence).
- A contract for the review record, the rules and the gated-path map.
- A hardening specification for the required check (U1), independently
  security-reviewed before the validator is built.
- A review-record validator and gate, with tests.
- One protected workflow file and the owner's required-check setting.
- An independent adversarial and security review of the validator and workflow.

### 3.2 Out of Scope

- Registry and identifier validation (sibling plan).
- Any repository-wide review-record procedure; other plans, including 3.x plans,
  are outside the trigger set. Extension is a deliberate standard change (4.1.0)
  with `docs/build-workflow.md` updated.
- Editing the standard, the ledger, `AGENTS.md`, `docs/build-workflow.md`.
- Executing any pull request file in the gate (Section 8.3).
- Changing branch protection or required checks by an agent.
- Any cluster or runtime change.

### 3.3 Prohibited Shortcuts

- No skip flag, no default for a missing field, no "no base" mode; a check that
  cannot run fails.
- Do not weaken a control to pass a test; do not claim a rule is enforced because
  the document says so — only a mutation test that fails without it counts.
- No `.github/` edit, push or merge, and no branch protection change by an agent,
  without the owner's own typed message naming the branch, the exact file(s) and
  the push (`AGENTS.md` Sections 12 and 16).
- Do not call a change to a MUST a "reading": a deviation from the standard is a
  scoped exception row (scope, reason, expiry, affected Exit Gates) or a flow
  that meets the MUST.

## 4. Processes Activated

| Process | Owner | Trigger | Inputs | Outputs | Failure destination | Change |
| --- | --- | --- | --- | --- | --- | --- |
| RRG-P1 Independent review of governed paths | GitHub branch protection | Every pull request touching a CODEOWNERS path | Pull request, second reviewer's approval | Blocked or mergeable | PR author | `NEW` (owner setting) |
| RRG-P2 Review-record gate | GitHub Actions workflow `plan-review-gate.yml` | `pull_request_target` and push to `main` | Records, contract and validator from one `main` commit; PR head as git objects | Pass or fail | PR author | `NEW` |
| RRG-P3 Review pass | Reviewer, separate session | Candidate branch pushed | Candidate branch | Record merged by its own evidence PR | Builder | `NEW` |
| RRG-P4 Hardening review | Independent security reviewer | `D.RRG.3` candidate | Hardening spec | Review record | Planner | `NEW` |

## 5. Invariants

1. A validator is read-only, deterministic, network-free (apart from CI fetch
   steps), wall-clock-free, and safe to rerun.
2. A missing, malformed or ambiguous input is an error, never a pass.
3. No code or configuration the gated pull request controls decides whether the
   gate passes: the gate runs one `main` commit's validator, contract and data,
   and reads the pull request only as git objects.
4. A pass counts only when its record is merged to `main`; a record is never in
   the commit it reviews; merged records are immutable.
5. Any byte change to a reviewed candidate invalidates its review (standard
   Section 18); there is no carve-out.
6. The gate is limited to this plan's gated deliverables; it is not a
   repository-wide process.
7. The required check can be produced only by the protected workflow file; a
   pull request that defines a same-named job fails the gate.
8. An agent changes no repository setting; branch protection and required checks
   are owner actions.

## 6. Deliverables

| ID | Outcome | Type | Owner | Repository path | Depends on | Risk tier | Model class | Gate-test owner | Tests | Maturity transition | Exit Gate | Evidence | Rollback | Closure condition |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| D.RRG.1 | Exception C is closed: a second eligible reviewer exists, branch protection requires independent code-owner review of the governed paths, and the result is evidenced | Owner action + config + evidence | Repository owner (steps); Platform Engineering (CODEOWNERS PR, evidence) | `.github/CODEOWNERS`, `docs/evidence/review-record-gate/independent-review-<UTC date>.md` | None | A | L | Reviewer (separate session from the evidence author) | Dated `gh api` reads of branch protection and CODEOWNERS errors; live blocked-merge test: a throwaway pull request by the authoring account that touches a governed path shows review required and not mergeable, and becomes mergeable only after the second account approves; the throwaway PR is then closed unmerged | Coded | EG.RRG.1 | Dated API output, test PR number and merge-state JSON; `live_runtime` | Owner restores the previous branch protection by a dated setting change recorded in the evidence file; the CODEOWNERS PR reverts | `EG.RRG.1` met and independently reviewed by 2026-12-04, or the planner has proposed a lapse-handling row |
| D.RRG.2 | The review record, the rules, the trust model and the gated-path map are defined in one contract | Contract | Platform Engineering | `docs/governance/review-record-gate-contract.md` | None | A | L | Reviewer (separate session from the D.RRG.2 author) | Static review that each rule in Section 8.4 has one ID in the contract, each deterministic Section 9, 9.1, 9.2, 14 and 18 rule is mapped, and the gated map is complete against the Section 6 cells (rule `RG-11`) | Specified | EG.RRG.2 | Contract at merged SHA; `static` | Revert the PR | Every deterministic rule maps to a rule ID; every non-deterministic one is a reviewer duty; the map covers every gated path |
| D.RRG.3 | The required check cannot be satisfied by a workflow a pull request adds; the hardening is independently security-reviewed before the validator is built | Spec + review record | Platform Engineering; Security Reviewer | `docs/governance/review-record-gate-hardening.md`, `docs/evidence/review-record-gate/security-review-hardening-<UTC date>.md` | D.RRG.2 | A | L | Security Reviewer | Attacks recorded: same-name job in an added workflow, same-name workflow name, a workflow in a subdirectory or with a changed `on:`, a reusable workflow call, a status posted by another workflow, required-check app binding, an added workflow with a hostile `pull_request_target`, a `.github/` file renamed; each with result and residual risk | None (a spec and a review record advance no maturity state) | EG.RRG.3 | Review report; `static` | Findings fixed forward; the report is append-only | Zero open material findings and the review states whether U1 stays `UNCONFIRMED`; `D.RRG.4` does not start before this closes |
| D.RRG.4 | A validator and gate rejects a review chain that breaks the rules and a pull request that touches a gated path without a matching passing record | Code + test | Platform Engineering | `scripts/lint-review-records.py`, `scripts/requirements-review-gate.txt`, `tests/test_lint_review_records.py`, `tests/test_codeowners_review_gate.py` | D.RRG.3 | A | L | Reviewer (separate session from the D.RRG.4 builder) | Baseline pass (including a no-charter Tier B chain with four passes) plus one failing mutation per rule `GEN-1` and `RG-1` to `RG-12`, run against temporary git repositories: record absent; stale head after a new commit or force-push (earlier commit deleted from the clone); three loops on one deliverable; abandon-and-reopen; rename of a gated file; mode-only and symlink change; plan revised on `main` after the passing record; two evidence PRs for one pass; main bytes matching no passing record; same-name job in an added workflow; gated map missing a path; a validator importing a sibling module or using `importlib`; CODEOWNERS line removed | Coded | EG.RRG.4 | Pytest output at merged SHA; `unit` | Revert the PR | Every rule has a failing mutation test; clean baseline passes from a clean checkout |
| D.RRG.5 | The gate runs on every pull request in one protected workflow and, once the owner sets it required, blocks gated changes without a record | Config + code | Platform Engineering; Repository owner (required check) | `.github/workflows/plan-review-gate.yml` | D.RRG.4 | A | L | Reviewer (separate session from the D.RRG.5 builder) | A gated pull request with no record is red; green after its records merge and the owner reruns the job; a pull request that edits the validator or the workflow still gets judged by the `main` copy; a pull request that adds a workflow with the protected job name is red (live U1 test, authorized); grep assertions of Section 13; the validator over every record on `main` passes before the check is set required | Coded | EG.RRG.5 | CI runs on a mutation branch and on the merged SHA; live U1 test result; dated branch protection read; `integration` and `live_runtime` | Revert the PR, but once the check is required the owner first removes it from required status checks (Section 14.2) | Green run on `main`, red on each mutation, U1 live test recorded, owner authorized the `.github/` change in a typed message naming branch, file and push |
| D.RRG.6 | The validator and workflow are attacked by an independent reviewer and security reviewer and hold | Review record | Reviewer | `docs/evidence/review-record-gate/review-rrg-<UTC date>.md` | D.RRG.4, D.RRG.5 | A | L | Security Reviewer | Attempts: forge a manifest; edit a merged record; reorder loops; race two evidence PRs; plant a module on the import path; inject through branch names or file names (newline, quote, option-like); oversized fetch; rerun after a validator fix lands; owner-reason reference to a row that does not bind; U1 variants again against the real workflow | None (a review record advances no maturity state) | EG.RRG.6 | Review report with findings, fixes, attacks; `static` and `unit` | Findings fixed forward | Every attack, result and residual risk recorded; zero open material findings; independent security pass present |

Tier and class. All are Tier A: governance validators, CODEOWNERS, branch
protection and CI are security-controlling paths (`AGENTS.md` Section 14) and
Section 19 assigns security work Class L. Roles are `AGENTS.md` roles (Builder,
Reviewer, Security Reviewer). A demonstration attempt is made by a Reviewer in a
session separate from the Builder and from the reviewer who raised the finding.

## 7. Capability Maturity

Every material capability must be evaluated against all six cumulative states:

- **Specified:** present in the architecture.
- **Coded:** substantive source exists.
- **Declared:** GitOps manifests exist and are reachable from a parent application.
- **Reconciled:** an Argo CD `Application` exists in the target cluster.
- **Running:** desired workloads are available and Services have ready EndpointSlices.
- **Verified:** the unit-specific functional and failure tests pass with retained evidence.

### 7.1 Specified

This plan and the `D.RRG.2` contract. Not yet reviewed or approved.

### 7.2 Coded

`D.RRG.1` CODEOWNERS change, `D.RRG.4` validator and tests, `D.RRG.5` workflow.
None exist yet.

### 7.3 Declared

`N/A`: nothing runs in the cluster. The runtime is GitHub. Alternative proof: the
workflow file and CODEOWNERS reachable from `main`.

### 7.4 Reconciled

`N/A`: no Argo CD `Application`. Alternative proof: the dated read of branch
protection and the CI run on the merged SHA.

### 7.5 Running

`N/A`: no workload or Service. Alternative proof: the gate is green on `main`,
red on each mutation, and branch protection blocks an unreviewed governed change
(`EG.RRG.1`, `EG.RRG.5`).

### 7.6 Verified

`EG.RRG.1` (live), `EG.RRG.4` (mutation tests), `EG.RRG.5` (CI and live U1) and
`EG.RRG.6` (review), with retained evidence bound to the merged SHA and a dated
read.

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required state | Effective maturity | Evidence |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- | --- | --- |
| Independent ownership review of governed paths (exception C) | No | No | N/A | N/A | N/A | No | `Verified` | `Not started` | None yet |
| Review-record gate for this plan's validators | No | No | N/A | N/A | N/A | No | `Verified` | `Not started` | None yet |

## 8. Technical Detail

### 8.1 Architecture and Ownership

- One validator `scripts/lint-review-records.py` (single file, standard library
  plus the pinned `pyyaml` from `scripts/requirements-review-gate.txt`; no
  sibling imports), one workflow file, one contract. Platform Engineering owns
  them; the repository owner owns branch protection and the second-reviewer
  decision.
- Order of merges: CODEOWNERS PR (`D.RRG.1`) and contract (`D.RRG.2`) first; the
  hardening spec and its security review (`D.RRG.3`) before any code; validator
  (`D.RRG.4`); workflow (`D.RRG.5`); then the owner sets the required check.
- Rejected alternatives (kept from the closed packet and simplified):

| Option | Result |
| --- | --- |
| Records in the PR description | Rejected: editable, no history, no base, no rerun on edit, injection input |
| Records committed inside the code PR | Rejected: changes the head and invalidates the review (Section 18, no carve-out) |
| Key the chain on the PR number | Rejected: a new PR resets the count |
| Reviewed commits found through `refs/pull/*` | Rejected: a force-push removes them |
| Protected `refs/review/*` or tags | Rejected: needs a credentialed ref-write path |
| One tree hash only | Rejected: gives no per-file scope for Delta Review |
| **Chosen:** chain keyed on (plan, deliverable, loop, pass); each record holds a snapshot of the deliverable's gated paths as `{mode, oid}`; one evidence pull request per pass merged before the code PR opens; candidate fetched from a validated branch only when a record is added | Later checks use records alone, so nothing needs an unreachable commit |
| A separate tests workflow on `pull_request` | Rejected: a PR could edit it to pass; tests run on the `main` copy in the push job, and PR-head test results are a recorded reviewer attack |

### 8.2 State and Data Model

Record path: `docs/evidence/review-record-gate/review-records/<D.RRG.n>/L<loop>-<NN>.yaml`.
No PR number is in the name, so two evidence pull requests for one
`(deliverable, loop, pass)` add the same path and git refuses the second.

Flow (this resolves Q3: the owner's acknowledgement point is before the code PR
opens, so Section 18's MUST is met, not reinterpreted):

1. The builder pushes a candidate branch `review/<slug>` (validated pattern
   `^review/[a-z0-9][a-z0-9._-]{0,60}$`). No code pull request is open.
2. A reviewer in a separate session reviews the exact `candidate_sha`, and writes
   the pass record.
3. The record lands through its own docs-only evidence pull request, merged to
   `main`. The evidence job fetches the one named branch, checks that
   `candidate_sha` is that branch's tip or an ancestor, and recomputes the
   snapshot from git.
4. Steps 1 to 3 repeat for each pass until a full pass finds nothing (the passing
   record). Any open `UNCONFIRMED` finding in a security, authorization,
   tenant-isolation, secret-custody or data-loss area, or in a Tier A packet, has
   the owner's acknowledgement row in the ledger (`owner_ack_ref`) before the
   passing record is merged (rule `RG-5`) — that is before the code PR exists.
5. Only then the author opens the code pull request with head equal to
   `candidate_sha`. The gate compares the head with the passing record.
6. Opening the code PR before the passing record merges is a deviation the
   reviewer flags (reviewer duty R5); the gate cannot see PR creation order, and
   the gate stays red until the record merges, so the PR cannot merge early.

Loops (this resolves Q2). A chain is a series of loops. A loop is a run of passes
starting with a `full` pass 1 and ending when a record carries `stop: passing`.
A new loop (`loop` + 1, `pass` 1, `full`) may start only when the previous loop's
last record is `stop: passing`. This is a structural check over the records
alone. It never compares a manifest with `main`, so merging later loops cannot
invalidate earlier ones. Whether the reviewed bytes are the bytes on `main` is
rule `RG-10`, which is state-based and does not depend on loop order. A loop
caps at five passes (Section 9 default); continuing past the cap, or after a
`BLOCKED_*` stop, needs an `owner_reason_ref`. A passing stop completes a
review, so a later change to the same deliverable starts a new loop with a fresh
`full` pass at the new head (Full Context Review of the new candidate); a
passing loop followed by more commits on the same branch cannot be merged without
that new loop.

Record fields:

```yaml
schema: 1
plan: VERIDEX-REVIEW-RECORD-GATE
deliverable: D.RRG.4          # active registry entry named in the contract's gated map
loop: 1
pass: 2
pass_type: delta              # full | delta
packet: {path: docs/governance/review-record-gate-plan.md, revision: "1", blob_sha: 40-hex}
candidate_branch: review/rrg-4
candidate_sha: 40-hex
snapshot:                     # every gated path of this deliverable at candidate_sha; {mode, oid}
  scripts/lint-review-records.py: {mode: "100644", oid: 40-hex}
tier: A                       # A | B | C
started_utc: 2026-11-20T10:00:00Z
reviewer: {role: tier2-reviewer, class: L, session: s-r2, independence_tier: 1, different_model_from_builder: true}
builder: {class: L, session: s-b1}
fix_paths: [scripts/lint-review-records.py]   # must equal the snapshot diff from the previous record
delta_scope: [scripts/lint-review-records.py, tests/test_lint_review_records.py]
attacks:
  - {target: scripts/lint-review-records.py, method: mutation, result: blocked}
tests_run: {command: "python3 -m pytest -q tests/test_lint_review_records.py", result: pass}
verdict: changes_requested    # pass | changes_requested
cost: {unit: usd, amount: 1.25}     # optional without a charter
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
      - {method: reproduce, result: confirmed, session: s-v1, utc: 2026-11-20T10:10:00Z}
    residual_risk_ref: null
    owner_ack_ref: null
stop: null                    # null | passing | BLOCKED_REVIEW_CAP | BLOCKED_BUDGET | BLOCKED_OSCILLATION | BLOCKED_FINDINGS
```

Rules from standard Sections 14 and 19 (Tier B passes beyond 3, the 50% budget
rule, the Tier A cap of 11, Tier C escalation, Delta Routing, the budget) apply
only to a plan with a `loop_charter:` block (Agent-Team profile, optional). This
plan opts out (Section 8.7), so only the Section 9, 9.1 and 9.2 rules apply to
its chain: five passes per loop, owner reason after the cap, Full and Delta
Review, materiality, demonstration attempts, `UNCONFIRMED` handling. Record
file cap 64 KiB.

### 8.3 API and Event Contracts

Command line: `python3 -I <trusted>/scripts/lint-review-records.py --repo <dir>
--main-sha <sha> --head <sha> --base <sha> [--print-fetch-ref]`. `--repo` is a git
repository used only as data; every pull request input is read with
`git show <sha>:<path>`, `git ls-tree -r -z` and `git diff --no-renames -z`.
No pull request file is read from a working tree or executed. Exit 0 pass; each
error prints one line citing a rule ID; exit 1.

`GEN-1`: `--base` and `--main-sha` are mandatory, with no default; an
unresolvable SHA is an error; base equal to head while any record or gated path
is in scope is an error. Every diff uses `--no-renames` with `-z`; names from a
diff are matched against fixed patterns and anything else is an error.

Single main commit (NB1, NB2). The job resolves `MAIN_SHA` once after
`git fetch origin main` and uses that one commit for the validator, the
contract, the ledger, the records and the plan blob. A rerun therefore uses the
current `main`, not the event-time checkout, and the validator and data cannot
come from different commits. The validator is extracted with
`git archive "$MAIN_SHA" scripts/lint-review-records.py scripts/requirements-review-gate.txt`
into a temporary directory, dependencies are installed from that pinned file, and
it runs with `python3 -I`. It is a single file (NB3): `-I` removes the script
directory from `sys.path`, so no sibling imports are used, and `RG-11` rejects
`import` of any repository module, `importlib`, `__import__`, `exec` and `eval`
in a gated Python file.

Trust model (the closed packet's P1, simplified). The workflow
`.github/workflows/plan-review-gate.yml` triggers on `pull_request_target`
(types `opened`, `synchronize`, `reopened`, `ready_for_review`) and on `push` to
`main`. For `pull_request_target` GitHub runs the workflow file from the default
branch (`DOCUMENTED`, GitHub Actions events docs), so a pull request cannot edit
the workflow that judges it. The workflow has workflow-level `permissions:
contents: read`, no secret, no cache, `timeout-minutes: 10` (NB7), third-party
actions pinned to full SHAs, `persist-credentials: false`, no `workflow_dispatch`,
no `paths:` filter, and no `if:` beyond the event type. The only
`${{ github.event.* }}` values inside `run:` are integers and SHAs
(`pull_request.number`, `.head.sha`, `.base.sha`, `before`, `after`). The gate
fetches the pull request head as `+refs/pull/<n>/head:refs/remotes/origin/pr/<n>`
(`<n>` is the integer event number). For an evidence pull request the validator,
not the shell, parses the added record names and prints one validated refspec
(`--print-fetch-ref`, NB6); bash re-checks it against
`^\+refs/heads/review/[a-z0-9][a-z0-9._-]{0,60}:refs/remotes/origin/cand/[a-z0-9][a-z0-9._-]{0,60}$`
before `git fetch`. The workflow never checks out or runs any pull request file.
The push job (`plan-review-main-check`) runs the same validator at
`github.sha` for `RG-10`, `RG-11`, `RG-12`, and runs the `main` copy of the test
files with pytest, so a regression on `main` (including a removed CODEOWNERS
line, via `tests/test_codeowners_review_gate.py`) turns the push check red; it
executes only `main` code. Tests on a pull request head are not run in CI; the
reviewer runs them on the candidate and records `tests_run` (a pull request
cannot be trusted to run its own tests).

U1 hardening (finding U1 of the closed packet; the owner's position in proposed
row O84: a PR must not satisfy `plan-review-gate` by defining a job of that name
in an arbitrary workflow, and the issue is addressed with an independent security
review before Plan B proceeds). Layers, all specified in `D.RRG.3` and reviewed
there before `D.RRG.4` starts:

1. Single producer path and unique name. The protected workflow file is
   `.github/workflows/plan-review-gate.yml`; the required check names are
   `plan-review-gate` (pull request job) and `plan-review-main-check` (push). No
   other workflow in the repository may define a job id or a job `name:` with
   either string, or a workflow `name:` equal to the protected workflow's name.
2. Gate rule `RG-12`: for a pull request, every `.github/workflows/*` file that
   the diff adds or changes is read as a git object, safe-loaded, and the
   pull request fails if a job id or job name in it equals a protected name (the
   protected file itself excepted, and its own changes are gated paths anyway).
   The push job scans all workflows on `main` for the same collision.
3. Independent review of workflow changes: `.github/` is already a CODEOWNERS
   path; after `D.RRG.1` an added workflow needs the second account's approval.
   Before then it is exception-C-excused (so `RG-12` is the only machine check).
4. Binding at the source (owner read, `UNKNOWN`): the owner reads the required
   check's expected source (`checks[].app_id`) and whether the repository can use
   a ruleset "required workflows" bound to the file path on `main` or a push rule
   restricting `.github/workflows/**`; either would bind the check to the
   protected file. Both may be unavailable on this plan tier; the owner records
   what exists.
5. Live proof (`EG.RRG.5`): after the workflow is merged and the check is
   required, the owner authorizes in a typed message the test branch name, the
   workflow file path of the colliding workflow and the push. The test pull
   request adds a workflow whose job is named `plan-review-gate` and exits 0,
   and touches a gated path with no record. Expected: the merge box stays
   blocked. The test pull request is closed unmerged and the branch deleted. U1
   stays `UNCONFIRMED` until this runs. If GitHub lets the added job satisfy the
   required check, `D.RRG.5` reopens and the owner chooses the source-binding
   route of layer 4 or records an accepted residual risk with expiry.

What stays review-enforced, honestly: that the first merge of the workflow is
reviewed (it is not live before its merge); GitHub settings, rulesets and the
required-check list; the supply chain of the pinned `pyyaml` and of third-party
actions (no hash locking beyond SHAs; `--require-hashes` is a `D.RRG.3` option);
reviewer identity and independence; and that a pull request is not opened before
the passing record (R5).

### 8.4 Transactions, Idempotency, and Ordering

Rules, each with at least one mutation test:

1. `RG-1` Record parses (64 KiB cap, safe loader, known keys only, matching the
   Section 8.2 schema); the file name `L<loop>-<NN>.yaml` matches `loop` and
   `pass`; exactly one file per `(deliverable, loop, pass)`; `deliverable` is an
   `active` `D.` entry of the plan's registry named in the gated map; within a
   chain loops are contiguous from 1, passes contiguous from 1 inside a loop, the
   first pass of a loop is `full`, and loop N+1 starts only after a record with
   `stop: passing` in loop N (structural; records only).
2. `RG-2` Snapshot-derived scope. `fix_paths` equals the set of paths whose
   `{mode, oid}` differ between the previous record's snapshot and this one (or
   that appear in only one); a mode other than `100644`/`100755` (symlink
   `120000`, gitlink `160000`) is an error. When the record is added the
   validator recomputes the snapshot of the deliverable's gated paths from
   `candidate_sha`'s tree and requires an exact match. If the previous candidate
   is not an ancestor of this one or cannot be resolved (history rewritten), this
   pass must be `full`. A pass may be `delta` only when every changed path is
   within the findings' `scope_paths` and none matches the contract's default
   Tier A path list (security-controlling paths of `AGENTS.md` Section 14, owned
   by the contract; a charter, if one exists, can only add paths).
3. `RG-3` A `stop: passing` record is a `full` pass with zero material findings,
   `verdict: pass`, at least one `attacks` entry and a `tests_run` result of
   `pass`. When a record is added, `candidate_sha` is the tip of, or an ancestor
   of, the fetched candidate branch.
4. `RG-4` Caps and owner reasons. A loop has at most five passes; a pass above
   the cap, and any pass after `BLOCKED_REVIEW_CAP`, `BLOCKED_BUDGET` or
   `BLOCKED_OSCILLATION`, needs `owner_reason_ref`. A reference resolves only if
   it names an `O<n>` row in `docs/evidence/gate-ledger.md` or an existing ADR
   path in the tree at `--main-sha` (existence only; meaning is reviewer duty).
   `cost`, if present, is a non-negative number.
5. `RG-5` Findings. Each finding has at least one demonstration attempt (method,
   result, session, UTC); one by a Reviewer in a separate session from the
   Builder and from the reviewer who raised it; a finding in a security,
   authorization, tenant-isolation, secret-custody or data-loss area needs two
   attempts of different methods; `class: material` needs a `confirmed` attempt
   and a `demonstration_ref`; `class: unconfirmed` only when no attempt
   confirmed it and then needs a `residual_risk_ref` resolving to a Section 15
   row, and, for a Tier A packet or a security-area finding, an `owner_ack_ref`
   resolving as in `RG-4` before a passing record is accepted.
6. `RG-6` `recurs_of` links resolve to earlier findings in the chain; a finding
   chain that appears in a third pass must carry `stop: BLOCKED_OSCILLATION`. No
   attempt's `session` equals the Builder's or the reviewer's session on that
   pass.
7. `RG-7` Immutability: a record present at `--base` is byte-identical at head
   and is not renamed, moved or removed (paths compared at the two trees); its
   `plan`, `deliverable`, `loop` and `pass` do not change.
8. `RG-8` Classification from the diff: a diff whose changed files are all
   review-record files is an evidence PR and must add exactly one new record
   that is the next record in the chain on `--main-sha`; a diff that mixes record
   files with others fails; a file under the records directory not matching the
   name pattern is an error; every other diff is a code PR gated by `RG-9`.
   Evidence PRs need no record of their own.
9. `RG-9` Gate. The trigger set is the union of the globs in the contract's
   gated map for this plan, read at `--main-sha`, never from the pull request. If
   the diff (old and new names) touches none, the gate passes. If it touches
   any, then for each touched deliverable the chain on `--main-sha` must pass
   `RG-1` to `RG-7`; its latest record must be `stop: passing`; its
   `candidate_sha` must equal `--head`; its snapshot must equal the head's
   snapshot of the deliverable's gated paths; and `packet.blob_sha` must equal the
   blob of `packet.path` at `--main-sha` (a plan revised later makes it stale).
   One code PR at a time per deliverable is intended (NB10): the competing PR
   needs its own loop.
10. `RG-10` State-based main check (replaces the one-shot flag, NB5): for each
    deliverable, the snapshot of its gated paths at `--main-sha` equals the
    snapshot of some `stop: passing` record of its chain, or is empty when the
    chain has no records. Evaluated on every push and in every gate run, so it
    stays red until a record covers the current bytes (repair: a new review loop
    of the current bytes). Works for squash, rebase and merge commits because it
    compares bytes only.
11. `RG-11` Map completeness: every path in the Repository-path cells of this
    plan's gated deliverables (grammar: backticked repository-relative paths
    separated by commas), the workflow file and `scripts/requirements-review-gate.txt`
    match a gated glob or a contract `exclusions` entry (`.github/CODEOWNERS` is
    excluded: other plans edit it; its content is guarded by
    `tests/test_codeowners_review_gate.py`); globs are disjoint; gated Python
    files are single files with no repository imports and no
    `importlib`/`__import__`/`exec`/`eval`.
12. `RG-12` Workflow-name collision (U1), as in Section 8.3.

Bootstrap (NB8). Records for `D.RRG.2` to `D.RRG.4` are written by hand before
the validator is merged. Before `D.RRG.5` merges, the merged validator is run
locally over every record on `main` and the output is retained as `EG.RRG.5`
evidence; one bad hand-written record would otherwise block its chain for good,
because merged records are immutable. A bad record is corrected by starting a new
loop (`loop` + 1) rather than editing it.

Reviewer duties (not machine-decidable): R1 reviewer freshness, different model
and independence tier; R2 truthfulness of `session` fields (the validator checks
only that they differ); R3 `scope_paths` are honest and `recurs_of` reflects real
recurrence; R4 a `demonstration_ref` is a command, test or trace another reader
can re-run; R5 the code pull request is not opened before the passing record
merges; R6 an `O<n>` or ADR reference actually authorizes what the record says;
R7 semantic interaction of separately reviewed pull requests on a non-strict
branch; R8 the owner reruns the gate job before merging, so the status reflects
current `main`; R9 the pre-PR Candidate Review Gate content of Section 18, if the
Agent-Team profile were adopted.

Ordering: evidence pull requests are merged by the owner in pass order. A rerun
is a GitHub write, done by the owner.

### 8.5 Runtime and Capacity Model

A few small files and bounded `git` read commands per run (`ASSUMED`; measured at
`D.RRG.4`); one single-ref fetch. Caps: 64 KiB per record, 2000 registry entries,
10-minute job timeout.

### 8.6 Immutable, Idempotent, and Repeatable Delivery

- Immutable: records append-only; actions pinned to SHAs; dependencies in
  `scripts/requirements-review-gate.txt`.
- Idempotent: the validator only reads git objects and files; reruns give the same
  result for the same `MAIN_SHA`.
- Repeatable: `python3 -I scripts/lint-review-records.py --repo . --main-sha
  origin/main --base origin/main --head HEAD` and
  `python3 -m pytest -q tests/test_lint_review_records.py tests/test_codeowners_review_gate.py`
  from a clean checkout with history.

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
| Second reviewer unavailable after branch protection is set | Governed PRs wait | Governed changes cannot merge | Repository owner | Owner designates a deputy or changes the setting by a recorded, dated act | Any wait over 2 days |
| `D.RRG.1` slips past 2026-12-04 | Exception C | Lapse on 2026-12-11 | Planner, owner | Planner proposes the lapse-handling or extension row | Checkpoint 2026-11-20 miss |
| A PR touches a gated path with no record, an old head, or a stale packet | PR branch | `RG-9` fails | PR author | Review the new head; land the record; owner reruns | Any occurrence |
| Force-push removes the previous candidate | PR branch | Next pass forced `full`; the chain validates from snapshots | Reviewer | Review the new head | Any occurrence |
| A new PR or branch is opened to reset the count | PR branch | `RG-1` and `RG-4` continue the chain | Reviewer | Owner records a ledger row to go beyond the cap | Any occurrence |
| Three loops on one deliverable | `main` | Chain still validates (structural) | n/a | None needed | n/a |
| Two evidence PRs for one pass | PR branch | Same path: git conflict, then `RG-8` | Second author | Rebase and renumber | Any occurrence |
| A merged record is edited, moved or removed | `main` if merged | `RG-7` fails | PR author | Restore; correct by a new record or loop | Any occurrence |
| Gated bytes on `main` match no passing record | `main` | `RG-10` red on push and on every gate run | Reviewer, owner | New review loop of the current bytes | Any occurrence |
| A workflow defines a protected job name | PR branch or `main` | `RG-12` fails | PR author | Remove it | Any occurrence |
| Validator false reject once the check is required | Every open PR | Every PR blocked (no path filter) | Repository owner | Owner removes the required check, fix merges, owner restores it | Any occurrence |
| Base, main or head SHA cannot be resolved | None | `GEN-1` fails closed | Platform Engineering | Fix the event inputs | Any occurrence |
| A hand-written record is malformed | `main` | Chain blocked | Reviewer | Start a new loop; validate all records before enabling the check | Any occurrence |
| Oversized or malformed input, oversized fetch | None | Rejected or job times out; fails closed | PR author | Reduce input | Cap reached |

## 10. Observability and SLOs

| SLI | SLO/threshold | Measurement | Alert | Dashboard |
| --- | --- | --- | --- | --- |
| Gate pass on `main` | 100% | `plan-review-main-check` result on every push to `main` | A red push run on `main` is a defect to repair by a new record or fix; the owner watches the required-check list because push runs are not required checks | GitHub Actions |
| Mutation coverage | Every rule ID has a failing test | Pytest count | A rule with no test | CI log |
| Second-reviewer coverage | Every governed PR since closure had an approval by a non-author | `gh pr list` read at `D.RRG.6` | A governed merge without it | Evidence file |

No cluster metrics apply.

## 11. Security and Privacy

- Authentication and authorization: the gate grants nothing. Branch protection
  and CODEOWNERS changes are owner actions; each `.github/` change needs the
  owner's typed message naming the branch, file and push.
- Tenant isolation: not applicable; no tenant data is read.
- Network and workload identity: the workflow has `contents: read`, no secret, no
  cache; only fetch steps use the network; the scripts make no network call.
- Secrets: none read or written.
- Data: records hold identifiers, paths, object ids, session labels, costs and
  timestamps only; unknown fields are rejected.
- Abuse controls: safe YAML only, anchors/merge keys/duplicate keys rejected, size
  caps, repository-relative paths, `-z` name parsing against fixed patterns, git
  object names validated as 40 hex, branch names validated by pattern, no
  pull request text as input, no shell interpolation of event strings.
- Audit and custody: append-only records in Git, `RG-7` and `RG-10` as integrity
  checks.

## 12. Migration and Compatibility

- Order: `D.RRG.1` and `D.RRG.2` first; `D.RRG.3`; `D.RRG.4`; `D.RRG.5`; owner
  sets the required check; `D.RRG.6`.
- Mixed-version behaviour: the gate covers only this plan's gated paths; other
  plans and 3.x plans are untouched.
- No database or API change; no backfill; each pull request reverts cleanly
  (rollback of `D.RRG.5` follows Section 14.2).

## 13. Exit Gates

| ID | Assertion | D/invariant | Maturity transition | Method/command | Proof class | Pass threshold | Evidence | Validity/revalidation triggers | Result |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| EG.RRG.1 | Independent ownership review is required and enforced for the standard, the validators and the adapters, and the result is independently reviewed | D.RRG.1 | Coded | Dated `gh api repos/{owner}/{repo}/branches/main/protection` and `.../codeowners/errors`; a throwaway PR by the authoring account on a governed path read with `gh pr view --json reviewDecision,mergeStateStatus` before and after the second account approves | live_runtime | Protection shows `require_code_owner_reviews: true` and at least one required approval; a second account is a listed code owner of the governed paths; CODEOWNERS errors zero; the unapproved PR is `REVIEW_REQUIRED`/`BLOCKED`; after approval `CLEAN`; the PR is then closed unmerged. If any condition fails the result is `LAPSE`, never a pass | Dated API outputs, PR number, JSON, owner authorization reference for the CODEOWNERS push | Branch protection, CODEOWNERS or account change | `PENDING` |
| EG.RRG.2 | Every deterministic Section 9, 9.1, 9.2, 14, 18 rule maps to one contract rule ID, every non-deterministic one is a reviewer duty, and the gated map is complete | D.RRG.2 | Specified | Static review of the contract against the standard and Section 8.4; `RG-11` run on the real contract | static | Zero unmapped rules; map covers every gated path | `docs/governance/review-record-gate-contract.md` | Standard or contract change | `PENDING` |
| EG.RRG.3 | The required-check hardening was attacked by an independent security reviewer and no material finding is open | D.RRG.3 | None | Review record per Section 9 | static | Every attack, result and residual risk recorded; zero open material findings; `D.RRG.4` not started earlier (git history shows the first `D.RRG.4` commit after the review merge) | `docs/evidence/review-record-gate/security-review-hardening-<UTC date>.md` | Any hardening change | `PENDING` |
| EG.RRG.4 | The validator accepts clean chains and rejects a mutation of each rule | D.RRG.4 | Coded | `python3 -m pytest -q tests/test_lint_review_records.py tests/test_codeowners_review_gate.py` | unit | Baseline passes; one failing mutation per rule `GEN-1`, `RG-1` to `RG-12`, each citing its ID; three-loop, force-push, abandon-and-reopen, rename, mode-only, plan-revised, two-evidence-PRs, main-bytes, name-collision, import and map-gap fixtures behave as Sections 8.2 and 8.4 state | Pytest output at the merged SHA | Validator or contract change | `PENDING` |
| EG.RRG.5 | The workflow gates a gated PR without a record, cannot be replaced by a PR, runs on every PR, and a same-named job in an added workflow does not satisfy the required check | D.RRG.5 | Coded | CI runs on a mutation branch and the merged SHA; the validator over every record on `main`; grep of the workflow for: triggers exactly `pull_request_target` and `push` on `main`, no `workflow_dispatch`, no `paths:`, no `if:` beyond the event type, workflow `permissions: contents: read`, no `secrets.`, no cache action, `persist-credentials: false`, `timeout-minutes`, `python3 -I`, `--main-sha`/`--base`/`--head` on every validator call, `uses:` pinned to full SHAs, no PR checkout, and no `github.event.*` inside `run:` except the integer/SHA allow-list; dated read of `required_status_checks`; the live U1 test | integration | Red on each mutation and on the unrecorded gated PR, green on `main` and after the record; every grep holds; `plan-review-gate` and `plan-review-main-check` listed as required with the GitHub Actions app source (`UNKNOWN` until read; an owner action); the U1 test PR shows blocked merge; if the added job satisfies the check the result is `FAIL` | CI links, validator output, API output, live test PR number, owner authorization references | Workflow or branch protection change | `PENDING` |
| EG.RRG.6 | An independent reviewer and security reviewer attacked the validator and workflow and no material finding is open | D.RRG.6 | None | Review record per Section 9 | static | Every attack, result and residual risk recorded; zero open material findings | `docs/evidence/review-record-gate/review-rrg-<UTC date>.md` | Any validator or workflow change after the review | `PENDING` |

## 14. Rollback

### 14.1 Triggers and Authority

A false reject on `main`, an escaped invalid input, a missing code owner, a
blocked repository because the second reviewer is unavailable, or a failed U1
test. The repository owner authorizes any rollback.

### 14.2 Application and GitOps Reversal

`D.RRG.5` once `plan-review-gate` is a required check: a plain revert cannot
merge, because the revert deletes the workflow, the required context never
reports, and `enforce_admins: true` stops the owner overriding. Order, all owner
actions: (1) if exception A2 has ended, the owner merges a new ledger exception
row first; (2) the owner removes the required checks from branch protection;
(3) the revert pull request merges; (4) the owner records in the evidence file
whether protection was kept or restored. A fix-forward after a false reject uses
steps 2 and 4. `D.RRG.1` rollback: the owner restores the earlier branch
protection and the CODEOWNERS pull request reverts; this re-opens exception C and
needs a ledger row. `D.RRG.2` to `D.RRG.4` revert normally; `D.RRG.4` before
`D.RRG.5` has no CI effect. An agent changes none of these settings.

### 14.3 Database and Data Handling

None. A record merged by mistake is corrected by a new record or loop; history
keeps the original.

### 14.4 Event, Workflow, and Object Handling

None. Runs in flight finish on the old workflow.

### 14.5 Rollback Verification

After a revert, `python3 -m pytest -q tests` and the remaining validators pass on
the reverted tree, and a dated read of branch protection shows which required
contexts remain.

## 15. Residual Risks and Deferred Work

| Risk/work | Severity | Temporary control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |
| OD-B1 Exception C is not closed by 2026-12-11 | High | Primary deliverable `D.RRG.1`, hard slots B1 to B6, checkpoint 2026-11-20, proposed lapse-handling row | Repository owner | 2026-12-11 | `D.RRG.1` |
| OD-B2 Owner decisions for `D.RRG.1`: the second reviewer; whether branch protection can require code-owner review without one approval on every PR (`UNKNOWN`); the operational cost of every governed PR needing a second account; break-glass and deputy policy | High | Owner reads the settings page; options recorded in the evidence file | Repository owner | 2026-10-26 | `D.RRG.1` |
| OD-B3 Proposed ledger row defining "unapproved" for exception C (Section 1) | Medium | Proposal text only; the planner edits no ledger | Repository owner | Before 2026-11-20 | Owner decision |
| OD-B4 Proposed row O84 (split and U1 acknowledgement) is not merged | Medium | Authority `DOCUMENTED` only | Repository owner | Before plan approval | Owner action |
| OD-B5 Typed authorizations for `.github/` pushes: the CODEOWNERS file (`D.RRG.1`), `.github/workflows/plan-review-gate.yml` (`D.RRG.5`), and the U1 test branch and its colliding workflow file | High | Each is its own pull request or branch and waits for a typed message naming branch, exact file and push | Repository owner | At `D.RRG.1`, `D.RRG.5`, live test | Owner action |
| OD-B6 Setting `plan-review-gate` and `plan-review-main-check` as required checks, and reading the required-check source or ruleset options | High | Owner action after a proven green run on `main` | Repository owner | At `D.RRG.5` | Owner action |
| U1 stays `UNCONFIRMED` until the live test (security area, Tier A): owner acknowledged it in proposed row O84 | Medium | `RG-12`, single producer path, independent code-owner review after `D.RRG.1`, independent security review at `D.RRG.3`, live test at `D.RRG.5` | Repository owner | 2026-12-03 | `D.RRG.3`, `D.RRG.5` |
| Reviewer freshness, different model and session truthfulness cannot be proved by a script | Medium | Reviewer duties R1 to R4 | Repository owner | Until a verifiable identity source exists | Deferred |
| Review-loop rules stay review-enforced for every other 4.x packet | Medium | Sibling plan's proposed restatement of exception A (A2); 4.1.0 change | Repository owner | Standard change, or 2027-01-31 builder-proposed | Deferred |
| Semantic interaction of separately reviewed pull requests on a non-strict branch (`strict: false`) | Low | Reviewer duty R7; `RG-10` catches unreviewed bytes | Reviewer | First real use | Deferred |
| PR-head tests are not run in CI (only the reviewer's recorded `tests_run`) | Low | `main`-copy tests run on every push | Platform Engineering | Deferred | Deferred |
| Supply chain of pinned `pyyaml` and third-party actions | Low | SHA pins; `--require-hashes` option reviewed at `D.RRG.3` | Platform Engineering | `D.RRG.3` | `D.RRG.3` |
| Later maintenance of a gated validator needs a new review loop | Low | Stated in Section 8.2 | Repository owner | First change | Deferred |
| Branch protection settings are `UNKNOWN` until `EG.RRG.1` reads them | Medium | Not relied on | Repository owner | Before `D.RRG.1` | `D.RRG.1` |

## 16. Evidence Manifest

| Evidence | D/EG | Plan revision | Proof class | Tested commit | Image digest | Target identity | UTC window | Captured by | Commands | SHA-256/immutable ID | Retention | Result | Limitations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| None yet | D.RRG.1 to D.RRG.6, EG.RRG.1 to EG.RRG.6 | 1 | static | Not yet verified | N/A | Not applicable | Not yet | Not yet | Not yet | Not yet | Repository history | `PARTIAL` | Plan only; no build has started |

### Closure Readiness and Verdict Reference

- Mandatory Exit Gates: all `PENDING`
- Required capability maturity: not met
- Rollback viability: not yet tested
- Residual-risk authorization: not yet requested
- Evidence Manifest: incomplete
- Readiness: `OPEN`
- Closure record: Not yet created
- Closure verdict/UTC/approver: Not yet
