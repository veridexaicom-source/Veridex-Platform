package workloadidentity

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"math/big"
	"net"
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
)

const (
	issuer   = "https://kubernetes.default.svc.cluster.local"
	audience = "veridex-auth"
	bearer   = "auth-service-projected-token"
	worker   = "system:serviceaccount:veridex-workers:temporal-worker"
)

// cluster plays the API server: a TLS server that serves the JWKS only to a
// caller presenting auth-service's bearer token.
type cluster struct {
	srv     *httptest.Server
	keys    []*rsa.PrivateKey
	kids    []string
	fetches atomic.Int32
	extra   jwk.Key     // an extra (hostile) key to publish, if set
	down    atomic.Bool // answer 503, as an unreachable API server would
}

func newCluster(t *testing.T) *cluster {
	t.Helper()
	c := &cluster{}
	c.rotate(t)
	c.srv = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.fetches.Add(1)
		if c.down.Load() {
			http.Error(w, "unavailable", http.StatusServiceUnavailable)
			return
		}
		if r.Header.Get("Authorization") != "Bearer "+bearer {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		set := jwk.NewSet()
		for i, k := range c.keys {
			pub, err := jwk.FromRaw(k.Public())
			if err != nil {
				t.Error(err)
			}
			_ = pub.Set(jwk.KeyIDKey, c.kids[i])
			_ = pub.Set(jwk.AlgorithmKey, jwa.RS256)
			_ = pub.Set(jwk.KeyUsageKey, "sig")
			_ = set.AddKey(pub)
		}
		if c.extra != nil {
			_ = set.AddKey(c.extra)
		}
		_ = json.NewEncoder(w).Encode(set)
	}))
	t.Cleanup(c.srv.Close)
	return c
}

// rotate adds a new signing key and makes it current.
func (c *cluster) rotate(t *testing.T) {
	t.Helper()
	k, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	c.keys = append(c.keys, k)
	c.kids = append(c.kids, "kid-"+string(rune('a'+len(c.kids))))
}

// sign issues a token as the cluster would, with the current key.
func (c *cluster) sign(t *testing.T, mutate func(jwt.Token)) string {
	t.Helper()
	tok := jwt.New()
	_ = tok.Set(jwt.IssuerKey, issuer)
	_ = tok.Set(jwt.AudienceKey, []string{audience})
	_ = tok.Set(jwt.SubjectKey, worker)
	_ = tok.Set(jwt.ExpirationKey, time.Now().Add(10*time.Minute))
	_ = tok.Set(jwt.IssuedAtKey, time.Now())
	if mutate != nil {
		mutate(tok)
	}
	i := len(c.keys) - 1
	key, _ := jwk.FromRaw(c.keys[i])
	_ = key.Set(jwk.KeyIDKey, c.kids[i])
	signed, err := jwt.Sign(tok, jwt.WithKey(jwa.RS256, key))
	if err != nil {
		t.Fatal(err)
	}
	return string(signed)
}

