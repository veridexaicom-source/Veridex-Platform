//go:build integration

package service_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/google/uuid"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

// TestWaveD_Groups_RoleInheritanceAndMembershipRemoval covers T-04.4:
// a permission granted to a group's role must be visible to every member via
// PermissionStore.GetUserPermissions, and must disappear the moment
// membership (or the group's role grant) is revoked.
func TestWaveD_Groups_RoleInheritanceAndMembershipRemoval(t *testing.T) {
	pool := newTestPool(t)
	ctx := context.Background()

	tenantID, userID, _ := createTestTenantAndUser(t, pool, fmt.Sprintf("wave-d-group-%s@example.test", uuid.New().String()[:8]))

	roleStore := store.NewRoleStore(pool)
	permStore := store.NewPermissionStore(pool)
	groupStore := store.NewGroupStore(pool)

	role, err := roleStore.Create(ctx, tenantID, &model.CreateRoleRequest{Name: "group-test-role-" + uuid.New().String()[:8]})
	if err != nil {
		t.Fatalf("create role: %v", err)
	}
	perm, err := permStore.Create(ctx, tenantID, &model.CreatePermissionRequest{
		ResourceType: "documents",
		Action:       "group-test-action-" + uuid.New().String()[:8],
		Name:         "Group Test Permission",
	})
	if err != nil {
		t.Fatalf("create permission: %v", err)
	}
	if err := roleStore.AddPermission(ctx, role.ID, perm.ID); err != nil {
		t.Fatalf("add permission to role: %v", err)
	}

	group, err := groupStore.Create(ctx, tenantID, &model.CreateGroupRequest{Name: "group-test-" + uuid.New().String()[:8]})
	if err != nil {
		t.Fatalf("create group: %v", err)
	}

	// Before any membership/role grant, the user must not see the permission.
	perms, err := permStore.GetUserPermissions(ctx, userID)
	if err != nil {
		t.Fatalf("GetUserPermissions (baseline): %v", err)
	}
	if hasPermission(perms, perm.ID) {
		t.Fatalf("user unexpectedly has permission before any group role/membership exists")
	}

	if err := groupStore.AddRole(ctx, group.ID, role.ID); err != nil {
		t.Fatalf("add role to group: %v", err)
	}
	if err := groupStore.AddMember(ctx, group.ID, userID); err != nil {
		t.Fatalf("add member to group: %v", err)
	}

	// Membership + group role grant together must surface the permission.
	perms, err = permStore.GetUserPermissions(ctx, userID)
	if err != nil {
		t.Fatalf("GetUserPermissions (after grant): %v", err)
	}
	if !hasPermission(perms, perm.ID) {
		t.Fatalf("expected group-inherited permission to be visible, got %+v", perms)
	}

	groups, err := groupStore.ListByUser(ctx, userID)
	if err != nil {
		t.Fatalf("ListByUser: %v", err)
	}
	if len(groups) != 1 || groups[0].ID != group.ID {
		t.Fatalf("expected user to show up in exactly one group (%s), got %+v", group.ID, groups)
	}

	// Removing membership must revoke the inherited permission immediately —
	// no separate cache invalidation step should be required for this store
	// call to reflect current state.
	if err := groupStore.RemoveMember(ctx, group.ID, userID); err != nil {
		t.Fatalf("remove member: %v", err)
	}
	perms, err = permStore.GetUserPermissions(ctx, userID)
	if err != nil {
		t.Fatalf("GetUserPermissions (after removal): %v", err)
	}
	if hasPermission(perms, perm.ID) {
		t.Fatalf("expected permission to be revoked after group membership removal, got %+v", perms)
	}

	// Re-add membership, then revoke via the group's role grant instead —
	// both paths must independently break inheritance.
	if err := groupStore.AddMember(ctx, group.ID, userID); err != nil {
		t.Fatalf("re-add member: %v", err)
	}
	if err := groupStore.RemoveRole(ctx, group.ID, role.ID); err != nil {
		t.Fatalf("remove role from group: %v", err)
	}
	perms, err = permStore.GetUserPermissions(ctx, userID)
	if err != nil {
		t.Fatalf("GetUserPermissions (after role revoke): %v", err)
	}
	if hasPermission(perms, perm.ID) {
		t.Fatalf("expected permission to be revoked after group role removal, got %+v", perms)
	}
}

func hasPermission(perms []model.Permission, id uuid.UUID) bool {
	for _, p := range perms {
		if p.ID == id {
			return true
		}
	}
	return false
}
