//go:build integration

// D168/EG146 (Phase 13a): proves the grace-period boundary against real
// Postgres (tenant_state_transitions), with the clock injected via
// TenantStateService.nowFunc rather than a real 30-day sleep.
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

func TestD168_EG146_GracePeriodBoundary_LivePostgres(t *testing.T) {
	pool := newTestPool(t)
	ctx := context.Background()

	tenantStore := store.NewTenantStore(pool)
	slug := "d168-grace-period-" + uuid.NewString()
	tenant, err := tenantStore.Create(ctx, &model.CreateTenantRequest{Name: "D168 Test", Slug: slug})
	if err != nil {
		t.Fatalf("create tenant: %v", err)
	}

	// transitioned_by has a real FK to users(id) (migration 021, matching
	// sso_providers.created_by's precedent) -- the actor must be a real
	// seeded user, not an arbitrary UUID.
	userStore := store.NewUserStore(pool)
	actor, err := userStore.Create(ctx, &model.CreateUserRequest{
		TenantID: tenant.ID, Email: "d168-actor-" + uuid.NewString() + "@example.com",
		Password: "x", DisplayName: "D168 Test Actor",
	})
	if err != nil {
		t.Fatalf("create actor user: %v", err)
	}

	stateStore := store.NewTenantStateStore(pool)
	svc := service.NewTenantStateService(stateStore, 30*24*time.Hour)
	actorID := actor.ID

	// active -> suspended: real DB write, grace_period_ends_at set to
	// now()+30d relative to the FIRST injected clock value.
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	setServiceClock(svc, t0)
	_, err = svc.Transition(ctx, tenant.ID, &model.TransitionTenantStateRequest{ToState: "suspended", Reason: "billing"}, actorID)
	if err != nil {
		t.Fatalf("active -> suspended should succeed: %v", err)
	}

	// Attempt deprovision 1 day before the grace period ends: must be
	// REJECTED (EG146's negative case).
	setServiceClock(svc, t0.Add(29*24*time.Hour))
	_, err = svc.Transition(ctx, tenant.ID, &model.TransitionTenantStateRequest{ToState: "deprovisioned"}, actorID)
	if err == nil {
		t.Fatal("EG146 FAILED: premature deprovision (before grace period ends) was NOT rejected")
	}

	// Verify the premature attempt did not corrupt state: still suspended,
	// exactly one transition recorded so far.
	history, err := svc.History(ctx, tenant.ID)
	if err != nil {
		t.Fatalf("history: %v", err)
	}
	if len(history) != 1 {
		t.Fatalf("expected exactly 1 recorded transition after the rejected attempt, got %d", len(history))
	}

	// Attempt deprovision exactly at/after the grace period end: must
	// SUCCEED (EG146's positive case).
	setServiceClock(svc, t0.Add(30*24*time.Hour+time.Second))
	transition, err := svc.Transition(ctx, tenant.ID, &model.TransitionTenantStateRequest{ToState: "deprovisioned", Reason: "grace period elapsed"}, actorID)
	if err != nil {
		t.Fatalf("EG146 FAILED: deprovision after grace period ends should succeed, got: %v", err)
	}
	if transition.ToState != "deprovisioned" || transition.FromState != "suspended" {
		t.Fatalf("unexpected transition: %+v", transition)
	}

	// tenants.status must be kept in sync (D168's stated design).
	reloaded, err := tenantStore.Get(ctx, tenant.ID)
	// Get() filters deleted_at IS NULL only, not status, so a deprovisioned
	// (not soft-deleted) tenant should still be readable here.
	if err != nil {
		t.Fatalf("reload tenant: %v", err)
	}
	if reloaded.Status != "deprovisioned" {
		t.Fatalf("tenants.status = %q, want %q (D168's sync requirement)", reloaded.Status, "deprovisioned")
	}
}

