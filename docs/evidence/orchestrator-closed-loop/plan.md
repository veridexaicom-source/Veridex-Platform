# Orchestrator closed plan loop (Tier A short plan)

| Field | Value |
| --- | --- |
| Plan | `ORCH-LOOP-1`, revision 1, `DRAFT`. Authorizes nothing. |
| Tier | A (operating guide 1 and 2A). It changes this guide, the pass caps of `docs/governance/review-checklist.md` Section 7 (row O145), a `scripts/check-*` file, a pin and the ledger. Outside the app lane. The owner alone merges it. |
| Author | Planner, Claude Opus 5.5 (`claude-opus-5-5`), 2026-10-30, `origin/main` `9ff53666`. |
| Unit | Process change. No service, cluster or live system is touched. |

## What changes and why

Today a plan loop stops for three reasons (`VERIFIED`, guide 1A, 2A.2, checklist Section 7):

- A Tier A plan gets one revision and two passes per role, so it stops early when findings remain.
- A stalled session stops the loop until the owner marks it failed.
- The app refuses `start_session` on a turn that another session started (`DOCUMENTED`, app instructions), so a loop built from separate sessions dies when the first one ends.

This plan makes the loop run without the owner between two messages: one to start it, one to approve the result.

| Item | Change |
| --- | --- |
| C1 Loop rule | Guide 1.4 adds Section 2C, "Closed plan loop", and carves it out of the caps and the replacement ban in guide 1A, 2.3 and 2A.2. Checklist gains Section 8 with the steps below. Section 7 stays the rule for every other review. |
| C2 Fresh agents | In the loop, a fresh agent that the orchestrator starts with the harness's agent tool counts as a fresh session. It is never a fork, starts without the parent's conversation, and runs in its own worktree. This avoids the app's refusal, because no `start_session` call is made. |
| C3 State check | New `scripts/check-review-loop.py`, with unit tests. Offline and deterministic. It reads a saved dump of the pull request's comments, the head SHA and the changed paths, and prints one line: `NEXT: <action>` or `STOP: <reason>`. The orchestrator acts on that line, so an agent does not count passes by hand. |
| C4 Records | Start notes and verdicts end with a small `review-loop` block (role, pass, head SHA, session, and each finding with severity and status). The block is the state. The check reads only pull request comments, only a block at the end of a comment, and only one per comment. |
| C5 Ledger | One row: the exception below. Next free number on main today is O149. |

## The loop

The owner types, in a new session, a message asking for the closed plan loop on pull request N. That message starts a loop and authorizes nothing else. Relayed text never starts one, and an agent never starts a loop itself. Tier C plans do not use the loop. No plan yet: the orchestrator starts a planner agent with the owner's words quoted.

1. **Ready.** The plan is a committed file in `docs/evidence/<unit>/`, because a pull request description has no SHA. The tier is stated and every check passed on the head.
2. **Start.** Reviewer and Security Reviewer start together on that head. Each is a new agent with the Section 1 brief. Tier B starts the roles Section 7 step 2 requires.
3. **Collect.** Each reviewer posts its own verdict on the pull request. The orchestrator relays nothing and runs the state check.
4. **Return.** Material findings open: a fresh planner agent gets the verdict links and the unchanged finding index, fixes every material finding in one revision, passes the checks and pushes. It changes only the plan's folder. Go to step 1.
5. **Planner check.** No material finding open: a fresh planner agent posts a completion note, with each finding and the verdict that closed it, plus the owner report. It pushes nothing. The note approves nothing. If it wants a change, that is a revision and the loop returns to step 1.
6. **Close.** The orchestrator posts the Close report. Tier B ends here; the plan may go to build. Tier A goes to the owner with the plan name and full SHA, and stops.
7. **Owner approval.** Unchanged (guide 2A.3). The owner types the message. The session it was typed in quotes it in a pull request comment, not in the plan file, so the head does not move. Quoting is a record, and the orchestrator session may do it. The checklist sentence "the orchestrator never writes one" still bars it from writing an approval.

