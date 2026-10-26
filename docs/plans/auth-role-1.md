# Auth Service role authority by row, not by name (Tier A short plan)

| Field | Value |
| --- | --- |
| Plan | `AUTH-ROLE-1`, revision 1, `DRAFT`. This plan authorizes nothing |
| Tier | A (lean operating guide Section 2A): authorization, RBAC, an `AGENTS.md` Section 12 trigger (auth) |
| Author | Planner session `97954d89-50f7-489e-b094-a30ebf436a60`, Claude Opus 5.5, 2026-10-26, on `origin/main` `ee6301c8` |
| Unit | An additive change to unit 51 (Auth Service, `services/auth-service`) |
| Source | Build review findings T1 and F1 (PR 758), the `seed-admin.sh` note (PR 761) and the AUTH-D98 revision 9 follow-ups R9-1, T9-1 to T9-4 and F9-3 (`docs/evidence/auth-d98-claims/build-evidence-rev9-2026-10-26.md`) |
| Records | `docs/evidence/auth-role-1/` |

## What changes and why

Today the Auth Service grants some authority by a role's name, wherever the row lives (`VERIFIED` on `ee6301c8`). Every token turns a role name into a scope `<name>:read` (`internal/service/token_service.go`, login and impersonation), and `AdminGuard` admits any scope that starts with `admin:` (`internal/middleware/admin.go`). So a tenant role named `admin`, once a superadmin assigns it, makes its holder a platform admin with every tenant in reach (T1). The internal principal endpoint returns role names unfiltered to the hitl service (F1), the tenant-admin notification lookup matches `tenant-admin` by name in any row (T3), and `services/auth-service/scripts/seed-admin.sh` attaches roles named `superadmin` or `tenant-admin` from any tenant.

| Item | Change |
| --- | --- |
| R1 Platform admin | `AdminGuard` admits only the exact scope `admin:*`. `TenantGuard`'s cross-tenant check admits only `admin:*` (the unissued `admin:tenants` is dropped). A token carries `admin:*` only from a direct `user_roles` row on the system tenant's `is_system` `superadmin` role (already true through `store.IssuableInToken`). No derived scope may start with `admin:`: issuance skips the `<name>:read` scope for any role whose normalized name is `admin` or starts with `admin:` |
| R2 Reserved names | Role create and rename also refuse the normalized name `admin`, any name starting with `admin:`, and any name holding `:`, a control character or a character outside printable ASCII (S2 lookalikes) |
| R3 Principal and notification | `GET /internal/v1/users/{id}/principal` returns only the role names `store.IssuableInToken` admits. The tenant-admin notification lookup matches the system `tenant-admin` role by its row (system tenant, `is_system`), never by name |
| R4 Scripts | `seed-admin.sh` and the SQL that `scripts/VeridexAuthOps.psm1` generates match only system-tenant `is_system` rows for `superadmin` and `tenant-admin` |
| R5 System roles | Role rename and role delete refuse any `is_system` row, whatever its version, on every path (T9-4) |
| R6 Clearance store | `SetForTarget` refuses a rule value it does not know (T9-1) |
| R7 Migration 044 | Expand-only, functions only, no data change. It re-creates migration 042's functions with `search_path = pg_catalog, public, pg_temp` (T9-2). The tenants epoch trigger locks the tenant's `users` rows `FOR KEY SHARE ORDER BY id` before it writes `user_clearances`, so a tenant suspension and a clearance write take locks in the same order and cannot deadlock (R9-1) |
| R8 Errors | A role assignment to an unknown user returns 404 for every role, not only `tenant-admin` (F9-3) |

## Left out

- A role-to-permission model that replaces derived `<name>:read` scopes.
- Any change to the hitl service, which consumes the principal endpoint (not in this repository).
- Deployment, and reading production data. Whether a tenant role already carries a reserved or `admin` name in production is S1, a separate owner-authorized read.

## Assets and trust boundaries

- **Assets:** platform-admin authority (`/v1/admin/*`, cross-tenant scope), tenant-admin authority, role rows and assignments (tenant data in the `auth` database).
- **Boundaries:** token to `AdminGuard` and `TenantGuard`; Auth Service to the hitl service (principal endpoint); operator scripts to the database.
- No new secret, endpoint or network path.

## Abuse cases and bypass tests

