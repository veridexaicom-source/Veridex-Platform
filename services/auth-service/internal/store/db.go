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

type tenantKey struct{}

// tenantCacheKey names, in a connection's pgconn CustomData, the value this
// package last wrote to that session's app.current_tenant_id.
const tenantCacheKey = "store.app.current_tenant_id"

// WithTenant marks ctx so that every statement a store runs for it, on
// whichever pooled connection, sees app.current_tenant_id = tenantID
// (docs/architecture/auth-service-rls-design.md, phase 2c-3). uuid.Nil is a
// real tenant here -- migration 004 seeds the System tenant with that id --
// so "no tenant" means a context never marked by WithTenant, not uuid.Nil.
func WithTenant(ctx context.Context, tenantID uuid.UUID) context.Context {
	return context.WithValue(ctx, tenantKey{}, tenantID)
}

// tenantSetting is the app.current_tenant_id value ctx calls for: its tenant
// (the System tenant, uuid.Nil, included), or "" (unset, per migration 032's
// policies) when it carries none.
func tenantSetting(ctx context.Context) string {
	if id, ok := ctx.Value(tenantKey{}).(uuid.UUID); ok {
		return id.String()
	}
	return ""
}

// applyTenant is the pool's BeforeAcquire hook. On every checkout it sets the
// session's app.current_tenant_id to what the acquiring ctx calls for -- its
// tenant, or "" when it has none -- so a tenant can never outlive the checkout
// that needed it, whatever the previous borrower set. The value last written
// is cached on the connection to skip the round trip when it is unchanged;
// InTenant's transaction-local setting reverts to it at commit or rollback,
// so the cache stays true. A failed write destroys the connection (false)
// rather than hand it out with a stale tenant.
func applyTenant(ctx context.Context, conn *pgx.Conn) bool {
	want := tenantSetting(ctx)
	data := conn.PgConn().CustomData()
	if got, ok := data[tenantCacheKey].(string); ok && got == want {
		return true
	}
	if _, err := conn.Exec(ctx, `SELECT set_config('app.current_tenant_id', $1, false)`, want); err != nil {
		delete(data, tenantCacheKey)
		return false
	}
	data[tenantCacheKey] = want
	return true
}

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
// would be ambiguous about which tenant applies. uuid.Nil is the System
// tenant (migration 004), not "no tenant".
func InTenant(ctx context.Context, pool *pgxpool.Pool, tenantID uuid.UUID, fn func(ctx context.Context) error) error {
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
