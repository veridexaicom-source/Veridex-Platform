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

type WebAuthnStore struct {
	pool *pgxpool.Pool
}

func NewWebAuthnStore(pool *pgxpool.Pool) *WebAuthnStore {
	return &WebAuthnStore{pool: pool}
}

func (s *WebAuthnStore) Create(ctx context.Context, rec *model.WebAuthnCredentialRecord) error {
	rec.ID = uuid.New()
	rec.CreatedAt = time.Now()

	_, err := db(ctx, s.pool).Exec(ctx,
		`INSERT INTO webauthn_credentials (id, user_id, credential_id, name, credential, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		rec.ID, rec.UserID, rec.CredentialID, rec.Name, rec.Credential, rec.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to store WebAuthn credential: %w", err)
	}
	return nil
}

func (s *WebAuthnStore) ListByUser(ctx context.Context, userID uuid.UUID) ([]model.WebAuthnCredentialRecord, error) {
	rows, err := db(ctx, s.pool).Query(ctx,
		`SELECT id, user_id, credential_id, name, credential, created_at, last_used_at
		 FROM webauthn_credentials WHERE user_id = $1 ORDER BY created_at`, userID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to list WebAuthn credentials: %w", err)
	}
	defer rows.Close()

	var records []model.WebAuthnCredentialRecord
	for rows.Next() {
		var r model.WebAuthnCredentialRecord
		if err := rows.Scan(&r.ID, &r.UserID, &r.CredentialID, &r.Name, &r.Credential, &r.CreatedAt, &r.LastUsedAt); err != nil {
			return nil, fmt.Errorf("failed to scan WebAuthn credential: %w", err)
		}
		records = append(records, r)
	}
	return records, nil
}

func (s *WebAuthnStore) Get(ctx context.Context, id uuid.UUID) (*model.WebAuthnCredentialRecord, error) {
	var r model.WebAuthnCredentialRecord
	err := db(ctx, s.pool).QueryRow(ctx,
		`SELECT id, user_id, credential_id, name, credential, created_at, last_used_at
		 FROM webauthn_credentials WHERE id = $1`, id,
	).Scan(&r.ID, &r.UserID, &r.CredentialID, &r.Name, &r.Credential, &r.CreatedAt, &r.LastUsedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("WebAuthn credential not found")
		}
		return nil, fmt.Errorf("failed to get WebAuthn credential: %w", err)
	}
	return &r, nil
}

// DeleteOwned mirrors APIKeyStore.DeleteOwned: the self-service handler's
// ownership check, enforced again here so a missing/incorrect handler-level
// check can never delete another user's credential.
func (s *WebAuthnStore) DeleteOwned(ctx context.Context, id, userID uuid.UUID) (bool, error) {
	tag, err := db(ctx, s.pool).Exec(ctx,
		`DELETE FROM webauthn_credentials WHERE id = $1 AND user_id = $2`, id, userID,
	)
	if err != nil {
		return false, fmt.Errorf("failed to delete WebAuthn credential: %w", err)
	}
	return tag.RowsAffected() > 0, nil
}

// Touch updates the stored credential (sign counter, clone-warning flag) and
// last-used timestamp after a successful authentication ceremony.
func (s *WebAuthnStore) Touch(ctx context.Context, id uuid.UUID, cred model.WebAuthnCredentialRecord) error {
	now := time.Now()
	_, err := db(ctx, s.pool).Exec(ctx,
		`UPDATE webauthn_credentials SET credential = $1, last_used_at = $2 WHERE id = $3`,
		cred.Credential, now, id,
	)
	if err != nil {
		return fmt.Errorf("failed to update WebAuthn credential after use: %w", err)
	}
	return nil
}
