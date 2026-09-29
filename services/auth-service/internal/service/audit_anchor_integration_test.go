//go:build integration

// Independent anchoring and full-history verification (migration 038). Each
// test runs in its own scratch database -- owned and migrated by the owner
// role, used by auth_app as production does -- because VerifyFull checks the
// WHOLE chain, and the shared test database holds hand-inserted rows other
// tests need. The attacker in these tests holds the superuser connection and
// the HMAC key: everything short of the WORM copies.
//
// Run with:
//
//	TEST_DATABASE_URL=... TEST_APP_DATABASE_URL=... TEST_OWNER_DATABASE_URL=... go test -tags=integration ./internal/service/... -run TestAuditAnchor -v
package service_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/service"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

const anchorTestHMACKey = "test-hmac-key-not-for-prod"

type anchorEnv struct {
	svc      *service.AuditService
	attacker *pgxpool.Pool // superuser on the scratch database
	app      *pgxpool.Pool
}

func withDB(t *testing.T, raw, db string) string {
	t.Helper()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("parse %q: %v", raw, err)
	}
	u.Path = "/" + db
	return u.String()
}

// newAnchorEnv creates and migrates a scratch database as the owner role.
func newAnchorEnv(t *testing.T) *anchorEnv {
	t.Helper()
	ctx := context.Background()
	superURL := mustEnv("TEST_DATABASE_URL", "postgres://postgres:postgres@localhost:15432/authtest?sslmode=disable")
	ownerURL := mustEnv("TEST_OWNER_DATABASE_URL", "postgres://authuser:test@localhost:15432/authtest?sslmode=disable")
	appURL := mustEnv("TEST_APP_DATABASE_URL", "postgres://auth_app:test@localhost:15432/authtest?sslmode=disable")
	owner, err := url.Parse(ownerURL)
	if err != nil {
		t.Fatal(err)
	}
	db := "authtest_anchor_" + strings.ReplaceAll(uuid.NewString()[:8], "-", "")

	admin, err := pgxpool.New(ctx, superURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(admin.Close)
	if _, err := admin.Exec(ctx, fmt.Sprintf(`CREATE DATABASE %s OWNER %s`, db, owner.User.Username())); err != nil {
		t.Fatalf("create scratch database: %v", err)
	}
	t.Cleanup(func() {
		admin.Exec(context.Background(), `SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname = $1 AND pid <> pg_backend_pid()`, db) //nolint:errcheck
		admin.Exec(context.Background(), fmt.Sprintf(`DROP DATABASE IF EXISTS %s`, db))                                                               //nolint:errcheck
	})

	m, err := migrate.New("file://../../migrations", withDB(t, ownerURL, db))
	if err != nil {
		t.Fatalf("create migrator: %v", err)
	}
	if err := m.Up(); err != nil {
		t.Fatalf("migrate scratch database as the owner: %v", err)
	}
	m.Close()

	attacker, err := pgxpool.New(ctx, withDB(t, superURL, db))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(attacker.Close)
	cfg, err := pgxpool.ParseConfig(withDB(t, appURL, db))
	if err != nil {
		t.Fatal(err)
	}
	store.ConfigureTenantScoping(cfg)
	app, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Close)
	svc := service.NewAuditService(store.NewAuditStore(app), anchorTestHMACKey)
	t.Cleanup(svc.Stop)
	return &anchorEnv{svc: svc, attacker: attacker, app: app}
}

// write chains n entries through the real path.
func (e *anchorEnv) write(t *testing.T, n int, tag string) {
	t.Helper()
	for i := 0; i < n; i++ {
		if _, err := e.svc.LogSync(context.Background(), model.AuditEntry{
			TenantID: uuid.New(), Action: "anchor.test", ResourceType: "test", ResourceID: fmt.Sprintf("%s-%d", tag, i),
		}); err != nil {
			t.Fatalf("LogSync: %v", err)
		}
	}
}

