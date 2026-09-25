-- V012: Seed a tenant + user for the ingestion load-test tool
-- (services/ingestion-service/cmd/loadtest). The load-test tool calls
-- UploadDocument directly, in-process (mirroring the real service's wiring),
-- so it has no incoming HTTP request to extract a caller JWT from -- it must
-- log in via the real POST /v1/token/create path to get one, same as any
-- other client. password_hash below is bcrypt (cost 12, matching
-- internal/auth/password.go's HashPassword) for a randomly generated
-- password that is NOT stored anywhere in this repo -- it is held only in
-- the data-plane Kubernetes Secret the load-test Job references
-- (k3s/manifests/data-plane/loadtest/job.yaml), created out-of-band, not
-- GitOps-reconciled, same as the Job itself.
--
-- Tenant ID matches loadTestTenantID already hardcoded in
-- cmd/loadtest/main.go (a separate database from this one -- auth-service
-- and the DIP services each own their own Postgres -- so this is just using
-- the same UUID value for consistency, not a cross-database FK).
INSERT INTO tenants (id, name, slug, status)
VALUES ('00000000-0000-4000-8000-000000104250', 'Load Test', 'load-test', 'active')
ON CONFLICT (slug) DO NOTHING;

INSERT INTO users (id, tenant_id, email, password_hash, display_name, status)
VALUES (
    '00000000-0000-4000-8000-000000104251',
    '00000000-0000-4000-8000-000000104250',
    'loadtest@internal.test',
    '$2a$12$PNvqisnMcVNGTSExcVaFnupfMkPO/uVYuvc0e03Y15ki10BLafLIW',
    'Load Test Service Account',
    'active'
)
ON CONFLICT (tenant_id, email) DO NOTHING;
