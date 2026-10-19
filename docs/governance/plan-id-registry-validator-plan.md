# Plan ID Registry and Scoped-Plan Validator Plan

## Document Control

| Field | Value |
| --- | --- |
| Status | `DRAFT` |
| Plan ID | `VERIDEX-PLAN-ID-REGISTRY` |
| Plan revision | `1` |
| Standard version | `VERIDEX-PLAN-STANDARD` `4.0.0` (`ACTIVE` from the merge of pull request #684, `VERIFIED`: standard Document control, `origin/main` `d643602e`; gate-ledger rows O82 and O83) |
| Owner | Platform Engineering |
| Approver | `Pending` (adversarial Tier 2 plan review, then the repository owner) |
| Created | 2026-10-19 |
| Last revised | 2026-10-19 |
| Target | GitHub repository `veridexaicom-source/Veridex-Platform` (repository files and CI only; no cluster target) |
| Governing decisions | Root `AGENTS.md`; `docs/plan-and-phase-standard.md` Sections 6, 11 and 13.1; gate-ledger rows O82 (activation; scoped exceptions A, B, C) and O83; proposed row O84 (split of the closed packet; pull request #687, not yet merged, `UNKNOWN` until it merges) |
| Parent plan/register | None. Sibling plan: `docs/governance/review-record-gate-plan.md` (`VERIDEX-REVIEW-RECORD-GATE`). No dependency in either direction (Section 2). |
| ID registry | `docs/governance/plan-id-registry-validator-plan-id-registry.yaml` (scope `IDR`) |
| Supersedes | Part of the closed packet `VERIDEX-PLAN-STANDARD-4-VALIDATORS` (revisions 1 to 2.4, pull request #679, stopped at `BLOCKED_REVIEW_CAP` at review pass 5; its history is a record, not edited). Its reviews: `docs/evidence/plan-standard-4-validators/plan-review-va1-pass1-2026-10-19.md` to `plan-review-va1-pass5-2026-10-19.md` (also at commit `0df6f61d` on `feat/wip-plans`). This plan starts a fresh review count at revision 1 (owner-approved split, proposed row O84). |

Planner role: planning agent. This plan is a proposal. It is not `Specified`
until the adversarial Tier 2 plan review in `AGENTS.md` (Agent Roles) closes
every finding or reaches the review cap, and the owner approves it. Nothing in
it authorizes a build step, a `.github/` change, or a merge.

# Phase IDR-1 — Plan ID registry and scoped-plan validation

## 1. Objective

Machine-enforce the standard's Section 6 identifier rules and the structure
checks that depend on them, so that the Section 6 part of scoped exception A
(gate-ledger row O82, item 2) can end.

After this plan, for every plan that declares standard 4.0.0 or later, CI
rejects: an unregistered or unknown scope, an unregistered, duplicated, reused,
renumbered or removed `D.<SCOPE>.<n>` / `EG.<SCOPE>.<n>` identifier, a gap in a
scope that is not a `withdrawn` registry entry, a registry rewritten after
merge, a new 3.x-format `D<n>`/`EG<n>` identifier, and (through the extended
integrity linter) broken dependencies, cycles, phase ownership or Exit Gate
coverage in a scoped plan. A conforming plan is accepted and every 3.x plan
gives the same result as before.

What this plan machine-enforces, and what it does not (`VERIFIED` by reading the
standard Sections 6 and 11 on `origin/main`):

- Enforced: Section 6 bullets on scoped IDs, registered scopes, registry fields,
  immutability, no reuse or renumbering, contiguity within a scope, 3.x
  identifiers recorded as aliases, no new 3.x-format identifiers; dependencies
  that point to the same or an earlier phase, no cycles, every deliverable in
  one phase and covered by an Exit Gate, every Exit Gate mapped.
- Not enforced here: that an identifier was claimed "through a reviewed change
  before it is referenced" (a time ordering a script cannot prove: reviewer
  duty); register rows and links for expanded units; packet-to-parent Exit Gate
  roll-up; Section 11 evidence fields and PR maturity claims beyond what
  existing linters check; and all of Sections 9, 14 and 18 (review loops), which
  are the sibling plan's subject for its own validators and stay review-enforced
  for every other 4.x packet.

Proposed restatement of exception A's end condition (a proposal for the owner;
this plan edits no ledger). Row O82 ties exception A to the last deliverable of
the closed packet, which no longer exists. Proposed successor row text:

"Scoped exception A of row O82 is restated and split. A1 (standard Section 6 and
the plan-structure rules that depend on it) ends when deliverable `D.IDR.4` of
`VERIDEX-PLAN-ID-REGISTRY` merges and the CI check it wires has a green run on
`main`. A2 (the rules of Sections 9, 14 and 18, and Section 11 enforcement of
them) ends, for the gated chain of `VERIDEX-REVIEW-RECORD-GATE`, when that
plan's workflow deliverable (the protected gate workflow) merges and its gate has a green run on `main`; for
every other 4.x packet those rules stay review-enforced, under a continuing
exception with affected Exit Gates none, until a deliberate standard change
(4.1.0) extends the record format repository-wide and updates
`docs/build-workflow.md`, or a builder-proposed expiry of 2027-01-31, whichever
is earlier. The expiry 2026-12-11 and the checkpoint 2026-11-20 of row O82 stay
for A1 and for A2's gated chain. At the checkpoint, A1 is on track when
`D.IDR.1`, `D.IDR.2` and `D.IDR.3` are merged and `D.IDR.5` has a recorded
review; A2 is on track as stated in the sibling plan. Nothing happens
automatically at an expiry: the owner extends or rolls back by a new row.
Rollback: supersede this row."

