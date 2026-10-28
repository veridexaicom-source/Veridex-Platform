package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
)

type RoleStore struct {
	pool *pgxpool.Pool
}

func NewRoleStore(pool *pgxpool.Pool) *RoleStore {
	return &RoleStore{pool: pool}
}

// systemTenantID is the one tenant migrations/004_seed_data.up.sql actually
// seeds "superadmin"/"tenant-admin" under (both is_system=true there). Roles
// carry a (tenant_id, name) UNIQUE constraint, not a globally unique name,
// so nothing at the schema layer stopped a second, tenant-scoped role from
// reusing either name in a DIFFERENT tenant before reservedRoleNames below.
var systemTenantID = uuid.MustParse("00000000-0000-0000-0000-000000000000")

// reservedRoleNames are the domain-defining role names every downstream
// consumer trusts as a bare string match with no tenant-awareness of its
// own -- token_service.go's scope-granting switch (GenerateTokenPair) and
// hitl-service's store.ClassifyAuthorityDomain (T-14c's break-glass
// authority-domain check, corrected 2026-08-12) both do exactly that.
// Reserved here, at creation, is where this belongs: every consumer that
// trusts these names is right to trust them PROVIDED no second role can
// ever exist with the same name outside the system tenant -- this is that
// guarantee's one enforcement point, not a policy each consumer should
// have to re-implement.
//
// FOUND BY: T-14c's independent security review (2026-08-12) -- a tenant
// admin (POST /admin/users -- no, /admin/roles, TenantAdminGuard-scoped to
// their own tenant_id) could create a role named "superadmin" in their OWN
// tenant, which the per-tenant-unique constraint does not reject (a
// different tenant_id is not a conflict). That role could not be
// self-assigned (role-to-user assignment is a SEPARATE, AdminGuard-gated
// platform action), but any downstream consumer trusting the bare name
// string would misclassify a holder of it as platform-domain authority.
//
// The ingestion D98 role names are reserved the same way (plan AUTH-D98,
// C6), and every name is compared case-folded and trimmed
// (NormalizeRoleName). The check runs on Update as well as Create: before
// AUTH-D98 a rename skipped it, so a tenant admin could rename a held
// custom role to "superadmin" and its holders got admin:* at their next
// login (found by the AUTH-D98 plan review, PS2).
var reservedRoleNames = map[string]bool{
	"superadmin":              true,
	"tenant-admin":            true,
	"classification-approver": true,
	"break-glass-approver":    true,
	"scan-exception-approver": true,
	"department-admin":        true,
}

// ErrReservedRoleName is returned when any caller, in any tenant including
// the system tenant, attempts to create a role using one of
// reservedRoleNames, or to rename a role to one. The system rows that carry
// these names come only from migrations and seed SQL (AUTH-ROLE-1, R2).
var ErrReservedRoleName = errors.New("role name is reserved for system-tenant roles")

// IsReservedRoleName reports whether name, normalized, is reserved.
func IsReservedRoleName(name string) bool {
	return reservedRoleNames[NormalizeRoleName(name)]
}

// IssuableInToken reports whether role r may put its name in a token. A
// reserved name (superadmin, tenant-admin and the D98 names) counts only on
// the system tenant's own is_system row, so a tenant-owned row carrying one,
// for example a role renamed before Update refused it, grants nothing
// (AUTH-D98 build review S1).
func IssuableInToken(r model.Role) bool {
	return !IsReservedRoleName(r.Name) || (r.TenantID == systemTenantID && r.IsSystem)
}

// isD98RoleName reports whether name, normalized, is an ingestion D98 role
// name. No API path may create one in any tenant, the system tenant
// included: migration 042 seeds the one system department-admin row, and
// the approver roles wait for plan AUTH-D98-C (C6, OD-7). Found by the
// AUTH-D98 gate tests (AD-G1): a superadmin, whose own tenant is the system
// tenant, could otherwise create and grant them.
func isD98RoleName(name string) bool {
	n := NormalizeRoleName(name)
	for _, d := range D98RoleNames {
		if n == d {
			return true
		}
	}
	return false
}

// approverRoleNames are the D98 approver roles: never grantable in this plan.
var approverRoleNames = map[string]bool{
	"classification-approver": true,
	"break-glass-approver":    true,
	"scan-exception-approver": true,
}

// ErrRoleNotGrantable refuses assigning an approver role (AUTH-D98 C6).
var ErrRoleNotGrantable = errors.New("role cannot be granted until plan AUTH-D98-C")

// ErrCrossTenantRole refuses assigning a role owned by another tenant. Only
// the system tenant's is_system rows are assignable across tenants
// (AUTH-ROLE-1, R3).
var ErrCrossTenantRole = errors.New("role belongs to another tenant")

