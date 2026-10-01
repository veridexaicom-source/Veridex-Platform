package temporalclient

import (
	"crypto/tls"
	"os"
	"path/filepath"
	"testing"
)

func TestTLSConfig(t *testing.T) {
	if c, err := TLSConfig("", ""); c != nil || err == nil {
		t.Fatalf("empty CA must be refused, got %v %v", c, err)
	}
	dir := t.TempDir()
	notPEM := filepath.Join(dir, "x")
	if err := os.WriteFile(notPEM, []byte("not a certificate"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := TLSConfig(notPEM, ""); err == nil {
		t.Error("accepted a CA file with no certificate")
	}
	if _, err := TLSConfig(filepath.Join(dir, "missing"), ""); err == nil {
		t.Error("accepted a missing CA file")
	}

	ca := filepath.Join(dir, "ca.crt")
	if err := os.WriteFile(ca, testCA, 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := TLSConfig(ca, "temporal-frontend")
	if err != nil {
		t.Fatal(err)
	}
	if c.InsecureSkipVerify || c.RootCAs == nil || c.MinVersion != tls.VersionTLS13 || c.ServerName != "temporal-frontend" {
		t.Errorf("config %+v", c)
	}
}
