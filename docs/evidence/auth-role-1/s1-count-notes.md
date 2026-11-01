# AUTH-ROLE-1 S1 production count: file, key reference and test evidence

| Field | Value |
| --- | --- |
| File | `docs/evidence/auth-role-1/s1-count.sql` (304 lines, ASCII only, LF line endings) |
| SHA-256 | `19b3897c2d78c572a996e0b50329711fcfa6ddc999d588d627d99eb4d0e5829c` |
| Plan item | `docs/evidence/auth-role-1/plan.md`, OD-2 ("run S1 before deploying") |
| Tier | B, security-relevant (a script that reads production tenant data). A Security Reviewer pass is due. |
| Written against | `origin/main` `0fe521c7` (PR 764 is merged there, so migration 044 and the AUTH-ROLE-1 code are on main) |
| Role | Coder and documenter. This document and the file authorize nothing. |

**Any edit to `s1-count.sql`, even to a comment, changes the SHA-256 above and voids every test result in this document.** The hash is of the file as committed (LF, via `.gitattributes`); check it with `git show <commit>:docs/evidence/auth-role-1/s1-count.sql | sha256sum` or `sha256sum` on a checkout.

## 1. What the file is and how it runs

S1 is a single read-only SQL file that returns 61 counts and nothing else. It is written to be piped, as the local `postgres` superuser (which bypasses RLS, so cross-tenant rows are visible), into the CNPG primary pod:

```
psql -d authdb -X -q -t -A -v ON_ERROR_STOP=1 < s1-count.sql
```

- **Output.** Exactly 61 lines `key|integer`, in a fixed order, exit status 0, nothing on stderr. Any other outcome is a failed run; discard its stdout.
- **Shape.** `BEGIN READ ONLY;` then four `SET LOCAL` (statement timeout 30 s, lock timeout 3 s, idle-in-transaction timeout 60 s, `search_path = pg_catalog`), then one `WITH ... SELECT` statement (so every count comes from one snapshot), then `ROLLBACK;`. No DDL, DML, function, temp table, `COPY`, `SET ROLE`, psql backslash command, or `CAST` of row data. A static lint (section 6, check i) enforces this.
- **Counts only.** The final `SELECT` outputs only a literal key and an integer. No column of a tenant table is selected for output. No expression casts row content, so an error message cannot echo it either (a cast such as `name::int` would put the value in the error text; the file has none).
- **Fails closed.** Two guards divide by a count that is 0 when the guard fails, which stops the run with `ERROR: division by zero` and no counts: the role does not bypass RLS (`meta_role_bypasses_rls`; without this a non-superuser would silently get zeros), or the database is not UTF8 (`meta_database_encoding_is_utf8`; `normalize()` needs it). A missing table, a lock held longer than 3 s, or a run longer than 30 s also stops it with an error and no counts.
- **Constants, and where they come from (read at `0fe521c7`).**
  - System tenant ID `00000000-0000-0000-0000-000000000000`: `services/auth-service/internal/store/role_store.go` (`systemTenantID`) and `scripts/VeridexAuthOps.psm1` (`$script:SystemTenantId`, `Get-VxSystemTenantId`); seeded by migration `004_seed_data.up.sql`.
  - Reserved names `superadmin`, `tenant-admin`, `classification-approver`, `break-glass-approver`, `scan-exception-approver`, `department-admin`: `role_store.go` `reservedRoleNames`.
  - Platform scope names `admin`, `service`, `processing-authorization`, and any name holding `:`: `role_names.go` `platformScopeNames` and `IsPlatformScopeName`, derived from `internal/model/scopes.go` `IssuedScopes` (every prefix except `user`).
  - Character and regular-expression rules: `role_names.go` `checkNewRoleName`, `ValidPermissionFields`.
  - Unicode ranges (Cc, Cf, Other_Default_Ignorable_Code_Point, Variation_Selector, white space): generated from the Go 1.26 `unicode` tables (Unicode 15.0.0), not typed from memory.
  - Table and column names: migrations `001_initial_schema`, `008_groups`, `028_tenant_inclusive_membership_fks` (all read; no other table is used). Status value `'active'` and the `deleted_at` column: `token_service.go` and migration 001.
