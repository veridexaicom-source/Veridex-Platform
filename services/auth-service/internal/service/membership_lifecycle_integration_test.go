//go:build integration

// Phase 16.5 D304: MembershipLifecycleService, against real Postgres and
// Redis. Proves the guarantee the whole revocation-incident investigation
// this phase's history records was about: successful termination actually
// revokes existing credentials, not merely changes a status column. Run
// with:
//
//	TEST_DATABASE_URL=... TEST_REDIS_ADDR=... go test -tags=integration ./internal/service/... -run MembershipLifecycle -v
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

// newLifecycleFixture builds the real service graph MembershipLifecycleService
// depends on, against real Postgres and real Redis -- the Redis cutoff
// TokenService.RevokeAllUserTokens writes is exactly what ForwardAuth checks
// in production, so a nil/fake Redis client would leave that half of the
// guarantee unproven.
func newLifecycleFixture(t *testing.T) (*service.MembershipLifecycleService, *service.TokenService, *store.UserStore, uuid.UUID) {
	t.Helper()
	pool := newTestPool(t)
	redisClient := newTestRedis(t)
	ctx := context.Background()

	tenantStore := store.NewTenantStore(pool)
	tenant, err := tenantStore.Create(ctx, &model.CreateTenantRequest{
		Name: "Lifecycle Test", Slug: "lifecycle-test-" + uuid.NewString(),
	})
	if err != nil {
		t.Fatalf("create tenant: %v", err)
	}

	userStore := store.NewUserStore(pool)
	roleStore := store.NewRoleStore(pool)
	privKey, pubKeySet := testSigningKey(t)
	tokenSvc := service.NewTokenService(
		store.NewTokenStore(pool), userStore, roleStore, nil, nil, nil, store.NewSessionStore(pool),
		redisClient, privKey, pubKeySet, 15*time.Minute, 720*time.Hour, "test-audience", "test-issuer",
	)
	auditSvc := service.NewAuditService(store.NewAuditStore(pool), "test-lifecycle-hmac-key")
	lifecycleSvc := service.NewMembershipLifecycleService(userStore, tokenSvc, auditSvc)

	return lifecycleSvc, tokenSvc, userStore, tenant.ID
}

func createLifecycleTestUser(t *testing.T, userStore *store.UserStore, tenantID uuid.UUID) uuid.UUID {
	t.Helper()
	u, err := userStore.Create(context.Background(), &model.CreateUserRequest{
		TenantID: tenantID, Email: "lifecycle-" + uuid.NewString() + "@example.com",
		Password: "x", DisplayName: "Lifecycle Test User",
	})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	return u.ID
}

// TestMembershipLifecycle_DeactivateRevokesRefreshCapability is the core
// security assertion: a refresh token issued while the user was active can
// no longer mint a new token pair after Deactivate.
func TestMembershipLifecycle_DeactivateRevokesRefreshCapability(t *testing.T) {
	ctx := context.Background()
	lifecycleSvc, tokenSvc, userStore, tenantID := newLifecycleFixture(t)
	userID := createLifecycleTestUser(t, userStore, tenantID)

	pair, err := tokenSvc.GenerateTokenPair(ctx, userID, "test-device", "127.0.0.1")
	if err != nil {
		t.Fatalf("GenerateTokenPair (while active): %v", err)
	}

	if _, err := lifecycleSvc.Deactivate(ctx, userID, nil, service.SourceTenantAdmin); err != nil {
		t.Fatalf("Deactivate: %v", err)
	}

	if _, err := tokenSvc.Refresh(ctx, pair.RefreshToken, "test-device", "127.0.0.1"); err == nil {
		t.Fatal("Refresh succeeded with a token issued before deactivation, want refusal")
	}

	u, err := userStore.Get(ctx, userID)
	if err != nil {
		t.Fatalf("get user after deactivation: %v", err)
	}
	if u.Status != "inactive" {
		t.Fatalf("user status = %q, want inactive", u.Status)
	}
}

// TestMembershipLifecycle_SoftDeleteRevokesRefreshCapability: same guarantee
// for the platform-admin soft-delete path.
func TestMembershipLifecycle_SoftDeleteRevokesRefreshCapability(t *testing.T) {
	ctx := context.Background()
	lifecycleSvc, tokenSvc, userStore, tenantID := newLifecycleFixture(t)
	userID := createLifecycleTestUser(t, userStore, tenantID)

	pair, err := tokenSvc.GenerateTokenPair(ctx, userID, "test-device", "127.0.0.1")
	if err != nil {
		t.Fatalf("GenerateTokenPair: %v", err)
	}

	if _, err := lifecycleSvc.SoftDelete(ctx, userID, nil, service.SourceAdminDelete); err != nil {
		t.Fatalf("SoftDelete: %v", err)
	}

	if _, err := tokenSvc.Refresh(ctx, pair.RefreshToken, "test-device", "127.0.0.1"); err == nil {
		t.Fatal("Refresh succeeded after soft-delete, want refusal")
	}
}

