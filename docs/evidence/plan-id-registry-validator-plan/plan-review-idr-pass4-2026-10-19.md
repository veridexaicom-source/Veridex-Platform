# Plan Review: VERIDEX-PLAN-ID-REGISTRY revision 4, Tier 2 pass 4

| Field | Value |
| --- | --- |
| Plan | `docs/governance/plan-id-registry-validator-plan.md` (`VERIDEX-PLAN-ID-REGISTRY`, revision 4, `DRAFT`, Tier B), `docs/governance/plan-id-registry-validator-plan-id-registry.yaml`, and the Status edit to `docs/governance/plan-standard-4-validator-alignment-plan.md` |
| Reviewed SHA | `b166c0fe167648db229098687390004f2ca0b499` (branch `plan-va-split`; after `git fetch origin plan-va-split main`, `git rev-parse origin/plan-va-split` = `65e8769bad66460c5f1517bd577e43e462562412`; `git merge-base --is-ancestor b166c0fe origin/plan-va-split` true; the later commits `61b230ff` and `65e8769b` change Plan B and the draft row only) |
| Also read | Draft row `docs/evidence/review-record-gate-plan/proposed-ledger-row-o86-draft.md` at `65e8769b`; Plan B and its registry at `65e8769b` (Parent cell, registry, normalised integrity run only) |
| Base read | `origin/main` `46409a2d`: `AGENTS.md`; standard 4.0.0 (Sections 1, 6, 9, 9.1, 9.2, 11, 13.1, 14, 18, 20); `docs/build-workflow.md`; ledger rows O47, O82, O83, O84; `.github/CODEOWNERS`; `.github/workflows/ci.yml`; `.github/scripts/classify-ci-changes.sh`; `scripts/lint-plan-integrity.py`; `scripts/lint-plan-template.py`; `docs/governance/agent-lessons-plan.md` and its registry; the closed packet's plan and registry |
| Earlier reports read | Plan A passes 1, 2, 3 (`docs/evidence/plan-id-registry-validator-plan/`); closed packet pass 5 (finding table) and, through pass 2 and 3 closure tables, passes 1 to 4 |
| Role | Tier 2 plan reviewer (`AGENTS.md` Agent Roles: Reviewer), adversarial |
| Pass | 4 for Plan A (count per plan after the split, row O84); pass type Full Context Review (standard Section 9.1) |
| Independence | Fresh session; no part in writing this plan, in passes 1 to 3, or in the closed packet's reviews. Model `claude-opus-5-5`. The revision 4 commit carries `Co-Authored-By: Claude Sonnet 5.5`, so relative to that author this is a different model (tier 2), not authenticated |
| UTC time | 2026-10-19T19:06Z |
| Verdict | **CHANGES REQUESTED** (6 material findings) |

## Commands run

On the exact SHA in a throwaway worktree under the session scratchpad (removed afterwards), Python 3.11, PyYAML 6.0.2:

- `python scripts/lint-plan-template.py --require-canonical docs/governance/plan-id-registry-validator-plan.md`: passed. Same on the SUPERSEDED old plan: passed.
- `python scripts/lint-plan-integrity.py <plan>`: passed, vacuously (no `| D<n> |` rows).
- Normalised copy (`D.IDR.n`/`EG.IDR.n` to `Dn`/`EGn`) through the current integrity linter: passed. Same for Plan B (`RRG`) and the closed packet (`VA`): passed.
- `python scripts/check-agent-contract.py`: passed. `python scripts/check-build-phase-adapters.py --strict`: PASS.
- ID cross-check, fenced code removed: 10 IDs cited, 10 registered, 0 unregistered, 0 uncited, 0 3.x-format tokens; rule IDs `IDR-GEN-1`, `IDR-GEN-2`, `REG-1`..`REG-13`, `INT-1`, `INT-2`, `CI-1`; no bare `GEN-n` left.
- Table cell count over all 87 table rows outside fences: 0 mismatches. Draft row O86: 5 cells, as rows O82 to O84.
- `git diff origin/main...b166c0fe -- docs/governance/plan-standard-4-validator-alignment-plan.md`: one line, the Status cell only.
- Fixture F1 (claims index): local git repository with a three-line index; branches pr1/pr2 append at the end, pr3 inserts after line 1, pr4 withdraws line 2 and appends; positional prefix check (base lines equal or `active`→`withdrawn` only, new lines after the last base line) and merges into `main`.
- Fixture F2 (aliases): every `*-id-registry.yaml` under `docs/` on `origin/main`, `alias_of` values counted across registries.
- Fixture F3 (REG-5 / grandfather prototype): first cells and `Depends on`, `D/invariant`, `Exit Gate` cells of the Section 6 and 13 tables of the four 4.x plans checked against their own registries' `active` IDs and aliases; non-ASCII first cells.
- Fixture F4 (withdrawn gap): the normalised plan with the `D3`/`EG3` rows removed (a withdrawn `D.IDR.3`), through the current integrity linter.
- Fixture F5 (contract path): a minimal file at `docs/governance/plan-id-registry-contract.md` through `lint-plan-template.py` (as the required "Validate changed plans and phases" step runs it on an added file).
- Grammar checks: the `Standard version` regular expression on all 15 cells on the branch tip; the standard's Status and Version cells at every commit that touched it; weekdays of every schedule date.
- Standing read `gh api repos/veridexaicom-source/Veridex-Platform/branches/main/protection` at 2026-10-19T19:03:30Z: `strict: false`, 9 contexts including `Fast validations`, code-owner review off, 0 approvals, `enforce_admins: true`.

