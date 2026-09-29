//go:build integration

// RLS design phase 3b: the audit flush writes every tenant's pending rows in
// one chained batch, so it must be platform-scoped whoever triggers it.
// LogSync flushes on its caller's context; before the fix a tenant-scoped
// caller failed audit_logs' WITH CHECK on the first other-tenant row (and an
// unscoped one on every row), rolling the whole batch back. Runs as auth_app
// on a production-configured pool.
//
// Run with:
//
//	TEST_DATABASE_URL=... TEST_REDIS_ADDR=... go test -tags=integration ./internal/service/... -run TestAuditFlushScope -v
package service_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/service"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

func TestAuditFlushScope_LogSyncFromAnyScopeChainsEveryTenant(t *testing.T) {
	ctx := context.Background()
	owner := newTestPool(t)
	app := authAppScopedPool(t)

	tenants := make([]uuid.UUID, 3)
	for i := range tenants {
		tenants[i] = uuid.New()
		if _, err := owner.Exec(ctx, `INSERT INTO tenants (id, name, slug) VALUES ($1, $2, $2)`,
			tenants[i], "audit-scope-"+tenants[i].String()[:8]); err != nil {
			t.Fatalf("seed tenant: %v", err)
		}
	}
	a, b, c := tenants[0], tenants[1], tenants[2]

	svc := service.NewAuditService(store.NewAuditStore(app), "test-hmac-key-not-for-prod")
	t.Cleanup(svc.Stop)

	entry := func(tenant uuid.UUID, action string) model.AuditEntry {
		return model.AuditEntry{TenantID: tenant, Action: action, ResourceType: "test", ResourceID: uuid.NewString()}
	}

	// 1. A tenant-scoped caller's LogSync flushes a buffer that also holds
	//    tenant B's pending row.
	svc.Log(ctx, entry(b, "audit-scope.buffered-b"))
	if _, err := svc.LogSync(store.WithTenant(ctx, a), entry(a, "audit-scope.sync-a")); err != nil {
		t.Fatalf("LogSync from tenant A's scope with tenant B pending: %v", err)
	}
	// 2. An unscoped caller (as ImpersonationAudit's is) likewise.
	svc.Log(ctx, entry(c, "audit-scope.buffered-c"))
	if _, err := svc.LogSync(ctx, entry(b, "audit-scope.sync-unscoped")); err != nil {
		t.Fatalf("LogSync from an unscoped context: %v", err)
	}

	var n int
	if err := owner.QueryRow(ctx, `SELECT count(*) FROM audit_logs WHERE tenant_id = ANY($1) AND action LIKE 'audit-scope.%'`,
		tenants).Scan(&n); err != nil {
		t.Fatalf("count rows: %v", err)
	}
	if n != 4 {
		t.Fatalf("%d of 4 audit rows persisted; every tenant's pending row must be chained", n)
	}
}
