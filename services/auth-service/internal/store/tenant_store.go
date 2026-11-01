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

type TenantStore struct {
	pool      *pgxpool.Pool
	accessTTL time.Duration
}

// WithAccessTokenTTL sets the access-token lifetime that a tenant's
// lockout cutoffs must outlive (TOKEN_TTL). Unset, 24 h is assumed.
func (s *TenantStore) WithAccessTokenTTL(d time.Duration) *TenantStore {
	s.accessTTL = d
	return s
}

func NewTenantStore(pool *pgxpool.Pool) *TenantStore {
	return &TenantStore{pool: pool}
}

func (s *TenantStore) Create(ctx context.Context, req *model.CreateTenantRequest) (*model.Tenant, error) {
	id := uuid.New()
	now := time.Now()

	settings := req.Settings
	if settings == nil {
		settings = model.JSONB{}
	}

	tenantType := req.Type
	if tenantType == "" {
		tenantType = "customer"
	}

	tenant := &model.Tenant{
		ID:        id,
		Name:      req.Name,
		Slug:      req.Slug,
		Status:    "active",
		Type:      tenantType,
		Settings:  settings,
		CreatedAt: now,
		UpdatedAt: now,
	}

	_, err := db(ctx, s.pool).Exec(ctx,
		`INSERT INTO tenants (id, name, slug, status, type, settings, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		tenant.ID, tenant.Name, tenant.Slug, tenant.Status, tenant.Type, tenant.Settings,
		tenant.CreatedAt, tenant.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create tenant: %w", err)
	}

	return tenant, nil
}

func (s *TenantStore) Get(ctx context.Context, id uuid.UUID) (*model.Tenant, error) {
	var t model.Tenant
	err := db(ctx, s.pool).QueryRow(ctx,
		`SELECT id, name, slug, status, type, settings, created_at, updated_at, deleted_at
		 FROM tenants WHERE id = $1 AND deleted_at IS NULL`, id,
	).Scan(&t.ID, &t.Name, &t.Slug, &t.Status, &t.Type, &t.Settings, &t.CreatedAt, &t.UpdatedAt, &t.DeletedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("tenant not found")
		}
		return nil, fmt.Errorf("failed to get tenant: %w", err)
	}
	return &t, nil
}

func (s *TenantStore) GetBySlug(ctx context.Context, slug string) (*model.Tenant, error) {
	var t model.Tenant
	err := db(ctx, s.pool).QueryRow(ctx,
		`SELECT id, name, slug, status, type, settings, created_at, updated_at, deleted_at
		 FROM tenants WHERE slug = $1 AND deleted_at IS NULL`, slug,
	).Scan(&t.ID, &t.Name, &t.Slug, &t.Status, &t.Type, &t.Settings, &t.CreatedAt, &t.UpdatedAt, &t.DeletedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("tenant not found")
		}
		return nil, fmt.Errorf("failed to get tenant by slug: %w", err)
	}
	return &t, nil
}

func (s *TenantStore) List(ctx context.Context, status string) ([]model.Tenant, error) {
	query := `SELECT id, name, slug, status, type, settings, created_at, updated_at, deleted_at
	          FROM tenants WHERE deleted_at IS NULL`
	args := []interface{}{}

	if status != "" {
		query += " AND status = $1"
		args = append(args, status)
	}

	query += " ORDER BY created_at DESC"

	rows, err := db(ctx, s.pool).Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list tenants: %w", err)
	}
	defer rows.Close()

	var tenants []model.Tenant
	for rows.Next() {
		var t model.Tenant
		err := rows.Scan(&t.ID, &t.Name, &t.Slug, &t.Status, &t.Type, &t.Settings, &t.CreatedAt, &t.UpdatedAt, &t.DeletedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan tenant: %w", err)
		}
		tenants = append(tenants, t)
	}

	return tenants, nil
}

func (s *TenantStore) Update(ctx context.Context, id uuid.UUID, req *model.UpdateTenantRequest) (*model.Tenant, error) {
	query := "UPDATE tenants SET updated_at = NOW()"
	args := []interface{}{}
	argIdx := 1

	if req.Name != nil {
		query += fmt.Sprintf(", name = $%d", argIdx)
		args = append(args, *req.Name)
		argIdx++
	}
	if req.Status != nil {
		query += fmt.Sprintf(", status = $%d", argIdx)
		args = append(args, *req.Status)
		argIdx++
	}
	if req.Settings != nil {
		query += fmt.Sprintf(", settings = $%d", argIdx)
		args = append(args, *req.Settings)
		argIdx++
	}

	query += fmt.Sprintf(" WHERE id = $%d AND deleted_at IS NULL", argIdx)
	args = append(args, id)

	leavesActive := req.Status != nil && *req.Status != "active"
	if leavesActive {
		if err := guardSystemTenant(id); err != nil {
			return nil, err
		}
	}
	// A suspension raises every user's epoch and writes their cutoffs, so it
	// can lose a deadlock to a bulk writer; it is retried (AUTH-ROLE-1, R8).
	if err := retryOnDeadlock(ctx, func() error {
		tx, err := db(ctx, s.pool).Begin(ctx)
		if err != nil {
			return fmt.Errorf("begin tenant update: %w", err)
		}
		defer tx.Rollback(ctx)
		if _, err := tx.Exec(ctx, query, args...); err != nil {
			return fmt.Errorf("failed to update tenant: %w", err)
		}
		if leavesActive {
			if err := revokeTenantAccessTx(ctx, tx, id, s.accessTTL); err != nil {
				return err
			}
		}
		if err := tx.Commit(ctx); err != nil {
			return fmt.Errorf("commit tenant update: %w", err)
		}
		return nil
	}); err != nil {
		return nil, err
	}

	return s.Get(ctx, id)
}

func (s *TenantStore) SoftDelete(ctx context.Context, id uuid.UUID) error {
	if err := guardSystemTenant(id); err != nil {
		return err
	}
	now := time.Now()
	return retryOnDeadlock(ctx, func() error {
		tx, err := db(ctx, s.pool).Begin(ctx)
		if err != nil {
			return fmt.Errorf("begin tenant delete: %w", err)
		}
		defer tx.Rollback(ctx)
		_, err = tx.Exec(ctx,
			`UPDATE tenants SET deleted_at = $1, updated_at = $1 WHERE id = $2 AND deleted_at IS NULL`,
			now, id,
		)
		if err == nil {
			err = revokeTenantAccessTx(ctx, tx, id, s.accessTTL)
		}
		if err == nil {
			err = tx.Commit(ctx)
		}
		if err != nil {
			return fmt.Errorf("failed to soft delete tenant: %w", err)
		}
		return nil
	})
}
