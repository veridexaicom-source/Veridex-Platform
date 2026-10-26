# Plan review, Security Reviewer, pass 7 (owner-allowed): AUTH-D98 revision 7 (PR 757)

| Field | Value |
| --- | --- |
| Role | Security Reviewer (lean guide 2A.2), the same fresh subagent, resumed; did not read the Reviewer's records |
| Pass | 7, on the owner's typed reason (PR 757 comment, 2026-10-26 06:28 UTC) |
| Head reviewed | `2bec4b3fbbc34062c578a105039edf86722bf83c` (confirmed by the reviewer) |
| Tier | A |
| Security-relevant | Yes |
| Model | `claude-opus-5-5` (self-reported) |
| Date | 2026-10-26 |
| Verdict | **FAIL, on one medium test gap only**: PS31 to PS33 resolved; no route above `internal`; no way around the per-tenant block or the exchange-off step |

Recorded by the planner from the reviewer's report; wording condensed, IDs, severities and scenarios unchanged.

## New finding

| ID | Severity | Location | Attack and failure scenario | Suggested fix |
| --- | --- | --- | --- | --- |
| PS34 | medium | C1; annex section 2 | Only update paths are tested. Users are also created by admin `POST /admin/users`, tenant-admin `InviteUser`, SCIM create and patch, and SSO account creation, and `CreateUserRequest` is decoded straight from the body (`VERIFIED`, `internal/model/user.go`); a builder adding the level fields there would let a superadmin exceed the `internal` cap or an identity provider push `restricted` through SCIM. | State that every create and provisioning path stores `public` and ignores any level or `actor_type` it receives; add `create_paths_cannot_set_levels` covering all five paths. |

## Attacks that found nothing

Two superadmins, or `tenant-admin` first then levels: capped at `internal`; tenant-admin re-grant limited; self-target refused; impersonation and service tokens refused; `CreateUserRequest.Roles` is not applied anywhere (`VERIFIED`); case and spacing variants folded; cross-tenant reserved roles harmless; no new reserved rows; counts only; manual PITR keeps the flag step in procedure; the 60-second skew is stated for IS-1.

## Not checked

SSO account-creation code beyond file names; the owner-alert mechanism (not built); no live reads.
