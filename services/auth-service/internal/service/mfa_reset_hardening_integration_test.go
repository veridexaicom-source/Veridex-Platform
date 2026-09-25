//go:build integration

package service_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pquerna/otp/totp"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/cache"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/handler"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/service"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/store"
)

type mfaRig struct {
	userID    uuid.UUID
	secret    string
	store     *cache.MFAChallengeStore
	login     *handler.MFAVerifyHandler
	gate      *handler.InternalGateHandler
	userLimit *cache.AttemptLimiter
}

// newMFARig enrolls a real user in TOTP and wires the real handlers with a
// per-user budget of userBudget code guesses.
func newMFARig(t *testing.T, userBudget int) *mfaRig {
	t.Helper()
	pool := newTestPool(t)
	redis := newTestRedis(t)
	ctx := context.Background()

	userStore := store.NewUserStore(pool)
	auditSvc := service.NewAuditService(store.NewAuditStore(pool), "test-hmac-key-not-for-prod")
	email := fmt.Sprintf("mfa-hardening-%s@example.test", uuid.NewString()[:8])
	tenantID, userID, _ := createTestTenantAndUser(t, pool, email)

	mfaSvc := service.NewMFAService(store.NewMFAStore(pool), userStore, auditSvc, testMFAEncryptionKeyHex, 1, "", 0, "Veridex Test")
	enroll, err := mfaSvc.Enroll(ctx, userID, email)
	if err != nil {
		t.Fatal(err)
	}
	code, _ := totp.GenerateCode(enroll.Secret, time.Now())
	if _, err := mfaSvc.ConfirmEnroll(ctx, userID, tenantID, code); err != nil {
		t.Fatalf("confirm enroll: %v", err)
	}

	privKey, pubKeySet := testSigningKey(t)
	tokenSvc := service.NewTokenService(store.NewTokenStore(pool), userStore, store.NewRoleStore(pool), nil, nil, nil,
		store.NewSessionStore(pool), redis, privKey, pubKeySet, 15*time.Minute, 720*time.Hour, "aud", "iss")

	cs := cache.NewMFAChallengeStore(redis, 5*time.Minute)
	limit := cache.NewMFAAttemptLimiter(redis, userBudget, time.Minute)
	return &mfaRig{
		userID:    userID,
		secret:    enroll.Secret,
		store:     cs,
		login:     handler.NewMFAVerifyHandler(mfaSvc, nil, tokenSvc, cs, userStore, auditSvc).WithAttemptLimiter(limit),
		gate:      handler.NewInternalGateHandler(mfaSvc, nil, cs, auditSvc).WithAttemptLimiter(limit),
		userLimit: limit,
	}
}

func (m *mfaRig) challenge(t *testing.T) string {
	t.Helper()
	id, err := m.store.Create(context.Background(), m.userID.String())
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func (m *mfaRig) validCode(t *testing.T) string {
	t.Helper()
	c, err := totp.GenerateCode(m.secret, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func post(h http.HandlerFunc, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))
	return rec
}

func verifyBody(challenge, code string) string {
	return fmt.Sprintf(`{"challenge_id":%q,"code":%q}`, challenge, code)
}

// 30 parallel wrong guesses on one challenge: only the challenge's 5
// attempts may ever reach the code check.
func TestMFAVerify_ParallelGuessesBoundedPerChallenge(t *testing.T) {
	m := newMFARig(t, 1000)
	ch := m.challenge(t)

	var mu sync.Mutex
	codes := map[int]int{}
	var wg sync.WaitGroup
	for i := 0; i < 30; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			rec := post(m.login.Verify, verifyBody(ch, fmt.Sprintf("%06d", i)))
			mu.Lock()
			codes[rec.Code]++
			mu.Unlock()
		}(i)
	}
	wg.Wait()
	for status, n := range codes {
		if status != http.StatusUnauthorized {
			t.Fatalf("unexpected status %d x%d", status, n)
		}
	}
	// All 30 are 401; the challenge's attempts are spent, so even the right
	// code is refused.
	if rec := post(m.login.Verify, verifyBody(ch, m.validCode(t))); rec.Code != http.StatusUnauthorized ||
		!strings.Contains(rec.Body.String(), "invalid-challenge") {
		t.Fatalf("exhausted challenge accepted the right code: %d %s", rec.Code, rec.Body)
	}
}

