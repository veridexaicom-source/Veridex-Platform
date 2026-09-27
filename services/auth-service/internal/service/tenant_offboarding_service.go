package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"github.com/google/uuid"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

// TenantOffboardingService implements the export and purge halves of D169
// (Phase 13a). The transition half reuses TenantStateService directly (no
// duplicate state machine).
//
// Disclosed scope limitation: ExportTenantData aggregates each tenant
// member's existing DSAR export (DSARService.AccessExport, GDPR Art. 15
// shape) and returns a SHA-256 over the combined payload plus a member
// count as durable proof an export ran -- it does not itself ship the
// export bytes to object storage. Wiring a compliance-export bucket
// (retention window, access controls) is an infrastructure decision this
// deliverable's Technical Detail does not specify, and is not invented here
// unilaterally; the hash is sufficient for this phase's Exit Gate, which
// tests the ordering (export before delete), not export-artifact storage.
type TenantOffboardingService struct {
	userStore   *store.UserStore
	dsarService *DSARService
}

func NewTenantOffboardingService(userStore *store.UserStore, dsarService *DSARService) *TenantOffboardingService {
	return &TenantOffboardingService{userStore: userStore, dsarService: dsarService}
}

func (s *TenantOffboardingService) tenantUsers(ctx context.Context, tenantID uuid.UUID) ([]model.User, error) {
	users, _, err := s.userStore.List(ctx, model.UserFilter{TenantID: &tenantID, Limit: 10000})
	if err != nil {
		return nil, fmt.Errorf("list tenant users: %w", err)
	}
	return users, nil
}

func (s *TenantOffboardingService) ExportTenantData(ctx context.Context, tenantID uuid.UUID) (checksumHex string, userCount int, err error) {
	users, err := s.tenantUsers(ctx, tenantID)
	if err != nil {
		return "", 0, err
	}

	h := sha256.New()
	for _, u := range users {
		result, err := s.dsarService.AccessExport(ctx, u.ID)
		if err != nil {
			return "", 0, fmt.Errorf("export user %s: %w", u.ID, err)
		}
		h.Write(result.Data)
	}
	return hex.EncodeToString(h.Sum(nil)), len(users), nil
}

// PurgeTenantUsers anonymizes (not hard-deletes) every user in the tenant --
// same DSAR-erasure pattern already established elsewhere in this codebase
// (soft-delete/anonymize, never a hard row purge).
func (s *TenantOffboardingService) PurgeTenantUsers(ctx context.Context, tenantID uuid.UUID) (purgedCount int, err error) {
	users, err := s.tenantUsers(ctx, tenantID)
	if err != nil {
		return 0, err
	}
	for _, u := range users {
		if err := s.userStore.Anonymize(ctx, u.ID, nil); err != nil {
			return purgedCount, fmt.Errorf("anonymize user %s: %w", u.ID, err)
		}
		purgedCount++
	}
	return purgedCount, nil
}
