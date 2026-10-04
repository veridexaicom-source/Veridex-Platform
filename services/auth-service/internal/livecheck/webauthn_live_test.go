//go:build livecheck

// Package livecheck holds checks that run against the LIVE auth-service through
// an operator's port-forward. They are not part of CI: `go test` skips this
// package unless the livecheck build tag is set, and the checks fail fast when
// the environment is missing.
//
// Unit 51 plan "Phase AUTH-1", D5, gates EG4: the live WebAuthn relying-party
// configuration refuses a registration answered for the wrong origin or the
// wrong ceremony type. The checks use the software authenticator from D1, so
// the responses are well formed and the only thing wrong is the one field under
// test.
//
// What they do NOT do: register a credential. WebAuthn registration requires
// TOTP to be enabled first, and the only live account with TOTP is the platform
// superadmin; enrolling a second factor on it is a standing change to the most
// sensitive account, so a refused registration is the most this run is allowed
// to attempt. A replayed (reused) challenge needs one successful registration,
// so it is proved in CI (webauthn_ceremony_integration_test.go) and not here.
//
// Environment (set by scripts/Invoke-Unit51LiveChecks.ps1; the token is a
// short-lived access token and is never printed):
//
//	LIVE_BASE_URL   http://127.0.0.1:<port>
//	LIVE_TOKEN      access token of a user with TOTP enabled
//	LIVE_RP_ID      expected relying-party ID
//	LIVE_RP_ORIGIN  the origin the relying party accepts
//	LIVE_TENANT_ID  the token's tenant; the tenant guard refuses a request whose
//	                X-Tenant-ID header is missing or different (HTTP 403)
package livecheck_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/go-webauthn/webauthn/protocol"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/testutil/softauth"
)

type live struct {
	base, token, rpID, origin, tenant string
}

func env(t *testing.T) live {
	t.Helper()
	l := live{
		base: os.Getenv("LIVE_BASE_URL"), token: os.Getenv("LIVE_TOKEN"),
		rpID: os.Getenv("LIVE_RP_ID"), origin: os.Getenv("LIVE_RP_ORIGIN"), tenant: os.Getenv("LIVE_TENANT_ID"),
	}
	if l.base == "" || l.token == "" || l.rpID == "" || l.origin == "" || l.tenant == "" {
		t.Fatal("LIVE_BASE_URL, LIVE_TOKEN, LIVE_RP_ID, LIVE_RP_ORIGIN and LIVE_TENANT_ID must all be set")
	}
	if !strings.HasPrefix(l.base, "http://127.0.0.1:") {
		t.Fatalf("refusing to send a token anywhere but the local port-forward (got %q)", l.base)
	}
	return l
}

func (l live) call(t *testing.T, method, path string, body []byte) (int, []byte) {
	t.Helper()
	req, err := http.NewRequest(method, l.base+path, bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+l.token)
	req.Header.Set("X-Tenant-ID", l.tenant)
	if len(body) > 0 {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		t.Fatalf("%s %s failed to connect", method, path)
	}
	defer resp.Body.Close()
	out, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, out
}

func (l live) credentialCount(t *testing.T) int {
	t.Helper()
	status, body := l.call(t, http.MethodGet, "/v1/user/mfa/webauthn/credentials", nil)
	if status != http.StatusOK {
		t.Fatalf("list credentials: HTTP %d", status)
	}
	var creds []json.RawMessage
	if err := json.Unmarshal(body, &creds); err != nil {
		t.Fatalf("decode credential list: %v", err)
	}
	return len(creds)
}

// begin starts a registration and returns the challenge, after checking that
// the relying-party ID is the one the platform is configured to serve.
func (l live) begin(t *testing.T) string {
	t.Helper()
	status, body := l.call(t, http.MethodPost, "/v1/user/mfa/webauthn/register/begin", nil)
	if status != http.StatusOK {
		t.Fatalf("begin registration: HTTP %d %s", status, truncate(body))
	}
	var creation protocol.CredentialCreation
	if err := json.Unmarshal(body, &creation); err != nil {
		t.Fatalf("decode registration options: %v", err)
	}
	if creation.Response.RelyingParty.ID != l.rpID {
		t.Fatalf("relying-party ID is %q; want %q", creation.Response.RelyingParty.ID, l.rpID)
	}
	return creation.Response.Challenge.String()
}

func truncate(b []byte) string {
	if len(b) > 200 {
		b = b[:200]
	}
	return string(b)
}

// refused sends a tampered registration and returns an error unless the server
// answered HTTP 400 with a detail naming the control that refused it and stored
// no credential. It returns the error instead of failing the test so the
// harness self-test can check that a permissive server is caught.
func (l live) refused(t *testing.T, opt softauth.Options, wantInReason string) error {
	t.Helper()
	before := l.credentialCount(t)
	challenge := l.begin(t)
	a, err := softauth.New(l.rpID)
	if err != nil {
		t.Fatal(err)
	}
	if opt.Origin == "" {
		opt.Origin = l.origin
	}
	body, err := a.Register(challenge, opt)
	if err != nil {
		t.Fatal(err)
	}
	status, resp := l.call(t, http.MethodPost, "/v1/user/mfa/webauthn/register/finish?name=unit51-live-refusal", body)
	if status != http.StatusBadRequest {
		return fmt.Errorf("tampered registration: HTTP %d %s; want 400", status, truncate(resp))
	}
	if !strings.Contains(strings.ToLower(string(resp)), strings.ToLower(wantInReason)) {
		return fmt.Errorf("refused for the wrong reason: %s (want %q)", truncate(resp), wantInReason)
	}
	if after := l.credentialCount(t); after != before {
		return fmt.Errorf("a refused registration changed the credential count from %d to %d", before, after)
	}
	return nil
}

func TestLive_WebAuthn_WrongOriginIsRefused(t *testing.T) {
	l := env(t)
	if err := l.refused(t, softauth.Options{Origin: "https://evil.example"}, "origin"); err != nil {
		t.Fatal(err)
	}
}

func TestLive_WebAuthn_WrongCeremonyTypeIsRefused(t *testing.T) {
	l := env(t)
	if err := l.refused(t, softauth.Options{Type: "webauthn.get"}, "ceremony type"); err != nil {
		t.Fatal(err)
	}
}
