# Tier 2 plan review, pass 5: VERIDEX-PLAN-STANDARD-4-VALIDATORS (VA-1)

| Field | Value |
| --- | --- |
| Reviewed | PR #679, head `6ec02e75ee0373d4773e8f81b1f616936fd678bb`, plan revision 2.4 (`DRAFT`), and its registry `docs/governance/plan-standard-4-validator-alignment-plan-id-registry.yaml` |
| Base | `origin/main` at `688a7341` (fetched 2026-10-19). The PR's merge-base is still `3a75f034`. Main now includes #684 (merged 2026-10-19T13:56:14Z), which adds ledger row O82 and sets the standard's Status to `ACTIVE`. Revision 2.4 was committed at 13:44:00Z, 12 minutes before that merge |
| Role | Tier 2 Plan Reviewer (adversarial), Full Context Review (standard Section 9.1). Pass 5 of 5, the final pass at the default cap (standard Sections 9 and 18) |
| Independence | Fresh Claude Code subagent session, model `claude-opus-5-5`. I did not write the plan and did not run passes 1 to 4. Passes 3 and 4 used the same model in other sessions, and the planner's model is `UNKNOWN` to me. Tier 1 independence holds; Tier 2 is not proven |
| Version note | Under O82, 4.0.0 took effect at 13:56:14Z. So passes 1 to 4 began under 3.0.0, and this pass began under 4.0.0. Under Section 13.1 the count carries over (4), and the 4.0.0 default cap without the Agent-Team profile is 5. So this pass is allowed, and it is the last one |
| Date | 2026-10-19 |
| Verdict | **CHANGES REQUESTED.** Three material findings remain (Q1 High, Q2 Medium, Q3 Medium), plus one `UNCONFIRMED` security finding (U1) and ten non-material ones. The loop stops at `BLOCKED_REVIEW_CAP`, and the owner decides what happens next |

Scope: the plan and registry at the exact SHA; `AGENTS.md`; `docs/plan-and-phase-standard.md` on `origin/main` (Document control and Sections 6, 9, 9.1, 9.2, 11, 13.1, 14, 15, 18, 19, 20); `docs/build-workflow.md`; gate-ledger rows O79, O80 and O82 (O81 was never used); `.github/CODEOWNERS`; every workflow under `.github/workflows/` (for caches and secrets); `scripts/requirements-lint.txt`; `scripts/lint-plan-integrity.py` and `lint-plan-template.py`; and the pass 1 to 4 reports in the PR tree. GitHub documentation was read with WebFetch (events, dependency caching, protected branches). I used no credential, ran no `gh` write, and made no repository change other than this report.

## Mechanical checks (throwaway worktree of the exact SHA, since removed)

