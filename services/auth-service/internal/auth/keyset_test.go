package auth

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"strings"
	"testing"
	"time"

	"github.com/lestrrat-go/jwx/v2/jwa"
	"github.com/lestrrat-go/jwx/v2/jwk"
	"github.com/lestrrat-go/jwx/v2/jwt"
)

func newRSA(t *testing.T) *rsa.PrivateKey {
	t.Helper()
	k, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

// signingKey mirrors how cmd/server prepares the signing key.
func signingKey(t *testing.T, k *rsa.PrivateKey) jwk.Key {
	t.Helper()
	key, err := jwk.FromRaw(k)
	if err != nil {
		t.Fatal(err)
	}
	if err := key.Set(jwk.AlgorithmKey, jwa.RS256); err != nil {
		t.Fatal(err)
	}
	if err := jwk.AssignKeyID(key); err != nil {
		t.Fatal(err)
	}
	return key
}

func publicPEM(t *testing.T, pub any) string {
	t.Helper()
	der, err := x509.MarshalPKIXPublicKey(pub)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}))
}

func sign(t *testing.T, key jwk.Key) []byte {
	t.Helper()
	tok, err := jwt.NewBuilder().Issuer("test").Expiration(time.Now().Add(time.Minute)).Build()
	if err != nil {
		t.Fatal(err)
	}
	signed, err := jwt.Sign(tok, jwt.WithKey(jwa.RS256, key))
	if err != nil {
		t.Fatal(err)
	}
	return signed
}

func TestBuildPublicKeySet_CurrentOnly(t *testing.T) {
	cur := signingKey(t, newRSA(t))
	set, err := BuildPublicKeySet(cur, "")
	if err != nil {
		t.Fatal(err)
	}
	if set.Len() != 1 {
		t.Fatalf("want 1 key, got %d", set.Len())
	}
	k, _ := set.Key(0)
	if _, isPrivate := k.(jwk.RSAPrivateKey); isPrivate {
		t.Fatal("JWKS leaks the private signing key")
	}
	if _, err := jwt.Parse(sign(t, cur), jwt.WithKeySet(set)); err != nil {
		t.Fatalf("token from current key does not verify: %v", err)
	}
}

// The rotation case this exists for: a token minted by the old key before
// the rollout still verifies afterwards, and new tokens verify too.
func TestBuildPublicKeySet_RotationKeepsOldTokensValid(t *testing.T) {
	oldRaw := newRSA(t)
	oldKey := signingKey(t, oldRaw)
	oldToken := sign(t, oldKey)

	newKey := signingKey(t, newRSA(t))
	set, err := BuildPublicKeySet(newKey, publicPEM(t, &oldRaw.PublicKey))
	if err != nil {
		t.Fatal(err)
	}
	if set.Len() != 2 {
		t.Fatalf("want 2 keys, got %d", set.Len())
	}
	if _, err := jwt.Parse(oldToken, jwt.WithKeySet(set)); err != nil {
		t.Fatalf("pre-rotation token rejected: %v", err)
	}
	if _, err := jwt.Parse(sign(t, newKey), jwt.WithKeySet(set)); err != nil {
		t.Fatalf("post-rotation token rejected: %v", err)
	}

	// After the previous key is removed, old tokens must stop verifying.
	after, err := BuildPublicKeySet(newKey, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := jwt.Parse(oldToken, jwt.WithKeySet(after)); err == nil {
		t.Fatal("old token still verifies after the previous key was removed")
	}
}

func TestBuildPublicKeySet_RejectsUnsafeInput(t *testing.T) {
	curRaw := newRSA(t)
	cur := signingKey(t, curRaw)

	privDER := x509.MarshalPKCS1PrivateKey(newRSA(t))
	privatePEM := string(pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: privDER}))

	ec, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	// Each case must fail for its own reason, so the operator is told what
	// to fix (e.g. "you pasted the private key").
	cases := map[string]struct{ in, wantErr string }{
		"private key instead of public": {privatePEM, "not a private key"},
		"same key as current":           {publicPEM(t, &curRaw.PublicKey), "same key as the current"},
		"non-RSA key":                   {publicPEM(t, &ec.PublicKey), "must be an RSA public key"},
		"garbage":                       {"-----BEGIN PUBLIC KEY-----\nnope\n-----END PUBLIC KEY-----\n", "parse"},
	}
	for name, c := range cases {
		_, err := BuildPublicKeySet(cur, c.in)
		if err == nil || !strings.Contains(err.Error(), c.wantErr) {
			t.Errorf("%s: got %v, want error containing %q", name, err, c.wantErr)
		}
	}
}
