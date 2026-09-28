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

type PasswordResetStore struct {
	pool *pgxpool.Pool
}

func NewPasswordResetStore(pool *pgxpool.Pool) *PasswordResetStore {
	return &PasswordResetStore{pool: pool}
}

func (s *PasswordResetStore) Create(ctx context.Context, userID uuid.UUID, tokenHash, ipAddress string, ttl time.Duration) (*model.PasswordResetToken, error) {
	t := &model.PasswordResetToken{
		ID:        uuid.New(),
		UserID:    userID,
		TokenHash: tokenHash,
		IPAddress: ipAddress,
		ExpiresAt: time.Now().Add(ttl),
		CreatedAt: time.Now(),
	}

	_, err := db(ctx, s.pool).Exec(ctx,
		`INSERT INTO password_reset_tokens (id, user_id, token_hash, ip_address, expires_at, created_at)
		 VALUES ($1, $2, $3, NULLIF($4, '')::inet, $5, $6)`,
		t.ID, t.UserID, t.TokenHash, t.IPAddress, t.ExpiresAt, t.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create password reset token: %w", err)
	}
	return t, nil
}

// ErrResetTokenInvalid: the token is unknown, used or expired.
var ErrResetTokenInvalid = errors.New("invalid or expired reset token")

// IsUsable reports whether tokenHash names an unused, unexpired reset
// token. It is a cheap pre-check so CompleteReset can refuse a bogus token
// before paying for bcrypt; CompleteActivation still re-validates and
// consumes the token atomically, so the pre-check adds no race.
func (s *PasswordResetStore) IsUsable(ctx context.Context, tokenHash string) (bool, error) {
	var ok bool
	err := db(ctx, s.pool).QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM password_reset_tokens
		 WHERE token_hash = $1 AND used_at IS NULL AND expires_at > now())`, tokenHash,
	).Scan(&ok)
	if err != nil {
		return false, fmt.Errorf("check reset token: %w", err)
	}
	return ok, nil
}

// CompleteActivation atomically consumes a reset token, sets the new
// password, and -- only when the account's current status is exactly
// "invited" -- transitions it to "active". All three writes commit or fail
// together (a failure partway must not leave a consumed token, a changed
// password, or a flipped status behind), and a suspended/inactive account
// whose token happens to still be valid is never reactivated by finishing a
// reset: the status UPDATE's WHERE clause only ever matches 'invited' rows.
// FOR UPDATE on the token row also serializes concurrent completions of the
// same token, closing the double-accept race a bare conditional UPDATE
// (WHERE used_at IS NULL) alone wouldn't fully close under this method's
// extra multi-statement, multi-table transaction.
func (s *PasswordResetStore) CompleteActivation(ctx context.Context, tokenHash, passwordHash string) (userID uuid.UUID, tenantID uuid.UUID, activated bool, err error) {
	tx, err := db(ctx, s.pool).Begin(ctx)
	if err != nil {
		return uuid.Nil, uuid.Nil, false, fmt.Errorf("begin activation transaction: %w", err)
	}
	defer tx.Rollback(ctx) // no-op once Commit has succeeded below

	var tokenID uuid.UUID
	if err = tx.QueryRow(ctx,
		`SELECT id, user_id FROM password_reset_tokens
		 WHERE token_hash = $1 AND used_at IS NULL AND expires_at > now()
		 FOR UPDATE`, tokenHash,
	).Scan(&tokenID, &userID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return uuid.Nil, uuid.Nil, false, ErrResetTokenInvalid
		}
		return uuid.Nil, uuid.Nil, false, fmt.Errorf("failed to get password reset token: %w", err)
	}

	if _, err = tx.Exec(ctx,
		`UPDATE password_reset_tokens SET used_at = now() WHERE id = $1`, tokenID,
	); err != nil {
		return uuid.Nil, uuid.Nil, false, fmt.Errorf("mark reset token used: %w", err)
	}

	pwTag, err := tx.Exec(ctx,
		`UPDATE users SET password_hash = $1, updated_at = now() WHERE id = $2 AND deleted_at IS NULL`,
		passwordHash, userID,
	)
	if err != nil {
		return uuid.Nil, uuid.Nil, false, fmt.Errorf("update password: %w", err)
	}
	// A silent zero-row match (e.g. the account was soft-deleted between
	// token issuance and completion) must not fall through to committing a
	// consumed token with no corresponding password change.
	if pwTag.RowsAffected() == 0 {
		return uuid.Nil, uuid.Nil, false, fmt.Errorf("user not found or deleted")
	}

	activateTag, err := tx.Exec(ctx,
		`UPDATE users SET status = 'active', updated_at = now()
		 WHERE id = $1 AND status = 'invited' AND deleted_at IS NULL`, userID,
	)
	if err != nil {
		return uuid.Nil, uuid.Nil, false, fmt.Errorf("activate user: %w", err)
	}
	activated = activateTag.RowsAffected() > 0

	if err = tx.QueryRow(ctx, `SELECT tenant_id FROM users WHERE id = $1`, userID).Scan(&tenantID); err != nil {
		return uuid.Nil, uuid.Nil, false, fmt.Errorf("load user tenant: %w", err)
	}

	if err = tx.Commit(ctx); err != nil {
		return uuid.Nil, uuid.Nil, false, fmt.Errorf("commit activation transaction: %w", err)
	}
	return userID, tenantID, activated, nil
}
