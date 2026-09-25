package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
)

// GenerateResetToken returns a high-entropy (256-bit) URL-safe random token.
// The raw value is emailed to the user and never persisted; only its hash is stored.
func GenerateResetToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("failed to generate reset token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// HashResetToken hashes a raw reset token for storage/lookup.
//
// SHA-256 (not bcrypt) is intentional: the input is a 256-bit random value,
// not a low-entropy human-chosen secret, so it is not subject to offline
// dictionary/brute-force attacks the way passwords are — a fast, deterministic
// hash is both sufficient and necessary here (bcrypt's tunable slowness exists
// to defend against guessable inputs, and would only add unneeded latency).
func HashResetToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
