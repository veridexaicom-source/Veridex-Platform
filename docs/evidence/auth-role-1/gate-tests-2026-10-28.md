# AUTH-ROLE-1 gate tests

- **Plan:** AUTH-ROLE-1 revision 3, approved at `943fb9c529b475912864c2cceb781aea9a07c180` (PR 763).
- **Role:** gate-test implementer (lean operating guide 2A.4, ledger row O141). Test files only.
- **Date:** 2026-10-28

## Who wrote the tests (O141)

| Agent | Model | Started by | Work |
| --- | --- | --- | --- |
| Subagent `a909a96278561d793` of builder session `97954d89-50f7-489e-b094-a30ebf436a60` | Claude Opus 5.5 | The builder session, as a fresh agent (not a fork) with a written brief, 2026-10-26 | Wrote the tests below in the builder's worktree. It stopped at a usage limit before its full run, mutation proofs and commit. Nothing was pushed. |
| Session `b6362862-8c75-4d1a-8ccb-ca3e4b6bfa02` | Claude Opus 5.5 | The owner, 2026-10-28 | A fresh session that had not built AUTH-ROLE-1. It took the first agent's files unchanged, ran the full suite and the mutation proofs, and committed them. It later briefed and started the builder subagent for the D1/D2 fix, and the Reviewer and Security Reviewer pass-1 subagents; both reviewers found that this breaks role independence (B1-R1, B1-S1, open for the owner). |

The builder never edited these tests. Gate-test commit: `9cb52c68fd03569cc04c65018a43aaba220d6c29` (`test(auth): gate tests for AUTH-ROLE-1`).

## Hand-off check (B1-R11)

Each of the ten files in `9cb52c68` has the same git blob hash as the first agent's uncommitted file in the builder worktree (`git hash-object`, checked 2026-10-28), and those files were last modified on 2026-10-26 at 19:24 local time, before this session started. The files were committed unchanged.

## Files

- `internal/service/auth_role1_env_integration_test.go` (helpers)
- `internal/service/auth_role1_g1_integration_test.go`: AR-G1 `admin_named_tenant_role_not_platform_admin`, `principal_filters_by_row`, `tenant_admin_notification_by_row`, `cross_tenant_role_assignment_refused`, `forward_auth_x_roles_parse`, `seed_scripts_system_rows_only`
- `internal/service/auth_role1_g2_integration_test.go`: AR-G2 `names_refused`, `system_role_update_and_delete_refused`
- `internal/service/auth_role1_g3_integration_test.go`: AR-G3 `suspension_deadlock`, `ensure_state_changed_after_retry` (AR-C5), `migration_044_function_bodies`
- `internal/service/auth_role1_misc_integration_test.go`: `set_for_target_unknown_rule_refused`, T9-3 `Set` strict default, `assign_role_unknown_user_404`, AR-C7
- `internal/middleware/auth_role1_guards_test.go`, `internal/store/auth_role1_names_test.go`: unit tests for the guards and name rules
- `internal/service/auth_d98_g4_epoch_integration_test.go`: AD-G4 `system_role_deletion` rewritten to delete a non-system role held in two tenants, seeded with raw SQL (AR-P1, AR-C8)
- `internal/service/auth_d98_review_integration_test.go`, `auth_d98_g1_clearance_integration_test.go`: F9-2 mutation comments

## Runs

Local Postgres 16, Redis 7 and Mailpit at the CI image digests; `auth_app` is `NOSUPERUSER NOBYPASSRLS NOINHERIT`, migrations run as the non-superuser owner, as in CI.

- `go vet ./...` and `go vet -tags integration ./...`: clean.
- Full `go test -tags integration -count=1 -p 1 ./...` at `9cb52c68`: one failure, AR-G2 `names_refused` on the admin create path (defect D1 below). Every other test passed, including the rewritten AD-G4.
- The new tests with `-race` (golang:1.26.0 container): no data races; they add about 170 s locally. Corrected after review (B1-R5): on CI at `d3e55764` the `internal/service` package took 28.4 of its 40 minutes under `-race`, and the job 32m45s.

## Mutation proofs

Each mutation was applied to one production line, the gate test run, and the file restored with `git checkout`; `git diff` on non-test files was empty afterwards.

| # | Mutation | Gate test | Result |
| --- | --- | --- | --- |
| M1 | `AdminGuard` admits any `admin:` prefix | `TestAuthRole1_AdminGuardExactScopeOnly` | FAIL (admitted `admin:read`, `admin:tenants`, `admin:**`) |
| M2 | Issuance skip for platform scope names removed (both mint paths) | AR-G1 `AdminNamedTenantRoleNotPlatformAdmin` | FAIL (`admin:read` in both token pairs) |
| M3 | `ValidPermissionFields` bypassed in `PermissionStore.Create` | AR-G2 `names_refused/permission_fields` | FAIL (`read,admin:*`, `x,admin`, `service` created) |
| M4 | R5 check removed from `RoleStore.Delete` | AR-G2 `SystemRoleUpdateAndDeleteRefused` | FAIL (system rows deleted, 204) |
| M5 | `deadlockAttempts = 1` | AR-G3 `SuspensionDeadlock` | FAIL (suspension rolled back by 40P01) |
| M6 | `TenantGuard` admits any `admin:` prefix | `TestAuthRole1_TenantGuardCrossTenantExactScopeOnly` | FAIL (`admin:read` crossed tenants) |

## Defects found in the build

- **D1 (fails AR-G2):** `RoleStore.Create` kept a system-tenant exception for reserved names, so `/v1/admin/roles`, which creates in the system tenant, accepted ` Tenant-Admin `, fullwidth `ｔenant-admin` and `tenant` + U+200D or U+200C + `-admin` (201). R2 has no such exception. The rows granted nothing, because authority needs the system `is_system` row (R1, `IssuableInToken`).
- **D2:** `AdminRoleHandler.Create` answered 500 `create-failed` with the internal error text for `ErrInvalidRoleName`, instead of 422.

## Builder fix and the follow-on test change

- **Builder fix `d969770bdea0c395926bdc7b413054559632d5d1`:** a fresh builder subagent (`a1427ad91ec262106`, Claude Opus 5.5), started by this session with a written brief under Authorization A, changed production code only:
  - `RoleStore.Create` now refuses reserved names in every tenant (D1);
  - `AdminRoleHandler.Create` maps `ErrInvalidRoleName` to 422 (D2).
  It found that no caller needs the old exception: the internal callers create only `user`.
- **Implementer commit `921ae619`:** the T-14c test `TestRoleStore_Create_AllowsReservedNamesInSystemTenant` asserted the exception R2 removes. It is now `TestRoleStore_Create_RefusesReservedNamesInSystemTenant`, which requires `ErrReservedRoleName` in the system tenant, including spellings the UNIQUE constraint does not catch. Restoring the exception fails it and AR-G2.

Two builder sessions touched production code: the original builder (`97954d89`) and the fix subagent. Neither edited a test file.

## Final run at `921ae619`

`go vet` (both tag sets), `go test -count=1 ./...` and `go test -tags integration -count=1 -p 1 ./...`: every package passes, all AUTH-ROLE-1 and AUTH-D98 gates included.

## Still owed

Tier A build review (2A.5) by a fresh Reviewer and Security Reviewer; the S1 count (OD-2, its own authorization); deployment under Authorization 2 with AUTH-D98.
