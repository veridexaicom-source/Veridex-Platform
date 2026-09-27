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

type SSOStore struct {
	pool *pgxpool.Pool
}

func NewSSOStore(pool *pgxpool.Pool) *SSOStore {
	return &SSOStore{pool: pool}
}

func (s *SSOStore) Create(ctx context.Context, tenantID uuid.UUID, req *model.CreateSSOProviderRequest, createdBy uuid.UUID) (*model.SSOProvider, error) {
	var p model.SSOProvider
	err := db(ctx, s.pool).QueryRow(ctx,
		`INSERT INTO sso_providers (tenant_id, provider_type, display_name, config, enabled, created_by)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING id, tenant_id, provider_type, display_name, config, enabled, created_by, created_at, updated_at`,
		tenantID, req.ProviderType, req.DisplayName, req.Config, req.Enabled, createdBy,
	).Scan(&p.ID, &p.TenantID, &p.ProviderType, &p.DisplayName, &p.Config, &p.Enabled, &p.CreatedBy, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("create sso provider: %w", err)
	}
	return &p, nil
}

func (s *SSOStore) Get(ctx context.Context, tenantID, id uuid.UUID) (*model.SSOProvider, error) {
	var p model.SSOProvider
	err := db(ctx, s.pool).QueryRow(ctx,
		`SELECT id, tenant_id, provider_type, display_name, config, enabled, created_by, created_at, updated_at
		 FROM sso_providers WHERE id = $1 AND tenant_id = $2`,
		id, tenantID,
	).Scan(&p.ID, &p.TenantID, &p.ProviderType, &p.DisplayName, &p.Config, &p.Enabled, &p.CreatedBy, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("sso provider not found")
		}
		return nil, fmt.Errorf("get sso provider: %w", err)
	}
	return &p, nil
}

// GetByIDAnyTenant looks up a provider by ID alone, used only by the
// unauthenticated login/callback routes (D164's GET /v1/auth/sso/{id}/...)
// where the caller has no tenant context yet -- the provider ID itself is
// the tenant selector. Never used by tenant-scoped admin routes.
func (s *SSOStore) GetByIDAnyTenant(ctx context.Context, id uuid.UUID) (*model.SSOProvider, error) {
	var p model.SSOProvider
	err := db(ctx, s.pool).QueryRow(ctx,
		`SELECT id, tenant_id, provider_type, display_name, config, enabled, created_by, created_at, updated_at
		 FROM sso_providers WHERE id = $1`,
		id,
	).Scan(&p.ID, &p.TenantID, &p.ProviderType, &p.DisplayName, &p.Config, &p.Enabled, &p.CreatedBy, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("sso provider not found")
		}
		return nil, fmt.Errorf("get sso provider: %w", err)
	}
	return &p, nil
}

func (s *SSOStore) List(ctx context.Context, tenantID uuid.UUID) ([]model.SSOProvider, error) {
	rows, err := db(ctx, s.pool).Query(ctx,
		`SELECT id, tenant_id, provider_type, display_name, config, enabled, created_by, created_at, updated_at
		 FROM sso_providers WHERE tenant_id = $1 ORDER BY created_at DESC`,
		tenantID,
	)
	if err != nil {
		return nil, fmt.Errorf("list sso providers: %w", err)
	}
	defer rows.Close()

	var providers []model.SSOProvider
	for rows.Next() {
		var p model.SSOProvider
		if err := rows.Scan(&p.ID, &p.TenantID, &p.ProviderType, &p.DisplayName, &p.Config, &p.Enabled, &p.CreatedBy, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan sso provider: %w", err)
		}
		providers = append(providers, p)
	}
	return providers, nil
}

func (s *SSOStore) Update(ctx context.Context, tenantID, id uuid.UUID, req *model.UpdateSSOProviderRequest) (*model.SSOProvider, error) {
	query := "UPDATE sso_providers SET updated_at = now()"
	args := []interface{}{}
	argIdx := 1

	if req.DisplayName != nil {
		query += fmt.Sprintf(", display_name = $%d", argIdx)
		args = append(args, *req.DisplayName)
		argIdx++
	}
	if req.Config != nil {
		query += fmt.Sprintf(", config = $%d", argIdx)
		args = append(args, *req.Config)
		argIdx++
	}
	if req.Enabled != nil {
		query += fmt.Sprintf(", enabled = $%d", argIdx)
		args = append(args, *req.Enabled)
		argIdx++
	}

	query += fmt.Sprintf(" WHERE id = $%d AND tenant_id = $%d", argIdx, argIdx+1)
	args = append(args, id, tenantID)

	tag, err := db(ctx, s.pool).Exec(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("update sso provider: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return nil, fmt.Errorf("sso provider not found")
	}

	return s.Get(ctx, tenantID, id)
}

func (s *SSOStore) Delete(ctx context.Context, tenantID, id uuid.UUID) error {
	tag, err := db(ctx, s.pool).Exec(ctx, `DELETE FROM sso_providers WHERE id = $1 AND tenant_id = $2`, id, tenantID)
	if err != nil {
		return fmt.Errorf("delete sso provider: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("sso provider not found")
	}
	return nil
}
