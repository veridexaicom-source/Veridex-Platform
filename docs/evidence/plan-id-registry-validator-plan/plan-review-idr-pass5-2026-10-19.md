# Plan Review: VERIDEX-PLAN-ID-REGISTRY revision 5, Tier 2 pass 5 (final)

| Field | Value |
| --- | --- |
| Plan | `docs/governance/plan-id-registry-validator-plan.md` (`VERIDEX-PLAN-ID-REGISTRY`, revision 5, `DRAFT`, Tier B), `docs/governance/plan-id-registry-validator-plan-id-registry.yaml`, and the Status edit to `docs/governance/plan-standard-4-validator-alignment-plan.md` |
| Reviewed SHA | `7a0e9135` (branch `plan-va-split`). After `git fetch origin plan-va-split main`: `git rev-parse origin/plan-va-split` = `827ff2de3ce017959259a2ce80eafef845a6f523`; `git merge-base --is-ancestor 7a0e9135 origin/plan-va-split` true. The later commits `7225ea76`, `7d931bca` and `827ff2de` change Plan B, the draft row and add the citation-fix proposal only |
| Also read at the tip `827ff2de` | `docs/evidence/review-record-gate-plan/proposed-ledger-row-consolidated-draft.md` (row `O87`, the exception A successor text); `docs/evidence/plan-id-registry-validator-plan/agent-lessons-citation-fix-proposal.md`; Plan B and its registry (Parent cell, registry, normalised integrity run only) |
| Base read | `origin/main` `46409a2d`: `AGENTS.md`; standard 4.0.0 (Document control, Sections 6, 9, 9.1, 9.2, 10, 11, 12, 13.1, 14); ledger rows O82, O83, O84 (O85 to O87 are not on `main`); `.github/CODEOWNERS`; `.github/workflows/ci.yml` and every other workflow's triggers; `.github/scripts/classify-ci-changes.sh`; `scripts/lint-plan-integrity.py`; `scripts/lint-plan-template.py`; `scripts/requirements-lint.txt`; `scripts/requirements-plan-tests.txt`; `docs/governance/agent-lessons-plan.md` and its registry; the closed packet's registry; `docs/governance/multi-agent-governance-plan.md` (Document Control) |
| Earlier reports read | Plan A passes 1 to 4 (`docs/evidence/plan-id-registry-validator-plan/`), in full for pass 4 and through the finding tables and closure tables for passes 1 to 3 |
| Role | Tier 2 plan reviewer (`AGENTS.md` Agent Roles: Reviewer), adversarial |
| Pass | 5 of 5 for Plan A (the default cap, standard Section 9; count per plan after the split, row O84). Pass type: Full Context Review (standard Section 9.1), the final pass |
| Independence | Fresh session. No part in writing this plan, in passes 1 to 4 of Plan A, or in the closed packet's reviews. Model `claude-opus-5-5`. The revision 5 commit carries `Co-Authored-By: Claude Sonnet 5.5`, so this is a different model from that author (tier 2). Not authenticated |
| UTC time | 2026-10-19T19:30Z to 20:05Z |
| Verdict | **APPROVE FOR SPECIFIED** at `7a0e9135`: 0 material findings, 12 non-material findings, no `UNCONFIRMED` finding. Marking `Specified` is still the owner's approval (focus 6 below) |

## Commands run

On the exact SHA in throwaway worktrees under the session scratchpad, all removed afterwards (`wt-a` at `7a0e9135`, `wt-tip` at `827ff2de`, `wt-main` at `origin/main`). Python 3.11.9, PyYAML 6.0.2.

