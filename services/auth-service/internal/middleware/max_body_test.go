package middleware

import (
	"bytes"
	"encoding/json"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/auth"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// decodeHandler mimics every JSON handler in this service: decode r.Body
// with no limit of its own.
var decodeHandler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	var v map[string]any
	if err := json.NewDecoder(r.Body).Decode(&v); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusOK)
})

func jsonBody(size int) string {
	return `{"k":"` + strings.Repeat("a", size) + `"}`
}

func TestMaxBody(t *testing.T) {
	h := MaxBody(1024, map[string]int64{"/bulk": 4096})(decodeHandler)

	send := func(path, body string, hideLength bool) int {
		var rdr io.Reader = strings.NewReader(body)
		if hideLength {
			// Chunked upload: no Content-Length for the early check to see.
			rdr = io.MultiReader(bytes.NewReader([]byte(body)))
		}
		req := httptest.NewRequest(http.MethodPost, path, rdr)
		if hideLength {
			req.ContentLength = -1
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}

	if c := send("/v1/token/create", jsonBody(100), false); c != http.StatusOK {
		t.Fatalf("small body: %d", c)
	}
	if c := send("/v1/token/create", jsonBody(5000), false); c != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized body with Content-Length: %d, want 413", c)
	}
	// The attack the early check cannot see: MaxBytesReader must stop it.
	if c := send("/v1/token/create", jsonBody(5000), true); c == http.StatusOK {
		t.Fatal("oversized chunked body was read in full")
	}
	if c := send("/bulk", jsonBody(3000), false); c != http.StatusOK {
		t.Fatalf("override path refused a body under its own limit: %d", c)
	}
	if c := send("/bulk", jsonBody(5000), false); c != http.StatusRequestEntityTooLarge {
		t.Fatalf("override path accepted a body over its limit: %d", c)
	}
	// Path matching is exact: a lookalike prefix gets the default limit.
	if c := send("/bulk/../v1/token/create", jsonBody(3000), false); c != http.StatusRequestEntityTooLarge {
		t.Fatalf("lookalike path inherited the larger limit: %d", c)
	}
}

func TestRateLimitSubject(t *testing.T) {
	cases := map[string]string{
		"203.0.113.7:4000":         "203.0.113.7",
		"203.0.113.7":              "203.0.113.7",
		"::ffff:203.0.113.7":       "203.0.113.7", // IPv4-mapped stays per-address
		"[2001:db8:1:2:3:4:5:6]:9": "2001:db8:1:2::/64",
		"2001:db8:1:2:ffff::1":     "2001:db8:1:2::/64",
		"2001:db8:1:3::1":          "2001:db8:1:3::/64",
	}
	for in, want := range cases {
		if got := auth.ClientSubject(in); got != want {
			t.Errorf("%s -> %s, want %s", in, got, want)
		}
	}
}
