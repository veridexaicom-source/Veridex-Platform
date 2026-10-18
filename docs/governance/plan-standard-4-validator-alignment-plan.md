# Plan Standard 4.0.0 Validator Alignment Plan

## Document Control

| Field | Value |
| --- | --- |
| Status | `DRAFT` |
| Plan ID | `VERIDEX-PLAN-STANDARD-4-VALIDATORS` |
| Plan revision | `1` |
| Standard version | `VERIDEX-PLAN-STANDARD` `3.0.0` (the version in force; 4.0.0 is `PENDING ACTIVATION`) |
| Owner | Platform Engineering |
| Approver | `Pending` (adversarial Tier 2 plan review, then the repository owner) |
| Created | 2026-10-18 |
| Last revised | 2026-10-18 |
| Target | GitHub repository `veridexaicom-source/Veridex-Platform` (repository files and CI only; no cluster target) |
| Governing decisions | Root `AGENTS.md`; `docs/plan-and-phase-standard.md` Sections 6, 9, 11, 14, 18 and 13.1; PR #677 (merged as `3a75f03`) |
| Parent plan/register | None. This plan is the validator step that `docs/plan-and-phase-standard.md` Section 11 and Document control require before 4.0.0 can be `ACTIVE`. |
| ID registry | `None` (this plan is issued under 3.0.0, so its identifiers use the 3.x format `D<n>` and `EG<n>`) |
| Supersedes | None |

Planner role: planning agent. This plan is a proposal. It is not `Specified`
until the adversarial Tier 2 plan review in `AGENTS.md` (Agent Roles) closes
every finding or reaches the review cap, and the owner approves it. Nothing in
it authorizes a build step, a `.github/` change, or a merge.

# Phase VA-1 — Deterministic validators for standard 4.0.0

## 1. Objective

Every deterministic rule that standard 4.0.0 adds in Sections 6, 9, 11, 14 and
18 is enforced by a repository validator that fails closed, so that the
activation pull request can set the standard `ACTIVE` without leaving a rule
that only a reader can check.

Observable outcome: a plan or review record that breaks one of these rules
(an unregistered or reused scoped identifier, a registry entry rewritten after
merge, a passing review stop that ends on a Delta Review, a Tier B packet that
passes three review passes without an owner reason, a review loop that spends
past its budget, an `UNCONFIRMED` security finding without the owner's
acknowledgement) is rejected by CI, and a conforming one is accepted.

## 2. Preconditions and Dependencies

- `docs/plan-and-phase-standard.md` 4.0.0 is on `main` with Status
  `PENDING ACTIVATION` — `VERIFIED` in PR #677 (`3a75f03`) on `origin/main`.
  Version 3.0.0 governs until activation.
- `scripts/lint-plan-integrity.py` applies only to plans that carry
  `| D<n> |` deliverable rows. A plan that uses `D.<SCOPE>.<n>` rows is not
  checked at all — `VERIFIED` by reading its docstring and `D_ROW_RE` on
  `origin/main` at `3a75f03`, and by running it on a copy of
  `docs/governance/agent-lessons-plan.md` renamed to scoped IDs, which passed
  without any check running (a probe that does not show which files the linter
  scanned; the docstring and regular expressions settle it).
- CI job "Fast validations" runs the Python linters on pull requests —
  `DOCUMENTED` by the agent-lessons plan; this plan's D6 re-reads
  `.github/workflows/ci.yml` before editing it.
- Branch protection and code-owner enforcement are `UNKNOWN` until read through
  the GitHub API (Section 15).
- No dependency on any cluster component or on another plan's maturity.

## 3. Scope

### 3.1 In Scope

- A contract for the plan ID registry (`<plan-stem>-id-registry.yaml`) and for a
  machine-readable review-iteration record, as one repository document.
- A registry validator for Section 6 and an extension of
  `scripts/lint-plan-integrity.py` so scoped `D.<SCOPE>.<n>` and
  `EG.<SCOPE>.<n>` plans are checked as strictly as 3.x plans, without changing
  any result for a 3.x plan.
