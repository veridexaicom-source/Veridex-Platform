//go:build integration

package service_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/cache"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/model"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/service"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/store"
)

const loginTestPassword = "Login-Hardening-Pw-1"

func newLoginTestService(t *testing.T, maxAttempts int) (*service.TokenService, string) {
	t.Helper()
	pool := newTestPool(t)
	redis := newTestRedis(t)
	userStore := store.NewUserStore(pool)
	roleStore := store.NewRoleStore(pool)

	email := "login-hardening-" + uuid.NewString() + "@example.com"
	userSvc := service.NewUserService(userStore, roleStore, store.NewPermissionStore(pool))
	if _, err := userSvc.Create(context.Background(), &model.CreateUserRequest{
		TenantID: systemTenantID, Email: email, Password: loginTestPassword,
	}); err != nil {
		t.Fatalf("seed user: %v", err)
	}

	privKey, pubKeySet := testSigningKey(t)
	svc := service.NewTokenService(
		store.NewTokenStore(pool), userStore, roleStore, nil, nil, nil, store.NewSessionStore(pool),
		redis, privKey, pubKeySet, 15*time.Minute, 720*time.Hour, "test-audience", "test-issuer",
	).WithLoginThrottle(cache.NewLoginThrottle(redis, maxAttempts, time.Minute))
	return svc, email
}

// A caller must not be able to tell "no such account" from "wrong password".
func TestLogin_SameErrorForUnknownAccountAndWrongPassword(t *testing.T) {
	svc, email := newLoginTestService(t, 100)
	ctx := context.Background()

	_, errWrong := svc.Login(ctx, email, "not-the-password", "ua", "203.0.113.1")
	_, errUnknown := svc.Login(ctx, "nobody-"+uuid.NewString()+"@example.com", "whatever", "ua", "203.0.113.1")
	if !errors.Is(errWrong, service.ErrInvalidCredentials) || !errors.Is(errUnknown, service.ErrInvalidCredentials) {
		t.Fatalf("want ErrInvalidCredentials for both, got %v / %v", errWrong, errUnknown)
	}
	if errWrong.Error() != errUnknown.Error() {
		t.Fatalf("messages differ: %q vs %q", errWrong, errUnknown)
	}

	res, err := svc.Login(ctx, email, loginTestPassword, "ua", "203.0.113.1")
	if err != nil || res.TokenPair == nil {
		t.Fatalf("correct password failed: %v", err)
	}
}

// End-to-end timing: Login itself (not just the password helper) must spend
// a full bcrypt on an unknown account. Before the fix it returned straight
// after the user lookup.
func TestLogin_UnknownAccountTakesAsLongAsWrongPassword(t *testing.T) {
	svc, email := newLoginTestService(t, 1000)
	ctx := context.Background()
	svc.Login(ctx, "warm-up-"+uuid.NewString()+"@example.com", "x", "ua", "203.0.113.6")

	measure := func(addr string) time.Duration {
		const n = 3
		start := time.Now()
		for i := 0; i < n; i++ {
			svc.Login(ctx, addr, "wrong", "ua", "203.0.113.6")
		}
		return time.Since(start) / n
	}
	wrong := measure(email)
	unknown := measure("nobody-" + uuid.NewString() + "@example.com")
	if unknown < wrong/2 {
		t.Fatalf("unknown account %v vs wrong password %v: timing reveals account existence", unknown, wrong)
	}
}

// Once an account is locked, even the right password is refused until the
// window ends -- otherwise lockout only slows the attacker down to the
// moment they guess right.
func TestLogin_LockoutBlocksEvenCorrectPassword(t *testing.T) {
	svc, email := newLoginTestService(t, 3)
	ctx := context.Background()

	for i := 0; i < 3; i++ {
		if _, err := svc.Login(ctx, email, "wrong", "ua", "203.0.113.2"); !errors.Is(err, service.ErrInvalidCredentials) {
			t.Fatalf("attempt %d: %v", i+1, err)
		}
	}
	_, err := svc.Login(ctx, email, loginTestPassword, "ua", "203.0.113.2")
	var throttled *service.LoginThrottledError
	if !errors.As(err, &throttled) || throttled.RetryAfter <= 0 {
		t.Fatalf("correct password on locked account: want LoginThrottledError, got %v", err)
	}
}

// Unknown emails lock exactly like real ones, so the lockout response is
// not an account-existence oracle either.
func TestLogin_LockoutAppliesToUnknownAccounts(t *testing.T) {
	svc, _ := newLoginTestService(t, 2)
	ctx := context.Background()
	ghost := "ghost-" + uuid.NewString() + "@example.com"

	svc.Login(ctx, ghost, "a", "ua", "203.0.113.3")
	svc.Login(ctx, ghost, "b", "ua", "203.0.113.3")
	_, err := svc.Login(ctx, ghost, "c", "ua", "203.0.113.3")
	var throttled *service.LoginThrottledError
	if !errors.As(err, &throttled) {
		t.Fatalf("unknown account not throttled like a real one: %v", err)
	}
}

func TestLogin_SuccessResetsAttempts(t *testing.T) {
	svc, email := newLoginTestService(t, 3)
	ctx := context.Background()

	svc.Login(ctx, email, "wrong", "ua", "203.0.113.4")
	svc.Login(ctx, email, "wrong", "ua", "203.0.113.4")
	if _, err := svc.Login(ctx, email, loginTestPassword, "ua", "203.0.113.4"); err != nil {
		t.Fatalf("login failed: %v", err)
	}
	// Counter is back to zero: three more attempts are allowed.
	for i := 0; i < 3; i++ {
		if _, err := svc.Login(ctx, email, "wrong", "ua", "203.0.113.4"); !errors.Is(err, service.ErrInvalidCredentials) {
			t.Fatalf("attempt %d after reset: %v", i+1, err)
		}
	}
}

// A Redis outage must not take login down with it.
func TestLogin_RedisDownFailsOpen(t *testing.T) {
	svc, email := newLoginTestService(t, 3)
	dead := newTestRedis(t)
	dead.Close()
	svc.WithLoginThrottle(cache.NewLoginThrottle(dead, 3, time.Minute))

	if _, err := svc.Login(context.Background(), email, loginTestPassword, "ua", "203.0.113.5"); err != nil {
		t.Fatalf("login failed while Redis is down: %v", err)
	}
}

// Emails are stored lower-cased and trimmed; login must normalize the same
// way, or " User@X " is "no such account" while the per-email throttle
// (which does normalize) still counts it against the real account.
func TestLogin_NormalizesSubmittedEmail(t *testing.T) {
	svc, email := newLoginTestService(t, 100)
	res, err := svc.Login(context.Background(), "  "+strings.ToUpper(email)+"\t", loginTestPassword, "ua", "203.0.113.7")
	if err != nil || res.TokenPair == nil {
		t.Fatalf("padded/upper-case email: %v", err)
	}
}