## Closure check of earlier findings

### Plan A pass 3 (P3-M1 to P3-M6, P3-N1 to P3-N16)

| Finding | Status in revision 4 |
| --- | --- |
| P3-M1 agent-lessons plan rejected; no index seed | **Closed for the agent-lessons plan alone** (grandfather rule in `REG-7`, prose excluded in `REG-5`, seeding of `AL`, `VA`, `IDR`, `RRG` defined, baseline and `D.IDR.5` attack added; F3 passes all four plans). **Regression:** the same `REG-7` makes `alias_of` unique across registries, and the two registries on `main` share all twelve aliases, so the baseline still fails (P4-M1) |
| P3-M2 tests skipped on a validator-only change | **Closed**: unconditioned install and pytest steps in `CI-1`; validator-only mutation PR in `EG.IDR.4` |
| P3-M3 index race and broken repair route | **Closed for the race** (F1: mid-file insert fails the positional check in its own CI; end appends conflict). **Closed for a whole-scope repair** (trace: withdrawn scope stays in `scopes`, line and entries withdrawn, new scope appended; passes `REG-6`, `REG-10`, `REG-13`, `INT-1`). The single-entry correction of 14.3 still fails (P4-M4). 14.2 now reverts and adds the row in one PR |
| P3-M4 `D.IDR.4` row cell count | Closed (0 mismatches) |
| P3-M5 `REG-11` rejects every child | Closed (owner by stem, child Plan ID in `assigned`, append-only, positive and negative child fixtures). New weakness in the row-ID binding (P4-M3) |
| P3-M6 malformed Status passes then deadlocks | Closed (head standard parsed; base only for the comparison; grammar defined; red-introducing and green-fix fixtures). Checked against every real spelling: `` `ACTIVE` — ``, `` `PENDING ACTIVATION` — not in force. Version 3.0.0 ``, and `PROPOSED` (2.x history, an error, none on `main` now) |
| P3-N1 revision numbers | Closed |
| P3-N2 duplicate list number | Closed (1 to 15) |
| P3-N3 restated draft text | Closed: 1.1 cites row O86 as the single source. It still restates A1's end event without "no classifier condition" (P4-N7) |
| P3-N4 Exit Gate mapping overclaim | Closed (new `INT-1` check; 1.1 lists the sixteen-sections rule and branch protection with owners) |
| P3-N5 4.x move | Closed (`REG-7`, 3.2) |
| P3-N6 `REG-2(g)` | Closed (exact field grammars, `schema` equals `1`) |
| P3-N7 `IDR-GEN-2` vs `CI-1` | Closed |
| P3-N8 plan predicate | Closed in principle (`is_plan` plus exclusions). It makes the `D.IDR.1` contract a plan (P4-M5) |
| P3-N10 exact candidate head | Mostly closed (branch from `main` with two files; static at S4). A rebase still changes the SHA (P4-N4) |
| P3-N11 every `.github/` push | Closed |
| P3-N12 post-merge command | Closed (8.3, 8.6, `EG.IDR.2`) |
| P3-N14 `assigned` mutability | Closed |
| P3-N15 multi-document, null, index cap | Closed |
| P3-N16 blast radius | Closed |

### Plan A passes 1 and 2

Pass 3 recorded every pass 1 and pass 2 finding closed or carried into P3-M1 to P3-M6. With those closed as above, no pass 1 or pass 2 finding is open. No regression of them found.