The wording uses "or" for the checkpoint test where the earlier packet's draft
used "and"; the on-track test above is a conjunction of listed states, stated
once (pass 5 NB9).

Schedule (all dates `ASSUMED` planner estimates; the 2026-11-20 checkpoint and
the 2026-12-11 expiry are the ledger's):

| Slot | Date | Content |
| --- | --- | --- |
| S1 | by 2026-10-30 | Plan review closed, owner approval |
| S2 | by 2026-11-03 | `D.IDR.1` contract merged |
| S3 | by 2026-11-13 | `D.IDR.2` and `D.IDR.3` merged |
| S4 | by 2026-11-18 | `D.IDR.5` review recorded (checkpoint state, two days early) |
| S5 | 2026-11-20 | Ledger checkpoint |
| S6 | by 2026-11-25 | `D.IDR.4` merged with a green run on `main` (needs the owner's typed `.github/` authorization) |
| Slack | 2026-11-26 to 2026-12-11 | Two weeks |

## 2. Preconditions and Dependencies

- Standard 4.0.0 is `ACTIVE` and its exceptions A, B and C are the live ones —
  `VERIFIED` by reading rows O82 and O83 on `origin/main`. O79 is history and is
  not cited as governing.
- Proposed row O84 (pull request #687) records the split. Until the owner merges
  it, this plan's authority for the split is `DOCUMENTED` only (the owner's
  pasted message relayed to the planner, 2026-10-19, `UNKNOWN` whether typed).
- `scripts/lint-plan-integrity.py` skips any plan without `| D<n> |` rows:
  `D_ROW_RE` and `EG_ROW_RE` are anchored on `D` followed by digits —
  `VERIFIED` by reading the script on `origin/main`. Scoped plans are therefore
  unchecked today; `D.IDR.3` closes that. Until then this plan's own
  deliverable, gate and dependency consistency is hand-checked by the plan
  reviewer (allowed by exception A).
- Registry bootstrap. This plan's registry is committed with the plan and
  hand-checked against the rules of Section 8.4 by the plan reviewer;
  `EG.IDR.2` requires the finished validator to accept it unchanged.
- `.github/workflows/ci.yml` runs on `pull_request` (`opened`, `synchronize`,
  `reopened`, `ready_for_review`) and push to `main`. Its plan steps run under
  `if: steps.filter.outputs.all == 'true' || steps.filter.outputs.plan == 'true'`
  and the "Validate changed plans and phases" step runs the template and
  integrity linters over changed `docs/**/*.md` (`VERIFIED`, `origin/main`).
  `.github/scripts/classify-ci-changes.sh` sets `plan` for `docs/*.md`,
  `docs/governance/*`, `scripts/lint-plan-integrity.py` and its test (`VERIFIED`).
- `.github/CODEOWNERS` covers `/scripts/lint-plan-*.py` and `/docs/governance/`
  but not `tests/test_lint_plan_integrity.py` or the new test (`VERIFIED`).
- Branch protection on `main` (`VERIFIED` by the earlier packet's pass 4 reader,
  2026-10-19 ~11:20 UTC; this planner did not re-read it): `strict: false`, 9
  required contexts, code-owner review off, 0 required approvals,
  `enforce_admins: true`. Whether these still hold is `UNKNOWN` until read.
- Dependencies between the sibling plans: none. This plan needs nothing from
  `VERIDEX-REVIEW-RECORD-GATE`, and that plan needs nothing from this one
  (Plan B reads its own registry as data and does not require the registry
  validator). The owner may therefore schedule them in parallel.
- No dependency on any cluster component.

## 3. Scope

### 3.1 In Scope

- A contract document for the registry format and the rules `GEN-1`, `REG-1` to
  `REG-8` and `INT-1`.
- A registry validator `scripts/lint-plan-registry.py` with tests.
- Scoped-plan support in `scripts/lint-plan-integrity.py` with 3.x results
  unchanged (one-time byte-identical check).
- Minimal CI wiring: the validator and its tests in the existing plan job of
  `ci.yml`, the classifier line, and CODEOWNERS lines for the new test.
- An independent adversarial review record of the validators.

### 3.2 Out of Scope

- Everything about review records, review loops, caps and budgets, the
  `pull_request_target` gate and the independent-review gap (exception C): the
  sibling plan `VERIDEX-REVIEW-RECORD-GATE`.
- Editing the standard, the ledger, `docs/build-workflow.md` or `AGENTS.md`.
- Migrating 3.x plans to scoped identifiers.
- Defending against an adversarial pull request that edits the validator to pass
  itself. The check runs the pull request's own copy of the scripts under
  `pull_request` (see Section 8.3); only honest mistakes are caught. Protection
  against a hostile change to a validator is independent code-owner review,
  which is exception C and the sibling plan's subject.
- Any cluster or runtime change.

### 3.3 Prohibited Shortcuts

- No skip flag, no default for a missing field, no "no base" mode.
- Results for 3.x plans MUST NOT change.
- No network or wall clock; no YAML loader that builds objects.
- No `.github/` edit or merge without the owner's typed authorization naming the
  branch, the exact file(s) and the push (`AGENTS.md` Sections 12 and 16).

## 4. Processes Activated

| Process | Owner | Trigger | Inputs | Outputs | Failure destination | Change |
| --- | --- | --- | --- | --- | --- | --- |
| IDR-P1 Registry validation | GitHub Actions (`ci.yml` plan job) | Pull request or push to `main` that changes a plan, a registry, or the validator files | Plan, registry, registry at the base commit | Pass or fail | PR author | `NEW` |
| IDR-P2 Scoped plan integrity | GitHub Actions (`ci.yml` plan job) | Pull request that changes a plan | Plan text | Pass or fail of `lint-plan-integrity.py` | PR author | `MODIFIED` |
| IDR-P3 Validator review | Reviewer in a separate session | `D.IDR.2` and `D.IDR.3` candidate | Validators, tests, contract | Review record `D.IDR.5` | Builder | `NEW` |

## 5. Invariants

1. A validator is read-only, deterministic, network-free and wall-clock-free.
2. A missing, malformed or ambiguous input is an error, never a pass.
3. Results for a 3.x plan do not change.
4. Registry entries are append-only: never changed, renumbered, renamed, moved or
   removed once merged.
5. The validators only reject; they widen no role's permissions.

## 6. Deliverables

| ID | Outcome | Type | Owner | Repository path | Depends on | Risk tier | Model class | Gate-test owner | Tests | Maturity transition | Exit Gate | Evidence | Rollback | Closure condition |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| D.IDR.1 | The registry format and every checked rule are defined in one contract | Contract | Platform Engineering | `docs/governance/plan-id-registry-contract.md` | None | B | M | Reviewer (separate session from the D.IDR.1 author) | Static review that each rule in Section 8.4 has one rule ID in the contract and each Section 6 bullet is mapped or listed as a reviewer duty | Specified | EG.IDR.1 | Contract at merged SHA; `static` | Revert the PR | Every Section 6 bullet maps to a rule ID or a reviewer duty; no bullet is unmapped |
| D.IDR.2 | A registry validator rejects plans and registries that break the Section 6 identifier rules | Code + test | Platform Engineering | `scripts/lint-plan-registry.py`, `tests/test_lint_plan_registry.py` | D.IDR.1 | B | M | Reviewer (separate session from the D.IDR.2 builder) | Baseline pass plus one failing mutation per rule `GEN-1`, `REG-1` to `REG-8` (including rename, move and removal of a base registry, a brand-new registry, example IDs in fenced code, a child plan citing a parent registry) | Coded | EG.IDR.2 | Pytest output at merged SHA; `unit` | Revert the PR | Every rule has a failing mutation test; the clean baseline passes from a clean checkout; the validator accepts this plan's own registry unchanged |
| D.IDR.3 | The integrity linter checks scoped plans as strictly as 3.x plans and leaves 3.x results unchanged | Code + test | Platform Engineering | `scripts/lint-plan-integrity.py`, `tests/test_lint_plan_integrity.py` | D.IDR.1 | B | M | Reviewer (separate session from the D.IDR.3 builder) | Existing tests unchanged and passing; scoped copies of one 3.x fixture give the same errors as the original for every existing mutation test; a scoped plan with rows but no phase heading fails | Coded | EG.IDR.3 | Pytest output; one-time before-and-after linter output over every plan in `docs/`; `unit` and `integration` | Revert the PR | Existing tests pass unmodified; the one-time run is byte-identical for 3.x plans; a scoped plan is no longer skipped; this plan passes the linter |
| D.IDR.4 | CI runs the registry validator and the new tests on every relevant pull request, and the new test file has a code owner | Config + code | Platform Engineering | `.github/workflows/ci.yml`, `.github/scripts/classify-ci-changes.sh`, `.github/CODEOWNERS` | D.IDR.2, D.IDR.3, D.IDR.5 | B | M | Reviewer (separate session from the D.IDR.4 builder) | A pull request with a registry mutation fails the new step; a clean pull request passes; a change to the validator or its test sets the `plan` classifier output; the new test appears in the pytest list; delete-one-line mutation on the new CODEOWNERS entries is caught by review (no CI test; stated) | Coded | EG.IDR.4 | CI runs on a mutation branch and on the merged SHA; `integration` | Revert the PR (the check is not a required status check, so no owner order is needed) | The step fails closed on each mutation and passes on `main`; the owner authorized the three `.github/` files in a typed message naming the branch, the files and the push |
| D.IDR.5 | The validators and contract are attacked by an independent reviewer and hold | Review record | Reviewer | `docs/evidence/plan-id-registry/review-idr-<UTC date>.md` | D.IDR.2, D.IDR.3 | B | L | Security Reviewer | Attempts: rewrite a merged entry through rename or move; alias spoofing; scope case tricks; YAML anchors, merge keys, tags and duplicate keys; path traversal and symlinks in the registry path; oversized input; base equal to head; an ID in prose versus in fenced code; a scoped plan skipped by the linter | None (a review record advances no maturity state) | EG.IDR.5 | Review report with findings, fixes and attacks; `static` and `unit` | Findings fixed forward; the report is append-only | Every attack, result and residual risk recorded; zero open material findings |

Tier note. The work changes governance validators, which are security-controlling
paths (`AGENTS.md` Section 14), but the checks only reject and run as ordinary
CI, with no new credential, workflow trigger or trust boundary. The planner
assigns Tier B and states it so the owner or the plan reviewer can raise it
(`AGENTS.md` Section 14: raising stands). D.IDR.5 uses Class L.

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
and red on each mutation branch.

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
- `scripts/lint-plan-*.py` and `docs/governance/` already have a code owner in
  `.github/CODEOWNERS`; `D.IDR.4` adds the two test files.
- Version gate: a plan is checked under these rules only when its Document
  control declares `VERIDEX-PLAN-STANDARD` 4.0.0 or later; every other plan keeps
  3.x behaviour (Invariant 3).
- Rejected alternatives: one combined validator (different change reasons);
  validating registries only by diff in CI (the append-only rule needs the base
  copy, so the validator takes a base itself); a new workflow file (the existing
  plan job already runs these linters, so wiring there is the smaller change).

### 8.2 State and Data Model

Registry `<plan-stem>-id-registry.yaml`, safe-loaded (no object construction, no
anchors or merge keys, duplicate keys rejected). This plan's own registry is a
live example.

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

### 8.3 API and Event Contracts

`python3 scripts/lint-plan-registry.py --base <sha> <plan paths...>`. Exit 0 pass;
any error prints one line per error citing a rule ID and exits 1. Plan and
registry files are read from the working tree; the base copy of the registry is
read with `git show <base>:<path>`.

`GEN-1`: `--base` is mandatory (developers pass `--base origin/main`); an
unresolvable base is an error; base equal to head while any plan or registry is
in scope is an error. Diffs use `git diff --no-renames --name-only -z`.

CI inputs: the existing plan step's `BASE_SHA` (the pull request base SHA, or
`HEAD^` on push) and the head SHA, exactly as the existing integrity step passes
them. Full history is needed so the base resolves; a base that does not resolve
fails the step.

Trust. The step runs under `pull_request` from the pull request's merge commit,
so a hostile PR could edit the validator. This plan accepts that: it protects
against honest errors (Section 3.2). A reviewer-visible edit to
`scripts/lint-plan-*.py` already needs the code owner named in CODEOWNERS; real
independence needs branch protection (exception C), owned by the sibling plan.

### 8.4 Transactions, Idempotency, and Ordering

Append-only base for `REG-6`: the tree at `--base`. A registry that exists at
base must exist at the same path at head with its prior entries byte-identical;
rename, move, removal or replacement is an error (paths are compared at the two
trees; rename detection is not trusted). A registry path absent at base is a new
registry: accepted only when no other registry for the same `plan` value exists
at base, entries are numbered from 1 per scope and kind, and every entry is
`active` or a `withdrawn` placeholder inside a contiguous run. A missing or
unresolvable base is an error.

Rules, each with at least one mutation test:

1. `REG-1` The plan's `ID registry` path is repository-relative, under `docs/`,
   named `<plan-stem>-id-registry.yaml` (a child plan that claims no identifier
   may name its parent's registry, read-only), resolves inside the repository
   with no symlink leaving it, and exists.
2. `REG-2` The registry parses (cap 2000 entries); keys are known; no duplicate
   keys, anchors or merge keys; scope slugs match `[A-Z][A-Z0-9]{1,15}`; every
   entry's scope is in `scopes`.
3. `REG-3` Identifiers are `D.<SCOPE>.<n>` or `EG.<SCOPE>.<n>` with a positive
   integer, unique, never reused after withdrawal.
4. `REG-4` Within a scope and kind, numbers are contiguous from 1 except for
   `withdrawn` entries.
5. `REG-5` Every `D`/`EG` row and every identifier cited in the plan outside
   fenced code blocks is an `active` entry of the plan's own registry, or of the
   registry named by its `Parent plan/register` (read-only). A cited `withdrawn`
   identifier is an error. Example identifiers inside fenced code are not
   citations.
6. `REG-6` Append-only against the base (rules above); a scope is never removed.
7. `REG-7` `alias_of` matches `D<n>` or `EG<n>` and is unique; a 4.x plan has no
   new `D<n>`/`EG<n>` row. That the alias existed in history is a reviewer duty.
8. `REG-8` A plan that declares standard 4.0.0 or later names a registry in
   `ID registry`; `None` or a missing field is an error.
9. `INT-1` A plan with a scoped `D`/`EG` row is no longer skipped: it gets the
   existing contiguity (per scope), dependency, cycle, phase-ownership,
   gate-coverage and invariant checks. A scoped plan with rows but no phase
   heading is an error. For a 3.x plan the output is unchanged (shown once at
   `EG.IDR.3`).

Reviewer duties: that an identifier was claimed by a reviewed change before it
was referenced; that an alias existed in the plan's history.

Concurrency: two pull requests adding entries under one scope conflict textually;
the second rebases and the validator on the rebased branch and on `main` catches
any duplicate or gap.

### 8.5 Runtime and Capacity Model

A few small files, well under a second per run (`ASSUMED`; measured at
`D.IDR.2`). Input caps: registry 2000 entries, 64 KiB per file.

### 8.6 Immutable, Idempotent, and Repeatable Delivery

- Immutable: registry entries append-only; dependencies are the pinned set in
  `scripts/requirements-lint.txt` (`pyyaml==6.0.2`, `VERIFIED` earlier at
  `3a75f03`; re-read at build). No new dependency.
- Idempotent: the scripts only read files and git objects.
- Repeatable: `python3 scripts/lint-plan-registry.py --base origin/main <plan>`,
  `python3 scripts/lint-plan-integrity.py <plan>` and
  `python3 -m pytest -q tests/test_lint_plan_registry.py tests/test_lint_plan_integrity.py`
  from a clean checkout with history.

### 8.7 Agent-Team Loop Charter

`Not applicable`: the Agent-Team profile is not used. The Section 9 hardening
loop applies with its default of five independent review passes; the builder,
the Tier 2 reviewer and the security reviewer run in separate sessions.

Label material claims `VERIFIED`, `DOCUMENTED`, `ASSUMED`, or `UNKNOWN`.

## 9. Failure Model

| Failure | Durable state | Caller result | Retry/recovery owner | Reconciliation | Alert threshold |
| --- | --- | --- | --- | --- | --- |
| Validator false reject | PR branch | CI fails on a good PR | Platform Engineering | Fix forward with a regression test; no skip flag exists | Any false reject |
| Validator false accept | `main` if unnoticed | A bad registry merges | Reviewer | Add a mutation test; correct by a new entry (append-only) | Any escape |
| Base cannot be resolved | None | `GEN-1` / `REG-6` fails closed | Platform Engineering | Fix checkout depth; never fall back to pass | Any occurrence |
| Registry renamed, moved or removed | PR branch | `REG-6` fails | PR author | Restore it | Any occurrence |
| A 3.x plan result changes | PR branch | Existing unchanged tests fail (no continuous comparison; `EG.IDR.3` is one-time) | PR author | Revert the integrity change | Any test failure |
| A hostile PR edits the validator | PR branch | Not detected by the check; code-owner review only | Repository owner | Exception C closure (sibling plan) | n/a (residual, Section 15) |
| Registry conflict between two PRs | `main` after rebase | Second PR fails `REG-3`/`REG-4` | Second PR author | Renumber the unmerged entry | Any `main` failure |

## 10. Observability and SLOs

| SLI | SLO/threshold | Measurement | Alert | Dashboard |
| --- | --- | --- | --- | --- |
| Registry check on `main` | 100% green | The `ci.yml` plan job result on `main` | A red `main` run is fixed forward (it is not a required check) | GitHub Actions |
| Mutation coverage | Every rule ID has a failing test | Pytest count of one mutation per rule ID | A rule with no test | CI log |

No cluster metrics apply. The 3.x byte-identical comparison is a one-time check.

## 11. Security and Privacy

- Authentication and authorization: the validators grant nothing; `.github/`
  edits in `D.IDR.4` need the owner's typed authorization naming the files.
- Tenant isolation, network, secrets: not applicable; no tenant data, no network
  call, no secret read.
- Abuse controls: safe YAML only, anchors/merge keys/duplicate keys rejected,
  size caps, repository-relative paths only (no `..`, no absolute path, no
  symlink leaving the repository), git object names validated as 40 hex
  characters and passed as arguments, never through a shell.
- Audit/custody: append-only registry, `REG-6` as the integrity check.
- Known gap (Section 3.2): a hostile pull request can run its own copy of the
  validator; the sibling plan and exception C address independence.

## 12. Migration and Compatibility

- Order: contract (`D.IDR.1`), validators and linter (`D.IDR.2`, `D.IDR.3`),
  review (`D.IDR.5`), then CI wiring (`D.IDR.4`).
- Mixed-version behaviour: 3.x plans keep 3.x behaviour; a plan opts in by
  declaring standard 4.0.0 or later.
- No database, API or event change; no backfill; each pull request reverts
  cleanly.

## 13. Exit Gates

| ID | Assertion | D/invariant | Maturity transition | Method/command | Proof class | Pass threshold | Evidence | Validity/revalidation triggers | Result |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| EG.IDR.1 | Every Section 6 bullet maps to one contract rule ID or a listed reviewer duty | D.IDR.1 | Specified | Static review of the contract against standard Section 6 and Section 8.4 of this plan | static | Zero unmapped bullets | `docs/governance/plan-id-registry-contract.md` | Standard Section 6 change; contract change | `PENDING` |
| EG.IDR.2 | The registry validator accepts a clean registry, including this plan's, and rejects a mutation of each rule | D.IDR.2 | Coded | `python3 -m pytest -q tests/test_lint_plan_registry.py`; the validator over this plan's registry | unit | Baseline passes; one failing mutation per rule `GEN-1`, `REG-1` to `REG-8`, each citing its ID; this plan's registry passes unchanged | Pytest output at the merged SHA | Validator or contract change | `PENDING` |
| EG.IDR.3 | The integrity linter checks scoped plans, passes this plan, and leaves every 3.x result byte-identical (checked once) | D.IDR.3 | Coded | Existing tests unchanged; linter run over every plan in `docs/` before and after, once, with the old script taken from the base commit | integration | Zero edits to existing test cases; zero output differences for 3.x plans; the scoped fixture is no longer skipped; this plan passes | Pytest output and the before-and-after diff | Linter change | `PENDING` |
| EG.IDR.4 | The CI step fails closed on each mutation and passes on `main`; the new tests run in CI; the new test file has a code owner; the owner authorized the `.github/` change | D.IDR.4 | Coded | CI runs on a mutation branch and on the merged SHA; grep of `ci.yml` for the validator call with `--base` and the pytest list; `gh api repos/{owner}/{repo}/codeowners/errors` | integration | Red on each mutation, green on `main`; `--base` present on the call; the new test in the pytest list; zero CODEOWNERS errors; authorization reference recorded | CI run links, API output, owner authorization reference | Workflow or CODEOWNERS change | `PENDING` |
| EG.IDR.5 | An independent reviewer and security reviewer attacked the validators and the contract and no material finding is open | D.IDR.5 | None | Review record per Section 9 of the standard | static | Every attack, result and residual risk recorded; zero open material findings | `docs/evidence/plan-id-registry/review-idr-<UTC date>.md` | Any validator change after the review | `PENDING` |

## 14. Rollback

### 14.1 Triggers and Authority

A false reject on `main`, an escaped invalid input, or a changed 3.x result. The
repository owner authorizes the revert.

### 14.2 Application and GitOps Reversal

Revert the offending pull request. The CI check is not a required status check,
so a revert needs no branch protection change. Reverting `D.IDR.4` alone leaves
the validators unused; reverting `D.IDR.2` or `D.IDR.3` first requires reverting
`D.IDR.4`.

### 14.3 Database and Data Handling

None. A registry entry merged by mistake is corrected by a new entry; history
keeps the original.

### 14.4 Event, Workflow, and Object Handling

None. CI runs in flight finish on the old workflow.

### 14.5 Rollback Verification

After a revert, `python3 -m pytest -q tests` and the remaining linters pass on
the reverted tree. A revert of `D.IDR.3` repeats the `EG.IDR.3` run with zero 3.x
differences. If exception A1 had already ended, a revert needs a new ledger
exception row first.

## 15. Residual Risks and Deferred Work

| Risk/work | Severity | Temporary control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |
| Exception A's end condition names a deliverable of a closed packet | High | Proposed successor row in Section 1; the owner merges it or decides otherwise | Repository owner | Before this plan is approved | Owner decision |
| Proposed row O84 (split) is not merged | Medium | Authority is `DOCUMENTED` only; no `.github/` step runs before the owner's typed authorization | Repository owner | Before approval | Owner action |
| A hostile PR can edit the validator and pass itself (Section 3.2) | Medium | `scripts/lint-plan-*.py` and `docs/governance/` have a code owner; independence needs branch protection | Repository owner | Exception C expiry 2026-12-11 | Sibling plan, independent-review deliverable |
| `D.IDR.4` is a `.github/` edit (three files) | Medium | Own pull request; waits for the owner's typed message naming branch, files and push | Repository owner | At `D.IDR.4` | Owner action |
| Branch protection settings are `UNKNOWN` today | Medium | Not relied on; read before approval | Repository owner | Before approval | Owner action |
| Identifier claim-before-reference ordering and alias history are reviewer duties | Low | Plan reviewer checks them | Reviewer | Ongoing | Deferred |
| Existing 3.x plans are not registry-backed | Low | Historical plans stay as they are | Platform Engineering | Next plan revision | Deferred |
| Later maintenance of a validator needs a new review loop | Low | Stated; the sibling plan's gate covers its own validators only | Repository owner | First change | Deferred |

## 16. Evidence Manifest

| Evidence | D/EG | Plan revision | Proof class | Tested commit | Image digest | Target identity | UTC window | Captured by | Commands | SHA-256/immutable ID | Retention | Result | Limitations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| None yet | D.IDR.1 to D.IDR.5, EG.IDR.1 to EG.IDR.5 | 1 | static | Not yet verified | N/A | Not applicable | Not yet | Not yet | Not yet | Not yet | Repository history | `PARTIAL` | Plan only; no build has started |

### Closure Readiness and Verdict Reference

- Mandatory Exit Gates: all `PENDING`
- Required capability maturity: not met
- Rollback viability: not yet tested
- Residual-risk authorization: not yet requested
- Evidence Manifest: incomplete
- Readiness: `OPEN`
- Closure record: Not yet created
- Closure verdict/UTC/approver: Not yet
