INSERT INTO tenants (id, name, slug, status)
VALUES ('00000000-0000-0000-0000-000000000000', 'System', 'system', 'active')
ON CONFLICT (slug) DO NOTHING;

INSERT INTO roles (tenant_id, name, description, is_system) VALUES
    ('00000000-0000-0000-0000-000000000000', 'superadmin', 'Full system access across all tenants', true),
    ('00000000-0000-0000-0000-000000000000', 'tenant-admin', 'Full access within a single tenant', true)
ON CONFLICT (tenant_id, name) DO NOTHING;

INSERT INTO permissions (tenant_id, resource_type, action, name, description) VALUES
    ('00000000-0000-0000-0000-000000000000', 'tenant', 'manage', 'tenant:manage', 'Manage tenant settings'),
    ('00000000-0000-0000-0000-000000000000', 'user', 'manage', 'user:manage', 'Manage users'),
    ('00000000-0000-0000-0000-000000000000', 'role', 'manage', 'role:manage', 'Manage roles'),
    ('00000000-0000-0000-0000-000000000000', 'document', 'read', 'document:read', 'Read documents'),
    ('00000000-0000-0000-0000-000000000000', 'document', 'write', 'document:write', 'Write documents'),
    ('00000000-0000-0000-0000-000000000000', 'document', 'delete', 'document:delete', 'Delete documents'),
    ('00000000-0000-0000-0000-000000000000', 'gate', '1:review', 'gate:1:review', 'Review gate level 1'),
    ('00000000-0000-0000-0000-000000000000', 'gate', '1:approve', 'gate:1:approve', 'Approve gate level 1'),
    ('00000000-0000-0000-0000-000000000000', 'gate', '1:override', 'gate:1:override', 'Override gate level 1'),
    ('00000000-0000-0000-0000-000000000000', 'gate', '2:review', 'gate:2:review', 'Review gate level 2'),
    ('00000000-0000-0000-0000-000000000000', 'gate', '2:approve', 'gate:2:approve', 'Approve gate level 2'),
    ('00000000-0000-0000-0000-000000000000', 'gate', '2:override', 'gate:2:override', 'Override gate level 2'),
    ('00000000-0000-0000-0000-000000000000', 'gate', '3:review', 'gate:3:review', 'Review gate level 3'),
    ('00000000-0000-0000-0000-000000000000', 'gate', '3:approve', 'gate:3:approve', 'Approve gate level 3'),
    ('00000000-0000-0000-0000-000000000000', 'gate', '3:override', 'gate:3:override', 'Override gate level 3'),
    ('00000000-0000-0000-0000-000000000000', 'gate', '4:review', 'gate:4:review', 'Review gate level 4'),
    ('00000000-0000-0000-0000-000000000000', 'gate', '4:approve', 'gate:4:approve', 'Approve gate level 4'),
    ('00000000-0000-0000-0000-000000000000', 'gate', '4:override', 'gate:4:override', 'Override gate level 4'),
    ('00000000-0000-0000-0000-000000000000', 'gate', '5:review', 'gate:5:review', 'Review gate level 5'),
    ('00000000-0000-0000-0000-000000000000', 'gate', '5:approve', 'gate:5:approve', 'Approve gate level 5'),
    ('00000000-0000-0000-0000-000000000000', 'gate', '5:override', 'gate:5:override', 'Override gate level 5'),
    ('00000000-0000-0000-0000-000000000000', 'gate', '6:review', 'gate:6:review', 'Review gate level 6'),
    ('00000000-0000-0000-0000-000000000000', 'gate', '6:approve', 'gate:6:approve', 'Approve gate level 6'),
    ('00000000-0000-0000-0000-000000000000', 'gate', '6:override', 'gate:6:override', 'Override gate level 6'),
    ('00000000-0000-0000-0000-000000000000', 'gate', '7:review', 'gate:7:review', 'Review gate level 7'),
    ('00000000-0000-0000-0000-000000000000', 'gate', '7:approve', 'gate:7:approve', 'Approve gate level 7'),
    ('00000000-0000-0000-0000-000000000000', 'gate', '7:override', 'gate:7:override', 'Override gate level 7')
ON CONFLICT (tenant_id, resource_type, action) DO NOTHING;
