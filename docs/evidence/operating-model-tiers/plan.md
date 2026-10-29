# Short plan: one operating model for every tier

**Status:** draft, not reviewed, not approved · **Created:** 2026-10-29 · **Tier:** A (changes the pinned operating guide, the review checklist and the roles in `AGENTS.md` Agent Roles) · **Form:** short plan under `docs/operating-guide.md` Section 2A.1

## 1. What changes and why

Today the guide describes tiers by review caps. It does not say what each function needs at each tier, so
planners over-write, coders re-derive intent, and documenters write after the fact. This plan sets, per tier,
what the planner, coder, documenter, orchestrator and reviewer each produce and receive, so every artifact is
written once, by the function that has the facts, and read by the next function without re-deriving it.

Principles: size the work to the tier; write each fact once and link to it; a function hands the next one a
checkable artifact, never a summary; review attacks the plan early, where defects are cheapest.

## 2. Per-function needs (the difference that matters)

| Function | Plan work needs | Code work needs |
|---|---|---|
| Planner | Scope, tier, failure modes, rollback, owning layer, named tests that can fail. Its output is a **work order**: the coder starts from it without asking anything. | Does not touch code. Updates the plan only when review shows the plan was wrong. |
| Coder | Reads the work order. Writes no plan content. | Acceptance checks named in the work order, the file scope, what is out of scope, which protected gates it must not edit. Runs the CI validators locally before asking for review. Fixes each finding once. |
| Documenter | Records the plan's tier, decisions and owner quotes at the time they happen. | Writes the evidence from test output and dated live output, never from memory. Fills a maturity cell only with evidence. |
| Orchestrator | Sets the tier first, starts plan reviewers together on one commit, freezes pushes while they run. | Same for code: one head commit, reviewers together, index of findings to the coder unchanged. |
| Reviewer | Attacks the plan (missing failure modes, untestable gates, unsafe rollback, wrong layer, wrong tier) and reports each attack. | Traces plan to code to tests, reads CI on the head SHA, recomputes pins, attacks security paths (Security Reviewer). |

## 3. What each tier requires

| | Tier C | Tier B | Tier A | App lane (A) |
|---|---|---|---|---|
| Plan | 3 lines in the PR description | At most one page in the PR or `docs/evidence/<unit>/plan.md` | At most two pages, file in `docs/evidence/<unit>/plan.md`, plus assets, abuse cases, named bypass tests | None; PR description holds the Section 2B.3 items |
| Plan review | None | Confirmed in the code review | Reviewer and Security Reviewer, two passes each at most | None |
| Owner approval | Only for owner-reserved decisions | Same | Typed approval naming the plan SHA | None for authoring and merging |
| Code review | One pass | One pass, plus security if relevant | Reviewer and Security Reviewer, up to three passes each | Two passes each |
| Documenter output | PR description | PR description, plus evidence file when a unit closes | Evidence file, verdict index, maturity row | PR description, deploy note |
| Merge | Agent, under Agent Merges | Agent, under Agent Merges | Owner | Agent under 2B.7; owner for deploy |

Caps are those of the guide; this plan does not change them.

## 4. Documentation rules (one record, written once)

1. The PR description is the source. The evidence file links to it and adds only test results, dated live
   output and the verdict index.
2. Rules are linked, never restated.
3. The tier, the head SHA and the reviewer session IDs appear in one header block.
4. A document that controls agent behaviour (`AGENTS.md`, `docs/operating-guide.md`, `docs/build-workflow.md`,
   `docs/governance/review-checklist.md`, skills, `agent-lessons/`) is tiered by what it controls, not by being a
   document. Proposed table for guide Section 1: ordinary docs C; evidence files and plans B (A when they claim
   Reconciled, Running or Verified); agent-instruction and review-procedure documents B with a security review,
   A when they touch the listed `AGENTS.md` sections or any pin; ledger rows A.

## 5. Efficiency and effectiveness measures

- **Fast path for non-behavioural edits** (comments, typos) in files that are Tier A only by path: use the
  standard Section 10 rebuttal, which yields Tier B with a security review, never C. The reviewer must show
  the change is non-behavioural by diff.
- **Diff size:** a code PR too large for one reviewer session is split, or the verdict lists what was not read.
- **Dead reviewer session:** if a started session posts no verdict after an owner-set time, the owner decides
  whether it counts as a used pass (the guide today counts it).
- **Measure:** each closure records tier, passes used, findings by severity and escaped defects found later.
  The owner reviews these before the guide expires (2027-01-31).

## 6. Not in this plan

Pass caps, the protected-gate roles, the app-lane path list, and any change to a script or check. The
guide pin in `scripts/check-build-phase-adapters.py` moves in the same change, which only the owner merges.

## 7. Testing and bypass attempts

Static: `python -I scripts/check-build-phase-adapters.py` passes with the new guide hash; links resolve.
Named bypass tests, each run by the Security Reviewer against the draft text:
- split one control change over two small PRs to get Tier B (the "together" rule must catch it);
- label a review-procedure document as plain documentation to get Tier C;
- claim a code change is comment-only to use the fast path (the diff proof must fail it);
- an orchestrator that merges its own coder's PR (the merge rule must refuse it).

## 8. Rollback

Revert the pull request; the pin returns with it. No live system is touched, so no recovery test applies.

## 9. Owner decisions and authorizations

Decided by the owner in chat on 2026-10-29: (a) the orchestrator may merge, as guide Section 1A now states
(never a Tier A pull request outside the app lane, a deploy pull request, or its own code). For (b) the
document tier table, (c) the fast path and (d) the two-hour stalled-reviewer rule, the owner said to use best
practice; they are drafted in the guide and are the planner's choices, open to the owner's change. One binding
ledger row (rule change) covers (a) to (d); none is drafted yet, and `AGENTS.md` Agent Roles is not yet edited. No Section 12 authorization is
needed.

Protected gates touched: none by assertion; the pin check is the only gate.
