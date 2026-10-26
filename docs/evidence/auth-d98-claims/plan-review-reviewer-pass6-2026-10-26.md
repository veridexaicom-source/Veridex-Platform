# Plan review, Reviewer, pass 6 (owner-allowed): AUTH-D98 revision 6 (PR 757)

| Field | Value |
| --- | --- |
| Role | Reviewer (lean guide 2A.2), the same fresh subagent, resumed; did not read the security records |
| Pass | 6, on the owner's typed reason (PR 757 comment, 2026-10-26 06:22 UTC) |
| Head reviewed | `28aaa73ef1cd030fb63cd4e30fb80c985eb1f689` (confirmed by the reviewer) |
| Tier | A |
| Security-relevant | Yes |
| Model | `claude-opus-5-5` (self-reported) |
| Date | 2026-10-26 |
| Verdict | **CHANGE_REQUEST**: PR32 to PR36 fixed; one new medium finding |

Recorded by the planner from the reviewer's report; wording condensed, IDs, severities and scenarios unchanged.

## Earlier findings

PR32 fixed (system-tenant rows by ID, seeded `department-admin`, pre-existing-row check). PR33 fixed and honest (facts checked: the 04:30 UTC schedule, migration 037, the unit 51 restore method). PR34, PR35 and PR36 fixed.

## New findings

| ID | Severity | Location | Failure scenario | Suggested fix |
| --- | --- | --- | --- | --- |
| PR37 | medium | C1; annex sections 1 and 2 | The platform endpoint lets any superadmin raise a tenant admin's levels up to `restricted` in any tenant; an operator makes a user tenant admin and raises their clearance, then reads Restricted content without D105 break-glass. It breaks "operators see metadata only" and changes decision 13 without an owner decision; the only control is an audit entry. | Make it an owner decision (OD-8); limit to bootstrap (only when the tenant has no tenant admin with a clearance yet), with a mandatory owner alert, or require a second actor; tests `platform_clearance_not_bootstrap_refused`, `platform_clearance_alerts`. |
| PR38 | low | C6 | One tenant's leftover reserved-name role turns exchange off for every tenant, though ID matching already blocks issuance; when the block is re-checked or lifted is unstated. | Drop the global block or block per tenant; re-check at every startup; lift when the count is 0. |
| PR39 | low | Recovery test; Authorization 1 | The new runbook path is not in Authorization 1's scope. | Add it. |
| PR40 | low | Whole file | About 1,870 words plus a 430-word annex, a little over the limit. | Optionally move C6 detail to the annex. |

## Attacks that found nothing

The granter limit is consistent and tested; approver roles are filtered at issuance and blocked at grant; the cross-tenant `department-admin` grant is refused; 240 s plus 60 s of skew fits the lag; OD-6 honest, OD-7 complete; rollback, tier, owning layer and the moved-findings mapping unchanged.

## Not checked

The security records; live reserved-name roles (a tenant-data read); the role-assignment handler code for the new endpoints.
