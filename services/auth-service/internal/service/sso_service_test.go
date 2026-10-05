package service

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
)

func TestValidateProviderConfig_OIDC(t *testing.T) {
	valid := []byte(`{"issuer":"https://idp.example.com","client_id":"abc"}`)
	if err := validateProviderConfig("oidc", valid); err != nil {
		t.Fatalf("expected valid oidc config to pass, got: %v", err)
	}

	missing := []byte(`{"issuer":"https://idp.example.com"}`)
	if err := validateProviderConfig("oidc", missing); err == nil {
		t.Fatal("expected missing client_id to fail validation")
	}
}

// A secret must never be stored inside config, where List returns it in
// plaintext. Unknown keys, the retired client_secret_ref included, are
// refused, and so is a non-https issuer, which would carry the secret in
// clear to the token endpoint.
func TestValidateProviderConfig_OIDCRefusesSecretsAndInsecureIssuers(t *testing.T) {
	for name, raw := range map[string]string{
		"client_secret in config":   `{"issuer":"https://idp.example.com","client_id":"abc","client_secret":"plain"}`,
		"retired client_secret_ref": `{"issuer":"https://idp.example.com","client_id":"abc","client_secret_ref":"x"}`,
		"any unknown key":           `{"issuer":"https://idp.example.com","client_id":"abc","extra":1}`,
		"trailing document":         `{"issuer":"https://idp.example.com","client_id":"abc"}{"client_secret":"plain"}`,
		"http issuer":               `{"issuer":"http://idp.example.com","client_id":"abc"}`,
		"schemeless issuer":         `{"issuer":"idp.example.com","client_id":"abc"}`,
		"https issuer with no host": `{"issuer":"https:///path","client_id":"abc"}`,
		"not an object":             `"https://idp.example.com"`,
		"case-variant secret key":   `{"issuer":"https://idp.example.com","client_id":"abc","Client_Secret":"plain"}`,
	} {
		t.Run(name, func(t *testing.T) {
			err := validateProviderConfig("oidc", []byte(raw))
			if err == nil {
				t.Fatal("accepted")
			}
			if strings.Contains(err.Error(), "plain") {
				t.Fatalf("error echoes the secret: %v", err)
			}
		})
	}
}

func TestWithClientSecretKeys(t *testing.T) {
	k1, k2 := strings.Repeat("11", 32), strings.Repeat("22", 32)
	ok := []struct {
		name         string
		cur          string
		curVer       int
		prev         string
		prevVer      int
		wantVersions []int
	}{
		{"unset leaves oidc off", "", 1, "", 0, nil},
		{"current only", k1, 1, "", 0, []int{1}},
		{"current and previous", k2, 2, k1, 1, []int{1, 2}},
	}
	for _, c := range ok {
		t.Run(c.name, func(t *testing.T) {
			s, err := (&SSOService{}).WithClientSecretKeys(c.cur, c.curVer, c.prev, c.prevVer)
			if err != nil {
				t.Fatal(err)
			}
			if len(s.secretKeys) != len(c.wantVersions) {
				t.Fatalf("keys %v, want versions %v", s.secretKeys, c.wantVersions)
			}
			for _, v := range c.wantVersions {
				if _, ok := s.secretKeys[v]; !ok {
					t.Fatalf("no key for version %d", v)
				}
			}
		})
	}
	bad := []struct {
		name    string
		cur     string
		curVer  int
		prev    string
		prevVer int
	}{
		{"previous without current", "", 1, k1, 1},
		{"short current", "abcd", 1, "", 0},
		{"non-hex current", strings.Repeat("zz", 32), 1, "", 0},
		{"zero version", k1, 0, "", 0},
		{"previous same version", k2, 1, k1, 1},
		{"previous version unset", k2, 2, k1, 0},
		{"previous same key", k1, 2, k1, 1},
		{"short previous", k2, 2, "abcd", 1},
	}
	for _, c := range bad {
		t.Run(c.name, func(t *testing.T) {
			_, err := (&SSOService{}).WithClientSecretKeys(c.cur, c.curVer, c.prev, c.prevVer)
			if err == nil {
				t.Fatal("accepted")
			}
			if strings.Contains(err.Error(), k1) || strings.Contains(err.Error(), k2) {
				t.Fatalf("error echoes a key: %v", err)
			}
		})
	}
}

func TestClientSecret_FailsClosed(t *testing.T) {
	s, err := (&SSOService{}).WithClientSecretKeys(strings.Repeat("11", 32), 1, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	tenant, id := uuid.New(), uuid.New()
	sealed, err := s.sealClientSecret(tenant, id, "s3cr3t")
	if err != nil {
		t.Fatal(err)
	}
	v1, v9 := 1, 9
	p := &model.SSOProvider{ID: id, TenantID: tenant, ClientSecretEncrypted: &sealed.Encrypted, ClientSecretKeyVersion: &v1}
	if got, err := s.clientSecret(p); err != nil || got != "s3cr3t" {
		t.Fatalf("own row: %q, %v", got, err)
	}
	for name, mod := range map[string]func(p *model.SSOProvider){
		"no secret":         func(p *model.SSOProvider) { p.ClientSecretEncrypted, p.ClientSecretKeyVersion = nil, nil },
		"unknown version":   func(p *model.SSOProvider) { p.ClientSecretKeyVersion = &v9 },
		"moved to provider": func(p *model.SSOProvider) { p.ID = uuid.New() },
		"moved to tenant":   func(p *model.SSOProvider) { p.TenantID = uuid.New() },
	} {
		t.Run(name, func(t *testing.T) {
			q := *p
			mod(&q)
			if got, err := s.clientSecret(&q); err == nil {
				t.Fatalf("opened to %q", got)
			}
		})
	}

	off := &SSOService{}
	if _, err := off.sealClientSecret(tenant, id, "s3cr3t"); err == nil {
		t.Fatal("sealed without a key")
	}
	for _, bad := range []string{"", "   ", strings.Repeat("x", maxClientSecretLen+1)} {
		if _, err := s.sealClientSecret(tenant, id, bad); err == nil {
			t.Fatalf("sealed an invalid secret of length %d", len(bad))
		}
	}
}

func TestOIDCEndpointChanged(t *testing.T) {
	base := json.RawMessage(`{"issuer":"https://a.example","client_id":"c"}`)
	for next, want := range map[string]bool{
		`{"issuer":"https://a.example","client_id":"c"}`: false,
		`{"client_id":"c","issuer":"https://a.example"}`: false,
		`{"issuer":"https://b.example","client_id":"c"}`: true,
		`{"issuer":"https://a.example","client_id":"d"}`: true,
		`not json`: true,
	} {
		if got := oidcEndpointChanged(base, json.RawMessage(next)); got != want {
			t.Errorf("%s: changed=%v, want %v", next, got, want)
		}
	}
	if !oidcEndpointChanged(json.RawMessage(`garbage`), base) {
		t.Error("unreadable stored config must count as changed")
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