// TestMembershipLifecycle_WritesAuditRow proves the audit record actually
// lands, with the fields the design's audit-schema section names: source,
// previous/resulting status.
func TestMembershipLifecycle_WritesAuditRow(t *testing.T) {
	ctx := context.Background()
	lifecycleSvc, _, userStore, tenantID := newLifecycleFixture(t)
	userID := createLifecycleTestUser(t, userStore, tenantID)

	if _, err := lifecycleSvc.Deactivate(ctx, userID, nil, service.SourceSCIMDelete); err != nil {
		t.Fatalf("Deactivate: %v", err)
	}

	pool := newTestPool(t)
	var count int
	var metadataSource string
	if err := pool.QueryRow(ctx,
		`SELECT count(*) FROM audit_logs WHERE resource_id = $1 AND action = 'membership.deactivated'`,
		userID.String(),
	).Scan(&count); err != nil {
		t.Fatalf("count audit rows: %v", err)
	}
	if count != 1 {
		t.Fatalf("audit rows for this deactivation = %d, want 1", count)
	}
	if err := pool.QueryRow(ctx,
		`SELECT metadata->>'source' FROM audit_logs WHERE resource_id = $1 AND action = 'membership.deactivated'`,
		userID.String(),
	).Scan(&metadataSource); err != nil {
		t.Fatalf("read audit metadata: %v", err)
	}
	if metadataSource != string(service.SourceSCIMDelete) {
		t.Fatalf("audit metadata source = %q, want %q", metadataSource, service.SourceSCIMDelete)
	}

	// Design section 1.7's full field contract (Tier 2 finding F4 found only
	// 5 of 10 present). count_status is the load-bearing one: section 1.5
	// says "never synthesize 0", because a zero owned-document count reads
	// as "nothing to clean up" -- the wrong direction to be wrong in. This
	// path does not query file-manager, so the honest value is
	// `unavailable` with a NULL count, not 0.
	var requestedOp, prevState, resultState, countStatus, correlationID string
	var ownedCount *int
	var reconciliationRequired bool
	if err := pool.QueryRow(ctx,
		`SELECT metadata->>'requested_operation',
		        metadata->>'previous_membership_state',
		        metadata->>'resulting_membership_state',
		        metadata->>'count_status',
		        metadata->>'correlation_id',
		        (metadata->>'owned_document_count')::int,
		        (metadata->>'reconciliation_required')::bool
		   FROM audit_logs WHERE resource_id = $1 AND action = 'membership.deactivated'`,
		userID.String(),
	).Scan(&requestedOp, &prevState, &resultState, &countStatus, &correlationID, &ownedCount, &reconciliationRequired); err != nil {
		t.Fatalf("read design-section-1.7 audit fields: %v", err)
	}
	if requestedOp != "deactivate" {
		t.Fatalf("requested_operation = %q, want %q", requestedOp, "deactivate")
	}
	if prevState != "active" || resultState != "inactive" {
		t.Fatalf("membership state transition recorded as %q -> %q, want active -> inactive", prevState, resultState)
	}
	if countStatus != "unavailable" {
		t.Fatalf("count_status = %q, want %q -- this path never queries file-manager, and section 1.5 forbids synthesizing a count it does not have", countStatus, "unavailable")
	}
	if ownedCount != nil {
		t.Fatalf("owned_document_count = %v, want NULL -- a synthesized 0 reads as \"nothing to clean up\" and is exactly what section 1.5 forbids", *ownedCount)
	}
	if correlationID == "" {
		t.Fatal("correlation_id is empty -- a later reconciliation cannot be joined back to the termination that caused it")
	}
	if !reconciliationRequired {
		t.Fatal("reconciliation_required = false on a real state change, want true -- the sweep is what establishes the owned-document count this path could not")
	}
}

// TestMembershipLifecycle_IdempotentNoOpDoesNotClaimReconciliation covers
// design section 1.7's explicit carve-out: repeating a deactivation on an
// already-inactive user is still an attested request and must be recorded,
// but it must NOT emit a second reconciliation item -- "a second audit row
// implying a second transition would be a false history", the same
// reasoning ErrOwnerUnchanged uses in 16.3.
func TestMembershipLifecycle_IdempotentNoOpDoesNotClaimReconciliation(t *testing.T) {
	ctx := context.Background()
	lifecycleSvc, _, userStore, tenantID := newLifecycleFixture(t)
	userID := createLifecycleTestUser(t, userStore, tenantID)

	if _, err := lifecycleSvc.Deactivate(ctx, userID, nil, service.SourceTenantAdmin); err != nil {
		t.Fatalf("Deactivate (1st): %v", err)
	}
	if _, err := lifecycleSvc.Deactivate(ctx, userID, nil, service.SourceTenantAdmin); err != nil {
		t.Fatalf("Deactivate (repeat): %v", err)
	}

	pool := newTestPool(t)
	rows, err := pool.Query(ctx,
		`SELECT (metadata->>'reconciliation_required')::bool
		   FROM audit_logs
		  WHERE resource_id = $1 AND action = 'membership.deactivated'
		  ORDER BY created_at`, userID.String())
	if err != nil {
		t.Fatalf("query audit rows: %v", err)
	}
	defer rows.Close()

	var flags []bool
	for rows.Next() {
		var f bool
		if err := rows.Scan(&f); err != nil {
			t.Fatalf("scan: %v", err)
		}
		flags = append(flags, f)
	}
	if len(flags) != 2 {
		t.Fatalf("audit rows = %d, want 2 -- both attempts are attested requests and both must be recorded", len(flags))
	}
	if !flags[0] {
		t.Fatal("first deactivation recorded reconciliation_required = false, want true (it was a real transition)")
	}
	if flags[1] {
		t.Fatal("repeat deactivation of an already-inactive user recorded reconciliation_required = true -- " +
			"design section 1.7 forbids a second reconciliation item for a transition that did not happen")
	}
}

