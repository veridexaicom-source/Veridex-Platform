# Plan Review: VERIDEX-PLAN-ID-REGISTRY revision 2, Tier 2 pass 2

| Field | Value |
| --- | --- |
| Plan | `docs/governance/plan-id-registry-validator-plan.md` (`VERIDEX-PLAN-ID-REGISTRY`, revision 2, `DRAFT`, Tier B) and `docs/governance/plan-id-registry-validator-plan-id-registry.yaml` |
| Reviewed SHA | `0aa7c928` (branch `plan-va-split`; `git rev-parse origin/plan-va-split` = `9e53ede5fcd7509d58ae7abe0b3cd3a05c2a9d6d` after fetch; `0aa7c928` is its ancestor; `git diff --stat 0aa7c928 origin/plan-va-split` over both Plan A files is empty) |
| Also read | Draft row `docs/evidence/review-record-gate-plan/proposed-ledger-row-o85-draft.md` at `9e53ede5`; proposed row O84 on `docs/ledger-o84-va1-split` (pull request #687, not merged) |
| Base read | `origin/main` `d643602e`: `AGENTS.md`, standard 4.0.0, ledger rows O82 and O83, `.github/CODEOWNERS`, `.github/workflows/ci.yml`, `.github/scripts/classify-ci-changes.sh`, `scripts/lint-plan-template.py`, `scripts/lint-plan-integrity.py` |
| Role | Tier 2 plan reviewer (`AGENTS.md` Agent Roles: Reviewer), adversarial |
| Pass | 2 for Plan A (count per plan after the split, proposed row O84); pass type Full Context Review (standard Section 9.1) |
| Independence | Fresh session; no part in writing this plan or in pass 1 or in the closed packet's reviews. Model `claude-opus-5-5`. The pass 1 reviewer used the same model id; the planner's model was not checked, so independence tier relative to the planner is 1 or 2 |
| UTC time | 2026-10-19 |
| Verdict | **CHANGES REQUESTED** (4 material findings) |

## Commands run

All on the exact SHA in a throwaway worktree under the session scratchpad (removed afterwards), with PyYAML 6.0.2 (the pinned version) in a scratch venv:

- `python scripts/lint-plan-template.py --require-canonical docs/governance/plan-id-registry-validator-plan.md`: passed.
- `python scripts/lint-plan-integrity.py <same>`: passed, still vacuously (the script matches only `| D<n> |` rows; the plan says so in Section 2).
- `python scripts/check-agent-contract.py`: rc 0. `python scripts/check-build-phase-adapters.py --strict`: PASS.
- Cross-check (fenced code removed with the linters' own regex): 10 registry IDs, 0 duplicates, 0 cited-but-unregistered, 0 registered-but-uncited, 0 3.x-format tokens outside fences, no ID from another scope cited, keys only `id,title,scope,claimed_by,status`, every entry's scope in `scopes`.
- Fixture F1 (classifier): `classify-ci-changes.sh` from `origin/main` with the four patterns of Plan A 8.3 `CI-1` added literally, run against a local repository. Results under finding M1.
- Fixture F2 (race, stale base, move): local repository; results under M2, M3 and N5.
- Fixture F3 (loader): `yaml.compose` with `SafeLoader` and `BaseLoader`, and `yaml.parse`. Results under N6.
- `git log -S'PENDING ACTIVATION' origin/main -- docs/plan-and-phase-standard.md` and `git show 3a75f034:docs/plan-and-phase-standard.md`: Version `4.0.0` with Status `PENDING ACTIVATION` on `main` from `3a75f034` (2026-10-18) to `688a7341`.
- `git grep` over `docs/` on `origin/main` for the `Standard version`, `ID registry` and `Parent plan/register` cells.

## Closure check of earlier findings

### Plan A pass 1 (R1 to R15)

| Finding | Status in revision 2 |
| --- | --- |
| R1 rules falling between exceptions | **Closed in substance.** Section 1.1 adds an inventory and the restated exception A has a catch-all A3 ("every other deterministic rule of Sections 6, 9, 11, 14 and 18 that no validator checks"), so a rule that A1 claims but does not really enforce still falls under A3. The inventory itself still has gaps and one overclaim (N2), and the exception scope inherits a pre-existing O82 gap (N3). Neither leaves a rule of Sections 6, 9, 11, 14 or 18 outside every exception |
| R2 classifier and vacuous run | **Partly closed.** Global discovery in head and base trees, `GEN-2` zero-input failure and the nonzero checked count close (b), (c) and (d). (a) stays open for registries directly under `docs/`: the specified pattern `docs/**/*-id-registry.yaml` does not match them (M1, fixture F1) |
| R3 required check | Closed. The plan states `Fast validations` is required; `EG.IDR.4` reads branch protection and checks the job and `continue-on-error` |
| R4 version gate and grammar | Partly closed. `REG-9` and the cell grammar exist. The gate now rejects conforming changes in three demonstrated cases (M3) |
| R5 cross-registry ownership | (a) closed by `REG-10`; (b) closed by `REG-11`; **(c) open**: the parent/child claim model is not decidable from the defined schema (M4). `REG-10` also creates a new permanent-block race (M2) |
| R6 security pass for CI wiring | Closed. `D.IDR.5` depends on and attacks `D.IDR.4`; `D.IDR.4` merges only after the record. The same ordering is not applied to `D.IDR.3` (N1) |
| R7 YAML loader and per-condition tests | Closed. Composer-level strict loader and one mutation per `REG-2` condition. Implementation note N6 |
| R8 CODEOWNERS wording | Closed (8.1, 11, 15 say ownership metadata only) |
| R9 test-file lines | Closed (3.1 names both test files and the evidence directory) |
| R10 "or" against "and" | Closed (S5 is a conjunction; the sentence is gone) |
| R11 4.1.0 end | Closed ("together with the validators that enforce it") |
| R12 exact comparison | Closed (`EG.IDR.3` names the file set, the base script, the captured streams and the normalisation; grammars are in `EG.IDR.1`) |
| R13 no CI before `D.IDR.4` | Closed (Section 2 last bullets) |
| R14 named mutations, push base, trigger assertions | Closed, with a falsifiability gap in one named mutation (N11) |
| R15 branch-protection read | Closed |

### Closed packet `VERIDEX-PLAN-STANDARD-4-VALIDATORS` (passes 1 to 5), items in Plan A's scope

| Earlier finding | Status |
| --- | --- |
| Pass 1 F4, F5, F6, F11 | Closed (base trees compared; no skip flag; 3.x comparison one-time; per-rule and per-condition mutations) |
| Pass 2 G5, G6 | Closed |
| Pass 3 M1, M4(a), M4(b), M5, M6, N2, N3, N5 | Closed, except M4(a) for top-level registries (M1 here) and M5's parent-registry half (M4 here) |
| Pass 4 P3 (concurrent evidence PRs can break a chain for good; strict mode off; append-only forbids correction) | **Regressed in a new form.** Plan A's `REG-10` and the new-registry rule have the same race across two registry files, with no append-only correction (M2) |
| Pass 5 Q1 | Closed (rebased on O82 and O83) |
| Pass 5 U1 | Not applicable (no new check name) |

## Answers to focus items

### 1. Does Plan A close the Section 6 part of exception A, and is the successor text honest?

Yes, with conditions. The A1/A2/A3 split with an A3 catch-all leaves no rule of Sections 6, 9, 11, 14 or 18 outside every exception, and A1 ends only on a merged, required, non-`continue-on-error` step with a green `main` run that checked at least one plan (`VERIFIED` by reading plan 1.1 and the draft row item 2).

Gaps and overclaims:

- The inventory is said to be exhaustive for Section 6, but it does not place the Section 6 MUST "A scope MUST NOT encode phase position or order" anywhere (not A1, A3 or reviewer duty), and the ordering half of "A new component MUST register its scope before any identifier is issued under it" is not named as a reviewer duty (N2).
- A1 claims machine enforcement of "3.x identifiers recorded as aliases" and "no reuse or renumbering". No rule checks that a plan migrating from 3.x registers every `D<n>`/`EG<n>` it had at base as an `alias_of` (`REG-7` checks only format and uniqueness). A migration that drops or renumbers a published 3.x identifier passes every listed rule. The A3 catch-all covers it, so it is not between exceptions, but the inventory and the draft row overstate A1 (N2).
- Section 11 requires "every deterministic rule" of the standard, not only those of Sections 6, 9, 11, 14 and 18. Deterministic rules in Sections 1 (repository-relative links), 7 (evidence fields beyond what Section 11 lists), 10 (closure-record contents), 13.1 and 16 sit outside O82 exception A and outside the draft row. This gap predates Plan A; it is an owner decision (N3).
- Plan 1.1 states 2027-01-31 as "approved by the owner"; the draft row says "the owner's date, relayed". The approval is `DOCUMENTED` only (chat, relayed); the plan should label it that way (N14).
- A1 can end while M1's classifier hole exists, because the end event does not depend on a top-level registry mutation. A3 then still covers the unenforced case only by its catch-all.

### 2. Registry and integrity validator

- **Decidability.** Most rules are decidable from git objects and files. `REG-12` is not: it needs "a scope its parent's registry lists for it", and the schema has no field for that while `REG-2(b)` rejects unknown keys (M4).
- **Base-tree comparison.** Rename, move and removal of a registry are caught (paths compared at two trees, `--no-renames`). Two gaps: the append-only rule forbids any change to a merged entry, so a Section 6 withdrawal (`active` to `withdrawn`) is impossible; and a cross-registry duplicate created by two concurrently merged pull requests cannot be corrected (M2). On a stale branch the local command `--base origin/main --head HEAD` reads a registry added on `main` since branching as "removed" (N5).
- **Version gate.** Grammar and downgrade rule exist. They reject three conforming changes: a 3.x plan migrating to 4.0.0 (`REG-11` forbids its `ID registry` value changing from absent to a path; no 3.x plan has that row), a new plan declaring the version in force while a later version sits on `main` as `PENDING ACTIVATION` (happened 2026-10-18 to 2026-10-19), and a moved 3.x plan, which `--no-renames` makes "added at head" (M3). Eleven existing `Standard version` cells write the version without backticks, so the base side of a migration does not parse under the grammar (M3).
- **Cross-registry binding.** `REG-10` and `REG-11` close the pass 1 hijack. The child model is undecidable (M4).
- **Hostile inputs.** Duplicate keys, merge keys, aliases and implicit typing are rejectable at composer level with `BaseLoader`; an unused anchor and the difference between an explicit core tag and implicit resolution under `SafeLoader` are not visible to the composer (N6, fixture F3). Traversal and symlink rules are specified. Unicode lookalikes in the first cell of a row make the row invisible rather than rejected (N15). The 64 KiB cap is reached at about 400 entries, not 2000 (N7).
- **Fail-closed.** `GEN-1` and `GEN-2` are sound. `workflow_dispatch` has no base, so every manual run is red (N4). The documented repeatable command fails on a clean checkout of `main` because base equals head (N5).
- **3.x byte-identical check.** Realistic: base-commit script and new script on the same inputs, streams and exit code compared. It covers only the integrity linter; the new validator's effect on 3.x plans (M3) is outside it.

### 3. CI wiring

- Classifier: covers registry changes and deletions under any subdirectory of `docs/`, but not directly under `docs/`, where two top-level plans live today (`docs/agent-contract-consolidation-plan.md`, `docs/context7-doc-grounding-plan.md`). The step is under a step-level `if:`, and a skipped step leaves the required job green (M1).
- Required job, `continue-on-error`, checked count, push base `github.event.before`: correctly specified and gated by `EG.IDR.4`.
- Draft skip: the conclusion (not a bypass) holds because drafts cannot merge and `ready_for_review` re-runs the job; the stated reason ("a required check cannot be satisfied by a draft") is wrong, since GitHub reports a job skipped by `if:` as success (`DOCUMENTED`, GitHub Actions docs on `jobs.<id>.if`) (N10).
- `--head` "the event head SHA" must be `github.sha` (the merge commit, as the existing step uses), not `pull_request.head.sha`; otherwise `REG-10` checks the branch tip, not the merge result (N5).
- Rollback: a revert pull request of `D.IDR.4` runs its own `ci.yml` (correct). It is the only way out of M2's permanent red, and after A1 ends it needs a ledger row first (14.5).
- Hostile pull request editing the validator under `pull_request`: stated honestly (3.2, 8.3, 9, 11, 15).

### 4. Tier B against `AGENTS.md` Section 14

Tier B is defensible. The standard's Tier A impact list does not name governance validators, and the plan runs a separate security pass. Because `scripts/lint-*.py`, `ci.yml` and `CODEOWNERS` are security-controlling paths, `AGENTS.md` Section 14 asks for the full loop with an independent security pass before recommending the change. `D.IDR.4` gets that pass before merge. `D.IDR.3` changes `scripts/lint-plan-integrity.py`, which already runs in the required `Fast validations` job (`ci.yml` line 242), and the schedule merges it (S3) before the security pass (S4) (N1). The plan does not state the builder self-check cap for these paths (N1).

### 5. Internal consistency, Exit Gates, schedule

- All sixteen sections present; template linter passes; registry and citations agree exactly.
- Inconsistencies: REG-9 "standard's own Version cell at base" against Section 12 "the version in force" (M3); registry title of `EG.IDR.1` ("a rule or a reviewer duty") against the plan's `EG.IDR.1` ("a rule ID or an A3 entry"); titles freeze at merge (N8); the version grammar says "first pair" and "several pairs is an error" (N9); Failure Model row "Registry conflict between two PRs" assumes the second is unmerged (M2).
- Exit Gates: falsifiable with commands, except the named mutation "a validator-file change … must be red" (N11) and the missing top-level registry mutation (M1). The `EG.IDR.2` command fails at the merged SHA by `GEN-1` (N5).
- Schedule: fits before 2026-12-11 with two weeks of slack, and the 2026-11-20 on-track test is defined. The first `.github/`-differing push (the `D.IDR.4` candidate at S3 and the mutation branches) needs the owner's typed authorization (`AGENTS.md` Section 12 push rule (a)), earlier than S6 where the plan places it (N14). With four material findings, at least one more pass is needed before S1 (2026-10-30).

### 6. Owner decisions, not planner defects

- Merge O84 (#687) and the successor row (draft O85), including the 2027-01-31 date and Plan B's unapproved-state option.
- Whether deterministic rules outside Sections 6, 9, 11, 14 and 18 need their own exception (N3).
- Typed `.github/` authorizations for each push of the `D.IDR.4` candidate, each mutation branch, and the merge.
- Accept the hostile-PR residual until exception C closes.
- For M2: whether to turn on "require branches to be up to date" (`strict`) for `main`, which would remove the race at the cost the ci.yml comment records; otherwise the planner must design a correction path.
- Whether `D.IDR.3` may merge before the security pass (N1), and whether to raise the tier.

## Findings

| ID | Severity | Finding | Evidence | Required change | Material |
| --- | --- | --- | --- | --- | --- |
| M1 | High | **A registry directly under `docs/` still never runs the step (pass 1 R2(a) not closed), and `EG.IDR.4` can pass with the hole open.** `CI-1` adds `docs/**/*-id-registry.yaml` to the classifier. Inside bash `[[ == ]]`, `*` matches `/`, but the literal `/` after `**` needs a second directory level, so `docs/<x>-id-registry.yaml` does not match. `REG-1` allows any path under `docs/`, the registry sits next to its plan (`<plan-stem>-id-registry.yaml`), and two plans live directly in `docs/` today. Scenario: `docs/context7-doc-grounding-plan.md` moves to 4.0.0 with `docs/context7-doc-grounding-plan-id-registry.yaml`; a later pull request renumbers a merged entry or deletes the registry and changes nothing else; no classifier key is set, the step is skipped, `Fast validations` is green, and Invariant 4 and the Objective fail. `EG.IDR.4`'s mutation "a registry-only change outside `docs/governance/`" passes with any subdirectory path | `VERIFIED` fixture F1: with the plan's patterns added literally, an edit of `docs/context7-doc-grounding-plan-id-registry.yaml` → no key true; deletion of it → no key true; `docs/a/u-plan-id-registry.yaml` → `plan=true`; `docs/governance/g-plan-id-registry.yaml` → `plan=true`. Top-level plans: `git ls-tree origin/main docs/` | Run the registry step on every `Fast validations` run with no classifier `if:` (it discovers everything itself and costs well under a second), or use the pattern `docs/*-id-registry.yaml` (which matches every depth inside `[[ ]]`). Add to `D.IDR.4`/`EG.IDR.4` a mutation PR that edits and one that deletes a registry directly under `docs/` | Yes |
| M2 | High | **No append-only correction path: withdrawal is impossible and a concurrent cross-registry duplicate blocks every plan PR for good.** 8.4 requires prior entries "byte-identical" and "a scope is never removed". (a) Section 6 gives entries a `status` of `active`/`withdrawn` and says identifiers stay unused "including after withdrawal", so withdrawing a published identifier is a conforming change; `REG-6` rejects it, and `REG-5`'s "cited withdrawn identifier" check can only fire for entries born withdrawn. 14.3 ("corrected by a new entry") leaves the wrong entry `active` forever. (b) Two pull requests from one base each add a new registry (different files, so no git conflict) registering scope `AUTH`, or claiming the same `plan` value. Each is green against its own base; branch protection does not require up-to-date branches, so both merge. `main` now fails `REG-10` (or the new-registry rule) on every run, and every later plan pull request fails too, because its merge commit contains both. No registry or scope can be removed or changed (`REG-6`), so no fix-forward exists; the only exit is reverting `D.IDR.4`, which after A1 ends needs a new ledger row (14.5). The Failure Model row "Registry conflict between two PRs … renumber the unmerged entry" assumes the second PR is unmerged. This is the closed packet's pass 4 P3 in a new form | `VERIFIED`: plan 8.4, `REG-5`, `REG-6`, `REG-10`, Section 9 row, 14.3, 14.5; fixture F2 (two branches each adding a different registry with scope `AUTH` merge into `main` with no conflict); branch protection `strict: false` (pass 1 read, plan Section 2); `ci.yml` header comment ("catches two individually green PRs that break each other … fixed forward") | Allow exactly one transition on a merged entry, `status: active` → `withdrawn`, with every other field byte-identical, and define how a scope or a whole registry is withdrawn. Make cross-registry races a textual conflict (for example one central scope index file that every new scope must append to) or define an append-only correction that `REG-10` honours. Correct the Section 9 row and 14.2/14.3. Add mutation tests: withdrawal accepted; withdrawal plus another field change rejected; the two-PR race fixture | Yes |
| M3 | Medium | **`REG-9` and `REG-11` reject three conforming changes, two of them to 3.x plans (Invariant 3; standard Section 13.1).** (a) *Migration.* Section 13.1 says a packet moving to 4.0.0 at its next approval MUST register its scopes and identifiers. No plan on `main` has an `ID registry` row, so the migration changes it from absent to a path, which `REG-11` ("a plan's … `ID registry` value do[es] not change relative to base") rejects. Its base `Standard version` cell is usually `` `VERIDEX-PLAN-STANDARD` 3.0.0 `` without backticks on the number, which the 8.2 grammar treats as an error, so `REG-9`'s "does not lower its version" has no defined result. (b) *Pending version.* `REG-9` compares a new plan with "the standard's own Version cell at base", not with the version in force; Section 12 of the plan says "the version in force". From `3a75f034` to `688a7341` `main` held Version `4.0.0` with Status `PENDING ACTIVATION` while 3.0.0 governed. In such a window a new plan correctly declaring the version in force is rejected. (c) *Move.* Under `--no-renames` a moved 3.x plan is "added at head" and declares a version below the one in force, so `REG-9` rejects it; today's step uses default rename detection and passes it | `VERIFIED`: `git grep '^\| ID registry \|' origin/main -- docs` (only the standard); `git grep '^\| Standard version \|'` (11 cells with an unbackticked version); `git show 3a75f034:docs/plan-and-phase-standard.md` (Status `PENDING ACTIVATION`); fixture F2 (`git mv` of a 3.0.0 plan: `--no-renames --diff-filter=A` lists the new path, default `--diff-filter=A` lists nothing) | Define the 3.x → 4.0.0 transition: an absent or `None` `ID registry` may become a path once, when the version rises from 3.x to 4.x, and every base `D<n>`/`EG<n>` must then appear as an `alias_of` (this also closes the N2 overclaim). Read the version in force from the standard's Version and Status cells (`PENDING ACTIVATION` is not in force). Treat a path whose blob exists at base under another path as a move, not an addition, for `REG-9`. Accept the unbackticked base spelling or define the base-side behaviour. Add a mutation and a positive test for each | Yes |
| M4 | Medium | **The parent/child claim model is not decidable as specified (pass 1 R5(c) not closed).** (a) `REG-12` lets a child claim "only in a scope its parent's registry lists for it". The registry schema (8.2) has `schema`, `plan`, `scopes`, `entries`, and `REG-2(b)` rejects unknown keys, so no registry can list a scope for a child. Read literally, every child claim fails `REG-12`, which contradicts `REG-1` ("it may claim identifiers there") and `REG-11`; otherwise the builder invents the semantics. (b) `REG-1` and `REG-8` require every 4.x plan, children included, to name a registry called `<own plan-stem>-id-registry.yaml` in `ID registry`, while standard Section 1 says the parent plan owns the registry and its scopes. (c) `REG-5` reads the parent's registry from `Parent plan/register`, taking the first backticked path. Every existing child names its parent *plan* or the unit register there (`VERIFIED`: 10 cells, for example `` `docs/context7-doc-grounding-plan.md` ``, `` `sequential-service-build-plan-v2.md` ``, unit 3). A child that cites a parent Exit Gate for the Section 6 roll-up is rejected | `VERIFIED`: plan 8.2, 8.4 `REG-1`, `REG-2(b)`, `REG-5`, `REG-8`, `REG-11`, `REG-12`; standard Sections 1 and 6; `git grep '^\| Parent plan/register \|' origin/main -- docs` | Choose one model and specify it: either children claim only in the parent's registry (then `ID registry` of a child names the parent's registry and `REG-1`'s stem rule applies to the parent stem), or children own registries with their own scopes (then drop `REG-12` and say how the parent owns them). If scopes are assigned to children, add a schema field for it. Define how `Parent plan/register` resolves when it names a plan (through that plan's `ID registry` cell). Add positive and negative tests for a child | Yes |
| N1 | Medium | `D.IDR.3` changes `scripts/lint-plan-integrity.py`, which already runs in the required job, and S3 merges it before the security pass (S4); `D.IDR.3`'s closure condition does not require the `D.IDR.5` record. `AGENTS.md` Section 14 asks for the full loop with an independent security pass on security-controlling paths before the change is recommended. The builder self-check cap for these paths is not stated | `VERIFIED`: plan Section 6, Section 1.1 schedule; `ci.yml` line 242; `AGENTS.md` Section 14 list | Give `D.IDR.3` (and `D.IDR.2`) the same rule as `D.IDR.4`: merge only after a `D.IDR.5` security record for its candidate, or record the owner's acceptance of the order. State the builder loop (up to 5 iterations under the full loop) | No (owner may rule otherwise) |
| N2 | Medium | Inventory: the Section 6 MUST "a scope MUST NOT encode phase position or order" and the ordering half of "register its scope before any identifier is issued" are not placed. A1 claims "3.x identifiers recorded as aliases" and "no reuse or renumbering" as machine-enforced, but no rule checks that a migrating plan aliases every base `D<n>`/`EG<n>`; A3's catch-all covers the gap | Plan 1.1, 8.4 `REG-7`; standard Sections 6 and 13.1 | Place both bullets (A3 or reviewer duty); add the alias-completeness rule (see M3) or move the claim to A3 in the plan and the draft row | No |
| N3 | Low | Section 11 requires enforcement of every deterministic rule of the standard; exception A (O82 and the draft row) covers only Sections 6, 9, 11, 14 and 18. Deterministic rules in Sections 1, 7, 10, 13.1 and 16 are outside every exception. Pre-existing in O82 | Standard Section 11; O82 item 2; draft row item 2 | Owner decision: widen A3 to "every deterministic rule of the standard that no validator checks", or record why not | No |
| N4 | Low | `workflow_dispatch` (a `ci.yml` trigger; the classifier sets every key) gives the step no base, so `GEN-1` fails every manual run. Unstated | `ci.yml` lines 3-13; classifier lines 8-11 | State it, or define the dispatch base (for example `HEAD^`) | No |
| N5 | Low | "`--head` as the event head SHA" is ambiguous; it must be `github.sha` (the merge commit). The local command `--base origin/main --head HEAD` (8.6, `EG.IDR.2`) reports a registry added on `main` after branching as removed when the branch is stale (fixture F2), and on a clean checkout of `main` (base equal to head) fails `GEN-1`, so the 8.6 repeatability command cannot be rerun at the merged SHA | Plan 8.3, 8.4, 8.6, `EG.IDR.2`; fixture F2 | Name `github.sha`; compare base-side trees at the merge-base for local runs; give the post-merge command (for example `--base HEAD^`) | No |
| N6 | Low | A composer-level loader cannot see an unused anchor (nodes carry no anchor), and with `SafeLoader` an explicit `!!int 5` and an implicit `5` both get the `int` tag. `BaseLoader` composition plus alias identity, or the event stream (`yaml.parse` shows `ScalarEvent` anchor `x`), is needed | Fixture F3, PyYAML 6.0.2 | Specify event-level parsing or `BaseLoader` composition in `D.IDR.1` | No |
| N7 | Low | The caps disagree: at about 160 bytes per entry (this plan's registry) 64 KiB holds about 400 entries, not 2000. A parent registry that owns all child identifiers can reach the cap and then can never grow or be split (append-only) | Plan 8.4 `REG-2(a)`, 8.5; registry file size | Align the caps and state what happens at the cap | No |
| N8 | Low | Registry title of `EG.IDR.1` says "maps to a rule or a reviewer duty"; the plan's `EG.IDR.1` says "a rule ID or an A3 entry". Titles freeze on merge | Registry line 31; plan Section 13 | Fix the title before the registry merges | No |
| N9 | Low | The version grammar says "the first pair" and "several pairs … is an error" | Plan 8.2 | Say "exactly one pair" | No |
| N10 | Low | "A required check cannot be satisfied by a draft" is wrong: a job skipped by `if:` reports success. The safety comes from drafts being unmergeable and the `ready_for_review` trigger | `DOCUMENTED`: GitHub Actions docs on `jobs.<id>.if`; `ci.yml` line 4 | Correct the reason | No |
| N11 | Low | Named mutation "a validator-file change … must be red" is not falsifiable as stated: a benign validator edit is green | Plan `D.IDR.4` Tests cell | Name it: a validator edit that breaks one mutation test, red | No |
| N12 | Low | Deleting a 4.x plan (orphan registry; `claimed_by` unresolvable) is undefined, and `REG-6` with `REG-11` means a 4.x plan can never be moved. Unstated | Plan 8.4 | State both | No |
| N13 | Low | Invariants 1 and 5 have no named negative test (standard Section 20); the high-risk `EG.IDR.4` has no minimum independence tier (standard Section 9) | Plan Sections 5, 13 | Add a determinism/no-network test and a tier for `EG.IDR.4` | No |
| N14 | Low | The first `.github/`-differing push (candidate at S3, then the mutation branches) needs the owner's typed authorization, earlier than S6; the 2027-01-31 approval is stated as fact in 1.1 but is relayed (`DOCUMENTED`); rule ID `GEN-1` is also used by Plan B (`EG.RRG.7`) | Plan 1.1 schedule; `AGENTS.md` Section 12; Plan B at `9e53ede5` | Move the authorization point; label the date; prefix rule IDs per plan | No |
| N15 | Low | A Unicode lookalike in the first cell of a Section 6 or 13 row (for example a Cyrillic letter in `D.IDR`) makes the row invisible to the row and citation patterns instead of rejected | Trace against 8.4 `REG-5` (ASCII patterns) | Reject non-ASCII in the ID cell of those tables | No |

## Attacks tried

| Attack | Result |
| --- | --- |
| Registry edit or deletion directly under `docs/` with the planned classifier | Step skipped (M1, fixture F1) |
| Registry edit in a subdirectory and in `docs/governance/` | `plan=true` (closed) |
| Two PRs from one base, each adding a registry with scope `AUTH` | Both merge without conflict; permanent `REG-10` failure with no allowed fix (M2, fixture F2) |
| Withdraw a merged identifier | Rejected by `REG-6` byte-identical rule (M2) |
| Migrate a 3.x plan to 4.0.0 | Rejected by `REG-11`; base version unparseable (M3) |
| New 3.x plan while a later version is `PENDING ACTIVATION` | Rejected by `REG-9` (M3; history shows the window existed) |
| `git mv` of a 3.x plan | "Added at head" under `--no-renames`; rejected by `REG-9` (M3, fixture F2) |
| Child claims in parent's registry; child cites parent EG via `Parent plan/register` naming the parent plan | Undecidable or rejected (M4) |
| New plan declaring 3.0.0 with `D1` rows | Rejected by `REG-9` and `REG-7` (pass 1 R4 closed); omitted cell caught by `--require-canonical` (`lint-plan-template.py` line 99) |
| Repoint `ID registry`; reuse scope in a second registry | Rejected by `REG-11`, `REG-10` (closed) |
| Lower a 4.x plan's version | Rejected by `REG-9` (closed) |
| Zero inputs | `GEN-2` exits 1 (closed) |
| Duplicate key, merge key, alias, `NO`/`ON`/date | Detectable at composer level with `BaseLoader` (fixture F3) |
| Unused anchor; explicit core tag under `SafeLoader` | Not visible to the composer (N6) |
| Stale branch with the local command | False "removed" (N5) |
| `workflow_dispatch` | No base; `GEN-1` red (N4) |
| Draft PR | Job skipped (reports success); not mergeable as a draft; re-run on `ready_for_review` (N10) |
| `continue-on-error`, step in a non-required job | Caught by `EG.IDR.4` parse and branch-protection read (closed) |
| Revert of `D.IDR.4` under the required check | Viable; its own `ci.yml` runs (closed) |
| Hostile PR editing the validator | Not defended; stated honestly as residual |
| `.github/` edits assumed authorized | No; plan requires the owner's typed message; branch has no `.github/` diff (`git diff --name-only origin/main...0aa7c928`) |
| Unregistered or uncited IDs, 3.x tokens outside fences | None (cross-check) |

## Not proven

- The behaviour of the future validator; every finding is a trace against the plan text, a fixture of current scripts, or repository history.
- Live CI behaviour of any mutation PR: not run (needs a push and a PR).
- GitHub's reporting of a skipped job as success is `DOCUMENTED`, not tested here.
- Whether the owner typed the messages relayed as O84 authority and the 2027-01-31 approval (`UNKNOWN`).
- The planner's model (independence tier 1 or 2).
- No security-area finding was left undemonstrated, so there is no `UNCONFIRMED` item that needs owner acknowledgement.

## Count

Pass 2 of Plan A: 19 findings, 4 material (M1, M2, M3, M4), 15 non-material (N1 to N15). No `UNCONFIRMED` finding. Pass 1's R1, R3 and R6 to R15 are closed; R2 and R5 are partly open (M1, M4); R4 is closed in form but its fix introduces M3. Next: the planner revises for M1 to M4, and pass 3 is a Full Context Review or a Delta Review of the fix diff (a Delta Review is allowed only if the fixes stay within the findings' scope and touch no security control; changes to the CI-wiring rule `CI-1` touch one, so pass 3 should be a Full Context Review).
