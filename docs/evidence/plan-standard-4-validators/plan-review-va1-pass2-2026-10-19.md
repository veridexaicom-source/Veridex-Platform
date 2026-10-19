# Tier 2 plan review, pass 2: VERIDEX-PLAN-STANDARD-4-VALIDATORS (VA-1)

| Field | Value |
| --- | --- |
| Reviewed | PR #679, head `f710c352fd092c665cb8ccc66fcedc0b8f75c580`, plan revision 2.1 (`DRAFT`) |
| Base | `origin/main` at `42070026` |
| Role | Tier 2 Plan Reviewer (adversarial), Full Context Review, pass 2 of 5 (default cap, standard Section 9) |
| Reviewer | Claude Code session, model Sonnet 5.5. This is the same session that ran pass 1, so it is **Tier 1 independence at best** for the loop. Pass 2 should not be the final pass; the final pass needs a fresh reviewer (standard Section 9.1) |
| Planner | A separate subagent session produced revisions 2 and 2.1 |
| Verdict | **CHANGES REQUESTED.** Pass 1 findings F1 to F13 are closed or accepted. Six new material findings, all caused by the OO-5 redesign or left open by it |

## Pass 1 closure check

| Finding | Result |
| --- | --- |
| F1 stale premise | Closed. O79 cited; plan re-based on 4.0.0; registry present and consistent (14 entries, no duplicates, every cited ID registered, none unused: `VERIFIED` by script) |
| F1b status conflict | Still open, now owner-in-progress (OO-1). Not a planner item |
| F2 CODEOWNERS | Closed in plan by D.VA.5. See G6 on whether it is enforceable |
| F3 trusted fields | Closed for `fix_paths` (git-derived). New problem with where records live: G1 |
| F4 base cases | Closed. Defined for PR, push, new registry, rename |
| F5 `--no-base` | Closed, but see G5 (silent default) |
| F6 INT-2 | Closed (restated as one-time check) |
| F7 rule gaps | Closed, but see G3 (cap bypass) |
| F8 to F13 | Closed. One cosmetic miss: Section 16 shows plan revision `2`, not `2.1` |

Linters rerun on the pushed SHA from a worktree: `lint-plan-template --require-canonical` pass, `lint-plan-integrity` pass (vacuous, as the plan states), `check-agent-contract` pass, `check-build-phase-adapters` pass.

## New findings