func newVerifier(t *testing.T, c *cluster) *Verifier {
	t.Helper()
	dir := t.TempDir()
	ca := filepath.Join(dir, "ca.crt")
	if err := os.WriteFile(ca, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: c.srv.Certificate().Raw}), 0o600); err != nil {
		t.Fatal(err)
	}
	tokenFile := filepath.Join(dir, "token")
	if err := os.WriteFile(tokenFile, []byte(bearer+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	v, err := New(Config{Issuer: issuer, Audience: audience, JWKSURL: c.srv.URL + "/openid/v1/jwks", TokenFile: tokenFile, CAFile: ca})
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestValidTokenNamesTheWorkload(t *testing.T) {
	c := newCluster(t)
	v := newVerifier(t, c)
	id, err := v.Verify(context.Background(), c.sign(t, nil))
	if err != nil {
		t.Fatal(err)
	}
	if id.Key() != "veridex-workers/temporal-worker" || id.Subject() != worker {
		t.Errorf("identity %+v", id)
	}
}

func TestRefusesEveryForgeryAndMisuse(t *testing.T) {
	c := newCluster(t)
	v := newVerifier(t, c)
	other, _ := rsa.GenerateKey(rand.Reader, 2048)
	cases := map[string]string{
		"wrong audience (the API server's default)": c.sign(t, func(tok jwt.Token) {
			_ = tok.Set(jwt.AudienceKey, []string{"https://kubernetes.default.svc.cluster.local"})
		}),
		"wrong issuer": c.sign(t, func(tok jwt.Token) { _ = tok.Set(jwt.IssuerKey, "https://evil.example") }),
		"expired":      c.sign(t, func(tok jwt.Token) { _ = tok.Set(jwt.ExpirationKey, time.Now().Add(-5*time.Minute)) }),
		"no expiry": c.sign(t, func(tok jwt.Token) {
			_ = tok.Remove(jwt.ExpirationKey)
		}),
		"subject is a user, not a ServiceAccount": c.sign(t, func(tok jwt.Token) { _ = tok.Set(jwt.SubjectKey, "admin") }),
		"subject with an extra segment": c.sign(t, func(tok jwt.Token) {
			_ = tok.Set(jwt.SubjectKey, "system:serviceaccount:veridex-workers:temporal-worker:x")
		}),
		"signed by a key the cluster does not publish": func() string {
			tok := jwt.New()
			_ = tok.Set(jwt.IssuerKey, issuer)
			_ = tok.Set(jwt.AudienceKey, []string{audience})
			_ = tok.Set(jwt.SubjectKey, worker)
			_ = tok.Set(jwt.ExpirationKey, time.Now().Add(10*time.Minute))
			k, _ := jwk.FromRaw(other)
			_ = k.Set(jwk.KeyIDKey, c.kids[0]) // claims the real kid
			s, _ := jwt.Sign(tok, jwt.WithKey(jwa.RS256, k))
			return string(s)
		}(),
		"unsigned (alg none)": func() string {
			enc := base64.RawURLEncoding
			hdr, _ := json.Marshal(map[string]string{"alg": "none", "kid": c.kids[0]})
			body, _ := json.Marshal(map[string]any{"iss": issuer, "aud": []string{audience}, "sub": worker, "exp": time.Now().Add(10 * time.Minute).Unix()})
			return enc.EncodeToString(hdr) + "." + enc.EncodeToString(body) + "."
		}(),
		"garbage": "not.a.token",
	}
	for name, raw := range cases {
		_, err := v.Verify(context.Background(), raw)
		if !errors.Is(err, ErrInvalidToken) {
			t.Errorf("%s: accepted (err %v)", name, err)
			continue
		}
		// The handler logs this error, so it must never carry the token or
		// any of its encoded parts (a replayable credential in the logs).
		for _, part := range strings.Split(raw, ".") {
			if len(part) > 8 && strings.Contains(err.Error(), part) {
				t.Errorf("%s: error carries token material: %v", name, err)
			}
		}
	}
}

// HS256 signed with the RSA public key as the secret: the classic algorithm
// confusion. The verifier must refuse it.
func TestRefusesAlgorithmConfusion(t *testing.T) {
	c := newCluster(t)
	v := newVerifier(t, c)
	der := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: mustMarshalPub(t, &c.keys[0].PublicKey)})
	tok := jwt.New()
	_ = tok.Set(jwt.IssuerKey, issuer)
	_ = tok.Set(jwt.AudienceKey, []string{audience})
	_ = tok.Set(jwt.SubjectKey, worker)
	_ = tok.Set(jwt.ExpirationKey, time.Now().Add(10*time.Minute))
	hk, _ := jwk.FromRaw(der)
	_ = hk.Set(jwk.KeyIDKey, c.kids[0])
	s, err := jwt.Sign(tok, jwt.WithKey(jwa.HS256, hk))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := v.Verify(context.Background(), string(s)); !errors.Is(err, ErrInvalidToken) {
		t.Errorf("HS256 with the public key accepted (err %v)", err)
	}
}

// A JWKS that offers a symmetric key is refused outright.
func TestRefusesSymmetricKeyInJWKS(t *testing.T) {
	c := newCluster(t)
	sym, _ := jwk.FromRaw([]byte("shared-secret-shared-secret-1234"))
	_ = sym.Set(jwk.KeyIDKey, "kid-sym")
	c.extra = sym
	v := newVerifier(t, c)
	if _, err := v.Verify(context.Background(), c.sign(t, nil)); !errors.Is(err, ErrKeysUnavailable) {
		t.Errorf("verified against a JWKS holding a symmetric key (err %v)", err)
	}
}

