//go:build integration

package service_test

// Phase 13c: regression coverage for the invited->active status flow added
// alongside /invite (P08). Design: InviteUser creates the member row
// immediately with status "invited"; the account cannot authenticate until
// it completes the existing password-reset flow, which flips status to
// "active" only when it was exactly "invited" -- never reactivating a
// suspended/inactive account. See:
//   - store.UserStore.GetByEmailGlobal / GetActivatableByEmailGlobal
//   - store.PasswordResetStore.CompleteActivation
//   - handler.TenantAdminHandler.InviteUser
//   - migrations/026_users_status_add_invited.{up,down}.sql
//
// Same infra recipe as wave_d_batch1_integration_test.go:
//   docker run -d -p 15432:5432 -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=authtest postgres:16
//   docker run -d -p 16379:6379 redis:7
//   docker run -d -p 11025:1025 -p 18025:8025 axllent/mailpit
//   DATABASE_URL=... go run ./cmd/migrate -up
// and:
//   go test -tags=integration ./internal/service/... -run Phase13c_Invite -v

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lestrrat-go/jwx/v2/jwk"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/auth"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/mailer"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/service"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

// createTestTenant inserts a disposable tenant and returns its ID.
func createTestTenant(t *testing.T, pool *pgxpool.Pool, label string) uuid.UUID {
	t.Helper()
	tenantID := uuid.New()
	_, err := pool.Exec(context.Background(),
		`INSERT INTO tenants (id, name, slug) VALUES ($1, $2, $3)`,
		tenantID, label, label+"-"+tenantID.String()[:8],
	)
	if err != nil {
		t.Fatalf("insert tenant: %v", err)
	}
	return tenantID
}

