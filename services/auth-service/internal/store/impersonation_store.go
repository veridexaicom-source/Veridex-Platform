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

type ImpersonationStore struct {
	pool *pgxpool.Pool
}

func NewImpersonationStore(pool *pgxpool.Pool) *ImpersonationStore {
	return &ImpersonationStore{pool: pool}
}

func (s *ImpersonationStore) Create(ctx context.Context, sess *model.TenantImpersonationSession) error {
	// token_jti (migration 027) is written as SQL NULL when unset rather than
	// as the zero UUID, so "no JTI recorded" stays distinguishable from a
	// real all-zeroes JTI in the row itself.
	var jti *uuid.UUID
	if sess.TokenJTI != uuid.Nil {
		jti = &sess.TokenJTI
	}
	_, err := db(ctx, s.pool).Exec(ctx,
		`INSERT INTO tenant_impersonation_sessions (id, tenant_id, actor_user_id, target_user_id, reason, started_at, expires_at, audit_ref, token_jti)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		sess.ID, sess.TenantID, sess.ActorUserID, sess.TargetUserID, sess.Reason, sess.StartedAt, sess.ExpiresAt, sess.AuditRef, jti,
	)
	if err != nil {
		return fmt.Errorf("create impersonation session: %w", err)
	}
	return nil
}

func (s *ImpersonationStore) Get(ctx context.Context, id uuid.UUID) (*model.TenantImpersonationSession, error) {
	var sess model.TenantImpersonationSession
	// token_jti is NULL for pre-migration-027 rows, so it must scan through a
	// pointer -- scanning SQL NULL straight into uuid.UUID errors out, which
	// would break Get (and therefore EndSession) for every legacy session.
	var jti *uuid.UUID
	err := db(ctx, s.pool).QueryRow(ctx,
		`SELECT id, tenant_id, actor_user_id, target_user_id, reason, started_at, expires_at, ended_at, audit_ref, token_jti
		 FROM tenant_impersonation_sessions WHERE id = $1`,
		id,
	).Scan(&sess.ID, &sess.TenantID, &sess.ActorUserID, &sess.TargetUserID, &sess.Reason, &sess.StartedAt, &sess.ExpiresAt, &sess.EndedAt, &sess.AuditRef, &jti)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("impersonation session not found")
		}
		return nil, fmt.Errorf("get impersonation session: %w", err)
	}
	if jti != nil {
		sess.TokenJTI = *jti
	}
	return &sess, nil
}

func (s *ImpersonationStore) End(ctx context.Context, id uuid.UUID) error {
	tag, err := db(ctx, s.pool).Exec(ctx,
		`UPDATE tenant_impersonation_sessions SET ended_at = now() WHERE id = $1 AND ended_at IS NULL`,
		id,
	)
	if err != nil {
		return fmt.Errorf("end impersonation session: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("impersonation session not found or already ended")
	}
	return nil
}
