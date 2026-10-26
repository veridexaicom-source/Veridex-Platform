package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
)

// queryRower is satisfied by both *pgxpool.Pool and pgx.Tx -- the minimal
// surface latestTx/insertTx need to run identically inside or outside a
// transaction.
type queryRower interface {
	Exec(ctx context.Context, sql string, arguments ...interface{}) (pgconn.CommandTag, error)
	QueryRow(ctx context.Context, sql string, args ...interface{}) pgx.Row
}

type TenantStateStore struct {
	pool      *pgxpool.Pool
	accessTTL time.Duration
}

// WithAccessTokenTTL sets the access-token lifetime that a tenant's
// lockout cutoffs must outlive (TOKEN_TTL). Unset, 24 h is assumed.
func (s *TenantStateStore) WithAccessTokenTTL(d time.Duration) *TenantStateStore {
	s.accessTTL = d
	return s
}

func NewTenantStateStore(pool *pgxpool.Pool) *TenantStateStore {
	return &TenantStateStore{pool: pool}
}

// Latest returns the most recent transition for a tenant, or (nil, nil) if
// the tenant has never had one recorded (a tenant created before D168
// shipped, or one whose only state is its migration-001 default "active").
func (s *TenantStateStore) Latest(ctx context.Context, tenantID uuid.UUID) (*model.TenantStateTransition, error) {
	return latestTx(ctx, s.pool, tenantID)
}

func latestTx(ctx context.Context, tx queryRower, tenantID uuid.UUID) (*model.TenantStateTransition, error) {
	var t model.TenantStateTransition
	err := tx.QueryRow(ctx,
		`SELECT id, tenant_id, from_state, to_state, grace_period_ends_at, transitioned_by, reason, created_at
		 FROM tenant_state_transitions WHERE tenant_id = $1 ORDER BY created_at DESC LIMIT 1`,
		tenantID,
	).Scan(&t.ID, &t.TenantID, &t.FromState, &t.ToState, &t.GracePeriodEndsAt, &t.TransitionedBy, &t.Reason, &t.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("get latest tenant state transition: %w", err)
	}
	return &t, nil
}

func (s *TenantStateStore) History(ctx context.Context, tenantID uuid.UUID) ([]model.TenantStateTransition, error) {
	rows, err := db(ctx, s.pool).Query(ctx,
		`SELECT id, tenant_id, from_state, to_state, grace_period_ends_at, transitioned_by, reason, created_at
		 FROM tenant_state_transitions WHERE tenant_id = $1 ORDER BY created_at DESC`,
		tenantID,
	)
	if err != nil {
		return nil, fmt.Errorf("list tenant state transitions: %w", err)
	}
	defer rows.Close()

	var out []model.TenantStateTransition
	for rows.Next() {
		var t model.TenantStateTransition
		if err := rows.Scan(&t.ID, &t.TenantID, &t.FromState, &t.ToState, &t.GracePeriodEndsAt, &t.TransitionedBy, &t.Reason, &t.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan tenant state transition: %w", err)
		}
		out = append(out, t)
	}
	return out, nil
}

func insertTx(ctx context.Context, tx queryRower, t *model.TenantStateTransition, accessTTL time.Duration) error {
	if t.ToState != "active" {
		if err := guardSystemTenant(t.TenantID); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO tenant_state_transitions (id, tenant_id, from_state, to_state, grace_period_ends_at, transitioned_by, reason)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		t.ID, t.TenantID, t.FromState, t.ToState, t.GracePeriodEndsAt, t.TransitionedBy, t.Reason,
	); err != nil {
		return fmt.Errorf("insert tenant state transition: %w", err)
	}

	if _, err := tx.Exec(ctx, `UPDATE tenants SET status = $1, updated_at = now() WHERE id = $2`, t.ToState, t.TenantID); err != nil {
		return fmt.Errorf("sync tenants.status: %w", err)
	}
	if t.ToState != "active" {
		return revokeTenantAccessTx(ctx, tx, t.TenantID, accessTTL)
	}
	return nil
}

// Insert records a transition row and keeps tenants.status in sync in the
// same transaction. Exported for callers that have already serialized
// access some other way; TransitionAtomic (below) is the safe default for
// concurrent callers.
func (s *TenantStateStore) Insert(ctx context.Context, t *model.TenantStateTransition) error {
	return retryOnDeadlock(ctx, func() error {
		tx, err := db(ctx, s.pool).Begin(ctx)
		if err != nil {
			return fmt.Errorf("begin transition tx: %w", err)
		}
		defer tx.Rollback(ctx)
		if err := insertTx(ctx, tx, t, s.accessTTL); err != nil {
			return err
		}
		return tx.Commit(ctx)
	})
}

// TransitionAtomic serializes concurrent Transition calls for the SAME
// tenant via pg_advisory_xact_lock (same primitive this codebase's custody
// hash-chain trigger already uses for an analogous read-then-write race),
// then runs decide against the tenant's latest transition read inside that
// locked transaction. Without this lock, two concurrent callers can both
// read the same "latest" snapshot and both commit mutually-exclusive
// transitions (e.g. one re-activating, one deprovisioning, from the same
// suspended base state) -- found via live concurrency testing, not a
// hypothetical.
//
// decide returns the transition row to insert, or (nil, err) to abort
// without writing (e.g. the computed transition is invalid), or (nil, nil)
// to write nothing because the tenant is already in the requested state
// (an idempotent retry, T1a plan section 8.4); then latest is returned.
//
// A deadlock retries the whole transaction, advisory lock, latest-state read
// and decide included, so decide must have no side effects beyond its
// return value (AUTH-ROLE-1, R8).
func (s *TenantStateStore) TransitionAtomic(ctx context.Context, tenantID uuid.UUID, decide func(latest *model.TenantStateTransition) (*model.TenantStateTransition, error)) (*model.TenantStateTransition, error) {
	var out *model.TenantStateTransition
	err := retryOnDeadlock(ctx, func() error {
		var err error
		out, err = s.transitionOnce(ctx, tenantID, decide)
		return err
	})
	return out, err
}

func (s *TenantStateStore) transitionOnce(ctx context.Context, tenantID uuid.UUID, decide func(latest *model.TenantStateTransition) (*model.TenantStateTransition, error)) (*model.TenantStateTransition, error) {
	tx, err := db(ctx, s.pool).Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin transition tx: %w", err)
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, tenantID.String()); err != nil {
		return nil, fmt.Errorf("acquire tenant state lock: %w", err)
	}

	latest, err := latestTx(ctx, tx, tenantID)
	if err != nil {
		return nil, err
	}

	next, err := decide(latest)
	if err != nil {
		return nil, err
	}
	if next == nil {
		return latest, nil
	}
	if err := insertTx(ctx, tx, next, s.accessTTL); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit tenant state transition: %w", err)
	}
	return next, nil
}