// assignableAcrossTenants reports whether a role owned by roleTenant may be
// assigned to a user or group of ownerTenant.
func assignableAcrossTenants(roleTenant uuid.UUID, isSystem bool, ownerTenant uuid.UUID) bool {
	return roleTenant == ownerTenant || (roleTenant == systemTenantID && isSystem)
}

// GrantsInTenant reports whether role r, held by a user of userTenant, may
// put its name in that user's token or principal: IssuableInToken admits it,
// and assignableAcrossTenants does too. A legacy cross-tenant user_roles row
// from before R3 grants nothing, even where a platform-scope read sees it
// (impersonation, the principal endpoint; AUTH-ROLE-1 build review B1-S2).
func GrantsInTenant(r model.Role, userTenant uuid.UUID) bool {
	return IssuableInToken(r) && assignableAcrossTenants(r.TenantID, r.IsSystem, userTenant)
}

// ErrRoleNotFound and ErrGroupNotFound let the admin assignment handlers
// answer 404 for an unknown ID (AUTH-ROLE-1 build review B1-S4).
var (
	ErrRoleNotFound  = errors.New("role not found")
	ErrGroupNotFound = errors.New("group not found")
)

func (s *RoleStore) Create(ctx context.Context, tenantID uuid.UUID, req *model.CreateRoleRequest) (*model.Role, error) {
	if isD98RoleName(req.Name) || IsReservedRoleName(req.Name) {
		return nil, fmt.Errorf("%w: %q", ErrReservedRoleName, req.Name)
	}
	if err := checkNewRoleName(req.Name); err != nil {
		return nil, fmt.Errorf("%w: %q", err, req.Name)
	}

	id := uuid.New()

	role := &model.Role{
		ID:          id,
		TenantID:    tenantID,
		Name:        req.Name,
		Description: req.Description,
		IsSystem:    false,
		Version:     1,
	}

	_, err := db(ctx, s.pool).Exec(ctx,
		`INSERT INTO roles (id, tenant_id, name, description, is_system, version, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, NOW(), NOW())`,
		role.ID, role.TenantID, role.Name, role.Description, role.IsSystem, role.Version,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create role: %w", err)
	}

	return role, nil
}

func (s *RoleStore) Get(ctx context.Context, id uuid.UUID) (*model.Role, error) {
	var r model.Role
	err := db(ctx, s.pool).QueryRow(ctx,
		`SELECT id, tenant_id, name, description, is_system, version, created_at, updated_at
		 FROM roles WHERE id = $1`, id,
	).Scan(&r.ID, &r.TenantID, &r.Name, &r.Description, &r.IsSystem, &r.Version, &r.CreatedAt, &r.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("role not found")
		}
		return nil, fmt.Errorf("failed to get role: %w", err)
	}
	return &r, nil
}

func (s *RoleStore) GetByName(ctx context.Context, tenantID uuid.UUID, name string) (*model.Role, error) {
	var r model.Role
	err := db(ctx, s.pool).QueryRow(ctx,
		`SELECT id, tenant_id, name, description, is_system, version, created_at, updated_at
		 FROM roles WHERE tenant_id = $1 AND name = $2`, tenantID, name,
	).Scan(&r.ID, &r.TenantID, &r.Name, &r.Description, &r.IsSystem, &r.Version, &r.CreatedAt, &r.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("role not found")
		}
		return nil, fmt.Errorf("failed to get role by name: %w", err)
	}
	return &r, nil
}

func (s *RoleStore) List(ctx context.Context, tenantID uuid.UUID) ([]model.Role, error) {
	rows, err := db(ctx, s.pool).Query(ctx,
		`SELECT id, tenant_id, name, description, is_system, version, created_at, updated_at
		 FROM roles WHERE tenant_id = $1 ORDER BY name`, tenantID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to list roles: %w", err)
	}
	defer rows.Close()

	var roles []model.Role
	for rows.Next() {
		var r model.Role
		err := rows.Scan(&r.ID, &r.TenantID, &r.Name, &r.Description, &r.IsSystem, &r.Version, &r.CreatedAt, &r.UpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan role: %w", err)
		}
		roles = append(roles, r)
	}

	return roles, nil
}

// ErrSystemRole refuses renaming, editing or deleting an is_system role:
// deleting the system superadmin row would cascade every assignment and lock
// out every platform admin, and renaming a system row would change what its
// holders' names mean (AUTH-ROLE-1, R5). Recovery from a missing system row
// is a forward migration.
var ErrSystemRole = errors.New("system roles cannot be changed or deleted")

