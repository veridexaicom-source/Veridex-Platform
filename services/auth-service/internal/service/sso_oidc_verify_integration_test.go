//go:build integration

package service_test

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

// OIDC verification matrix (docs/architecture/oidc-sso.md section 9): every
// ID-token, state, PKCE, account and provider-lifecycle rule, driven through
// SSOService against real Postgres and Redis and the in-process IdP. Each
// refusal must leave no new user and no new session.

// begin starts a login and returns the IdP redirect URL and its state.
func (e *oidcEnv) begin() (authURL, state string) {
	e.t.Helper()
	authURL, err := e.svc.InitiateLogin(e.idp.Context(context.Background()), e.provider)
	if err != nil {
		e.t.Fatalf("initiate: %v", err)
	}
	u, _ := url.Parse(authURL)
	return authURL, u.Query().Get("state")
}

// finish posts the callback for providerID with the given query.
func (e *oidcEnv) finish(providerID uuid.UUID, q url.Values) (*model.TokenPair, error) {
	cb := fmt.Sprintf("%s/v1/auth/sso/%s/callback?%s", oidcPublicBase, providerID, q.Encode())
	r, _ := http.NewRequest(http.MethodGet, cb, nil)
	return e.svc.HandleCallback(e.idp.Context(context.Background()), providerID, r)
}

func (e *oidcEnv) noTrace(users, sessions int) {
	e.t.Helper()
	if e.users() != users || e.sessions() != sessions {
		e.t.Fatalf("a refused login left a trace: users %d to %d, sessions %d to %d", users, e.users(), sessions, e.sessions())
	}
}

func TestOIDCVerify_IDTokenIntegrityIsEnforced(t *testing.T) {
	cases := map[string]func(e *oidcEnv){
		"signed by a key the IdP does not publish": func(e *oidcEnv) { e.idp.SignWithForeignKey = true },
		"audience is another client":               func(e *oidcEnv) { e.idp.Claims = func(c map[string]any) { c["aud"] = "some-other-client" } },
		"issuer is not the configured issuer":      func(e *oidcEnv) { e.idp.Claims = func(c map[string]any) { c["iss"] = "https://evil.example.test" } },
		"expired": func(e *oidcEnv) {
			e.idp.Claims = func(c map[string]any) {
				past := time.Now().Add(-2 * time.Hour)
				c["iat"], c["exp"] = past.Unix(), past.Add(5*time.Minute).Unix()
			}
		},
		"no email claim": func(e *oidcEnv) { e.idp.Claims = func(c map[string]any) { delete(c, "email") } },
		"empty email":    func(e *oidcEnv) { e.idp.Claims = func(c map[string]any) { c["email"] = "" } },
	}
	for name, setup := range cases {
		t.Run(name, func(t *testing.T) {
			e := newOIDCEnv(t)
			setup(e)
			users, sessions := e.users(), e.sessions()
			if pair, err := e.login(e.svc, e.provider, e.idp, e.email()); err == nil || pair != nil {
				t.Fatal("accepted")
			}
			e.noTrace(users, sessions)
		})
	}
}

func TestOIDCVerify_StateIsSingleUseAndProviderBound(t *testing.T) {
	e := newOIDCEnv(t)
	authURL, state := e.begin()
	code, _, err := e.idp.Authorize(authURL, e.email())
	if err != nil {
		t.Fatal(err)
	}

	// Another provider (same tenant, its own IdP) cannot consume this state.
	other := e.newIdP()
	otherID := e.create(e.svc, e.tenantID, other, other.ClientSecret)
	if _, err := e.finish(otherID, url.Values{"code": {code}, "state": {state}}); err == nil {
		t.Fatal("a state issued for one provider completed a login on another")
	}
	// Consume is GETDEL, so the cross-provider attempt above already spent
	// the state: the rightful callback is now refused too (fail closed).
	if _, err := e.finish(e.provider, url.Values{"code": {code}, "state": {state}}); err == nil {
		t.Fatal("a state was usable after a failed callback consumed it")
	}

	// Replay: a successful callback cannot be repeated.
	authURL, state = e.begin()
	code, _, _ = e.idp.Authorize(authURL, e.email())
	if _, err := e.finish(e.provider, url.Values{"code": {code}, "state": {state}}); err != nil {
		t.Fatalf("first callback: %v", err)
	}
	sessions := e.sessions()
	if _, err := e.finish(e.provider, url.Values{"code": {code}, "state": {state}}); err == nil {
		t.Fatal("the same callback succeeded twice")
	}
	if e.sessions() != sessions {
		t.Fatal("the replay created a session")
	}
}

