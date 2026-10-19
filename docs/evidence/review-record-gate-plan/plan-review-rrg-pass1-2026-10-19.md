# Tier 2 plan review, pass 1: VERIDEX-REVIEW-RECORD-GATE (Plan B)

| Field | Value |
| --- | --- |
| Reviewed | Branch `plan-va-split`, commit `9c2593c3128a2e2450912b7a6ce1c686e0e9f75f` (`git rev-parse origin/plan-va-split`, fetched 2026-10-19). Plan `docs/governance/review-record-gate-plan.md` revision 1 (`DRAFT`, Tier A) and its registry `docs/governance/review-record-gate-plan-id-registry.yaml` |
| Base | `origin/main` at `d643602e` (includes rows O82 and O83). Proposed row O84 read from branch `docs/ledger-o84-va1-split`; pull request #687 is `OPEN`, not merged (`gh pr view 687`, 2026-10-19) |
| Role | Tier 2 Plan Reviewer (adversarial), Full Context Review (standard Section 9.1). Pass 1 of 5 for Plan B |
| Count note | The fresh count rests on the split that row O84 records. Under standard Section 9, a split counts only when recorded in an ADR or the ledger. O84 is not merged. If it does not merge, this is not pass 1 of a new packet, and the closed packet's cap applies |
| Independence | Fresh Claude Code subagent session, model `claude-opus-5-5`. I did not write Plan B or Plan A, and I ran none of the five earlier passes. Those passes (and probably the planner) used the same model family in other sessions, so Tier 1 independence holds and Tier 2 is not proven |
| Date | 2026-10-19 (protection read at 2026-10-19T15:11:35Z) |
| Verdict | **CHANGES REQUESTED.** 5 material findings (1 High, 4 Medium), 2 new `UNCONFIRMED` security-area findings plus U1 still open, and 13 non-material findings |

Scope: the plan and registry at the exact SHA. From `origin/main`: `AGENTS.md`; `docs/plan-and-phase-standard.md` (Document control and Sections 6, 9, 9.1, 9.2 and 11; Sections 13.1, 14 and 18 by reference); `docs/build-workflow.md`; gate-ledger rows O47, O82 and O83; `.github/CODEOWNERS`; `.github/workflows/ci.yml`, `pr-governance.yml`, and the triggers and permissions of every other workflow. Also proposed row O84, Plan A's exception-A text, and the five closed-packet reports on `plan-va-split`. GitHub docs were read with WebFetch: contexts, events that trigger workflows, and about protected branches.

Live reads were standing `gh` reads only (branch protection, rulesets, repo settings, PR state). I used no credential, made no `gh` write, made no `.github/` change, and changed no repository file except this report.

## Mechanical checks (throwaway worktree of `9c2593c3`, since removed)

| Check | Result |
| --- | --- |
| `lint-plan-template.py --require-canonical <plan>` | Pass (exit 0) |
| `lint-plan-integrity.py <plan>` | Pass (exit 0) |
| `check-agent-contract.py` | Pass (exit 0) |
| `check-build-phase-adapters.py --strict` | Pass (exit 0) |
| Registry cross-check (PyYAML `safe_load`, fenced code stripped) | 12 entries, 0 duplicates, D and EG each contiguous 1..6, all `active`, all claimed by the plan. Cited but not registered: none. Registered but not cited: none. No other scoped IDs cited |

## Live state read (standing read, `gh api`, 2026-10-19T15:11:35Z)

`VERIFIED`, from `branches/main/protection`:

- Required checks: `strict: false`, 9 contexts, each bound to `app_id` 15368 (GitHub Actions).
- Reviews: `required_approving_review_count: 0`, `require_code_owner_reviews: false`, `dismiss_stale_reviews: true`, `require_last_push_approval: false`.
- `enforce_admins: true`. Force pushes and deletions are off.
- Rulesets: none (`rulesets` and `rules/branches/main` both return `[]`).
- Repository: owned by a user account, private, and squash, merge and rebase merges are all allowed.

This matches what the plan says in Section 2.

## Local fixtures and demonstrations (scratchpad, since removed)