### Closed packet `VERIDEX-PLAN-STANDARD-4-VALIDATORS`

The pass 5 findings Q1 to Q3 and U1 are Plan B's or the ledger's; Q1 (rebase on O82) is closed for Plan A, which cites O82, O83, O84 and the proposed O86. Revision 4 deliberately drops the closed packet's `pull_request_target` design (its P1) for the registry step and states the hostile-PR gap openly (3.2, 8.3, 9, 11, 15); that is an owner-accepted residual, not a regression.

## Answers to focus items

### 1. Does Plan A close the Section 6 part of exception A, every unenforced rule under some exception?

Mostly. The A1 to A4 split in row O86 covers Sections 6, 9, 11, 14, 18 (A1 enforced, A2 Plan B's gated chain, A3 catch-all for the rest of those five sections) and everything else (A4); every Section 6 bullet and every Section 11 bullet maps to A1, A3, an existing linter or exception C (`VERIFIED`, reading standard Sections 6 and 11 against plan 1.1 and the draft row). Two gaps:

- Plan 1.1 and row O86 class "an identifier was claimed by a reviewed change before it was referenced" as "not deterministic, so not an exception". Only the "reviewed" half is non-deterministic. The other half, that every scoped identifier referenced in a plan, packet or evidence record exists in a registry at that commit, is deterministic, and `REG-5` deliberately excludes prose and evidence. It is violated on the branch tip today: `docs/governance/agent-lessons-plan.md` prose cites `D.AL.7` and `EG.AL.7`, which no registry holds (P4-M6).
- A3's wording ("every other deterministic rule ... that no validator checks") does not say it covers the unenforced part of a rule that A1 enforces only in part (`REG-5` reads table cells only; plans declaring below 4.0.0 are not checked, although 13.1 governs an unapproved packet by the version in force: on `main`, `unit-15-sops-age-plan.md` is `PROPOSED` and `unit-3-argocd-control-plane-closure-plan.md` is `DRAFT`, both declaring 2.0.1). Folded into P4-M6.

The draft row's context cell says "the rules of Sections 6 and 11 outside the five sections O82 names", which is self-contradictory (P4-N8).

### 2. Validators: decidability and hostile inputs

- **Grandfather rule against the agent-lessons plan.** By hand (F3): every first cell and every `Depends on`/`D/invariant`/`Exit Gate` token in its Sections 6 and 13 (including the 6.1 build-state table) is an alias of an `active` `AL` entry; no non-ASCII first cell; `REG-1`, `REG-8`, `REG-11` hold. Within its own registry the plan passes. Across registries it fails: `REG-7` "`alias_of` ... is unique within and across registries", and `agent-lessons-plan-id-registry.yaml` and `plan-standard-4-validator-alignment-plan-id-registry.yaml` on `main` both carry `D1`..`D6` and `EG1`..`EG6` (F2: 12 collisions). `REG-6` forbids editing either. The baseline of `EG.IDR.2` cannot pass and, with the unconditioned step, every PR would be red (P4-M1).
- **Parent cell grammar.** "The first backticked repository path ... Anything else is an error" has no `None` form. The closed packet's cell is "None. This plan is the validator alignment ..." with no path: an error, so the baseline fails again. Plan A's own cell "None. Sibling plan: `docs/governance/review-record-gate-plan.md` ..." is read as naming Plan B, which has an `ID registry` cell, so Plan B's registry becomes Plan A's parent registry, and Plan A's becomes Plan B's (P4-M2).
- **Row ownership.** `REG-5` lets the first cell of a row (the identifier the row defines) be any `active` entry of the plan's own or parent registry; nothing binds a row's identifier to an entry whose `claimed_by` is this plan. With the misparsed parent, Plan A can add rows `D.RRG.1`/`EG.RRG.1` and pass every rule; a real child can define rows for its parent's scopes. One identifier is then a deliverable in two plans (P4-M3).
- **Withdrawal.** `INT-1` reuses the existing per-scope contiguity, which reads only plan rows, and `INT-2` requires the scoped result to equal the normalised 3.x result. A withdrawn middle entry is a permitted gap (standard Section 6) and the plan's own correction path (`REG-13(c)`, 14.3); the plan row must then be removed (else `REG-5`: "a cited withdrawn identifier is an error"), and F4 shows the linter then fails "D3: missing; deliverable IDs must be contiguous". Mixed plans (aliased `D<n>` rows plus new `D.AL.7` rows, the path agent-lessons 6.1 announces) are not defined for `INT-1` either (P4-M4).
- **Claims index under `strict: false`.** F1: pr1 positional PASS and merged; pr2 (end append) positional PASS but git CONFLICT after pr1; pr3 (mid-file insert) git-clean merge but positional FAIL in its own CI (the step runs on `github.sha`, the merge commit, against `pull_request.base.sha`); pr4 (status edit plus append) positional PASS, conflicts after pr1. The race is closed. The whole-scope repair passes its own rules by trace.
- **Version gate, migration, pending activation, moves.** Sound against the 15 real `Standard version` cells (exactly one match each; the 16th spelling is the scaffold placeholder inside a fence) and the real Status history. `git mv` matching by Plan ID covers every versioned plan (all 11 carry a Plan ID); a legacy plan with no Plan ID cell moved by `git mv` is treated as new (P4-N6). The `PENDING ACTIVATION` form depends on the word "Version" preceding the governing version in prose (P4-N11).
- **Plan predicate.** `is_plan` returns true for any `docs/**/*.md` whose name contains "plan" or "phase" or whose first 60 lines have a heading matching "plan". The `D.IDR.1` contract at `docs/governance/plan-id-registry-contract.md` is therefore a plan for both the existing required step and the new validator (P4-M5). Phase files (`<plan-stem>-phases/<prefix>-<n>.md`, the standard's own SHOULD layout) are plans too; their handling is undefined (P4-N5).
- **Strict loader, caps, paths.** Unchanged from pass 3 and sound (event stream sees anchors, tags, aliases, second documents; no alias expansion, so no alias bomb).
- **Fail-closed.** `IDR-GEN-1` (mandatory base, base equal to head, `--no-renames`), `IDR-GEN-2` (zero checked is an error), `workflow_dispatch` red: sound and stated.
- **Byte-identical 3.x check.** Realistic: base-commit script and new script on each `docs/**/*.md` with no scoped row, stdout, stderr and exit code compared once; the existing tests stay unchanged.

### 3. CI wiring

- Three steps in `fast-validation` (name `Fast validations`, a required context, `VERIFIED` by the standing read), none under the classifier `if:`, no `continue-on-error`; the "Lint shared agent lessons" precedent at `ci.yml` lines 126-133 is real. A validator-only PR now runs the tests (closes P3-M2).
- Draft PRs: job-level `if:` at `ci.yml` line 28 skips them; the plan states the reason correctly.
- Checked count: `IDR-GEN-2` and the `main` SLI require a nonzero count; always at least 3 4.x plans exist.
- Rollback: the revert PR runs the `ci.yml` of its own merge commit (`DOCUMENTED` GitHub behaviour, not tested); 14.2 adds the ledger row in the same PR. The revert differs under `.github/`, so its push needs the owner's typed authorization; 14.1 says only "the owner authorizes the revert" (P4-N10).
- Honesty about the hostile PR: stated in 3.2, 8.3, 9, 11 and 15.
- `ci.yml` uses no `secrets.` reference and only `contents: read`, so the post-merge mutation branches (no `.github/` diff) are ordinary feature-branch pushes under `AGENTS.md` Section 12 (`VERIFIED`, grep of `ci.yml`).

### 4. Tier B against `AGENTS.md` Section 14; `D.IDR.5` coverage

Tier B is the owner's decision (relayed). The validators, `ci.yml` and `CODEOWNERS` are security-controlling paths, so `AGENTS.md` Section 14 requires the full loop; the plan gives builder self-check up to 5, an independent Tier 2 review and an independent security pass, and `D.IDR.2`, `D.IDR.3`, `D.IDR.4` each merge only after the `D.IDR.5` record for its exact candidate. Plan A does not opt into the Agent-Team profile (8.7), so the standard's Tier B "passes beyond 3" rule and row O83's gate do not apply (`VERIFIED`, standard Section 14 first paragraph, O83 item 1). The `D.IDR.5` attack list should add the cross-registry alias, the Parent `None`/sibling cell, a row defining another plan's identifier, and a withdrawn middle entry (P4-M1 to P4-M4).

### 5. Internal consistency, Exit Gates, schedule

- Sixteen sections, cell counts, ID cross-check, list numbering (1 to 15), revision numbers, section references: clean. No leftover revision 3 text found ("cannot be prevented", "ledger row first", "every plan PR", bare `GEN-` all absent).
- `INT-2` is listed among `D.IDR.2`'s registry-validator mutations, but it is an integrity-linter property of `D.IDR.3`, on which `D.IDR.2` does not depend (P4-N1).
- 8.2's YAML example puts `superseded_by` on an `active` entry, which `REG-13(c)` and the comment beside it forbid (P4-N3).
- 3.1 says Section 20 asks for traceability "only in the Agent-Team candidate gate"; the candidate gate is Section 18, and Section 20 opens "Every changed artifact must trace to a deliverable or Exit Gate". The conclusion holds because Section 14 makes Sections 14 to 21 optional for non-Agent-Team packets (P4-N12).
- Exit Gates are falsifiable with commands. `EG.IDR.2` cannot pass as specified (P4-M1, P4-M2); `EG.IDR.1`'s evidence file cannot merge at its path (P4-M5).
- Schedule: every date is a weekday (2026-10-30 Fri, 11-03 Tue, 11-06 Fri, 11-13 Fri, 11-17 Tue, 11-20 Fri, 11-25 Wed, 11-27 Fri). The slack 2026-11-30 to 2026-12-11 is 10 weekdays, not eight (P4-N2). The S5 on-track definition matches the draft row. S1 (2026-10-30) now needs pass 5, the cap: if pass 5 still finds a material defect, Plan A stops at `BLOCKED_REVIEW_CAP`, which would put A1's 2026-12-11 expiry at risk.

### 6. Owner decisions, not planner defects

- Merge (or not) the O86 row: the exception A restatement, the 2027-01-31 date, the unapproved-state option, and U5's acknowledgement (Plan B). Whether the deterministic half of claim-before-reference goes into A3 or is accepted openly as unenforced is a planner fix to the text, but which way is the owner's choice.
- Typed authorizations for every push that differs under `.github/` (the `D.IDR.4` candidate, a revert) and for the merge; none is granted and the plan assumes none.
- Accepting the hostile-PR residual until exception C closes; Tier B.
- Whether a 4.x plan may ever be deleted or archived (impossible under `REG-6`/`REG-7` as written; P4-N13).

## Findings

| ID | Severity | Finding | Evidence | Required change | Material |
| --- | --- | --- | --- | --- | --- |
| P4-M1 | High | **`REG-7` cross-registry alias uniqueness rejects the baseline on `main`, and `REG-6` forbids the repair.** `REG-7`: "`alias_of` matches `D<n>` or `EG<n>` and is unique within and across registries." 3.x identifiers were plan-local, so every migrated plan aliases `D1`, `EG1`, .... On `origin/main`, `agent-lessons-plan-id-registry.yaml` and `plan-standard-4-validator-alignment-plan-id-registry.yaml` both carry `alias_of` `D1`..`D6` and `EG1`..`EG6`. The validator discovers every registry in the head tree, so `EG.IDR.2` ("Baseline passes (agent-lessons, closed packet, this plan)") fails, `D.IDR.4`'s own run fails, and every later PR is red; neither registry may change (`REG-6`). Any future 3.x migration collides again | `VERIFIED`: F2 (script over `git ls-tree -r origin/main docs` and `git show` of each registry: 12 collisions, both files); plan 8.4 `REG-6`, `REG-7`; Section 2; `EG.IDR.2` | Make `alias_of` unique within a registry only (the grandfather rule already resolves aliases against the plan's own registry). Add a positive fixture with two registries sharing `D1` and the real `AL`/`VA` pair to the baseline; add it to `D.IDR.5`'s attacks | Yes |
| P4-M2 | Medium | **The `Parent plan/register` grammar rejects the closed packet's plan and makes the two sibling plans each other's parent.** 8.2: "`Parent plan/register` is the first backticked repository path; if it names a plan with an `ID registry` cell, that registry is the parent registry; ... Anything else is an error." No `None` form is defined (only `ID registry` has one). The closed packet's cell is "None. This plan is the validator alignment that O79 defers to a separate pull request." (no path): an error, so `EG.IDR.2`'s baseline fails. Plan A's cell "None. Sibling plan: `docs/governance/review-record-gate-plan.md` ..." yields Plan B, whose `ID registry` cell names `review-record-gate-plan-id-registry.yaml`: Plan B's registry becomes Plan A's parent registry (and the reverse for Plan B), contradicting both plans' "No dependency in either direction" | `VERIFIED`: `git show b166c0fe:docs/governance/plan-standard-4-validator-alignment-plan.md` and `origin/plan-va-split:docs/governance/review-record-gate-plan.md` Document Control; plan 8.2, Section 2 | Define the cell grammar: a cell whose first word is `None` has no parent and the rest is prose; otherwise the first backticked path. Add fixtures: `None` with prose, `None` followed by a backticked sibling path (no parent), a real parent | Yes |
| P4-M3 | Medium | **A plan can define, as its own row, an identifier that another plan claims.** `REG-5` checks first cells (the identifier a row defines) and citation cells alike: "Each must be an `active` entry of the plan's own registry, of the registry named by its `Parent plan/register` (read-only), or a grandfathered alias." No rule requires a row's identifier to be an entry whose `claimed_by` is this plan; `REG-12` limits `claimed_by` in the registry, not rows. Trace at `b166c0fe`: add a Section 6 row `D.RRG.1` and a Section 13 row `EG.RRG.1` (D/invariant `D.RRG.1`) to Plan A. `REG-5`: both `active` in Plan B's registry, which P4-M2 makes Plan A's parent; registries unchanged, so `REG-1` to `REG-4`, `REG-6`, `REG-10` to `REG-13` are unaffected; `INT-1`: scope `RRG` rows {1} contiguous, covered, in a phase. Green. `D.RRG.1` is now a deliverable of two plans, against Section 6 ("claimed in the plan's ... registry") and Section 11 ("unique ... identifiers"), rules that A1 says Plan A enforces. A real child can do the same with its parent's scopes | `VERIFIED` by trace over plan 8.4 `REG-5`, `REG-11`, `REG-12`, `INT-1` and the two registries at `65e8769b` (`claimed_by: docs/governance/review-record-gate-plan.md` on all 16 `RRG` entries) | Split `REG-5`: a row's first-cell identifier must be an `active` entry whose `claimed_by` is this plan's path (or a grandfathered alias of one); citation cells may also name the parent registry's `active` entries. Add negative fixtures (row defining a parent's or sibling's ID; child row in an unassigned scope) | Yes |
| P4-M4 | Medium | **Withdrawal, the plan's own correction path, fails the extended integrity linter.** Standard Section 6: "a gap is permitted only as a `withdrawn` registry entry". `REG-13(c)` and 14.3 withdraw a merged entry. The plan row of a withdrawn identifier must go (`REG-5`: "A cited withdrawn identifier is an error", first cells included). `INT-1` applies "the existing contiguity (per scope)", which reads plan rows only, and `INT-2` requires the scoped result to equal the normalised 3.x result. Withdrawing `D.IDR.3` and removing its rows: F4 gives "D3: missing; deliverable IDs must be contiguous" and "EG3: missing; gate IDs must be contiguous". Keeping the rows fails `REG-5`. Only a last entry or a whole scope can be withdrawn. Same root cause: a mixed plan (aliased `D<n>` rows and new `D.AL.7` rows, the route `agent-lessons-plan.md` 6.1 announces) has no defined `INT-1` contiguity or dependency resolution | `VERIFIED`: F4 (normalised plan minus the `D3`/`EG3` rows, `lint-plan-integrity.py` rc 1); `scripts/lint-plan-integrity.py` contiguity loop; plan 8.4 `REG-5`, `REG-13(c)`, `INT-1`, `INT-2`, 14.3; agent-lessons plan 6.1 | Make `INT-1` read the plan's registry: a gap is allowed when the missing number is a `withdrawn` entry of that scope; aliased `D<n>` rows count as their scoped successors for contiguity and dependencies; adjust `INT-2` accordingly. Add fixtures: withdrawn middle entry accepted, unexplained gap rejected, mixed alias and scoped rows accepted. Or allow a withdrawn identifier in a first cell of a row marked withdrawn and say so in `REG-5` | Yes |
| P4-M5 | Low | **`D.IDR.1` cannot merge at its stated path.** `D.IDR.1`'s repository path is `docs/governance/plan-id-registry-contract.md`. `lint-plan-template.py` `is_plan` is true for any `docs/**/*.md` whose name contains "plan", and the required "Validate changed plans and phases" step (classifier `plan` is set for `docs/governance/*`) runs `lint-plan-template.py --require-canonical` on every added `docs/**/*.md`. A contract that is not a full sixteen-section plan fails (F5: 22 errors, rc 1), so the `D.IDR.1` PR is red in `Fast validations` (required, `enforce_admins: true`). The plan's own predicate (8.1, "a file is a plan when `is_plan` says so") also makes it a plan for the new validator, where a scoped example table outside a fence would trip `REG-9` | `VERIFIED`: F5; `scripts/lint-plan-template.py` lines 70-83; `ci.yml` lines 231-242; classifier line 33; plan Section 6 `D.IDR.1`, 8.1 | Move the contract to a path whose name contains neither "plan" nor "phase" and require that no H1/H2 in its first 60 lines contains the word "plan" (the `is_plan` heading test), or write it as a canonical plan; keep examples in fenced code. Update `EG.IDR.1`'s evidence path | Yes |
| P4-M6 | Low | **The deterministic half of "claimed before referenced" is left outside every exception.** Section 6: every identifier "MUST be claimed ... before it is referenced in any plan, packet, evidence record, or PR"; Section 11: validation "MUST enforce every deterministic rule". Plan 1.1 and row O86 class the whole rule as a reviewer duty ("Not deterministic, so not an exception"). That a referenced scoped identifier exists in a registry at the referencing commit is deterministic, and `REG-5` excludes prose and evidence. It is violated now: `docs/governance/agent-lessons-plan.md` cites `D.AL.7` and `EG.AL.7`, which no registry holds (also several evidence reports). When A1 ends, no exception covers it. A3's wording also does not say it covers the unenforced part of a partly enforced rule (`REG-5`'s table-only scope; unapproved plans declaring below 4.0.0, which 13.1 governs by 4.0.0) | `VERIFIED`: script over `git ls-tree -r origin/plan-va-split docs` (16 unregistered scoped-ID references, including the agent-lessons plan); plan 1.1 "Reviewer duties" row; draft row O86 item (2) last sentences; standard Sections 6, 11, 13.1 | In plan 1.1 and the O86 text, split the rule: existence of a referenced identifier in a registry is deterministic and goes to A3 (or a validator); only "through a reviewed change" stays a reviewer duty. Add to A3: "including the unenforced part of any rule that a validator enforces only in part". Owner chooses if he prefers to accept it openly instead | Yes |
| P4-N1 | Low | `INT-2` is in `D.IDR.2`'s and `EG.IDR.2`'s registry-validator mutation list, but it is a property of the integrity linter (`D.IDR.3`), on which `D.IDR.2` does not depend | Plan Section 6 `D.IDR.2`, Section 13 `EG.IDR.2`, 8.4 `INT-2` | Move `INT-2` to `D.IDR.3`/`EG.IDR.3` | No |
| P4-N2 | Low | Slack "2026-11-30 to 2026-12-11: Eight working days"; that span has 10 weekdays | `python` weekday count | Correct the count | No |
| P4-N3 | Low | 8.2 YAML example: `superseded_by: D.AUTH.2` on an entry with `status: active`, while the comment and `REG-13(c)` allow it only on a withdrawn entry | Plan 8.2 | Show it on a separate withdrawn example entry | No |
| P4-N4 | Low | The `D.IDR.4` candidate's CI is red until `D.IDR.2` merges (the script it calls is absent); a re-run reuses the old merge commit, and a rebase changes the head SHA, which the record names (Section 9.1: final pass on the exact candidate SHA). "A rebase is a no-op on those blobs" does not keep the SHA | Plan S4, `D.IDR.5` closure; standard 9.1 | Say: do not rebase; close and reopen the PR to get a fresh merge commit, or plan a final Full Context Review on the rebased SHA | No |
| P4-N5 | Low | Phase files (`<plan-stem>-phases/<prefix>-<n>.md`, standard Section 6 SHOULD layout) are plans under `is_plan` (heading "# Phase ..."); their Standard version, `ID registry`, Plan ID and `REG-5`/`REG-9` treatment are undefined; a scoped table in one trips `REG-9` | `scripts/lint-plan-template.py` `is_plan`; `lint-plan-integrity.py` `load_plan`; plan 8.1, 8.4 | Define in `D.IDR.1`: a phase file is part of its master plan and inherits its version and registry | No |
| P4-N6 | Low | A legacy plan with no Plan ID cell moved by `git mv` is "new" under the Plan-ID match and fails the version gate | Plan 8.1 move rule | Scope the new-plan rule to files that declare a `Standard version`, or match moves by blob | No |
| P4-N7 | Low | 1.1 says it does not restate O86, then states A1's end event without O86's "no classifier condition" | Plan 1.1; draft row item (2) | Cite only, or match the wording | No |
| P4-N8 | Low | Draft row O86 context: "the rules of Sections 6 and 11 outside the five sections O82 names" contradicts itself (6 and 11 are two of the five) | Draft row at `65e8769b` | "the rules outside Sections 6, 9, 11, 14 and 18" | No |
| P4-N9 | Low | Plan IDs are not required to be unique across plans; `REG-11`'s owner and child binding assumes they are | Plan 8.4 `REG-11` | Add a uniqueness check or state why it is not needed | No |
| P4-N10 | Low | 14.2's revert of `D.IDR.4` differs under `.github/`, so its push needs the owner's typed authorization naming branch, files and push; 14.1 says only "the owner authorizes the revert" | Plan 14.1, 14.2; `AGENTS.md` Section 12 | Say so | No |
| P4-N11 | Low | The `PENDING ACTIVATION` grammar takes "the first `x.y.z` that follows the word `Version`" in the Status prose; a future standard PR worded differently is red. Fail-closed, but the required wording is nowhere for the standard's author to find | Plan 8.1; standard Status at `3a75f034` | Give the literal Status template in `D.IDR.1` and the error message | No |
| P4-N12 | Low | 3.1 places traceability "only in the Agent-Team candidate gate" under Section 20; the gate is Section 18 and Section 20 opens "Every changed artifact must trace"; the conclusion holds through Section 14's first paragraph | Standard Sections 14, 18, 20 | Cite Section 14 instead | No |
| P4-N13 | Low | A 4.x plan can never be deleted or archived (`REG-6`, `REG-7`), including a mistaken or abandoned draft; not listed as a residual | Plan 8.4, Section 15 | List it in Section 15 with its owner | No |

