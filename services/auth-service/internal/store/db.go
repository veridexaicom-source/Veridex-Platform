package store

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"runtime"
	"strings"
	"sync"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// deadlockAttempts is how many times retryOnDeadlock runs a transaction.
const deadlockAttempts = 3

// retryOnDeadlock runs fn, a whole transaction the store opens itself, and
// runs it again, up to deadlockAttempts times in all, when Postgres aborts it
// as a deadlock victim (40P01). Every write fn makes is rolled back with the
// aborted attempt, so a retry applies nothing twice. Inside a caller's
// transaction (InTenant) the outer transaction holds its locks and is
// aborted anyway, so fn runs once (AUTH-ROLE-1, R8).
func retryOnDeadlock(ctx context.Context, fn func() error) error {
	if _, inTx := ctx.Value(txKey{}).(pgx.Tx); inTx {
		return fn()
	}
	var err error
	for attempt := 1; attempt <= deadlockAttempts; attempt++ {
		err = fn()
		var pgErr *pgconn.PgError
		if err == nil || !errors.As(err, &pgErr) || pgErr.Code != "40P01" {
			return err
		}
		slog.Warn("store: transaction retried after a deadlock", "attempt", attempt)
	}
	return err
}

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

type platformKey struct{}

// platformScopeAll is the app.platform_scope value migration 035's
// platform_scope policies admit every row for.
const platformScopeAll = "all"

// WithTenant marks ctx so that every statement a store runs for it, on
// whichever pooled connection, sees app.current_tenant_id = tenantID
// (docs/architecture/auth-service-rls-design.md, phase 2c-3). uuid.Nil is a
// real tenant here -- migration 004 seeds the System tenant with that id --
// so "no tenant" means a context never marked by WithTenant, not uuid.Nil.
func WithTenant(ctx context.Context, tenantID uuid.UUID) context.Context {
	return context.WithValue(ctx, tenantKey{}, tenantID)
}

// WithPlatformScope marks ctx as a platform operation: every statement a
// store runs for it sees app.platform_scope = 'all', which migration 035's
// platform_scope policies admit to every tenant's rows
// (docs/architecture/auth-service-rls-design.md, phase 3a). Only the
// superadmin (AdminGuard), internal-service (ServiceAPIKey), the
// lifecycle worker's routes (RequireWorkload, T1a plan D3) and named
// background-worker entry points may set it; phase 3b drops admin_bypass,
// after which a context carrying neither this nor a tenant sees no rows.
func WithPlatformScope(ctx context.Context) context.Context {
	return context.WithValue(ctx, platformKey{}, true)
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

// ScopeKey names the RLS scope ctx runs in -- "t:<tenant>", "platform" or
// "unscoped" -- for callers that cache results read under that scope: the
// same query returns different rows in different scopes, so a cache keyed
// without it serves one tenant's answer to another.
func ScopeKey(ctx context.Context) string {
	if t := tenantSetting(ctx); t != "" {
		return "t:" + t
	}
	if platformSetting(ctx) != "" {
		return "platform"
	}
	return "unscoped"
}

// platformSetting is the app.platform_scope value ctx calls for.
func platformSetting(ctx context.Context) string {
	if on, _ := ctx.Value(platformKey{}).(bool); on {
		return platformScopeAll
	}
	return ""
}

// applyTenant is the pool's BeforeAcquire hook. On every checkout it sets the
// session's app.current_tenant_id and app.platform_scope to what the acquiring
// ctx calls for -- its tenant and platform mark, or "" for each it lacks -- so
// neither can outlive the checkout that needed it, whatever the previous
// borrower set. It always writes: the hook never skips the round trip on a
// remembered value, because anything that changes either setting behind it (a
// stray set_config, a RESET, a SECURITY DEFINER function) would then survive
// into the next checkout (O16 condition, 2026-10-05;
// TestTenantHookRepairsOutOfBandScope). InTenant's transaction-local settings
// revert at commit or rollback, before the connection is released. A failed
// write destroys the connection (false) rather than hand it out with a stale
// scope.
func applyTenant(ctx context.Context, conn *pgx.Conn) bool {
	tenant, platform := tenantSetting(ctx), platformSetting(ctx)
	if tenant == "" && platform == "" {
		recordUnscoped()
	}
	if _, err := conn.Exec(ctx,
		`SELECT set_config('app.current_tenant_id', $1, false), set_config('app.platform_scope', $2, false)`,
		tenant, platform); err != nil {
		return false
	}
	return true
}

var (
	unscopedCheckouts = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "auth_db_unscoped_checkouts_total",
		Help: "Pool checkouts for a context with neither a tenant nor platform scope, by store method. Phase 3b makes these see no rows in tenant tables.",
	}, []string{"method"})
	unscopedLogged sync.Map // method -> struct{}: log each call site once per process
)

// recordUnscoped counts an unscoped checkout against the store method that
// made it, and logs the first one per method with its caller, so the
// remaining unscoped call sites can be read off production before phase 3b
// enforces (docs/architecture/auth-service-rls-design.md, Risks). A
// checkout from outside a store method (the readiness ping, InTenant's own
// BEGIN) is counted as "other", and a tenant resolver's -- unscoped by
// design, it is how a tenant is found -- as "resolver"; neither is logged.
func recordUnscoped() {
	method, caller := unscopedCallSite()
	if strings.HasPrefix(method, "store.(*TenantResolver)") {
		method = "resolver"
	}
	unscopedCheckouts.WithLabelValues(method).Inc()
	if method == "other" || method == "resolver" {
		return
	}
	if _, seen := unscopedLogged.LoadOrStore(method, struct{}{}); !seen {
		slog.Warn("store: unscoped database checkout", "method", method, "caller", caller)
	}
}

// unscopedCallSite walks the stack to the store method that acquired the
// connection and the first frame outside this package that called it. Only a
// method -- store.(*Type).Name, every store method has a pointer receiver --
// names the checkout: a package-level function such as HealthCheck, InTenant
// or a helper like latestTx is passed over, so a helper is attributed to the
// method that called it and a function no method called stays "other".
func unscopedCallSite() (method, caller string) {
	pcs := make([]uintptr, 48)
	frames := runtime.CallersFrames(pcs[:runtime.Callers(3, pcs)])
	method = "other"
	for {
		f, more := frames.Next()
		name := f.Function
		inStore := strings.Contains(name, "/internal/store.")
		switch {
		case inStore && method == "other" && strings.Contains(name, "/internal/store.(*"):
			method = name[strings.LastIndex(name, "/")+1:]
		case !inStore && method != "other" && strings.Contains(name, "/internal/"):
			return method, name[strings.LastIndex(name, "/")+1:]
		}
		if !more {
			return method, ""
		}
	}
}

// db returns the transaction InTenant bound to ctx, or pool when there is none.
func db(ctx context.Context, pool *pgxpool.Pool) DBTX {
	if tx, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return tx
	}
	return pool
}

// InTenant runs fn in one transaction whose app.current_tenant_id is tenantID
// and whose app.platform_scope is unset, even for a platform-scoped ctx: the
// transaction is scoped to exactly one tenant. Both settings are
// transaction-local (set_config's third argument), so it never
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
	if _, err := tx.Exec(ctx,
		`SELECT set_config('app.current_tenant_id', $1, true), set_config('app.platform_scope', '', true)`,
		tenantID.String()); err != nil {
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
