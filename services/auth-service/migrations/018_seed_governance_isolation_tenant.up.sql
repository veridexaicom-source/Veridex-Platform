-- V018: Seed a second synthetic tenant identity for repeatable governance
-- cross-tenant isolation tests. It deliberately reuses the existing load-test
-- account's password hash, whose plaintext exists only in the cluster-managed
-- dip-loadtest-credentials Secret.
INSERT INTO tenants (id, name, slug, status)
VALUES (
    '00000000-0000-4000-8000-000000104260',
    'Governance Isolation Test',
    'governance-isolation-test',
    'active'
)
ON CONFLICT (slug) DO NOTHING;

INSERT INTO users (id, tenant_id, email, password_hash, display_name, status)
SELECT
    '00000000-0000-4000-8000-000000104261',
    '00000000-0000-4000-8000-000000104260',
    'loadtest-tenant-b@internal.test',
    password_hash,
    'Governance Tenant B Test Account',
    'active'
FROM users
WHERE id = '00000000-0000-4000-8000-000000104251'
ON CONFLICT (tenant_id, email) DO NOTHING;
