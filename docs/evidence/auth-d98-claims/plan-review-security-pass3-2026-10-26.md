# Plan review, Security Reviewer, pass 3 (owner-allowed): AUTH-D98 revision 3 (PR 757)

| Field | Value |
| --- | --- |
| Role | Security Reviewer (lean guide 2A.2), the same fresh subagent, resumed; did not read the Reviewer's records |
| Pass | 3, the confirm pass the owner allowed (PR 757 comment, 2026-10-26 03:34 UTC) |
| Head reviewed | `93389fc182a9597292bc24e029f083386321b37c` (confirmed by the reviewer) |
| Tier | A |
| Security-relevant | Yes |
| Model | `claude-opus-5-5` (self-reported) |
| Date | 2026-10-26 |
| Verdict | **FAIL**: PS11, PS13 and PS15 resolved, PS12 and PS14 partly; five new medium findings, no high |

Recorded by the planner from the reviewer's report; wording condensed, IDs, severities and scenarios unchanged.

## New findings

| ID | Severity | Location | Attack and failure scenario | Suggested fix |
| --- | --- | --- | --- | --- |
| PS16 | medium | annex section 2; C10 | The restore check compares the highest epoch overall, but epochs are per subject, so one subject's gap is hidden by another's higher epoch; the timeline also changes on every CNPG failover, and with async replication a failover can lose lowerings, so it must run the gate, which the plan does not say; "after the restore point" is undefined in stream terms. | Compare per subject (replay each event whose epoch is above that subject's Postgres epoch); state that failover and switchover run the same gate; add `failover_runs_gate`, `per_subject_gap_detected`. |
| PS17 | medium | C4; annex section 2 | A lowering committed but still "pending" is lost with its outbox row in a restore; nothing retries, and the admin may never redo it. | Time-limit "pending", then show a failure and alert the owner; re-check after any restore; record the remaining gap as an accepted risk; add `pending_lowering_after_restore_surfaced`. |
| PS18 | medium | C9 | `VERIFIED` by the reviewer with `gh api`: branch protection has `require_code_owner_reviews` false and 0 approvals, so CODEOWNERS blocks nothing; an agent could change the owner pin or act-for grants and merge. | A technical control: code-owner review for the path, or auth-service refuses a C9 file without an owner-held key's signature; add `c9_unsigned_or_changed_refused`. |
| PS19 | medium | annex section 1 | Group membership is a role source (`VERIFIED`, `permission_store.go`, `group_store.go`) but membership changes are not gated, and removing a member raises no `role_removed`. | D98 roles only from direct `user_roles`, or gate every membership change and raise the epoch; add tests. |
| PS20 | medium | C7 | Per-request MFA is not bound to the grant: TOTP can be replayed in its window, recovery codes are not excluded. | WebAuthn with the challenge bound to grantee, role and nonce; single-use TOTP if allowed; refuse recovery codes; add `mfa_assertion_replay_or_rebind`. |

## Attacks that found nothing

Exchange while the gate is closed or the stream unreadable; retention gaps; forged publish or purge; cross-tenant or ungranted actors; user or impersonation actor tokens; services choosing tenants; `max_assignable_level` above clearance; early NATS sync.

## Not checked

Whether `in_cluster` agents really run in cluster (model egress design, outside auth-service); custody of external agents' credentials; SCIM code; admin reset paths for the owner's password or MFA; no live checks beyond one branch-protection read.
