# Plan ID Registry and Scoped-Plan Validator Plan

## Document Control

| Field | Value |
| --- | --- |
| Status | `DRAFT` |
| Plan ID | `VERIDEX-PLAN-ID-REGISTRY` |
| Plan revision | `5` |
| Standard version | `VERIDEX-PLAN-STANDARD` `4.0.0` (`ACTIVE` from the merge of pull request #684, `VERIFIED`: standard Document control and gate-ledger rows O82 and O83 on `origin/main`) |
| Owner | Platform Engineering |
| Approver | `Pending` (adversarial Tier 2 plan review, then the repository owner) |
| Created | 2026-10-19 |
| Last revised | 2026-10-19 |
| Target | GitHub repository `veridexaicom-source/Veridex-Platform` (repository files and CI only; no cluster target) |
| Governing decisions | Root `AGENTS.md`; `docs/plan-and-phase-standard.md` Sections 6, 11 and 13.1; gate-ledger rows O82 (activation; scoped exceptions A, B, C), O83 and O84 (split of the closed packet, merged with pull request #687); the consolidated proposed row at `docs/evidence/review-record-gate-plan/proposed-ledger-row-consolidated-draft.md` (a proposal, not in the ledger) |
| Parent plan/register | None. Sibling plan, not a parent: `docs/governance/review-record-gate-plan.md` (`VERIDEX-REVIEW-RECORD-GATE`). No dependency in either direction (Section 2). |
| ID registry | `docs/governance/plan-id-registry-validator-plan-id-registry.yaml` (scope `IDR`) |
| Supersedes | Part of the closed packet `VERIDEX-PLAN-STANDARD-4-VALIDATORS` (revisions 1 to 2.4, pull request #679, stopped at `BLOCKED_REVIEW_CAP` at pass 5, recorded in row O84; the old plan is marked `SUPERSEDED` by this plan's branch and its registry is unchanged). Reviews of the closed packet: `docs/evidence/plan-standard-4-validators/plan-review-va1-pass1-2026-10-19.md` to `plan-review-va1-pass5-2026-10-19.md`. Reviews of this plan: pass 1 `docs/evidence/plan-id-registry-validator-plan/plan-review-idr-pass1-2026-10-19.md` (revision 1), pass 2 `.../plan-review-idr-pass2-2026-10-19.md` (revision 2), pass 3 `.../plan-review-idr-pass3-2026-10-19.md` (revision 3), pass 4 `.../plan-review-idr-pass4-2026-10-19.md` (revision 4, commit `b166c0fe`). This revision 5 addresses pass 4. The review count is per plan; the next review is pass 5, the cap: a material finding then stops the plan at `BLOCKED_REVIEW_CAP` and the owner decides (the proposed resolution is a further split). |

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
identifier; a plan row that defines an identifier claimed by another plan; a gap
in a scope that is not a `withdrawn` registry entry; a registry rewritten,
renamed, moved or removed after merge; a scope registered in two registries or an
identifier string in two registries; a registry whose `plan` or `claimed_by` does
not match its plan; a new 3.x-format `D<n>`/`EG<n>` row that is not a grandfathered
alias; a new plan that declares a standard version below the one in force; a
malformed `Status` or `Version` cell in the standard itself; and (through the
extended integrity linter) broken dependencies, cycles, phase ownership or Exit
Gate coverage in a scoped plan. A conforming plan is accepted, including the
existing 4.x plans on `main` (Section 2, dry run), and every 3.x plan gives the
same result as before.

### 1.1 Rule inventory: no rule falls between exceptions

The inventory covers the deterministic rules of standard Sections 6 and 11
(`VERIFIED` by reading both on `origin/main`). Sections 9, 14 and 18 are the
sibling plan's subject. The exception wording itself (A1 to A4) lives only in the
proposed consolidated row; this plan cites it and does not restate it.

| Group | Rules | Status after this plan |
| --- | --- | --- |
| A1, enforced here | Section 6: scoped `D.<SCOPE>.<n>`/`EG.<SCOPE>.<n>`; registered stable scope; registry fields; registry exists and is append-only; no reuse or renumbering; contiguity within a scope with `withdrawn` gaps; a row defines only identifiers its own plan claims; no new 3.x-format identifiers; dependencies point to the same or an earlier phase with no cycles; every deliverable in one phase and covered by an Exit Gate; every Exit Gate mapped to a deliverable, invariant or maturity transition (new check for scoped plans) | Machine-enforced for 4.x plans by `IDR-GEN-1`, `IDR-GEN-2`, `REG-1` to `REG-13`, `INT-1`, `INT-2` |
| A1, narrowed | 3.x identifiers recorded as aliases | Enforced as `REG-7` (format, uniqueness within a registry, grandfather rule) and `REG-9` (a plan migrating from 3.x must alias every base `D<n>`/`EG<n>`); any case they miss falls under A3 |
| A3, deterministic but not enforced here | Section 6: packet Exit Gates roll up to parent Exit Gates; every expanded unit has one register row, a resolving local link and a status supported by the linked artifact (also a Section 11 bullet); the existence half of "claimed before referenced" (that a referenced scoped identifier exists in a registry), which `REG-5` checks only in table cells, so references in prose, code spans and evidence are not checked and the current state has such references (the agent-lessons plan cites `D.AL.7` and `EG.AL.7`, which no registry holds). Section 11: required evidence fields and allowed proof classes, PR maturity claims backed by target-bound evidence, supported closure claims, compatibility pointers with no independent policy, to the extent no existing linter checks them (`lint-plan-template.py` and `lint-pr-governance.py` keep what they check today). Also the unenforced part of any rule that a validator enforces only in part, including a plan below 4.0.0 that Section 13.1 governs by 4.0.0 | Review-enforced under continuing exception A3 until a validator exists or 2027-01-31; the existence half for the current state is a grandfathered A3 entry |
| Other Section 11 rules, with their owners | All sixteen required sections and exact maturity definitions: `lint-plan-template.py` (existing). Branch protection requiring these checks and independent ownership review: exception C and the sibling plan | Not part of this plan |
| A2, Sections 9, 14, 18 | Review-loop rules | Sibling plan: machine-enforced for its gated chain only; review-enforced elsewhere under A3 |
| Reviewer duties (not deterministic) | An identifier was claimed through a reviewed change before it was referenced (the review half); a new component registered its scope before any identifier was issued under it (ordering half); a scope does not encode phase position or order (Section 6 MUST) | Reviewer checks; no exception needed |
| A4, rules outside Sections 6, 9, 11, 14, 18 | Every other deterministic rule of the standard that no validator checks (Section 11 requires all deterministic rules, O82 names five sections) | Owner decision (relayed, `DOCUMENTED`): a properly scoped exception in the proposed row, expiry 2027-01-31 |

Plan A's evidence for the end of A1: the CI-wiring deliverable `D.IDR.4` merged,
its Exit Gate `EG.IDR.4` met including the post-merge named mutation pull
requests, and a green `main` run that checked at least one plan; the exact end
condition is the row's.

Schedule (dates `ASSUMED` planner estimates; the 2026-11-20 checkpoint and
2026-12-11 expiry are the ledger's; weekdays only; 2026-10-30 Fri, 11-03 Tue,
11-06 Fri, 11-13 Fri, 11-17 Tue, 11-20 Fri, 11-25 Wed, 11-27 Fri, 12-11 Fri):

| Slot | Date | Content |
| --- | --- | --- |
| S1 | by Fri 2026-10-30 | Plan review closed, owner approval |
| S2 | by Tue 2026-11-03 | `D.IDR.1` contract merged |
| S3 | by Fri 2026-11-06 | `D.IDR.2`, `D.IDR.3` and `D.IDR.4` candidate branches ready; every push that differs under `.github/` needs the owner's typed authorization (`AGENTS.md` Section 12), so `D.IDR.4` candidate pushes are authorized one by one from here. The `D.IDR.4` candidate's CI is red until `D.IDR.2` merges (the script it calls is absent), so its review is static plus local runs |
| S4 | by Fri 2026-11-13 | `D.IDR.5` independent review and security record for the exact candidates. `D.IDR.4`'s candidate is branched from `main` with only its two files and is not rebased afterwards; after `D.IDR.2` merges the pull request is closed and reopened to get a fresh merge commit with the same head SHA (a rebase changes the SHA the record names, which would need a new Full Context Review) |
| S4b | by Tue 2026-11-17 | `D.IDR.2` and `D.IDR.3` merged (only after their `D.IDR.5` record) |
| S5 | Fri 2026-11-20 | Ledger checkpoint. On track means all of: `D.IDR.1`, `D.IDR.2`, `D.IDR.3` merged and `D.IDR.5` recorded |
| S6 | by Wed 2026-11-25 | `D.IDR.4` merged with a green run on `main` |
| S7 | by Fri 2026-11-27 | Post-merge named mutation pull requests (they no longer differ under `.github/`) run red as `EG.IDR.4` states; A1 end event met |
| Slack | Mon 2026-11-30 to Fri 2026-12-11 | Ten working days |

## 2. Preconditions and Dependencies

- Standard 4.0.0 is `ACTIVE`; exceptions A, B, C are live — `VERIFIED` by
  reading rows O82 and O83 on `origin/main`. O79 is history, not governing. Row
  O84 is merged (`VERIFIED`, ledger on `origin/main`).
- Existing 4.x material on `main` (`VERIFIED`, `git ls-tree origin/main docs`):
  `docs/governance/agent-lessons-plan.md` with
  `docs/governance/agent-lessons-plan-id-registry.yaml` (scope `AL`, 12 entries, an
  `alias_of` on each; its published 3.x-format deliverable and Exit Gate rows stay
  as table rows per its Section 6.1 reading of Section 13.1) and the closed
  packet's plan and registry (scope `VA`, also with aliases). Both must be accepted
  unchanged by the validators (grandfather rule `REG-7`). Dry run by hand of the
  future rules against the real files (script over the files at this revision):

| File | Result under the revision 5 rules |
| --- | --- |
| `agent-lessons-plan.md` and its registry | Version `4.0.0` parses once. Registry `plan` equals Plan ID `VERIDEX-AGENT-LESSONS`; all 12 entries have `claimed_by` equal to the plan path; 12 aliases unique within the registry; the 12 first-cell rows (its six 3.x-format deliverable rows and six Exit Gate rows) are aliases of active entries (grandfathered definitions, `claimed_by` matches). Parent cell names `multi-agent-governance-plan.md`, a plan without an `ID registry` path, so no parent registry and no error. `D.AL.7`/`EG.AL.7` occur only in prose: not citations under `REG-5`; their missing registration is the grandfathered A3 entry. Needs a claims-index line for `AL` (seeded). Accepted |
| `plan-standard-4-validator-alignment-plan.md` (Status `SUPERSEDED`) and its registry | Version `4.0.0`; cell `None. This plan is ...` parses as no parent; all 14 first-cell rows are active entries claimed by the plan path; registry `plan` equals Plan ID. Needs a claims-index line for `VA` (seeded). Accepted |
| This plan and its registry | 10 first-cell rows, all active entries claimed by this plan's path; no aliases; no foreign identifiers; Parent cell `None. Sibling plan, not a parent: ...` parses as no parent. Accepted |
| `review-record-gate-plan.md` and its registry | 16 first-cell rows, all active entries claimed by that plan's path; same parent result. Accepted |
| Across the four registries | No identifier string in two registries; no scope in two claims-index lines; 12 alias collisions between the agent-lessons and closed-packet registries (its 3.x-format deliverable and Exit Gate numbers), allowed because alias uniqueness is per registry |

- `scripts/lint-plan-integrity.py` skips any plan without `| D<n> |` rows
  (`D_ROW_RE`, `EG_ROW_RE`; `VERIFIED`). Scoped plans are unchecked until
  `D.IDR.3`; until then this plan's own consistency is hand-checked by the plan
  reviewer (allowed by exception A), and revision 5 was also checked by running the
  current linter on a normalised copy of this plan (scoped IDs mapped to
  `D<n>`/`EG<n>`): passed.
- Registry bootstrap: this plan's registry is committed with the plan and
  hand-checked; `EG.IDR.2` requires the finished validator to accept it.
- Branch protection on `main` (`VERIFIED` by the pass 1 reviewer, standing read
  2026-10-19T15:12:09Z): `strict: false`; 9 required contexts including
  `Fast validations`; `require_code_owner_reviews: false`;
  `required_approving_review_count: 0`; `enforce_admins: true`.
- `.github/workflows/ci.yml` (`VERIFIED`, `origin/main`): the `fast-validation` job
  (check name `Fast validations`, a required context) holds the plan steps under
  `if: steps.filter.outputs.all == 'true' || steps.filter.outputs.plan == 'true'`;
  the pytest list step and the pytest install step are under the same condition. It
  skips draft pull requests (a job skipped by `if:` reports success, `DOCUMENTED`;
  drafts cannot merge and `ready_for_review` reruns the job). The "Validate changed
  plans and phases" step passes only changed `docs/**/*.md` files
  (`--diff-filter=AM`) and runs `lint-plan-template.py --require-canonical` on every
  added `docs/**/*.md` that `is_plan` accepts. A step "Lint shared agent lessons"
  at about line 129 runs unconditioned (precedent). `ci.yml` also triggers on
  `workflow_dispatch`, which has no base.
- `lint-plan-template.py` `is_plan` (`VERIFIED`): a `.md` under `docs/` is a plan
  when its file name contains "plan" or "phase", or when a heading in its first 60
  lines is `# Phase ...` or an H1/H2 containing the word "plan". The contract of
  `D.IDR.1` therefore has a file name without "plan" or "phase" and no such heading
  (`EG.IDR.1` checks that `is_plan` is false for it), because it is not a plan.
- `classify-ci-changes.sh` (`VERIFIED`, pass 2 and 3 fixtures) sets `plan` for
  `docs/*.md`, `docs/governance/*`, `scripts/lint-plan-integrity.py` and its test,
  and `scripts/requirements-lint.txt`. It does not set `plan` for a registry file
  outside `docs/governance/`, nor for `scripts/lint-plan-registry.py` or
  `tests/test_lint_plan_registry.py`. This plan therefore does not edit or rely on
  the classifier: the new registry step and the new tests run in unconditioned steps
  (rule `CI-1`).
- `.github/CODEOWNERS` covers `/scripts/lint-plan-*.py` and `/docs/governance/`
  but not `tests/test_lint_plan_integrity.py` or the new test (`VERIFIED`). It is
  ownership metadata only: code-owner review is off and 0 approvals are required.
- Dependencies between the sibling plans: none (Plan B reads its own registry as
  data). The governed-path list for CODEOWNERS and exception C is owned by the
  sibling plan's independent-review deliverable; this plan adds only the lines for
  its own new files.
- Until `D.IDR.4` merges, CI runs neither the new script nor its test; the
  evidence for `D.IDR.2` is a local run with its command and SHA recorded.
- No dependency on any cluster component.

## 3. Scope

### 3.1 In Scope

- A contract for the registry format, the cell and Status grammars, the claims
  index and the rules, at `docs/governance/id-registry-contract.md`.
- A registry validator `scripts/lint-plan-registry.py` with tests, and the seeded
  claims index.
- Scoped-plan support in `scripts/lint-plan-integrity.py`, 3.x results unchanged.
- CI wiring in the required `Fast validations` job (`ci.yml`) and CODEOWNERS lines
  for `tests/test_lint_plan_registry.py`, `tests/test_lint_plan_integrity.py` and
  `docs/evidence/plan-id-registry/`.
- An independent adversarial and security review of the validators, the contract
  and the CI wiring.
- Housekeeping, no deliverable: the Plan A branch sets the Status of
  `docs/governance/plan-standard-4-validator-alignment-plan.md` to `SUPERSEDED`
  with a pointer to this plan, Plan B and row O84, and changes nothing else in that
  file (a status edit, not a history rewrite; its registry stays unchanged).
  `SUPERSEDED` is an allowed Status (`lint-plan-template.py` scaffold). The
  standard requires scope traceability in the Agent-Team pre-PR gate (Section 18,
  Section 20), which this plan does not use (Section 14 makes that profile
  optional); the edit is recorded here instead.

### 3.2 Out of Scope

- Review records, loops, caps and budgets, the `pull_request_target` gate and the
  independent-review gap (exception C): the sibling plan.
- Editing the standard, the ledger, `docs/build-workflow.md` or `AGENTS.md`.
- Editing the agent-lessons plan or registry: a separate proposal exists
  (`docs/evidence/plan-id-registry-validator-plan/agent-lessons-citation-fix-proposal.md`).
- Migrating 3.x plans to scoped identifiers.
- Defending against an adversarial pull request that edits the validator to pass
  itself: the step runs the pull request's own copy under `pull_request`. Only
  honest mistakes are caught. Protection against a hostile change is independent
  code-owner review, which is exception C and the sibling plan's subject.
- Register rows, packet roll-up and the remaining A3 and A4 rules (Section 1.1).
- Moving, renaming, deleting or archiving a 4.x plan (impossible by design,
  `REG-7`).
- Any cluster or runtime change.

### 3.3 Prohibited Shortcuts

- No skip flag, no default for a missing field, no "no base" mode, no
  `continue-on-error` on the step.
- Results for 3.x plans MUST NOT change.
- No network or wall clock; no YAML loader that builds objects, and no loader
  that accepts duplicate keys, merge keys, anchors, tags or multiple documents
  (Section 8.2).
- No `.github/` edit, and no push that differs under `.github/`, without the owner's
  typed authorization naming the branch, the exact files and the push
  (`AGENTS.md` Sections 12 and 16).

## 4. Processes Activated

| Process | Owner | Trigger | Inputs | Outputs | Failure destination | Change |
| --- | --- | --- | --- | --- | --- | --- |
| IDR-P1 Registry validation | GitHub Actions (`ci.yml`, job `Fast validations`) | Every non-draft pull request and every push to `main` | Every 4.x plan, registry and the claims index in the head tree and the base tree; the standard's Status and Version cells | Pass or fail | PR author | `NEW` |
| IDR-P2 Scoped plan integrity | GitHub Actions (same job, existing step and condition) | Pull request that changes a plan | Changed `docs/**/*.md` files and their registries | Pass or fail of `lint-plan-integrity.py` | PR author | `MODIFIED` |
| IDR-P3 Validator review | Reviewer and security reviewer in separate sessions | `D.IDR.2` to `D.IDR.4` candidates | Validators, tests, contract, CI diff | Review record `D.IDR.5` | Builder | `NEW` |

## 5. Invariants

1. A validator is read-only, deterministic, network-free and wall-clock-free.
2. A missing, malformed or ambiguous input is an error, never a pass; a run that
   checks zero plans and zero registries is an error.
3. Results for a 3.x plan do not change.
4. Registry entries are append-only: never changed, renumbered, renamed, moved or
   removed once merged, except the single `active` to `withdrawn` transition of
   `REG-13`.
5. The validators only reject; they widen no role's permissions.
6. The CI steps run in a required job and never with `continue-on-error`.

## 6. Deliverables

| ID | Outcome | Type | Owner | Repository path | Depends on | Risk tier | Model class | Gate-test owner | Tests | Maturity transition | Exit Gate | Evidence | Rollback | Closure condition |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| D.IDR.1 | The registry format, the cell and Status grammars, the claims index and every checked rule are defined in one contract that is not itself a plan | Contract | Platform Engineering | `docs/governance/id-registry-contract.md` | None | B | M | Reviewer (separate session from the D.IDR.1 author) | Static review that each rule in Section 8.4 has one rule ID, each Section 6 bullet is mapped or listed in Section 1.1, and the grammars of the `Standard version`, `ID registry` and `Parent plan/register` cells, the standard's `Status` cell (with its literal accepted templates and error messages), the claims index, the supersede transition, the parent/child model, the plan predicate, the phase-file rule and the single-document YAML rule are defined; `lint-plan-template.py` `is_plan` is false for the file (no "plan" or "phase" in the name, no H1/H2 containing "plan" and no `# Phase` heading in its first 60 lines; examples sit in fenced code) | Specified | EG.IDR.1 | Contract at merged SHA; `static` | Revert the PR | Every deterministic Section 6 bullet maps to a rule ID or an A3 entry; grammars defined; `is_plan` false |
| D.IDR.2 | A registry validator rejects plans and registries that break the Section 6 identifier rules and accepts the existing 4.x plans unchanged | Code + test | Platform Engineering | `scripts/lint-plan-registry.py`, `tests/test_lint_plan_registry.py`, `docs/governance/plan-id-claims-index.yaml` | D.IDR.1 | B | M | Reviewer (separate session from the D.IDR.2 builder) | Baseline pass over every 4.x plan and registry on `main` (agent-lessons, the closed packet, this plan) plus one failing mutation per rule ID `IDR-GEN-1`, `IDR-GEN-2`, `REG-1` to `REG-13`, one per reject condition inside `REG-2`, and positive tests: grandfathered aliases accepted; two registries sharing a 3.x alias accepted (the real agent-lessons and closed-packet pair); a 3.x to 4.0.0 migration accepted; a `git mv` of a 3.x plan accepted; a new plan during a `PENDING ACTIVATION` window accepted; every `Parent plan/register` spelling of `None` accepted (`None. Sibling plan: <path>`, `None. This plan ...`); a child plan accepted and its negative fixtures rejected (row defining a parent's or sibling's identifier, child row in an unassigned scope, child naming another parent's registry, child whose Plan ID is not in `assigned`); a plan adding a row such as `D.RRG.1` that another plan claims rejected; a malformed standard `Status` rejected on its introducing PR and a fix PR on a bad base accepted; a withdrawn identifier cited rejected | Coded | EG.IDR.2 | Pytest output at merged SHA and the local command and SHA; `unit` | Revert the PR | Every rule and every `REG-2` condition has a failing mutation test; the clean baseline passes from a clean checkout; the claims index is seeded with one line per scope of every registry on `main` at its merge; the validator accepts this plan's own registry unchanged; merges only after the `D.IDR.5` record for its candidate head; builder self-check up to 5 iterations |
| D.IDR.3 | The integrity linter checks scoped plans as strictly as 3.x plans and leaves 3.x results unchanged | Code + test | Platform Engineering | `scripts/lint-plan-integrity.py`, `tests/test_lint_plan_integrity.py` | D.IDR.1, D.IDR.2 | B | M | Reviewer (separate session from the D.IDR.3 builder) | Existing tests unchanged and passing; scoped copies of one 3.x fixture give the same errors after identifier normalisation (`INT-2`); a scoped plan with rows but no phase heading fails; an Exit Gate mapped to nothing fails (scoped plans only); a withdrawn middle entry accepted; an unexplained gap rejected; a mixed plan (aliased `D<n>` rows and scoped rows) accepted; a test asserts that the registry-loader function in the linter is byte-identical to the one in `scripts/lint-plan-registry.py` (hence the dependency on `D.IDR.2`) | Coded | EG.IDR.3 | Pytest output; the one-time comparison output of Section 13; `unit` and `integration` | Revert the PR | Existing tests pass unmodified; the one-time comparison shows zero differences for 3.x plans; a scoped plan is no longer skipped; this plan passes the linter and so does its normalised copy; merges only after the `D.IDR.5` record for its candidate head, because it changes a script that already runs in the required job |
| D.IDR.4 | CI runs the registry validator and the new tests in unconditioned steps of the required `Fast validations` job, and the new test files have a code owner | Config + code | Platform Engineering | `.github/workflows/ci.yml`, `.github/CODEOWNERS` | D.IDR.2, D.IDR.3 | B | M | Reviewer (separate session from the D.IDR.4 builder) | After merge (so the pull requests no longer differ under `.github/`), named mutation PRs, ready for review and not draft, each must be red: a registry edit and a registry deletion directly under `docs/`; the same two in a subdirectory and in `docs/governance/`; a renumbered merged entry; a claims-index line inserted mid-file; a plan whose version is lowered; a change that edits only `scripts/lint-plan-registry.py` to break one existing mutation test (the unconditioned test step must turn red); a malformed standard `Status`. A clean PR must be green; a `workflow_dispatch` run is red (no base). The `main` run log must show a count of plans and registries checked greater than zero | Coded | EG.IDR.4 | CI runs on the merged SHA and the post-merge mutation pull requests; `integration` | Revert the PR; the revert pull request runs its own `ci.yml` without the steps and can merge, so no branch protection change is needed, but its push differs under `.github/` and needs the owner's typed authorization (Section 14.2) | The steps are green on `main` and red on each named mutation; the owner authorized each push that differs under `.github/` and the merge in typed messages naming branch, files and push; the `D.IDR.5` record for the exact candidate head is merged first; builder self-check up to 5 iterations |
| D.IDR.5 | The validators, the contract and the CI wiring are attacked by an independent reviewer and security reviewer and hold | Review record | Reviewer | `docs/evidence/plan-id-registry/review-idr-<UTC date>.md` | D.IDR.2, D.IDR.3, D.IDR.4 | B | L | Security Reviewer | Attempts on validators: rewrite a merged entry by rename or move; alias spoofing; scope case tricks; duplicate keys, merge keys, anchors, tags, multiple documents and implicit typing; path traversal and symlinks; oversized input; base equal to head; an ID in prose versus a table cell; a row defining another plan's identifier; cross-registry scope reuse; repointing `ID registry`; version downgrade; the existing agent-lessons plan and registry and the closed packet's pair (alias collisions); a child plan; a claims-index mid-file insertion; a malformed standard `Status`; a `None` parent cell with a backticked sibling path. Attempts on CI wiring: classifier skip, empty input, deleted file, `continue-on-error`, step placed in a non-required job, draft pull request, push base, a PR that changes only the validator or its test. Static review only at S4 for what needs a `.github/` push; the live attacks run in `EG.IDR.4` after merge | None (a review record advances no maturity state) | EG.IDR.5 | Review report with findings, fixes and attacks; `static` and `unit` | Findings fixed forward; the report is append-only | Every attack, result and residual risk recorded; zero open material findings; independent security pass present; it names the exact head it reviewed |

Tier note. The checks only reject and run as ordinary CI with no new credential,
trigger or trust boundary, so the planner assigns Tier B and states it so the
owner or reviewer can raise it (`AGENTS.md` Section 14: raising stands).
`D.IDR.2`, `D.IDR.3` and `D.IDR.4` change security-controlling paths (`scripts/lint-*.py`,
`ci.yml`, `CODEOWNERS`), so each merges only after the `D.IDR.5` security record for
its exact candidate head.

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

`N/A`: no workload or Service. Alternative proof: the CI steps are green on `main`
(with a nonzero checked count) and red on each named mutation pull request.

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
- Version gate (`REG-9`). The version in force is read from the base copy of the
  standard only for the comparison. Status grammar (defined in `D.IDR.1`, with the
  literal templates `ACTIVE — in force from ...` and `PENDING ACTIVATION — not in
  force. Version x.y.z governs until ...`, and an error message that prints them):
  take the first `| Status |` row outside fenced code, strip leading backticks and
  spaces; text beginning `ACTIVE` means the version in force is the Version cell;
  text beginning `PENDING ACTIVATION` means the version in force is the first
  `x.y.z` that follows the word `Version` in that Status text (the governing older
  version); any other form, such as `PROPOSED`, is an error. The head copy of the
  standard is parsed as well: a pull request whose head Status or Version cell is
  malformed fails, and a pull request on a base whose standard is malformed passes
  when its head standard is valid (so the repair is possible). A plan new at head
  that declares a `Standard version` must declare a version not lower than the
  version in force; a plan that existed at base may not lower its version. A plan
  moved by `git mv` is not new: a path added at head whose Plan ID equals the Plan
  ID of a path deleted at head is treated as the same plan; a legacy file with no
  `Standard version` cell is outside the new-plan rule (3.x behaviour; it is never
  parsed). A 4.x plan cannot be moved (`REG-7`).
- Plan predicate (`D.IDR.1`): a file is a plan when `lint-plan-template.py`'s
  `is_plan` says so and it is not under `docs/evidence/`, `docs/templates/` or
  `docs/incidents/`; closure records and evidence that cite scoped IDs are not
  parsed as plans. Phase files (`<plan-stem>-phases/<prefix>-<n>.md`, a SHOULD
  layout of standard Section 6) are part of their master plan: they inherit its
  version, Plan ID and registry, are not separate plans for `REG-9`, and their rows
  are checked as the master's.
- Rejected alternatives: one combined validator (different reasons to change);
  validating registries only by diff (the append-only rule needs the base copy);
  a new workflow file (the existing required job already runs the plan linters);
  editing the classifier (it cannot cover registries at every depth and the new
  paths without a third `.github/` file, and the unconditioned steps are simpler);
  tombstone rows for withdrawn identifiers (the registry already says which numbers
  are withdrawn; the linter reads it, below).

### 8.2 State and Data Model

Registry `<plan-stem>-id-registry.yaml`. Loader: a strict loader on PyYAML's event
stream (`yaml.parse`), not `yaml.safe_load` (`VERIFIED`, pass 1 to 3: `safe_load`
accepts duplicate keys and merge keys and turns `NO`/`ON`/dates into non-strings; a
node-level composer cannot see an unused anchor or an explicit tag; a stream of two
documents parses). It rejects duplicate mapping keys, any anchor or alias event,
merge keys, explicit tags and more than one document, and treats every scalar as a
string. Scalar values are then validated by exact grammar, not by type: `schema`
must equal `1`; `id` matches `(D|EG)\.[A-Z][A-Z0-9]{1,15}\.[1-9][0-9]*`; `scope`
matches the slug grammar; `status` is `active` or `withdrawn`; `claimed_by` and
`registry` are repository-relative paths; `plan` and `title` are non-empty
strings; `alias_of` matches `(D|EG)[1-9][0-9]*`; `superseded_by` is an `id`. A
field that is absent means none; there is no null literal. `claimed_by` holds the
repository path of the plan file that claims the entry (not the Plan ID); the Plan
ID is the registry's `plan` field. This plan's own registry is a live example.

```yaml
schema: 1
plan: VERIDEX-EXAMPLE
scopes: [AUTH, INGEST]
assigned: {INGEST: VERIDEX-CHILD-PLAN}   # optional; append-only; scopes the owner assigns to a child plan
entries:
  - id: D.AUTH.1
    title: Short outcome
    scope: AUTH
    claimed_by: docs/example-plan.md
    status: active        # active | withdrawn
    alias_of: D3          # optional; a 3.x identifier, unique within this registry
  - id: D.AUTH.2
    title: Replaced outcome
    scope: AUTH
    claimed_by: docs/example-plan.md
    status: withdrawn
    superseded_by: D.AUTH.3   # optional; only on a withdrawn entry (REG-13)
```

Claims index `docs/governance/plan-id-claims-index.yaml`: a YAML list, one flow
mapping per line, appended in order, size cap 64 KiB, same loader. Example line:
`- {scope: AUTH, plan: VERIDEX-EXAMPLE, registry: docs/example-plan-id-registry.yaml, status: active}`.
It is seeded by `D.IDR.2` with one `active` line per scope of every registry on
`main` at that merge (`AL`, `VA`, `IDR` and, if merged, `RRG`). A registry merged
later brings its own lines in the same pull request (`REG-13`); before `D.IDR.4`
nothing in CI checks this, so the `D.IDR.4` candidate is run locally on current
`main` first, and any missing line is added by a separate documentation pull request
before the candidate is reviewed.

Cell grammars (defined in `D.IDR.1`). `Standard version` contains exactly one match
of the regular expression ``VERIDEX-PLAN-STANDARD`?\s*`?(\d+\.\d+\.\d+)`` (this
accepts the real spellings, with or without backticks around the name and the
number, `VERIFIED` against the 11 cells in `docs/`); zero or more than one match is
an error. `ID registry` is the first backticked repository path in the cell, or the
word `None` as the first word followed by optional prose. `Parent plan/register`:
if the first word of the cell is `None` (with or without a trailing full stop),
the plan has no parent and everything after it is prose, including any backticked
sibling path (so `None. Sibling plan: <path>` and `None. This plan is ...` both
parse, and two sibling plans are never each other's parent); otherwise the first
backticked repository path is the parent: if that file is a plan whose `ID
registry` cell names a path, that registry is the parent registry; if it names a
unit register, a 3.x plan without an `ID registry` path, or anything else, there is
no parent registry and that is not an error. A cell with neither form is an error.
3.x cells are never parsed by the registry validator.

### 8.3 API and Event Contracts

`python3 scripts/lint-plan-registry.py --base <sha> --head <sha>`. The script
discovers every plan that declares 4.0.0 or later and every `*-id-registry.yaml`
under `docs/` in the head tree and in the base tree, and parses the claims index and
the standard's Status and Version cells, so a registry change or deletion is always
checked, whatever list of changed files the caller has. Exit 0 pass; any error
prints one line per error citing a rule ID and exits 1. It prints
`checked <n> plans, <m> registries`.

`IDR-GEN-1`: `--base` is mandatory; an unresolvable base is an error; base equal to
head while any plan or registry is in scope is an error. Diffs use
`git diff --no-renames --name-only -z`; a non-ASCII character in the first cell of a
Section 6 or 13 row is an error.

`IDR-GEN-2`: a run of the registry script that checks zero plans and zero
registries exits 1, so a vacuous green run cannot occur. The extended integrity
linter keeps its existing step, condition and changed-file list; it is not called
with a discovered list.

CI wiring (`D.IDR.4`), rule `CI-1` (two `.github/` files: `ci.yml` and `CODEOWNERS`):
- Inside the `fast-validation` job (check name `Fast validations`, already a required
  context), with no `continue-on-error`, three new steps, none under the classifier
  `if:`: (1) the registry validator; (2) an unconditioned install of
  `scripts/requirements-plan-tests.txt`; (3) an unconditioned
  `python3 -m pytest -q tests/test_lint_plan_registry.py`. A pull request that
  changes only the validator or its test therefore runs the tests (the precedent is
  the unconditioned "Lint shared agent lessons" step). `classify-ci-changes.sh` is
  not edited; the existing conditional pytest list is not touched.
- The registry step passes `--base` as the pull request base SHA, or
  `github.event.before` on push, and `--head` as `github.sha` (the merge commit, as
  the existing step uses), never `pull_request.head.sha`. On `workflow_dispatch`
  there is no base and the steps fail closed.
- Local runs: `--base $(git merge-base origin/main HEAD) --head HEAD` on a branch
  (so a registry added on `main` since branching is not seen as removed); after
  merge, `--base HEAD^ --head HEAD`.

Trust. The steps run under `pull_request` from the pull request's merge commit, so a
hostile PR could edit the validator. This plan accepts that (Section 3.2).

### 8.4 Transactions, Idempotency, and Ordering

Append-only base for `REG-6`: the tree at `--base`. A registry present at base must
exist at the same path at head with prior entries byte-identical, except the
`REG-13` transition; rename, move, removal or replacement is an error (paths
compared at the two trees). A registry absent at base is new: accepted only if no
other registry for the same `plan` value exists in either tree, entries are numbered
from 1 per scope and kind, and every entry is `active` or a `withdrawn` placeholder
inside a contiguous run. A missing or unresolvable base is an error.

Rules, each with at least one mutation test:

1. `REG-1` The plan's `ID registry` path is repository-relative, under `docs/`,
   named `<plan-stem>-id-registry.yaml` where the stem is that of the plan that owns
   the registry, resolves inside the repository with no symlink leaving it, and
   exists. A child plan's own `ID registry` cell names its parent's registry; the
   stem rule applies to the parent (`REG-11`, `REG-12`).
2. `REG-2` The registry parses with the strict loader and each reject condition has
   its own test: (a) more than 2000 entries or 256 KiB; (b) unknown key; (c)
   duplicate key; (d) anchor, alias, merge key, tag or second document; (e) a scope
   slug outside `[A-Z][A-Z0-9]{1,15}`; (f) an entry whose scope is not in `scopes`;
   (g) a value that fails its exact field grammar (Section 8.2), for example `NO`,
   `ON` or a date where a string grammar is required, or `schema` other than `1`.
3. `REG-3` Identifiers are `D.<SCOPE>.<n>` or `EG.<SCOPE>.<n>` with a positive
   integer, unique, never reused after withdrawal.
4. `REG-4` Within a scope and kind, numbers are contiguous from 1 except for
   `withdrawn` entries.
5. `REG-5` Definitions and citations. Definitions: the first cell of every row of the
   Section 6 and Section 13 tables must be an `active` entry of the plan's own
   registry whose `claimed_by` equals this plan's path, or an `alias_of` of such an
   entry (grandfathered definition). A row that defines an identifier claimed by
   another plan, or in an unassigned scope for a child, is an error. Citations: the
   `Depends on`, `D/invariant` and `Exit Gate` cells of those rows may additionally
   name `active` entries of the registry named by `Parent plan/register`
   (read-only). A cited or defined `withdrawn` identifier is an error. Identifiers
   in prose, code spans, fenced code and evidence or closure records are not
   citations (their existence is the grandfathered A3 entry of Section 1.1).
6. `REG-6` Append-only against the base (rules above); a scope is never removed.
7. `REG-7` `alias_of` matches `D<n>` or `EG<n>` and is unique within one registry
   (3.x identifiers were plan-local, so two registries may legitimately alias the
   same 3.x deliverable number; `VERIFIED`: the agent-lessons and closed-packet registries share 12).
   Grandfather rule: a table row or citation of the form `D<n>`/`EG<n>` in a 4.x
   plan is valid exactly when it equals an `alias_of` of an `active` entry of that
   plan's registry; any other `D<n>`/`EG<n>` row is a new 3.x-format identifier and
   an error. A 4.x plan cannot be deleted, moved or renamed while its registry
   exists (the registry name follows the plan stem and `REG-6` forbids renaming it).
8. `REG-8` A plan that declares standard 4.0.0 or later names a registry in
   `ID registry`; `None` or a missing field is an error.
9. `REG-9` Version gate (Section 8.1), with the transition: a plan that moves from a
   3.x to a 4.x version at head may change its `ID registry` cell from absent or
   `None` to a path exactly once, and must then register an `alias_of` for every
   `D<n>`/`EG<n>` row it had at base. A plan with no parseable `Standard version`
   cell that has scoped rows or a registry is an error. A malformed head standard
   `Status` or `Version` is an error.
10. `REG-10` An identifier string appears in at most one registry, and a scope string
    appears in at most one claims-index line (any status).
11. `REG-11` Binding. A registry's `plan` equals the Plan ID of the plan whose stem
    names the registry (its owner). A plan that names a registry it does not own is
    a child: its Plan ID must be a value of that registry's `assigned` map. Each
    entry's `claimed_by` equals the owner's path or the path of the child assigned
    that entry's scope. Plan IDs are unique among the plans that declare 4.0.0 or
    later (a duplicate would defeat this binding). A plan's Plan ID does not change
    relative to base; its `ID registry` value changes only by the `REG-9` transition.
    `assigned` is append-only: a value, once merged, does not change.
12. `REG-12` A child plan claims identifiers only in a scope that the registry's
    `assigned` map assigns to the child's Plan ID, never in a scope owned by another
    plan or assigned to another child.
13. `REG-13` Claims index and the correction path. (a) Positional rule: the base
    index bytes are a prefix of the head index bytes, except that a base line may
    change only its `status` from `active` to `withdrawn`; new lines come only after
    the last base line. A line inserted mid-file therefore fails in its own CI, and
    two pull requests appending at the end of one base conflict in git, so the
    second rebases and sees the first claim. (b) Every scope in every registry's
    `scopes` has exactly one index line (any status) naming that registry; a scope
    whose line is `withdrawn` has only `withdrawn` entries in its registry. (c)
    Correction: the one allowed change to a merged registry entry is `status:
    active` to `withdrawn`, with `superseded_by` naming an `active` replacement
    identifier (or absent when none) and every other field byte-identical; a
    withdrawn scope string is never claimed again and `REG-10` counts it as taken, so
    the replacement uses a new scope. The correction pull request is checked by the
    same rules and is green: the withdrawn scope stays in `scopes` (`REG-6`), its
    line is `withdrawn` and its entries are all `withdrawn` (`REG-13(b)`), and the
    replacement scope has a new `active` line. A plan row of a withdrawn identifier is
    removed in the same pull request (`REG-5`); the resulting gap is explained by the
    registry (`INT-1`).
14. `INT-1` Integrity of scoped plans. A plan with a scoped `D`/`EG` row is no
    longer skipped. The linter reads the plan's registry (with the contract's strict
    loader; the loader function is kept identical in both scripts and a test
    asserts this) and maps every row identifier and every citation to a canonical
    `(kind, scope, number)`: a scoped identifier maps to itself, an aliased
    `D<n>`/`EG<n>` maps to the scoped entry that has that `alias_of`. It then runs
    the existing checks on the canonical identities: contiguity per scope, where a
    number missing from the rows is allowed exactly when it is a `withdrawn` entry of
    that scope; dependencies to the same or an earlier phase and no cycles;
    phase ownership; gate coverage; invariant numbering; and the dangling-reference check in prose, which applies to identifiers of the plan's own scopes only (identifiers of other scopes in prose, such as the agent-lessons `D.AL.7` or a sibling plan's `D.RRG.1`, are ignored here; their existence is the A3 entry). New checks for scoped
    plans: every Exit Gate row maps to a deliverable, an invariant or a maturity
    transition; table rows with a cell count different from their header are errors;
    a scoped plan with rows but no phase heading is an error. Mixed plans (aliased
    and scoped rows) are therefore checked as one sequence per scope. For a 3.x
    plan the output is unchanged (`EG.IDR.3`).
15. `INT-2` Normalisation proof: the integrity linter run on a copy of a scoped plan
    whose scoped IDs are mapped to `D<n>`/`EG<n>` (per-scope offsets) gives the same
    result as the scoped run (test fixture of `D.IDR.3`). Verified for this plan and
    the sibling plan at this revision with the current linter.

Reviewer duties: identifiers claimed through a reviewed change before being
referenced; alias history; scope ordering and no phase encoding (Section 1.1).

Concurrency: see `REG-13`.

### 8.5 Runtime and Capacity Model

A few small files, well under a second per run (`ASSUMED`; measured at
`D.IDR.2`). Caps: 2000 entries and 256 KiB per registry (about 1500 entries at 160
bytes, so the entry cap is the binding one; at the cap a new scope goes in a new
registry) and 64 KiB for the claims index.

### 8.6 Immutable, Idempotent, and Repeatable Delivery

- Immutable: registry entries append-only; dependencies are the pinned set in
  `scripts/requirements-lint.txt` (`pyyaml==6.0.2`; re-read at build). No new
  dependency.
- Idempotent: the scripts only read files and git objects.
- Repeatable: on a branch, `python3 scripts/lint-plan-registry.py --base $(git
  merge-base origin/main HEAD) --head HEAD`; at a merged SHA on `main`,
  `python3 scripts/lint-plan-registry.py --base HEAD^ --head HEAD`;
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
| Validator false reject, or a red `main` | PR branch; the steps are unconditioned in the required `Fast validations` job, so every non-draft pull request in the repository is blocked | CI red on a good PR | Platform Engineering | Fix forward or revert in a pull request; that pull request runs its own `ci.yml`, so it can merge with no protection change | Any false reject |
| Validator false accept | `main` if unnoticed | A bad registry merges | Reviewer | Add a mutation test; correct by `REG-13` | Any escape |
| Base cannot be resolved | None | `IDR-GEN-1` / `REG-6` fails closed | Platform Engineering | Fix the checkout depth | Any occurrence |
| Run checks nothing | None | `IDR-GEN-2` fails | Platform Engineering | Fix the discovery | Any occurrence |
| A registry change skipped by a condition | PR branch | The steps have no condition; caught by the `CI-1` mutation pull requests | Platform Engineering | Remove the condition | Any occurrence |
| Registry renamed, moved or removed | PR branch | `REG-6` fails | PR author | Restore it | Any occurrence |
| Claims-index line inserted mid-file, or two claims for one scope | PR branch | `REG-13(a)` or `REG-10` fails in the PR's own CI; end appends conflict in git | PR author | Move the line to the end; rebase | Any occurrence |
| A plan row defines another plan's identifier | PR branch | `REG-5` fails | PR author | Remove the row | Any occurrence |
| A 3.x plan result changes | PR branch | Existing unchanged tests fail (the byte-identical comparison is one-time, `EG.IDR.3`) | PR author | Revert the integrity change | Any test failure |
| Standard `Status` or `Version` malformed | PR branch | `REG-9` fails on the introducing PR; a later fix PR on a bad base passes | PR author | Fix the cell | Any occurrence |
| A hostile PR edits the validator | PR branch | Not detected; ownership metadata only | Repository owner | Exception C closure (sibling plan) | n/a (Section 15) |

## 10. Observability and SLOs

| SLI | SLO/threshold | Measurement | Alert | Dashboard |
| --- | --- | --- | --- | --- |
| Registry check on `main` | 100% green, checked count greater than zero | The `Fast validations` result on `main` and the step's `checked n plans, m registries` line | A red `main` run is fixed forward | GitHub Actions |
| Mutation coverage | Every rule ID and `REG-2` condition has a failing test | Pytest count | A rule with no test | CI log |

No cluster metrics apply. The 3.x byte-identical comparison is a one-time check.

## 11. Security and Privacy

- Authentication and authorization: the validators grant nothing; the `.github/`
  edits and every push that differs under `.github/` in `D.IDR.4` need the owner's
  typed authorization naming the files.
- Tenant isolation, network, secrets: not applicable.
- Abuse controls: strict loader (Section 8.2), size caps, repository-relative paths
  (no `..`, no absolute path, no symlink leaving the repository), git object names
  validated as 40 hex characters and passed as arguments, never through a shell.
- Audit/custody: append-only registry and index; `REG-6`, `REG-10` and `REG-13` as
  integrity checks.
- Known gap (Section 3.2): a hostile pull request can run its own copy of the
  validator; CODEOWNERS is ownership metadata only until exception C closes.

## 12. Migration and Compatibility

- Order: contract (`D.IDR.1`), validators (`D.IDR.2`, `D.IDR.3`), CI-wiring
  candidate (`D.IDR.4`), review (`D.IDR.5`), merge of `D.IDR.2` and `D.IDR.3`, then
  merge of `D.IDR.4`, then the post-merge mutation pull requests. This order is the
  expected one; the dependency column carries the hard dependencies.
- Mixed-version behaviour: 3.x plans keep 3.x behaviour; a plan is checked when it
  declares 4.0.0 or later (or, being new and declaring a version, must declare at
  least the version in force); existing 4.x plans are accepted unchanged through the
  grandfather rule.
- No database, API or event change; no backfill; each pull request reverts
  cleanly.

## 13. Exit Gates

| ID | Assertion | D/invariant | Maturity transition | Method/command | Proof class | Pass threshold | Evidence | Validity/revalidation triggers | Result |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| EG.IDR.1 | Every deterministic Section 6 bullet maps to a rule ID or an A3 entry, the grammars are defined, and the contract is not a plan | D.IDR.1 | Specified | Static review of the contract against standard Sections 6 and 11, Section 1.1 and Section 8.4; `python3 scripts/lint-plan-template.py --require-canonical docs/governance/id-registry-contract.md` run on the contract | static | Zero unmapped bullets; grammars for the three cells, the Status cell, the claims index, the supersede transition, the parent/child model, the plan predicate, the phase-file rule and the single-document rule present; the template linter reports no error because `is_plan` is false. Minimum independence tier 2 | `docs/governance/id-registry-contract.md` | Standard Section 6 or 11 change; contract change | `PENDING` |
| EG.IDR.2 | The registry validator accepts every 4.x plan and registry on `main` and this plan's, and rejects a mutation of each rule and each `REG-2` condition | D.IDR.2 | Coded | `python3 -m pytest -q tests/test_lint_plan_registry.py`; on a branch `python3 scripts/lint-plan-registry.py --base $(git merge-base origin/main HEAD) --head HEAD`; at the merged SHA `python3 scripts/lint-plan-registry.py --base HEAD^ --head HEAD` | unit | Baseline passes (agent-lessons, closed packet, this plan, the sibling plan); one failing mutation per `IDR-GEN-1`, `IDR-GEN-2`, `REG-1` to `REG-13` and per `REG-2` condition, each citing its ID; the positive and child fixtures of `D.IDR.2` pass or fail as stated; the claims index seed covers every registry on `main`. Minimum independence tier 1 | Pytest output and the commands with SHA | Validator or contract change | `PENDING` |
| EG.IDR.3 | The integrity linter checks scoped plans, passes this plan and its normalised copy, and leaves every 3.x result byte-identical (checked once) | D.IDR.3 | Coded | For each `docs/**/*.md` at `--base` that has no scoped `D.`/`EG.` row: run the base-commit script (`git show <base>:scripts/lint-plan-integrity.py`) and the new script, capture stdout, stderr and exit code, and compare bytes; separately, for each scoped copy of the 3.x fixture, compare errors after normalising `D.X.n`/`EG.X.n` to `Dn`/`EGn` (`INT-2`); run the linter on this plan, its normalised copy, the sibling plan and its normalised copy; the withdrawn-middle-entry, unexplained-gap and mixed-plan fixtures | integration | Zero test edits to existing cases; zero byte differences; scoped fixture no longer skipped; this plan and its normalised copy pass; an orphan Exit Gate in a scoped fixture fails; the three registry-driven fixtures behave as stated. Minimum independence tier 1 | Pytest output and the comparison transcript | Linter change | `PENDING` |
| EG.IDR.4 | The CI steps run in the required job without a classifier condition and without `continue-on-error`, fail closed on each named mutation, pass on `main` with a nonzero checked count, run the tests on a validator-only change, and the new test files have code owners | D.IDR.4 | Coded | The post-merge mutation PRs listed in `D.IDR.4`; parse of `ci.yml` at the merged SHA for the three steps, their job name, absence of `if:` and of `continue-on-error`; dated `gh api repos/{owner}/{repo}/branches/main/protection` read showing `Fast validations` among required contexts; grep of `ci.yml` for trigger `pull_request`, `permissions: contents: read`, `--base`, `--head`; `gh api repos/{owner}/{repo}/codeowners/errors` | integration | Red on every named mutation, green on `main`; the steps are in the job named `Fast validations`; that context is required; no `if:` and no `continue-on-error`; zero CODEOWNERS errors; authorization references recorded; a determinism test (no network, no clock, same output twice) passes. Minimum independence tier 2 | CI run links, API outputs, owner authorization references | Workflow or CODEOWNERS change | `PENDING` |
| EG.IDR.5 | An independent reviewer and security reviewer attacked the validators, the contract and the CI wiring and no material finding is open | D.IDR.5 | None | Review record per Section 9 of the standard | static | Every attack, result and residual risk recorded; zero open material findings; the exact reviewed head named. Minimum independence tier 2 (a different model or an external reviewer) | `docs/evidence/plan-id-registry/review-idr-<UTC date>.md` | Any validator or wiring change after the review | `PENDING` |

## 14. Rollback

### 14.1 Triggers and Authority

A false reject, an escaped invalid input, or a changed 3.x result. The repository
owner authorizes the revert. A revert or fix-forward pull request that differs under
`.github/` (a revert of `D.IDR.4`) also needs the owner's typed authorization naming
branch, files and push (`AGENTS.md` Section 12).

### 14.2 Application and GitOps Reversal

Revert the offending pull request. The steps live in the required `Fast
validations` job, so a false reject or a red `main` blocks every non-draft pull
request; the revert or fix-forward pull request runs its own `ci.yml` and can merge
without any branch protection change. Reverting `D.IDR.4` alone leaves the
validators unused; reverting `D.IDR.2` or `D.IDR.3` first requires reverting
`D.IDR.4`. If exception A1 has already ended, the recovery is one pull request that
reverts `D.IDR.4` and adds the new ledger exception row together (that pull request
runs a `ci.yml` without the steps).

### 14.3 Database and Data Handling

None. A registry entry merged by mistake is corrected by `REG-13(c)`: withdraw it and
register a replacement under a new scope.

### 14.4 Event, Workflow, and Object Handling

None. CI runs in flight finish on the old workflow.

### 14.5 Rollback Verification

After a revert, `python3 -m pytest -q tests` and the remaining linters pass on the
reverted tree. A revert of `D.IDR.3` repeats the `EG.IDR.3` comparison. Entries
already merged stay.

## 15. Residual Risks and Deferred Work

| Risk/work | Severity | Temporary control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |
| Exception A's end condition names a deliverable of a closed packet; the successor wording is a proposal | High | The proposed consolidated row (single source); the owner merges it or decides otherwise | Repository owner | Before this plan is approved | Owner decision |
| A3 and A4 rules (register rows, roll-up, the existence half of claimed-before-referenced, Section 11 remainder, other deterministic rules, Sections 9/14/18 outside the gated chain) stay review-enforced | Medium | Scoped exceptions in the proposed row, expiry 2027-01-31 (relayed, `DOCUMENTED`) or a 4.1.0 change with validators | Repository owner | 2027-01-31 | Deferred |
| The agent-lessons plan cites `D.AL.7` and `EG.AL.7`, which no registry holds | Medium | Grandfathered A3 entry for the current state; a separate proposal for its own pull request: `docs/evidence/plan-id-registry-validator-plan/agent-lessons-citation-fix-proposal.md` | Repository owner | Before the A3 grandfather ends (2027-01-31) | Owner action |
| A hostile PR can edit the validator and pass itself (Section 3.2); CODEOWNERS is ownership metadata only (code-owner review off, 0 approvals, `VERIFIED` 2026-10-19T15:12Z) | Medium | Independence needs branch protection | Repository owner | Exception C expiry 2026-12-11 | Sibling plan independent-review deliverable |
| `D.IDR.4` is a `.github/` edit (two files) and its candidate pushes differ under `.github/` | Medium | Each push waits for the owner's typed message naming branch, files and push | Repository owner | At `D.IDR.4` | Owner action |
| The unconditioned steps make every non-draft pull request depend on the validator; a red `main` blocks all of them | Medium | Section 14.2 recovery; the validator reads a few small files | Platform Engineering | `D.IDR.4` | Deferred |
| A 4.x plan can never be deleted, moved, renamed or archived, including a mistaken or abandoned draft (`REG-6`, `REG-7`) | Low | A superseded plan is marked `SUPERSEDED` and its registry stays; a deliberate standard or plan change would be needed to remove one | Repository owner | First such case | Deferred |
| Identifier claim-through-review ordering and alias history are reviewer duties | Low | Plan reviewer checks them | Reviewer | Ongoing | Deferred |
| Existing 3.x plans are not registry-backed | Low | Historical plans stay as they are | Platform Engineering | Next plan revision | Deferred |
| Registry entries withdrawn by `REG-13` stay in the registry forever; a registry at its size cap cannot grow | Low | New scope goes in a new registry | Platform Engineering | Deferred | Deferred |
| Later maintenance of a validator needs a new review loop | Low | Stated; the sibling plan's gate covers its own validators only | Repository owner | First change | Deferred |

## 16. Evidence Manifest

| Evidence | D/EG | Plan revision | Proof class | Tested commit | Image digest | Target identity | UTC window | Captured by | Commands | SHA-256/immutable ID | Retention | Result | Limitations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| None yet | D.IDR.1 to D.IDR.5, EG.IDR.1 to EG.IDR.5 | 5 | static | Not yet verified | N/A | Not applicable | Not yet | Not yet | Not yet | Not yet | Repository history | `PARTIAL` | Plan only; no build has started |

### Closure Readiness and Verdict Reference

- Mandatory Exit Gates: all `PENDING`
- Required capability maturity: not met
- Rollback viability: not yet tested
- Residual-risk authorization: not yet requested
- Evidence Manifest: incomplete
- Readiness: `OPEN`
- Closure record: Not yet created
- Closure verdict/UTC/approver: Not yet