| Test | Observed |
| --- | --- |
| T1: RG-12 as specified (static equality of job id or `name:` with a protected name) on a hostile workflow | A workflow with job `a` `name: ${{ format('plan-review-{0}', 'gate') }}` and job `b` `name: ${{ matrix.n }}` with matrix `n: [plan-review-gate]` safe-loads to the literal strings. **RG-12 flags nothing.** GitHub evaluates expressions in `jobs.<job_id>.name`, with the `github, needs, strategy, matrix, vars, inputs` contexts (`DOCUMENTED`, GitHub "Contexts", context availability table) |
| T2: base-to-head diff | Main has gated `scripts/lint-review-records.py` v1. A feature branch changes only `docs/x.md`. Main then merges gated v2. `git diff --no-renames <base.sha> <head>` lists the gated file; `git diff <base.sha>...<head>` does not |
| T3: unauthenticated fetch of this repository | `git -c credential.helper= ls-remote https://github.com/veridexaicom-source/Veridex-Platform.git` exits 128 ("could not read Password"). The repository is private |
| T4: `python -I` and a user-site package | On this host `pyyaml` is in the user site (`...\Roaming\Python\Python311\site-packages`). `python -I` gives `ModuleNotFoundError: No module named 'yaml'`, because `-I` implies `-s` |

## Closure check of earlier findings (closed packet, passes 1 to 5)

| Finding | Result at `9c2593c3` |
| --- | --- |
| F, G, H, M, N (passes 1 to 3) | These were closed in VA-1. The parts that apply to Plan B (trust model, scoped IDs, rollback order, ledger honesty) are carried over intact. No regression found |
| P1 gate trusts PR code | **Closed.** The gate uses `pull_request_target`, runs the `main` copy with `python3 -I` from `git archive` at one `MAIN_SHA`, and reads PR data as git objects. New gaps are U2 and U3 below |
| P2 staleness | **Closed** (`RG-9`: `packet.blob_sha` checked at `--main-sha`) |
| P3 concurrent evidence PRs | **Closed** (one fixed path per pass, so a race is an add/add conflict) |
| P4 merged bytes | **Closed as detection** by state-based `RG-10`. Its use in every gate run brings in M3 |
| P5 map completeness | **Closed** (`RG-11`: single file, no `importlib`, `__import__`, `exec` or `eval`) |
| P6 tests not run | **Deliberately reversed.** PR-head tests no longer run in CI (to close NB4). This is disclosed as a Low residual (NB-12) |
| P7 rollback once required | **Closed.** The 14.2 order is still correct with `enforce_admins: true` (re-read live) |
| N1 to N10 (pass 4) | Still closed. The `{mode, oid}` snapshot, `-z` and `--no-renames` are kept |
| **Q1** plan conflicts with O82 | **Closed.** The plan cites O82 and O83 and says `ACTIVE` (`VERIFIED` against standard line 9). Exception C is now the primary deliverable `D.RRG.1`, and a failed condition in `EG.RRG.1` is `LAPSE`, never a pass. O79 is cited only as history. The closure *test* is too weak, though (M1) |
| **Q2** loop closure at current `main` | **Closed.** Loop closure is structural over records only. Whether the bytes on `main` were reviewed is the separate `RG-10`. The three-loop fixture is in `EG.RRG.4` |
| **Q3** P9 changes a MUST | **Closed by flow.** Candidates are pushed as `review/*` branches before any code PR. `RG-5` requires `owner_ack_ref` before the passing record merges, so the acknowledgement comes before the PR exists. What remains is review-enforced (R5: a code PR opened early) and disclosed |
| **U1** same-name job | **Partly hardened, still `UNCONFIRMED`.** Acknowledged only in O84, which is not merged (OD-B4). `RG-12` does not hold even for job names (M2), and other routes remain (U3) |
| NB1, NB2 re-run skew | **Closed** (one `MAIN_SHA` fetched at job time for the validator and the data) |
| NB3 imports under `-I` | **Closed** (single file plus `RG-11`). New install note: NB-3 |
| NB4 PR code under `pull_request_target` | **Closed** (no tests job; the push job runs only `main` code) |
| NB5 one-shot REV-14 | **Closed** by the sticky `RG-10`, but this regresses into M3 |
| NB6 shell parsing of names | **Closed** (`--print-fetch-ref` plus a bash regex re-check) |
| NB7 fetch bound | **Closed** (`timeout-minutes: 10`) |
| NB8 bad hand-written record | **Claimed closed, not closed.** The stated repair cannot work (M4) |
| NB9 stale titles and wording | **Closed** (new registry; titles match) |
| NB10 one code PR per deliverable | **Closed** (stated in `RG-9`) |

## Answers to the focus items

### 1. Does Plan B close exception C?

