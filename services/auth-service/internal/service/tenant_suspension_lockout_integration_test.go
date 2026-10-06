//go:build integration

package service_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/service"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

// A tenant that leaves active locks every one of its users out (owner
// decision 2026-10-06, docs/architecture/oidc-sso.md G3): no new tokens by
// any path, and existing access tokens denied by ForwardAuth once
// RevocationSync has copied the cutoffs. Runs as auth_app under RLS, as
// production does, through revEnv.

var systemTenant = uuid.MustParse("00000000-0000-0000-0000-000000000000")

func platform() context.Context { return store.WithPlatformScope(context.Background()) }

func (e *revEnv) cutoffs(t *testing.T, tenant uuid.UUID) (rows int, earliest, latest time.Time) {
	t.Helper()
	if err := e.seed.QueryRow(context.Background(),
		`SELECT count(*), coalesce(min(cutoff_at), 'epoch'), coalesce(max(cutoff_at), 'epoch') FROM access_token_cutoffs WHERE tenant_id = $1`, tenant,
	).Scan(&rows, &earliest, &latest); err != nil {
		t.Fatal(err)
	}
	return rows, earliest, latest
}

func (e *revEnv) users(t *testing.T, tenant uuid.UUID) int {
	t.Helper()
	var n int
	e.seed.QueryRow(context.Background(), `SELECT count(*) FROM users WHERE tenant_id = $1`, tenant).Scan(&n)
	return n
}

func (e *revEnv) addUser(t *testing.T, tenant uuid.UUID) uuid.UUID {
	t.Helper()
	id := uuid.New()
	if _, err := e.seed.Exec(context.Background(),
		`INSERT INTO users (id, tenant_id, email, password_hash, display_name, status) VALUES ($1, $2, $3, 'x', 'Second', 'active')`,
		id, tenant, "rev-2-"+uuid.NewString()+"@example.com"); err != nil {
		t.Fatal(err)
	}
	return id
}

// The full path, through the D168 state machine that T1a's offboarding uses.
func TestTenantSuspension_LocksOutNewAndExistingTokens(t *testing.T) {
	e := newRevEnv(t)
	e.addUser(t, e.tenantA)
	tokA, tokB := e.accessToken(t, e.tenantA, e.userA), e.accessToken(t, e.tenantB, e.userB)
	if e.forward(tokA) != http.StatusOK || e.forward(tokB) != http.StatusOK {
		t.Fatal("tokens rejected before any suspension")
	}

	before := time.Now()
	states := service.NewTenantStateService(store.NewTenantStateStore(e.app).WithAccessTokenTTL(15*time.Minute), time.Hour)
	if _, err := states.Transition(platform(), e.tenantA, &model.TransitionTenantStateRequest{ToState: "suspended", Reason: "test"}, e.userB); err != nil {
		t.Fatalf("suspend through the state machine: %v", err)
	}

	// Durable record: one cutoff per user of A, covering the margin; none for B.
	n, earliest, latest := e.cutoffs(t, e.tenantA)
	if n != e.users(t, e.tenantA) {
		t.Fatalf("cutoff rows for tenant A: %d, users: %d", n, e.users(t, e.tenantA))
	}
	if earliest.Before(before.Add(25*time.Second)) || latest.After(time.Now().Add(31*time.Second)) {
		t.Fatalf("cutoffs %s..%s not about 30 s after the suspension at %s", earliest, latest, before)
	}
	// Rows live only as long as the tokens they cover (margin + TOKEN_TTL),
	// because RevocationSync re-copies every unexpired row on every tick.
	var maxExpiry time.Time
	e.seed.QueryRow(context.Background(), `SELECT max(expires_at) FROM access_token_cutoffs WHERE tenant_id = $1`, e.tenantA).Scan(&maxExpiry)
	if want := time.Now().Add(30*time.Second + 15*time.Minute); maxExpiry.After(want.Add(5*time.Second)) || maxExpiry.Before(before.Add(30*time.Second+15*time.Minute)) {
		t.Fatalf("cutoff rows expire at %s, want about %s (margin + TOKEN_TTL)", maxExpiry, want)
	}
	if nb, _, _ := e.cutoffs(t, e.tenantB); nb != 0 {
		t.Fatalf("tenant B got %d cutoff rows", nb)
	}

	// Existing tokens: denied once the sync has copied the cutoffs.
	if !e.sync.Tick(context.Background()) {
		t.Fatal("sync tick failed")
	}
	if code := e.forward(tokA); code == http.StatusOK {
		t.Fatal("tenant A's existing token still passes ForwardAuth after suspension")
	}
	if e.forward(tokB) != http.StatusOK {
		t.Fatal("tenant B's token was affected by tenant A's suspension")
	}

	// New tokens: refused, as auth_app under tenant scope (RLS on tenants).
	if _, err := e.tokens.GenerateTokenPair(e.scope(e.tenantA), e.userA, "d", "127.0.0.1"); err == nil {
		t.Fatal("a suspended tenant's user got a new token pair")
	}
	if _, err := e.tokens.GenerateTokenPair(e.scope(e.tenantB), e.userB, "d", "127.0.0.1"); err != nil {
		t.Fatalf("tenant B's user refused: %v", err)
	}

	// Re-activation restores sign-in.
	if _, err := states.Transition(platform(), e.tenantA, &model.TransitionTenantStateRequest{ToState: "active", Reason: "test"}, e.userB); err != nil {
		t.Fatalf("re-activate: %v", err)
	}
	if _, err := e.tokens.GenerateTokenPair(e.scope(e.tenantA), e.userA, "d", "127.0.0.1"); err != nil {
		t.Fatalf("re-activated tenant's user refused: %v", err)
	}
	t.Cleanup(func() {
		e.seed.Exec(context.Background(), `DELETE FROM access_token_cutoffs WHERE tenant_id = $1`, e.tenantA)
	})
}

