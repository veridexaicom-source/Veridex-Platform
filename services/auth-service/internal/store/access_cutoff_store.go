package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// The durable revocation record (unit 52 D16/D17, gate ledger O36). Redis
// holds the copy ForwardAuth reads; these rows are what it is rebuilt from.

// ErrCutoffUserNotVisible means the cutoff was not recorded because the
// user is not visible in ctx's scope (or does not exist). The caller must
// treat the revocation as not done.
var ErrCutoffUserNotVisible = errors.New("access-token cutoff not recorded: user not visible in this scope")

// AccessCutoff is one user's latest access-token cutoff.
type AccessCutoff struct {
	UserID    uuid.UUID
	CutoffAt  time.Time
	ExpiresAt time.Time
}

// RevokedJTI is the token of an impersonation session ended early.
type RevokedJTI struct {
	JTI       uuid.UUID
	ExpiresAt time.Time
}

// RecordAccessCutoff stores userID's cutoff, keeping the later one if a row
// exists. The tenant comes from the user's own row, read under ctx's scope,
// so a caller cannot record a cutoff for a user it cannot see.
func (s *TokenStore) RecordAccessCutoff(ctx context.Context, userID uuid.UUID, cutoffAt, expiresAt time.Time) error {
	tag, err := db(ctx, s.pool).Exec(ctx,
		`INSERT INTO access_token_cutoffs (user_id, tenant_id, cutoff_at, expires_at)
		 SELECT id, tenant_id, $2, $3 FROM users WHERE id = $1
		 ON CONFLICT (user_id) DO UPDATE SET
		     cutoff_at  = GREATEST(access_token_cutoffs.cutoff_at, EXCLUDED.cutoff_at),
		     expires_at = GREATEST(access_token_cutoffs.expires_at, EXCLUDED.expires_at)`,
		userID, cutoffAt, expiresAt,
	)
	if err != nil {
		return fmt.Errorf("record access-token cutoff: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrCutoffUserNotVisible
	}
	return nil
}

// AccessCutoffFor returns userID's cutoff, read from the durable record
// itself rather than Redis's copy, and whether one exists. Ingestion token
// exchange (plan AUTH-D98, C5) refuses a subject token issued at or before
// it. A read error is returned, never treated as "no cutoff".
func (s *TokenStore) AccessCutoffFor(ctx context.Context, userID uuid.UUID) (time.Time, bool, error) {
	var cutoff time.Time
	err := db(ctx, s.pool).QueryRow(ctx,
		`SELECT cutoff_at FROM access_token_cutoffs WHERE user_id = $1`, userID,
	).Scan(&cutoff)
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, false, nil
	}
	if err != nil {
		return time.Time{}, false, fmt.Errorf("read access-token cutoff: %w", err)
	}
	return cutoff, true, nil
}

// ActiveAccessCutoffs lists every cutoff that still covers an unexpired
// token. Called under platform scope, to rebuild Redis.
func (s *TokenStore) ActiveAccessCutoffs(ctx context.Context, now time.Time) ([]AccessCutoff, error) {
	rows, err := db(ctx, s.pool).Query(ctx,
		`SELECT user_id, cutoff_at, expires_at FROM access_token_cutoffs WHERE expires_at > $1`, now)
	if err != nil {
		return nil, fmt.Errorf("list access-token cutoffs: %w", err)
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (AccessCutoff, error) {
		var c AccessCutoff
		err := r.Scan(&c.UserID, &c.CutoffAt, &c.ExpiresAt)
		return c, err
	})
}

// DeleteExpiredAccessCutoffs removes rows that no longer cover any token.
func (s *TokenStore) DeleteExpiredAccessCutoffs(ctx context.Context, now time.Time) (int64, error) {
	tag, err := db(ctx, s.pool).Exec(ctx, `DELETE FROM access_token_cutoffs WHERE expires_at <= $1`, now)
	if err != nil {
		return 0, fmt.Errorf("delete expired access-token cutoffs: %w", err)
	}
	return tag.RowsAffected(), nil
}

// ActiveRevokedJTIs lists the tokens of impersonation sessions that were
// ended before they expired. Called under platform scope, to rebuild Redis.
// Sessions from before migration 027 have no recorded JTI and are skipped.
func (s *ImpersonationStore) ActiveRevokedJTIs(ctx context.Context, now time.Time) ([]RevokedJTI, error) {
	rows, err := db(ctx, s.pool).Query(ctx,
		`SELECT token_jti, expires_at FROM tenant_impersonation_sessions
		 WHERE ended_at IS NOT NULL AND token_jti IS NOT NULL AND expires_at > $1`, now)
	if err != nil {
		return nil, fmt.Errorf("list revoked impersonation tokens: %w", err)
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (RevokedJTI, error) {
		var j RevokedJTI
		err := r.Scan(&j.JTI, &j.ExpiresAt)
		return j, err
	})
}
