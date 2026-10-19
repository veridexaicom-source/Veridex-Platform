# Plan ID Registry and Scoped-Plan Validator Plan

## Document Control

| Field | Value |
| --- | --- |
| Status | `DRAFT` |
| Plan ID | `VERIDEX-PLAN-ID-REGISTRY` |
| Plan revision | `3` |
| Standard version | `VERIDEX-PLAN-STANDARD` `4.0.0` (`ACTIVE` from the merge of pull request #684, `VERIFIED`: standard Document control, `origin/main` `d643602e`; gate-ledger rows O82 and O83) |
| Owner | Platform Engineering |
| Approver | `Pending` (adversarial Tier 2 plan review, then the repository owner) |
| Created | 2026-10-19 |
| Last revised | 2026-10-19 |
| Target | GitHub repository `veridexaicom-source/Veridex-Platform` (repository files and CI only; no cluster target) |
| Governing decisions | Root `AGENTS.md`; `docs/plan-and-phase-standard.md` Sections 6, 11 and 13.1; gate-ledger rows O82 (activation; scoped exceptions A, B, C) and O83; proposed row O84 (split; pull request #687, not merged, `UNKNOWN` until it merges) and the consolidated proposed row drafted at `docs/evidence/review-record-gate-plan/proposed-ledger-row-o85-draft.md` (not in the ledger) |
| Parent plan/register | None. Sibling plan: `docs/governance/review-record-gate-plan.md` (`VERIDEX-REVIEW-RECORD-GATE`). No dependency in either direction (Section 2). |
| ID registry | `docs/governance/plan-id-registry-validator-plan-id-registry.yaml` (scope `IDR`) |
| Supersedes | Part of the closed packet `VERIDEX-PLAN-STANDARD-4-VALIDATORS` (revisions 1 to 2.4, pull request #679, stopped at `BLOCKED_REVIEW_CAP` at pass 5; its history is a record). Its reviews: `docs/evidence/plan-standard-4-validators/plan-review-va1-pass1-2026-10-19.md` to `plan-review-va1-pass5-2026-10-19.md`. Revision 1 of this plan (commit `9c2593c3`) and its review: `docs/evidence/plan-id-registry-validator-plan/plan-review-idr-pass1-2026-10-19.md` (findings R1 to R15) and pass 2: `docs/evidence/plan-id-registry-validator-plan/plan-review-idr-pass2-2026-10-19.md` (findings M1 to M4, N1 to N15, addressed in this revision 3). The review count is per plan; the next review is pass 3. |

Planner role: planning agent. This plan is a proposal. It is not `Specified`
until the adversarial Tier 2 plan review in `AGENTS.md` (Agent Roles) closes
every finding or reaches the review cap, and the owner approves it. Nothing in
it authorizes a build step, a `.github/` change, or a merge.

# Phase IDR-1 — Plan ID registry and scoped-plan validation

## 1. Objective

Machine-enforce the standard's Section 6 identifier rules and the scoped-plan
structure checks that depend on them. This closes part of scoped exception A
(gate-ledger row O82, item 2). It does not close all of exception A, and it
does not claim to.

After this plan, for every plan that declares standard 4.0.0 or later, CI
rejects: an unregistered, unknown or duplicated scope; an unregistered,
duplicated, reused, renumbered or removed `D.<SCOPE>.<n>` / `EG.<SCOPE>.<n>`
identifier; a gap in a scope that is not a `withdrawn` registry entry; a
registry rewritten, renamed, moved or removed after merge; a scope or identifier
registered in two registries; a registry whose `plan` or `claimed_by` does not
match its plan; a new 3.x-format `D<n>`/`EG<n>` identifier; a new plan that
declares a standard version below the one in force; and (through the extended
integrity linter) broken dependencies, cycles, phase ownership or Exit Gate
coverage in a scoped plan. A conforming plan is accepted and every 3.x plan
gives the same result as before.

### 1.1 Rule inventory: no rule falls between exceptions

The inventory is exhaustive for the deterministic rules of standard Sections 6
and 11 (`VERIFIED` by reading both on `origin/main`; the Sections 9, 14 and 18
rules are listed in the third row because they are the sibling plan's subject).

| Group | Rules | Status after this plan |
| --- | --- | --- |
| A1, enforced here | Section 6: scoped `D.<SCOPE>.<n>`/`EG.<SCOPE>.<n>`; registered stable scope; registry fields; registry exists and is append-only; no reuse or renumbering; contiguity within a scope with `withdrawn` gaps; 3.x identifiers recorded as aliases; no new 3.x-format identifiers; dependencies point to the same or an earlier phase with no cycles; every deliverable in one phase and covered by an Exit Gate; every Exit Gate mapped | Machine-enforced for 4.x plans by `IDR-GEN-1`, `IDR-GEN-2`, `REG-1` to `REG-13`, `INT-1` |
| A3, deterministic but not enforced here | Section 6: packet Exit Gates roll up to parent Exit Gates and do not weaken them; every expanded unit has one register row, a resolving local link and a status supported by the linked artifact (also a Section 11 bullet). Section 11: required evidence fields and allowed proof classes, PR maturity claims backed by target-bound evidence, supported closure claims, compatibility pointers with no independent policy, all to the extent that no existing linter checks them (`lint-plan-template.py` and `lint-pr-governance.py` keep what they check today) | Review-enforced; continue under a named exception (A3 in the proposed row) until a validator exists or 2027-01-31 |
| A2, Sections 9, 14, 18 | Review-loop rules | Machine-enforced only for the gated chain of the sibling plan once its workflow Exit Gate passes; review-enforced for every other 4.x packet under A3 |
| Reviewer duties (not deterministic) | An identifier was claimed by a reviewed change before it was referenced; a new component registered its scope before any identifier was issued under it (ordering half); a scope does not encode phase position or order (Section 6 MUST) | Reviewer checks; no exception needed |
| A1 alias claim, narrowed | 3.x identifiers recorded as aliases: enforced only as `REG-7` (format, uniqueness) and `REG-13` (a plan migrating from 3.x must alias every base `D<n>`/`EG<n>`) | Enforced by those rules; any case they miss falls under A3 |

Owner decision on the exception A gap (relayed, `DOCUMENTED`, 2026-10-19): standard Section 11 requires every deterministic rule of the standard to be enforced, while O82 exception A covers Sections 6, 9, 11, 14 and 18 only. The owner accepts that gap as covered under the current exception framework and does not reopen O82. This plan notes it and changes nothing for it.

Proposed restatement of exception A (a proposal for the owner; this plan edits no
ledger; the same text, with Plan B's parts, is in the consolidated draft row). Row
O82 ties exception A to the last deliverable of the closed packet, which no longer
exists. Proposed successor wording:

"Scoped exception A of row O82 is restated in three parts. A1 (the rules the
validators of `VERIDEX-PLAN-ID-REGISTRY` enforce, listed by rule ID `IDR-GEN-1`,
`IDR-GEN-2`, `REG-1` to `REG-13`, `INT-1`) ends when that plan's CI-wiring deliverable
has merged, the wiring is verified to run inside the required `Fast validations`
job with no `continue-on-error`, and the step has a green run on `main` that
checked at least one plan. A2 (the rules of Sections 9, 14 and 18, and the
Section 11 enforcement of them) ends, for the gated chain of
`VERIDEX-REVIEW-RECORD-GATE`, only when that plan's workflow Exit Gate has
passed: the gate is a required status check, and the hardening tests and reviews
for findings U1, U2 and U3 are recorded. A3 covers every other deterministic rule
of Sections 6, 9, 11, 14 and 18 that no validator checks (including the
register-row, link and status rule, the packet roll-up rule, the Section 11
evidence, maturity and closure-claim checks to the extent no existing linter
covers them, and the Section 9, 14 and 18 rules for every packet outside the
gated chain); its affected Exit Gates are none; it ends at the earlier of
2027-01-31 (relayed owner decision, `DOCUMENTED`) and the merge of a deliberate standard change
(4.1.0) together with the validators that enforce it and the update of
`docs/build-workflow.md`. The expiry 2026-12-11 and the checkpoint 2026-11-20 of
row O82 apply to A1 and A2. Nothing happens automatically at an expiry: the owner
extends or rolls back by a new row. Rollback: supersede this row."

Schedule (dates `ASSUMED` planner estimates; the 2026-11-20 checkpoint and
2026-12-11 expiry are the ledger's):

| Slot | Date | Content |
| --- | --- | --- |
| S1 | by 2026-10-30 | Plan review closed, owner approval |
| S2 | by 2026-11-03 | `D.IDR.1` contract merged |
| S3 | by 2026-11-06 | `D.IDR.2`, `D.IDR.3` and `D.IDR.4` candidate branches ready; the owner's typed authorization for the first push that differs under `.github/` is needed from here (N14) |
| S4 | by 2026-11-13 | `D.IDR.5` independent review and security record for the exact candidates (validators, contract, CI wiring) |
| S4b | by 2026-11-17 | `D.IDR.2` and `D.IDR.3` merged (only after their `D.IDR.5` record, N1) |
| S5 | 2026-11-20 | Ledger checkpoint. On track means all of: `D.IDR.1`, `D.IDR.2`, `D.IDR.3` merged and `D.IDR.5` recorded |
| S6 | by 2026-11-25 | `D.IDR.4` merged with a green run on `main` (typed `.github/` authorization naming branch, files and push) |
| Slack | 2026-11-26 to 2026-12-11 | Two weeks |

## 2. Preconditions and Dependencies

- Standard 4.0.0 is `ACTIVE`; exceptions A, B, C are live — `VERIFIED` by
  reading rows O82 and O83 on `origin/main`. O79 is history, not governing.
- Proposed row O84 (pull request #687) records the split. Until the owner merges
  it, this plan's authority for the split is `DOCUMENTED` only (owner message
  relayed to the planner, 2026-10-19, `UNKNOWN` whether typed). If O84 does not
  merge, the review count restarts from the closed packet's cap and the owner
  must decide (Section 9 of the standard).
- `scripts/lint-plan-integrity.py` skips any plan without `| D<n> |` rows
  (`D_ROW_RE`, `EG_ROW_RE`; `VERIFIED`). Scoped plans are unchecked until
  `D.IDR.3`; until then this plan's own consistency is hand-checked by the plan
  reviewer (allowed by exception A).
- Registry bootstrap: this plan's registry is committed with the plan and
  hand-checked; `EG.IDR.2` requires the finished validator to accept it.
- Branch protection on `main` (`VERIFIED` by the pass 1 reviewer, standing read
  2026-10-19T15:12:09Z): `strict: false`; 9 required contexts including
  `Fast validations`; `require_code_owner_reviews: false`;
  `required_approving_review_count: 0`; `enforce_admins: true`.
- `.github/workflows/ci.yml`: the `fast-validation` job (check name
  `Fast validations`, a required context) holds the plan steps under
  `if: steps.filter.outputs.all == 'true' || steps.filter.outputs.plan == 'true'`;
  it skips draft pull requests (a job skipped by `if:` reports success, `DOCUMENTED`; drafts cannot merge and `ready_for_review` reruns the job); the "Validate changed plans and phases" step
  passes only changed `docs/**/*.md` files (`--diff-filter=AM`) and uses
  `base=${BASE_SHA:-HEAD^}` (`VERIFIED`, `origin/main`). `classify-ci-changes.sh`
  sets `plan` for `docs/*.md`, `docs/governance/*`, `scripts/lint-plan-integrity.py`
  and its test, and `scripts/requirements-lint.txt` (`VERIFIED`). It does not set
  `plan` for a registry file outside `docs/governance/`, and a classifier pattern
  `docs/**/*-id-registry.yaml` does not match `docs/<x>-id-registry.yaml` directly
  under `docs/` (`VERIFIED`, pass 2 fixture F1). `D.IDR.4` therefore does not rely
  on the classifier (rule `CI-1`). `workflow_dispatch` is also a `ci.yml` trigger
  and has no base: the step fails closed on it by `IDR-GEN-1`.
- `.github/CODEOWNERS` covers `/scripts/lint-plan-*.py` and `/docs/governance/`
  but not `tests/test_lint_plan_integrity.py` or the new test (`VERIFIED`). It is
  ownership metadata only: code-owner review is off and 0 approvals are required.
- Dependencies between the sibling plans: none (Plan B reads its own registry as
  data). The owner may schedule them in parallel. The governed-path list for
  CODEOWNERS and exception C is owned by the sibling plan's independent-review deliverable; this plan
  adds only the lines for its own new files.
- Until `D.IDR.4` merges, CI runs neither the new script nor its test; the
  evidence for `D.IDR.2` is a local run with its command and SHA recorded.
- No dependency on any cluster component.

## 3. Scope

### 3.1 In Scope

- A contract for the registry format, the cell grammars and the rules.
- A registry validator `scripts/lint-plan-registry.py` with tests.
- Scoped-plan support in `scripts/lint-plan-integrity.py`, 3.x results unchanged.
- CI wiring in the required `Fast validations` job, and
  CODEOWNERS lines for `tests/test_lint_plan_registry.py`,
  `tests/test_lint_plan_integrity.py` and `docs/evidence/plan-id-registry/`.
- An independent adversarial and security review of the validators, the contract
  and the CI wiring.

### 3.2 Out of Scope

- Review records, loops, caps and budgets, the `pull_request_target` gate and the
  independent-review gap (exception C): the sibling plan.
- Editing the standard, the ledger, `docs/build-workflow.md` or `AGENTS.md`.
- Migrating 3.x plans to scoped identifiers.
- Defending against an adversarial pull request that edits the validator to pass
  itself: the step runs the pull request's own copy under `pull_request`. Only
  honest mistakes are caught. Protection against a hostile change is independent
  code-owner review, which is exception C and the sibling plan's subject.
- Register rows, packet roll-up and the remaining A3 rules (Section 1.1).
- Any cluster or runtime change.

### 3.3 Prohibited Shortcuts

- No skip flag, no default for a missing field, no "no base" mode, no
  `continue-on-error` on the step.
- Results for 3.x plans MUST NOT change.
- No network or wall clock; no YAML loader that builds objects, and no loader
  that accepts duplicate keys, merge keys or implicit typing (Section 8.2).
- No `.github/` edit or merge without the owner's typed authorization naming the
  branch, the exact files and the push (`AGENTS.md` Sections 12 and 16).

## 4. Processes Activated

| Process | Owner | Trigger | Inputs | Outputs | Failure destination | Change |
| --- | --- | --- | --- | --- | --- | --- |
| IDR-P1 Registry validation | GitHub Actions (`ci.yml`, job `Fast validations`) | Pull request or push to `main` that changes a plan, a `*-id-registry.yaml`, the standard, or a validator file | Every 4.x plan and registry in the head tree and the base tree | Pass or fail | PR author | `NEW` |
| IDR-P2 Scoped plan integrity | GitHub Actions (same job) | Pull request that changes a plan | Plan text | Pass or fail of `lint-plan-integrity.py` | PR author | `MODIFIED` |
| IDR-P3 Validator review | Reviewer and security reviewer in separate sessions | `D.IDR.2` to `D.IDR.4` candidates | Validators, tests, contract, CI diff | Review record `D.IDR.5` | Builder | `NEW` |

## 5. Invariants

1. A validator is read-only, deterministic, network-free and wall-clock-free.
2. A missing, malformed or ambiguous input is an error, never a pass; a run that
   checks zero plans and zero registries is an error.
3. Results for a 3.x plan do not change.
4. Registry entries are append-only: never changed, renumbered, renamed, moved or
   removed once merged.
5. The validators only reject; they widen no role's permissions.
6. The CI step runs in a required job and never with `continue-on-error`.

## 6. Deliverables

| ID | Outcome | Type | Owner | Repository path | Depends on | Risk tier | Model class | Gate-test owner | Tests | Maturity transition | Exit Gate | Evidence | Rollback | Closure condition |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| D.IDR.1 | The registry format, the cell grammars and every checked rule are defined in one contract | Contract | Platform Engineering | `docs/governance/plan-id-registry-contract.md` | None | B | M | Reviewer (separate session from the D.IDR.1 author) | Static review that each rule in Section 8.4 has one rule ID, each Section 6 bullet is mapped or listed in Section 1.1, and the grammar of the `Standard version`, `ID registry` and `Parent plan/register` cells, the claims index, the supersede transition and the parent/child model are defined | Specified | EG.IDR.1 | Contract at merged SHA; `static` | Revert the PR | Every deterministic Section 6 bullet maps to a rule ID or an A3 entry; grammars defined |
| D.IDR.2 | A registry validator rejects plans and registries that break the Section 6 identifier rules | Code + test | Platform Engineering | `scripts/lint-plan-registry.py`, `tests/test_lint_plan_registry.py`, `docs/governance/plan-id-claims-index.yaml` | D.IDR.1 | B | M | Reviewer (separate session from the D.IDR.2 builder) | Baseline pass plus one failing mutation per rule ID `IDR-GEN-1`, `IDR-GEN-2`, `REG-1` to `REG-13`, and one per reject condition inside `REG-2` | Coded | EG.IDR.2 | Pytest output at merged SHA and the local command and SHA; `unit` | Revert the PR | Every rule and every `REG-2` condition has a failing mutation test; the clean baseline passes from a clean checkout; the validator accepts this plan's own registry unchanged; merges only after the `D.IDR.5` record for its candidate head (N1); builder self-check up to 5 iterations |
| D.IDR.3 | The integrity linter checks scoped plans as strictly as 3.x plans and leaves 3.x results unchanged | Code + test | Platform Engineering | `scripts/lint-plan-integrity.py`, `tests/test_lint_plan_integrity.py` | D.IDR.1 | B | M | Reviewer (separate session from the D.IDR.3 builder) | Existing tests unchanged and passing; scoped copies of one 3.x fixture give the same errors after identifier normalisation; a scoped plan with rows but no phase heading fails | Coded | EG.IDR.3 | Pytest output; the one-time comparison output of Section 13; `unit` and `integration` | Revert the PR | Existing tests pass unmodified; the one-time comparison shows zero differences for 3.x plans; a scoped plan is no longer skipped; this plan passes the linter; merges only after the `D.IDR.5` record for its candidate head, because it changes a script that already runs in the required job (N1) |
| D.IDR.4 | CI runs the registry validator and the new tests inside the required `Fast validations` job without a classifier condition, and the new test files have a code owner | Config + code | Platform Engineering | `.github/workflows/ci.yml`, `.github/CODEOWNERS` | D.IDR.2, D.IDR.3 | B | M | Reviewer (separate session from the D.IDR.4 builder) | Named mutation PRs (ready for review, not draft), each must be red: a registry edit directly under `docs/`; a registry deletion directly under `docs/`; the same two in a subdirectory and in `docs/governance/`; a renumbered merged entry; a plan whose version is lowered; a validator edit that breaks one existing mutation test. A clean PR must be green. A `workflow_dispatch` run is red (no base). The `main` run log must show a count of plans and registries checked greater than zero | | Coded | EG.IDR.4 | CI runs on mutation branches and on the merged SHA; `integration` | Revert the PR; the revert pull request runs its own `ci.yml` without the step and can merge, so no branch protection change is needed | Step fails closed on each named mutation and passes on `main`; the owner authorized the two `.github/` files in a typed message naming the branch, the files and the push; the `D.IDR.5` record for the exact candidate head is merged first; builder self-check up to 5 iterations |
| D.IDR.5 | The validators, the contract and the CI wiring are attacked by an independent reviewer and security reviewer and hold | Review record | Reviewer | `docs/evidence/plan-id-registry/review-idr-<UTC date>.md` | D.IDR.2, D.IDR.3, D.IDR.4 | B | L | Security Reviewer | Attempts on validators: rewrite a merged entry by rename or move; alias spoofing; scope case tricks; duplicate keys, merge keys, anchors, tags and implicit typing; path traversal and symlinks; oversized input; base equal to head; ID in prose versus fenced code; cross-registry scope reuse; repointing `ID registry`; version downgrade. Attempts on CI wiring: classifier skip, empty input, deleted file, `continue-on-error`, step placed in a non-required job, draft pull request, push base | None (a review record advances no maturity state) | EG.IDR.5 | Review report with findings, fixes and attacks; `static` and `unit` | Findings fixed forward; the report is append-only | Every attack, result and residual risk recorded; zero open material findings; independent security pass present |

Tier note. The checks only reject and run as ordinary CI with no new credential,
trigger or trust boundary, so the planner assigns Tier B and states it so the
owner or reviewer can raise it (`AGENTS.md` Section 14: raising stands).
`D.IDR.4` edits `ci.yml` and `CODEOWNERS`, both security-controlling paths, so the
security pass of `D.IDR.5` covers it. D.IDR.4 merges only after the `D.IDR.5`
record for its candidate head exists.

## 7. Capability Maturity

Every material capability must be evaluated against all six cumulative states:

- **Specified:** present in the architecture.
- **Coded:** substantive source exists.
- **Declared:** GitOps manifests exist and are reachable from a parent application.
- **Reconciled:** an Argo CD `Application` exists in the target cluster.
- **Running:** desired workloads are available and Services have ready EndpointSlices.
- **Verified:** the unit-specific functional and failure tests pass with retained evidence.

### 7.1 Specified

This plan and the `D.IDR.1` contract. Not yet reviewed or approved.

### 7.2 Coded

`D.IDR.2` and `D.IDR.3` scripts and tests, and the `D.IDR.4` CI edits. None exist yet.

### 7.3 Declared

`N/A`: nothing runs in the cluster. The runtime is CI. Alternative proof: the
workflow file change reachable from `main` (`D.IDR.4`).

### 7.4 Reconciled

`N/A`: no Argo CD `Application`. Alternative proof: the CI run on the merged SHA.

### 7.5 Running

`N/A`: no workload or Service. Alternative proof: the CI step is green on `main`
(with a nonzero checked count) and red on each named mutation branch.

### 7.6 Verified

`EG.IDR.2`, `EG.IDR.3` and `EG.IDR.4` (tests and CI mutation runs) and `EG.IDR.5`
(review), with retained evidence bound to the merged SHA.

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required state | Effective maturity | Evidence |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- | --- | --- |
| Deterministic validation of Section 6 identifiers and scoped plans | No | No | N/A | N/A | N/A | No | `Verified` | `Not started` | None yet |

## 8. Technical Detail

### 8.1 Architecture and Ownership

- Two scripts, each with one reason to change: the new `lint-plan-registry.py`
  (identifiers) and the existing `lint-plan-integrity.py` (structure).
- `scripts/lint-plan-*.py` and `docs/governance/` already have a named owner in
  `.github/CODEOWNERS`; `D.IDR.4` adds the lines for the two test files and the
  evidence directory. These are ownership entries only: no review is required
  today (code-owner review off, 0 approvals).
- Version gate (Section 8.4, `REG-9`): the version in force is the standard's
  Version cell at base when its Status cell begins `ACTIVE`; when the Status cell
  begins `PENDING ACTIVATION`, it is the first `x.y.z` that follows the words
  `Version` in that Status text (the governing older version); anything else is an
  error. A plan new at head must declare a version not lower than the version in
  force; a plan that existed at base may not lower its version. A plan moved by
  `git mv` is not new: a path added at head whose Plan ID equals the Plan ID of a
  path deleted at head is treated as the same plan.
- Rejected alternatives: one combined validator (different reasons to change);
  validating registries only by diff (the append-only rule needs the base copy);
  a new workflow file (the existing required job already runs the plan linters).

### 8.2 State and Data Model

Registry `<plan-stem>-id-registry.yaml`. Loader: a strict loader on PyYAML's
event stream (`yaml.parse`) and `BaseLoader` composition, not `yaml.safe_load`
(`VERIFIED`, pass 1 and 2: `safe_load` accepts duplicate keys and merge keys and
turns `NO`/`ON`/dates into non-strings; a node-level composer cannot see an unused
anchor or an explicit tag). It rejects duplicate mapping keys, any anchor or alias
event, merge keys and explicit tags, resolves every scalar as a string, and
enforces the size caps. This plan's own registry is
a live example.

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
    superseded_by: D.AUTH.2   # optional; only on a withdrawn entry (REG-6)
assigned: {INGEST: VERIDEX-CHILD-PLAN}   # optional; scopes the parent assigns to a child plan
```

Claims index `docs/governance/plan-id-claims-index.yaml` (one line per claim,
append-only, strict loader): `- {scope: AUTH, plan: VERIDEX-EXAMPLE, registry: docs/example-plan-id-registry.yaml, status: active}`.

Cell grammars (defined in `D.IDR.1`): `Standard version` contains exactly one match
of the regular expression ``VERIDEX-PLAN-STANDARD`?\s*`?(\d+\.\d+\.\d+)`` (this
accepts the real spellings, with or without backticks around the name and the
number, `VERIFIED` against the 11 cells in `docs/`); zero or more than one match is
an error. `ID registry` is the first backticked repository path in the cell, or the
word `None` followed by optional prose. `Parent plan/register` is the first
backticked repository path; if it names a plan with an `ID registry` cell, that
registry is the parent registry; if it names anything else (a unit register, a
plan with `None`) there is no parent registry. Anything else is an error. Existing
3.x cells are never parsed by the registry validator.

### 8.3 API and Event Contracts

`python3 scripts/lint-plan-registry.py --base <sha> --head <sha>`. The script
discovers every plan that declares 4.0.0 or later and every `*-id-registry.yaml`
under `docs/` in the head tree and in the base tree, so a registry change or
deletion is always checked, whatever list of changed files the caller has. Exit 0
pass; any error prints one line per error citing a rule ID and exits 1. It prints
`checked <n> plans, <m> registries`.

`IDR-GEN-1`: `--base` is mandatory (developers pass `--base origin/main`); an
unresolvable base is an error; base equal to head while any plan or registry is
in scope is an error. Diffs use `git diff --no-renames --name-only -z`; names in
a table ID cell are ASCII only, a non-ASCII character in the first cell of a
Section 6 or 13 row is an error (N15).

`IDR-GEN-2`: a run that checks zero plans and zero registries exits 1, so a vacuous
green run cannot occur and the A1 end event cannot be met by a run that checked
nothing. The same applies to the extended integrity linter when called by the new
step with the discovered file list.

CI wiring (`D.IDR.4`), rule `CI-1`:
- The new step and the new test file run inside the `fast-validation` job (check
  name `Fast validations`, already a required context), with no `continue-on-error`
  and no separate job. The registry step has **no classifier `if:`**: it runs on
  every non-draft run of the job, because it discovers every plan and registry
  itself and costs well under a second. This removes the classifier hole of pass 2
  M1 (a registry directly under `docs/`). The integrity step keeps its existing
  condition. `classify-ci-changes.sh` is not edited, so only `ci.yml` and
  `CODEOWNERS` change (two `.github/` files).
- The step passes `--base` as the pull request base SHA, or `github.event.before`
  on push, and `--head` as `github.sha` (the merge commit, as the existing step
  uses), never `pull_request.head.sha`. On `workflow_dispatch` there is no base and
  the step fails closed. Local runs: `--base $(git merge-base origin/main HEAD)
  --head HEAD` on a branch (base-side trees are taken at the merge-base, so a
  registry added on `main` since branching is not seen as removed); after merge,
  `--base HEAD^ --head HEAD`.
- The new test file is in the pytest list.

Trust. The step runs under `pull_request` from the pull request's merge commit,
so a hostile PR could edit the validator. This plan accepts that (Section 3.2).

### 8.4 Transactions, Idempotency, and Ordering

Append-only base for `REG-6`: the tree at `--base`. A registry present at base
must exist at the same path at head with prior entries byte-identical; rename,
move, removal or replacement is an error (paths compared at the two trees). A
registry absent at base is new: accepted only if no other registry for the same
`plan` value exists in either tree, entries are numbered from 1 per scope and
kind, and every entry is `active` or a `withdrawn` placeholder inside a
contiguous run. A missing or unresolvable base is an error.

Rules, each with at least one mutation test:

1. `REG-1` The plan's `ID registry` path is repository-relative, under `docs/`,
   named `<plan-stem>-id-registry.yaml` where the stem is that of the plan that owns
   the registry, resolves inside the repository with no symlink leaving it, and
   exists. Model for children: a child plan claims only in its parent's registry;
   its own `ID registry` cell names the parent's registry (the stem rule applies
   to the parent), and the parent registry's `assigned` field gives the child its
   scopes (`REG-12`).
2. `REG-2` The registry parses with the strict loader and each reject condition has
   its own test: (a) more than 2000 entries or 256 KiB; (b) unknown key; (c)
   duplicate key; (d) anchor, alias, merge key or tag; (e) a scope slug outside
   `[A-Z][A-Z0-9]{1,15}`; (f) an entry whose scope is not in `scopes`; (g) a
   non-string scalar (`NO`, `ON`, a date) in any value.
3. `REG-3` Identifiers are `D.<SCOPE>.<n>` or `EG.<SCOPE>.<n>` with a positive
   integer, unique, never reused after withdrawal.
4. `REG-4` Within a scope and kind, numbers are contiguous from 1 except for
   `withdrawn` entries.
5. `REG-5` Every `D`/`EG` row and every identifier cited in the plan outside fenced
   code blocks is an `active` entry of the plan's own registry or of the registry
   named by its `Parent plan/register`; a cited `withdrawn` identifier is an
   error. Example identifiers inside fenced code are not citations.
6. `REG-6` Append-only against the base (rules above); a scope is never removed.
7. `REG-7` `alias_of` matches `D<n>` or `EG<n>` and is unique; a 4.x plan has no
   new `D<n>`/`EG<n>` row. Deleting a 4.x plan, or moving it to a path that makes
   `claimed_by` unresolvable, is an error (a plan is never deleted while its
   registry exists; a move updates `claimed_by` by a supersede, `REG-6`).
8. `REG-8` A plan that declares standard 4.0.0 or later names a registry in
   `ID registry`; `None` or a missing field is an error.
9. `REG-9` Version gate (Section 8.1), with the transition: a plan that moves from a
   3.x to a 4.x version at head may change its `ID registry` cell from absent or
   `None` to a path exactly once, and must then register an `alias_of` for every
   `D<n>`/`EG<n>` row it had at base (`REG-13`). A plan with no parseable
   `Standard version` cell that has scoped rows or a registry is an error.
10. `REG-10` Scopes and identifiers are unique across all registries in the head
    tree: a scope or identifier registered in two registries is an error.
11. `REG-11` Binding: a registry's `plan` equals the Plan ID of the plan that names
    it; each entry's `claimed_by` resolves to that plan's path or to a child plan
    assigned the scope (`REG-12`). A plan's Plan ID does not change relative to
    base; its `ID registry` value changes only by the `REG-9` transition.
12. `REG-12` A child plan claims identifiers only in a scope that the parent
    registry's `assigned` field assigns to the child's Plan ID, never in a scope
    owned by another plan.
13. `REG-13` Claims index and correction path. (a) Every scope in every registry
    has exactly one `active` line in `docs/governance/plan-id-claims-index.yaml`
    naming that registry; the index is append-only. Because every new scope
    appends a line at the end of one file, two pull requests from one base that
    both claim a scope conflict textually in git, so the second rebases and sees
    the first claim (the race cannot land silently when the lines are appended at
    the end; the contract requires appending there). (b) Correction: the one
    allowed change to a merged registry entry is `status: active` to `withdrawn`
    with `superseded_by` naming an `active` replacement (or null when none), every
    other field byte-identical; a merged index line may change only from `active`
    to `withdrawn`, which frees nothing: the scope string stays reserved and
    `REG-10` ignores a withdrawn claim only for uniqueness of the replacement
    scope, never for reuse of an identifier. A plan migrating from 3.x registers an
    `alias_of` for every base `D<n>`/`EG<n>`.
    What cannot be prevented: with `strict: false`, a claim line inserted away from
    the end can merge cleanly with another, leaving two active claims on `main`.
    `REG-10` is then red on every plan pull request until a repair pull request
    withdraws the later claim and its entries and re-registers under a new scope;
    that repair is allowed by (b), its own merge commit passes, and it needs no
    branch protection change. The first-merged claim wins.
13. `INT-1` A plan with a scoped `D`/`EG` row is no longer skipped: it gets the
    existing contiguity (per scope), dependency, cycle, phase-ownership,
    gate-coverage and invariant checks. A scoped plan with rows but no phase
    heading is an error. For a 3.x plan the output is unchanged (`EG.IDR.3`).

Reviewer duties: identifiers claimed by a reviewed change before being referenced;
alias history; scope ordering and no phase encoding (Section 1.1).

Concurrency: see `REG-13`.

### 8.5 Runtime and Capacity Model

A few small files, well under a second per run (`ASSUMED`; measured at
`D.IDR.2`). Caps: 2000 entries and 256 KiB per registry (about 1500 entries at 160 bytes, so the entry cap is the binding one); at the cap a new scope goes in a new registry.

### 8.6 Immutable, Idempotent, and Repeatable Delivery

- Immutable: registry entries append-only; dependencies are the pinned set in
  `scripts/requirements-lint.txt` (`pyyaml==6.0.2`; re-read at build). No new
  dependency.
- Idempotent: the scripts only read files and git objects.
- Repeatable: `python3 scripts/lint-plan-registry.py --base $(git merge-base origin/main HEAD) --head HEAD`,
  `python3 scripts/lint-plan-integrity.py <plan>` and
  `python3 -m pytest -q tests/test_lint_plan_registry.py tests/test_lint_plan_integrity.py`
  from a clean checkout with history.

### 8.7 Agent-Team Loop Charter

`Not applicable`: the Agent-Team profile is not used. The Section 9 hardening
loop applies with its default of five independent review passes; builder, Tier 2
reviewer and security reviewer run in separate sessions.

Label material claims `VERIFIED`, `DOCUMENTED`, `ASSUMED`, or `UNKNOWN`.

## 9. Failure Model

| Failure | Durable state | Caller result | Retry/recovery owner | Reconciliation | Alert threshold |
| --- | --- | --- | --- | --- | --- |
| Validator false reject | PR branch; blocks merging of every plan pull request (the step is in the required `Fast validations` job) | CI red on a good PR | Platform Engineering | Fix forward or revert in a pull request; that pull request runs its own `ci.yml`, so it can merge with no protection change | Any false reject |
| Validator false accept | `main` if unnoticed | A bad registry merges | Reviewer | Add a mutation test; correct by a new entry (append-only) | Any escape |
| Base cannot be resolved | None | `IDR-GEN-1` / `REG-6` fails closed | Platform Engineering | Fix the checkout depth | Any occurrence |
| Run checks nothing | None | `IDR-GEN-2` fails | Platform Engineering | Fix the discovery | Any occurrence |
| Registry change skipped by a condition | PR branch | The step has no condition; caught by the `CI-1` mutation PRs | Platform Engineering | Remove the condition | Any occurrence |
| Registry renamed, moved or removed | PR branch | `REG-6` fails | PR author | Restore it | Any occurrence |
| A 3.x plan result changes | PR branch | Existing unchanged tests fail (the byte-identical comparison is one-time, `EG.IDR.3`) | PR author | Revert the integrity change | Any test failure |
| A hostile PR edits the validator | PR branch | Not detected; ownership metadata only | Repository owner | Exception C closure (sibling plan) | n/a (Section 15) |
| Two claims of one scope merged (index line not at the end) | `main` | `REG-10` red on every plan PR | Repository owner, PR author | Repair PR withdraws the later claim by `REG-13(b)` and re-registers; first-merged claim wins | Any `main` failure |

## 10. Observability and SLOs

| SLI | SLO/threshold | Measurement | Alert | Dashboard |
| --- | --- | --- | --- | --- |
| Registry check on `main` | 100% green, checked count greater than zero | The `Fast validations` result on `main` and the step's `checked n plans, m registries` line | A red `main` run is fixed forward | GitHub Actions |
| Mutation coverage | Every rule ID and `REG-2` condition has a failing test | Pytest count | A rule with no test | CI log |

No cluster metrics apply. The 3.x byte-identical comparison is a one-time check.

## 11. Security and Privacy

- Authentication and authorization: the validators grant nothing; the `.github/`
  edits in `D.IDR.4` need the owner's typed authorization naming the files.
- Tenant isolation, network, secrets: not applicable.
- Abuse controls: strict loader (Section 8.2), size caps, repository-relative paths
  (no `..`, no absolute path, no symlink leaving the repository), git object names
  validated as 40 hex characters and passed as arguments, never through a shell.
- Audit/custody: append-only registry; `REG-6` and `REG-10` as integrity checks.
- Known gap (Section 3.2): a hostile pull request can run its own copy of the
  validator; CODEOWNERS is ownership metadata only until exception C closes.

## 12. Migration and Compatibility

- Order: contract (`D.IDR.1`), validators (`D.IDR.2`, `D.IDR.3`), CI-wiring
  candidate (`D.IDR.4`), review (`D.IDR.5`), then merge of `D.IDR.4`.
- Mixed-version behaviour: 3.x plans keep 3.x behaviour; a plan is checked when it
  declares 4.0.0 or later (or, being new, must declare at least the version in
  force).
- No database, API or event change; no backfill; each pull request reverts
  cleanly.

## 13. Exit Gates

| ID | Assertion | D/invariant | Maturity transition | Method/command | Proof class | Pass threshold | Evidence | Validity/revalidation triggers | Result |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| EG.IDR.1 | Every deterministic Section 6 bullet maps to a rule ID or an A3 entry, and the cell grammars are defined | D.IDR.1 | Specified | Static review of the contract against standard Sections 6 and 11, Section 1.1 and Section 8.4 | static | Zero unmapped bullets; grammars for the three cells, the claims index, the supersede transition and the parent/child model present | `docs/governance/plan-id-registry-contract.md` | Standard Section 6 or 11 change; contract change | `PENDING` |
| EG.IDR.2 | The registry validator accepts a clean registry, including this plan's, and rejects a mutation of each rule and each `REG-2` condition | D.IDR.2 | Coded | `python3 -m pytest -q tests/test_lint_plan_registry.py`; `python3 scripts/lint-plan-registry.py --base $(git merge-base origin/main HEAD) --head HEAD` | unit | Baseline passes; one failing mutation per `IDR-GEN-1`, `IDR-GEN-2`, `REG-1` to `REG-13` and per `REG-2` condition, each citing its ID; this plan's registry passes unchanged | Pytest output and the command with SHA | Validator or contract change | `PENDING` |
| EG.IDR.3 | The integrity linter checks scoped plans, passes this plan, and leaves every 3.x result byte-identical (checked once) | D.IDR.3 | Coded | For each `docs/**/*.md` at `--base` that has no scoped `D.`/`EG.` row: run the base-commit script (`git show <base>:scripts/lint-plan-integrity.py`) and the new script, capture stdout, stderr and exit code, and compare bytes; separately, for each scoped copy of the 3.x fixture, compare errors after normalising `D.X.n`/`EG.X.n` to `Dn`/`EGn` | integration | Zero test edits to existing cases; zero byte differences; scoped fixture no longer skipped; this plan passes | Pytest output and the comparison transcript | Linter change | `PENDING` |
| EG.IDR.4 | The CI step runs in the required job with no `continue-on-error`, fails closed on each named mutation, passes on `main` with a nonzero checked count, and the new test files have code owners | D.IDR.4 | Coded | Mutation PRs listed in `D.IDR.4`; parse of `ci.yml` at the merged SHA for the step's job name and absence of `continue-on-error`; dated `gh api repos/{owner}/{repo}/branches/main/protection` read showing `Fast validations` among required contexts; grep of `ci.yml` for trigger `pull_request`, `permissions: contents: read`, `--base`; `gh api repos/{owner}/{repo}/codeowners/errors` | integration | Red on every named mutation, green on `main`; the step is in the job named `Fast validations`; that context is required; no `continue-on-error`; zero CODEOWNERS errors; authorization reference recorded; a determinism test (no network, no clock, same output twice) passes. Minimum independence tier 2 | CI run links, API outputs, owner authorization reference | Workflow, classifier or CODEOWNERS change | `PENDING` |
| EG.IDR.5 | An independent reviewer and security reviewer attacked the validators, the contract and the CI wiring and no material finding is open | D.IDR.5 | None | Review record per Section 9 of the standard | static | Every attack, result and residual risk recorded; zero open material findings. Minimum independence tier 2 (a different model or an external reviewer) | `docs/evidence/plan-id-registry/review-idr-<UTC date>.md` | Any validator or wiring change after the review | `PENDING` |

## 14. Rollback

### 14.1 Triggers and Authority

A false reject, an escaped invalid input, or a changed 3.x result. The repository
owner authorizes the revert.

### 14.2 Application and GitOps Reversal

Revert the offending pull request. The step lives in the required `Fast
validations` job, so a false reject blocks plan pull requests; the revert or
fix-forward pull request runs its own `ci.yml` and can merge without any branch
protection change. Reverting `D.IDR.4` alone leaves the validators unused;
reverting `D.IDR.2` or `D.IDR.3` first requires reverting `D.IDR.4`.

### 14.3 Database and Data Handling

None. A registry entry merged by mistake is corrected by `REG-13(b)`: withdraw it and register a replacement.

### 14.4 Event, Workflow, and Object Handling

None. CI runs in flight finish on the old workflow.

### 14.5 Rollback Verification

After a revert, `python3 -m pytest -q tests` and the remaining linters pass on the
reverted tree. A revert of `D.IDR.3` repeats the `EG.IDR.3` comparison. If exception
A1 had already ended, a revert needs a new ledger exception row first. Reverting also removes the claims index use; entries already merged stay.

## 15. Residual Risks and Deferred Work

| Risk/work | Severity | Temporary control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |
| Exception A's end condition names a deliverable of a closed packet, and the first proposed successor left rules uncovered | High | Section 1.1 inventory and the consolidated proposed row; the owner merges it or decides otherwise | Repository owner | Before this plan is approved | Owner decision |
| A3 rules (register rows, roll-up, Section 11 remainder, Sections 9/14/18 outside the gated chain) stay review-enforced | Medium | Named continuing exception, end 2027-01-31 (owner-approved, relayed) or a 4.1.0 change with validators | Repository owner | 2027-01-31 | Deferred |
| Proposed row O84 (split) is not merged; if it never merges the review count restarts from the closed packet's cap | Medium | Authority `DOCUMENTED` only; no `.github/` step runs before the owner's typed authorization | Repository owner | Before approval | Owner action |
| A hostile PR can edit the validator and pass itself (Section 3.2); CODEOWNERS is ownership metadata only (code-owner review off, 0 approvals, `VERIFIED` 2026-10-19T15:12Z) | Medium | Independence needs branch protection | Repository owner | Exception C expiry 2026-12-11 | Sibling plan independent-review deliverable |
| `D.IDR.4` is a `.github/` edit (two files) | Medium | Own pull request; waits for the owner's typed message naming branch, files and push | Repository owner | At `D.IDR.4` | Owner action |
| Identifier claim-before-reference ordering and alias history are reviewer duties | Low | Plan reviewer checks them | Reviewer | Ongoing | Deferred |
| Existing 3.x plans are not registry-backed | Low | Historical plans stay as they are | Platform Engineering | Next plan revision | Deferred |
| Registry entries withdrawn by `REG-13(b)` stay in the registry forever; a registry at its size cap cannot grow | Low | New scope goes in a new registry | Platform Engineering | Deferred | Deferred |
| Later maintenance of a validator needs a new review loop | Low | Stated; the sibling plan's gate covers its own validators only | Repository owner | First change | Deferred |

## 16. Evidence Manifest

| Evidence | D/EG | Plan revision | Proof class | Tested commit | Image digest | Target identity | UTC window | Captured by | Commands | SHA-256/immutable ID | Retention | Result | Limitations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| None yet | D.IDR.1 to D.IDR.5, EG.IDR.1 to EG.IDR.5 | 2 | static | Not yet verified | N/A | Not applicable | Not yet | Not yet | Not yet | Not yet | Repository history | `PARTIAL` | Plan only; no build has started |

### Closure Readiness and Verdict Reference

- Mandatory Exit Gates: all `PENDING`
- Required capability maturity: not met
- Rollback viability: not yet tested
- Residual-risk authorization: not yet requested
- Evidence Manifest: incomplete
- Readiness: `OPEN`
- Closure record: Not yet created
- Closure verdict/UTC/approver: Not yet
