# Plan Review: VERIDEX-PLAN-ID-REGISTRY revision 3, Tier 2 pass 3

| Field | Value |
| --- | --- |
| Plan | `docs/governance/plan-id-registry-validator-plan.md` (`VERIDEX-PLAN-ID-REGISTRY`, revision 3, `DRAFT`, Tier B) and `docs/governance/plan-id-registry-validator-plan-id-registry.yaml` |
| Reviewed SHA | `6f551ee64d4a1da1ebf32efa8b49ade876f1499a` (branch `plan-va-split`; `git rev-parse origin/plan-va-split` = `8a02dd5fd3784647f2456322dd288afceb8ed217` after fetch; `6f551ee6` is its ancestor; the two later commits `ffa5f99c` and `8a02dd5f` change Plan B and the draft row only) |
| Also read | Draft row `docs/evidence/review-record-gate-plan/proposed-ledger-row-o85-draft.md` at `8a02dd5f`; proposed row O84 on `docs/ledger-o84-va1-split` (pull request #687, not merged); Plan B at `8a02dd5f` (rule-ID and cross-citation check only) |
| Base read | `origin/main` `abb17cc0`: `AGENTS.md`, standard 4.0.0 (Sections 1, 6, 9, 11, 12.1, 13.1, 14, 18, 20), ledger rows O82 and O83, `.github/workflows/ci.yml`, `.github/scripts/classify-ci-changes.sh`, `scripts/lint-plan-integrity.py`, `scripts/lint-plan-template.py`, `docs/governance/agent-lessons-plan.md` and its registry |
| Earlier reports read | Plan A pass 1 and pass 2 (`docs/evidence/plan-id-registry-validator-plan/`); the closed packet's passes 1 to 5 as summarised in the pass 2 closure table |
| Role | Tier 2 plan reviewer (`AGENTS.md` Agent Roles: Reviewer), adversarial |
| Pass | 3 for Plan A (count per plan after the split, proposed row O84); pass type Full Context Review (standard Section 9.1) |
| Independence | Fresh session; no part in writing this plan, in passes 1 or 2, or in the closed packet's reviews. Model `claude-opus-5-5`. The revision 3 commit carries `Co-Authored-By: Claude Sonnet 5.5`, so relative to that author this is a different model (tier 2), not authenticated |
| UTC time | 2026-10-19T17:43Z |
| Verdict | **CHANGES REQUESTED** (6 material findings) |

## Commands run

On the exact SHA in a throwaway worktree under the session scratchpad (removed afterwards), PyYAML 6.0.2:

- `python scripts/lint-plan-template.py --require-canonical docs/governance/plan-id-registry-validator-plan.md`: passed.
- `python scripts/lint-plan-integrity.py <same>`: passed, vacuously (no `| D<n> |` rows; the plan says so).
- `python scripts/check-agent-contract.py`: passed. `python scripts/check-build-phase-adapters.py --strict`: PASS.
- Cross-check (fenced code removed): 10 registry IDs, 0 duplicates, 0 cited-but-unregistered, 0 registered-but-uncited, 0 3.x-format tokens, registry keys `id,title,scope,claimed_by,status`. No bare `GEN-` rule ID left; Plan B uses only `GEN-1`, so no collision with `IDR-GEN-*`, `REG-*`, `INT-1`, `CI-1`.
- Table cell count over every table row: one broken row (P3-M4).
- Fixture G1: the plan with `D.IDR.n`/`EG.IDR.n` normalised to `Dn`/`EGn`, run through the current `lint-plan-integrity.py` (what `INT-1` extends).
- Fixture G2: `classify-ci-changes.sh` from `origin/main` against a local repository changing `scripts/lint-plan-registry.py`, `tests/test_lint_plan_registry.py`, `docs/governance/plan-id-claims-index.yaml`.
- Fixture G3: local repository, claims index with three lines; branch pr1 and pr2 append a claim at the end, branch pr3 inserts a claim after line 1; merge pr1, then pr2, then pr3.
- Fixture G4: `yaml.parse` and `BaseLoader` on unused anchor, explicit tag, duplicate key, merge key, `NO`/date/`1`, flow-mapping index line, two-document stream.
- Fixture G5: the normalised plan with an added `EG6` whose D/invariant cell is `None`.
- `git log` of the standard's Version and Status cells; `git grep` over `docs/` on `origin/main` for `| Standard version |`, scoped-ID table rows and `*-id-registry.yaml`.

## Closure check of earlier findings

### Plan A pass 2 (M1 to M4, N1 to N15)

| Finding | Status in revision 3 |
| --- | --- |
| M1 registry directly under `docs/` skipped | **Closed for registries**: the registry step has no classifier `if:` (`CI-1`) and `D.IDR.4` names edit and deletion mutations directly under `docs/`. The same classifier hole now reappears for the validator's own files (P3-M2) |
| M2 no correction path, permanent race | **Partly closed.** (a) Withdrawal `active` to `withdrawn` with `superseded_by` is defined (`REG-13(b)`). (b) The claims index makes end-of-file appends conflict (G3 confirms), but the plan accepts a residual that a positional check would remove, and the stated repair route is itself rejected by `REG-6`, `REG-10` and `REG-13(a)` (P3-M3) |
| M3 version gate rejects conforming changes | **Closed** for (a) migration (`REG-9` transition), (b) pending version (Status read) and (c) move (Plan ID match); the grammar accepts all 11 real `Standard version` cells (`VERIFIED`). The Status read introduces a new fail-open-then-deadlock defect (P3-M6) |
| M4 child model undecidable | **Partly closed.** One model chosen (children claim in the parent registry; `assigned` field). `REG-11` as written rejects every child, and no positive or negative child test is required (P3-M5) |
| N1 security pass before merge of `D.IDR.2`/`D.IDR.3` | Closed (closure conditions; builder self-check up to 5) |
| N2 inventory gaps | Closed for the two Section 6 bullets (reviewer duties) and alias completeness (`REG-9`/`REG-13`). New overclaim: "every Exit Gate mapped" (P3-N4) |
| N3 Section 11 beyond Sections 6, 9, 11, 14, 18 | Closed as an owner decision (relayed, `DOCUMENTED`), recorded in 1.1 and in draft row item 2 |
| N4 `workflow_dispatch` | Closed (stated: fails closed) |
| N5 `--head`, stale base, post-merge command | Mostly closed (`github.sha`, merge-base for local runs, `HEAD^` after merge in 8.3). `EG.IDR.2` and 8.6 still give only the merge-base command, which fails at the merged SHA (P3-N12) |
| N6 loader | Closed (event stream plus `BaseLoader`; G4 confirms anchors and tags are visible in events) |
| N7 caps | Closed (2000 entries / 256 KiB; at-cap rule) |
| N8 registry title | Closed (registry diff in `6f551ee6`) |
| N9 "first pair" | Closed ("exactly one match") |
| N10 draft-skip reason | Closed |
| N11 validator-edit mutation | Closed in wording; now unattainable as wired (P3-M2) |
| N12 delete/move of a 4.x plan | Partly closed: deletion stated; the move statement is wrong (P3-N5) |
| N13 determinism test, tier for `EG.IDR.4` | Closed |
| N14 authorization point, date label, rule-ID prefix | Closed for the date label and prefix; the authorization point understates per-push authorization (P3-N11) |
| N15 non-ASCII ID cell | Closed (`IDR-GEN-1`) |

### Plan A pass 1 (R1 to R15)

Pass 2 recorded R1, R3, R6 to R15 closed and R2, R4, R5 partly open; revision 3 closes R2 (via M1) and R4 (via M3); R5(c) stays open as P3-M5. No pass 1 finding regressed.

### Closed packet `VERIDEX-PLAN-STANDARD-4-VALIDATORS`

Pass 2's table stands. Pass 4 P3 (concurrent PRs breaking `main` for good) is reduced but not closed: see P3-M3.

## Answers to focus items

### 1. Does Plan A close the Section 6 part of exception A, with every unenforced rule under some exception?

Yes, with the A3 catch-all doing the work. Draft row item 2 defines A3 as "every other deterministic rule of Sections 6, 9, 11, 14 and 18 that no validator checks", so a rule that A1 claims but does not enforce still falls under A3 (`VERIFIED` by reading the draft row at `8a02dd5f`). Gaps and overclaims:

- A1 claims "every Exit Gate mapped" through `INT-1` ("the existing ... gate-coverage ... checks"). The existing linter does not check it: an Exit Gate whose D/invariant cell is `None` passes (fixture G5). Covered by A3; overclaim only (P3-N4).
- Section 6 "claimed ... before it is referenced in any ... evidence record, or PR": `REG-5` checks only the plan's own text. Covered by A3's catch-all; the 1.1 table does not list it.
- Section 11 "all sixteen required sections" (enforced today by `lint-plan-template.py`) and "branch protection MUST require ... independent ownership review" (exception C) are not placed in the 1.1 table. Both are covered elsewhere; the table claims to be exhaustive for Section 11 and is not.
- The plan says the draft row carries "the same text". It does not: Plan A's A2 ends at "that plan's workflow Exit Gate ... U1, U2 and U3"; the draft's A2 ends at "`EG.RRG.5` and `EG.RRG.7` ... U1 to U4", and its A2 sentence is garbled ("A2 expires 2026-12-11 and is extended ... without affecting exception C, meaning the gate is a required status check ..."). Draft item (1)'s heading says "U1, U2, U3" while its body has the owner acknowledge U4, which was found after the owner's message (P3-N3).
- The pre-existing Section 11 scope gap (N3 of pass 2) is accepted by the owner (relayed); not a planner defect.

### 2. Registry and integrity validators

- **Existing 4.x plan on `main`.** `docs/governance/agent-lessons-plan.md` declares 4.0.0, names `docs/governance/agent-lessons-plan-id-registry.yaml` (scope `AL`, aliases `D1`..`EG6`), keeps 12 `| D<n> |`/`| EG<n> |` rows by a reviewed decision, and cites `D.AL.7` and `EG.AL.7` in prose. Plan A never mentions it. `REG-5` rejects it as written, and `REG-13(a)` needs an index line for `AL` that no deliverable seeds (P3-M1).
- **Claims index (`REG-13`).** End-of-file appends conflict in git (G3: pr2 CONFLICT after pr1). A middle insertion merges cleanly and leaves two active claims (G3: pr3 CLEAN, 2 active `AUTH` lines). A positional rule (the base index is a byte prefix of the head index, apart from the allowed `active` to `withdrawn` edits) rejects pr3 in its own CI (G3: prefix check False), so the residual is preventable, not inherent. The repair route the plan relies on is rejected by its own rules (P3-M3).
- **Version gate.** Reading the version in force at base only means a PR that makes the standard's Status unparseable is green, and afterwards no PR can fix it (P3-M6). The Status cell has no defined grammar in `D.IDR.1` (only three cells are listed).
- **Strict loader.** Sound: `yaml.parse` exposes the unused anchor (`ScalarEvent` anchor `x`), the explicit tag and the alias; `BaseLoader` returns every scalar as a string and silently keeps the last duplicate key, so duplicate detection must be custom (G4). Two contract gaps: `REG-2(g)` ("a non-string scalar") cannot fire when every scalar is a string, or, if it means "a plain scalar the core schema would type", it rejects `schema: 1` in this plan's own registry; and multi-document streams and the `null` spelling of `superseded_by` are undefined (P3-N6, P3-N15).
- **Child/parent model.** `REG-11` rejects every child (P3-M5); `assigned` mutability is undefined (P3-N14).
- **Plan predicate.** No rule says which `.md` file is a "plan" for the new-plan version rule and for "no parseable `Standard version` with scoped rows". A closure record (standard 12.1, "Exit Gate results") written as a table of `EG.<SCOPE>.<n>` rows has no `Standard version` cell; depending on the predicate it turns the no-classifier step red (P3-N8). `lint-plan-template.py` already has `is_plan`; reuse or define.
- **Moves.** `git mv` by Plan ID closes M3(c) for 3.x plans. A 4.x plan cannot move at all (`REG-1` stem, `REG-6`, `REG-13(b)` keep `claimed_by` byte-identical), which `REG-7`'s parenthetical contradicts (P3-N5).
- **Fail-closed.** `IDR-GEN-1`, `IDR-GEN-2` sound. `IDR-GEN-2`'s sentence about the integrity linter "called by the new step with the discovered file list" contradicts `CI-1` ("the integrity step keeps its existing condition") (P3-N7).
- **3.x byte-identical check.** Realistic: base-commit script against new script on every `docs/**/*.md` without scoped rows, streams and exit code compared. It will fail on this plan's own `D.IDR.4` row once `INT-1` parses scoped rows (P3-M4), which is a plan-text defect, not a method defect.

### 3. CI wiring

- **No classifier `if:` on the registry step**: specified (`CI-1`), with named mutations directly under `docs/`, in a subdirectory and in `docs/governance/`. Closed.
- **The new tests do not run on a validator-only change.** `CI-1` puts the new test file "in the pytest list". That step and the pytest install are under `all || plan`, and `classify-ci-changes.sh` (not edited) sets no key for `scripts/lint-plan-registry.py` or `tests/test_lint_plan_registry.py` (G2: "no key true" for both). The `D.IDR.4` Outcome says the tests run "without a classifier condition"; the wiring bullet says the opposite (P3-M2).
- **Required job, `continue-on-error`, checked count, push base**: correctly specified and gated by `EG.IDR.4`.
- **Draft skip**: job-level `if:` at `ci.yml` line 28; reason now stated correctly.
- **Rollback**: a revert PR of `D.IDR.4` runs its own `ci.yml` under `pull_request` and can merge (`DOCUMENTED` GitHub behaviour, consistent with the existing step). But 14.5 requires "a new ledger row first" after A1 ends, and a ledger-row PR runs the step and is red in both deadlock states of P3-M3 and P3-M6. The viable sequence is the revert and the ledger row in one PR, or the revert first.
- **Blast radius**: with no classifier, a red `main` blocks every pull request in the repository, not only plan PRs as Section 9 says (P3-N16).
- **Hostile PR editing the validator**: stated honestly (3.2, 8.3, 9, 11, 15).

### 4. Tier B against `AGENTS.md` Section 14

Defensible. The validators, `ci.yml` and `CODEOWNERS` are security-controlling paths, so `AGENTS.md` Section 14 requires the full loop; the plan gives builder self-check up to 5, an independent Tier 2 review and an independent security pass (`D.IDR.5`) that now covers `D.IDR.2`, `D.IDR.3` and `D.IDR.4`, each merging only after its record. Ledger row O83 limits the "fourth or fifth pass needs a recorded reason" gate to Agent-Team packets; Plan A opts out (8.7), so pass 4 needs no recorded reason (`VERIFIED`, O83 item 1). Two gaps, non-material: the `D.IDR.5` attack list does not include the claims-index insertion race, a malformed standard Status, an alias-mode 4.x plan or a child plan; and the record is bound to "the exact candidate head", which the standard invalidates on any byte change (Sections 17.4, 18), so the plan should say `D.IDR.4`'s candidate is branched from `main` with only its two `.github/` files (so earlier merges do not change its head) or plan a Delta Review after rebase (P3-N10).

### 5. Internal consistency, Exit Gates, schedule

- Edit damage found: the `D.IDR.4` row has 16 cells against a 15-column header (an empty cell after Tests shifts every later cell) (P3-M4); two list items numbered `13.` (`REG-13` and `INT-1`) (P3-N2); Evidence Manifest says plan revision `2` (P3-N1); `REG-7` cites `REG-6` for a supersede that `REG-13(b)` defines and forbids for `claimed_by` (P3-N5); `REG-13`'s sentence "REG-10 ignores a withdrawn claim only for uniqueness of the replacement scope, never for reuse of an identifier" has no coherent reading (P3-M3); `IDR-GEN-2` vs `CI-1` (P3-N7); `D.IDR.4` Outcome vs `CI-1` on tests (P3-M2); 1.1 "same text" vs the draft row (P3-N3).
- Exit Gates: falsifiable with commands, except `EG.IDR.4`'s validator-edit mutation (unattainable as wired, P3-M2) and `EG.IDR.3`/`D.IDR.3` "this plan passes" (fails on the broken row, P3-M4). `EG.IDR.2`'s command fails at the merged SHA (P3-N12).
- Schedule: fits before the 2026-11-20 checkpoint and the 2026-12-11 expiry with two weeks of slack, but S1 (2026-10-30) now needs pass 4 and probably pass 5, the cap. If pass 5 still has a material finding, Plan A stops at `BLOCKED_REVIEW_CAP`, which would endanger A1 by 2026-12-11.

### 6. Owner decisions, not planner defects

- Merge O84 (#687) and the successor row, including the 2027-01-31 date (relayed only) and Plan B's unapproved-state option; correct the draft row's U4 attribution (P3-N3).
- Typed `.github/` authorizations for every push of a branch that differs under `.github/` (the `D.IDR.4` candidate and each mutation branch), and for the merge (`AGENTS.md` Sections 12, 16). None is assumed by the plan; none is granted.
- Whether the agent-lessons plan keeps its 3.x-format rows under 4.0.0 (its own reviewed reading) or must be revised; Plan A must then accept or reject that form explicitly (P3-M1).
- Whether to turn on `strict` for `main` (rejected 2026-10-05); not needed if the positional index rule in P3-M3 is adopted.
- Accept the hostile-PR residual until exception C closes.

## Findings

| ID | Severity | Finding | Evidence | Required change | Material |
| --- | --- | --- | --- | --- | --- |
| P3-M1 | High | **The one existing 4.x plan on `main` fails the planned validator, and the plan never mentions it.** `docs/governance/agent-lessons-plan.md` (`VERIDEX-AGENT-LESSONS`) declares `VERIDEX-PLAN-STANDARD` `4.0.0`, names `docs/governance/agent-lessons-plan-id-registry.yaml`, keeps its published `D1`..`D6`, `EG1`..`EG6` as table rows (12 rows; its Section 6.1 records the Tier 2 reading that this is compliant with Section 13.1's no-renumbering MUST) and cites `D.AL.7` and `EG.AL.7` in prose. `REG-5`: "Every `D`/`EG` row and every identifier cited in the plan outside fenced code blocks is an `active` entry of the plan's own registry". `D1` is not an entry (it is an `alias_of` value) and `D.AL.7` is not registered, so the plan is rejected. `REG-13(a)` also needs an `active` index line for `AL`, and `D.IDR.2` creates the index without saying which lines it seeds (nor for Plan B's `RRG` if that merges first). Because the registry step has no classifier, `D.IDR.4`'s own PR is red, `EG.IDR.4` ("passes on `main`") cannot be met, and closing it forces an unplanned revision of another plan | `VERIFIED`: `git show origin/main:docs/governance/agent-lessons-plan.md` (Document control rows 10, 19; Section 6 rows; lines 184-195); its registry (`alias_of: D1` ...); `git ls-tree -r origin/main docs` lists it as the only `*-id-registry.yaml` on `main`; plan 8.4 `REG-5`, `REG-13(a)`, Section 2 (no mention) | Add the existing 4.x plans and registries to Section 2. Define alias-mode rows: a `D<n>`/`EG<n>` row or citation in a 4.x plan is valid when it equals an `alias_of` of an `active` entry; define whether forward-looking prose such as "`D.AL.7` and later" is a citation (or require it in code spans the validator ignores). Make `D.IDR.2` seed one index line per scope of every registry on `main` at its merge, and say who adds lines for registries merged between `D.IDR.2` and `D.IDR.4`. Add the agent-lessons plan to `EG.IDR.2`'s baseline and to `D.IDR.5`'s attacks | Yes |
| P3-M2 | High | **A PR that changes only the registry validator or its test never runs the new tests, so `EG.IDR.4`'s validator-edit mutation is green and an honest break merges.** `CI-1`: "The new test file is in the pytest list" and "`classify-ci-changes.sh` is not edited". The pytest list step and the pytest install step run only under `steps.filter.outputs.all == 'true' \|\| steps.filter.outputs.plan == 'true'`. The classifier sets `plan` for `scripts/lint-plan-integrity.py` and its test, not for `scripts/lint-plan-registry.py` or `tests/test_lint_plan_registry.py`. A PR that weakens one rule in `lint-plan-registry.py` (for example drops the `REG-6` byte comparison) leaves the tests skipped; the unconditioned registry step runs the edited validator on a clean tree and is green. `EG.IDR.4` requires "a validator edit that breaks one existing mutation test" to be red. The `D.IDR.4` Outcome ("CI runs the registry validator and the new tests ... without a classifier condition") contradicts the wiring bullet | `VERIFIED`: fixture G2 (classifier from `origin/main`: `scripts/lint-plan-registry.py` → no key true; `tests/test_lint_plan_registry.py` → no key true; `docs/governance/plan-id-claims-index.yaml` → `plan=true`); `ci.yml` lines 215-221 on `origin/main`; plan 8.3 `CI-1`, Section 6 `D.IDR.4` | Run `tests/test_lint_plan_registry.py` in an unconditioned step of the same job (the "Lint shared agent lessons" step at `ci.yml` line 129 is the precedent; use `unittest` or install pytest unconditionally), or add both paths to the classifier and say that `D.IDR.4` then edits three `.github/` files. Fix the `CI-1` bullet to match the Outcome. Keep the validator-edit mutation PR in `EG.IDR.4` | Yes |
| P3-M3 | Medium | **The claims-index repair route is rejected by the plan's own rules, and the residual it repairs is preventable.** Scenario: claim lines for scope `AUTH` from registries X (merged first) and Y (inserted mid-file) both merge (G3: middle insertion merges cleanly). Repair PR per `REG-13`: withdraw Y's index line, withdraw Y's entries with `superseded_by`, add scope `NEW` and new entries in Y. Then: `REG-6` "a scope is never removed", so `AUTH` stays in Y's `scopes`; `REG-10` "a scope or identifier registered in two registries is an error", and `REG-13` says withdrawn claims are never ignored "for reuse of an identifier", so `D.AUTH.1` in X and Y keeps `REG-10` red; `REG-13(a)` "Every scope in every registry has exactly one `active` line ... naming that registry", and Y's `AUTH` line is now withdrawn, so `REG-13(a)` is red. The repair PR is red; with no classifier, every PR is red; 14.5 then asks for "a new ledger row first", whose PR is also red. Only a revert of `D.IDR.4` merges. Meanwhile a positional rule (base index bytes are a prefix of head index bytes, except `active` to `withdrawn` edits) makes the mid-file insertion red in its own CI at any time, and end appends conflict in git, so the race cannot land at all | `VERIFIED`: fixture G3 (pr1 merged; pr2 end-append CONFLICT; pr3 middle insert CLEAN; 2 active `AUTH` lines; prefix check on pr3 False); step trace through plan 8.4 `REG-6`, `REG-10`, `REG-13(a)`/`(b)`, Section 9 last row, 14.5 at `6f551ee6` | Make the index positional-append and checked (base is a byte prefix of head, apart from the allowed status edit); then delete the "cannot be prevented" paragraph or keep a repair route that passes. If a repair route stays, define exactly what `REG-10` and `REG-13(a)` ignore for a scope whose index line is `withdrawn` (scope and identifiers in that registry) and add a fixture test that the repair PR is green. Fix 14.5 so the recovery is "revert `D.IDR.4` and add the ledger row in the same PR". Add the race and the repair to `D.IDR.5`'s attacks | Yes |
| P3-M4 | Low | **Edit damage: the `D.IDR.4` row has 16 cells against a 15-column header, so `EG.IDR.3`/`D.IDR.3` ("this plan passes the linter") fail on this plan.** An empty cell after Tests shifts Maturity transition, Exit Gate, Evidence, Rollback and Closure one column right. The current integrity linter, which `INT-1` extends to scoped rows, rejects the row and then reports `D4` missing, `D5` depending on undefined `D4` and `EG4` citing undefined `D4` | `VERIFIED`: cell count of plan line 208; fixture G1 (`sed` normalisation then `lint-plan-integrity.py`: 4 errors, rc 1; deleting the extra `\|` gives "Plan integrity check passed") | Delete the extra empty cell in the `D.IDR.4` row; recheck every table's cell count after scripted edits | Yes |
| P3-M5 | Medium | **`REG-11` rejects every child plan, so the child model of pass 2 M4 is still not decidable, and no child test is required.** `REG-1`: a child's `ID registry` cell "names the parent's registry". `REG-11`: "a registry's `plan` equals the Plan ID of the plan that names it". The parent registry's `plan` is the parent's ID, so for any child that names it the equality fails. The `assigned` field's semantics in `REG-11` ("or to a child plan assigned the scope") cover `claimed_by` only. Pass 2 M4's required "positive and negative tests for a child" are absent from `D.IDR.2` and `EG.IDR.2`. Section 1 objective: "A conforming plan is accepted" | `VERIFIED`: plan 8.4 `REG-1` (lines 375-381), `REG-11` (409-412), `REG-12`; Section 6 `D.IDR.2`, Section 13 `EG.IDR.2` | Say "equals the Plan ID of the plan whose stem names the registry (the owner); a child's Plan ID must be a value of `assigned`". State whether `assigned` is append-only. Add a positive child fixture and negative fixtures (unassigned scope, child naming another parent's registry) to `D.IDR.2` and `EG.IDR.2` | Yes |
| P3-M6 | Medium | **The version in force is read only from the base tree, so a malformed standard Status passes on the PR that introduces it (Invariant 2) and afterwards no PR can repair it.** 8.1: the version in force is read "at base"; a Status not beginning `ACTIVE` or `PENDING ACTIVATION` "is an error". The PR that edits the standard's Status to another value (this repository used `PROPOSED — becomes ACTIVE when this version is merged` for 2.0.0 to 3.0.0) has a good base and is green. After it merges, every later run reads the bad Status at base; if the read is eager (the step has no classifier), every PR is red, including the PR that fixes the Status, because its base is still bad. Recovery needs the `D.IDR.4` revert. The Status cell has no grammar in `D.IDR.1` (only three cells are listed) | `VERIFIED`: `git log` of the standard's Version/Status cells (`PROPOSED` at `1b02b82c` and earlier, `PENDING ACTIVATION` at `3a75f034`, `ACTIVE` with a leading backtick at `688a7341`); plan 8.1, Invariant 2, Section 9 first row ("fix forward ... can merge"), `D.IDR.1` Tests cell | Also parse the head copy of the standard and fail the PR whose head Status (or Version) is malformed; read the version in force at base only for the comparison. Define the Status grammar in `D.IDR.1` (leading backtick, the two accepted forms, the first Status row outside fenced code). Add mutation tests: malformed head Status red; a fix PR on a bad base green | Yes |
| P3-N1 | Low | Evidence Manifest says plan revision `2`; Supersedes cell does not name revision 2's commit (`0aa7c928`) | Plan Section 16, Document control | Update | No |
| P3-N2 | Low | Two list items numbered `13.` (`REG-13`, `INT-1`) | Plan 8.4 lines 416, 436 | Renumber `INT-1` as 14 | No |
| P3-N3 | Low | 1.1 says the draft row has "the same text"; it differs on A2's end event (one workflow EG and U1-U3 vs `EG.RRG.5`+`EG.RRG.7` and U1-U4), and the draft's A2 sentence is garbled. Draft item (1) heading says U1, U2, U3; body has the owner acknowledge U4, found after the relayed owner message; "Decided by" says U1, U2, U3 | Plan 1.1 lines 63-87; draft row at `8a02dd5f` | Cite the draft row instead of restating it, or sync both; fix the garbled sentence; mark U4's acknowledgement as a proposal (owner decision) | No |
| P3-N4 | Low | A1 claims "every Exit Gate mapped" through `INT-1`'s existing checks; the existing linter passes an Exit Gate mapped to nothing. The 1.1 table also omits Section 11's sixteen-sections rule (`lint-plan-template.py`) and the branch-protection rule (exception C) while claiming exhaustiveness. A3's catch-all covers both | Fixture G5 (orphan `EG6`, rc 0); plan 1.1 | Add an Exit-Gate-mapping check to `INT-1` or move the claim to A3; list the two Section 11 rules with their owners | No |
| P3-N5 | Low | `REG-7`: "a move updates `claimed_by` by a supersede, `REG-6`". `REG-13(b)` keeps every field but `status` byte-identical, so `claimed_by` cannot change; replacing every entry renumbers published identifiers (Section 6 and 13.1 MUST NOT); the `REG-1` stem forces a registry rename that `REG-6` forbids. A 4.x plan cannot move | Plan 8.4 `REG-1`, `REG-6`, `REG-7`, `REG-13(b)`; standard Sections 6, 13.1 | State that a 4.x plan cannot be moved or renamed | No |
| P3-N6 | Low | `REG-2(g)` cannot fire if every scalar is a string (`BaseLoader`); read as "plain scalar the core schema types", it rejects `schema: 1` in this plan's and the agent-lessons registry | Fixture G4 (`BaseLoader` returns `'1'`, `'NO'`, `'2026-10-19'`); plan 8.2, 8.4 | Define (g) in `D.IDR.1` with the `schema` exception, or drop it in favour of exact value grammars | No |
| P3-N7 | Low | `IDR-GEN-2` speaks of the integrity linter "called by the new step with the discovered file list"; `CI-1` keeps the integrity step on its existing condition and changed-file list | Plan 8.3 | Say which step calls the integrity linter on which files | No |
| P3-N8 | Low | No predicate defines which `.md` is a "plan" for the new-plan version rule and the "no parseable `Standard version` with scoped rows" rule; a closure record with an `EG.<SCOPE>.<n>` results table (standard 12.1) could turn the no-classifier step red | Plan 8.3, 8.4 `REG-9`; standard 12.1; `lint-plan-template.py` `is_plan` | Reuse `is_plan` or define the predicate in `D.IDR.1`; say how evidence and closure records citing scoped IDs are treated | No |
| P3-N10 | Medium | `D.IDR.5` binds to "the exact candidate head"; the standard invalidates a review on any byte change (17.4, 18). The CI-wiring attacks cannot run live at S4 unless stacked `.github/` branches are pushed with authorization | Plan Section 6, Section 1.1 schedule; standard 17.4, 18 | Say `D.IDR.4`'s candidate is branched from `main` with only its two files, or plan a Delta Review after rebase; say which wiring attacks are static at S4 | No |
| P3-N11 | Low | S3 asks authorization for "the first push that differs under `.github/`"; `AGENTS.md` Section 12 makes every such push (candidate updates, each mutation branch) a mutation needing authorization | Plan 1.1 S3; `AGENTS.md` Section 12 | Say every push; or run the mutation PRs after `D.IDR.4` merges, where they no longer differ under `.github/` | No |
| P3-N12 | Low | `EG.IDR.2` and 8.6 give only `--base $(git merge-base origin/main HEAD) --head HEAD`, which fails `IDR-GEN-1` at the merged SHA on `main` | Plan 8.6, Section 13 | Add the post-merge form (`--base HEAD^`) to both | No |
| P3-N14 | Low | `assigned` mutability unstated; reassigning a scope orphans the first child's entries | Plan 8.2, `REG-11`, `REG-12` | Make `assigned` append-only | No |
| P3-N15 | Low | Contract gaps: multi-document YAML, the literal for "null" `superseded_by` under `BaseLoader`, and a size cap for the claims index | Fixture G4 (two-document stream parses); plan 8.2, 8.5 | Define in `D.IDR.1` | No |
| P3-N16 | Low | Section 9 says a red `main` blocks "every plan PR"; with no classifier on the registry step it blocks every PR in the repository | Plan Section 9, `CI-1` | Correct the blast radius | No |

## Attacks tried

| Attack | Result |
| --- | --- |
| Run the planned validator's rules (by trace) on the existing 4.x plan on `main` | Rejected by `REG-5`; no index line for `AL` (P3-M1) |
| Change only `scripts/lint-plan-registry.py` or its test | Classifier sets no key; pytest step skipped (P3-M2, G2) |
| Two PRs appending claims at the end of the index | Git conflict; second must rebase (closed) |
| A claim inserted mid-file | Merges cleanly; two active claims (G3); preventable by a prefix check (P3-M3) |
| Repair PR for two active claims | Red under `REG-6`, `REG-10`, `REG-13(a)`; ledger-row PR also red (P3-M3) |
| Normalise this plan to 3.x IDs and run the integrity linter | Broken `D.IDR.4` row (P3-M4, G1) |
| Child plan naming its parent's registry | Rejected by `REG-11` (P3-M5) |
| Standard Status set to an unrecognised value | Introducing PR green; later PRs red with no fix-forward (P3-M6) |
| Unused anchor, explicit tag, alias, merge key, duplicate key, `NO`/date | Visible to the event stream; duplicates need custom detection (G4; closed in design) |
| Version grammar on all real cells | All 11 parse; scaffold placeholder is inside fenced code (closed) |
| `PENDING ACTIVATION` window, 3.x migration, `git mv` of a 3.x plan | Handled by the Status read, `REG-9` transition and Plan ID match (closed) |
| Exit Gate mapped to nothing | Passes the existing linter (P3-N4, G5) |
| Move a 4.x plan | Impossible under the rules; `REG-7` says otherwise (P3-N5) |
| `workflow_dispatch`, draft PR, `continue-on-error`, non-required job | Stated or gated by `EG.IDR.4` (closed) |
| Revert of `D.IDR.4` under the required check | Viable alone; not viable in the "ledger row first" order of 14.5 under a deadlock (P3-M3, P3-M6) |
| Hostile PR editing the validator | Not defended; stated honestly |
| `.github/` edits assumed authorized | No; no `.github/` diff on the branch at `6f551ee6` |
| Rule-ID collision with Plan B | None (`IDR-GEN-*` vs Plan B `GEN-1`) |
| Unregistered or uncited IDs, 3.x tokens outside fences | None (cross-check) |

## Not proven

- The future validator's behaviour; every finding is a trace against the plan text, a fixture of current scripts, or repository history.
- Live CI behaviour of any mutation PR, of a revert PR running its own `ci.yml`, and GitHub's reporting of a skipped job as success (`DOCUMENTED`, not tested).
- Whether the owner typed the messages relayed as O84 authority, the 2027-01-31 approval and the exception A gap acceptance (`UNKNOWN`).
- The revision 3 author's model is taken from the commit trailer (`Claude Sonnet 5.5`), not authenticated.
- No security-area finding is left undemonstrated, so there is no `UNCONFIRMED` item needing owner acknowledgement from this pass.

## Count

Pass 3 of Plan A: 22 findings, 6 material (P3-M1 to P3-M6), 16 non-material (P3-N1 to P3-N8, P3-N10 to P3-N12, P3-N14 to P3-N16; IDs N9 and N13 unused). No `UNCONFIRMED` finding. Pass 2's M1 is closed for registries; M2, M4 partly closed (P3-M3, P3-M5); M3 closed with a regression (P3-M6). Next: the planner revises; pass 4 is a Full Context Review because the fixes touch `CI-1` (a security control). Under ledger row O83 the pass 4 and 5 gate applies only to Agent-Team packets, so no recorded owner reason is needed; pass 5 is the cap.
