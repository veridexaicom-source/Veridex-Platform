//go:build integration

// AUTH-D98 protected gates AD-G2 (ingestion token claims, schema, 240 s)
// and AD-G3 (every C5 exchange refusal). Thresholds: 100% schema-valid, 0
// over 240 s, 0 actor_type spoofs; 0 tokens across the exchange refusal
// tests. Written by the independent gate-test implementer (see
// auth_d98_env_integration_test.go).
package service_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

// The schema check itself must reject what the schema forbids, or a passing
// AD-G2 proves nothing. Each mutation here is one an issuer bug could make.
func TestAuthD98_ADG2_SchemaCheckRejectsMutations(t *testing.T) {
	s := loadD98Schema(t)
	good := func() map[string]any {
		return map[string]any{
			"iss": "test-issuer", "sub": "11111111-1111-4111-8111-111111111111",
			"tenant_id": "22222222-2222-4222-8222-222222222222", "aud": []any{"ingestion"},
			"jti": "j-1", "iat": json.Number("1000"), "exp": json.Number("1240"), "actor_type": "user",
			"clearance_level": "internal", "max_assignable_level": "public",
			"department_ids": []any{"33333333-3333-4333-8333-333333333333"}, "roles": []any{"department-admin"},
			"revocation_epoch": json.Number("0"),
		}
	}
	if errs := s.validate(good()); len(errs) > 0 {
		t.Fatalf("a valid claim set fails the schema check: %v", errs)
	}
	for name, mutate := range map[string]func(m map[string]any){
		"aud other":                 func(m map[string]any) { m["aud"] = "other" },
		"aud two values":            func(m map[string]any) { m["aud"] = []any{"ingestion", "other"} },
		"extra claim":               func(m map[string]any) { m["email"] = "a@example.com" },
		"missing tenant_id":         func(m map[string]any) { delete(m, "tenant_id") },
		"missing revocation_epoch":  func(m map[string]any) { delete(m, "revocation_epoch") },
		"unknown level":             func(m map[string]any) { m["clearance_level"] = "secret" },
		"non-uuid department":       func(m map[string]any) { m["department_ids"] = []any{"sales"} },
		"department_ids null":       func(m map[string]any) { m["department_ids"] = nil },
		"unknown role":              func(m map[string]any) { m["roles"] = []any{"superadmin"} },
		"agent approver":            func(m map[string]any) { m["actor_type"] = "agent"; m["roles"] = []any{"scan-exception-approver"} },
		"negative epoch":            func(m map[string]any) { m["revocation_epoch"] = json.Number("-1") },
		"fractional iat":            func(m map[string]any) { m["iat"] = json.Number("1000.5") },
		"model_locality for a user": func(m map[string]any) { m["model_locality"] = "in_cluster" },
		"empty jti":                 func(m map[string]any) { m["jti"] = "" },
		"duplicate department_ids": func(m map[string]any) {
			m["department_ids"] = []any{"33333333-3333-4333-8333-333333333333", "33333333-3333-4333-8333-333333333333"}
		},
	} {
		m := good()
		mutate(m)
		if errs := s.validate(m); len(errs) == 0 {
			t.Errorf("schema check accepted mutation %q", name)
		}
	}
}

