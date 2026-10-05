//go:build integration

// RLS design phase 2c-3 (docs/architecture/auth-service-rls-design.md): the
// pool's BeforeAcquire hook applies WithTenant's tenant, or clears it, on
// every checkout. Runs as auth_app (SET ROLE) on a ONE-connection pool, so
// every step below reuses the same session: a tenant left behind by one
// checkout would be visible to the next. Since phase 3b (migration 036) an
// unscoped checkout sees no tenant's rows at all.
//
// Run with:
//
//	TEST_DATABASE_URL=... go test -tags=integration ./internal/store/... -run TestTenantHook -v
package store

import (
	"context"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func singleConnAuthAppPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:postgres@localhost:15432/authtest?sslmode=disable"
	}
	cfg, err := pgxpool.ParseConfig(dbURL)
	if err != nil {
		t.Fatalf("parse TEST_DATABASE_URL: %v", err)
	}
	cfg.MaxConns = 1
	cfg.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
		_, err := conn.Exec(ctx, "SET ROLE auth_app")
		return err
	}
	cfg.BeforeAcquire = applyTenant // the hook NewPostgresPool installs
	pool, err := pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		t.Skipf("integration test requires postgres: %v", err)
	}
	var role string
	if err := pool.QueryRow(context.Background(), "SELECT current_user").Scan(&role); err != nil || role != "auth_app" {
		pool.Close()
		if os.Getenv("TEST_DATABASE_URL") != "" {
			t.Fatalf("cannot act as auth_app (current_user %q): %v", role, err)
		}
		t.Skipf("integration test requires postgres and role auth_app: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func TestTenantHookScopesEveryCheckout(t *testing.T) {
	ctx := context.Background()
	owner := resolveTestPool(t)
	tenantA := seedTenant(ctx, t, owner)
	tenantB := seedTenant(ctx, t, owner)
	userA := seedUser(ctx, t, owner, tenantA, "hook-a", "active", false)
	userB := seedUser(ctx, t, owner, tenantB, "hook-b", "active", false)

	pool := singleConnAuthAppPool(t)
	users := NewUserStore(pool)
	sees := func(ctx context.Context, id uuid.UUID) bool {
		t.Helper()
		_, err := users.Get(ctx, id)
		return err == nil
	}
	setting := func(ctx context.Context) string {
		t.Helper()
		var v *string
		if err := pool.QueryRow(ctx, `SELECT current_setting('app.current_tenant_id', true)`).Scan(&v); err != nil {
			t.Fatalf("read setting: %v", err)
		}
		if v == nil {
			return "<null>"
		}
		return *v
	}
	inA, inB := WithTenant(ctx, tenantA), WithTenant(ctx, tenantB)

	steps := []struct {
		name        string
		ctx         context.Context
		seeA, seeB  bool
		wantSetting string
	}{
		{"no tenant", ctx, false, false, ""},
		{"tenant A", inA, true, false, tenantA.String()},
		{"no tenant after A (no leak)", ctx, false, false, ""},
		{"tenant B", inB, false, true, tenantB.String()},
		{"tenant A after B", inA, true, false, tenantA.String()},
		{"tenant A again (same scope, rewritten)", inA, true, false, tenantA.String()},
		{"uuid.Nil is the System tenant", WithTenant(ctx, uuid.Nil), false, false, uuid.Nil.String()},
	}
	for _, s := range steps {
		if got := setting(s.ctx); got != s.wantSetting {
			t.Errorf("%s: app.current_tenant_id = %q, want %q", s.name, got, s.wantSetting)
		}
		if got := sees(s.ctx, userA); got != s.seeA {
			t.Errorf("%s: sees user A = %v, want %v", s.name, got, s.seeA)
		}
		if got := sees(s.ctx, userB); got != s.seeB {
			t.Errorf("%s: sees user B = %v, want %v", s.name, got, s.seeB)
		}
	}

	// InTenant's transaction-local tenant wins inside the transaction and
	// reverts to the checkout's tenant afterwards, keeping the cache true.
	err := InTenant(inA, pool, tenantB, func(ctx context.Context) error {
		if sees(ctx, userA) || !sees(ctx, userB) {
			t.Errorf("InTenant(B) under WithTenant(A): want tenant B only")
		}
		return nil
	})
	if err != nil {
		t.Fatalf("InTenant: %v", err)
	}
	if got := setting(inA); got != tenantA.String() {
		t.Errorf("after InTenant(B), WithTenant(A) checkout sees %q, want tenant A", got)
	}
	if !sees(inA, userA) || sees(inA, userB) {
		t.Errorf("after InTenant(B), WithTenant(A) must see tenant A only")
	}
	if sees(ctx, userA) || sees(ctx, userB) {
		t.Errorf("after InTenant(B), an unscoped checkout must see no tenant (fail closed)")
	}
}

// O16 condition (accepted 2026-10-05): the checkout hook is the only thing
// that keeps a session-wide tenant from outliving its request, so it must
// not trust a Go-side note about what the session holds. Anything that
// writes app.current_tenant_id or app.platform_scope on a connection behind
// the hook's back -- a stray set_config(..., false), a SECURITY DEFINER
// function, a future code path -- must be undone at the next checkout.
func TestTenantHookRepairsOutOfBandScope(t *testing.T) {
	ctx := context.Background()
	owner := resolveTestPool(t)
	tenantA := seedTenant(ctx, t, owner)
	tenantB := seedTenant(ctx, t, owner)
	userA := seedUser(ctx, t, owner, tenantA, "oob-a", "active", false)
	userB := seedUser(ctx, t, owner, tenantB, "oob-b", "active", false)

	pool := singleConnAuthAppPool(t)
	users := NewUserStore(pool)
	sees := func(ctx context.Context, id uuid.UUID) bool {
		t.Helper()
		_, err := users.Get(ctx, id)
		return err == nil
	}
	inA := WithTenant(ctx, tenantA)

	// Checkout 1 as tenant A. The hook writes A to the session.
	if !sees(inA, userA) {
		t.Fatalf("setup: tenant A must see its own user")
	}

	attacks := []struct {
		name, sql string
	}{
		{"session tenant set to B", `SELECT set_config('app.current_tenant_id', '` + tenantB.String() + `', false)`},
		{"session tenant cleared", `SELECT set_config('app.current_tenant_id', '', false)`},
		{"platform scope turned on", `SELECT set_config('app.platform_scope', 'all', false)`},
		{"RESET ALL", `RESET ALL`},
	}
	for _, a := range attacks {
		// Out of band: a plain Exec under inA runs the hook first (A), then
		// the statement changes the session behind it.
		if _, err := pool.Exec(inA, a.sql); err != nil {
			t.Fatalf("%s: %v", a.name, err)
		}
		// The next checkout asks for tenant A again, the very value the
		// hook last wrote. It must still see exactly tenant A.
		var tenant, platform *string
		if err := pool.QueryRow(inA,
			`SELECT current_setting('app.current_tenant_id', true), current_setting('app.platform_scope', true)`,
		).Scan(&tenant, &platform); err != nil {
			t.Fatalf("%s: read settings: %v", a.name, err)
		}
		if tenant == nil || *tenant != tenantA.String() {
			t.Errorf("%s: next checkout's app.current_tenant_id = %v, want tenant A", a.name, deref(tenant))
		}
		if platform != nil && *platform != "" {
			t.Errorf("%s: next checkout's app.platform_scope = %q, want empty", a.name, *platform)
		}
		if !sees(inA, userA) || sees(inA, userB) {
			t.Errorf("%s: next checkout must see tenant A only", a.name)
		}
		// And an unscoped checkout afterwards must see nothing.
		if sees(ctx, userA) || sees(ctx, userB) {
			t.Errorf("%s: an unscoped checkout must see no tenant", a.name)
		}
	}
}

func deref(s *string) string {
	if s == nil {
		return "<null>"
	}
	return *s
}