- `python scripts/lint-plan-template.py --require-canonical docs/governance/plan-id-registry-validator-plan.md`: passed. Same on the `SUPERSEDED` old plan: passed.
- `python scripts/lint-plan-integrity.py docs/governance/plan-id-registry-validator-plan.md`: passed (vacuously, no `| D<n> |` rows). Normalised copy (`D.IDR.n`/`EG.IDR.n` to `Dn`/`EGn`): passed.
- `python scripts/check-agent-contract.py`: passed. `python scripts/check-build-phase-adapters.py --strict`: PASS.
- `git diff origin/main...7a0e9135 -- docs/governance/plan-standard-4-validator-alignment-plan.md`: one line, the Status cell only. No file under `.github/` differs between `origin/main` and `827ff2de` (0 paths).
- ID cross-check, fenced code removed: 10 `IDR` IDs cited, all 10 registered. Other scoped IDs in prose: `D.AL.7`, `EG.AL.7`, `D.RRG.1` only. Rule IDs present: `IDR-GEN-1`, `IDR-GEN-2`, `REG-1` to `REG-13`, `INT-1`, `INT-2`, `CI-1`; no bare `GEN-n`. The rule list is numbered 1 to 15 with no duplicates. No bare 3.x-format token in Plan A or Plan B prose.
- Table cell counts outside fences: Plan A 85 rows, Plan B (tip) 135, the closed packet 96, agent-lessons 78: 0 mismatches each. Draft row `O87`: 5 cells, the same as O84.
- Weekday check of every labelled date (script): all 19 labels correct; slack Mon 2026-11-30 to Fri 2026-12-11 = 10 weekdays, as stated. 2027-01-31 is a Sunday; it is an expiry, not a working slot.
- **D1 dry run** (`tools/dryrun.py`, a reviewer prototype of `REG-1`, `REG-2` loader, `REG-5`, `REG-7`, `REG-10`, `REG-11` and the cell grammars, run on `wt-a` and `wt-tip`): event-stream strict loader on each registry; `Standard version` regex count; `Parent plan/register` grammar; first cells and `Depends on`/`Exit Gate`/`D/invariant` tokens of the canonical Section 6 and 13 tables checked against the plan's own registry (`claimed_by` = plan path, or an alias of such an entry) and the parent registry.
- **INT-1 prototype** (`tools/int1.py`): canonicalise aliases and scoped IDs through the registry, run the `origin/main` `check_text`, and allow a missing number only when it is a `withdrawn` entry. Fixtures F-a to F-f below.
- **Claims-index git fixture** (`gfx`): four seeded lines; pr1 and pr2 append the same scope at the end; pr3 inserts mid-file.
- **Combination fixture** (`gfx2`, LF preserved): a registry with scope X entries in the middle; branch `w` withdraws both X entries; branch `a` appends active `D.X.3`; both merged into `main`.
- **Contract-path fixture**: `docs/governance/id-registry-contract.md` with H1 `# Identifier Registry Contract`, a fenced scoped example row and the text `Parent plan/register` in prose: `lint-plan-template.py --require-canonical` passed, `is_plan` False, `lint-plan-integrity.py` passed. Control: an H2 `## Plan predicate` makes `is_plan` True.
- Standard Status grammar applied to every revision of the standard on `origin/main`: `ACTIVE` (3.0.0, 4.0.0) and `PENDING ACTIVATION` (3.0.0 governing) parse; `PROPOSED` (2.x history) is an error, none on `main` now.
- Workflow scan: only `ci.yml` and five service workflows run on `pull_request`; the five have path filters under `services/`, `tools/` and their own workflow file; `ci.yml` has `permissions: contents: read` and its one `secrets` match is a test file name. Standing read `gh api repos/veridexaicom-source/Veridex-Platform/branches/main/protection` at 2026-10-19T19:58:43Z: `strict: false`, 9 contexts including `Fast validations`, code-owner review off, 0 approvals, `enforce_admins: true`.

## Closure check of earlier findings

### Pass 4 material findings