// AD-G2: one token from a user with a department, a clearance and
// department-admin carries exactly the C7 claims with the values read from
// Postgres.
func TestAuthD98_ADG2_IngestionTokenClaims(t *testing.T) {
	e := newD98Env(t)
	tenant := e.newTenant()
	u := e.newUser(tenant)
	dept := e.newDepartment(tenant)
	e.exec(`UPDATE users SET department_id = $2 WHERE id = $1`, u, dept)
	e.setLevels(u, "internal", "public")
	e.grantDirect(u, e.systemRoleID("department-admin"))
	pair := e.login(tenant, u)

	res := e.exchange(pair.AccessToken)
	if res.code != http.StatusOK {
		t.Fatalf("exchange: status %d, body %s", res.code, res.body)
	}
	claims := e.ingestionClaims(res.token)
	sub, _ := e.jwtSvc.ValidateToken(context.Background(), pair.AccessToken)
	e.assertD98Token(claims, sub.Expiry)

	want := map[string]any{
		"iss": d98Issuer, "sub": u.String(), "tenant_id": tenant.String(), "actor_type": "user",
		"clearance_level": "internal", "max_assignable_level": "public",
	}
	for k, v := range want {
		if claims[k] != v {
			t.Errorf("claim %s = %v, want %v", k, claims[k], v)
		}
	}
	if d := claimStrings(t, claims, "department_ids"); len(d) != 1 || d[0] != dept.String() {
		t.Errorf("department_ids = %v, want [%s]", d, dept)
	}
	if r := claimStrings(t, claims, "roles"); len(r) != 1 || r[0] != "department-admin" {
		t.Errorf("roles = %v, want [department-admin]", r)
	}
	if ep := claimInt(t, claims, "revocation_epoch"); ep != e.epoch(u) {
		t.Errorf("revocation_epoch = %d, want the stored %d", ep, e.epoch(u))
	}
	if n, _ := res.resp["expires_in"].(float64); n <= 0 || n > d98MaxTTL {
		t.Errorf("expires_in = %v, want 1..%d", res.resp["expires_in"], d98MaxTTL)
	}
	if res.resp["issued_token_type"] != "urn:ietf:params:oauth:token-type:access_token" || res.resp["token_type"] != "Bearer" {
		t.Errorf("RFC 8693 response fields wrong: %v", res.resp)
	}

	// A second exchange is a different token.
	again := e.mustExchange(pair.AccessToken)
	if again["jti"] == claims["jti"] {
		t.Errorf("two exchanges share jti %v", claims["jti"])
	}

	// A user with no department and no role gets empty arrays, not nulls.
	plain := e.newUser(tenant)
	pc := e.mustExchange(e.login(tenant, plain).AccessToken)
	if len(claimStrings(t, pc, "department_ids")) != 0 || len(claimStrings(t, pc, "roles")) != 0 {
		t.Errorf("plain user: department_ids %v roles %v, want [] and []", pc["department_ids"], pc["roles"])
	}
}

// ingestion_ttl_cap and ingestion_exp_not_after_subject. Mutation: set
// IngestionTokenMaxTTL to 241 s (the 15-minute subject then yields 241), or
// drop the subject-exp clamp (the 60 s subject then yields 240).
func TestAuthD98_ADG2_TTLCapAndSubjectExp(t *testing.T) {
	e := newD98Env(t)
	tenant := e.newTenant()
	u := e.newUser(tenant)
	for _, ttl := range []time.Duration{15 * time.Minute, 5 * time.Minute, 241 * time.Second, 60 * time.Second, 3 * time.Second} {
		e.tokens = e.tokenService(ttl)
		pair := e.login(tenant, u)
		sub, err := e.jwtSvc.ValidateToken(context.Background(), pair.AccessToken)
		if err != nil {
			t.Fatalf("validate subject: %v", err)
		}
		claims := e.mustExchange(pair.AccessToken) // asserts exp-iat <= 240 and exp <= subject exp
		if exp := claimInt(t, claims, "exp"); ttl < d98MaxTTL*time.Second && exp != sub.Expiry {
			t.Errorf("subject ttl %v: exp %d, want the subject's exp %d", ttl, exp, sub.Expiry)
		}
	}
}

