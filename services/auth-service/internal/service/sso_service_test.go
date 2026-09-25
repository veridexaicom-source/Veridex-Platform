package service

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"testing"
	"time"
)

func TestValidateProviderConfig_OIDC(t *testing.T) {
	valid := []byte(`{"issuer":"https://idp.example.com","client_id":"abc","client_secret_ref":"my-secret"}`)
	if err := validateProviderConfig("oidc", valid); err != nil {
		t.Fatalf("expected valid oidc config to pass, got: %v", err)
	}

	missing := []byte(`{"issuer":"https://idp.example.com"}`)
	if err := validateProviderConfig("oidc", missing); err == nil {
		t.Fatal("expected missing client_id/client_secret_ref to fail validation")
	}
}

func TestValidateProviderConfig_SAML(t *testing.T) {
	cert := generateTestCertPEM(t)

	valid := []byte(`{"entity_id":"https://idp.example.com/metadata","sso_url":"https://idp.example.com/sso","x509_cert":` + quoteJSONString(cert) + `}`)
	if err := validateProviderConfig("saml", valid); err != nil {
		t.Fatalf("expected valid saml config to pass, got: %v", err)
	}

	badCert := []byte(`{"entity_id":"https://idp.example.com/metadata","sso_url":"https://idp.example.com/sso","x509_cert":"not-a-cert"}`)
	if err := validateProviderConfig("saml", badCert); err == nil {
		t.Fatal("expected invalid x509_cert to fail validation")
	}

	missing := []byte(`{"entity_id":"https://idp.example.com/metadata"}`)
	if err := validateProviderConfig("saml", missing); err == nil {
		t.Fatal("expected missing sso_url/x509_cert to fail validation")
	}
}

func TestValidateProviderConfig_RejectsUnknownType(t *testing.T) {
	// validateProviderConfig itself only branches on known types and returns
	// nil for anything else -- the actual rejection of an unknown
	// provider_type happens one layer up, in SSOService.Create. This test
	// documents that boundary so a future refactor doesn't silently start
	// accepting garbage provider_type values at the config-validation layer.
	if err := validateProviderConfig("ldap", []byte(`{}`)); err != nil {
		t.Fatalf("validateProviderConfig should not itself reject unknown types, got: %v", err)
	}
}

func generateTestCertPEM(t *testing.T) string {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate test key: %v", err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "test-idp"},
		NotBefore:    time.Now(),
		NotAfter:     time.Now().Add(24 * time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatalf("create test cert: %v", err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
}

func quoteJSONString(s string) string {
	// Minimal JSON string escaping sufficient for a PEM block (only
	// newlines need escaping; PEM contains no quotes or backslashes).
	out := make([]byte, 0, len(s)+2)
	out = append(out, '"')
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			out = append(out, '\\', 'n')
		} else {
			out = append(out, s[i])
		}
	}
	out = append(out, '"')
	return string(out)
}
