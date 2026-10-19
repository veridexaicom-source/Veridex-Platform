# Plan Review: VERIDEX-PLAN-ID-REGISTRY revision 1, Tier 2 pass 1

| Field | Value |
| --- | --- |
| Plan | `docs/governance/plan-id-registry-validator-plan.md` (`VERIDEX-PLAN-ID-REGISTRY`, revision 1, `DRAFT`, Tier B) and `docs/governance/plan-id-registry-validator-plan-id-registry.yaml` |
| Reviewed SHA | `9c2593c3128a2e2450912b7a6ce1c686e0e9f75f` (branch `plan-va-split`; `git rev-parse origin/plan-va-split` confirmed after fetch) |
| Base read | `origin/main` `d643602e`; proposed row O84 read on `docs/ledger-o84-va1-split` `99de9aaf` (pull request #687, not merged) |
| Role | Tier 2 plan reviewer (`AGENTS.md` Agent Roles: Reviewer), adversarial |
| Pass | 1 of 3 to 5 for Plan A (fresh count after the split, proposed row O84); pass type Full Context Review (standard Section 9.1) |
| Independence | Fresh session; no part in writing this plan or in any earlier review. Model `claude-opus-5-5`. Independence tier 1 or 2 relative to the planner depending on the planner's model, which this reviewer did not check |
| UTC time | 2026-10-19, review began about 15:00Z; branch protection read 15:12:09Z |
| Verdict | **CHANGES REQUESTED** (5 material findings) |

## Commands run

All on the exact SHA, in a throwaway worktree under the session scratchpad (removed afterwards):

- `python scripts/lint-plan-template.py --require-canonical docs/governance/plan-id-registry-validator-plan.md`: passed.
- `python scripts/lint-plan-integrity.py docs/governance/plan-id-registry-validator-plan.md`: passed, **vacuously**. The script matches only `| D<n> |` rows, so it skips this scoped plan (`VERIFIED`: `D_ROW_RE` in the script; the plan itself says so in Section 2).
- `python scripts/check-agent-contract.py`: rc 0. `python scripts/check-build-phase-adapters.py --strict`: PASS.
- Cross-check script (fenced code removed with the integrity linter's own regex): 10 registry IDs, 0 duplicates, 0 cited-but-unregistered, 0 registered-but-uncited, 0 3.x-format tokens outside fences, every entry's scope is in `scopes`, only known keys.
- `gh api repos/veridexaicom-source/Veridex-Platform/branches/main/protection` (a standing read): `strict: false`; required contexts are 9 and include **`Fast validations`**; `require_code_owner_reviews: false`; `required_approving_review_count: 0`; `enforce_admins: true`.
- Classifier fixture (a local git repository holding a copy of `.github/scripts/classify-ci-changes.sh` from the reviewed SHA), shown under finding R2.
- PyYAML 6.0.2 (the pinned version) checks, shown under finding R7.

## Closure check of earlier findings that fall in Plan A's scope

| Earlier finding | Subject | Status in Plan A |
| --- | --- | --- |
| Pass 1 F4 | Base for new, renamed, moved and removed registries; push base | Closed in text (8.4 compares the two trees; 8.3 gives `HEAD^` on push). The "new registry" case can still be passed by a registry with a different `plan` value: see R5 |
| Pass 1 F5 | `--no-base` skip flag | Closed (`GEN-1`, 3.3) |
| Pass 1 F6 | INT-2 shown as a continuous check | Closed (one-time check at `EG.IDR.3`; failure row and Section 10 say so) |
| Pass 1 F11 | One mutation per rule | Partly closed. `EG.IDR.2` counts rule IDs, but `REG-2` packs six reject conditions into one ID: see R7 |
| Pass 1 F2 / pass 2 G6 | CODEOWNERS presented as review | Partly closed. 3.2 and 8.3 state the hostile-PR gap honestly, but 8.3 still says an edit "already needs the code owner", and Section 15 lists CODEOWNERS as a temporary control. Code-owner review is off: see R8 |
| Pass 2 G5 | `--base` mandatory | Closed (`GEN-1`) |
| Pass 3 M1 | Rename detection hides paths | Closed (`--no-renames`, tree comparison) |
| Pass 3 M4(a) | A step under the classifier `if:` skips PRs the classifier does not flag | **Open** for registries: R2 |
| Pass 3 M4(b) | No proof that the check is required | **Open and misstated**: R3 |
| Pass 3 M5 | Example IDs in fences; parent registry | Examples closed (the cross-check finds no unregistered ID outside fences). Parent registry partly closed: a child that claims IDs in its parent's registry, as Section 1 expects, is rejected (R5) |
| Pass 3 M6, N3 | Exception ending before enforcement; rollback after it ends | Closed (A1 tied to `D.IDR.4`; 14.5 needs a new row before a revert) |
| Pass 3 N1 | `workflow_dispatch` | Not stated, but the existing step's behaviour holds (the classifier sets `all`; the base falls back to `HEAD^`). Non-blocking |
| Pass 3 N2 | Assert the trigger stays `pull_request` and `contents: read` | Open (R14) |
| Pass 3 N5 | `GEN-1` missing from the tests | Closed |
| Pass 4 P6 | New tests run in no CI job | Closed by `D.IDR.4` (pytest list), but only from `D.IDR.4` on (R13) |
| Pass 5 NB9 | "or" against "and" in the checkpoint test | Not cleanly closed: R10 |
| Pass 5 Q1 | Plan out of date with O82 | Closed for Plan A (rebased on O82 and O83; O79 not cited as governing) |
| Pass 5 U1 | Same-name required check | Not applicable: Plan A adds no new check name; the step runs inside the existing `Fast validations` job |

## Answers to focus items

### 1. Does Plan A close the Section 6 part of exception A, and is the successor row honest?

Not as written. The "Not enforced here" list in Section 1 is honest. The proposed successor row does not match it.

- The row says A1 covers "standard Section 6 and the plan-structure rules that depend on it" and ends at `D.IDR.4`. The plan itself does not enforce three Section 6 bullets: claim-before-reference, packet-to-parent Exit Gate roll-up, and "every expanded unit has one positive-integer register row, a resolving local link, and a status supported by the linked artifact". The last of these is also a Section 11 bullet ("one row per expanded unit, resolving links, and supported closure claims"). No existing script checks register rows (`VERIFIED`: `grep -i register` over `scripts/lint-plan-*.py` and `scripts/lint-pr-governance.py` finds no such check).
- The row says A2 covers "the rules of Sections 9, 14 and 18, and Section 11 enforcement of them". Section 6 roll-up and register rows, and the Section 11 bullets on evidence fields, PR maturity claims and closure claims (outside what existing linters check), therefore fall into neither A1 nor A2 once A1 ends. O82 item (2) covered them ("the rules of Sections 6, 9, 11, 14 and 18 that no validator checks"). Ending A1 would leave an `ACTIVE` standard breaching the Section 11 MUST for those rules, with no exception on record. See R1.
- The 2027-01-31 date is labelled "builder-proposed" in the row text. Given that the owner's approval exists only in chat and not as a ledger row, the label understates rather than overstates. It is an owner decision (item 6). The A2 end on "a deliberate standard change (4.1.0) [that] extends the record format" is acceptable only because Section 13.1 makes an activation PR carry its own validator alignment. The row should say "with the validators that enforce it" so the end does not hang on a format change alone (R11, non-material).

### 2. Validator design

- Determinism. Every `REG` and `INT` rule can be decided from git objects and files, but some inputs have no grammar. The plan does not say how to parse the `Standard version`, `ID registry` and `Parent plan/register` cells. The repository has at least five spellings of the version cell (`VERIFIED`: `git grep` over `docs/`). This plan's own cells carry trailing prose, for example "None. Sibling plan: `<path>` …". See R4 and R12.
- Base comparison. Rename, move and removal are handled by comparing paths across the two trees. A brand-new registry is accepted when "no other registry for the same `plan` value exists at base". No rule binds a registry's `plan` value to the plan's Plan ID, or its `claimed_by` to the plan's path. No rule makes a scope or identifier unique across registries. See R5.
- Hostile inputs. Path traversal, symlinks, size caps and object-name validation are specified. The PyYAML defaults defeat three of the stated rejects (`VERIFIED`, R7). The requirement is right, and `D.IDR.5` lists the attack, but `EG.IDR.2` does not force one test per reject condition. Case and Unicode tricks are bounded by the ASCII slug regex.
- Fail-closed. `GEN-1` is sound. The CI caller can still produce a vacuous pass (R2).
- 3.x byte-identical check. It is real and falsifiable once the command is exact. As written ("every plan in `docs/`", "scoped copies … give the same errors") it is not exact, and scoped copies cannot give byte-identical error text (R12).

### 3. CI wiring

- The step does not run on every relevant PR. A registry outside `docs/governance/` never sets `plan`. A registry-only change inside `docs/governance/` runs the step with no plan path. Deletions are filtered out by `--diff-filter=AM`. The A1 end event ("a green run on `main`") is met vacuously by the `D.IDR.4` merge itself, which changes no `.md` file. See R2.
- Required-check naming. The plan says three times that the check "is not a required status check". It runs in `Fast validations`, which is required (`VERIFIED`). See R3.
- Trust. The plan states honestly that `pull_request` runs the PR's own validator, so a PR can edit the validator and pass itself (3.2, 8.3, Section 9, Section 15).
- The `.github/` edits are listed (`ci.yml`, `classify-ci-changes.sh`, `CODEOWNERS`). They are not assumed authorized: 3.3, `D.IDR.4` and S6 require the owner's typed message naming the branch, the files and the push. That is at least as strict as `AGENTS.md` Sections 12 and 16. The branch at `9c2593c3` changes no `.github/` file (`VERIFIED`: `git diff --name-only origin/main...9c2593c3`). The test-file count differs between sections (R9).
- "First merge" limits. Under `pull_request` the `D.IDR.4` PR runs its own copy of `ci.yml`, so the new step runs on that PR. The plan does not state the opposite limit: `D.IDR.2` merges before any CI runs its tests or its script (R13).

### 4. Tier B against `AGENTS.md` Section 14

Tier B is defensible. The standard's Tier A impact list does not name governance validators, and the plan runs the five-pass loop with a separate security reviewer, which is what `AGENTS.md` Section 14 requires for a security-controlling path. One gap: `D.IDR.4` edits `CODEOWNERS` and `ci.yml`, both security-controlling paths, but `D.IDR.5` (the only security pass) depends on, and reviews, only `D.IDR.2` and `D.IDR.3`. See R6. The owner or a reviewer may raise the tier, and a raise stands.

### 5. Internal consistency, Exit Gates, rollback and schedule

- All sixteen sections are present. The template linter passes. Registry and citations agree exactly.
- Inconsistencies: the "not a required check" claim (R3); "the new test" against "the two test files" (R9); "uses 'or'" against a conjunction (R10); Section 2 calls branch protection `UNKNOWN`, and it is now read (R15).
- Exit Gates: `EG.IDR.3` and `EG.IDR.4` need exact commands and named mutation sets (R12, R14).
- Rollback is viable. A revert PR of `D.IDR.4` runs its own `ci.yml` without the step. The stated reason ("not required") is wrong (R3).
- Schedule: S1 to S6 fit before 2026-12-11 with two weeks of slack. The 2026-11-20 checkpoint has a defined on-track test. The only external dependency is the owner's typed `.github/` authorization by about 2026-11-20.

### 6. Owner decisions, not planner defects

- Merging O84 (#687), and the successor row for exception A, including whether the remainder carries the 2027-01-31 end.
- The typed `.github/` authorization for `D.IDR.4`.
- Accepting the hostile-PR residual risk until exception C closes (sibling plan).
- Raising the tier, if wanted.
- Whether `tests/test_lint_plan_integrity.py` also gets a code owner.

## Findings

| ID | Severity | Finding | Evidence | Required change | Material |
| --- | --- | --- | --- | --- | --- |
| R1 | High | **The proposed successor row for exception A drops rules out of every exception.** A1 ("Section 6 and the plan-structure rules that depend on it") ends at `D.IDR.4`. The plan's own "Not enforced here" list shows that three Section 6 bullets stay unenforced: register rows, links and status of expanded units (also a Section 11 bullet); packet-to-parent roll-up; claim-before-reference. A2 names only "Sections 9, 14 and 18, and Section 11 enforcement of them". The Section 11 bullets on required evidence fields, PR maturity claims and supported closure claims, beyond existing linters, are also in neither part. Scenario: the owner merges the row as proposed, `D.IDR.4` merges green, and A1 ends. A 4.x plan then merges with an expanded unit that has no register row. No validator rejects it and no exception covers the gap, so the `ACTIVE` standard breaches the Section 11 MUST ("Repository validation MUST enforce every deterministic rule") without the record the standard requires. The Objective's "so that the Section 6 part of scoped exception A … can end" overclaims in the same way | `VERIFIED`: plan lines 30-32, 51-57, 63-78; O82 item (2) on `origin/main`; standard Sections 6 and 11; `grep -i register` over `scripts/lint-plan-*.py` and `scripts/lint-pr-governance.py` finds no register-row check | Make A1 end only for the rule IDs this plan enforces (list them). Keep every deterministic rule the plan does not enforce (Section 6 register rows and links, roll-up where deterministic; Section 11 evidence, maturity and closure-claim checks beyond existing linters) under a named continuing part with an expiry and "affected Exit Gates: none", or bring them into scope. Name claim-before-reference and alias history in the row as non-deterministic reviewer duties. Make the Objective match | Yes |
| R2 | High | **The CI step does not run, or runs with no input, for registry changes, and the A1 end event can be vacuous.** (a) A registry outside `docs/governance/` (REG-1 allows any path under `docs/`) sets no classifier output, so the plan steps are skipped on the PR and on the push to `main`. (b) A registry-only change inside `docs/governance/` sets `plan=true`, but the step passes only changed `.md` files (`--diff-filter=AM`), so the validator receives no plan path and the plan does not say it discovers registries itself. (c) Deletions are filtered out. (d) The `D.IDR.4` merge commit changes no `.md` file, so its own "green run on `main`", the A1 end event, can check zero plans; the existing linters exit 0 with no input. Scenario: a PR edits `docs/unit-99-…-id-registry.yaml` to renumber a merged entry. CI is green, and Invariant 4 and the Objective ("CI rejects … a registry rewritten after merge") fail | `VERIFIED` fixture: base commit, then a commit changing only `docs/unit-99-demo-plan-id-registry.yaml`; `EVENT_NAME=pull_request PR_BASE=<base> HEAD_SHA=<head> bash .github/scripts/classify-ci-changes.sh` sets no key to true, and the step's `git diff --diff-filter=AM … -- 'docs/*.md' 'docs/**/*.md'` lists nothing. A second commit changing only `docs/governance/g-plan-id-registry.yaml` sets `plan=true` with an empty `.md` list. `python scripts/lint-plan-integrity.py` with no arguments prints "passed", rc 0 | Add `*-id-registry.yaml` under `docs/` (or `docs/**`) to the classifier. Make the validator, whenever it runs, check every plan that declares 4.0.0 or later and every `*-id-registry.yaml` in the head tree and the base tree (a few small files), not only the changed `.md` list. Define what it does with zero inputs. Add to `EG.IDR.4`: a registry-only mutation PR outside `docs/governance/` goes red, and the log of the `main` run shows a count of plans and registries checked greater than zero | Yes |
| R3 | Medium | **The plan says the check is not required. It is, through `Fast validations`, and no gate proves it.** `D.IDR.4` (Rollback cell), Section 10 and Section 14.2 say the check "is not a required status check". The step goes into the `fast-validation` job, named `Fast validations`, which is one of the 9 required contexts. Section 11 of the standard says "Branch protection MUST require these checks", and A1 ends on this check. `EG.IDR.4` does not assert that the step is in a required job, without `continue-on-error`. Scenario: a builder, trusting the plan, puts the step in a new non-required job or adds `continue-on-error: true`. Every row of `EG.IDR.4` still passes and A1 ends with the Section 11 MUST unmet. The plan's failure and rollback text also misstates the impact: a false reject blocks merging of every PR that sets `plan`, not only `main` runs | `VERIFIED`: `gh api …/branches/main/protection` at 2026-10-19T15:12:09Z (contexts include `Fast validations`); `ci.yml` lines 26-27 and 231-242 on `origin/main` | Correct the statements. State that a false reject blocks merges of plan PRs until a fix-forward or revert PR (whose own run uses its own copy) merges. Add to `EG.IDR.4`: the step is in the job whose name is a required context, with no `continue-on-error`, as read from branch protection and `ci.yml` at the merged SHA | Yes (CHANGE_REQUEST: missing gate) |
| R4 | Medium | **The version gate lets new 3.x-format identifiers through, and its grammar is undefined.** The rules apply only when Document control "declares … 4.0.0 or later" (8.1; REG-8). Under Section 13.1 bullet 2, an unapproved new plan is governed by 4.0.0, and Section 6 says new IDs MUST NOT be issued as `D<n>`/`EG<n>`. Scenario (an honest copy error): a new plan copies an older Document control with `VERIDEX-PLAN-STANDARD` 3.0.0 and issues `| D1 |` rows. The registry validator skips it and the integrity linter checks it as 3.x, so CI is green. A 4.x plan whose version is edited down to 3.x at head likewise escapes. No grammar is given for the cell, which appears in at least five spellings in the repository | `VERIFIED`: plan 8.1, 8.4 REG-8; standard 6 and 13.1; `git grep -h "^\| Standard version"` over `docs/` | Reject a plan added at head that declares a version lower than the one in force at base (read from the standard's Document control at `--base`), and reject a version that is lower than the plan's own at base. Define the cell grammar in `D.IDR.1` (several or ambiguous versions are an error, Invariant 2). Add mutation tests for both | Yes |
| R5 | Medium | **Scope and registry ownership is not checked across registries.** (a) Two registries can both register scope `AUTH` and issue `D.AUTH.1`: REG-3 uniqueness is per registry, so a published identifier is reused, which Section 6 forbids. (b) Nothing binds a registry's `plan` value to the plan's Plan ID, or `claimed_by` to the plan path. A plan's `ID registry` cell can be repointed to a new file under another `docs/` directory with a different `plan` value and renumbered entries. The old file stays, so REG-6 passes, and the new file passes the "no other registry for the same `plan` value" test. (c) Section 1 says the parent plan owns the registry and its scopes, but REG-1 lets a child name the parent's registry only if it "claims no identifier". A child that registers its IDs in the parent's registry (with `claimed_by` set to the child) is rejected, and the plan's "a conforming plan is accepted" fails | `VERIFIED` by reading plan 8.4 (REG-1, REG-3, REG-6, new-registry rule) and standard Sections 1 and 6; demonstrated as a step-by-step trace against those rules | Make scopes and identifiers unique across all registries in the head tree. Require `plan` to equal the plan's Plan ID and `claimed_by` to resolve to the plan or a declared child. Forbid changing a plan's `ID registry` value or Plan ID relative to base. Define how a child claims IDs in the parent's registry. Add mutation tests for each | Yes |
| R6 | Medium | `D.IDR.4` edits `CODEOWNERS` and `ci.yml`, which are security-controlling paths, but the only security pass (`D.IDR.5`) covers `D.IDR.2` and `D.IDR.3`. No named bypass test exists for the CI wiring (Section 20), although R2 shows one | `VERIFIED`: plan Section 6 (`D.IDR.5` depends on); `AGENTS.md` Section 14 list | Extend `D.IDR.5` (or add a security pass to `D.IDR.4`) to cover the CI wiring, with classifier-skip and vacuous-run attacks | No |
| R7 | Medium | PyYAML 6.0.2 `safe_load` accepts duplicate keys (last wins), anchors and merge keys, and turns `NO` and `ON` into booleans and `2026-10-19` into a date. The plan's rules are right, but `EG.IDR.2` needs only one mutation per rule ID, and `REG-2` has six reject conditions. `EG.IDR.5` compensates | `VERIFIED`: `yaml.safe_load('a: 1\na: 2')` returns `{'a': 2}`; a `<<: *A` merge resolves; `[NO, ON]` returns `[False, True]` | Require one failing mutation per reject condition. Require a composer-level loader and string-only scalar values | No |
| R8 | Low | 8.3 says an edit to `scripts/lint-plan-*.py` "already needs the code owner", and Section 15 lists CODEOWNERS as a temporary control. Code-owner review is off and 0 approvals are required | `VERIFIED`: branch protection read | Say "has ownership metadata only; no review is required" | No |
| R9 | Low | 3.1 and `D.IDR.4` say CODEOWNERS lines "for the new test"; 8.1 says `D.IDR.4` "adds the two test files". `tests/test_lint_plan_integrity.py` has no owner today | `VERIFIED`: plan, `.github/CODEOWNERS` | Name the exact lines | No |
| R10 | Low | Lines 80-82 say the wording "uses 'or'", but the on-track test is a conjunction ("and") | Plan lines 75-82 | Delete or correct the sentence | No |
| R11 | Low | A2 could end on a 4.1.0 that "extends the record format" without enforcement | Plan line 70-72 | Add "with the validators that enforce it" | No |
| R12 | Low | `EG.IDR.3`: "every plan in `docs/`" and the comparison command are not exact. Scoped copies cannot produce byte-identical error text (IDs differ). Cell grammar for `ID registry` and `Parent plan/register` is undefined, and this plan's own cells carry trailing prose | Plan Sections 6 and 13, Document control | Name the file set, the command and the normalisation; add cell grammar to `EG.IDR.1` | No |
| R13 | Low | Until `D.IDR.4` merges, CI runs neither `scripts/lint-plan-registry.py` (not in the classifier) nor its test (not in the pytest list). `EG.IDR.2` evidence for `D.IDR.2` is a local run | Classifier and `ci.yml` line 221 on `origin/main` | State it; record the local command and SHA | No |
| R14 | Low | `EG.IDR.4`: mutation PRs must be ready for review, because `fast-validation` skips drafts (`ci.yml` line 28). "Each mutation" is not a named set. The push base `HEAD^` sees only the last commit of a multi-commit push, while the classifier uses `event.before`. No assertion that the trigger stays `pull_request` with `contents: read` (pass 3 N2) | `VERIFIED`: `ci.yml` | Name the mutations; use `github.event.before` on push; add the grep assertions | No |
| R15 | Low | Section 2 and Section 15 say branch protection is `UNKNOWN` | Read at 15:12:09Z, results above | Update with the dated read | No |

## Attacks tried

| Attack | Result |
| --- | --- |
| Registry-only change outside `docs/governance/` (classifier fixture) | Step skipped: no output set (R2) |
| Registry-only change inside `docs/governance/` | Step runs with an empty plan list (R2) |
| Linters with zero inputs | rc 0, "passed" (R2) |
| Required-check status of the step | It is required through `Fast validations`; the plan says it is not (R3) |
| New plan declaring 3.0.0 with `D1` rows | Passes by design under the version gate (R4) |
| Duplicate scope across two registries; repointing `ID registry` to a new path with a different `plan` value | Passes the stated rules (R5) |
| Child plan claiming IDs in its parent's registry | Rejected by REG-1 (R5) |
| PyYAML duplicate keys, merge keys, `NO`/`ON`, dates | All accepted or coerced by `safe_load` (R7) |
| Rename or move of a registry | Caught by REG-6 tree comparison (closed) |
| `--base` missing or equal to head | Caught by GEN-1 (closed) |
| Example IDs inside fenced code | Not cited (cross-check: 0 outside fences) |
| Unregistered or uncited IDs in Plan A | None (cross-check) |
| Hostile PR editing the validator | Not defended; stated honestly as residual (3.2, Section 15) |
| `.github/` edits assumed authorized | No: typed owner authorization is required, and the branch has no `.github/` diff |
| Revert of `D.IDR.4` under a required check | Viable: the revert PR runs its own `ci.yml` (reasoning in the plan is wrong, R3) |
| Unclosed fence hiding rows | Not exploitable: the linter's fence regex needs a closing fence, so no text is stripped (Markdown render and linter differ; noted only) |

## Not proven

- The behaviour of the future validator: the plan describes rules, and every finding is a trace against the plan text or against current scripts.
- Whether the planner's model differs from this reviewer's (independence tier 1 or 2).
- Whether the owner typed the messages relayed as O84 authority (`UNKNOWN`, as the plan says).
- Live CI behaviour of a registry mutation PR: not run, because it needs a branch push and a PR, which this review was told not to make.
- No security-area finding was left undemonstrated, so there is no `UNCONFIRMED` item for owner acknowledgement.

## Count

Pass 1 of Plan A: 15 findings, 5 material (R1, R2, R3, R4, R5), 10 non-material. No `UNCONFIRMED` finding. Next pass: a Full Context Review or Delta Review of revision 2 after the planner addresses R1 to R5. R1 needs an owner decision on the row text.
