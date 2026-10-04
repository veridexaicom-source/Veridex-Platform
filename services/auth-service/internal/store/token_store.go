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

type TokenStore struct {
	pool *pgxpool.Pool
}

func NewTokenStore(pool *pgxpool.Pool) *TokenStore {
	return &TokenStore{pool: pool}
}

func (s *TokenStore) CreateRefreshToken(ctx context.Context, userID uuid.UUID, tokenHash string, expiresAt time.Time) error {
	id := uuid.New()

	_, err := db(ctx, s.pool).Exec(ctx,
		`INSERT INTO refresh_tokens (id, user_id, token_hash, expires_at, created_at)
		 VALUES ($1, $2, $3, $4, NOW())`,
		id, userID, tokenHash, expiresAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create refresh token: %w", err)
	}

	return nil
}

func (s *TokenStore) GetRefreshToken(ctx context.Context, tokenHash string) (*model.RefreshToken, error) {
	var t model.RefreshToken
	err := db(ctx, s.pool).QueryRow(ctx,
		`SELECT id, user_id, token_hash, expires_at, revoked_at, usage_count, created_at
		 FROM refresh_tokens WHERE token_hash = $1`, tokenHash,
	).Scan(&t.ID, &t.UserID, &t.TokenHash, &t.ExpiresAt, &t.RevokedAt, &t.UsageCount, &t.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("refresh token not found")
		}
		return nil, fmt.Errorf("failed to get refresh token: %w", err)
	}
	return &t, nil
}

func (s *TokenStore) RevokeRefreshToken(ctx context.Context, id uuid.UUID) error {
	now := time.Now()
	_, err := db(ctx, s.pool).Exec(ctx,
		`UPDATE refresh_tokens SET revoked_at = $1 WHERE id = $2 AND revoked_at IS NULL`,
		now, id,
	)
	if err != nil {
		return fmt.Errorf("failed to revoke refresh token: %w", err)
	}
	return nil
}

// ConsumeRefreshToken rotates a refresh token exactly once: it sets revoked_at
// and bumps usage_count in one statement, and reports whether this call won.
// A false result means the token was already revoked or consumed, including by
// a concurrent request, so the caller must treat it as a replay.
func (s *TokenStore) ConsumeRefreshToken(ctx context.Context, id uuid.UUID) (bool, error) {
	tag, err := db(ctx, s.pool).Exec(ctx,
		`UPDATE refresh_tokens SET revoked_at = NOW(), usage_count = usage_count + 1
		 WHERE id = $1 AND revoked_at IS NULL`,
		id,
	)
	if err != nil {
		return false, fmt.Errorf("failed to consume refresh token: %w", err)
	}
	return tag.RowsAffected() == 1, nil
}

// MarkRefreshTokenReplayed records that an already-consumed token was presented
// again. It is written before the revoke sweep, so the request that rotated the
// token can see the replay after it has issued its replacement.
func (s *TokenStore) MarkRefreshTokenReplayed(ctx context.Context, id uuid.UUID) error {
	_, err := db(ctx, s.pool).Exec(ctx,
		`UPDATE refresh_tokens SET usage_count = usage_count + 1 WHERE id = $1`, id,
	)
	if err != nil {
		return fmt.Errorf("failed to mark refresh token replayed: %w", err)
	}
	return nil
}

// RevokeRefreshTokenByHash revokes a refresh token by its hash directly,
// without a separate lookup-then-revoke-by-id round trip. Used to cascade a
// user_sessions revoke into the refresh_tokens row it's tied to.
func (s *TokenStore) RevokeRefreshTokenByHash(ctx context.Context, tokenHash string) error {
	now := time.Now()
	_, err := db(ctx, s.pool).Exec(ctx,
		`UPDATE refresh_tokens SET revoked_at = $1 WHERE token_hash = $2 AND revoked_at IS NULL`,
		now, tokenHash,
	)
	if err != nil {
		return fmt.Errorf("failed to revoke refresh token by hash: %w", err)
	}
	return nil
}

func (s *TokenStore) RevokeAllUserTokens(ctx context.Context, userID uuid.UUID) (int, error) {
	now := time.Now()
	tag, err := db(ctx, s.pool).Exec(ctx,
		`UPDATE refresh_tokens SET revoked_at = $1 WHERE user_id = $2 AND revoked_at IS NULL AND expires_at > NOW()`,
		now, userID,
	)
	if err != nil {
		return 0, fmt.Errorf("failed to revoke all user tokens: %w", err)
	}
	return int(tag.RowsAffected()), nil
}

func (s *TokenStore) RevokeAllUserSessions(ctx context.Context, userID uuid.UUID) error {
	_, err := db(ctx, s.pool).Exec(ctx,
		`DELETE FROM user_sessions WHERE user_id = $1 AND expires_at > NOW()`,
		userID,
	)
	if err != nil {
		return fmt.Errorf("failed to revoke all user sessions: %w", err)
	}
	return nil
}