| Finding | Status in revision 5 | Evidence |
| --- | --- | --- |
| P4-M1 cross-registry alias uniqueness rejects the baseline | **Closed.** `REG-7`: unique within one registry; the real `AL`/`VA` pair is a positive fixture and a `D.IDR.5` attack | D1: within each registry 0 duplicate aliases; across the four registries 12 shared aliases, 0 duplicate IDs, 0 duplicate scopes (`VERIFIED`) |
| P4-M2 Parent grammar rejects the closed packet and pairs the siblings | **Closed.** First word `None` (with or without full stop) means no parent and the rest is prose; otherwise the first backticked path | D1: closed packet `None. This plan is ...` = none; Plan A and Plan B (`None. Sibling plan, not a parent: ...`) = none; agent-lessons names `multi-agent-governance-plan.md`, which has no `ID registry` cell, so no parent registry (`VERIFIED`) |
| P4-M3 a plan defines another plan's identifier | **Closed.** `REG-5` split: a definition must be an `active` entry of the plan's own registry whose `claimed_by` equals this plan's path, or an alias of one; citations may also name the parent registry | Trace of the pass 4 attack: rows `D.RRG.1`/`EG.RRG.1` added to Plan A are not entries of the `IDR` registry, so `REG-5` fails. A child defining its parent's `D.AUTH.1` fails on `claimed_by`. All real registries use the plan path in `claimed_by` (D1, `VERIFIED`) |
| P4-M4 withdrawal fails the integrity linter; mixed plans undefined | **Closed.** `INT-1` reads the registry, maps aliases and scoped IDs to `(kind, scope, number)`, and allows a gap only for a `withdrawn` entry | F-b: `D.IDR.3`/`EG.IDR.3` withdrawn, rows removed, citations repointed: raw linter "D3: missing", "EG3: missing", both allowed, INT-1 PASS. F-c: same rows removed, registry still `active`: INT-1 fails on both. F-d: agent-lessons rows `D1`..`D6` plus `D.AL.7`/`EG.AL.7`: PASS (`VERIFIED` with the prototype) |
| P4-M5 contract path is a plan | **Closed.** Path `docs/governance/id-registry-contract.md`; `EG.IDR.1` requires no "plan"/"phase" in the name and no H1/H2 with "plan" or `# Phase` in the first 60 lines | Contract-path fixture: `is_plan` False, required step passes (`VERIFIED`) |
| P4-M6 existence half of claimed-before-referenced outside every exception | **Closed.** 1.1 moves the existence half to A3 with a grandfathered entry for `D.AL.7`/`EG.AL.7`; the review and ordering halves stay reviewer duties; A3 adds "the unenforced part of any rule that a validator enforces only in part, including a plan below 4.0.0 that Section 13.1 governs by 4.0.0" | Plan 1.1; draft row item (2) A3 text at `827ff2de` (`VERIFIED`, read) |

### Pass 4 non-material findings

| Finding | Status |
| --- | --- |
| P4-N1 `INT-2` in `D.IDR.2` | Closed (only in `D.IDR.3`/`EG.IDR.3`) |
| P4-N2 slack count | Closed ("Ten working days"; 10 weekdays) |
| P4-N3 `superseded_by` on an active entry | Closed (separate withdrawn example entry) |
| P4-N4 rebase changes the SHA | Closed (S4: do not rebase; close and reopen for a fresh merge commit). See P5-N5 on authorization |
| P4-N5 phase files | Closed (8.1: part of the master plan) |
| P4-N6 legacy `git mv` | Closed (a file with no `Standard version` cell is outside the new-plan rule) |
| P4-N7 1.1 restates A1's end event | Closed (1.1 cites `EG.IDR.4` met and defers to the row; `EG.IDR.4` includes "without a classifier condition") |
| P4-N8 row context self-contradiction | Closed ("outside Sections 6, 9, 11, 14 and 18") |
| P4-N9 Plan ID uniqueness | Closed (`REG-11`) |
| P4-N10 revert authorization | Closed (14.1) |
| P4-N11 Status template | Closed (literal templates and error message in 8.1) |
| P4-N12 Section 20 citation | Closed (3.1 cites Section 14 for the optional profile) |
| P4-N13 4.x plans permanent | Closed (Section 15 row) |

### Passes 1 to 3 and the closed packet

Pass 4 recorded every pass 1 to 3 finding closed or carried into P4-M1 to P4-M6; with those closed, none is open. No regression of them found. I re-checked three earlier fixes against revision 5: the registry step is unconditioned (pass 2 M1; `CI-1`), the version gate accepts migration, pending activation and moves (pass 2 M3; `REG-9`, 8.1), and the claims-index race is closed (pass 3 M3; `gfx` below). The closed packet's Q1 to Q3 and U1 are Plan B's or the ledger's; Plan A cites O82, O83, O84 and the proposed row.

