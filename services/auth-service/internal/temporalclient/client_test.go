package temporalclient

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"math/big"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type fakeMinter struct {
	now   *time.Time
	ttl   time.Duration
	err   error
	calls int
}

func (m *fakeMinter) MintSelfTemporalToken(aud string) (string, time.Time, error) {
	m.calls++
	if m.err != nil {
		return "", time.Time{}, m.err
	}
	return "tok-" + string(rune('0'+m.calls)), m.now.Add(m.ttl), nil
}

func provider(m *fakeMinter, now *time.Time) *Provider {
	p := NewProvider(m, "temporal-frontend")
	p.now = func() time.Time { return *now }
	return p
}

func header(t *testing.T, p *Provider) (string, error) {
	t.Helper()
	h, err := p.GetHeaders(context.Background())
	if err != nil {
		return "", err
	}
	if len(h) != 1 {
		t.Fatalf("headers %v, want only authorization", h)
	}
	return h["authorization"], nil
}

func TestProviderCachesAndRefreshesAtHalfLife(t *testing.T) {
	now := time.Unix(1_000_000, 0)
	m := &fakeMinter{now: &now, ttl: 5 * time.Minute}
	p := provider(m, &now)
	if h, err := header(t, p); err != nil || h != "Bearer tok-1" {
		t.Fatalf("first: %q %v", h, err)
	}
	now = now.Add(149 * time.Second) // before half-life: cached
	if h, _ := header(t, p); h != "Bearer tok-1" || m.calls != 1 {
		t.Errorf("before half-life: %q after %d mints", h, m.calls)
	}
	now = now.Add(2 * time.Second) // past half-life: refreshed
	if h, _ := header(t, p); h != "Bearer tok-2" || m.calls != 2 {
		t.Errorf("past half-life: %q after %d mints", h, m.calls)
	}
}

// A failed refresh keeps the cached token while it is safely valid, then
// fails the call rather than sending a token that dies in flight.
func TestProviderRidesOutAFailedRefreshThenFails(t *testing.T) {
	now := time.Unix(1_000_000, 0)
	m := &fakeMinter{now: &now, ttl: 5 * time.Minute}
	p := provider(m, &now)
	if _, err := header(t, p); err != nil {
		t.Fatal(err)
	}
	m.err = errors.New("signing key unavailable")
	now = now.Add(200 * time.Second)
	if h, err := header(t, p); err != nil || h != "Bearer tok-1" {
		t.Errorf("inside the window: %q %v", h, err)
	}
	now = now.Add(91 * time.Second) // 291s: within earlyExpiry of 300s
	if _, err := header(t, p); err == nil {
		t.Error("a token about to expire was sent")
	}
	m.err = nil
	if h, err := header(t, p); err != nil || h != "Bearer tok-4" {
		t.Errorf("after recovery: %q %v", h, err)
	}
}

func TestProviderFailsWithoutAnyToken(t *testing.T) {
	now := time.Unix(1_000_000, 0)
	p := provider(&fakeMinter{now: &now, err: errors.New("no key")}, &now)
	if _, err := header(t, p); err == nil {
		t.Error("headers returned with no token")
	}
	p = provider(&fakeMinter{now: &now, ttl: -time.Second}, &now)
	if _, err := header(t, p); err == nil {
		t.Error("an already expired token was sent")
	}
	// Fresh but inside earlyExpiry: it would die in flight.
	p = provider(&fakeMinter{now: &now, ttl: 5 * time.Second}, &now)
	if _, err := header(t, p); err == nil {
		t.Error("a token with 5s left was sent")
	}
}

// writeCA writes srv's certificate as a PEM CA file.
func writeCA(t *testing.T, srv *httptest.Server) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "ca.crt")
	if err := os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: srv.Certificate().Raw}), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// otherCA writes a freshly generated, unrelated self-signed CA. (Every
// httptest TLS server shares one built-in certificate, so a second test
// server is not a different CA.)
func otherCA(t *testing.T) string {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(42), Subject: pkix.Name{CommonName: "impostor CA"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign,
		DNSNames: []string{"example.com"},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "other.crt")
	if err := os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestTLSTrustsOnlyTheGivenCA(t *testing.T) {
	frontend := httptest.NewTLSServer(nil)
	defer frontend.Close()

	cfg, err := TLSConfig(writeCA(t, frontend), "example.com")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.InsecureSkipVerify || cfg.MinVersion != tls.VersionTLS13 || cfg.RootCAs == nil {
		t.Fatalf("tls config %+v", cfg)
	}
	conn, err := tls.Dial("tcp", frontend.Listener.Addr().String(), cfg)
	if err != nil {
		t.Fatalf("handshake with the trusted frontend failed: %v", err)
	}
	conn.Close()

	other, err := TLSConfig(otherCA(t), "example.com")
	if err != nil {
		t.Fatal(err)
	}
	if conn, err := tls.Dial("tcp", frontend.Listener.Addr().String(), other); err == nil {
		conn.Close()
		t.Error("a server signed by an untrusted CA was accepted")
	}
	wrongName, _ := TLSConfig(writeCA(t, frontend), "not-the-frontend.example")
	if conn, err := tls.Dial("tcp", frontend.Listener.Addr().String(), wrongName); err == nil {
		conn.Close()
		t.Error("a certificate for another name was accepted")
	}
}

func TestNoPlaintextAndNoGarbageCA(t *testing.T) {
	if _, err := TLSConfig("", ""); err == nil {
		t.Error("empty CA file accepted (plaintext mode)")
	}
	bad := filepath.Join(t.TempDir(), "bad.crt")
	_ = os.WriteFile(bad, []byte("not a certificate"), 0o600)
	if _, err := TLSConfig(bad, ""); err == nil {
		t.Error("a file without a PEM certificate accepted")
	}
	if _, err := TLSConfig(filepath.Join(t.TempDir(), "missing.crt"), ""); err == nil {
		t.Error("a missing CA file accepted")
	}
}

func TestOptions(t *testing.T) {
	srv := httptest.NewTLSServer(nil)
	defer srv.Close()
	ca := writeCA(t, srv)
	now := time.Now()
	p := provider(&fakeMinter{now: &now, ttl: time.Minute}, &now)
	o, err := Options(Config{HostPort: "temporal-frontend.veridex-messaging.svc:7233", Namespace: "veridex", CAFile: ca}, p)
	if err != nil {
		t.Fatal(err)
	}
	if o.Namespace != "veridex" || o.ConnectionOptions.TLS == nil || o.HeadersProvider == nil {
		t.Errorf("options %+v", o)
	}
	for name, c := range map[string]Config{
		"no host":      {Namespace: "veridex", CAFile: ca},
		"no namespace": {HostPort: "h:7233", CAFile: ca},
		"no CA":        {HostPort: "h:7233", Namespace: "veridex"},
	} {
		if _, err := Options(c, p); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
	if _, err := Options(Config{HostPort: "h:7233", Namespace: "veridex", CAFile: ca}, nil); err == nil {
		t.Error("no token provider accepted")
	}
	// New is lazy: no server is contacted.
	if c, err := New(Config{HostPort: "127.0.0.1:1", Namespace: "veridex", CAFile: ca}, p); err != nil {
		t.Errorf("lazy client failed without a server: %v", err)
	} else {
		c.Close()
	}
}
