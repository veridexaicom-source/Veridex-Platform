//go:build integration

package service_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/cache"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/service"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/testutil/softauth"
)

// Unit 51 exit-gate item 9 (plan "Phase AUTH-1", D2): a full WebAuthn
// registration and login ceremony against the real service, Postgres and Redis,
// driven by a software authenticator. Until this file, no test ran a ceremony;
// wave_d_batch4_integration_test.go covers storage and guards only.
//
// The relying party matches production in shape: the RP ID is the parent domain
// and the origin is a subdomain of it.

const (
	ceremonyRPID   = "example.test"
	ceremonyOrigin = "https://app.example.test"
)

type ceremonyEnv struct {
	svc    *service.WebAuthnService
	creds  *store.WebAuthnStore
	userID uuid.UUID
	auth   *softauth.Authenticator
	audit  *service.AuditService
	pool   *pgxpool.Pool
}

func newCeremonyEnv(t *testing.T) *ceremonyEnv {
	t.Helper()
	pool := newTestPool(t)
	redis := newTestRedis(t)
	userStore := store.NewUserStore(pool)
	credStore := store.NewWebAuthnStore(pool)
	auditSvc := service.NewAuditService(store.NewAuditStore(pool), "test-hmac-key-not-for-prod")
	rp, err := webauthn.New(&webauthn.Config{
		RPID: ceremonyRPID, RPDisplayName: "Test", RPOrigins: []string{ceremonyOrigin},
	})
	if err != nil {
		t.Fatalf("webauthn config: %v", err)
	}
	_, userID, _ := createTestTenantAndUser(t, pool, fmt.Sprintf("ceremony-%s@example.test", uuid.NewString()[:8]))
	a, err := softauth.New(ceremonyRPID)
	if err != nil {
		t.Fatal(err)
	}
	return &ceremonyEnv{
		svc:    service.NewWebAuthnService(rp, credStore, userStore, cache.NewWebAuthnSessionStore(redis, 5*time.Minute), auditSvc),
		creds:  credStore,
		userID: userID,
		auth:   a,
		audit:  auditSvc,
		pool:   pool,
	}
}

func ceremonyRequest(body []byte) *http.Request {
	r, _ := http.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	return r
}

// register enrolls e.auth for e.userID and returns the stored record's ID.
func (e *ceremonyEnv) register(t *testing.T, o softauth.Options) error {
	t.Helper()
	ctx := context.Background()
	creation, err := e.svc.BeginRegistration(ctx, e.userID)
	if err != nil {
		t.Fatalf("begin registration: %v", err)
	}
	if o.Origin == "" {
		o.Origin = ceremonyOrigin
	}
	body, err := e.auth.Register(creation.Response.Challenge.String(), o)
	if err != nil {
		t.Fatal(err)
	}
	return e.svc.FinishRegistration(ctx, e.userID, "soft key", ceremonyRequest(body))
}

// beginLogin starts a login and returns the challenge ID and the assertion
// challenge the authenticator must sign.
func (e *ceremonyEnv) beginLogin(t *testing.T) (challengeID, challenge string) {
	t.Helper()
	challengeID = uuid.NewString()
	assertion, err := e.svc.BeginLogin(context.Background(), e.userID, challengeID)
	if err != nil {
		t.Fatalf("begin login: %v", err)
	}
	return challengeID, assertion.Response.Challenge.String()
}

func (e *ceremonyEnv) login(t *testing.T, o softauth.Options) (challengeID string, body []byte, err error) {
	t.Helper()
	challengeID, challenge := e.beginLogin(t)
	if o.Origin == "" {
		o.Origin = ceremonyOrigin
	}
	body, aerr := e.auth.Assert(challenge, []byte(e.userID.String()), o)
	if aerr != nil {
		t.Fatal(aerr)
	}
	return challengeID, body, e.svc.FinishLogin(context.Background(), e.userID, challengeID, ceremonyRequest(body))
}

func (e *ceremonyEnv) stored(t *testing.T) (signCount uint32, cloneWarning bool) {
	t.Helper()
	recs, err := e.creds.ListByUser(context.Background(), e.userID)
	if err != nil || len(recs) != 1 {
		t.Fatalf("list credentials: %v, %d records; want exactly 1", err, len(recs))
	}
	return recs[0].Credential.Authenticator.SignCount, recs[0].Credential.Authenticator.CloneWarning
}

