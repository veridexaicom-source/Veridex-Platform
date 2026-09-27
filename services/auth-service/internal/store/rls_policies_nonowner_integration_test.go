//go:build integration

// RLS design phase 2a (docs/architecture/auth-service-rls-design.md):
// migration 032 makes every tenant policy safe for a role RLS applies to.
// Runs as the CI non-owner role (TEST_APP_DATABASE_URL: NOSUPERUSER,
// NOBYPASSRLS, not an owner), on one connection, through the three states
// a pooled connection passes through once phase 2c scopes transactions:
//
//  1. app.current_tenant_id never defined: every RLS table is readable
//     without error (pre-032, 14 tenant_isolation policies could raise) and
//     admin_bypass admits every row, as today;
//  2. inside a transaction scoped with set_config(..., true): one tenant only;
//  3. after that transaction commits, the setting reads ” on the same
//     connection; admin_bypass must still admit every row (pre-032 it saw
//     zero rows here).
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

// Every table with RLS enabled (migrations 002-023).
var rlsTables = []string{
	"api_keys", "departments", "group_members", "group_roles", "groups",
	"mfa_recovery_codes", "password_reset_tokens", "permissions", "refresh_tokens",
	"role_permissions", "roles", "scim_tokens", "sso_providers", "tenant_admin_settings",
	"tenant_entitlements", "tenant_quota_usage", "tenants", "user_mfa",
	"user_permissions", "user_roles", "user_sessions", "users", "webauthn_credentials",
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
		for _, table := range rlsTables {
			var n int
			if err := q.QueryRow(ctx, "SELECT count(*) FROM "+table).Scan(&n); err != nil {
				t.Errorf("%s: SELECT on %s failed: %v", state, table, err)
			}
		}
	}

	// 1. Setting never defined on this connection.
	readAll(conn, "never set")
	if n := countUsers(conn); n != 2 {
		t.Fatalf("never set: saw %d of the 2 seeded users, want 2 (admin_bypass)", n)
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
	if n := countUsers(conn); n != 2 {
		t.Fatalf("after scoped commit: saw %d of the 2 seeded users, want 2 (admin_bypass must treat '' as unset)", n)
	}
}
