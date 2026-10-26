# AUTH-D98 revision 9 build review: Reviewer, final pass

- **PR:** 761, head `9ca4bc117b1769f5cf682a87a3b4d04b65942fa5` (CI green)
- **Role:** Reviewer, final full-context pass, in a fresh session that took no earlier pass and authored none of the change (lean guide 2A.5)
- **Date:** 2026-10-26
- **Verdict:** APPROVE. No high or medium finding; the build meets revision 9's C1 rule and N1 to N4, and the fix round introduced no regression.

## First-pass findings

| ID | Status |
| --- | --- |
| R9-1 | Open, recorded (older; 043 adds no new cycle) |
| R9-2 | Closed (now the private `holdsSystemRole`, called under the lock); two stale gate-test comments remain (F9-2) |
| R9-3, S9-2 | Closed (`Set` applies `TargetNotTenantAdmin`; its only callers, two gate tests, expect errors raised before the rule) |
| R9-4 | Closed (recorded in the 043 header) |
| R9-5, R9-6 | Open, recorded |
| R9-7 (R2) | Open for the owner: rests on the evidence file and row O141 (PR 762, not yet merged) |
| R9-8, S9-1 | Closed |
| Info (404) | Partly closed (F9-3) |
| Info (reads outside the lock) | Open, recorded (older) |

## New findings

| ID | Severity | Finding |
| --- | --- | --- |
| F9-1 | Low | The PR description still lists the gate tests as owed and omits the fix round. |
| F9-2 | Info | Two revision 8 gate-test mutation comments name the removed check; for the gate-test implementer (2A.4). |
| F9-3 | Info | The 404 applies only on the tenant-admin branch; other roles still return 500 with the foreign-key error for an unknown user. |
| F9-4 | Info (governance) | Gate-test independence depends on O141, which binds only when the owner merges PR 762; merge it before or with PR 761. |

Process note: 2A.6 rates a security finding at least medium; S9-1 and S9-2 were rated low. Both are fixed, so it changes nothing.

## Checks that found nothing

Plan unchanged from `7cb3fbb0`; 043 trigger logic and the N4 branches; locking (privileges, UPDATE policies on `users`, cascades); the one-time reset; the down migration; `SetForTarget` rule placement and snapshots; handler mapping; `AssignToUserAuditingReset`; the gate tests in `5901b219` (deterministic, controlled, not vacuous); evidence; local build, vet and tests; CI.