## Answers to focus items

### 1. Does Plan A close the Section 6 part of exception A, with every unenforced rule under some exception?

Yes, provided the owner merges the proposed row. Every bullet of standard Section 6 maps to a rule ID, to A3 or to a reviewer duty (`VERIFIED`, reading Section 6 against plan 1.1 and 8.4):

- Format and registered scope: `REG-2(e)`, `REG-2(f)`, `REG-3`, `REG-13(b)`.
- Claimed before referenced: `REG-5` for table cells; the existence half elsewhere is A3 with a grandfathered entry; "through a reviewed change" is a reviewer duty.
- Registry fields: `REG-2`. Immutable, never reused: `REG-3`, `REG-6`, `REG-10`. Contiguity with withdrawn gaps: `REG-4` and `INT-1`.
- 3.x aliases and no new 3.x identifiers: `REG-7`, `REG-9`.
- Dependencies, phase ownership, coverage and Exit Gate mapping: `INT-1`.
- Roll-up and register rows: A3. Naming SHOULD and "a scope does not encode phase": the A3 catch-all and a reviewer duty.

A3 ("every other deterministic rule of Sections 6, 9, 11, 14 and 18 that no validator checks", including partly enforced rules) and A4 (everything outside those five sections) make the set exhaustive by construction. The draft row meets the standard's Document control MUST: each part has a scope, a reason, an expiry and affected Exit Gates (none). Its A1 rule list, end condition and checkpoint match plan 1.1 and S5.

Until the row merges, O82 item (2) still ties exception A's end to `D.VA.7`, which will never merge, so exception A ends at the 2026-12-11 expiry. That is an owner decision, and plan Section 15 lists it as High.

### 2. Validators: decidability and hostile inputs

- **Dry run on the real files.** D1 confirms every row of plan Section 2's table. The four plans each parse one `Standard version` (4.0.0). Their `Parent plan/register` cells parse as stated. The first-cell rows and aliases are 12 and 12 (agent-lessons), 14 and 12 (closed packet), 10 and 0 (Plan A) and 16 and 0 (Plan B, revisions 4 and 5). There are 0 errors. Every registry's `plan` equals its Plan ID and every `claimed_by` equals the plan path. One caveat: the literal phrase "the Section 6 and Section 13 tables" also covers agent-lessons' 6.1 build-state table, whose first cells are "Deliverable D1" (P5-N1). The dry run counts only the canonical tables.
- **Claims index under `strict: false`.** `gfx`: pr1 and pr2 (end appends) both pass the positional check; after pr1 merges, pr2 has a git CONFLICT. pr3 (mid-file insert) fails the positional check. The scope-claim race is closed. Other cross-file rules can still combine: `gfx2` merged a scope withdrawal and a concurrent active append in that scope cleanly. The result breaks `REG-13(b)` on `main`, a red-`main` state that a `REG-13(c)` fix-forward repairs (P5-N4).
- **Repair route.** Whole-scope repair (pass 4 trace) and single-entry withdrawal (F-b) both pass their own rules.
- **Version gate and Status grammar.** Sound against every real Status spelling and every real `Standard version` cell. There are 13 cells in 11 plan files on `main`, because two 3.x multi-phase plans carry two Document Control tables; the plan says "11 cells" (P5-N11).
- **Child/parent model.** It is decidable: the owner is found by stem; a child's Plan ID must be in `assigned`; definitions are bound by `claimed_by`; citations may name the parent registry read-only. Negative fixtures are listed in `D.IDR.2`.
- **Grandfather rule.** Agent-lessons and the closed packet are accepted unchanged. A future mixed agent-lessons plan passes `INT-1` (F-d).
- **Fail-closed.** Mandatory base, base equal to head, zero checked, `workflow_dispatch` red, strict loader (anchors, aliases, tags, merge keys, duplicate keys, multiple documents) and size caps are all stated. A combination of two empty-`scopes` registries is the one case where data PRs cannot repair a red `main` (P5-N4).
- **Byte-identical 3.x check.** Realistic. No file under `docs/` has a scoped first-cell row except the three scoped plans (`git grep` at the tip), so the comparison set is every other `docs/**/*.md`, and agent-lessons stays on the 3.x path.

