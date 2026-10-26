# AUTH-ROLE-1 build evidence

- **Plan:** AUTH-ROLE-1 revision 3, approved at `943fb9c529b475912864c2cceb781aea9a07c180` (PR 763); file `docs/evidence/auth-role-1/plan.md` (blob `f928dcd7`).
- **Role:** builder (Tier A, lean operating guide 2A.4), Claude Opus 5.5, session `97954d89-50f7-489e-b094-a30ebf436a60`.
- **Date:** 2026-10-26

## Authority

Owner approval and Authorization A, typed in an interactive turn of this session and recorded at 2026-10-26T22:27Z (PR 763 comment):

> I approve plan AUTH-ROLE-1 revision 3 in PR 763 at 943fb9c529b475912864c2cceb781aea9a07c180, with OD-1 and OD-2 accepted. I authorize building AUTH-ROLE-1 (Authorization A): R1 to R9 in services/auth-service (code, migration 044, scripts, tests) and the SQL generator in scripts/VeridexAuthOps.psm1, local and CI only, no cluster writes and no secret reads, valid until 2026-11-02.

## What was built

| Item | Built |
| --- | --- |
| Name rules | `internal/store/role_names.go`: one `NormalizeRoleName` (NFKC, default-ignorable code points removed, Unicode case fold, white-space trim) for every name check; `IsPlatformScopeName`, derived from `model.IssuedScopes` (`internal/model/scopes.go`, the constants the mint uses) minus `user`, plus any `:`; `ValidPermissionFields` (the two regexes, resource type not a platform scope name). `golang.org/x/text` becomes a direct dependency. |
| R1 | `AdminGuard` and `TenantGuard` admit only `model.ScopeAdminAll`. Both mint paths skip the derived `<name>:read` scope for platform scope names. |
| R2 | `RoleStore.Create` and a name-changing `Update` refuse reserved names, platform scope names and Cc or Cf characters (ZWNJ and ZWJ allowed); handlers answer 422. `PermissionStore.Create` refuses fields that break the rules (422 on both create paths). |
| R3 | The principal endpoint reports only names `IssuableInToken` admits that are not platform scope names. The tenant-admin notification lookup is `GetUserIDsBySystemRole` (system tenant, `is_system`). User and group role assignment refuse another tenant's role unless it is a system-tenant `is_system` row (422 `cross-tenant-role`). |
| R4 | `seed-admin.sh` and `Get-VxSuperadminCreateSql` match the system tenant's `is_system` rows literally and end with a check that divides by zero, so `ON_ERROR_STOP` fails the run, unless the admin holds both roles. |
| R5 | `RoleStore.Update` and `Delete` refuse any `is_system` row (`ErrSystemRole`, 422); no database trigger. |
| R6 | `SetForTarget` refuses an unknown rule. |
| R7 | Migration 044 re-creates `auth_level_rank`, `auth_user_clearances_tenant_check`, `auth_bump_revocation_epoch`, `auth_users_epoch_trigger` and `auth_tenants_epoch_trigger` from their 042 bodies with only `search_path` changed; the tenants trigger locks the tenant's users `FOR KEY SHARE ORDER BY id` and upserts in that order in one statement. 043's functions are untouched. The down migration restores 042's text. |
| R8 | `retryOnDeadlock` (`internal/store/db.go`) retries a store-opened transaction up to three times on 40P01, and runs once inside a caller's transaction. It wraps `TenantStore.Update` and `SoftDelete`, `TenantStateStore.Insert` and `TransitionAtomic` (which re-runs the advisory lock, latest read and `decide`). `EnsureState` resets `changed` on every `decide` (AR-Q15, AR-C5). |
| R9 | Role assignment reads the user first, so an unknown user is 404 for every role; a `user_roles_user_id_fkey` violation also maps to 404. |
| AR-Q13 | ForwardAuth drops any permission that fails `ValidPermissionFields` from `X-Roles`. |

## Local checks

- `go build`, `go vet` (with and without `-tags integration`) and unit tests pass, except `TestVerifyPasswordConstantTime_NoTimingOracle`, the known timing-flaky test of untouched code.
- On a fresh Postgres 16 with the CI roles: the `internal/store`, `internal/service`, `internal/handler`, `internal/middleware`, `internal/router` and `cmd` integration suites pass, except one case, as the plan predicted (AR-P1): AUTH-D98 gate AD-G4's `system_role_deletion` deletes an `is_system` role and now gets 422. The builder does not edit gate tests; the gate-test implementer rewrites it.

## Owed

- Gate tests from an independent gate-test implementer (row O141): AR-G1 to AR-G3, every case in the plan's abuse list, the AD-G4 rewrite, T9-3, F9-2, and the carried items AR-Q13, AR-Q14/AR-C6, AR-Q15/AR-C5 and AR-C7.
- Tier A build review (2A.5).
- Before deploy: the S1 count (OD-2, its own authorization); deployment under Authorization 2 with AUTH-D98 (042, 043 and 044 together).