// A code obtained for login A, presented with login B's state, fails PKCE
// at the IdP: B's verifier does not match A's challenge.
func TestOIDCVerify_CodeInjectionFailsPKCE(t *testing.T) {
	e := newOIDCEnv(t)
	urlA, _ := e.begin()
	_, stateB := e.begin()
	codeA, _, err := e.idp.Authorize(urlA, e.email())
	if err != nil {
		t.Fatal(err)
	}
	users, sessions := e.users(), e.sessions()
	if _, err := e.finish(e.provider, url.Values{"code": {codeA}, "state": {stateB}}); err == nil {
		t.Fatal("login A's code completed login B")
	}
	e.noTrace(users, sessions)
}

func TestOIDCVerify_MissingCallbackParametersAreRefused(t *testing.T) {
	e := newOIDCEnv(t)
	_, state := e.begin()
	for name, q := range map[string]url.Values{
		"no code":   {"state": {state}},
		"no state":  {"code": {"x"}},
		"neither":   {},
		"bad state": {"code": {"x"}, "state": {"never-issued"}},
		"idp error": {"error": {"access_denied"}, "state": {state}},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := e.finish(e.provider, q); err == nil {
				t.Fatal("accepted")
			}
		})
	}
}

func TestOIDCVerify_AccountRules(t *testing.T) {
	t.Run("a new verified email is provisioned once, active, with no roles", func(t *testing.T) {
		e := newOIDCEnv(t)
		email := e.email()
		if _, err := e.login(e.svc, e.provider, e.idp, email); err != nil {
			t.Fatal(err)
		}
		if _, err := e.login(e.svc, e.provider, e.idp, strings.ToUpper(email)); err != nil {
			t.Fatalf("second login, email in another case: %v", err)
		}
		var n, roles int
		var status string
		e.pool.QueryRow(context.Background(), `SELECT count(*), max(status) FROM users WHERE tenant_id = $1 AND lower(email) = lower($2)`, e.tenantID, email).Scan(&n, &status)
		e.pool.QueryRow(context.Background(), `SELECT count(*) FROM user_roles ur JOIN users u ON u.id = ur.user_id WHERE u.tenant_id = $1 AND lower(u.email) = lower($2)`, e.tenantID, email).Scan(&roles)
		if n != 1 || status != "active" {
			t.Fatalf("users for the email: %d (status %q), want exactly 1 active", n, status)
		}
		if roles != 0 {
			t.Fatalf("an SSO-provisioned user got %d roles, want 0", roles)
		}
	})
	for _, st := range []string{"suspended", "inactive", "invited"} {
		t.Run("an existing "+st+" account cannot sign in", func(t *testing.T) {
			e := newOIDCEnv(t)
			email := e.email()
			if _, err := e.login(e.svc, e.provider, e.idp, email); err != nil {
				t.Fatal(err)
			}
			if _, err := e.pool.Exec(context.Background(), `UPDATE users SET status = $1 WHERE tenant_id = $2 AND lower(email) = lower($3)`, st, e.tenantID, email); err != nil {
				t.Skipf("status %q not allowed by the schema: %v", st, err)
			}
			users, sessions := e.users(), e.sessions()
			if _, err := e.login(e.svc, e.provider, e.idp, email); err == nil {
				t.Fatalf("a %s account signed in through SSO", st)
			}
			e.noTrace(users, sessions)
		})
	}
	t.Run("an account in another tenant is never matched", func(t *testing.T) {
		e := newOIDCEnv(t)
		var adminEmail string
		e.pool.QueryRow(context.Background(), `SELECT email FROM users WHERE id = $1`, e.adminID).Scan(&adminEmail)
		other, _, _ := createTestTenantAndUser(t, e.pool, fmt.Sprintf("oidc-x-%d@example.test", time.Now().UnixNano()))
		otherIdP := e.newIdP()
		otherProvider := e.create(e.svc, other, otherIdP, otherIdP.ClientSecret)
		// Tenant B's IdP asserts tenant A's admin email: a new user in B,
		// never A's account.
		if _, err := e.login(e.svc, otherProvider, otherIdP, adminEmail); err != nil {
			t.Fatal(err)
		}
		var inB int
		e.pool.QueryRow(context.Background(), `SELECT count(*) FROM users WHERE tenant_id = $1 AND lower(email) = lower($2)`, other, adminEmail).Scan(&inB)
		var sessA int
		e.pool.QueryRow(context.Background(), `SELECT count(*) FROM user_sessions WHERE user_id = $1`, e.adminID).Scan(&sessA)
		if inB != 1 || sessA != 0 {
			t.Fatalf("tenant B login: users in B %d (want 1), sessions on A's admin %d (want 0)", inB, sessA)
		}
	})
}