### 3. CI wiring

- **Steps.** Three steps go in `fast-validation` (name `Fast validations`, required, `VERIFIED` by the standing read), with no classifier `if:` and no `continue-on-error`. The "Lint shared agent lessons" precedent is real (`ci.yml` lines 126 to 133). PyYAML comes from the unconditioned "Install pinned lint dependencies" step (`pyyaml==6.0.2`).
- **Draft skip.** The job-level `if:` skips drafts; the plan states this correctly.
- **Checked count.** `IDR-GEN-2` makes a zero count an error, and the `main` SLI requires a nonzero count.
- **Validator-only PR.** The unconditioned test step runs. The byte-identity test for the duplicated loader does not, because it lives in `tests/test_lint_plan_integrity.py`, which runs only under the classifier `plan` key (P5-N2).
- **Rollback.** A revert PR runs its own `ci.yml` (`DOCUMENTED` GitHub behaviour for `pull_request`). 14.1 requires the owner's typed authorization for a revert that differs under `.github/`.
- **Post-merge mutation PRs.** They touch only `docs/` and `scripts/`, so no secret-bearing workflow runs, and they are ordinary feature-branch pushes under `AGENTS.md` Section 12 (`VERIFIED`, workflow scan). The "directly under `docs/`" and "subdirectory" mutations need a base that contains such a registry, and none exists on `main` (P5-N8).
- **Hostile PR.** The plan states honestly that a hostile PR can edit the validator: 3.2, 8.3, 9, 11 and 15.

### 4. Tier B against `AGENTS.md` Section 14; `D.IDR.5` coverage

- **Tier.** Tier B is the owner's decision (relayed, `DOCUMENTED`). `D.IDR.2`, `D.IDR.3` and `D.IDR.4` touch security-controlling paths, so `AGENTS.md` Section 14 requires the full loop. The plan provides it:
  - builder self-check of up to 5 iterations (stated for `D.IDR.2` and `D.IDR.4`; 8.7 covers `D.IDR.3`);
  - an independent Tier 2 review and an independent security pass (`D.IDR.5`);
  - a merge only after the `D.IDR.5` record for the exact candidate head.
- **Pass count.** This plan does not use the Agent-Team profile, so the standard's "Tier B passes beyond 3" rule does not apply, and this fifth pass needs no recorded reason (standard Section 14, first paragraph; row O83).
- **`D.IDR.5` coverage.** It attacks the validators, the contract and the CI wiring. Its list has no attacks specific to `D.IDR.3`: withdrawn-gap handling, mixed alias and scoped rows, loader drift, a 3.x regression. Pass 4 asked for the withdrawn middle entry (P5-N9).

### 5. Internal consistency, Exit Gates, schedule

- **Mechanical checks.** Sixteen sections, cell counts, IDs, rule IDs, list numbering, revision numbers and weekdays are clean. No leftover revision 4 text: "within and across", "Eight working", the old contract path, "no-op" and "O86" are all absent.
- **Old plan.** The edit is the Status line only.
- **Small inconsistencies, all non-material.** `INT-2` is stated more generally than `EG.IDR.3` tests it (P5-N3). Section 11 asks for 40-hex object names while the commands pass `HEAD` (P5-N6). `EG.IDR.1`'s template-linter run proves `is_plan` false only indirectly (P5-N7). No Exit Gate advances to `Verified` (P5-N10). A few wording items are listed under P5-N11.
- **Exit Gates.** Each has a command or a review method and a threshold; none is unpassable.
- **Schedule.** S5's on-track test (`D.IDR.1`, `D.IDR.2`, `D.IDR.3` merged, `D.IDR.5` recorded) matches the draft row's checkpoint. S6 and S7 fall before the 2026-12-11 expiry with 10 working days of slack. The tightest dependency is S1 (approval by 2026-10-30).

### 6. Owner decisions, not planner defects

