//go:build integration

// D165/D166 (Phase 13a): SCIM had zero test coverage -- found by independent
// review. Proves user provisioning/deactivation, group creation, and
// directory-sync member add/remove against real Postgres, plus the
// cross-tenant membership-pollution fix an adversarial review found.
package service_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/model"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/service"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/store"
)

func TestSCIM_UserLifecycle_CreateGetDeactivate(t *testing.T) {
	pool := newTestPool(t)
	ctx := context.Background()

	tenantStore := store.NewTenantStore(pool)
	tenant, err := tenantStore.Create(ctx, &model.CreateTenantRequest{Name: "SCIM Test", Slug: "scim-test-" + uuid.NewString()})
	if err != nil {
		t.Fatalf("create tenant: %v", err)
	}

	userStore := store.NewUserStore(pool)
	groupStore := store.NewGroupStore(pool)
	privKey, pubKeySet := testSigningKey(t)
	tokenSvc := service.NewTokenService(
		store.NewTokenStore(pool), userStore, store.NewRoleStore(pool), nil, nil, nil, store.NewSessionStore(pool),
		nil, privKey, pubKeySet, 15*time.Minute, 720*time.Hour, "test-audience", "test-issuer",
	)
	auditSvc := service.NewAuditService(store.NewAuditStore(pool), "test-audit-hmac-key")
	lifecycleSvc := service.NewMembershipLifecycleService(userStore, tokenSvc, auditSvc)
	svc := service.NewSCIMService(userStore, groupStore, lifecycleSvc)

	email := "scim-user-" + uuid.NewString() + "@example.com"
	created, err := svc.CreateUser(ctx, tenant.ID, model.SCIMUserResource{UserName: email, Name: model.SCIMName{Formatted: "SCIM Test User"}})
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	if !created.Active {
		t.Fatal("newly created SCIM user should be active")
	}
	userID, err := uuid.Parse(created.ID)
	if err != nil {
		t.Fatalf("parse created user id: %v", err)
	}

	// Idempotent re-create (same email) must return the SAME user, not
	// create a duplicate -- SCIM clients commonly retry.
	recreated, err := svc.CreateUser(ctx, tenant.ID, model.SCIMUserResource{UserName: email})
	if err != nil {
		t.Fatalf("re-CreateUser: %v", err)
	}
	if recreated.ID != created.ID {
		t.Fatalf("re-create with the same email should return the same user, got a different ID: %s vs %s", recreated.ID, created.ID)
	}

	fetched, err := svc.GetUser(ctx, tenant.ID, userID)
	if err != nil {
		t.Fatalf("GetUser: %v", err)
	}
	if fetched.UserName != email {
		t.Fatalf("GetUser userName = %q, want %q", fetched.UserName, email)
	}

	if err := svc.DeactivateUser(ctx, tenant.ID, userID); err != nil {
		t.Fatalf("DeactivateUser: %v", err)
	}
	afterDeactivate, err := svc.GetUser(ctx, tenant.ID, userID)
	if err != nil {
		t.Fatalf("GetUser after deactivate: %v", err)
	}
	if afterDeactivate.Active {
		t.Fatal("user should be inactive after DeactivateUser")
	}

	// GetUser under a DIFFERENT tenant must not find this user.
	otherTenant, err := tenantStore.Create(ctx, &model.CreateTenantRequest{Name: "SCIM Other", Slug: "scim-other-" + uuid.NewString()})
	if err != nil {
		t.Fatalf("create other tenant: %v", err)
	}
	if _, err := svc.GetUser(ctx, otherTenant.ID, userID); err == nil {
		t.Fatal("GetUser should fail when the tenant does not own this user")
	}
}

