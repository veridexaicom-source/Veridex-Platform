# Owner decision PD-11: no plan-store backup for now; D.PS8.8 removed

Recorded by Claude Code session 1c28703b-3be1-4309-8c57-4e2eee8000ac (model claude-sonnet-5-5), 2026-10-24 12:05 UTC.

## Owner messages

> do not install back up as yet remove from deliverables

Typed by the owner in an interactive turn of this session, in reply to the status of the build in which D.PS8.8 (the plan-store backup and restore drill) was the next deliverable needing the owner's setup.

The agent then asked how to handle the conflict that standard 8.0.0 Section 11 and the store check (EG.PS8.6) count a plan-store approval only once its commit is in the backup. The owner chose, in an interactive answer in the same session:

> Drop backup rule too (Recommended): Drop D.PS8.8 and the backup requirement for now. Store approvals count without a backup, recorded as an owner-accepted risk. Needs plan 3.0.0, a new exception row, your approval, and edits to the standard text and the store check.

## Decision

| ID | Question | Chosen option | Note |
| --- | --- | --- | --- |
| PD-11 | Is the plan store backed up in this activation? | No. D.PS8.8 and EG.PS8.8 are removed from the plan. The backup requirement is dropped for now: a store approval counts without a backup. | Supersedes PD-2 A (a private GitHub backup, push-only). PD-2 stays closed with its original record; PD-11 names it. The loss of the store without a backup is an owner-accepted residual risk with an expiry the plan names. Reversal: a later decision sets up the backup and restores the rule. |

## Not decided by these messages

- Plan revision 3.0.0 that carries this change needs its own review exception, owner approval and merge; nothing is approved by this record.
- The wording of the standard, the store check and the documents is changed by the build after that approval.
