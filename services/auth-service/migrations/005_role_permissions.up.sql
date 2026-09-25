-- 005_role_permissions: Map roles to permissions.
-- Without these mappings, the RBAC cache returns zero permissions for every
-- user, and ForwardAuth returns X-Roles: "" regardless of the user's role
-- assignments. This breaks the entire authorization chain.

-- superadmin: all permissions across all tenants.
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
CROSS JOIN permissions p
WHERE r.name = 'superadmin'
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- admin: all permissions across all tenants (subset of superadmin without
-- the raw superadmin:read scope).
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
CROSS JOIN permissions p
WHERE r.name = 'admin'
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- tenant-admin: non-system permissions within a single tenant.
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
CROSS JOIN permissions p
WHERE r.name = 'tenant-admin'
  AND p.resource_type NOT IN ('tenant', 'role')
ON CONFLICT (role_id, permission_id) DO NOTHING;