- A review-record validator for Sections 9.1, 9.2, 14 and 18.
- Baseline and mutation tests: every rule has a test that proves it fails
  closed.
- CI wiring, as its own deliverable behind an owner authorization.
- An independent adversarial review and security review record of the
  validators.

### 3.2 Out of Scope

- Setting the standard `ACTIVE`, the gate-ledger row, and the updates to
  `docs/build-workflow.md` and `AGENTS.md` Section 14. These belong to the
  activation plan, which depends on this plan's closure.
- Migrating existing 3.x plans to scoped identifiers. Historical plans stay as
  they are (standard Section 1); only a plan that declares standard version
  4.0.0 or later uses the new rules.
- Validating that a reviewer is "fresh" or "a different model". A script cannot
  prove identity; the record fields are checked for presence and consistency
  only (Section 15).
- Orchestrator, routing-file, and Agent-Team event-store validation (standard
  Sections 15, 16, 19). Not required by Section 11 for 4.0.0.
- Any cluster or runtime change.

### 3.3 Prohibited Shortcuts

- Do not weaken or skip an existing check to make a 3.x plan pass the new
  code. Existing results for 3.x plans MUST NOT change.
- Do not make a validator pass by defaulting a missing field. A missing field is
  an error.
- Do not read the network or the wall clock; do not parse YAML with a loader
  that can construct objects.
- Do not edit `.github/` or merge anything without the owner authorization the
  contract requires (Section 15).
- Do not claim a rule is enforced because the document states it; a rule is
  enforced only when a mutation test fails without it.

## 4. Processes Activated

| Process | Owner | Trigger | Inputs | Outputs | Failure destination | Change |
| --- | --- | --- | --- | --- | --- | --- |
| VA-P1 Registry validation | GitHub Actions | Every pull request that changes a plan or registry | Plan, registry, base-branch registry | Pass or fail of the registry validator | PR author | `NEW` |
| VA-P2 Scoped plan integrity | GitHub Actions | Every pull request that changes a plan | Plan text and registry | Pass or fail of `lint-plan-integrity.py` | PR author | `MODIFIED` |
| VA-P3 Review-record validation | GitHub Actions | Every pull request that adds or changes a review record | Review records and the packet's declared tier, cap and budget | Pass or fail of the review-record validator | PR author | `NEW` |
| VA-P4 Validator review | Reviewer and security reviewer (separate sessions) | D1 to D4 candidate | Validators, tests, contract | Review record (D5) | Builder | `NEW` |

## 5. Invariants

1. A validator is read-only, deterministic, network-free and wall-clock-free,
   and safe to rerun (standard Section 11).
2. A rule that the validator cannot decide stays a reviewer duty and is listed
   in Section 15; the validator never reports it as passed.
3. Results for a 3.x plan do not change: every plan that passes on `main` at
   the start of the build passes after it, with identical output.
4. A missing, malformed or ambiguous input is an error, never a pass.
5. Published identifiers and registry entries are append-only: a merged entry
   is never changed, renumbered or removed.
6. The validators do not widen what any role may do; they only reject.

## 6. Deliverables

