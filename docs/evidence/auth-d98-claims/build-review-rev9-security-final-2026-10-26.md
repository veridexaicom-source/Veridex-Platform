# AUTH-D98 revision 9 build review: Security Reviewer, final pass

- **PR:** 761, head `9ca4bc117b1769f5cf682a87a3b4d04b65942fa5` (CI green)
- **Role:** Security Reviewer, final full-context pass, in a fresh session separate from the builder, the gate-test implementer, the Reviewer and every earlier pass (lean guide 2A.5)
- **Date:** 2026-10-26
- **Verdict:** APPROVE. No way found to become a tenant admin while keeping tenant-set levels; the round-1 fixes hold.

## First-pass items

| ID | Status |
| --- | --- |
| S9-1 | Closed for 043: all four functions end their `search_path` with `pg_temp`; functions and operators are never looked up there, and `auth_app` cannot create objects in `public`. The 042 helper 043 calls remains (T9-2). |
| S9-2 | Closed: `Set` applies `TargetNotTenantAdmin`; the only `SetForTarget` callers are the two handlers, each with the right rule. |
| R9-2 | Closed, no check lost: both refusals run inside `SetForTarget` after the user lock. |
| Info (404) | No enumeration: the route is behind `AdminGuard`, and user existence is already visible to that caller. |
| Info (reads outside the lock) | Open, accepted, older than revision 9. |

## New findings

| ID | Severity | Finding | Recommended fix |
| --- | --- | --- | --- |
| T9-1 | Low / info | `SetForTarget` with a rule value outside the two named ones matches no case and writes with no tenant-admin check; only in-module Go code can do this, and none does. | A `default:` case that returns an error. |
| T9-2 | Info | 042's `auth_bump_revocation_epoch` has no `pg_temp` last; a raw-SQL session's temp `user_clearances` could absorb a demotion's epoch rise. Within the application's trust boundary (`auth_app` has full DML on the table). | Align 042's functions in a later migration. |
| T9-3 | Info | No gate test pins `Set`'s strict default. | One gate case from the gate-test implementer. |
| T9-4 | Info | A superadmin renaming or deleting the system `tenant-admin` role makes every `user_roles` write fail (widens R9-4). | Record with R9-4, or block rename and delete of system roles. |

## Attacks tried and blocked

Every promotion path in both orders against `SetForTarget` (admin assign, raw insert, `UPDATE SET role_id`, `UPDATE SET user_id`, `ON CONFLICT` re-assign); turning another role into the system `tenant-admin`; tenant-owned and group-held `tenant-admin`; hiding the target's role row from the check; lock order (no cycle); READ COMMITTED snapshots after lock waits; trigger behaviour on legitimate writes (early return, cascades, raise on blocked upsert, no inlining); the one-time reset; `AssignToUserAuditingReset`; revision 8 regressions (none).

## T1 and F1

No new path for T1: a promotion by an `admin`-role holder is reset, and the platform set stays capped and alerted. F1 is unchanged: a legacy tenant-owned `tenant-admin` row's holder could carry tenant-set levels and still be reported to hitl by name, within F1's scope.

## Left open

O138; T1, F1 and `seed-admin.sh`; R9-1; row O141 (owner merge); T9-1 to T9-4; deployment (Authorization 2 with 042 and 043, OD-8).