- **Name normalization.** `NormalizeRoleName` is NFKC, then removal of default-ignorable code points, then case folding, then trimming Unicode white space. The file does the same four steps in the same order in one place (the `nz` common table expression, between the `BEGIN NORMALIZE` and `END NORMALIZE` comments); every role name and permission `resource_type` goes through it. Differences are in section 3.

## 2. Key reference

"Mirrors" names the Go rule. "Direction" says how the SQL can differ from Go: it must over-count, never under-count.

### 2.1 Guards and context (3 keys)

| Key | Counts | Meaning |
| --- | --- | --- |
| `meta_server_version_num` | PostgreSQL version number (for example 160015) | Context only. Compare with the version used here (section 6) for the Unicode-data gap in section 3. |
| `meta_database_encoding_is_utf8` | 1 | Always 1; a run that would print 0 aborts instead. |
| `meta_role_bypasses_rls` | 1 | Always 1; a run that would print 0 aborts instead. |

### 2.2 Role classes (5 classes, 6 keys each = 30 keys)

For each class, with `P` the class key below:

| Key | Counts |
| --- | --- |
| `P` | role rows in the class |
| `P_tenants` | distinct `tenant_id` values owning them |
| `P_direct_holder_users` | distinct users with a `user_roles` row to one of them |
| `P_group_holder_groups` | distinct groups with a `group_roles` row to one of them (empty groups included) |
| `P_group_holder_member_users` | distinct users who are members of those groups |
| `P_holder_users_total` | distinct users in direct holders or group members |

| `P` | Class | Mirrors | Direction | Non-zero means |
| --- | --- | --- | --- | --- |
| `roles_tenant_reserved_name` | `tenant_id` is not the system tenant and the normalized name is one of the six reserved names (any `is_system`) | `IsReservedRoleName`; `IssuableInToken` (`role_store.go`), which admits a reserved name only on the system tenant's `is_system` row | Exact on names (section 3). Holders over-count: any user status, any tenant status | Such a tenant-owned row was never legitimate (for example a rename past the pre-AUTH-D98 check, see the `reservedRoleNames` comment). It grants nothing after the deploy. Its direct holders lose whatever the old image gave them (for `superadmin` that is `admin:*`; old-image behavior is from the plan, the live image was not read). The owner must see this number before deploy |
| `roles_tenant_platform_scope_name` | `tenant_id` is not the system tenant and the normalized name is `admin`, `service` or `processing-authorization`, or holds `:` | `IsPlatformScopeName`; the issuance skip in `GenerateTokenPair` and `GenerateImpersonationTokenPair` | As above | OD-1: the direct holders lose the derived `<name>:read` scope at deploy, and the old `AdminGuard` admitted `admin:read` by prefix. Direct holders are the users who lose access; group columns are informational |
| `roles_system_platform_scope_name` | system tenant, platform scope name, any `is_system` | Same skip, which applies in every tenant | Over-count by design: not an OD-2 item, added because R1 skips these in the system tenant too | A system-tenant row named like a scope loses its derived scope. Expected 0 |
| `roles_system_reserved_name_not_is_system` | system tenant, reserved normalized name, `is_system = false` | `IssuableInToken` (needs the system tenant and `is_system`) | Exact on names | Looks like a system role but grants nothing. The real rows are in the existence keys |
| `roles_system_is_system_reserved_name_inexact` | system tenant, `is_system`, reserved normalized name, but the raw name is not exactly one of the six | `IssuableInToken` admits it; the token switch (`r.Name == "superadmin"`) and the scripts (exact `name =`) do not | Over-count by design; not an OD-2 item | A system `is_system` row such as `Tenant-Admin`. It neither grants nor satisfies the scripts. Expected 0 |