Every case must be refused (0 accepted), each run against the production schema as `auth_app` under FORCE RLS, each with a positive control:
- `admin_named_tenant_role_not_platform_admin` (names `admin`, `Admin `, `admin:x`, `admin:*`; assigned by a superadmin; the token has no `admin:` scope; `AdminGuard` and `TenantGuard` refuse; the system `superadmin` still passes);
- `reserved_and_lookalike_names_refused` (create and rename, every rule in R2);
- `principal_filters_tenant_rows` (a tenant row named `superadmin` or `tenant-admin` is not reported);
- `tenant_admin_notification_by_row` (a tenant row named `tenant-admin` gets no notification; the system holder does);
- `seed_scripts_system_rows_only` (both script patterns, with a tenant-owned `superadmin` row present);
- `system_role_rename_and_delete_refused` (every path; version 1 included);
- `set_for_target_unknown_rule_refused`;
- `suspension_vs_clearance_set_no_deadlock` (two connections, both orders, ordered by lock waits, 0 deadlocks over repeated runs);
- `migration_044_functions_pin_search_path` (every function 042 and 044 own ends its `search_path` with `pg_temp`);
- `assign_role_unknown_user_404`.

## Section 12 view

- **Current state:** unit 51 is closed Verified. Migrations end at 043 on main (AUTH-D98 revisions 8 and 9, merged, not deployed). The live image and schema are read at build start with a standing read.
- **Blast radius:** every admin request and every token's scopes. A legitimate admin keeps `admin:*`. A holder of a role named `admin` or `admin:...` loses admin access, which is the intent. Tokens already issued keep their scopes until they expire (15 minutes).
- **Failure modes:** a guard that is too strict locks the platform admin out (the positive controls catch it); migration 044 fails (the previous image ignores it, and 044 changes no data).
- **Validation:** unit tests; integration tests against Postgres 16 with `auth_app` as `NOSUPERUSER NOBYPASSRLS`; every test above; a mutation test for each protected gate.
- **Deploy order:** AUTH-ROLE-1 deploys with or before AUTH-D98 (owner decision OD-8 on PR 760 recommends with), in one sync with migrations 042, 043 and 044.

## Recovery test (stateful)

Migration 044 replaces functions and changes no data. It joins the AUTH-D98 restore test (`docs/evidence/auth-d98-claims/restore-test-plan.md`, AD-G6, not yet run): after a restore, the 044 functions exist with their pinned `search_path`. `auth` keeps one restore mechanism (CNPG PITR).

## Rollback

- Revert the image: the old guards return, and with them T1. The old image works with migration 044, which only re-creates functions.
- Never `migrate -down` a released migration; a later forward migration undoes 044 if needed.

## Protected gates (2A.4)

| Gate | Assertion | Threshold |
| --- | --- | --- |
| AR-G1 | No platform-admin or tenant-admin authority comes from a role name: tokens, `AdminGuard`, `TenantGuard`, the principal endpoint, the notification lookup and the scripts | 0 accepted across the R1 to R4 tests; every positive control passes |
| AR-G2 | Role names and system roles: R2 and R5 | 0 accepted |
| AR-G3 | No deadlock between suspension and clearance writes, and 044's `search_path` pins | 0 deadlocks; 100% of functions pinned |

Each gate needs the three roles of 2A.4: the owner as specification owner (through approving this plan), a gate-test implementer independent of the builder (row O141 applies), and an approver independent of both. The builder never writes these tests. The implementer also adds the AUTH-D98 follow-up cases T9-3 (`Set` keeps its strict default) and fixes the stale mutation comments F9-2.

## Owner decisions and authorizations

- **OD-1:** accept that a user who today holds a role named `admin` or `admin:...` loses admin access at deploy. Recommended: accept; only the system `superadmin` is meant to have it.
- **OD-2:** run the S1 read-only count before deploying, so a legacy row is known before the guards change. Recommended: yes.
- **Authorization A (Section 12, before authoring):** write and test R1 to R8 in `services/auth-service` (code, migration 044, scripts, tests) and the SQL generator in `scripts/VeridexAuthOps.psm1`, locally and in CI only. No cluster write and no secret read.
- **Authorization 2 (later):** deployment, together with AUTH-D98, in its own message naming the commands, the identity and an expiry.
