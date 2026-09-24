package auth

import (
	"errors"
	"fmt"
	"strings"

	"github.com/lestrrat-go/jwx/v2/jwa"
	"github.com/lestrrat-go/jwx/v2/jwk"
)

// BuildPublicKeySet returns the JWKS published at /.well-known/jwks.json:
// the public half of the current signing key, plus, during a rotation, the
// previous key's public half.
//
// Rotation without breaking sessions: deploy with the new private key as
// JWT_PRIVATE_KEY_PEM and the old key's PUBLIC PEM as
// JWT_PREVIOUS_PUBLIC_KEY_PEM. Tokens signed by the old key keep verifying
// (they carry its kid) until they expire. After one TOKEN_TTL plus the
// JWKS_TTL cache interval, remove JWT_PREVIOUS_PUBLIC_KEY_PEM.
//
// previousPEM must be a public key. A private key is refused so a retired
// signing key is never kept loaded in the pod.
func BuildPublicKeySet(signingKey jwk.Key, previousPEM string) (jwk.Set, error) {
	set := jwk.NewSet()

	current, err := publicRS256(signingKey)
	if err != nil {
		return nil, fmt.Errorf("current signing key: %w", err)
	}
	if err := set.AddKey(current); err != nil {
		return nil, fmt.Errorf("add current public key: %w", err)
	}

	if strings.TrimSpace(previousPEM) == "" {
		return set, nil
	}

	prev, err := jwk.ParseKey([]byte(previousPEM), jwk.WithPEM(true))
	if err != nil {
		return nil, fmt.Errorf("parse JWT_PREVIOUS_PUBLIC_KEY_PEM: %w", err)
	}
	if _, isPrivate := prev.(jwk.RSAPrivateKey); isPrivate {
		return nil, errors.New("JWT_PREVIOUS_PUBLIC_KEY_PEM must be a public key, not a private key")
	}
	if _, isRSA := prev.(jwk.RSAPublicKey); !isRSA {
		return nil, fmt.Errorf("JWT_PREVIOUS_PUBLIC_KEY_PEM must be an RSA public key, got %s", prev.KeyType())
	}
	prevPub, err := publicRS256(prev)
	if err != nil {
		return nil, fmt.Errorf("previous public key: %w", err)
	}
	if prevPub.KeyID() == current.KeyID() {
		return nil, errors.New("JWT_PREVIOUS_PUBLIC_KEY_PEM is the same key as the current signing key")
	}
	if err := set.AddKey(prevPub); err != nil {
		return nil, fmt.Errorf("add previous public key: %w", err)
	}
	return set, nil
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