Holders: `GenerateTokenPair` reads roles with `RoleStore.GetByUser`, which reads only `user_roles` (verified in `role_store.go`). So the **direct** holder keys are the users whose token claims change at deploy. A role held through a group adds permissions only (`GetUserPermissions`, which does not look at names), so the group keys are context and over-count the authority change.

### 2.3 Role names with control or format characters (3 keys)

| Key | Counts | Mirrors | Direction | Non-zero means |
| --- | --- | --- | --- | --- |
| `roles_total` | all role rows | none | Context | Size of the table |
| `roles_name_control_or_format_char` | roles whose raw name holds a Unicode Cc character, or a Cf character other than ZWNJ (U+200C) and ZWJ (U+200D) | `checkNewRoleName` loop (`role_names.go`) | Exact against Go's Unicode 15.0.0 tables (section 3) | R2 refuses to create such a name or rename to it. Existing rows are unchanged unless renamed (a description-only update keeps the name). Informational; if the name is also reserved or a platform name it is in the class counts as well |
| `roles_name_control_or_format_char_tenant` | the same, with `tenant_id` not the system tenant | same | same | A system-tenant row with such a name is expected to be 0 |

### 2.4 Permissions (7 keys)

| Key | Counts | Mirrors | Direction | Non-zero means |
| --- | --- | --- | --- | --- |
| `permissions_total` | all permission rows | none | Context | |
| `permissions_refused_by_r2` | rows for which `ValidPermissionFields` is false: `resource_type` outside `^[a-z][a-z0-9_-]*$`, or `action` outside `^[a-z0-9][a-z0-9_:-]*$`, or a `resource_type` that is a platform scope name | `ValidPermissionFields` | Exact (regular expressions and name test cross-checked, section 6) | `ForwardAuth` drops these permissions when it builds `X-Roles` (`forward_auth.go` line 266), so grants through them stop showing at deploy. Row counts below size it |
| `permissions_resource_type_bad_charset` | rows failing the `resource_type` expression | `permissionResourceType` | Exact | Component of the row above; the three components overlap |
| `permissions_action_bad_charset` | rows failing the `action` expression | `permissionAction` | Exact | Component |
| `permissions_resource_type_platform_scope_name` | rows whose normalized `resource_type` is a platform scope name (counted even if the expression also fails) | `IsPlatformScopeName` | Exact | Component |
| `permissions_refused_by_r2_in_role_permissions_rows` | `role_permissions` rows pointing at a refused permission | none | Exact | Role grants that vanish from `X-Roles` |
| `permissions_refused_by_r2_in_user_permissions_rows` | `user_permissions` rows pointing at a refused permission | none | Exact | Direct user grants that vanish |

### 2.5 Cross-tenant assignments (12 keys)

R3: a role may be held by an owner (user or group) of tenant T only if it belongs to T or is a system-tenant `is_system` row (`assignableAcrossTenants`, `role_store.go`, used by `GrantsInTenant` for tokens and the principal endpoint, by `GetUserPermissions`, and by `AssignRole` and `GroupStore.AddRole` for assignment). The user's tenant is `users.tenant_id`; the group's is `groups.tenant_id`. The Go permission query uses the member's tenant for group roles; they are equal because migration 028 makes `group_members` tenant-inclusive.

| Key | Counts |
| --- | --- |
| `user_roles_total_rows` | all `user_roles` rows (context) |
| `user_roles_cross_tenant_refused_rows` | rows R3 would refuse |
| `user_roles_cross_tenant_other_tenant_role_rows` | of those, the role belongs to a tenant that is neither the user's nor the system tenant |
| `user_roles_cross_tenant_system_role_not_is_system_rows` | of those, the role is a system-tenant row with `is_system = false`, held by a user of another tenant |
| `user_roles_cross_tenant_refused_users` | distinct users affected (a number only) |
| `group_roles_total_rows`, `group_roles_cross_tenant_refused_rows`, `..._other_tenant_role_rows`, `..._system_role_not_is_system_rows` | the same four for `group_roles` |
| `group_roles_cross_tenant_refused_groups` | distinct groups with a refused row |
| `group_roles_cross_tenant_refused_member_users` | distinct members of those groups |
| `cross_tenant_refused_users_total` | distinct users in `user_roles` refused rows or in the member set above |

