# Plan review, Security Reviewer, confirm pass: AUTH-D98 revision 2 (PR 757)

| Field | Value |
| --- | --- |
| Role | Security Reviewer (lean guide 2A.2), the same fresh subagent as pass 1, resumed; did not read the Reviewer's records |
| Pass | 2 (confirm), the last this role may take without the owner's typed reason |
| Head reviewed | `d51198e6e37396681a0b2a75c005b406c540af67` (confirmed by the reviewer) |
| Tier | A |
| Security-relevant | Yes |
| Model | `claude-opus-5-5` (self-reported) |
| Date | 2026-10-26 |
| Verdict | **FAIL**: PS1 to PS10 resolved; one new high and four new medium findings |

Recorded by the planner from the reviewer's report; wording condensed, IDs, severities and scenarios unchanged.

## Pass 1 findings

PS1 to PS10 resolved in the text. Gaps carried as PS12 (owner pin), PS13 (actor checks), PS11 and PS14 (restore) and PS15 (stream purge). The reviewer notes that line 24 also reserves `superadmin`, which overlaps the separately reported fix on main.

## New findings

| ID | Severity | Location | Attack and failure scenario | Suggested fix |
| --- | --- | --- | --- | --- |
| PS11 | high | Recovery test | The revocation event (`VERIFIED`, `revocation.schema.json`) carries no new level, department or role, so a replay cannot re-apply a lowering; a builder that only raises the epoch leaves the restored higher clearance in place, and the next exchange issues it (fails open). | (a) On replay set each affected subject to the most restrictive state (`public`, no departments, no approver roles) until a tenant admin resets it; or (b) an auth-internal event with the new values on its own subject and stream. State which in the pass rule. |
| PS12 | medium | C7; OD-5 | The owner pin has no named path and could sit in an agent-mergeable path; the grant path does not refuse an impersonation token whose `sub` is the owner; no per-request MFA step-up exists today. | Put the pin in an owner-merged path; refuse impersonation, service, agent and delegated tokens on the grant path; define step-up as a fresh owner factor; add tests. |
| PS13 | medium | C6 | An actor's tenant and right to act are never checked: an agent from tenant B holding a tenant-A user token gets a tenant-A ingestion token. | Actor tenant equals subject tenant; an owner- or admin-granted act-for right per agent or service; refuse impersonation and ingestion tokens as `actor_token`; define how an agent gets its own token; add tests. |
| PS14 | medium | Recovery test | Nothing detects a restore, so an ordinary PITR and pod start serve at once; committed but unrelayed lowerings are lost with the outbox undetected. | At every start compare the database's highest epoch and a restore-generation marker with the stream; close and replay if the stream is ahead or the marker changed; an outbox backlog of unknown size keeps exchange closed; test `undetected_restore_closed`. |
| PS15 | medium | C4 | `gate14` has no permissions block (`VERIFIED`, `gitops/vendor/nats/values.yaml`), so it can purge or delete the revocation stream, removing the replay source. | Deny every user but auth-service and the stream reconciler the stream's purge, delete, message-delete and update API; better, an allow-list for `gate14`; test `stream_purge_denied`. |

## Attacks that found nothing

Re-exchange; impersonation or service subject tokens; exchange after logout with Redis empty; role rename or create of approver and `superadmin` names; plain superadmin grant; grants above own level or `executive_only`; changing `model_locality` or `actor_type`; services choosing a tenant; forged publish on the subject; duplicates; pre-restore tokens; NATS outage.

## Not checked

v0.15 approval status (line 9); SCIM paths; outbox relay live state; backups older than the 7-day stream retention (the plan stays closed); no cluster, credential or live reads.
