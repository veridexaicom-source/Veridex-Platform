//go:build integration

package service_test

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"testing"
	"time"

	"golang.org/x/oauth2"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/cache"
)

// The ID token's nonce must match the one this login sent, and its email
// must be verified by the IdP, before the email is used to pick or create
// an account. Each refusal must leave no user and no session behind.

func (e *oidcEnv) users() int {
	var n int
	if err := e.pool.QueryRow(context.Background(), `SELECT count(*) FROM users WHERE tenant_id = $1`, e.tenantID).Scan(&n); err != nil {
		e.t.Fatal(err)
	}
	return n
}

func TestOIDCClaims_AuthorizationRequestCarriesAFreshNonce(t *testing.T) {
	e := newOIDCEnv(t)
	ctx := e.idp.Context(context.Background())
	seen := map[string]bool{}
	for i := 0; i < 3; i++ {
		authURL, err := e.svc.InitiateLogin(ctx, e.provider)
		if err != nil {
			t.Fatal(err)
		}
		u, _ := url.Parse(authURL)
		n := u.Query().Get("nonce")
		if len(n) < 32 || seen[n] {
			t.Fatalf("nonce %q is missing, short or reused", n)
		}
		seen[n] = true
	}
}

func TestOIDCClaims_VerifiedEmailAndMatchingNonceSignIn(t *testing.T) {
	for name, v := range map[string]any{"boolean true": true, `string "true"`: "true"} {
		t.Run(name, func(t *testing.T) {
			e := newOIDCEnv(t)
			e.idp.Claims = func(c map[string]any) { c["email_verified"] = v }
			if pair, err := e.login(e.svc, e.provider, e.idp, e.email()); err != nil || pair == nil {
				t.Fatalf("refused: %v", err)
			}
		})
	}
}

func TestOIDCClaims_UnsafeTokensAreRefusedAndLeaveNoTrace(t *testing.T) {
	cases := map[string]func(c map[string]any){
		"no nonce":               func(c map[string]any) { delete(c, "nonce") },
		"wrong nonce":            func(c map[string]any) { c["nonce"] = "not-the-nonce-this-login-sent" },
		"empty nonce":            func(c map[string]any) { c["nonce"] = "" },
		"email_verified false":   func(c map[string]any) { c["email_verified"] = false },
		"email_verified missing": func(c map[string]any) { delete(c, "email_verified") },
		"email_verified null":    func(c map[string]any) { c["email_verified"] = nil },
		`email_verified "false"`: func(c map[string]any) { c["email_verified"] = "false" },
		`email_verified "TRUE"`:  func(c map[string]any) { c["email_verified"] = "TRUE" },
		"email_verified 1":       func(c map[string]any) { c["email_verified"] = 1 },
		"email_verified [true]":  func(c map[string]any) { c["email_verified"] = []any{true} },
		`email_verified "yes"`:   func(c map[string]any) { c["email_verified"] = "yes" },
		"email_verified object":  func(c map[string]any) { c["email_verified"] = map[string]any{"value": true} },
	}
	for name, mod := range cases {
		t.Run(name, func(t *testing.T) {
			e := newOIDCEnv(t)
			e.idp.Claims = mod
			users, sessions := e.users(), e.sessions()
			if pair, err := e.login(e.svc, e.provider, e.idp, e.email()); err == nil || pair != nil {
				t.Fatal("accepted")
			}
			if e.users() != users || e.sessions() != sessions {
				t.Fatalf("a refused login left a trace: users %d to %d, sessions %d to %d", users, e.users(), sessions, e.sessions())
			}
		})
	}
}

// The takeover the email_verified check stops: someone sets the tenant
// admin's address, unverified, on their own IdP account and signs in.
func TestOIDCClaims_UnverifiedEmailCannotTakeOverAnExistingAccount(t *testing.T) {
	e := newOIDCEnv(t)
	var adminEmail string
	if err := e.pool.QueryRow(context.Background(), `SELECT email FROM users WHERE id = $1`, e.adminID).Scan(&adminEmail); err != nil {
		t.Fatal(err)
	}
	e.idp.Claims = func(c map[string]any) { c["email_verified"] = false }
	sessions := e.sessions()
	if _, err := e.login(e.svc, e.provider, e.idp, adminEmail); err == nil {
		t.Fatal("an unverified email signed in as the tenant admin")
	}
	if e.sessions() != sessions {
		t.Fatal("the refused takeover created a session")
	}
}

// A token minted for one login must not complete another: login B's
// callback presented with an ID token carrying login A's nonce.
func TestOIDCClaims_NonceFromAnotherLoginIsRefused(t *testing.T) {
	e := newOIDCEnv(t)
	ctx := e.idp.Context(context.Background())
	urlA, err := e.svc.InitiateLogin(ctx, e.provider)
	if err != nil {
		t.Fatal(err)
	}
	ua, _ := url.Parse(urlA)
	nonceA := ua.Query().Get("nonce")
	e.idp.Claims = func(c map[string]any) { c["nonce"] = nonceA }
	if _, err := e.login(e.svc, e.provider, e.idp, e.email()); err == nil {
		t.Fatal("login B accepted an ID token bound to login A's nonce")
	}
}

// States written before this change carry no nonce. A callback against one
// is refused rather than skipping the check.
func TestOIDCClaims_StateWithoutANonceIsRefused(t *testing.T) {
	e := newOIDCEnv(t)
	verifier := oauth2.GenerateVerifier()
	state, err := cache.NewSSOStateStore(newTestRedis(t), 5*time.Minute).Create(context.Background(), e.provider.String(), verifier)
	if err != nil {
		t.Fatal(err)
	}
	authURL := fmt.Sprintf("https://idp.invalid/authorize?%s", url.Values{
		"client_id": {e.idp.ClientID}, "code_challenge": {oauth2.S256ChallengeFromVerifier(verifier)},
		"code_challenge_method": {"S256"}, "state": {state},
	}.Encode())
	code, _, err := e.idp.Authorize(authURL, e.email())
	if err != nil {
		t.Fatal(err)
	}
	users := e.users()
	cb := fmt.Sprintf("%s/v1/auth/sso/%s/callback?%s", oidcPublicBase, e.provider, url.Values{"code": {code}, "state": {state}}.Encode())
	r, _ := http.NewRequest(http.MethodGet, cb, nil)
	if _, err := e.svc.HandleCallback(e.idp.Context(context.Background()), e.provider, r); err == nil {
		t.Fatal("a state with no nonce completed a login")
	}
	if e.users() != users {
		t.Fatal("the refused callback created a user")
	}

}
