# AUTH-D98 revision 9 build review: Reviewer, first pass

- **PR:** 761, head `452741595184cd7a497e01128f08e10dbf720746` (build diff `84997c53..HEAD`)
- **Role:** Reviewer, a fresh session independent of the builder, the gate-test implementer and every earlier reviewer (lean guide 2A.5)
- **Date:** 2026-10-26
- **Verdict:** APPROVE WITH FIXES. No high or medium finding; the code meets revision 9's C1 rule and N1 to N4.

## Findings

| ID | Severity | Finding |
| --- | --- | --- |
| R9-1 | Low (older, revision 8) | Migration 042's tenants trigger locks a tenant's `user_clearances` rows before the suspension path's `access_token_cutoffs` insert takes `FOR KEY SHARE` on `users`, so a suspension racing a clearance set can deadlock (40P01). No wrong data; the suspension must be retried. Fix as a follow-up: lock the tenant's users `ORDER BY id` first, or retry on 40P01. |
| R9-2 | Low | `ClearanceStore.HoldsSystemRole` has no callers; two revision 8 gate-test comments still point at it. |
| R9-3 | Low | The exported `Set` checks no rule (`TargetAny`); a future caller could break C1. |
| R9-4 | Info | A missing system `tenant-admin` role fails every `user_roles` write (fail closed); record the choice. |
| R9-5 | Info | In a ctx transaction, the audit could describe a reset that a later outer rollback undoes (no such caller today); the metadata is written even when the levels were already `public`. |
| R9-6 | Info | Small response-order changes; `AssignRole` returns 500 "user not found". |
| R9-7 | Info | Gate-test independence cannot be shown from git (one author); it rests on the evidence file (owner decision R2). |
| R9-8 | Info | `search_path` has no explicit `pg_temp` last (as in 042). |

## Checks that found nothing

Plan unchanged from `7cb3fbb0`; the C1 trigger (event, key, early return, N4 epoch rise, reset and row count, invoker, `ON CONFLICT` no-op); `FOR KEY SHARE` privileges and RLS for `auth_app`; lock order among promotion, removal, `AssignToUserAuditingReset` and `SetForTarget` (no cycle); the one-time reset (scope, epoch); the down migration; expand-only; handler error mapping; audit predicate; local build, vet and unit tests; CI integration job; gate tests in `5901b219` (real invariant, deterministic ordering, positive controls, trigger isolated from RLS, migration test as a non-superuser owner); evidence accuracy.
