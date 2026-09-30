//go:build integration

// Durable audit capture (migration 037). Runs as auth_app on a
// production-configured pool unless noted.
//
// Run with:
//
//	TEST_DATABASE_URL=... TEST_APP_DATABASE_URL=... TEST_REDIS_ADDR=... go test -tags=integration ./internal/service/... -run TestAuditIntake -v
package service_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/service"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

func intakeAndLogRows(t *testing.T, owner *pgxpool.Pool, tag string) (intake, logged int) {
	t.Helper()
	ctx := context.Background()
	if err := owner.QueryRow(ctx, `SELECT count(*) FROM audit_intake WHERE resource_id = $1`, tag).Scan(&intake); err != nil {
		t.Fatal(err)
	}
	if err := owner.QueryRow(ctx, `SELECT count(*) FROM audit_logs WHERE resource_id = $1`, tag).Scan(&logged); err != nil {
		t.Fatal(err)
	}
	return intake, logged
}

func counterValue(t *testing.T, name string) float64 {
	t.Helper()
	mfs, err := prometheus.DefaultGatherer.Gather()
	if err != nil {
		t.Fatal(err)
	}
	for _, mf := range mfs {
		if mf.GetName() == name {
			var sum float64
			for _, m := range mf.GetMetric() {
				if c := m.GetCounter(); c != nil {
					sum += c.GetValue()
				} else {
					sum += m.GetGauge().GetValue()
				}
			}
			return sum
		}
	}
	return 0
}

// Every entry is in the database the moment Log returns -- so a crash, OOM
// kill or SIGKILL after that cannot lose it -- and any replica chains it.
func TestAuditIntake_DurableWhenLogReturnsAndAnyReplicaChains(t *testing.T) {
	ctx := context.Background()
	owner := newTestPool(t)
	app := authAppScopedPool(t)
	tag := "intake-durable-" + uuid.NewString()

	// The "crashed" pod: its flush loop never gets to run before we look.
	crashed := service.NewAuditService(store.NewAuditStore(app), "test-hmac-key-not-for-prod")
	const n = 25
	for i := 0; i < n; i++ {
		crashed.Log(ctx, model.AuditEntry{TenantID: uuid.New(), Action: "intake.test", ResourceType: "test", ResourceID: tag})
	}
	if in, logged := intakeAndLogRows(t, owner, tag); in+logged != n {
		t.Fatalf("right after Log returned: %d in intake + %d chained, want %d in the database", in, logged, n)
	}
	crashed.Stop()

	// Another replica chains them.
	survivor := service.NewAuditService(store.NewAuditStore(app), "test-hmac-key-not-for-prod")
	sctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if err := survivor.Shutdown(sctx); err != nil {
		t.Fatal(err)
	}
	if in, logged := intakeAndLogRows(t, owner, tag); in != 0 || logged != n {
		t.Fatalf("after another replica's flush: %d in intake, %d chained; want 0 and %d", in, logged, n)
	}
}

