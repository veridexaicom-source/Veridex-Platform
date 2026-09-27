package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/auth"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
)

type APIKeyStore struct {
	pool *pgxpool.Pool
}

func NewAPIKeyStore(pool *pgxpool.Pool) *APIKeyStore {
	return &APIKeyStore{pool: pool}
}

// Create generates the raw secret (never persisted) and stores only its hash
// plus a short display prefix. The raw secret is returned exactly once —
// the caller is responsible for surfacing it to the user immediately and
// never logging or re-displaying it.
func (s *APIKeyStore) Create(ctx context.Context, userID uuid.UUID, req *model.CreateAPIKeyRequest) (*model.CreatedAPIKey, error) {
	secret, err := auth.GenerateResetToken() // reused: 256-bit URL-safe random value
	if err != nil {
		return nil, fmt.Errorf("failed to generate API key secret: %w", err)
	}
	keyHash := auth.HashResetToken(secret)
	keyPrefix := "ak_" + secret[:8]

	key := model.APIKey{
		ID:        uuid.New(),
		UserID:    userID,
		Name:      req.Name,
		KeyPrefix: keyPrefix,
		KeyHash:   keyHash,
		Scopes:    req.Scopes,
		ExpiresAt: req.ExpiresAt,
		CreatedAt: time.Now(),
	}

	_, err = db(ctx, s.pool).Exec(ctx,
		`INSERT INTO api_keys (id, user_id, name, key_prefix, key_hash, scopes, expires_at, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		key.ID, key.UserID, key.Name, key.KeyPrefix, key.KeyHash, key.Scopes, key.ExpiresAt, key.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create API key: %w", err)
	}

	return &model.CreatedAPIKey{APIKey: key, Secret: keyPrefix + "." + secret}, nil
}

func (s *APIKeyStore) Get(ctx context.Context, id uuid.UUID) (*model.APIKey, error) {
	var k model.APIKey
	err := db(ctx, s.pool).QueryRow(ctx,
		`SELECT id, user_id, name, key_prefix, key_hash, scopes, expires_at, last_used_at, created_at
		 FROM api_keys WHERE id = $1`, id,
	).Scan(&k.ID, &k.UserID, &k.Name, &k.KeyPrefix, &k.KeyHash, &k.Scopes, &k.ExpiresAt, &k.LastUsedAt, &k.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("API key not found")
		}
		return nil, fmt.Errorf("failed to get API key: %w", err)
	}
	return &k, nil
}

func (s *APIKeyStore) GetByHash(ctx context.Context, keyHash string) (*model.APIKey, error) {
	var k model.APIKey
	err := db(ctx, s.pool).QueryRow(ctx,
		`SELECT id, user_id, name, key_prefix, key_hash, scopes, expires_at, last_used_at, created_at
		 FROM api_keys WHERE key_hash = $1`, keyHash,
	).Scan(&k.ID, &k.UserID, &k.Name, &k.KeyPrefix, &k.KeyHash, &k.Scopes, &k.ExpiresAt, &k.LastUsedAt, &k.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("API key not found")
		}
		return nil, fmt.Errorf("failed to get API key by hash: %w", err)
	}
	return &k, nil
}

func (s *APIKeyStore) List(ctx context.Context, userID uuid.UUID) ([]model.APIKey, error) {
	rows, err := db(ctx, s.pool).Query(ctx,
		`SELECT id, user_id, name, key_prefix, key_hash, scopes, expires_at, last_used_at, created_at
		 FROM api_keys WHERE user_id = $1 ORDER BY created_at DESC`, userID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to list API keys: %w", err)
	}
	defer rows.Close()

	var keys []model.APIKey
	for rows.Next() {
		var k model.APIKey
		err := rows.Scan(&k.ID, &k.UserID, &k.Name, &k.KeyPrefix, &k.KeyHash, &k.Scopes, &k.ExpiresAt, &k.LastUsedAt, &k.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan API key: %w", err)
		}
		keys = append(keys, k)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate API keys: %w", err)
	}

	return keys, nil
}

func (s *APIKeyStore) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := db(ctx, s.pool).Exec(ctx,
		`DELETE FROM api_keys WHERE id = $1`, id,
	)
	if err != nil {
		return fmt.Errorf("failed to delete API key: %w", err)
	}
	return nil
}

// DeleteOwned deletes the key only if it belongs to userID — the self-service
// handler's ownership check, enforced again here so a missing/incorrect
// handler-level check can never delete another user's key.
func (s *APIKeyStore) DeleteOwned(ctx context.Context, id, userID uuid.UUID) (bool, error) {
	tag, err := db(ctx, s.pool).Exec(ctx,
		`DELETE FROM api_keys WHERE id = $1 AND user_id = $2`, id, userID,
	)
	if err != nil {
		return false, fmt.Errorf("failed to delete API key: %w", err)
	}
	return tag.RowsAffected() > 0, nil
}

func (s *APIKeyStore) UpdateLastUsed(ctx context.Context, id uuid.UUID) error {
	now := time.Now()
	_, err := db(ctx, s.pool).Exec(ctx,
		`UPDATE api_keys SET last_used_at = $1 WHERE id = $2`,
		now, id,
	)
	if err != nil {
		return fmt.Errorf("failed to update API key last used: %w", err)
	}
	return nil
}
