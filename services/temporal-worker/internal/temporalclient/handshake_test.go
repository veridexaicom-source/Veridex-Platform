package temporalclient

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// testPKI is a throwaway CA and a server certificate it signed for name.
type testPKI struct {
	caPEM  []byte
	server tls.Certificate
}

func newPKI(t *testing.T, name string) testPKI {
	t.Helper()
	caKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	caTmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "test-ca"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign,
	}
	caDER, err := x509.CreateCertificate(rand.Reader, caTmpl, caTmpl, &caKey.PublicKey, caKey)
	if err != nil {
		t.Fatal(err)
	}
	caCert, err := x509.ParseCertificate(caDER)
	if err != nil {
		t.Fatal(err)
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(2), Subject: pkix.Name{CommonName: name}, DNSNames: []string{name},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, caCert, &key.PublicKey, caKey)
	if err != nil {
		t.Fatal(err)
	}
	return testPKI{
		caPEM:  pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: caDER}),
		server: tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key},
	}
}

// handshake dials a TLS server that presents srv with at most maxVersion,
// using the client config TLSConfig builds from caPEM and serverName.
func handshake(t *testing.T, srv tls.Certificate, maxVersion uint16, caPEM []byte, serverName string) error {
	t.Helper()
	ln, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{Certificates: []tls.Certificate{srv}, MaxVersion: maxVersion})
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		if c, err := ln.Accept(); err == nil {
			_ = c.(*tls.Conn).Handshake()
			c.Close()
		}
	}()
	ca := filepath.Join(t.TempDir(), "ca.crt")
	if err := os.WriteFile(ca, caPEM, 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := TLSConfig(ca, serverName)
	if err != nil {
		t.Fatal(err)
	}
	conn, err := tls.DialWithDialer(&net.Dialer{Timeout: 5 * time.Second}, "tcp", ln.Addr().String(), cfg)
	if err != nil {
		return err
	}
	return conn.Close()
}

// The client must reach a frontend whose certificate chains to the given CA
// and names the expected host, and refuse everything else.
func TestHandshakeTrustsOnlyTheConfiguredCAAndName(t *testing.T) {
	const name = "temporal-frontend.veridex-messaging.svc"
	good, other := newPKI(t, name), newPKI(t, name)

	if err := handshake(t, good.server, tls.VersionTLS13, good.caPEM, name); err != nil {
		t.Fatalf("trusted CA and matching name refused: %v", err)
	}
	for desc, err := range map[string]error{
		"certificate from another CA": handshake(t, other.server, tls.VersionTLS13, good.caPEM, name),
		"wrong server name":           handshake(t, good.server, tls.VersionTLS13, good.caPEM, "temporal-frontend.attacker.svc"),
		"server limited to TLS 1.2":   handshake(t, good.server, tls.VersionTLS12, good.caPEM, name),
	} {
		if err == nil {
			t.Errorf("%s: handshake succeeded", desc)
		}
	}
}