// The JWKS is read with auth-service's own bearer token and only the
// configured CA: a wrong token or an untrusted server yields no keys.
func TestFetchNeedsBearerAndTrustedCA(t *testing.T) {
	c := newCluster(t)
	v := newVerifier(t, c)
	if err := os.WriteFile(v.cfg.TokenFile, []byte("wrong-token"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := v.Verify(context.Background(), c.sign(t, nil)); !errors.Is(err, ErrKeysUnavailable) {
		t.Errorf("verified without a valid bearer for the JWKS (err %v)", err)
	}
	// The same JWKS (the cluster's real keys) behind a certificate the
	// configured CA did not sign: only the TLS check can refuse it.
	// (httptest.NewTLSServer would reuse the one built-in test certificate.)
	other := httptest.NewUnstartedServer(c.srv.Config.Handler)
	other.TLS = &tls.Config{Certificates: []tls.Certificate{selfSigned(t)}}
	other.StartTLS()
	defer other.Close()
	if _, err := New(Config{Issuer: issuer, Audience: audience, JWKSURL: "http://" + strings.TrimPrefix(other.URL, "https://"), TokenFile: v.cfg.TokenFile, CAFile: v.cfg.CAFile}); err == nil {
		t.Error("accepted a plain-http JWKS URL")
	}
	v2, err := New(Config{Issuer: issuer, Audience: audience, JWKSURL: other.URL, TokenFile: v.cfg.TokenFile, CAFile: v.cfg.CAFile})
	if err != nil {
		t.Fatal(err)
	}
	base := c.fetches.Load()
	_, err = v2.Verify(context.Background(), c.sign(t, nil))
	if !errors.Is(err, ErrKeysUnavailable) || !strings.Contains(err.Error(), "certificate") {
		t.Errorf("fetched keys from a server the CA does not sign (err %v)", err)
	}
	if c.fetches.Load() != base {
		t.Error("the untrusted server was sent a request (and auth-service's bearer token)")
	}
}

// After the cluster rotates its key, a token with the new kid triggers one
// refetch and verifies; unknown kids cannot force fetches faster than the
// refetch interval.
func TestKeyRotationAndRefetchLimit(t *testing.T) {
	c := newCluster(t)
	v := newVerifier(t, c)
	if _, err := v.Verify(context.Background(), c.sign(t, nil)); err != nil {
		t.Fatal(err)
	}
	base := c.fetches.Load()
	c.rotate(t)
	// Let the refetch interval pass on the verifier's clock.
	start := time.Now()
	v.now = func() time.Time { return start.Add(refetchInterval + time.Second) }
	if _, err := v.Verify(context.Background(), c.sign(t, nil)); err != nil {
		t.Fatalf("token with the rotated key refused: %v", err)
	}
	if got := c.fetches.Load() - base; got != 1 {
		t.Errorf("rotation caused %d fetches, want 1", got)
	}
	// Forged kids inside the interval: no further fetches.
	for i := 0; i < 5; i++ {
		other, _ := rsa.GenerateKey(rand.Reader, 2048)
		tok := jwt.New()
		_ = tok.Set(jwt.SubjectKey, worker)
		k, _ := jwk.FromRaw(other)
		_ = k.Set(jwk.KeyIDKey, "forged-"+string(rune('a'+i)))
		s, _ := jwt.Sign(tok, jwt.WithKey(jwa.RS256, k))
		_, _ = v.Verify(context.Background(), string(s))
	}
	if got := c.fetches.Load() - base; got != 1 {
		t.Errorf("forged kids caused %d fetches in total, want still 1", got)
	}
}

// An unreachable API server must not turn each request into a fetch: one
// attempt per refetchInterval, whether or not keys were ever loaded.
func TestFetchAttemptsAreRateLimitedWhenTheAPIServerIsDown(t *testing.T) {
	c := newCluster(t)
	c.down.Store(true)
	v := newVerifier(t, c)
	start := time.Now()
	v.now = func() time.Time { return start }
	good := c.sign(t, nil)
	for i := 0; i < 5; i++ {
		if _, err := v.Verify(context.Background(), good); !errors.Is(err, ErrKeysUnavailable) || errors.Is(err, ErrInvalidToken) {
			t.Fatalf("want ErrKeysUnavailable only, got %v", err)
		}
	}
	if got := c.fetches.Load(); got != 1 {
		t.Errorf("cold start with the API server down: %d fetches, want 1", got)
	}
	// Recovery: once the interval passes, the next request fetches again.
	c.down.Store(false)
	v.now = func() time.Time { return start.Add(refetchInterval) }
	if _, err := v.Verify(context.Background(), good); err != nil {
		t.Fatalf("not recovered after the interval: %v", err)
	}
	// Loaded, then down again: unknown kids reuse the cached set without
	// a fetch per request.
	c.down.Store(true)
	base := c.fetches.Load()
	v.now = func() time.Time { return start.Add(3 * refetchInterval) }
	c.rotate(t)
	for i := 0; i < 5; i++ {
		_, _ = v.Verify(context.Background(), c.sign(t, nil))
	}
	if got := c.fetches.Load() - base; got != 1 {
		t.Errorf("API server down with keys cached: %d fetches, want 1", got)
	}
}

// A caller that hangs up during the first fetch must not spend the attempt
// for everyone else.
func TestCancelledCallerDoesNotSpendTheFetch(t *testing.T) {
	c := newCluster(t)
	v := newVerifier(t, c)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, _ = v.Verify(ctx, c.sign(t, nil))
	if _, err := v.Verify(context.Background(), c.sign(t, nil)); err != nil {
		t.Fatalf("a cancelled first caller locked out the next: %v", err)
	}
}

// selfSigned is a certificate for 127.0.0.1 that no test CA signs.
func selfSigned(t *testing.T) tls.Certificate {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "impostor"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		IPAddresses:  []net.IP{net.IPv4(127, 0, 0, 1)},
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}
}

func mustMarshalPub(t *testing.T, pub *rsa.PublicKey) []byte {
	t.Helper()
	der, err := x509.MarshalPKIXPublicKey(pub)
	if err != nil {
		t.Fatal(err)
	}
	return der
}

func TestConfigIsRequired(t *testing.T) {
	if _, err := New(Config{}); err == nil {
		t.Error("empty config accepted")
	}
}
