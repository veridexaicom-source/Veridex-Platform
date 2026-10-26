# Plan review, Security Reviewer, pass 1: AUTH-D98 (PR 757)

| Field | Value |
| --- | --- |
| Role | Security Reviewer (lean guide 2A.2), fresh subagent session, separate from the author and the Reviewer |
| Pass | 1 |
| Head reviewed | `7ed541474b70ef75e88d8770af730e5bf7258fc2` (confirmed by the reviewer) |
| Tier | A |
| Security-relevant | Yes |
| Model | `claude-opus-5-5` (self-reported) |
| Date | 2026-10-26 |
| Verdict | **FAIL**: 5 high, 5 medium |

Recorded by the planner from the reviewer's report; wording condensed, IDs, severities and scenarios unchanged.

| ID | Severity | Location | Attack and failure scenario | Suggested fix |
| --- | --- | --- | --- | --- |
| PS1 | high | C4, C6 | An external-model agent exchanges an Executive Only user's token; the result has `actor_type` user, so the `internal` cap never applies; the actor's identity at exchange is unproven, so `act` can be forged or truncated. | Effective clearance is the minimum over the chain; an external agent in the chain caps at `internal`; the actor authenticates with its own token; `act` is built only from verified tokens. |
| PS2 | high | C7; `RoleStore.Update` | A tenant admin renames an ordinary held role to an approver role name; holders' next tokens carry it. The same rename to `superadmin` already yields `admin:*` on main (outside this plan). | Reserve every D98 role name and `superadmin` on Create and Update; issue approver roles only from system-tenant role rows by ID; add rename and create tests. |
| PS3 | high | C7, OD-2 | "Platform owner" is undefined; any superadmin, including an agent session with such a token, passes AdminGuard and could grant `scan-exception-approver` or create agents; other role-write paths are not covered. | Define the owner as one named identity with step-up; gate every role-write path; test each with a plain superadmin. |
| PS4 | high | Recovery test | A PITR restore loses a lowering after the restore point, and new tokens then carry the old clearance; the floor rule only checks old tokens and has no signal to ingestion. | Replay `auth.revocation.v1` newer than the restore point before serving, fail closed until done; test that a lowering after the backup holds. |
| PS5 | high | C1, C5; tenant-admin `UpdateUser` | `UpdateUser` strips fields by deny-list, so new fields are open unless stripped; department changes on that path do not raise the epoch; a tenant admin can grant Restricted or Executive Only alone. | Allow-list or dedicated endpoints; `actor_type` and `model_locality` immutable; every department change raises the epoch. |
| PS6 | medium | C6; `ValidateToken`, migration 041 | Logout and admin cutoffs are enforced only at ForwardAuth, so a logged-out token can still be exchanged; re-exchange may extend lifetime. | Check the 041 cutoffs, impersonation end, tenant and user active at exchange; new `exp` never later than the subject's; refuse ingestion tokens as subjects. |
| PS7 | medium | C5; NATS `gate14` user | Any APP-account user can publish forged revocation events; "1 event per change" assumes exactly-once delivery. | A dedicated NATS user for auth-service, sole publisher of the subject; stream declared in Git; consumers dedupe by `event_id`; forged-publish test. |
| PS8 | medium | C3; `MintServiceToken` | Service clearance and departments are undefined, and whether a service token can be a subject token is unstated. | Services get `public` and no departments unless a per-service allow-list says otherwise; refuse service tokens as subjects. |
| PS9 | medium | C6; impersonation | An impersonation token exchanged carries the target's clearance into ingestion without D105 break-glass and without the real actor. | Refuse impersonation tokens at exchange, or map the actor and require D105. |
| PS10 | medium | C8; claims schema | No `aud` or `jti` in a closed schema; the agent exclusion covers only two roles. | Add `aud` (const `ingestion`), `jti`, `act`; extend exclusions to every approver role; negative fixtures. |

## Attacks that found nothing

User self-set of clearance, roles or status through the profile endpoint; tenant admin setting `pii_clearance` or roles; cross-tenant use of the 041 table; a general-audience token at ingestion; an outbox or NATS outage (bounded by the 300 s cap); rollback; audience widening, if the endpoint mints only `ingestion`.

## Not checked

SCIM paths; group role inheritance read paths; the outbox relay's live state; `pii_clearance` fix history; live NATS config and credential holders; access-model v0.15 status on main; no cluster, credential or live checks.

## Planner's check of PS2 on main

`VERIFIED` by reading code at `origin/main` `802d1866` (static only; nothing was run against a live system): `RoleStore.Update` (`internal/store/role_store.go`) applies a new name with no `reservedRoleNames` check; `TenantAdminHandler.UpdateRole` (`PUT /tenant/roles/{id}`) calls it for any non-system role in the caller's tenant; token issuance (`internal/service/token_service.go`) maps the role name `superadmin` to the scope `admin:*`. This is a privilege escalation on main, reported to the owner for a separate fix; it is not part of AUTH-D98.