func TestWebAuthnCeremony_RegisterThenLogin(t *testing.T) {
	e := newCeremonyEnv(t)
	if err := e.register(t, softauth.Options{}); err != nil {
		t.Fatalf("registration refused: %v", err)
	}
	if n, _ := e.stored(t); n != 0 {
		t.Fatalf("stored counter after registration = %d, want 0", n)
	}
	if has, err := e.svc.HasCredentials(context.Background(), e.userID); err != nil || !has {
		t.Fatalf("HasCredentials = %v, %v; want true", has, err)
	}

	if _, _, err := e.login(t, softauth.Options{}); err != nil {
		t.Fatalf("login refused: %v", err)
	}
	// FinishLogin must persist the new counter: it is how a cloned key is noticed.
	if n, warn := e.stored(t); n != 1 || warn {
		t.Fatalf("after login: stored counter %d, clone warning %v; want 1 and false", n, warn)
	}
	if _, _, err := e.login(t, softauth.Options{}); err != nil {
		t.Fatalf("second login refused: %v", err)
	}
	if n, _ := e.stored(t); n != 2 {
		t.Fatalf("after second login: stored counter %d, want 2", n)
	}
}

func TestWebAuthnCeremony_RegistrationRefusals(t *testing.T) {
	cases := map[string]softauth.Options{
		"wrong origin":     {Origin: "https://evil.test"},
		"wrong type":       {Type: "webauthn.get"},
		"wrong rp id hash": {RPID: "evil.test"},
		"user not present": {Flags: 0x04},
	}
	for name, o := range cases {
		t.Run(name, func(t *testing.T) {
			e := newCeremonyEnv(t)
			if err := e.register(t, o); err == nil {
				t.Fatal("registration accepted tampered input")
			}
			if recs, _ := e.creds.ListByUser(context.Background(), e.userID); len(recs) != 0 {
				t.Fatalf("a refused registration stored %d credentials", len(recs))
			}
		})
	}
}

// A registration response is single-use: the ceremony's session is deleted on
// success, so replaying the same bytes must fail and must not add a second credential.
func TestWebAuthnCeremony_RegistrationReplayRefused(t *testing.T) {
	e := newCeremonyEnv(t)
	ctx := context.Background()
	creation, err := e.svc.BeginRegistration(ctx, e.userID)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := e.auth.Register(creation.Response.Challenge.String(), softauth.Options{Origin: ceremonyOrigin})
	if err := e.svc.FinishRegistration(ctx, e.userID, "soft key", ceremonyRequest(body)); err != nil {
		t.Fatalf("first registration refused: %v", err)
	}
	if err := e.svc.FinishRegistration(ctx, e.userID, "replay", ceremonyRequest(body)); err == nil {
		t.Fatal("a replayed registration response was accepted")
	}
	if recs, _ := e.creds.ListByUser(ctx, e.userID); len(recs) != 1 {
		t.Fatalf("%d credentials after a replay, want 1", len(recs))
	}
}

func TestWebAuthnCeremony_LoginRefusals(t *testing.T) {
	t.Run("wrong origin", func(t *testing.T) {
		e := newCeremonyEnv(t)
		if err := e.register(t, softauth.Options{}); err != nil {
			t.Fatal(err)
		}
		if _, _, err := e.login(t, softauth.Options{Origin: "https://evil.test"}); err == nil {
			t.Fatal("login accepted a wrong origin")
		}
		if n, _ := e.stored(t); n != 0 {
			t.Fatalf("a refused login moved the stored counter to %d", n)
		}
	})

	// The same response bytes sent twice: the first is accepted, the second
	// must not be, because the login session is consumed.
	t.Run("replayed login response", func(t *testing.T) {
		e := newCeremonyEnv(t)
		if err := e.register(t, softauth.Options{}); err != nil {
			t.Fatal(err)
		}
		challengeID, body, err := e.login(t, softauth.Options{})
		if err != nil {
			t.Fatalf("first login refused: %v", err)
		}
		if err := e.svc.FinishLogin(context.Background(), e.userID, challengeID, ceremonyRequest(body)); err == nil {
			t.Fatal("a replayed login response was accepted")
		}
		if n, _ := e.stored(t); n != 1 {
			t.Fatalf("a replay moved the stored counter to %d, want 1", n)
		}
	})

	t.Run("challenge ID that was never issued", func(t *testing.T) {
		e := newCeremonyEnv(t)
		if err := e.register(t, softauth.Options{}); err != nil {
			t.Fatal(err)
		}
		_, challenge := e.beginLogin(t)
		body, _ := e.auth.Assert(challenge, []byte(e.userID.String()), softauth.Options{Origin: ceremonyOrigin})
		if err := e.svc.FinishLogin(context.Background(), e.userID, uuid.NewString(), ceremonyRequest(body)); err == nil {
			t.Fatal("login accepted an unknown challenge ID")
		}
	})

	// Another user's enrolled key must not complete this user's ceremony.
	t.Run("another user's credential", func(t *testing.T) {
		victim := newCeremonyEnv(t)
		if err := victim.register(t, softauth.Options{}); err != nil {
			t.Fatal(err)
		}
		other := newCeremonyEnv(t)
		if err := other.register(t, softauth.Options{}); err != nil {
			t.Fatal(err)
		}
		challengeID, challenge := victim.beginLogin(t)
		body, _ := other.auth.Assert(challenge, []byte(victim.userID.String()), softauth.Options{Origin: ceremonyOrigin})
		if err := victim.svc.FinishLogin(context.Background(), victim.userID, challengeID, ceremonyRequest(body)); err == nil {
			t.Fatal("login accepted a credential that belongs to another user")
		}
	})
}