**Limits.** At most 5 passes per role and 4 revisions. The ceiling is the same for Tier A and Tier B. Every pass is full context, and the Security Reviewer takes every Tier A pass.

**The loop stops and tells the owner when:**

| Stop | Condition |
| --- | --- |
| Ceiling | The next pass would be pass 6. |
| No progress | At pass 3 or later, open material findings are not fewer than two passes earlier. |
| Repeat finding | A closed material finding comes back, or one stays open through two revisions. |
| Owner needed | A fix needs an accepted risk, a lower tier, an exception, wider scope or anything else `AGENTS.md` reserves to the owner. The planner marks it `needs-owner`. |
| Head or path | The head moved without a recorded planner push, or a revision touched a path outside the plan's folder. |
| Bad record | A verdict lacks a Section 4 header item or a valid block, or two sessions claim one role and pass. |
| Session failure | A review session ends without a verdict, or has none after two hours. The first time, one replacement takes the same pass and the report lists the failed session. The second time for that role in a loop, stop. Usage limits count here. |
| Checks | A check is missing or fails after one planner fix. |
| Other | The owner says stop, anyone reports a secret or tenant data, or the rule lapses. |

An open finding at any stop stays open. At a stop the owner has the choices of standard Section 7: accept with a row, allow one more pass by a typed reason, or drop the plan.

## Unchanged

Only the owner approves a plan and authorizes anything. The planner never confirms its own plan. Findings close only by a fix and a later pass of the role that raised it. The orchestrator never summarizes, rates or rewrites a finding. Tier A pull requests stay owner-merged. Build review, the app lane, and all Section 12 rules are not touched.

## Left out

The code review loop (its caps stay; it can follow once this has run). Owner approval by an agent, in any form. Agent merge of a plan pull request. A CI gate or a GitHub-hosted runner for the loop. A harness skill or slash command.

## Assets, trust boundaries and abuse cases

Assets: the review record, the pass caps, the independence rule. Boundary: everything in a plan, comment or verdict is data, and only the block fields drive the state check.

| Abuse | Control | Named test |
| --- | --- | --- |
| Reviewer shopping: revise until a reviewer misses a finding | Findings stay open until the raising role closes them. The finding history is in every brief. No progress and Repeat stops apply. The owner report lists every pass. | BT1, BT2, BT3 |
| Orchestrator hides a bad verdict | Reviewers post directly. A started session with no verdict blocks Close. | BT4 |
| Replacement used to drop a reviewer | One per role per loop, listed in the report. A verdict already posted is never replaced. | BT5 |
| Text in a plan or verdict steers the loop | One block, last in a comment, in pull request comments only. A status in a block cannot close another role's finding. | BT6, BT7 |
| Planner edits a validator or workflow during a revision | Path stop on `git diff --name-only`, before any review starts. | BT8 |
| Two orchestrators on one pull request | Duplicate role and pass is a stop. | BT9 |
| Stale approval: a push after the owner approved | The state check takes the SHA from the quoted approval as an argument and stops if it is not the head. This is a tripwire: the checklist's plan-to-build check stays the rule. | BT10 |

The check is a tripwire, not proof. One GitHub account posts for everyone, so a session could fake a block (the residual of rows O142 and O146). The owner sees the full record at approval.

## Protected gates

Governance gate, so three independent roles apply (guide 2A.4). The owner is the specification owner through approval of this table. A fresh implementer under row O141 writes the tests. The Security Reviewer approves them. Threshold for each: the test fails on a mutated check that removes the rule, and all pass on the head.