## Attacks tried

| Attack | Result |
| --- | --- |
| Run the plan's rules by hand on every 4.x plan and registry (agent-lessons, closed packet, this plan, Plan B) | Within each registry all pass (F3); across registries `REG-7` fails on 12 aliases (P4-M1); the closed packet's Parent cell is an error (P4-M2) |
| Parse each plan's `Parent plan/register` cell | Closed packet: error; Plan A and Plan B: each the other's parent (P4-M2) |
| Define another plan's identifier as a row in this plan | Passes every rule (P4-M3) |
| Withdraw a middle entry, as `REG-13(c)` and 14.3 describe | Plan fails `INT-1` or `REG-5` (P4-M4, F4) |
| Whole-scope correction PR | Passes by trace (closed) |
| Mid-file claims-index insertion; two end appends | Positional FAIL in own CI; git conflict (F1; closed) |
| Status-edit plus append on the index | Positional PASS; conflicts with a concurrent append (F1) |
| Add the `D.IDR.1` contract at its path | Required step fails (F5; P4-M5) |
| Reference an unregistered scoped ID in prose or evidence | No validator, no exception after A1 (P4-M6) |
| `Standard version` grammar on every real cell | 15 of 15 parse with one match; the scaffold placeholder is fenced |
| Standard Status at every historical commit | `ACTIVE` and `PENDING ACTIVATION` forms parse; `PROPOSED` errors (none on `main`) |
| Validator-only change | Unconditioned test step runs (closed) |
| Draft PR, `workflow_dispatch`, `continue-on-error`, non-required job | Stated or gated by `EG.IDR.4` |
| Revert of `D.IDR.4` under the required check | Viable; push needs typed authorization (P4-N10) |
| Hostile PR editing the validator | Not defended; stated honestly |
| `.github/` edits assumed authorized | No; no `.github/` diff between `origin/main` and `b166c0fe` |
| Old plan edit beyond Status | None; one line |
| Table cell counts, ID cross-check, list numbering, revision numbers, weekdays | Clean except the slack count (P4-N2) |

## Not proven

- The future validator's behaviour; every finding is a trace against the plan text, a fixture of current scripts, or repository content.
- Live CI behaviour of the mutation PRs, of a revert PR running its own `ci.yml`, and GitHub reporting a skipped job as success (`DOCUMENTED`, not tested).
- Whether the owner typed the messages relayed as the O84 authority, the 2027-01-31 date, the exception A gap decision and Tier B (`UNKNOWN`).
- The revision 4 author's model comes from the commit trailer, not authenticated.
- No security-area finding is left undemonstrated, so this pass raises no `UNCONFIRMED` item needing the owner's acknowledgement.

## Count

Pass 4 of Plan A: 19 findings, 6 material (P4-M1 to P4-M6), 13 non-material (P4-N1 to P4-N13). No `UNCONFIRMED` finding. All six pass 3 material findings are closed as written; P3-M1's fix carries the new defect P4-M1, and P4-M2 to P4-M5 are new findings in rules that revision 4 added or that earlier passes did not exercise against the real baseline. One review pass remains under the default cap of five (standard Section 9); pass 5 must be a Full Context Review, because the fixes touch validator rules (a security control). If pass 5 still finds a material defect, Plan A stops at `BLOCKED_REVIEW_CAP` and the owner decides.