| Check | Result |
| --- | --- |
| `git rev-parse pr-679-p5` | `6ec02e75…` (matches) |
| `lint-plan-template.py --require-canonical <plan>` | Pass |
| `lint-plan-integrity.py <plan>` | Pass. This is vacuous: the plan has no `D<n>` rows, as the plan itself says |
| `check-agent-contract.py` | Pass |
| `check-build-phase-adapters.py --strict` | Pass (in the PR tree, which still holds the pre-#684 standard and pin; the PR does not touch either) |
| Registry cross-check (script, PyYAML `safe_load`, fenced code stripped) | 14 entries, 0 duplicates, D and EG each contiguous 1..7, 12 unique aliases. Cited but not registered: none. Registered but not cited: none |
| Every D has an EG, and every EG maps to a D | Yes. No dependency cycle |

## Local fixtures (scratchpad, since removed; Git for Windows, `core.autocrlf=false`)

| Test | Observed |
| --- | --- |
| T7: loop closure checked at current `main` | Loop 1 changes `scripts/v.py` to blob `626799f` and is squash-merged; at that point "L1 manifest on main" is yes. Loop 2 changes the file to v2 and is merged. Then "L1 manifest on main?" gives **NO**, and "L2 manifest on main?" gives yes (Q2) |
| T8: `git diff --no-renames --raw -z` with odd entries | A file move shows as `D` plus `A`. A symlink entry shows mode `120000`, a gitlink `160000`, and a newline inside a path name survives intact in `-z` output. So the planned mode and name rules can be decided from git. The plain `--name-only` output quotes and mangles such names; on Windows the working-tree names were changed by the filesystem, so name tests must run on Linux CI |
| T9: `python -I` and a sibling helper module | `python scripts/main.py` imports `scripts/helper.py`. `python -I scripts/main.py` fails with `ModuleNotFoundError` (Python 3.11.9). `-I` implies `-P`, so the script's directory is not on `sys.path` (non-material NB3) |

## Closure check of earlier findings

| Finding | Result at `6ec02e75` |
| --- | --- |
| F1 to F13 (pass 1) | Still closed. F1b/OO-1 is now overtaken by events: #684 set the Status to `ACTIVE`, but the plan still says it reads `PENDING ACTIVATION` (Q1) |
| G1 to G10 (pass 2) | Still closed. G8 is tightened: there is now an allow-list for `github.event.*` inside `run:` |
| H1 to H4, M1 to M6, N1 to N7 (pass 3) | Still closed as pass 4 found. M6 (the OO-2 ledger row) is in substance now met by O82 item (2), but the plan does not say so (Q1) |
| P1 gate trusts PR code | **Closed in design.** The gate uses `pull_request_target`, runs the `main` copy with `python3 -I`, and reads PR data as git objects only. Residuals: U1, NB1, NB2, NB4 |
| P2 staleness at the merge-base | **Closed.** REV-13 compares `packet.blob_sha` with the blob at `--records-ref` (current `main`), and EG.VA.4 lists the fixture |
| P3 concurrent evidence PRs | **Closed.** Records are named `L<loop>-<NN>.yaml`, so a race is an `add/add` conflict (pass 4 T5) |
| P4 merged bytes | **Closed as a rule (REV-14).** It is a one-shot signal, though (NB5) |
| P5 map completeness | **Closed (REV-15).** Limits: the `ast` scan misses dynamic imports, and `-I` blocks sibling imports (NB3) |
| P6 tests not run | **Closed.** The `plan-standard-tests` job runs the four test files |
| P7 rollback once required | **Closed.** 14.2 gives the owner-action order, and it is correct with `enforce_admins: true` |
| P8 Section 11 for other packets | Turned into proposed ledger text. The text is now stale against O82 (Q1) |
| P9 UNCONFIRMED acknowledgement point | Turned into proposed ledger text. The text has the wrong form for a deviation from a MUST (Q3) |
| N1 to N10 (pass 4) | N1 closed (`{mode, oid}`; T8). N2 closed (`merge-base candidate <records-ref>`). N3 closed (one refspec). N4 mostly closed: registry titles for D.VA.7 ("three validators") and EG.VA.7 ("CI step") are still stale (NB9). N5 closed (the owner reruns). N6 closed (checkpoint state defined). **N7 closed, but its fix brings in Q2 (a regression).** N8 closed. N9: still recorded as an owner item, but it now conflicts with O82 exception C (Q1). N10 closed |

## Answers to the focus areas

### 1. P1 trust model

Overall it holds for the gate job. Evidence for each point:

- **Workflow source.** Under `pull_request_target` the workflow runs "in the context of the default branch of the base repository", and `GITHUB_SHA` is the "Last commit on default branch" (`DOCUMENTED`, GitHub "Events that trigger workflows"). So a PR cannot edit the workflow that judges it. The plan's statement is correct, though it says "base branch" where current docs say "default branch". That makes no difference for PRs into `main`.
- **A PR that changes the workflow.** Its edits do not run until merged, which the plan states correctly. The PR for D.VA.7 itself runs nothing, because the file is not on `main` yet. The plan is honest that the first merge of D.VA.7 is review-enforced (8.3, "What stays review-enforced"). EG.VA.7's mutation runs ("a PR that edits the validator … still go red") can only happen after the merge, and the plan's EG wording allows that.
- **Gate job.** It checks out `main`, runs `python3 -I` on the `main` copy, never checks out the PR head, and gets the PR head only through the fetch of `+refs/pull/<n>/head:refs/remotes/origin/pr/<n>`. This is sound. `-I` keeps a planted module out of the import path; T9 shows it also blocks the plan's own helper modules (NB3).
- **Re-runs.** A re-run of a `pull_request_target` job keeps the original event's `GITHUB_SHA`. So the checkout, and with it "the `main` copy" of the validator, is `main` at event time. Only the separate fetch of `origin/main` is current (`ASSUMED` from GitHub's re-run behavior; not exercised). The validator code and the contract can then come from different commits (NB1).
- **Tests job.** It runs PR code under `pull_request_target`. GitHub warns against this, naming "cache poisoning and granting unintended access to write privileges or secrets" (`DOCUMENTED`). For cache poisoning, the dependency-caching docs now say such runs get "read-only access to caches in the default branch's scope" and cannot create caches (`DOCUMENTED`). That matters because `ci.yml` restores the `main` pip cache keyed on `scripts/requirements-lint.txt` (VERIFIED, `ci.yml` lines 64 and 270). The job has `contents: read`, no secrets and no cache, so I could not demonstrate any gain for an attacker. What remains: the token in `.git/config`, which `actions/checkout` keeps by default, is readable by PR code, and the job gains nothing over a plain `pull_request` trigger (NB4).
- **Expression injection.** The allow-list of integers and SHAs in `run:` is sound. One gap: the pre-fetch step that reads `code_pr` and the added record's file name from attacker-controlled git data is a shell step whose parsing is not specified (NB6).
- **Third-party actions.** Pinned to full SHAs, with no hash locking for pip. This is disclosed in 8.3.
- **`workflow_run` chains.** None are used. Concurrency is not specified. Without it, a re-run and a new `synchronize` run can race, but each run reports on its own event, so I found no bypass.
- **Git parsing of attacker-controlled names.** `-z` with `--no-renames` handles newline names, renames, symlinks and gitlinks (T8). Case-only renames are a delete plus an add on Linux. Path traversal is impossible inside git trees. `git show <40-hex>:<path>` cannot be read as an option.
- **Fetch bound.** The fetch takes one ref, but its size and time are not bounded. A huge PR head can only make that PR's own gate time out, which fails closed (NB7).
- **Duplicate check names.** Required checks match by name. A PR can add its own `pull_request` workflow with a job named `plan-standard-gate`. GitHub says duplicate job names "can cause ambiguous status check results" (`DOCUMENTED`), and an "expected source" of GitHub Actions does not tell one workflow from another. The plan says names are unique "across workflows", but that holds only for `main`'s workflows. I could not test this without a `.github/` push, which needs owner authorization. So it is `UNCONFIRMED` (U1).

