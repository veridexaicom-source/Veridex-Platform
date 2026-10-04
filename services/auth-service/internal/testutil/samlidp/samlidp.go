// Package samlidp is an in-process SAML identity provider for tests. It builds
// and signs SAML responses so the real service-provider code can be exercised
// end to end, and it lets a test change any one field (audience, expiry,
// InResponseTo, issuer, signature) to send the unsafe input a real IdP never
// would.
//
// It is test support only. Nothing outside tests imports it.
package samlidp

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"math/big"
	"net/url"
	"time"

	"github.com/beevik/etree"
	dsig "github.com/russellhaering/goxmldsig"
)

// IdP is one identity provider with its own signing key.
type IdP struct {
	EntityID string
	CertPEM  string // what a provider config stores as x509_cert
	cert     *x509.Certificate
	key      *rsa.PrivateKey
}

// New creates an IdP with a fresh RSA key and a self-signed certificate.
func New(entityID string) (*IdP, error) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, err
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(time.Now().UnixNano()),
		Subject:      pkix.Name{CommonName: entityID},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		return nil, err
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		return nil, err
	}
	return &IdP{
		EntityID: entityID,
		CertPEM:  string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})),
		cert:     cert,
		key:      key,
	}, nil
}

// Response describes one SAML response. Fill in the fields the service
// provider checks; zero values are filled by Defaults.
type Response struct {
	Issuer       string // default the IdP entity ID
	NameID       string
	InResponseTo string
	Audience     string
	Destination  string
	Recipient    string
	IssueInstant time.Time // default now
	NotBefore    time.Time // default now minus 1 minute
	NotOnOrAfter time.Time // default now plus 5 minutes
	NoAudience   bool      // omit the AudienceRestriction entirely
	Unsigned     bool
	SignedBy     *IdP                    // sign with another IdP's key instead
	Mutate       func(xml string) string // change the XML after signing
}

func ts(t time.Time) string { return t.UTC().Format("2006-01-02T15:04:05.000Z") }

// XML returns the response document.
func (i *IdP) XML(r Response) ([]byte, error) {
	now := time.Now()
	if r.Issuer == "" {
		r.Issuer = i.EntityID
	}
	if r.IssueInstant.IsZero() {
		r.IssueInstant = now
	}
	if r.NotBefore.IsZero() {
		r.NotBefore = now.Add(-time.Minute)
	}
	if r.NotOnOrAfter.IsZero() {
		r.NotOnOrAfter = now.Add(5 * time.Minute)
	}
	audience := ""
	if !r.NoAudience {
		audience = `<saml:AudienceRestriction><saml:Audience>` + r.Audience + `</saml:Audience></saml:AudienceRestriction>`
	}
	doc := fmt.Sprintf(`<samlp:Response xmlns:samlp="urn:oasis:names:tc:SAML:2.0:protocol" xmlns:saml="urn:oasis:names:tc:SAML:2.0:assertion" ID="_resp%[1]d" Version="2.0" IssueInstant="%[2]s" Destination="%[3]s" InResponseTo="%[4]s">`+
		`<saml:Issuer>%[5]s</saml:Issuer>`+
		`<samlp:Status><samlp:StatusCode Value="urn:oasis:names:tc:SAML:2.0:status:Success"/></samlp:Status>`+
		`<saml:Assertion xmlns:saml="urn:oasis:names:tc:SAML:2.0:assertion" ID="_assert%[1]d" Version="2.0" IssueInstant="%[2]s">`+
		`<saml:Issuer>%[5]s</saml:Issuer>`+
		`<saml:Subject><saml:NameID Format="urn:oasis:names:tc:SAML:1.1:nameid-format:emailAddress">%[6]s</saml:NameID>`+
		`<saml:SubjectConfirmation Method="urn:oasis:names:tc:SAML:2.0:cm:bearer"><saml:SubjectConfirmationData InResponseTo="%[4]s" NotOnOrAfter="%[7]s" Recipient="%[8]s"/></saml:SubjectConfirmation></saml:Subject>`+
		`<saml:Conditions NotBefore="%[9]s" NotOnOrAfter="%[7]s">%[10]s</saml:Conditions>`+
		`<saml:AuthnStatement AuthnInstant="%[2]s" SessionIndex="_s%[1]d"><saml:AuthnContext><saml:AuthnContextClassRef>urn:oasis:names:tc:SAML:2.0:ac:classes:PasswordProtectedTransport</saml:AuthnContextClassRef></saml:AuthnContext></saml:AuthnStatement>`+
		`</saml:Assertion></samlp:Response>`,
		now.UnixNano(), ts(r.IssueInstant), r.Destination, r.InResponseTo, r.Issuer, r.NameID,
		ts(r.NotOnOrAfter), r.Recipient, ts(r.NotBefore), audience)

	out := doc
	if !r.Unsigned {
		signer := i
		if r.SignedBy != nil {
			signer = r.SignedBy
		}
		signed, err := signer.signAssertion(doc)
		if err != nil {
			return nil, err
		}
		out = signed
	}
	if r.Mutate != nil {
		out = r.Mutate(out)
	}
	return []byte(out), nil
}

func (i *IdP) signAssertion(doc string) (string, error) {
	d := etree.NewDocument()
	if err := d.ReadFromString(doc); err != nil {
		return "", err
	}
	assertion := d.Root().FindElement("./Assertion")
	if assertion == nil {
		return "", fmt.Errorf("no assertion to sign")
	}
	ctx := dsig.NewDefaultSigningContext(dsig.TLSCertKeyStore(tls.Certificate{
		Certificate: [][]byte{i.cert.Raw}, PrivateKey: i.key,
	}))
	ctx.Canonicalizer = dsig.MakeC14N10ExclusiveCanonicalizerWithPrefixList("")
	if err := ctx.SetSignatureMethod(dsig.RSASHA256SignatureMethod); err != nil {
		return "", err
	}
	signed, err := ctx.SignEnveloped(assertion)
	if err != nil {
		return "", fmt.Errorf("sign assertion: %w", err)
	}
	// The Signature belongs right after the Issuer.
	var sig *etree.Element
	for _, c := range signed.ChildElements() {
		if c.Tag == "Signature" {
			sig = c
		}
	}
	if sig == nil {
		return "", fmt.Errorf("signing produced no Signature element")
	}
	// goxmldsig appends the Signature without setting its parent, so RemoveChild
	// would not find it: drop it from the child list directly.
	kept := make([]etree.Token, 0, len(signed.Child))
	for _, tok := range signed.Child {
		if tok != etree.Token(sig) {
			kept = append(kept, tok)
		}
	}
	signed.Child = kept
	signed.InsertChildAt(1, sig)
	parent, at := d.Root(), assertion.Index()
	parent.RemoveChildAt(at)
	parent.InsertChildAt(at, signed)
	return d.WriteToString()
}

// Form returns the POST body a browser would send to the assertion consumer.
func (i *IdP) Form(r Response, relayState string) (url.Values, error) {
	xml, err := i.XML(r)
	if err != nil {
		return nil, err
	}
	return url.Values{
		"SAMLResponse": {base64.StdEncoding.EncodeToString(xml)},
		"RelayState":   {relayState},
	}, nil
}
