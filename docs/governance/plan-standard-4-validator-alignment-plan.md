# Plan Standard 4.0.0 Validator Alignment Plan

## Document Control

| Field | Value |
| --- | --- |
| Status | `DRAFT` |
| Plan ID | `VERIDEX-PLAN-STANDARD-4-VALIDATORS` |
| Plan revision | `2.3` |
| Standard version | `VERIDEX-PLAN-STANDARD` `4.0.0` (`ACTIVE` per gate-ledger row O79; the standard's own Status text still reads `PENDING ACTIVATION`, an open owner item in Section 15) |
| Owner | Platform Engineering |
| Approver | `Pending` (adversarial Tier 2 plan review, then the repository owner) |
| Created | 2026-10-18 |
| Last revised | 2026-10-19 |
| Target | GitHub repository `veridexaicom-source/Veridex-Platform` (repository files and CI only; no cluster target) |
| Governing decisions | Root `AGENTS.md`; `docs/plan-and-phase-standard.md` Sections 6, 9, 11, 14, 18 and 13.1; gate-ledger row O79 (4.0.0 `ACTIVE`, with the scoped Section 11 exception this plan closes); O47 as cited by O79 |
| Parent plan/register | None. This plan is the validator alignment that O79 defers to a separate pull request. |
| ID registry | `docs/governance/plan-standard-4-validator-alignment-plan-id-registry.yaml` (scope `VA`) |
| Supersedes | Plan revisions 1 (PR #679 head `23bb7be9`), 2 (`aebd0004`) 2.1 (`f710c352`) and 2.2 (`16f8c9db`, PR #679 head) of this plan; none was merged or `Specified`. Reviews: pass 1 `docs/evidence/plan-standard-4-validators/plan-review-va1-pass1-2026-10-19.md`; pass 2 `docs/evidence/plan-standard-4-validators/plan-review-va1-pass2-2026-10-19.md`; pass 3 `docs/evidence/plan-standard-4-validators/plan-review-va1-pass3-2026-10-19.md` |

Planner role: planning agent. This plan is a proposal. It is not `Specified`
until the adversarial Tier 2 plan review in `AGENTS.md` (Agent Roles) closes
every finding or reaches the review cap, and the owner approves it. Nothing in
it authorizes a build step, a `.github/` change, or a merge.

Revision 2.3 closes pass 3 findings H1 to H4, M1 to M6 and N1 to N7 and applies
two owner decisions (user message, session 2026-10-19; `DOCUMENTED`, relayed,
binding only through ledger rows): the review-record gate is narrowed to this
plan's own validators (not a repository-wide procedure; any extension is a
standard change, 4.1.0, with `docs/build-workflow.md` updated), and a ledger
row recording OO-2 is a merge precondition for the validator PRs. The review
chain is now keyed on (plan, deliverable), not on a PR number, and each record
carries a manifest of the reviewed files so later passes never need an
unreachable commit (Section 8.2). The CI wiring moves to a dedicated workflow
file. No identifier is added or changed; the registry is unchanged.

Revision 2.2 closes pass 2 findings G1 to G10 (owner instruction, session
2026-10-19: use best practice for G1 and G2). G1 and G2 are one design: a
review pass counts only once its record is merged to `main` in its own
docs-only pull request, before the code PR merges; the code PR gate reads
those records from `main` and fails closed (Sections 8.2 to 8.4). The PR
description is no longer in the trust path. No identifier is added or
changed; the registry is unchanged. OO-1 to OO-5 stand as recorded in 2.1.

Revision 2.1 applies the owner decisions OO-1 to OO-5 (owner message, session
2026-10-19, relayed by the reviewer session; `DOCUMENTED`, see Section 2). The
main change is OO-5: review records never sit inside the commit they review
(Sections 8.2 to 8.4).

Revision 2 closes findings F1 to F13 of the pass 1 review. Identifiers changed
from `D<n>`/`EG<n>` to scoped `D.VA.<n>`/`EG.VA.<n>`; the registry lists the
revision 1 identifiers as `alias_of` values. A new deliverable `D.VA.5` was
added, so revision 1's `D5` and `D6` are now `D.VA.6` and `D.VA.7`.

# Phase VA-1 — Deterministic validators for standard 4.0.0

## 1. Objective

Close the scoped exception that gate-ledger row O79 records: make every
deterministic rule that standard 4.0.0 adds in Sections 6, 9, 11, 14 and 18
enforced by a repository validator that fails closed, so that those rules stop
being review-enforced only (O79) and Section 11 is satisfied for an `ACTIVE`
standard.

Observable outcome: a plan or review record that breaks one of these rules
(an unregistered or reused scoped identifier, a registry entry rewritten after
merge, a passing review stop that ends on a Delta Review, a Tier B packet that
passes three review passes without an owner reason, a review loop that spends
past its budget, an `UNCONFIRMED` security finding without the owner's
acknowledgement) is rejected by CI, and a conforming one is accepted.

Schedule. The O79 exception expires on 2026-12-11. The owner confirmed that
expiry and decided that the exception ends only when `D.VA.7` is merged with a
green CI run on `main`; merging the intermediate validators does not end it
(OO-2, owner message, session 2026-10-19). The owner's confirmation binds only
once a ledger row records it, and that row is a merge precondition for `D.VA.2`
to `D.VA.5` (Section 2; owner decision M6). Planner estimates,
all `ASSUMED`: plan review closed and owner approval by 2026-10-30; `D.VA.1`
and `D.VA.5` merged by 2026-11-06 (after the owner's OO-2 ledger PR); `D.VA.2` to `D.VA.4` merged by 2026-11-24;
`D.VA.6` closed by 2026-12-01; `D.VA.7` merged by 2026-12-04, leaving a week of
slack. Hard checkpoint 2026-11-20 (owner decision): if the work is behind
then, the planner proposes a new ledger row that extends the expiry, rather
than letting it lapse. Each review pass now costs one small evidence PR
(Section 8.2); the estimates assume that overhead (`ASSUMED`). No review loop is shortened to meet
a date.

## 2. Preconditions and Dependencies

- Standard 4.0.0 is `ACTIVE` from the merge of the pull request that added row
  O79 (`42070026`, #680) — `VERIFIED` by reading `docs/evidence/gate-ledger.md`
  on `origin/main`. Under O79 the rules of Sections 6, 9, 11, 14 and 18 are
  review-enforced until this plan closes.
- The text of `docs/plan-and-phase-standard.md` on `origin/main` still says
  `PENDING ACTIVATION` — `VERIFIED` (Document control, `Status` row). This is an
  evidence conflict between the standard and O79. It is the owner's to resolve
  and is not fixed here. The owner is opening and merging a docs pull request
  that sets the Status to `ACTIVE` per O79 (in force since `3a75f034`); OO-1 is
  owner-in-progress, not closed, until it merges (Section 15). This plan follows
  O79, the higher-authority record (`AGENTS.md` Section 0, ledger decisions).
- Owner decisions OO-1 to OO-5 (owner message, session 2026-10-19) reached
  this planner through the reviewer session, so they are `DOCUMENTED`, not an
  owner authorization in the sense of `AGENTS.md` Section 16. OO-3 and OO-4:
  the `.github/` edits are NOT authorized now; each needs the owner's own typed
  message naming the branch, the exact file under `.github/` and the push.
  OO-5: standard Section 18 stands, so any byte change invalidates a review.
- Identifier registry bootstrap. Section 6 of the standard requires a
  registry claim before an identifier is referenced, and no registry validator
  exists yet. Resolution: this plan's registry
  (`docs/governance/plan-standard-4-validator-alignment-plan-id-registry.yaml`)
  is committed in the same pull request as this plan revision, and the Tier 2
  plan reviewer checks rules `REG-1` to `REG-8` (Section 8.4) against it by hand
  as the review-enforced check O79 allows. The registry sits under
  `docs/governance/`, which `.github/CODEOWNERS` already covers (`VERIFIED`,
  read from `origin/main`). `EG.VA.2` then requires the finished validator to
  accept this registry unchanged, so the hand check is re-proved by code.
- `scripts/lint-plan-integrity.py` applies only to plans that carry
  `| D<n> |` deliverable rows (`D_ROW_RE`, `EG_ROW_RE` anchored on `D` followed
  by digits) — `VERIFIED` by reading the script on this branch. This plan uses
  `D.VA.<n>` rows, so that linter checks nothing in it, which is the gap
  `D.VA.3` closes. Until then the plan's own deliverable, gate and dependency
  consistency is hand-checked by the plan reviewer. `scripts/lint-plan-template.py`
  checks the sixteen sections and canonical markers and applies to scoped plans
  — `VERIFIED` by running it (Section 15 records the result).
- `.github/CODEOWNERS` covers `/docs/governance/` and `/scripts/lint-plan-*.py`
  but not `scripts/lint-review-records.py`, the new test files, the existing
  `tests/test_lint_plan_integrity.py`, review-record directories or
  `docs/evidence/plan-standard-4-validators/` — `VERIFIED`, read from
  `origin/main`. `D.VA.5` closes this.
- Merge-order precondition (owner decision M6, relayed, `DOCUMENTED`): before
  any validator PR (`D.VA.2`, `D.VA.3`, `D.VA.4`, `D.VA.5`) merges, the owner
  merges a small ledger PR adding a row that records OO-2: the O79 exception
  ends only when `D.VA.7` merges with a green run on `main`; expiry 2026-12-11;
  checkpoint 2026-11-20. Reason: O79's binding text ends the exception "earlier
  when the validator alignment PR merges" (`VERIFIED`, gate ledger on
  `origin/main`), so without that row the first validator PR could end it with
  most rules unenforced. This plan does not edit the ledger. The row's presence
  on `main` is a closure condition of D.VA.2 to D.VA.5.
- Scope of the gate (owner decision H4, relayed, `DOCUMENTED`): the review-record
  gate (REV-12, REV-13) is narrowed to this plan's own validators. It is not a
  repository-wide procedure. Approved 3.x plans and all other plans are outside
  the trigger set. A repository-wide extension would be a deliberate standard
  change (4.1.0) with `docs/build-workflow.md` updated; this plan defines no new
  repository-wide normative process.
- `.github/workflows/ci.yml` runs on `pull_request` types `opened`,
  `synchronize`, `reopened`, `ready_for_review`, and on push to `main` —
  `VERIFIED` by reading lines 4 to 12 on this branch. It also has
  `workflow_dispatch`, and its plan steps run only under an
  `if: steps.filter.outputs...` path filter (`VERIFIED`, pass 3 reading of
  lines 215-242 on `origin/main`); `D.VA.7` therefore uses its own workflow
  file with no filter instead of a step in `ci.yml`. There is no `edited`
  trigger, which is one reason the PR description cannot be a record store.
  `scripts/lint-pr-governance.py` is not changed by this plan; the review-loop
  gate is a rule of `lint-review-records.py` (REV-13) wired by `D.VA.7`.
- CI job "Fast validations" runs the Python linters on pull requests —
  `DOCUMENTED` by the agent-lessons plan; `D.VA.7` adds a separate workflow
  `.github/workflows/plan-standard-validators.yml` and does not edit `ci.yml`.
- Branch protection and code-owner enforcement are `UNKNOWN` until read through
  the GitHub API (Section 15). The ownership-review exception that O79 cites
  from O47 is also `DOCUMENTED` only (O79 text); its effect on these pull
  requests is `UNKNOWN`.
- No dependency on any cluster component or on another plan's maturity.

## 3. Scope

### 3.1 In Scope

- A contract for the plan ID registry (`<plan-stem>-id-registry.yaml`) and for a
  machine-readable review-iteration record, as one repository document.
- A registry validator for Section 6 and an extension of
  `scripts/lint-plan-integrity.py` so scoped `D.<SCOPE>.<n>` and
  `EG.<SCOPE>.<n>` plans are checked as strictly as 3.x plans, without changing
  any result for a 3.x plan (shown once, at `EG.VA.3`).
- A review-record validator for Sections 9.1, 9.2, 14 and 18.
- Baseline and mutation tests: every rule ID has a test that proves it fails
  closed.
- A CODEOWNERS update so every validator, test, registry and review-record path
  has a code owner (its own pull request, behind an owner authorization).
- CI wiring, as its own deliverable behind an owner authorization.
- An independent adversarial review and security review record of the
  validators.

### 3.2 Out of Scope

- Editing `docs/plan-and-phase-standard.md` (including its Status text), the
  gate ledger, `docs/build-workflow.md` or `AGENTS.md`. The Status-text
  conflict and any wording change go to the owner (Section 15).
- Migrating existing 3.x plans to scoped identifiers. Historical plans stay as
  they are (standard Section 1); only a plan that declares standard version
  4.0.0 or later uses the new rules.
- Validating that a reviewer is "fresh" or "a different model". A script cannot
  prove identity; the record fields are checked for presence and consistency
  only (Section 8.4, reviewer duties).
- Orchestrator, routing-file and Agent-Team event-store validation (standard
  Sections 15, 16, 19). Not required by Section 11 for 4.0.0.
- Any repository-wide review-record procedure. The gate covers only the
  deliverables listed in the contract's `gated_deliverables` (owner decision H4).
- Editing `.github/workflows/ci.yml`; `D.VA.7` adds its own workflow file.
- Any cluster or runtime change.

### 3.3 Prohibited Shortcuts

- Do not weaken or skip an existing check to make a 3.x plan pass the new
  code. Existing results for 3.x plans MUST NOT change.
- Do not make a validator pass by defaulting a missing field. A missing field is
  an error. No validator has a flag that skips a check; a check that cannot run
  fails.
- Do not read the network or the wall clock; do not parse YAML with a loader
  that can construct objects.
- Do not edit `.github/` or merge anything without the owner authorization the
  contract requires (Section 15).
- Do not claim a rule is enforced because the document states it; a rule is
  enforced only when a mutation test fails without it.

## 4. Processes Activated

| Process | Owner | Trigger | Inputs | Outputs | Failure destination | Change |
| --- | --- | --- | --- | --- | --- | --- |
| VA-P1 Registry validation | GitHub Actions | Every pull request and every push to `main` that changes a plan or registry | Plan, registry, base-commit registry | Pass or fail of the registry validator | PR author | `NEW` |
| VA-P2 Scoped plan integrity | GitHub Actions | Every pull request that changes a plan | Plan text and registry | Pass or fail of `lint-plan-integrity.py` | PR author | `MODIFIED` |
| VA-P3 Review-record validation and gate | GitHub Actions | Every pull request (the validator classifies it from its diff) and every push to `main` | Records on `main`, the contract and plan at the base, git objects for the one named PR ref (evidence PRs only), PR head from the event | Pass or fail of the review-record validator | PR author | `NEW` |
| VA-P4 Validator review | Reviewer and security reviewer (separate sessions) | D.VA.2 to D.VA.4 candidate | Validators, tests, contract | Review record (D.VA.6) | Builder | `NEW` |

## 5. Invariants

1. A validator is read-only, deterministic, network-free and wall-clock-free,
   and safe to rerun (standard Section 11).
2. A rule that the validator cannot decide stays a reviewer duty and is listed
   in Section 8.4; the validator never reports it as passed.
3. Results for a 3.x plan do not change: every plan that passes on `main` at
   the start of the build passes after it, with identical output.
4. A missing, malformed or ambiguous input is an error, never a pass. No
   validator offers a skip or "no base" mode.
5. Published identifiers, registry entries and merged review records are
   append-only: a merged entry or record is never changed, renumbered, renamed,
   moved or removed.
6. The validators do not widen what any role may do; they only reject.
7. Every path that holds a validator, its tests, a registry or a review record
   has a named code owner in `.github/CODEOWNERS`. That is ownership metadata;
   it is independent review only while branch protection requires code-owner
   review (EG.VA.5 reads and records that setting).
8. A review pass counts only when its record is merged to `main`; no
   author-editable text (PR title, body, branch name) is an input to any gate.

## 6. Deliverables

| ID | Outcome | Type | Owner | Repository path | Depends on | Risk tier | Model class | Gate-test owner | Tests | Maturity transition | Exit Gate | Evidence | Rollback | Closure condition |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| D.VA.1 | The registry and review-record formats and every checked rule are defined in one contract | Contract | Platform Engineering | `docs/governance/plan-4-validator-contract.md` | None | A | L | Reviewer (separate session from the D.VA.1 author) | Static review that every rule in Section 8.4 appears once, with a rule ID, in the contract | Specified | EG.VA.1 | Contract at merged SHA; `static` | Revert the PR | Each deterministic rule in standard Sections 6, 9, 11, 14 and 18 maps to one contract rule ID, each non-deterministic one is a reviewer duty, the contract holds the machine-readable `gated_deliverables` map (grammar in Section 8.3), the default `tier_a_paths` list and the approved registry citation rule |
| D.VA.2 | CI rejects a registry or plan that breaks the Section 6 identifier rules | Code + test | Platform Engineering | `scripts/lint-plan-registry.py`, `tests/test_lint_plan_registry.py` | D.VA.1, D.VA.5 | A | L | Reviewer (separate session from the D.VA.2 builder) | Baseline pass plus one failing mutation per rule ID `GEN-1` and `REG-1` to `REG-8`, including rename, move and removal of a base registry, a brand-new registry, example IDs inside fenced code, and a child plan citing a parent registry | Coded | EG.VA.2 | Pytest output and CI run at merged SHA; `unit` | Revert the PR | Every `REG` rule has a failing mutation test, the clean baseline passes from a clean checkout, the validator accepts this plan's own registry unchanged, and the OO-2 ledger row is on `main` at merge (Section 2) |
| D.VA.3 | The plan integrity linter checks scoped plans as strictly as 3.x plans and leaves 3.x results unchanged | Code + test | Platform Engineering | `scripts/lint-plan-integrity.py`, `tests/test_lint_plan_integrity.py` | D.VA.1, D.VA.5 | A | L | Reviewer (separate session from the D.VA.3 builder) | Existing tests unchanged and passing; scoped-plan copies of one 3.x fixture must give the same errors as the original for every existing mutation test; a scoped plan with rows but no phase heading fails | Coded | EG.VA.3 | Pytest output; one-time before-and-after output of the linter over every plan in `docs/`; `unit` and `integration` | Revert the PR | Every existing test passes unmodified, the one-time before-and-after run is byte-identical for 3.x plans, a scoped plan is no longer skipped, this plan passes the linter, and the OO-2 ledger row is on `main` at merge (Section 2) |
| D.VA.4 | CI rejects a review record that breaks the Section 9.1, 9.2, 14 and 18 rules, and rejects a PR that touches a path of this plan's gated deliverables without a matching passing record on `main` | Code + test | Platform Engineering | `scripts/lint-review-records.py`, `tests/test_lint_review_records.py` | D.VA.1, D.VA.5 | A | L | Reviewer (separate session from the D.VA.4 builder) | Baseline pass (including a no-charter Tier B packet with four passes) plus one failing mutation per rule ID `GEN-1` and `REV-1` to `REV-13`, run against a temporary git repository fixture so manifest, base-tree and gate rules use real commits: record absent, record naming an old head, force-push mid-loop then continue to a passing stop (earlier commit deleted from the clone), abandon the PR and restart at pass 1 under a new PR, rename a gated file to an ungated path, plan revised after the passing record, mixed record and code PR, rewritten or deleted merged record | Coded | EG.VA.4 | Pytest output and CI run at merged SHA; the review records of its own PR merged to `main` before it (Section 8.2); `unit` | Revert the PR | Every `GEN-1` and `REV` rule has a failing mutation test, the clean baseline passes from a clean checkout, and the OO-2 ledger row is on `main` at merge (Section 2) |
| D.VA.5 | Every validator, test, registry and review-record path has a named code owner; independent review is claimed only if branch protection requires it | Config + test | Platform Engineering | `.github/CODEOWNERS`, `tests/test_codeowners_validators.py` | D.VA.1 | A | L | Reviewer (separate session from the D.VA.5 builder) | The test reads the contract's `owned_paths` list (validators, tests, registries, record directories, contract, new workflow) and asserts a literal CODEOWNERS line for each; removing any one line makes it fail | Coded | EG.VA.5 | Pytest output at merged SHA; GitHub `codeowners/errors` API result; dated read of branch protection for `main`; `unit` and `integration` | Revert the PR | Every owned path has a CODEOWNERS entry, the API reports no CODEOWNERS errors, the branch protection read is recorded and the plan's wording matches it, the owner authorized the `.github/` change in a message naming the branch, the exact file and the push, the PR is separate from D.VA.7, and the OO-2 ledger row is on `main` at merge (Section 2) |
| D.VA.6 | The validators and contract are attacked by a reviewer and a security reviewer, and hold | Review record | Reviewer | `docs/evidence/plan-standard-4-validators/review-va1-<UTC date>.md` | D.VA.2, D.VA.3, D.VA.4 | A | L | Security Reviewer | Attempts: edit a merged registry entry through a rename, alias spoofing, scope case tricks, YAML anchors and tags, path traversal in the registry path, oversized input, a cost field that is negative or not a number, duplicate keys, a Delta Review whose declared `fix_paths` differ from the git diff, a `candidate_sha` that is missing, unrelated or out of order, a brand-new registry that hides a removed one, a record that names a stale or unrelated PR head, a PR that touches a gated path with no record, a forced push after the last record, a `BLOCKED_REVIEW_CAP` stop continued without an owner reason, PR title, body or branch-name text interpolated into a workflow or script (script injection), a base equal to head, a gated file renamed out of the trigger set | None (evidence for EG.VA.2 to EG.VA.4; a review record advances no maturity state) | EG.VA.6 | Review report with findings, fixes and attacks; `static` and `unit` | Findings fixed forward; the report is append-only | The report records every attack, result and residual risk, with no open material finding and the independent security pass present |
| D.VA.7 | The three validators run on every pull request in a dedicated workflow, and a PR that touches a path of this plan's gated deliverables fails without a passing record on `main` | Code | Platform Engineering | `.github/workflows/plan-standard-validators.yml` | D.VA.6 | A | L | Reviewer (separate session from the D.VA.7 builder) | A pull request with a registry mutation fails the new job; a clean pull request passes it; a gated PR with no record fails and passes after the record PR merges and the job is rerun; the job is read-only; a static test or grep proves the workflow has trigger `pull_request` (never `pull_request_target`) and `push` on `main` only, no `workflow_dispatch`, no `paths:` filter, no `if:` beyond the event type, `permissions: contents: read`, `--base` on every validator call, full-depth checkout, no skip option, and no author-controlled text (`github.event.pull_request.title`, `.body`, `github.head_ref`) inside a `run:` step | Coded | EG.VA.7 | CI runs on a mutation branch and on the merged SHA; the review records of its own PR merged to `main` before it (never inside the reviewed commit); a dated read of branch protection for `main` showing whether the job is a required status check; `integration` | Revert the PR; the step removal is part of the same revert; reverting after the O79 exception has ended needs a new ledger exception row | The job fails closed on each mutation and passes on `main` with a green run after merge, the dated branch protection read is recorded, and the owner authorized the `.github/` change in a message naming the branch, the exact file and the push |

Tier and class notes. All seven are Tier A: validators, tests, CODEOWNERS and
CI are security-controlling paths (`AGENTS.md` Section 14, governance
validators with their pins, CODEOWNERS and branch-protection settings), and the
standard's Section 19 assigns security work Class L. `D.VA.6` is a review
record, so it has no maturity transition. Roles are the `AGENTS.md` roles
(Builder, Reviewer, Security Reviewer); the demonstration attempt for a finding
is made by a Reviewer in a session separate from the Builder and from the
reviewer who raised it; this plan does not use the Agent-Team
Test Designer role.

## 7. Capability Maturity

Every material capability must be evaluated against all six cumulative states:

- **Specified:** present in the architecture.
- **Coded:** substantive source exists.
- **Declared:** GitOps manifests exist and are reachable from a parent application.
- **Reconciled:** an Argo CD `Application` exists in the target cluster.
- **Running:** desired workloads are available and Services have ready EndpointSlices.
- **Verified:** the unit-specific functional and failure tests pass with retained evidence.

### 7.1 Specified

This plan and the D.VA.1 contract. Not yet reviewed or approved.

### 7.2 Coded

D.VA.2, D.VA.3, D.VA.4 validators and tests, the D.VA.5 CODEOWNERS entries and
the D.VA.7 workflow step. None exist yet.

### 7.3 Declared

`N/A`: nothing runs in the cluster. The runtime is CI. Alternative proof: the
workflow file reachability (D.VA.7).

### 7.4 Reconciled

`N/A`: no Argo CD `Application`. Alternative proof: the CI run on the merged
SHA.

### 7.5 Running

`N/A`: no workload or Service. Alternative proof: the CI job is green on `main`
and fails on each mutation branch.

### 7.6 Verified

EG.VA.2, EG.VA.3, EG.VA.4 (mutation tests), EG.VA.5 (code-owner coverage),
EG.VA.6 (adversarial and security review) and EG.VA.7 (CI mutation runs), with
retained evidence bound to the merged SHA.

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required state | Effective maturity | Evidence |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- | --- | --- |
| Deterministic validation of standard 4.0.0 rules | No | No | N/A | N/A | N/A | No | `Verified` | `Not started` | None yet |

## 8. Technical Detail

### 8.1 Architecture and Ownership

- **Three small scripts under `scripts/`**, each with a single reason to change:
  `lint-plan-registry.py` (identifiers), the existing `lint-plan-integrity.py`
  (plan structure) and `lint-review-records.py` (review loops). Each is a
  governance validator and so a security-controlling path (`AGENTS.md`
  Section 14). Current CODEOWNERS covers only two of them
  (`/scripts/lint-plan-*.py`); `D.VA.5` adds the rest, the new tests, the
  registry and review-record paths and the D.VA.6 evidence directory, so each
  has a named code owner. That is ownership metadata; independent code-owner
  review follows only while branch protection requires it (`UNKNOWN` today, see
  Section 15; EG.VA.5 reads it).
- **Owner:** Platform Engineering owns the scripts and the contract; the
  repository owner approves the plan and any `.github/` change.
- **Version gate.** A plan or record is checked under the 4.0.0 rules only when
  its Document control declares `VERIDEX-PLAN-STANDARD` version 4.0.0 or later.
  Every other plan keeps the 3.x behavior (Invariant 3).
- **Order of merges.** The owner's OO-2 ledger PR merges first (Section 2), then
  `D.VA.5` before `D.VA.2` to `D.VA.4`, so the
  validators themselves get code-owner review.

Rejected alternatives:

- **One combined validator.** Rejected: identifier rules and review-loop rules
  change for different reasons and would share failure modes.
- **Validating registries only in CI by diff.** Rejected: the append-only rule
  needs the base commit copy, so the validator takes a base itself and fails
  closed when it cannot read it.
- **Free-text review records parsed by pattern.** Rejected: pass type, scope,
  cost and attempts are structured facts; a structured record makes the rules
  decidable.
- **Renaming `lint-review-records.py` to match `lint-plan-*`.** Rejected: the
  CODEOWNERS entries in `D.VA.5` are the more durable control, and the name
  would still leave the tests and record paths uncovered.

### 8.2 State and Data Model

Registry `<plan-stem>-id-registry.yaml`, loaded with a safe YAML loader (no
object construction, no anchors or merge keys, duplicate keys rejected). The
file named in this plan's Document control is a live example.

```yaml
schema: 1
plan: VERIDEX-EXAMPLE
scopes: [AUTH, INGEST]
entries:
  - id: D.AUTH.1
    title: Short outcome
    scope: AUTH
    claimed_by: docs/example-plan.md
    status: active        # active | withdrawn
    alias_of: D3          # optional; a 3.x identifier
```

Review record, one file per review pass:
`docs/evidence/plan-standard-4-validators/review-records/<D.VA.n>/L<loop>-<NN>-pr<code_pr>.yaml`
(owner instruction: best practice; immutable, append-only, fail closed, least
trust in author-controlled input).

What the chain is keyed on, and where reviewed commits live. Pass 3 showed that
revision 2.2 (key: PR number; reviewed commits found through `refs/pull/*`)
fails when a branch is force-pushed (the earlier commit is no longer fetchable,
H1) and resets the pass count when a new PR is opened (H2). Options compared:

| Option | Closes H1 | Closes H2 | New process or credential | Result |
| --- | --- | --- | --- | --- |
| A. 2.2 as written: key `(plan, code_pr)`, commits via `refs/pull/*` | No | No | None | Rejected |
| B. Key `(plan, deliverable)`; each record carries a manifest of the reviewed files; one evidence PR per pass merged before the code PR | Yes | Yes | None | **Chosen** |
| C. Reviewer or Integrator pushes protected `refs/review/*` or tags per pass | Yes | Yes | A credentialed ref-write path and a new ref namespace | Rejected: new write path |
| D. Record only a tree hash | Partly (equality only, no per-file scope for REV-2) | Only with B's key | None | Rejected: cannot give fix paths |
| E. One record at the end holding the whole history | Yes | Yes | None | Rejected: history is rewritable until the one merge, which is the G1 defect |

Design B, the simplest that is deterministic, fail closed and adds no
repository-wide process:

- The chain is keyed on `(plan, deliverable)`. A chain is a series of loops;
  `loop` increments only after a record with `stop: passing`. A new PR for the
  same deliverable continues the open loop's count; a loop capped by
  `BLOCKED_REVIEW_CAP` or `BLOCKED_BUDGET` continues only with an
  `owner_reason_ref` (REV-5), never by opening a PR. `code_pr` is an attribute
  of a record, used only to fetch the candidate when the record is added.
- Each record holds a manifest of the reviewed candidate: `base_sha`,
  `candidate_tree`, and `files`, a map from repository path to blob id for every
  path changed between `base_sha` and `candidate_sha`, computed with rename
  detection off (`git diff --no-renames`) so a move counts as a delete plus an
  add. Fix paths between two passes are derived from the two manifests alone
  (paths whose blob id differs or that appear in only one), so no later check
  needs the earlier commit.
- The commit object is needed only when a record is added: the evidence PR job
  fetches the single ref `refs/pull/<code_pr>/head` (the number is read from the
  record's file name by a fixed pattern) and requires `candidate_sha` to exist
  and be that head or its ancestor, and the manifest to match what git computes.
  If the commit is gone (force-push), the record cannot be added: the reviewer
  reviews the new head. That is a failure of a new pass, never a permanent block
  of the chain. Runs on `main` and the gate use records only.
- A pass counts only when its record is merged to `main`, in its own docs-only
  evidence PR that adds exactly one new record file. The record is never inside
  the commit it reviews (OO-5: any byte change invalidates the review; no
  carve-out). The gate reads the records from `main` fetched at job time and
  never reads PR text.
- Ordering and no deadlock. The reviewer finishes pass N on head X, then opens
  the evidence PR for pass N. That PR touches only record paths, which are not
  gated, so it needs no record. When the final passing record names X and is
  merged, the gate job is rerun and passes if X is still the head. The owner
  merges evidence PRs and the code PR.
- A new commit or force-push to the code PR changes the head; the gate fails
  until a new passing record names the new head. If the previous candidate is
  not an ancestor of the new one (or cannot be resolved), REV-2 forces a `full`
  pass.
- A passing record also names the packet it reviewed (`packet.path`,
  `revision`, `blob_sha`). If the plan changes on `main` afterwards, the blob
  differs and the record is stale (standard Section 18, `STALE_REVIEW`).
- A merged commit SHA cannot be in a record: it does not exist yet and would be
  a self-reference. The Evidence Manifest and closure record name it.
- The record is written by the reviewer who ran the pass. One account authors
  and merges here, so no tool enforces authorship; independence is
  review-enforced (reviewer duty R9).
- Pre-PR order. Standard Section 18 (pre-PR Candidate Review Gate, owner
  acknowledgement "before the PR opens") belongs to the Agent-Team profile,
  which this plan does not use (Section 8.7). The review of a gated PR may start
  after the PR is open, because the evidence PR needs `refs/pull/<n>/head`.
  `REV-7` requires the owner acknowledgement before the passing record is
  accepted, which is no later than the standard's point for opt-in packets.

```yaml
schema: 1
plan: VERIDEX-EXAMPLE
deliverable: D.EXAMPLE.1  # an active registry D.* entry named in the contract's gated_deliverables
loop: 1                   # starts at 1; increments only after a record with stop: passing
pass: 2                   # integer, contiguous from 1 within the loop; equals NN in the file name
pass_type: delta          # full | delta
packet: {path: docs/example-plan.md, revision: "2.3", blob_sha: 40-hex}  # the plan blob reviewed
candidate_sha: 40-hex     # the exact code commit reviewed in this pass
candidate_tree: 40-hex    # tree of that commit
base_sha: 40-hex          # the merge-base the manifest is taken against
files:                    # git diff --no-renames base_sha..candidate_sha; value null for a deleted path
  scripts/example.py: 40-hex
code_pr: 123              # integer PR number; must equal the number in the file name
tier: B                   # A | B | C; used by the charter-dependent rules only
escalated_from: null      # null | C
started_utc: 2026-10-18T19:00:00Z
reviewer: {role: tier2-reviewer, class: M, session: s-r2, independence_tier: 1, different_model_from_builder: true}
builder: {class: M, session: s-b1}
fix_paths: [scripts/example.py]   # must equal the paths whose blob differs from the previous record's manifest (REV-2)
delta_scope: [scripts/example.py, tests/test_example.py]
attacks:                  # Section 9 iteration fields: what was attacked, how, and what happened
  - {target: scripts/example.py, method: mutation, result: blocked}
verdict: changes_requested   # pass | changes_requested
cost: {unit: usd, amount: 1.25}
owner_reason_ref: null    # ledger row (O<n>) or ADR path; required by REV-5
findings:
  - id: F1
    path: scripts/example.py
    scope_paths: [scripts/example.py]   # fixed by the reviewer when the finding is raised
    recurs_of: null                     # null | an earlier finding id (REV-9)
    class: material       # material | non_material | unconfirmed
    area: other           # security | authorization | tenant_isolation | secret_custody | data_loss | other
    demonstration_ref: scripts/example.py::test_f1   # required when class is material
    fix_ref: null         # null until fixed; then the commit or path of the fix
    verifier_attempts:    # made by a Reviewer in a separate session (or the Verifier in an Agent-Team packet)
      - {method: reproduce, result: confirmed, session: s-v1, utc: 2026-10-18T19:10:00Z}
    residual_risk_ref: null   # plan Section 15 row; required when class is unconfirmed
    owner_ack_ref: null       # ledger row; required by REV-7
stop: null                # null | passing | BLOCKED_REVIEW_CAP | BLOCKED_BUDGET | BLOCKED_OSCILLATION | BLOCKED_FINDINGS
```

Which rules apply to which packets. The Agent-Team profile is optional
(standard Section 14), and single-agent execution stays conformant. Every rule
that comes from Section 14 or 19 (Tier B passes beyond 3, the 50% budget rule,
the Tier A cap of 11, Tier C escalation, Delta Routing, the budget) applies
only when the plan has a `loop_charter:` block (`tier`, `review_cap`,
`budget: {unit, amount}`, optional `tier_a_paths` and `protected_paths`
additions). Without one, only the Section 9 and 9.1/9.2 rules apply: default
cap of five independent review passes, owner reason after the cap, Full Context
and Delta Review, materiality, Verifier-style attempts and
`UNCONFIRMED` handling. The Tier A and protected path list used by `REV-2`
always includes the contract's built-in `tier_a_paths`; a charter can add paths
and cannot remove any. This plan opts out (Section 8.7). A record file is capped
at 64 KiB. Because the PR description is not used, no GitHub description limit
applies.

### 8.3 API and Event Contracts

Command line, each of `lint-plan-registry.py` and `lint-review-records.py`:
`python3 scripts/<name>.py --base <sha> <paths...>`; `lint-review-records.py`
also takes `--pr-head <sha>` and `--records-ref <ref>` for the PR gate. The
validator decides whether a PR is an evidence PR or a code PR from its diff
(REV-12); there is no mode flag the author can pick. Exit code 0 means pass;
any error prints one line per error, each citing a rule ID, and exits 1. There
is no skip flag and no "no base" mode.

`GEN-1` (both scripts): `--base` is mandatory in every run, including local
runs (developers pass `--base origin/main`); there is no default. An
unresolvable base is an error. A base equal to head while any registry, plan or
record file is in scope is an error, because nothing can be diffed (a run at
`main` with no real base would otherwise pass vacuously). Every diff in every
rule is computed with rename detection off (`git diff --no-renames --name-only
-z`), so a moved file is both a removed and an added path.

Trigger-set grammar (H3). The contract (D.VA.1) holds a fenced YAML block:

```yaml
gated_plans: [VERIDEX-PLAN-STANDARD-4-VALIDATORS]   # exactly this plan (owner decision H4)
gated_deliverables:
  D.VA.1: [docs/governance/plan-4-validator-contract.md]
  D.VA.2: [scripts/lint-plan-registry.py, tests/test_lint_plan_registry.py]
tier_a_paths: [scripts/lint-*.py, tests/**]   # illustrative; the contract holds the full default list
```

Each value is a repository-relative path or a glob using only `*` and `**`.
Placeholders (`<`, `>`), absolute paths, `..`, backticks and prose are a
validation error. Each key must be an `active` `D.` entry in the registry of
the `gated_plans` plan. No prose from a plan is parsed. The contract is read at
the base tree, never from the PR. `.github/CODEOWNERS` is deliberately not
gated: other plans edit it, so gating it would make the gate repository-wide;
its content is guarded by `tests/test_codeowners_validators.py` (D.VA.5), whose
path is gated. `tier_a_paths` is the broader default list for `REV-2` (the
`AGENTS.md` Section 14 security-controlling paths) and is not a trigger.

CI inputs, fixed by `D.VA.7` and the contract. The workflow is
`.github/workflows/plan-standard-validators.yml`; it has no `paths:` filter, no
`if:` beyond the event type, no `workflow_dispatch`, and `permissions:
contents: read` (N1, N2, M4).

- Pull request events (`pull_request`, never `pull_request_target`): `--base` is
  the merge-base of the pull request's base ref and its head (`git merge-base`)
  and `--pr-head` is `github.event.pull_request.head.sha`. A CI step runs
  `git fetch origin main`, and `--records-ref` is `refs/remotes/origin/main` as
  fetched at job time, so a rerun after an evidence PR merges sees the new
  record (`ASSUMED`; `EG.VA.7` tests it). For an evidence PR only, a second fetch
  step fetches `refs/pull/<n>/head` for each `pr<n>` in the added file names,
  each `<n>` checked against `^[0-9]+$` before use (not all PR heads, N4). The
  fetches are CI steps; the scripts stay network-free.
- Push events to `main`: `--base` is `github.event.before`. A push whose
  `before` is the all-zero SHA, or is not an ancestor of `github.sha`, fails (a
  force-push is an error, not a skip). Only checks that need no old commit
  objects run (append-only, chain consistency from records alone). No PR refs
  are fetched.
- No PR title, body, branch name or other author-controlled text is an input.
  If a later step needs PR text it must reach the script only through an
  environment variable or a file written by an action, never by `${{ }}`
  interpolation into a `run:` step.
- The checkout uses full history so both SHAs resolve; a SHA that does not
  resolve fails the step. Results reproduce from a clone with `main` and, for an
  evidence PR, the one named PR ref; a clone does not hold force-pushed-away
  commits and no rule needs them after the record is merged.

The contract (`D.VA.1`) fixes the rule IDs (`GEN-n`, `REG-n`, `INT-n`, `REV-n`)
so tests and error lines cite them.

### 8.4 Transactions, Idempotency, and Ordering

Append-only base. For `REG-6` and `REV-11` the base is the tree at `--base`:

- A registry or record file that exists at the base must exist at the same
  path at the head and its prior entries or content must be byte-identical.
  Rename, move, deletion or replacement of the file, or of its directory, is
  an error. Git rename detection is not trusted for this: the check compares
  paths at the two trees.
- A registry path that does not exist at the base is a "new registry". It is
  accepted only when no other registry for the same `plan` value exists at the
  base (a moved or duplicated registry cannot masquerade as new), its entries
  are numbered from 1 in each scope and kind, and every entry is `active` or a
  `withdrawn` placeholder inside a contiguous run. A plan whose `ID registry`
  path differs from the base version of the same plan fails.
- A missing or unresolvable base is an error.

Rules, each with at least one mutation test:

1. `REG-1` The plan's `ID registry` path is repository-relative, under `docs/`,
   named `<plan-stem>-id-registry.yaml` (a child plan that claims no identifier may instead name its parent's registry, read-only), resolves inside the repository without
   a symlink leaving it, and exists.
2. `REG-2` The registry parses (size cap 2000 entries); keys are known; no
   duplicate keys, anchors or merge keys; scope slugs are uppercase
   `[A-Z][A-Z0-9]{1,15}`; every entry's scope is in `scopes`.
3. `REG-3` Identifiers are `D.<SCOPE>.<n>` or `EG.<SCOPE>.<n>` with a positive
   integer, unique across the registry, and never reused after withdrawal.
4. `REG-4` Within a scope and kind, numbers are contiguous from 1 except for
   `withdrawn` entries.
5. `REG-5` Every `D`/`EG` row and every identifier cited in the plan outside
   fenced code blocks (as `lint-plan-integrity.py` already ignores them) is an
   `active` entry of the plan's own registry, or, for a scope the plan does not
   own, of the registry named by its `Parent plan/register` field (read-only; a
   child cannot claim there); a cited `withdrawn` identifier is an error. Example
   identifiers inside fenced code are not citations.
6. `REG-6` Append-only against the base (rules above): every base entry is
   present and byte-identical; only new entries may be added; a scope is never
   removed; the registry is never renamed, moved or removed.
7. `REG-7` `alias_of` matches `D<n>` or `EG<n>` and is unique across the
   registry; a 4.x plan has no new `D<n>`/`EG<n>` row. That the alias existed in
   the plan's history is a reviewer duty.
8. `REG-8` A plan that declares standard 4.0.0 or later names a registry in
   `ID registry`; `None` or a missing field is an error.
9. `INT-1` A plan with a scoped `D`/`EG` row is no longer skipped: it gets the
   existing contiguity (per scope), dependency, cycle, phase-ownership,
   gate-coverage and invariant checks. A scoped plan with rows but no phase
   heading is an error.
10. `REV-1` Record parses (64 KiB cap, safe loader, known keys only; the known
    keys are exactly those in the Section 8.2 schema, including `packet`,
    `files`, `attacks`, `verdict`, `independence_tier`, `fix_ref`); the file
    name `L<loop>-<NN>-pr<code_pr>.yaml` matches `loop`, `pass` and `code_pr`;
    within a `(plan, deliverable)` chain the loops are contiguous from 1 and
    the passes in each loop are contiguous from 1; the first pass of a loop is
    `full`; a loop starts only after a record with `stop: passing`; `deliverable`
    is an `active` `D.` entry named in `gated_deliverables`.
11. `REV-2` Manifest-derived scope. Fix paths are computed from the previous
    and the current record's `files` maps (paths whose blob id differs or that
    appear in only one) and the declared `fix_paths` must equal that set. When
    the record is added the validator also recomputes `files`, `base_sha` and
    `candidate_tree` from git for `candidate_sha` and requires an exact match.
    If the previous `candidate_sha` is not an ancestor of the current one, or
    cannot be resolved (history rewritten), this pass must be `full`. Pass N+1
    may be `delta` only when every computed path is within the `scope_paths` of
    the findings fixed and none matches the Tier A and protected path list: the
    contract's built-in `tier_a_paths` plus any charter additions (a charter
    cannot remove entries). Otherwise pass N+1 must be `full`. All path sets
    are computed with rename detection off.
12. `REV-3` A `stop: passing` record is a `full` pass with zero material
    findings, a `verdict` of `pass` and at least one `attacks` entry. When the
    record is added, `candidate_sha` must be equal to or an ancestor of
    `refs/remotes/origin/pr/<code_pr>`, so a record cannot name an unrelated
    commit. The gate (`REV-13`) requires `candidate_sha` to equal the PR head
    exactly, with no path exception. Two consecutive non-material passes end the
    loop only when the second is `full`. A record never contains its own commit.
13. `REV-4` (charter only) Cost is a non-negative number in the charter's unit;
    cumulative cost over the budget requires `stop: BLOCKED_BUDGET` on or before
    the pass that crosses it. Tier A exhaustion stops for an owner decision and
    never skips the security pass. Without a charter `cost`, if present, is only
    checked to be a non-negative number.
14. `REV-5` Caps and owner reasons. Always (Section 9 default): cap 5 passes per
    loop; a pass above the cap, and any pass after a record with
    `stop: BLOCKED_REVIEW_CAP` or `BLOCKED_BUDGET`, needs an `owner_reason_ref`
    that resolves; the count continues in the same loop and a new PR number does
    not reset it. A reference resolves only when it names an `O<n>` row present
    in `docs/evidence/gate-ledger.md`, or an existing ADR path, in the tree at
    `--records-ref`. Only with a charter: the Tier A cap is at most 11, Tier B
    at most 5, Tier C 1; a Tier B packet's fourth and fifth passes, and any pass
    after it has spent more than 50% of budget, each carry `owner_reason_ref`; a
    Tier C record with a material finding must be followed by records with
    `tier: B` and `escalated_from: C`. A no-charter packet with four passes
    passes.
15. `REV-6` Each finding has at least one demonstration attempt with method,
    result, session and UTC time. The attempt is made by a Reviewer (the
    `AGENTS.md` role) in a session separate from the Builder and from the
    reviewer who raised the finding; in an Agent-Team packet it is the
    Verifier. A finding with `area` in the security set needs two attempts with
    different methods; `class: material` needs one attempt with result
    `confirmed` and a non-empty `demonstration_ref`; `class: unconfirmed` is
    valid only when no attempt confirmed it.
16. `REV-7` An `unconfirmed` finding needs a `residual_risk_ref` that resolves
    to a Section 15 row of the plan, and needs `owner_ack_ref` (resolved as in
    `REV-5`) when the tier is A or the area is in the security set, before a
    `stop: passing` record is accepted.
17. `REV-8` (charter only) Delta Routing: a Tier A packet's reviewer class is L on
    every pass; a Tier B packet's first and last passes are class L; a class M
    reviewer is allowed only on `delta` passes and is not lower than the
    Builder's class (`builder.class`); the pass after a confirmed material defect
    found by a class M delta reviewer is class L. Without a charter the
    `reviewer.class` field is recorded and not checked.
18. `REV-9` `BLOCKED_OSCILLATION`: `recurs_of` links must resolve to earlier
    findings in the chain; when a finding chain appears in a third pass (it
    returned after two fixes), that pass must carry `stop: BLOCKED_OSCILLATION`.
19. `REV-10` Independence of sessions: no attempt's `session` equals the
    Builder's or the reviewer's session on that pass; the two attempts of a
    security finding use different sessions unless the attempt records
    `no_second_verifier: true`, which is accepted only for tier B or C.
20. `REV-11` Immutability: a record that exists at `--base` is byte-identical at
    the head and is not renamed, moved or removed, and its `plan`,
    `deliverable`, `loop` and `code_pr` do not change (same base rules as
    `REG-6`). This protects merged history; before merge the record is only a
    proposal.
21. `REV-12` Classification and placement, from the diff: a diff whose changed
    files are all review-record files is an evidence PR and must add exactly one
    new record file that is the next record in the chain on the base tree for
    that `(plan, deliverable)` (the next pass, or pass 1 of the next loop after
    a passing record); a diff that mixes record files with any other file
    fails; every other diff is a code PR and is gated by `REV-13`. An evidence
    PR needs no record of its own: record paths are not trigger paths.
22. `REV-13` Gate. The trigger set is the union of the globs in
    `gated_deliverables` for the single plan in `gated_plans`, read from the
    contract at `--base`, never from the PR. If the diff (rename detection off,
    both old and new names) touches none of them, the gate passes; the diff, not
    the author, decides. If it touches any, then for each touched deliverable
    the chain on `--records-ref` must have, as its latest record, a
    `stop: passing` record; the whole chain passes the record-only rules
    (`REV-1`, `REV-2` manifest consistency, `REV-5` to `REV-10`); its
    `candidate_sha` equals `--pr-head`; and its `packet.blob_sha` equals the
    blob of `packet.path` at `--base` (a plan changed after the review makes it
    stale). No record, a record for an old head, a later open loop, or a stale
    packet fails. This is the single check that makes the review loop
    non-optional for this plan's validators once `D.VA.7` is merged. Plans other
    than `gated_plans`, including approved 3.x plans, are never in the trigger
    set.

Reviewer duties (not machine-decidable; the Tier 2 reviewer and security
reviewer check them and record the result):

- R1 Reviewer freshness, different model, and the claimed independence tier.
- R2 `session` identifiers are truthful and distinct (the validator only checks
  they differ as strings).
- R3 A finding's `scope_paths` is honest and not widened to allow a Delta
  Review, and `recurs_of` links honestly reflect recurrence.
- R4 A `demonstration_ref` is a real command, test or trace that a reader other
  than the reviewer can re-execute against the candidate SHA.
- R5 Charter additions to the Tier A path list are sensible, and the contract's
  `tier_a_paths` covers the security-controlling paths of `AGENTS.md`
  Section 14.
- R6 Edits made to a record inside one unmerged evidence pull request before
  its first merge.
- R7 The pre-PR Candidate Review Gate content (standard Section 18).
- R8 For a squash or rebase merge, the merged tree equals the reviewed
  candidate (the gate checks only that `candidate_sha` equals the PR head).
- R9 The record's author is the reviewer who ran the pass (one account authors
  and merges here, so authorship is not tool-enforced), and an `O<n>` or ADR
  reference actually authorizes what the record says (the validator checks only
  that it exists).

Ordering and concurrency: two pull requests that both add a registry entry
under the same scope conflict textually; the second rebases, and the validator
on the rebased branch and on `main` pushes catches any duplicate or gap.

### 8.5 Runtime and Capacity Model

The validators read a few small files and run in well under a second each
(`ASSUMED`; measured in D.VA.2 to D.VA.4). Input size caps (registry 2000
entries, review record 64 KiB) bound the work and are rejected above the cap.
The review-record validator runs a small, bounded number of `git` read commands
per record, and only the evidence PR job fetches one extra ref.

### 8.6 Immutable, Idempotent, and Repeatable Delivery

- **Immutable:** registry entries and review records are append-only
  (Invariant 5). Dependencies use the already pinned set in
  `scripts/requirements-lint.txt`; no new dependency is added. `pyyaml==6.0.2`
  is already pinned there — `VERIFIED` on `origin/main` at `3a75f03`.
- **Idempotent:** the scripts only read files and `git` objects; rerunning gives
  the same result and changes nothing.
- **Repeatable:** `python3 scripts/lint-plan-registry.py`,
  `python3 scripts/lint-plan-integrity.py`,
  `python3 scripts/lint-review-records.py` and
  `python3 -m pytest -q tests` from a clean checkout with full history
  reproduce the results with no network, wall clock or workstation state.

### 8.7 Agent-Team Loop Charter

`Not applicable`: the Agent-Team profile is not used by this plan, so it has no
`loop_charter:` block. This is a Tier A packet under standard 4.0.0 without the
profile: the Section 9 hardening loop applies with its default of five
independent review passes, up to 5 builder self-check iterations
(`AGENTS.md` Section 14) and an independent security pass. The builder, the
Tier 2 reviewer and the security reviewer run in separate sessions. The
validators this plan builds apply the charter-dependent rules to other packets
that do opt in (Section 8.2).

Label material claims `VERIFIED`, `DOCUMENTED`, `ASSUMED`, or `UNKNOWN`.

## 9. Failure Model

| Failure | Durable state | Caller result | Retry/recovery owner | Reconciliation | Alert threshold |
| --- | --- | --- | --- | --- | --- |
| A validator has a bug that rejects a valid input | PR branch only | CI fails on a good PR | Platform Engineering | Fix forward with a regression test; no skip flag exists | Any false reject |
| A validator has a bug that accepts an invalid input | `main` if unnoticed | A bad registry or record merges | Reviewer and security reviewer | Mutation test added; offending entry corrected by a new entry (append-only) | Any escape found |
| The base or head SHA cannot be resolved in CI | None | `REG-6`, `REV-2` or `REV-3` fails closed | Platform Engineering | Fix the checkout depth or the event inputs; never fall back to pass | Any occurrence |
| A registry is renamed, moved or removed to dodge the append-only check | PR branch | `REG-6` fails | PR author | Restore the registry at its path | Any occurrence |
| A review record's declared `fix_paths` differ from the git diff, or `candidate_sha` is not a descendant of the previous pass | PR branch | `REV-2` fails | PR author and reviewer | Correct the record from git; reviewer reruns the pass if the scope was hidden | Any occurrence |
| A PR touches a path of a gated deliverable and no passing record on `main` names its head (no record, an old head after a new commit or force-push, a later open loop, a revised plan) | PR branch | `REV-13` fails | PR author | Review the new head, land the record in its own evidence PR, rerun the job | Any occurrence |
| A force-push removes the previous candidate commit | PR branch | The next pass is forced `full`; the chain still validates from manifests | Reviewer | Review the new head; no permanent block | Any occurrence |
| A gated file is renamed out of the trigger set | PR branch | Caught: the diff has rename detection off, so the old path counts as touched | PR author | Provide the record | Any occurrence |
| A new PR is opened to reset the pass count | PR branch | `REV-1` and `REV-5` continue the `(plan, deliverable)` chain; a capped loop needs `owner_reason_ref` | Reviewer | Owner records a ledger row | Any occurrence |
| A record is committed inside the code PR, or an evidence PR mixes record and other files | PR branch | `REV-12` fails | PR author | Move the record to its own evidence PR | Any occurrence |
| A merged record is edited, renamed or removed | `main` if merged | `REV-11` fails on the PR | PR author | Restore it; correct by a new record | Any occurrence |
| A loop continues past a cap or budget stop without an owner reference | PR branch | `REV-5` fails | Reviewer | Owner records a ledger row or ADR; the count continues | Any occurrence |
| A validator runs with base equal to head, or without `--base` | None | `GEN-1` fails | Platform Engineering | Fix the CI input | Any occurrence |
| Author-controlled PR text reaches a `run:` step | CI runner | Caught by the `EG.VA.7` grep and the `D.VA.6` attack | Platform Engineering | Pass text only through an environment variable | Any occurrence |
| A 3.x plan's result changes after D.VA.3 | PR branch | Existing unchanged `tests/test_lint_plan_integrity.py` cases fail; there is no continuous before-and-after comparison (EG.VA.3 is a one-time check) | PR author | Revert the integrity change | Any existing test failure |
| A validator or test path has no code owner | `main` if unnoticed | `tests/test_codeowners_validators.py` fails | Platform Engineering | Add the CODEOWNERS line (needs the owner authorization for `.github/`) | Any missing line |
| Registry merge conflict between two PRs | `main` after rebase | Second PR fails `REG-3` or `REG-4` | Second PR author | Renumber the unmerged entry | Any `main` failure |
| Oversized or malformed input | None | Rejected before parsing | PR author | Reduce input | Cap reached |

## 10. Observability and SLOs

| SLI | SLO/threshold | Measurement | Alert | Dashboard |
| --- | --- | --- | --- | --- |
| Validator pass on `main` | 100% | CI "Fast validations" result on `main` | Failed required check | GitHub Actions |
| Mutation coverage | Every rule ID has a failing test | Pytest count of at least one mutation per rule ID | A rule ID with no test | CI log |
| Code-owner coverage | Every owned path has a CODEOWNERS line | `tests/test_codeowners_validators.py` result | An owned path with no line | CI log |

No cluster metrics apply. There is no continuous 3.x regression SLI: the
byte-identical comparison is a one-time `EG.VA.3` check, and later protection is
the unchanged existing test suite.

## 11. Security and Privacy

- Authentication and authorization: the validators grant nothing. A change to
  a validator path gets a named code owner (`D.VA.5`), and independent review only while branch protection requires code-owner review; the
  `.github/` changes in `D.VA.5` and `D.VA.7` each need the owner authorization
  of `AGENTS.md` Sections 12 and 16 (a message the owner types in the session
  that pushes), and each is its own pull request. Negative tests: the mutation
  suite and the `D.VA.6` attacks.
- Tenant isolation: not applicable; no tenant data is read.
- Network/workload identity: none; the scripts make no network call.
- Secrets/encryption: none read. The scripts open only repository files and
  `git` objects, not files that hold secrets.
- Data/PII: registries and review records hold identifiers, paths, costs,
  session labels and timestamps only; the validator rejects fields it does not
  know.
- Abuse controls: safe YAML loading only, no PR text as input (Section 8.3), anchors and merge keys rejected,
  duplicate keys rejected, size caps, repository-relative paths only (no `..`,
  no absolute path, no symlink leaving the repository), git object names
  validated as 40 hex characters before use and passed as arguments, never
  through a shell.
- Audit/custody: append-only registry and records, with `REG-6` and `REV-11` as
  the integrity checks, `REV-12` as the placement check and `REV-2` as the check on the record's own claims.

## 12. Migration and Compatibility

- Current-to-target transition: add CODEOWNERS entries (`D.VA.5`), add the
  validators with no CI step (`D.VA.2` to `D.VA.4`), review them (`D.VA.6`),
  then add the CI step (`D.VA.7`).
- Database evolution: none.
- Mixed-version behavior: 3.x plans keep 3.x behavior; a plan opts into the
  new rules by declaring standard version 4.0.0 or later.
- API/event compatibility: none.
- Backfill and reconciliation: none. Existing plans are not migrated.
- Cutover and point of no return: none; each pull request reverts cleanly.

## 13. Exit Gates

| ID | Assertion | D/invariant | Maturity transition | Method/command | Proof class | Pass threshold | Evidence | Validity/revalidation triggers | Result |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| EG.VA.1 | Every deterministic 4.0.0 rule in Sections 6, 9, 11, 14 and 18 maps to one contract rule ID, and every non-deterministic one is a listed reviewer duty | D.VA.1 | Specified | Static review of the contract against the standard text and Section 8.4 of this plan | static | All rules mapped; zero unmapped rules; includes the oscillation stop, the Tier A cap of 11, Tier C escalation, the materiality demonstration and Verifier independence | `docs/governance/plan-4-validator-contract.md` | Standard text change; contract change | `PENDING` |
| EG.VA.2 | The registry validator accepts a clean registry, including this plan's own, and rejects a mutation of each registry rule | D.VA.2 | Coded | `python3 -m pytest -q tests/test_lint_plan_registry.py` and a run of the validator over this plan's registry | unit | Baseline passes; one failing mutation per rule ID `GEN-1` and `REG-1` to `REG-8`, each citing its rule ID; this plan's registry passes unchanged; the OO-2 ledger row is on `main` | Pytest output at the merged SHA, ledger row reference | Validator or contract change | `PENDING` |
| EG.VA.3 | The integrity linter checks scoped plans, passes this plan, and leaves every 3.x result byte-identical (checked once) | D.VA.3 | Coded | Existing tests unchanged; linter run over every plan in `docs/` before and after, once, with the old script taken from the base commit | integration | Zero test edits to existing cases; zero output differences for 3.x plans; the scoped fixture is no longer skipped; this plan passes; the OO-2 ledger row is on `main` | Pytest output and the before-and-after diff, ledger row reference | Linter change | `PENDING` |
| EG.VA.4 | The review-record validator accepts a clean loop and rejects a mutation of each review rule, including the PR gate | D.VA.4 | Coded | `python3 -m pytest -q tests/test_lint_review_records.py` | unit | Baseline passes (including a no-charter Tier B packet with four passes); one failing mutation per rule ID `GEN-1` and `REV-1` to `REV-13`, each citing its rule ID; a PR on a gated path with no record fails and with a matching merged record passes; the force-push, abandoned-PR and rename fixtures behave as Section 8.2 states; the OO-2 ledger row is on `main` | Pytest output at the merged SHA, ledger row reference | Validator or contract change | `PENDING` |
| EG.VA.5 | Every validator, test, registry and review-record path in the contract has a code owner; the branch protection setting is read and the plan's review claim matches it; the owner authorized the `.github/` change | D.VA.5 | Coded | `python3 -m pytest -q tests/test_codeowners_validators.py`; `gh api repos/{owner}/{repo}/codeowners/errors`; `gh api repos/{owner}/{repo}/branches/main/protection`; delete-one-line mutation | integration | Test passes; mutation fails; API reports zero errors; the dated protection output is captured. Independent code-owner review is claimed only if that output shows required code-owner review and at least one required approval; otherwise the result records "ownership metadata only". Authorization reference recorded; the OO-2 ledger row is on `main` | Pytest output, both API outputs, owner authorization reference, ledger row reference | CODEOWNERS, contract or branch protection change | `PENDING` |
| EG.VA.6 | An independent reviewer and an independent security reviewer attacked D.VA.2 to D.VA.4 and the contract, and no material finding is open | D.VA.6 | None | Review record per Section 9 of the standard | static | Every attack, result and residual risk recorded; zero open material findings | `docs/evidence/plan-standard-4-validators/review-va1-<UTC date>.md` | Any validator change after the review | `PENDING` |
| EG.VA.7 | The new workflow fails closed on each mutation, rejects a gated PR with no matching record, passes on `main`, runs on every PR without a path filter, never passes a skip option, never interpolates PR text into a shell, is a required status check, and the owner's authorization for the `.github/` change is recorded | D.VA.7 | Coded | CI runs on a mutation branch and on the merged SHA; a gated PR run red, then green after its record PR merges and the job is rerun; grep of the workflow for: `pull_request` and not `pull_request_target`, no `workflow_dispatch`, no `paths:`, no `if:` beyond the event type, `permissions: contents: read`, `--base` on every validator call, and no `github.event.pull_request.title`, `.body` or `github.head_ref` inside `run:`; dated `gh api repos/{owner}/{repo}/branches/main/protection` read of `required_status_checks` | integration | Red on each mutation and on the unrecorded gated PR, green on `main` and after the record, every grep assertion holds, and the dated read lists the job's check name as required. The check name is `UNKNOWN` as a required check until read; setting it is an owner action, not an agent action. If it is not required, the O79 exception cannot be treated as ended by the `D.VA.7` merge alone | CI run links, the dated API output and the owner authorization reference | Workflow change or branch protection change | `PENDING` |

## 14. Rollback

### 14.1 Triggers and Authority

A false reject on `main`, an escaped invalid input, a missing code owner, or a
changed 3.x result. The repository owner authorizes the revert.

### 14.2 Application and GitOps Reversal

Revert the offending pull request. `D.VA.7` is reverted together with the
validator it wires (records already merged to `main` stay; they are append-only). A revert of
`D.VA.7` after the O79 exception has ended leaves an `ACTIVE` standard with no
enforcement and no exception, so it needs a new ledger exception row first; `D.VA.2` to `D.VA.4` alone have no CI effect. A revert of
`D.VA.5` removes only CODEOWNERS lines and its test.

### 14.3 Database and Data Handling

None. A registry entry or review record merged by mistake is corrected by a new
entry or record (append-only); the history keeps the original.

### 14.4 Event, Workflow, and Object Handling

None. CI runs in flight finish on the old workflow.

### 14.5 Rollback Verification

After a revert, `python3 -m pytest -q tests` and the remaining validators pass
on the reverted tree. A rollback of `D.VA.3` also repeats the `EG.VA.3`
before-and-after run with zero 3.x differences.

## 15. Residual Risks and Deferred Work

| Risk/work | Severity | Temporary control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |
| OO-1 (owner-in-progress, not closed) The standard's Status text says `PENDING ACTIVATION` but O79 says `ACTIVE`. Owner decision (owner message, session 2026-10-19): the owner is opening and merging a docs PR that sets Status to `ACTIVE` per O79 (in force since `3a75f034`) | High | This plan follows O79; no edit to the standard, ledger or `AGENTS.md` here. Closed only when that PR merges and a read of `main` shows it | Repository owner | The owner's PR merge | Owner action |
| OO-2 (decided) O79's exception ends only when `D.VA.7` is merged with a green run on `main`; the intermediate validators do not end it. Expiry 2026-12-11 confirmed by the owner (owner message, session 2026-10-19). Hard checkpoint 2026-11-20: if behind, add a new ledger row to extend. Owner decision M6: a ledger PR adding this row is a merge precondition for `D.VA.2` to `D.VA.5` | Medium | Relayed through the reviewer session, so `DOCUMENTED`; binds only through a ledger row, which the owner adds before the first validator PR merges. Not edited here | Repository owner | Before `D.VA.2` to `D.VA.5` merge; 2026-11-20 checkpoint; 2026-12-11 expiry | VA-1 |
| OO-7 (decided, owner message, session 2026-10-19; `DOCUMENTED`) The review-record gate is narrowed to this plan's own validators; it is not a repository-wide procedure. Any extension is a deliberate standard change (4.1.0) with `docs/build-workflow.md` updated | Medium | `gated_plans` lists exactly this plan; other plans, including approved 3.x plans, are outside the trigger set | Repository owner | Closed by this revision | VA-1 |
| OO-3 (decided: not authorized now) The CODEOWNERS change in `D.VA.5` is a `.github/` edit. Authorized later only by the owner's own typed message naming the branch, the exact file under `.github/` and the push (`AGENTS.md` Sections 12 and 16) | High | `D.VA.5` is its own pull request and waits for that message; nothing under `.github/` is edited by this plan revision | Repository owner | At `D.VA.5` | VA-1 |
| OO-4 (decided: not authorized now) `D.VA.7` is a `.github/` edit. Authorized later only by the owner's own typed message naming the branch, the exact file under `.github/` and the push | Medium | `D.VA.7` is its own pull request and waits for that message | Repository owner | At `D.VA.7` | VA-1 |
| OO-5 (decided: no carve-out) Standard Section 18 stands: any byte change invalidates the review. `REV-3` has no path exception; a record is never inside the reviewed commit and counts only once merged to `main` in its own evidence PR before the code PR merges (Section 8.2). Any future exemption is a deliberate standard change (4.1.0), not a plan detail | Medium | `REV-3`, `REV-12`, `REV-13` enforce exact-head matching, placement and the gate; reviewer duty R8 covers squash-merge equality | Repository owner | Closed by this revision | VA-1 |
| OO-6 (resolved in revision 2.2) A code PR with no record was not checked, so the review loop was opt-in | Medium | Folded into `D.VA.7` and `REV-13`: a PR touching a path of a gated deliverable fails without a matching passing record on `main`, so it cannot slip past the exception end. `scripts/lint-pr-governance.py` is not touched | Platform Engineering | `D.VA.7` merged | VA-1 |
| Branch protection and code-owner enforcement are `UNKNOWN` until read; O79 says approvals required are 0 under the O47 exception (`DOCUMENTED`), so CODEOWNERS is ownership metadata, not independent review. The new workflow's check must also be a required status check (M4); changing branch protection is an owner action | Medium | EG.VA.5 and EG.VA.7 each take a dated read of branch protection; the plan claims independent review or enforcement only if the output shows it | Repository owner | Before `D.VA.5` and at `D.VA.7` | VA-1 |
| One small evidence PR per review pass adds merge overhead; the gate depends on the check being rerun after the record merges (`ASSUMED`) | Low | Schedule assumes the overhead; `EG.VA.7` tests the rerun | Platform Engineering | `D.VA.7` | VA-1 |
| A reference (`O<n>` or ADR) is checked for existence, not for meaning | Low | Reviewer duty R9 | Reviewer | First real use | Deferred |
| Reviewer freshness, "different model" and session truthfulness cannot be proved by a script | Medium | Reviewer duties R1 to R9 (Section 8.4); fields are checked for presence and consistency | Repository owner | Until a verifiable identity source exists | Deferred |
| Later maintenance of a gated validator file needs a new review loop (a new `loop` in its chain) under this plan's deliverable | Low | Stated in Section 8.2; the owner may instead scope maintenance differently by a later plan | Repository owner | First maintenance change | Deferred |
| Until `D.VA.2` to `D.VA.4` are required in CI, this plan's registry, ID consistency and review loop (records on `main`) are review-enforced; `lint-plan-integrity.py` does not check this plan | Medium | Hand check by the plan reviewer; the first records for D.VA.2 to D.VA.4 are produced before the gate exists and follow the same format by hand; `EG.VA.2` and `EG.VA.3` re-prove it by code | Platform Engineering | `D.VA.7` merged or 2026-12-11 | VA-1 |
| Within one unmerged PR a review record can be edited before its first merge (`REV-11` checks only against the base, in an evidence PR) | Low | Reviewer duty R6; `REV-2` still recomputes scope from git | Platform Engineering | First real use | Deferred |
| Existing 3.x plans are not registry-backed | Low | Historical plans stay as they are; the new rules apply from the next plan that declares 4.0.0 | Platform Engineering | Next plan revision | Deferred |
| Review-record format may need amending once used on a real packet | Low | Schema version field; changes add a schema number | Platform Engineering | First real use | Deferred |

## 16. Evidence Manifest

| Evidence | D/EG | Plan revision | Proof class | Tested commit | Image digest | Target identity | UTC window | Captured by | Commands | SHA-256/immutable ID | Retention | Result | Limitations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| None yet | D.VA.1 to D.VA.7, EG.VA.1 to EG.VA.7 | 2.3 | static | Not yet verified | N/A | Not applicable | Not yet | Not yet | Not yet | Not yet | Repository history | `PARTIAL` | Plan only; no build has started |

### Closure Readiness and Verdict Reference

- Mandatory Exit Gates: all `PENDING`
- Required capability maturity: not met
- Rollback viability: not yet tested
- Residual-risk authorization: not yet requested
- Evidence Manifest: incomplete
- Readiness: `OPEN`
- Closure record: Not yet created
- Closure verdict/UTC/approver: Not yet