func TestTenantSuspension_EveryStatusPathRevokes(t *testing.T) {
	paths := map[string]func(e *revEnv, tenant uuid.UUID) error{
		"admin update to suspended": func(e *revEnv, tenant uuid.UUID) error {
			s := "suspended"
			_, err := store.NewTenantStore(e.app).Update(platform(), tenant, &model.UpdateTenantRequest{Status: &s})
			return err
		},
		"admin update to terminated": func(e *revEnv, tenant uuid.UUID) error {
			s := "terminated"
			_, err := store.NewTenantStore(e.app).Update(platform(), tenant, &model.UpdateTenantRequest{Status: &s})
			return err
		},
		"soft delete": func(e *revEnv, tenant uuid.UUID) error {
			return store.NewTenantStore(e.app).SoftDelete(platform(), tenant)
		},
		"state machine to suspended": func(e *revEnv, tenant uuid.UUID) error {
			_, err := service.NewTenantStateService(store.NewTenantStateStore(e.app), time.Hour).
				Transition(platform(), tenant, &model.TransitionTenantStateRequest{ToState: "suspended"}, e.userB)
			return err
		},
	}
	for name, change := range paths {
		t.Run(name, func(t *testing.T) {
			e := newRevEnv(t)
			e.addUser(t, e.tenantA)
			t.Cleanup(func() {
				e.seed.Exec(context.Background(), `DELETE FROM access_token_cutoffs WHERE tenant_id = $1`, e.tenantA)
			})
			if err := change(e, e.tenantA); err != nil {
				t.Fatalf("status change: %v", err)
			}
			if n := func() int { n, _, _ := e.cutoffs(t, e.tenantA); return n }(); n != e.users(t, e.tenantA) {
				t.Fatalf("cutoff rows %d, users %d", n, e.users(t, e.tenantA))
			}
			if _, err := e.tokens.GenerateTokenPair(e.scope(e.tenantA), e.userA, "d", "127.0.0.1"); err == nil {
				t.Fatal("a new token pair was issued after the change")
			}
		})
	}
}