Mirror: exact (no approximation). Non-zero means: the new image already treats these rows as granting nothing (tokens, principal endpoint, permissions), so their holders lose the role's effect at deploy if the old image honors the row (plan, Section 12 view); new assignments of the same kind are refused. A system-tenant user holding a role of a tenant is also refused (the role is another tenant's), and a system-tenant user holding a system-tenant role with `is_system = false` is allowed (same tenant).

### 2.6 System rows (6 keys)

A system row is `tenant_id` = the system tenant, `is_system`, and the exact name; this is the match `seed-admin.sh` and `VeridexAuthOps.psm1` use (R4). The seed creates the `user` role for every tenant but no superadmin user.

| Key | Counts | Non-zero or zero means |
| --- | --- | --- |
| `system_tenant_exists` | 0/1: a `tenants` row with the system ID | 0 is a broken database; stop |
| `system_role_superadmin_exists`, `system_role_tenant_admin_exists`, `system_role_department_admin_exists` | 0/1 each | 0: R4's scripts fail and R5 forbids editing it; recovery is a forward migration (plan R5). Treat as a deploy blocker for the owner to decide |
| `system_superadmin_direct_holder_users` | distinct users with a `user_roles` row to the system `superadmin` row | `admin:*` comes only from that direct row (R1). 0 means nobody holds platform admin |
| `system_superadmin_active_direct_holder_users` | of those, `users.status = 'active'` and `deleted_at IS NULL` (tenant status not checked: over-count) | 0 means nobody can log in as platform admin after deploy; a deploy blocker |

## 3. Differences from the Go name functions

Every difference, with its direction.

| # | Step | Go | SQL | Direction and effect |
| --- | --- | --- | --- | --- |
| 1 | NFKC | `norm.NFKC` (`golang.org/x/text` v0.37.0) | `normalize(x, NFKC)` with PostgreSQL's own Unicode data | Same algorithm. Different Unicode data versions could differ for code points added or changed between versions. No result differed on any assigned code point tried here (PG 16.15 against x/text v0.37.0, section 6 check h). **The production PostgreSQL version is UNKNOWN**; `meta_server_version_num` prints it. A production Postgres older than Unicode 15.0 could miss a newer compatibility mapping into ASCII: an under-count, for code points assigned after that version. Not expected for role names; the reviewer should compare the printed version |
| 2 | Remove default-ignorable code points | `Cf`, `Other_Default_Ignorable_Code_Point` and `Variation_Selector` from Go's `unicode` tables (Unicode 15.0.0, Go 1.26.4 here; the Dockerfile builds with go1.26.8, `ASSUMED` the same tables) | A regular-expression character class generated from the same tables | Exact for Unicode 15.0.0. Same Unicode-version caveat as step 1 for the Go side |
| 3 | Case fold | `cases.Fold()` (full Unicode case folding) | ASCII `A`-`Z` by `translate()`, plus U+00DF and U+1E9E to `ss`. No other folding; `lower()` is not used, so the result does not depend on the database locale | SQL leaves non-ASCII capitals unfolded (for example U+00C0 stays, Go gives U+00E0): 98,217 of 1,412,462 test strings differ in normalized text. It cannot change any result, because every name compared is ASCII lowercase: no test string whose Go form is ASCII differs in SQL (0 of 1,412,462), and no predicate differs in either direction (section 6, check h). Direction: none found |
| 4 | Trim | `strings.TrimSpace` (`unicode.IsSpace`) | Regular-expression class of the same 25 code points, anchored at both ends | Exact |
| 5 | Membership tests | Map lookup; `strings.Contains(n, ":")` | `IN (...)` on the normalized text; `position(':' IN n) > 0` | Exact |
| 6 | Permission fields | Go regular expressions (RE2) | PostgreSQL regular expressions (ARE) with the same text | Exact on 843,705 cases, including newline, empty, non-ASCII and uppercase edge cases |
| 7 | Rows seen | Per request, per user | Whole table, superuser | The SQL counts every row regardless of user status, tenant status or tenant deletion. Over-count |

