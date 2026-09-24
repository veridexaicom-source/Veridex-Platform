package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/auth"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/model"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/store"
)

type UserService struct {
	store     *store.UserStore
	roleStore *store.RoleStore
	permStore *store.PermissionStore
}

func NewUserService(store *store.UserStore, roleStore *store.RoleStore, permStore *store.PermissionStore) *UserService {
	return &UserService{store: store, roleStore: roleStore, permStore: permStore}
}

func (s *UserService) Create(ctx context.Context, req *model.CreateUserRequest) (*model.User, error) {
	// auth.HashPassword, not bcrypt.DefaultCost (10): admin-created users
	// must get the same work factor as every other password in the system.
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	req.Password = hash
	user, err := s.store.Create(ctx, req)
	if err != nil {
		return nil, err
	}

	if err := s.assignDefaultRole(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

// DefaultRoleName is the role every new user receives.
//
// It is load-bearing rather than cosmetic: token_service derives a token's
// scopes from its role NAMES, mapping "user" to "user:*" and anything else it
// does not recognise to "<role>:read". The workspace root has no folder to
// evaluate an ACL against, so file-manager gates writes there on that scope
// alone -- meaning a user with no roles cannot create a folder or upload at
// the root at all, and one holding only, say, "tenant-admin" gets
// "tenant-admin:read" and is equally locked out.
const DefaultRoleName = "user"

// assignDefaultRole grants DefaultRoleName to a freshly created user.
//
// This was previously absent: Create discarded roleStore and permStore with
// blank assignments and returned a user holding no roles at all. The result
// reached production -- 7 of 20 active accounts had no roles, and every one of
// them got a 403 "workspace root write access denied" on their first attempt
// to create a folder or upload to the root.
//
// A failure here fails the whole call rather than being logged and swallowed.
// A user row without a role is not a partially-successful signup, it is an
// account that cannot use the product, and returning success for it is what
// let this go unnoticed. The user row is left behind on failure (there is no
// transaction spanning both stores); that is visible and recoverable by
// granting the role, whereas a silently role-less account is neither.
// It creates the role if the tenant does not have one yet.
//
// That fallback is not defensive padding. Roles are tenant-scoped, and
// TenantService.Create is only ONE of the ways a tenant comes into existence —
// SCIM provisioning, SSO auto-provisioning and the test fixtures all insert
// tenants directly. Requiring the role to pre-exist turns user creation in any
// such tenant into a hard failure, which is strictly worse than the role-less
// account this change set out to fix: nobody can sign up at all. A regression
// test caught exactly that (Phase13c invite, against a directly-inserted
// tenant) before this shipped.
//
// So V030 and TenantService.Create remain the primary, explicit path — this is
// what keeps the invariant true no matter which route created the tenant.
func (s *UserService) assignDefaultRole(ctx context.Context, user *model.User) error {
	role, err := s.roleStore.GetByName(ctx, user.TenantID, DefaultRoleName)
	if err != nil || role == nil {
		created, createErr := s.roleStore.Create(ctx, user.TenantID, &model.CreateRoleRequest{
			Name:        DefaultRoleName,
			Description: "Baseline access for a tenant member",
		})
		if createErr != nil {
			return fmt.Errorf("tenant %s has no %q role and it could not be created: %w",
				user.TenantID, DefaultRoleName, createErr)
		}
		role = created
	}
	if err := s.roleStore.AssignToUser(ctx, user.ID, role.ID); err != nil {
		return fmt.Errorf("assign %q role to %s: %w", DefaultRoleName, user.ID, err)
	}
	return nil
}

func (s *UserService) Get(ctx context.Context, id uuid.UUID) (*model.User, error) {
	return s.store.Get(ctx, id)
}

func (s *UserService) List(ctx context.Context, filter model.UserFilter) ([]model.User, *model.Pagination, error) {
	return s.store.List(ctx, filter)
}

func (s *UserService) Update(ctx context.Context, id uuid.UUID, req *model.UpdateUserRequest) (*model.User, error) {
	return s.store.Update(ctx, id, req)
}

// UpdateProfile is the self-service counterpart to Update. See
// model.UpdateProfileRequest for why the two are kept apart.
func (s *UserService) UpdateProfile(ctx context.Context, id uuid.UUID, req *model.UpdateProfileRequest) (*model.User, error) {
	return s.store.UpdateProfile(ctx, id, req)
}
