package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
)

type PermissionStore struct {
	pool *pgxpool.Pool
}

func NewPermissionStore(pool *pgxpool.Pool) *PermissionStore {
	return &PermissionStore{pool: pool}
}

func (s *PermissionStore) Create(ctx context.Context, tenantID uuid.UUID, req *model.CreatePermissionRequest) (*model.Permission, error) {
	if !ValidPermissionFields(req.ResourceType, req.Action) {
		return nil, ErrInvalidPermission
	}
	id := uuid.New()

	p := &model.Permission{
		ID:           id,
		TenantID:     tenantID,
		ResourceType: req.ResourceType,
		Action:       req.Action,
		Name:         req.Name,
		Description:  "",
		Granted:      true,
	}

	_, err := db(ctx, s.pool).Exec(ctx,
		`INSERT INTO permissions (id, tenant_id, resource_type, action, name, description, granted, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, NOW())`,
		p.ID, p.TenantID, p.ResourceType, p.Action, p.Name, p.Description, p.Granted,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create permission: %w", err)
	}

	return p, nil
}

func (s *PermissionStore) Get(ctx context.Context, id uuid.UUID) (*model.Permission, error) {
	var p model.Permission
	err := db(ctx, s.pool).QueryRow(ctx,
		`SELECT id, tenant_id, resource_type, action, name, description, granted, created_at
		 FROM permissions WHERE id = $1`, id,
	).Scan(&p.ID, &p.TenantID, &p.ResourceType, &p.Action, &p.Name, &p.Description, &p.Granted, &p.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("permission not found")
		}
		return nil, fmt.Errorf("failed to get permission: %w", err)
	}
	return &p, nil
}

func (s *PermissionStore) List(ctx context.Context, tenantID uuid.UUID) ([]model.Permission, error) {
	rows, err := db(ctx, s.pool).Query(ctx,
		`SELECT id, tenant_id, resource_type, action, name, description, granted, created_at
		 FROM permissions WHERE tenant_id = $1 ORDER BY resource_type, action`, tenantID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to list permissions: %w", err)
	}
	defer rows.Close()

	var permissions []model.Permission
	for rows.Next() {
		var p model.Permission
		err := rows.Scan(&p.ID, &p.TenantID, &p.ResourceType, &p.Action, &p.Name, &p.Description, &p.Granted, &p.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan permission: %w", err)
		}
		permissions = append(permissions, p)
	}

	return permissions, nil
}

func (s *PermissionStore) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := db(ctx, s.pool).Exec(ctx,
		`DELETE FROM permissions WHERE id = $1`, id,
	)
	if err != nil {
		return fmt.Errorf("failed to delete permission: %w", err)
	}
	return nil
}

func (s *PermissionStore) GrantUserPermission(ctx context.Context, userID, permissionID uuid.UUID) error {
	_, err := db(ctx, s.pool).Exec(ctx,
		`INSERT INTO user_permissions (user_id, permission_id)
		 VALUES ($1, $2) ON CONFLICT DO NOTHING`,
		userID, permissionID,
	)
	if err != nil {
		return fmt.Errorf("failed to grant user permission: %w", err)
	}
	return nil
}

func (s *PermissionStore) RevokeUserPermission(ctx context.Context, userID, permissionID uuid.UUID) error {
	_, err := db(ctx, s.pool).Exec(ctx,
		`DELETE FROM user_permissions WHERE user_id = $1 AND permission_id = $2`,
		userID, permissionID,
	)
	if err != nil {
		return fmt.Errorf("failed to revoke user permission: %w", err)
	}
	return nil
}

// RBACGeneration returns the counter migration 039's triggers bump in the
// commit of every write to the tables GetUserPermissions reads. RBACCache
// puts it in its key, so a permission change makes every cached entry a miss.
func (s *PermissionStore) RBACGeneration(ctx context.Context) (int64, error) {
	var gen int64
	if err := db(ctx, s.pool).QueryRow(ctx, `SELECT generation FROM rbac_generation`).Scan(&gen); err != nil {
		return 0, fmt.Errorf("failed to get rbac generation: %w", err)
	}
	return gen, nil
}