**What it does well.** It is honest that code cannot supply independence. It names the owner's two actions (a second reviewer, and branch protection with code-owner review). It gives dated slots B0 to B6, a checkpoint on 11-20, and a last-day-safe date of 12-04. It never turns a missed condition into a pass.

**What is code-enforceable.**
- The CODEOWNERS content (`tests/test_codeowners_review_gate.py`, run in the push job). This is detection after the merge only.
- The dated API read.

**What is an owner action.** Everything else: the account, the settings, and keeping those settings in place.

**Where it falls short.** The closure test does not prove the Section 11 MUST (M1). It accepts "a second human **or GitHub account**", with no test of who holds that account. Agents and the owner already share the authoring account, so a second account that an agent can reach gives no independence.

It never lists which paths are governed. On `main` today, the validators' own test files and their dependency pins have no CODEOWNERS line (`VERIFIED`). Its threshold also does not pin:
- `dismiss_stale_reviews: true` (true today, but nothing keeps it true);
- `enforce_admins: true`;
- the absence of ruleset bypass actors.

The relayed owner decisions are not yet in the plan, and rightly cannot be relied on until recorded: the second reviewer is an independent SecOps reviewer not involved in the packet, and the route is an independent security review followed by the owner's final approval. The next revision should turn them into `EG.RRG.1` criteria that wait on a ledger row.

**Dates.** They are feasible only if the owner onboards the second reviewer by about 11-06.

After `D.RRG.1`, every pull request in the repository needs that person's approval, because one approval is required and the code-owner option may be nested under it (`UNKNOWN`). That includes every evidence PR for the later loops. Slots B7 to B10 do not budget for that wait (NB-10).

**Lapse handling.** It is sound in direction: a proposed row at 11-20 or 12-04, and nothing automatic. But the proposed "unapproved" definition ends when `EG.RRG.1` evidence is recorded. O82 says the state lasts "until a valid independent review is completed", which is not the same event (NB-6).

### 2. U1 hardening and "no PR code runs in CI"

**What holds.**
- The trigger is `pull_request_target`, with one `MAIN_SHA`, `contents: read`, no secret, no cache, `persist-credentials: false`, actions pinned to SHAs, and only integers and SHAs from `github.event.*` inside `run:`.
- The fetch ref is validated twice, and the timeout is 10 minutes.
- Names are parsed with `-z` and `--no-renames`, symlinks (`120000`) and gitlinks (`160000`) are rejected, and YAML is loaded safely with size caps.
- I found no way for PR code to execute in the gate job. The claim "no PR code runs" is true for this workflow. `ci.yml` does run PR code, under `pull_request` with `contents: read`, which is outside this plan.

**Where it fails.**
- **`RG-12` does not enforce invariant 7.** A job named by an expression or a matrix value evades it (T1, M2).
- **Two bypass routes the plan does not address** (`UNCONFIRMED`):
  - Moving the PR's base to `main` after a green run on another base. `edited` is not in the types and there is no `branches:` filter (U2).
  - A workflow added by the PR that posts a commit status or check run named `plan-review-gate` through the API, with `statuses: write` or `checks: write`. `RG-12` looks only at job names (U3).
- **Source binding does not help today.** Every required check is bound to app 15368, which all Actions workflows share (`VERIFIED`). Rulesets that require a workflow are an organization feature, and the repository is user-owned. Layer 4 is probably unavailable, and the plan says so honestly.
- **The first-merge bootstrap is stated honestly** as review-enforced.
- **`plan-review-main-check` as a required check is wrong in either build.** If it is a separate push-only workflow, it never reports on PR heads and blocks every PR. If it is a job in the same file that is skipped on PRs, a skipped job counts as passing (`DOCUMENTED`, "About protected branches"), so the requirement does nothing. Section 10 says push runs are not required checks, which contradicts OD-B6 and `EG.RRG.5` (NB-4).
- **Underspecified details:**
  - How fetches authenticate on a private repository after `persist-credentials: false` (T3, NB-2).
  - Installing `pyyaml` where `-I` can see it (T4, NB-3).
  - Two-dot versus three-dot diff (T2, NB-1).

### 3. The record-first chain and the Q2 and Q3 fixes

**What holds.**
- **Force-push:** the next pass is forced to `full`, and the chain validates from its snapshots.
- **Abandon and reopen:** the count continues, because the chain is keyed on the deliverable.
- **Concurrent evidence PRs:** an add/add conflict, and `RG-8` requires "the next record".
- **Squash, rebase or merge commit:** `RG-10` compares bytes, so the merge method does not matter.
- **Deleting a gated path:** caught, because old names are in the trigger and the snapshot must match.
- **Owner-reason refs:** the plan honestly checks existence only (R6).
- **Loop closure** is structural, and the three-loop case is fine.

