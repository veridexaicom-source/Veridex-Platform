package middleware

// T1a plan EG2: RequireWorkload with the REAL workloadidentity.Verifier,
// against a local stand-in for the API server's JWKS endpoint, and tokens
// built the way the cluster and an attacker would build them.

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/lestrrat-go/jwx/v2/jwa"
	"github.com/lestrrat-go/jwx/v2/jwk"
	"github.com/lestrrat-go/jwx/v2/jwt"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/workloadidentity"
)

const (
	clusterIssuer = "https://kubernetes.default.svc.cluster.local"
	saAudience    = "veridex-auth"
	readerToken   = "auth-service-own-projected-token"
)

func rsaKey(t *testing.T) *rsa.PrivateKey {
	t.Helper()
	k, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

// realVerifier serves clusterKey's public half as the cluster JWKS and
// returns a real Verifier for it, plus a switch that takes the JWKS down.
func realVerifier(t *testing.T, clusterKey *rsa.PrivateKey) (*workloadidentity.Verifier, *atomic.Bool) {
	t.Helper()
	down := &atomic.Bool{}
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if down.Load() || r.Header.Get("Authorization") != "Bearer "+readerToken {
			http.Error(w, "unavailable", http.StatusServiceUnavailable)
			return
		}
		pub, _ := jwk.FromRaw(clusterKey.Public())
		_ = pub.Set(jwk.KeyIDKey, "cluster-kid")
		_ = pub.Set(jwk.AlgorithmKey, jwa.RS256)
		set := jwk.NewSet()
		_ = set.AddKey(pub)
		_ = json.NewEncoder(w).Encode(set)
	}))
	t.Cleanup(srv.Close)
	dir := t.TempDir()
	ca, tokenFile := filepath.Join(dir, "ca.crt"), filepath.Join(dir, "token")
	_ = os.WriteFile(ca, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: srv.Certificate().Raw}), 0o600)
	_ = os.WriteFile(tokenFile, []byte(readerToken), 0o600)
	v, err := workloadidentity.New(workloadidentity.Config{
		Issuer: clusterIssuer, Audience: saAudience, JWKSURL: srv.URL + "/openid/v1/jwks", TokenFile: tokenFile, CAFile: ca,
	})
	if err != nil {
		t.Fatal(err)
	}
	return v, down
}

type claims struct {
	sub, iss, aud string
	exp           time.Duration
}

func signed(t *testing.T, key *rsa.PrivateKey, c claims) string {
	t.Helper()
	tok := jwt.New()
	_ = tok.Set(jwt.SubjectKey, c.sub)
	_ = tok.Set(jwt.IssuerKey, c.iss)
	_ = tok.Set(jwt.AudienceKey, []string{c.aud})
	_ = tok.Set(jwt.IssuedAtKey, time.Now().Add(-time.Minute))
	_ = tok.Set(jwt.ExpirationKey, time.Now().Add(c.exp))
	k, _ := jwk.FromRaw(key)
	_ = k.Set(jwk.KeyIDKey, "cluster-kid")
	out, err := jwt.Sign(tok, jwt.WithKey(jwa.RS256, k))
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

func TestRequireWorkloadWithTheRealVerifier(t *testing.T) {
	clusterKey, attackerKey := rsaKey(t), rsaKey(t)
	v, _ := realVerifier(t, clusterKey)
	good := claims{sub: "system:serviceaccount:veridex-workers:temporal-worker-lifecycle", iss: clusterIssuer, aud: saAudience, exp: 10 * time.Minute}
	with := func(f func(*claims)) claims { c := good; f(&c); return c }

	valid := signed(t, clusterKey, good)
	parts := strings.Split(valid, ".")
	// Re-encode the payload with another subject but keep the signature.
	tampered := parts[0] + "." + strings.Split(signed(t, clusterKey, with(func(c *claims) { c.sub = "system:serviceaccount:veridex-workers:x" })), ".")[1] + "." + parts[2]

	for _, c := range []struct {
		name  string
		token string
		want  int
	}{
		{"lifecycle worker", valid, http.StatusTeapot},
		{"heartbeat worker (genuine, not allowed)", signed(t, clusterKey, with(func(c *claims) { c.sub = "system:serviceaccount:veridex-workers:temporal-worker" })), http.StatusForbidden},
		{"same name in another namespace", signed(t, clusterKey, with(func(c *claims) { c.sub = "system:serviceaccount:veridex-auth:temporal-worker-lifecycle" })), http.StatusForbidden},
		{"expired", signed(t, clusterKey, with(func(c *claims) { c.exp = -5 * time.Minute })), http.StatusUnauthorized},
		{"Temporal audience (a Temporal token replayed)", signed(t, clusterKey, with(func(c *claims) { c.aud = "temporal-frontend" })), http.StatusUnauthorized},
		{"auth-service issuer (a user token)", signed(t, clusterKey, with(func(c *claims) { c.iss = "https://auth.veridexeai.com" })), http.StatusUnauthorized},
		{"signed by an unpublished key", signed(t, attackerKey, good), http.StatusUnauthorized},
		{"tampered payload", tampered, http.StatusUnauthorized},
		{"not a ServiceAccount subject", signed(t, clusterKey, with(func(c *claims) { c.sub = "admin" })), http.StatusUnauthorized},
	} {
		t.Run(c.name, func(t *testing.T) {
			var scope string
			got := do(RequireWorkload(v, lifecycle)(reached(&scope)), map[string]string{"Authorization": "Bearer " + c.token})
			if got != c.want {
				t.Errorf("status %d, want %d", got, c.want)
			}
		})
	}

	// The cluster keys gone before the first fetch: 503, not 401 (our
	// outage, not the caller's fault). A fresh verifier, so nothing is cached.
	v2, down2 := realVerifier(t, clusterKey)
	down2.Store(true)
	var scope string
	if got := do(RequireWorkload(v2, lifecycle)(reached(&scope)), map[string]string{"Authorization": "Bearer " + valid}); got != http.StatusServiceUnavailable {
		t.Errorf("keys unavailable: status %d, want 503", got)
	}
}