| ID | Outcome | Type | Owner | Repository path | Depends on | Risk tier | Model class | Gate-test owner | Tests | Maturity transition | Exit Gate | Evidence | Rollback | Closure condition |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| D1 | The registry and review-record formats and every checked rule are defined in one contract | Contract | Platform Engineering | `docs/governance/plan-4-validator-contract.md` | None | A | L | Test Designer (not the D1 author) | Static review that every rule in Section 8.4 appears once, with a rule ID, in the contract | Specified | EG1 | Contract at merged SHA; `static` | Revert the PR | Each rule in Sections 6, 9, 11, 14 and 18 that is deterministic maps to one contract rule ID, and each non-deterministic one is listed as a reviewer duty |
| D2 | CI rejects a registry or plan that breaks the Section 6 identifier rules | Code + test | Platform Engineering | `scripts/lint-plan-registry.py`, `tests/test_lint_plan_registry.py` | D1 | A | L | Test Designer (not the D2 builder) | Baseline pass plus one mutation per registry rule: unregistered scope, unregistered ID, duplicate ID, reused withdrawn ID, gap without a withdrawn entry, rewritten merged entry, removed entry, renumbered entry, alias to a missing 3.x ID, new 3.x-format ID in a 4.x plan | Coded | EG2 | Pytest output and CI run at merged SHA; `unit` | Revert the PR | Every registry rule has a failing mutation test and the clean baseline passes from a clean checkout |
| D3 | The plan integrity linter checks scoped plans as strictly as 3.x plans and leaves 3.x results unchanged | Code + test | Platform Engineering | `scripts/lint-plan-integrity.py`, `tests/test_lint_plan_integrity.py` | D1 | A | L | Test Designer (not the D3 builder) | Existing tests unchanged and passing; scoped-plan copies of one 3.x fixture must give the same errors as the original for every existing mutation test; a scoped plan with rows but no phase heading fails | Coded | EG3 | Pytest output; before-and-after output of the linter over every plan in `docs/`; `unit` and `integration` | Revert the PR | Every existing test passes unmodified, the before-and-after run is byte-identical for 3.x plans, and a scoped plan is no longer skipped |
| D4 | CI rejects a review record that breaks the Section 9.1, 9.2, 14 and 18 rules | Code + test | Platform Engineering | `scripts/lint-review-records.py`, `tests/test_lint_review_records.py` | D1 | A | L | Test Designer (not the D4 builder) | Baseline pass plus one mutation per review rule in Section 8.4, including a passing stop on a Delta Review, a first pass that is not Full, an unauthorized Delta Review, a Tier B fourth pass without an owner reason, cost over budget without `BLOCKED_BUDGET`, a missing Verifier attempt, an `UNCONFIRMED` security finding without a second attempt and without an owner acknowledgement, a Class M delta review on a Tier A packet | Coded | EG4 | Pytest output and CI run at merged SHA; `unit` | Revert the PR | Every review rule has a failing mutation test and the clean baseline passes from a clean checkout |
| D5 | The validators and contract are attacked by a reviewer and a security reviewer, and hold | Review record | Tier 2 reviewer | `docs/evidence/plan-standard-4-validators/review-va1-<UTC date>.md` | D2, D3, D4 | A | L | Security Reviewer | Attempts: edit a merged registry entry through a rename, alias spoofing, scope case tricks, YAML anchors and tags, path traversal in the registry path, oversized input, a cost field that is negative or not a number, duplicate keys, a Delta Review that sets its own scope to hide changed paths | Coded | EG5 | Review report with findings, fixes and attacks; `static` and `unit` | Findings fixed forward; the report is append-only | The report records every attack, result and residual risk, with no open material finding and the independent security pass present |
| D6 | The three validators run on every pull request | Code | Platform Engineering | `.github/workflows/ci.yml` | D5 | A | M | Repository owner | A pull request with a registry mutation fails the new step; a clean pull request passes it; the step is read-only | Coded | EG6 | CI runs on a mutation branch and on the merged SHA; `integration` | Revert the PR; the step removal is part of the same revert | The step fails closed on each mutation and passes on `main`, and the owner authorized the `.github/` change in a message typed in the session that pushes it |

## 7. Capability Maturity

Every material capability must be evaluated against all six cumulative states:

- **Specified:** present in the architecture.
- **Coded:** substantive source exists.
- **Declared:** GitOps manifests exist and are reachable from a parent application.
- **Reconciled:** an Argo CD `Application` exists in the target cluster.
- **Running:** desired workloads are available and Services have ready EndpointSlices.
- **Verified:** the unit-specific functional and failure tests pass with retained evidence.

### 7.1 Specified

This plan and the D1 contract. Not yet reviewed or approved.

### 7.2 Coded

D2, D3 and D4 validators and tests. None exist yet.

### 7.3 Declared

`N/A`: nothing runs in the cluster. The runtime is CI. Alternative proof: the
workflow file reachability (D6).

