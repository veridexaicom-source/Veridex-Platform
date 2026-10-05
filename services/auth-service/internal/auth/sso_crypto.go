package auth

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

// SSOSecretKeyLen is the AES-256 key size the SSO client-secret key must have.
const SSOSecretKeyLen = 32

// ParseSSOSecretKey decodes and length-checks a hex SSO client-secret key.
func ParseSSOSecretKey(keyHex string) ([]byte, error) {
	key, err := hex.DecodeString(keyHex)
	if err != nil {
		return nil, fmt.Errorf("decode SSO secret key: not hex")
	}
	if len(key) != SSOSecretKeyLen {
		return nil, fmt.Errorf("SSO secret key must be %d bytes (%d hex chars), got %d bytes", SSOSecretKeyLen, 2*SSOSecretKeyLen, len(key))
	}
	return key, nil
}

// SealSSOSecret encrypts an OIDC client secret with AES-256-GCM. aad binds
// the ciphertext to the row it belongs to (tenant and provider), so a value
// copied into another row fails to decrypt instead of being sent to that
// row's identity provider. Output is hex(nonce || ciphertext || tag).
func SealSSOSecret(key []byte, plaintext string, aad []byte) (string, error) {
	gcm, err := newSSOGCM(key)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", fmt.Errorf("generate nonce: %w", err)
	}
	return hex.EncodeToString(gcm.Seal(nonce, nonce, []byte(plaintext), aad)), nil
}

// OpenSSOSecret reverses SealSSOSecret. It fails if the key, the aad or the
// ciphertext differ from what was sealed.
func OpenSSOSecret(key []byte, sealed string, aad []byte) (string, error) {
	gcm, err := newSSOGCM(key)
	if err != nil {
		return "", err
	}
	raw, err := hex.DecodeString(sealed)
	if err != nil {
		return "", fmt.Errorf("decode sealed secret: not hex")
	}
	if len(raw) < gcm.NonceSize()+gcm.Overhead() {
		return "", fmt.Errorf("sealed secret too short")
	}
	nonce, ct := raw[:gcm.NonceSize()], raw[gcm.NonceSize():]
	pt, err := gcm.Open(nil, nonce, ct, aad)
	if err != nil {
		return "", fmt.Errorf("decrypt sealed secret: authentication failed")
	}
	return string(pt), nil
}

func newSSOGCM(key []byte) (cipher.AEAD, error) {
	if len(key) != SSOSecretKeyLen {
		return nil, fmt.Errorf("SSO secret key must be %d bytes, got %d", SSOSecretKeyLen, len(key))
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("init AES cipher: %w", err)
	}
	return cipher.NewGCM(block)
}