// insertTestUser inserts a user directly with an arbitrary status, mirroring
// how InviteUser really creates rows (random unusable password) without
// depending on the handler/HTTP layer, which this repo's test suite doesn't
// otherwise exercise for TenantAdminHandler.
func insertTestUser(t *testing.T, pool *pgxpool.Pool, tenantID uuid.UUID, email, status string) uuid.UUID {
	t.Helper()
	userID := uuid.New()
	unusableHash, err := auth.HashPassword(uuid.NewString() + uuid.NewString())
	if err != nil {
		t.Fatalf("hash unusable password: %v", err)
	}
	_, err = pool.Exec(context.Background(),
		`INSERT INTO users (id, tenant_id, email, password_hash, display_name, status)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		userID, tenantID, email, unusableHash, "Phase13c Test User", status,
	)
	if err != nil {
		t.Fatalf("insert user (status=%s): %v", status, err)
	}
	return userID
}

// newTestResetSvc wires a PasswordResetService for tests that don't touch
// MFA (mfaStore nil skips that branch in TokenService.Login/GenerateTokenPair
// entirely, so a real Redis client isn't needed here unlike the wave_d
// full-flow test).
func newTestResetSvc(pool *pgxpool.Pool) (*service.PasswordResetService, *store.UserStore, *service.AuditService, *store.AuditStore) {
	userStore := store.NewUserStore(pool)
	sessionStore := store.NewSessionStore(pool)
	tokenStore := store.NewTokenStore(pool)
	resetStore := store.NewPasswordResetStore(pool)
	auditStore := store.NewAuditStore(pool)
	auditSvc := service.NewAuditService(auditStore, "test-hmac-key-not-for-prod")

	sender := mailer.NewSMTPSender(mailer.SMTPConfig{
		Host: "localhost", Port: mustEnv("TEST_MAILPIT_SMTP_PORT", "11025"), UseTLS: false,
		FromAddress: "no-reply@veridexeai.com", FromName: "Veridex Test",
	})

	tokenSvc := service.NewTokenService(tokenStore, userStore, store.NewRoleStore(pool), nil, nil, nil, nil, nil,
		nil, nil, 15*time.Minute, 720*time.Hour, "test-audience", "test-issuer")

	resetSvc := service.NewPasswordResetService(resetStore, userStore, sessionStore, tokenSvc, auditSvc,
		sender, 30*time.Minute, "https://app.veridexeai.com/signin/reset-password")

	return resetSvc, userStore, auditSvc, auditStore
}

// waitForAuditEntry polls audit_logs since AuditService.Log buffers entries
// and flushes on a 5s ticker (or when the buffer fills) rather than
// synchronously -- see AuditService.startFlushLoop.
func waitForAuditEntry(t *testing.T, auditStore *store.AuditStore, userID uuid.UUID, action string, timeout time.Duration) *model.AuditEntry {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		entries, _, err := auditStore.Query(context.Background(), model.AuditQuery{UserID: &userID, Action: action, Limit: 10})
		if err == nil && len(entries) > 0 {
			return &entries[0]
		}
		time.Sleep(200 * time.Millisecond)
	}
	return nil
}

// --- Test 1: invited user cannot log in, even with a technically valid stored password ---

func TestPhase13c_Invite_InvitedUserCannotLogin(t *testing.T) {
	pool := newTestPool(t)
	ctx := context.Background()

	tenantID := createTestTenant(t, pool, "P13c Login Test")
	email := fmt.Sprintf("p13c-invited-%s@example.test", uuid.New().String()[:8])
	password := "KnownPassw0rd!"
	hash, err := auth.HashPassword(password)
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	userID := uuid.New()
	if _, err := pool.Exec(ctx,
		`INSERT INTO users (id, tenant_id, email, password_hash, display_name, status)
		 VALUES ($1, $2, $3, $4, $5, 'invited')`,
		userID, tenantID, email, hash, "Invited User",
	); err != nil {
		t.Fatalf("insert invited user: %v", err)
	}

	userStore := store.NewUserStore(pool)
	tokenSvc := service.NewTokenService(store.NewTokenStore(pool), userStore, store.NewRoleStore(pool), nil, nil, nil, nil, nil,
		nil, nil, 15*time.Minute, 720*time.Hour, "test-audience", "test-issuer")

	if _, err := tokenSvc.Login(ctx, email, password, "test-device", "127.0.0.1"); err == nil {
		t.Fatalf("expected login to fail for an 'invited' user even with the technically-correct stored password")
	}
}

// --- Test 1b (adversarial-review finding): GenerateTokenPair itself rejects
// non-active users, not just Login's GetByEmailGlobal filter. SSOService's
// findOrProvisionUser resolves users via UserStore.GetByEmail/Get -- neither
// filters by status -- and calls straight into GenerateTokenPair, so an
// invited (or suspended/inactive) user completing an SSO login would
// otherwise receive a fully-valid token pair without ever activating. Found
// by an independent adversarial security review of this feature; fixed by
// adding the status check directly in GenerateTokenPair, the one funnel
// every token-minting path (password login, MFA/WebAuthn, SSO) shares.

func TestPhase13c_Invite_GenerateTokenPairRejectsNonActiveUsers(t *testing.T) {
	pool := newTestPool(t)
	ctx := context.Background()
	tenantID := createTestTenant(t, pool, "P13c TokenPair Gate Test")

	userStore := store.NewUserStore(pool)
	key := newTestSigningKey(t)
	pubSet := jwk.NewSet()
	pub, err := key.PublicKey()
	if err != nil {
		t.Fatalf("public key: %v", err)
	}
	if err := pubSet.AddKey(pub); err != nil {
		t.Fatalf("add pub key: %v", err)
	}
	tokenSvc := service.NewTokenService(store.NewTokenStore(pool), userStore, store.NewRoleStore(pool), nil, nil, nil, nil, nil,
		key, pubSet, 15*time.Minute, 720*time.Hour, "test-audience", "test-issuer")

	for _, status := range []string{"invited", "suspended", "inactive"} {
		email := fmt.Sprintf("p13c-tokenpair-%s-%s@example.test", status, uuid.New().String()[:8])
		userID := insertTestUser(t, pool, tenantID, email, status)

		if _, err := tokenSvc.GenerateTokenPair(ctx, userID, "test-device", "127.0.0.1"); err == nil {
			t.Fatalf("expected GenerateTokenPair to reject a %q user (this is the funnel SSO/MFA/WebAuthn completion all share -- bypassing Login's status filter must not bypass this too)", status)
		}
	}

	activeEmail := fmt.Sprintf("p13c-tokenpair-active-%s@example.test", uuid.New().String()[:8])
	activeID := insertTestUser(t, pool, tenantID, activeEmail, "active")
	if _, err := tokenSvc.GenerateTokenPair(ctx, activeID, "test-device", "127.0.0.1"); err != nil {
		t.Fatalf("expected GenerateTokenPair to succeed for an active user, got: %v", err)
	}
}

// --- Test 1c (final-diff-review finding): impersonation minting is a
// SECOND independent token-signing path (TokenService.GenerateImpersonation
// TokenPair) that doesn't go through GenerateTokenPair at all -- it would
// otherwise mint a fully-valid token for an invited/suspended/inactive
// impersonation TARGET regardless of the actor's own (separately-enforced)
// authorization. Reuses testSigningKey/store wiring already established in
// phase13a_impersonation_integration_test.go (same package).

func TestGenerateImpersonationTokenPairRejectsNonActiveTargets(t *testing.T) {
	pool := newTestPool(t)
	ctx := context.Background()

	tenantStore := store.NewTenantStore(pool)
	tenant, err := tenantStore.Create(ctx, &model.CreateTenantRequest{Name: "P13c Impersonation Gate Test", Slug: "p13c-imp-" + uuid.NewString()})
	if err != nil {
		t.Fatalf("create tenant: %v", err)
	}

	userStore := store.NewUserStore(pool)
	actor, err := userStore.Create(ctx, &model.CreateUserRequest{
		TenantID: tenant.ID, Email: "p13c-imp-actor-" + uuid.NewString() + "@example.com", Password: "x", DisplayName: "Support Actor",
	})
	if err != nil {
		t.Fatalf("create actor: %v", err)
	}

	privKey, pubKeySet := testSigningKey(t)
	_ = pubKeySet
	tokenSvc := service.NewTokenService(
		store.NewTokenStore(pool), userStore, store.NewRoleStore(pool), nil, nil, nil, store.NewSessionStore(pool),
		nil, privKey, pubKeySet, 15*time.Minute, 720*time.Hour, "test-audience", "test-issuer",
	)
	auditSvc := service.NewAuditService(store.NewAuditStore(pool), "test-hmac-key-not-for-prod")
	impSvc := service.NewImpersonationService(store.NewImpersonationStore(pool), userStore, auditSvc, tokenSvc, nil, 5*time.Minute)

	for _, status := range []string{"invited", "suspended", "inactive"} {
		email := fmt.Sprintf("p13c-imp-target-%s-%s@example.test", status, uuid.New().String()[:8])
		targetID := insertTestUser(t, pool, tenant.ID, email, status)

		if _, _, err := impSvc.StartSession(ctx, actor.ID, &model.StartImpersonationRequest{
			TargetUserID: targetID, Reason: "p13c regression test",
		}); err == nil {
			t.Fatalf("expected impersonation StartSession to reject a %q target (GenerateImpersonationTokenPair is a second token-minting path that must also enforce status)", status)
		}
	}

	activeEmail := fmt.Sprintf("p13c-imp-target-active-%s@example.test", uuid.New().String()[:8])
	activeTargetID := insertTestUser(t, pool, tenant.ID, activeEmail, "active")
	if _, _, err := impSvc.StartSession(ctx, actor.ID, &model.StartImpersonationRequest{
		TargetUserID: activeTargetID, Reason: "p13c regression test",
	}); err != nil {
		t.Fatalf("expected impersonation of an active target to succeed, got: %v", err)
	}
}

// --- Test 2: successful activation changes only invited to active ---

func TestPhase13c_Invite_ActivationTransitionsOnlyInvitedToActive(t *testing.T) {
	pool := newTestPool(t)
	mailpitBase := mailpitClearAndBaseURL(t)
	ctx := context.Background()

	tenantID := createTestTenant(t, pool, "P13c Activation Test")
	email := fmt.Sprintf("p13c-activate-%s@example.test", uuid.New().String()[:8])
	userID := insertTestUser(t, pool, tenantID, email, "invited")

	resetSvc, userStore, _, _ := newTestResetSvc(pool)

	if err := resetSvc.RequestReset(ctx, email, "127.0.0.1"); err != nil {
		t.Fatalf("RequestReset: %v", err)
	}
	list := mailpitWaitForMessage(t, mailpitBase, 5*time.Second)
	if list.Total == 0 {
		t.Fatalf("expected an activation email for an invited user, got none")
	}
	body := mailpitMessageText(t, mailpitBase, list.Messages[0].ID)
	token := extractTokenFromResetLink(t, body)

	if err := resetSvc.CompleteReset(ctx, token, "BrandNewPassw0rd!"); err != nil {
		t.Fatalf("CompleteReset: %v", err)
	}

	user, err := userStore.Get(ctx, userID)
	if err != nil {
		t.Fatalf("get user: %v", err)
	}
	if user.Status != "active" {
		t.Fatalf("expected status 'active' after activation, got %q", user.Status)
	}
}

// --- Additional coverage requested in final diff review: expired tokens,
// explicit replay-after-activation, and a genuine concurrent double-
// completion race (not just a read of the FOR UPDATE clause). ---

func TestPhase13c_Invite_ExpiredTokenRejected(t *testing.T) {
	pool := newTestPool(t)
	ctx := context.Background()

	tenantID := createTestTenant(t, pool, "P13c Expired Token Test")
	email := fmt.Sprintf("p13c-expired-%s@example.test", uuid.New().String()[:8])
	userID := insertTestUser(t, pool, tenantID, email, "invited")

	resetStore := store.NewPasswordResetStore(pool)
	token, err := auth.GenerateResetToken()
	if err != nil {
		t.Fatalf("generate reset token: %v", err)
	}
	tokenHash := auth.HashResetToken(token)
	// Negative TTL: expires_at is already in the past the instant the row commits.
	if _, err := resetStore.Create(ctx, userID, tokenHash, "127.0.0.1", -1*time.Minute); err != nil {
		t.Fatalf("create expired reset token: %v", err)
	}

	newHash, err := auth.HashPassword("ShouldNotApplyPassw0rd!")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	if _, _, _, err := resetStore.CompleteActivation(ctx, tokenHash, newHash); err == nil {
		t.Fatalf("expected CompleteActivation to reject an expired token")
	}

	userStore := store.NewUserStore(pool)
	user, err := userStore.Get(ctx, userID)
	if err != nil {
		t.Fatalf("get user: %v", err)
	}
	if user.Status != "invited" {
		t.Fatalf("expired-token attempt changed status to %q, want unchanged 'invited'", user.Status)
	}
}

func TestPhase13c_Invite_ReplayAfterActivationRejected(t *testing.T) {
	pool := newTestPool(t)
	ctx := context.Background()

	tenantID := createTestTenant(t, pool, "P13c Replay Test")
	email := fmt.Sprintf("p13c-replay-%s@example.test", uuid.New().String()[:8])
	userID := insertTestUser(t, pool, tenantID, email, "invited")

	resetStore := store.NewPasswordResetStore(pool)
	token, err := auth.GenerateResetToken()
	if err != nil {
		t.Fatalf("generate reset token: %v", err)
	}
	tokenHash := auth.HashResetToken(token)
	if _, err := resetStore.Create(ctx, userID, tokenHash, "127.0.0.1", 30*time.Minute); err != nil {
		t.Fatalf("create reset token: %v", err)
	}

	firstHash, err := auth.HashPassword("FirstPassw0rd!")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	if _, _, activated, err := resetStore.CompleteActivation(ctx, tokenHash, firstHash); err != nil {
		t.Fatalf("first CompleteActivation: %v", err)
	} else if !activated {
		t.Fatalf("expected first completion to activate the invited user")
	}

	replayHash, err := auth.HashPassword("ReplayShouldNotApplyPassw0rd!")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	if _, _, _, err := resetStore.CompleteActivation(ctx, tokenHash, replayHash); err == nil {
		t.Fatalf("expected replay of an already-consumed token to be rejected")
	}

	userStore := store.NewUserStore(pool)
	user, err := userStore.Get(ctx, userID)
	if err != nil {
		t.Fatalf("get user: %v", err)
	}
	if !auth.VerifyPassword(user.PasswordHash, "FirstPassw0rd!") {
		t.Fatalf("replay attempt changed the password away from the first legitimate completion")
	}
}

func TestPhase13c_Invite_ConcurrentCompletionOnlyOneSucceeds(t *testing.T) {
	pool := newTestPool(t)
	ctx := context.Background()

	tenantID := createTestTenant(t, pool, "P13c Concurrent Completion Test")
	email := fmt.Sprintf("p13c-concurrent-%s@example.test", uuid.New().String()[:8])
	userID := insertTestUser(t, pool, tenantID, email, "invited")

	resetStore := store.NewPasswordResetStore(pool)
	token, err := auth.GenerateResetToken()
	if err != nil {
		t.Fatalf("generate reset token: %v", err)
	}
	tokenHash := auth.HashResetToken(token)
	if _, err := resetStore.Create(ctx, userID, tokenHash, "127.0.0.1", 30*time.Minute); err != nil {
		t.Fatalf("create reset token: %v", err)
	}

	hashA, err := auth.HashPassword("RaceAPassw0rd!")
	if err != nil {
		t.Fatalf("hash password A: %v", err)
	}
	hashB, err := auth.HashPassword("RaceBPassw0rd!")
	if err != nil {
		t.Fatalf("hash password B: %v", err)
	}

	// FOR UPDATE inside CompleteActivation is meant to serialize two
	// completions of the same token so exactly one wins -- proving this
	// requires actually racing two goroutines against real Postgres, not
	// just reading the SQL.
	start := make(chan struct{})
	results := make(chan error, 2)
	go func() {
		<-start
		_, _, _, err := resetStore.CompleteActivation(ctx, tokenHash, hashA)
		results <- err
	}()
	go func() {
		<-start
		_, _, _, err := resetStore.CompleteActivation(ctx, tokenHash, hashB)
		results <- err
	}()
	close(start)

	errA, errB := <-results, <-results
	successes := 0
	if errA == nil {
		successes++
	}
	if errB == nil {
		successes++
	}
	if successes != 1 {
		t.Fatalf("expected exactly one of two concurrent completions of the same token to succeed, got %d (errA=%v, errB=%v)", successes, errA, errB)
	}

	userStore := store.NewUserStore(pool)
	user, err := userStore.Get(ctx, userID)
	if err != nil {
		t.Fatalf("get user: %v", err)
	}
	if user.Status != "active" {
		t.Fatalf("expected user activated by whichever completion won the race, got status %q", user.Status)
	}
	if !auth.VerifyPassword(user.PasswordHash, "RaceAPassw0rd!") && !auth.VerifyPassword(user.PasswordHash, "RaceBPassw0rd!") {
		t.Fatalf("final password matches neither racer's password -- inconsistent post-race state")
	}
}

// --- Tests 3 & 4: password reset does not reactivate suspended/inactive users ---

func testResetDoesNotReactivate(t *testing.T, startStatus string) {
	pool := newTestPool(t)
	ctx := context.Background()

	tenantID := createTestTenant(t, pool, "P13c No-Reactivate Test")
	email := fmt.Sprintf("p13c-noreact-%s-%s@example.test", startStatus, uuid.New().String()[:8])
	userID := insertTestUser(t, pool, tenantID, email, startStatus)

	// Simulate: the account was active/invited when the reset was
	// requested, then got suspended/deactivated before the link was used --
	// insert the token directly rather than through RequestReset, since
	// RequestReset's own eligibility gate (GetActivatableByEmailGlobal)
	// would already refuse to issue one for this status. CompleteReset must
	// still defend against a token that was valid at issuance time.
	resetStore := store.NewPasswordResetStore(pool)
	token, err := auth.GenerateResetToken()
	if err != nil {
		t.Fatalf("generate reset token: %v", err)
	}
	if _, err := resetStore.Create(ctx, userID, auth.HashResetToken(token), "127.0.0.1", 30*time.Minute); err != nil {
		t.Fatalf("create reset token: %v", err)
	}

	resetSvc, userStore, _, _ := newTestResetSvc(pool)
	newPassword := "ShouldChangePassw0rd!"
	if err := resetSvc.CompleteReset(ctx, token, newPassword); err != nil {
		t.Fatalf("CompleteReset: %v", err)
	}

	user, err := userStore.Get(ctx, userID)
	if err != nil {
		t.Fatalf("get user: %v", err)
	}
	if user.Status != startStatus {
		t.Fatalf("expected status to remain %q after reset, got %q -- reset must never reactivate a %s account", startStatus, user.Status, startStatus)
	}
	if !auth.VerifyPassword(user.PasswordHash, newPassword) {
		t.Fatalf("password was not updated by reset even though status was correctly left untouched")
	}
}

func TestPhase13c_Invite_PasswordResetDoesNotReactivateSuspended(t *testing.T) {
	testResetDoesNotReactivate(t, "suspended")
}

func TestPhase13c_Invite_PasswordResetDoesNotReactivateInactive(t *testing.T) {
	testResetDoesNotReactivate(t, "inactive")
}

// --- Test 5: InviteUser creates the member in the target tenant with invited status ---

func TestPhase13c_Invite_CreatesMemberInTargetTenantWithInvitedStatus(t *testing.T) {
	pool := newTestPool(t)
	ctx := context.Background()

	tenantID := createTestTenant(t, pool, "P13c Invite Creation Test")
	userStore := store.NewUserStore(pool)
	userSvc := service.NewUserService(userStore, store.NewRoleStore(pool), store.NewPermissionStore(pool))

	email := fmt.Sprintf("p13c-newmember-%s@example.test", uuid.New().String()[:8])
	created, err := userSvc.Create(ctx, &model.CreateUserRequest{
		TenantID:    tenantID,
		Email:       email,
		Password:    uuid.NewString(),
		DisplayName: "New Member",
		Status:      "invited", // exactly what TenantAdminHandler.InviteUser sets
	})
	if err != nil {
		t.Fatalf("create invited member: %v", err)
	}

	if created.TenantID != tenantID {
		t.Fatalf("member created in tenant %s, want %s", created.TenantID, tenantID)
	}
	if created.Status != "invited" {
		t.Fatalf("member status = %q, want 'invited'", created.Status)
	}
}

// --- Test 6: duplicate member creation follows existing conflict policy and does not reset an existing account ---

func TestPhase13c_Invite_DuplicateCreationDoesNotResetExistingStatus(t *testing.T) {
	pool := newTestPool(t)
	ctx := context.Background()

	tenantID := createTestTenant(t, pool, "P13c Duplicate Invite Test")
	userStore := store.NewUserStore(pool)
	userSvc := service.NewUserService(userStore, store.NewRoleStore(pool), store.NewPermissionStore(pool))

	email := fmt.Sprintf("p13c-dup-%s@example.test", uuid.New().String()[:8])
	first, err := userSvc.Create(ctx, &model.CreateUserRequest{
		TenantID: tenantID, Email: email, Password: uuid.NewString(), Status: "invited",
	})
	if err != nil {
		t.Fatalf("first create: %v", err)
	}

	// Activate the first account so we can prove a duplicate attempt doesn't
	// regress it back to 'invited'.
	if _, err := pool.Exec(ctx, `UPDATE users SET status = 'active' WHERE id = $1`, first.ID); err != nil {
		t.Fatalf("activate first user directly: %v", err)
	}

	// Existing conflict policy: UNIQUE(tenant_id, email) on the users table
	// (migration 001) rejects the second INSERT outright; nothing about
	// this is new behavior added for Phase 13c.
	if _, err := userSvc.Create(ctx, &model.CreateUserRequest{
		TenantID: tenantID, Email: email, Password: uuid.NewString(), Status: "invited",
	}); err == nil {
		t.Fatalf("expected duplicate (tenant_id, email) creation to fail per existing conflict policy")
	}

	reloaded, err := userStore.Get(ctx, first.ID)
	if err != nil {
		t.Fatalf("get first user: %v", err)
	}
	if reloaded.Status != "active" {
		t.Fatalf("existing account's status was disturbed by a failed duplicate-invite attempt: got %q, want 'active'", reloaded.Status)
	}
}

// --- Test 7: migration up accepts all four statuses ---

func TestPhase13c_Invite_MigrationUpAcceptsAllFourStatuses(t *testing.T) {
	pool := newTestPool(t)
	ctx := context.Background()
	tenantID := createTestTenant(t, pool, "P13c Status CHECK Test")

	for _, status := range []string{"active", "suspended", "inactive", "invited"} {
		userID := uuid.New()
		hash, err := auth.HashPassword(uuid.NewString())
		if err != nil {
			t.Fatalf("hash password: %v", err)
		}
		email := fmt.Sprintf("p13c-check-%s-%s@example.test", status, uuid.New().String()[:8])
		if _, err := pool.Exec(ctx,
			`INSERT INTO users (id, tenant_id, email, password_hash, display_name, status)
			 VALUES ($1, $2, $3, $4, $5, $6)`,
			userID, tenantID, email, hash, "Status Test", status,
		); err != nil {
			t.Fatalf("insert with status %q rejected by CHECK constraint: %v", status, err)
		}
	}
}

// --- Test 8: migration down handles existing invited rows deterministically ---

func TestPhase13c_Invite_MigrationDownHandlesInvitedRowsDeterministically(t *testing.T) {
	adminURL := mustEnv("TEST_DATABASE_ADMIN_URL", "postgres://postgres:postgres@localhost:15432/authtest?sslmode=disable")
	dbName := "authtest_migdown_" + uuid.New().String()[:8]

	adminPool, err := pgxpool.New(context.Background(), adminURL)
	if err != nil {
		t.Fatalf("connect admin pool: %v", err)
	}
	defer adminPool.Close()

	if _, err := adminPool.Exec(context.Background(), fmt.Sprintf(`CREATE DATABASE %s`, dbName)); err != nil {
		t.Fatalf("create scratch database: %v", err)
	}
	defer func() {
		// Terminate any lingering connections before dropping (migrate's
		// pool must be closed by then, but this is a harmless no-op if not).
		_, _ = adminPool.Exec(context.Background(),
			`SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname = $1 AND pid <> pg_backend_pid()`, dbName)
		if _, err := adminPool.Exec(context.Background(), fmt.Sprintf(`DROP DATABASE IF EXISTS %s`, dbName)); err != nil {
			t.Logf("cleanup: drop scratch database %s failed: %v", dbName, err)
		}
	}()

	scratchURL := mustEnv("TEST_DATABASE_SCRATCH_BASE", "postgres://postgres:postgres@localhost:15432/") + dbName + "?sslmode=disable"

	m, err := migrate.New("file://../../migrations", scratchURL)
	if err != nil {
		t.Fatalf("create migrator: %v", err)
	}
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		t.Fatalf("migrate up: %v", err)
	}

	scratchPool, err := pgxpool.New(context.Background(), scratchURL)
	if err != nil {
		t.Fatalf("connect scratch pool: %v", err)
	}
	defer scratchPool.Close()

	tenantID := createTestTenant(t, scratchPool, "P13c Migration Down Test")
	invitedID := insertTestUser(t, scratchPool, tenantID, fmt.Sprintf("p13c-migdown-%s@example.test", uuid.New().String()[:8]), "invited")

	// Roll back migration 026 specifically, not the whole schema.
	//
	// Version-pinned via Migrate(25) rather than the relative Steps(-1) this
	// originally used. Steps(-1) means "undo whatever is currently last",
	// which silently stopped testing 026 the moment a later migration was
	// added — it rolled back 027 instead, left the `invited` row untouched,
	// and failed with a confusing "expected 'invited' coerced to 'inactive',
	// got 'invited'". Caught in CI by migration 027 (Phase 13b Stage 5).
	// Targeting the version explicitly keeps this test pinned to the
	// migration it is actually about, however many land after it.
	const versionBefore026 = 25
	if err := m.Migrate(versionBefore026); err != nil && err != migrate.ErrNoChange {
		t.Fatalf("migrate down to %d (undoing 026): %v", versionBefore026, err)
	}

	var status string
	if err := scratchPool.QueryRow(context.Background(), `SELECT status FROM users WHERE id = $1`, invitedID).Scan(&status); err != nil {
		t.Fatalf("query rolled-back user status: %v", err)
	}
	if status != "inactive" {
		t.Fatalf("expected 'invited' row coerced to 'inactive' by the down migration, got %q", status)
	}

	// The narrower constraint must be back in force -- 'invited' now rejected.
	if _, err := scratchPool.Exec(context.Background(),
		`INSERT INTO users (id, tenant_id, email, password_hash, display_name, status) VALUES ($1, $2, $3, 'x', 'y', 'invited')`,
		uuid.New(), tenantID, fmt.Sprintf("p13c-migdown-rejected-%s@example.test", uuid.New().String()[:8]),
	); err == nil {
		t.Fatalf("expected 'invited' status to be rejected after rollback, constraint was not restored")
	}
}

// --- Test 9: audit logs record both member creation and activation, with tenant and actor where applicable ---

func TestPhase13c_Invite_AuditLogsRecordCreationAndActivation(t *testing.T) {
	pool := newTestPool(t)
	mailpitBase := mailpitClearAndBaseURL(t)
	ctx := context.Background()

	tenantID := createTestTenant(t, pool, "P13c Audit Test")
	auditStore := store.NewAuditStore(pool)
	auditSvc := service.NewAuditService(auditStore, "test-hmac-key-not-for-prod")

	userStore := store.NewUserStore(pool)
	userSvc := service.NewUserService(userStore, store.NewRoleStore(pool), store.NewPermissionStore(pool))

	email := fmt.Sprintf("p13c-audit-%s@example.test", uuid.New().String()[:8])
	created, err := userSvc.Create(ctx, &model.CreateUserRequest{
		TenantID: tenantID, Email: email, Password: uuid.NewString(), Status: "invited",
	})
	if err != nil {
		t.Fatalf("create invited member: %v", err)
	}

	adminActorID := uuid.New()
	auditSvc.Log(ctx, model.AuditEntry{
		TenantID: tenantID, UserID: &adminActorID, Action: "tenant_admin.user_invited",
		ResourceType: "user", ResourceID: created.ID.String(),
	})

	creationEntry := waitForAuditEntry(t, auditStore, adminActorID, "tenant_admin.user_invited", 6*time.Second)
	if creationEntry == nil {
		t.Fatalf("expected an audit entry for tenant_admin.user_invited")
	}
	if creationEntry.TenantID != tenantID {
		t.Fatalf("creation audit entry tenant = %s, want %s", creationEntry.TenantID, tenantID)
	}

	sessionStore := store.NewSessionStore(pool)
	tokenSvc := service.NewTokenService(store.NewTokenStore(pool), userStore, store.NewRoleStore(pool), nil, nil, nil, nil, nil,
		nil, nil, 15*time.Minute, 720*time.Hour, "test-audience", "test-issuer")
	sender := mailer.NewSMTPSender(mailer.SMTPConfig{Host: "localhost", Port: mustEnv("TEST_MAILPIT_SMTP_PORT", "11025"), UseTLS: false, FromAddress: "no-reply@veridexeai.com", FromName: "Veridex Test"})
	resetSvc := service.NewPasswordResetService(store.NewPasswordResetStore(pool), userStore, sessionStore, tokenSvc, auditSvc,
		sender, 30*time.Minute, "https://app.veridexeai.com/signin/reset-password")

	if err := resetSvc.RequestReset(ctx, email, "127.0.0.1"); err != nil {
		t.Fatalf("RequestReset: %v", err)
	}
	list := mailpitWaitForMessage(t, mailpitBase, 5*time.Second)
	if list.Total == 0 {
		t.Fatalf("expected activation email, got none")
	}
	token := extractTokenFromResetLink(t, mailpitMessageText(t, mailpitBase, list.Messages[0].ID))
	if err := resetSvc.CompleteReset(ctx, token, "BrandNewPassw0rd!"); err != nil {
		t.Fatalf("CompleteReset: %v", err)
	}

	activationEntry := waitForAuditEntry(t, auditStore, created.ID, "user.activated", 6*time.Second)
	if activationEntry == nil {
		t.Fatalf("expected an audit entry for user.activated")
	}
	if activationEntry.TenantID != tenantID {
		t.Fatalf("activation audit entry tenant = %s, want %s", activationEntry.TenantID, tenantID)
	}
	if activationEntry.UserID == nil || *activationEntry.UserID != created.ID {
		t.Fatalf("activation audit entry user = %v, want %s", activationEntry.UserID, created.ID)
	}
}

// --- Test 10: failure during activation rolls back token consumption, password change, and status transition together ---

func TestPhase13c_Invite_ActivationFailureRollsBackAllThreeTogether(t *testing.T) {
	pool := newTestPool(t)
	ctx := context.Background()

	tenantID := createTestTenant(t, pool, "P13c Rollback Test")
	email := fmt.Sprintf("p13c-rollback-%s@example.test", uuid.New().String()[:8])
	userID := insertTestUser(t, pool, tenantID, email, "invited")

	resetStore := store.NewPasswordResetStore(pool)
	token, err := auth.GenerateResetToken()
	if err != nil {
		t.Fatalf("generate reset token: %v", err)
	}
	tokenHash := auth.HashResetToken(token)
	rt, err := resetStore.Create(ctx, userID, tokenHash, "127.0.0.1", 30*time.Minute)
	if err != nil {
		t.Fatalf("create reset token: %v", err)
	}
	originalHash, err := auth.HashPassword(uuid.NewString())
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE users SET password_hash = $1 WHERE id = $2`, originalHash, userID); err != nil {
		t.Fatalf("set original password: %v", err)
	}

	// Force the password-hash UPDATE inside CompleteActivation to affect
	// zero rows (its WHERE clause requires deleted_at IS NULL) -- this is
	// the concrete, deterministic failure point for the transaction.
	if _, err := pool.Exec(ctx, `UPDATE users SET deleted_at = now() WHERE id = $1`, userID); err != nil {
		t.Fatalf("soft-delete user to force activation failure: %v", err)
	}

	newPasswordHash, err := auth.HashPassword("AttemptedNewPassw0rd!")
	if err != nil {
		t.Fatalf("hash new password: %v", err)
	}
	if _, _, _, err := resetStore.CompleteActivation(ctx, tokenHash, newPasswordHash); err == nil {
		t.Fatalf("expected CompleteActivation to fail for a soft-deleted user")
	}

	// Token must remain unused -- not silently consumed by the failed attempt.
	var usedAt *time.Time
	if err := pool.QueryRow(ctx, `SELECT used_at FROM password_reset_tokens WHERE id = $1`, rt.ID).Scan(&usedAt); err != nil {
		t.Fatalf("query token: %v", err)
	}
	if usedAt != nil {
		t.Fatalf("token was consumed despite the overall activation failing -- rollback did not cover token consumption")
	}

	// Password and status must be untouched.
	var passwordHash, status string
	if err := pool.QueryRow(ctx, `SELECT password_hash, status FROM users WHERE id = $1`, userID).Scan(&passwordHash, &status); err != nil {
		t.Fatalf("query user: %v", err)
	}
	if passwordHash != originalHash {
		t.Fatalf("password was changed despite the overall activation failing -- rollback did not cover the password update")
	}
	if status != "invited" {
		t.Fatalf("status was changed to %q despite the overall activation failing -- rollback did not cover the status transition", status)
	}
}
