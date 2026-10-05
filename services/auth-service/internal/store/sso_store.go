package store

import (
	"context"
	"encoding/json"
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

// SSOClientSecret is an already-encrypted OIDC client secret and the version
// of the key that encrypted it. The store never sees plaintext.
type SSOClientSecret struct {
	Encrypted  string
	KeyVersion int
}

// Create inserts a provider under the caller-chosen id. The id is chosen
// before the insert because the client secret's ciphertext is bound to it.
// secret is nil for SAML.
func (s *SSOStore) Create(ctx context.Context, id, tenantID uuid.UUID, req *model.CreateSSOProviderRequest, secret *SSOClientSecret, createdBy uuid.UUID) (*model.SSOProvider, error) {
	var enc *string
	var ver *int
	if secret != nil {
		enc, ver = &secret.Encrypted, &secret.KeyVersion
	}
	var p model.SSOProvider
	err := db(ctx, s.pool).QueryRow(ctx,
		`INSERT INTO sso_providers (id, tenant_id, provider_type, display_name, config, enabled, created_by, client_secret_encrypted, client_secret_key_version)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		 RETURNING id, tenant_id, provider_type, display_name, config, enabled, created_by, created_at, updated_at, client_secret_encrypted, client_secret_key_version`,
		id, tenantID, req.ProviderType, req.DisplayName, req.Config, req.Enabled, createdBy, enc, ver,
	).Scan(ssoProviderDest(&p)...)
	if err != nil {
		return nil, fmt.Errorf("create sso provider: %w", err)
	}
	p.HasClientSecret = p.ClientSecretEncrypted != nil
	return &p, nil
}

func (s *SSOStore) Get(ctx context.Context, tenantID, id uuid.UUID) (*model.SSOProvider, error) {
	var p model.SSOProvider
	err := db(ctx, s.pool).QueryRow(ctx,
		`SELECT id, tenant_id, provider_type, display_name, config, enabled, created_by, created_at, updated_at, client_secret_encrypted, client_secret_key_version
		 FROM sso_providers WHERE id = $1 AND tenant_id = $2`,
		id, tenantID,
	).Scan(ssoProviderDest(&p)...)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("sso provider not found")
		}
		return nil, fmt.Errorf("get sso provider: %w", err)
	}
	p.HasClientSecret = p.ClientSecretEncrypted != nil
	return &p, nil
}

// GetByIDAnyTenant looks up a provider by ID alone, used only by the
// unauthenticated login/callback routes (D164's GET /v1/auth/sso/{id}/...)
// where the caller has no tenant context yet -- the provider ID itself is
// the tenant selector. Never used by tenant-scoped admin routes.
func (s *SSOStore) GetByIDAnyTenant(ctx context.Context, id uuid.UUID) (*model.SSOProvider, error) {
	var p model.SSOProvider
	err := db(ctx, s.pool).QueryRow(ctx,
		`SELECT id, tenant_id, provider_type, display_name, config, enabled, created_by, created_at, updated_at, client_secret_encrypted, client_secret_key_version
		 FROM sso_providers WHERE id = $1`,
		id,
	).Scan(ssoProviderDest(&p)...)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("sso provider not found")
		}
		return nil, fmt.Errorf("get sso provider: %w", err)
	}
	p.HasClientSecret = p.ClientSecretEncrypted != nil
	return &p, nil
}

func (s *SSOStore) List(ctx context.Context, tenantID uuid.UUID) ([]model.SSOProvider, error) {
	rows, err := db(ctx, s.pool).Query(ctx,
		`SELECT id, tenant_id, provider_type, display_name, config, enabled, created_by, created_at, updated_at, client_secret_encrypted, client_secret_key_version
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
		if err := rows.Scan(ssoProviderDest(&p)...); err != nil {
			return nil, fmt.Errorf("scan sso provider: %w", err)
		}
		p.HasClientSecret = p.ClientSecretEncrypted != nil
		providers = append(providers, p)
	}
	return providers, nil
}

// ErrSSOProviderChanged means the row's config changed between the caller's
// read and its write.
var ErrSSOProviderChanged = errors.New("sso provider changed during the update; reload it and retry")

// Update applies req's set fields. A non-nil secret replaces the stored
// client secret; req.ClientSecret itself is never written. A non-nil
// expectConfig makes the write conditional on config still being what the
// caller checked, so a secret meant for one IdP can never be paired with an
// issuer a concurrent update just wrote.
func (s *SSOStore) Update(ctx context.Context, tenantID, id uuid.UUID, req *model.UpdateSSOProviderRequest, secret *SSOClientSecret, expectConfig json.RawMessage) (*model.SSOProvider, error) {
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
	if secret != nil {
		query += fmt.Sprintf(", client_secret_encrypted = $%d, client_secret_key_version = $%d", argIdx, argIdx+1)
		args = append(args, secret.Encrypted, secret.KeyVersion)
		argIdx += 2
	}

	query += fmt.Sprintf(" WHERE id = $%d AND tenant_id = $%d", argIdx, argIdx+1)
	args = append(args, id, tenantID)
	argIdx += 2
	if expectConfig != nil {
		query += fmt.Sprintf(" AND config = $%d::jsonb", argIdx)
		args = append(args, expectConfig)
	}

	tag, err := db(ctx, s.pool).Exec(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("update sso provider: %w", err)
	}
	if tag.RowsAffected() == 0 {
		if expectConfig != nil {
			if _, err := s.Get(ctx, tenantID, id); err == nil {
				return nil, ErrSSOProviderChanged
			}
		}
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

// ssoProviderDest lists Scan destinations in the column order every query
// above selects.
func ssoProviderDest(p *model.SSOProvider) []any {
	return []any{&p.ID, &p.TenantID, &p.ProviderType, &p.DisplayName, &p.Config, &p.Enabled, &p.CreatedBy, &p.CreatedAt, &p.UpdatedAt, &p.ClientSecretEncrypted, &p.ClientSecretKeyVersion}
}
