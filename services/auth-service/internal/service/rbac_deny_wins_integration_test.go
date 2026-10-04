//go:build integration

package service_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
)

// Unit 51 exit-gate item 10 (plan "Phase AUTH-1", D7): deny-wins RBAC proved in
// CI against the production-equivalent schema. Checks and writes run as the
// non-owner runtime role auth_app with RLS forced (see newRBACGenEnv), and the
// cache TTL is an hour, so no result here can come from cache expiry.
//
// What the schema allows: permissions is unique on (tenant_id, resource_type,
// action), so a tenant cannot hold an allow and a deny for the same pair side
// by side. A deny therefore reaches a user only when an existing grant is
// flipped to granted = false, and it must then beat the user's other access.
// The existing "grant flipped to deny" case in rbac_cache_generation_integration_test.go
// checks only that the user is no longer allowed. These tests add what that case
// cannot tell apart: that the answer is an EXPLICIT deny (not a missing permission),
// that flipping back restores the allow, and that a deny in one tenant touches
// nobody else.

func (e *rbacGenEnv) check(t *testing.T, userID uuid.UUID, resource string) *model.RBACCheckResponse {
	t.Helper()
	resp, err := e.rbac.Check(e.ctx, &model.RBACCheckRequest{UserID: userID, ResourceType: resource, Action: "read"})
	if err != nil {
		t.Fatalf("rbac check: %v", err)
	}
	return resp
}

func (e *rbacGenEnv) setGranted(t *testing.T, permID uuid.UUID, granted bool) {
	t.Helper()
	if _, err := e.app.Exec(e.ctx, `UPDATE permissions SET granted = $2 WHERE id = $1`, permID, granted); err != nil {
		t.Fatalf("set granted = %v: %v", granted, err)
	}
}

func TestDenyWins_FlippedGrantIsAnExplicitDenyAndFlippingBackRestoresTheAllow(t *testing.T) {
	e := newRBACGenEnv(t)
	userID := e.user(t)
	resource, perm, role := e.grantedRole(t)
	if err := e.roles.AssignToUser(e.ctx, userID, role.ID); err != nil {
		t.Fatalf("assign role: %v", err)
	}

	// Positive control: the user is allowed, with the allow reason, twice (so it is cached).
	e.primeCache(t, userID, resource)
	if got := e.check(t, userID, resource); got.Reason != "explicit allow for "+resource+":read" {
		t.Fatalf("before the flip: %+v; want an explicit allow", got)
	}

	e.setGranted(t, perm.ID, false)
	got := e.check(t, userID, resource)
	if got.Allowed || got.Reason != "explicit deny for "+resource+":read" {
		t.Fatalf("after the flip: allowed %v, reason %q; want an explicit deny, not a missing permission", got.Allowed, got.Reason)
	}

	e.setGranted(t, perm.ID, true)
	got = e.check(t, userID, resource)
	if !got.Allowed || got.Reason != "explicit allow for "+resource+":read" {
		t.Fatalf("after flipping back: allowed %v, reason %q; want the allow restored at the next check", got.Allowed, got.Reason)
	}
}

// A deny must also beat a second route to the same permission: here the user
// holds it through a role AND through a direct grant. Both routes lead to the
// one permission row, so flipping it denies both.
func TestDenyWins_BeatsEveryRouteToThePermission(t *testing.T) {
	e := newRBACGenEnv(t)
	userID := e.user(t)
	resource, perm, role := e.grantedRole(t)
	if err := e.roles.AssignToUser(e.ctx, userID, role.ID); err != nil {
		t.Fatal(err)
	}
	if err := e.perms.GrantUserPermission(e.ctx, userID, perm.ID); err != nil {
		t.Fatal(err)
	}
	e.primeCache(t, userID, resource)

	e.setGranted(t, perm.ID, false)
	if got := e.check(t, userID, resource); got.Allowed || got.Reason != "explicit deny for "+resource+":read" {
		t.Fatalf("role plus direct grant: allowed %v, reason %q; want an explicit deny", got.Allowed, got.Reason)
	}
}

// Without any route to the permission the answer is "no matching permission",
// which is not the same as a deny. This keeps the two reasons from being
// confused by the assertions above.
func TestDenyWins_NoPermissionIsNotADeny(t *testing.T) {
	e := newRBACGenEnv(t)
	userID := e.user(t)
	resource, _, _ := e.grantedRole(t) // the permission exists but this user holds no route to it
	got := e.check(t, userID, resource)
	if got.Allowed || got.Reason != "no matching permission for "+resource+":read" {
		t.Fatalf("a user with no route: allowed %v, reason %q; want no matching permission", got.Allowed, got.Reason)
	}
}

// Adversarial: a deny in tenant B, on a permission with the SAME resource name
// and action, must not change tenant A's user. RLS keeps the two rows apart.
func TestDenyWins_ADenyInAnotherTenantDoesNotReachThisTenant(t *testing.T) {
	a, b := newRBACGenEnv(t), newRBACGenEnv(t)
	userA, userB := a.user(t), b.user(t)

	resource, _, roleA := a.grantedRole(t)
	permB, err := b.perms.Create(b.ctx, b.tenantID, &model.CreatePermissionRequest{ResourceType: resource, Action: "read", Name: resource + ":read"})
	if err != nil {
		t.Fatalf("create permission in tenant B: %v", err)
	}
	roleB, err := b.roles.Create(b.ctx, b.tenantID, &model.CreateRoleRequest{Name: resource + "-role-b"})
	if err != nil {
		t.Fatal(err)
	}
	if err := b.roles.AddPermission(b.ctx, roleB.ID, permB.ID); err != nil {
		t.Fatal(err)
	}
	if err := a.roles.AssignToUser(a.ctx, userA, roleA.ID); err != nil {
		t.Fatal(err)
	}
	if err := b.roles.AssignToUser(b.ctx, userB, roleB.ID); err != nil {
		t.Fatal(err)
	}
	a.primeCache(t, userA, resource)
	b.primeCache(t, userB, resource)

	b.setGranted(t, permB.ID, false)

	if got := b.check(t, userB, resource); got.Allowed || got.Reason != "explicit deny for "+resource+":read" {
		t.Fatalf("tenant B after its flip: allowed %v, reason %q; want an explicit deny", got.Allowed, got.Reason)
	}
	if got := a.check(t, userA, resource); !got.Allowed {
		t.Fatalf("tenant A was affected by tenant B's deny: %+v", got)
	}
}
