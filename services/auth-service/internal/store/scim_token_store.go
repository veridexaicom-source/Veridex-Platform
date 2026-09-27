package store

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SCIMTokenStore struct {
	pool *pgxpool.Pool
}

func NewSCIMTokenStore(pool *pgxpool.Pool) *SCIMTokenStore {
	return &SCIMTokenStore{pool: pool}
}

// Create mints a new bearer token for tenantID. The raw token is returned
// exactly once (and never stored) -- only its SHA-256 hash is persisted,
// matching every other bearer-credential table in this service (api_keys,
// refresh_tokens).
func (s *SCIMTokenStore) Create(ctx context.Context, tenantID, createdBy uuid.UUID) (rawToken string, tokenID uuid.UUID, err error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", uuid.UUID{}, fmt.Errorf("generate scim token: %w", err)
	}
	rawToken = "scim_" + hex.EncodeToString(buf)

	hash := sha256.Sum256([]byte(rawToken))
	tokenHash := hex.EncodeToString(hash[:])

	id := uuid.New()
	_, err = db(ctx, s.pool).Exec(ctx,
		`INSERT INTO scim_tokens (id, tenant_id, token_hash, created_by) VALUES ($1, $2, $3, $4)`,
		id, tenantID, tokenHash, createdBy,
	)
	if err != nil {
		return "", uuid.UUID{}, fmt.Errorf("store scim token: %w", err)
	}
	return rawToken, id, nil
}

// ResolveTenant validates a raw bearer token and returns the tenant it is
// scoped to. Revoked tokens resolve to an error, same as expired/unknown ones
// -- the caller cannot distinguish "revoked" from "never existed" (no
// information leak about token lifecycle to an unauthenticated caller).
func (s *SCIMTokenStore) ResolveTenant(ctx context.Context, rawToken string) (uuid.UUID, error) {
	hash := sha256.Sum256([]byte(rawToken))
	tokenHash := hex.EncodeToString(hash[:])

	// Resolve the token's tenant through migration 033's SECURITY DEFINER
	// function, then apply the validity check (not revoked) inside that
	// tenant's own RLS scope (RLS design phase 2c-3b).
	owner, err := NewTenantResolver(s.pool).resolve(ctx, "auth_resolve_scim_token_tenant", tokenHash)
	if errors.Is(err, ErrTenantNotResolved) {
		return uuid.UUID{}, fmt.Errorf("invalid scim token")
	}
	if err != nil {
		return uuid.UUID{}, err
	}
	scoped := WithTenant(ctx, owner)
	var tenantID uuid.UUID
	err = db(scoped, s.pool).QueryRow(scoped,
		`SELECT tenant_id FROM scim_tokens WHERE token_hash = $1 AND revoked_at IS NULL`,
		tokenHash,
	).Scan(&tenantID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return uuid.UUID{}, fmt.Errorf("invalid scim token")
		}
		return uuid.UUID{}, fmt.Errorf("resolve scim token: %w", err)
	}
	return tenantID, nil
}

func (s *SCIMTokenStore) Revoke(ctx context.Context, tenantID, id uuid.UUID) error {
	tag, err := db(ctx, s.pool).Exec(ctx,
		`UPDATE scim_tokens SET revoked_at = now() WHERE id = $1 AND tenant_id = $2 AND revoked_at IS NULL`,
		id, tenantID,
	)
	if err != nil {
		return fmt.Errorf("revoke scim token: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("scim token not found or already revoked")
	}
	return nil
}
