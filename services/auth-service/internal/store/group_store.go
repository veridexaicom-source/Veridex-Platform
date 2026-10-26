package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
)

type GroupStore struct {
	pool *pgxpool.Pool
}

func NewGroupStore(pool *pgxpool.Pool) *GroupStore {
	return &GroupStore{pool: pool}
}

func (s *GroupStore) Create(ctx context.Context, tenantID uuid.UUID, req *model.CreateGroupRequest) (*model.Group, error) {
	now := time.Now()
	g := &model.Group{
		ID:          uuid.New(),
		TenantID:    tenantID,
		Name:        req.Name,
		Description: req.Description,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	_, err := db(ctx, s.pool).Exec(ctx,
		`INSERT INTO groups (id, tenant_id, name, description, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		g.ID, g.TenantID, g.Name, g.Description, g.CreatedAt, g.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create group: %w", err)
	}
	return g, nil
}

func (s *GroupStore) Get(ctx context.Context, id uuid.UUID) (*model.Group, error) {
	var g model.Group
	err := db(ctx, s.pool).QueryRow(ctx,
		`SELECT id, tenant_id, name, description, created_at, updated_at FROM groups WHERE id = $1`, id,
	).Scan(&g.ID, &g.TenantID, &g.Name, &g.Description, &g.CreatedAt, &g.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("group not found")
		}
		return nil, fmt.Errorf("failed to get group: %w", err)
	}
	return &g, nil
}

func (s *GroupStore) List(ctx context.Context, tenantID uuid.UUID) ([]model.Group, error) {
	rows, err := db(ctx, s.pool).Query(ctx,
		`SELECT id, tenant_id, name, description, created_at, updated_at
		 FROM groups WHERE tenant_id = $1 ORDER BY name`, tenantID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to list groups: %w", err)
	}
	defer rows.Close()

	var groups []model.Group
	for rows.Next() {
		var g model.Group
		if err := rows.Scan(&g.ID, &g.TenantID, &g.Name, &g.Description, &g.CreatedAt, &g.UpdatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan group: %w", err)
		}
		groups = append(groups, g)
	}
	return groups, nil
}

func (s *GroupStore) Update(ctx context.Context, id uuid.UUID, req *model.UpdateGroupRequest) (*model.Group, error) {
	query := "UPDATE groups SET updated_at = NOW()"
	args := []interface{}{}
	argIdx := 1

	if req.Name != nil {
		query += fmt.Sprintf(", name = $%d", argIdx)
		args = append(args, *req.Name)
		argIdx++
	}
	if req.Description != nil {
		query += fmt.Sprintf(", description = $%d", argIdx)
		args = append(args, *req.Description)
		argIdx++
	}

	query += fmt.Sprintf(" WHERE id = $%d", argIdx)
	args = append(args, id)

	if _, err := db(ctx, s.pool).Exec(ctx, query, args...); err != nil {
		return nil, fmt.Errorf("failed to update group: %w", err)
	}
	return s.Get(ctx, id)
}

func (s *GroupStore) Delete(ctx context.Context, id uuid.UUID) error {
	if _, err := db(ctx, s.pool).Exec(ctx, `DELETE FROM groups WHERE id = $1`, id); err != nil {
		return fmt.Errorf("failed to delete group: %w", err)
	}
	return nil
}

// AddMember derives tenant_id from the group's own row in the same
// statement (V028) rather than a separate lookup-then-insert, so there is no
// race window in which the group's tenant could be read as one value and
// the row inserted against another. If groupID does not resolve to any
// group, the SELECT returns zero rows and the INSERT affects nothing --
// silently, matching this method's own pre-existing behavior for the
// group_id foreign key violation case (both are "the group_id was invalid"
// and were already indistinguishable before this change).
func (s *GroupStore) AddMember(ctx context.Context, groupID, userID uuid.UUID) error {
	_, err := db(ctx, s.pool).Exec(ctx,
		`INSERT INTO group_members (group_id, user_id, tenant_id, added_at)
		 SELECT $1, $2, g.tenant_id, now() FROM groups g WHERE g.id = $1
		 ON CONFLICT DO NOTHING`,
		groupID, userID,
	)
	if err != nil {
		return fmt.Errorf("failed to add group member: %w", err)
	}
	return nil
}

func (s *GroupStore) RemoveMember(ctx context.Context, groupID, userID uuid.UUID) error {
	_, err := db(ctx, s.pool).Exec(ctx,
		`DELETE FROM group_members WHERE group_id = $1 AND user_id = $2`, groupID, userID,
	)
	if err != nil {
		return fmt.Errorf("failed to remove group member: %w", err)
	}
	return nil
}

func (s *GroupStore) ListMembers(ctx context.Context, groupID uuid.UUID) ([]model.User, error) {
	rows, err := db(ctx, s.pool).Query(ctx,
		`SELECT u.id, u.tenant_id, u.email, u.password_hash, u.display_name, u.status,
		        u.department_id, u.pii_clearance, u.preferences, u.anonymized_at,
		        u.created_at, u.updated_at, u.deleted_at
		 FROM users u
		 INNER JOIN group_members gm ON gm.user_id = u.id
		 WHERE gm.group_id = $1
		 ORDER BY u.email`, groupID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to list group members: %w", err)
	}
	defer rows.Close()

	var users []model.User
	for rows.Next() {
		var u model.User
		if err := rows.Scan(&u.ID, &u.TenantID, &u.Email, &u.PasswordHash, &u.DisplayName, &u.Status,
			&u.DepartmentID, &u.PIIClearance, &u.Preferences, &u.AnonymizedAt,
			&u.CreatedAt, &u.UpdatedAt, &u.DeletedAt); err != nil {
			return nil, fmt.Errorf("failed to scan group member: %w", err)
		}
		users = append(users, u)
	}
	return users, nil
}

func (s *GroupStore) AddRole(ctx context.Context, groupID, roleID uuid.UUID) error {
	// A group holds only its own tenant's roles and the system tenant's
	// is_system rows (AUTH-ROLE-1, R3).
	var groupTenant, roleTenant uuid.UUID
	var isSystem bool
	var roleName string
	if err := db(ctx, s.pool).QueryRow(ctx, `SELECT tenant_id FROM groups WHERE id = $1`, groupID).Scan(&groupTenant); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("group not found")
		}
		return fmt.Errorf("read group: %w", err)
	}
	if err := db(ctx, s.pool).QueryRow(ctx, `SELECT tenant_id, is_system, name FROM roles WHERE id = $1`, roleID).Scan(&roleTenant, &isSystem, &roleName); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("role not found")
		}
		return fmt.Errorf("read role: %w", err)
	}
	if !assignableAcrossTenants(roleTenant, isSystem, groupTenant) {
		return fmt.Errorf("%w: %q", ErrCrossTenantRole, roleName)
	}
	_, err := db(ctx, s.pool).Exec(ctx,
		`INSERT INTO group_roles (group_id, role_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
		groupID, roleID,
	)
	if err != nil {
		return fmt.Errorf("failed to add role to group: %w", err)
	}
	return nil
}

func (s *GroupStore) RemoveRole(ctx context.Context, groupID, roleID uuid.UUID) error {
	_, err := db(ctx, s.pool).Exec(ctx,
		`DELETE FROM group_roles WHERE group_id = $1 AND role_id = $2`, groupID, roleID,
	)
	if err != nil {
		return fmt.Errorf("failed to remove role from group: %w", err)
	}
	return nil
}

func (s *GroupStore) ListRoles(ctx context.Context, groupID uuid.UUID) ([]model.Role, error) {
	rows, err := db(ctx, s.pool).Query(ctx,
		`SELECT r.id, r.tenant_id, r.name, r.description, r.is_system, r.version, r.created_at, r.updated_at
		 FROM roles r
		 INNER JOIN group_roles gr ON gr.role_id = r.id
		 WHERE gr.group_id = $1
		 ORDER BY r.name`, groupID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to list group roles: %w", err)
	}
	defer rows.Close()

	var roles []model.Role
	for rows.Next() {
		var r model.Role
		if err := rows.Scan(&r.ID, &r.TenantID, &r.Name, &r.Description, &r.IsSystem, &r.Version, &r.CreatedAt, &r.UpdatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan role: %w", err)
		}
		roles = append(roles, r)
	}
	return roles, nil
}

// ListByUser returns the groups a user belongs to.
func (s *GroupStore) ListByUser(ctx context.Context, userID uuid.UUID) ([]model.Group, error) {
	rows, err := db(ctx, s.pool).Query(ctx,
		`SELECT g.id, g.tenant_id, g.name, g.description, g.created_at, g.updated_at
		 FROM groups g
		 INNER JOIN group_members gm ON gm.group_id = g.id
		 WHERE gm.user_id = $1
		 ORDER BY g.name`, userID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to list user's groups: %w", err)
	}
	defer rows.Close()

	var groups []model.Group
	for rows.Next() {
		var g model.Group
		if err := rows.Scan(&g.ID, &g.TenantID, &g.Name, &g.Description, &g.CreatedAt, &g.UpdatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan group: %w", err)
		}
		groups = append(groups, g)
	}
	return groups, nil
}
