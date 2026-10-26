# Plan review, Reviewer, pass 8 (owner-allowed): AUTH-D98 revision 8 (PR 757)

| Field | Value |
| --- | --- |
| Role | Reviewer (lean guide 2A.2), the same fresh subagent, resumed; did not read the security records |
| Pass | 8, on the owner's typed reason (PR 757 comment, 2026-10-26 06:37 UTC) |
| Head reviewed | `0724f5a0eb287ec150ec8894d4a1f1e79211deab` (confirmed by the reviewer) |
| Tier | A |
| Security-relevant | Yes |
| Model | `claude-opus-5-5` (self-reported) |
| Date | 2026-10-26 |
| Verdict | **CHANGE_REQUEST, narrowly**: PR41 to PR44 fixed; one medium finding |

Recorded by the planner from the reviewer's report; wording condensed, IDs, severities and scenarios unchanged.

| ID | Severity | Location | Failure scenario | Suggested fix |
| --- | --- | --- | --- | --- |
| PR45 | medium (security) | C1; annex section 2 | `user_roles` has only `user_id` and `role_id` (`VERIFIED`, migration 001), so nothing records who granted `tenant-admin`; the same-granter refusal has no data, and an unknown granter would bypass it, making OD-7's statement untrue. | Add `granted_by` on `user_roles` (expand-only), written by every role-add path including SCIM; refuse when the granter is unknown; test `platform_clearance_unknown_granter_refused`. |
| PR46 | low | C1; OD-7 | With one superadmin who created every tenant admin, the platform path can never be used, so every user stays `public` until AUTH-D98-C; safe, but IS-1 cannot test with Internal clearance on real users. | Say so in OD-7, or name how another granter comes to exist. |
| PR47 | info | Header | "Both were made" now covers three revisions. | "All three". |

New sentences checked with no weakness: the create and provisioning paths; the OD-6 and OD-7 wording; the IS-1 entry-conditions line.

Not checked: the security records; the role-add handler code that would write `granted_by`.