**Where it fails.**
- **New deadlock (M3).** `RG-10` runs in every gate run, against the records on `--main-sha`. When `main` holds bytes that no passing record covers, every PR goes red, including the evidence PRs that would add the repairing record. The repair the plan names cannot merge while the check is required. The plan's own fix-forward path (14.2 steps 2 and 4) creates exactly that state.
- **No repair for a bad hand-written record (M4).** "Start a new loop" cannot fix one. `RG-1` to `RG-7` run over the whole chain, and a new loop needs a passing record first.
- **The gated deliverable set is not stated in the plan (NB-7).** It is left to the contract, and the bootstrap text omits `D.RRG.5`.

### 4. Standard conformance and Governing Decisions

**What holds.**
- **Section 6:** met (registry, scopes, contiguity, all cited).
- **Section 11:** mutation tests are required for each rule.
- **Section 13.1:** the plan declares 4.0.0, which is `ACTIVE`.
- **Section 14:** the tier is A, with the Agent-Team profile correctly opted out.
- **Section 18:** the acknowledgement comes before the PR by flow.
- **Repository-wide procedure:** none is added. The plan is scoped to this plan's chain and defers to a 4.1.0 change.
- **Governing Decisions:** the plan edits no ledger, and it labels O84 and every owner position as `DOCUMENTED` or proposal only.

**Where it falls short.**
- **Section 9 minimum independence tier:** the plan states no minimum tier per high-risk Exit Gate (NB-5).
- **Proposed texts:**
  - The exception-A successor text, restated in Plan B Section 1, ends A2 when `D.RRG.5` merges with a green run. That is before the owner makes the check required and before the U1 live test. It ends the exception while the Section 11 MUST ("branch protection MUST require these checks") is still unmet (M5).
  - The "unapproved" definition is offered openly as a proposal, but its end condition and the reach of clause (a) need stating (NB-6).

### 5. Consistency, Exit Gates, rollback, preconditions

**What holds.**
- The sixteen sections broadly agree.
- Every Exit Gate names a command and a threshold.
- **Rollback order** (14.2) is correct: the exception row first if A2 has ended, then remove the required checks, then revert, then record. It handles `enforce_admins: true`.
- **Preconditions** are stated, not assumed:
  - O84 not merged (OD-B4);
  - typed `.github/` authorizations for the CODEOWNERS file, the workflow and the U1 test (OD-B5);
  - required checks as an owner action (OD-B6);
  - protection values re-read at `EG.RRG.1`.

**Where it falls short.**
- `EG.RRG.1` is not falsifiable for path coverage or independence (M1).
- `EG.RRG.5` requires a push-job check to be required (NB-4).
- `EG.RRG.3`'s ordering test relies on commit dates (NB-11).
- **Consistency gaps:**
  - Invariant 7 against `RG-12` (M2).
  - The Section 9 and 8.4 recovery claims against `RG-10` and `RG-1` (M3, M4).
  - Section 10 against OD-B6 (NB-4).
  - The bootstrap text omits `D.RRG.5` (NB-7).

### 6. Owner decisions versus planner defects

**Owner decisions** (not planner defects):
- OD-B1: designate the second reviewer.
- OD-B2: the settings route and its operational cost. The relayed decisions (independent SecOps reviewer; security review then owner final approval) need a ledger row before the plan can rely on them.
- OD-B3: the "unapproved" definition.
- OD-B4: merge O84. That also confirms this fresh count.
- OD-B5: typed authorizations.
- OD-B6: required checks.
- U1, U2 and U3 acknowledgement: security area, Tier A.
- Whether O84's words "before Plan B proceeds" let `D.RRG.1` and `D.RRG.2` go ahead before the `D.RRG.3` security review, as the plan reads it. This is a reading of an owner instruction about a security control. Under `AGENTS.md` Section 0 the owner should confirm it, not the planner.
- Whether the validators' test files and dependency pins count as "its validators" for exception C.

**Planner defects:** M1 (the wording of the test criteria), M2 to M5, and NB-1 to NB-13.

## Findings