### 2. Record-first chain

- **Forged manifests.** A forged `files`, `candidate_tree` or `base_sha` is rejected when the record is added, because the gate job recomputes them from the fetched PR ref. `base_sha` is stable: `merge-base(candidate, main)` does not move as `main` advances.
- **Forged reviews.** Nothing stops a forged *review*. One account can write a passing record with invented sessions and attacks. The plan discloses this (R1, R2, R9; Section 15).
- **Records edited between passes.** Merged records are protected by REV-11. Before merge, R6 covers it.
- **Concurrent evidence PRs.** They conflict (closed).
- **Interleaved code PRs on one deliverable.** Only the PR named by the latest record can be green. A competing PR's `changes_requested` record blocks the other PR and uses up its loop cap. This fails closed, and the owner has an escape (NB10).
- **Loop continuation after `BLOCKED_*`.** REV-5 requires an `owner_reason_ref` that names an existing `O<n>` row or ADR. Only existence is checked. Meaning is reviewer duty R9, and O82 itself shows that a present row may not bind (it says O79 may not).
- **Plan revised after review.** Caught at current `main` (P2 closed).
- **Squash, rebase or merge commit.** REV-14 compares bytes, so the merge method does not matter (P4).
- **Deleting a gated path.** Caught: the manifest value is `null`, and `--no-renames` lists the old path.
- **REV-15 limits.** The `ast` scan does not see `importlib` or `__import__` with computed names, and helper imports need a stated mechanism under `-I` (NB3).
- **Abandon and reopen.** The count continues (closed).
- **Deadlocks.** The main new defect is **Q2**. REV-1 checks loop closure at the *current* `--records-ref`, and REV-13 re-checks the whole chain on every run. Once loop 2 merges, loop 1's manifest is no longer on `main` (T7). So the next run for that deliverable sees "a new loop after an unclosed loop", fails REV-1, and immutable records cannot be corrected. Pre-gate records that are malformed and written by hand give the same permanent block (NB8). Evidence PRs and code PRs do not deadlock each other: record paths are not gated.

