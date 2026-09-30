package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/auth"
)

func TestRunHashesAndVerifies(t *testing.T) {
	for _, in := range []string{"Str0ngPassword\n", "Str0ngPassword\r\n", "Str0ngPassword"} {
		var out bytes.Buffer
		if err := run(strings.NewReader(in), &out); err != nil {
			t.Fatalf("%q: %v", in, err)
		}
		hash := strings.TrimSpace(out.String())
		if !strings.HasPrefix(hash, "$2a$12$") {
			t.Fatalf("%q: hash %q is not bcrypt cost 12", in, hash)
		}
		if !auth.VerifyPassword(hash, "Str0ngPassword") {
			t.Fatalf("%q: hash does not verify the password without its line ending", in)
		}
	}
}

func TestRunRejectsWeakAndOversized(t *testing.T) {
	for _, in := range []string{"", "\n", "short1A\n", "alllowercase1\n", strings.Repeat("Aa1", 30) + "\n"} {
		var out bytes.Buffer
		if err := run(strings.NewReader(in), &out); err == nil {
			t.Errorf("%q accepted", in)
		}
		if out.Len() != 0 {
			t.Errorf("%q: wrote %q on failure", in, out.String())
		}
	}
}

// Only the first line is the password: trailing input must not be appended
// to it, and the password must never be echoed.
func TestRunUsesFirstLineOnlyAndNeverEchoes(t *testing.T) {
	var out bytes.Buffer
	if err := run(strings.NewReader("Str0ngPassword\nignored\n"), &out); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "Str0ngPassword") {
		t.Fatal("password echoed to stdout")
	}
	if !auth.VerifyPassword(strings.TrimSpace(out.String()), "Str0ngPassword") {
		t.Fatal("hash is not of the first line")
	}
}