func (s *RoleStore) Update(ctx context.Context, id uuid.UUID, req *model.UpdateRoleRequest) (*model.Role, error) {
	role, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if role.IsSystem {
		return nil, ErrSystemRole
	}

	// Only a name that changes is checked, so a description-only update
	// that resends an existing name keeps working (AUTH-ROLE-1, R2).
	if req.Name != nil && *req.Name != role.Name {
		if IsReservedRoleName(*req.Name) {
			return nil, fmt.Errorf("%w: %q", ErrReservedRoleName, *req.Name)
		}
		if err := checkNewRoleName(*req.Name); err != nil {
			return nil, fmt.Errorf("%w: %q", err, *req.Name)
		}
		role.Name = *req.Name
	}
	if req.Description != nil {
		role.Description = *req.Description
	}

	_, err = db(ctx, s.pool).Exec(ctx,
		`UPDATE roles SET name = $2, description = $3, updated_at = NOW() WHERE id = $1`,
		id, role.Name, role.Description,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to update role: %w", err)
	}

	return s.Get(ctx, id)
}

func (s *RoleStore) Delete(ctx context.Context, id uuid.UUID) error {
	role, err := s.Get(ctx, id)
	if err != nil {
		return err
	}

	if role.IsSystem {
		return ErrSystemRole
	}

	_, err = db(ctx, s.pool).Exec(ctx,
		`DELETE FROM roles WHERE id = $1`, id,
	)
	if err != nil {
		return fmt.Errorf("failed to delete role: %w", err)
	}

	return nil
}

func (s *RoleStore) AddPermission(ctx context.Context, roleID, permissionID uuid.UUID) error {
	_, err := db(ctx, s.pool).Exec(ctx,
		`INSERT INTO role_permissions (role_id, permission_id)
		 VALUES ($1, $2) ON CONFLICT DO NOTHING`,
		roleID, permissionID,
	)
	if err != nil {
		return fmt.Errorf("failed to add permission to role: %w", err)
	}

	_, err = db(ctx, s.pool).Exec(ctx,
		`UPDATE roles SET version = version + 1, updated_at = NOW() WHERE id = $1`, roleID,
	)
	if err != nil {
		return fmt.Errorf("failed to increment role version: %w", err)
	}

	return nil
}

func (s *RoleStore) RemovePermission(ctx context.Context, roleID, permissionID uuid.UUID) error {
	_, err := db(ctx, s.pool).Exec(ctx,
		`DELETE FROM role_permissions WHERE role_id = $1 AND permission_id = $2`,
		roleID, permissionID,
	)
	if err != nil {
		return fmt.Errorf("failed to remove permission from role: %w", err)
	}

	_, err = db(ctx, s.pool).Exec(ctx,
		`UPDATE roles SET version = version + 1, updated_at = NOW() WHERE id = $1`, roleID,
	)
	if err != nil {
		return fmt.Errorf("failed to increment role version: %w", err)
	}

	return nil
}

func (s *RoleStore) AssignToUser(ctx context.Context, userID, roleID uuid.UUID) error {
	_, err := s.AssignToUserAuditingReset(ctx, userID, roleID)
	return err
}

// ClearanceReset holds the levels a tenant-admin assignment lowered:
// migration 043's trigger resets them to public in the same transaction
// (plan AUTH-D98 revision 9, C1).
type ClearanceReset struct {
	ClearanceLevel     string
	MaxAssignableLevel string
}

// AssignToUserAuditingReset assigns roleID to userID. When roleID is the
// system tenant-admin role and the row is new, it returns the user's levels
// from before the reset, for the audit entry; otherwise nil.
func (s *RoleStore) AssignToUserAuditingReset(ctx context.Context, userID, roleID uuid.UUID) (*ClearanceReset, error) {
	tx, err := db(ctx, s.pool).Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin role assignment: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after Commit

	// An approver role is never granted, whatever row carries the name
	// (AUTH-D98 C6). An unreadable role is refused too.
	var name string
	var roleTenant uuid.UUID
	var isSystem bool
	if err := tx.QueryRow(ctx, `SELECT name, tenant_id, is_system FROM roles WHERE id = $1`, roleID).Scan(&name, &roleTenant, &isSystem); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRoleNotFound
		}
		return nil, fmt.Errorf("failed to read role: %w", err)
	}
	if approverRoleNames[NormalizeRoleName(name)] {
		return nil, fmt.Errorf("%w: %q", ErrRoleNotGrantable, name)
	}

	// The user's tenant decides which roles it may hold, and an unknown user
	// is a 404 for every role (AUTH-ROLE-1, R3 and R9).
	var userTenant uuid.UUID
	if err := tx.QueryRow(ctx, `SELECT tenant_id FROM users WHERE id = $1`, userID).Scan(&userTenant); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("read user for role assignment: %w", err)
	}
	if !assignableAcrossTenants(roleTenant, isSystem, userTenant) {
		return nil, fmt.Errorf("%w: %q", ErrCrossTenantRole, name)
	}

	var before *ClearanceReset
	if roleTenant == systemTenantID && isSystem && name == "tenant-admin" {
		// The users row first, then user_clearances: the order every
		// clearance write uses (migration 043), so this read sees the levels
		// the reset is about to lower.
		var locked uuid.UUID
		if err := tx.QueryRow(ctx, `SELECT id FROM users WHERE id = $1 FOR KEY SHARE`, userID).Scan(&locked); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, ErrUserNotFound
			}
			return nil, fmt.Errorf("lock user for role assignment: %w", err)
		}
		before = &ClearanceReset{ClearanceLevel: model.LevelPublic, MaxAssignableLevel: model.LevelPublic}
		if err := tx.QueryRow(ctx,
			`SELECT clearance_level, max_assignable_level FROM user_clearances WHERE user_id = $1`, userID,
		).Scan(&before.ClearanceLevel, &before.MaxAssignableLevel); err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("read clearance before assignment: %w", err)
		}
	}

	tag, err := tx.Exec(ctx,
		`INSERT INTO user_roles (user_id, role_id)
		 VALUES ($1, $2) ON CONFLICT DO NOTHING`,
		userID, roleID,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" && pgErr.ConstraintName == "user_roles_user_id_fkey" {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("failed to assign role to user: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit role assignment: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return nil, nil
	}
	return before, nil
}

