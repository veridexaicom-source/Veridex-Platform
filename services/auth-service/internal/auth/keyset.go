package auth

import (
	"fmt"
	"strings"

	"github.com/lestrrat-go/jwx/v2/jwa"
	"github.com/lestrrat-go/jwx/v2/jwk"
)

// BuildPublicKeySet returns the JWKS published at /.well-known/jwks.json
// and used to validate tokens: the public half of the current signing key,
// plus optional previous and next public keys for rotation.
//
// Rotation, with no window in which any replica or consumer rejects a
// valid token:
//
//  1. Pre-publish: set JWT_NEXT_PUBLIC_KEY_PEM to the new key's public PEM.
//     Every pod accepts and publishes it; signing is unchanged. Wait one
//     full rollout plus consumers' JWKS cache time.
//  2. Switch: JWT_PRIVATE_KEY_PEM = new private key, JWT_PREVIOUS_PUBLIC_
//     KEY_PEM = old public PEM, NEXT unset. Pods still on step 1 accept the
//     new tokens (they know NEXT); new pods accept old tokens (PREVIOUS).
//  3. Retire: after TOKEN_TTL, unset PREVIOUS.
//
// Extra keys must be RSA public keys, distinct from the current key and
// from each other. Private keys are refused so a retired or future signing
// key is never loaded into the pod.
func BuildPublicKeySet(signingKey jwk.Key, previousPEM, nextPEM string) (jwk.Set, error) {
	set := jwk.NewSet()

	current, err := publicRS256(signingKey)
	if err != nil {
		return nil, fmt.Errorf("current signing key: %w", err)
	}
	if err := set.AddKey(current); err != nil {
		return nil, fmt.Errorf("add current public key: %w", err)
	}
	seen := map[string]string{current.KeyID(): "the current signing key"}

	for _, extra := range []struct{ name, pem string }{
		{"JWT_PREVIOUS_PUBLIC_KEY_PEM", previousPEM},
		{"JWT_NEXT_PUBLIC_KEY_PEM", nextPEM},
	} {
		if strings.TrimSpace(extra.pem) == "" {
			continue
		}
		pub, err := parseExtraPublicKey(extra.name, extra.pem)
		if err != nil {
			return nil, err
		}
		if other, dup := seen[pub.KeyID()]; dup {
			return nil, fmt.Errorf("%s is the same key as %s", extra.name, other)
		}
		seen[pub.KeyID()] = extra.name
		if err := set.AddKey(pub); err != nil {
			return nil, fmt.Errorf("add %s: %w", extra.name, err)
		}
	}
	return set, nil
}

func parseExtraPublicKey(name, pemText string) (jwk.Key, error) {
	k, err := jwk.ParseKey([]byte(pemText), jwk.WithPEM(true))
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", name, err)
	}
	if _, isPrivate := k.(jwk.RSAPrivateKey); isPrivate {
		return nil, fmt.Errorf("%s must be a public key, not a private key", name)
	}
	if _, isRSA := k.(jwk.RSAPublicKey); !isRSA {
		return nil, fmt.Errorf("%s must be an RSA public key, got %s", name, k.KeyType())
	}
	pub, err := publicRS256(k)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return pub, nil
}

// publicRS256 derives the public key, tags it RS256 and gives it the RFC 7638
// thumbprint as kid -- the same kid AssignKeyID puts on the signing key, so a
// token's kid header selects the right entry.
func publicRS256(k jwk.Key) (jwk.Key, error) {
	pub, err := jwk.PublicKeyOf(k)
	if err != nil {
		return nil, fmt.Errorf("derive public key: %w", err)
	}
	if err := pub.Set(jwk.AlgorithmKey, jwa.RS256); err != nil {
		return nil, fmt.Errorf("set algorithm: %w", err)
	}
	if err := jwk.AssignKeyID(pub); err != nil {
		return nil, fmt.Errorf("assign key ID: %w", err)
	}
	return pub, nil
}
