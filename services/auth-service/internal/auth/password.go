package auth

import (
	"errors"
	"fmt"
	"sync"
	"unicode"

	"golang.org/x/crypto/bcrypt"
)

const bcryptCost = 12

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return "", fmt.Errorf("failed to hash password: %w", err)
	}
	return string(bytes), nil
}

func VerifyPassword(hashedPassword, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	return err == nil
}

var (
	dummyHashOnce sync.Once
	dummyHash     []byte
)

// VerifyPasswordConstantTime is VerifyPassword for the login path. When the
// account does not exist, or has no usable password hash (SSO-only users),
// it still runs one full bcrypt comparison at bcryptCost against a fixed
// dummy hash and returns false. Without this, "no such user" answers in
// microseconds while "wrong password" takes a full bcrypt, so response
// timing alone reveals which emails have accounts.
func VerifyPasswordConstantTime(hashedPassword string, found bool, password string) bool {
	dummyHashOnce.Do(func() {
		h, err := bcrypt.GenerateFromPassword([]byte("veridex-login-timing-equalizer"), bcryptCost)
		if err != nil {
			panic(fmt.Sprintf("generate dummy bcrypt hash: %v", err))
		}
		dummyHash = h
	})
	if !found || !isBcryptHash(hashedPassword) {
		_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(password))
		return false
	}
	return VerifyPassword(hashedPassword, password)
}

// isBcryptHash reports whether bcrypt would actually run its key schedule on
// h. A malformed or empty hash makes CompareHashAndPassword return
// immediately, which is itself a timing signal.
func isBcryptHash(h string) bool {
	_, err := bcrypt.Cost([]byte(h))
	return err == nil
}

func ValidatePasswordStrength(password string) error {
	if len(password) < 8 {
		return errors.New("password must be at least 8 characters long")
	}
	// bcrypt only uses 72 bytes and x/crypto refuses to hash more
	// (ErrPasswordTooLong), which surfaced as a 500 at hash time.
	if len(password) > 72 {
		return errors.New("password must be at most 72 bytes long")
	}

	var hasUpper, hasLower, hasDigit bool
	for _, ch := range password {
		switch {
		case unicode.IsUpper(ch):
			hasUpper = true
		case unicode.IsLower(ch):
			hasLower = true
		case unicode.IsDigit(ch):
			hasDigit = true
		}
	}

	if !hasUpper {
		return errors.New("password must contain at least one uppercase letter")
	}
	if !hasLower {
		return errors.New("password must contain at least one lowercase letter")
	}
	if !hasDigit {
		return errors.New("password must contain at least one digit")
	}

	return nil
}
