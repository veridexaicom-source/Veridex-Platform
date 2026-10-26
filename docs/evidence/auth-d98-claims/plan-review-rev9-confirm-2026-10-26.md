# AUTH-D98 revision 9 plan review: confirm passes

- **PR:** 760. Pass 1 on `bbbe222a33c69968511c8d76d5007984386071fc`; one Planner fix round; confirm on `7cb3fbb0442badb603ed878827670855312102dd`.
- **Date:** 2026-10-26
- **Passes:** two per role (pass 1 and confirm), the 2A.2 limit. The plan files (`plan.md`, `plan-annex.md`) are unchanged after `7cb3fbb0`; later commits on the branch add review records only.

## Verdicts

| Role | Pass 1 | Confirm |
| --- | --- | --- |
| Reviewer | APPROVE WITH FIXES (P1, P2 medium; P3, P4 low; P5 info) | APPROVE WITH FIXES: P1 to P5 closed; one new low (N1) and two info notes |
| Security Reviewer | APPROVE WITH FIXES (Q1 medium; Q2, Q3 low; Q4 to Q6 info) | APPROVE WITH FIXES: Q1 to Q6 closed; new lows N1 to N3 and info N4; none blocks approval |

No material finding is open. Low and info findings do not block or cause another pass (2A.6).

## New findings carried to the build

Both reviewers raised N1 independently. The build must meet each item below; the build review checks them.

| ID | Severity | Finding | Carried to the build as |
| --- | --- | --- | --- |
| N1 | Low | `FOR KEY SHARE` on `users` is taken only by an `INSERT` (or a `user_id` change). A `DELETE` (demotion) or an `UPDATE ... SET role_id` (direct SQL) does not serialize with the clearance write's `FOR UPDATE`. | Every `user_roles` trigger that acts on the system `tenant-admin` role (043's insert and update trigger, and a 043 change to the delete path) first takes `SELECT 1 FROM users WHERE id = ... FOR KEY SHARE`, so the lock order is `users` then `user_clearances` everywhere. The race test adds the `UPDATE` case. |
| N2 | Low | 043's one-time reset runs as the owner under FORCE RLS and would match 0 rows silently. | 043 sets `app.platform_scope` before the reset, as 042's seed does, raises the epoch of each reset user, and `migration_043_resets_existing_tenant_admins` runs as the migration role and asserts at least one fixture row is reset. |
| N3 | Low | The mirror race test (a demotion racing a platform set) has no defined result. | Expected result: the same as the sequential order "set, then demote". The levels persist and the epoch rises. Demotion does not reset levels. |
| N4 | Info | The trigger should check the role ID before the user read that raises, so unrelated assignments never fail; an `UPDATE` moving a row off `tenant-admin` raises no epoch. | A `WHEN` clause (or early return) on the system role ID; 043 also raises the epoch when a row moves off `tenant-admin`. |
| Info | Info | The audit of lowered levels exists only on the API path; direct SQL and the one-time reset leave no audit entry. | Stated in the build evidence; acceptable because both only lower access. |
| Info | Info | The "unreadable user" test case must prove the trigger, not `user_roles` RLS, is what refuses. | The gate-test implementer adds a positive control that isolates the trigger. |

## Left open for the owner

OD-8 (deploy after the T1 and F1 fix, or accept with a ledger row); O138 until 2027-01-31; T1 and F1 as their own fix; Authorization 3 to build revision 9.
