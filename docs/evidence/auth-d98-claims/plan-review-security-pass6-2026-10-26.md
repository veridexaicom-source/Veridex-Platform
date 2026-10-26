# Plan review, Security Reviewer, pass 6 (owner-allowed): AUTH-D98 revision 6 (PR 757)

| Field | Value |
| --- | --- |
| Role | Security Reviewer (lean guide 2A.2), the same fresh subagent, resumed; did not read the Reviewer's records |
| Pass | 6, on the owner's typed reason (PR 757 comment, 2026-10-26 06:22 UTC) |
| Head reviewed | `28aaa73ef1cd030fb63cd4e30fb80c985eb1f689` (confirmed by the reviewer) |
| Tier | A |
| Security-relevant | Yes |
| Model | `claude-opus-5-5` (self-reported) |
| Date | 2026-10-26 |
| Verdict | **FAIL, narrowly**: PS27 to PS30 resolved; three new medium findings, none high |

Recorded by the planner from the reviewer's report; wording condensed, IDs, severities and scenarios unchanged.

## New findings

| ID | Severity | Location | Attack and failure scenario | Suggested fix |
| --- | --- | --- | --- | --- |
| PS31 | medium | C6 | `roles` uses FORCE RLS, so a count run as `auth_app` without platform scope sees 0 rows and passes falsely; issuance by ID still blocks the roles, but the stated guard does nothing and its test could pass for the wrong reason. | Run the count in platform scope and fail closed if the scope cannot be set; test as `auth_app` under production RLS with a tenant row; compare names case-folded and trimmed. |
| PS32 | medium | C1; annex section 1 | `VERIFIED` (`admin_user.go`): a superadmin can assign `tenant-admin` to any user, themselves included, then raise that user to `restricted` through the new platform path; the path does not refuse a self-target, impersonation or service tokens, and the owner pin moved to AUTH-D98-C. | Refuse self-target, impersonation and service tokens; require the target to already hold `tenant-admin` in a customer tenant; cap the path at `internal` until AUTH-D98-C, or record that any superadmin can create Restricted readers; tests. |
| PS33 | medium | Recovery test; OD-6 | After a restore, exchange issues tokens from restored, possibly widened access during a review that can take days. | The runbook turns exchange off before restart and on only after the WORM comparison shows no lost rows or the review is recorded; add a step to `restore_new_columns`. |

## Attacks that found nothing

Lookalike role names (issuance is by ID); new reserved-name rows after deploy; name leaks from the count; cross-tenant `department-admin` grant; lag overrun beyond milliseconds; renaming or removing the system `department-admin` row.

## Not checked

Whether tenant-scoped RLS lets issuance read system-tenant role rows (fails closed if not); CNPG `archive_timeout`; ingestion's own clock skew (should be stated as an IS-1 requirement); no live reads.
