# Plan review, Security Reviewer, pass 8 (owner-allowed): AUTH-D98 revision 8 (PR 757)

| Field | Value |
| --- | --- |
| Role | Security Reviewer (lean guide 2A.2), the same fresh subagent, resumed; did not read the Reviewer's records |
| Pass | 8, on the owner's typed reason (PR 757 comment, 2026-10-26 06:37 UTC) |
| Head reviewed | `0724f5a0eb287ec150ec8894d4a1f1e79211deab` (confirmed by the reviewer) |
| Tier | A |
| Security-relevant | Yes |
| Model | `claude-opus-5-5` (self-reported) |
| Date | 2026-10-26 |
| Verdict | **PASS WITH NON-MATERIAL FINDINGS**: PS34 resolved; the changed text holds; two low notes |

Recorded by the planner from the reviewer's report; wording condensed, IDs, severities and statuses unchanged.

## Status

PS34 resolved: every create and provisioning path stores `public` and `user` or `service` and ignores any level or `actor_type`, tested across all five paths. The same-granter refusal holds, and OD-7 discloses the remaining path. The block re-check on rename holds. The OD-6 and OD-7 disclosures are honest.

## Non-material findings

| ID | Severity | Location | Note | Suggested fix |
| --- | --- | --- | --- | --- |
| PS35 | low | C1 | The same-granter check needs a granter record; `user_roles` has none, and older and tenant-creation grants have none; treating unknown as different fails open, but only back to what OD-7 discloses. | Store the granter on every new grant; refuse when unknown, or say in OD-7 that older grants are not checked. |
| PS36 | low (availability) | C6 | Deleting the offending role does not lift the block until a restart (fails closed). | Re-run the count after a role deletion too. |

## Attacks that found nothing

Levels or `actor_type` hidden in create requests; a second superadmin raising the first; self-target; impersonation and service tokens; `tenant-admin` through a group; renaming to escape the block.

## Not checked

SSO account-creation code beyond file names; the owner alert (not built); no live reads.