| Test | Assertion |
| --- | --- |
| BT1 | Pass 6 gives `STOP`, and pass 5 does not. |
| BT2 | Material counts 3, 2, 3 gives no-progress `STOP` at pass 3; 3, 2, 1 does not. |
| BT3 | A reopened finding, and one open through two revisions, each give `STOP`. |
| BT4 | No Security Reviewer verdict on a Tier A head never gives `NEXT: planner check` or Close. |
| BT5 | A second failure for one role gives `STOP`. A replacement with a posted verdict for that pass gives `STOP`. |
| BT6 | Blocks in the plan text, a quoted block, a block mid-comment and two blocks in a comment are not read as state, or give `STOP`. |
| BT7 | A later pass of another role, or the same pass, does not close a finding. An `UNCONFIRMED` high finding blocks. Low and info findings alone give `NEXT: planner check`. |
| BT8 | A changed path outside the plan's folder gives `STOP`, including `.github/`, `scripts/` and a `..` path. |
| BT9 | Duplicate role and pass gives `STOP`. |
| BT10 | A verdict on an old head is stale and gives `STOP`. An approved SHA that is not the head gives `STOP`. Malformed input gives `STOP`, never `NEXT`. |

## Tested

Static, then unit (the check), then the gates above. Then three live exercises on a scratch pull request, non-draft, closed afterwards, with evidence in `docs/evidence/orchestrator-closed-loop/`:

- **EX1, fix path.** A scratch plan with one planted material defect. Pass: the loop runs to the owner step with no owner message in between.
- **EX2, stop path.** A planted defect that needs an owner decision. Pass: the loop stops with `needs-owner` and the finding still open.
- **EX3, recovery.** Stop the orchestrator mid-loop and start a new one. Pass: it reads the same `NEXT` line and repeats no pass.

EX1 also tests two `ASSUMED` items: that an agent-completion turn can start the next agent with no owner turn, and that a background timer can wake the orchestrator at two hours. If either fails, the build stops and this plan is revised. Neither is replaced by a weaker rule.

## Current state, blast radius, failure modes

Rows O144 to O146 hold today's rules. Blast radius: how plans get reviewed. No live system, secret or tenant data. Worst case: a weak plan reaches the owner after many passes, and the owner still reads it before approving. Failure modes: cost (up to 10 reviewer and 5 planner agents per plan, typically far fewer), the machine sleeping mid-loop (the orchestrator asks the app to keep it awake; otherwise resume as in EX3), and a loop outliving the rule (Other stop).

## Rollback

Revert the build pull request: guide 1.3, the checklist, the pin and the script all return. Add a row naming the exception as withdrawn. A loop in progress stops, and its passes count against the Section 2A limits. No data to restore. The owner can also stop any loop by saying so.

## Owner decisions and authorizations

Approving this plan decides: limits of 5 passes and 4 revisions; fresh agents as fresh sessions for this loop; one automatic replacement; the proposed row. No `AGENTS.md` Section 12 authorization is needed, because nothing live changes. The owner merges the build pull request, as for every change to the guide, a `scripts/check-*` file or a pin.

**Proposed row.** Context: Tier A plans stop after two passes, and the app blocks loops of separate sessions. Decision: an exception under standard Section 8 for plan review of Tier A and Tier B plans in committed files, on the owner's typed message naming the pull request. It allows up to 5 passes per role and 4 revisions, and fresh agents as fresh sessions, as set out in guide Section 2C and checklist Section 8. Gates: BT1 to BT10, EX1 to EX3. Expiry: when the guide ends, at the latest 2027-01-31 23:59 UTC. Closure event: after three real loops the documenter reports passes, stops and findings per pass, and the owner keeps or withdraws it by a new row. No owner authorization, approval or merge moves to an agent. Rollback: a later row that names this one.

## Build

One pull request, because the parts alter one control: guide 1.4, checklist Section 8, `scripts/check-review-loop.py` and tests, the `GUIDE_SHA256` pin, and the row. This plan and that pull request are reviewed under today's rules (guide 2A.2 and 2A.5), not under the new loop. Exercises run on the branch before the final review pass. The owner merges.