// GetUserPermissions resolves the user's direct, role and group permissions.
// A role counts only if it belongs to the user's tenant or is a system-tenant
// is_system row, the rule of assignableAcrossTenants: a legacy cross-tenant
// user_roles or group_roles row grants nothing, as it grants nothing in a
// token (AUTH-ROLE-1, R3; build review B2-R1). No API path changes a role's
// tenant or is_system, or a user's tenant, so the RBAC cache's generation
// key, which those tables do not bump, stays sound.
func (s *PermissionStore) GetUserPermissions(ctx context.Context, userID uuid.UUID) ([]model.Permission, error) {
	rows, err := db(ctx, s.pool).Query(ctx,
		`SELECT p.id, p.tenant_id, p.resource_type, p.action, p.name, p.description, p.granted, p.created_at
		 FROM permissions p
		 INNER JOIN user_permissions up ON up.permission_id = p.id
		 WHERE up.user_id = $1
		 UNION
		 SELECT p.id, p.tenant_id, p.resource_type, p.action, p.name, p.description, p.granted, p.created_at
		 FROM permissions p
		 INNER JOIN role_permissions rp ON rp.permission_id = p.id
		 INNER JOIN user_roles ur ON ur.role_id = rp.role_id
		 INNER JOIN roles r ON r.id = ur.role_id
		 INNER JOIN users u ON u.id = ur.user_id
		 WHERE ur.user_id = $1
		   AND (r.tenant_id = u.tenant_id OR (r.tenant_id = $2 AND r.is_system))
		 UNION
		 -- Group-based ACLs (T-04.4): roles granted to a group are inherited by
		 -- every member, resolved here alongside direct/role permissions rather
		 -- than as a separate check path.
		 SELECT p.id, p.tenant_id, p.resource_type, p.action, p.name, p.description, p.granted, p.created_at
		 FROM permissions p
		 INNER JOIN role_permissions rp ON rp.permission_id = p.id
		 INNER JOIN group_roles gr ON gr.role_id = rp.role_id
		 INNER JOIN group_members gm ON gm.group_id = gr.group_id
		 INNER JOIN roles r ON r.id = gr.role_id
		 INNER JOIN users u ON u.id = gm.user_id
		 WHERE gm.user_id = $1
		   AND (r.tenant_id = u.tenant_id OR (r.tenant_id = $2 AND r.is_system))
		 ORDER BY resource_type, action`, userID, systemTenantID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get user permissions: %w", err)
	}
	defer rows.Close()

	var permissions []model.Permission
	for rows.Next() {
		var p model.Permission
		err := rows.Scan(&p.ID, &p.TenantID, &p.ResourceType, &p.Action, &p.Name, &p.Description, &p.Granted, &p.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan permission: %w", err)
		}
		permissions = append(permissions, p)
	}

	return permissions, nil
}

func (s *PermissionStore) GetRolePermissions(ctx context.Context, roleID uuid.UUID) ([]model.Permission, error) {
	rows, err := db(ctx, s.pool).Query(ctx,
		`SELECT p.id, p.tenant_id, p.resource_type, p.action, p.name, p.description, p.granted, p.created_at
		 FROM permissions p
		 INNER JOIN role_permissions rp ON rp.permission_id = p.id
		 WHERE rp.role_id = $1
		 ORDER BY p.resource_type, p.action`, roleID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get role permissions: %w", err)
	}
	defer rows.Close()

	var permissions []model.Permission
	for rows.Next() {
		var p model.Permission
		err := rows.Scan(&p.ID, &p.TenantID, &p.ResourceType, &p.Action, &p.Name, &p.Description, &p.Granted, &p.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan permission: %w", err)
		}
		permissions = append(permissions, p)
	}

	return permissions, nil
}