### 7.4 Reconciled

`N/A`: no Argo CD `Application`. Alternative proof: the CI run on the merged
SHA.

### 7.5 Running

`N/A`: no workload or Service. Alternative proof: the CI job is green on `main`
and fails on each mutation branch.

### 7.6 Verified

EG2, EG3, EG4 (mutation tests), EG5 (adversarial and security review) and EG6
(CI mutation runs), with retained evidence bound to the merged SHA.

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required state | Effective maturity | Evidence |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- | --- | --- |
| Deterministic validation of standard 4.0.0 rules | No | No | N/A | N/A | N/A | No | `Verified` | `Not started` | None yet |

## 8. Technical Detail

### 8.1 Architecture and Ownership

- **Three small scripts under `scripts/`**, each with a single reason to change:
  `lint-plan-registry.py` (identifiers), the existing `lint-plan-integrity.py`
  (plan structure) and `lint-review-records.py` (review loops). Each is a
  governance validator and so a security-controlling path (`AGENTS.md`
  Section 14); each needs independent CODEOWNER review.
- **Owner:** Platform Engineering owns the scripts and the contract; the
  repository owner approves the plan and any `.github/` change.
- **Version gate.** A plan or record is checked under the 4.0.0 rules only when
  its Document control declares `VERIDEX-PLAN-STANDARD` version 4.0.0 or later.
  Every other plan keeps the 3.x behavior (Invariant 3).

Rejected alternatives:

- **One combined validator.** Rejected: identifier rules and review-loop rules
  change for different reasons and would share failure modes.
- **Validating registries only in CI by diff.** Rejected: the append-only rule
  needs the base branch copy, so the validator takes a base reference itself
  and fails closed when it cannot read it.
- **Free-text review records parsed by pattern.** Rejected: pass type, scope,
  cost and attempts are structured facts; a structured record makes the rules
  decidable.

### 8.2 State and Data Model

Registry `<plan-stem>-id-registry.yaml`, loaded with a safe YAML loader (no
object construction, no anchors or merge keys, duplicate keys rejected):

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

Review record `docs/evidence/<plan-stem>/review-records/<NN>.yaml`, one file
per review pass, never edited after merge:

```yaml
schema: 1
plan: VERIDEX-EXAMPLE
tier: B                   # A | B | C
pass: 2                   # integer, contiguous from 1
pass_type: delta          # full | delta
candidate_sha: 40-hex
started_utc: 2026-10-18T19:00:00Z
reviewer: {role: tier2-reviewer, class: M, different_model_from_builder: true}
fix_paths: [scripts/example.py]
finding_scope_paths: [scripts/example.py]
delta_scope: [scripts/example.py, tests/test_example.py]
cost: {unit: usd, amount: 1.25}
findings:
  - id: F1
    class: material       # material | non_material | unconfirmed
    area: other           # security | authorization | tenant_isolation | secret_custody | data_loss | other
    verifier_attempts: [{method: reproduce, result: confirmed, utc: 2026-10-18T19:10:00Z}]
    owner_ack_ref: null
stop: null                # null | passing | BLOCKED_REVIEW_CAP | BLOCKED_BUDGET | BLOCKED_OSCILLATION | BLOCKED_FINDINGS
```

The packet's declared tier, cap and budget come from a `loop_charter:` block in
the plan's Section 8.7 (`tier`, `review_cap`, `budget: {unit, amount}`); the
review-record validator reads that block and fails when it is absent.

### 8.3 API and Event Contracts

Command line, each script: `python3 scripts/<name>.py [--base <git ref>]
<paths...>`. Exit code 0 means pass; any error prints one line per error and
exits 1. `--base` names the ref whose registry copy is the append-only
reference; with `--base` absent, CI mode is assumed and a missing base is an
error, while `--no-base` runs the checks that need no base and prints a
warning that the append-only rule was not checked. The contract (D1) fixes the
rule IDs (`REG-n`, `INT-n`, `REV-n`) so tests and error lines cite them.

### 8.4 Transactions, Idempotency, and Ordering

