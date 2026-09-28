package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"

	"github.com/google/uuid"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/auth"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

// SCIMService implements D165 (SCIM 2.0 provisioning) and D166 (directory/
// group sync). SCIM resource IDs are this platform's own user/group UUIDs
// directly -- no separate external-ID mapping table, since the existing
// users/groups tables are already the single source of truth Process #118
// established.
type SCIMService struct {
	userStore  *store.UserStore
	groupStore *store.GroupStore
	// lifecycle is Phase 16.5's single membership-termination funnel. Both
	// SCIM deactivation paths below route through it rather than calling
	// userStore.Update directly, so termination -- unlike an ordinary SCIM
	// profile PATCH -- always revokes the user's existing credentials.
	lifecycle *MembershipLifecycleService
}

func NewSCIMService(userStore *store.UserStore, groupStore *store.GroupStore, lifecycle *MembershipLifecycleService) *SCIMService {
	return &SCIMService{userStore: userStore, groupStore: groupStore, lifecycle: lifecycle}
}

func userToSCIM(u *model.User) model.SCIMUserResource {
	return model.SCIMUserResource{
		Schemas:  []string{model.SCIMUserSchema},
		ID:       u.ID.String(),
		UserName: u.Email,
		Name:     model.SCIMName{Formatted: u.DisplayName},
		Active:   u.Status == "active",
		Emails: []struct {
			Value   string `json:"value"`
			Primary bool   `json:"primary,omitempty"`
		}{{Value: u.Email, Primary: true}},
	}
}

func groupToSCIM(g *model.Group, members []model.User) model.SCIMGroupResource {
	refs := make([]model.SCIMGroupMemberRef, len(members))
	for i, m := range members {
		refs[i] = model.SCIMGroupMemberRef{Value: m.ID.String()}
	}
	return model.SCIMGroupResource{
		Schemas:     []string{model.SCIMGroupSchema},
		ID:          g.ID.String(),
		DisplayName: g.Name,
		Members:     refs,
	}
}

// CreateUser is D165's POST /scim/v2/Users: JIT-provisions a real users row
// with an unusable random password hash, same pattern SSOService uses for
// federated-login JIT provisioning -- SCIM-provisioned users authenticate
// via their IdP, never via /v1/token/create.
func (s *SCIMService) CreateUser(ctx context.Context, tenantID uuid.UUID, scimUser model.SCIMUserResource) (model.SCIMUserResource, error) {
	if scimUser.UserName == "" {
		return model.SCIMUserResource{}, fmt.Errorf("userName is required")
	}

	if existing, err := s.userStore.GetByEmail(ctx, tenantID, scimUser.UserName); err == nil {
		return userToSCIM(existing), nil
	}

	randomPassword := make([]byte, 32)
	if _, err := rand.Read(randomPassword); err != nil {
		return model.SCIMUserResource{}, fmt.Errorf("generate placeholder credential: %w", err)
	}
	hash, err := auth.HashPassword(hex.EncodeToString(randomPassword))
	if err != nil {
		return model.SCIMUserResource{}, fmt.Errorf("hash placeholder credential: %w", err)
	}

	displayName := scimUser.Name.Formatted
	if displayName == "" {
		displayName = scimUser.UserName
	}

	user, err := s.userStore.Create(ctx, &model.CreateUserRequest{
		TenantID:    tenantID,
		Email:       scimUser.UserName,
		Password:    hash,
		DisplayName: displayName,
	})
	if err != nil {
		return model.SCIMUserResource{}, err
	}
	return userToSCIM(user), nil
}

func (s *SCIMService) GetUser(ctx context.Context, tenantID, id uuid.UUID) (model.SCIMUserResource, error) {
	user, err := s.userStore.Get(ctx, id)
	if err != nil {
		return model.SCIMUserResource{}, err
	}
	if user.TenantID != tenantID {
		return model.SCIMUserResource{}, fmt.Errorf("user not found")
	}
	return userToSCIM(user), nil
}

// DeactivateUser is D165's SCIM "deactivate" pattern (PATCH active=false or
// DELETE, both map here): SCIM never hard-deletes -- it deactivates, exactly
// matching this platform's own soft-delete-only policy for user records.
//
// Phase 16.5: routed through MembershipLifecycleService rather than calling
// userStore.Update directly. Before this change, SCIM deactivation wrote no
// audit row at all and revoked no credentials -- see
// docs/build/phases/evidence/phase-16-tranche-c/
// finding-deactivation-does-not-revoke-credentials.md.
func (s *SCIMService) DeactivateUser(ctx context.Context, tenantID, id uuid.UUID) error {
	user, err := s.userStore.Get(ctx, id)
	if err != nil {
		return err
	}
	if user.TenantID != tenantID {
		return fmt.Errorf("user not found")
	}
	// SCIM has no follow-up audit row of its own to carry the correlation
	// id onto, and no response field for it -- the SCIM wire contract is
	// fixed by RFC 7644. Discarded deliberately and visibly here rather than
	// silently: the id still ties the termination row to any reconciliation
	// that reads it.
	_, err = s.lifecycle.Deactivate(ctx, id, nil, SourceSCIMDelete)
	return err
}

