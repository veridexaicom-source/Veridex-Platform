//go:build integration

// RLS design phase 2c-3b (docs/architecture/auth-service-rls-design.md): the
// pre-tenant paths -- login, refresh, revoke, password-reset request and
// completion -- run end to end as the runtime role auth_app (SET ROLE), on a
// pool configured exactly like production (store.ConfigureTenantScoping), with
// the tenant resolvers wired in. admin_bypass is still present, so these are
// regression tests: every flow must behave exactly as it did unscoped.
//
// Run with:
//
//	TEST_DATABASE_URL=... TEST_REDIS_ADDR=... go test -tags=integration ./internal/service/... -run TestPreTenantScoping -v
package service_test

import (
	"context"
	"errors"
	"os"
	"regexp"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/cache"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/service"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

const scopingTestPassword = "Scoping-Test-Pw-1!"

// authAppScopedPool: production pool configuration, acting as auth_app.
func authAppScopedPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dbURL := mustEnv("TEST_DATABASE_URL", "postgres://postgres:postgres@localhost:15432/authtest?sslmode=disable")
	cfg, err := pgxpool.ParseConfig(dbURL)
	if err != nil {
		t.Fatalf("parse TEST_DATABASE_URL: %v", err)
	}
	cfg.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
		_, err := conn.Exec(ctx, "SET ROLE auth_app")
		return err
	}
	store.ConfigureTenantScoping(cfg)
	pool, err := pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		t.Skipf("integration test requires postgres: %v", err)
	}
	var role string
	if err := pool.QueryRow(context.Background(), "SELECT current_user").Scan(&role); err != nil || role != "auth_app" {
		pool.Close()
		if os.Getenv("TEST_DATABASE_URL") != "" {
			t.Fatalf("cannot act as auth_app (current_user %q): %v", role, err)
		}
		t.Skipf("integration test requires postgres and role auth_app: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

type capturingSender struct {
	mu    sync.Mutex
	token string
}

var resetTokenRE = regexp.MustCompile(`token=([A-Za-z0-9_\-]+)`)

func (s *capturingSender) Send(_, _, body string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if m := resetTokenRE.FindStringSubmatch(body); m != nil {
		s.token = m[1]
	}
	return nil
}

type scopedServices struct {
	tokens *service.TokenService
	resets *service.PasswordResetService
	sender *capturingSender
	email  string
}

func newScopedServices(t *testing.T) scopedServices {
	t.Helper()
	ctx := context.Background()
	owner := newTestPool(t)
	app := authAppScopedPool(t)
	redis := newTestRedis(t)

	// A fresh tenant (not the System tenant), seeded as the owner.
	tenantID := uuid.New()
	if _, err := owner.Exec(ctx, `INSERT INTO tenants (id, name, slug) VALUES ($1, $2, $3)`,
		tenantID, "scoping-"+tenantID.String()[:8], "scoping-"+tenantID.String()[:8]); err != nil {
		t.Fatalf("seed tenant: %v", err)
	}
	email := "scoping-" + uuid.NewString() + "@example.com"
	if _, err := service.NewUserService(store.NewUserStore(owner), store.NewRoleStore(owner), store.NewPermissionStore(owner)).
		Create(ctx, &model.CreateUserRequest{TenantID: tenantID, Email: email, Password: scopingTestPassword}); err != nil {
		t.Fatalf("seed user: %v", err)
	}

	resolver := store.NewTenantResolver(app)
	userStore := store.NewUserStore(app)
	sessionStore := store.NewSessionStore(app)
	privKey, pubKeySet := testSigningKey(t)
	tokens := service.NewTokenService(
		store.NewTokenStore(app), userStore, store.NewRoleStore(app), nil, nil, nil, sessionStore,
		redis, privKey, pubKeySet, 15*time.Minute, 720*time.Hour, "test-audience", "test-issuer",
	).WithLoginThrottle(
		cache.NewLoginThrottle(redis, 1000, time.Minute),
		cache.NewAccountLoginThrottle(redis, 1000, time.Minute),
	).WithTenantResolver(resolver)
	sender := &capturingSender{}
	resets := service.NewPasswordResetService(store.NewPasswordResetStore(app), userStore, sessionStore, tokens,
		service.NewAuditService(store.NewAuditStore(app), "test-hmac-key-not-for-prod"), sender, time.Hour, "https://reset.example").
		WithTenantResolver(resolver)
	return scopedServices{tokens: tokens, resets: resets, sender: sender, email: email}
}

func TestPreTenantScoping_Login(t *testing.T) {
	s := newScopedServices(t)
	ctx := context.Background()

	res, err := s.tokens.Login(ctx, " "+s.email+" ", scopingTestPassword, "ua", "203.0.113.20")
	if err != nil || res.TokenPair == nil {
		t.Fatalf("correct password as auth_app with scoping: %v", err)
	}
	_, errWrong := s.tokens.Login(ctx, s.email, "wrong-password", "ua", "203.0.113.20")
	_, errUnknown := s.tokens.Login(ctx, "nobody-"+uuid.NewString()+"@example.com", "whatever", "ua", "203.0.113.20")
	if !errors.Is(errWrong, service.ErrInvalidCredentials) || !errors.Is(errUnknown, service.ErrInvalidCredentials) {
		t.Fatalf("want ErrInvalidCredentials for wrong password and unknown email, got %v / %v", errWrong, errUnknown)
	}
	if errWrong.Error() != errUnknown.Error() {
		t.Fatalf("wrong-password and unknown-email errors differ: %q vs %q", errWrong, errUnknown)
	}

	// The resolver runs on both paths and the lookup still runs on the
	// unknown path, so an unknown email must still cost a full bcrypt.
	measure := func(addr string) time.Duration {
		const n = 3
		start := time.Now()
		for i := 0; i < n; i++ {
			s.tokens.Login(ctx, addr, "wrong", "ua", "203.0.113.21")
		}
		return time.Since(start) / n
	}
	wrong := measure(s.email)
	unknown := measure("nobody-" + uuid.NewString() + "@example.com")
	if unknown < wrong/2 {
		t.Fatalf("unknown account %v vs wrong password %v: timing reveals account existence", unknown, wrong)
	}
}

func TestPreTenantScoping_RefreshAndRevoke(t *testing.T) {
	s := newScopedServices(t)
	ctx := context.Background()

	res, err := s.tokens.Login(ctx, s.email, scopingTestPassword, "ua", "203.0.113.22")
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	first := res.TokenPair.RefreshToken
	rotated, err := s.tokens.Refresh(ctx, first, "ua", "203.0.113.22")
	if err != nil || rotated.RefreshToken == "" || rotated.RefreshToken == first {
		t.Fatalf("refresh as auth_app with scoping: pair=%v err=%v", rotated, err)
	}
	// Replaying the rotated-out token is detected, as before.
	if _, err := s.tokens.Refresh(ctx, first, "ua", "203.0.113.22"); err == nil {
		t.Fatal("replayed refresh token accepted")
	}
	// An unknown token is refused, not an internal error path.
	if _, err := s.tokens.Refresh(ctx, "not-a-real-token-"+uuid.NewString(), "ua", "203.0.113.22"); err == nil {
		t.Fatal("unknown refresh token accepted")
	}

	res2, err := s.tokens.Login(ctx, s.email, scopingTestPassword, "ua", "203.0.113.23")
	if err != nil {
		t.Fatalf("second login: %v", err)
	}
	if err := s.tokens.Revoke(ctx, res2.TokenPair.RefreshToken); err != nil {
		t.Fatalf("revoke as auth_app with scoping: %v", err)
	}
	if _, err := s.tokens.Refresh(ctx, res2.TokenPair.RefreshToken, "ua", "203.0.113.23"); err == nil {
		t.Fatal("revoked refresh token accepted")
	}
}

func TestPreTenantScoping_PasswordReset(t *testing.T) {
	s := newScopedServices(t)
	ctx := context.Background()

	// Unknown email: silent no-op, as before.
	if err := s.resets.RequestReset(ctx, "nobody-"+uuid.NewString()+"@example.com", "203.0.113.24"); err != nil {
		t.Fatalf("unknown email must be a silent no-op, got %v", err)
	}
	if err := s.resets.RequestReset(ctx, s.email, "203.0.113.24"); err != nil {
		t.Fatalf("request reset as auth_app with scoping: %v", err)
	}
	if s.sender.token == "" {
		t.Fatal("no reset token was sent")
	}
	if err := s.resets.CompleteReset(ctx, "not-a-real-token", "New-Scoped-Pw-2!"); !errors.Is(err, store.ErrResetTokenInvalid) {
		t.Fatalf("unknown reset token: want ErrResetTokenInvalid, got %v", err)
	}
	const newPassword = "New-Scoped-Pw-2!"
	if err := s.resets.CompleteReset(ctx, s.sender.token, newPassword); err != nil {
		t.Fatalf("complete reset as auth_app with scoping: %v", err)
	}
	if _, err := s.tokens.Login(ctx, s.email, newPassword, "ua", "203.0.113.25"); err != nil {
		t.Fatalf("login with the new password: %v", err)
	}
	if err := s.resets.CompleteReset(ctx, s.sender.token, "Another-Pw-3!"); !errors.Is(err, store.ErrResetTokenInvalid) {
		t.Fatalf("reused reset token: want ErrResetTokenInvalid, got %v", err)
	}
}