// The same valid code sent twice at once must issue tokens exactly once.
func TestMFAVerify_ConcurrentValidCodesIssueOnce(t *testing.T) {
	m := newMFARig(t, 1000)
	ch := m.challenge(t)
	code := m.validCode(t)

	var mu sync.Mutex
	ok := 0
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if post(m.login.Verify, verifyBody(ch, code)).Code == http.StatusOK {
				mu.Lock()
				ok++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if ok != 1 {
		t.Fatalf("%d token issuances for one challenge, want 1", ok)
	}
}

// RFC 6238 section 5.2: a code that worked once must not work again, even
// on a brand-new challenge.
func TestMFAVerify_CodeReplayRejected(t *testing.T) {
	m := newMFARig(t, 1000)
	code := m.validCode(t)
	if rec := post(m.login.Verify, verifyBody(m.challenge(t), code)); rec.Code != http.StatusOK {
		t.Fatalf("first use: %d %s", rec.Code, rec.Body)
	}
	if rec := post(m.login.Verify, verifyBody(m.challenge(t), code)); rec.Code != http.StatusUnauthorized {
		t.Fatalf("replayed code accepted: %d", rec.Code)
	}
}

// Opening new challenges (anyone with the password can) must not refresh
// the guess budget, and gate signing shares the same budget.
func TestMFAVerify_PerUserBudgetSpansChallengesAndGate(t *testing.T) {
	m := newMFARig(t, 3)
	for i := 0; i < 3; i++ {
		if rec := post(m.login.Verify, verifyBody(m.challenge(t), "000000")); rec.Code != http.StatusUnauthorized {
			t.Fatalf("guess %d: %d", i+1, rec.Code)
		}
	}
	rec := post(m.login.Verify, verifyBody(m.challenge(t), m.validCode(t)))
	if rec.Code != http.StatusTooManyRequests || rec.Header().Get("Retry-After") == "" {
		t.Fatalf("right code after budget spent: %d, want 429 with Retry-After", rec.Code)
	}
	if rec := post(m.gate.VerifyTOTP, verifyBody(m.challenge(t), m.validCode(t))); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("gate path ignored the shared budget: %d", rec.Code)
	}
}

func TestMFAVerify_SuccessResetsBudget(t *testing.T) {
	m := newMFARig(t, 3)
	post(m.login.Verify, verifyBody(m.challenge(t), "000000"))
	post(m.login.Verify, verifyBody(m.challenge(t), "000000"))
	if rec := post(m.gate.VerifyTOTP, verifyBody(m.challenge(t), m.validCode(t))); rec.Code != http.StatusNoContent {
		t.Fatalf("valid gate code: %d %s", rec.Code, rec.Body)
	}
	for i := 0; i < 3; i++ {
		if rec := post(m.login.Verify, verifyBody(m.challenge(t), "000000")); rec.Code != http.StatusUnauthorized {
			t.Fatalf("guess %d after reset: %d", i+1, rec.Code)
		}
	}
}

// slowFailingSender is an SMTP relay that is slow and then fails -- the
// worst case for the old inline send, which made a real account both
// slower and a 500.
type slowFailingSender struct {
	mu   sync.Mutex
	sent []string
}

func (s *slowFailingSender) Send(to, _, _ string) error {
	time.Sleep(400 * time.Millisecond)
	s.mu.Lock()
	s.sent = append(s.sent, to)
	s.mu.Unlock()
	return errors.New("relay down")
}

func (s *slowFailingSender) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.sent)
}

