// Package softauth is a software WebAuthn authenticator for tests. It produces
// the registration and assertion JSON a browser would send (ES256, "none"
// attestation) so a full ceremony can run against the real service. The caller
// controls the origin, challenge, type and counter, which is what lets a test
// send the unsafe inputs a real authenticator never would.
//
// It is test support only: it holds a key in memory and signs whatever it is
// told to. Nothing outside tests imports it.
package softauth

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
)

const (
	flagUserPresent  = 0x01
	flagUserVerified = 0x04
	flagAttested     = 0x40
)

// Options overrides parts of a response. A zero value is a well-formed one.
type Options struct {
	Origin      string  // default "https://" + RPID
	Type        string  // default webauthn.create or webauthn.get
	RPID        string  // hashed into authenticatorData; default the authenticator's RPID
	Counter     *uint32 // assertion only; default is the stored counter plus one
	Flags       byte    // authenticatorData flags; 0 means user present and verified
	CrossOrigin bool
}

// Authenticator is one credential.
type Authenticator struct {
	RPID         string
	CredentialID []byte
	Counter      uint32
	key          *ecdsa.PrivateKey
}

// New creates an authenticator with a fresh P-256 key and credential ID.
func New(rpID string) (*Authenticator, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	id := make([]byte, 32)
	if _, err := rand.Read(id); err != nil {
		return nil, err
	}
	return &Authenticator{RPID: rpID, CredentialID: id, key: key}, nil
}

func b64(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

func (a *Authenticator) clientData(typ, challenge string, o Options) []byte {
	origin := o.Origin
	if origin == "" {
		origin = "https://" + a.RPID
	}
	if o.Type != "" {
		typ = o.Type
	}
	out, _ := json.Marshal(map[string]any{
		"type": typ, "challenge": challenge, "origin": origin, "crossOrigin": o.CrossOrigin,
	})
	return out
}

func (a *Authenticator) authData(o Options, counter uint32, attested bool) []byte {
	rp := o.RPID
	if rp == "" {
		rp = a.RPID
	}
	hash := sha256.Sum256([]byte(rp))
	flags := o.Flags
	if flags == 0 {
		flags = flagUserPresent | flagUserVerified
	}
	if attested {
		flags |= flagAttested
	}
	out := append([]byte{}, hash[:]...)
	out = append(out, flags)
	out = binary.BigEndian.AppendUint32(out, counter)
	if attested {
		out = append(out, make([]byte, 16)...) // AAGUID: all zero
		out = binary.BigEndian.AppendUint16(out, uint16(len(a.CredentialID)))
		out = append(out, a.CredentialID...)
		out = append(out, a.coseKey()...)
	}
	return out
}

// coseKey is the credential public key as a COSE_Key map (EC2, ES256, P-256).
func (a *Authenticator) coseKey() []byte {
	x := a.key.PublicKey.X.FillBytes(make([]byte, 32))
	y := a.key.PublicKey.Y.FillBytes(make([]byte, 32))
	out := []byte{0xa5}
	out = append(out, cborInt(1)...)
	out = append(out, cborInt(2)...) // kty EC2
	out = append(out, cborInt(3)...)
	out = append(out, cborInt(-7)...) // alg ES256
	out = append(out, cborInt(-1)...)
	out = append(out, cborInt(1)...) // crv P-256
	out = append(out, cborInt(-2)...)
	out = append(out, cborBytes(x)...)
	out = append(out, cborInt(-3)...)
	out = append(out, cborBytes(y)...)
	return out
}

// Register answers a registration challenge with a "none" attestation.
func (a *Authenticator) Register(challenge string, o Options) ([]byte, error) {
	att := []byte{0xa3}
	att = append(att, cborText("fmt")...)
	att = append(att, cborText("none")...)
	att = append(att, cborText("attStmt")...)
	att = append(att, 0xa0)
	att = append(att, cborText("authData")...)
	att = append(att, cborBytes(a.authData(o, a.Counter, true))...)
	return json.Marshal(map[string]any{
		"id": b64(a.CredentialID), "rawId": b64(a.CredentialID), "type": "public-key",
		"response": map[string]string{
			"clientDataJSON":    b64(a.clientData("webauthn.create", challenge, o)),
			"attestationObject": b64(att),
		},
	})
}

// Assert answers a login challenge. It advances the stored counter unless the
// options set one, so a test can replay or lower it.
func (a *Authenticator) Assert(challenge string, userHandle []byte, o Options) ([]byte, error) {
	counter := a.Counter + 1
	if o.Counter != nil {
		counter = *o.Counter
	} else {
		a.Counter = counter
	}
	cd := a.clientData("webauthn.get", challenge, o)
	ad := a.authData(o, counter, false)
	cdHash := sha256.Sum256(cd)
	digest := sha256.Sum256(append(append([]byte{}, ad...), cdHash[:]...))
	sig, err := ecdsa.SignASN1(rand.Reader, a.key, digest[:])
	if err != nil {
		return nil, fmt.Errorf("sign assertion: %w", err)
	}
	return json.Marshal(map[string]any{
		"id": b64(a.CredentialID), "rawId": b64(a.CredentialID), "type": "public-key",
		"response": map[string]string{
			"clientDataJSON":    b64(cd),
			"authenticatorData": b64(ad),
			"signature":         b64(sig),
			"userHandle":        b64(userHandle),
		},
	})
}

// Minimal CBOR (RFC 8949) encoding for the few shapes WebAuthn needs.

func cborHeader(major byte, n uint64) []byte {
	m := major << 5
	switch {
	case n < 24:
		return []byte{m | byte(n)}
	case n < 256:
		return []byte{m | 24, byte(n)}
	default:
		return []byte{m | 25, byte(n >> 8), byte(n)}
	}
}

func cborInt(v int64) []byte {
	if v >= 0 {
		return cborHeader(0, uint64(v))
	}
	return cborHeader(1, uint64(-1-v))
}

func cborBytes(b []byte) []byte { return append(cborHeader(2, uint64(len(b))), b...) }
func cborText(s string) []byte  { return append(cborHeader(3, uint64(len(s))), s...) }
