//go:build integration

package store

import (
	"context"
	"testing"
)

func TestValidatePrincipalResults_DistinguishesTenantMembershipFromDeactivation(t *testing.T) {
	ctx := context.Background()
	pool := resolveTestPool(t)
	s := NewUserStore(pool)
	tenantA := seedTenant(ctx, t, pool)
	tenantB := seedTenant(ctx, t, pool)
	active := seedUser(ctx, t, pool, tenantA, "Active reason", "active", false)
	inactive := seedUser(ctx, t, pool, tenantA, "Inactive reason", "inactive", false)
	deleted := seedUser(ctx, t, pool, tenantA, "Deleted reason", "active", true)
	foreign := seedUser(ctx, t, pool, tenantB, "Foreign reason", "active", false)

	got, err := s.ValidatePrincipalResults(ctx, tenantA, []PrincipalRef{
		{Type: "USER", Key: active.String()},
		{Type: "USER", Key: inactive.String()},
		{Type: "USER", Key: deleted.String()},
		{Type: "USER", Key: foreign.String()},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{PrincipalReasonEligible, PrincipalReasonDeactivated, PrincipalReasonDeactivated, PrincipalReasonNotMember}
	for i := range want {
		if got[i].Reason != want[i] {
			t.Errorf("result[%d].reason = %q, want %q", i, got[i].Reason, want[i])
		}
	}
	if !got[0].Valid || got[1].Valid || got[2].Valid || got[3].Valid {
		t.Fatalf("valid projection is not fail-closed: %+v", got)
	}
}