- Merge (or not) the consolidated row `O87`: the exception A successor (A1 to A4), the 2027-01-31 date, the grandfathered existence half. Plan B's "unapproved" option choice is in the same row. Without it, exception A ends at 2026-12-11 under O82.
- Approve Plan A for `Specified` after this pass.
- Typed authorizations for every push and every agent-caused PR event on a branch that differs under `.github/` (the `D.IDR.4` candidate, its close and reopen, a revert) and for the merge. None is granted, and the plan assumes none.
- Accept the hostile-PR residual until exception C closes, and accept Tier B.
- Accept that a 4.x plan and its registry can never be deleted, moved or archived (`REG-6`, `REG-7`).
- Send (or not) the agent-lessons citation-fix proposal as its own pull request. It is not part of Plan A.

## Findings

| ID | Severity | Finding | Evidence | Required change | Material |
| --- | --- | --- | --- | --- | --- |
| P5-N1 | Low | `REG-5` checks "the first cell of every row of the Section 6 and Section 13 tables". Read literally, that includes agent-lessons' 6.1 build-state table, whose first cells are "Deliverable D1", "Deliverable D2" and "Deliverables D3 to D6": neither entries nor aliases. The plan's own dry run counts only the 12 canonical rows, and `EG.IDR.2` requires the baseline to pass, so a builder must take the narrow reading | `VERIFIED`: `agent-lessons-plan.md` lines 180-204 on `origin/main`; D1 limited to canonical headers | In 8.4 `REG-5` (and `IDR-GEN-1`), say "the Section 6 deliverables table and the Section 13 Exit Gate table, identified by their canonical header rows (the `CANONICAL_MARKERS` of `lint-plan-template.py`)" | No |
| P5-N2 | Low | The byte-identity test for the duplicated registry loader sits in `tests/test_lint_plan_integrity.py`, which runs only under the classifier's `plan` key. The classifier does not set `plan` for `scripts/lint-plan-registry.py`. A PR that edits only the validator's loader therefore merges without the identity test, on the PR and on the push run. The next unrelated PR that touches `docs/**/*.md` turns red | `VERIFIED`: `classify-ci-changes.sh` (no pattern matches `scripts/lint-plan-registry.py`); `ci.yml` conditional pytest list; plan `D.IDR.3`, `CI-1` step (3) | Put the identity assertion in `tests/test_lint_plan_registry.py` (unconditioned step), or add `tests/test_lint_plan_integrity.py` to the unconditioned pytest step | No |
| P5-N3 | Low | `INT-2` is stated generally ("a copy of a scoped plan ... gives the same result as the scoped run"). That is false for a plan with a withdrawn gap, and for one that fails a scoped-only check (orphan Exit Gate, cell count). `EG.IDR.3` applies `INT-2` only to scoped copies of the 3.x fixture, so the gate is satisfiable | `VERIFIED`: F-b (normalised raw errors "D3: missing", "EG3: missing"; scoped `INT-1` PASS) | Restrict `INT-2` in 8.4 to "scoped copies of a 3.x fixture with no withdrawn entry", as `EG.IDR.3` uses it | No |
| P5-N4 | Low | "Concurrency: see `REG-13`" overclaims. Index conflicts close the scope-claim race only. With `strict: false`, two individually green PRs can combine into an invalid `main`. Demonstrated: a scope withdrawal and a concurrent active append in that scope merge cleanly (`gfx2`), breaking `REG-13(b)`. Every PR is then red until a `REG-13(c)` fix-forward, which is possible. One case cannot be repaired by data PRs: two concurrent new plans with the same Plan ID and empty `scopes` registries touch no index line, so they do not conflict. On `main`, `REG-11` then fails, and `REG-6`, `REG-7` and `REG-11` forbid every rename, removal or Plan ID change. Recovery needs a validator change or the `D.IDR.4` revert (14.2, owner authorization) | `VERIFIED`: `gfx2` clean merge with `D.X.1`/`D.X.2` withdrawn and `D.X.3` active. Empty-`scopes` case: trace over 8.4 `REG-2`, `REG-6`, `REG-11`, `REG-13`; reachability `ASSUMED` (needs a plan with no identifiers) | Add to `REG-2`: `scopes` is non-empty (so every new registry touches the index). In 8.4 state that cross-file combinations under `strict: false` are caught by the push run and fixed forward under `REG-13(c)` | No |
| P5-N5 | Low | S4 tells the builder to close and reopen the `D.IDR.4` PR. The branch differs under `.github/`, so under `AGENTS.md` Section 12 (a) any agent-caused PR event on it (open, reopen) is a mutation that needs the owner's authorization. S3, 3.3, 11 and the `D.IDR.4` closure name only "pushes". `AGENTS.md` binds anyway | `AGENTS.md` Section 12 standing-reads paragraph; plan S3, S4, 3.3, 11 | Say "every push, pull-request open or reopen, or other agent-caused event on a branch that differs under `.github/`" | No |
| P5-N6 | Low | Section 11 says git object names are "validated as 40 hex characters". The local and post-merge commands in 8.3, 8.6 and `EG.IDR.2` pass `HEAD` and `HEAD^`. A literal implementation rejects its own `EG.IDR.2` command | Plan 8.3, 8.6, 11, `EG.IDR.2` | State that `--base`/`--head` are resolved with `git rev-parse --verify <rev>^{commit}` to a 40-hex name before use, or write the commands as `$(git rev-parse HEAD^)` | No |
| P5-N7 | Low | `EG.IDR.1` proves "`is_plan` is false" by a passing `lint-plan-template.py --require-canonical` run. A canonical plan also passes, so the run does not distinguish the two | `scripts/lint-plan-template.py` `check` returns `[]` when not a plan; contract fixture | Add a direct check: `python3 -c "import importlib.util,pathlib; ... assert not m.is_plan(p, p.read_text())"` | No |
| P5-N8 | Low | `EG.IDR.4`'s named mutations "a registry edit and a registry deletion directly under `docs/`" and "in a subdirectory" need a base that holds such a registry. Every registry on `main` is in `docs/governance/`, and creating one elsewhere on `main` is permanent (`REG-6`, `REG-7`) | `VERIFIED`: `git ls-tree -r origin/main docs` (2 registries, both in `docs/governance/`); `ci.yml` `pull_request` has no branch filter | State that these mutations run as PRs against a fixture base branch that holds the registry | No |
| P5-N9 | Low | `D.IDR.5`'s attack list has no `D.IDR.3`-specific attack: a withdrawn entry used to hide a missing row, an unexplained gap, mixed alias and scoped rows, loader drift between the two copies, a 3.x output change. Pass 4 asked for the withdrawn middle entry | Plan `D.IDR.5` Tests cell; pass 4 focus 4 | Add these attacks | No |
| P5-N10 | Low | The capability requires `Verified`, and 7.6 cites `EG.IDR.2` to `EG.IDR.5` as its proof, yet no Exit Gate has the maturity transition `Verified`. `EG.IDR.4` (post-merge CI) is marked `Coded` | Plan Sections 6, 7.5, 7.6, 13 | Mark `EG.IDR.4` (and `D.IDR.4`) as the `Verified` transition, or say in 7.6 which gate closes it | No |
| P5-N11 | Low | Wording, several items. (a) 1.1 "machine-enforced for 4.x plans": `INT-1`'s new checks apply to scoped plans only, and alias-only 4.x plans keep 3.x checks (covered by A3's partial-enforcement clause; say so). (b) "`VERIFIED` against the 11 cells": `main` has 13 cells in 11 plan files; the grammar should say the first Document Control table outside fenced code is read. (c) The `D.IDR.4` Rollback cell cites 14.2 for authorization; the sentence is in 14.1. (d) 14.2 "reverting `D.IDR.3` first requires reverting `D.IDR.4`": not needed, since `CI-1` calls only `D.IDR.2` files; safe but inexact | `git grep` of `\| Standard version \|` on `origin/main`; plan 1.1, 8.2, 14.1, 14.2, `D.IDR.4` | Correct the four sentences | No |
| P5-N12 | Low | The plan does not say whether an `active` registry entry with no plan row is allowed. The citation-fix proposal (option B) states that `INT-1` would reject it; under `INT-1` as written, a number above the highest row is not a gap. The proposal is not under review | Plan 8.4 `INT-1`; proposal at `827ff2de` | Define it in `D.IDR.1` (allowed, or a Section 6 coverage error) | No |

