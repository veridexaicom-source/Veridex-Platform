-- 031: RLS design phase 1b (docs/architecture/auth-service-rls-design.md).
-- Grants the non-owner runtime role auth_app the DML it needs. auth_app is a
-- CloudNativePG managed role (kubernetes/platform/databases/auth/
-- 10-cluster.yaml, phase 1a): LOGIN, NOSUPERUSER, NOBYPASSRLS, not an owner,
-- so RLS applies to it. Nothing connects as auth_app until phase 2; this
-- migration changes no behaviour of the running service.
--
-- Fail loudly rather than skip: a missing role means phase 1a has not been
-- reconciled, and silently granting nothing would surface only in phase 2.
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'auth_app') THEN
        RAISE EXCEPTION 'role auth_app does not exist: reconcile the CNPG managed role (RLS phase 1a) before migration 031';
    END IF;
END
$$;

GRANT USAGE ON SCHEMA public TO auth_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO auth_app;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO auth_app;

-- golang-migrate's bookkeeping stays owner-only.
REVOKE ALL ON schema_migrations FROM auth_app;

-- audit_logs is append-only (015's trigger rejects UPDATE/DELETE); grant only
-- what the writer uses.
REVOKE UPDATE, DELETE ON audit_logs FROM auth_app;

-- audit_logs partitions: no direct access. PostgreSQL checks privileges on
-- the table a query names, so every read and write through the parent keeps
-- working, while a query naming a partition directly -- which would bypass
-- the parent's RLS once phase 3 FORCEs it -- is refused.
DO $$
DECLARE
    part regclass;
BEGIN
    FOR part IN SELECT inhrelid::regclass FROM pg_inherits WHERE inhparent = 'audit_logs'::regclass LOOP
        EXECUTE format('REVOKE ALL ON %s FROM auth_app', part);
    END LOOP;
END
$$;

-- Tables and sequences created by later migrations (run by this same owner)
-- get the same DML. A later migration adding an audit_logs partition must
-- revoke it like the loop above; auth_app_grants_integration_test.go fails
-- if one does not.
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO auth_app;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT USAGE, SELECT ON SEQUENCES TO auth_app;
