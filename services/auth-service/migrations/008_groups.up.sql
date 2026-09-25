CREATE TABLE groups (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id),
    name TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(tenant_id, name)
);

-- Group membership: which users belong to a group.
CREATE TABLE group_members (
    group_id UUID NOT NULL REFERENCES groups(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    added_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (group_id, user_id)
);

-- Group-based ACLs: roles granted to a group are inherited by every member,
-- resolved alongside direct user_roles/user_permissions in
-- PermissionStore.GetUserPermissions (no separate "group scopes" concept).
CREATE TABLE group_roles (
    group_id UUID NOT NULL REFERENCES groups(id) ON DELETE CASCADE,
    role_id UUID NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    PRIMARY KEY (group_id, role_id)
);

CREATE INDEX idx_group_members_user_id ON group_members(user_id);

ALTER TABLE groups ENABLE ROW LEVEL SECURITY;
ALTER TABLE group_members ENABLE ROW LEVEL SECURITY;
ALTER TABLE group_roles ENABLE ROW LEVEL SECURITY;

CREATE POLICY tenant_isolation ON groups
    USING (tenant_id = current_setting('app.current_tenant_id')::UUID);

CREATE POLICY tenant_isolation ON group_members
    USING (group_id IN (
        SELECT id FROM groups WHERE tenant_id = current_setting('app.current_tenant_id')::UUID
    ));

CREATE POLICY tenant_isolation ON group_roles
    USING (group_id IN (
        SELECT id FROM groups WHERE tenant_id = current_setting('app.current_tenant_id')::UUID
    ));

CREATE POLICY admin_bypass ON groups
    USING (current_setting('app.current_tenant_id', true) IS NULL);

CREATE POLICY admin_bypass ON group_members
    USING (current_setting('app.current_tenant_id', true) IS NULL);

CREATE POLICY admin_bypass ON group_roles
    USING (current_setting('app.current_tenant_id', true) IS NULL);