// A renamed tenant (no status change) keeps its users signed in.
func TestTenantSuspension_OtherUpdatesDoNotRevoke(t *testing.T) {
	e := newRevEnv(t)
	name := "Renamed " + uuid.NewString()[:6]
	active := "active"
	if _, err := store.NewTenantStore(e.app).Update(platform(), e.tenantA, &model.UpdateTenantRequest{Name: &name, Status: &active}); err != nil {
		t.Fatal(err)
	}
	if n, _, _ := e.cutoffs(t, e.tenantA); n != 0 {
		t.Fatalf("a rename wrote %d cutoffs", n)
	}
	if _, err := e.tokens.GenerateTokenPair(e.scope(e.tenantA), e.userA, "d", "127.0.0.1"); err != nil {
		t.Fatalf("user refused after a rename: %v", err)
	}
}

func TestTenantSuspension_SystemTenantCannotLeaveActive(t *testing.T) {
	e := newRevEnv(t)
	// If a guard is broken the calls below really change the system tenant,
	// which every later test depends on: put it back whatever happens.
	t.Cleanup(func() {
		ctx := context.Background()
		e.seed.Exec(ctx, `UPDATE tenants SET status = 'active', deleted_at = NULL WHERE id = $1`, systemTenant)
		e.seed.Exec(ctx, `DELETE FROM tenant_state_transitions WHERE tenant_id = $1`, systemTenant)
		e.seed.Exec(ctx, `DELETE FROM access_token_cutoffs WHERE tenant_id = $1`, systemTenant)
	})
	s := "suspended"
	if _, err := store.NewTenantStore(e.app).Update(platform(), systemTenant, &model.UpdateTenantRequest{Status: &s}); !errors.Is(err, store.ErrSystemTenantImmutable) {
		t.Fatalf("admin update of the system tenant: %v", err)
	}
	if err := store.NewTenantStore(e.app).SoftDelete(platform(), systemTenant); !errors.Is(err, store.ErrSystemTenantImmutable) {
		t.Fatalf("soft delete of the system tenant: %v", err)
	}
	_, err := service.NewTenantStateService(store.NewTenantStateStore(e.app), time.Hour).
		Transition(platform(), systemTenant, &model.TransitionTenantStateRequest{ToState: "suspended"}, uuid.New())
	if !errors.Is(err, store.ErrSystemTenantImmutable) {
		t.Fatalf("state machine suspend of the system tenant: %v", err)
	}
	var status string
	var deleted bool
	e.seed.QueryRow(context.Background(), `SELECT status, deleted_at IS NOT NULL FROM tenants WHERE id = $1`, systemTenant).Scan(&status, &deleted)
	if status != "active" || deleted {
		t.Fatalf("system tenant is %s (deleted %v)", status, deleted)
	}
}

// Password login (through the production resolver) and refresh, as auth_app.
func TestTenantSuspension_PasswordLoginAndRefreshAreRefused(t *testing.T) {
	e := newRevEnv(t)
	email := "rev-pw-" + uuid.NewString() + "@example.com"
	tenant, _, password := createTestTenantAndUser(t, e.seed, email)
	t.Cleanup(func() {
		e.seed.Exec(context.Background(), `DELETE FROM access_token_cutoffs WHERE tenant_id = $1`, tenant)
	})
	tokens := e.tokens.WithTenantResolver(store.NewTenantResolver(e.app))
	res, err := tokens.Login(context.Background(), email, password, "d", "127.0.0.1")
	if err != nil || res.TokenPair == nil {
		t.Fatalf("login before suspension: %v", err)
	}
	s := "suspended"
	if _, err := store.NewTenantStore(e.app).Update(platform(), tenant, &model.UpdateTenantRequest{Status: &s}); err != nil {
		t.Fatal(err)
	}
	if _, err := tokens.Login(context.Background(), email, password, "d", "127.0.0.1"); err == nil {
		t.Fatal("password login succeeded for a suspended tenant")
	}
	if _, err := tokens.Refresh(e.scope(tenant), res.RefreshToken, "d", "127.0.0.1"); err == nil {
		t.Fatal("a refresh token issued before the suspension still works")
	}
}
