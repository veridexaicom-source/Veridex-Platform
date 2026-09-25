//go:build integration

// Cross-service principal validation, store half. Run with:
//
//	docker run -d -p 15432:5432 -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=authtest postgres:16
//	DATABASE_URL=... go run ./cmd/migrate -up
//	go test -tags=integration ./internal/store/... -run ValidatePrincipals -v
package store

import (
	"context"
	"testing"

	"github.com/google/uuid"
)

func TestValidatePrincipals_AllThreeTypesAndTenantScoping(t *testing.T) {
	ctx := context.Background()
	pool := resolveTestPool(t)
	s := NewUserStore(pool)

	tenantA := seedTenant(ctx, t, pool)
	tenantB := seedTenant(ctx, t, pool)

	activeUser := seedUser(ctx, t, pool, tenantA, "Active", "active", false)
	inactiveUser := seedUser(ctx, t, pool, tenantA, "Inactive", "inactive", false)
	deletedUser := seedUser(ctx, t, pool, tenantA, "Deleted", "active", true)
	foreignUser := seedUser(ctx, t, pool, tenantB, "Foreign", "active", false)

	groupID := uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO groups (id, tenant_id, name) VALUES ($1,$2,$3)`,
		groupID, tenantA, "grp-"+groupID.String()[:8]); err != nil {
		t.Fatalf("seed group: %v", err)
	}
	roleName := "Editor"
	if _, err := pool.Exec(ctx, `INSERT INTO roles (id, tenant_id, name) VALUES ($1,$2,$3)`,
		uuid.New(), tenantA, roleName); err != nil {
		t.Fatalf("seed role: %v", err)
	}

	got, err := s.ValidatePrincipals(ctx, tenantA, []PrincipalRef{
		{Type: "USER", Key: activeUser.String()},
		{Type: "USER", Key: inactiveUser.String()},
		{Type: "USER", Key: deletedUser.String()},
		{Type: "USER", Key: foreignUser.String()},
		{Type: "GROUP", Key: groupID.String()},
		{Type: "GROUP", Key: uuid.NewString()},
		{Type: "ROLE", Key: "editor"},
		{Type: "ROLE", Key: "nonexistent-role"},
		{Type: "NONSENSE", Key: "x"},
		{Type: "USER", Key: "not-a-uuid"},
	})
	if err != nil {
		t.Fatalf("ValidatePrincipals: %v", err)
	}

	want := []bool{
		true,  // active user in tenant
		false, // inactive -- original SQL required status='active'
		false, // soft-deleted -- original SQL required deleted_at IS NULL
		false, // another tenant's user must never validate
		true,  // group in tenant
		false, // unknown group
		true,  // role matched case-insensitively ("editor" vs seeded "Editor")
		false, // unknown role
		false, // unknown principal type
		false, // malformed uuid
	}
	if len(got) != len(want) {
		t.Fatalf("got %d verdicts, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("verdict[%d] = %v, want %v", i, got[i], want[i])
		}
	}
}

func TestValidatePrincipals_EmptyInput(t *testing.T) {
	ctx := context.Background()
	pool := resolveTestPool(t)
	got, err := NewUserStore(pool).ValidatePrincipals(ctx, uuid.New(), nil)
	if err != nil {
		t.Fatalf("ValidatePrincipals(nil): %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("got %d verdicts, want 0", len(got))
	}
}
