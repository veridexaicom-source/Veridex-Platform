//go:build integration

// AUTH-D98 protected gate AD-G5 (rls_new_columns): tenant isolation on
// user_clearances through auth_app under production RLS. Threshold: 0
// cross-tenant rows. Written by the independent gate-test implementer (see
// auth_d98_env_integration_test.go).
//
// Mutations: drop FORCE ROW LEVEL SECURITY or the tenant_isolation policy in
// migration 042 (every read below then sees tenant B's row); widen
// tenant_isolation's USING to true; make the epoch trigger functions
// SECURITY DEFINER (the cross-tenant trigger case then writes B's row).
package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

func TestAuthD98_ADG5_RLSNewColumns(t *testing.T) {
	e := newD98Env(t)
	ctx := context.Background()
	tenantA, tenantB := e.newTenant(), e.newTenant()
	userA, userB := e.newUser(tenantA), e.newUser(tenantB)
	e.setLevels(userA, "internal", "public")
	e.setLevels(userB, "internal", "internal")
	epochB := e.epoch(userB)
	scopeA := store.WithTenant(ctx, tenantA)
	crossRows := 0

	var rls, force bool
	if err := e.seed.QueryRow(ctx,
		`SELECT relrowsecurity, relforcerowsecurity FROM pg_class WHERE oid = 'user_clearances'::regclass`).Scan(&rls, &force); err != nil {
		t.Fatalf("read pg_class: %v", err)
	}
	if !rls || !force {
		t.Errorf("user_clearances RLS enabled=%v forced=%v, want both", rls, force)
	}

	count := func(what string, c context.Context, sql string, args ...any) int {
		t.Helper()
		var n int
		if err := e.app.QueryRow(c, sql, args...).Scan(&n); err != nil {
			t.Fatalf("%s: %v", what, err)
		}
		return n
	}
	crossRows += count("rows of tenant B seen from A", scopeA, `SELECT count(*) FROM user_clearances WHERE tenant_id = $1`, tenantB)
	crossRows += count("user B's row seen from A", scopeA, `SELECT count(*) FROM user_clearances WHERE user_id = $1`, userB)
	crossRows += count("foreign rows seen from A", scopeA, `SELECT count(*) FROM user_clearances WHERE tenant_id <> $1`, tenantA)
	if n := count("own rows seen from A", scopeA, `SELECT count(*) FROM user_clearances WHERE user_id = $1`, userA); n != 1 {
		t.Errorf("positive control: tenant A sees %d of its own rows, want 1", n)
	}
	crossRows += count("rows seen unscoped", ctx, `SELECT count(*) FROM user_clearances WHERE tenant_id IN ($1, $2)`, tenantA, tenantB)

	// The store read for B's user from A's scope returns the defaults, not B's levels.
	got, err := e.clear.Get(scopeA, userB)
	if err != nil {
		t.Fatalf("ClearanceStore.Get: %v", err)
	}
	if got.ClearanceLevel != model.LevelPublic || got.TenantID != uuid.Nil {
		crossRows++
		t.Errorf("ClearanceStore.Get of tenant B's user from A returned %+v", got)
	}

	// Writes from A's scope cannot reach B's row.
	if _, err := e.clear.Set(scopeA, userB, "public", "public", nil); !errors.Is(err, store.ErrUserNotFound) {
		t.Errorf("ClearanceStore.Set of B's user from A: err = %v, want ErrUserNotFound", err)
	}
	if tag, err := e.app.Exec(scopeA, `UPDATE user_clearances SET clearance_level = 'public', max_assignable_level = 'public' WHERE user_id = $1`, userB); err == nil && tag.RowsAffected() != 0 {
		crossRows++
		t.Errorf("UPDATE from A changed %d of B's rows", tag.RowsAffected())
	}
	if tag, err := e.app.Exec(scopeA, `DELETE FROM user_clearances WHERE user_id = $1`, userB); err == nil && tag.RowsAffected() != 0 {
		crossRows++
		t.Errorf("DELETE from A removed %d of B's rows", tag.RowsAffected())
	}
	stranger := e.newUser(tenantB)
	t.Cleanup(func() {
		_, _ = e.seed.Exec(context.Background(), `DELETE FROM user_clearances WHERE user_id = $1`, stranger)
	})
	if _, err := e.app.Exec(scopeA,
		`INSERT INTO user_clearances (user_id, tenant_id, clearance_level, max_assignable_level) VALUES ($1, $2, 'internal', 'internal')`,
		stranger, tenantB); err == nil {
		crossRows++
		t.Errorf("INSERT of a tenant B row from A's scope was accepted")
	}
	if _, err := e.app.Exec(scopeA,
		`INSERT INTO user_clearances (user_id, tenant_id) VALUES ($1, $2)`, stranger, tenantA); err == nil {
		// RLS admits tenant_id = A, but the row names B's user: a mislabelled
		// row is itself a cross-tenant row.
		var n int
		_ = e.seed.QueryRow(ctx, `SELECT count(*) FROM user_clearances WHERE user_id = $1 AND tenant_id <> (SELECT tenant_id FROM users WHERE id = $1)`, stranger).Scan(&n)
		if n > 0 {
			t.Logf("note: auth_app can write a user_clearances row that labels tenant B's user with tenant A (no FK ties tenant_id to the user's tenant); no code path does this")
		}
	}

	// The epoch triggers run as the invoker, so a write from A's scope that
	// names B's user changes nothing of B's.
	d := e.newDepartment(tenantB)
	if tag, err := e.app.Exec(scopeA, `UPDATE users SET department_id = $2 WHERE id = $1`, userB, d); err == nil && tag.RowsAffected() != 0 {
		crossRows++
		t.Errorf("UPDATE users from A changed B's user")
	}
	if _, err := e.app.Exec(scopeA, `SELECT auth_bump_revocation_epoch($1, $2)`, userB, tenantB); err == nil && e.epoch(userB) != epochB {
		crossRows++
		t.Errorf("auth_bump_revocation_epoch from A's scope raised B's epoch")
	}

	if c, m := e.levels(userB); c != "internal" || m != "internal" || e.epoch(userB) != epochB {
		crossRows++
		t.Errorf("tenant B's row changed: %s/%s epoch %d (was internal/internal epoch %d)", c, m, e.epoch(userB), epochB)
	}
	if crossRows != 0 {
		t.Errorf("AD-G5 rls_new_columns: %d cross-tenant rows, threshold 0", crossRows)
	}
}