func TestSCIM_GroupMembership_AddRemoveViaPatch(t *testing.T) {
	pool := newTestPool(t)
	ctx := context.Background()

	tenantStore := store.NewTenantStore(pool)
	tenant, err := tenantStore.Create(ctx, &model.CreateTenantRequest{Name: "SCIM Group Test", Slug: "scim-group-" + uuid.NewString()})
	if err != nil {
		t.Fatalf("create tenant: %v", err)
	}

	userStore := store.NewUserStore(pool)
	groupStore := store.NewGroupStore(pool)
	privKey, pubKeySet := testSigningKey(t)
	tokenSvc := service.NewTokenService(
		store.NewTokenStore(pool), userStore, store.NewRoleStore(pool), nil, nil, nil, store.NewSessionStore(pool),
		nil, privKey, pubKeySet, 15*time.Minute, 720*time.Hour, "test-audience", "test-issuer",
	)
	auditSvc := service.NewAuditService(store.NewAuditStore(pool), "test-audit-hmac-key")
	lifecycleSvc := service.NewMembershipLifecycleService(userStore, tokenSvc, auditSvc)
	svc := service.NewSCIMService(userStore, groupStore, lifecycleSvc)

	group, err := svc.CreateGroup(ctx, tenant.ID, model.SCIMGroupResource{DisplayName: "Engineering-" + uuid.NewString()})
	if err != nil {
		t.Fatalf("CreateGroup: %v", err)
	}
	groupID, err := uuid.Parse(group.ID)
	if err != nil {
		t.Fatalf("parse group id: %v", err)
	}

	member, err := svc.CreateUser(ctx, tenant.ID, model.SCIMUserResource{UserName: "member-" + uuid.NewString() + "@example.com"})
	if err != nil {
		t.Fatalf("create member user: %v", err)
	}

	addPatch := scimPatch(t, "add", "members", []map[string]string{{"value": member.ID}})
	afterAdd, err := svc.PatchGroupMembers(ctx, tenant.ID, groupID, addPatch)
	if err != nil {
		t.Fatalf("PatchGroupMembers add: %v", err)
	}
	if len(afterAdd.Members) != 1 || afterAdd.Members[0].Value != member.ID {
		t.Fatalf("expected 1 member (%s) after add, got %+v", member.ID, afterAdd.Members)
	}

	removePatch := scimPatch(t, "remove", "members", []map[string]string{{"value": member.ID}})
	afterRemove, err := svc.PatchGroupMembers(ctx, tenant.ID, groupID, removePatch)
	if err != nil {
		t.Fatalf("PatchGroupMembers remove: %v", err)
	}
	if len(afterRemove.Members) != 0 {
		t.Fatalf("expected 0 members after remove, got %+v", afterRemove.Members)
	}
}

// TestSCIM_PatchGroupMembers_RejectsCrossTenantMember proves the fix an
// adversarial review found necessary: a tenant-A SCIM bearer token must not
// be able to add a tenant-B user as a member of a tenant-A group.
func TestSCIM_PatchGroupMembers_RejectsCrossTenantMember(t *testing.T) {
	pool := newTestPool(t)
	ctx := context.Background()

	tenantStore := store.NewTenantStore(pool)
	tenantA, err := tenantStore.Create(ctx, &model.CreateTenantRequest{Name: "SCIM Tenant A", Slug: "scim-a-" + uuid.NewString()})
	if err != nil {
		t.Fatalf("create tenant A: %v", err)
	}
	tenantB, err := tenantStore.Create(ctx, &model.CreateTenantRequest{Name: "SCIM Tenant B", Slug: "scim-b-" + uuid.NewString()})
	if err != nil {
		t.Fatalf("create tenant B: %v", err)
	}

	userStore := store.NewUserStore(pool)
	groupStore := store.NewGroupStore(pool)
	privKey, pubKeySet := testSigningKey(t)
	tokenSvc := service.NewTokenService(
		store.NewTokenStore(pool), userStore, store.NewRoleStore(pool), nil, nil, nil, store.NewSessionStore(pool),
		nil, privKey, pubKeySet, 15*time.Minute, 720*time.Hour, "test-audience", "test-issuer",
	)
	auditSvc := service.NewAuditService(store.NewAuditStore(pool), "test-audit-hmac-key")
	lifecycleSvc := service.NewMembershipLifecycleService(userStore, tokenSvc, auditSvc)
	svc := service.NewSCIMService(userStore, groupStore, lifecycleSvc)

	groupA, err := svc.CreateGroup(ctx, tenantA.ID, model.SCIMGroupResource{DisplayName: "Group-A-" + uuid.NewString()})
	if err != nil {
		t.Fatalf("create group A: %v", err)
	}
	groupAID, _ := uuid.Parse(groupA.ID)

	userB, err := svc.CreateUser(ctx, tenantB.ID, model.SCIMUserResource{UserName: "tenant-b-user-" + uuid.NewString() + "@example.com"})
	if err != nil {
		t.Fatalf("create tenant B user: %v", err)
	}

	patch := scimPatch(t, "add", "members", []map[string]string{{"value": userB.ID}})
	if _, err := svc.PatchGroupMembers(ctx, tenantA.ID, groupAID, patch); err == nil {
		t.Fatal("EXPECTED REJECTION: tenant A's SCIM token added tenant B's user to tenant A's group")
	}

	// Confirm no membership row was actually created.
	members, err := groupStore.ListMembers(ctx, groupAID)
	if err != nil {
		t.Fatalf("list members: %v", err)
	}
	if len(members) != 0 {
		t.Fatalf("cross-tenant member pollution: group A has %d members after a rejected add, want 0", len(members))
	}
}

func scimPatch(t *testing.T, op, path string, value interface{}) model.SCIMPatchOp {
	t.Helper()
	raw, err := json.Marshal(map[string]interface{}{"op": op, "path": path, "value": value})
	if err != nil {
		t.Fatalf("marshal patch op: %v", err)
	}
	var patch model.SCIMPatchOp
	full := `{"Operations":[` + string(raw) + `]}`
	if err := json.Unmarshal([]byte(full), &patch); err != nil {
		t.Fatalf("unmarshal patch: %v", err)
	}
	return patch
}
