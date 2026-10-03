package uiproxy

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

type fakeTokens struct {
	header string
	err    error
	calls  int
}

func (f *fakeTokens) GetHeaders(context.Context) (map[string]string, error) {
	f.calls++
	if f.err != nil {
		return nil, f.err
	}
	return map[string]string{"authorization": f.header}, nil
}

// upstream records what the UI server would receive.
type seen struct {
	n                  int
	auth, extras, path string
}

func setup(t *testing.T, tokens HeadersProvider) (*httptest.Server, *seen) {
	t.Helper()
	s := &seen{}
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.n++
		s.auth, s.extras, s.path = r.Header.Get("Authorization"), r.Header.Get("Authorization-Extras"), r.URL.Path
		io.WriteString(w, "ok")
	}))
	t.Cleanup(up.Close)
	u, _ := url.Parse(up.URL)
	px := httptest.NewServer(New(u, tokens, slog.New(slog.NewTextHandler(io.Discard, nil))))
	t.Cleanup(px.Close)
	return px, s
}

func do(t *testing.T, method, target string, hdr map[string]string, csrfCookieValue string) int {
	t.Helper()
	req, _ := http.NewRequest(method, target, strings.NewReader(""))
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	if csrfCookieValue != "" {
		req.AddCookie(&http.Cookie{Name: "_csrf", Value: csrfCookieValue})
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	return resp.StatusCode
}

const tok = "Bearer temporal-read-token"

func TestAPIGetCarriesTheTokenAndNothingElse(t *testing.T) {
	px, s := setup(t, &fakeTokens{header: tok})
	code := do(t, "GET", px.URL+"/api/v1/namespaces/veridex/workflows", map[string]string{
		"Authorization":        "Bearer caller-supplied-admin-token",
		"Authorization-Extras": "caller-id-token",
	}, "")
	if code != 200 || s.auth != tok || s.extras != "" {
		t.Fatalf("code %d, upstream auth %q extras %q; want 200, the proxy's token, no extras", code, s.auth, s.extras)
	}
}

func TestNonAPIPathsGetNoToken(t *testing.T) {
	ft := &fakeTokens{header: tok}
	px, s := setup(t, ft)
	for _, p := range []string{"/", "/healthz", "/namespaces/veridex/workflows", "/_app/immutable/start.js", "/apix/v1"} {
		code := do(t, "GET", px.URL+p, map[string]string{"Authorization": "Basic dXNlcjpwYXNz"}, "")
		if code != 200 || s.auth != "" {
			t.Errorf("%s: code %d, upstream auth %q; want 200 and no Authorization", p, code, s.auth)
		}
	}
	if ft.calls != 0 {
		t.Errorf("token fetched %d times for non-API paths", ft.calls)
	}
}

// The UI server skips its own CSRF check when Authorization is present, so
// an unsafe /api/ call must pass the proxy's double-submit check first.
func TestUnsafeAPICallNeedsMatchingCSRF(t *testing.T) {
	px, s := setup(t, &fakeTokens{header: tok})
	target := px.URL + "/api/v1/namespaces/veridex/workflows/wf/terminate"
	cases := []struct {
		name   string
		hdr    map[string]string
		cookie string
		want   int
	}{
		{"no header, no cookie", nil, "", 403},
		{"cookie only", nil, "abc", 403},
		{"header only", map[string]string{"X-CSRF-Token": "abc"}, "", 403},
		{"mismatch", map[string]string{"X-CSRF-Token": "abd"}, "abc", 403},
		{"match", map[string]string{"X-CSRF-Token": "abc"}, "abc", 200},
	}
	for _, c := range cases {
		before := s.n
		code := do(t, "POST", target, c.hdr, c.cookie)
		forwarded := s.n > before
		if code != c.want || forwarded != (c.want == 200) {
			t.Errorf("%s: code %d forwarded %v; want %d", c.name, code, forwarded, c.want)
		}
	}
	for _, m := range []string{"PUT", "PATCH", "DELETE"} {
		if code := do(t, m, target, nil, ""); code != 403 {
			t.Errorf("%s without CSRF: %d, want 403", m, code)
		}
	}
}

func TestNoTokenMeansNoForward(t *testing.T) {
	px, s := setup(t, &fakeTokens{err: errors.New("auth-service answered 403 workload-not-permitted")})
	code := do(t, "GET", px.URL+"/api/v1/namespaces", nil, "")
	if code != 503 || s.n != 0 {
		t.Fatalf("code %d, forwarded %d times; want 503 and nothing forwarded", code, s.n)
	}
	// An empty header counts as no token.
	px2, s2 := setup(t, &fakeTokens{header: ""})
	if code := do(t, "GET", px2.URL+"/api/v1/namespaces", nil, ""); code != 503 || s2.n != 0 {
		t.Fatalf("empty token: code %d, forwarded %d", code, s2.n)
	}
	// The page still loads and /healthz still answers without a token.
	if code := do(t, "GET", px.URL+"/healthz", nil, ""); code != 200 {
		t.Fatalf("/healthz: %d", code)
	}
}

// A path that only becomes /api/ after dot-segment cleaning is still treated
// as an API call (CSRF and token rules apply).
func TestDotSegmentsCannotDodgeTheAPIRules(t *testing.T) {
	for _, p := range []string{"/api/v1/x", "/x/../api/v1/x", "/./api/v1/x", "//api/v1/x/"} {
		if !isAPI(p) {
			t.Errorf("isAPI(%q) = false", p)
		}
	}
	for _, p := range []string{"/", "/apiv1", "/healthz", "/api", "/static/api/v1"} {
		if isAPI(p) {
			t.Errorf("isAPI(%q) = true", p)
		}
	}
}