Counts that are not exact mirrors, all in the over-count direction: holders (any status), `roles_system_platform_scope_name`, `roles_system_is_system_reserved_name_inexact`, group-held columns (context), `system_superadmin_active_direct_holder_users` (tenant status ignored).

## 4. Reading the result before the deploy

This is a guide for the owner's decision, not a decision.

1. Run is valid only if it exited 0 with 61 lines and an empty stderr.
2. Blockers to settle first: any of `system_role_*_exists` is 0, or `system_superadmin_active_direct_holder_users` is 0.
3. `roles_tenant_reserved_name` > 0 or `roles_tenant_platform_scope_name` > 0: the `*_direct_holder_users` values are the users OD-1 asks the owner to accept losing access. Naming the rows needs a separate authorization; S1 cannot.
4. `permissions_refused_by_r2*_rows` > 0 and the cross-tenant counts > 0 size the grants that vanish at deploy.
5. Zero in all the above and the three existence keys at 1 means S1 found nothing in the categories it counts for the deploy to change.

## 5. Evidence: test environment

- Scratch PostgreSQL: the CI image from `.github/workflows/auth-service.yml` (`postgres@sha256:721873c34ceb9f8d8fc265984940dc982404c105f19ad51be9fdc5970a6080ea`, 16-alpine; `server_version_num` 160015, UTF8) in WSL Docker, container `s1sql-pg`, port 45832 (free, checked with `ss` and `docker ps` first; no other container touched; removed at the end).
- Roles created as the workflow does (`authuser` owns the database and schema, `auth_app` is `NOSUPERUSER NOBYPASSRLS`). All 44 migrations applied with `DATABASE_URL=postgres://authuser:...@localhost:45832/<db> go run ./cmd/migrate -up` from the `main` tree at `0fe521c7` (it already holds migration 044, so no worktree of the PR branch was needed). Go 1.26.4.
- The file was run as the `postgres` superuser, the way the owner's helper would: `docker exec -i s1sql-pg psql -U postgres -d <db> -X -q -t -A -v ON_ERROR_STOP=1 < docs/evidence/auth-role-1/s1-count.sql`.
- Raw outputs, the planting script, the expected-output file, the driver scripts and the Go dumper are kept outside the repository in the session's shared notes folder. They are not committed: they write data and are scratch.

## 6. Evidence: results

All results below are for the final file with the SHA-256 above.

