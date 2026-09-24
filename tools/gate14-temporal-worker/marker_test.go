package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestMarkerConfigRefusesUnsafeOrMalformedRuns(t *testing.T) {
	env := func(string) string { return "" }
	ok := []string{"-nonce", testNonce, "-tag", "A", "-ca", "/etc/g14/ca/ca.crt"}
	if _, err := parseMarkerConfig(ok, env); err != nil {
		t.Fatalf("valid args refused: %v", err)
	}
	for name, args := range map[string][]string{
		"no CA (no plaintext mode)": {"-nonce", testNonce, "-tag", "A"},
		"bad tag":                   {"-nonce", testNonce, "-tag", "C", "-ca", "x"},
		"no tag":                    {"-nonce", testNonce, "-ca", "x"},
		"bad nonce":                 {"-nonce", "now", "-tag", "A", "-ca", "x"},
		"no nonce":                  {"-tag", "A", "-ca", "x"},
		"extra args":                {"-nonce", testNonce, "-tag", "A", "-ca", "x", "extra"},
	} {
		if _, err := parseMarkerConfig(args, env); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	// The CA may come from the same variable the C5 Job uses.
	cfg, err := parseMarkerConfig([]string{"-nonce", testNonce, "-tag", "B"}, func(k string) string {
		if k == "TEMPORAL_TLS_CA_FILE" {
			return "/etc/temporal/tls/ca/ca.crt"
		}
		return ""
	})
	if err != nil || cfg.caFile != "/etc/temporal/tls/ca/ca.crt" {
		t.Errorf("CA from env: cfg=%+v err=%v", cfg, err)
	}
}

func TestMarkerErrorsUseTheHarnessProtocol(t *testing.T) {
	var out bytes.Buffer
	if code := runMarker([]string{"-nonce", testNonce, "-tag", "A"}, &out); code != 1 {
		t.Errorf("exit %d, want 1", code)
	}
	if !strings.HasPrefix(out.String(), "G14ERROR {") || strings.Contains(out.String(), "G14RESULT") {
		t.Errorf("stdout %q, want one G14ERROR line", out.String())
	}
	// A CA file that does not exist is refused before any dial.
	out.Reset()
	if code := runMarker([]string{"-nonce", testNonce, "-tag", "A", "-ca", t.TempDir() + "/missing.crt"}, &out); code != 1 || !strings.Contains(out.String(), "tls:") {
		t.Errorf("missing CA: exit %d, stdout %q", code, out.String())
	}
}

func TestMarkerID(t *testing.T) {
	if got := markerID(testNonce, "A"); got != "g14-tr-"+testNonce+"-A" {
		t.Errorf("markerID = %s", got)
	}
}
