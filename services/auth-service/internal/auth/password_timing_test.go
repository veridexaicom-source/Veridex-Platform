package auth

import (
	"strings"
	"testing"
	"time"
)

func TestVerifyPasswordConstantTime_Correctness(t *testing.T) {
	hash, err := HashPassword("Correct-Horse-9")
	if err != nil {
		t.Fatal(err)
	}
	if !VerifyPasswordConstantTime(hash, true, "Correct-Horse-9") {
		t.Fatal("correct password rejected")
	}
	if VerifyPasswordConstantTime(hash, true, "wrong") {
		t.Fatal("wrong password accepted")
	}
	// Adversarial: the dummy hash's own plaintext must never authenticate a
	// missing or password-less account.
	for _, h := range []string{"", "not-a-bcrypt-hash", hash} {
		if VerifyPasswordConstantTime(h, false, "veridex-login-timing-equalizer") {
			t.Fatalf("not-found account authenticated with dummy plaintext (hash %q)", h)
		}
	}
	if VerifyPasswordConstantTime("", true, "veridex-login-timing-equalizer") {
		t.Fatal("empty hash (SSO-only account) authenticated with dummy plaintext")
	}
}

// Every failure path must pay a full bcrypt. Before the fix, a missing
// account returned in microseconds while a wrong password took a full
// bcrypt, so timing alone enumerated accounts.
func TestVerifyPasswordConstantTime_NoTimingOracle(t *testing.T) {
	hash, err := HashPassword("Correct-Horse-9")
	if err != nil {
		t.Fatal(err)
	}
	VerifyPasswordConstantTime("", false, "warm-up") // build the dummy hash outside the timed section

	measure := func(h string, found bool) time.Duration {
		const n = 3
		start := time.Now()
		for i := 0; i < n; i++ {
			VerifyPasswordConstantTime(h, found, "guess")
		}
		return time.Since(start) / n
	}

	wrongPassword := measure(hash, true)
	cases := map[string]time.Duration{
		"no such account":            measure("", false),
		"SSO-only account (no hash)": measure("", true),
		"malformed stored hash":      measure("$2a$xx", true),
	}
	for name, d := range cases {
		// Same cost factor, so the durations should be close. Half is a loose
		// bound that tolerates CI noise but still catches the microsecond
		// early return the fix removed (>1000x faster).
		if d < wrongPassword/2 {
			t.Errorf("%s took %v, wrong-password took %v: timing reveals the case", name, d, wrongPassword)
		}
	}
}

// bcrypt uses 72 bytes and x/crypto refuses to hash more; validation must
// reject it up front instead of letting the hash step fail with a 500.
func TestValidatePasswordStrength_Length(t *testing.T) {
	base := "Aa1" // satisfies the character-class rules
	ok72 := base + strings.Repeat("x", 72-len(base))
	if err := ValidatePasswordStrength(ok72); err != nil {
		t.Fatalf("72 bytes rejected: %v", err)
	}
	if _, err := HashPassword(ok72); err != nil {
		t.Fatalf("72-byte password does not hash: %v", err)
	}
	if err := ValidatePasswordStrength(ok72 + "x"); err == nil {
		t.Fatal("73 bytes accepted")
	}
	// Multi-byte characters count as bytes, not characters.
	if err := ValidatePasswordStrength(base + strings.Repeat("é", 35)); err == nil {
		t.Fatal("73 bytes of UTF-8 accepted")
	}
}