**a. Clean database** (fresh database, all 44 migrations). Exit 0, 61 lines, stderr empty. Every count is 0 except these ten lines, which is what the seed gives: PostgreSQL version, the two guards, 6 roles (`superadmin`, `tenant-admin` and `department-admin` on the system tenant, and the `user` role of each of the three seeded tenants), 27 permissions (the seeded system permissions), 2 `user_roles` rows (two seeded accounts, each holding its own tenant's `user` role), and the four existence keys at 1. The seed creates no superadmin user, so `system_superadmin_direct_holder_users` is 0 on a clean database.

**b. Planted database.** 41 planted roles, 2 planted tenants (besides the system tenant and the two seeded ones), 6 users, 3 groups, 17 permissions, 13 `user_roles` rows, 7 `group_roles` rows, 5 link rows. Planted names included a reserved name with different case and trailing space, `tenant` + ZWJ + `-admin`, `break-gla` + sharp s + `-approver`, a fullwidth `admin`, `admin` + a variation selector, `processing` + a soft hyphen + `-authorization`, `reports:read`, a trailing no-break space, a BEL and a BOM, and a Cyrillic name, an accented name, `editor` + ZWNJ, `administrator`, `service-desk`, `super-admin`, `tenant-admin-x` as negative controls. System-tenant rows covered a non-`is_system` reserved role, an `is_system` role with a different case, `admin`, and `svc:x`. Permission cases covered each rule (a comma, `*`, a space, an empty action, uppercase, non-ASCII, a trailing newline, a fullwidth `admin`, `admin:x`, `admin`, `service`, `processing-authorization`) beside three valid ones. Cross-tenant rows covered a role of another tenant, a system role that is not `is_system`, a system-tenant user holding a tenant role, plus negatives (own tenant, system `is_system`, system user holding a system role, a user with two refused rows to test the distinct count, an empty group holding a flagged role, a suspended superadmin holder).

The expected output was tallied by hand from the planted rows before the run. The run matched it on all 61 lines (`diff` of the two files: identical). The table shows each key for the clean and the planted database:

| Key | Clean | Planted |
| --- | ---: | ---: |
| `meta_server_version_num` | 160015 | 160015 |
| `meta_database_encoding_is_utf8` | 1 | 1 |
| `meta_role_bypasses_rls` | 1 | 1 |
| `roles_tenant_reserved_name` | 0 | 8 |
| `roles_tenant_reserved_name_tenants` | 0 | 2 |
| `roles_tenant_reserved_name_direct_holder_users` | 0 | 2 |
| `roles_tenant_reserved_name_group_holder_groups` | 0 | 1 |
| `roles_tenant_reserved_name_group_holder_member_users` | 0 | 1 |
| `roles_tenant_reserved_name_holder_users_total` | 0 | 2 |
| `roles_tenant_platform_scope_name` | 0 | 8 |
| `roles_tenant_platform_scope_name_tenants` | 0 | 2 |
| `roles_tenant_platform_scope_name_direct_holder_users` | 0 | 2 |
| `roles_tenant_platform_scope_name_group_holder_groups` | 0 | 2 |
| `roles_tenant_platform_scope_name_group_holder_member_users` | 0 | 1 |
| `roles_tenant_platform_scope_name_holder_users_total` | 0 | 2 |
| `roles_system_platform_scope_name` | 0 | 2 |
| `roles_system_platform_scope_name_tenants` | 0 | 1 |
| `roles_system_platform_scope_name_direct_holder_users` | 0 | 1 |
| `roles_system_platform_scope_name_group_holder_groups` | 0 | 0 |
| `roles_system_platform_scope_name_group_holder_member_users` | 0 | 0 |
| `roles_system_platform_scope_name_holder_users_total` | 0 | 1 |
| `roles_system_reserved_name_not_is_system` | 0 | 2 |
| `roles_system_reserved_name_not_is_system_tenants` | 0 | 1 |
| `roles_system_reserved_name_not_is_system_direct_holder_users` | 0 | 2 |
| `roles_system_reserved_name_not_is_system_group_holder_groups` | 0 | 1 |
| `roles_system_reserved_name_not_is_system_group_holder_member_users` | 0 | 2 |
| `roles_system_reserved_name_not_is_system_holder_users_total` | 0 | 3 |
| `roles_system_is_system_reserved_name_inexact` | 0 | 1 |
| `roles_system_is_system_reserved_name_inexact_tenants` | 0 | 1 |
| `roles_system_is_system_reserved_name_inexact_direct_holder_users` | 0 | 0 |
| `roles_system_is_system_reserved_name_inexact_group_holder_groups` | 0 | 0 |
| `roles_system_is_system_reserved_name_inexact_group_holder_member_users` | 0 | 0 |
| `roles_system_is_system_reserved_name_inexact_holder_users_total` | 0 | 0 |
| `roles_total` | 6 | 47 |
| `roles_name_control_or_format_char` | 0 | 6 |
| `roles_name_control_or_format_char_tenant` | 0 | 5 |
| `permissions_total` | 27 | 44 |
| `permissions_refused_by_r2` | 0 | 14 |
| `permissions_resource_type_bad_charset` | 0 | 6 |
| `permissions_action_bad_charset` | 0 | 5 |
| `permissions_resource_type_platform_scope_name` | 0 | 5 |
| `permissions_refused_by_r2_in_role_permissions_rows` | 0 | 2 |
| `permissions_refused_by_r2_in_user_permissions_rows` | 0 | 1 |
| `user_roles_total_rows` | 2 | 15 |
| `user_roles_cross_tenant_refused_rows` | 0 | 5 |
| `user_roles_cross_tenant_other_tenant_role_rows` | 0 | 4 |
| `user_roles_cross_tenant_system_role_not_is_system_rows` | 0 | 1 |
| `user_roles_cross_tenant_refused_users` | 0 | 4 |
| `group_roles_total_rows` | 0 | 7 |
| `group_roles_cross_tenant_refused_rows` | 0 | 3 |
| `group_roles_cross_tenant_other_tenant_role_rows` | 0 | 2 |
| `group_roles_cross_tenant_system_role_not_is_system_rows` | 0 | 1 |
| `group_roles_cross_tenant_refused_groups` | 0 | 2 |
| `group_roles_cross_tenant_refused_member_users` | 0 | 3 |
| `cross_tenant_refused_users_total` | 0 | 4 |
| `system_tenant_exists` | 1 | 1 |
| `system_role_superadmin_exists` | 1 | 1 |
| `system_role_tenant_admin_exists` | 1 | 1 |
| `system_role_department_admin_exists` | 1 | 1 |
| `system_superadmin_direct_holder_users` | 0 | 2 |
| `system_superadmin_active_direct_holder_users` | 0 | 1 |

**c. No row content in the output.** Every line of the planted run matches `^[a-z_0-9]+\|[0-9]+$` (0 lines do not). The key list is identical between the clean and the planted run. stderr is empty and stdout and stderr hold no non-ASCII byte. All 270 distinct values stored in the scratch database (every ID, email, display name, group name, tenant name and slug, password hash, role name, resource type, action and permission name) were searched for in stdout and stderr: 263 are not a substring of any key and none was found; the other 7 are words inside fixed keys (for example `user`, `read`).

**d. Read-only.** With a write injected right after `BEGIN READ ONLY;` the run stops with exit status 3 and prints no count: `INSERT`, `UPDATE`, `DELETE`, `CREATE TABLE AS` (a temp table), `CREATE FUNCTION`, `TRUNCATE` and `CREATE TABLE` each fail with `cannot execute ... in a read-only transaction`. An `INSERT` injected just before `ROLLBACK;` also fails (exit 3). After the real run and every injection and failure test in this section, the row count and an `md5` of the ordered row text of ten tables (`tenants`, `users`, `roles`, `permissions`, `groups`, `group_members`, `user_roles`, `group_roles`, `role_permissions`, `user_permissions`), the list of relations and of functions in `public`, and `n_tup_ins/upd/del` for every table in `pg_stat_user_tables` were identical to the values before.

**e. Fail closed, no data in the error.** Each stops the run (exit 3) and prints no count, with this stderr:

| Injected or condition | Error text |
| --- | --- |
| `SELECT no_such_column FROM public.roles;` | `column "no_such_column" does not exist`, plus the statement line |
| `SELECT * FROM public.no_such_table;` | `relation "public.no_such_table" does not exist`, plus the statement line |
| `SELECT this is not sql;` | `syntax error at or near "sql"`, plus the statement line |
| division by zero over `public.roles` | `division by zero` |
| the same failing statement placed after the main `SELECT` | the error; the 61 lines were already printed, and exit status is 3 (so a non-zero exit must discard the output) |
| run as `auth_app` (no RLS bypass) and as `authuser` (owner, no bypass) | `division by zero` (the guard), no counts |
| another session holds `ACCESS EXCLUSIVE` on `public.roles` | `canceling statement due to lock timeout` after 3 s |
| `statement_timeout` cut to 1 ms in a copy | `canceling statement due to statement timeout` |

**f. System rows missing.** In a copy of the planted database the system `superadmin` row was deleted, the `tenant-admin` row set to `is_system = false`, and `department-admin` renamed. The file then returned `system_role_superadmin_exists|0`, `system_role_tenant_admin_exists|0`, `system_role_department_admin_exists|0`, `roles_system_reserved_name_not_is_system|3` (the two planted rows and the flipped `tenant-admin`), and 0 holders. Not tested: `system_tenant_exists` at 0 (foreign keys stop the tenant row being removed while roles reference it).

**g. Mutation check.** 18 deliberate faults were put in copies of the file (no NFKC; no ignorable strip; no case fold; no sharp-s fold; no trim; R3 ignoring `is_system`; format check letting LRM/RLM through; action expression without `:`; inner join on group members; active filter removed; reserved class including the system tenant; colon test removed; `department-admin` missing from the reserved list; `service` missing from the platform list; uppercase allowed in the `resource_type` expression; `is_system` dropped from the `tenant-admin` existence test; distinct dropped from a user count; inexact class inverted). 17 changed the planted output; the `is_system` fault in the existence test was caught by the damaged copy of check f (it returned 1, the real file 0).

**h. Cross-check against the Go functions.** A scratch test in the service package dumped Go's answers (`NormalizeRoleName`, `IsReservedRoleName`, `IsPlatformScopeName`, `checkNewRoleName`, the control-or-format rule, `ValidPermissionFields`) for 1,412,462 role-name strings and 843,705 permission cases: every assigned code point alone and inside five contexts (`x_y`, before and after `superadmin`, inside `super_admin`, inside `adm_n`), a sample of unassigned and private-use points, 400,000 random sequences drawn from a pool of look-alike, invisible, combining and white-space characters, and the six reserved and three platform names with variants. The query text of the `nz`, `rn` and `pn` blocks was taken from the file itself (extracted by script, with only `public.` replaced by a scratch schema) and run over the same strings. Result: 0 under-counts and 0 over-counts for each of reserved, platform, control-or-format, refuse-new-name (control or platform) and permission refusal. The normalized text differs for 98,217 strings (non-ASCII case folding, row 3 of section 3) and for 0 strings whose Go form is ASCII. The scratch test (`zz_s1_xcheck_test.go`) lives in `internal/store` for access to unexported functions; it is not committed because it writes files and needs the module internals.

**i. Static lint** (scratch Python, 22 checks, all passed): ASCII only; no CR; no backslash outside the five dollar-quoted regular expressions, which use only the eight-digit backslash-U escape; seven statements exactly (`BEGIN READ ONLY`, four `SET LOCAL`, one `WITH ... SELECT`, `ROLLBACK`); no `INSERT`, `UPDATE`, `DELETE`, `MERGE`, `CREATE`, `ALTER`, `DROP`, `TRUNCATE`, `COPY`, `GRANT`, `REVOKE`, `CALL`, `DO`, `EXECUTE`, `LOCK`, `TEMP`, `INTO`, `SET ROLE`, `RESET` or session keyword outside comments and literals; casts only to `uuid`, `bigint` and `text` (no `CAST()`, `to_number`, `to_date`); `current_setting` only for `server_version_num`; no file, large-object, `dblink`, `pg_sleep` or `set_config` calls; every relation read is `public.*` or a `pg_catalog` view; the final `SELECT` outputs only the key and the value.

## 7. Not done, and limits

- **Not run against production**, and cannot be: no cluster access. Nothing here authorizes a cluster action. The owner's authorization (AGENTS.md Section 12 for a tenant-data read; Section 4 rule 5 if the break-glass kubeconfig is used) must name the exact commands and this file by path and SHA-256, and the identity and expiry.
- **Production PostgreSQL version, locale and psql version are UNKNOWN.** The file avoids locale-dependent functions; the version gap is in section 3, row 1.
- **Volume.** The scratch database holds under 100 rows per table; the 30 s statement timeout was not tested at production size. A timeout stops the run with an error; it never returns partial counts.
- **Old-image behavior** (what a holder had before the deploy) is taken from the plan; the live image and schema were not read.
- **Group-based authority.** Tokens use direct roles only; the group columns are context and over-count (section 2.2).
- Items outside OD-2 that the file adds (the system-tenant platform-name class, the inexact-name class, holder counts for the system-superadmin row) are marked above; remove them only by editing the file, which changes its SHA-256.
