# Tier 2 Plan Review 9: Agent Contract Consolidation Plan 0.8.0

| Field | Value |
| --- | --- |
| Role | Tier 2 Plan Reviewer (independent, adversarial, read-only), fresh context |
| Reviewer model | Claude Opus 5.5 (`claude-opus-5-5`), self-reported; the drafter is Claude Sonnet 5.5, so independence tier 2 holds |
| Target | `docs/agent-contract-consolidation-plan.md` revision 0.8.0, PR #607 head `97529eb8`, base `origin/main` `b6aff91d` |
| Date (UTC) | 2026-10-12 |
| Verdict | **REQUEST CHANGES**: 0 blocking, 6 material (M1-M6), several low |
| Recorded by | Builder (condensed from the reviewer's report) |
| Review iteration | 9 of the Tier A cap of 11 |

## Material findings and builder responses (revision 0.8.1)

| ID | Finding | Response |
| --- | --- | --- |
| M1 | OD-9 "workflow code changed by that push": later pushes to the same branch still run the changed workflow with a secret and need no authorization; "workflow code" undefined; only push and pull-request events named | The clause is now a test: the branch differs from `origin/main` in any file under `.github/` or any file a workflow step runs (checked with `git diff --name-only origin/main...HEAD`, applies to every later push), or a triggered workflow uses a secret other than `GITHUB_TOKEN` or a write permission; any event an agent causes counts (label, comment, review, `workflow_run`) |
| M2 | "Writes to a shared system" undefined: every PR run writes check runs, caches and artifacts, so every push would need authorization (deadlock); D6 itself edits `ci.yml` | Clause replaced by the test above; check runs, caches and artifacts to the repository's own Actions are named as not counting; section 3.1 states that D6 and D7 pushes need the owner's authorization |
| M3 | OD-3 rule (5) for the owner pulls rule (1)'s full emergency regime onto every break-glass use | Owner's non-emergency use: record within 24 hours with the template fields; rule (1) applies in full only for an emergency mutation |
| M4 | Rule (3) "while an outage ... is open" too broad (standing risks) or too narrow (no record) | "Open risk" = an incident record without a closure entry, or a condition being responded to now; the open remediation register is excluded; the rule applies to writes touching an affected system |
| M5 | OD-11 not verifiable on a single account; O49 and other agent-added rows would become proposals | New rows must quote the owner's confirming message and date in "Decided by"; rows on `main` at the D7 merge keep their standing; CODEOWNERS stated to add nothing on a single account |
| M6 | D7 not threaded through sections 8.1, 8.6, 8.7, 14.2, 14.5, 3.1 | Added to each; also sections 4, 7.1, 7.2 |

## Low findings

Stale text (line "D6 immediately after D1", "OD-1 to OD-10", "reviews 1 to 7", the
CODEOWNERS residual, the older feature-branch residual) corrected. The interim control in the
new residual row is a convention that agents do not load: restated as an owner check plus a
builder convention, and the OD-9 test enters the contract at the D7 merge. EG6 now diffs
against the D7 base and lists intervening `AGENTS.md` commits. D6 check 4 requires every
wording-file hash. Evidence-manifest rows for the D7 reviews added. OD-9's form of owner
authorization (a bare "yes") predates 0.8.0 and is covered by the general owner-message
definition in the glossary (section 16); not changed here.

## Checks and limitations

Reviewer ran the plan linters and the adapter checker (all pass) and read workflow
triggers, secrets and permissions across the ten workflows, CODEOWNERS, ledger rows
O45-O49 and `AGENTS.md` section 0. No GitHub API reads (fork settings, branch protection
not checked live); D6 not built, so its mutations were not run.

## Re-review of revision 0.8.1 (iteration 10 of 11)

Reviewer: Claude Opus 5.5, same reviewer, resumed; target PR #607 head `4cdf40c2`. Verdict:
**REQUEST CHANGES** (0 blocking, 2 material, 3 low). M3, M5 and M6 closed; M1 closed for
bypasses but too broad; M4 had a gap.

| ID | Finding | Response in revision 0.8.2 |
| --- | --- | --- |
| R1 | OD-9 test (a) "any file a workflow step runs" makes nearly every code push need authorization (CI runs `scripts/*.py`, `tests/**` and service code); test (b) catches service workflows whose `packages: write` jobs are skipped on pull requests | (a) covers `.github/**`; (b) covers only a job that can run for the event, holds a secret other than `GITHUB_TOKEN` or a write permission, and runs a file the branch changed; jobs skipped for pull requests do not count |
| R2 | "No closure entry" marks 8 of 16 existing incident records open, silently stopping agent drills on the systems they touched | Closure entry = a completed `## Closeout` section with date and outcome; applies to records dated after the D7 merge; the D7 review lists earlier records lacking a closeout and the owner marks each open or closed |
| low | EG6 cited "0.8.0 commit"; OD-11 trusts a quoted message an agent could write; form of the owner's push authorization unstated | EG6 cites the approved revision; residual row added (convention until SC-1 signing); one owner message naming a branch and an expiry of at most 24 hours covers all pushes to it |

## Final re-review of revision 0.8.2 (iteration 11 of 11, the Tier A cap)

Reviewer: Claude Opus 5.5, same reviewer, resumed; target PR #607 head `5505386d`. Verdict:
**APPROVE** (bound to plan revision 0.8.2 at that head): 0 blocking, 0 material, 3 low.
R1 and R2 closed. Linters and the adapter checker pass; the 0.8.2 diff touches only the
OD-9 test, OD-3 rule (3), the D6/D7 push-authorization wording, the EG6 citation and one
OD-11 residual row. Attacks that held: a branch with no `.github/` diff runs the same
workflows as `main`, and no pull-request-runnable job holds a secret other than
`GITHUB_TOKEN` or a write scope (the secret-using workflows run only on `workflow_dispatch`
or `schedule` from the default branch); other triggers (label, comment, review,
`workflow_run`) are named; the closeout rule is clear and records dated before D7 block
nothing unless the owner names them.

Low findings carried into D7 (`lf-wording-2.md`), not changes to this plan:

1. The form of the push authorization (a message the owner typed in an interactive turn
   naming the branch and an expiry of at most 24 hours, covering all pushes to that
   branch until the expiry) appears in section 3.1 only; put it in the OD-9 contract text.
2. In OD-9, the sentence "are not a write to a shared system for this purpose" points at
   a phrase that 0.8.2 removed from the test; delete it in `lf-wording-2.md`.
3. The OD-11 residual's control (the owner reads each new row before merging) is a
   convention, not enforced.

Scope of the approval: the plan text only. It is not the owner's confirmation of OD-3,
OD-9 and OD-11, and it approves no D7 content. Limitations: no GitHub API reads; D6 and D7
not built, so the EG6 scenarios are not exercised.
