# Auth Service role authority by row, not by name (Tier A short plan)

| Field | Value |
| --- | --- |
| Plan | `AUTH-ROLE-1`, revision 3, `DRAFT`. This plan authorizes nothing |
| Tier | A (lean operating guide Section 2A): authorization, RBAC, an `AGENTS.md` Section 12 trigger (auth) |
| Author | Planner session `97954d89-50f7-489e-b094-a30ebf436a60`, Claude Opus 5.5, 2026-10-26, on `origin/main` `ee6301c8` |
| Unit | An additive change to unit 51 (Auth Service, `services/auth-service`) |
| Source | Build review findings T1 and F1 (PR 758), the `seed-admin.sh` note (PR 761) and the AUTH-D98 revision 9 follow-ups R9-1, T9-1 to T9-4 and F9-3 (`docs/evidence/auth-d98-claims/build-evidence-rev9-2026-10-26.md`) |
| Revisions | Revision 2 fixes plan review findings AR-P1 to AR-P8 and AR-Q1 to AR-Q9. Revision 3 fixes the confirm-pass findings AR-C1 to AR-C4 and AR-Q10 to AR-Q12, on the owner's choice of one more revision and one more confirm per reviewer (2026-10-26) (`docs/evidence/auth-role-1/`) |

## What changes and why

Today the Auth Service grants some authority by a role's name, wherever the row lives (`VERIFIED` on `ee6301c8`). Every login and impersonation token turns a role name into a scope `<name>:read` (`internal/service/token_service.go`), and `AdminGuard` admits any scope starting with `admin:` (`internal/middleware/admin.go`). So a tenant role named `admin`, once a superadmin assigns it, makes its holder a platform admin (T1). The principal endpoint returns role names unfiltered to the hitl service (F1), the tenant-admin notification lookup matches `tenant-admin` in any row (T3), `seed-admin.sh` attaches roles named `superadmin` or `tenant-admin` from any tenant, and a superadmin can delete the version-1 system `superadmin` role, which locks out every platform admin.

Two name classes are used below. **Reserved names** are today's `reservedRoleNames` (`superadmin`, `tenant-admin`, the D98 names); they keep their AUTH-D98 meaning, including the ingestion exchange block. **Platform scope names** are new: a normalized name that is `admin`, `service` or `processing-authorization` (the prefixes of scopes the service issues, except the intended per-tenant `user`), or that holds `:`. They are a separate predicate, so a legacy tenant row with such a name does not block that tenant's ingestion exchange (AR-Q2). The list is derived from the same constants the token mint uses, so a new issued scope joins it. Every name check (reserved names, platform scope names, the issuance skip, the principal filter, R2) uses one normalization function: NFKC, Unicode case folding and trimming of Unicode white space (AR-Q11, AR-C4).