## Attacks tried

| Attack | Result |
| --- | --- |
| Run the rules by hand on agent-lessons, the closed packet, Plan A and Plan B (both revisions) | All accepted; 12 shared aliases allowed; no duplicate ID or scope (D1) |
| Parse every `Parent plan/register` cell | As the plan states; no sibling becomes a parent |
| Plan A defines `D.RRG.1`/`EG.RRG.1` as its own rows | Rejected by `REG-5` (`claimed_by`/own registry) |
| Withdraw a middle entry; remove its rows; repoint citations | Accepted by `INT-1` (F-b); the same without the withdrawal is rejected (F-c) |
| Mixed agent-lessons plan (`D1`..`D6` plus `D.AL.7`) | Accepted (F-d) |
| `INT-1` on Plan B (tip) and the closed packet | Pass (F-e, F-f) |
| Claims-index mid-file insert; two end appends | Positional FAIL; git CONFLICT (`gfx`) |
| Withdraw scope X while another PR appends an active X entry | Clean merge; `REG-13(b)` broken on `main`; repairable (P5-N4) |
| Two empty-`scopes` registries for one Plan ID | Trace: no index conflict; `main` red; no data repair (P5-N4) |
| Validator-only change to the loader | Registry tests run; identity test does not (P5-N2) |
| Contract at its path with headings without "plan" | Not a plan; required step passes. An H2 with "plan" makes it a plan (guarded by `EG.IDR.1`) |
| Standard Status at every historical revision | Grammar holds |
| `Standard version` regex on every real cell | One match each |
| Post-merge mutation PRs trigger a secret-bearing workflow | No: path filters and `contents: read` |
| `.github/` changes assumed authorized | No; no `.github/` path differs on the branch |
| Old plan edit beyond Status | None |
| Every labelled date | Correct weekdays |
| Every table | No cell-count mismatch |
| IDs and rule IDs | Cross-check clean |
| Normalised Plan A through the current linter | Pass |

