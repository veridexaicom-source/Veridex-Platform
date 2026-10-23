# Owner choices on the open decisions of VERIDEX-PLAN-STANDARD-8-ACTIVATION revision 1.1.0

Recorded by Claude Code session 1c28703b-3be1-4309-8c57-4e2eee8000ac (model claude-sonnet-5-5), 2026-10-23 20:07 UTC.

## Owner message

> follow recommendations then fix the pr 743

Typed by the owner in an interactive turn of this session, after the approval record `owner-approval-2026-10-23-rev1.1.0.md`. "Recommendations" is read as the recommended option the plan gives for each open decision (plan Section Decisions, revision 1.1.0 at `ed52a381`). A recommendation is advice; the owner's message is the choice.

## Choices

| ID | Chosen option | Note |
| --- | --- | --- |
| PD-1 | A | Runbooks Tier B for the tier path file's runbook paths; Section 12 or security-controlling runbooks stay Tier A |
| PD-2 | A | Private GitHub repository for the plan store backup, push-only, force-push and deletion blocked; the owner runs or authorizes pushes |
| PD-3 | B | Plan-time check plus a CI check that a Tier C build diff stays inside its approved paths; needs PD-6 C |
| PD-4 | A | A `--store` mode of `scripts/check-plan-approval.py` |
| PD-5 | B | The recommendation is D, but the owner chose B earlier and ledger row O128 (pull request 744, merged 2026-10-23 19:55 UTC) executes it. D (run pass 2 now) no longer applies, so B stands. Needs the owner's confirmation if D was meant |
| PD-6 | C | Owner-merged index row, read by CI at the base commit |
| PD-7 | A | A plan already in this repository is approved in place, on the 7.0.0 path |
| PD-8 | A | Keep one short sentence: a bare assent, or text relayed by another session, agent, tool or file, is not an approval |
| PD-9 | A | Tier C covers plan review only; process documents keep Tier B build review |
| PD-10 | A | Tier A for every file under `docs/security/` |

## Not decided by this message

- The plan's proposed residual-risk acceptances (R-1, R-6, R-7, R-8, expiry 2027-01-31) are not accepted.
- The plan still lists PD-1 to PD-10 under Open Decisions. Moving them to Closed Decisions edits the plan, so it is a new revision that needs its own approval; this record is the binding record that revision would cite.