| # | Sev | Finding | Evidence (label) | Required change | Material |
| --- | --- | --- | --- | --- | --- |
| M1 | High | **`EG.RRG.1` can pass while the Section 11 MUST (independent ownership review) is unmet.** (a) Section 1 and `D.RRG.1` accept "a second human or GitHub account that is not the account authoring the change", with no criterion or evidence about who holds or controls it. Agents and the owner author through one account, so a second account held by the author, or reachable by an agent, meets every threshold condition and gives no independence. (b) The governed paths are never listed. The threshold says "a listed code owner of the governed paths". On `main`, CODEOWNERS has no line for `tests/test_lint_plan_template.py`, `tests/test_lint_plan_integrity.py`, `tests/test_lint_pr_governance*.py` or `scripts/requirements-plan-tests.txt`, the mutation tests and pins of the standard's validators. It also has none for Plan B's own `scripts/lint-review-records.py`, its tests or `scripts/requirements-review-gate.txt`. Scenario: the owner adds the second account to the existing lines, and `EG.RRG.1` passes. A PR that deletes the fail-closed mutation tests from `tests/test_lint_plan_integrity.py` then merges with no code-owner review. (c) The threshold does not require `dismiss_stale_reviews: true` (an approval would survive later pushes), `enforce_admins: true`, or no ruleset bypass actor held by the authoring account. It reads only the classic protection endpoint, so a ruleset route is neither seen nor tested | `VERIFIED`: plan lines 42-47, 215, 674; `git show origin/main:.github/CODEOWNERS`; `gh api .../branches/main/protection`, `.../rulesets` and `.../rules/branches/main` (2026-10-19T15:11:35Z); standard Section 11 last paragraph. Bypass and stale-approval behaviour: `DOCUMENTED` (GitHub "About protected branches") | List the governed path set in the plan (or `D.RRG.2`), with an owner decision on tests and pins. Make the second account's eligibility an `EG.RRG.1` criterion: held by a person other than the authoring human, credentials never available to an agent session, and the owner's recorded attestation (no personal names in the repository). Add `dismiss_stale_reviews: true`, `enforce_admins: true` and "no bypass actor" to the threshold, and read `rules/branches/main` and the rulesets as well. Carry the relayed owner decisions as criteria waiting on a ledger row | Yes |
| M2 | Medium | **`RG-12` does not enforce invariant 7** ("a pull request that defines a same-named job fails the gate"). `RG-12` compares job ids and `name:` values as strings. GitHub evaluates expressions in `jobs.<job_id>.name`, including `matrix`. A PR-added job named `${{ format('plan-review-{0}', 'gate') }}`, or `${{ matrix.n }}` with `n: [plan-review-gate]`, produces a check named `plan-review-gate` and passes `RG-12`. The live U1 test in `EG.RRG.5` uses a literal name only, so it would not catch this | `VERIFIED` (T1, re-runnable: safe-load the two-job workflow and apply the static compare; result "NOTHING"); `DOCUMENTED` (GitHub "Contexts", availability row for `jobs.<job_id>.name`); plan lines 207, 449-457, 564 | Make `RG-12` fail a PR when any added or changed workflow has a job id, job `name:` or matrix value equal to a protected name, or any `${{` in a job `name:`. Or, simpler and stronger, fail any PR that touches a gated path and also adds or changes any `.github/workflows/**` file. Add both variants to the `EG.RRG.4` mutations, the `D.RRG.3` attacks and the live test | Yes |
| M3 | Medium | **`RG-10` in every gate run blocks its own repair.** `RG-10` is "evaluated on every push and in every gate run, so it stays red until a record covers the current bytes (repair: a new review loop)". In a gate run, records are read at `--main-sha`. An evidence PR that adds the repairing loop's records is judged against `main` without them, so it is red. Once the check is required it cannot merge, and with no paths filter every other PR in the repository is red too. How the state arises: the plan's own fix-forward path (14.2, "steps 2 and 4") merges a gated fix while the check is removed, then restores the check. Step trace: (1) a false reject; (2) the owner removes the check; (3) the validator fix merges with no passing record covering it; (4) the push run is red under `RG-10`; (5) the owner restores the check; (6) the repair loop's evidence PR runs the gate and is red, and the merge is blocked. Section 9's row ("New review loop of the current bytes") and the `EG.RRG.4` "main-bytes" fixture state a recovery that cannot happen | `VERIFIED`: plan lines 549-555 (`RG-10`), 538-545 (`RG-8`, `RG-9` chain at `--main-sha`), 626, 628, 698 (14.2) | Do not apply `RG-10` to evidence PRs, or evaluate it for an evidence PR against `main` plus the added record. Or limit `RG-10` in PR runs to code PRs that touch that deliverable, and keep the repository-wide signal in the push job. Make 14.2's fix-forward include the records loop before the check is restored. Add the step-6 fixture to `EG.RRG.4` | Yes |
| M4 | Medium | **A bad hand-written record cannot be repaired as the plan says.** Section 8.4 Bootstrap and the Section 9 row say "a bad record is corrected by starting a new loop". But `RG-9` requires the whole chain to pass `RG-1` to `RG-7`. `RG-1` lets loop N+1 start only after a `stop: passing` record in loop N, and `RG-7` and invariant 4 forbid editing or removing a merged record. Scenario: L1-01 for `D.RRG.2`, written by hand, has an unknown key. Every later run fails `RG-1` on L1-01, and L2-01 is rejected because loop 1 has no passing record. Running the validator before `D.RRG.5` detects this but leaves no permitted fix, so once required the chain (and, through `RG-10` in every run, the repository) is blocked for good | `VERIFIED`: plan lines 489-495, 530-532, 539-546, 566-571, 630; invariant 4 (line 200) | Define a repair that does not break immutability. For example, an append-only `void` or supersede record that `RG-1` honours, or a bootstrap rule that pre-gate records get validated before they merge (the validator run locally on each evidence PR before `D.RRG.4` exists, kept as evidence). Correct the Bootstrap text and the Section 9 row. Add a fixture | Yes |
| M5 | Medium | **The exception-A successor text that Plan B restates ends A2 before Section 11 is met.** Plan B Section 1 says the gate "ends A2 for the gated chain when `D.RRG.5` is merged with a green run on `main`", matching Plan A's proposed row. But the check becomes required only at B9, by an owner action after the merge, and U1 stays `UNCONFIRMED` until the live test. If that test fails, `D.RRG.5` reopens and the check may never be required. Merged as written, the row ends the exception while "branch protection MUST require these checks" (Section 11) is unmet for the gated chain, with no exception covering it. That overclaims compliance | `VERIFIED`: plan lines 74-76, 98-103, 468-476, 678; Plan A lines 59-78 on `plan-va-split`; standard Section 11 last paragraph | Tie A2's end for the gated chain to `EG.RRG.5` passing: the check required (dated read), the U1 live test recorded, and its required change made. Do not tie it to merge plus a green run. Fix the restatement in Plan B and flag the sibling text for the same change | Yes |
| U1 | `UNCONFIRMED` (security, Tier A) | A same-name job in a PR-added workflow may satisfy the required check. It is still undemonstrated, the owner's acknowledgement is in O84 (not merged), and M2 shows `RG-12` incomplete | `DOCUMENTED` (GitHub "About protected branches": duplicate job names give "ambiguous status check results"); live test needs owner authorization | Keep in Section 15 until the live test. The owner's acknowledgement binds only when O84 merges | No (needs owner acknowledgement) |
| U2 | `UNCONFIRMED` (security, Tier A) | **Retarget after a green run.** The gate triggers on `opened`, `synchronize`, `reopened` and `ready_for_review` with no `branches:` filter. A PR opened against a branch that already contains the gated change has no gated diff, so the gate is green on the head SHA (`RG-10` on `main` is unaffected). Changing the base to `main` fires only `edited`, which is not listed, so the green check on that head SHA stays. Required checks are judged on the head commit, so the PR merges without a record. `RG-10` turns red only after the merge, in a push run that is not a required check | `VERIFIED`: plan line 420 (types) and the absence of a branch filter. `DOCUMENTED`: `edited` is a separate activity type and the defaults are opened, synchronize and reopened (GitHub "Events that trigger workflows"). Not demonstrated: whether GitHub keeps the old check after a base change needs a live test | Add `branches: [main]` and the `edited` type. Make the validator fail when the base ref is not `main` (passed through `env`, never inline). Add the attack to `D.RRG.3` and `D.RRG.6`, and to the live test | No (needs owner acknowledgement) |
| U3 | `UNCONFIRMED` (security, Tier A) | **A status or check run posted through the API.** A workflow added by a same-repository PR can request `statuses: write` or `checks: write` and post `plan-review-gate`, success, through the REST API with `GITHUB_TOKEN`. The source is app 15368, the same as every required check here. `RG-12` inspects job names only. Invariant 7 ("can be produced only by the protected workflow file") is stated as an invariant, but no rule enforces it. `D.RRG.3` lists "a status posted by another workflow" as an attack, but neither the rule nor the live test covers it. Existing `pull_request` workflows that run PR code use `contents: read` (`ci.yml`, `pr-governance.yml`; `VERIFIED`), so that route looks closed | `VERIFIED`: plan lines 206-207, 454-457, 470-473; `checks[].app_id` 15368 from the protection read. Not demonstrated (needs a `.github/` push) | Use the fix in M2's second option (fail a gated-path PR that touches any workflow file). Restate invariant 7 as what is enforced and what is a residual risk. Cover the API route in the live test | No (needs owner acknowledgement) |