func TestPasswordResetRequest_NoExistenceOracle(t *testing.T) {
	pool := newTestPool(t)
	redis := newTestRedis(t)
	userStore := store.NewUserStore(pool)
	auditSvc := service.NewAuditService(store.NewAuditStore(pool), "test-hmac-key-not-for-prod")
	email := fmt.Sprintf("reset-oracle-%s@example.test", uuid.NewString()[:8])
	createTestTenantAndUser(t, pool, email)

	privKey, pubKeySet := testSigningKey(t)
	tokenSvc := service.NewTokenService(store.NewTokenStore(pool), userStore, store.NewRoleStore(pool), nil, nil, nil,
		store.NewSessionStore(pool), redis, privKey, pubKeySet, 15*time.Minute, 720*time.Hour, "aud", "iss")
	sender := &slowFailingSender{}
	svc := service.NewPasswordResetService(store.NewPasswordResetStore(pool), userStore, store.NewSessionStore(pool),
		tokenSvc, auditSvc, sender, 30*time.Minute, "https://app.example.test/reset")
	h := handler.NewPasswordResetHandler(svc)

	call := func(addr string) (int, time.Duration) {
		start := time.Now()
		rec := post(h.Request, fmt.Sprintf(`{"email":%q}`, addr))
		return rec.Code, time.Since(start)
	}
	realCode, realDur := call(email)
	ghostCode, ghostDur := call("nobody-" + uuid.NewString() + "@example.test")

	if realCode != http.StatusNoContent || ghostCode != http.StatusNoContent {
		t.Fatalf("statuses differ or are not 204: real=%d unknown=%d", realCode, ghostCode)
	}
	// The relay takes 400ms; the response must not wait for it.
	if realDur > 200*time.Millisecond {
		t.Fatalf("real account took %v: the response still waits on SMTP", realDur)
	}
	_ = ghostDur

	// The work still happens in the background.
	deadline := time.Now().Add(5 * time.Second)
	for sender.count() == 0 && time.Now().Before(deadline) {
		time.Sleep(50 * time.Millisecond)
	}
	if sender.count() != 1 {
		t.Fatalf("background send ran %d times, want 1", sender.count())
	}
}

// A database outage must not look like a wrong password.
func TestLogin_DatabaseErrorIsNotInvalidCredentials(t *testing.T) {
	pool, err := pgxpool.New(context.Background(), "postgres://postgres:postgres@localhost:15432/authtest?sslmode=disable")
	if err != nil {
		t.Skip(err)
	}
	redis := newTestRedis(t)
	privKey, pubKeySet := testSigningKey(t)
	svc := service.NewTokenService(store.NewTokenStore(pool), store.NewUserStore(pool), store.NewRoleStore(pool), nil, nil, nil,
		store.NewSessionStore(pool), redis, privKey, pubKeySet, 15*time.Minute, 720*time.Hour, "aud", "iss")
	pool.Close()

	_, err = svc.Login(context.Background(), "anyone@example.test", "x", "ua", "203.0.113.9")
	if err == nil || errors.Is(err, service.ErrInvalidCredentials) {
		t.Fatalf("database down: got %v, want an internal error", err)
	}
}

type countingSender struct {
	mu    sync.Mutex
	n     int
	delay time.Duration
}

func (s *countingSender) Send(_, _, _ string) error {
	time.Sleep(s.delay)
	s.mu.Lock()
	s.n++
	s.mu.Unlock()
	return nil
}

func (s *countingSender) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.n
}

func newResetHandler(t *testing.T, sender *countingSender, perEmail int) (*handler.PasswordResetHandler, string) {
	t.Helper()
	pool := newTestPool(t)
	redis := newTestRedis(t)
	userStore := store.NewUserStore(pool)
	auditSvc := service.NewAuditService(store.NewAuditStore(pool), "test-hmac-key-not-for-prod")
	email := fmt.Sprintf("reset-cap-%s@example.test", uuid.NewString()[:8])
	createTestTenantAndUser(t, pool, email)
	privKey, pubKeySet := testSigningKey(t)
	tokenSvc := service.NewTokenService(store.NewTokenStore(pool), userStore, store.NewRoleStore(pool), nil, nil, nil,
		store.NewSessionStore(pool), redis, privKey, pubKeySet, 15*time.Minute, 720*time.Hour, "aud", "iss")
	svc := service.NewPasswordResetService(store.NewPasswordResetStore(pool), userStore, store.NewSessionStore(pool),
		tokenSvc, auditSvc, sender, 30*time.Minute, "https://app.example.test/reset")
	return handler.NewPasswordResetHandler(svc).
		WithPerEmailLimit(cache.NewResetRequestLimiter(redis, perEmail, time.Minute)), email
}