### 3. Standard conformance

- **Section 18 order.** The record-first chain keeps "any byte change invalidates" (OO-5), with no carve-out. Good.
- **P8 text.** It "continues the exception recorded in O79". But O82 item (1) *replaces* O79's exception and its end condition with exception A, and says O79 may not bind (it links no pull request). Merging P8 as written would continue an exception that no longer exists (Q1). In substance P8 is still needed: O82 exception A ends at D.VA.7 for all rules "that no validator checks", but after D.VA.7 the review-loop rules for other 4.x packets are still unchecked. Separately, its checkpoint clause uses "and" where the on-track test in Section 1 needs "or" (NB9).
- **P9 text.** It is framed as an "owner-confirmed reading" with no expiry and no affected Exit Gates. But it departs from Section 18's MUST ("before the PR opens", which Section 9.2 applies outside the Agent-Team profile). The standard's Document control lets only the owner approve a *scoped exception*, and requires it to be "recorded with its scope, reason, expiry, and affected Exit Gates". P9 claims more than the standard allows (Q3).
- **Repository-wide procedure.** The plan adds none: `gated_plans` names one plan.
- **Section 11.** The plan correctly does not claim Section 11 is satisfied. It also does not plan the exception C deliverable that O82 now requires (Q1).
- **Section 6 identifiers.** The plan meets the identifier rules: scoped IDs, all registered, contiguous, aliases unique. This is a hand check, as O82 exception A allows. The registry titles for D.VA.7 and EG.VA.7 are stale but not yet published (NB9).

### 4. Internal consistency, gates, schedule, rollback and preconditions

- **Consistency.** Sections 6, 8, 9, 13 and 14 agree with each other. Sections 1, 2 and 15 and the Document control disagree with `main` (Q1).
  - Document control and Section 2 say the standard "still reads `PENDING ACTIVATION`", labelled `VERIFIED`. On `origin/main` line 9 now reads `ACTIVE — in force from the merge of pull request #684` (VERIFIED). A `VERIFIED` label on a false statement breaks `AGENTS.md` Section 1.
  - Section 10's alert for the `main` SLO is "Failed required check", but push runs on `main` are not required checks (NB5).
