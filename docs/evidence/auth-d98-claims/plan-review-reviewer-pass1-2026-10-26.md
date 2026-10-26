# Plan review, Reviewer, pass 1: AUTH-D98 (PR 757)

| Field | Value |
| --- | --- |
| Role | Reviewer (lean guide 2A.2), fresh subagent session, not the author; did not read the Security Reviewer's output |
| Pass | 1 |
| Head reviewed | `7ed541474b70ef75e88d8770af730e5bf7258fc2` (confirmed by the reviewer) |
| Tier | A (agreed) |
| Security-relevant | Yes |
| Model | `claude-opus-5-5` (self-reported) |
| Date | 2026-10-26 |
| Verdict | **CHANGE_REQUEST** |

Recorded by the planner from the reviewer's report; wording condensed, IDs, severities and scenarios unchanged.

| ID | Severity | Location | Failure scenario | Suggested fix |
| --- | --- | --- | --- | --- |
| PR1 | high | Recovery test; AD-G5 | A clearance lowered at T (epoch 5 to 6, event sent) comes back after a PITR restore to T minus 10 minutes. The "floor" rule then issues the old high clearance with an epoch ingestion accepts. The plan does not say how a restored database learns the pre-restore maximum, and no component refuses a pre-restore token. | Before any issuance after a restore, replay `auth.revocation.v1` events newer than the restore point from JetStream into Postgres, or block issuance until done; test lower, backup, lower, restore, exchange; name the component under test. |
| PR2 | medium | C8; AD-G2 | The schema has `additionalProperties: false`, and tokens also carry `aud`, `jti`, `email`, `scopes`, `group_ids`, `pii_clearance` and the impersonation fields, so "100% schema-valid" cannot pass. | Name every claim the ingestion token carries; add each to the schema or drop it (at least `aud`, `jti`); fix the claim list. |
| PR3 | medium | C1 to C8 versus the schema | `max_assignable_level` is neither issued nor left out on purpose; service and agent principals have no stated source for `clearance_level` and `department_ids`. | Issue it or leave it out by owner decision; state the source for service and agent claims. |
| PR4 | medium | C7; owner decisions | The plan silently decides access-model open item 14 (who grants approver roles). | Add an owner decision for who grants each approver role. |
| PR5 | medium | C6 | Exchange might copy claims from the 15-minute subject token or a Redis cache; a lowered clearance then survives about 20 minutes, beyond the 5-minute lag. | Fresh Postgres reads at exchange, no Redis decision; add `exchange_after_lowering`. |
| PR6 | medium | C6, C7; impersonation | Exchanging a break-glass impersonation token could yield an ingestion token with the target's approver role and no actor in `act`. | Map `actor_user_id` into `act` and strip approver roles, or refuse to exchange; extend the tests. |
| PR7 | medium | C5; `epoch_monotonic` | Admin update, SCIM deprovision, tenant suspension, deletion and department reassignment all lower access; one that skips the epoch rise sends no revocation. | List every write path; cover each in the test. |
| PR8 | low | Left out; Section 12 view | The outbox relay for the `auth` database and NATS publish credentials are not named. | Name them under Authorization 2 and the trust boundaries. |
| PR9 | info | Contract source | The access model still says the v0.15 rule is `PROPOSED`, though rows O134 to O137 record approval. | Cite O134; the status update is separate (PR 755). |

## Attacks that found nothing

Code facts are correct; owning layer and tier are right; rollback is safe; the 300-second cap matches D6; revocation schema fields and kinds match; leaving out `eyes_only_removed` is justified; agent caps match invariant 20; the `scan-exception-approver` rules match the access model; Redis is never the record; all 2A.1 items are present; about two pages; no scope creep.

## Not checked

The Security Reviewer's output; the live image and schema version; `common.schema.json` level values; admin API handlers for department and role grants; RFC 8693 details; whether CI Postgres roles match production.
