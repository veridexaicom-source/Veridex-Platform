# AUTH-D98 revision 9 build review: Security Reviewer, first pass

- **PR:** 761, head `452741595184cd7a497e01128f08e10dbf720746`
- **Role:** Security Reviewer, a fresh session independent of the builder, the gate-test implementer and the Reviewer (lean guide 2A.5)
- **Date:** 2026-10-26
- **Verdict:** APPROVE WITH FIXES. No way found to become a tenant admin while keeping tenant-set levels.

## Findings

| ID | Severity | Finding | Fix asked |
| --- | --- | --- | --- |
| S9-1 | Low | Migration 043's functions set `search_path = pg_catalog, public`; `pg_temp` is still searched first for tables, so a session's own temp `roles` or `users` table could skip the reset. Only a raw-SQL writer who could already write `user_clearances` gains anything. | `SET search_path = pg_catalog, public, pg_temp`, as migration 033 does, on every function; optionally schema-qualify. Before 043 is released. |
| S9-2 | Low / info | The exported `ClearanceStore.Set` skips the C1 tenant-admin rule (`TargetAny`); no production code calls it. A future caller would bypass C1. | Remove or unexport it. |
| Info | Info | `AssignRole` returns 500 with the error text when the user does not exist; 404 would be cleaner. | - |
| Info | Info | The granter's limit and the audit's `before` levels are read outside the lock (older than revision 9); the audit's "from" values can be stale under a race. | - |

## Attacks tried and blocked

Admin `AssignRole`; raw SQL as `auth_app` (insert, `UPDATE SET role_id`, `UPDATE SET user_id`, `ON CONFLICT DO UPDATE`, COPY) under tenant and platform scope; savepoint rollback; set and promote in one transaction (both orders); TRUNCATE (not granted); disabling triggers (owner or superuser only); deferred constraints; the ops and seed scripts; a tenant-owned `tenant-admin` row; a group-held `tenant-admin`; a NULL role lookup as a denial of service (the `shared_catalogue` policy has no scope condition; unrelated assignments return before the user read); the lock order against `SetForTarget` (no cycle; no REPEATABLE READ or SERIALIZABLE caller); the demotion lock under cascades; migration 043's one-time reset (also lowers system superadmins holding `tenant-admin`, fail-safe); `AssignToUserAuditingReset` (approver refusal first, savepoint in a ctx transaction, audit carries only the role ID and level names); revision 8 regressions (none).

## T1 and F1

Revision 9 does not interact with either. T1 is still live and widens who can use the O138 promote-then-set gap; F1 is untouched, and the ID-keyed trigger correctly ignores a tenant-owned `tenant-admin` row.

## Left open

Raw-SQL writers as `auth_app` can write `user_clearances` directly (the application's trust boundary); O138; T1, F1 and `seed-admin.sh`; R2 (now row O141, pending the owner's merge); deployment (Authorization 2).