// SetUserActive implements PATCH active=true/false explicitly (as distinct
// from DeactivateUser, which callers use for the DELETE-shaped path).
//
// Only the active=false branch is a TERMINATION and routes through
// MembershipLifecycleService (Phase 16.5). active=true is a reactivation, not
// one of the four termination paths this phase's design names, and is left
// on the direct Update path unchanged -- reactivating a user must not itself
// revoke anything.
func (s *SCIMService) SetUserActive(ctx context.Context, tenantID, id uuid.UUID, active bool) (model.SCIMUserResource, error) {
	user, err := s.userStore.Get(ctx, id)
	if err != nil {
		return model.SCIMUserResource{}, err
	}
	if user.TenantID != tenantID {
		return model.SCIMUserResource{}, fmt.Errorf("user not found")
	}

	if !active {
		// See DeactivateUser above on why the correlation id is discarded
		// on the SCIM paths specifically.
		if _, err := s.lifecycle.Deactivate(ctx, id, nil, SourceSCIMPatch); err != nil {
			return model.SCIMUserResource{}, err
		}
		updated, err := s.userStore.Get(ctx, id)
		if err != nil {
			return model.SCIMUserResource{}, err
		}
		return userToSCIM(updated), nil
	}

	status := "active"
	updated, err := s.userStore.Update(ctx, id, &model.UpdateUserRequest{Status: &status})
	if err != nil {
		return model.SCIMUserResource{}, err
	}
	return userToSCIM(updated), nil
}

func (s *SCIMService) CreateGroup(ctx context.Context, tenantID uuid.UUID, scimGroup model.SCIMGroupResource) (model.SCIMGroupResource, error) {
	if scimGroup.DisplayName == "" {
		return model.SCIMGroupResource{}, fmt.Errorf("displayName is required")
	}
	group, err := s.groupStore.Create(ctx, tenantID, &model.CreateGroupRequest{Name: scimGroup.DisplayName})
	if err != nil {
		return model.SCIMGroupResource{}, err
	}
	return groupToSCIM(group, nil), nil
}

func (s *SCIMService) GetGroup(ctx context.Context, tenantID, id uuid.UUID) (model.SCIMGroupResource, error) {
	group, err := s.groupStore.Get(ctx, id)
	if err != nil {
		return model.SCIMGroupResource{}, err
	}
	if group.TenantID != tenantID {
		return model.SCIMGroupResource{}, fmt.Errorf("group not found")
	}
	members, err := s.groupStore.ListMembers(ctx, id)
	if err != nil {
		return model.SCIMGroupResource{}, err
	}
	return groupToSCIM(group, members), nil
}

// PatchGroupMembers is D166's actual sync trigger: an IdP-driven SCIM
// PATCH /Groups/{id} with add/remove member operations is itself the
// directory/group sync mechanism (SCIM's push model), not a separate polling
// job -- it maps external group-membership deltas directly onto the
// existing group_members table (Process #118), per the brief's "no new
// group model" instruction.
func (s *SCIMService) PatchGroupMembers(ctx context.Context, tenantID, groupID uuid.UUID, patch model.SCIMPatchOp) (model.SCIMGroupResource, error) {
	group, err := s.groupStore.Get(ctx, groupID)
	if err != nil {
		return model.SCIMGroupResource{}, err
	}
	if group.TenantID != tenantID {
		return model.SCIMGroupResource{}, fmt.Errorf("group not found")
	}

	for _, op := range patch.Operations {
		if op.Path != "members" && op.Path != "Members" {
			continue
		}
		memberIDs, err := extractMemberIDs(op.Value)
		if err != nil {
			return model.SCIMGroupResource{}, err
		}
		// Every member UUID must belong to THIS tenant before it can be
		// added or removed -- groupStore.AddMember/RemoveMember have no
		// tenant check of their own, so without this a tenant-A SCIM
		// bearer token (documented as "scoped to exactly one tenant") could
		// otherwise add or remove a tenant-B user as a member of a
		// tenant-A group. Found via adversarial review, not hypothetical.
		for _, uid := range memberIDs {
			member, err := s.userStore.Get(ctx, uid)
			if err != nil {
				return model.SCIMGroupResource{}, fmt.Errorf("member %s not found", uid)
			}
			if member.TenantID != tenantID {
				return model.SCIMGroupResource{}, fmt.Errorf("member %s does not belong to this tenant", uid)
			}
		}

		switch op.Op {
		case "add":
			for _, uid := range memberIDs {
				if err := s.groupStore.AddMember(ctx, groupID, uid); err != nil {
					return model.SCIMGroupResource{}, err
				}
			}
		case "remove":
			for _, uid := range memberIDs {
				if err := s.groupStore.RemoveMember(ctx, groupID, uid); err != nil {
					return model.SCIMGroupResource{}, err
				}
			}
		default:
			return model.SCIMGroupResource{}, fmt.Errorf("unsupported patch op %q", op.Op)
		}
	}

	members, err := s.groupStore.ListMembers(ctx, groupID)
	if err != nil {
		return model.SCIMGroupResource{}, err
	}
	return groupToSCIM(group, members), nil
}

func extractMemberIDs(value interface{}) ([]uuid.UUID, error) {
	var raw []interface{}
	switch v := value.(type) {
	case []interface{}:
		raw = v
	case map[string]interface{}:
		raw = []interface{}{v}
	default:
		return nil, fmt.Errorf("unsupported members value shape")
	}

	ids := make([]uuid.UUID, 0, len(raw))
	for _, item := range raw {
		m, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		valStr, _ := m["value"].(string)
		id, err := uuid.Parse(valStr)
		if err != nil {
			return nil, fmt.Errorf("invalid member value %q: %w", valStr, err)
		}
		ids = append(ids, id)
	}
	return ids, nil
}
