package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestKMSKeyIDIsReplacement(t *testing.T) {
	for _, tc := range []struct {
		id   string
		want bool
	}{
		{"arn:aws:kms:veridex-object-key-1", true},
		{"veridex-object-key-1", true},
		// A substring match accepted every one of these.
		{"arn:aws:kms:veridex-object-key-10", false},
		{"arn:aws:kms:not-veridex-object-key-1", false},
		{"arn:aws:kms:veridex-object-key-1/extra", false},
		{"minio-default-key", false},
		{"", false},
	} {
		if got := kmsKeyIDIsReplacement(tc.id); got != tc.want {
			t.Errorf("kmsKeyIDIsReplacement(%q) = %v, want %v", tc.id, got, tc.want)
		}
	}
}

func TestClassify(t *testing.T) {
	for _, tc := range []struct {
		typ, id string
		want    objectClass
	}{
		{"", "", classPlaintext},
		{"aws:kms", "arn:aws:kms:veridex-object-key-1", classReplacement},
		{"AWS:KMS", "arn:aws:kms:veridex-object-key-1", classReplacement},
		// The disclosed key's name.
		{"aws:kms", "arn:aws:kms:minio-default-key", classOther},
		// aws:kms that names no key cannot rule out the disclosed one.
		{"aws:kms", "", classOther},
		// SSE-S3 is sealed under the KMS default key without naming it.
		{"AES256", "", classOther},
		{"UNREADABLE: SSE-C key required", "", classOther},
	} {
		if got := classify(tc.typ, tc.id); got != tc.want {
			t.Errorf("classify(%q, %q) = %v, want %v", tc.typ, tc.id, got, tc.want)
		}
	}
}

func TestGateOf(t *testing.T) {
	for id, want := range map[string]string{
		"G22-C7": "22",
		"g22-c2": "22",
		"G13-C1": "13",
		"G06-C3": "6",
		"G00-C1": "0",
		"G22":    "UNKNOWN",
		"GX-C1":  "UNKNOWN",
		"":       "UNKNOWN",
	} {
		if got := gateOf(id); got != want {
			t.Errorf("gateOf(%q) = %q, want %q", id, got, want)
		}
	}
}

func TestExitStatus(t *testing.T) {
	for _, tc := range []struct {
		res  result
		want int
	}{
		{result{Result: "PASS"}, 0},
		{result{Result: "FAIL"}, 1},
		{result{Result: "BLOCKED"}, 1},
		{result{Result: ""}, 1},
		{result{Result: "FAIL", ExitStatus: 3}, 3},
	} {
		if got := exitStatus(tc.res); got != tc.want {
			t.Errorf("exitStatus(%+v) = %d, want %d", tc.res, got, tc.want)
		}
	}
}

func TestSinglePartETag(t *testing.T) {
	for etag, want := range map[string]bool{
		"d41d8cd98f00b204e9800998ecf8427e":   true,
		"d41d8cd98f00b204e9800998ecf8427e-3": false,
		"zz1d8cd98f00b204e9800998ecf8427e":   false,
		"":                                   false,
	} {
		if got := singlePartETag(etag); got != want {
			t.Errorf("singlePartETag(%q) = %v, want %v", etag, got, want)
		}
	}
}

func TestVersionOpt(t *testing.T) {
	if versionOpt("null") != "" || versionOpt("") != "" || versionOpt("abc") != "abc" {
		t.Fatal("versionOpt must drop only the literal null")
	}
}

// The header is what the ledger audit reads, so the wiring is tested through
// the real writer, not only the helpers.
func TestWriteEvidenceHeader(t *testing.T) {
	for _, tc := range []struct {
		id, result, gate, exit string
	}{
		{"G22-C7", "PASS", "gate: 22\n", "exit_status: 0\n"},
		{"G22-C2", "FAIL", "gate: 22\n", "exit_status: 1\n"},
		{"G13-C1", "PASS", "gate: 13\n", "exit_status: 0\n"},
	} {
		path := filepath.Join(t.TempDir(), "e.txt")
		res := result{ID: tc.id, Result: tc.result}
		if err := writeEvidence(path, config{}, check{id: tc.id}, res); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		s := string(b)
		if !strings.HasPrefix(s, tc.gate) {
			t.Errorf("%s: header starts %q, want %q", tc.id, s[:min(len(s), 12)], tc.gate)
		}
		if !strings.Contains(s, tc.exit) {
			t.Errorf("%s %s: header lacks %q", tc.id, tc.result, tc.exit)
		}
	}
}
