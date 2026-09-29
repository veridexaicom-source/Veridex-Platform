package service

import (
	"context"
	"sync"
	"testing"

	"github.com/google/uuid"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

// Regression test for the 2026-07-17 live incident (concurrent Log() calls
// interleaved two entries onto the same predecessor via a split
// read-prevHash/write-prevHash critical section) — that specific bug is now
// structurally impossible rather than merely guarded: as of 2026-07-19,
// hash-chaining was moved out of Log() entirely and happens only inside
// flush(), serialized cluster-wide by a Postgres advisory lock (see
// AuditStore.WithChainLock and TestAuditChain_ConcurrentWriters_NoFork in
// audit_chain_concurrency_integration_test.go, which proves the actual
// no-fork property against a real database with real concurrent writers).
//
// What's left to guard at this unit level, without a live Postgres, is
// simpler but still worth a regression test: enqueue() appends to s.buffer
// under s.mu, and a capacity/reslicing mistake there could silently drop or
// alias concurrently-enqueued entries. White-box (package service, not
// service_test) so it can inspect the unexported buffer field directly --
// bufferLimit is 100 and the flush ticker is 5s, and this test completes
// well within that window, so the store (passed as nil) is never touched.
func TestAuditService_Log_ConcurrentCallsBufferAllEntries(t *testing.T) {
	// Constructed directly rather than via NewAuditService: this test only
	// exercises enqueue()'s locking (via Log()), never flush(), so it has no
	// need for NewAuditService's background flush-loop goroutine. That
	// goroutine's shutdown path (startFlushLoop's flushCtx.Done() case)
	// always performs one final synchronous flush() before exiting, which
	// panics against this test's deliberately nil-backed AuditStore whether
	// the goroutine is left running (a leaked ticker eventually fires) or
	// explicitly stopped (Stop()'s own final flush fires immediately instead
	// -- tried that first, same crash, just deterministic rather than
	// probabilistic). Bypassing NewAuditService avoids spawning that
	// goroutine at all, so there is nothing to leak or crash.
	// Since migration 037, Log writes to audit_intake first and holds an
	// entry in this buffer only when that write fails -- as it always does
	// here, with no pool -- so this still exercises the buffer's locking.
	svc := &AuditService{
		store:       store.NewAuditStore(nil),
		hmacKey:     []byte("test-hmac-key-not-for-prod"),
		buffer:      make([]*model.AuditEntry, 0, 100),
		bufferLimit: 100,
	}

	const n = 50 // stays under bufferLimit (100) so flush is never triggered
	var wg sync.WaitGroup
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func() {
			defer wg.Done()
			svc.Log(context.Background(), model.AuditEntry{
				TenantID: uuid.New(),
				Action:   "forward_auth",
			})
		}()
	}
	wg.Wait()

	svc.mu.Lock()
	entries := append([]*model.AuditEntry(nil), svc.buffer...)
	svc.mu.Unlock()

	if len(entries) != n {
		t.Fatalf("expected %d buffered entries, got %d", n, len(entries))
	}

	seenID := make(map[uuid.UUID]bool, n)
	for _, e := range entries {
		if e == nil {
			t.Fatal("buffer contains a nil entry")
		}
		if seenID[e.ID] {
			t.Errorf("duplicate/aliased entry ID %s in buffer — concurrent enqueue lost or overwrote an entry", e.ID)
		}
		seenID[e.ID] = true
		// enqueue() must not compute the hash chain -- that's flush()'s job
		// under the DB lock. A non-empty CurrentHash here would mean
		// per-process chaining crept back in.
		if e.CurrentHash != "" {
			t.Errorf("entry %s has a CurrentHash before flush — hash-chaining leaked back into enqueue()", e.ID)
		}
	}
}