func (s *RoleStore) RemoveFromUser(ctx context.Context, userID, roleID uuid.UUID) error {
	_, err := db(ctx, s.pool).Exec(ctx,
		`DELETE FROM user_roles WHERE user_id = $1 AND role_id = $2`,
		userID, roleID,
	)
	if err != nil {
		return fmt.Errorf("failed to remove role from user: %w", err)
	}
	return nil
}

func (s *RoleStore) GetByUser(ctx context.Context, userID uuid.UUID) ([]model.Role, error) {
	rows, err := db(ctx, s.pool).Query(ctx,
		`SELECT r.id, r.tenant_id, r.name, r.description, r.is_system, r.version, r.created_at, r.updated_at
		 FROM roles r
		 INNER JOIN user_roles ur ON ur.role_id = r.id
		 WHERE ur.user_id = $1
		 ORDER BY r.name`, userID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get user roles: %w", err)
	}
	defer rows.Close()

	var roles []model.Role
	for rows.Next() {
		var r model.Role
		err := rows.Scan(&r.ID, &r.TenantID, &r.Name, &r.Description, &r.IsSystem, &r.Version, &r.CreatedAt, &r.UpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan role: %w", err)
		}
		roles = append(roles, r)
	}

	return roles, nil
}

// GetUserIDsByRoleName returns the active users, WITHIN tenantID, holding
// roleName -- e.g. every tenant-admin, for Gate 1's manual-escalation
// notification (services/hitl-service). Scoped by the USER's tenant_id, not
// the role's: reservedRoleNames ("tenant-admin", "superadmin") exist only as
// systemTenantID rows seeded by migrations (RoleStore.Create refuses them
// in every tenant), so exactly
// one "tenant-admin" role row exists platform-wide, held by users across
// every tenant -- filtering on the role's own tenant_id would match no one
// outside the system tenant. "Tenant-admin of tenant X" is therefore
// membership in that one role PLUS u.tenant_id = X, not a per-tenant role
// row.
// Deleted or non-active users are excluded, matching GetActivatableByEmailGlobal's
// existing filter in user_store.go.
// GetUserIDsBySystemRole returns tenantID's active users who hold the
// system tenant's is_system role roleName through a direct row. A
// tenant-owned role with the same name does not count (AUTH-ROLE-1, R3).
func (s *RoleStore) GetUserIDsBySystemRole(ctx context.Context, tenantID uuid.UUID, roleName string) ([]uuid.UUID, error) {
	rows, err := db(ctx, s.pool).Query(ctx,
		`SELECT u.id
		 FROM users u
		 INNER JOIN user_roles ur ON ur.user_id = u.id
		 INNER JOIN roles r ON r.id = ur.role_id
		 WHERE u.tenant_id = $1 AND r.name = $2
		   AND r.tenant_id = $3 AND r.is_system
		   AND u.deleted_at IS NULL AND u.status = 'active'
		 ORDER BY u.id`, tenantID, roleName, systemTenantID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get user ids by role name: %w", err)
	}
	defer rows.Close()

	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("failed to scan user id: %w", err)
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (s *RoleStore) GetRolePermissions(ctx context.Context, roleID uuid.UUID) ([]model.Permission, error) {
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

func (s *RoleStore) GetGroupIDsByUser(ctx context.Context, userID uuid.UUID) ([]uuid.UUID, error) {
	rows, err := db(ctx, s.pool).Query(ctx, `SELECT group_id FROM group_members WHERE user_id=$1 ORDER BY group_id`, userID)
	if err != nil {
		return nil, fmt.Errorf("get user group ids: %w", err)
	}
	defer rows.Close()
	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}