Rules, each with one mutation test:

1. `REG-1` The plan's `ID registry` path is repository-relative, under `docs/`,
   and exists.
2. `REG-2` The registry parses; keys are known; no duplicate keys; scope slugs
   are uppercase `[A-Z][A-Z0-9]{1,15}`; every entry's scope is in `scopes`.
3. `REG-3` Identifiers are `D.<SCOPE>.<n>` or `EG.<SCOPE>.<n>` with a positive
   integer, unique across the registry, and never reused after withdrawal.
4. `REG-4` Within a scope and kind, numbers are contiguous from 1 except for
   `withdrawn` entries.
5. `REG-5` Every `D`/`EG` row and every identifier cited in the plan is an
   `active` registry entry; a cited `withdrawn` identifier is an error.
6. `REG-6` Append-only: every entry present in the base copy is present and
   byte-identical; only new entries may be added; a scope is never removed.
7. `REG-7` `alias_of` names a 3.x identifier (`D<n>`/`EG<n>`) that exists in the
   plan's predecessor or its history; a 4.x plan issues no new `D<n>` row.
8. `INT-1` A plan with a scoped `D`/`EG` row is no longer skipped: it gets the
   existing contiguity (per scope), dependency, cycle, phase-ownership,
   gate-coverage and invariant checks. A scoped plan with rows but no phase
   heading is an error.
9. `INT-2` For a 3.x plan the output is byte-identical to the output before
   the change (Invariant 3).
10. `REV-1` Pass numbers are contiguous from 1; the first pass is `full`.
11. `REV-2` A `delta` pass names `delta_scope`; it is an error when a delta
    pass follows a fix whose `fix_paths` are not all within the originating
    `finding_scope_paths`, when the tier is A and the fix touches a Tier A
    path, or when it touches a protected gate test, migration or security
    control path listed in the packet charter.
12. `REV-3` A `stop: passing` record is a `full` pass on the `candidate_sha` of
    the PR head recorded in the charter, with zero material findings; two
    consecutive non-material passes count only when the second is `full`.
13. `REV-4` Cost is a non-negative number in the charter's unit; cumulative cost
    over the budget requires `stop: BLOCKED_BUDGET` on or before the pass that
    crosses it.
14. `REV-5` A Tier B packet's fourth and fifth passes each carry an
    `owner_reason_ref`; more than the cap is `BLOCKED_REVIEW_CAP`; a Tier B
    packet spending more than 50% of budget carries an `owner_reason_ref`.
15. `REV-6` Each finding has at least one Verifier attempt; a finding with
    `area` in the security set needs two attempts with different methods;
    `class: unconfirmed` is only valid when the attempts did not confirm it.
16. `REV-7` An `unconfirmed` finding needs a Section 15 residual-risk entry, and
    needs `owner_ack_ref` when the tier is A or the area is in the security
    set, before the record with `stop: passing` is accepted.
17. `REV-8` Delta Routing: a Tier A packet's reviewer class is L on every pass; a
    Tier B packet's first and last passes are class L; a class M reviewer is
    allowed only on `delta` passes and is not lower than the Builder's class.

Ordering and concurrency: two pull requests that both add a registry entry
under the same scope conflict textually; the second rebases, and the validator
on the rebased branch and on `main` pushes catches any duplicate or gap.

### 8.5 Runtime and Capacity Model

The validators read a few small files and run in well under a second each
(`ASSUMED`; measured in D2 to D4). Input size caps (registry 2000 entries,
review record 64 KiB) bound the work and are rejected above the cap.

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
  `python3 -m pytest -q tests` from a clean checkout reproduce the results with
  no network, wall clock or workstation state.

### 8.7 Agent-Team Loop Charter

`Not applicable`: the Agent-Team profile is not used. This is a Tier A packet
under standard 3.0.0: the hardening loop of Section 9 applies with the Tier A
bounds of `AGENTS.md` Section 14 (up to 5 builder self-check iterations, an
independent Tier 2 review up to the standard's cap, and an independent security
pass). The builder, the Tier 2 reviewer and the security reviewer run in
separate sessions.