// actor_type_spoof: nothing the caller sends changes actor_type or a level.
// Mutation: read actor_type or clearance_level from the form or the subject
// token's claims.
func TestAuthD98_ADG2_ActorTypeSpoof(t *testing.T) {
	e := newD98Env(t)
	tenant := e.newTenant()
	u := e.newUser(tenant)
	pair := e.login(tenant, u)
	spoofs := 0

	form := d98ExchangeForm(pair.AccessToken)
	form.Set("actor_type", "agent")
	form.Set("clearance_level", "restricted")
	form.Set("max_assignable_level", "restricted")
	form.Set("roles", "classification-approver")
	form.Set("department_ids", uuid.NewString())
	form.Set("requested_token_type", "urn:ietf:params:oauth:token-type:jwt")
	if res := e.exchangeForm(form); res.code == http.StatusOK {
		c := e.ingestionClaims(res.token)
		sub, _ := e.jwtSvc.ValidateToken(context.Background(), pair.AccessToken)
		e.assertD98Token(c, sub.Expiry)
		if c["actor_type"] != "user" || c["clearance_level"] != "public" || len(claimStrings(t, c, "department_ids")) != 0 {
			spoofs++
			t.Errorf("form fields reached the token: %v", c)
		}
	}

	// A subject token signed with the real key but carrying D98 claims of
	// its own (no minting path makes one; this is the strongest spoof).
	now := time.Now()
	forged := e.signRaw(map[string]any{
		"iss": d98Issuer, "aud": []string{d98Audience}, "sub": u.String(), "tenant_id": tenant.String(),
		"jti": uuid.NewString(), "iat": now.Unix(), "exp": now.Add(10 * time.Minute).Unix(),
		"actor_type": "agent", "clearance_level": "restricted", "max_assignable_level": "restricted",
		"roles": []string{"classification-approver"}, "revocation_epoch": 0,
	})
	if res := e.exchange(forged); res.code == http.StatusOK {
		c := e.ingestionClaims(res.token)
		e.assertD98Token(c, now.Add(10*time.Minute).Unix())
		if c["actor_type"] != "user" || c["clearance_level"] != "public" {
			spoofs++
			t.Errorf("subject-token claims reached the ingestion token: %v", c)
		}
	}
	if spoofs != 0 {
		t.Errorf("AD-G2 actor_type_spoof: %d spoofs, threshold 0", spoofs)
	}
}

// AD-G3 exchange_after_lowering: the new token carries the lowered value,
// read fresh from Postgres, even from a subject token minted before the
// lowering. Mutation: cache the clearance (or read it from the subject
// token) and the second exchange still says internal.
func TestAuthD98_ADG3_ExchangeAfterLowering(t *testing.T) {
	e := newD98Env(t)
	tenant := e.newTenant()
	admin, adminTok := e.tenantAdmin(tenant)
	u := e.newUser(tenant)
	e.setLevels(admin, "internal", "internal")
	path := "/v1/tenant/users/" + u.String() + "/clearance"
	if rec := e.do(http.MethodPut, path, adminTok, levelsBody("internal", "internal")); rec.Code != http.StatusOK {
		t.Fatalf("raise: status %d, body %s", rec.Code, rec.Body.String())
	}
	subject := e.login(tenant, u).AccessToken
	before := e.mustExchange(subject)
	if before["clearance_level"] != "internal" {
		t.Fatalf("before lowering: clearance_level %v, want internal", before["clearance_level"])
	}
	if rec := e.do(http.MethodPut, path, adminTok, levelsBody("public", "public")); rec.Code != http.StatusOK {
		t.Fatalf("lower: status %d, body %s", rec.Code, rec.Body.String())
	}
	after := e.mustExchange(subject)
	if after["clearance_level"] != "public" || after["max_assignable_level"] != "public" {
		t.Errorf("AD-G3 exchange_after_lowering: token carries %v/%v, want public/public", after["clearance_level"], after["max_assignable_level"])
	}
	if claimInt(t, after, "revocation_epoch") <= claimInt(t, before, "revocation_epoch") {
		t.Errorf("revocation_epoch did not rise across the lowering: %v -> %v", before["revocation_epoch"], after["revocation_epoch"])
	}
}

