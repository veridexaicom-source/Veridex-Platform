# AUTH-D98 revision 9 build evidence

- **Plan:** AUTH-D98 revision 9, approved at `7cb3fbb0442badb603ed878827670855312102dd` (PR 760).
- **Role:** builder (Tier A, lean operating guide 2A.4), Claude Opus 5.5, session `97954d89-50f7-489e-b094-a30ebf436a60`.
- **Date:** 2026-10-26

## Authority

Owner approval and Authorization 3, typed in an interactive turn of this session and recorded at 2026-10-26T17:52Z (PR 760 comment):

> I approve plan AUTH-D98 revision 9 in PR 760 at 7cb3fbb0442badb603ed878827670855312102dd. I authorize building AUTH-D98 revision 9: migration 043, the clearance-endpoint changes and their tests in services/auth-service, local and CI only, no cluster writes and no secret reads, valid until 2026-11-02.

## What was built

| Plan item | Built |
| --- | --- |
| C1 reset on promotion | Migration 043: `trg_user_roles_tenant_admin_reset`, an `AFTER INSERT OR UPDATE OF user_id, role_id` row trigger on `user_roles`. It is keyed on the system role's ID (`auth_system_tenant_admin_role_id()`), locks the user row `FOR KEY SHARE` before writing (N1), resets both levels to `public`, raises the epoch, and raises an error if it cannot read the user or write the row. It returns before the user read for any other role (N4). An `UPDATE` moving a row off `tenant-admin` raises the old holder's epoch (N4). |
| N1 demotion lock | Migration 043 replaces 042's `user_roles` removal function so it also locks the user row `FOR KEY SHARE` before raising the epoch. |
| P2, N2 one-time reset | Migration 043 sets platform scope, then resets every current holder of the system `tenant-admin` role who has a clearance row, raising each epoch. |
| C1 checks under the lock | `ClearanceStore.SetForTarget` checks the tenant-admin rule after locking the user row `FOR UPDATE`, inside the write transaction. The tenant endpoint passes `TargetNotTenantAdmin` (403 `target-is-tenant-admin`); the platform endpoint passes `TargetTenantAdmin` (403 `target-refused`). The handlers' separate pre-checks are removed. `Set` keeps its old signature and checks no rule; the clearance endpoints do not use it. |
| Q6 audit | `RoleStore.AssignToUserAuditingReset` locks the user row, reads the levels, and assigns; `AdminUserHandler.AssignRole` records `clearance_reset_from` and `max_assignable_reset_from` when a new system `tenant-admin` row was assigned. Direct SQL and the one-time reset leave no audit entry; both only lower access. |
| N3 expected result | A demotion racing a platform set ends as the sequential "set, then demote": the levels persist and the epoch rises. Demotion does not reset levels. |

## Local checks

- `go build`, `go vet` (with and without `-tags integration`) and unit tests pass. `TestVerifyPasswordConstantTime_NoTimingOracle`, a timing test of untouched code, failed once, as before.
- On a fresh Postgres 16 with the CI roles: the `internal/store`, `internal/service`, `internal/handler`, `internal/middleware` and `internal/router` integration suites pass, including every existing AUTH-D98 gate test and the migration-down test (which now runs 043's down migration).
- A builder probe (not a gate test), in a rolled-back transaction as the owner role: a plain user at `internal`/`internal`, epoch 0, is promoted (`public`/`public`, epoch 1), re-assigned the held role (no change), then demoted (epoch 2).

## Owed

- Gate tests from an independent gate-test implementer: `tenant_clearance_target_tenant_admin_refused`, `tenant_clearance_promotion_race` (both orders, the `UPDATE` case, and the platform mirror with the N3 result), `tenant_admin_promotion_resets_levels` (every case in annex section 2, including a control that the trigger, not RLS, refuses an unreadable user) and `migration_043_resets_existing_tenant_admins` (as the migration role, at least one fixture row reset).
- Tier A build review (2A.5).
- Deployment: Authorization 2, with 042 and 043 together, and OD-8.

## Gate tests (2026-10-26)

Commit `5901b219` (one file, `internal/service/auth_d98_rev9_integration_test.go`) by subagent `agent-a9ac93a62185e3525`, a fresh general-purpose agent spawned by the builder session (not a fork), on `claude-opus-5-5` (model IDs counted in its transcript). Whether a subagent of the builder session is independent enough for 2A.4 is the owner's decision (build review R2 on PR 758, still open).

- Tests: the promotion race (insert and `UPDATE ... SET role_id`, both orders, ordered by `pg_blocking_pids`), the platform demotion race (N3 result), 11 promotion-reset cases as `auth_app`, and the migration 043 one-time reset on a scratch database as the non-superuser owner. 28 of 28 `TestAuthD98*` pass; the new tests also pass under `-race` (Linux container).
- Mutations caught: the check before the user lock; the reset removed; the N1 lock removed (update path); the demotion lock removed; 043's `set_config` removed; the audit fields removed; the N4 epoch rise removed; the unreadable-user raise removed. Not caught by design: removing the N1 lock on the insert path, where the foreign-key check takes it.
- No production defect. Noted, outside this unit: `services/auth-service/scripts/seed-admin.sh` matches role names in every tenant (`r.name IN (...)` with no tenant filter), so with platform scope or as the superuser it could attach a tenant-owned role named `superadmin` or `tenant-admin`. It belongs with the T1/F1 role-authority fix.
