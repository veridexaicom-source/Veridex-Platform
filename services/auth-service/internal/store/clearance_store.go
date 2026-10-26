package store

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
)

// ClearanceStore holds the ingestion D98 clearance state (migration 042,
// plan AUTH-D98). Reads and writes run under ctx's RLS scope.
type ClearanceStore struct {
	pool *pgxpool.Pool
}

func NewClearanceStore(pool *pgxpool.Pool) *ClearanceStore {
	return &ClearanceStore{pool: pool}
}

// Get returns userID's clearance. A user with no row is at the defaults:
// public / public / epoch 0.
func (s *ClearanceStore) Get(ctx context.Context, userID uuid.UUID) (*model.Clearance, error) {
	c := model.Clearance{UserID: userID, ClearanceLevel: model.LevelPublic, MaxAssignableLevel: model.LevelPublic}
	err := db(ctx, s.pool).QueryRow(ctx,
		`SELECT tenant_id, clearance_level, max_assignable_level, revocation_epoch, updated_at, updated_by
		 FROM user_clearances WHERE user_id = $1`, userID,
	).Scan(&c.TenantID, &c.ClearanceLevel, &c.MaxAssignableLevel, &c.RevocationEpoch, &c.UpdatedAt, &c.UpdatedBy)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("get clearance: %w", err)
	}
	return &c, nil
}

// Set is SetForTarget with no tenant-admin condition. The clearance
// endpoints use SetForTarget.
func (s *ClearanceStore) Set(ctx context.Context, userID uuid.UUID, clearance, maxAssignable string, actor *uuid.UUID) (*model.Clearance, error) {
	return s.SetForTarget(ctx, userID, clearance, maxAssignable, actor, TargetAny)
}

// TargetRule is the tenant-admin condition SetForTarget checks on its target.
type TargetRule int

const (
	// TargetNotTenantAdmin is the tenant endpoint's rule: a tenant admin's
	// levels are set only on the platform path (C1).
	TargetNotTenantAdmin TargetRule = iota
	// TargetTenantAdmin is the platform endpoint's rule: the target must
	// hold the system tenant-admin role.
	TargetTenantAdmin
	// TargetAny checks no tenant-admin condition.
	TargetAny
)

var (
	ErrTargetIsTenantAdmin  = errors.New("target holds tenant-admin")
	ErrTargetNotTenantAdmin = errors.New("target does not hold tenant-admin")
)

// SetForTarget writes userID's two levels in one transaction. It locks the user row,
// then checks rule, then locks the clearance row, and raises
// revocation_epoch when either level goes down (plan annex section 1).
// Checking rule after the user lock serializes it with any tenant-admin
// grant or removal, which locks the same row (migration 043; plan AUTH-D98
// revision 9, C1), so the check sees every change that committed first. The
// user's tenant comes from the user's own row, read under ctx's scope, so a
// caller cannot write a clearance for a user it cannot see. The table's
// CHECK rejects max_assignable_level above clearance_level.
func (s *ClearanceStore) SetForTarget(ctx context.Context, userID uuid.UUID, clearance, maxAssignable string, actor *uuid.UUID, rule TargetRule) (*model.Clearance, error) {
	newRank, ok1 := model.LevelRank(clearance)
	newMaxRank, ok2 := model.LevelRank(maxAssignable)
	if !ok1 || !ok2 {
		return nil, fmt.Errorf("unknown classification level")
	}
	if newMaxRank > newRank {
		return nil, fmt.Errorf("max_assignable_level must not exceed clearance_level")
	}

	tx, err := db(ctx, s.pool).Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin clearance write: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after Commit

	var tenantID uuid.UUID
	if err := tx.QueryRow(ctx,
		`SELECT tenant_id FROM users WHERE id = $1 AND deleted_at IS NULL FOR UPDATE`, userID,
	).Scan(&tenantID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("lock user for clearance: %w", err)
	}

	isAdmin, err := holdsSystemRole(ctx, tx, userID, "tenant-admin")
	if err != nil {
		return nil, err
	}
	switch {
	case rule == TargetNotTenantAdmin && isAdmin:
		return nil, ErrTargetIsTenantAdmin
	case rule == TargetTenantAdmin && !isAdmin:
		return nil, ErrTargetNotTenantAdmin
	}

	oldClearance, oldMax := model.LevelPublic, model.LevelPublic
	if err := tx.QueryRow(ctx,
		`SELECT clearance_level, max_assignable_level FROM user_clearances WHERE user_id = $1 FOR UPDATE`, userID,
	).Scan(&oldClearance, &oldMax); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("read clearance: %w", err)
	}
	oldRank, _ := model.LevelRank(oldClearance)
	oldMaxRank, _ := model.LevelRank(oldMax)
	bump := int64(0)
	if newRank < oldRank || newMaxRank < oldMaxRank {
		bump = 1
	}

	if _, err := tx.Exec(ctx,
		`INSERT INTO user_clearances (user_id, tenant_id, clearance_level, max_assignable_level, revocation_epoch, updated_at, updated_by)
		 VALUES ($1, $2, $3, $4, 0, NOW(), $5)
		 ON CONFLICT (user_id) DO UPDATE SET
		     clearance_level = EXCLUDED.clearance_level,
		     max_assignable_level = EXCLUDED.max_assignable_level,
		     revocation_epoch = user_clearances.revocation_epoch + $6,
		     updated_at = NOW(),
		     updated_by = EXCLUDED.updated_by`,
		userID, tenantID, clearance, maxAssignable, actor, bump,
	); err != nil {
		return nil, fmt.Errorf("write clearance: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit clearance: %w", err)
	}
	return s.Get(ctx, userID)
}