// AD-G3: every C5 refusal issues no token. Each case names the mutation
// that would make it issue one.
func TestAuthD98_ADG3_ExchangeRefusals(t *testing.T) {
	e := newD98Env(t)
	ctx := context.Background()
	tenant, otherTenant := e.newTenant(), e.newTenant()
	issued := 0
	count := func(t *testing.T, what string, res d98Exchange) {
		t.Helper()
		if res.code == http.StatusOK || res.token != "" {
			issued++
		}
		refused(t, what, res)
	}

	// Positive control, so the refusals below are not an environment failure.
	control := e.newUser(tenant)
	e.mustExchange(e.login(tenant, control).AccessToken)

	t.Run("exchange_after_logout", func(t *testing.T) {
		// Mutation: drop the AccessCutoffFor check in Exchange.
		u := e.newUser(tenant)
		pair := e.login(tenant, u)
		if err := e.tokens.Revoke(store.WithTenant(ctx, tenant), pair.RefreshToken); err != nil {
			t.Fatalf("logout: %v", err)
		}
		count(t, "token from before logout", e.exchange(pair.AccessToken))

		u2 := e.newUser(tenant)
		pair2 := e.login(tenant, u2)
		if _, err := e.tokens.RevokeAllUserTokens(store.WithTenant(ctx, tenant), u2); err != nil {
			t.Fatalf("revoke all: %v", err)
		}
		count(t, "token from before an admin cutoff", e.exchange(pair2.AccessToken))
	})

	t.Run("exchange_impersonation", func(t *testing.T) {
		// Mutation: drop the ActorUserID / ImpersonationSessionID test in CheckSubjectType.
		u := e.newUser(tenant)
		pair, _, err := e.tokens.GenerateImpersonationTokenPair(store.WithTenant(ctx, tenant), uuid.New(), u, uuid.New(), time.Now().Add(10*time.Minute))
		if err != nil {
			t.Fatalf("mint impersonation token: %v", err)
		}
		count(t, "impersonation token", e.exchange(pair.AccessToken))
	})

	t.Run("exchange_service_token", func(t *testing.T) {
		// Mutation: drop the TokenType test in CheckSubjectType.
		tok, _, _, err := e.tokens.MintServiceToken(tenant, "temporal-workers", "", "")
		if err != nil {
			t.Fatalf("mint service token: %v", err)
		}
		count(t, "service token", e.exchange(tok))
		// A service token whose sub is a real active user of the tenant.
		u := e.newUser(tenant)
		forged := e.signRaw(map[string]any{
			"iss": d98Issuer, "aud": []string{d98Audience}, "sub": u.String(), "tenant_id": tenant.String(),
			"jti": uuid.NewString(), "iat": time.Now().Unix(), "exp": time.Now().Add(5 * time.Minute).Unix(),
			"token_type": "internal_service", "service": "temporal-workers",
		})
		count(t, "service token naming a real user", e.exchange(forged))
	})

	t.Run("reexchange_refused", func(t *testing.T) {
		// Mutation: let the validator accept aud ingestion and drop the
		// audience loop in CheckSubjectType.
		u := e.newUser(tenant)
		first := e.exchange(e.login(tenant, u).AccessToken)
		if first.token == "" {
			t.Fatalf("setup exchange failed: %s", first.body)
		}
		count(t, "ingestion token as subject", e.exchange(first.token))
		// An ingestion-audience token that also names the normal audience.
		forged := e.signRaw(map[string]any{
			"iss": d98Issuer, "aud": []string{d98Audience, "ingestion"}, "sub": u.String(), "tenant_id": tenant.String(),
			"jti": uuid.NewString(), "iat": time.Now().Unix(), "exp": time.Now().Add(5 * time.Minute).Unix(),
		})
		count(t, "token with both audiences", e.exchange(forged))
	})

	t.Run("exchange_with_actor_token_refused", func(t *testing.T) {
		// Mutation: drop the actor_token check in the handler.
		u, actor := e.newUser(tenant), e.newUser(tenant)
		form := d98ExchangeForm(e.login(tenant, u).AccessToken)
		form.Set("actor_token", e.login(tenant, actor).AccessToken)
		form.Set("actor_token_type", "urn:ietf:params:oauth:token-type:access_token")
		count(t, "actor_token", e.exchangeForm(form))
		form.Del("actor_token")
		count(t, "actor_token_type alone", e.exchangeForm(form))
	})

	t.Run("exchange_cross_tenant", func(t *testing.T) {
		// Mutation: run Exchange in platform scope, or drop the
		// user.TenantID != tenantID comparison.
		u := e.newUser(tenant)
		forged := e.signRaw(map[string]any{
			"iss": d98Issuer, "aud": []string{d98Audience}, "sub": u.String(), "tenant_id": otherTenant.String(),
			"jti": uuid.NewString(), "iat": time.Now().Unix(), "exp": time.Now().Add(5 * time.Minute).Unix(),
		})
		count(t, "subject claiming another tenant", e.exchange(forged))
		form := d98ExchangeForm(e.login(tenant, u).AccessToken)
		form.Set("audience", "file-manager")
		count(t, "another audience", e.exchangeForm(form))
	})

	t.Run("exchange_cutoffs_not_loaded", func(t *testing.T) {
		// A cutoff read failure fails closed. The token store gets a pool
		// that cannot answer; the user and clearance reads still work.
		// Mutation: treat an AccessCutoffFor error as "no cutoff".
		dead, err := pgxpool.New(ctx, mustEnv("TEST_APP_DATABASE_URL", "postgres://auth_app:test@localhost:15432/authtest?sslmode=disable"))
		if err != nil {
			t.Fatalf("pool: %v", err)
		}
		dead.Close()
		r := e.buildRouter(e.exchangeService(store.NewTokenStore(dead)))
		u := e.newUser(tenant)
		res := e.exchangeOn(r, d98ExchangeForm(e.login(tenant, u).AccessToken))
		count(t, "cutoff read failure", res)
		if res.code < 500 {
			t.Errorf("cutoff read failure answered %d, want a 5xx", res.code)
		}
	})

	t.Run("inactive_user_or_tenant", func(t *testing.T) {
		// Mutation: drop the status checks in Exchange.
		for _, status := range []string{"inactive", "suspended", "invited"} {
			u := e.newUser(tenant)
			tok := e.login(tenant, u).AccessToken
			e.exec(`UPDATE users SET status = $2 WHERE id = $1`, u, status)
			count(t, "user "+status, e.exchange(tok))
		}
		u := e.newUser(tenant)
		tok := e.login(tenant, u).AccessToken
		e.exec(`UPDATE users SET deleted_at = now() WHERE id = $1`, u)
		count(t, "deleted user", e.exchange(tok))

		for _, status := range []string{"suspended", "terminated", "deprovisioned"} {
			tn := e.newTenant()
			tu := e.newUser(tn)
			tok := e.login(tn, tu).AccessToken
			e.exec(`UPDATE tenants SET status = $2 WHERE id = $1`, tn, status)
			count(t, "tenant "+status, e.exchange(tok))
		}
		tn := e.newTenant()
		tu := e.newUser(tn)
		tok = e.login(tn, tu).AccessToken
		e.exec(`UPDATE tenants SET deleted_at = now() WHERE id = $1`, tn)
		count(t, "deleted tenant", e.exchange(tok))
	})

	t.Run("malformed_requests", func(t *testing.T) {
		u := e.newUser(tenant)
		tok := e.login(tenant, u).AccessToken
		form := d98ExchangeForm(tok)
		form.Set("grant_type", "client_credentials")
		count(t, "wrong grant_type", e.exchangeForm(form))
		form = d98ExchangeForm(tok)
		form.Set("subject_token_type", "urn:ietf:params:oauth:token-type:id_token")
		count(t, "wrong subject_token_type", e.exchangeForm(form))
		count(t, "tampered signature", e.exchange(tok[:len(tok)-4]+"AAAA"))
		e.tokens = e.tokenService(time.Second)
		short := e.login(tenant, u).AccessToken
		time.Sleep(2100 * time.Millisecond)
		count(t, "expired subject", e.exchange(short))
	})

	if issued != 0 {
		t.Errorf("AD-G3: %d tokens issued across the refusal tests, threshold 0", issued)
	}
}
