# Plan Standard 4.0.0 Validator Alignment Plan

## Document Control

| Field | Value |
| --- | --- |
| Status | `SUPERSEDED` — closed at `BLOCKED_REVIEW_CAP` at review pass 5; replaced by `docs/governance/plan-id-registry-validator-plan.md` (Plan A) and `docs/governance/review-record-gate-plan.md` (Plan B) under gate-ledger row O84 |
| Plan ID | `VERIDEX-PLAN-STANDARD-4-VALIDATORS` |
| Plan revision | `2.4` |
| Standard version | `VERIDEX-PLAN-STANDARD` `4.0.0` (`ACTIVE` per gate-ledger row O79; the standard's own Status text still reads `PENDING ACTIVATION`, an open owner item in Section 15) |
| Owner | Platform Engineering |
| Approver | `Pending` (adversarial Tier 2 plan review, then the repository owner) |
| Created | 2026-10-18 |
| Last revised | 2026-10-19 |
| Target | GitHub repository `veridexaicom-source/Veridex-Platform` (repository files and CI only; no cluster target) |
| Governing decisions | Root `AGENTS.md`; `docs/plan-and-phase-standard.md` Sections 6, 9, 11, 14, 18 and 13.1; gate-ledger row O79 (4.0.0 `ACTIVE`, with the scoped Section 11 exception this plan closes); O47 as cited by O79 |
| Parent plan/register | None. This plan is the validator alignment that O79 defers to a separate pull request. |
| ID registry | `docs/governance/plan-standard-4-validator-alignment-plan-id-registry.yaml` (scope `VA`) |
| Supersedes | Plan revisions 1 (PR #679 head `23bb7be9`), 2 (`aebd0004`) 2.1 (`f710c352`), 2.2 (`16f8c9db`) and 2.3 (`135ad6d6`, PR #679 head) of this plan; none was merged or `Specified`. Reviews: pass 1 `docs/evidence/plan-standard-4-validators/plan-review-va1-pass1-2026-10-19.md`; pass 2 `docs/evidence/plan-standard-4-validators/plan-review-va1-pass2-2026-10-19.md`; pass 3 `docs/evidence/plan-standard-4-validators/plan-review-va1-pass3-2026-10-19.md`; pass 4 `docs/evidence/plan-standard-4-validators/plan-review-va1-pass4-2026-10-19.md` |

Planner role: planning agent. This plan is a proposal. It is not `Specified`
until the adversarial Tier 2 plan review in `AGENTS.md` (Agent Roles) closes
every finding or reaches the review cap, and the owner approves it. Nothing in
it authorizes a build step, a `.github/` change, or a merge.

Revision 2.4 closes pass 4 findings P1 to P7 and N1 to N10 (owner choice
"Option A", session 2026-10-19; `DOCUMENTED`, relayed) and turns P8 and P9 into
proposed ledger text the owner must merge (Section 15). The main change is
the trust model of the gate (P1): the validator, contract and workflow that
judge a PR come from `main`, never from the PR, and the PR is only data read
through git objects (Section 8.3). The registry is unchanged.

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

Close the scoped exception that gate-ledger row O79 records, as far as this
plan can, and state plainly what remains. After `D.VA.7`:

- the Section 6 identifier rules and the plan structure rules are machine-
  enforced for every plan that declares standard 4.0.0 or later (registry
  validator, scoped integrity linter);
- the Section 9, 14 and 18 review-loop rules are machine-enforced only for the
  gated chain of this plan's own validators (owner decision H4: no
  repository-wide record procedure without a deliberate 4.1.0 change); for every
  other 4.x packet they stay review-enforced.

This plan therefore does not claim that standard Section 11 is fully satisfied
for an `ACTIVE` standard. The proposed ledger row in Section 15 (P8) asks the
owner to record the narrowed exception that continues for those rules.

Observable outcome: for this plan's gated paths, a missing or stale review
record, an unregistered or reused scoped identifier, a registry entry rewritten
after merge, a passing stop that ends on a Delta Review, a loop that spends past
its cap, or an `UNCONFIRMED` security finding without the owner's
acknowledgement is rejected by CI, and a conforming one is accepted.

Schedule. The O79 exception expires on 2026-12-11. The owner confirmed that
expiry and decided that the exception ends only when `D.VA.7` is merged with a
green CI run on `main`; merging the intermediate validators does not end it
(OO-2, owner message, session 2026-10-19). The owner's confirmation binds only
once a ledger row records it, and that row is a merge precondition for `D.VA.2`
to `D.VA.5` (Section 2; owner decision M6). Planner estimates,
all `ASSUMED`: plan review closed and owner approval by 2026-10-30; `D.VA.1`
and `D.VA.5` merged by 2026-11-06 (after the owner's OO-2 ledger PR); `D.VA.2` to `D.VA.4` merged by 2026-11-24;
`D.VA.6` closed by 2026-12-01; `D.VA.7` merged by 2026-12-04, leaving a week of
slack. Hard checkpoint 2026-11-20 (owner decision). The checkpoint state that counts
as "on track" is: the OO-2 ledger row, `D.VA.1` and `D.VA.5` merged, and each of
`D.VA.2` to `D.VA.4` with a pass 1 record merged to `main`. If that state is not
reached on 2026-11-20 the planner proposes a new ledger row that extends the
expiry, rather than letting it lapse. Each review pass now costs one small evidence PR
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
  gate (REV-12 to REV-14) is narrowed to this plan's own validators. It is not a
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
  file with no filter instead of a step in `ci.yml`. Under `pull_request`
  GitHub runs the workflow file and scripts from the PR's merge commit
  (`DOCUMENTED`, GitHub Actions docs), so a gate on `pull_request` would run code
  the gated PR controls; `D.VA.7` uses `pull_request_target`, whose workflow file
  comes from the base branch (`DOCUMENTED`), and never executes PR files in the
  gate job (P1).
- Live settings read by the pass 4 reviewer on 2026-10-19 (`VERIFIED` by that
  read, not by this planner): `main` has `strict: false`, 9 required contexts
  (no plan-validator check), `require_code_owner_reviews: false`, 0 required
  approvals, `enforce_admins: true`; merge, squash and rebase merges are all
  allowed. The plan relies on these facts in P4, P7 and Section 15. There is no `edited`
  trigger, which is one reason the PR description cannot be a record store.
  `scripts/lint-pr-governance.py` is not changed by this plan; the review-loop
  gate is a rule of `lint-review-records.py` (REV-13) wired by `D.VA.7`.
  Trust model for the gate (P1): Section 8.3.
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
| D.VA.1 | The registry and review-record formats and every checked rule are defined in one contract | Contract | Platform Engineering | `docs/governance/plan-4-validator-contract.md` | None | A | L | Reviewer (separate session from the D.VA.1 author) | Static review that every rule in Section 8.4 appears once, with a rule ID, in the contract | Specified | EG.VA.1 | Contract at merged SHA; `static` | Revert the PR | Each deterministic rule in standard Sections 6, 9, 11, 14 and 18 maps to one contract rule ID, each non-deterministic one is a reviewer duty, the contract holds the machine-readable `gated_deliverables` map (grammar in Section 8.3), the default `tier_a_paths` list, the registry citation rule, and the map-completeness rule `REV-15` (every Repository-path cell of a gated deliverable, the workflow file, every module the gated scripts import, `tests/conftest.py` files and `scripts/requirements-lint.txt` match a gated glob or an explicit exclusion) |
| D.VA.2 | CI rejects a registry or plan that breaks the Section 6 identifier rules | Code + test | Platform Engineering | `scripts/lint-plan-registry.py`, `tests/test_lint_plan_registry.py` | D.VA.1, D.VA.5 | A | L | Reviewer (separate session from the D.VA.2 builder) | Baseline pass plus one failing mutation per rule ID `GEN-1` and `REG-1` to `REG-8`, including rename, move and removal of a base registry, a brand-new registry, example IDs inside fenced code, and a child plan citing a parent registry | Coded | EG.VA.2 | Pytest output and CI run at merged SHA; `unit` | Revert the PR | Every `REG` rule has a failing mutation test, the clean baseline passes from a clean checkout, the validator accepts this plan's own registry unchanged, and the OO-2 ledger row is on `main` at merge (Section 2) |
| D.VA.3 | The plan integrity linter checks scoped plans as strictly as 3.x plans and leaves 3.x results unchanged | Code + test | Platform Engineering | `scripts/lint-plan-integrity.py`, `tests/test_lint_plan_integrity.py` | D.VA.1, D.VA.5 | A | L | Reviewer (separate session from the D.VA.3 builder) | Existing tests unchanged and passing; scoped-plan copies of one 3.x fixture must give the same errors as the original for every existing mutation test; a scoped plan with rows but no phase heading fails | Coded | EG.VA.3 | Pytest output; one-time before-and-after output of the linter over every plan in `docs/`; `unit` and `integration` | Revert the PR | Every existing test passes unmodified, the one-time before-and-after run is byte-identical for 3.x plans, a scoped plan is no longer skipped, this plan passes the linter, and the OO-2 ledger row is on `main` at merge (Section 2) |
| D.VA.4 | CI rejects a review record that breaks the Section 9.1, 9.2, 14 and 18 rules, and rejects a PR that touches a path of this plan's gated deliverables without a matching passing record on `main` | Code + test | Platform Engineering | `scripts/lint-review-records.py`, `tests/test_lint_review_records.py` | D.VA.1, D.VA.5 | A | L | Reviewer (separate session from the D.VA.4 builder) | Baseline pass (including a no-charter Tier B packet with four passes) plus one failing mutation per rule ID `GEN-1` and `REV-1` to `REV-15`, run against a temporary git repository fixture so manifest, base-tree and gate rules use real commits: record absent, record naming an old head, force-push mid-loop then continue to a passing stop (earlier commit deleted from the clone), abandon the PR and restart at pass 1 under a new PR, rename a gated file to an ungated path, plan revised after the passing record, mixed record and code PR, rewritten or deleted merged record, plan revised on `main` after the passing record, two evidence PRs for one pass, merged bytes differing from the manifest (squash, rebase, merge commit), a mode-only or symlink change, a gated map that omits a helper module, the pin, a conftest or the workflow, a passing record followed by further records before the change is on `main` | Coded | EG.VA.4 | Pytest output and CI run at merged SHA; the review records of its own PR merged to `main` before it (Section 8.2); `unit` | Revert the PR | Every `GEN-1` and `REV` rule has a failing mutation test, the clean baseline passes from a clean checkout, and the OO-2 ledger row is on `main` at merge (Section 2) |
| D.VA.5 | Every validator, test, registry and review-record path has a named code owner; independent review is claimed only if branch protection requires it | Config + test | Platform Engineering | `.github/CODEOWNERS`, `tests/test_codeowners_validators.py` | D.VA.1 | A | L | Reviewer (separate session from the D.VA.5 builder) | The test reads the contract's `owned_paths` list (validators, tests, registries, record directories, contract, new workflow) and asserts a literal CODEOWNERS line for each; removing any one line makes it fail | Coded | EG.VA.5 | Pytest output at merged SHA; GitHub `codeowners/errors` API result; dated read of branch protection for `main`; `unit` and `integration` | Revert the PR | Every owned path has a CODEOWNERS entry, the API reports no CODEOWNERS errors, the branch protection read is recorded and the plan's wording matches it, the owner authorized the `.github/` change in a message naming the branch, the exact file and the push, the PR is separate from D.VA.7, and the OO-2 ledger row is on `main` at merge (Section 2) |
| D.VA.6 | The validators and contract are attacked by a reviewer and a security reviewer, and hold | Review record | Reviewer | `docs/evidence/plan-standard-4-validators/review-va1-<UTC date>.md` | D.VA.2, D.VA.3, D.VA.4 | A | L | Security Reviewer | Attempts: edit a merged registry entry through a rename, alias spoofing, scope case tricks, YAML anchors and tags, path traversal in the registry path, oversized input, a cost field that is negative or not a number, duplicate keys, a Delta Review whose declared `fix_paths` differ from the git diff, a `candidate_sha` that is missing, unrelated or out of order, a brand-new registry that hides a removed one, a record that names a stale or unrelated PR head, a PR that touches a gated path with no record, a forced push after the last record, a `BLOCKED_REVIEW_CAP` stop continued without an owner reason, PR title, body or branch-name text interpolated into a workflow or script (script injection), a base equal to head, a gated file renamed out of the trigger set, a PR that edits the validator or the workflow so that its own gate passes, a PR that adds a helper module or changes the `pyyaml` pin outside the gated map, a plan revised on `main` after the passing record, two evidence PRs for the same pass, merged bytes that differ from the reviewed manifest, a mode-only or symlink change, executing PR code in the gate job | None (evidence for EG.VA.2 to EG.VA.4; a review record advances no maturity state) | EG.VA.6 | Review report with findings, fixes and attacks; `static` and `unit` | Findings fixed forward; the report is append-only | The report records every attack, result and residual risk, with no open material finding and the independent security pass present |
| D.VA.7 | The registry and review-record validators run as a trusted gate on every pull request in a dedicated workflow (the integrity linter keeps its existing `ci.yml` step and its tests run in the `tests` job), and a PR that touches a path of this plan's gated deliverables fails without a passing record on `main` | Code | Platform Engineering | `.github/workflows/plan-standard-validators.yml` | D.VA.6 | A | L | Reviewer (separate session from the D.VA.7 builder) | A pull request with a registry mutation fails the gate job; a clean pull request passes it; a gated PR with no record fails and passes after the record PR merges and the owner reruns the job; a PR that edits the validator or the workflow to pass itself still fails (the gate runs the `main` copy); the `tests` job runs the four validator test files and goes red when one CODEOWNERS line is deleted; a static test or grep proves the workflow has triggers `pull_request_target` and `push` on `main` only, no `workflow_dispatch`, no `paths:` filter, no `if:` beyond the event type, workflow-level `permissions: contents: read`, no `secrets.` reference, no cache action, `python3 -I` for every validator call from the `main` copy, `--base`, `--head` and `--records-ref` on every call, third-party actions pinned to full SHAs, and no `${{ github.event.* }}` inside any `run:` step except `pull_request.number`, `pull_request.head.sha`, `pull_request.base.sha` and `before`/`after` | Coded | EG.VA.7 | CI runs on a mutation branch and on the merged SHA; the review records of its own PR merged to `main` before it (never inside the reviewed commit); a dated read of branch protection for `main` showing whether the jobs `plan-standard-gate` and `plan-standard-tests` are required status checks | Revert the PR, but once the checks are required the owner first removes them from required status checks (Section 14.2) | The gate and tests jobs fail closed on each mutation and pass on `main` with a green run after merge, the dated branch protection read is recorded, and the owner authorized the `.github/` change in a message naming the branch, the exact file and the push |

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
the D.VA.7 workflow file. None exist yet.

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
`docs/evidence/plan-standard-4-validators/review-records/<D.VA.n>/L<loop>-<NN>.yaml`
(owner instruction: best practice; immutable, append-only, fail closed, least
trust in author-controlled input). The file name has no PR number, so two
evidence PRs for the same `(deliverable, loop, pass)` add the same path and git
refuses the second (`add/add` conflict, shown by the pass 4 fixture T5); a
duplicate pass cannot reach `main`.

What the chain is keyed on, and where reviewed commits live. Revision 2.2 (key:
PR number; commits via `refs/pull/*`) failed when a branch is force-pushed (H1)
and reset the pass count when a new PR was opened (H2). Options compared:

| Option | Closes H1 | Closes H2 | New process or credential | Result |
| --- | --- | --- | --- | --- |
| A. Key `(plan, code_pr)`, commits via `refs/pull/*` | No | No | None | Rejected |
| B. Key `(plan, deliverable)`; each record carries a manifest of the reviewed files; one evidence PR per pass merged before the code PR | Yes | Yes | None | **Chosen** |
| C. Reviewer or Integrator pushes protected `refs/review/*` or tags per pass | Yes | Yes | A credentialed ref-write path and a new ref namespace | Rejected: new write path |
| D. Record only a tree hash | Partly | Only with B's key | None | Rejected: cannot give fix paths |
| E. One record at the end holding the whole history | Yes | Yes | None | Rejected: history is rewritable until the one merge |

Design B (pass 4 confirmed H1 and H2 closed):

- The chain is keyed on `(plan, deliverable)`. A chain is a series of loops. A
  new loop starts only when the previous loop ended with `stop: passing` and
  that loop's reviewed changes are already on `main` (every path in its
  manifest has the same mode and blob at `--records-ref`). Otherwise the next
  record is pass N+1 of the same loop and must be `full` (N7): adding commits to
  an open PR after a passing stop never resets the count. A loop capped by
  `BLOCKED_REVIEW_CAP`, `BLOCKED_BUDGET` or `BLOCKED_OSCILLATION` continues only
  with an `owner_reason_ref` (REV-5). `code_pr` is a field, used only to fetch
  the candidate when the record is added.
- Each record holds a manifest of the reviewed candidate: `base_sha`,
  `candidate_tree`, and `files`, a map from repository path to `{mode, oid}` for
  every path changed between `base_sha` and `candidate_sha`, computed with
  rename detection off (`git diff --no-renames`) so a move counts as a delete
  plus an add. `base_sha` is `git merge-base candidate_sha <records-ref>` taken
  when the record is added (N2). A mode other than `100644` or `100755` (symlink
  `120000`, gitlink `160000`) in a gated path is an error. Fix paths between two
  passes are derived from the two manifests alone (paths whose `{mode, oid}`
  differ or that appear in only one), so a mode-only change is visible (N1) and
  no later check needs the earlier commit.
- The commit object is needed only when a record is added: the evidence PR job
  fetches the single refspec `+refs/pull/<n>/head:refs/remotes/origin/pr/<n>`
  (`<n>` is read from the added record's `code_pr:` line by a fixed pattern
  `^code_pr: [0-9]+$` and compared with the parsed field) and requires
  `candidate_sha` to exist and be that head or its ancestor, and the manifest to
  match what git computes. If the commit is gone (force-push), the record
  cannot be added: the reviewer reviews the new head. That is a failure of a new
  pass, never a permanent block. Runs on `main` and the gate use records only.
- A pass counts only when its record is merged to `main`, in its own docs-only
  evidence PR that adds exactly one new record file. The record is never inside
  the commit it reviews (OO-5: any byte change invalidates the review; no
  carve-out). The gate reads records, contract and plan blob from `main`, never
  from the PR, and never reads PR text.
- Ordering and no deadlock. The reviewer finishes pass N on head X, then opens
  the evidence PR for pass N. That PR touches only record paths, which are not
  gated, so it needs no record. When the final passing record names X and is
  merged, the owner (the account that merges; a rerun is a GitHub write) reruns
  the gate job, which passes if X is still the head and the plan blob is
  unchanged on `main`.
- Main moves after the review (P2). The gate compares `packet.blob_sha` with the
  plan blob at `--records-ref` (current `main` fetched at job time), and reads
  the contract there. If the plan was revised on `main` after the record, the
  gate fails until a new full pass names the new blob; no rebase of the code PR
  is needed or implied. A green check computed before a later plan merge is not
  recomputed by GitHub; the owner reruns the job immediately before merging
  (reviewer duty R10), and `REV-14` re-checks the gated bytes on `main`.
- A new commit or force-push to the code PR changes the head; the gate fails
  until a new passing record names the new head. If the previous candidate is
  not an ancestor of the new one (or cannot be resolved), REV-2 forces a `full`
  pass.
- Merged bytes (P4). `REV-14` runs on every push to `main`: each gated path
  changed by `before..sha` must have, at `sha`, the `{mode, oid}` listed in the
  latest passing record of its deliverable, or the push check fails and the
  repair is forward, with a new record. This covers squash, rebase and merge
  commits, because only bytes are compared. It does not review the semantic
  interaction of two separately reviewed PRs merged on a non-strict branch
  (`strict: false`, `VERIFIED` by the pass 4 read); that stays a residual risk
  (Section 15).
- A passing record also names the packet it reviewed (`packet.path`, `revision`,
  `blob_sha`) so a changed plan makes it stale (standard Section 18).
- A merged commit SHA cannot be in a record: it does not exist yet and would be
  a self-reference. The Evidence Manifest and closure record name it.
- The record is written by the reviewer who ran the pass. One account authors
  and merges here, so no tool enforces authorship; independence is
  review-enforced (reviewer duty R9).
- Order of review versus PR opening and the UNCONFIRMED acknowledgement (P9).
  Standard Section 18 says the owner acknowledges open `UNCONFIRMED` findings
  "before the PR opens" for Tier A packets, and Section 9.2 applies the same
  handling to reviews outside the Agent-Team profile. This plan opts out of that
  profile (Section 8.7), and its review starts after the code PR is open because
  the evidence job needs `refs/pull/<n>/head`. The literal pre-PR point
  therefore cannot be met. This plan's reading is: the owner's acknowledgement
  is recorded in the ledger before the final passing record is merged to `main`
  (`REV-7`); the code PR cannot merge earlier because `REV-13` needs that
  record. That is later than the standard's literal point, not "no later"; it is
  proposed as an owner-confirmed reading in Section 15 (P9) and is not assumed
  to hold until a ledger row records it.

```yaml
schema: 1
plan: VERIDEX-EXAMPLE
deliverable: D.EXAMPLE.1  # an active registry D.* entry named in the contract's gated_deliverables
loop: 1                   # starts at 1; increments only when the previous loop passed and is on main
pass: 2                   # integer, contiguous from 1 within the loop; equals NN in the file name
pass_type: delta          # full | delta
packet: {path: docs/example-plan.md, revision: "2.4", blob_sha: 40-hex}  # the plan blob reviewed
candidate_sha: 40-hex     # the exact code commit reviewed in this pass
candidate_tree: 40-hex    # tree of that commit
base_sha: 40-hex          # git merge-base candidate_sha <records-ref> when the record was added
files:                    # git diff --no-renames base_sha..candidate_sha; null for a deleted path
  scripts/example.py: {mode: "100644", oid: 40-hex}
code_pr: 123              # integer PR number; used to fetch the candidate when the record is added
tier: B                   # A | B | C; used by the charter-dependent rules only
escalated_from: null      # null | C
started_utc: 2026-10-18T19:00:00Z
reviewer: {role: tier2-reviewer, class: M, session: s-r2, independence_tier: 1, different_model_from_builder: true}
builder: {class: M, session: s-b1}
fix_paths: [scripts/example.py]   # must equal the paths whose {mode, oid} differ from the previous record's manifest (REV-2)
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
`python3 -I scripts/<name>.py --base <sha> --head <sha> --records-ref <ref>
[--contract-ref <ref>]`. `--head` is the commit under test. Every PR-side input
(plans, registries, records, the diff, file modes and blob ids) is read from git
objects with `git show <head>:<path>`, `git ls-tree` and `git diff --no-renames
-z`; the scripts take no file path arguments and never read a PR file from a
working tree. `--records-ref` is where records, the ledger and the plan blob are
read; `--contract-ref` (default: the same ref) is where the contract and its
`gated_deliverables` map are read. The validator decides whether a PR is an
evidence PR or a code PR from its diff (REV-12); there is no mode flag the author
can pick. Exit code 0 means pass; any error prints one line per error, each
citing a rule ID, and exits 1. There is no skip flag and no "no base" mode.
Local use passes `--head HEAD --base origin/main --records-ref origin/main`.

`GEN-1` (both scripts): `--base` is mandatory in every run, including local
runs; there is no default. An unresolvable base is an error. A base equal to head
while any registry, plan or record file is in scope is an error, because nothing
can be diffed (a run at `main` with no real base would otherwise pass
vacuously). Every diff in every rule is computed with rename detection off
(`git diff --no-renames --name-only -z`), so a moved file is both a removed and
an added path. File names from the diff are read with `-z` and a name that does
not match the expected pattern for its rule is an error.

Trigger-set grammar (H3). The contract (D.VA.1) holds a fenced YAML block:

```yaml
gated_plans: [VERIDEX-PLAN-STANDARD-4-VALIDATORS]   # exactly this plan (owner decision H4)
gated_deliverables:
  D.VA.1: [docs/governance/plan-4-validator-contract.md]
  D.VA.2: [scripts/lint-plan-registry.py, tests/test_lint_plan_registry.py]
  # ... one entry per gated deliverable; globs must be disjoint across deliverables
exclusions:
  - {path: .github/CODEOWNERS, reason: shared with other plans; guarded by tests/test_codeowners_validators.py}
tier_a_paths: [scripts/lint-*.py, tests/**]   # illustrative; the contract holds the full default list
owned_paths: [scripts/lint-*.py, tests/test_lint_*.py, tests/test_codeowners_validators.py]   # illustrative
```

Each value is a repository-relative path or a glob using only `*` and `**`.
Placeholders (`<`, `>`), absolute paths, `..`, backticks and prose are a
validation error. Each `gated_deliverables` key must be an `active` `D.` entry in
the registry of the `gated_plans` plan. Globs must be disjoint across
deliverables. No prose from a plan is parsed except by `REV-15` (below), whose
grammar is fixed. The contract is read at `--contract-ref` (main), never from
the PR. `.github/CODEOWNERS` is deliberately excluded: other plans edit it, so
gating it would make the gate repository-wide; its content is guarded by
`tests/test_codeowners_validators.py` (D.VA.5), whose path is gated and which runs
in the `tests` job. `tier_a_paths` is the broader default list for `REV-2` (the
`AGENTS.md` Section 14 security-controlling paths) and is not a trigger.
`owned_paths` is the list `D.VA.5` checks in CODEOWNERS.

Map completeness (P5, `REV-15`). The Repository-path cells of the Section 6 rows
of the gated deliverables use a fixed grammar: backticked repository-relative
paths separated by commas. `REV-15` requires that (a) every path in those cells,
(b) the workflow file, (c) every intra-repository module imported (by `ast`
scan) by a gated Python file, (d) every `tests/conftest.py` and `tests/**/conftest.py`
and (e) `scripts/requirements-lint.txt` (the `pyyaml` pin) match a gated glob or
an `exclusions` entry. Removing any of these from the map is a failing mutation
(EG.VA.4); EG.VA.1 checks the real map against the real cells.

Trust model of the gate (P1). The aim: no code or configuration that the gated
PR controls decides whether the gate passes.

- Workflow `.github/workflows/plan-standard-validators.yml` triggers on
  `pull_request_target` and on `push` to `main`. For `pull_request_target`,
  GitHub reads the workflow file from the base branch, so a PR cannot edit the
  gate that judges it (`DOCUMENTED`, GitHub Actions docs). The workflow has
  workflow-level `permissions: contents: read`, references no secret and uses no
  cache.
- The `plan-standard-gate` job checks out `main` (the default for this event),
  runs `python3 -I` on the `main` copy of the validators, installs the pinned
  dependencies from the `main` copy of `requirements-lint.txt`, and fetches the
  PR head only as git objects (`+refs/pull/<n>/head:refs/remotes/origin/pr/<n>`).
  It never checks out the PR head into a working tree and never executes a PR
  file. The validators read PR data only through git (`--head`).
- The workflow file, every validator, helper module, test, the contract and the
  `pyyaml` pin are gated paths (REV-15). A change to any of them needs a passing
  record at its head, and the gate that judges that change is the old `main`
  copy, so a PR cannot make its own gate pass by editing the gate.
- The `plan-standard-tests` job is a separate job in the same workflow. It does
  check out the PR head and runs `python3 -m pytest -q` on the four validator
  test files (`tests/test_lint_plan_registry.py`, `tests/test_lint_plan_integrity.py`,
  `tests/test_lint_review_records.py`, `tests/test_codeowners_validators.py`)
  with `-c` pointing at an empty trusted ini from `main` and
  `-p no:cacheprovider`. It executes PR code, so it has read-only permissions, no
  secrets and no cache, and its result feeds nothing else: it cannot change the
  gate job's status. This is the one place PR code runs under
  `pull_request_target`; its integrity is protected by gating (a PR that edits
  those tests or the job needs a record). `ASSUMED` risk accepted; the owner may
  instead require the tests only in the reviewer's record (Section 15).
- The `push` job (`plan-standard-main-check`) runs `REV-14` and the append-only
  checks with the validator taken from `github.event.before`, data from
  `github.sha`, and `--contract-ref` set to `before`; it fetches no PR refs.
- Required status checks match by context name (`DOCUMENTED`; pass 4 read of
  `checks[].context`). Job names `plan-standard-gate` and `plan-standard-tests`
  are unique across workflows, and each job runs for exactly one event, so there
  is no skipped duplicate that could satisfy the name. Setting them as required
  is an owner action after a proven green run on `main`; an agent does not change
  branch protection.
- What stays review-enforced and cannot be fixed inside this plan: the first
  merge of `D.VA.7` itself (the workflow is not live yet); GitHub settings,
  rulesets and the required-check list (owner actions); the `tests` job's result
  (PR-influenced; protected only transitively by gating); supply chain of the
  pinned `pyyaml` and of third-party actions (pinned to SHAs, no hash locking);
  semantic interaction of separately reviewed PRs merged without strict mode;
  and independent code-owner review, which branch protection does not require
  today and one account cannot give (N9).

CI inputs, fixed by `D.VA.7` and the contract:

- `pull_request_target` events: `--head` is `github.event.pull_request.head.sha`;
  `--base` is `git merge-base <main tip> <head>`; `--records-ref` and
  `--contract-ref` are `refs/remotes/origin/main` as fetched at job time, so a
  rerun after an evidence PR merges sees the new record (`ASSUMED`; `EG.VA.7`
  tests it). For an evidence PR the same job fetches
  `+refs/pull/<n>/head:refs/remotes/origin/pr/<n>` for the `code_pr` of the
  added record (`<n>` checked against `^[0-9]+$` first; one ref, not all PR
  heads). The fetches are CI steps; the scripts stay network-free.
- `push` to `main`: `--base` is `github.event.before`, `--head` is
  `github.sha`, `--records-ref` is `github.sha`, `--contract-ref` is
  `github.event.before`. A push whose `before` is the all-zero SHA, or is not an
  ancestor of `github.sha`, fails (a force-push is an error, not a skip). Only
  checks that need no old commit objects run. No PR refs are fetched.
- No PR title, body, branch name or other author-controlled string is an input.
  If a later step needs one it must reach the script only through an environment
  variable or a file written by an action, never by `${{ }}` interpolation into a
  `run:` step; the only `github.event.*` values allowed inside `run:` are
  integers and SHAs (`pull_request.number`, `.head.sha`, `.base.sha`, `before`,
  `after`).
- The checkout uses full history of `main` so base and merge-base resolve. A PR
  branched before `D.VA.1` merged needs no rebase: the contract is read from
  `main`; if the contract is absent at `--contract-ref` the gate fails closed
  (N10), which cannot happen once the workflow exists because `D.VA.7` depends
  on `D.VA.1`.
- A false reject blocks every pull request, because the gate has no path filter
  and the check is required: the owner then removes the required context
  (Section 14.2) before a fix-forward PR can merge.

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
    keys are exactly those in the Section 8.2 schema); the file name
    `L<loop>-<NN>.yaml` matches `loop` and `pass`; there is exactly one file per
    `(deliverable, loop, pass)`; within a `(plan, deliverable)` chain the loops
    are contiguous from 1 and the passes in each loop are contiguous from 1; the
    first pass of a loop is `full`; a `stop: passing` record closes its loop only once its manifest is already
    on `--records-ref`; until then a further record continues the same loop as
    a `full` pass and the count and cap carry on; a new loop starts only after a
    closed loop; `deliverable`
    is an `active` `D.` entry named in `gated_deliverables`.
11. `REV-2` Manifest-derived scope. Fix paths are computed from the previous
    and the current record's `files` maps (paths whose `{mode, oid}` differ or
    that appear in only one) and the declared `fix_paths` must equal that set. A
    mode other than `100644`/`100755` in a gated path is an error. When the
    record is added the validator also recomputes `files`, `candidate_tree` and
    `base_sha` (`git merge-base candidate_sha <records-ref>`) from git and
    requires an exact match. If the previous `candidate_sha` is not an ancestor
    of the current one, or cannot be resolved (history rewritten), this pass must
    be `full`. Pass N+1 may be `delta` only when every computed path is within
    the `scope_paths` of the findings fixed and none matches the Tier A and
    protected path list: the contract's built-in `tier_a_paths` plus any charter
    additions (a charter cannot remove entries). Otherwise pass N+1 must be
    `full`. All path sets are computed with rename detection off.
12. `REV-3` A `stop: passing` record is a `full` pass with zero material
    findings, a `verdict` of `pass` and at least one `attacks` entry. When the
    record is added, `candidate_sha` must be equal to or an ancestor of
    `refs/remotes/origin/pr/<code_pr>` (the one refspec of Section 8.3), so a
    record cannot name an unrelated commit. The gate (`REV-13`) requires
    `candidate_sha` to equal the PR head exactly, with no path exception. Two
    consecutive non-material passes end the loop only when the second is `full`.
    A record never contains its own commit.
13. `REV-4` (charter only) Cost is a non-negative number in the charter's unit;
    cumulative cost over the budget requires `stop: BLOCKED_BUDGET` on or before
    the pass that crosses it. Tier A exhaustion stops for an owner decision and
    never skips the security pass. Without a charter `cost`, if present, is only
    checked to be a non-negative number.
14. `REV-5` Caps and owner reasons. Always (Section 9 default): cap 5 passes per
    loop; a pass above the cap, and any pass after a record with
    `stop: BLOCKED_REVIEW_CAP`, `BLOCKED_BUDGET` or `BLOCKED_OSCILLATION`, needs
    an `owner_reason_ref` that resolves; the count continues in the same loop
    and a new PR number does not reset it. A reference resolves only when it
    names an `O<n>` row present in `docs/evidence/gate-ledger.md`, or an existing
    ADR path, in the tree at `--records-ref`. Only with a charter: the Tier A cap
    is at most 11, Tier B at most 5, Tier C 1; a Tier B packet's fourth and fifth
    passes, and any pass after it has spent more than 50% of budget, each carry
    `owner_reason_ref`; a Tier C record with a material finding must be followed
    by records with `tier: B` and `escalated_from: C`. A no-charter packet with
    four passes passes.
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
    `stop: passing` record is accepted. The point of the acknowledgement is the
    one in Section 8.2 (P9), pending the owner's ledger confirmation.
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
    new record file that is the next record in the chain on `--records-ref` for
    that `(plan, deliverable)` (the next pass, or pass 1 of the next loop after
    a passing record on main); a diff that mixes record files with any other file
    fails, and a file under the review-records directory whose name does not
    match `L<loop>-<NN>.yaml` is an error; every other diff is a code PR and is gated by `REV-13`. An evidence
    PR needs no record of its own: record paths are not trigger paths. Two
    evidence PRs for the same pass add the same path, so the second hits a git
    conflict and must rebase onto the first, where `REV-12` then fails it as
    not-the-next record (race test in D.VA.4).
22. `REV-13` Gate. The trigger set is the union of the globs in
    `gated_deliverables` for the single plan in `gated_plans`, read from the
    contract at `--contract-ref` (main), never from the PR. If the diff
    (rename detection off, both old and new names) touches none of them, the gate
    passes; the diff, not the author, decides. If it touches any, then for each
    touched deliverable the chain at `--records-ref` must have, as its latest
    record, a `stop: passing` record; the whole chain passes the record-only
    rules (`REV-1`, `REV-2` manifest consistency, `REV-5` to `REV-10`); its
    `candidate_sha` equals `--head`; and its `packet.blob_sha` equals the blob of
    `packet.path` at `--records-ref` (current `main`, not the merge-base), so a
    plan revised on `main` after the review makes it stale and the gate fails
    until a new full pass. No record, a record for an old head, a later open
    loop, or a stale packet fails. Plans other than `gated_plans`, including
    approved 3.x plans, are never in the trigger set.
23. `REV-14` Merged bytes, on push to `main`: for each gated path changed by
    `before..sha`, the `{mode, oid}` at `sha` equals the entry in the latest
    passing record of the deliverable owning that path (a path absent from the
    manifest is an error). Works for squash, rebase and merge commits because it
    compares bytes only. Fails on `main` and is repaired forward with a new
    record.
24. `REV-15` Gated-map completeness (Section 8.3): every path in the Repository-
    path cells of the gated deliverables, the workflow file, every module a gated
    Python file imports, every `conftest.py` under `tests/`, and
    `scripts/requirements-lint.txt` match a gated glob or an `exclusions` entry;
    gated globs are disjoint across deliverables.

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
- R8 Semantic interaction of two separately reviewed PRs that touch related
  behavior and merge on a non-strict branch (`REV-14` compares bytes only).
- R9 The record's author is the reviewer who ran the pass (one account authors
  and merges here, so authorship is not tool-enforced), and an `O<n>` or ADR
  reference actually authorizes what the record says (the validator checks only
  that it exists).
- R10 The owner reruns the gate job immediately before merging, so the green
  status reflects current `main`.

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
| The base or head SHA cannot be resolved in CI | None | `REG-6`, `REV-2`, `REV-3` or `GEN-1` fails closed | Platform Engineering | Fix the checkout depth or the event inputs; never fall back to pass | Any occurrence |
| A registry is renamed, moved or removed to dodge the append-only check | PR branch | `REG-6` fails | PR author | Restore the registry at its path | Any occurrence |
| A review record's declared `fix_paths` differ from the git diff, or `candidate_sha` is not a descendant of the previous pass | PR branch | `REV-2` fails | PR author and reviewer | Correct the record from git; reviewer reruns the pass if the scope was hidden | Any occurrence |
| A PR touches a path of a gated deliverable and no passing record on `main` names its head (no record, an old head after a new commit or force-push, a later open loop, a plan revised on `main` after the review) | PR branch | `REV-13` fails | PR author | Review the new head or packet blob, land the record in its own evidence PR, the owner reruns the job | Any occurrence |
| A PR edits the validator, a helper, the pin or the workflow so that its own gate passes | PR branch | The gate runs the `main` copy and the file is gated, so `REV-13` still demands a record; an edit to the workflow does not take effect until merged | PR author | Provide the record | Any occurrence |
| Gated bytes on `main` differ from the reviewed manifest (squash, rebase, concurrent merges) | `main` | `REV-14` fails the push run | Reviewer and owner | New record, forward fix | Any occurrence |
| The gated map misses a path (helper module, pin, conftest, workflow) | `main` if unnoticed | `REV-15` fails | Platform Engineering | Add the path to the map via a gated change | Any occurrence |
| The `tests` job is red or removed | PR branch | The required context `plan-standard-tests` never passes; editing the job is a gated change | PR author | Fix or provide the record | Any occurrence |
| Two evidence PRs add the same pass | PR branch | Same path: git conflict, then `REV-12` after rebase | Second PR author | Rebase and renumber | Any occurrence |
| A validator false reject once the checks are required | Every open PR | Every PR is blocked (no path filter) | Repository owner | The owner removes the required contexts (an owner action), the fix merges, the owner restores them | Any occurrence |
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
| Validator pass on `main` | 100% | `plan-standard-main-check`, `plan-standard-gate` and `plan-standard-tests` results on `main` | Failed required check | GitHub Actions |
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
  through a shell; the gate job executes no PR file; the one job that does
  (`plan-standard-tests`) is read-only, secret-free and cache-free.
- Audit/custody: append-only registry and records, with `REG-6` and `REV-11` as
  the integrity checks, `REV-12` as the placement check, `REV-2` as the check on
  the record's own claims and `REV-14` as the check on merged bytes.

## 12. Migration and Compatibility

- Current-to-target transition: add CODEOWNERS entries (`D.VA.5`), add the
  validators with no CI wiring (`D.VA.2` to `D.VA.4`), review them (`D.VA.6`),
  then add the CI workflow (`D.VA.7`).
- Database evolution: none.
- Mixed-version behavior: 3.x plans keep 3.x behavior; a plan opts into the
  new rules by declaring standard version 4.0.0 or later.
- API/event compatibility: none.
- Backfill and reconciliation: none. Existing plans are not migrated.
- Cutover and point of no return: none; each pull request reverts cleanly.

## 13. Exit Gates

| ID | Assertion | D/invariant | Maturity transition | Method/command | Proof class | Pass threshold | Evidence | Validity/revalidation triggers | Result |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| EG.VA.1 | Every deterministic 4.0.0 rule in Sections 6, 9, 11, 14 and 18 maps to one contract rule ID, and every non-deterministic one is a listed reviewer duty | D.VA.1 | Specified | Static review of the contract against the standard text and Section 8.4 of this plan | static | All rules mapped; zero unmapped rules; includes the oscillation stop, the Tier A cap of 11, Tier C escalation, the materiality demonstration and Verifier independence; the real `gated_deliverables` map covers every Repository-path cell of D.VA.1 to D.VA.5 and D.VA.7, the workflow file, helper modules, conftest files and the `pyyaml` pin (`REV-15` on the real contract) | `docs/governance/plan-4-validator-contract.md` | Standard text change; contract change | `PENDING` |
| EG.VA.2 | The registry validator accepts a clean registry, including this plan's own, and rejects a mutation of each registry rule | D.VA.2 | Coded | `python3 -m pytest -q tests/test_lint_plan_registry.py` and a run of the validator over this plan's registry | unit | Baseline passes; one failing mutation per rule ID `GEN-1` and `REG-1` to `REG-8`, each citing its rule ID; this plan's registry passes unchanged; the OO-2 ledger row is on `main` | Pytest output at the merged SHA, ledger row reference | Validator or contract change | `PENDING` |
| EG.VA.3 | The integrity linter checks scoped plans, passes this plan, and leaves every 3.x result byte-identical (checked once) | D.VA.3 | Coded | Existing tests unchanged; linter run over every plan in `docs/` before and after, once, with the old script taken from the base commit | integration | Zero test edits to existing cases; zero output differences for 3.x plans; the scoped fixture is no longer skipped; this plan passes; the OO-2 ledger row is on `main` | Pytest output and the before-and-after diff, ledger row reference | Linter change | `PENDING` |
| EG.VA.4 | The review-record validator accepts a clean loop and rejects a mutation of each review rule, including the PR gate | D.VA.4 | Coded | `python3 -m pytest -q tests/test_lint_review_records.py` | unit | Baseline passes (including a no-charter Tier B packet with four passes); one failing mutation per rule ID `GEN-1` and `REV-1` to `REV-15`, each citing its rule ID; a PR on a gated path with no record fails and with a matching merged record passes; the force-push, abandoned-PR, rename, mode-only, plan-revised-on-main, two-evidence-PRs and merged-bytes fixtures behave as Sections 8.2 and 8.4 state; removing any path from the gated map fails `REV-15`; the OO-2 ledger row is on `main` | Pytest output at the merged SHA, ledger row reference | Validator or contract change | `PENDING` |
| EG.VA.5 | Every validator, test, registry and review-record path in the contract has a code owner; the branch protection setting is read and the plan's review claim matches it; the owner authorized the `.github/` change | D.VA.5 | Coded | `python3 -m pytest -q tests/test_codeowners_validators.py`; `gh api repos/{owner}/{repo}/codeowners/errors`; `gh api repos/{owner}/{repo}/branches/main/protection`; delete-one-line mutation | integration | Test passes; mutation fails; API reports zero errors; the dated protection output is captured. Independent code-owner review is claimed only if that output shows required code-owner review and at least one required approval; otherwise the result records "ownership metadata only". Authorization reference recorded; the OO-2 ledger row is on `main` | Pytest output, both API outputs, owner authorization reference, ledger row reference | CODEOWNERS, contract or branch protection change | `PENDING` |
| EG.VA.6 | An independent reviewer and an independent security reviewer attacked D.VA.2 to D.VA.4 and the contract, and no material finding is open | D.VA.6 | None | Review record per Section 9 of the standard | static | Every attack, result and residual risk recorded; zero open material findings | `docs/evidence/plan-standard-4-validators/review-va1-<UTC date>.md` | Any validator change after the review | `PENDING` |
| EG.VA.7 | The workflow fails closed on each mutation, rejects a gated PR with no matching record, cannot be disabled by the PR it judges, passes on `main`, runs on every PR without a path filter, runs the new tests, never passes a skip option, never interpolates PR text into a shell, and the owner's authorization for the `.github/` change is recorded | D.VA.7 | Coded | CI runs on a mutation branch and on the merged SHA; a gated PR run red, then green after its record PR merges and the owner reruns the job; a PR that edits `scripts/lint-review-records.py` to `raise SystemExit(0)` and a PR that edits the workflow to drop the gate each still go red; deleting one CODEOWNERS line turns `plan-standard-tests` red; grep of the workflow for: triggers exactly `pull_request_target` and `push` on `main`, no `workflow_dispatch`, no `paths:`, no `if:` beyond the event type, workflow-level `permissions: contents: read`, no `secrets.`, no cache action, `python3 -I` and the `main` copy for the validators, `--base`, `--head`, `--records-ref` on every validator call, `uses:` pinned to full SHAs, no PR checkout in the gate job, and no `github.event.*` inside `run:` except the integer and SHA allow-list; dated `gh api repos/{owner}/{repo}/branches/main/protection` read of `required_status_checks` | integration | Red on each mutation and on the unrecorded gated PR, green on `main` and after the record, every grep assertion holds, and the dated read lists `plan-standard-gate` and `plan-standard-tests` as required. Until read, whether they are required is `UNKNOWN`; setting them is an owner action after a proven green run on `main`, not an agent action. If they are not required, the O79 exception cannot be treated as ended by the `D.VA.7` merge alone | CI run links, the dated API output and the owner authorization reference | Workflow change or branch protection change | `PENDING` |

## 14. Rollback

### 14.1 Triggers and Authority

A false reject on `main`, an escaped invalid input, a missing code owner, or a
changed 3.x result. The repository owner authorizes the revert.

### 14.2 Application and GitOps Reversal

Revert the offending pull request. `D.VA.7` is reverted together with the
validator it wires (records already merged to `main` stay; they are append-only).
Once `plan-standard-gate` and `plan-standard-tests` are required status checks,
a plain revert cannot merge: the revert deletes the workflow, the required
contexts never report, and `enforce_admins: true` (`VERIFIED`, pass 4 read)
stops the owner from overriding. Order for a `D.VA.7` rollback, all owner
actions: (1) if the O79 exception has ended, the owner merges a new ledger
exception row first, because the revert leaves an `ACTIVE` standard with no
enforcement; (2) the owner removes the two contexts from the required status
checks of `main`; (3) the revert PR merges; (4) the owner records in the closure
record whether the protection change is kept or restored. The same order,
steps 2 and 4 only, applies to a fix-forward when a false reject blocks every
PR. An agent changes none of these settings. Other deliverables: `D.VA.2` to `D.VA.4` alone have no CI effect. A revert of
`D.VA.5` removes only CODEOWNERS lines and its test.

### 14.3 Database and Data Handling

None. A registry entry or review record merged by mistake is corrected by a new
entry or record (append-only); the history keeps the original.

### 14.4 Event, Workflow, and Object Handling

None. CI runs in flight finish on the old workflow.

### 14.5 Rollback Verification

After a revert, `python3 -m pytest -q tests` and the remaining validators pass
on the reverted tree, and a dated read of branch protection shows which required
contexts remain. A rollback of `D.VA.3` also repeats the `EG.VA.3`
before-and-after run with zero 3.x differences.

## 15. Residual Risks and Deferred Work

| Risk/work | Severity | Temporary control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |
| OO-1 (owner-in-progress, not closed) The standard's Status text says `PENDING ACTIVATION` but O79 says `ACTIVE`. Owner decision (owner message, session 2026-10-19): the owner is opening and merging a docs PR that sets Status to `ACTIVE` per O79 (in force since `3a75f034`) | High | This plan follows O79; no edit to the standard, ledger or `AGENTS.md` here. Closed only when that PR merges and a read of `main` shows it | Repository owner | The owner's PR merge | Owner action |
| OO-2 (decided) O79's exception ends only when `D.VA.7` is merged with a green run on `main`; the intermediate validators do not end it. Expiry 2026-12-11 confirmed by the owner (owner message, session 2026-10-19). Hard checkpoint 2026-11-20: if behind, add a new ledger row to extend. Owner decision M6: a ledger PR adding this row is a merge precondition for `D.VA.2` to `D.VA.5`. The proposed row text is P8 below | Medium | Relayed through the reviewer session, so `DOCUMENTED`; binds only through a ledger row, which the owner adds before the first validator PR merges. Not edited here | Repository owner | Before `D.VA.2` to `D.VA.5` merge; 2026-11-20 checkpoint; 2026-12-11 expiry | VA-1 |
| P8 (owner decision, proposed) After `D.VA.7`, Section 11 is still unmet for the Section 9, 14 and 18 review-loop rules of every other 4.x packet, because the gate is narrowed (OO-7). The plan does not claim Section 11 is satisfied | Medium | Proposed ledger text below; until the owner merges a row, the exception's scope for those rules is undecided | Repository owner | Before `D.VA.2` merges | Owner decision |
| P9 (owner decision, proposed) The `UNCONFIRMED` Tier A acknowledgement point of Sections 9.2 and 18 cannot be "before the PR opens" in this plan's flow | Medium | Proposed ledger text below; `REV-7` requires the acknowledgement before the final passing record merges | Repository owner | Before the first gated PR is reviewed | Owner decision |
| OO-7 (decided, owner message, session 2026-10-19; `DOCUMENTED`) The review-record gate is narrowed to this plan's own validators; it is not a repository-wide procedure. Any extension is a deliberate standard change (4.1.0) with `docs/build-workflow.md` updated | Medium | `gated_plans` lists exactly this plan; other plans, including approved 3.x plans, are outside the trigger set | Repository owner | Closed by this revision | VA-1 |
| OO-3 (decided: not authorized now) The CODEOWNERS change in `D.VA.5` is a `.github/` edit. Authorized later only by the owner's own typed message naming the branch, the exact file under `.github/` and the push (`AGENTS.md` Sections 12 and 16) | High | `D.VA.5` is its own pull request and waits for that message; nothing under `.github/` is edited by this plan revision | Repository owner | At `D.VA.5` | VA-1 |
| OO-4 (decided: not authorized now) `D.VA.7` is a `.github/` edit. Authorized later only by the owner's own typed message naming the branch, the exact file under `.github/` and the push | Medium | `D.VA.7` is its own pull request and waits for that message | Repository owner | At `D.VA.7` | VA-1 |
| OO-5 (decided: no carve-out) Standard Section 18 stands: any byte change invalidates the review. `REV-3` has no path exception; a record is never inside the reviewed commit and counts only once merged to `main` in its own evidence PR before the code PR merges (Section 8.2). Any future exemption is a deliberate standard change (4.1.0), not a plan detail | Medium | `REV-3`, `REV-12`, `REV-13` and `REV-14` enforce exact-head matching, placement, the gate and merged bytes | Repository owner | Closed by this revision | VA-1 |
| OO-6 (resolved in revision 2.2) A code PR with no record was not checked, so the review loop was opt-in | Medium | Folded into `D.VA.7` and `REV-13`: a PR touching a path of a gated deliverable fails without a matching passing record on `main`, so it cannot slip past the exception end. `scripts/lint-pr-governance.py` is not touched | Platform Engineering | `D.VA.7` merged | VA-1 |
| Branch protection and code-owner enforcement: the pass 4 read of 2026-10-19 shows `require_code_owner_reviews: false`, 0 approvals, `strict: false`, `enforce_admins: true`, no plan-validator context required (`VERIFIED` by that reader). So CODEOWNERS is ownership metadata, not independent review, and standard Section 11's "independent ownership review" MUST is unmet and cannot be met usefully by one account (`ASSUMED`, GitHub does not let an author approve their own PR, `DOCUMENTED`) (N9). The two new checks must also be made required, by the owner, after a proven green run on `main` (M4) | Medium | EG.VA.5 and EG.VA.7 each take a dated read of branch protection; the plan claims independent review or enforcement only if the output shows it. Changing branch protection is an owner action | Repository owner | Before `D.VA.5` and at `D.VA.7` | VA-1 |
| Two separately reviewed PRs for related behavior can merge on a non-strict branch with a combination nobody reviewed; `REV-14` checks bytes only | Low | Reviewer duty R8; fix forward | Reviewer | First real use | Deferred |
| The `plan-standard-tests` job executes PR code under `pull_request_target` (read-only, no secrets, no cache, separate job) | Low | Gating of the test files and the workflow; owner may instead drop the job and rely on the reviewer's recorded test run | Repository owner | `D.VA.7` | VA-1 |
| Gating `scripts/requirements-lint.txt` means any pin change there needs a review loop under this plan | Low | Stated in `REV-15`; owner confirms | Repository owner | First pin change | Deferred |
| One small evidence PR per review pass adds merge overhead; the gate depends on the check being rerun after the record merges (`ASSUMED`) | Low | Schedule assumes the overhead; `EG.VA.7` tests the rerun | Platform Engineering | `D.VA.7` | VA-1 |
| A reference (`O<n>` or ADR) is checked for existence, not for meaning | Low | Reviewer duty R9 | Reviewer | First real use | Deferred |
| Reviewer freshness, "different model" and session truthfulness cannot be proved by a script | Medium | Reviewer duties R1 to R9 (Section 8.4); fields are checked for presence and consistency | Repository owner | Until a verifiable identity source exists | Deferred |
| Later maintenance of a gated validator file needs a new review loop (a new `loop` in its chain) under this plan's deliverable | Low | Stated in Section 8.2; the owner may instead scope maintenance differently by a later plan | Repository owner | First maintenance change | Deferred |
| Until `D.VA.2` to `D.VA.4` are required in CI, this plan's registry, ID consistency and review loop (records on `main`) are review-enforced; `lint-plan-integrity.py` does not check this plan | Medium | Hand check by the plan reviewer; the first records for D.VA.2 to D.VA.4 are produced before the gate exists and follow the same format by hand; `EG.VA.2` and `EG.VA.3` re-prove it by code | Platform Engineering | `D.VA.7` merged or 2026-12-11 | VA-1 |
| Within one unmerged PR a review record can be edited before its first merge (`REV-11` checks only against the base, in an evidence PR) | Low | Reviewer duty R6; `REV-2` still recomputes scope from git | Platform Engineering | First real use | Deferred |
| Existing 3.x plans are not registry-backed | Low | Historical plans stay as they are; the new rules apply from the next plan that declares 4.0.0 | Platform Engineering | Next plan revision | Deferred |
| Review-record format may need amending once used on a real packet | Low | Schema version field; changes add a schema number | Platform Engineering | First real use | Deferred |

Proposed ledger text. These are proposals; the planner does not edit the ledger.
They bind only if the owner merges a ledger row through a pull request
(`AGENTS.md`, Governing Decisions).

**P8, proposed wording for the OO-2 row.** "Scoped exception to the sentence of
standard Section 11 that requires validator enforcement before `ACTIVE`,
continuing the exception recorded in O79 for Sections 6, 9, 11, 14 and 18, as
follows. (1) The O79 exception ends only when D.VA.7 of
VERIDEX-PLAN-STANDARD-4-VALIDATORS is merged and its workflow has a green run on
`main`; merging any earlier validator pull request does not end it. Expiry
2026-12-11 (confirmed by the owner); checkpoint 2026-11-20: if the OO-2 row,
D.VA.1 and D.VA.5 are not merged and each of D.VA.2 to D.VA.4 has no pass 1
record on `main`, a new row extends the exception. (2) After D.VA.7, the Section 6
identifier rules and the plan structure rules are machine-enforced for every plan
declaring standard 4.0.0 or later. The Section 9, 14 and 18 review-record rules
are machine-enforced only for the gated chain of that plan's own validators and
stay review-enforced for every other 4.x packet; for those rules the Section 11
exception continues, affected Exit Gates: none, builder-proposed expiry
2027-01-31 or the merge of a deliberate standard change 4.1.0 that extends the
record format repository-wide and updates `docs/build-workflow.md`, whichever is
earlier. (3) Not decided here: that 4.1.0 change, any branch protection change,
making the new checks required. Rollback: supersede this row."

**P9, proposed owner-confirmed reading.** "For VERIDEX-PLAN-STANDARD-4-VALIDATORS,
which does not adopt the Agent-Team profile (standard Section 14), the owner's
acknowledgement of each open `UNCONFIRMED` finding that Sections 9.2 and 18
require for a Tier A packet is recorded in the ledger before the final passing
review record for that deliverable is merged to `main`. The literal 'before the PR
opens' point belongs to the Agent-Team pre-PR Candidate Review Gate and cannot
apply, because the review of a code pull request starts after the PR is open (the
evidence job needs `refs/pull/<n>/head`). The code PR cannot merge before that
point, because the gate requires the passing record on `main`. Scope: this plan
only. Rollback: supersede this row."

## 16. Evidence Manifest

| Evidence | D/EG | Plan revision | Proof class | Tested commit | Image digest | Target identity | UTC window | Captured by | Commands | SHA-256/immutable ID | Retention | Result | Limitations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| None yet | D.VA.1 to D.VA.7, EG.VA.1 to EG.VA.7 | 2.4 | static | Not yet verified | N/A | Not applicable | Not yet | Not yet | Not yet | Not yet | Repository history | `PARTIAL` | Plan only; no build has started |

### Closure Readiness and Verdict Reference

- Mandatory Exit Gates: all `PENDING`
- Required capability maturity: not met
- Rollback viability: not yet tested
- Residual-risk authorization: not yet requested
- Evidence Manifest: incomplete
- Readiness: `OPEN`
- Closure record: Not yet created
- Closure verdict/UTC/approver: Not yet
