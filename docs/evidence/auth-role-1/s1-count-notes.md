# AUTH-ROLE-1 S1 production count: file, key reference and test evidence

| Field | Value |
| --- | --- |
| File | `docs/evidence/auth-role-1/s1-count.sql` (331 lines, ASCII only, LF line endings) |
| SHA-256 | `d0b9cdc0ba7662c5bf43e3585e819d832b1cdcbabc652f5ce4d73b282e1a132a` |
| Plan item | `docs/evidence/auth-role-1/plan.md`, OD-2 ("run S1 before deploying") |
| Tier | A, as recorded on the pull request (guide Section 1: an evidence file takes the tier of the unit it covers; AUTH-ROLE-1 is Tier A). Security-relevant: a script that reads production tenant data |
| Written against | `origin/main` `0fe521c7` (PR 764 is merged there, so migration 044 and the AUTH-ROLE-1 code are on main) |
| Tested on | PostgreSQL 16.15 (the Auth Service CI image) **and** PostgreSQL 18.6 (the image `kubernetes/platform/databases/auth/10-cluster.yaml` declares for the `authdb` cluster, digest `sha256:58d19a1edb30d42fc2be3470ac7719caa496a4f3a7f1289472d6c3f6b04c8fd1`; declared in Git, the live cluster was not read) |
| Role | Coder and documenter. This document and the file authorize nothing |

**Any edit to `s1-count.sql`, even to a comment, changes the SHA-256 above and voids every test result in this document.** The hash is of the file as committed (LF, via `.gitattributes`); check it with `git show <commit>:docs/evidence/auth-role-1/s1-count.sql | sha256sum` or `sha256sum` on a checkout.

Section 8 lists what changed since review pass 1 (head `fb63821d`, file hash `19b3897c...`): the cost bound for long names (S1-01), the re-run on PostgreSQL 18.6 (R1-01, S1-03) and notes corrections.

## 1. What the file is and how it runs

S1 is a single read-only SQL file that returns 68 counts and nothing else. It is written to be piped, as the local `postgres` superuser (which bypasses RLS, so cross-tenant rows are visible), into the CNPG primary pod:

```
psql -d authdb -X -q -t -A -v ON_ERROR_STOP=1 < s1-count.sql
```

- **Output.** Exactly 68 lines `key|integer`, in a fixed order, exit status 0, nothing on stderr. Any other outcome is a failed run; discard its stdout (an error after the `SELECT` would leave the 68 lines printed but exit non-zero; the file has nothing after the `SELECT` but `ROLLBACK`).
- **Shape.** `BEGIN READ ONLY;` then four `SET LOCAL` (statement timeout 30 s, lock timeout 3 s, idle-in-transaction timeout 60 s, `search_path = pg_catalog`), then one `WITH ... SELECT` statement (so every count comes from one snapshot), then `ROLLBACK;`. No DDL, DML, function, temp table, `COPY`, `SET ROLE`, psql backslash command, or `CAST` of row data. A static lint (section 7, check j) enforces this.
- **Counts only.** The final `SELECT` outputs only a literal key and an integer. No column of a tenant table is selected for output. No expression casts row content, so an error message cannot echo it either (a cast such as `name::int` would put the value in the error text; the file has none).
- **Fails closed.** Two guards divide by a count that is 0 when the guard fails, which stops the run with `ERROR: division by zero` and no counts: the role does not bypass RLS (`meta_role_bypasses_rls`; without this a non-superuser would silently get zeros), or the database is not UTF8 (`meta_database_encoding_is_utf8`; `normalize()` needs it). A missing table, a lock held longer than 3 s, or a run longer than 30 s also stops it with an error and no counts.
- **Cost is bounded by row count, not by name length.** A role name or permission field longer than 256 bytes is never fetched, normalized or matched. `normalize()` is quadratic on a long run of combining marks and cannot be cancelled inside one value, so before this bound a few tenant-chosen names could keep the run going for about a minute, past its 30 s timeout. Now each value costs at most about 0.1 ms, so the timeout stops the run at about 30 s (30.4 s and 30.6 s measured, check g). Such a role is counted in the `roles_name_oversize` class and is not classified further; such a permission is counted in `permissions_field_oversize` and as failing the permission rules (section 2.2, 2.4, 3 row 8, section 7 check g).
- **`psql -1` (`--single-transaction`).** Do not add it. The `BEGIN READ ONLY` becomes a warning, stderr is then non-empty and the run is invalid by the rule above. The read-only mode still applies (tested: a write injected under `-1` fails), so the warning is the only difference.
- **Constants, and where they come from (read at `0fe521c7`).**
  - System tenant ID `00000000-0000-0000-0000-000000000000`: `services/auth-service/internal/store/role_store.go` (`systemTenantID`) and `scripts/VeridexAuthOps.psm1` (`$script:SystemTenantId`, `Get-VxSystemTenantId`); seeded by migration `004_seed_data.up.sql`.
  - Reserved names `superadmin`, `tenant-admin`, `classification-approver`, `break-glass-approver`, `scan-exception-approver`, `department-admin`: `role_store.go` `reservedRoleNames`.
  - Platform scope names `admin`, `service`, `processing-authorization`, and any name holding `:`: `role_names.go` `platformScopeNames` and `IsPlatformScopeName`, derived from `internal/model/scopes.go` `IssuedScopes` (every prefix except `user`).
  - Character and regular-expression rules: `role_names.go` `checkNewRoleName`, `ValidPermissionFields`.
  - Unicode ranges (Cc, Cf, Other_Default_Ignorable_Code_Point, Variation_Selector, white space): generated from the Go 1.26 `unicode` tables (Unicode 15.0.0), not typed from memory.
  - Table and column names: migrations `001_initial_schema`, `008_groups`, `028_tenant_inclusive_membership_fks` (all read; no other table is used). Status value `'active'` and the `deleted_at` column: `token_service.go` and migration 001.
