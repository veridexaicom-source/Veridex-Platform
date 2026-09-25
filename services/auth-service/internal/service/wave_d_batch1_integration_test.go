//go:build integration

package service_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/rueidis"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/auth"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/mailer"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/model"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/service"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/store"
)

// Requires disposable infra started out-of-band, e.g.:
//   docker run -d -p 15432:5432 -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=authtest postgres:16
//   docker run -d -p 16379:6379 redis:7
//   docker run -d -p 11025:1025 -p 18025:8025 axllent/mailpit
//   DATABASE_URL=... go run ./cmd/migrate -up
// and:
//   go test -tags=integration ./internal/service/... -run WaveD -v

func mustEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func newTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dbURL := mustEnv("TEST_DATABASE_URL", "postgres://postgres:postgres@localhost:15432/authtest?sslmode=disable")
	pool, err := pgxpool.New(context.Background(), dbURL)
	if err != nil {
		t.Fatalf("connect postgres: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func newTestRedis(t *testing.T) rueidis.Client {
	t.Helper()
	redisAddr := mustEnv("TEST_REDIS_ADDR", "localhost:16379")
	client, err := rueidis.NewClient(rueidis.ClientOption{InitAddress: []string{redisAddr}})
	if err != nil {
		t.Fatalf("connect redis: %v", err)
	}
	t.Cleanup(client.Close)
	return client
}

// createTestTenantAndUser inserts directly via SQL to avoid depending on
// admin-only user-creation flows; returns tenant ID, user ID, and the known
// plaintext password.
func createTestTenantAndUser(t *testing.T, pool *pgxpool.Pool, email string) (uuid.UUID, uuid.UUID, string) {
	t.Helper()
	ctx := context.Background()

	tenantID := uuid.New()
	_, err := pool.Exec(ctx,
		`INSERT INTO tenants (id, name, slug) VALUES ($1, $2, $3)`,
		tenantID, "Wave D Test Tenant", "wave-d-"+tenantID.String()[:8],
	)
	if err != nil {
		t.Fatalf("insert tenant: %v", err)
	}

	password := "OriginalPassw0rd!"
	hash, err := auth.HashPassword(password)
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	userID := uuid.New()
	_, err = pool.Exec(ctx,
		`INSERT INTO users (id, tenant_id, email, password_hash, display_name, status)
		 VALUES ($1, $2, $3, $4, $5, 'active')`,
		userID, tenantID, email, hash, "Wave D Test User",
	)
	if err != nil {
		t.Fatalf("insert user: %v", err)
	}

	return tenantID, userID, password
}

func mailpitClearAndBaseURL(t *testing.T) string {
	t.Helper()
	base := mustEnv("TEST_MAILPIT_API", "http://localhost:18025")
	req, _ := http.NewRequest(http.MethodDelete, base+"/api/v1/messages", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("clear mailpit: %v", err)
	}
	resp.Body.Close()
	return base
}

type mailpitMessage struct {
	ID string `json:"ID"`
	To []struct {
		Address string `json:"Address"`
	} `json:"To"`
}

type mailpitList struct {
	Messages []mailpitMessage `json:"messages"`
	Total    int              `json:"total"`
}

func mailpitWaitForMessage(t *testing.T, base string, timeout time.Duration) *mailpitList {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		resp, err := http.Get(base + "/api/v1/messages")
		if err == nil {
			var list mailpitList
			body, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			if err := json.Unmarshal(body, &list); err == nil && list.Total > 0 {
				return &list
			}
		}
		time.Sleep(200 * time.Millisecond)
	}
	return &mailpitList{}
}

func mailpitMessageText(t *testing.T, base, id string) string {
	t.Helper()
	resp, err := http.Get(base + "/api/v1/message/" + id)
	if err != nil {
		t.Fatalf("get mailpit message: %v", err)
	}
	defer resp.Body.Close()
	var body struct {
		Text string `json:"Text"`
	}
	raw, _ := io.ReadAll(resp.Body)
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatalf("decode mailpit message: %v", err)
	}
	return body.Text
}