Non-material (none violates an Exit Gate or trust boundary as written; fix before build):

| # | Finding | Evidence | Suggested change |
| --- | --- | --- | --- |
| NB-1 | The diff form is not specified. A two-dot `--base`..`--head` diff marks an ungated PR that is behind `main` as touching a gated path (T2). This is a false reject that fails closed and is likely with `strict: false` | T2; plan lines 396-404, 539-541 | Specify the three-dot (merge-base) diff for the trigger set |
| NB-2 | The repository is private, so `git fetch` after `actions/checkout` with `persist-credentials: false` fails without credentials (T3). The plan's fetches of `origin main`, `refs/pull/<n>/head` and `review/*` do not say how they authenticate | T3; `gh api` (`private: true`); plan lines 406-434 | Do each fetch through `actions/checkout` steps, or with a token header scoped to one step, and keep the token read-only |
| NB-3 | `-I` implies `-s`, so a `pip --user` install of `pyyaml` cannot be seen (T4). Ubuntu runners' system Python also refuses global pip installs (PEP 668, `ASSUMED`) | T4; plan line 412 | Install into a venv or a `setup-python` interpreter, and run that interpreter with `-I` |
| NB-4 | `plan-review-main-check` is listed as a required check (8.3 layer 1, `EG.RRG.5`, OD-B6). A push-only check never reports on PR heads and blocks every PR. A job in the same file skipped on PRs counts as passing, so it does nothing. Section 10 says push runs are not required checks | GitHub "About protected branches" (`skipped` counts as success, `DOCUMENTED`); plan lines 450-451, 637, 678, 727 | Require only `plan-review-gate`, and keep the push job as a watched signal |
| NB-5 | Section 9 says "The plan states the minimum tier for each high-risk Exit Gate". The plan states none | Standard Section 9; plan Section 13 | State minimum tiers. For example, Tier 4 for `EG.RRG.1` (a human), and Tier 2 for `EG.RRG.3` and `EG.RRG.6` |
| NB-6 | The proposed "unapproved" definition ends when `EG.RRG.1` evidence is recorded. O82 says "until a valid independent review is completed", which is a different event. Clause (a) would stop maturity advances across the repository, because `Fast validations` runs these validators. Neither point is stated for the owner | O82 item (4); plan lines 78-88 | State both, and let the owner choose the end condition |
| NB-7 | Which deliverables are gated is not stated in the plan, only left to the contract. The Bootstrap text lists `D.RRG.2` to `D.RRG.4` as having hand-written records, but `D.RRG.5` (the workflow, which `RG-11` gates) also merges before the gate runs | Plan lines 54-58, 556-563, 566-567 | List the gated deliverables, and include `D.RRG.5` in Bootstrap |
| NB-8 | Each push of a `review/*` candidate that differs from `main` under `.github/` (`D.RRG.5`, at every pass), and the code PR itself, is an authorization event under `AGENTS.md` Section 12. The review route for the `D.RRG.1` CODEOWNERS PR (Tier A: full loop and security pass) is not stated | `AGENTS.md` Section 12; plan lines 97, 102, 726 | Map each authorization to each push and PR, and state the CODEOWNERS PR's review loop |
| NB-9 | `RG-12` safe-loads workflows. YAML 1.1 turns the key `on` into `True`, so trigger checks must not rely on a key named `"on"` | PyYAML behaviour | Note it in the contract |
| NB-10 | After `D.RRG.1` (one required approval), every PR in the repository needs the second reviewer, including each evidence PR of `D.RRG.4` to `D.RRG.6`. Slots B7 to B10 do not budget that wait | Plan lines 101-110, 618 | Budget it, or decide OD-B2 first |
| NB-11 | `EG.RRG.3` checks order by "the first `D.RRG.4` commit after the review merge". Commit dates can be set freely | Plan line 676 | Use ancestry (`git merge-base --is-ancestor <review merge> <first D.RRG.4 candidate>`) |
| NB-12 | PR-head tests no longer run in CI, which reverses the closed packet's P6 fix. It is disclosed as Low. A `pull_request` job such as `ci.yml`'s pytest line could run them as an untrusted signal | Plan lines 298, 439-441, 732 | Optional: add them as a non-gating signal |
| NB-13 | The fresh review count depends on O84 merging (Section 9). The plan does not say what happens if it does not | Plan line 19; PR #687 `OPEN` | State it |

