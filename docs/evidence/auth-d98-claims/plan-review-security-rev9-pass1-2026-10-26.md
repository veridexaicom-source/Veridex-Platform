# AUTH-D98 revision 9 plan review: Security Reviewer, pass 1

- **PR:** 760, plan commit `bbbe222a33c69968511c8d76d5007984386071fc`
- **Role:** Security Reviewer, a fresh session separate from the author and the Reviewer (lean guide 2A.2)
- **Date:** 2026-10-26
- **Verdict:** APPROVE WITH FIXES. The reset closes the sequential R1 remainder, but not the race (Q1), and the trigger's semantics need pinning (Q2).

## Findings

| ID | Severity | Finding | Fix asked |
| --- | --- | --- | --- |
| Q1 | Medium | The check-then-write race (T2) survives: a tenant set whose check passes before a promotion commits writes `internal` after the reset. | Check inside `Set`'s transaction after `FOR UPDATE` on the user; test `tenant_clearance_promotion_race`; state the lock rule in C1. |
| Q2 | Low | Trigger semantics unpinned: a BEFORE trigger fires on `ON CONFLICT DO NOTHING`; a name match counts a tenant row; a Go-side reset misses direct SQL; a silent no-op on an unreadable user. | AFTER INSERT row trigger keyed on the system role ID that raises on failure; raw-SQL and superuser test cases. |
| Q3 | Low | "By a superadmin" really means "by anyone passing `AdminGuard`" (T1): a tenant role named `admin`, once assigned, passes it. Not made worse by revision 9. | Make the T1 fix a precondition of Authorization 2, or qualify C1. |
| Q4 | Info | C1 describes the same-granter refusal (PR41) as in force; O138 accepts it is not. | Cite O138. |
| Q5 | Info | A group-held `tenant-admin` is not a tenant admin under C1; no reset applies, and no escalation follows. | Define "tenant admin" as a direct system row; add a group case. |
| Q6 | Info | The reset leaves no audit trace of the lowered levels. | Record them in the role-assign audit entry. |

## Attacks tried and blocked

Other ways to become a tenant admin (only `AdminGuard` `AssignRole` and the ops-script SQL; provisioning, SCIM, SSO and invite assign only `user`); a tenant-owned `tenant-admin` row; role renames and a re-created system role; `ON CONFLICT` re-assignment with an AFTER trigger; assignment before and after levels are set; promotion and set in one transaction (no such path); demote then re-promote; the reset as a DoS or epoch pump (AdminGuard-only, lowers access); restores; F1 (no interaction if keyed on the system row ID). RLS scope is VERIFIED not to block the trigger.

## Left open

043's behaviour is unproven until built (Authorization 3); T1, F1 and S1's production check; O138 until 2027-01-31; superuser trigger bypass (`session_replication_role`) accepted, not tested.
