package cache

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Needs a TLS-only Redis whose certificate was signed by TEST_REDIS_TLS_CA
// (and TEST_REDIS_TLS_OTHER_CA: an unrelated CA). Skips otherwise.
func TestNewRedisClient_TrustsOnlyTheConfiguredCA(t *testing.T) {
	addr, ca, other := os.Getenv("TEST_REDIS_TLS_ADDR"), os.Getenv("TEST_REDIS_TLS_CA"), os.Getenv("TEST_REDIS_TLS_OTHER_CA")
	if addr == "" || ca == "" || other == "" {
		t.Skip("TEST_REDIS_TLS_ADDR / TEST_REDIS_TLS_CA / TEST_REDIS_TLS_OTHER_CA not set")
	}
	ctx := context.Background()
	url := "rediss://" + addr

	c, err := NewRedisClient(ctx, url, ca)
	if err != nil {
		t.Fatalf("internal CA: %v", err)
	}
	if err := HealthCheck(ctx, c); err != nil {
		t.Fatalf("PING over TLS with the internal CA: %v", err)
	}
	c.Close()

	// System roots only: the internal CA is unknown, verification must fail.
	if c, err := NewRedisClient(ctx, url, ""); err == nil {
		if HealthCheck(ctx, c) == nil {
			t.Fatal("connected without the internal CA: certificate not verified")
		}
		c.Close()
	}
	// An unrelated CA must not be accepted either.
	if c, err := NewRedisClient(ctx, url, other); err == nil {
		if HealthCheck(ctx, c) == nil {
			t.Fatal("connected while trusting an unrelated CA")
		}
		c.Close()
	}
}

func TestNewRedisClient_RefusesMisconfiguration(t *testing.T) {
	dir := t.TempDir()
	empty := filepath.Join(dir, "empty.pem")
	os.WriteFile(empty, []byte("not a certificate"), 0o600)
	valid := filepath.Join(dir, "ca.pem")
	os.WriteFile(valid, selfSignedPEM(t), 0o600)

	// Each must fail on its own configuration check, before any dial --
	// asserting only "an error" would pass on the connection refusal too.
	cases := map[string]struct{ url, ca, wantErr string }{
		// A VALID CA file, so only the URL check can reject this case.
		"CA with a plaintext URL": {"redis://localhost:1", valid, "not rediss://"},
		"CA file missing":         {"rediss://localhost:1", filepath.Join(dir, "missing.pem"), "read redis CA"},
		"CA file without PEM":     {"rediss://localhost:1", empty, "no PEM certificate"},
	}
	for name, c := range cases {
		_, err := NewRedisClient(context.Background(), c.url, c.ca)
		if err == nil || !strings.Contains(err.Error(), c.wantErr) {
			t.Errorf("%s: got %v, want error containing %q", name, err, c.wantErr)
		}
	}
}

func selfSignedPEM(t *testing.T) []byte {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "test"},
		NotBefore: time.Now(), NotAfter: time.Now().Add(time.Hour), IsCA: true, BasicConstraintsValid: true}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
}
