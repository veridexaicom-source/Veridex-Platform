# Plan Standard 4.0.0 Validator Alignment Plan

## Document Control

| Field | Value |
| --- | --- |
| Status | `DRAFT` |
| Plan ID | `VERIDEX-PLAN-STANDARD-4-VALIDATORS` |
| Plan revision | `2.1` |
| Standard version | `VERIDEX-PLAN-STANDARD` `4.0.0` (`ACTIVE` per gate-ledger row O79; the standard's own Status text still reads `PENDING ACTIVATION`, an open owner item in Section 15) |
| Owner | Platform Engineering |
| Approver | `Pending` (adversarial Tier 2 plan review, then the repository owner) |
| Created | 2026-10-18 |
| Last revised | 2026-10-19 |
| Target | GitHub repository `veridexaicom-source/Veridex-Platform` (repository files and CI only; no cluster target) |
| Governing decisions | Root `AGENTS.md`; `docs/plan-and-phase-standard.md` Sections 6, 9, 11, 14, 18 and 13.1; gate-ledger row O79 (4.0.0 `ACTIVE`, with the scoped Section 11 exception this plan closes); O47 as cited by O79 |
| Parent plan/register | None. This plan is the validator alignment that O79 defers to a separate pull request. |
| ID registry | `docs/governance/plan-standard-4-validator-alignment-plan-id-registry.yaml` (scope `VA`) |
| Supersedes | Plan revisions 1 (PR #679 head `23bb7be9`) and 2 (local commit `aebd0004`) of this plan; neither was merged or `Specified`. Review of revision 1: `docs/evidence/plan-standard-4-validators/plan-review-va1-pass1-2026-10-19.md` |

Planner role: planning agent. This plan is a proposal. It is not `Specified`
until the adversarial Tier 2 plan review in `AGENTS.md` (Agent Roles) closes
every finding or reaches the review cap, and the owner approves it. Nothing in
it authorizes a build step, a `.github/` change, or a merge.

Revision 2.1 applies the owner decisions OO-1 to OO-5 (owner message, session
2026-10-19, relayed by the reviewer session; `DOCUMENTED`, see Section 2). The
main change is OO-5: review records never sit inside the commit they review
(Sections 8.2 to 8.4). No identifier changed; the registry is unchanged.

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
once a ledger row records it (Section 15). Planner estimates,
all `ASSUMED`: plan review closed and owner approval by 2026-10-30; `D.VA.1`
and `D.VA.5` merged by 2026-11-06; `D.VA.2` to `D.VA.4` merged by 2026-11-24;
`D.VA.6` closed by 2026-12-01; `D.VA.7` merged by 2026-12-04, leaving a week of
slack. Hard checkpoint 2026-11-20 (owner decision): if the work is behind
then, the planner proposes a new ledger row that extends the expiry, rather
than letting it lapse. No review loop is shortened to meet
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
- CI job "Fast validations" runs the Python linters on pull requests —
  `DOCUMENTED` by the agent-lessons plan; `D.VA.7` re-reads
  `.github/workflows/ci.yml` before editing it.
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
| VA-P3 Review-record validation | GitHub Actions | Every code pull request with a review-record block in its description, and every evidence pull request or push to `main` that adds or changes a review record | Review records (from the PR description or the evidence tree), git history of candidate SHAs, the code PR head | Pass or fail of the review-record validator | PR author | `NEW` |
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
   has a named code owner.

## 6. Deliverables

| ID | Outcome | Type | Owner | Repository path | Depends on | Risk tier | Model class | Gate-test owner | Tests | Maturity transition | Exit Gate | Evidence | Rollback | Closure condition |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| D.VA.1 | The registry and review-record formats and every checked rule are defined in one contract | Contract | Platform Engineering | `docs/governance/plan-4-validator-contract.md` | None | A | L | Reviewer (separate session from the D.VA.1 author) | Static review that every rule in Section 8.4 appears once, with a rule ID, in the contract | Specified | EG.VA.1 | Contract at merged SHA; `static` | Revert the PR | Each deterministic rule in standard Sections 6, 9, 11, 14 and 18 maps to one contract rule ID, each non-deterministic one is a reviewer duty, and the contract lists the governed paths used by `D.VA.5` |
| D.VA.2 | CI rejects a registry or plan that breaks the Section 6 identifier rules | Code + test | Platform Engineering | `scripts/lint-plan-registry.py`, `tests/test_lint_plan_registry.py` | D.VA.1, D.VA.5 | A | L | Reviewer (separate session from the D.VA.2 builder) | Baseline pass plus one failing mutation per rule ID `REG-1` to `REG-8`, including rename, move and removal of a base registry and a brand-new registry | Coded | EG.VA.2 | Pytest output and CI run at merged SHA; `unit` | Revert the PR | Every `REG` rule has a failing mutation test, the clean baseline passes from a clean checkout, and the validator accepts this plan's own registry unchanged |
| D.VA.3 | The plan integrity linter checks scoped plans as strictly as 3.x plans and leaves 3.x results unchanged | Code + test | Platform Engineering | `scripts/lint-plan-integrity.py`, `tests/test_lint_plan_integrity.py` | D.VA.1, D.VA.5 | A | L | Reviewer (separate session from the D.VA.3 builder) | Existing tests unchanged and passing; scoped-plan copies of one 3.x fixture must give the same errors as the original for every existing mutation test; a scoped plan with rows but no phase heading fails | Coded | EG.VA.3 | Pytest output; one-time before-and-after output of the linter over every plan in `docs/`; `unit` and `integration` | Revert the PR | Every existing test passes unmodified, the one-time before-and-after run is byte-identical for 3.x plans, a scoped plan is no longer skipped, and this plan passes the linter |
| D.VA.4 | CI rejects a review record that breaks the Section 9.1, 9.2, 14 and 18 rules | Code + test | Platform Engineering | `scripts/lint-review-records.py`, `tests/test_lint_review_records.py` | D.VA.1, D.VA.5 | A | L | Reviewer (separate session from the D.VA.4 builder) | Baseline pass plus one failing mutation per rule ID `REV-1` to `REV-12`, run against a temporary git repository fixture so candidate-SHA rules use real commits | Coded | EG.VA.4 | Pytest output and CI run at merged SHA; review records of its own code PR in the PR description, archived by an evidence PR; `unit` | Revert the PR | Every `REV` rule has a failing mutation test and the clean baseline passes from a clean checkout |
| D.VA.5 | Every validator, test, registry and review-record path has a code owner | Config + test | Platform Engineering | `.github/CODEOWNERS`, `tests/test_codeowners_validators.py` | D.VA.1 | A | L | Reviewer (separate session from the D.VA.5 builder) | The test reads the governed-path list from the contract and asserts a literal CODEOWNERS line for each; removing any one line makes it fail | Coded | EG.VA.5 | Pytest output at merged SHA; GitHub `codeowners/errors` API result; `unit` and `integration` | Revert the PR | Every governed path has a CODEOWNERS entry, the API reports no CODEOWNERS errors, the owner authorized the `.github/` change in a message naming the branch, the exact file and the push, and the PR is separate from D.VA.7 |
| D.VA.6 | The validators and contract are attacked by a reviewer and a security reviewer, and hold | Review record | Reviewer | `docs/evidence/plan-standard-4-validators/review-va1-<UTC date>.md` | D.VA.2, D.VA.3, D.VA.4 | A | L | Security Reviewer | Attempts: edit a merged registry entry through a rename, alias spoofing, scope case tricks, YAML anchors and tags, path traversal in the registry path, oversized input, a cost field that is negative or not a number, duplicate keys, a Delta Review whose declared `fix_paths` differ from the git diff, a `candidate_sha` that is missing, unrelated or out of order, a brand-new registry that hides a removed one | None (evidence for EG.VA.2 to EG.VA.4; a review record advances no maturity state) | EG.VA.6 | Review report with findings, fixes and attacks; `static` and `unit` | Findings fixed forward; the report is append-only | The report records every attack, result and residual risk, with no open material finding and the independent security pass present |
| D.VA.7 | The three validators run on every pull request | Code | Platform Engineering | `.github/workflows/ci.yml` | D.VA.6 | A | L | Reviewer (separate session from the D.VA.7 builder) | A pull request with a registry mutation fails the new step; a clean pull request passes it; the step is read-only; a static test or grep proves the workflow never passes a skip option and gives the validators a full-depth checkout | Coded | EG.VA.7 | CI runs on a mutation branch and on the merged SHA; review records in the PR description, archived by a later evidence PR (never in the reviewed commit); `integration` | Revert the PR; the step removal is part of the same revert | The step fails closed on each mutation and passes on `main` with a green run on `main` after merge, and the owner authorized the `.github/` change in a message naming the branch, the exact file and the push |

Tier and class notes. All seven are Tier A: validators, tests, CODEOWNERS and
CI are security-controlling paths (`AGENTS.md` Section 14, governance
validators with their pins, CODEOWNERS and branch-protection settings), and the
standard's Section 19 assigns security work Class L. `D.VA.6` is a review
record, so it has no maturity transition. Roles are the `AGENTS.md` roles
(Builder, Reviewer, Security Reviewer); this plan does not use the Agent-Team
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
  has independent code-owner review.
- **Owner:** Platform Engineering owns the scripts and the contract; the
  repository owner approves the plan and any `.github/` change.
- **Version gate.** A plan or record is checked under the 4.0.0 rules only when
  its Document control declares `VERIDEX-PLAN-STANDARD` version 4.0.0 or later.
  Every other plan keeps the 3.x behavior (Invariant 3).
- **Order of merges.** `D.VA.5` merges before `D.VA.2` to `D.VA.4`, so the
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

Review record, one per review pass, written by the reviewer who ran the pass,
not by the Builder. Under OO-5 a record never sits inside the commit it
reviews (any byte change invalidates the review, standard Section 18). It
lives in exactly two places, and never in the code pull request's tree:

- **Code PR gate.** The code PR description holds a fenced block
  ` ```review-records ` with one YAML document per pass, in pass order, for the
  whole loop so far. Editing the description does not change the PR head SHA.
  CI writes the block from the event payload to a temporary file (no network)
  and runs the validator in `pr` mode.
- **Archive.** After the code PR merges, an evidence PR (docs-only) adds the
  same documents as `docs/evidence/<plan-stem>/review-records/<NN>.yaml`. The
  validator runs in `evidence` mode. For the D.VA.2 to D.VA.4 and D.VA.7 code
  PRs, this is where the retained evidence for the Exit Gates lives.

A record never holds its own commit SHA, so no record needs a self-reference.

```yaml
schema: 1
plan: VERIDEX-EXAMPLE
tier: B                   # A | B | C; may change only by escalation (REV-5)
escalated_from: null      # null | C
pass: 2                   # integer, contiguous from 1; equals the file number NN
pass_type: delta          # full | delta
candidate_sha: 40-hex     # the exact code commit reviewed in this pass (never the commit holding the record)
code_pr: 123              # integer PR number of the code PR; used in evidence mode (REV-3)
started_utc: 2026-10-18T19:00:00Z
reviewer: {role: tier2-reviewer, class: M, session: s-r2, different_model_from_builder: true}
builder: {class: M, session: s-b1}
fix_paths: [scripts/example.py]   # must equal the git diff from the previous pass (REV-2)
delta_scope: [scripts/example.py, tests/test_example.py]
cost: {unit: usd, amount: 1.25}
owner_reason_ref: null    # ledger row or ADR; required by REV-5
findings:
  - id: F1
    path: scripts/example.py
    scope_paths: [scripts/example.py]   # fixed by the reviewer when the finding is raised
    recurs_of: null                     # null | an earlier finding id (REV-9)
    class: material       # material | non_material | unconfirmed
    area: other           # security | authorization | tenant_isolation | secret_custody | data_loss | other
    demonstration_ref: scripts/example.py::test_f1   # required when class is material
    verifier_attempts:
      - {method: reproduce, result: confirmed, session: s-v1, utc: 2026-10-18T19:10:00Z}
    residual_risk_ref: null   # plan Section 15 row; required when class is unconfirmed
    owner_ack_ref: null       # ledger row; required by REV-7
stop: null                # null | passing | BLOCKED_REVIEW_CAP | BLOCKED_BUDGET | BLOCKED_OSCILLATION | BLOCKED_FINDINGS
```

Which packets these rules cover. The Agent-Team profile is optional (standard
Section 14). A packet opts in by giving Section 8.7 a `loop_charter:` block
(`tier`, `review_cap`, `budget: {unit, amount}`, `tier_a_paths`,
`protected_paths`). The registry rules and the structural review-record rules
(`REV-1` to `REV-3`, `REV-6`, `REV-7`, `REV-9` to `REV-12`) apply to every
review-record file whether or not a charter exists. The charter-dependent parts
(`REV-4` budget, the Tier A and Tier C caps in `REV-5`, and the path lists used
by `REV-2`) apply only when the plan has a `loop_charter:` block. Without one,
the cap is the Section 9 default of five review passes, no budget is checked
and `REV-2` uses an empty path list. A plan with no review records is not
checked by `lint-review-records.py` at all. This plan opts out (Section 8.7).

### 8.3 API and Event Contracts

Command line, each script: `python3 scripts/<name>.py --base <sha> <paths...>`;
`lint-review-records.py` also takes `--mode pr|evidence` (CI chooses it from the
event, never to skip a check) and, in `pr` mode, `--pr-head <sha>` and
`--records <file>`. Exit code 0 means pass; any error prints one line per
error, each citing a rule ID, and exits 1. There is no skip flag and no
"no base" mode. When `--base` is absent the script computes the merge-base of
`origin/main` and `HEAD`; if it cannot, it fails. `--pr-head` is required in `pr`
mode.

CI inputs, fixed by `D.VA.7` and the contract:

- Pull request events: `--base` is the merge-base of the pull request's base
  ref and its head (`git merge-base`). For a code PR whose description holds a
  `review-records` block, CI runs `--mode pr --pr-head
  github.event.pull_request.head.sha --records <file>`. For a PR that adds
  records under the evidence directory, CI runs `--mode evidence`; it also
  fetches `+refs/pull/*/head:refs/remotes/origin/pr/*` (a CI fetch step, so the
  script stays network-free).
- Push events to `main`: `--base` is `github.event.before`; `--mode evidence`
  applies to records on `main`. A push whose `before` is the all-zero SHA, or is not an
  ancestor of `github.sha`, fails (a force-push is an error, not a skip).
- The checkout uses full history so both SHAs resolve; a SHA that does not
  resolve fails the step.

The contract (`D.VA.1`) fixes the rule IDs (`REG-n`, `INT-n`, `REV-n`) so tests
and error lines cite them.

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
   named `<plan-stem>-id-registry.yaml`, resolves inside the repository without
   a symlink leaving it, and exists.
2. `REG-2` The registry parses (size cap 2000 entries); keys are known; no
   duplicate keys, anchors or merge keys; scope slugs are uppercase
   `[A-Z][A-Z0-9]{1,15}`; every entry's scope is in `scopes`.
3. `REG-3` Identifiers are `D.<SCOPE>.<n>` or `EG.<SCOPE>.<n>` with a positive
   integer, unique across the registry, and never reused after withdrawal.
4. `REG-4` Within a scope and kind, numbers are contiguous from 1 except for
   `withdrawn` entries.
5. `REG-5` Every `D`/`EG` row and every identifier cited in the plan is an
   `active` registry entry; a cited `withdrawn` identifier is an error.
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
10. `REV-1` Record parses (64 KiB cap, safe loader, known keys only); pass
    numbers are contiguous from 1 and equal the file number; the first pass is
    `full`.
11. `REV-2` Git-derived scope. The validator checks `candidate_sha` exists
    (`git cat-file -e`) and, for pass N>1, is a strict descendant of pass N-1's
    `candidate_sha` (`git merge-base --is-ancestor`). It computes the fix paths
    itself as `git diff --name-only <previous candidate_sha> <candidate_sha>`,
    over all paths (records never sit in the code PR), and requires the declared
    `fix_paths` to equal that set. Pass N+1 may be `delta` only when every
    computed path is within the `scope_paths` of the findings fixed, none is in
    the charter's `tier_a_paths` or `protected_paths`. Otherwise pass N+1 must be `full`.
12. `REV-3` A `stop: passing` record is a `full` pass with zero material
    findings whose `candidate_sha` equals the code PR head exactly, with no
    path-based exception. In `pr` mode that head is the `--pr-head` supplied by
    CI. In `evidence` mode the validator resolves `refs/remotes/origin/pr/<code_pr>`
    (fetched by CI) and requires `candidate_sha` to equal its SHA; an
    unresolvable ref fails. Two consecutive non-material passes end the loop only
    when the second is `full`. A record never contains its own commit, and no
    charter SHA is used.
13. `REV-4` Cost is a non-negative number in the charter's unit; cumulative cost
    over the budget requires `stop: BLOCKED_BUDGET` on or before the pass that
    crosses it. Tier A exhaustion stops for an owner decision and never skips
    the security pass.
14. `REV-5` Caps and owner reasons. Default cap 5; with a charter, Tier A cap is
    at most 11, Tier B at most 5, Tier C 1. A pass above the cap is an error
    unless the prior pass has `stop: BLOCKED_REVIEW_CAP`. A Tier B packet's
    fourth and fifth passes, and any pass after it has spent more than 50% of
    budget, each carry `owner_reason_ref`. A Tier C record with a material
    finding must be followed by records with `tier: B` and `escalated_from: C`.
15. `REV-6` Each finding has at least one Verifier attempt with method, result,
    session and UTC time; a finding with `area` in the security set needs two
    attempts with different methods; `class: material` needs one attempt with
    result `confirmed` and a non-empty `demonstration_ref`; `class: unconfirmed`
    is valid only when no attempt confirmed it.
16. `REV-7` An `unconfirmed` finding needs a `residual_risk_ref` that resolves to
    a Section 15 row of the plan, and needs `owner_ack_ref` when the tier is A
    or the area is in the security set, before a `stop: passing` record is
    accepted.
17. `REV-8` Delta Routing: a Tier A packet's reviewer class is L on every pass; a
    Tier B packet's first and last passes are class L; a class M reviewer is
    allowed only on `delta` passes and is not lower than the Builder's class
    (`builder.class`); the pass after a confirmed material defect found by a
    class M delta reviewer is class L.
18. `REV-9` `BLOCKED_OSCILLATION`: `recurs_of` links must resolve to earlier
    findings; when a finding chain appears in a third pass (it returned after
    two fixes), that pass must carry `stop: BLOCKED_OSCILLATION`.
19. `REV-10` Verifier independence: no attempt's `session` equals the Builder's
    or the reviewer's session on that pass; the two attempts of a security
    finding use different sessions unless the attempt records
    `no_second_verifier: true`, which is accepted only for tier B or C.
20. `REV-11` Record immutability: a review record that exists at the base is
    byte-identical at the head and is not renamed, moved or removed (same base
    rules as `REG-6`). A record drafted and amended inside one unmerged pull
    request is covered by the Reviewer duties below.

21. `REV-12` Placement: in `pr` mode the PR diff (`--base` to `--pr-head`)
    contains no review-record or loop-evidence file, so a record cannot change
    the head it reviews; in `evidence` mode the PR diff touches only the
    review-record and evidence directories of the plan.

Reviewer duties (not machine-decidable; the Tier 2 reviewer and security
reviewer check them and record the result):

- R1 Reviewer freshness, different model, and the claimed independence tier.
- R2 `session` identifiers are truthful and distinct (the validator only checks
  they differ as strings).
- R3 A finding's `scope_paths` is honest and not widened to allow a Delta
  Review, and `recurs_of` links honestly reflect recurrence.
- R4 A `demonstration_ref` is a real command, test or trace that a reader other
  than the reviewer can re-execute against the candidate SHA.
- R5 Charter `tier_a_paths` and `protected_paths` cover the security-controlling
  paths of `AGENTS.md` Section 14.
- R6 Edits made to a record inside one unmerged evidence pull request before
  its first merge.
- R8 That a code PR which needs a review loop carries the `review-records`
  block at all (an absent block means the validator does not run; deciding which
  PRs need one belongs to PR governance, see Section 15).
- R9 That, for a squash or rebase merge, the merged tree equals the reviewed
  candidate (the validator checks only that `candidate_sha` equals the PR head).
- R7 The pre-PR Candidate Review Gate content (standard Section 18).

Ordering and concurrency: two pull requests that both add a registry entry
under the same scope conflict textually; the second rebases, and the validator
on the rebased branch and on `main` pushes catches any duplicate or gap.

### 8.5 Runtime and Capacity Model

The validators read a few small files and run in well under a second each
(`ASSUMED`; measured in D.VA.2 to D.VA.4). Input size caps (registry 2000
entries, review record 64 KiB) bound the work and are rejected above the cap.
The review-record validator runs a small, bounded number of `git` read commands
per record.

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
| A review record is committed inside the code PR, or the final record does not name the PR head | PR branch | `REV-12` or `REV-3` fails | PR author | Move the record to the description or an evidence PR; the reviewer reruns on the new head | Any occurrence |
| A 3.x plan's result changes after D.VA.3 | PR branch | Existing unchanged `tests/test_lint_plan_integrity.py` cases fail; there is no continuous before-and-after comparison (EG.VA.3 is a one-time check) | PR author | Revert the integrity change | Any existing test failure |
| A validator or test path has no code owner | `main` if unnoticed | `tests/test_codeowners_validators.py` fails | Platform Engineering | Add the CODEOWNERS line (needs the owner authorization for `.github/`) | Any missing line |
| Registry merge conflict between two PRs | `main` after rebase | Second PR fails `REG-3` or `REG-4` | Second PR author | Renumber the unmerged entry | Any `main` failure |
| Oversized or malformed input | None | Rejected before parsing | PR author | Reduce input | Cap reached |

## 10. Observability and SLOs

| SLI | SLO/threshold | Measurement | Alert | Dashboard |
| --- | --- | --- | --- | --- |
| Validator pass on `main` | 100% | CI "Fast validations" result on `main` | Failed required check | GitHub Actions |
| Mutation coverage | Every rule ID has a failing test | Pytest count of at least one mutation per rule ID | A rule ID with no test | CI log |
| Code-owner coverage | Every governed path has a CODEOWNERS line | `tests/test_codeowners_validators.py` result | A governed path with no line | CI log |

No cluster metrics apply. There is no continuous 3.x regression SLI: the
byte-identical comparison is a one-time `EG.VA.3` check, and later protection is
the unchanged existing test suite.

## 11. Security and Privacy

- Authentication and authorization: the validators grant nothing. A change to
  a validator path needs independent CODEOWNER review (`D.VA.5`); the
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
- Abuse controls: safe YAML loading only, anchors and merge keys rejected,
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
| EG.VA.2 | The registry validator accepts a clean registry, including this plan's own, and rejects a mutation of each registry rule | D.VA.2 | Coded | `python3 -m pytest -q tests/test_lint_plan_registry.py` and a run of the validator over this plan's registry | unit | Baseline passes; one failing mutation per rule ID `REG-1` to `REG-8`, each citing its rule ID; this plan's registry passes unchanged | Pytest output at the merged SHA | Validator or contract change | `PENDING` |
| EG.VA.3 | The integrity linter checks scoped plans, passes this plan, and leaves every 3.x result byte-identical (checked once) | D.VA.3 | Coded | Existing tests unchanged; linter run over every plan in `docs/` before and after, once, with the old script taken from the base commit | integration | Zero test edits to existing cases; zero output differences for 3.x plans; the scoped fixture is no longer skipped; this plan passes | Pytest output and the before-and-after diff | Linter change | `PENDING` |
| EG.VA.4 | The review-record validator accepts a clean loop and rejects a mutation of each review rule | D.VA.4 | Coded | `python3 -m pytest -q tests/test_lint_review_records.py` | unit | Baseline passes; one failing mutation per rule ID `REV-1` to `REV-12`, each citing its rule ID | Pytest output at the merged SHA | Validator or contract change | `PENDING` |
| EG.VA.5 | Every validator, test, registry and review-record path in the contract has a code owner, and the owner authorized the `.github/` change | D.VA.5 | Coded | `python3 -m pytest -q tests/test_codeowners_validators.py`; `gh api repos/{owner}/{repo}/codeowners/errors`; delete-one-line mutation | integration | Test passes; mutation fails; API reports zero errors; authorization reference recorded | Pytest output, API output, owner authorization reference | CODEOWNERS or contract change | `PENDING` |
| EG.VA.6 | An independent reviewer and an independent security reviewer attacked D.VA.2 to D.VA.4 and the contract, and no material finding is open | D.VA.6 | None | Review record per Section 9 of the standard | static | Every attack, result and residual risk recorded; zero open material findings | `docs/evidence/plan-standard-4-validators/review-va1-<UTC date>.md` | Any validator change after the review | `PENDING` |
| EG.VA.7 | The CI step fails closed on each mutation, passes on `main`, never passes a skip option, and the owner's authorization for the `.github/` change is recorded | D.VA.7 | Coded | CI runs on a mutation branch and on the merged SHA; grep of the workflow for the validator command lines | integration | Red on each mutation, green on `main`, no skip option present | CI run links and the owner authorization reference | Workflow change | `PENDING` |

## 14. Rollback

### 14.1 Triggers and Authority

A false reject on `main`, an escaped invalid input, a missing code owner, or a
changed 3.x result. The repository owner authorizes the revert.

### 14.2 Application and GitOps Reversal

Revert the offending pull request. `D.VA.7` is reverted together with the
validator it wires; `D.VA.2` to `D.VA.4` alone have no CI effect. A revert of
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
| OO-2 (decided) O79's exception ends only when `D.VA.7` is merged with a green run on `main`; the intermediate validators do not end it. Expiry 2026-12-11 confirmed by the owner (owner message, session 2026-10-19). Hard checkpoint 2026-11-20: if behind, add a new ledger row to extend | Medium | Relayed through the reviewer session, so `DOCUMENTED`; the confirmation binds only through a ledger row (`AGENTS.md`, Governing Decisions), which the owner still needs to add | Repository owner | 2026-11-20 checkpoint; 2026-12-11 expiry | VA-1 |
| OO-3 (decided: not authorized now) The CODEOWNERS change in `D.VA.5` is a `.github/` edit. Authorized later only by the owner's own typed message naming the branch, the exact file under `.github/` and the push (`AGENTS.md` Sections 12 and 16) | High | `D.VA.5` is its own pull request and waits for that message; nothing under `.github/` is edited by this plan revision | Repository owner | At `D.VA.5` | VA-1 |
| OO-4 (decided: not authorized now) `D.VA.7` is a `.github/` edit. Authorized later only by the owner's own typed message naming the branch, the exact file under `.github/` and the push | Medium | `D.VA.7` is its own pull request and waits for that message | Repository owner | At `D.VA.7` | VA-1 |
| OO-5 (decided: no carve-out) Standard Section 18 stands: any byte change invalidates the review. `REV-3` has no path exception; records live in the PR description and a follow-up evidence PR (Section 8.2). Any future exemption is a deliberate standard change (4.1.0), not a plan detail | Medium | `REV-3` and `REV-12` enforce exact-head matching and placement; reviewer duty R9 covers squash-merge equality | Repository owner | Closed by this revision | VA-1 |
| OO-6 (open owner item, new) A code PR with no `review-records` block is not checked at all, so nothing machine-enforces that a PR needing a review loop carries one | Medium | Reviewer duty R8; deciding which PRs require the block (for example in `scripts/lint-pr-governance.py`) is a separate change | Repository owner | Before `D.VA.7` merges | Owner decision |
| Reviewer freshness, "different model" and session truthfulness cannot be proved by a script | Medium | Reviewer duties R1 to R7 (Section 8.4); fields are checked for presence and consistency | Repository owner | Until a verifiable identity source exists | Deferred |
| Branch protection and code-owner enforcement are `UNKNOWN` | Medium | Read through the GitHub API before `D.VA.5` and `D.VA.7` merge | Repository owner | Before `D.VA.5` | VA-1 |
| Until `D.VA.2` to `D.VA.4` are required in CI, this plan's registry, ID consistency and review records are review-enforced; `lint-plan-integrity.py` does not check this plan | Medium | Hand check by the plan reviewer; `EG.VA.2` and `EG.VA.3` re-prove it by code | Platform Engineering | `D.VA.7` merged or 2026-12-11 | VA-1 |
| Within one unmerged PR a review record can be edited before its first merge (`REV-11` checks only against the base, in an evidence PR) | Low | Reviewer duty R6; `REV-2` still recomputes scope from git | Platform Engineering | First real use | Deferred |
| Existing 3.x plans are not registry-backed | Low | Historical plans stay as they are; the new rules apply from the next plan that declares 4.0.0 | Platform Engineering | Next plan revision | Deferred |
| Review-record format may need amending once used on a real packet | Low | Schema version field; changes add a schema number | Platform Engineering | First real use | Deferred |

## 16. Evidence Manifest

| Evidence | D/EG | Plan revision | Proof class | Tested commit | Image digest | Target identity | UTC window | Captured by | Commands | SHA-256/immutable ID | Retention | Result | Limitations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| None yet | D.VA.1 to D.VA.7, EG.VA.1 to EG.VA.7 | 2 | static | Not yet verified | N/A | Not applicable | Not yet | Not yet | Not yet | Not yet | Repository history | `PARTIAL` | Plan only; no build has started |

### Closure Readiness and Verdict Reference

- Mandatory Exit Gates: all `PENDING`
- Required capability maturity: not met
- Rollback viability: not yet tested
- Residual-risk authorization: not yet requested
- Evidence Manifest: incomplete
- Readiness: `OPEN`
- Closure record: Not yet created
- Closure verdict/UTC/approver: Not yet