Label material claims `VERIFIED`, `DOCUMENTED`, `ASSUMED`, or `UNKNOWN`.

## 9. Failure Model

| Failure | Durable state | Caller result | Retry/recovery owner | Reconciliation | Alert threshold |
| --- | --- | --- | --- | --- | --- |
| A validator has a bug that rejects a valid input | PR branch only | CI fails on a good PR | Platform Engineering | Fix forward with a regression test; no skip flag | Any false reject |
| A validator has a bug that accepts an invalid input | `main` if unnoticed | A bad registry or record merges | Reviewer and security reviewer | Mutation test added; offending entry corrected by a new entry (append-only) | Any escape found |
| The base ref cannot be read in CI | None | `REG-6` fails closed | Platform Engineering | Fix the checkout depth; never fall back to pass | Any occurrence |
| A 3.x plan's result changes | PR branch | `INT-2` fails | PR author | Revert the integrity change | Any difference |
| Registry merge conflict between two PRs | `main` after rebase | Second PR fails `REG-3` or `REG-4` | Second PR author | Renumber the unmerged entry | Any `main` failure |
| Oversized or malformed input | None | Rejected before parsing | PR author | Reduce input | Cap reached |

## 10. Observability and SLOs

| SLI | SLO/threshold | Measurement | Alert | Dashboard |
| --- | --- | --- | --- | --- |
| Validator pass on `main` | 100% | CI "Fast validations" result on `main` | Failed required check | GitHub Actions |
| Mutation coverage | Every rule has a failing test | Pytest count of one mutation per rule ID | A rule ID with no test | CI log |
| 3.x regression | Zero changed results | `INT-2` before-and-after run | Any difference | CI log |

No cluster metrics apply.

## 11. Security and Privacy

- Authentication and authorization: the validators grant nothing. A change to
  a validator path needs independent CODEOWNER review; the `.github/` change
  in D6 needs the owner authorization of `AGENTS.md` Section 12. Negative tests:
  the mutation suite and the D5 attacks.
- Tenant isolation: not applicable; no tenant data is read.
- Network/workload identity: none; the scripts make no network call.
- Secrets/encryption: none read. The scripts open only repository files and
  `git` objects, not files that hold secrets.
- Data/PII: registries and review records hold identifiers, paths, costs and
  timestamps only; the validator rejects fields it does not know.
- Abuse controls: safe YAML loading only, anchors and merge keys rejected,
  duplicate keys rejected, size caps, repository-relative paths only (no `..`,
  no absolute path, no symlink leaving the repository).
- Audit/custody: append-only registry and records, with `REG-6` as the
  integrity check.

## 12. Migration and Compatibility

- Current-to-target transition: add the validators with no CI step (D2 to D4),
  review them (D5), then add the CI step (D6).
- Database evolution: none.
- Mixed-version behavior: 3.x plans keep 3.x behavior; a plan opts into the
  new rules by declaring standard version 4.0.0 or later.
- API/event compatibility: none.
- Backfill and reconciliation: none. Existing plans are not migrated.
- Cutover and point of no return: none; each pull request reverts cleanly.

## 13. Exit Gates