- **Exit Gates.** Each EG names a command and a threshold. EG.VA.7 needs an owner action (making the checks required) before it can pass, and says so. EG.VA.5's threshold accepts "ownership metadata only". Under O82 exception C, that outcome is the lapse condition, not a pass (Q1).
- **Schedule.** The estimates fit 2026-12-11 only if review closes by 10-30. That is now impossible without an owner decision at the cap. The new O82 C deliverable (independent review) has no estimate and probably needs a second human or account (`ASSUMED`). O82 also moved the checkpoint text into the ledger.
- **Rollback.** The 14.2 order is correct: ledger row first, then the owner removes the contexts, then the revert, then the record. `enforce_admins: true` is handled.
- **Preconditions.**
  - OO-1 is done (by #684), but the plan still lists it as open.
  - OO-2 is in substance recorded by O82 item (2), but the plan still asks for "a small ledger PR".
  - OO-3 and OO-4 are stated correctly: each needs the owner's typed message naming the branch, the exact `.github/` file and the push. Nothing is assumed done.
  - Making the checks required is correctly an owner action.

### 5. Owner decisions versus planner defects

**Owner decisions:**

- Which way out of `BLOCKED_REVIEW_CAP`: a higher cap, a split, or a redesign. Adding the exception C deliverable materially changes the deliverables, so the owner may treat it as a recorded redesign with a new count.
- How the Section 11 independent-review gap gets closed: a second reviewer or account, or a branch protection change.
- The P8 row, rebased on O82.
- P9 as a scoped exception, or a pre-PR review flow instead.
- U1 acknowledgement: it is a security-area `UNCONFIRMED` finding on a Tier A packet.
- The OO-3 and OO-4 authorizations, and making the checks required.

**Planner defects:** Q2. The rebasing and wording in Q1 and Q3. NB1 to NB10.

## New findings

| # | Sev | Finding | Evidence (label) | Required change | Material |
| --- | --- | --- | --- | --- | --- |
| Q1 | High | **The plan conflicts with binding ledger row O82, which merged after revision 2.4.** O82 does four things the plan does not reflect. (a) It supersedes O79's activation and replaces O79's exception and end condition with exception A, which already records OO-2: it ends only when D.VA.7 merges with a green run on `main`, expiry 2026-12-11, checkpoint 2026-11-20. (b) It sets the standard's Status to `ACTIVE`. (c) It adds exception C, for Section 11 independent ownership review, expiry 2026-12-11. Its owner condition: "the validator alignment plan (pull request #679) must be revised to include closing this independent-review gap … as a primary, time-boxed deliverable; if the gap is not closed by the expiry, exception C lapses and the affected components revert to an unapproved state". (d) It directs "the next revision of the validator alignment plan" to update the references it makes stale in #679. Revision 2.4 still: labels "`PENDING ACTIVATION`" `VERIFIED` (Document control, Section 2); treats O79 as the governing exception (Sections 1, 2, 15, P8); lists OO-1 as open and OO-2's row as a future PR; and treats independent review as "cannot be met usefully by one account", a residual risk (N9, Section 15 row). EG.VA.5 passes with "ownership metadata only". Scenario: the owner approves 2.4 as `Specified`, and the build runs to plan. On 2026-12-11 exception C lapses with no deliverable planned to close it, so the standard, these validators and the adapters "revert to an unapproved state". EG.VA.5 still reports a pass. Merging P8 as written would continue a replaced exception. This is also an evidence conflict (ledger against plan) under `AGENTS.md` Section 0 | `VERIFIED`: `git show origin/main:docs/plan-and-phase-standard.md` line 9 (`ACTIVE — in force from the merge of pull request #684`); `docs/evidence/gate-ledger.md` row O82 items (1) to (4) on `origin/main` `688a7341`; plan at `6ec02e75` lines 10, 110-116, 146-154, 1054-1056, 1063 and 1080-1097, and EG.VA.5; commit times 13:44:00Z (2.4) and 13:56:14Z (#684 merge) from `git log` and `gh pr view 684` | Re-base the plan on O82. Cite O82 exception A as what this plan closes, and mark OO-1 closed (#684). Treat the OO-2 precondition as met by O82 item (2), or say what is still missing. Add a primary, time-boxed deliverable, with its own EG, that closes the Section 11 independent-ownership-review gap for the standard, the validators and the adapters by 2026-12-11. If that needs an owner action (a second reviewer or account, a branch protection change), name it as the owner's step. Make EG.VA.5's "ownership metadata only" outcome a fail or a lapse, not a pass. Rewrite P8 as a successor to O82 exception A for the rules that stay review-enforced. Update every stale O79 reference | Yes |
| Q2 | Medium | **Loop closure is checked at the current `main`, so the third change to any gated deliverable deadlocks for good.** REV-1 says a passing record "closes its loop only once its manifest is already on `--records-ref`", and "a new loop starts only after a closed loop". REV-13 runs REV-1 over "the whole chain" on every gate run, with `--records-ref` set to current `main`. Each later loop's merge overwrites earlier manifest blobs on `main`. Scenario: D.VA.2 loop 1 sets `lint-plan-registry.py` to blob A and merges. Loop 2 (maintenance) sets it to B and merges. The next PR touching D.VA.2 (loop 3), or any rerun, re-checks the chain: loop 1's manifest (A) is not on `main` (B), so loop 1 counts as "not closed" and loop 2's records break REV-1. REV-11 forbids changing merged records, and there is no supersede record, so the chain fails forever. Every later change to that validator then needs the owner to remove the required checks (14.2). The same rule also keeps loop 1 open for good when any *ungated* path in its manifest (the manifest lists every changed path) is changed later. Every later pass then continues loop 1, and from pass 6 each needs a ledger row. This contradicts 8.2 ("never a permanent block") and the Section 15 maintenance row ("needs a new review loop"). EG.VA.4's threshold ("fixtures behave as Sections 8.2 and 8.4 state") cannot be met by a validator built to REV-1. No fixture or D.VA.6 attack covers three loops. This was introduced by the N7 fix in 2.4 | `VERIFIED`: plan 8.2 (Design B, first bullet), REV-1, REV-13 and the Section 15 maintenance row. Fixture T7 (re-runnable: commit v1 and squash-merge, commit v2 and squash-merge, then compare `git rev-parse main:scripts/v.py` with loop 1's blob; the result is NO) | Decide closure once, at the time the next loop starts, not at current `main`. For example, the first record of loop N+1 carries `closes_loop_at: <main SHA>`. The evidence job checks that this SHA is on `main` and that loop N's manifest matches the tree there, and later runs check only that the SHA is an ancestor of `--records-ref`. Alternatively, derive closure from git history of the commit that merged loop N+1's first record. Limit the closure test to the deliverable's gated paths. Add a three-loop fixture to EG.VA.4 and the attack to D.VA.6 |
| Q3 | Medium | **The proposed P9 text departs from a MUST but is not a valid exception.** Section 18 says the owner "MUST acknowledge each open `UNCONFIRMED` finding … before the PR opens when the packet is Tier A", and Section 9.2 applies "the same … owner acknowledgement" outside the Agent-Team profile. P9 moves the point to "before the final passing record … is merged". It calls this an "owner-confirmed reading", says the literal point "belongs to the Agent-Team pre-PR Candidate Review Gate", and gives no expiry and no affected Exit Gates. The standard's Document control lets only the owner approve "a scoped exception", which "MUST be recorded with its scope, reason, expiry, and affected Exit Gates". Scenario: the owner merges P9 verbatim, and a D.VA.4 pass leaves a security-area `UNCONFIRMED` finding that is acknowledged after the PR opened. The packet then breaks Section 18 without a validly recorded exception, and REV-7 encodes that point by construction | `VERIFIED`: standard Document control (paragraph after the MUST definitions), 9.2 last paragraph, 18 "Unconfirmed findings"; plan 8.2 (P9 bullet), REV-7, lines 1099-1108 | Reword P9 as a scoped exception to that Section 18 sentence, with scope (this plan only), reason, expiry and affected Exit Gates (EG.VA.2 to EG.VA.7, through REV-7). Do not claim it is the text's meaning. Or remove the need: review a pushed branch head before the PR opens, fetched by a validated branch ref, so the literal point can be met |
| U1 | `UNCONFIRMED` (security area) | **A same-name job in a PR-added workflow may satisfy the required context.** Required checks match by name, and the "expected source" can only be the GitHub Actions app, not a single workflow. A PR can add `.github/workflows/x.yml` with `on: pull_request` and a job named `plan-standard-gate` that exits 0. That workflow runs from the PR's merge commit, as the plan itself says in Section 2. GitHub says duplicate job names "can cause ambiguous status check results". If GitHub takes the green run, a gated PR merges with no record. REV-14 then flags the bytes after the merge, as a one-shot signal (NB5). The plan's claim of uniqueness "across workflows" holds only for `main`. The same exposure exists today for the 9 existing required contexts | `DOCUMENTED`: GitHub "About protected branches". Not demonstrated: a test needs a `.github/` push, which needs owner authorization (`AGENTS.md` Section 12) | Record it in Section 15 with an owner and an expiry. The owner acknowledges it before the PR opens (Tier A, security area: Sections 9.2 and 18). Add the attack to D.VA.6, and add a post-merge test to EG.VA.7 once authorized. Consider having the gate or the push job fail when a PR adds or changes any workflow that defines a job with either required name | No (`UNCONFIRMED`; needs owner acknowledgement) |

Non-material (deferrable; they affect no Exit Gate or trust boundary as written):

| # | Finding | Evidence | Suggested change |
| --- | --- | --- | --- |
| NB1 | On a re-run, `pull_request_target` keeps the event-time `GITHUB_SHA`. So the checked-out "`main` copy" of the validator can be older than the contract and records fetched at job time. A validator fix merged in between is not used | Plan 8.3; GitHub re-run behavior (`ASSUMED`) | Run the validator from the fetched `origin/main` (`git show` into `$RUNNER_TEMP`) as well as the contract, or state the skew |
| NB2 | The plan says the gate checks out "`main` (the default for this event)" and reads `--records-ref` "as fetched at job time". These are two different commits on a re-run | Plan 8.3 | Same fix as NB1 |
| NB3 | `python3 -I` stops a validator importing sibling helpers in `scripts/` (T9), yet REV-15(c) expects helper modules. The `ast` scan misses dynamic imports | T9; plan 8.3, REV-15 | State the import mechanism (single-file validators, or an explicit `sys.path` entry for the trusted checkout), and reject `importlib` or `__import__` in gated files |
| NB4 | The tests job runs PR code under `pull_request_target`, which GitHub warns against. Cache writes are now blocked (`DOCUMENTED`), and the token is read-only. The job gains nothing over `pull_request`, because the test files and the workflow are gated either way | GitHub events and caching docs; plan 8.3 | Run `plan-standard-tests` under `pull_request` (and `persist-credentials: false`), or keep it and say why |
| NB5 | REV-14 is one-shot. A red push run on `main` is followed by green runs on later pushes, and nothing forces the "forward repair". Section 10's alert, "Failed required check", does not fire for push runs. The only real repair of unreviewed merged bytes is a gated revert or a re-review | Plan REV-14, Sections 9 and 10 | Name a real alert or a sticky check (for example, record the failing push in the chain so the next gate run fails until a repair record exists) |
| NB6 | The pre-fetch step reads `code_pr` and the added record's file name from PR-controlled git data in shell. The plan validates the number but does not say how the name is parsed | Plan 8.3 | Do the parsing in the `main`-copy Python with `-z`, and pass only the validated integer to `git fetch` |
| NB7 | The PR-head fetch has no size or time bound | Plan 8.3, 8.5 | Set `timeout-minutes` and, optionally, a `--filter` or depth on the fetch |
| NB8 | Records merged by hand before D.VA.7 are machine-checked only later. One bad record blocks its chain for good: REV-11 forbids edits and there is no supersede record | Plan Section 15 "first records … by hand", REV-1, REV-11 | Before D.VA.7 merges, run the validator over every record on `main` and keep the output as EG.VA.7 evidence, or define an append-only supersede record |
| NB9 | P8's checkpoint clause says "are not merged and each … has no pass 1 record", where the on-track test in Section 1 needs "or". The registry titles for D.VA.7 ("three validators") and EG.VA.7 ("CI step") are stale. The Supersedes cell calls 2.3 the "PR #679 head" and is missing a comma | Plan lines 19 and 1086-1089; registry lines 41 and 82 | Fix the wording before the registry is published |
| NB10 | Only the PR named by the latest record of a deliverable can be green. A competing PR's `changes_requested` record blocks the other PR and uses its loop cap | Plan REV-1, REV-13 | State it, and say that one code PR at a time per deliverable is intended |

## Attacks tried, with results

| Attack | Result |
| --- | --- |
| PR edits the validator to `raise SystemExit(0)` | The gate runs the `main` copy, and the path is gated, so it fails. Closed |
| PR edits `plan-standard-validators.yml` to drop the gate | Under `pull_request_target` the workflow comes from `main` (`DOCUMENTED`). Closed |
| PR adds a separate workflow with a same-named job | Possible ambiguity in the required check (U1, `UNCONFIRMED`) |
| PR code in the tests job poisons the `main` pip cache used by `ci.yml` | Blocked by GitHub's read-only cache for `pull_request_target` (`DOCUMENTED`). Not exploitable as far as I can show (NB4) |
| PR code reads the checkout token | Possible, but it is read-only (`contents: read`). No secrets |
| Expression injection through `github.event.*` | Allow-list of integers and SHAs only. Closed. The shell parsing of the record name is unspecified (NB6) |
| Newline, quote, symlink, gitlink or rename names in the PR | `-z` with `--no-renames` handles them (T8). Mode rule rejects symlinks and gitlinks |
| Huge PR head | Gate times out and fails closed (NB7) |
| Forged `files`, `candidate_tree` or `base_sha` | Recomputed when the record is added. Closed |
| Forged passing review with invented sessions | Not tool-detectable. Disclosed (R1, R2, R9) |
| Two evidence PRs for one pass | `add/add` conflict. Closed |
| Plan revised on `main` after the passing record | Caught at current `main`. Closed |
| Squash, rebase or merge commit | REV-14 compares bytes. Closed as detection (NB5) |
| Three maintenance loops on one deliverable | Permanent REV-1 failure (Q2, T7) |
| Ungated path in a loop's manifest changed later | Loop never closes; every pass from 6 needs a ledger row (Q2) |
| Bad hand-written record before D.VA.7 | Permanent block for that chain (NB8) |
| Re-run after a validator fix on `main` | The old validator copy is used (NB1) |
| `owner_reason_ref` naming a row that may not bind | Accepted on existence alone. Disclosed (R9); O82 shows the case is real |
| Revert D.VA.7 once required | The 14.2 owner order works with `enforce_admins: true` |
| Approve 2.4 as is and run to 2026-12-11 | Exception C lapses with no planned deliverable (Q1) |
| Merge P8 as written | It continues an exception that O82 replaced (Q1) |
| Merge P9 as written | A MUST is changed without a valid exception (Q3) |
| Abandon and reopen at the cap | Count continues. Closed |
| Registry rename or masquerade, base equal to head | REG-6 and GEN-1 block them. Closed |

## Not proven by this review

- The planner's model, so Tier 2 independence is not proven. Tier 1 holds.
- GitHub server behavior: how duplicate required-check names are resolved (U1); whether re-runs keep the event-time SHA (NB1); and which SHA `pull_request_target` check runs attach to. These are `DOCUMENTED` or `ASSUMED` and were not exercised, because a live test needs a `.github/` push that the owner must authorize.
- Name and symlink behavior on a Linux runner. Windows changed the working-tree names, so T8 relied on index-level entries.
- Behavior of code that does not exist yet.
- No separate Verifier session re-ran the checks. Q2 has a fixture (T7). Q1 and Q3 are traces from the cited files that anyone can re-run (`git show origin/main:…`, the line numbers above).

## Count and what the cap means

This was pass 5 of 5 (the default cap, standard Section 9; the count is cumulative and carried over under Section 13.1). It found:

- Material: 3 (Q1 High; Q2 and Q3 Medium).
- `UNCONFIRMED`: 1 (U1, security area).
- Non-material: 10 (NB1 to NB10).

Because material findings remain at the cap, the loop stops at `BLOCKED_REVIEW_CAP` (Sections 9 and 18). The plan must not be marked `Specified`. The owner chooses one of these, in a decision recorded in an ADR or the ledger:

- **A higher cap for one more review.** The count continues.
- **A recorded redesign or split.** Adding the O82 exception C deliverable materially changes the deliverables, so it can be treated as one. The new packet starts its own count and links this history.

The owner must also acknowledge U1 before any PR for this packet opens. Q2 and the wording in Q1 and Q3 are planner fixes. The exception C mechanism, P8, P9 and U1 need owner decisions.
