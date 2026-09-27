//go:build integration

// RLS design phase 2c-1 (docs/architecture/auth-service-rls-design.md):
// InTenant scopes real store methods for a role RLS applies to. Runs as the
// CI non-owner role (TEST_APP_DATABASE_URL), with admin_bypass still present,
// so it also proves that code outside InTenant is unchanged.
//
// Run with:
//
//	TEST_DATABASE_URL=... TEST_APP_DATABASE_URL=... go test -tags=integration ./internal/store/... -run TestInTenant -v
package store

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func nonOwnerPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dbURL := os.Getenv("TEST_APP_DATABASE_URL")
	if dbURL == "" {
		t.Skip("TEST_APP_DATABASE_URL (non-owner role) not set")
	}
	pool, err := pgxpool.New(context.Background(), dbURL)
	if err != nil {
		t.Skipf("integration test requires the non-owner role: %v", err)
	}
	if err := pool.Ping(context.Background()); err != nil {
		pool.Close()
		t.Skipf("integration test requires the non-owner role: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func TestInTenantScopesStoreMethods(t *testing.T) {
	ctx := context.Background()
	owner := resolveTestPool(t)
	tenantA := seedTenant(ctx, t, owner)
	tenantB := seedTenant(ctx, t, owner)
	userA := seedUser(ctx, t, owner, tenantA, "in-tenant-a", "active", false)
	userB := seedUser(ctx, t, owner, tenantB, "in-tenant-b", "active", false)

	app := nonOwnerPool(t)
	users := NewUserStore(app)

	// Outside InTenant: unchanged -- admin_bypass admits both tenants.
	for _, id := range []uuid.UUID{userA, userB} {
		if _, err := users.Get(ctx, id); err != nil {
			t.Fatalf("unscoped Get(%v): %v", id, err)
		}
	}

	// Inside InTenant(A): tenant A's user only.
	err := InTenant(ctx, app, tenantA, func(ctx context.Context) error {
		if _, err := users.Get(ctx, userA); err != nil {
			t.Errorf("scoped to A, Get(user A): %v", err)
		}
		if u, err := users.Get(ctx, userB); err == nil {
			t.Errorf("scoped to A, Get(user B) returned %v; tenant B's row must be invisible", u.ID)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("InTenant: %v", err)
	}

	// A store method's own transaction nests (savepoint) and commits with it.
	err = InTenant(ctx, app, tenantA, func(ctx context.Context) error {
		inner, err := db(ctx, app).Begin(ctx)
		if err != nil {
			return err
		}
		if _, err := inner.Exec(ctx, `UPDATE users SET display_name = 'in-tenant-a-nested' WHERE id = $1`, userA); err != nil {
			return err
		}
		return inner.Commit(ctx)
	})
	if err != nil {
		t.Fatalf("InTenant with nested transaction: %v", err)
	}
	if u, err := users.Get(ctx, userA); err != nil || u.DisplayName != "in-tenant-a-nested" {
		t.Fatalf("nested write not committed: user=%v err=%v", u, err)
	}

	// fn's error rolls the whole transaction back.
	errBoom := errors.New("boom")
	err = InTenant(ctx, app, tenantA, func(ctx context.Context) error {
		if _, err := db(ctx, app).Exec(ctx, `UPDATE users SET display_name = 'in-tenant-a-rolled-back' WHERE id = $1`, userA); err != nil {
			return err
		}
		return errBoom
	})
	if !errors.Is(err, errBoom) {
		t.Fatalf("InTenant returned %v, want fn's error", err)
	}
	if u, err := users.Get(ctx, userA); err != nil || u.DisplayName != "in-tenant-a-nested" {
		t.Fatalf("write not rolled back: user=%v err=%v", u, err)
	}

	// Scoped writes cannot reach another tenant's rows.
	err = InTenant(ctx, app, tenantA, func(ctx context.Context) error {
		tag, err := db(ctx, app).Exec(ctx, `UPDATE users SET display_name = 'cross-tenant' WHERE id = $1`, userB)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 0 {
			t.Errorf("scoped to A, UPDATE of user B affected %d rows, want 0", tag.RowsAffected())
		}
		return nil
	})
	if err != nil {
		t.Fatalf("InTenant cross-tenant write: %v", err)
	}
}