## Attacks tried, with results

| Attack | Result |
| --- | --- |
| PR edits the validator or workflow to pass | The `main` copy runs under `pull_request_target`. Blocked |
| Planted module on the import path | `-I`, single file, `RG-11`. Blocked |
| Expression injection through `github.event.*` | Only integers and SHAs are allowed. Blocked |
| Hostile branch name in a record | Pattern validated by the validator and by bash. A name like `a..b` or `*.lock` fails `git fetch`, which fails closed |
| Newline, quote, symlink, gitlink, rename or case rename in PR paths | `-z`, `--no-renames`, the mode rule and fixed patterns. Blocked |
| PR job named `plan-review-gate` with a literal name | `RG-12` fails the gate. Whether the required check still resolves green is U1 |
| PR job named through an expression or a matrix value | **Passes `RG-12`** (M2, T1) |
| PR workflow posts a status or check run through the API | Not covered by `RG-12` (U3) |
| Retarget the base to `main` after a green run | Not covered (U2) |
| Existing workflows that run PR code post a status | `contents: read` only. No route found |
| Forged snapshot or candidate | Recomputed from the fetched branch when the record is added. Blocked |
| Forged passing review with invented sessions | Not tool-detectable. Disclosed (R1, R2) |
| Two evidence PRs for one pass | add/add conflict, plus `RG-8`. Blocked |
| Three loops on one deliverable | Structural closure. Passes as intended (Q2 closed) |
| Force-push, or abandon and reopen | Chain continues; the next pass is `full`. Blocked |
| Plan revised after the passing record | `packet.blob_sha` at `--main-sha`. Blocked |
| Squash, rebase or merge commit | `RG-10` compares bytes. Detected |
| Repair after unreviewed bytes reach `main` | **Repair evidence PR blocked** (M3) |
| Malformed hand-written record | **No repair path** (M4) |
| Stale PR branch behind a gated merge | False reject with a two-dot diff (NB-1, T2) |
| Second account held by the author, or by an agent | **`EG.RRG.1` passes** (M1) |
| Weaken validator mutation tests after `D.RRG.1` | **No code-owner review** (M1, CODEOWNERS gap) |
| End A2 at merge plus green, then the U1 test fails | **A2 has ended with the check not required** (M5) |
| Revert `D.RRG.5` once required | 14.2 order works with `enforce_admins: true` |
| `owner_reason_ref` to a row that does not bind | Accepted on existence. Disclosed (R6) |

