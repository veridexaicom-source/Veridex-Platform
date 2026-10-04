//go:build livecheck

package livecheck_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-webauthn/webauthn/webauthn"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/testutil/softauth"
)

// A stub of the registration endpoints built on the real go-webauthn library,
// with the tenant guard the real router applies (HTTP 403 without a matching
// X-Tenant-ID). It exists because the first live run failed on exactly that
// guard: the harness had never sent the header and no test noticed. The live
// checks must pass against a faithful stub and fail against one that accepts a
// wrong origin.

const stubTenant = "00000000-0000-0000-0000-000000000000"

type stubUser struct{}

func (stubUser) WebAuthnID() []byte                         { return []byte("u") }
func (stubUser) WebAuthnName() string                       { return "u" }
func (stubUser) WebAuthnDisplayName() string                { return "u" }
func (stubUser) WebAuthnCredentials() []webauthn.Credential { return nil }

func stubServer(t *testing.T, origins []string) *httptest.Server {
	t.Helper()
	rp, err := webauthn.New(&webauthn.Config{RPID: "veridexeai.com", RPDisplayName: "V", RPOrigins: origins})
	if err != nil {
		t.Fatal(err)
	}
	var session *webauthn.SessionData
	creds := 0
	guard := func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") == "" || r.Header.Get("X-Tenant-ID") != stubTenant {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			h(w, r)
		}
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/user/mfa/webauthn/register/begin", guard(func(w http.ResponseWriter, r *http.Request) {
		c, s, _ := rp.BeginRegistration(stubUser{})
		session = s
		json.NewEncoder(w).Encode(c)
	}))
	mux.HandleFunc("/v1/user/mfa/webauthn/register/finish", guard(func(w http.ResponseWriter, r *http.Request) {
		if _, err := rp.FinishRegistration(stubUser{}, *session, r); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"detail": "verify registration: " + err.Error()})
			return
		}
		creds++
		w.WriteHeader(http.StatusCreated)
	}))
	mux.HandleFunc("/v1/user/mfa/webauthn/credentials", guard(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(make([]int, creds))
	}))
	return httptest.NewServer(mux)
}

func setEnv(t *testing.T, base string) {
	t.Setenv("LIVE_BASE_URL", base)
	t.Setenv("LIVE_TOKEN", "x")
	t.Setenv("LIVE_RP_ID", "veridexeai.com")
	t.Setenv("LIVE_RP_ORIGIN", "https://app.veridexeai.com")
	t.Setenv("LIVE_TENANT_ID", stubTenant)
}

func TestHarness_PassesAgainstAFaithfulServer(t *testing.T) {
	srv := stubServer(t, []string{"https://app.veridexeai.com"})
	defer srv.Close()
	setEnv(t, srv.URL)
	t.Run("origin", TestLive_WebAuthn_WrongOriginIsRefused)
	t.Run("type", TestLive_WebAuthn_WrongCeremonyTypeIsRefused)
}

// The live check must report an error when the server accepts a wrong origin.
func TestHarness_CatchesAServerThatAcceptsAWrongOrigin(t *testing.T) {
	srv := stubServer(t, []string{"https://app.veridexeai.com", "https://evil.example"})
	defer srv.Close()
	setEnv(t, srv.URL)
	if err := env(t).refused(t, softauth.Options{Origin: "https://evil.example"}, "origin"); err == nil {
		t.Fatal("the live check passed against a server that accepts a wrong origin")
	}
}

// And when the tenant header is missing the check cannot pass by accident: the
// stub refuses with 403, as the real router does.
func TestHarness_SendsTheTenantHeader(t *testing.T) {
	srv := stubServer(t, []string{"https://app.veridexeai.com"})
	defer srv.Close()
	setEnv(t, srv.URL)
	t.Setenv("LIVE_TENANT_ID", "11111111-1111-1111-1111-111111111111") // not the stub's tenant
	l := env(t)
	status, _ := l.call(t, http.MethodGet, "/v1/user/mfa/webauthn/credentials", nil)
	if status != http.StatusForbidden {
		t.Fatalf("a mismatched tenant header got HTTP %d, want 403", status)
	}
}
