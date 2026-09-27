//go:build integration

package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/service"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

// EG-15 (Phase 3b): the gate-signing audit write is synchronous (LogSync) and
// lands in the hash-chained audit_logs table; AuditService.VerifyChain is the
// continuity check the exit gate names. Requires the same disposable
// postgres as the WaveD suite (see wave_d_batch1_integration_test.go).
//
//	go test -tags=integration ./internal/service/... -run Phase3B -v

func TestPhase3B_GateAudit_LogSync_ChainContinuity(t *testing.T) {
	pool := newTestPool(t)
	auditStore := store.NewAuditStore(pool)
	// Shared with every other integration test in this package (see
	// wave_d_batch1_integration_test.go and audit_chain_concurrency_
	// integration_test.go) rather than a test-local key: VerifyChain checks
	// the whole audit_logs table, unscoped by tenant, so any two tests
	// whose ~1s windows overlap and use different keys will see each
	// other's genuinely-valid entries as HMAC mismatches. Confirmed live
	// 2026-07-19 when this test used its own "phase3b-test-hmac-key" and
	// started failing the moment it ran alongside AuditChain's tests for
	// the first time (previously CI's -run filter kept them from ever
	// running in the same process).
	auditSvc := service.NewAuditService(auditStore, "test-hmac-key-not-for-prod")
	defer auditSvc.Stop()

	ctx := context.Background()
	tenantID := uuid.New()
	reviewerID := uuid.New()
	docID := uuid.New()
	from := time.Now().Add(-1 * time.Second)

	// One row per EG-15 accept path: two signed-gate decisions (one per
	// auth mode) and one break-glass.
	for _, c := range []struct{ action, mode string }{
		{"hitl.gate.signed", "mfa_totp"},
		{"hitl.gate.signed", "fido2"},
		{"BREAK_GLASS_AUTH", "break_glass"},
	} {
		ref, err := auditSvc.LogSync(ctx, model.AuditEntry{
			TenantID:     tenantID,
			UserID:       &reviewerID,
			Action:       c.action,
			ResourceType: "hitl_gate",
			ResourceID:   "gate3:" + docID.String(),
			Metadata:     map[string]interface{}{"auth_mode": c.mode, "gate_id": 3},
		})
		if err != nil {
			t.Fatalf("LogSync(%s): %v", c.action, err)
		}
		if len(ref) != 16 {
			t.Fatalf("LogSync ref should be a 16-char hash prefix, got %q", ref)
		}
	}

	// LogSync means durably persisted at return — rows must be SELECTable
	// immediately, with no flush-loop race.
	var n int
	if err := pool.QueryRow(ctx,
		`SELECT count(*) FROM audit_logs WHERE tenant_id = $1 AND action IN ('hitl.gate.signed','BREAK_GLASS_AUTH')`,
		tenantID).Scan(&n); err != nil {
		t.Fatalf("count audit_logs: %v", err)
	}
	if n != 3 {
		t.Fatalf("expected 3 synchronously-persisted rows, found %d", n)
	}

	// The exit gate's continuity check.
	ok, err := auditSvc.VerifyChain(ctx, from, time.Now().Add(1*time.Second))
	if err != nil {
		t.Fatalf("VerifyChain: %v", err)
	}
	if !ok {
		t.Fatal("hash chain must verify intact after gate-signing writes")
	}
}

func TestPhase3B_GateAudit_TamperingBreaksChain(t *testing.T) {
	pool := newTestPool(t)
	auditStore := store.NewAuditStore(pool)
	// See the matching comment in TestPhase3B_GateAudit_LogSync_ChainContinuity:
	// shared with the rest of the package's integration tests, not test-local.
	auditSvc := service.NewAuditService(auditStore, "test-hmac-key-not-for-prod")
	defer auditSvc.Stop()

	ctx := context.Background()
	tenantID := uuid.New()
	reviewerID := uuid.New()
	from := time.Now().Add(-1 * time.Second)

	var lastID string
	for i := 0; i < 3; i++ {
		if _, err := auditSvc.LogSync(ctx, model.AuditEntry{
			TenantID:     tenantID,
			UserID:       &reviewerID,
			Action:       "hitl.gate.signed",
			ResourceType: "hitl_gate",
			ResourceID:   "tamper-test",
			Metadata:     map[string]interface{}{"i": i},
		}); err != nil {
			t.Fatalf("LogSync: %v", err)
		}
	}
	if err := pool.QueryRow(ctx,
		`SELECT id::text FROM audit_logs WHERE tenant_id = $1 ORDER BY created_at DESC LIMIT 1`,
		tenantID).Scan(&lastID); err != nil {
		t.Fatalf("find row to tamper: %v", err)
	}

	// Since migration 015 immutability is layered: the trigger REJECTS a
	// direct UPDATE outright (Phase 3e EG-63's trigger-based half) ...
	if _, err := pool.Exec(ctx,
		`UPDATE audit_logs SET action = 'hitl.gate.signed.FORGED' WHERE id = $1::uuid`, lastID); err == nil {
		t.Fatal("direct UPDATE on audit_logs must be rejected by trg_audit_logs_immutable")
	} else {
		t.Logf("direct tamper correctly rejected by trigger: %v", err)
	}

	// ... and even an attacker with enough privilege to disable the trigger
	// still cannot tamper undetectably: the hash chain (tamper-EVIDENT
	// layer) must break VerifyChain. Disabling the trigger here simulates
	// exactly that elevated-access scenario.
	if _, err := pool.Exec(ctx, `ALTER TABLE audit_logs DISABLE TRIGGER trg_audit_logs_immutable`); err != nil {
		t.Fatalf("disable trigger for elevated-access simulation: %v", err)
	}
	defer pool.Exec(ctx, `ALTER TABLE audit_logs ENABLE TRIGGER trg_audit_logs_immutable`)
	if _, err := pool.Exec(ctx,
		`UPDATE audit_logs SET action = 'hitl.gate.signed.FORGED' WHERE id = $1::uuid`, lastID); err != nil {
		t.Fatalf("tamper update (trigger disabled): %v", err)
	}

	ok, err := auditSvc.VerifyChain(ctx, from, time.Now().Add(1*time.Second))
	if ok || err == nil {
		t.Fatal("VerifyChain must detect the tampered row")
	}
	t.Logf("tampering correctly detected: %v", err)
}