// A LogSync whose caller was told it failed leaves a sync row. No other
// chainer may ever chain it, and it expires from the intake.
func TestAuditIntake_AbandonedSyncRowIsNeverChained(t *testing.T) {
	ctx := context.Background()
	owner := newTestPool(t)
	app := authAppScopedPool(t)
	tag := "intake-abandoned-" + uuid.NewString()
	id := uuid.New()
	if _, err := owner.Exec(ctx,
		`INSERT INTO audit_intake (id, tenant_id, action, resource_type, resource_id, created_at, sync)
		 VALUES ($1, $2, 'intake.abandoned', 'test', $3, now(), true)`, id, uuid.New(), tag); err != nil {
		t.Fatal(err)
	}
	svc := service.NewAuditService(store.NewAuditStore(app), "test-hmac-key-not-for-prod")
	sctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	// A LogSync from this replica runs a chain transaction too.
	if _, err := svc.LogSync(ctx, model.AuditEntry{TenantID: uuid.New(), Action: "intake.other", ResourceType: "test", ResourceID: tag + "-other"}); err != nil {
		t.Fatal(err)
	}
	if in, logged := intakeAndLogRows(t, owner, tag); in != 1 || logged != 0 {
		t.Fatalf("fresh abandoned sync row: %d in intake, %d chained; want 1 and 0", in, logged)
	}
	// Past the 10-minute expiry: deleted, still never chained.
	if _, err := owner.Exec(ctx, `UPDATE audit_intake SET received_at = now() - interval '11 minutes' WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	if err := svc.Shutdown(sctx); err != nil {
		t.Fatal(err)
	}
	if in, logged := intakeAndLogRows(t, owner, tag); in != 0 || logged != 0 {
		t.Fatalf("expired abandoned sync row: %d in intake, %d chained; want 0 and 0", in, logged)
	}
}

// A LogSync whose intake row disappears before its chain transaction (for
// example, deleted by someone with database access) must report failure,
// never success for a row that was not chained.
func TestAuditIntake_LogSyncFailsIfItsRowVanishes(t *testing.T) {
	ctx := context.Background()
	owner := newTestPool(t)
	app := authAppScopedPool(t)
	tag := "intake-vanish-" + uuid.NewString()
	svc := service.NewAuditService(store.NewAuditStore(app), "test-hmac-key-not-for-prod")
	defer svc.Stop()

	// Hold the chain head so LogSync inserts its row, then waits to chain.
	locker, err := owner.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := locker.Exec(ctx, `SELECT 1 FROM audit_chain_head WHERE id = true FOR UPDATE`); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		_, err := svc.LogSync(ctx, model.AuditEntry{TenantID: uuid.New(), Action: "intake.vanish", ResourceType: "test", ResourceID: tag})
		done <- err
	}()
	deadline := time.Now().Add(5 * time.Second)
	for {
		if in, _ := intakeAndLogRows(t, owner, tag); in == 1 {
			break
		}
		if time.Now().After(deadline) {
			locker.Rollback(ctx)
			t.Fatal("LogSync never wrote its intake row")
		}
		time.Sleep(20 * time.Millisecond)
	}
	if _, err := owner.Exec(ctx, `DELETE FROM audit_intake WHERE resource_id = $1`, tag); err != nil {
		t.Fatal(err)
	}
	locker.Rollback(ctx)

	if err := <-done; err == nil {
		t.Fatal("LogSync reported success although its row was never chained")
	}
	if in, logged := intakeAndLogRows(t, owner, tag); in != 0 || logged != 0 {
		t.Fatalf("vanished row: %d in intake, %d chained; want 0 and 0", in, logged)
	}
}

// If the intake write itself fails, Log holds the entry in memory, counts
// it, and the next flush still chains it.
func TestAuditIntake_FallbackWhenIntakeUnavailable(t *testing.T) {
	ctx := context.Background()
	owner := newTestPool(t)
	app := authAppScopedPool(t)
	tag := "intake-fallback-" + uuid.NewString()
	svc := service.NewAuditService(store.NewAuditStore(app), "test-hmac-key-not-for-prod")

	locker, err := owner.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := locker.Exec(ctx, `LOCK TABLE audit_intake IN ACCESS EXCLUSIVE MODE`); err != nil {
		t.Fatal(err)
	}
	before := counterValue(t, "auth_audit_intake_fallback_total")
	svc.Log(ctx, model.AuditEntry{TenantID: uuid.New(), Action: "intake.fallback", ResourceType: "test", ResourceID: tag})
	if got := counterValue(t, "auth_audit_intake_fallback_total") - before; got != 1 {
		t.Errorf("auth_audit_intake_fallback_total rose by %v, want 1", got)
	}
	if held := counterValue(t, "auth_audit_buffered_entries"); held < 1 {
		t.Errorf("auth_audit_buffered_entries = %v, want >= 1", held)
	}
	locker.Rollback(ctx)

	sctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if err := svc.Shutdown(sctx); err != nil {
		t.Fatal(err)
	}
	if in, logged := intakeAndLogRows(t, owner, tag); in != 0 || logged != 1 {
		t.Fatalf("held entry after recovery: %d in intake, %d chained; want 0 and 1", in, logged)
	}
}

// audit_ensure_partitions: contiguous monthly partitions, invisible to the
// runtime role, idempotent, safe under concurrent callers, and a row in a
// new month lands in its own partition, not the default one.
func TestAuditIntake_EnsurePartitions(t *testing.T) {
	ctx := store.WithPlatformScope(context.Background())
	owner := newTestPool(t)
	app := authAppScopedPool(t)
	audit := store.NewAuditStore(app)

	for _, bad := range []int{0, 25} {
		if _, err := audit.EnsurePartitions(ctx, bad); err == nil {
			t.Errorf("EnsurePartitions(%d) accepted an out-of-range month count", bad)
		}
	}

	// Concurrent callers (two pods at once) must not collide.
	var wg sync.WaitGroup
	horizons := make([]time.Time, 4)
	errs := make([]error, 4)
	for i := range horizons {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			horizons[i], errs[i] = audit.EnsurePartitions(ctx, 24)
		}(i)
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("concurrent EnsurePartitions #%d: %v", i, err)
		}
	}
	want := time.Date(time.Now().UTC().Year(), time.Now().UTC().Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, 25, 0)
	for i, h := range horizons {
		if h.Before(want) {
			t.Errorf("caller %d: horizon %v, want at least %v", i, h, want)
		}
	}
	// Idempotent: nothing more to create.
	var parts int
	if err := owner.QueryRow(context.Background(),
		`SELECT count(*) FROM pg_inherits WHERE inhparent = 'audit_logs'::regclass`).Scan(&parts); err != nil {
		t.Fatal(err)
	}
	if _, err := audit.EnsurePartitions(ctx, 24); err != nil {
		t.Fatal(err)
	}
	var again int
	if err := owner.QueryRow(context.Background(),
		`SELECT count(*) FROM pg_inherits WHERE inhparent = 'audit_logs'::regclass`).Scan(&again); err != nil {
		t.Fatal(err)
	}
	if again != parts {
		t.Errorf("second call changed the partition count %d -> %d", parts, again)
	}

	// Contiguous: every ranged partition's lower bound is another's upper
	// bound, except the first.
	var gaps int
	if err := owner.QueryRow(context.Background(), `
		WITH b AS (
		  SELECT (regexp_match(pg_get_expr(c.relpartbound, c.oid), 'FROM \(''([^'']+)''\)'))[1]::timestamptz AS lo,
		         (regexp_match(pg_get_expr(c.relpartbound, c.oid), 'TO \(''([^'']+)''\)'))[1]::timestamptz AS hi
		  FROM pg_inherits i JOIN pg_class c ON c.oid = i.inhrelid
		  WHERE i.inhparent = 'audit_logs'::regclass AND pg_get_expr(c.relpartbound, c.oid) <> 'DEFAULT')
		SELECT count(*) FROM b WHERE lo > (SELECT min(lo) FROM b) AND NOT EXISTS (SELECT 1 FROM b b2 WHERE b2.hi = b.lo)`).Scan(&gaps); err != nil {
		t.Fatal(err)
	}
	if gaps != 0 {
		t.Errorf("%d ranged partitions do not follow another: the range has gaps", gaps)
	}

	// A newly created month: the runtime role cannot read it directly, and a
	// row dated in it lands in it, not in audit_logs_default.
	month := want.AddDate(0, -1, 0)
	name := "audit_logs_" + month.Format("2006_01")
	var n int
	if err := app.QueryRow(ctx, `SELECT count(*) FROM `+name).Scan(&n); err == nil {
		t.Errorf("runtime role read new partition %s directly; its privileges must be revoked", name)
	}
	id := uuid.New()
	if _, err := owner.Exec(context.Background(),
		`INSERT INTO audit_logs (id, tenant_id, action, resource_type, resource_id, metadata, prev_hash, current_hash, hmac_signature, created_at)
		 VALUES ($1, $2, 'partition.test', 'test', 'x', '{}', 'p', $3, 'h', $4)`,
		id, uuid.New(), "partition-"+id.String(), month.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	var landed string
	if err := owner.QueryRow(context.Background(), `SELECT tableoid::regclass::text FROM audit_logs WHERE id = $1`, id).Scan(&landed); err != nil {
		t.Fatal(err)
	}
	if landed != name {
		t.Errorf("row dated %s landed in %s, want %s", month.Format("2006-01"), landed, name)
	}
}
