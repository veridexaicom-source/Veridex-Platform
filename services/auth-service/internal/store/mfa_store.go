package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/model"
)

type MFAStore struct {
	pool *pgxpool.Pool
}

func NewMFAStore(pool *pgxpool.Pool) *MFAStore {
	return &MFAStore{pool: pool}
}

// UpsertPendingSecret stores/replaces the encrypted TOTP secret for a user
// without enabling it — enrollment only activates once ConfirmEnroll
// validates a code against this pending secret. keyVersion identifies which
// configured MFA encryption key was used, so a later key rotation knows
// which key to decrypt this row with.
func (s *MFAStore) UpsertPendingSecret(ctx context.Context, userID uuid.UUID, encryptedSecret string, keyVersion int) error {
	_, err := db(ctx, s.pool).Exec(ctx,
		`INSERT INTO user_mfa (user_id, totp_secret_encrypted, key_version, totp_enabled, created_at, updated_at)
		 VALUES ($1, $2, $3, false, now(), now())
		 ON CONFLICT (user_id) DO UPDATE
		 SET totp_secret_encrypted = EXCLUDED.totp_secret_encrypted, key_version = EXCLUDED.key_version, totp_enabled = false, updated_at = now()`,
		userID, encryptedSecret, keyVersion,
	)
	if err != nil {
		return fmt.Errorf("failed to store pending MFA secret: %w", err)
	}
	return nil
}

func (s *MFAStore) Get(ctx context.Context, userID uuid.UUID) (*model.UserMFA, error) {
	var m model.UserMFA
	err := db(ctx, s.pool).QueryRow(ctx,
		`SELECT user_id, totp_secret_encrypted, key_version, totp_enabled, enrolled_at, created_at, updated_at
		 FROM user_mfa WHERE user_id = $1`, userID,
	).Scan(&m.UserID, &m.TOTPSecretEncrypted, &m.KeyVersion, &m.TOTPEnabled, &m.EnrolledAt, &m.CreatedAt, &m.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("MFA not enrolled")
		}
		return nil, fmt.Errorf("failed to get MFA record: %w", err)
	}
	return &m, nil
}

func (s *MFAStore) Enable(ctx context.Context, userID uuid.UUID) error {
	tag, err := db(ctx, s.pool).Exec(ctx,
		`UPDATE user_mfa SET totp_enabled = true, enrolled_at = now(), updated_at = now() WHERE user_id = $1`,
		userID,
	)
	if err != nil {
		return fmt.Errorf("failed to enable MFA: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("no pending MFA enrollment found")
	}
	return nil
}

func (s *MFAStore) Delete(ctx context.Context, userID uuid.UUID) error {
	_, err := db(ctx, s.pool).Exec(ctx, `DELETE FROM user_mfa WHERE user_id = $1`, userID)
	if err != nil {
		return fmt.Errorf("failed to delete MFA record: %w", err)
	}
	return nil
}

// ReplaceRecoveryCodes atomically discards any existing codes and stores a
// fresh batch, so a partial failure never leaves a user with a mix of old
// and new valid codes.
func (s *MFAStore) ReplaceRecoveryCodes(ctx context.Context, userID uuid.UUID, codeHashes []string) error {
	tx, err := db(ctx, s.pool).Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `DELETE FROM mfa_recovery_codes WHERE user_id = $1`, userID); err != nil {
		return fmt.Errorf("clear old recovery codes: %w", err)
	}

	for _, hash := range codeHashes {
		if _, err := tx.Exec(ctx,
			`INSERT INTO mfa_recovery_codes (id, user_id, code_hash, created_at) VALUES ($1, $2, $3, now())`,
			uuid.New(), userID, hash,
		); err != nil {
			return fmt.Errorf("insert recovery code: %w", err)
		}
	}

	return tx.Commit(ctx)
}

func (s *MFAStore) CountUnusedRecoveryCodes(ctx context.Context, userID uuid.UUID) (int, error) {
	var count int
	err := db(ctx, s.pool).QueryRow(ctx,
		`SELECT count(*) FROM mfa_recovery_codes WHERE user_id = $1 AND used_at IS NULL`, userID,
	).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count recovery codes: %w", err)
	}
	return count, nil
}

// ConsumeRecoveryCode atomically marks a matching unused code as used and
// returns true only if a row was actually consumed — guarding against replay
// of the same recovery code by a concurrent request.
func (s *MFAStore) ConsumeRecoveryCode(ctx context.Context, userID uuid.UUID, codeHash string) (bool, error) {
	tag, err := db(ctx, s.pool).Exec(ctx,
		`UPDATE mfa_recovery_codes SET used_at = now()
		 WHERE user_id = $1 AND code_hash = $2 AND used_at IS NULL`,
		userID, codeHash,
	)
	if err != nil {
		return false, fmt.Errorf("failed to consume recovery code: %w", err)
	}
	return tag.RowsAffected() > 0, nil
}

// CountByKeyVersion reports how many enrolled users' TOTP secrets are
// encrypted under each key_version — the gate a key rotation checks before
// retiring the previous key (see docs/runbooks/mfa-key-rotation.md).
func (s *MFAStore) CountByKeyVersion(ctx context.Context) (map[int]int, error) {
	rows, err := db(ctx, s.pool).Query(ctx,
		`SELECT key_version, count(*) FROM user_mfa WHERE totp_enabled = true GROUP BY key_version`,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to count MFA rows by key version: %w", err)
	}
	defer rows.Close()

	counts := make(map[int]int)
	for rows.Next() {
		var version, count int
		if err := rows.Scan(&version, &count); err != nil {
			return nil, fmt.Errorf("failed to scan key version count: %w", err)
		}
		counts[version] = count
	}
	return counts, nil
}
