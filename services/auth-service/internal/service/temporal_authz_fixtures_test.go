package service

// Writes the fixtures for tests/temporal-authz (client-auth plan TA-3 PR 2):
// a JWKS and Temporal tokens produced by this service's own code paths --
// the signing-key steps of cmd/server/main.go, auth.BuildPublicKeySet and
// MintTemporalToken -- so that test can check them against Temporal's real
// authorizer. Skipped unless TEMPORAL_AUTHZ_FIXTURE_DIR is set.

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lestrrat-go/jwx/v2/jwa"
	"github.com/lestrrat-go/jwx/v2/jwk"
	"github.com/lestrrat-go/jwx/v2/jwt"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/auth"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/workloadidentity"
)

// signingKeyLikeMain repeats cmd/server/main.go: parse the PEM, RS256,
// thumbprint kid.
func signingKeyLikeMain(t *testing.T) (jwk.Key, string) {
	t.Helper()
	raw, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	privPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(raw)})
	key, err := jwk.ParseKey(privPEM, jwk.WithPEM(true))
	if err != nil {
		t.Fatal(err)
	}
	if err := key.Set(jwk.AlgorithmKey, jwa.RS256); err != nil {
		t.Fatal(err)
	}
	if err := jwk.AssignKeyID(key); err != nil {
		t.Fatal(err)
	}
	pubDER, err := x509.MarshalPKIXPublicKey(&raw.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	return key, string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pubDER}))
}

func TestWriteTemporalAuthzFixtures(t *testing.T) {
	dir := os.Getenv("TEMPORAL_AUTHZ_FIXTURE_DIR")
	if dir == "" {
		t.Skip("set TEMPORAL_AUTHZ_FIXTURE_DIR to write tests/temporal-authz fixtures")
	}
	const issuer, apiAudience, temporalAudience = "https://auth.veridexeai.com", "veridex-auth", "temporal-frontend"

	current, _ := signingKeyLikeMain(t)
	previous, previousPEM := signingKeyLikeMain(t)
	rogue, _ := signingKeyLikeMain(t) // never published

	// The published set: the current key plus the previous one (rotation
	// overlap), exactly as main.go builds it.
	set, err := auth.BuildPublicKeySet(current, previousPEM, "")
	if err != nil {
		t.Fatal(err)
	}
	svc := func(k jwk.Key) *TokenService {
		return NewTokenService(nil, nil, nil, nil, nil, nil, nil, nil, k, set, time.Minute, time.Hour, apiAudience, issuer)
	}
	mint := func(s *TokenService, ns, sa, aud string) string {
		t.Helper()
		tok, _, _, _, err := s.MintTemporalToken(workloadidentity.Identity{Namespace: ns, ServiceAccount: sa}, aud)
		if err != nil {
			t.Fatalf("mint %s/%s: %v", ns, sa, err)
		}
		return tok
	}

	// A never-allowlisted identity must get no token at all.
	if _, _, _, _, err := svc(current).MintTemporalToken(workloadidentity.Identity{Namespace: "veridex-workers", ServiceAccount: "default"}, temporalAudience); err == nil {
		t.Fatal("veridex-workers/default was minted a Temporal token")
	}

	// Expired: the same claims MintTemporalToken builds, an hour in the past,
	// signed with the current key.
	past := time.Now().Add(-time.Hour)
	expiredTok, err := jwt.NewBuilder().Subject("system:serviceaccount:veridex-workers:temporal-worker").Issuer(issuer).
		Audience([]string{temporalAudience}).IssuedAt(past).NotBefore(past).Expiration(past.Add(temporalTokenTTL)).
		Claim("token_type", "temporal_workload").Claim("permissions", []string{"veridex:write"}).Build()
	if err != nil {
		t.Fatal(err)
	}
	expired, err := jwt.Sign(expiredTok, jwt.WithKey(current.Algorithm(), current))
	if err != nil {
		t.Fatal(err)
	}

	worker := mint(svc(current), "veridex-workers", "temporal-worker", temporalAudience)
	parts := strings.Split(worker, ".")
	tampered := parts[0] + "." + strings.TrimRight(parts[1], "A") + "B." + parts[2]

	self, _, err := svc(current).MintSelfTemporalToken(temporalAudience)
	if err != nil {
		t.Fatal(err)
	}

	fixtures := map[string]any{
		"jwks": set,
		"tokens": map[string]string{
			"worker":         worker,
			"namespace_init": mint(svc(current), "veridex-workers", "temporal-namespace-init", temporalAudience),
			"web":            mint(svc(current), "veridex-messaging", "temporal-web", temporalAudience),
			"lifecycle":      mint(svc(current), "veridex-workers", "temporal-worker-lifecycle", temporalAudience),
			"auth_service":   self,
			"previous_key":   mint(svc(previous), "veridex-workers", "temporal-worker", temporalAudience),
			"rogue_key":      mint(svc(rogue), "veridex-workers", "temporal-worker", temporalAudience),
			"wrong_aud":      mint(svc(current), "veridex-workers", "temporal-worker", "temporal-frontend-other"),
			"expired":        string(expired),
			"tampered":       tampered,
		},
	}
	out, err := json.MarshalIndent(fixtures, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "fixtures.json"), out, 0o600); err != nil {
		t.Fatal(err)
	}
}
