package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// DBTX is what a store method runs its statements on: the pool, or the
// transaction InTenant bound to the caller's context
// (docs/architecture/auth-service-rls-design.md, phase 2c). Both *pgxpool.Pool
// and pgx.Tx satisfy it; Begin on a pgx.Tx opens a savepoint, so a store
// method's own transaction nests inside InTenant's.
type DBTX interface {
	Begin(ctx context.Context) (pgx.Tx, error)
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type txKey struct{}

// db returns the transaction InTenant bound to ctx, or pool when there is none.
func db(ctx context.Context, pool *pgxpool.Pool) DBTX {
	if tx, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return tx
	}
	return pool
}

// InTenant runs fn in one transaction whose app.current_tenant_id is tenantID.
// The setting is transaction-local (set_config's third argument), so it never
// outlives the transaction on a pooled connection. Store methods called with
// the context fn receives run inside that transaction; it commits when fn
// returns nil and rolls back otherwise. It is not re-entrant: a nested scope
// would be ambiguous about which tenant applies.
func InTenant(ctx context.Context, pool *pgxpool.Pool, tenantID uuid.UUID, fn func(ctx context.Context) error) error {
	if tenantID == uuid.Nil {
		return errors.New("store: InTenant requires a tenant")
	}
	if _, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return errors.New("store: InTenant is not re-entrant")
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("store: begin tenant transaction: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after Commit
	if _, err := tx.Exec(ctx, `SELECT set_config('app.current_tenant_id', $1, true)`, tenantID.String()); err != nil {
		return fmt.Errorf("store: set tenant context: %w", err)
	}
	if err := fn(context.WithValue(ctx, txKey{}, tx)); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("store: commit tenant transaction: %w", err)
	}
	return nil
}
