package softauth_test

import (
	"bytes"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/testutil/softauth"
)

// These tests run the real go-webauthn verifier against the software
// authenticator, with no database. They show the helper produces responses the
// library accepts, and that the library refuses each tampered input, so a
// later ceremony test that fails points at the service, not the helper.

const rpID = "example.test"

type user struct {
	id    []byte
	creds []webauthn.Credential
}

func (u *user) WebAuthnID() []byte                         { return u.id }
func (u *user) WebAuthnName() string                       { return "soft@example.test" }
func (u *user) WebAuthnDisplayName() string                { return "Soft" }
func (u *user) WebAuthnCredentials() []webauthn.Credential { return u.creds }

func newRP(t *testing.T) *webauthn.WebAuthn {
	t.Helper()
	rp, err := webauthn.New(&webauthn.Config{RPID: rpID, RPDisplayName: "Test", RPOrigins: []string{"https://" + rpID}})
	if err != nil {
		t.Fatal(err)
	}
	return rp
}

func req(body []byte) *http.Request {
	r, _ := http.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	return r
}

func register(t *testing.T, rp *webauthn.WebAuthn, u *user, a *softauth.Authenticator, o softauth.Options) (*webauthn.Credential, error) {
	t.Helper()
	creation, session, err := rp.BeginRegistration(u)
	if err != nil {
		t.Fatal(err)
	}
	body, err := a.Register(creation.Response.Challenge.String(), o)
	if err != nil {
		t.Fatal(err)
	}
	return rp.FinishRegistration(u, *session, req(body))
}

func TestRegistrationAndLoginSucceed(t *testing.T) {
	rp, u := newRP(t), &user{id: []byte("user-1")}
	a, err := softauth.New(rpID)
	if err != nil {
		t.Fatal(err)
	}
	cred, err := register(t, rp, u, a, softauth.Options{})
	if err != nil {
		t.Fatalf("registration refused: %v", err)
	}
	u.creds = []webauthn.Credential{*cred}

	assertion, session, err := rp.BeginLogin(u)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := a.Assert(assertion.Response.Challenge.String(), u.id, softauth.Options{})
	got, err := rp.FinishLogin(u, *session, req(body))
	if err != nil {
		t.Fatalf("login refused: %v", err)
	}
	if got.Authenticator.SignCount != 1 || got.Authenticator.CloneWarning {
		t.Fatalf("counter %d, clone warning %v; want 1 and false", got.Authenticator.SignCount, got.Authenticator.CloneWarning)
	}
}

func TestRegistrationRefusesTamperedInput(t *testing.T) {
	// Each case must be refused for its own reason, not for a parse error that
	// any malformed input would also cause.
	cases := map[string]struct {
		o    softauth.Options
		want string
	}{
		"wrong origin":     {softauth.Options{Origin: "https://evil.test"}, "origin"},
		"wrong type":       {softauth.Options{Type: "webauthn.get"}, "ceremony type"},
		"wrong rp id hash": {softauth.Options{RPID: "evil.test"}, "RP Hash mismatch"},
		"user not present": {softauth.Options{Flags: 0x04}, "presence"}, // verified bit only
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			a, _ := softauth.New(rpID)
			_, err := register(t, newRP(t), &user{id: []byte("u")}, a, c.o)
			if err == nil {
				t.Fatal("registration accepted tampered input")
			}
			var pe *protocol.Error
			if !errors.As(err, &pe) || !strings.Contains(strings.ToLower(pe.Details+" "+pe.DevInfo+" "+pe.Type), strings.ToLower(c.want)) {
				t.Fatalf("refused for the wrong reason: %v (want %q)", err, c.want)
			}
		})
	}
}

func TestLoginRefusesTamperedInput(t *testing.T) {
	setup := func(t *testing.T) (*webauthn.WebAuthn, *user, *softauth.Authenticator) {
		rp, u := newRP(t), &user{id: []byte("user-1")}
		a, _ := softauth.New(rpID)
		cred, err := register(t, rp, u, a, softauth.Options{})
		if err != nil {
			t.Fatal(err)
		}
		u.creds = []webauthn.Credential{*cred}
		return rp, u, a
	}
	t.Run("wrong origin", func(t *testing.T) {
		rp, u, a := setup(t)
		as, s, _ := rp.BeginLogin(u)
		body, _ := a.Assert(as.Response.Challenge.String(), u.id, softauth.Options{Origin: "https://evil.test"})
		if _, err := rp.FinishLogin(u, *s, req(body)); err == nil {
			t.Fatal("accepted wrong origin")
		}
	})
	t.Run("challenge from another ceremony", func(t *testing.T) {
		rp, u, a := setup(t)
		_, s, _ := rp.BeginLogin(u)
		other, _, _ := rp.BeginLogin(u)
		body, _ := a.Assert(other.Response.Challenge.String(), u.id, softauth.Options{})
		if _, err := rp.FinishLogin(u, *s, req(body)); err == nil {
			t.Fatal("accepted a challenge that is not this ceremony's")
		}
	})
	t.Run("signature by another key", func(t *testing.T) {
		rp, u, _ := setup(t)
		stranger, _ := softauth.New(rpID)
		stranger.CredentialID = u.creds[0].ID
		as, s, _ := rp.BeginLogin(u)
		body, _ := stranger.Assert(as.Response.Challenge.String(), u.id, softauth.Options{})
		if _, err := rp.FinishLogin(u, *s, req(body)); err == nil {
			t.Fatal("accepted a signature from a different key")
		}
	})
	t.Run("lower counter raises the clone warning", func(t *testing.T) {
		rp, u, a := setup(t)
		for i := 0; i < 2; i++ { // two good logins move the stored counter to 2
			as, s, _ := rp.BeginLogin(u)
			body, _ := a.Assert(as.Response.Challenge.String(), u.id, softauth.Options{})
			got, err := rp.FinishLogin(u, *s, req(body))
			if err != nil {
				t.Fatal(err)
			}
			u.creds = []webauthn.Credential{*got}
		}
		low := uint32(1)
		as, s, _ := rp.BeginLogin(u)
		body, _ := a.Assert(as.Response.Challenge.String(), u.id, softauth.Options{Counter: &low})
		got, err := rp.FinishLogin(u, *s, req(body))
		if err == nil && !got.Authenticator.CloneWarning {
			t.Fatal("a lower counter raised no clone warning")
		}
	})
}
