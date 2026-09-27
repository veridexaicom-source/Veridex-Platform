//go:build integration

package service_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/service"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

// Reproduces, against a real Postgres, the exact multi-replica defect found
// live 2026-07-18: with >1 auth-service pod, each process used to load the
// chain tail once into its own memory (AuditService.prevHash) and chain
// onward independently, so two pods writing "concurrently" interleaved two
// divergent chains into one table. VerifyChain correctly flagged that as
// tampering even though nothing was tampered with.
//
// The fix (2026-07-19) moves the tail-read + hash-chain + insert entirely
// inside one DB transaction serialized by a Postgres advisory lock
// (AuditStore.WithChainLock) so it no longer matters how many
// *AuditService instances are writing. This test proves that directly:
// numWriters independent *AuditService instances (standing in for
// independent pods -- each has its own buffer/mutex, nothing shared in
// process memory) call LogSync concurrently. If the fork bug were still
// present, at least two rows would end up sharing the same prev_hash. If
// the fix holds, prev_hash values are all unique and VerifyChain passes.
func TestAuditChain_ConcurrentWriters_NoFork(t *testing.T) {
	pool := newTestPool(t)
	auditStore := store.NewAuditStore(pool)

	const numWriters = 8
	const writesPerWriter = 15
	const totalWrites = numWriters * writesPerWriter

	tenantID := uuid.New()
	resourceID := "concurrency-fork-test:" + uuid.New().String()
	from := time.Now().Add(-1 * time.Second)

	// Shared with every other integration test in this package: VerifyChain
	// checks the whole audit_logs table, unscoped by tenant, so any two
	// tests whose ~1s windows overlap and use different HMAC keys will see
	// each other's genuinely-valid entries as HMAC mismatches (confirmed
	// live 2026-07-19 the first time this test ran alongside Phase3B's).
	writers := make([]*service.AuditService, numWriters)
	for i := range writers {
		writers[i] = service.NewAuditService(auditStore, "test-hmac-key-not-for-prod")
	}
	defer func() {
		for _, w := range writers {
			w.Stop()
		}
	}()

	var wg sync.WaitGroup
	errCh := make(chan error, totalWrites)
	wg.Add(numWriters)
	for i := 0; i < numWriters; i++ {
		go func(w *service.AuditService, writerIdx int) {
			defer wg.Done()
			for j := 0; j < writesPerWriter; j++ {
				_, err := w.LogSync(context.Background(), model.AuditEntry{
					TenantID:     tenantID,
					Action:       "concurrency.fork.test",
					ResourceType: "test",
					ResourceID:   resourceID,
					Metadata:     map[string]interface{}{"writer": writerIdx, "seq": j},
				})
				if err != nil {
					errCh <- err
				}
			}
		}(writers[i], i)
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatalf("LogSync failed under concurrent writers: %v", err)
	}

	var n int
	if err := pool.QueryRow(context.Background(),
		`SELECT count(*) FROM audit_logs WHERE tenant_id = $1 AND resource_id = $2`,
		tenantID, resourceID).Scan(&n); err != nil {
		t.Fatalf("count audit_logs: %v", err)
	}
	if n != totalWrites {
		t.Fatalf("expected %d durably persisted rows, found %d", totalWrites, n)
	}

	// Direct fork check: every entry's prev_hash must be unique. A forked
	// chain looks exactly like two (or more) rows sharing one prev_hash --
	// two writers each read the same tail and both chained onto it.
	rows, err := pool.Query(context.Background(),
		`SELECT prev_hash FROM audit_logs WHERE tenant_id = $1 AND resource_id = $2`,
		tenantID, resourceID)
	if err != nil {
		t.Fatalf("query prev_hash values: %v", err)
	}
	prevHashCount := make(map[string]int, totalWrites)
	for rows.Next() {
		var prevHash string
		if err := rows.Scan(&prevHash); err != nil {
			rows.Close()
			t.Fatalf("scan prev_hash: %v", err)
		}
		prevHashCount[prevHash]++
	}
	rows.Close()
	for prevHash, count := range prevHashCount {
		if count != 1 {
			t.Errorf("prev_hash %q is shared by %d entries — the chain forked under concurrent writers", prevHash, count)
		}
	}

	// VerifyChain is the exit-gate-facing continuity check; it must also
	// see an unbroken chain across the whole window every writer wrote into.
	verifier := service.NewAuditService(auditStore, "test-hmac-key-not-for-prod")
	defer verifier.Stop()
	ok, err := verifier.VerifyChain(context.Background(), from, time.Now().Add(1*time.Second))
	if err != nil {
		t.Fatalf("VerifyChain: %v", err)
	}
	if !ok {
		t.Fatal("hash chain must verify intact after concurrent multi-writer LogSync calls")
	}
}