| # | Sev | Finding | Evidence (label) | Required change |
| --- | --- | --- | --- | --- |
| G1 | High, material | Under OO-5 the only pre-merge record is a `review-records` block in the PR description. Nothing makes it append-only: the author can delete or rewrite earlier passes (a material finding, a cost, a failed pass) before the last edit, and `REV-1` still passes because it only sees the final text. `REV-11` (immutability) compares against a base, but a description has no base. Existing CI does not rerun on a description edit: `pull_request.types` is `[opened, synchronize, reopened, ready_for_review]`, no `edited`, so a stale green result can stand. In this repo one account authors and merges, so "written by the reviewer, not the Builder" is not enforced by anything | `VERIFIED`: `.github/workflows/ci.yml` lines 4 to 5; plan 8.2, 8.4 REV-1, REV-11; AGENTS/O79 single-account context | Make each pass an immutable record before it counts. Suggested design, consistent with Section 18: each pass lands as its own docs-only evidence PR merged to `main` **before** the code PR merges, naming the code PR head by `code_pr` and `candidate_sha`. `REV-11` then protects real history, and the code PR gate reads records from the base tree. This removes the description from the trust path. If the description stays, add `edited` to the trigger and bind the block to GitHub's edit history, and say it is review-enforced only |
| G2 | High, material | Opt-in by presence. A code PR with no `review-records` block is not checked at all (OO-6 admits this), so the gate fails open: leaving the block out is the easiest bypass. This contradicts Invariant 4 and Section 3.3 ("a check that cannot run fails"). OO-2 defines the exception as ended when D.VA.7 is merged green, yet the review-loop rules would still be skippable then | `VERIFIED` by reading plan 8.2 last paragraph, Section 15 OO-6 | Make D.VA.7 require a record for any PR whose diff touches a path in the contract's governed list or a deliverable path of an approved plan. Absent record on such a PR fails. Do not leave this as an owner item that can slip past the exception end |
| G3 | High, material | `REV-5` lets a loop continue past the cap whenever the previous pass is marked `stop: BLOCKED_REVIEW_CAP`. Standard Sections 9 and 18 allow continuation only with an owner-approved split, redesign, or higher cap. Anyone can write the stop value and carry on, with no `owner_reason_ref` | `VERIFIED` plan 8.4 REV-5 vs standard Section 18 | After `BLOCKED_REVIEW_CAP` or `BLOCKED_BUDGET` the next pass requires an `owner_reason_ref` that resolves to a ledger row or ADR, and the count continues |
| G4 | Medium, material | Standard Section 9.1 says a Delta Review is not allowed when a fix changes a Tier A path. Under this plan that rule is checked only when a `loop_charter` exists; without one `REV-2` uses an empty path list. Section 9.1 is not Agent-Team-specific, and this plan itself opts out, so the loops that review these validators get no Tier A path check at all | `VERIFIED` plan 8.2, REV-2; standard 9.1 | Give `REV-2` a built-in default path list (the `AGENTS.md` Section 14 security-controlling paths, via the contract) used when no charter exists; the charter can add to it, not remove |
| G5 | Medium, material | Section 8.3: with `--base` absent the script uses the merge-base of `origin/main` and `HEAD`. On a push to `main`, or any run at `main`, that merge-base is `HEAD`, so the diff is empty and every append-only check passes vacuously. A CI step that forgets `--base` is a silent pass, which Invariant 4 forbids | `VERIFIED` by reading 8.3 (merge-base of a commit with an ancestor of itself is itself) | Make `--base` mandatory in every mode. Developers pass `--base origin/main` explicitly. A base equal to head with changed registry or record files in scope is an error |
| G6 | Medium, material | `D.VA.5` and Section 8.1/11 present CODEOWNERS entries as giving independent code-owner review. O79 says approvals required are 0 under the O47 exception (expiry builder-proposed 2026-12-11), and the plan itself lists branch protection as `UNKNOWN`. EG.VA.5 proves the file parses and has lines, not that review is enforced. Invariant 7 is satisfied cosmetically | `VERIFIED`: O79 text; plan Section 2, 15 | State plainly that D.VA.5 gives ownership metadata, and independent review only once branch protection requires it. Add that read of branch protection as an EG.VA.5 input, not a residual risk |
| G7 | Medium | Records are not bound to the deliverable. `REV-3` checks `candidate_sha` equals the head of `code_pr`, but nothing says that PR is the one that ships the deliverable. A passing record for any unrelated PR satisfies the validator. No field names the deliverable or plan phase it covers | `VERIFIED` plan 8.2 schema, REV-3 | Add `deliverable: D.VA.n` (registry-checked) and require the code PR diff to touch that deliverable's registered paths; record the merged commit in the evidence record |
| G8 | Medium | D.VA.7 will pass untrusted PR text (the description) into CI. The plan covers git object names but not the description: a workflow that interpolates `${{ github.event.pull_request.body }}` into a `run:` step is a script-injection hole. D.VA.6 does not list it as an attack | `DOCUMENTED` (GitHub Actions security hardening guidance); plan Section 11 | Require the body to reach the script only through an environment variable or a file written by the action, never by expression interpolation into shell. Add the attack to D.VA.6 and a grep assertion to EG.VA.7 |
| G9 | Low to medium | `REV-6` and `REV-10` require a Verifier session. `AGENTS.md` has no Verifier role and this plan opts out of Agent-Team (the same issue as pass 1 F10, now in the record schema). The 64 KiB cap on one record is fine, but a whole-loop PR-description block (up to 11 passes) approaches GitHub's 65,536-character description limit | Plan 8.2, 8.4 | Name the `AGENTS.md` role that makes the demonstration attempt in non-Agent-Team loops (a Reviewer in a separate session). Size the block cap to the limit or drop the description path (see G1) |
| G10 | Low | Section 16 shows plan revision `2`; the plan is `2.1`. R6 to R9 are listed out of order | Plan Section 16, 8.4 | Fix |

## Attacks tried

| Attack | Result |
| --- | --- |
| Rewrite an earlier pass in the PR description before the last edit | Not blocked: G1 |
| Edit the description after CI is green | Not rerun: `edited` missing from the trigger: G1 |
| Omit the `review-records` block | Passes silently: G2 |
| Write `stop: BLOCKED_REVIEW_CAP` and continue | Allowed without owner reason: G3 |
| Run a Delta Review over validator code in a packet with no charter | Allowed: G4 |
| Run validators at `main` with no `--base` | Vacuous pass: G5 |
| Claim code-owner review where approvals are 0 | Claim unsupported: G6 |
| Point a passing record at an unrelated PR head | Accepted: G7 |
| Inject through the PR description into a workflow step | Not covered: G8 |
| Registry rename, move, removal, new-registry masquerade | Blocked by 8.4 base rules (accepted as written) |
| Self-reference of a record to its own commit | Removed by the redesign (accepted) |
| Rev 1 findings regression (stale premise, CODEOWNERS, hidden scope via declared paths) | Not regressed |

## Not proven

- No Verifier reproduced these; each is a trace from the cited text and files.
- Same-session reviewer: independence is Tier 1 at best.
- Behaviour of code that does not exist yet.

## Count

Pass 2 of 5. Findings G1 to G4 are the likely oscillation risks: the planner should fix G1 and G2 together (they are one design decision), then request pass 3 on the new exact SHA. Pass 3 or the final pass should be run by a fresh reviewer.