| Item | Change |
| --- | --- |
| R1 Platform admin | `AdminGuard` and `TenantGuard`'s cross-tenant check admit only the exact scope `admin:*` (the unissued `admin:tenants` is dropped). `admin:*` comes only from a direct row on the system tenant's `is_system` `superadmin` role, as today. Both mint paths, `GenerateTokenPair` (login, refresh, SSO, MFA) and `GenerateImpersonationTokenPair`, skip the derived `<name>:read` scope for every platform scope name |
| R2 Names | Role create, and a rename that changes the name, refuse reserved names and platform scope names, and names holding a control or format character (Unicode Cc or Cf, except ZWNJ and ZWJ, U+200C and U+200D, which Persian and Indic names use). Other Unicode letters stay allowed: since authority now comes from rows, a lookalike name grants nothing. Permission create (tenant and admin) requires `resource_type` to match `^[a-z][a-z0-9_-]*$` and not be a platform scope name, and `action` to match `^[a-z0-9][a-z0-9_:-]*$` (seeded actions such as `1:approve` keep working). That refuses `,`, `*`, white space and `admin`, so every element of ForwardAuth's comma-joined `X-Roles` is exactly one `<resource>:<action>` and none starts with `admin:` or reproduces an issued scope (AR-Q3, AR-Q10, AR-C1) |
| R3 Principal, notification, assignment | The principal endpoint returns only names that `store.IssuableInToken` admits and that are not platform scope names. The tenant-admin notification lookup matches the system `tenant-admin` row (system tenant, `is_system`). Admin role assignment (user and group) refuses a role owned by another tenant, unless it is a system-tenant `is_system` row (AR-P6, AR-C3) |
| R4 Scripts | `seed-admin.sh` and the SQL from `scripts/VeridexAuthOps.psm1` match `r.tenant_id = '00000000-0000-0000-0000-000000000000' AND r.is_system` literally, run with `ON_ERROR_STOP`, and fail unless both system rows exist and are assigned |
| R5 System roles | `RoleStore.Update` and `RoleStore.Delete` refuse any `is_system` row, whatever its version, which covers the admin and tenant handlers. No database trigger, so down migrations and fixture cleanup keep working. Recovery from a missing system row is a forward migration (AR-Q5, AR-P4) |
| R6 Clearance store | `SetForTarget` refuses an unknown rule value (T9-1) |
| R7 Migration 044 | Expand-only, functions only, no data change. It re-creates, each from its latest definition and changing only `search_path` to `pg_catalog, public, pg_temp`: `auth_level_rank`, `auth_user_clearances_tenant_check`, `auth_bump_revocation_epoch`, `auth_users_epoch_trigger` (from 042) and `auth_tenants_epoch_trigger`. 043's functions are not touched (AR-P3). The tenants trigger body also changes: one statement locks the tenant's `users` rows `FOR KEY SHARE ORDER BY id` and upserts their `user_clearances` rows in `user_id` order, so no user escapes the lock (AR-P2) |
| R8 Deadlock retry | A suspension or soft delete of a tenant (`TenantStore` update and soft delete, `TenantStateStore.Insert`, and `TenantStateStore.TransitionAtomic`, the lifecycle service's path) retries its whole transaction up to three times on a deadlock (40P01). A retry re-runs everything, including `TransitionAtomic`'s advisory lock, latest-state read and `decide`, so a state that changed between attempts is decided again (AR-C2). A bulk writer that loses a deadlock to a suspension (department deletion, a role-delete cascade, a user deactivation) fails, and its admin retries (AR-Q1) |
| R9 Errors | A role assignment whose `user_roles` foreign key to `users` fails returns 404 for every role (F9-3) |

## Left out

- A role-to-permission model replacing derived scopes; API-key scopes (stored free-form, but no verifier in this repository reads them; outside verifiers `UNKNOWN`).
- The hitl service and any other consumer of `X-Roles`, `roles` or prefix scopes outside this repository. Their name rules are `ASSUMED` to match `reservedRoleNames` (AR-Q8). The contract stated here: no backend takes platform authority from `X-Roles`.
- New tenants' `user` role is created with `is_system = false` (`TenantService.Create`), so R5 does not cover it.
- Deployment, and reading production data (S1, OD-2).

## Assets and trust boundaries

- **Assets:** platform-admin authority (`/v1/admin/*`, cross-tenant scope), tenant-admin authority, role, permission and assignment rows (tenant data in the `auth` database).
- **Boundaries:** token to `AdminGuard` and `TenantGuard`; Auth Service to hitl (principal) and to backends (ForwardAuth); operator scripts to the database. No new secret, endpoint or network path.

## Abuse cases and bypass tests

Every case: 0 accepted, against the production schema as `auth_app` under FORCE RLS, with a positive control.
- `admin_named_tenant_role_not_platform_admin`: names `admin`, `Admin `, `admin:x`, `admin:*`, `service`, `processing-authorization` (assigned by a superadmin); checked separately for `GenerateTokenPair` and `GenerateImpersonationTokenPair`; no `admin:` scope; `AdminGuard` and `TenantGuard` refuse; the system `superadmin` passes.
- `names_refused`: R2 on create and on a changing rename; a description-only update keeps an existing name; accented names and names with ZWNJ or ZWJ allowed; a fullwidth `ａdmin` refused and skipped alike; both permission fields on both create paths, including `action = "read,admin:*"`, `resource_type = "x,admin"`, `service`/`documents` and white space.
- `forward_auth_x_roles_parse`: every element of `X-Roles` splits into exactly one resource and one action, and none starts with `admin:`.
- `principal_filters_by_row`, `tenant_admin_notification_by_row`, `cross_tenant_role_assignment_refused` (user and group).
- `seed_scripts_system_rows_only` (a tenant `superadmin` row present; a missing system row fails the script).
- `system_role_update_and_delete_refused` (admin DELETE, store Update and Delete, version 1 included; the tenant create-role rollback delete of a non-system row still works).
- `set_for_target_unknown_rule_refused`; `assign_role_unknown_user_404`.
- `suspension_deadlock`: suspension (through `TransitionAtomic` and `TenantStore`) against a clearance set, a department deletion, a role-delete cascade and a user deactivation, both orders, ordered by lock waits, a fixed number of runs (20 per pair); the suspension always ends committed.
- `migration_044_function_bodies`: `pg_get_functiondef` of each function matches the expected body, including 043's lock in `auth_user_roles_epoch_trigger`, and every one ends `search_path` with `pg_temp`.

## Section 12 view

- **Current state:** unit 51 is closed Verified. Migrations end at 043 on main (AUTH-D98, merged, not deployed). The live image and schema are read at build start with a standing read.
- **Blast radius:** every admin request, every token's scopes, role and permission writes. `AdminGuard` checks every request, so a holder of a platform scope name loses Auth Service admin access at deploy; outside services that read token scopes see the change within the token TTL (`TOKEN_TTL`, 15 minutes by default; the deployed value is unchecked). The system `superadmin` keeps `admin:*`.
- **Failure modes:** a guard that is too strict locks the platform admin out (positive controls); migration 044 fails (044 changes no data, and the old image tolerates it); a suspension retried three times still deadlocks (it fails loudly, and the admin retries).
- **Validation:** unit tests; integration tests against Postgres 16 with `auth_app` as `NOSUPERUSER NOBYPASSRLS`; every test above; a mutation test for each protected gate.
- **Deploy order:** main already holds AUTH-D98, so this plan's image deploys in the same sync as AUTH-D98, with migrations 042, 043 and 044 together (OD-8 on PR 760).

## Recovery test (stateful)

Migration 044 changes functions only. It joins the AUTH-D98 restore test (`docs/evidence/auth-d98-claims/restore-test-plan.md`, AD-G6, not yet run): after a restore the 044 function bodies match. `auth` keeps one restore mechanism (CNPG PITR).

## Rollback

- Revert the image: the old guards return, and with them T1 and T9-4. The old image works with 044.
- Never `migrate -down` a released migration; a later forward migration undoes 044 if needed.

## Protected gates (2A.4)

| Gate | Assertion | Threshold |
| --- | --- | --- |
| AR-G1 | No platform-admin or tenant-admin authority from a role name: both mint paths, `AdminGuard`, `TenantGuard`, the principal endpoint, the notification lookup, cross-tenant assignment, ForwardAuth permissions (every `X-Roles` element parses) and the scripts | 0 accepted; every positive control passes |
| AR-G2 | R2 names and R5 system roles | 0 accepted |
| AR-G3 | Suspension never ends rolled back by a deadlock; 044's function bodies match | 0 failed suspensions in 20 runs per pair; 100% of bodies match |

Each gate needs the three roles of 2A.4, with row O141 for the implementer. The builder never writes these tests. The implementer also adds T9-3 (`Set` keeps its strict default), fixes the stale mutation comments F9-2, and rewrites AUTH-D98 gate AD-G4's `system_role_deletion` case to delete a non-system role held by users in two tenants, which R5 requires; this plan's approval approves that change to an AUTH-D98 protected gate (AR-P1).

## Owner decisions and authorizations

- **OD-1:** accept that a holder of a role with a platform scope name loses admin access at deploy. Recommended: accept.
- **OD-2:** run S1 before deploying. It counts, without reading names: tenant rows with reserved or platform scope names, and their holders; names with control or format characters; system-tenant rows with reserved names that are not `is_system`; permissions whose `resource_type` or `action` breaks R2's character rules; cross-tenant `user_roles` and `group_roles` rows that R3 would now refuse; and whether the system `superadmin`, `tenant-admin` and `department-admin` rows exist. It is a tenant-data read under its own authorization. Recommended: yes.
- **Authorization A (Section 12, before authoring):** write and test R1 to R9 in `services/auth-service` (code, migration 044, scripts, tests) and the SQL generator in `scripts/VeridexAuthOps.psm1`, locally and in CI only. No cluster write and no secret read.
- **Authorization 2 (later):** deployment with AUTH-D98, in its own message naming the commands, the identity and an expiry.