## Not proven

- The future validators' behaviour. Every result above is a trace or a reviewer prototype (`tools/dryrun.py`, `tools/int1.py` in the session scratchpad, not retained in the repository), not the deliverable.
- Live CI behaviour: the mutation PRs, a revert PR running its own `ci.yml`, a reopened PR getting a fresh merge commit, and a skipped draft job reporting success (`DOCUMENTED`/`ASSUMED`, not tested).
- Whether the owner typed the relayed decisions: Tier B, the grandfather rule, A3/A4 and 2027-01-31, the separate citation fix (`UNKNOWN`).
- The revision 5 author's model comes from the commit trailer, which is not authenticated.
- No security-area finding is left undemonstrated, so this pass raises no `UNCONFIRMED` item.

## Count and what the cap means

Pass 5 of Plan A, the final Full Context Review at the default cap of five: **12 findings, 0 material, 12 non-material** (P5-N1 to P5-N12), no `UNCONFIRMED`. All six pass 4 material findings and all thirteen pass 4 non-material findings are closed. No regression meets standard Section 9.2. The loop reaches a passing stop on `7a0e9135` (standard Section 9.1), so `BLOCKED_REVIEW_CAP` does not apply and no micro-plan split is needed.

A passing stop holds only for the exact SHA reviewed. Any edit to the plan after this pass would need another Full Context Review, and the cap leaves none. The planner should therefore not revise the plan for these items. Carry P5-N1 to P5-N12 as recorded non-material findings into the `D.IDR.1` contract, which the plan already makes the place where the grammars, the plan predicate and the rules are defined, and into the `D.IDR.2` to `D.IDR.5` builds. `EG.IDR.1` and `D.IDR.5` review them there.

Recommended next step: the owner decides whether to approve Plan A at `7a0e9135` for `Specified`, and whether to merge the consolidated row `O87`.
