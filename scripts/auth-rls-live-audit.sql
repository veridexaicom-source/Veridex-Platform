-- Read-only audit of the auth database against ledger decision O16
-- (docs/evidence/gate-ledger.md). Run by scripts/Test-AuthRlsLive.ps1 as the
-- postgres superuser on the auth primary, or by hand with psql -X -q -t -A.
--
-- Every statement is a SELECT inside a READ ONLY transaction; the first check
-- proves the transaction really is read only. One line per check:
--   <id>|<PASS|FAIL|INFO>|<detail>
-- Requirements 2 (tenant bound per checkout/transaction) and 6 (adversarial
-- tests) are properties of the code and the tests, not of the catalog, and are
-- audited in docs/evidence/unit-51/o16-requirements-audit-2026-10-05.md.
BEGIN READ ONLY;

WITH
base AS (
  SELECT c.oid, c.relname, c.relrowsecurity, c.relforcerowsecurity, c.relowner,
         obj_description(c.oid, 'pg_class') AS comment
  FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
  WHERE n.nspname = 'public' AND c.relkind IN ('r', 'p') AND NOT c.relispartition
),
app AS (SELECT * FROM pg_roles WHERE rolname = 'auth_app'),
conns AS (
  SELECT a.usename, r.rolsuper, r.rolbypassrls
  FROM pg_stat_activity a LEFT JOIN pg_roles r ON r.rolname = a.usename
  WHERE a.datname = current_database() AND a.backend_type = 'client backend' AND a.pid <> pg_backend_pid()
),
definers AS (
  SELECT p.oid, p.proname FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace
  WHERE n.nspname = 'public' AND p.prosecdef
)
SELECT id, result, detail FROM (
  SELECT 0 AS ord, 'R0a transaction is read only' AS id,
         CASE WHEN current_setting('transaction_read_only') = 'on' THEN 'PASS' ELSE 'FAIL' END AS result,
         'transaction_read_only=' || current_setting('transaction_read_only') AS detail
  UNION ALL
  SELECT 1, 'R0b schema version', 'INFO',
         (SELECT version::text || CASE WHEN dirty THEN ' (DIRTY)' ELSE '' END FROM schema_migrations)
  UNION ALL
  SELECT 2, 'R1a runtime role auth_app is not superuser, BYPASSRLS, createdb, createrole or replication',
         CASE WHEN EXISTS (SELECT 1 FROM app WHERE NOT rolsuper AND NOT rolbypassrls AND NOT rolcreatedb AND NOT rolcreaterole AND NOT rolreplication) THEN 'PASS' ELSE 'FAIL' END,
         COALESCE((SELECT format('super=%s bypassrls=%s createdb=%s createrole=%s replication=%s', rolsuper, rolbypassrls, rolcreatedb, rolcreaterole, rolreplication) FROM app), 'role auth_app does not exist')
  UNION ALL
  SELECT 3, 'R1b the runtime role owns no table; one non-runtime owner owns them all',
         CASE WHEN (SELECT count(*) FROM base WHERE relowner = (SELECT oid FROM app)) = 0
                AND (SELECT count(DISTINCT relowner) FROM base) = 1 THEN 'PASS' ELSE 'FAIL' END,
         'owners: ' || COALESCE((SELECT string_agg(DISTINCT pg_get_userbyid(relowner), ',') FROM base), 'none')
  UNION ALL
  SELECT 4, 'R1c a client of this database is connected as auth_app, and none as a superuser or BYPASSRLS role other than postgres',
         CASE WHEN (SELECT count(*) FROM conns WHERE usename = 'auth_app') >= 1
                AND (SELECT count(*) FROM conns WHERE (rolsuper OR rolbypassrls) AND usename <> 'postgres') = 0 THEN 'PASS' ELSE 'FAIL' END,
         'connections now: ' || COALESCE((SELECT string_agg(usename || '=' || n, ', ' ORDER BY usename) FROM (SELECT usename, count(*) AS n FROM conns GROUP BY usename) x), 'none')
  UNION ALL
  SELECT 5, 'R3a every table with row-level security is FORCEd, and none is enabled but unforced',
         CASE WHEN NOT EXISTS (SELECT 1 FROM base WHERE relrowsecurity AND NOT relforcerowsecurity) THEN 'PASS' ELSE 'FAIL' END,
         'forced: ' || (SELECT count(*) FROM base WHERE relforcerowsecurity) || '; enabled but not forced: ' ||
         COALESCE((SELECT string_agg(relname, ',') FROM base WHERE relrowsecurity AND NOT relforcerowsecurity), 'none')
  UNION ALL
  SELECT 6, 'R3b no policy is named like admin_bypass',
         CASE WHEN NOT EXISTS (SELECT 1 FROM pg_policies WHERE schemaname = 'public' AND policyname ILIKE '%bypass%') THEN 'PASS' ELSE 'FAIL' END,
         'policy names: ' || (SELECT string_agg(policyname || '=' || n, ', ' ORDER BY policyname) FROM (SELECT policyname, count(*) AS n FROM pg_policies WHERE schemaname = 'public' GROUP BY 1) x)
  UNION ALL
  SELECT 7, 'R3c no policy admits every row, except the owner-only SELECT definer_lookup',
         CASE WHEN NOT EXISTS (SELECT 1 FROM pg_policies WHERE schemaname = 'public'
                AND (qual ~* '^\(?true\)?$' OR with_check ~* '^\(?true\)?$')
                AND NOT (policyname = 'definer_lookup' AND cmd = 'SELECT' AND roles::text = '{authuser}')) THEN 'PASS' ELSE 'FAIL' END,
         'literal-true policies: ' || (SELECT count(*) FROM pg_policies WHERE schemaname = 'public' AND (qual ~* '^\(?true\)?$' OR with_check ~* '^\(?true\)?$'))
  UNION ALL
  SELECT 8, 'R3d no FORCEd table is left without a policy',
         CASE WHEN NOT EXISTS (SELECT 1 FROM base b WHERE b.relforcerowsecurity AND NOT EXISTS (SELECT 1 FROM pg_policies p WHERE p.schemaname = 'public' AND p.tablename = b.relname)) THEN 'PASS' ELSE 'FAIL' END,
         'tables without a policy: ' || COALESCE((SELECT string_agg(b.relname, ',') FROM base b WHERE b.relforcerowsecurity AND NOT EXISTS (SELECT 1 FROM pg_policies p WHERE p.schemaname = 'public' AND p.tablename = b.relname)), 'none')
  UNION ALL
  SELECT 9, 'R4a the cross-tenant SECURITY DEFINER functions are executable by auth_app and the owner only, never PUBLIC',
         CASE WHEN NOT EXISTS (SELECT 1 FROM definers d WHERE has_function_privilege('public', d.oid, 'EXECUTE'))
                AND NOT EXISTS (SELECT 1 FROM definers d, pg_roles r WHERE r.rolname NOT IN ('auth_app', 'authuser', 'postgres') AND NOT r.rolsuper
                                AND r.rolname !~ '^pg_' AND has_function_privilege(r.oid, d.oid, 'EXECUTE')) THEN 'PASS' ELSE 'FAIL' END,
         (SELECT count(*) FROM definers) || ' definer functions: ' || COALESCE((SELECT string_agg(proname, ',' ORDER BY proname) FROM definers), 'none')
  UNION ALL
  SELECT 10, 'R4b the definer_lookup policies are granted to the table owner alone',
         CASE WHEN NOT EXISTS (SELECT 1 FROM pg_policies WHERE schemaname = 'public' AND policyname = 'definer_lookup' AND roles::text <> '{authuser}') THEN 'PASS' ELSE 'FAIL' END,
         'definer_lookup policies: ' || (SELECT count(*) FROM pg_policies WHERE schemaname = 'public' AND policyname = 'definer_lookup')
  UNION ALL
  SELECT 11, 'R5 every table without row-level security carries an rls-exempt reason (schema_migrations, the migration tool''s own table, is excluded by name)',
         CASE WHEN NOT EXISTS (SELECT 1 FROM base WHERE NOT relrowsecurity AND relname <> 'schema_migrations' AND COALESCE(comment, '') NOT LIKE 'rls-exempt:%') THEN 'PASS' ELSE 'FAIL' END,
         'without RLS: ' || COALESCE((SELECT string_agg(relname || CASE WHEN COALESCE(comment, '') LIKE 'rls-exempt:%' THEN ' (exempt, reason recorded)' ELSE ' (NO REASON)' END, ', ' ORDER BY relname) FROM base WHERE NOT relrowsecurity), 'none')
) checks
ORDER BY ord;

ROLLBACK;
