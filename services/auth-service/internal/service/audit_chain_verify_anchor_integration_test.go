//go:build integration

package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/model"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/service"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/store"
)

// Reproduces, against a real Postgres, the false-positive "hash chain
// broken" defect found live 2026-09-01 (auth-service's audit-chain-verify
// CronJob reporting "0 of 346 entries reachable" against a fully intact
// chain, with 2 replicas running).
//
// VerifyChain used to anchor its window via AuditStore.GetLatestHashBefore,
// which ordered audit_logs by created_at -- the exact heuristic
// TestAuditChain_ConcurrentWriters_NoFork's own defect (2026-07-18) already
// proved unreliable for finding the chain TAIL under concurrent writers,
// and migration 016 eliminated from the write path for that reason. It was
// never eliminated from the verify path.
//
// AuditService.enqueue stamps created_at at buffer-ENQUEUE time; a write's
// actual position in the chain is decided later, at flush time
// (AuditStore.WithChainLock). Two entries can therefore flush -- and so
// chain -- in the opposite order their created_at values suggest: replica B
// enqueues later but its flush wins the chain lock first; replica A
// enqueues earlier but flushes second, chaining onto B's hash despite an
// EARLIER created_at. This test constructs that exact inversion directly
// (real LogSync calls through the real chain-lock/hash/serialize path,
// explicit CreatedAt values, no goroutine timing to flake on) and asserts
// VerifyChain still recognizes the window as intact.
func TestAuditChain_VerifyChain_SurvivesOutOfOrderFlush(t *testing.T) {
	pool := newTestPool(t)
	auditStore := store.NewAuditStore(pool)

	// LogSync flushes synchronously and returns only once its entry is
	// durably chained, so calling writerB then writerA sequentially (no
	// goroutines) already guarantees writerB's chain lock acquisition -- and
	// so its chain position -- happens first, deterministically.
	writerB := service.NewAuditService(auditStore, "test-hmac-key-not-for-prod")
	writerA := service.NewAuditService(auditStore, "test-hmac-key-not-for-prod")
	defer writerB.Stop()
	defer writerA.Stop()

	tenantID := uuid.New()
	resourceID := "verify-chain-anchor-test:" + uuid.New().String()

	base := time.Now()
	laterCreatedAt := base.Add(10 * time.Millisecond) // chained FIRST
	earlierCreatedAt := base                          // chained SECOND, despite the earlier timestamp

	// Chained first: PrevHash = whatever the live chain tail already was.
	if _, err := writerB.LogSync(context.Background(), model.AuditEntry{
		TenantID: tenantID, Action: "verify.chain.anchor.test", ResourceType: "test",
		ResourceID: resourceID, CreatedAt: laterCreatedAt,
	}); err != nil {
		t.Fatalf("writerB.LogSync: %v", err)
	}

	// Chained second: PrevHash = writerB's entry's CurrentHash. CreatedAt is
	// earlier than writerB's despite being written later in true chain
	// order -- the exact inversion a buffered multi-replica writer produces.
	if _, err := writerA.LogSync(context.Background(), model.AuditEntry{
		TenantID: tenantID, Action: "verify.chain.anchor.test", ResourceType: "test",
		ResourceID: resourceID, CreatedAt: earlierCreatedAt,
	}); err != nil {
		t.Fatalf("writerA.LogSync: %v", err)
	}

	// The window boundary sits strictly between the two created_at values,
	// so it contains ONLY writerB's entry (the one chained first) --
	// writerA's earlier-timestamped-but-later-chained entry falls just
	// outside it. Under the pre-fix, created_at-based anchor lookup, this
	// is exactly the shape that misidentified writerA's entry as the
	// anchor, when the true anchor (writerB's own PrevHash) lies further
	// back and predates writerA's created_at too.
	from := base.Add(5 * time.Millisecond)
	to := base.Add(20 * time.Millisecond)

	verifier := service.NewAuditService(auditStore, "test-hmac-key-not-for-prod")
	defer verifier.Stop()
	ok, err := verifier.VerifyChain(context.Background(), from, to)
	if err != nil {
		t.Fatalf("VerifyChain incorrectly reported the window as broken: %v", err)
	}
	if !ok {
		t.Fatal("VerifyChain must recognize a window as intact even when its sole entry's true predecessor was written before an unrelated, later-chained entry with an earlier created_at")
	}
}