// TestD168_ConcurrentTransitions_NoWriteSkew reproduces the exact race an
// adversarial review found live against the pre-fix code: two concurrent
// Transition calls from the same "suspended" base state (one re-activating,
// one deprovisioning) used to both read the same snapshot and both commit,
// leaving a contradictory pair of rows and a commit-order-dependent final
// status. TransitionAtomic's per-tenant advisory lock must now serialize
// them: exactly one succeeds, and the other is rejected because it
// re-validates against the FIRST one's already-committed result, not a
// stale snapshot.
func TestD168_ConcurrentTransitions_NoWriteSkew(t *testing.T) {
	pool := newTestPool(t)
	ctx := context.Background()

	tenantStore := store.NewTenantStore(pool)
	tenant, err := tenantStore.Create(ctx, &model.CreateTenantRequest{Name: "D168 Race Test", Slug: "d168-race-" + uuid.NewString()})
	if err != nil {
		t.Fatalf("create tenant: %v", err)
	}
	userStore := store.NewUserStore(pool)
	actor, err := userStore.Create(ctx, &model.CreateUserRequest{
		TenantID: tenant.ID, Email: "d168-race-actor-" + uuid.NewString() + "@example.com",
		Password: "x", DisplayName: "Race Test Actor",
	})
	if err != nil {
		t.Fatalf("create actor: %v", err)
	}

	stateStore := store.NewTenantStateStore(pool)
	svc := service.NewTenantStateService(stateStore, 30*24*time.Hour)
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	pastGracePeriod := t0.Add(31 * 24 * time.Hour)
	setServiceClock(svc, t0)

	// Seed: active -> suspended, with the clock already past the grace
	// period so BOTH concurrent attempts below are individually legal.
	if _, err := svc.Transition(ctx, tenant.ID, &model.TransitionTenantStateRequest{ToState: "suspended", Reason: "seed"}, actor.ID); err != nil {
		t.Fatalf("seed suspend: %v", err)
	}
	setServiceClock(svc, pastGracePeriod)

	type result struct {
		toState string
		err     error
	}
	results := make(chan result, 2)
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		_, err := svc.Transition(ctx, tenant.ID, &model.TransitionTenantStateRequest{ToState: "active", Reason: "race-A-reactivate"}, actor.ID)
		results <- result{"active", err}
	}()
	go func() {
		defer wg.Done()
		_, err := svc.Transition(ctx, tenant.ID, &model.TransitionTenantStateRequest{ToState: "deprovisioned", Reason: "race-B-deprovision"}, actor.ID)
		results <- result{"deprovisioned", err}
	}()
	wg.Wait()
	close(results)

	successes := 0
	for r := range results {
		if r.err == nil {
			successes++
		}
	}
	if successes != 1 {
		t.Fatalf("EG146/write-skew FAILED: expected exactly 1 of the 2 concurrent transitions to succeed, got %d", successes)
	}

	history, err := svc.History(ctx, tenant.ID)
	if err != nil {
		t.Fatalf("history: %v", err)
	}
	if len(history) != 2 { // seed suspend + exactly one winner
		t.Fatalf("expected exactly 2 transitions recorded (seed + one winner), got %d -- write-skew produced a contradictory extra row", len(history))
	}
}

// setServiceClock reaches into TenantStateService's unexported nowFunc field
// via a same-package (service_test uses the exported constructor's return
// value, but nowFunc itself is unexported) -- so this helper lives in the
// service package proper via a small exported test hook instead. See
// tenant_state_service.go's SetClockForTesting.
func setServiceClock(svc *service.TenantStateService, at time.Time) {
	svc.SetClockForTesting(func() time.Time { return at })
}

