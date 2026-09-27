// EG-31 (Phase 3c) service-to-service auth: unit tests for service-token
// minting. Pure unit tests (no Postgres, no build tag): MintServiceToken
// deliberately touches no stores, so the whole surface is testable with an
// in-memory signing key. The critical assertion is that a minted token
// passes the SAME validation file-manager's JWTAuth applies (JWKS key,
// audience, issuer, sub/tenant_id/jti present, sub+tenant_id parse as
// UUIDs) — proving downstream services need zero changes.
package service_test

import (
	"crypto/rand"
	"crypto/rsa"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"encoding/json"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/lestrrat-go/jwx/v2/jwa"
	"github.com/lestrrat-go/jwx/v2/jwk"
	"github.com/lestrrat-go/jwx/v2/jwt"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/handler"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/service"
)

const (
	testIssuer   = "auth.test.local"
	testAudience = "test-audience"
	// Distinct name from the integration-tagged wave_e file's own API-key
	// constant, which is invisible in untagged builds.
	unitTestServiceAPIKey = "unit-test-internal-service-key"
)

func newSigningTokenService(t *testing.T) (*service.TokenService, jwk.Set) {
	t.Helper()

	raw, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate rsa key: %v", err)
	}
	key, err := jwk.FromRaw(raw)
	if err != nil {
		t.Fatalf("jwk from raw: %v", err)
	}
	if err := key.Set(jwk.KeyIDKey, "test-kid"); err != nil {
		t.Fatalf("set kid: %v", err)
	}
	if err := key.Set(jwk.AlgorithmKey, jwa.RS256); err != nil {
		t.Fatalf("set alg: %v", err)
	}

	pub, err := key.PublicKey()
	if err != nil {
		t.Fatalf("public key: %v", err)
	}
	pubSet := jwk.NewSet()
	if err := pubSet.AddKey(pub); err != nil {
		t.Fatalf("add pub key: %v", err)
	}

	// MintServiceToken uses only signingKey/issuer/audience — every store may
	// be nil, which is itself part of the contract under test (no DB coupling).
	svc := service.NewTokenService(nil, nil, nil, nil, nil, nil, nil, nil, key, pubSet, 15*time.Minute, 24*time.Hour, testAudience, testIssuer)
	return svc, pubSet
}

// validateLikeFileManager applies the same checks file-manager's authn/jwt.go
// + middleware/jwtauth.go apply: JWKS signature, issuer, audience, then
// sub/tenant_id/jti present with sub and tenant_id parsing as UUIDs.
func validateLikeFileManager(t *testing.T, raw string, keys jwk.Set) jwt.Token {
	t.Helper()
	tok, err := jwt.Parse([]byte(raw),
		jwt.WithKeySet(keys),
		jwt.WithIssuer(testIssuer),
		jwt.WithAudience(testAudience),
		jwt.WithValidate(true),
	)
	if err != nil {
		t.Fatalf("token failed file-manager-equivalent validation: %v", err)
	}
	if tok.JwtID() == "" {
		t.Fatal("jti missing")
	}
	if _, err := uuid.Parse(tok.Subject()); err != nil {
		t.Fatalf("sub is not a UUID: %v", err)
	}
	tenantClaim, ok := tok.Get("tenant_id")
	if !ok {
		t.Fatal("tenant_id claim missing")
	}
	if _, err := uuid.Parse(tenantClaim.(string)); err != nil {
		t.Fatalf("tenant_id is not a UUID: %v", err)
	}
	return tok
}

func TestEG31_MintServiceToken_PassesFileManagerValidation(t *testing.T) {
	svc, pubSet := newSigningTokenService(t)
	tenantID := uuid.New()

	raw, expiresIn, jti, err := svc.MintServiceToken(tenantID, "temporal-workers", "ocr-presigned-url", "")
	if err != nil {
		t.Fatalf("mint: %v", err)
	}
	if expiresIn != 300 {
		t.Fatalf("expected 300s TTL, got %d", expiresIn)
	}
	if jti == "" {
		t.Fatal("empty jti")
	}

	tok := validateLikeFileManager(t, raw, pubSet)

	if got, _ := tok.Get("tenant_id"); got.(string) != tenantID.String() {
		t.Fatalf("tenant_id = %v, want %s", got, tenantID)
	}
	if got, _ := tok.Get("token_type"); got.(string) != "internal_service" {
		t.Fatalf("token_type = %v, want internal_service", got)
	}
	if got, _ := tok.Get("service"); got.(string) != "temporal-workers" {
		t.Fatalf("service = %v", got)
	}
	if got, _ := tok.Get("purpose"); got.(string) != "ocr-presigned-url" {
		t.Fatalf("purpose = %v", got)
	}
	if ttl := time.Until(tok.Expiration()); ttl > 5*time.Minute || ttl < 4*time.Minute {
		t.Fatalf("unexpected exp window: %v", ttl)
	}
}

func TestEG31_ServiceAccountID_StableAcrossCalls(t *testing.T) {
	a := service.ServiceAccountID("temporal-workers")
	b := service.ServiceAccountID("temporal-workers")
	c := service.ServiceAccountID("some-other-service")
	if a != b {
		t.Fatal("service account UUID must be deterministic")
	}
	if a == c {
		t.Fatal("distinct services must get distinct subjects")
	}
}

