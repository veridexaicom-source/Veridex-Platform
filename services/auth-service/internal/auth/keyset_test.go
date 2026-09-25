package auth

import (
	"context"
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
	set, err := BuildPublicKeySet(cur, "", "")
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
	set, err := BuildPublicKeySet(newKey, publicPEM(t, &oldRaw.PublicKey), "")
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
	after, err := BuildPublicKeySet(newKey, "", "")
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
		for _, slot := range []string{"previous", "next"} {
			prev, next := c.in, ""
			if slot == "next" {
				prev, next = "", c.in
			}
			_, err := BuildPublicKeySet(cur, prev, next)
			if err == nil || !strings.Contains(err.Error(), c.wantErr) {
				t.Errorf("%s (%s): got %v, want error containing %q", name, slot, err, c.wantErr)
			}
		}
	}
}

func TestBuildPublicKeySet_PreviousAndNextMustDiffer(t *testing.T) {
	cur := signingKey(t, newRSA(t))
	other := newRSA(t)
	p := publicPEM(t, &other.PublicKey)
	if _, err := BuildPublicKeySet(cur, p, p); err == nil || !strings.Contains(err.Error(), "same key") {
		t.Fatalf("previous == next accepted: %v", err)
	}
}

// Simulates the three-step rotation across a rolling update. At every
// step, every pod that can coexist with another must accept the tokens the
// other signs -- the property the old previous-only scheme lacked (pods
// still on the old key rejected new-key tokens mid-rollout).
func TestRotation_NoRejectionWindow(t *testing.T) {
	oldRaw, newRaw := newRSA(t), newRSA(t)
	oldKey, newKey := signingKey(t, oldRaw), signingKey(t, newRaw)
	oldPub, newPub := publicPEM(t, &oldRaw.PublicKey), publicPEM(t, &newRaw.PublicKey)

	type pod struct {
		name string
		sign jwk.Key
		set  jwk.Set
	}
	build := func(name string, sign jwk.Key, prev, next string) pod {
		set, err := BuildPublicKeySet(sign, prev, next)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		return pod{name, sign, set}
	}
	step0 := build("step0 (old only)", oldKey, "", "")
	step1 := build("step1 (pre-publish)", oldKey, "", newPub)
	step2 := build("step2 (switch)", newKey, oldPub, "")
	step3 := build("step3 (retired)", newKey, "", "")

	// Pods that coexist during each rollout: 0->1, 1->2, 2->3.
	for _, pair := range [][2]pod{{step0, step1}, {step1, step2}, {step2, step3}} {
		for _, signer := range pair {
			for _, verifier := range pair {
				if _, err := jwt.Parse(sign(t, signer.sign), jwt.WithKeySet(verifier.set)); err != nil {
					t.Errorf("%s rejects a token from %s: %v", verifier.name, signer.name, err)
				}
			}
		}
	}
	// Once retired, the old key must no longer verify.
	if _, err := jwt.Parse(sign(t, oldKey), jwt.WithKeySet(step3.set)); err == nil {
		t.Error("retired key still verifies after step 3")
	}
}

// Own tokens validate with no network at all: the failure mode being fixed
// is a fresh deploy where the self-fetch had no ready endpoint to call.
func TestStaticJWKSManager_ValidatesWithoutNetwork(t *testing.T) {
	key := signingKey(t, newRSA(t))
	set, err := BuildPublicKeySet(key, "", "")
	if err != nil {
		t.Fatal(err)
	}
	svc := NewJWTService(NewStaticJWKSManager(set), "aud", "iss")
	tok, _ := jwt.NewBuilder().Subject("u").Issuer("iss").Audience([]string{"aud"}).JwtID("j").
		IssuedAt(time.Now()).Expiration(time.Now().Add(time.Minute)).
		Claim("tenant_id", "00000000-0000-0000-0000-000000000001").Build()
	signed, err := jwt.Sign(tok, jwt.WithKey(jwa.RS256, key))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ValidateToken(context.Background(), string(signed)); err != nil {
		t.Fatalf("token rejected by a freshly started pod: %v", err)
	}
}