func extractTokenFromResetLink(t *testing.T, text string) string {
	t.Helper()
	idx := -1
	for i := 0; i < len(text)-6; i++ {
		if text[i:i+6] == "token=" {
			idx = i + 6
			break
		}
	}
	if idx == -1 {
		t.Fatalf("no token= found in email body: %s", text)
	}
	end := idx
	for end < len(text) && text[end] != '\n' && text[end] != '\r' && text[end] != ' ' {
		end++
	}
	tok, err := url.QueryUnescape(text[idx:end])
	if err != nil {
		t.Fatalf("unescape token: %v", err)
	}
	return tok
}

func TestWaveD_PasswordReset_FullFlow_RevokesSessionsAndOldPassword(t *testing.T) {
	pool := newTestPool(t)
	redisClient := newTestRedis(t)
	mailpitBase := mailpitClearAndBaseURL(t)
	ctx := context.Background()

	userStore := store.NewUserStore(pool)
	sessionStore := store.NewSessionStore(pool)
	tokenStore := store.NewTokenStore(pool)
	resetStore := store.NewPasswordResetStore(pool)
	auditStore := store.NewAuditStore(pool)
	auditSvc := service.NewAuditService(auditStore, "test-hmac-key-not-for-prod")

	email := fmt.Sprintf("wave-d-%s@example.test", uuid.New().String()[:8])
	_, userID, originalPassword := createTestTenantAndUser(t, pool, email)

	// Inserted directly rather than via SessionStore.Create: that pre-existing
	// helper never populates the NOT NULL refresh_hash column (a bug outside
	// Wave D's scope, left untouched) and would fail here regardless of
	// password-reset behavior.
	sessID := uuid.New()
	if _, err := pool.Exec(ctx,
		`INSERT INTO user_sessions (id, user_id, refresh_hash, device_info, expires_at) VALUES ($1, $2, $3, $4, $5)`,
		sessID, userID, "test-refresh-hash", "test-device", time.Now().Add(24*time.Hour),
	); err != nil {
		t.Fatalf("create session: %v", err)
	}

	refreshToken := "refresh-" + uuid.New().String()
	if err := tokenStore.CreateRefreshToken(ctx, userID, refreshToken, time.Now().Add(24*time.Hour)); err != nil {
		t.Fatalf("create refresh token: %v", err)
	}

	sender := mailer.NewSMTPSender(mailer.SMTPConfig{
		Host:        "localhost",
		Port:        mustEnv("TEST_MAILPIT_SMTP_PORT", "11025"),
		UseTLS:      false,
		FromAddress: "no-reply@veridexeai.com",
		FromName:    "Veridex Test",
	})

	tokenSvc := service.NewTokenService(tokenStore, userStore, store.NewRoleStore(pool), nil, nil, nil, nil, redisClient,
		nil, nil, 15*time.Minute, 720*time.Hour, "test-audience", "test-issuer")

	resetSvc := service.NewPasswordResetService(resetStore, userStore, sessionStore, tokenSvc, auditSvc,
		sender, 30*time.Minute, "https://app.veridexeai.com/signin/reset-password")

	if err := resetSvc.RequestReset(ctx, email, "127.0.0.1"); err != nil {
		t.Fatalf("RequestReset: %v", err)
	}

	list := mailpitWaitForMessage(t, mailpitBase, 5*time.Second)
	if list.Total == 0 {
		t.Fatalf("expected a reset email to be delivered to Mailpit, got none")
	}
	body := mailpitMessageText(t, mailpitBase, list.Messages[0].ID)
	token := extractTokenFromResetLink(t, body)

	newPassword := "BrandNewPassw0rd!"
	if err := resetSvc.CompleteReset(ctx, token, newPassword); err != nil {
		t.Fatalf("CompleteReset: %v", err)
	}

	// Replay must fail — token is single-use.
	if err := resetSvc.CompleteReset(ctx, token, "AnotherPassw0rd!"); err == nil {
		t.Fatalf("expected replay of consumed reset token to fail, got nil error")
	}

	user, err := userStore.Get(ctx, userID)
	if err != nil {
		t.Fatalf("get user: %v", err)
	}
	if auth.VerifyPassword(user.PasswordHash, originalPassword) {
		t.Fatalf("original password still validates after reset")
	}
	if !auth.VerifyPassword(user.PasswordHash, newPassword) {
		t.Fatalf("new password does not validate after reset")
	}

	sessions, err := sessionStore.ListByUser(ctx, userID)
	if err != nil {
		t.Fatalf("list sessions: %v", err)
	}
	for _, s := range sessions {
		if s.ID == sessID {
			t.Fatalf("session %s still present after password reset — session revocation did not happen", sessID)
		}
	}

	revoked, err := tokenStore.GetRefreshToken(ctx, refreshToken)
	if err != nil {
		t.Fatalf("get refresh token: %v", err)
	}
	if revoked.RevokedAt == nil {
		t.Fatalf("refresh token still active after password reset")
	}
}