func TestEG31_MintServiceToken_OmitsEmptyPurpose(t *testing.T) {
	svc, pubSet := newSigningTokenService(t)
	raw, _, _, err := svc.MintServiceToken(uuid.New(), "temporal-workers", "", "")
	if err != nil {
		t.Fatalf("mint: %v", err)
	}
	tok := validateLikeFileManager(t, raw, pubSet)
	if _, ok := tok.Get("purpose"); ok {
		t.Fatal("purpose claim should be absent when not supplied")
	}
}

// TestD4_MintServiceToken_ElevatedScopeAllowlist pins the allowlist that is
// the actual enforcement point for every service-token privilege beyond the
// shared "service:documents" default (D-4, 2026-08-11, the EG-PA-19
// amendment). Three cases: the one allowed pair succeeds and carries the
// requested scope; the same scope requested by a different service is
// refused; an empty scope request always gets the unelevated default
// regardless of which service asks.
func TestD4_MintServiceToken_ElevatedScopeAllowlist(t *testing.T) {
	svc, pubSet := newSigningTokenService(t)

	t.Run("allowlisted pair succeeds and carries the requested scope", func(t *testing.T) {
		raw, _, _, err := svc.MintServiceToken(uuid.New(), "hitl-service", "sample-defect-rate-halt", "processing-authorization:halt")
		if err != nil {
			t.Fatalf("mint: %v", err)
		}
		tok := validateLikeFileManager(t, raw, pubSet)
		scopes, ok := tok.Get("scopes")
		if !ok {
			t.Fatal("scopes claim missing")
		}
		got, ok := scopes.([]interface{})
		if !ok || len(got) != 1 || got[0].(string) != "processing-authorization:halt" {
			t.Fatalf("scopes = %v, want exactly [processing-authorization:halt]", scopes)
		}
	})

	t.Run("non-allowlisted service requesting the same scope is refused", func(t *testing.T) {
		_, _, _, err := svc.MintServiceToken(uuid.New(), "temporal-workers", "", "processing-authorization:halt")
		if err == nil {
			t.Fatal("expected an error; temporal-workers is not allowlisted for processing-authorization:halt")
		}
	})

	t.Run("hitl-service requesting an unlisted scope is refused, not silently downgraded", func(t *testing.T) {
		_, _, _, err := svc.MintServiceToken(uuid.New(), "hitl-service", "", "admin:*")
		if err == nil {
			t.Fatal("expected an error; hitl-service is not allowlisted for admin:*")
		}
	})

	t.Run("empty scope always gets the unelevated default, any service", func(t *testing.T) {
		raw, _, _, err := svc.MintServiceToken(uuid.New(), "hitl-service", "", "")
		if err != nil {
			t.Fatalf("mint: %v", err)
		}
		tok := validateLikeFileManager(t, raw, pubSet)
		scopes, _ := tok.Get("scopes")
		got, ok := scopes.([]interface{})
		if !ok || len(got) != 1 || got[0].(string) != "service:documents" {
			t.Fatalf("scopes = %v, want exactly [service:documents]", scopes)
		}
	})
}

// Handler-level tests: the full HTTP surface behind ServiceAPIKey.

func newServiceTokenRouter(t *testing.T) (chi.Router, jwk.Set) {
	t.Helper()
	svc, pubSet := newSigningTokenService(t)
	h := handler.NewServiceTokenHandler(svc)
	r := chi.NewRouter()
	r.Route("/internal/v1", func(r chi.Router) {
		r.Use(middleware.ServiceAPIKey(unitTestServiceAPIKey))
		r.Post("/service-tokens", h.Mint)
	})
	return r, pubSet
}

func TestEG31_ServiceTokenEndpoint_MintsValidToken(t *testing.T) {
	r, pubSet := newServiceTokenRouter(t)
	tenantID := uuid.New()

	body := `{"tenant_id":"` + tenantID.String() + `","service":"temporal-workers","purpose":"ocr","workflow_id":"wf-1","activity":"ExtractOCR"}`
	req := httptest.NewRequest(http.MethodPost, "/internal/v1/service-tokens", strings.NewReader(body))
	req.Header.Set("X-Internal-API-Key", unitTestServiceAPIKey)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		AccessToken string `json:"access_token"`
		TokenType   string `json:"token_type"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.TokenType != "Bearer" || resp.ExpiresIn != 300 {
		t.Fatalf("unexpected response meta: %+v", resp)
	}
	validateLikeFileManager(t, resp.AccessToken, pubSet)
}

func TestEG31_ServiceTokenEndpoint_RejectsBadRequests(t *testing.T) {
	r, _ := newServiceTokenRouter(t)

	cases := []struct {
		name    string
		apiKey  string
		body    string
		wantStatus int
	}{
		{"missing api key", "", `{"tenant_id":"` + uuid.NewString() + `","service":"x"}`, http.StatusUnauthorized},
		{"wrong api key", "nope", `{"tenant_id":"` + uuid.NewString() + `","service":"x"}`, http.StatusUnauthorized},
		{"invalid tenant uuid", unitTestServiceAPIKey, `{"tenant_id":"not-a-uuid","service":"x"}`, http.StatusBadRequest},
		{"missing service", unitTestServiceAPIKey, `{"tenant_id":"` + uuid.NewString() + `"}`, http.StatusBadRequest},
		{"garbage body", unitTestServiceAPIKey, `{{{`, http.StatusBadRequest},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/internal/v1/service-tokens", strings.NewReader(tc.body))
			if tc.apiKey != "" {
				req.Header.Set("X-Internal-API-Key", tc.apiKey)
			}
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)
			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d (body: %s)", rec.Code, tc.wantStatus, rec.Body.String())
			}
		})
	}
}