// D98RoleNames are every role name the ingestion D98 contract knows. They
// are reserved: no tenant-owned role may carry one (RoleStore.Create and
// Update), and a tenant role that already does blocks ingestion exchange
// for its tenant until renamed (ReservedNameRoleCount).
var D98RoleNames = []string{"classification-approver", "break-glass-approver", "scan-exception-approver", "department-admin"}

// IssuableD98RoleNames are the D98 roles this plan may put in a token. The
// approver roles wait for plan AUTH-D98-C and are never issued (C6, OD-7).
var IssuableD98RoleNames = []string{"department-admin"}

// NormalizeRoleName is how reserved names are compared: case-folded and
// trimmed, so "Department-Admin " is the same name.
func NormalizeRoleName(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

// ReservedNameRoleCount counts tenantID's own roles whose normalized name is
// reserved. Run under the tenant's scope, so RLS shows it that tenant's
// roles; a count of 0 from a scope that cannot see the rows would be wrong,
// which is why the caller always runs it in the subject's tenant scope.
func (s *ClearanceStore) ReservedNameRoleCount(ctx context.Context, tenantID uuid.UUID) (int, error) {
	// The names are compared in Go, with the same NormalizeRoleName that
	// Create and Update use: SQL btrim trims spaces only, so a name ending in
	// a tab would otherwise escape the count (AUTH-D98 build review S2, R6).
	rows, err := db(ctx, s.pool).Query(ctx,
		`SELECT name FROM roles WHERE tenant_id = $1 AND tenant_id <> $2`, tenantID, systemTenantID)
	if err != nil {
		return 0, fmt.Errorf("count reserved-name roles: %w", err)
	}
	defer rows.Close()
	count := 0
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return 0, fmt.Errorf("count reserved-name roles: %w", err)
		}
		if IsReservedRoleName(name) {
			count++
		}
	}
	if err := rows.Err(); err != nil {
		return 0, fmt.Errorf("count reserved-name roles: %w", err)
	}
	return count, nil
}

// IssuedD98Roles returns the D98 roles userID holds that this plan may
// issue: direct user_roles rows on a role owned by the system tenant only,
// never a group role and never a tenant-owned row with the same name.
// Within the system tenant a name is unique (UNIQUE(tenant_id, name)), so
// tenant plus name identifies one role row.
func (s *ClearanceStore) IssuedD98Roles(ctx context.Context, userID uuid.UUID) ([]string, error) {
	rows, err := db(ctx, s.pool).Query(ctx,
		`SELECT r.name FROM user_roles ur JOIN roles r ON r.id = ur.role_id
		 WHERE ur.user_id = $1 AND r.tenant_id = $2 AND r.is_system AND r.name = ANY($3::text[])
		 ORDER BY r.name`,
		userID, systemTenantID, IssuableD98RoleNames,
	)
	if err != nil {
		return nil, fmt.Errorf("get issued D98 roles: %w", err)
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			return nil, fmt.Errorf("scan D98 role: %w", err)
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

// HoldsSystemRole reports whether userID holds the system-tenant role name
// through a direct user_roles row.
func (s *ClearanceStore) HoldsSystemRole(ctx context.Context, userID uuid.UUID, name string) (bool, error) {
	return holdsSystemRole(ctx, db(ctx, s.pool), userID, name)
}

func holdsSystemRole(ctx context.Context, q DBTX, userID uuid.UUID, name string) (bool, error) {
	var held bool
	if err := q.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM user_roles ur JOIN roles r ON r.id = ur.role_id
		                WHERE ur.user_id = $1 AND r.tenant_id = $2 AND r.is_system AND r.name = $3)`,
		userID, systemTenantID, name,
	).Scan(&held); err != nil {
		return false, fmt.Errorf("check system role: %w", err)
	}
	return held, nil
}

// SystemRoleID returns the ID of the system-tenant role name.
func (s *ClearanceStore) SystemRoleID(ctx context.Context, name string) (uuid.UUID, error) {
	var id uuid.UUID
	if err := db(ctx, s.pool).QueryRow(ctx,
		`SELECT id FROM roles WHERE tenant_id = $1 AND name = $2 AND is_system`, systemTenantID, name,
	).Scan(&id); err != nil {
		return uuid.Nil, fmt.Errorf("get system role %q: %w", name, err)
	}
	return id, nil
}