- **Name normalization.** `NormalizeRoleName` is NFKC, then removal of default-ignorable code points, then case folding, then trimming Unicode white space. The file does the same four steps in the same order in one place (the `nz` common table expression, between the `BEGIN NORMALIZE` and `END NORMALIZE` comments); every role name and permission `resource_type` of 256 bytes or less goes through it. Differences are in section 3.

## 2. Key reference

"Mirrors" names the Go rule. "Direction" says how the SQL can differ from Go: it must over-count, never under-count.

### 2.1 Guards and context (3 keys)

| Key | Counts | Meaning |
| --- | --- | --- |
| `meta_server_version_num` | PostgreSQL version number (for example 180006) | Context only. The tests ran on 160015 and 180006; section 3 row 1 says what a different version could change |
| `meta_database_encoding_is_utf8` | 1 | Always 1; a run that would print 0 aborts instead |
| `meta_role_bypasses_rls` | 1 | Always 1; a run that would print 0 aborts instead |

### 2.2 Role classes (6 classes, 6 keys each = 36 keys)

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
| `roles_name_oversize` | any tenant: the stored name is longer than 256 bytes | none (the cost bound, section 1) | Over-approximation: the name is not normalized, so it is **not** in the reserved or platform classes even if Go would normalize it to a reserved or platform name (for example `superadmin` followed by 300 zero-width spaces). The union of this class with the reserved and platform classes covers every such role | Unclassified long names. A real role name is far shorter; expected 0. If non-zero, its rows and holders need a separately authorized look |

Holders: `GenerateTokenPair` reads roles with `RoleStore.GetByUser`, which reads only `user_roles` (verified in `role_store.go`). So the **direct** holder keys are the users whose token claims change at deploy. A role held through a group adds permissions only (`GetUserPermissions`, which does not look at names), so the group keys are context and over-count the authority change.

### 2.3 Role names with control or format characters (3 keys)

| Key | Counts | Mirrors | Direction | Non-zero means |
| --- | --- | --- | --- | --- |
| `roles_total` | all role rows | none | Context | Size of the table |
| `roles_name_control_or_format_char` | roles of 256 bytes or less whose raw name holds a Unicode Cc character, or a Cf character other than ZWNJ (U+200C) and ZWJ (U+200D) | `checkNewRoleName` loop (`role_names.go`) | Exact against Go's Unicode 15.0.0 tables (section 3). Oversize names are not examined (they are in `roles_name_oversize`) | R2 refuses to create such a name or rename to it. Existing rows are unchanged unless renamed (a description-only update keeps the name). Informational; if the name is also reserved or a platform name it is in the class counts as well |
| `roles_name_control_or_format_char_tenant` | the same, with `tenant_id` not the system tenant | same | same | A system-tenant row with such a name is expected to be 0 |

