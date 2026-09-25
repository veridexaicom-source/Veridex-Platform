package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/model"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/store"
)

type TenantService struct {
	store        *store.TenantStore
	userStore    *store.UserStore
	sessionStore *store.SessionStore
	tokenStore   *store.TokenStore
	roleStore    *store.RoleStore
}

func NewTenantService(
	store *store.TenantStore,
	userStore *store.UserStore,
	sessionStore *store.SessionStore,
	tokenStore *store.TokenStore,
	roleStore *store.RoleStore,
) *TenantService {
	return &TenantService{
		store:        store,
		userStore:    userStore,
		sessionStore: sessionStore,
		tokenStore:   tokenStore,
		roleStore:    roleStore,
	}
}

// Create provisions a tenant along with the baseline roles its members need.
//
// The role creation is not incidental. Roles are tenant-scoped, and the
// 'user' role -- the only name token_service maps to 'user:*', which is what
// file-manager requires to write at the workspace root -- was seeded nowhere.
// A tenant created without it produces members who cannot create a folder or
// upload at the root, which is the defect V030 had to backfill. Creating it
// here is what stops the next tenant needing the same backfill.
//
// A failure to create the role fails provisioning. A tenant whose members
// cannot use the product is not successfully provisioned, and reporting it as
// such is how the original gap stayed invisible.
func (s *TenantService) Create(ctx context.Context, req *model.CreateTenantRequest) (*model.Tenant, error) {
	tenant, err := s.store.Create(ctx, req)
	if err != nil {
		return nil, err
	}

	// Skip if it already exists rather than letting a duplicate-key error fail
	// provisioning: V030 seeds this role for every tenant that existed when it
	// ran, and re-provisioning against an id that has been seen before should
	// not be fatal for a role that is already correct.
	if existing, err := s.roleStore.GetByName(ctx, tenant.ID, DefaultRoleName); err != nil || existing == nil {
		if _, err := s.roleStore.Create(ctx, tenant.ID, &model.CreateRoleRequest{
			Name:        DefaultRoleName,
			Description: "Baseline access for a tenant member",
		}); err != nil {
			return nil, fmt.Errorf("create %q role for tenant %s: %w", DefaultRoleName, tenant.ID, err)
		}
	}

	return tenant, nil
}

func (s *TenantService) Get(ctx context.Context, id uuid.UUID) (*model.Tenant, error) {
	return s.store.Get(ctx, id)
}

func (s *TenantService) List(ctx context.Context, status string) ([]model.Tenant, error) {
	return s.store.List(ctx, status)
}

func (s *TenantService) Update(ctx context.Context, id uuid.UUID, req *model.UpdateTenantRequest) (*model.Tenant, error) {
	return s.store.Update(ctx, id, req)
}

func (s *TenantService) Suspend(ctx context.Context, id uuid.UUID) error {
	suspended := "suspended"
	_, err := s.store.Update(ctx, id, &model.UpdateTenantRequest{Status: &suspended})
	if err != nil {
		return fmt.Errorf("suspend tenant: %w", err)
	}
	return nil
}

func (s *TenantService) Terminate(ctx context.Context, id uuid.UUID) error {
	if err := s.store.SoftDelete(ctx, id); err != nil {
		return fmt.Errorf("soft delete tenant: %w", err)
	}

	return nil
}