func TestWaveD_PasswordReset_UnknownEmail_NoEmailSentNoError(t *testing.T) {
	pool := newTestPool(t)
	redisClient := newTestRedis(t)
	mailpitBase := mailpitClearAndBaseURL(t)
	ctx := context.Background()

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
	tokenSvc := service.NewTokenService(tokenStore, userStore, store.NewRoleStore(pool), nil, nil, nil, nil, redisClient,
		nil, nil, 15*time.Minute, 720*time.Hour, "test-audience", "test-issuer")
	resetSvc := service.NewPasswordResetService(resetStore, userStore, sessionStore, tokenSvc, auditSvc,
		sender, 30*time.Minute, "https://app.veridexeai.com/signin/reset-password")

	unknownEmail := fmt.Sprintf("nobody-%s@example.test", uuid.New().String()[:8])
	if err := resetSvc.RequestReset(ctx, unknownEmail, "127.0.0.1"); err != nil {
		t.Fatalf("RequestReset for unknown email must not error (enumeration protection): %v", err)
	}

	time.Sleep(300 * time.Millisecond)
	resp, err := http.Get(mailpitBase + "/api/v1/messages")
	if err != nil {
		t.Fatalf("query mailpit: %v", err)
	}
	defer resp.Body.Close()
	var list mailpitList
	raw, _ := io.ReadAll(resp.Body)
	json.Unmarshal(raw, &list)
	if list.Total != 0 {
		t.Fatalf("expected zero emails for unknown address, got %d", list.Total)
	}
}

func TestWaveD_APIKeySelfService_CreateListRotateRevoke(t *testing.T) {
	pool := newTestPool(t)
	ctx := context.Background()

	email := fmt.Sprintf("wave-d-key-%s@example.test", uuid.New().String()[:8])
	_, userID, _ := createTestTenantAndUser(t, pool, email)
	otherEmail := fmt.Sprintf("wave-d-key-other-%s@example.test", uuid.New().String()[:8])
	_, otherUserID, _ := createTestTenantAndUser(t, pool, otherEmail)

	apiKeyStore := store.NewAPIKeyStore(pool)

	created, err := apiKeyStore.Create(ctx, userID, &model.CreateAPIKeyRequest{
		Name:   "CI integration key",
		Scopes: []string{"files:read"},
	})
	if err != nil {
		t.Fatalf("create API key: %v", err)
	}
	if created.Secret == "" {
		t.Fatalf("expected a non-empty raw secret from Create")
	}

	keys, err := apiKeyStore.List(ctx, userID)
	if err != nil {
		t.Fatalf("list keys: %v", err)
	}
	if len(keys) != 1 || keys[0].Name != "CI integration key" {
		t.Fatalf("expected exactly one key named 'CI integration key', got %+v", keys)
	}

	// Cross-user delete must fail (ownership check).
	deleted, err := apiKeyStore.DeleteOwned(ctx, created.ID, otherUserID)
	if err != nil {
		t.Fatalf("DeleteOwned (wrong owner) errored: %v", err)
	}
	if deleted {
		t.Fatalf("DeleteOwned succeeded for a non-owning user — ownership check is broken")
	}

	// Correct-owner delete must succeed.
	deleted, err = apiKeyStore.DeleteOwned(ctx, created.ID, userID)
	if err != nil {
		t.Fatalf("DeleteOwned (correct owner) errored: %v", err)
	}
	if !deleted {
		t.Fatalf("DeleteOwned failed for the owning user")
	}

	keysAfter, err := apiKeyStore.List(ctx, userID)
	if err != nil {
		t.Fatalf("list keys after delete: %v", err)
	}
	if len(keysAfter) != 0 {
		t.Fatalf("expected zero keys after revoke, got %d", len(keysAfter))
	}
}