// A counter that does not advance is how a cloned authenticator shows up. The
// library keeps the higher stored counter and raises CloneWarning; the service
// refuses that login (unit 51 finding 9), persists the warning and audits it.
// Only the regressing assertion is refused: the next one with a higher counter
// is accepted, so a legitimate key is not locked out for good.
func TestWebAuthnCeremony_CounterThatDoesNotAdvanceIsRefused(t *testing.T) {
	e := newCeremonyEnv(t)
	if err := e.register(t, softauth.Options{}); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if _, _, err := e.login(t, softauth.Options{}); err != nil {
			t.Fatalf("login %d refused: %v", i+1, err)
		}
	}
	n0, warn0 := e.stored(t)
	if n0 == 0 || warn0 {
		t.Fatalf("setup: stored counter %d, warning %v; want a non-zero counter and no warning", n0, warn0)
	}
	for name, c := range map[string]uint32{"lower": n0 - 1, "equal (replayed)": n0, "zero after a non-zero counter": 0} {
		c := c
		_, _, err := e.login(t, softauth.Options{Counter: &c})
		if !errors.Is(err, service.ErrWebAuthnCounterNotAdvanced) {
			t.Fatalf("%s counter %d: want ErrWebAuthnCounterNotAdvanced, got %v", name, c, err)
		}
		n, warn := e.stored(t)
		if n != n0 || !warn {
			t.Fatalf("%s: stored counter %d (want %d unchanged) and warning %v (want persisted)", name, n, n0, warn)
		}
	}
	// The audit service flushes in the background, so wait for the rows.
	e.audit.Stop()
	var rows int
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(100 * time.Millisecond) {
		if err := e.pool.QueryRow(context.Background(),
			`SELECT count(*) FROM audit_logs WHERE action = 'mfa.webauthn.clone_suspected' AND resource_id = $1`, e.userID.String()).Scan(&rows); err != nil {
			t.Fatal(err)
		}
		if rows >= 3 {
			break
		}
	}
	if rows != 3 {
		t.Fatalf("clone-suspected audit rows: %d; want 3 (one per refused login)", rows)
	}
	// A later assertion with a higher counter is accepted: the credential is not locked out.
	next := n0 + 5
	if _, _, err := e.login(t, softauth.Options{Counter: &next}); err != nil {
		t.Fatalf("a login with a higher counter was refused after the clone warning: %v", err)
	}
	if n, _ := e.stored(t); n != next {
		t.Fatalf("stored counter %d after the good login, want %d", n, next)
	}
}

// Most synced passkeys always report counter 0. They must keep working: a
// stored 0 never makes a 0 assertion a regression.
func TestWebAuthnCeremony_AuthenticatorWithoutACounterStillLogsIn(t *testing.T) {
	e := newCeremonyEnv(t)
	zero := uint32(0)
	if err := e.register(t, softauth.Options{Counter: &zero}); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		if _, _, err := e.login(t, softauth.Options{Counter: &zero}); err != nil {
			t.Fatalf("login %d of a counterless authenticator refused: %v", i+1, err)
		}
	}
	if n, warn := e.stored(t); n != 0 || warn {
		t.Fatalf("stored counter %d, warning %v; want 0 and no warning", n, warn)
	}
}
