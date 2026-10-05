package samlidp_test

import (
	"encoding/base64"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/crewjam/saml"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/testutil/samlidp"
)

// These tests run the real crewjam/saml service-provider verifier, built the
// way SSOService.buildServiceProvider builds it, against the in-process IdP. No
// database. They show the helper makes responses the verifier accepts, and
// that each tampered field is refused for its own reason, so a later service
// test that fails points at the service and not at this helper.

const (
	idpEntity = "https://idp.example.test/metadata"
	spEntity  = "https://auth.example.test/v1/auth/sso/metadata"
	acsURL    = "https://auth.example.test/v1/auth/sso/11111111-1111-1111-1111-111111111111/callback"
	requestID = "id-request-1"
)

func newSP(t *testing.T, idp *samlidp.IdP) *saml.ServiceProvider {
	t.Helper()
	cert := strings.NewReplacer("-----BEGIN CERTIFICATE-----", "", "-----END CERTIFICATE-----", "", "\n", "").Replace(idp.CertPEM)
	u, _ := url.Parse(acsURL)
	return &saml.ServiceProvider{
		EntityID: spEntity,
		AcsURL:   *u,
		IDPMetadata: &saml.EntityDescriptor{
			EntityID: idp.EntityID,
			IDPSSODescriptors: []saml.IDPSSODescriptor{{
				SSODescriptor: saml.SSODescriptor{RoleDescriptor: saml.RoleDescriptor{KeyDescriptors: []saml.KeyDescriptor{{
					Use: "signing", KeyInfo: saml.KeyInfo{X509Data: saml.X509Data{X509Certificates: []saml.X509Certificate{{Data: cert}}}},
				}}}},
				SingleSignOnServices: []saml.Endpoint{{Binding: saml.HTTPRedirectBinding, Location: "https://idp.example.test/sso"}},
			}},
		},
		AuthnNameIDFormat: saml.EmailAddressNameIDFormat,
	}
}

func good() samlidp.Response {
	return samlidp.Response{NameID: "user@example.test", InResponseTo: requestID, Audience: spEntity, Destination: acsURL, Recipient: acsURL}
}

func parse(t *testing.T, sp *saml.ServiceProvider, idp *samlidp.IdP, r samlidp.Response) (*saml.Assertion, error) {
	t.Helper()
	form, err := idp.Form(r, "relay")
	if err != nil {
		t.Fatal(err)
	}
	req, _ := http.NewRequest(http.MethodPost, acsURL, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	// ParseResponse reads req.PostForm, which only exists once the form is parsed.
	// The service parses it first by reading RelayState.
	_ = req.FormValue("RelayState")
	return sp.ParseResponse(req, []string{requestID})
}

func TestValidResponseIsAccepted(t *testing.T) {
	idp, err := samlidp.New(idpEntity)
	if err != nil {
		t.Fatal(err)
	}
	a, err := parse(t, newSP(t, idp), idp, good())
	if err != nil {
		var ire *saml.InvalidResponseError
		if errors.As(err, &ire) {
			t.Fatalf("a valid response was refused: %v", ire.PrivateErr)
		}
		t.Fatal(err)
	}
	if a.Subject == nil || a.Subject.NameID == nil || a.Subject.NameID.Value != "user@example.test" {
		t.Fatalf("NameID not carried through: %+v", a.Subject)
	}
}

func TestEachUnsafeInputIsRefusedForItsOwnReason(t *testing.T) {
	other, _ := samlidp.New(idpEntity) // same entity ID, different key
	cases := []struct {
		name string
		mod  func(r *samlidp.Response)
		want string
	}{
		{"unsigned", func(r *samlidp.Response) { r.Unsigned = true }, "signature element not present"},
		{"signed by another key", func(r *samlidp.Response) { r.SignedBy = other }, "cannot validate signature"},
		{"NameID changed after signing", func(r *samlidp.Response) {
			r.Mutate = func(x string) string { return strings.Replace(x, "user@example.test", "admin@example.test", 1) }
		}, "cannot validate signature"},
		{"wrong audience", func(r *samlidp.Response) { r.Audience = "https://other.example.test/metadata" }, "AudienceRestriction"},
		{"expired", func(r *samlidp.Response) {
			past := time.Now().Add(-time.Hour)
			r.NotBefore, r.NotOnOrAfter, r.IssueInstant = past.Add(-time.Minute), past, past
		}, "expired"},
		{"InResponseTo does not match", func(r *samlidp.Response) { r.InResponseTo = "id-someone-elses" }, "InResponseTo"},
		{"wrong issuer", func(r *samlidp.Response) { r.Issuer = "https://evil.example.test/metadata" }, "Issuer"},
		{"wrong destination", func(r *samlidp.Response) { r.Destination = "https://evil.example.test/callback" }, "Destination"},
		{"wrong recipient", func(r *samlidp.Response) { r.Recipient = "https://evil.example.test/callback" }, "Recipient"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			idp, _ := samlidp.New(idpEntity)
			// "signed by another key" must differ from the configured IdP.
			other, _ = samlidp.New(idpEntity)
			r := good()
			c.mod(&r)
			_, err := parse(t, newSP(t, idp), idp, r)
			if err == nil {
				t.Fatal("an unsafe response was accepted")
			}
			var ire *saml.InvalidResponseError
			if !errors.As(err, &ire) || ire.PrivateErr == nil {
				t.Fatalf("not an InvalidResponseError with a reason: %v", err)
			}
			if !strings.Contains(ire.PrivateErr.Error(), c.want) {
				t.Fatalf("refused for the wrong reason: %v (want %q)", ire.PrivateErr, c.want)
			}
		})
	}
}

var _ = base64.StdEncoding

// The verifier treats an assertion with no AudienceRestriction as valid for any
// audience (crewjam/saml service_provider.go: the restriction check passes when
// the list is empty). That is a property of the library, recorded here so a
// change in it is noticed. The service does not rely on it: it refuses such an
// assertion itself (sso_service.go requireAudienceRestriction; proved by the
// "no audience restriction at all" case of TestSAMLACS_UnsafeResponses...).
func TestAssertionWithoutAudienceRestrictionIsAcceptedByTheVerifier(t *testing.T) {
	idp, _ := samlidp.New(idpEntity)
	r := good()
	r.NoAudience = true
	if _, err := parse(t, newSP(t, idp), idp, r); err != nil {
		t.Fatalf("the verifier now refuses an assertion with no AudienceRestriction (%v): update this test and the finding", err)
	}
}

// An attacker puts an unsigned assertion naming an admin in front of the signed
// one. The verifier must never return the unsigned identity: it either refuses
// or returns the signed assertion. Either is safe; the admin NameID is not.
func TestUnsignedAssertionInFrontOfTheSignedOneNeverWins(t *testing.T) {
	idp, _ := samlidp.New(idpEntity)
	r := good()
	r.Mutate = func(x string) string {
		i := strings.Index(x, "<saml:Assertion ")
		j := strings.Index(x, "</saml:Assertion>") + len("</saml:Assertion>")
		evil := strings.Replace(x[i:j], "user@example.test", "admin@example.test", 1)
		evil = evil[:strings.Index(evil, "<ds:Signature")] + evil[strings.Index(evil, "</ds:Signature>")+len("</ds:Signature>"):]
		return x[:i] + evil + x[i:]
	}
	a, err := parse(t, newSP(t, idp), idp, r)
	if err != nil {
		return
	}
	if a.Subject.NameID.Value != "user@example.test" {
		t.Fatalf("the unsigned assertion won: NameID %q", a.Subject.NameID.Value)
	}
}
