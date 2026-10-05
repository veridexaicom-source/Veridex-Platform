package auth

import (
	"bytes"
	"encoding/hex"
	"strings"
	"testing"
)

func testSSOKey(b byte) []byte { return bytes.Repeat([]byte{b}, SSOSecretKeyLen) }

func TestSSOSecret_RoundTrip(t *testing.T) {
	key, aad := testSSOKey(1), []byte("tenant|provider")
	sealed, err := SealSSOSecret(key, "s3cr3t-value", aad)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(sealed, "s3cr3t") || strings.Contains(sealed, hex.EncodeToString([]byte("s3cr3t-value"))) {
		t.Fatal("sealed value contains the plaintext")
	}
	got, err := OpenSSOSecret(key, sealed, aad)
	if err != nil || got != "s3cr3t-value" {
		t.Fatalf("round trip: %q, %v", got, err)
	}
}

func TestSSOSecret_FreshNoncePerSeal(t *testing.T) {
	key, aad := testSSOKey(1), []byte("a")
	a, _ := SealSSOSecret(key, "same", aad)
	b, _ := SealSSOSecret(key, "same", aad)
	if a == b {
		t.Fatal("two seals of the same secret are identical: nonce reuse")
	}
}

// Every way the stored value can be wrong must fail to open, never return
// some other plaintext.
func TestSSOSecret_OpenRefusesWrongInputs(t *testing.T) {
	key, aad := testSSOKey(1), []byte("tenant-a|provider-1")
	sealed, _ := SealSSOSecret(key, "s3cr3t", aad)
	raw, _ := hex.DecodeString(sealed)
	flip := func(i int) string {
		b := append([]byte(nil), raw...)
		b[i] ^= 1
		return hex.EncodeToString(b)
	}
	cases := []struct {
		name   string
		key    []byte
		sealed string
		aad    []byte
	}{
		{"other key", testSSOKey(2), sealed, aad},
		{"other row (aad)", key, sealed, []byte("tenant-b|provider-1")},
		{"no aad", key, sealed, nil},
		{"nonce flipped", key, flip(0), aad},
		{"ciphertext flipped", key, flip(len(raw) / 2), aad},
		{"tag flipped", key, flip(len(raw) - 1), aad},
		{"truncated", key, sealed[:len(sealed)-2], aad},
		{"too short", key, "00", aad},
		{"empty", key, "", aad},
		{"not hex", key, "zz" + sealed[2:], aad},
		{"short key", key[:16], sealed, aad},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got, err := OpenSSOSecret(c.key, c.sealed, c.aad); err == nil {
				t.Fatalf("opened to %q, want an error", got)
			}
		})
	}
}

func TestParseSSOSecretKey(t *testing.T) {
	good := strings.Repeat("ab", SSOSecretKeyLen)
	if _, err := ParseSSOSecretKey(good); err != nil {
		t.Fatalf("valid key refused: %v", err)
	}
	for _, bad := range []string{"", "00", strings.Repeat("ab", 16), strings.Repeat("ab", 33), "zz" + good[2:]} {
		_, err := ParseSSOSecretKey(bad)
		if err == nil {
			t.Fatalf("key %q accepted", bad)
		}
		// The error must not echo key material back into logs.
		if len(bad) > 4 && strings.Contains(err.Error(), bad) {
			t.Fatalf("error echoes the key: %v", err)
		}
	}
}
