//go:build integration

// RLS design phases 2a and 3b (docs/architecture/auth-service-rls-design.md):
// every tenant policy is safe to evaluate for a role RLS applies to
// (migration 032) and fails closed (migration 036). Runs as the runtime role
// (TEST_APP_DATABASE_URL, auth_app in CI), on one connection, through the
// three states a pooled connection passes through:
//
//  1. app.current_tenant_id never defined: every RLS table is readable
//     without error (pre-032, 14 tenant_isolation policies could raise) and
//     shows no tenant's rows;
//  2. inside a transaction scoped with set_config(..., true): one tenant only;
//  3. after that transaction commits, the setting reads ” on the same
//     connection: again no tenant's rows, so a scope cannot outlive its
//     transaction.
//
// Run with:
//
//	TEST_DATABASE_URL=... TEST_APP_DATABASE_URL=... go test -tags=integration ./internal/store/... -run TestRLSPoliciesSafeForNonOwner -v
package store

import (
	"context"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// rlsTables lists every public table with row-level security enabled, read
// from the catalog so a table added by a later migration is covered without
// editing this file.
func rlsTables(ctx context.Context, t *testing.T, q interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}) []string {
	t.Helper()
	rows, err := q.Query(ctx, `
		SELECT c.relname FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname = 'public' AND c.relkind IN ('r', 'p') AND NOT c.relispartition
		  AND c.relrowsecurity
		ORDER BY 1`)
	if err != nil {
		t.Fatalf("list RLS tables: %v", err)
	}
	names, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatalf("collect RLS tables: %v", err)
	}
	if len(names) == 0 {
		t.Fatal("no RLS tables found; migrations not applied?")
	}
	return names
}

func nonOwnerConn(t *testing.T) *pgx.Conn {
	t.Helper()
	dbURL := os.Getenv("TEST_APP_DATABASE_URL")
	if dbURL == "" {
		t.Skip("TEST_APP_DATABASE_URL (non-owner role) not set")
	}
	conn, err := pgx.Connect(context.Background(), dbURL)
	if err != nil {
		t.Skipf("integration test requires the non-owner role: %v", err)
	}
	t.Cleanup(func() { conn.Close(context.Background()) })
	return conn
}

func TestRLSPoliciesSafeForNonOwner(t *testing.T) {
	ctx := context.Background()
	owner := resolveTestPool(t)
	tenantA := seedTenant(ctx, t, owner)
	tenantB := seedTenant(ctx, t, owner)
	seedUser(ctx, t, owner, tenantA, "rls-032-a", "active", false)
	seedUser(ctx, t, owner, tenantB, "rls-032-b", "active", false)
	both := []uuid.UUID{tenantA, tenantB}
	tables := rlsTables(ctx, t, owner)

	conn := nonOwnerConn(t)
	countUsers := func(q interface {
		QueryRow(context.Context, string, ...any) pgx.Row
	}) int {
		t.Helper()
		var n int
		if err := q.QueryRow(ctx, `SELECT count(*) FROM users WHERE tenant_id = ANY($1)`, both).Scan(&n); err != nil {
			t.Fatalf("count users: %v", err)
		}
		return n
	}
	readAll := func(q interface {
		QueryRow(context.Context, string, ...any) pgx.Row
	}, state string) {
		t.Helper()
		for _, table := range tables {
			var n int
			if err := q.QueryRow(ctx, "SELECT count(*) FROM "+table).Scan(&n); err != nil {
				t.Errorf("%s: SELECT on %s failed: %v", state, table, err)
			}
		}
	}

	// 1. Setting never defined on this connection.
	readAll(conn, "never set")
	if n := countUsers(conn); n != 0 {
		t.Fatalf("never set: saw %d of the 2 seeded users, want 0 (fail closed)", n)
	}

	// 2. Scoped transaction: tenant A only.
	tx, err := conn.Begin(ctx)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.current_tenant_id', $1, true)`, tenantA.String()); err != nil {
		t.Fatalf("set tenant: %v", err)
	}
	readAll(tx, "scoped")
	if n := countUsers(tx); n != 1 {
		t.Fatalf("scoped to tenant A: saw %d of the 2 seeded users, want 1", n)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("commit: %v", err)
	}

	// 3. After commit: the setting is defined but empty on this connection.
	var setting *string
	if err := conn.QueryRow(ctx, `SELECT current_setting('app.current_tenant_id', true)`).Scan(&setting); err != nil {
		t.Fatalf("read setting: %v", err)
	}
	if setting == nil || *setting != "" {
		t.Fatalf("after a committed set_config(..., true) the setting should read '' on this connection, got %v", setting)
	}
	readAll(conn, "after scoped commit")
	if n := countUsers(conn); n != 0 {
		t.Fatalf("after scoped commit: saw %d of the 2 seeded users, want 0 (the scope must not outlive its transaction)", n)
	}
}
