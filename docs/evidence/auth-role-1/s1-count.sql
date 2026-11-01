-- AUTH-ROLE-1 "S1" production count (plan docs/evidence/auth-role-1/plan.md, OD-2).
--
-- READ-ONLY, COUNTS ONLY. One read-only transaction, one SELECT, rolled back.
-- Every output line is "key|integer". No name, ID, email, hash, tenant
-- identifier or any other row content is selected, printed or cast, so none
-- can reach the output or an error message. See s1-count-notes.md in this
-- folder for what each key counts, the Go rule it mirrors, and what a
-- non-zero value means. Any edit to this file changes its SHA-256.
--
-- Intended invocation (the owner's authorization names the exact command and
-- this file's path and SHA-256), as the local superuser inside the CNPG
-- primary pod, which bypasses RLS so cross-tenant rows are visible:
--   psql -d authdb -X -q -t -A -v ON_ERROR_STOP=1 < s1-count.sql
-- It fails closed (error, no counts) if the role does not bypass RLS, the
-- database is not UTF8, or a table is missing; an error text contains no
-- row content because no expression here casts row data. A complete run
-- exits 0, prints exactly the keys listed in s1-count-notes.md and writes
-- nothing to stderr; treat any other outcome as a failed run.
--
-- Cost bound. Tenant admins choose role names, so a name or permission field
-- longer than 256 bytes is never normalized or matched: normalize() is
-- quadratic on long runs of combining marks and cannot be cancelled inside
-- one value, so statement_timeout alone would not bound the run. Such a role
-- is counted in the roles_name_oversize class (with its holders) and is not
-- classified further; such a permission is counted in
-- permissions_field_oversize and as failing the permission rules (an
-- over-count). Every other row goes through the exact rules below.
--
-- Constants come from the code, read at main 0fe521c7:
--   system tenant ID: services/auth-service/internal/store/role_store.go
--     (systemTenantID) and scripts/VeridexAuthOps.psm1 (SystemTenantId)
--   reserved names: role_store.go (reservedRoleNames)
--   platform scope names: internal/store/role_names.go
--     (platformScopeNames, from internal/model/scopes.go IssuedScopes)
--   name normalization: role_names.go NormalizeRoleName
--   Unicode ranges: Go 1.26 unicode tables (Unicode 15.0.0)

BEGIN READ ONLY;
SET LOCAL statement_timeout = '30s';
SET LOCAL lock_timeout = '3s';
SET LOCAL idle_in_transaction_session_timeout = '60s';
SET LOCAL search_path = pg_catalog;

WITH
sys AS (
  SELECT '00000000-0000-0000-0000-000000000000'::uuid AS id
),
-- Guards. Each divides by a count that is 0 when the guard fails, so a
-- failed guard stops the run with "division by zero" and prints no counts.
meta AS (
  SELECT current_setting('server_version_num')::bigint AS server_version_num,
         1::bigint / (SELECT count(*) FROM pg_database
                       WHERE datname = current_database()
                         AND pg_encoding_to_char(encoding) = 'UTF8') AS encoding_utf8,
         1::bigint / (SELECT count(*) FROM pg_roles
                       WHERE rolname = current_user
                         AND (rolsuper OR rolbypassrls)) AS role_bypasses_rls
),
-- Every string whose name rules S1 checks: role names and permission
-- resource_type values. octet_length reads the stored size without fetching
-- the value, and a value over 256 bytes becomes NULL here, so it is never
-- fetched, copied or normalized (NULL stays NULL through nz).
src AS (
  SELECT 'role'::text AS kind, id,
         CASE WHEN octet_length(name) <= 256 THEN name END AS raw
  FROM public.roles
  UNION ALL
  SELECT 'perm'::text AS kind, id,
         CASE WHEN octet_length(resource_type) <= 256 THEN resource_type END AS raw
  FROM public.permissions
),
-- BEGIN NORMALIZE: mirrors NormalizeRoleName (role_names.go) step by step:
--   a NFKC; b remove default-ignorable code points (Cf, Other_Default_
--   Ignorable_Code_Point, Variation_Selector); c case fold (ASCII A-Z, and
--   the sharp s U+00DF and U+1E9E, which fold to ss); d trim Unicode white
--   space (unicode.IsSpace) at both ends.
nz AS (
  SELECT s.kind, s.id, e.n
  FROM src s
  CROSS JOIN LATERAL (SELECT normalize(s.raw, NFKC) AS v) a
  CROSS JOIN LATERAL (SELECT regexp_replace(a.v,
    $re$[\U000000ad\U0000034f\U00000600-\U00000605\U0000061c\U000006dd\U0000070f\U00000890\U00000891\U000008e2\U0000115f\U00001160\U000017b4\U000017b5\U0000180b-\U0000180f\U0000200b-\U0000200f\U0000202a-\U0000202e\U00002060-\U0000206f\U00003164\U0000fe00-\U0000fe0f\U0000feff\U0000ffa0\U0000fff0-\U0000fffb\U000110bd\U000110cd\U00013430-\U0001343f\U0001bca0-\U0001bca3\U0001d173-\U0001d17a\U000e0000-\U000e0fff]$re$,
    '', 'g') AS v) b
  CROSS JOIN LATERAL (SELECT replace(replace(
    translate(b.v, 'ABCDEFGHIJKLMNOPQRSTUVWXYZ', 'abcdefghijklmnopqrstuvwxyz'),
    chr(223), 'ss'), chr(7838), 'ss') AS v) c
  CROSS JOIN LATERAL (SELECT regexp_replace(c.v,
    $re$^[\U00000009-\U0000000d \U00000085\U000000a0\U00001680\U00002000-\U0000200a\U00002028\U00002029\U0000202f\U0000205f\U00003000]+|[\U00000009-\U0000000d \U00000085\U000000a0\U00001680\U00002000-\U0000200a\U00002028\U00002029\U0000202f\U0000205f\U00003000]+$$re$,
    '', 'g') AS n) e
),
-- END NORMALIZE
-- Role rows with the name predicates. is_reserved mirrors IsReservedRoleName,
-- is_platform mirrors IsPlatformScopeName, has_ctrl mirrors checkNewRoleName's
-- character rule on the raw name: any Cc, and any Cf except ZWNJ U+200C and
-- ZWJ U+200D.
rn AS (
  SELECT r.id, r.tenant_id, r.is_system,
         (octet_length(r.name) > 256) AS is_oversize,
         (CASE WHEN octet_length(r.name) <= 256
               THEN r.name IN ('superadmin', 'tenant-admin', 'classification-approver',
                               'break-glass-approver', 'scan-exception-approver',
                               'department-admin')
               ELSE false END) AS is_canonical,
         COALESCE(nz.n IN ('superadmin', 'tenant-admin', 'classification-approver',
                           'break-glass-approver', 'scan-exception-approver',
                           'department-admin'), false) AS is_reserved,
         COALESCE(nz.n IN ('admin', 'service', 'processing-authorization')
                  OR position(':' IN nz.n) > 0, false) AS is_platform,
         (CASE WHEN octet_length(r.name) <= 256 THEN r.name ~ $re$[\U00000001-\U0000001f\U0000007f-\U0000009f\U000000ad\U00000600-\U00000605\U0000061c\U000006dd\U0000070f\U00000890\U00000891\U000008e2\U0000180e\U0000200b\U0000200e\U0000200f\U0000202a-\U0000202e\U00002060-\U00002064\U00002066-\U0000206f\U0000feff\U0000fff9-\U0000fffb\U000110bd\U000110cd\U00013430-\U0001343f\U0001bca0-\U0001bca3\U0001d173-\U0001d17a\U000e0001\U000e0020-\U000e007f]$re$ ELSE false END) AS has_ctrl
  FROM public.roles r
  JOIN nz ON nz.kind = 'role' AND nz.id = r.id
),
-- Permissions: ValidPermissionFields (role_names.go). rt_ok and act_ok mirror
-- the two regular expressions; rt_platform mirrors IsPlatformScopeName on the
-- resource_type. A permission is refused when NOT (rt_ok AND act_ok AND NOT
-- rt_platform). A field over 256 bytes is not matched: it counts as failing its
-- rule (an over-count) and in is_oversize.
pn AS (
  SELECT p.id,
         (octet_length(p.resource_type) > 256 OR octet_length(p.action) > 256) AS is_oversize,
         (CASE WHEN octet_length(p.resource_type) <= 256
               THEN p.resource_type ~ $re$^[a-z][a-z0-9_-]*$$re$ ELSE false END) AS rt_ok,
         (CASE WHEN octet_length(p.action) <= 256
               THEN p.action ~ $re$^[a-z0-9][a-z0-9_:-]*$$re$ ELSE false END) AS act_ok,
         COALESCE(nz.n IN ('admin', 'service', 'processing-authorization')
                  OR position(':' IN nz.n) > 0, false) AS rt_platform
  FROM public.permissions p
  JOIN nz ON nz.kind = 'perm' AND nz.id = p.id
),
-- Role rows the new rules would stop treating as authority, by class.
flagged AS (
  SELECT x.id AS role_id, x.tenant_id,
         CASE
           WHEN x.is_oversize THEN 'oversize'
           WHEN x.tenant_id <> sys.id AND x.is_reserved THEN 'tenant_reserved'
           WHEN x.tenant_id <> sys.id AND x.is_platform THEN 'tenant_platform'
           WHEN x.tenant_id = sys.id AND x.is_platform THEN 'system_platform'
           WHEN x.tenant_id = sys.id AND x.is_reserved AND NOT x.is_system THEN 'system_reserved_not_is_system'
           WHEN x.tenant_id = sys.id AND x.is_reserved AND x.is_system
                AND NOT x.is_canonical THEN 'system_is_system_reserved_inexact'
         END AS cls
  FROM rn x
  CROSS JOIN sys
),
direct AS (
  SELECT f.cls, ur.user_id
  FROM flagged f
  JOIN public.user_roles ur ON ur.role_id = f.role_id
  WHERE f.cls IS NOT NULL
),
via_group AS (
  SELECT f.cls, gr.group_id, gm.user_id
  FROM flagged f
  JOIN public.group_roles gr ON gr.role_id = f.role_id
  LEFT JOIN public.group_members gm ON gm.group_id = gr.group_id
  WHERE f.cls IS NOT NULL
),
cls_stats AS (
  SELECT c.ord, c.cls, c.prefix,
    (SELECT count(*) FROM flagged f WHERE f.cls = c.cls) AS roles,
    (SELECT count(DISTINCT f.tenant_id) FROM flagged f WHERE f.cls = c.cls) AS tenants,
    (SELECT count(DISTINCT d.user_id) FROM direct d WHERE d.cls = c.cls) AS direct_users,
    (SELECT count(DISTINCT g.group_id) FROM via_group g WHERE g.cls = c.cls) AS holder_groups,
    (SELECT count(DISTINCT g.user_id) FROM via_group g WHERE g.cls = c.cls) AS member_users,
    (SELECT count(DISTINCT u.user_id)
       FROM (SELECT d.user_id FROM direct d WHERE d.cls = c.cls
             UNION
             SELECT g.user_id FROM via_group g WHERE g.cls = c.cls AND g.user_id IS NOT NULL) u) AS users_total
  FROM (VALUES
    (1, 'tenant_reserved', 'roles_tenant_reserved_name'),
    (2, 'tenant_platform', 'roles_tenant_platform_scope_name'),
    (3, 'system_platform', 'roles_system_platform_scope_name'),
    (4, 'system_reserved_not_is_system', 'roles_system_reserved_name_not_is_system'),
    (5, 'system_is_system_reserved_inexact', 'roles_system_is_system_reserved_name_inexact'),
    (6, 'oversize', 'roles_name_oversize')
  ) c(ord, cls, prefix)
),
role_stats AS (
  SELECT count(*) AS roles_total,
         count(*) FILTER (WHERE has_ctrl) AS ctrl_all,
         count(*) FILTER (WHERE has_ctrl AND tenant_id <> (SELECT id FROM sys)) AS ctrl_tenant
  FROM rn
),
perm_stats AS (
  SELECT count(*) AS perms_total,
         count(*) FILTER (WHERE NOT (rt_ok AND act_ok AND NOT rt_platform)) AS perms_invalid,
         count(*) FILTER (WHERE NOT rt_ok) AS rt_bad,
         count(*) FILTER (WHERE NOT act_ok) AS act_bad,
         count(*) FILTER (WHERE rt_platform) AS rt_platform_n,
         count(*) FILTER (WHERE is_oversize) AS oversize_n,
         (SELECT count(*) FROM public.role_permissions rp
            JOIN pn q ON q.id = rp.permission_id
           WHERE NOT (q.rt_ok AND q.act_ok AND NOT q.rt_platform)) AS invalid_in_role_permissions,
         (SELECT count(*) FROM public.user_permissions up
            JOIN pn q ON q.id = up.permission_id
           WHERE NOT (q.rt_ok AND q.act_ok AND NOT q.rt_platform)) AS invalid_in_user_permissions
  FROM pn
),
-- R3: a role may be held by an owner (user or group) of tenant T only if it
-- belongs to T or is a system-tenant is_system row (assignableAcrossTenants).
uxt AS (
  SELECT ur.user_id, r.tenant_id AS role_tenant
  FROM public.user_roles ur
  JOIN public.users u ON u.id = ur.user_id
  JOIN public.roles r ON r.id = ur.role_id
  CROSS JOIN sys
  WHERE NOT (r.tenant_id = u.tenant_id OR (r.tenant_id = sys.id AND r.is_system))
),
gxt AS (
  SELECT gr.group_id, r.tenant_id AS role_tenant
  FROM public.group_roles gr
  JOIN public.groups g ON g.id = gr.group_id
  JOIN public.roles r ON r.id = gr.role_id
  CROSS JOIN sys
  WHERE NOT (r.tenant_id = g.tenant_id OR (r.tenant_id = sys.id AND r.is_system))
),
gxt_users AS (
  SELECT DISTINCT gm.user_id
  FROM gxt
  JOIN public.group_members gm ON gm.group_id = gxt.group_id
),
xt_stats AS (
  SELECT
    (SELECT count(*) FROM public.user_roles) AS ur_total,
    (SELECT count(*) FROM uxt) AS ur_refused,
    (SELECT count(*) FROM uxt WHERE role_tenant <> (SELECT id FROM sys)) AS ur_other_tenant,
    (SELECT count(*) FROM uxt WHERE role_tenant = (SELECT id FROM sys)) AS ur_system_not_is_system,
    (SELECT count(DISTINCT user_id) FROM uxt) AS ur_users,
    (SELECT count(*) FROM public.group_roles) AS gr_total,
    (SELECT count(*) FROM gxt) AS gr_refused,
    (SELECT count(*) FROM gxt WHERE role_tenant <> (SELECT id FROM sys)) AS gr_other_tenant,
    (SELECT count(*) FROM gxt WHERE role_tenant = (SELECT id FROM sys)) AS gr_system_not_is_system,
    (SELECT count(DISTINCT group_id) FROM gxt) AS gr_groups,
    (SELECT count(*) FROM gxt_users) AS gr_member_users,
    (SELECT count(DISTINCT u.user_id)
       FROM (SELECT user_id FROM uxt UNION SELECT user_id FROM gxt_users) u) AS users_total
),
-- The system rows the scripts and the guards rely on (seed-admin.sh and
-- VeridexAuthOps.psm1 match tenant_id, is_system and the exact name).
sys_stats AS (
  SELECT
    (SELECT count(*) FROM public.tenants t, sys WHERE t.id = sys.id) AS tenant_exists,
    (SELECT count(*) FROM public.roles r, sys WHERE r.tenant_id = sys.id AND r.is_system AND r.name = 'superadmin') AS superadmin_rows,
    (SELECT count(*) FROM public.roles r, sys WHERE r.tenant_id = sys.id AND r.is_system AND r.name = 'tenant-admin') AS tenant_admin_rows,
    (SELECT count(*) FROM public.roles r, sys WHERE r.tenant_id = sys.id AND r.is_system AND r.name = 'department-admin') AS department_admin_rows,
    (SELECT count(DISTINCT ur.user_id)
       FROM public.user_roles ur
       JOIN public.roles r ON r.id = ur.role_id
       CROSS JOIN sys
      WHERE r.tenant_id = sys.id AND r.is_system AND r.name = 'superadmin') AS superadmin_holders,
    (SELECT count(DISTINCT ur.user_id)
       FROM public.user_roles ur
       JOIN public.roles r ON r.id = ur.role_id
       JOIN public.users u ON u.id = ur.user_id
       CROSS JOIN sys
      WHERE r.tenant_id = sys.id AND r.is_system AND r.name = 'superadmin'
        AND u.status = 'active' AND u.deleted_at IS NULL) AS superadmin_active_holders
)
SELECT o.kname, o.kval
FROM (
  SELECT k.ord, k.kname, k.kval
  FROM meta m
  CROSS JOIN LATERAL (VALUES
    (1, 'meta_server_version_num', m.server_version_num),
    (2, 'meta_database_encoding_is_utf8', m.encoding_utf8),
    (3, 'meta_role_bypasses_rls', m.role_bypasses_rls)
  ) k(ord, kname, kval)
  UNION ALL
  SELECT 100 + c.ord * 10 + k.o, k.kname, k.kval
  FROM cls_stats c
  CROSS JOIN LATERAL (VALUES
    (0, c.prefix, c.roles::bigint),
    (1, c.prefix || '_tenants', c.tenants::bigint),
    (2, c.prefix || '_direct_holder_users', c.direct_users::bigint),
    (3, c.prefix || '_group_holder_groups', c.holder_groups::bigint),
    (4, c.prefix || '_group_holder_member_users', c.member_users::bigint),
    (5, c.prefix || '_holder_users_total', c.users_total::bigint)
  ) k(o, kname, kval)
  UNION ALL
  SELECT k.ord, k.kname, k.kval
  FROM role_stats s
  CROSS JOIN LATERAL (VALUES
    (200, 'roles_total', s.roles_total::bigint),
    (201, 'roles_name_control_or_format_char', s.ctrl_all::bigint),
    (202, 'roles_name_control_or_format_char_tenant', s.ctrl_tenant::bigint)
  ) k(ord, kname, kval)
  UNION ALL
  SELECT k.ord, k.kname, k.kval
  FROM perm_stats s
  CROSS JOIN LATERAL (VALUES
    (300, 'permissions_total', s.perms_total::bigint),
    (301, 'permissions_refused_by_r2', s.perms_invalid::bigint),
    (302, 'permissions_resource_type_bad_charset', s.rt_bad::bigint),
    (303, 'permissions_action_bad_charset', s.act_bad::bigint),
    (304, 'permissions_resource_type_platform_scope_name', s.rt_platform_n::bigint),
    (305, 'permissions_refused_by_r2_in_role_permissions_rows', s.invalid_in_role_permissions::bigint),
    (306, 'permissions_refused_by_r2_in_user_permissions_rows', s.invalid_in_user_permissions::bigint),
    (307, 'permissions_field_oversize', s.oversize_n::bigint)
  ) k(ord, kname, kval)
  UNION ALL
  SELECT k.ord, k.kname, k.kval
  FROM xt_stats s
  CROSS JOIN LATERAL (VALUES
    (400, 'user_roles_total_rows', s.ur_total::bigint),
    (401, 'user_roles_cross_tenant_refused_rows', s.ur_refused::bigint),
    (402, 'user_roles_cross_tenant_other_tenant_role_rows', s.ur_other_tenant::bigint),
    (403, 'user_roles_cross_tenant_system_role_not_is_system_rows', s.ur_system_not_is_system::bigint),
    (404, 'user_roles_cross_tenant_refused_users', s.ur_users::bigint),
    (410, 'group_roles_total_rows', s.gr_total::bigint),
    (411, 'group_roles_cross_tenant_refused_rows', s.gr_refused::bigint),
    (412, 'group_roles_cross_tenant_other_tenant_role_rows', s.gr_other_tenant::bigint),
    (413, 'group_roles_cross_tenant_system_role_not_is_system_rows', s.gr_system_not_is_system::bigint),
    (414, 'group_roles_cross_tenant_refused_groups', s.gr_groups::bigint),
    (415, 'group_roles_cross_tenant_refused_member_users', s.gr_member_users::bigint),
    (420, 'cross_tenant_refused_users_total', s.users_total::bigint)
  ) k(ord, kname, kval)
  UNION ALL
  SELECT k.ord, k.kname, k.kval
  FROM sys_stats s
  CROSS JOIN LATERAL (VALUES
    (500, 'system_tenant_exists', least(s.tenant_exists, 1)::bigint),
    (501, 'system_role_superadmin_exists', least(s.superadmin_rows, 1)::bigint),
    (502, 'system_role_tenant_admin_exists', least(s.tenant_admin_rows, 1)::bigint),
    (503, 'system_role_department_admin_exists', least(s.department_admin_rows, 1)::bigint),
    (504, 'system_superadmin_direct_holder_users', s.superadmin_holders::bigint),
    (505, 'system_superadmin_active_direct_holder_users', s.superadmin_active_holders::bigint)
  ) k(ord, kname, kval)
) o
ORDER BY o.ord;

ROLLBACK;