func TestOIDCVerify_ProviderLifecycle(t *testing.T) {
	t.Run("a disabled provider cannot start a login", func(t *testing.T) {
		e := newOIDCEnv(t)
		off := false
		if _, err := e.svc.Update(context.Background(), e.tenantID, e.provider, &model.UpdateSSOProviderRequest{Enabled: &off}); err != nil {
			t.Fatal(err)
		}
		if _, err := e.svc.InitiateLogin(e.idp.Context(context.Background()), e.provider); err == nil {
			t.Fatal("a disabled provider started a login")
		}
	})
	t.Run("a deleted provider cannot start or finish a login", func(t *testing.T) {
		e := newOIDCEnv(t)
		authURL, state := e.begin()
		code, _, _ := e.idp.Authorize(authURL, e.email())
		if err := e.svc.Delete(context.Background(), e.tenantID, e.provider); err != nil {
			t.Fatal(err)
		}
		if _, err := e.finish(e.provider, url.Values{"code": {code}, "state": {state}}); err == nil {
			t.Fatal("a login finished on a deleted provider")
		}
		if _, err := e.svc.InitiateLogin(e.idp.Context(context.Background()), e.provider); err == nil {
			t.Fatal("a deleted provider started a login")
		}
	})
	t.Run("admin operations are bound to the provider's tenant", func(t *testing.T) {
		e := newOIDCEnv(t)
		other, _, _ := createTestTenantAndUser(t, e.pool, fmt.Sprintf("oidc-y-%d@example.test", time.Now().UnixNano()))
		name := "hijack"
		if _, err := e.svc.Update(context.Background(), other, e.provider, &model.UpdateSSOProviderRequest{DisplayName: &name}); err == nil {
			t.Fatal("updated a provider through another tenant's id")
		}
		if err := e.svc.Delete(context.Background(), other, e.provider); err == nil {
			t.Fatal("deleted a provider through another tenant's id")
		}
		list, _ := e.svc.List(context.Background(), other)
		for _, p := range list {
			if p.ID == e.provider {
				t.Fatal("another tenant's list shows this provider")
			}
		}
	})
}

// The state's provider binding is the only thing stopping this: tenant B
// configures the same IdP and client as tenant A, and a login started on
// A's provider is completed on B's. The IdP accepts the code either way
// (same client, same PKCE verifier), so without the binding a login
// meant for tenant A would land in tenant B.
func TestOIDCVerify_StateCannotCrossToAnotherTenantsProviderOnTheSameIdP(t *testing.T) {
	e := newOIDCEnv(t)
	other, _, _ := createTestTenantAndUser(t, e.pool, fmt.Sprintf("oidc-z-%d@example.test", time.Now().UnixNano()))
	twin := e.create(e.svc, other, e.idp, e.idp.ClientSecret)
	authURL, state := e.begin()
	email := e.email()
	code, _, err := e.idp.Authorize(authURL, email)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.finish(twin, url.Values{"code": {code}, "state": {state}}); err == nil {
		t.Fatal("a login started on tenant A's provider completed on tenant B's")
	}
	var inB int
	e.pool.QueryRow(context.Background(), `SELECT count(*) FROM users WHERE tenant_id = $1 AND lower(email) = lower($2)`, other, email).Scan(&inB)
	if inB != 0 {
		t.Fatal("the crossed login provisioned a user in tenant B")
	}
}

// Spec G3, closed: an OIDC sign-in for a suspended tenant is refused.
func TestOIDCVerify_SuspendedTenantCannotSignIn(t *testing.T) {
	e := newOIDCEnv(t)
	s := "suspended"
	if _, err := store.NewTenantStore(e.pool).Update(store.WithPlatformScope(context.Background()), e.tenantID, &model.UpdateTenantRequest{Status: &s}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		e.pool.Exec(context.Background(), `DELETE FROM access_token_cutoffs WHERE tenant_id = $1`, e.tenantID)
	})
	users, sessions := e.users(), e.sessions()
	if _, err := e.login(e.svc, e.provider, e.idp, e.email()); err == nil {
		t.Fatal("a suspended tenant's user signed in through OIDC")
	}
	e.noTrace(users, sessions)
}
