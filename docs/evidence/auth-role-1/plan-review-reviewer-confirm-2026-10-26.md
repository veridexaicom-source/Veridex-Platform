# AUTH-ROLE-1 plan review: Reviewer, confirm pass

- **PR:** 763, head `6d97f0ffa63ff9efd27c667ca754703f49ef6dd2` (revision 2)
- **Role:** Reviewer, the same session as pass 1 (2A.2 confirm)
- **Date:** 2026-10-26
- **Verdict:** CHANGES REQUIRED. AR-P1 to AR-P8 closed; one new medium finding, AR-C1 (the same gap as the Security Reviewer's AR-Q10). Both roles have used their two plan-review passes, so under 2A.6 the open material finding goes to the owner.

## New findings

| ID | Severity | Finding | Fix asked |
| --- | --- | --- | --- |
| AR-C1 | Medium | Nothing validates a permission's `action`, and nothing forbids `,` in either field, so `action = "read,admin:*"` (or `resource_type = "x,admin"`) makes ForwardAuth's comma-joined `X-Roles` carry `admin:*`; AR-G1's ForwardAuth claim is then false. | Character sets for both fields (`resource_type` `^[a-z][a-z0-9_-]*$`; `action` `^[a-z0-9][a-z0-9_:-]*$`, which keeps seeded actions such as `1:approve`); refuse `admin`, `*`, `,` and whitespace; tests; an AR-G1 check that every `X-Roles` element parses to one resource and one action; S1 counts. |
| AR-C2 | Low | The retry list misses `TenantStateStore.TransitionAtomic` (advisory lock, `decide`). | Name it; the retry re-runs the whole transaction and `decide`. |
| AR-C3 | Low | System-tenant custom roles can still be assigned across tenants and match ACL role principals by name. | Allow cross-tenant assignment only for system-tenant `is_system` rows; S1 counts existing cross-tenant rows. |
| AR-C4 | Info | One normalization function for every name check. | NFKC, case folding and Unicode trimming for all predicates. |

The checkout was blocked by a git index lock held by another process, so the reviewer read the plan with `git show 6d97f0ff:docs/evidence/auth-role-1/plan.md`.