### 2.4 Permissions (8 keys)

| Key | Counts | Mirrors | Direction | Non-zero means |
| --- | --- | --- | --- | --- |
| `permissions_total` | all permission rows | none | Context | |
| `permissions_refused_by_r2` | rows for which `ValidPermissionFields` is false: `resource_type` outside `^[a-z][a-z0-9_-]*$`, or `action` outside `^[a-z0-9][a-z0-9_:-]*$`, or a `resource_type` that is a platform scope name; plus any row with a field over 256 bytes (not matched, counted as failing) | `ValidPermissionFields` | Exact for fields of 256 bytes or less (regular expressions and name test cross-checked, section 7). A field over 256 bytes is counted as refused whether or not Go would accept it: an over-count | `ForwardAuth` drops these permissions when it builds `X-Roles` (`forward_auth.go` line 266), so grants through them stop showing at deploy. Row counts below size it |
| `permissions_resource_type_bad_charset` | rows failing the `resource_type` expression (an oversize `resource_type` counts here) | `permissionResourceType` | Same | Component of the row above; the components overlap |
| `permissions_action_bad_charset` | rows failing the `action` expression (an oversize `action` counts here) | `permissionAction` | Same | Component |
| `permissions_resource_type_platform_scope_name` | rows whose normalized `resource_type` is a platform scope name (counted even if the expression also fails) | `IsPlatformScopeName` | Exact | Component |
| `permissions_refused_by_r2_in_role_permissions_rows` | `role_permissions` rows pointing at a refused permission | none | Same as the refused count | Role grants that vanish from `X-Roles` |
| `permissions_refused_by_r2_in_user_permissions_rows` | `user_permissions` rows pointing at a refused permission | none | Same | Direct user grants that vanish |
| `permissions_field_oversize` | rows whose `resource_type` or `action` is longer than 256 bytes | none (the cost bound) | Context | Expected 0. Counted as refused above |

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
| 1 | NFKC | `norm.NFKC` (`golang.org/x/text` v0.37.0) | `normalize(x, NFKC)` with PostgreSQL's own Unicode data | Same algorithm, different Unicode data per server version. **PostgreSQL 16.15: no result differed** from Go on any code point tried (section 7 check h). **PostgreSQL 18.6, the declared production version: 36 code points, U+1CCD6 to U+1CCF9 (outlined Latin letters and digits, not assigned in Go's 15.0.0 data), NFKC-map to ASCII `a`-`z` and `0`-`9` where Go's 15.0.0 data keeps them unchanged.** A name built from them can match a reserved or platform name in SQL and not in Go: an over-count, never an under-count (tested: no other difference, and no reserved or platform predicate differs on any of 3,236,218 test strings). The risk of an under-count is the opposite case, a server with older Unicode data than Go's, and 16.15 and 18.6 are not that case. A production server on any other version: `meta_server_version_num` prints it |
| 2 | Remove default-ignorable code points | `Cf`, `Other_Default_Ignorable_Code_Point` and `Variation_Selector` from Go's `unicode` tables (Unicode 15.0.0, Go 1.26.4 here; the Dockerfile builds with go1.26.8, `ASSUMED` the same tables; the Reviewer confirmed `x/text` selects its 15.0.0 tables below Go 1.27) | A regular-expression character class generated from the same tables | Exact for Unicode 15.0.0. Same Unicode-version caveat as row 1 for the Go side |
| 3 | Case fold | `cases.Fold()` (full Unicode case folding) | ASCII `A`-`Z` by `translate()`, plus U+00DF and U+1E9E to `ss`. No other folding; `lower()` is not used, so the result does not depend on the database locale | SQL leaves non-ASCII capitals unfolded (for example U+00C0 stays, Go gives U+00E0): 98,217 of 3,236,218 test strings differ in normalized text on 16.15 (98,289 on 18.6: the same plus the 72 strings of row 1). It cannot change any result, because every name compared is ASCII lowercase: no test string whose Go form is ASCII differs in SQL (0 of 3,236,218), and no predicate differs in either direction (section 7, check h). Direction: none found |
| 4 | Trim | `strings.TrimSpace` (`unicode.IsSpace`) | Regular-expression class of the same 25 code points, anchored at both ends | Exact |
| 5 | Membership tests | Map lookup; `strings.Contains(n, ":")` | `IN (...)` on the normalized text; `position(':' IN n) > 0` | Exact |
| 6 | Permission fields | Go regular expressions (RE2) | PostgreSQL regular expressions (ARE) with the same text | Exact on 765,095 cases, including newline, empty, non-ASCII and uppercase edge cases |
| 7 | Rows seen | Per request, per user | Whole table, superuser | The SQL counts every row regardless of user status, tenant status or tenant deletion. Over-count |
| 8 | Long values | No length limit | A role name or permission field over 256 bytes is not normalized or matched | Role: counted in `roles_name_oversize`, not in the reserved or platform class (so a class count can be lower than Go's for such a name; the class union is not). Permission: counted as failing the rules, which over-counts. The control-or-format count does not examine oversize names |

Counts that are not exact mirrors, all in the over-count direction except where row 8 says otherwise: holders (any status), `roles_system_platform_scope_name`, `roles_system_is_system_reserved_name_inexact`, group-held columns (context), `system_superadmin_active_direct_holder_users` (tenant status ignored), oversize permission fields.

## 4. Reading the result before the deploy

This is a guide for the owner's decision, not a decision.

1. The run is valid only if it exited 0 with 68 lines and an empty stderr.
2. Blockers to settle first: any of `system_role_*_exists` is 0, or `system_superadmin_active_direct_holder_users` is 0.
3. `roles_tenant_reserved_name` > 0 or `roles_tenant_platform_scope_name` > 0: the `*_direct_holder_users` values are the users OD-1 asks the owner to accept losing access. Naming the rows needs a separate authorization; S1 cannot.
4. `permissions_refused_by_r2*_rows` > 0 and the cross-tenant counts > 0 size the grants that vanish at deploy.
5. `roles_name_oversize` > 0 or `permissions_field_oversize` > 0: those rows were not classified; the other counts exclude them (roles) or over-count them (permissions). Treat as a finding to look at, not as a clean zero.
6. A clean result needs all of these: steps 2 to 5 show nothing, the three `system_role_*_exists` keys are 1, and these key groups are 0: `roles_system_platform_scope_name*`, `roles_system_is_system_reserved_name_inexact*`, `roles_name_control_or_format_char*` (the last is informational: a non-zero value there changes no access but should be read). Then S1 found nothing in the categories it counts for the deploy to change.

## 5. Running it

This is the procedure the owner's authorization should bind to; nothing here authorizes a run.

- **Name the bytes, not only the path.** The hash binds the file, not what a helper later pipes into a superuser session. The authorization should say that the helper reads the file once, checks the SHA-256 of those bytes against the value above, and sends those same bytes (no second read). Damage in transit is caught by the output rule. The pass 1 Security Reviewer tested this (not repeated here): CRLF line endings and a leading BOM give identical output, a stream cut before the `SELECT` exits 0 with no lines, and a cut inside it fails with a syntax error, so "exit 0, exactly 68 lines, empty stderr" rejects them.
- **Connection.** `10-cluster.yaml` sets `enableSuperuserAccess: false` and a `pg_hba` with only host rules. Whether `kubectl exec ... psql -d authdb` lands on the local `postgres` superuser over the socket here is CNPG behavior that was not tested (`DOCUMENTED`). The file fails closed on any other role (tested with `authuser` and `auth_app`: `division by zero`, no counts, exit 3). If the connection fails or lands on another role, stop; do not switch to another credential.
- **Access.** `kubectl exec` is not a standing read. The break-glass kubeconfig falls under `AGENTS.md` Section 4 rule 5 and Section 12 (a tenant-data read), and needs the owner's typed authorization naming the commands, identity and an expiry.

## 6. Evidence: test environment

- **PostgreSQL 16.15:** the CI image from `.github/workflows/auth-service.yml` (`postgres@sha256:721873c34ceb9f8d8fc265984940dc982404c105f19ad51be9fdc5970a6080ea`, 16-alpine, UTF8) in WSL Docker, container `s1sql-pg`, port 45832.
- **PostgreSQL 18.6:** the declared production image (`ghcr.io/cloudnative-pg/postgresql@sha256:58d19a1edb30d42fc2be3470ac7719caa496a4f3a7f1289472d6c3f6b04c8fd1`, tag `18.6-standard-trixie`, Debian glibc, cluster initialised with `initdb -E UTF8 --locale=C`; that is the CNPG default locale, `DOCUMENTED` and not read from the live cluster), container `s1sql-pg18`, port 45833, started with `initdb` and `postgres` by hand because the image has no entrypoint script.
- Both ports were free (checked with `ss` and `docker ps` first); no other container was touched; both containers are removed at the end.
- Roles created as the workflow does (`authuser` owns the database and schema, `auth_app` is `NOSUPERUSER NOBYPASSRLS`). All 44 migrations applied with `DATABASE_URL=postgres://authuser:...@localhost:<port>/<db> go run ./cmd/migrate -up` from the `main` tree at `0fe521c7`. Go 1.26.4.
- The file was run as the `postgres` superuser, the way the owner's helper would: `docker exec -i <container> psql -U postgres -d <db> -X -q -t -A -v ON_ERROR_STOP=1 < docs/evidence/auth-role-1/s1-count.sql`.
- Raw outputs, the planting script, the expected-output file, the driver scripts and the Go dumper are kept outside the repository in the session's shared notes folder. They are not committed: they write data and are scratch. Every planted case is described in section 7 b.

## 7. Evidence: results

All results are for the file with the SHA-256 above, on both servers unless a row says otherwise. The two servers gave identical output except the version line.

**a. Clean database** (fresh database, all 44 migrations). Exit 0, 68 lines, stderr empty. Every count is 0 except these ten lines, which is what the seed gives: PostgreSQL version, the two guards, 6 roles (`superadmin`, `tenant-admin` and `department-admin` on the system tenant, and the `user` role of each of the three seeded tenants), 27 permissions (the seeded system permissions), 2 `user_roles` rows (two seeded accounts, each holding its own tenant's `user` role), and the four existence keys at 1. The seed creates no superadmin user, so `system_superadmin_direct_holder_users` is 0 on a clean database.

**b. Planted database.** 44 planted roles, 2 planted tenants (besides the system tenant and the two seeded ones), 6 users, 3 groups, 19 permissions, 15 `user_roles` rows, 8 `group_roles` rows, 5 link rows. Planted names included a reserved name with different case and trailing space, `tenant` + ZWJ + `-admin`, `break-gla` + sharp s + `-approver`, a fullwidth `admin`, `admin` + a variation selector, `processing` + a soft hyphen + `-authorization`, `reports:read`, a trailing no-break space, a BEL and a BOM, and a Cyrillic name, an accented name, `editor` + ZWNJ, `administrator`, `service-desk`, `super-admin`, `tenant-admin-x` as negative controls. System-tenant rows covered a non-`is_system` reserved role, an `is_system` role with a different case, `admin`, and `svc:x`. Three roles over 256 bytes: 300 `x`, `superadmin` + 300 zero-width spaces, and 300 `s` in the system tenant, held directly and through a group. Permission cases covered each rule (a comma, `*`, a space, an empty action, uppercase, non-ASCII, a trailing newline, a fullwidth `admin`, `admin:x`, `admin`, `service`, `processing-authorization`), two fields over 256 bytes, beside three valid ones. Cross-tenant rows covered a role of another tenant, a system role that is not `is_system`, a system-tenant user holding a tenant role, plus negatives (own tenant, system `is_system`, system user holding a system role, a user with two refused rows to test the distinct count, an empty group holding a flagged role, a suspended superadmin holder).

The expected output was tallied by hand from the planted rows before the run (and updated by hand for the three oversize roles and two oversize permissions added after pass 1). The run matched it on all 67 count lines on both servers (`diff` of the two files, version line excluded: identical). The table shows each key for the clean and the planted database (the version line is `160015` on 16.15 and `180006` on 18.6):

| Key | Clean | Planted |
| --- | ---: | ---: |
| `meta_server_version_num` | 160015 / 180006 | 160015 / 180006 |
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
| `roles_name_oversize` | 0 | 3 |
| `roles_name_oversize_tenants` | 0 | 3 |
| `roles_name_oversize_direct_holder_users` | 0 | 2 |
| `roles_name_oversize_group_holder_groups` | 0 | 1 |
| `roles_name_oversize_group_holder_member_users` | 0 | 1 |
| `roles_name_oversize_holder_users_total` | 0 | 2 |
| `roles_total` | 6 | 50 |
| `roles_name_control_or_format_char` | 0 | 6 |
| `roles_name_control_or_format_char_tenant` | 0 | 5 |
| `permissions_total` | 27 | 46 |
| `permissions_refused_by_r2` | 0 | 16 |
| `permissions_resource_type_bad_charset` | 0 | 7 |
| `permissions_action_bad_charset` | 0 | 6 |
| `permissions_resource_type_platform_scope_name` | 0 | 5 |
| `permissions_refused_by_r2_in_role_permissions_rows` | 0 | 2 |
| `permissions_refused_by_r2_in_user_permissions_rows` | 0 | 1 |
| `permissions_field_oversize` | 0 | 2 |
| `user_roles_total_rows` | 2 | 17 |
| `user_roles_cross_tenant_refused_rows` | 0 | 5 |
| `user_roles_cross_tenant_other_tenant_role_rows` | 0 | 4 |
| `user_roles_cross_tenant_system_role_not_is_system_rows` | 0 | 1 |
| `user_roles_cross_tenant_refused_users` | 0 | 4 |
| `group_roles_total_rows` | 0 | 8 |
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

**c. No row content in the output.** Every line of the planted run matches `^[a-z_0-9]+\|[0-9]+$` (0 lines do not). The key list is identical between the clean and the planted run. stderr is empty and stdout and stderr hold no non-ASCII byte. All 283 distinct values stored in the scratch database (every ID, email, display name, group name, tenant name and slug, password hash, role name, resource type, action and permission name) were searched for in stdout and stderr: 276 are not a substring of any key and none was found; the other 7 are words inside fixed keys (for example `user`, `read`).

**d. Read-only.** With a write injected right after `BEGIN READ ONLY;` the run stops with exit status 3 and prints no count: `INSERT`, `UPDATE`, `DELETE`, `CREATE TABLE AS` (a temp table), `CREATE FUNCTION`, `TRUNCATE` and `CREATE TABLE` each fail with `cannot execute ... in a read-only transaction`. An `INSERT` injected just before `ROLLBACK;` also fails (exit 3). Under `psql -1` a write injected right after `BEGIN READ ONLY;` still fails read-only (the `BEGIN` is a warning but its mode applies), and the real file under `-1` exits 0 with 68 lines and the two warnings on stderr. After the real run and every injection and failure test in this section, the row count and an `md5` of the ordered row text of ten tables (`tenants`, `users`, `roles`, `permissions`, `groups`, `group_members`, `user_roles`, `group_roles`, `role_permissions`, `user_permissions`), the list of relations and of functions in `public`, and `n_tup_ins/upd/del` for every table in `pg_stat_user_tables` were identical to the values before.

**e. Fail closed, no data in the error.** Each stops the run (exit 3) and prints no count, with this stderr:

| Injected or condition | Error text |
| --- | --- |
| `SELECT no_such_column FROM public.roles;` | `column "no_such_column" does not exist`, plus the statement line |
| `SELECT * FROM public.no_such_table;` | `relation "public.no_such_table" does not exist`, plus the statement line |
| `SELECT this is not sql;` | `syntax error at or near "sql"`, plus the statement line |
| division by zero over `public.roles` | `division by zero` |
| the same failing statement placed after the main `SELECT` | the error; the 68 lines were already printed, and exit status is 3 (so a non-zero exit must discard the output) |
| run as `auth_app` (no RLS bypass) and as `authuser` (owner, no bypass) | `division by zero` (the guard), no counts |
| another session holds `ACCESS EXCLUSIVE` on `public.roles` | `canceling statement due to lock timeout` after 3 s |
| `statement_timeout` cut to 1 ms in a copy | `canceling statement due to statement timeout` |

**f. System rows missing.** In a copy of the planted database the system `superadmin` row was deleted, the `tenant-admin` row set to `is_system = false`, and `department-admin` renamed. The file then returned `system_role_superadmin_exists|0`, `system_role_tenant_admin_exists|0`, `system_role_department_admin_exists|0`, `roles_system_reserved_name_not_is_system|3` (the two planted rows and the flipped `tenant-admin`), and 0 holders. Not tested: `system_tenant_exists` at 0 (foreign keys stop the tenant row being removed while roles reference it).

**g. Hostile sizes (review S1-01).** Each scenario in its own database cloned from a migrated clean one; times are the whole `psql` run. "Before" is the file at head `fb63821d` on PostgreSQL 18.6.

| Scenario | Before (18.6) | After, PG 18.6 | After, PG 16.15 |
| --- | --- | --- | --- |
| A: 3 roles named `a` + n U+0301 + n U+0316 + `probe`, n = 20,000, 30,000, 40,000 | exit 3 after 60.5 s, no counts | exit 0, 68 lines, 0.3 s; 3 in `roles_name_oversize` | exit 0, 0.3 s |
| B: 2,000 roles named 150,000 `a` + a number | exit 3 after 30.5 s, 199,884,800 temp bytes written | exit 0, 0.3 s, 0 temp bytes; 2,000 in `roles_name_oversize` | exit 0, 0.5 s, 0 temp bytes |
| C: 100,000 roles at the limit (247 bytes of reordered combining marks) | 10.5 s | 9.9 s | 9.4 s |
| D: 300,000 ordinary roles and 300,000 permissions | 3.4 s | 3.3 s | 3.3 s |
| E: 400,000 roles at the limit | not run | exit 3 after 30.4 s (the statement timeout, no counts) | exit 3 after 30.6 s |

So the cost is now bounded by row count: about 0.1 ms per row at the worst case, and when a database holds more such rows than 30 s allows, the timeout still stops the run promptly with no counts. A copy of the file with the size guard removed from `src` (mutant M19, below) takes 59.1 s on A and 30.3 s with 205,701,120 temp bytes on B, so the guard is what does it.

**h. Cross-check against the Go functions.** A scratch test in the service package dumped Go's answers (`NormalizeRoleName`, `IsReservedRoleName`, `IsPlatformScopeName`, `checkNewRoleName`, the control-or-format rule, `ValidPermissionFields`) for 3,236,218 role-name strings and 765,095 permission cases: every assigned code point alone and inside five contexts (`x_y`, before and after `superadmin`, inside `super_admin`, inside `adm_n`), every unassigned code point alone and inside `super_admin`, 400,000 random sequences drawn from a pool of look-alike, invisible, combining and white-space characters, and the six reserved and three platform names with variants. The query text of the `nz`, `rn` and `pn` blocks was taken from the file itself (extracted by script, with only `public.` replaced by a scratch schema) and run over the same strings on each server. Result on both: 0 under-counts and 0 over-counts for each of reserved, platform, control-or-format, refuse-new-name (control or platform) and permission refusal. The normalized text differs for 98,217 strings on 16.15 and 98,289 on 18.6 (non-ASCII case folding, row 3 of section 3, plus on 18.6 the 72 strings built from the 36 code points of row 1) and for 0 strings whose Go form is ASCII. The scratch test (`zz_s1_xcheck_test.go`) lives in `internal/store` for access to unexported functions; it is not committed because it writes files and needs the module internals.

**i. Mutation check.** 25 deliberate faults were put in copies of the file (no NFKC; no ignorable strip; no case fold; no sharp-s fold; no trim; R3 ignoring `is_system`; format check letting LRM/RLM through; action expression without `:`; inner join on group members; active filter removed; reserved class including the system tenant; colon test removed; `department-admin` missing from the reserved list; `service` missing from the platform list; uppercase allowed in the `resource_type` expression; `is_system` dropped from the `tenant-admin` existence test; distinct dropped from a user count; inexact class inverted; the size guard removed from role names, from the permission action and from the permission `resource_type`; the control-character guard removed; the oversize class dropped; the oversize flag set to false; the oversize permission count dropped). On each server 23 changed the planted output. The other two are caught elsewhere: the `is_system` fault in the existence test returned 1 where the file returns 0 on the damaged copy of check f, and the size guard removed from `src` is caught by the hostile-size runs of check g.

**j. Static lint** (scratch Python, 22 checks, all passed): ASCII only; no CR; no backslash outside the five dollar-quoted regular expressions, which use only the eight-digit backslash-U escape; seven statements exactly (`BEGIN READ ONLY`, four `SET LOCAL`, one `WITH ... SELECT`, `ROLLBACK`); no `INSERT`, `UPDATE`, `DELETE`, `MERGE`, `CREATE`, `ALTER`, `DROP`, `TRUNCATE`, `COPY`, `GRANT`, `REVOKE`, `CALL`, `DO`, `EXECUTE`, `LOCK`, `TEMP`, `INTO`, `SET ROLE`, `RESET` or session keyword outside comments and literals; casts only to `uuid`, `bigint` and `text` (no `CAST()`, `to_number`, `to_date`); `current_setting` only for `server_version_num`; no file, large-object, `dblink`, `pg_sleep` or `set_config` calls; every relation read is `public.*` or a `pg_catalog` view; the final `SELECT` outputs only the key and the value.

## 8. Changes since review pass 1

Pass 1 ran on head `fb63821d` (file hash `19b3897c2d78c572a996e0b50329711fcfa6ddc999d588d627d99eb4d0e5829c`). The file changed, so its hash changed and every result above was re-run.

| Finding | What changed |
| --- | --- |
| S1-01 (medium) statement timeout is not a bound | The size guard of section 1. Reproduced first on PostgreSQL 18.6 with the unchanged file (60.5 s, and 30.5 s with 200 MB of temp files), then fixed and re-run (check g). Two new keys: the `roles_name_oversize` class (6 keys) and `permissions_field_oversize`. 61 keys became 68 |
| R1-01 (medium) all evidence on PostgreSQL 16.15, production declared 18.6 | Every test re-run on the declared 18.6 image (digest in the header). `UNKNOWN` replaced by "declared 18.6 in Git; live not read" |
| S1-03 (low) Unicode guidance stale or reversed | Section 3 row 1 now gives the direction found on 18.6: 36 code points that over-count, none that under-count; the instruction to compare against 16.x is gone |
| R1-02, S1-02 (tier) | Header and PR text say Tier A, as recorded on the pull request |
| R1-03 (info) `psql -1` | Tested on both servers: the read-only mode still applies, only warnings differ. Section 1 says not to add `-1`. No SQL change |
| R1-04 (info) connection path | Section 5: if the connection fails or lands on another role, stop |
| R1-05 (info) section 4 step 5 | Section 4 step 6 names the key groups it covers |
| S1-04 (info) evidence not in the repository | Not changed: the planted data is described in section 7 b, and both reviews rebuilt their own harnesses. The scratch scripts write data and stay out of the repository |
| S1-05 (info) hash binds the file, not the bytes sent | Section 5 asks the authorization to bind the command to the bytes it sends |
| R1-06 (info) | For the owner; not addressed here |

## 9. Not done, and limits

- **Not run against production**, and cannot be: no cluster access. Nothing here authorizes a cluster action. The owner's authorization (AGENTS.md Section 12 for a tenant-data read; Section 4 rule 5 if the break-glass kubeconfig is used) must name the exact commands and this file by path and SHA-256, and the identity and expiry.
- **Live version and locale** of the production database are not read: PostgreSQL 18.6 is what Git declares for the cluster (the tests used that image with the CNPG default locale `C`). The file avoids locale-dependent functions, and prints the version it ran on.
- **Volume.** The scratch databases hold at most 400,000 rows per table; production size is unknown. The cost bound makes the worst case a timeout (no counts), never a hang or partial counts.
- **Old-image behavior** (what a holder had before the deploy) is taken from the plan; the live image and schema were not read.
- **Group-based authority.** Tokens use direct roles only; the group columns are context and over-count (section 2.2).
- **Oversize names are not classified** (section 3, row 8). A real name is far shorter than 256 bytes, so a non-zero `roles_name_oversize` is itself a finding.
- Items outside OD-2 that the file adds (the system-tenant platform-name class, the inexact-name class, the oversize class, holder counts for the system-superadmin row) are marked above; remove them only by editing the file, which changes its SHA-256.
