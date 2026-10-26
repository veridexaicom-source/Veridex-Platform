# Plan review, Reviewer, confirm pass: AUTH-D98 revision 2 (PR 757)

| Field | Value |
| --- | --- |
| Role | Reviewer (lean guide 2A.2), the same fresh subagent as pass 1, resumed; did not read the security-pass1 record |
| Pass | 2 (confirm), the last this role may take without the owner's typed reason |
| Head reviewed | `d51198e6e37396681a0b2a75c005b406c540af67` (confirmed by the reviewer) |
| Tier | A |
| Security-relevant | Yes |
| Model | `claude-opus-5-5` (self-reported) |
| Date | 2026-10-26 |
| Verdict | **CHANGE_REQUEST**: PR1 to PR8 fixed; four new medium findings |

Recorded by the planner from the reviewer's report; wording condensed, IDs, severities and scenarios unchanged.

## Pass 1 findings

PR1 fixed in design, with gaps (PR10, PR11). PR2 to PR8 fixed. PR9 partly fixed (PR14).

## New findings

| ID | Severity | Location | Failure scenario | Suggested fix |
| --- | --- | --- | --- | --- |
| PR10 | medium | Recovery test | The revocation event carries no new level, department or role, so a replay cannot re-apply a lowering "to" anything, and the test's pass condition cannot be built. | Fail closed on replay: `public`, no departments, no approver roles until a tenant admin resets them; pass condition "at or below the lowered value". Or add the new value to the payload by schema amendment. |
| PR11 | medium | Recovery test | Nothing says how auth-service detects that a restore happened; after an ordinary PITR, exchange opens at once. | At every startup compare the highest Postgres epoch with the stream's last event; if the stream is ahead or unreadable, keep exchange closed and replay; test a start with no operator step. |
| PR12 | medium | C4 versus the revocation schema | Role removal, deletion and suspension raise events, but the schema's `kind` list has no role-removal kind, and C8 does not amend the revocation schema. | Add a kind such as `role_removed` in C8, or map each path to a named kind; add fixtures. |
| PR13 | medium | Authorizations; Section 12 | Authorization 1 covers NATS manifests in Git, but the NATS Application auto-syncs with `selfHeal: true`, so an agent merge would deploy the new user and the `gate14` deny before Authorization 2, possibly without the new secret. | Keep NATS manifest changes out of any auto-synced path until Authorization 2; say so in Rollback. |
| PR14 | low | Header | Approval date and pull request for v0.15 cited inconsistently with rows O134 and O135 (2026-10-25, PR 752). | Cite both: plan approved 2026-10-25 (PR 752), amended records approved 2026-10-26 (PR 754). |
| PR15 | low | What changes | Today's claim list omits `group_ids`. | Add it. |
| PR16 | low | C1 | No rule that `max_assignable_level` is at most `clearance_level`. | State it; add a fixture. |
| PR17 | low | C3 | The per-service clearance allow-list has no named owner or merge rule. | Make it an owner-merged protected path. |
| PR18 | low | Whole file | About 1,930 words, about three pages, over the 2A.1 limit. | Move a list to an annex. |

## Attacks that found nothing new

Rollback still safe; tier and owning layer right; OD-4 and OD-5 properly left to the owner; C6 and C5 hold together; the C8 claim set fits the closed schema; the `superadmin` hole is correctly left out; one restore mechanism.

## Not checked

The security-pass1 record; live NATS config; outbox relay code.