// anchorNow takes a checkpoint and returns it as the WORM copy would hold
// it, after marking it anchored as the job does.
func (e *anchorEnv) anchorNow(t *testing.T) model.AuditCheckpoint {
	t.Helper()
	ctx := context.Background()
	cp, err := e.svc.Checkpoint(ctx)
	if err != nil {
		t.Fatalf("Checkpoint: %v", err)
	}
	if err := e.svc.ConfirmCheckpointUploaded(ctx, cp.Seq); err != nil {
		t.Fatalf("confirm: %v", err)
	}
	// Round-trip through JSON, as the bucket copy does.
	b, _ := json.Marshal(cp)
	var worm model.AuditCheckpoint
	json.Unmarshal(b, &worm) //nolint:errcheck
	worm.UploadedAt = nil
	return worm
}

func (e *anchorEnv) verify(t *testing.T, anchors ...model.AuditCheckpoint) *service.VerificationReport {
	t.Helper()
	rep, err := e.svc.VerifyFull(context.Background(), anchors)
	if err != nil {
		t.Fatalf("VerifyFull: %v", err)
	}
	return rep
}

func wantProblem(t *testing.T, rep *service.VerificationReport, fragment string) {
	t.Helper()
	if rep.OK {
		t.Fatalf("verification passed; want a problem containing %q", fragment)
	}
	for _, p := range rep.Problems {
		if strings.Contains(p, fragment) {
			return
		}
	}
	t.Fatalf("no problem contains %q; got %q", fragment, rep.Problems)
}