// Requests spread over many IPs must not flood one inbox, and the cap must
// be invisible to the caller (still 204 every time).
func TestPasswordResetRequest_PerEmailCap(t *testing.T) {
	sender := &countingSender{}
	h, email := newResetHandler(t, sender, 2)
	for i := 0; i < 6; i++ {
		// Case/whitespace variants must share the cap.
		addr := email
		if i%2 == 1 {
			addr = "  " + strings.ToUpper(email) + " "
		}
		if rec := post(h.Request, fmt.Sprintf(`{"email":%q}`, addr)); rec.Code != http.StatusNoContent {
			t.Fatalf("request %d: %d", i+1, rec.Code)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := h.Wait(ctx); err != nil {
		t.Fatal(err)
	}
	if got := sender.count(); got != 2 {
		t.Fatalf("%d emails sent for one address, want the cap of 2", got)
	}
}

// Shutdown must be able to wait for background sends instead of cutting
// them off, and must not hang past its deadline.
func TestPasswordResetRequest_WaitDrains(t *testing.T) {
	sender := &countingSender{delay: 700 * time.Millisecond}
	h, email := newResetHandler(t, sender, 100)
	post(h.Request, fmt.Sprintf(`{"email":%q}`, email))

	short, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if err := h.Wait(short); err == nil {
		t.Fatal("Wait returned nil while a send was still in flight")
	}
	long, cancel2 := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel2()
	if err := h.Wait(long); err != nil {
		t.Fatalf("Wait: %v", err)
	}
	if sender.count() != 1 {
		t.Fatalf("drained send count %d, want 1", sender.count())
	}
}

// A hijacked session (no password) must not be able to guess its way to
// disabling MFA: after the re-check budget is spent, even the right
// password is refused and MFA stays on.
func TestMFADisable_PasswordRecheckIsRateLimited(t *testing.T) {
	pool := newTestPool(t)
	redis := newTestRedis(t)
	ctx := context.Background()
	userStore := store.NewUserStore(pool)
	auditSvc := service.NewAuditService(store.NewAuditStore(pool), "test-hmac-key-not-for-prod")
	email := fmt.Sprintf("reauth-%s@example.test", uuid.NewString()[:8])
	tenantID, userID, password := createTestTenantAndUser(t, pool, email)

	mfaSvc := service.NewMFAService(store.NewMFAStore(pool), userStore, auditSvc, testMFAEncryptionKeyHex, 1, "", 0, "Veridex Test").
		WithReauth(cache.NewReauthLimiter(redis, 3, time.Minute), nil)
	enroll, _ := mfaSvc.Enroll(ctx, userID, email)
	code, _ := totp.GenerateCode(enroll.Secret, time.Now())
	if _, err := mfaSvc.ConfirmEnroll(ctx, userID, tenantID, code); err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 3; i++ {
		if err := mfaSvc.Disable(ctx, userID, tenantID, "guess-"+fmt.Sprint(i)); !errors.Is(err, service.ErrReauthInvalid) {
			t.Fatalf("guess %d: %v", i+1, err)
		}
	}
	if err := mfaSvc.Disable(ctx, userID, tenantID, password); !errors.Is(err, service.ErrReauthThrottled) {
		t.Fatalf("right password after budget spent: %v, want ErrReauthThrottled", err)
	}
	if _, err := mfaSvc.RegenerateRecoveryCodes(ctx, userID, tenantID, password); !errors.Is(err, service.ErrReauthThrottled) {
		t.Fatalf("regenerate shares the budget: %v", err)
	}
	if st, _ := mfaSvc.Status(ctx, userID); !st.TOTPEnabled {
		t.Fatal("MFA was disabled despite the lockout")
	}
}

func TestMFADisable_CorrectPasswordResetsBudget(t *testing.T) {
	pool := newTestPool(t)
	redis := newTestRedis(t)
	ctx := context.Background()
	userStore := store.NewUserStore(pool)
	auditSvc := service.NewAuditService(store.NewAuditStore(pool), "test-hmac-key-not-for-prod")
	email := fmt.Sprintf("reauth-ok-%s@example.test", uuid.NewString()[:8])
	tenantID, userID, password := createTestTenantAndUser(t, pool, email)
	mfaSvc := service.NewMFAService(store.NewMFAStore(pool), userStore, auditSvc, testMFAEncryptionKeyHex, 1, "", 0, "Veridex Test").
		WithReauth(cache.NewReauthLimiter(redis, 3, time.Minute), nil)
	enroll, _ := mfaSvc.Enroll(ctx, userID, email)
	code, _ := totp.GenerateCode(enroll.Secret, time.Now())
	mfaSvc.ConfirmEnroll(ctx, userID, tenantID, code)

	mfaSvc.RegenerateRecoveryCodes(ctx, userID, tenantID, "wrong")
	mfaSvc.RegenerateRecoveryCodes(ctx, userID, tenantID, "wrong")
	if _, err := mfaSvc.RegenerateRecoveryCodes(ctx, userID, tenantID, password); err != nil {
		t.Fatalf("correct password within budget: %v", err)
	}
	// The budget is back to full: three more wrong guesses are plain
	// "invalid password", not throttled.
	for i := 0; i < 3; i++ {
		if _, err := mfaSvc.RegenerateRecoveryCodes(ctx, userID, tenantID, "wrong"); !errors.Is(err, service.ErrReauthInvalid) {
			t.Fatalf("guess %d after a correct password: %v", i+1, err)
		}
	}
}

// A made-up reset token must be refused before bcrypt; hashing first let
// anyone burn ~250ms of CPU per request.
func TestPasswordResetConfirm_BogusTokenSkipsBcrypt(t *testing.T) {
	sender := &countingSender{}
	h, _ := newResetHandler(t, sender, 100)
	start := time.Now()
	const n = 5
	for i := 0; i < n; i++ {
		rec := post(h.Confirm, `{"token":"`+uuid.NewString()+`","new_password":"Str0ng-Enough-Pass"}`)
		if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "invalid or expired reset token") {
			t.Fatalf("bogus token: %d %s", rec.Code, rec.Body)
		}
	}
	// One bcrypt at cost 12 is ~250ms; five bogus confirms together must
	// cost far less than a single hash.
	if per := time.Since(start) / n; per > 100*time.Millisecond {
		t.Fatalf("bogus-token confirm took %v each: bcrypt still runs first", per)
	}
	if rec := post(h.Confirm, `{"token":"x","new_password":"short"}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("weak password: %d", rec.Code)
	}
}

// A database failure must not be reported as the database's own message.
func TestPasswordResetConfirm_InternalErrorIsGeneric(t *testing.T) {
	pool, err := pgxpool.New(context.Background(), "postgres://postgres:postgres@localhost:15432/authtest?sslmode=disable")
	if err != nil {
		t.Skip(err)
	}
	redis := newTestRedis(t)
	userStore := store.NewUserStore(pool)
	privKey, pubKeySet := testSigningKey(t)
	tokenSvc := service.NewTokenService(store.NewTokenStore(pool), userStore, store.NewRoleStore(pool), nil, nil, nil,
		store.NewSessionStore(pool), redis, privKey, pubKeySet, 15*time.Minute, 720*time.Hour, "aud", "iss")
	svc := service.NewPasswordResetService(store.NewPasswordResetStore(pool), userStore, store.NewSessionStore(pool),
		tokenSvc, service.NewAuditService(store.NewAuditStore(pool), "k"), &countingSender{}, time.Minute, "https://x")
	h := handler.NewPasswordResetHandler(svc)
	pool.Close()

	rec := post(h.Confirm, `{"token":"anything","new_password":"Str0ng-Enough-Pass"}`)
	if rec.Code != http.StatusInternalServerError || strings.Contains(strings.ToLower(rec.Body.String()), "pool") {
		t.Fatalf("db down: %d %s, want generic 500", rec.Code, rec.Body)
	}
}

// Refresh and revoke are public; a bogus refresh token must get a fixed
// message, never the store's error text.
func TestRefreshAndRevoke_BogusTokenFixedMessage(t *testing.T) {
	pool := newTestPool(t)
	redis := newTestRedis(t)
	privKey, pubKeySet := testSigningKey(t)
	svc := service.NewTokenService(store.NewTokenStore(pool), store.NewUserStore(pool), store.NewRoleStore(pool), nil, nil, nil,
		store.NewSessionStore(pool), redis, privKey, pubKeySet, 15*time.Minute, 720*time.Hour, "aud", "iss")
	h := handler.NewTokenHandler(svc)
	for name, fn := range map[string]http.HandlerFunc{"refresh": h.Refresh, "revoke": h.Revoke} {
		rec := post(fn, `{"refresh_token":"`+uuid.NewString()+`"}`)
		body := strings.ToLower(rec.Body.String())
		if rec.Code < 400 || strings.Contains(body, "no rows") || strings.Contains(body, "not found:") || strings.Contains(body, "sql") {
			t.Errorf("%s: %d %s", name, rec.Code, rec.Body)
		}
	}
}

// With the database down, refresh and revoke must still answer with fixed
// text, not the driver's error.
func TestRefreshAndRevoke_DatabaseErrorNotLeaked(t *testing.T) {
	pool, err := pgxpool.New(context.Background(), "postgres://postgres:postgres@localhost:15432/authtest?sslmode=disable")
	if err != nil {
		t.Skip(err)
	}
	redis := newTestRedis(t)
	privKey, pubKeySet := testSigningKey(t)
	svc := service.NewTokenService(store.NewTokenStore(pool), store.NewUserStore(pool), store.NewRoleStore(pool), nil, nil, nil,
		store.NewSessionStore(pool), redis, privKey, pubKeySet, 15*time.Minute, 720*time.Hour, "aud", "iss")
	h := handler.NewTokenHandler(svc)
	pool.Close()
	for name, fn := range map[string]http.HandlerFunc{"refresh": h.Refresh, "revoke": h.Revoke} {
		rec := post(fn, `{"refresh_token":"`+uuid.NewString()+`"}`)
		if body := strings.ToLower(rec.Body.String()); strings.Contains(body, "pool") || strings.Contains(body, "closed") {
			t.Errorf("%s leaks the database error: %s", name, rec.Body)
		}
	}
}

// SSO start/callback are public: with the database down, neither may echo
// the driver's error (the unknown-provider path must not either).
func TestSSO_ErrorsNotLeaked(t *testing.T) {
	pool, err := pgxpool.New(context.Background(), "postgres://postgres:postgres@localhost:15432/authtest?sslmode=disable")
	if err != nil {
		t.Skip(err)
	}
	redis := newTestRedis(t)
	privKey, pubKeySet := testSigningKey(t)
	userStore := store.NewUserStore(pool)
	tokenSvc := service.NewTokenService(store.NewTokenStore(pool), userStore, store.NewRoleStore(pool), nil, nil, nil,
		store.NewSessionStore(pool), redis, privKey, pubKeySet, 15*time.Minute, 720*time.Hour, "aud", "iss")
	sso := service.NewSSOService(store.NewSSOStore(pool), userStore, tokenSvc, cache.NewSSOStateStore(redis, time.Minute), "https://api.example.test")
	h := handler.NewSSOAuthHandler(sso)
	r := chi.NewRouter()
	r.Get("/v1/auth/sso/{provider_id}/login", h.Login)
	r.Get("/v1/auth/sso/{provider_id}/callback", h.Callback)
	pool.Close()

	for _, path := range []string{"/login", "/callback?state=x&code=y"} {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/auth/sso/"+uuid.NewString()+path, nil))
		body := strings.ToLower(rec.Body.String())
		if rec.Code < 400 || strings.Contains(body, "pool") || strings.Contains(body, "closed") || strings.Contains(body, "no rows") {
			t.Errorf("%s: %d %s", path, rec.Code, rec.Body)
		}
	}
}

// WebAuthn login begin is public (pre-token). When it fails -- here, a user
// with no enrolled key -- the caller gets a fixed message, not the
// service/library error text.
func TestWebAuthnBegin_ErrorNotLeaked(t *testing.T) {
	pool := newTestPool(t)
	redis := newTestRedis(t)
	ctx := context.Background()
	userStore := store.NewUserStore(pool)
	auditSvc := service.NewAuditService(store.NewAuditStore(pool), "test-hmac-key-not-for-prod")
	cfg, err := webauthn.New(&webauthn.Config{RPID: "example.test", RPDisplayName: "Test", RPOrigins: []string{"https://example.test"}})
	if err != nil {
		t.Fatal(err)
	}
	waSvc := service.NewWebAuthnService(cfg, store.NewWebAuthnStore(pool), userStore,
		cache.NewWebAuthnSessionStore(redis, 5*time.Minute), auditSvc)
	_, userID, _ := createTestTenantAndUser(t, pool, fmt.Sprintf("wa-begin-%s@example.test", uuid.NewString()[:8]))

	cs := cache.NewMFAChallengeStore(redis, 5*time.Minute)
	ch, err := cs.Create(ctx, userID.String())
	if err != nil {
		t.Fatal(err)
	}
	// The real internal error, to prove it does not reach the response.
	_, internalErr := waSvc.BeginLogin(ctx, userID, ch)
	if internalErr == nil {
		t.Fatal("expected BeginLogin to fail for a user with no credentials")
	}

	h := handler.NewMFAVerifyHandler(nil, waSvc, nil, cs, userStore, auditSvc)
	rec := post(h.WebAuthnBegin, `{"challenge_id":"`+ch+`"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status %d", rec.Code)
	}
	if strings.Contains(rec.Body.String(), internalErr.Error()) || !strings.Contains(rec.Body.String(), "security key sign-in could not be started") {
		t.Fatalf("response leaks the internal error %q: %s", internalErr, rec.Body)
	}
}