// T1a plan section 8.4: EnsureState, the lifecycle workflow's transition, is
// idempotent. A retry after a committed attempt, and an offboarding of a
// tenant an admin already suspended, succeed without a second row; every
// refusal Transition makes still holds.
func TestT1a_EnsureStateIsIdempotent_LivePostgres(t *testing.T) {
	pool := newTestPool(t)
	ctx := context.Background()
	tenant, err := store.NewTenantStore(pool).Create(ctx, &model.CreateTenantRequest{Name: "T1a Ensure", Slug: "t1a-ensure-" + uuid.NewString()})
	if err != nil {
		t.Fatalf("create tenant: %v", err)
	}
	actor, err := store.NewUserStore(pool).Create(ctx, &model.CreateUserRequest{
		TenantID: tenant.ID, Email: "t1a-ensure-" + uuid.NewString() + "@example.com", Password: "x", DisplayName: "T1a",
	})
	if err != nil {
		t.Fatalf("create actor: %v", err)
	}
	svc := service.NewTenantStateService(store.NewTenantStateStore(pool), 30*24*time.Hour)
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	ensure := func(to string, at time.Time) (*model.TenantStateTransition, bool, error) {
		setServiceClock(svc, at)
		return svc.EnsureState(ctx, tenant.ID, &model.TransitionTenantStateRequest{ToState: to, Reason: "tenant offboarding"}, actor.ID)
	}
	rows := func() int {
		h, err := svc.History(ctx, tenant.ID)
		if err != nil {
			t.Fatal(err)
		}
		return len(h)
	}

	// Already active, nothing recorded: a no-op, not an error.
	if tr, changed, err := ensure("active", t0); err != nil || changed || tr != nil || rows() != 0 {
		t.Fatalf("active on a fresh tenant: %v changed=%v rows=%d", err, changed, rows())
	}
	// Refusals are unchanged: no deprovision straight from active.
	if _, _, err := ensure("deprovisioned", t0); err == nil {
		t.Fatal("active -> deprovisioned was allowed")
	}
	first, changed, err := ensure("suspended", t0)
	if err != nil || !changed || rows() != 1 {
		t.Fatalf("suspend: %v changed=%v rows=%d", err, changed, rows())
	}
	// The retry (a day later): no new row, and the grace period is NOT
	// extended -- it still ends 30 days after the first suspension.
	again, changed, err := ensure("suspended", t0.Add(24*time.Hour))
	if err != nil || changed || rows() != 1 || again.ID != first.ID || !again.GracePeriodEndsAt.Equal(*first.GracePeriodEndsAt) {
		t.Fatalf("retried suspend: %v changed=%v rows=%d", err, changed, rows())
	}
	// Still no early deprovision.
	if _, _, err := ensure("deprovisioned", t0.Add(29*24*time.Hour)); err == nil {
		t.Fatal("deprovision before the grace period ended was allowed")
	}
	if _, changed, err := ensure("deprovisioned", t0.Add(30*24*time.Hour+time.Minute)); err != nil || !changed || rows() != 2 {
		t.Fatalf("deprovision after grace: %v changed=%v rows=%d", err, changed, rows())
	}
	if _, changed, err := ensure("deprovisioned", t0.Add(31*24*time.Hour)); err != nil || changed || rows() != 2 {
		t.Fatalf("retried deprovision: %v changed=%v rows=%d", err, changed, rows())
	}
	// Terminal stays terminal.
	if _, _, err := ensure("active", t0.Add(32*24*time.Hour)); err == nil {
		t.Fatal("deprovisioned -> active was allowed")
	}
}

// An admin re-activates the tenant during its grace period: the workflow's
// deprovision must be refused, so it never reaches the purge.
func TestT1a_ReactivationCancelsTheDeprovision_LivePostgres(t *testing.T) {
	pool := newTestPool(t)
	ctx := context.Background()
	tenant, err := store.NewTenantStore(pool).Create(ctx, &model.CreateTenantRequest{Name: "T1a Cancel", Slug: "t1a-cancel-" + uuid.NewString()})
	if err != nil {
		t.Fatalf("create tenant: %v", err)
	}
	actor, err := store.NewUserStore(pool).Create(ctx, &model.CreateUserRequest{
		TenantID: tenant.ID, Email: "t1a-cancel-" + uuid.NewString() + "@example.com", Password: "x", DisplayName: "T1a",
	})
	if err != nil {
		t.Fatalf("create actor: %v", err)
	}
	svc := service.NewTenantStateService(store.NewTenantStateStore(pool), 30*24*time.Hour)
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	setServiceClock(svc, t0)
	if _, _, err := svc.EnsureState(ctx, tenant.ID, &model.TransitionTenantStateRequest{ToState: "suspended"}, actor.ID); err != nil {
		t.Fatal(err)
	}
	setServiceClock(svc, t0.Add(10*24*time.Hour))
	if _, err := svc.Transition(ctx, tenant.ID, &model.TransitionTenantStateRequest{ToState: "active", Reason: "customer stayed"}, actor.ID); err != nil {
		t.Fatal(err)
	}
	setServiceClock(svc, t0.Add(30*24*time.Hour+time.Minute))
	if _, _, err := svc.EnsureState(ctx, tenant.ID, &model.TransitionTenantStateRequest{ToState: "deprovisioned"}, actor.ID); err == nil {
		t.Fatal("a re-activated tenant was deprovisioned")
	}
}
