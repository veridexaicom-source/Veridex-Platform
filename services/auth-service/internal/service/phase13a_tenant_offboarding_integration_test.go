//go:build integration

// D169 (Phase 13a): proves the export and purge halves against real
// Postgres. The transition half is already covered by
// phase13a_tenant_state_integration_test.go (same TenantStateService); the
// Temporal workflow orchestration itself is not re-tested here (it's a thin
// sequencing of these same calls plus a durable Sleep -- see
// temporal-workers/internal/workflows/tenant_offboarding.go).
package service_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/model"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/service"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/store"
)

func TestD169_TenantOffboarding_ExportAndPurge(t *testing.T) {
	pool := newTestPool(t)
	ctx := context.Background()

	tenantStore := store.NewTenantStore(pool)
	tenant, err := tenantStore.Create(ctx, &model.CreateTenantRequest{Name: "D169 Offboard Test", Slug: "d169-offboard-" + uuid.NewString()})
	if err != nil {
		t.Fatalf("create tenant: %v", err)
	}

	userStore := store.NewUserStore(pool)
	var seededEmails []string
	for i := 0; i < 3; i++ {
		email := "d169-member-" + uuid.NewString() + "@example.com"
		if _, err := userStore.Create(ctx, &model.CreateUserRequest{
			TenantID: tenant.ID, Email: email, Password: "x", DisplayName: "D169 Member",
		}); err != nil {
			t.Fatalf("seed member %d: %v", i, err)
		}
		seededEmails = append(seededEmails, email)
	}

	sessionStore := store.NewSessionStore(pool)
	auditStore := store.NewAuditStore(pool)
	apiKeyStore := store.NewAPIKeyStore(pool)
	dsarSvc := service.NewDSARService(userStore, sessionStore, auditStore, apiKeyStore)
	offboardingSvc := service.NewTenantOffboardingService(userStore, dsarSvc)

	// Export must see all 3 seeded members and produce a non-empty checksum.
	checksum, count, err := offboardingSvc.ExportTenantData(ctx, tenant.ID)
	if err != nil {
		t.Fatalf("ExportTenantData: %v", err)
	}
	if count != 3 {
		t.Fatalf("export member_count = %d, want 3", count)
	}
	if checksum == "" || len(checksum) != 64 {
		t.Fatalf("export checksum = %q, want a 64-char hex SHA-256", checksum)
	}

	// Purge must anonymize all 3 -- none of the original emails should
	// remain resolvable via GetByEmail afterward.
	purgedCount, err := offboardingSvc.PurgeTenantUsers(ctx, tenant.ID)
	if err != nil {
		t.Fatalf("PurgeTenantUsers: %v", err)
	}
	if purgedCount != 3 {
		t.Fatalf("purged_count = %d, want 3", purgedCount)
	}
	for _, email := range seededEmails {
		if _, err := userStore.GetByEmail(ctx, tenant.ID, email); err == nil {
			t.Fatalf("original email %q still resolves after purge (anonymization did not take effect)", email)
		}
	}
}
