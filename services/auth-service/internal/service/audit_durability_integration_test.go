//go:build integration

package service_test

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/service"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

func auditRows(t *testing.T, pool *pgxpool.Pool, resourceID string) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(),
		`SELECT count(*) FROM audit_logs WHERE resource_id = $1`, resourceID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func auditEntry(tag string) model.AuditEntry {
	return model.AuditEntry{TenantID: uuid.New(), Action: "durability.test", ResourceType: "test", ResourceID: tag}
}

// Entries buffered just before shutdown must be persisted. main never
// called Stop, and Stop only signalled, so each restart lost up to 5s.
func TestAudit_ShutdownPersistsBufferedEntries(t *testing.T) {
	pool := newTestPool(t)
	svc := service.NewAuditService(store.NewAuditStore(pool), "test-hmac-key-not-for-prod")
	tag := "shutdown-" + uuid.NewString()
	for i := 0; i < 3; i++ {
		svc.Log(context.Background(), auditEntry(tag))
	}
	// SHARE blocks inserts but not reads: the final flush has to wait ~1s,
	// so only a Shutdown that really waits for it can see the rows.
	locker, err := pool.Begin(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := locker.Exec(context.Background(), `LOCK TABLE audit_logs IN SHARE MODE`); err != nil {
		t.Fatal(err)
	}
	go func() {
		time.Sleep(time.Second)
		locker.Rollback(context.Background())
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := svc.Shutdown(ctx); err != nil {
		t.Fatal(err)
	}
	if n := auditRows(t, pool, tag); n != 3 {
		t.Fatalf("Shutdown returned with %d of 3 buffered entries persisted", n)
	}
}

// A transient database failure must not lose async entries (they are
// retried), and a LogSync entry whose caller was told "failed" must never
// be written later.
func TestAudit_TransientFailureRetriesAsyncButWithdrawsFailedSync(t *testing.T) {
	pool := newTestPool(t)
	svc := service.NewAuditService(store.NewAuditStore(pool), "test-hmac-key-not-for-prod")
	defer svc.Stop()
	ctx := context.Background()
	asyncTag, syncFailTag, syncOKTag := "async-"+uuid.NewString(), "syncfail-"+uuid.NewString(), "syncok-"+uuid.NewString()

	// Hold an exclusive lock so the flush hits its 10s lock_timeout.
	locker, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := locker.Exec(ctx, `LOCK TABLE audit_logs IN ACCESS EXCLUSIVE MODE`); err != nil {
		t.Fatal(err)
	}

	svc.Log(ctx, auditEntry(asyncTag))
	if _, err := svc.LogSync(ctx, auditEntry(syncFailTag)); err == nil {
		t.Fatal("LogSync reported success while the table was locked")
	}
	locker.Rollback(ctx)

	if _, err := svc.LogSync(ctx, auditEntry(syncOKTag)); err != nil {
		t.Fatalf("LogSync after recovery: %v", err)
	}
	if n := auditRows(t, pool, asyncTag); n != 1 {
		t.Errorf("async entry from the failed batch: %d rows, want 1 (retried, not lost)", n)
	}
	if n := auditRows(t, pool, syncFailTag); n != 0 {
		t.Errorf("sync entry whose caller was told it failed: %d rows, want 0", n)
	}
	if n := auditRows(t, pool, syncOKTag); n != 1 {
		t.Errorf("sync entry after recovery: %d rows, want 1", n)
	}
}

// Concurrent LogSync calls steal each other's entries into their flushes.
// Every call that reports success must already be committed.
func TestAudit_ConcurrentLogSyncNeverReportsUncommitted(t *testing.T) {
	pool := newTestPool(t)
	svc := service.NewAuditService(store.NewAuditStore(pool), "test-hmac-key-not-for-prod")
	defer svc.Stop()

	// Checked the instant each call returns: "committed eventually" is not
	// the contract, "committed before returning" is.
	const n, rounds = 60, 5
	var mu sync.Mutex
	var failures []string
	for round := 0; round < rounds; round++ {
		tag := "concurrent-" + uuid.NewString()
		var wg sync.WaitGroup
		start := make(chan struct{})
		for i := 0; i < n; i++ {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				<-start
				id, err := svc.LogSyncReturningID(context.Background(), auditEntry(tag))
				var found bool
				if err == nil {
					qerr := pool.QueryRow(context.Background(),
						`SELECT EXISTS (SELECT 1 FROM audit_logs WHERE id = $1)`, id).Scan(&found)
					if qerr != nil {
						err = qerr
					}
				}
				if err != nil || !found {
					mu.Lock()
					failures = append(failures, fmt.Sprintf("call %d: err=%v committed=%v", i, err, found))
					mu.Unlock()
				}
			}(i)
		}
		close(start)
		wg.Wait()
	}
	if len(failures) > 0 {
		t.Fatalf("%d of %d calls failed or returned before commit, e.g. %s", len(failures), n*rounds, failures[0])
	}
}

// During a database outage the buffer stays over its limit, so every Log
// call used to spawn a flush goroutine that queued behind the serialized
// flush -- unbounded goroutine growth exactly when the system is degraded.
// Afterwards every entry must still land and the chain must verify.
func TestAudit_OutageDoesNotPileUpGoroutinesAndChainStaysValid(t *testing.T) {
	pool := newTestPool(t)
	svc := service.NewAuditService(store.NewAuditStore(pool), "test-hmac-key-not-for-prod")
	ctx := context.Background()
	tag := "outage-" + uuid.NewString()
	from := time.Now().Add(-time.Second)

	locker, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := locker.Exec(ctx, `LOCK TABLE audit_logs IN SHARE MODE`); err != nil {
		t.Fatal(err)
	}
	before := runtime.NumGoroutine()
	const n = 500
	for i := 0; i < n; i++ {
		svc.Log(ctx, auditEntry(tag))
	}
	time.Sleep(200 * time.Millisecond)
	grew := runtime.NumGoroutine() - before
	locker.Rollback(ctx)

	if grew > 20 {
		t.Errorf("%d goroutines piled up for %d buffered entries during the outage", grew, n)
	}
	sctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	if err := svc.Shutdown(sctx); err != nil {
		t.Fatal(err)
	}
	if got := auditRows(t, pool, tag); got != n {
		t.Fatalf("%d of %d entries persisted after the outage", got, n)
	}
	verifier := service.NewAuditService(store.NewAuditStore(pool), "test-hmac-key-not-for-prod")
	defer verifier.Stop()
	if ok, err := verifier.VerifyChain(ctx, from, time.Now().Add(time.Second)); err != nil || !ok {
		t.Fatalf("hash chain after retried batches: ok=%v err=%v", ok, err)
	}
}
