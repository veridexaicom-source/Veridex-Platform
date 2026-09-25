//go:build integration

// Regression cover for a defect that reached production: UserService.Create
// discarded its roleStore and permStore with blank assignments and returned a
// user holding no roles at all.
//
// That is not a cosmetic gap. token_service derives a token's scopes from its
// role NAMES ("user" -> "user:*"), and file-manager gates writes at the
// workspace root on that scope alone -- the root has no folder to evaluate an
// ACL against, so there is no fallback. A role-less account therefore got a
// 403 "workspace root write access denied" on its first attempt to create a
// folder or upload to the root. Observed live 2026-09-04: 7 of 20 active
// accounts had no roles, including real (non-test) users.
//
// The assertions below deliberately go past "a row exists in user_roles" and
// check the property production actually depended on: that the role granted is
// one token_service maps to "user:*". Asserting only that *some* role was
// attached would still pass if the default were changed to, say,
// "tenant-admin", which maps to "tenant-admin:read" and leaves the user just
// as locked out as having none.
package service_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/model"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/service"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/store"
)

func TestUserCreate_GrantsDefaultRoleUsableAtWorkspaceRoot(t *testing.T) {
	pool := newTestPool(t)
	ctx := context.Background()

	roleStore := store.NewRoleStore(pool)
	userSvc := service.NewUserService(store.NewUserStore(pool), roleStore, store.NewPermissionStore(pool))

	email := "default-role-" + uuid.NewString() + "@example.test"
	user, err := userSvc.Create(ctx, &model.CreateUserRequest{
		Email:    email,
		Password: "correct-horse-battery-staple",
		TenantID: systemTenantID,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	roles, err := roleStore.GetByUser(ctx, user.ID)
	if err != nil {
		t.Fatalf("GetByUser: %v", err)
	}
	if len(roles) == 0 {
		t.Fatal("a newly created user has no roles -- they cannot write at the workspace root, which is the defect this test exists for")
	}

	// The specific name matters, not merely that a role is present: it is the
	// name token_service switches on to emit "user:*".
	var names []string
	granted := false
	for _, r := range roles {
		names = append(names, r.Name)
		if r.Name == service.DefaultRoleName {
			granted = true
		}
	}
	if !granted {
		t.Fatalf("roles = %v, want one named %q -- any other name maps to \"<role>:read\", which does not satisfy the workspace-root scope check",
			names, service.DefaultRoleName)
	}
}

// The mapping the test above relies on, pinned here so that changing
// DefaultRoleName without changing token_service's switch fails loudly rather
// than silently reintroducing the 403.
func TestDefaultRoleName_IsTheOneScopedToUserWildcard(t *testing.T) {
	if service.DefaultRoleName != "user" {
		t.Fatalf("DefaultRoleName = %q; token_service only maps \"user\" to \"user:*\", so any other value leaves new accounts unable to write at the workspace root",
			service.DefaultRoleName)
	}
}