| ID | Assertion | D/invariant | Maturity transition | Method/command | Proof class | Pass threshold | Evidence | Validity/revalidation triggers | Result |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| EG1 | Every deterministic 4.0.0 rule in Sections 6, 9, 11, 14 and 18 maps to one contract rule ID, and every non-deterministic one is a listed reviewer duty | D1 | Specified | Static review of the contract against the standard text | static | All rules mapped; zero unmapped rules | `docs/governance/plan-4-validator-contract.md` | Standard text change; contract change | `PENDING` |
| EG2 | The registry validator accepts a clean registry and rejects each of the ten registry mutations | D2 | Coded | `python3 -m pytest -q tests/test_lint_plan_registry.py` | unit | Baseline passes; every mutation fails with its rule ID | Pytest output at the merged SHA | Validator or contract change | `PENDING` |
| EG3 | The integrity linter checks scoped plans and leaves every 3.x result byte-identical | D3 | Coded | Existing tests unchanged; linter run over every plan in `docs/` before and after | integration | Zero test edits to existing cases; zero output differences; the scoped fixture is no longer skipped | Pytest output and the before-and-after diff | Linter change | `PENDING` |
| EG4 | The review-record validator accepts a clean loop and rejects each review mutation | D4 | Coded | `python3 -m pytest -q tests/test_lint_review_records.py` | unit | Baseline passes; every mutation fails with its rule ID | Pytest output at the merged SHA | Validator or contract change | `PENDING` |
| EG5 | An independent reviewer and an independent security reviewer attacked D2 to D4 and the contract, and no material finding is open | D5 | Coded | Review record per Section 9 of the standard | static | Every attack, result and residual risk recorded; zero open material findings | `docs/evidence/plan-standard-4-validators/review-va1-<UTC date>.md` | Any validator change after the review | `PENDING` |
| EG6 | The CI step fails closed on each mutation and passes on `main`, with the owner's authorization for the `.github/` change recorded | D6 | Coded | CI runs on a mutation branch and on the merged SHA | integration | Red on each mutation, green on `main` | CI run links and the owner authorization reference | Workflow change | `PENDING` |

## 14. Rollback

### 14.1 Triggers and Authority

A false reject on `main`, an escaped invalid input, or a changed 3.x result.
The repository owner authorizes the revert.

### 14.2 Application and GitOps Reversal

Revert the offending pull request. D6 is reverted together with the validator
it wires; D2 to D4 alone have no CI effect.

### 14.3 Database and Data Handling

None. A registry entry or review record merged by mistake is corrected by a new
entry or record (append-only); the history keeps the original.

### 14.4 Event, Workflow, and Object Handling

None. CI runs in flight finish on the old workflow.

### 14.5 Rollback Verification

After a revert, `python3 -m pytest -q tests` and the three validators pass on
the reverted tree, and the before-and-after linter run shows zero 3.x
differences.

## 15. Residual Risks and Deferred Work

| Risk/work | Severity | Temporary control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |
| Reviewer freshness and "different model" cannot be proved by a script | Medium | Recorded fields are checked for presence and consistency; the independent reviewer's identity is a reviewer duty | Repository owner | Until a verifiable identity source exists | Deferred |
| Branch protection and code-owner enforcement are `UNKNOWN` | Medium | Read through the GitHub API before D6 merges | Repository owner | Before D6 | VA-1 |
| The `.github/` change in D6 needs a typed owner authorization | Medium | D6 is its own pull request and waits for the message | Repository owner | At D6 | VA-1 |
| Existing 3.x plans are not registry-backed | Low | Historical plans stay as they are; the new rules apply from the next plan that declares 4.0.0 | Platform Engineering | Next plan revision | Deferred |
| Activation (ledger row, status, `docs/build-workflow.md` and `AGENTS.md` Section 14) | High | Standard 4.0.0 stays `PENDING ACTIVATION`; 3.0.0 governs | Repository owner | At VA-1 closure | Activation plan |
| Review-record format may need amending once used on a real packet | Low | Schema version field; changes add a schema number | Platform Engineering | First real use | Deferred |

## 16. Evidence Manifest

| Evidence | D/EG | Plan revision | Proof class | Tested commit | Image digest | Target identity | UTC window | Captured by | Commands | SHA-256/immutable ID | Retention | Result | Limitations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| None yet | D1 to D6, EG1 to EG6 | 1 | static | Not yet verified | N/A | Not applicable | Not yet | Not yet | Not yet | Not yet | Repository history | `PARTIAL` | Plan only; no build has started |

### Closure Readiness and Verdict Reference

- Mandatory Exit Gates: all `PENDING`
- Required capability maturity: not met
- Rollback viability: not yet tested
- Residual-risk authorization: not yet requested
- Evidence Manifest: incomplete
- Readiness: `OPEN`
- Closure record: Not yet created
- Closure verdict/UTC/approver: Not yet