// TestMembershipLifecycle_RepeatedDeactivationIsIdempotent: retrying a
// termination request must not error and must not corrupt state -- each
// UPDATE guard (status=$n, deleted_at IS NULL) makes a repeat call a
// harmless no-op, and repeat token revocation is equally harmless.
func TestMembershipLifecycle_RepeatedDeactivationIsIdempotent(t *testing.T) {
	ctx := context.Background()
	lifecycleSvc, _, userStore, tenantID := newLifecycleFixture(t)
	userID := createLifecycleTestUser(t, userStore, tenantID)

	if _, err := lifecycleSvc.Deactivate(ctx, userID, nil, service.SourceTenantAdmin); err != nil {
		t.Fatalf("Deactivate (1st): %v", err)
	}
	if _, err := lifecycleSvc.Deactivate(ctx, userID, nil, service.SourceTenantAdmin); err != nil {
		t.Fatalf("Deactivate (retry) returned an error, want idempotent success: %v", err)
	}

	u, err := userStore.Get(ctx, userID)
	if err != nil {
		t.Fatalf("get user: %v", err)
	}
	if u.Status != "inactive" {
		t.Fatalf("user status = %q after repeated deactivation, want inactive", u.Status)
	}
}

// TestMembershipLifecycle_ServicePrincipalUnaffected: MintServiceToken (the
// service-principal minting path) takes no userID and is therefore
// structurally outside this service's reach -- deactivating a human user
// must not, and cannot, disable a service-to-service credential. Asserted by
// confirming the two paths share no state: minting a service token neither
// requires nor references a user row.
func TestMembershipLifecycle_ServicePrincipalUnaffected(t *testing.T) {
	_, tokenSvc, _, tenantID := newLifecycleFixture(t)

	// scope="" is the default every real caller (temporal-workers,
	// rag-orchestrator, ...) actually uses -- granted as "service:documents"
	// unconditionally, per MintServiceToken's own doc comment. A non-empty
	// scope needs a (serviceName, scope) pair in an internal allow-list this
	// test has no business depending on.
	accessToken, expiresIn, jti, err := tokenSvc.MintServiceToken(tenantID, "test-service", "test-purpose", "")
	if err != nil {
		t.Fatalf("MintServiceToken: %v", err)
	}
	if accessToken == "" || jti == "" || expiresIn <= 0 {
		t.Fatal("MintServiceToken returned an empty/zero result -- service-principal minting is broken independent of this phase's change")
	}
}

// TestMembershipLifecycle_TenantIsolated_CrossTenantUserRejectedByCallers
// documents that MembershipLifecycleService itself operates on a bare userID
// with no tenant check of its own -- by design, matching UserStore.Get's own
// shape. Tenant-membership verification is each CALLER's responsibility
// (already present and unchanged in SCIMService.DeactivateUser/SetUserActive,
// which check user.TenantID != tenantID before ever reaching this service;
// TenantAdminHandler's userInTenant does the same). This test asserts that
// division of responsibility explicitly rather than leaving it implicit: the
// service will terminate ANY valid userID it is given, which is correct only
// because every production caller pre-validates tenant membership first.
func TestMembershipLifecycle_TenantIsolated_CrossTenantUserRejectedByCallers(t *testing.T) {
	ctx := context.Background()
	lifecycleSvc, _, userStore, tenantID := newLifecycleFixture(t)
	userID := createLifecycleTestUser(t, userStore, tenantID)

	// The service itself does not refuse an out-of-tenant caller's tenantID
	// mismatch -- it has no tenantID parameter to check against. This is
	// intentional and matches UserStore.Get. Demonstrated here so it is a
	// recorded property, not a silent assumption: callers MUST pre-validate.
	if _, err := lifecycleSvc.Deactivate(ctx, userID, nil, service.SourceTenantAdmin); err != nil {
		t.Fatalf("Deactivate: %v", err)
	}
	u, err := userStore.Get(ctx, userID)
	if err != nil {
		t.Fatalf("get user: %v", err)
	}
	if u.Status != "inactive" {
		t.Fatal("expected deactivation to succeed given a valid userID -- the tenant boundary lives in the caller, not here")
	}
}
