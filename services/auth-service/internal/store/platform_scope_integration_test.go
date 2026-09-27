//go:build integration

// RLS design phase 3a (docs/architecture/auth-service-rls-design.md):
// migration 034's platform_scope policies and the pool hook's
// app.platform_scope. admin_bypass still admits every row to an unscoped
// context, so the enforcement preview below drops it inside a transaction it
// always rolls back, as phase 3b will for good, and checks what auth_app then
// sees and may write.
//
// Run with:
//
//	TEST_DATABASE_URL=... go test -tags=integration ./internal/store/... -run TestPlatformScope -v
package store

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestPlatformScopeHookSetsAndClears(t *testing.T) {
	ctx := context.Background()
	owner := resolveTestPool(t)
	tenantA := seedTenant(ctx, t, owner)

	pool := singleConnAuthAppPool(t)
	settings := func(ctx context.Context) (tenant, platform string) {
		t.Helper()
		var tp, pp *string
		if err := pool.QueryRow(ctx,
			`SELECT current_setting('app.current_tenant_id', true), current_setting('app.platform_scope', true)`,
		).Scan(&tp, &pp); err != nil {
			t.Fatalf("read settings: %v", err)
		}
		deref := func(p *string) string {
			if p == nil {
				return "<null>"
			}
			return *p
		}
		return deref(tp), deref(pp)
	}
	platform := WithPlatformScope(ctx)
	inA := WithTenant(ctx, tenantA)

	steps := []struct {
		name                 string
		ctx                  context.Context
		wantTenant, wantPlat string
	}{
		{"unscoped", ctx, "", ""},
		{"platform", platform, "", "all"},
		{"unscoped after platform (no leak)", ctx, "", ""},
		{"platform again", platform, "", "all"},
		{"tenant after platform (no leak)", inA, tenantA.String(), ""},
		{"platform and tenant", WithTenant(platform, tenantA), tenantA.String(), "all"},
		{"platform after both", platform, "", "all"},
	}
	for _, s := range steps {
		gotT, gotP := settings(s.ctx)
		if gotT != s.wantTenant || gotP != s.wantPlat {
			t.Errorf("%s: (tenant, platform) = (%q, %q), want (%q, %q)", s.name, gotT, gotP, s.wantTenant, s.wantPlat)
		}
	}

	// InTenant is scoped to exactly one tenant even from a platform context,
	// and the checkout's platform scope comes back after it (cache stays true).
	err := InTenant(platform, pool, tenantA, func(ctx context.Context) error {
		var p string
		if err := db(ctx, pool).QueryRow(ctx, `SELECT current_setting('app.platform_scope', true)`).Scan(&p); err != nil {
			return err
		}
		if p != "" {
			t.Errorf("inside InTenant from a platform ctx: app.platform_scope = %q, want empty", p)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("InTenant: %v", err)
	}
	if _, gotP := settings(platform); gotP != "all" {
		t.Errorf("platform checkout after InTenant: app.platform_scope = %q, want all", gotP)
	}
}

// TestPlatformScopeEnforcementPreview runs phase 3b's end state for users
// (a direct tenant_id policy) and user_roles (a policy through a subquery on
// users), in one rolled-back transaction.
func TestPlatformScopeEnforcementPreview(t *testing.T) {
	ctx := context.Background()
	owner := resolveTestPool(t)
	tenantA := seedTenant(ctx, t, owner)
	tenantB := seedTenant(ctx, t, owner)
	userA := seedUser(ctx, t, owner, tenantA, "platform-a", "active", false)
	userB := seedUser(ctx, t, owner, tenantB, "platform-b", "active", false)
	both := []uuid.UUID{userA, userB}

	tx, err := owner.Begin(ctx)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // always rolled back: DDL below must not persist
	for _, stmt := range []string{
		`DROP POLICY admin_bypass ON users`,
		`DROP POLICY admin_bypass ON user_roles`,
		`SET LOCAL ROLE auth_app`,
	} {
		if _, err := tx.Exec(ctx, stmt); err != nil {
			t.Fatalf("%s: %v", stmt, err)
		}
	}

	scope := func(tenant, platform string) {
		t.Helper()
		if _, err := tx.Exec(ctx,
			`SELECT set_config('app.current_tenant_id', $1, true), set_config('app.platform_scope', $2, true)`,
			tenant, platform); err != nil {
			t.Fatalf("set scope: %v", err)
		}
	}
	count := func(sql string) int {
		t.Helper()
		var n int
		if err := tx.QueryRow(ctx, sql, both).Scan(&n); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
		return n
	}
	const (
		readUsers     = `SELECT count(*) FROM users WHERE id = ANY($1)`
		readUserRoles = `SELECT count(*) FROM user_roles WHERE user_id = ANY($1)`
	)

	// Give each user a role in its own tenant, platform-scoped -- the only
	// way to write across tenants now -- so user_roles has rows to filter.
	scope("", "all")
	for _, u := range []struct{ user, tenant uuid.UUID }{{userA, tenantA}, {userB, tenantB}} {
		if _, err := tx.Exec(ctx, `
			WITH r AS (INSERT INTO roles (tenant_id, name) VALUES ($1, $2) RETURNING id)
			INSERT INTO user_roles (user_id, role_id) SELECT $3, id FROM r`,
			u.tenant, "platform-scope-"+uuid.NewString(), u.user); err != nil {
			t.Fatalf("platform-scoped role seed: %v", err)
		}
	}

	for _, s := range []struct {
		name             string
		tenant, platform string
		users, roles     int
	}{
		{"unscoped sees nothing", "", "", 0, 0},
		{"tenant A sees A only", tenantA.String(), "", 1, 1},
		{"platform sees both", "", "all", 2, 2},
		{"platform with a tenant still sees both", tenantA.String(), "all", 2, 2},
		{"a platform_scope value other than 'all' is nothing", "", "yes", 0, 0},
	} {
		scope(s.tenant, s.platform)
		if got := count(readUsers); got != s.users {
			t.Errorf("%s: users visible = %d, want %d", s.name, got, s.users)
		}
		if got := count(readUserRoles); got != s.roles {
			t.Errorf("%s: user_roles visible = %d, want %d", s.name, got, s.roles)
		}
	}

	update := func() int64 {
		t.Helper()
		tag, err := tx.Exec(ctx, `UPDATE users SET updated_at = now() WHERE id = $1`, userB)
		if err != nil {
			t.Fatalf("update: %v", err)
		}
		return tag.RowsAffected()
	}
	scope(tenantA.String(), "")
	if n := update(); n != 0 {
		t.Errorf("tenant A updating tenant B's user: %d rows, want 0", n)
	}
	scope("", "")
	if n := update(); n != 0 {
		t.Errorf("unscoped update of tenant B's user: %d rows, want 0", n)
	}
	scope("", "all")
	if n := update(); n != 1 {
		t.Errorf("platform-scoped update of tenant B's user: %d rows, want 1", n)
	}

	// Writes are checked, not only filtered: tenant A cannot insert a user
	// into tenant B (42501, a row-level security violation), while the same
	// statement platform-scoped succeeds, so the refusal is the policy's.
	insert := func() error {
		t.Helper()
		if _, err := tx.Exec(ctx, `SAVEPOINT cross_insert`); err != nil {
			t.Fatalf("savepoint: %v", err)
		}
		_, err := tx.Exec(ctx,
			`INSERT INTO users (tenant_id, email, password_hash, status) VALUES ($1, $2, '', 'active')`,
			tenantB, "platform-cross-"+uuid.NewString()+"@example.test")
		if _, rbErr := tx.Exec(ctx, `ROLLBACK TO SAVEPOINT cross_insert`); rbErr != nil {
			t.Fatalf("rollback to savepoint: %v", rbErr)
		}
		return err
	}
	scope(tenantA.String(), "")
	var pgErr *pgconn.PgError
	if err := insert(); !errors.As(err, &pgErr) || pgErr.Code != "42501" {
		t.Errorf("tenant A inserting a user into tenant B: err %v, want SQLSTATE 42501", err)
	}
	scope("", "all")
	if err := insert(); err != nil {
		t.Errorf("platform-scoped insert into tenant B: %v", err)
	}
}

// TestPlatformScopePolicyOnEveryPolicyTable checks migration 034 covered
// every table that has admin_bypass, with the exact expression on both
// USING and WITH CHECK.
func TestPlatformScopePolicyOnEveryPolicyTable(t *testing.T) {
	ctx := context.Background()
	owner := resolveTestPool(t)
	rows, err := owner.Query(ctx, `
		SELECT b.tablename, p.qual, p.with_check, p.cmd
		FROM pg_policies b
		LEFT JOIN pg_policies p
		  ON p.schemaname = b.schemaname AND p.tablename = b.tablename AND p.policyname = 'platform_scope'
		WHERE b.schemaname = 'public' AND b.policyname = 'admin_bypass'
		ORDER BY b.tablename`)
	if err != nil {
		t.Fatalf("query pg_policies: %v", err)
	}
	type row struct {
		table            string
		qual, check, cmd *string
	}
	got, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (row, error) {
		var x row
		return x, r.Scan(&x.table, &x.qual, &x.check, &x.cmd)
	})
	if err != nil {
		t.Fatalf("collect: %v", err)
	}
	if len(got) != len(rlsTables) {
		t.Errorf("%d tables have admin_bypass, want %d", len(got), len(rlsTables))
	}
	const want = "(current_setting('app.platform_scope'::text, true) = 'all'::text)"
	for _, r := range got {
		switch {
		case r.qual == nil:
			t.Errorf("%s: no platform_scope policy", r.table)
		case *r.qual != want || r.check == nil || *r.check != want:
			t.Errorf("%s: platform_scope USING %v / WITH CHECK %v, want %s on both", r.table, r.qual, r.check, want)
		case *r.cmd != "ALL":
			t.Errorf("%s: platform_scope applies to %s, want ALL", r.table, *r.cmd)
		}
	}
}
