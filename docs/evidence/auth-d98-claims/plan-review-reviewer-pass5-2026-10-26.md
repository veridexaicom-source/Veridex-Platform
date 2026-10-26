# Plan review, Reviewer, pass 5 (owner-allowed): AUTH-D98 revision 5, narrowed (PR 757)

| Field | Value |
| --- | --- |
| Role | Reviewer (lean guide 2A.2), the same fresh subagent, resumed; did not read the security records |
| Pass | 5, on the owner's typed decision and reason (PR 757 comment, 2026-10-26 06:13 UTC, option A2) |
| Head reviewed | `347ecf93a7af6e8e9876b1f3e5e426934b450842` (confirmed by the reviewer) |
| Tier | A |
| Security-relevant | Yes |
| Model | `claude-opus-5-5` (self-reported) |
| Date | 2026-10-26 |
| Verdict | **CHANGE_REQUEST**: scope consistent and every earlier finding accounted for; two medium findings |

Recorded by the planner from the reviewer's report; wording condensed, IDs, severities and scenarios unchanged.

## The reviewer's checks

- Scope consistency: consistent, apart from PR32 and PR34.
- Kept findings: really fixed, except PR32, which partly reopens PS2 and PR6.
- Moved findings: every one of PR1 to PR31 is listed once and belongs where it moved.
- OD-6 is honest about the effect but its mitigation cannot be done (PR33); OD-7 is honest but incomplete (PR34).
- The D6 lag is met with no headroom (PR35).
- Length: about 1,570 words plus a 366-word annex, acceptable; PR18 closed.

## New findings

| ID | Severity | Location | Failure scenario | Suggested fix |
| --- | --- | --- | --- | --- |
| PR32 | medium | C6, C7 | Revision 5 dropped "D98 roles only from system-tenant rows matched by ID". Roles are tenant-scoped and nothing seeds `department-admin` (`VERIFIED`). A tenant admin creates a tenant role `department-admin` before deploy (allowed today); after deploy the token carries it by name, and it carries authority (orphaned owners, decision 12). | Restore the system-tenant-by-ID rule with a seeded row; a migration step that finds and renames or blocks existing reserved-name tenant roles; test `preexisting_reserved_name_role`. |
| PR33 | medium | OD-6 | The re-check step needs the list of access changes after the restore point, but those rows and their audit are in `auth` and lost by the PITR; WORM holds only checkpoints (migration 038). The runbook file is not named and does not exist yet. | Name a record that survives the restore (for example an append-only export of access-change audit rows outside `auth`), or state that none exists; reword OD-6; name the runbook file and step; add a recovery-test step. |
| PR34 | low | C3, C5, OD-7 | Service tokens are refused at exchange, so service callers to ingestion also wait; OD-7 does not say so. | State it in OD-7. |
| PR35 | low | C5 | The 300-second cap uses the whole 5-minute lag; verifier leeway exceeds it. | Cap at 240 seconds, or make zero leeway a D16 dependency. |
| PR36 | low | Recovery test | Step 4 has no component that checks it. | Check `exp` on tokens captured before the restore, or drop the step. |

## Attacks that found nothing

Rollback; no hidden NATS, secret or Argo CD work; the epoch rises on every listed path; the new abuse tests match C5 and C6; tier and owning layer; no scope creep; OD-1 and OD-3.

## Not checked

The security records; whether a live tenant already has a reserved-name role (a tenant-data read, needs the owner's authorization); whether an admin-audit export exists outside `auth`.