// The attacker's primitive: edit audit_logs despite the immutability trigger.
func (e *anchorEnv) tamper(t *testing.T, sql string, args ...any) {
	t.Helper()
	ctx := context.Background()
	for _, stmt := range []string{`ALTER TABLE audit_logs DISABLE TRIGGER trg_audit_logs_immutable`} {
		if _, err := e.attacker.Exec(ctx, stmt); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := e.attacker.Exec(ctx, sql, args...); err != nil {
		t.Fatalf("tamper: %v", err)
	}
	if _, err := e.attacker.Exec(ctx, `ALTER TABLE audit_logs ENABLE TRIGGER trg_audit_logs_immutable`); err != nil {
		t.Fatal(err)
	}
}

func TestAuditAnchor_CleanChainVerifies(t *testing.T) {
	e := newAnchorEnv(t)
	empty := e.anchorNow(t) // an anchor of the empty chain is valid too
	e.write(t, 5, "clean")
	a1 := e.anchorNow(t)
	e.write(t, 5, "clean2")
	a2 := e.anchorNow(t)
	rep := e.verify(t, empty, a1, a2)
	if !rep.OK || rep.Rows != 10 || rep.AnchorsChecked != 3 {
		t.Fatalf("clean chain: %+v", rep)
	}
}

func TestAuditAnchor_EditedRowIsDetected(t *testing.T) {
	e := newAnchorEnv(t)
	e.write(t, 5, "edit")
	a := e.anchorNow(t)
	e.tamper(t, `UPDATE audit_logs SET action = 'innocent' WHERE resource_id = 'edit-2'`)
	wantProblem(t, e.verify(t, a), "recomputed")
}

func TestAuditAnchor_DeletedRowIsDetected(t *testing.T) {
	e := newAnchorEnv(t)
	e.write(t, 5, "del")
	a := e.anchorNow(t)
	e.tamper(t, `DELETE FROM audit_logs WHERE resource_id = 'del-2'`)
	wantProblem(t, e.verify(t, a), "rows were removed")
}

func TestAuditAnchor_TruncatedTailIsDetected(t *testing.T) {
	e := newAnchorEnv(t)
	e.write(t, 5, "tail")
	a := e.anchorNow(t)
	// Remove the last row and point the head back at its parent: the chain
	// is internally consistent again, but the anchored head is gone.
	e.tamper(t, `
		WITH last AS (SELECT a.current_hash, a.prev_hash FROM audit_logs a JOIN audit_chain_head h ON h.current_hash = a.current_hash)
		DELETE FROM audit_logs WHERE current_hash IN (SELECT current_hash FROM last)`)
	if _, err := e.attacker.Exec(context.Background(), `
		UPDATE audit_chain_head SET current_hash = (
		  SELECT a.current_hash FROM audit_logs a
		  WHERE NOT EXISTS (SELECT 1 FROM audit_logs b WHERE b.prev_hash = a.current_hash))`); err != nil {
		t.Fatal(err)
	}
	wantProblem(t, e.verify(t, a), "no longer in the chain")
}

// The key case: the attacker holds the HMAC key and rebuilds the whole chain
// with a row changed, consistently. Every per-row and structural check then
// passes; only the WORM anchor catches it.
func TestAuditAnchor_RebuiltChainWithTheKeyIsDetectedOnlyByTheAnchor(t *testing.T) {
	e := newAnchorEnv(t)
	e.write(t, 6, "rebuild")
	a := e.anchorNow(t)
	ctx := context.Background()

	e.tamper(t, `UPDATE audit_logs SET action = 'rewritten' WHERE resource_id = 'rebuild-1'`)
	rehashChain(t, e.attacker)

	// Without the anchors, the only complaint is that an anchored checkpoint
	// was not supplied: every hash, HMAC and structural check passes on the
	// rebuilt chain. That is the threat the anchor exists for.
	rep := e.verify(t)
	if len(rep.Problems) != 1 || !strings.Contains(rep.Problems[0], "recorded as anchored") {
		t.Fatalf("without anchors the rebuilt chain should pass every internal check; got %q", rep.Problems)
	}
	wantProblem(t, e.verify(t, a), "no longer in the chain")
	_ = ctx
}

// rehashChain re-links every row from the chain root with the real key and
// hash format, as an attacker holding the key would.
func rehashChain(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	ctx := context.Background()
	rows, err := pool.Query(ctx, `
		WITH RECURSIVE walk AS (
		  SELECT a.*, 1 AS n FROM audit_logs a
		  WHERE NOT EXISTS (SELECT 1 FROM audit_logs b WHERE b.current_hash = a.prev_hash)
		  UNION ALL
		  SELECT a.*, w.n + 1 FROM audit_logs a JOIN walk w ON a.prev_hash = w.current_hash)
		SELECT id, tenant_id, user_id, action, resource_type, resource_id, metadata, prev_hash, created_at
		FROM walk ORDER BY n`)
	if err != nil {
		t.Fatal(err)
	}
	var chain []model.AuditEntry
	for rows.Next() {
		var e model.AuditEntry
		if err := rows.Scan(&e.ID, &e.TenantID, &e.UserID, &e.Action, &e.ResourceType, &e.ResourceID, &e.Metadata, &e.PrevHash, &e.CreatedAt); err != nil {
			t.Fatal(err)
		}
		chain = append(chain, e)
	}
	rows.Close()
	if len(chain) == 0 {
		t.Fatal("empty chain")
	}
	prev := chain[0].PrevHash
	if _, err := pool.Exec(ctx, `ALTER TABLE audit_logs DISABLE TRIGGER trg_audit_logs_immutable`); err != nil {
		t.Fatal(err)
	}
	for _, e := range chain {
		e.PrevHash = prev
		sum := sha256.Sum256([]byte(serializeLikeTheService(e)))
		cur := hex.EncodeToString(sum[:])
		m := hmac.New(sha256.New, []byte(anchorTestHMACKey))
		m.Write([]byte(cur))
		if _, err := pool.Exec(ctx, `UPDATE audit_logs SET prev_hash = $1, current_hash = $2, hmac_signature = $3 WHERE id = $4`,
			prev, cur, hex.EncodeToString(m.Sum(nil)), e.ID); err != nil {
			t.Fatal(err)
		}
		prev = cur
	}
	if _, err := pool.Exec(ctx, `ALTER TABLE audit_logs ENABLE TRIGGER trg_audit_logs_immutable`); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE audit_chain_head SET current_hash = $1`, prev); err != nil {
		t.Fatal(err)
	}
}

// serializeLikeTheService mirrors AuditService.serializeForHash (unexported).
// If the two ever differ, the rebuild test's "passes without anchors" check
// fails, so the mirror cannot silently rot.
func serializeLikeTheService(e model.AuditEntry) string {
	uid := ""
	if e.UserID != nil {
		uid = e.UserID.String()
	}
	b, _ := json.Marshal(map[string]interface{}{
		"id": e.ID.String(), "tenant_id": e.TenantID.String(), "user_id": uid,
		"action": e.Action, "resource_type": e.ResourceType, "resource_id": e.ResourceID,
		"metadata": e.Metadata, "prev_hash": e.PrevHash,
		"created_at": e.CreatedAt.UTC().Format("2006-01-02T15:04:05.999999999Z07:00"),
	})
	return string(b)
}

func TestAuditAnchor_ForgedOrSwappedAnchorsAreDetected(t *testing.T) {
	e := newAnchorEnv(t)
	e.write(t, 3, "forge")
	a := e.anchorNow(t)
	e.write(t, 3, "forge2")
	b := e.anchorNow(t)

	forged := a
	forged.HeadHash = b.HeadHash // valid head, but the signature is for a's
	wantProblem(t, e.verify(t, forged, b), "does not verify")

	// The database's copy of a checkpoint is edited: it no longer matches
	// the WORM copy.
	if _, err := e.attacker.Exec(context.Background(),
		`UPDATE audit_checkpoints SET checkpoint_hash = 'x' || checkpoint_hash WHERE seq = $1`, a.Seq); err != nil {
		t.Fatal(err)
	}
	wantProblem(t, e.verify(t, a, b), "differs from the WORM copy")
}

func TestAuditAnchor_MissingWORMCopyIsDetected(t *testing.T) {
	e := newAnchorEnv(t)
	e.write(t, 3, "missing")
	a := e.anchorNow(t)
	e.write(t, 3, "missing2")
	b := e.anchorNow(t)
	_ = a
	wantProblem(t, e.verify(t, b), fmt.Sprintf("checkpoint %d is recorded as anchored", a.Seq))
}

func TestAuditAnchor_NewForkAfterBaselineIsDetected(t *testing.T) {
	e := newAnchorEnv(t)
	e.write(t, 4, "fork")
	// A second child of an existing row, validly hashed with the key.
	ctx := context.Background()
	var parent string
	if err := e.attacker.QueryRow(ctx, `SELECT current_hash FROM audit_logs WHERE resource_id = 'fork-1'`).Scan(&parent); err != nil {
		t.Fatal(err)
	}
	child := model.AuditEntry{ID: uuid.New(), TenantID: uuid.New(), Action: "fork", ResourceType: "t", ResourceID: "x",
		Metadata: map[string]interface{}{}, PrevHash: parent}
	if err := e.attacker.QueryRow(ctx, `SELECT date_trunc('milliseconds', now())`).Scan(&child.CreatedAt); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte(serializeLikeTheService(child)))
	cur := hex.EncodeToString(sum[:])
	m := hmac.New(sha256.New, []byte(anchorTestHMACKey))
	m.Write([]byte(cur))
	if _, err := e.attacker.Exec(ctx,
		`INSERT INTO audit_logs (id, tenant_id, action, resource_type, resource_id, metadata, prev_hash, current_hash, hmac_signature, created_at)
		 VALUES ($1, $2, 'fork', 't', 'x', '{}', $3, $4, $5, $6)`,
		child.ID, child.TenantID, parent, cur, hex.EncodeToString(m.Sum(nil)), child.CreatedAt); err != nil {
		t.Fatal(err)
	}
	rep := e.verify(t)
	wantProblem(t, rep, "the chain forks")
	wantProblem(t, rep, "has no successor")
}
