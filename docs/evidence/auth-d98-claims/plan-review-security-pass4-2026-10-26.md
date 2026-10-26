# Plan review, Security Reviewer, pass 4 (owner-allowed): AUTH-D98 revision 4 (PR 757)

| Field | Value |
| --- | --- |
| Role | Security Reviewer (lean guide 2A.2), the same fresh subagent, resumed; did not read the Reviewer's records |
| Pass | 4, on the owner's typed reason (PR 757 comment, 2026-10-26 06:08 UTC) |
| Head reviewed | `8f79ad60aea1a4d3c55dca39aafe161fc1e3c146` (confirmed by the reviewer) |
| Tier | A |
| Security-relevant | Yes |
| Model | `claude-opus-5-5` (self-reported) |
| Date | 2026-10-26 |
| Verdict | **FAIL**: PS16 to PS20 resolved with gaps carried forward; two new high and four new medium findings |

Recorded by the planner from the reviewer's report; wording condensed, IDs, severities and scenarios unchanged.

## New findings

| ID | Severity | Location | Attack and failure scenario | Suggested fix |
| --- | --- | --- | --- | --- |
| PS21 | high | C9 | Trust on first use lets whoever starts auth-service first pick the owner key: an agent-merged key and signature before first start, a PITR or rebuild that re-runs first use or revives a retired key, or an agent-written migration rewriting the fingerprint row. | Pin the fingerprint out of band (custody ledger row, checked by an owner-merged `scripts/check-*`); accept only it or a signed rotation chain kept in the C9 file; no runtime write on the table; tests. |
| PS22 | medium | C9 | The verifier and its gate tests live in agent-mergeable `services/auth-service`; an agent can weaken the runtime check while the file stays signed. | Put the verifier, its tests and its callers on the owner-only merge list or guard them with an owner-merged CI check; otherwise record the risk. |
| PS23 | medium | C10 | An empty or re-created stream reads as "lower" everywhere, so no gap is found and restored higher clearances are served; a failover behind a pooler may cause no reconnect. | Store the stream's identity in Postgres; close exchange if it changed or the stream holds fewer subjects than expected; detect failover by timeline too; tests. |
| PS24 | medium | annex section 2 | A race between reading Postgres and reading the stream makes a subject look behind, demoting it and stripping owner-granted roles; a tenant admin could time this. | Read the stream first; confirm a gap on a second read with the outbox empty; never strip owner-granted roles automatically; test. |
| PS25 | high | C7 | `VERIFIED` (`internal/handler/webauthn.go`): WebAuthn registration needs only an authenticated session and TOTP, not a fresh factor; someone with the owner's access token registers a key and passes the grant assertion. | List the owner's credential IDs in the signed C9 file and accept grants only from them; require a fresh assertion from an existing key to register a new one for a privileged user; require UV; test. |
| PS26 | medium | OD-6; annex section 2 | R-1 lasts for the whole NATS or relay outage, not seconds; "failed, redo" writes no new event because the value is already lowered. | "Redo" re-raises the epoch and re-sends; close exchange when the relay backlog's oldest row is over 60 s old; state the true window; test. |

## Attacks that found nothing

Forged high-epoch events (NATS ACL); group membership grants; replayed, re-bound or expired grant assertions, TOTP or recovery codes; key swap without signed rotation; per-subject naming; a failover that lost nothing.

## Not checked

CNPG pooler use; hard-deleted users in the check; check cost at full user count; whether admin `Update` with `Roles` writes `user_roles`; no live reads.
