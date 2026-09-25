//go:build integration

// Phase 16.2/D295: proves D293's ResolveDirectory against real Postgres.
//
// Requires disposable infra started out-of-band, e.g.:
//
//	docker run -d -p 15432:5432 -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=authtest postgres:16
//	DATABASE_URL=... go run ./cmd/migrate -up
//
// and:
//
//	go test -tags=integration ./internal/store/... -run ResolveDirectory -v
package store

import (
	"context"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func resolveTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:postgres@localhost:15432/authtest?sslmode=disable"
	}
	pool, err := pgxpool.New(context.Background(), dbURL)
	if err != nil {
		t.Skipf("integration test requires postgres: %v", err)
	}
	if err := pool.Ping(context.Background()); err != nil {
		pool.Close()
		t.Skipf("integration test requires postgres: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

// seedTenant creates a tenant row, since users.tenant_id carries an FK.
func seedTenant(ctx context.Context, t *testing.T, pool *pgxpool.Pool) uuid.UUID {
	t.Helper()
	id := uuid.New()
	if _, err := pool.Exec(ctx,
		`INSERT INTO tenants (id, name, slug) VALUES ($1, $2, $3)`,
		id, "resolve-test-"+id.String()[:8], "resolve-"+id.String()[:8],
	); err != nil {
		t.Fatalf("seed tenant: %v", err)
	}
	return id
}

func seedUser(ctx context.Context, t *testing.T, pool *pgxpool.Pool, tenantID uuid.UUID, displayName, status string, deleted bool) uuid.UUID {
	t.Helper()
	id := uuid.New()
	if _, err := pool.Exec(ctx,
		`INSERT INTO users (id, tenant_id, email, password_hash, display_name, status, deleted_at)
		 VALUES ($1, $2, $3, '', $4, $5, CASE WHEN $6 THEN now() ELSE NULL END)`,
		id, tenantID, id.String()+"@example.test", displayName, status, deleted,
	); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	return id
}

func TestResolveDirectory_ResolvesOwnTenantAndOmitsForeignIDs(t *testing.T) {
	ctx := context.Background()
	pool := resolveTestPool(t)
	store := NewUserStore(pool)

	tenantA := seedTenant(ctx, t, pool)
	tenantB := seedTenant(ctx, t, pool)
	mine := seedUser(ctx, t, pool, tenantA, "Maya Chen", "active", false)
	theirs := seedUser(ctx, t, pool, tenantB, "Other Tenant Person", "active", false)

	entries, err := store.ResolveDirectory(ctx, tenantA, []uuid.UUID{mine, theirs})
	if err != nil {
		t.Fatalf("ResolveDirectory: %v", err)
	}

	// The whole point of EG263: the foreign id is absent, not an error and not
	// a redacted stub. The caller cannot distinguish "belongs to another
	// tenant" from "does not exist", which is what stops this being a
	// cross-tenant existence oracle.
	if len(entries) != 1 {
		t.Fatalf("got %d entries, want exactly 1 (the foreign id must be omitted): %+v", len(entries), entries)
	}
	if entries[0].UserID != mine {
		t.Fatalf("resolved %v, want %v", entries[0].UserID, mine)
	}
	if entries[0].DisplayName != "Maya Chen" {
		t.Fatalf("DisplayName = %q, want %q", entries[0].DisplayName, "Maya Chen")
	}
	for _, e := range entries {
		if e.UserID == theirs {
			t.Fatal("another tenant's user leaked into the response")
		}
	}
}

// EG264. A departed owner must keep rendering as a name, or historical
// attribution silently degrades to "unknown" exactly where it matters.
func TestResolveDirectory_ReturnsDeactivatedAndSoftDeletedUsers(t *testing.T) {
	ctx := context.Background()
	pool := resolveTestPool(t)
	store := NewUserStore(pool)

	tenantID := seedTenant(ctx, t, pool)
	inactive := seedUser(ctx, t, pool, tenantID, "Departed Person", "inactive", false)
	removed := seedUser(ctx, t, pool, tenantID, "Removed Person", "active", true)

	entries, err := store.ResolveDirectory(ctx, tenantID, []uuid.UUID{inactive, removed})
	if err != nil {
		t.Fatalf("ResolveDirectory: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("got %d entries, want 2 -- deactivated and soft-deleted users must still resolve: %+v", len(entries), entries)
	}

	byID := map[uuid.UUID]DirectoryEntry{}
	for _, e := range entries {
		byID[e.UserID] = e
	}
	if got := byID[inactive]; got.Status != "inactive" || got.Deleted {
		t.Fatalf("inactive user = %+v, want Status=inactive Deleted=false", got)
	}
	// Deleted must be surfaced, not hidden: the UI needs to render a removed
	// owner differently from a current one, and it can only do that if the
	// distinction survives the API.
	if got := byID[removed]; !got.Deleted {
		t.Fatalf("soft-deleted user = %+v, want Deleted=true", got)
	}
}

func TestResolveDirectory_EmptyInputMakesNoQuery(t *testing.T) {
	ctx := context.Background()
	pool := resolveTestPool(t)
	store := NewUserStore(pool)

	entries, err := store.ResolveDirectory(ctx, uuid.New(), nil)
	if err != nil {
		t.Fatalf("ResolveDirectory(nil): %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("got %d entries, want 0", len(entries))
	}
}
