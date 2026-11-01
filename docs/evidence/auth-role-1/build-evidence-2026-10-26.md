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

## Pass 1 fixes (2026-10-28)

Builder session `44b92f67-8281-46d2-a29c-77e9a4bbb245` (Claude Opus 5.5), started by the owner, under Authorization A. It took no part in the earlier build, gate tests or reviews. It fixed production code only, in `b7fd58059210af06181dc2846eb6db89c39d2950`.

| Finding | Status | What changed |
| --- | --- | --- |
| B1-S2 (medium) | Fixed in `b7fd5805`, gated in `590f8650` | New `store.GrantsInTenant`: `IssuableInToken` and `assignableAcrossTenants`, the R3 rule. Both mint loops and `GetUserPrincipal` use it, so a legacy cross-tenant `user_roles` row counts only if it is a system-tenant `is_system` row. |
| B1-S4 / B1-R8 (low) | Fixed in `b7fd5805` | Admin group `AddRole` and admin user `AssignRole` answer 404 for an unknown group or role (`ErrGroupNotFound`, `ErrRoleNotFound`) and log other errors through `WriteProblemLogged`, so no internal text reaches the client. `ErrCrossTenantRole` still names the role; these routes are superadmin-only. |
| B1-S6 (info), nearby | Fixed in `b7fd5805` | The `AssignRole` doc comment no longer says any tenant's role may be assigned. |
| B1-S3 (low) | Not changed | R1 asks only to drop the derived scope, and R3 filters only the principal endpoint. Filtering the `roles` claim too would add behaviour the plan does not ask for. No consumer in this repository gives a platform name in `roles` any authority. This stays the owner's call for a later plan. |
| B1-R2 (low) | Gated in `590f8650` | `TestAuthRole1_ARG3_ForcedVictimSoftDeleteAndInsert`: a `forced_victim` case for each of `TenantStore.SoftDelete` and `TenantStateStore.Insert`, 3 runs each. |
| B1-R3 (low) | Gated in `590f8650` | `names_refused`: a create refusal other than 422 now fails the test, on both create paths. |
| B1-R5 (low) | Already corrected | `d36b9f3c` corrected the CI-time line in the gate-test record. |
| B1-R1, B1-S1 (medium, independence) | Open, owner | The owner starts the next Reviewer and Security Reviewer sessions directly. This session started no reviewer. |
| B1-R4, B1-R6, B1-R7, B1-R9 to B1-R11, B1-S5 | Not changed | Info items; none was asked in this round. |

**Gate-test implementer (row O141):** subagent `a8150002db1da6084` of this builder session. Model: Claude Opus 5.5. It is a fresh agent, not a fork, and worked from a written brief and the repository in its own worktree. Commit: `590f86506f8e46fff7e47edbd94b47ada1af4b43`, which touches only the three `auth_role1_g*_integration_test.go` files. The builder fast-forwarded to it unchanged and never edited it. Its mutation proofs:

| # | Mutation | Case | Result |
| --- | --- | --- | --- |
| M7 | `IssuableInToken` in place of `GrantsInTenant` in `GenerateImpersonationTokenPair` | `TestAuthRole1_ARG1_LegacyCrossTenantRowGrantsNothing` | FAIL (`foreign-editor` in roles and `foreign-editor:read` in scopes) |
| M8 | The same change in `GetUserPrincipal` | the same case | FAIL (the principal lists `foreign-editor`) |
| M9 | No retry in `TenantStore.SoftDelete` | `ForcedVictimSoftDeleteAndInsert/TenantStore.SoftDelete` | FAIL (3 of 3 runs, 40P01) |
| M10 | No retry in `TenantStateStore.Insert` | `ForcedVictimSoftDeleteAndInsert/TenantStateStore.Insert` | FAIL (3 of 3 runs, 40P01) |
| M11 | Admin create answers 500 for `ErrInvalidRoleName` (the reviewer's X4) | `NamesRefused/create/admin_handler` | FAIL (19 names) |

Locally the new cases add about 7.5 s without `-race`.

**Runs** (builder's own containers on ports 17432, 17379, 17025 and 17825, at the CI image digests, with the CI roles and migrations run as `authuser`):

- At `b7fd5805`: `go vet` with both tag sets passes, unit tests pass, and `go test -tags integration -count=1 -p 1 ./...` gives EXIT=0 (`internal/service` 342 s).
- At `590f8650`, on a freshly migrated database:
  - `go vet` with both tag sets passes.
  - `go test -tags integration -count=1 -p 1 ./...` gives EXIT=0 (`internal/service` 408 s).
  - Unit tests pass, except the known timing-flaky `TestVerifyPasswordConstantTime_NoTimingOracle`. That test is in `internal/auth`, which this branch does not change. It fails only when packages run in parallel, and passed 3 of 3 runs on its own.

## Pass 2 fixes (2026-10-28)

Same builder session (`44b92f67`), under Authorization A. The request came as a message relayed by session `b6362862` (`veridex-platform-01`), which said the owner had asked it to pass it on. That is the session that committed the original gate tests (see B2-R5). A relay carries no owner authorization (AGENTS.md Section 16). This work needed none beyond Authorization A: production code within R3, local and CI only.

Pass 2 records: `build-review-reviewer-pass2-2026-10-28.md` and `build-review-security-pass2-2026-10-28.md`. They were copied unchanged from that session's scratchpad (checked with `cmp`). The implementer briefs for both passes are kept as `gate-impl-brief-pass1-2026-10-28.md` and `gate-impl-brief-pass2-2026-10-28.md` (B2-R6).

| Finding | Status | What changed |
| --- | --- | --- |
| B2-R1 = B2-S1 (medium) | Fixed in `373f0f37f57062413d5a61194662ef5b6bb0f6ae`, gated in `d7aad62c` | `PermissionStore.GetUserPermissions` (ForwardAuth `X-Roles`, `/v1/rbac/check`, `/v1/rbac/permissions`) keeps a role-derived permission only when the role belongs to the user's tenant or is a system-tenant `is_system` row, on both the `user_roles` and the `group_roles` branch. This is the R3 rule of `assignableAcrossTenants`. The direct `user_permissions` branch is unchanged. The RBAC cache key (`rbac_generation`) is not bumped by writes to `roles` or `users`. No API path changes a role's `tenant_id` or `is_system`, or a user's `tenant_id`, so the key stays sound; a raw-SQL change to those columns would wait for the next generation bump. |
| B2-R2 (low) | Gated in `d7aad62c` | `LegacyCrossTenantRowGrantsNothing` also holds a system-tenant non-`is_system` row and checks login, impersonation and the principal. |
| B2-R3 (low) | Gated in `d7aad62c` | `TestAuthRole1_AssignRoleUnknownRoleOrGroup404`: unknown role (user and group) and unknown group give 404, with no SQLSTATE or `pgx` text. |
| B2-R4 (info) | Noted, owner | The S1 count (OD-2) already counts these rows. |
| B2-R5, B2-S4 (info, process) and B1-R1, B1-S1 | Open, owner | This builder started no reviewer. |
| B2-R6 (info) | Done | The briefs are kept (above). |
| B2-S2, B2-S3 (info) | Not changed | Comment drift and the CI flakes in the isolated-k3s jobs. Neither was asked in this round. |

**Gate-test implementer (row O141):** subagent `a47a2ea8c8a4e3bc7` of this builder session. Model: Claude Opus 5.5. It is a fresh agent, not a fork, and worked from the written brief `gate-impl-brief-pass2-2026-10-28.md` in its own worktree. Commit: `d7aad62cf53cf86c05de1a2dead125cdd9688ea6`, which touches only `auth_role1_g1_integration_test.go` and `auth_role1_misc_integration_test.go`. The builder fast-forwarded to it unchanged. New and changed cases: `TestAuthRole1_ARG1_LegacyCrossTenantRowGrantsNoPermission`, `TestAuthRole1_ARG1_LegacyCrossTenantRowGrantsNothing` (extended) and `TestAuthRole1_AssignRoleUnknownRoleOrGroup404`. Its mutation proofs:

| # | Mutation | Result |
| --- | --- | --- |
| M12 | Owner condition dropped from the `user_roles` branch of `GetUserPermissions` | The direct case fails (`X-Roles` carries it, rbac/check allows it); the group case still passes |
| M13 | Owner condition dropped from the `group_roles` branch | The group case fails; the direct case still passes |
| M14 | `OR (r.tenant_id = $2 AND r.is_system)` changed to `OR r.tenant_id = $2` | Both cases fail |
| M15 (Y1) | `GrantsInTenant` admits any system-tenant row | `LegacyCrossTenantRowGrantsNothing` fails on login, impersonation and the principal |
| M16 (Y2) | `GenerateTokenPair` back to `IssuableInToken` | The login assertion fails |
| M17 (Y3) | Group `AddRole` 404 branch removed | Both group cases fail (500) |
| M18 (Y4) | User `AssignRole` unknown-role 404 branch removed | The user case fails (500) |

Locally the new cases add about 1 s without `-race`.

**Runs** (builder's own containers, as in pass 1):

- At `373f0f37`: `go test -tags integration -count=1 -p 1 ./...` gives EXIT=0 (`internal/service` 303 s).
- At `d7aad62c`, on a freshly migrated database: `go vet` with both tag sets passes, `go test -count=1 ./...` passes (every package), and `go test -tags integration -count=1 -p 1 ./...` gives EXIT=0 (`internal/service` 302 s).

## Owed

- Gate tests: delivered (`gate-tests-2026-10-28.md`, and `590f8650` above).
- Tier A build review (2A.5): the pass 3 Reviewer and Security Reviewer passes on the pass 2 head, in sessions the owner starts directly (B1-R1, B1-S1).
- Before deploy: the S1 count (OD-2, its own authorization); deployment under Authorization 2 with AUTH-D98 (042, 043 and 044 together).