## Not proven by this review

- Any GitHub server behaviour that needs a `.github/` push: whether duplicate required-check names resolve (U1), whether a check is kept after a base change (U2), whether a status posted through the API satisfies a required check (U3), and which SHA `pull_request_target` check runs attach to. These are `DOCUMENTED` or `ASSUMED`. Testing them needs the owner's typed authorization.
- Whether GitHub allows code-owner review with zero required approvals (OD-B2, `UNKNOWN`).
- The planner's model, so Tier 2 independence is not proven. Tier 1 holds.
- No separate Verifier session re-ran these checks. M2 has a re-runnable fixture (T1). M1 rests on `git show origin/main:.github/CODEOWNERS` plus the plan's text. M3 to M5 are step traces over cited plan lines that anyone can re-read at `9c2593c3`.
- Behaviour of code that does not exist yet.

## Count

This is pass 1 of 5 for Plan B, if O84 merges. It found:

- Material: 5 (M1 High; M2, M3, M4 and M5 Medium).
- `UNCONFIRMED`, security area: 3 open (U1 carried over; U2 and U3 new). Each needs the owner's acknowledgement before any PR for this packet opens (standard Sections 9.2 and 18).
- Non-material: 13 (NB-1 to NB-13).

The plan must not be marked `Specified`. M1 to M5 and the non-material findings are planner fixes. M1 also needs owner decisions on what counts as a validator and who may hold the second account. The next pass reviews the revised candidate under the same count.
