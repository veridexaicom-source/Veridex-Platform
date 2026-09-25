package auth

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base32"
	"encoding/hex"
	"fmt"
	"strings"
)

// EncryptTOTPSecret encrypts a raw TOTP secret with AES-256-GCM. Unlike the
// reset-token/API-key hashes, this must be reversible: verifying a 6-digit
// code requires recomputing it from the original secret, so a one-way hash
// cannot be used. keyHex must be a 64-char hex string (32 bytes).
func EncryptTOTPSecret(keyHex, secret string) (string, error) {
	block, err := newAESCipher(keyHex)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("init GCM: %w", err)
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", fmt.Errorf("generate nonce: %w", err)
	}
	ciphertext := gcm.Seal(nonce, nonce, []byte(secret), nil)
	return hex.EncodeToString(ciphertext), nil
}

// DecryptTOTPSecret reverses EncryptTOTPSecret.
func DecryptTOTPSecret(keyHex, encrypted string) (string, error) {
	block, err := newAESCipher(keyHex)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("init GCM: %w", err)
	}
	raw, err := hex.DecodeString(encrypted)
	if err != nil {
		return "", fmt.Errorf("decode ciphertext: %w", err)
	}
	nonceSize := gcm.NonceSize()
	if len(raw) < nonceSize {
		return "", fmt.Errorf("ciphertext too short")
	}
	nonce, ciphertext := raw[:nonceSize], raw[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", fmt.Errorf("decrypt: %w", err)
	}
	return string(plaintext), nil
}

func newAESCipher(keyHex string) (cipher.Block, error) {
	key, err := hex.DecodeString(keyHex)
	if err != nil {
		return nil, fmt.Errorf("decode MFA encryption key: %w", err)
	}
	if len(key) != 32 {
		return nil, fmt.Errorf("MFA encryption key must be 32 bytes (64 hex chars), got %d bytes", len(key))
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("init AES cipher: %w", err)
	}
	return block, nil
}

// GenerateRecoveryCode returns a single human-typeable recovery code in the
// form "xxxxx-xxxxx" (Crockford-style base32, no padding, uppercase),
// avoiding visually ambiguous characters.
func GenerateRecoveryCode() (string, error) {
	buf := make([]byte, 10) // 80 bits -> 16 base32 chars, we take 10
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate recovery code: %w", err)
	}
	encoded := strings.ToUpper(base32.HexEncoding.WithPadding(base32.NoPadding).EncodeToString(buf))
	if len(encoded) < 10 {
		return "", fmt.Errorf("unexpected recovery code encoding length")
	}
	encoded = encoded[:10]
	return encoded[:5] + "-" + encoded[5:], nil
}
