// Package uiproxy puts a Temporal token on the Temporal web UI's API calls
// (Temporal client-auth plan TA-2, D11; gate ledger O22 D2: a dedicated
// read-only token for the UI).
//
// The UI server (temporalio/ui 2.52.0) cannot fetch or refresh a token
// itself: with its own sign-in off, it forwards to Temporal only the
// Authorization header that arrives with the browser's request. This proxy
// sits in front of it in the same pod and sets that header from a token it
// refreshes through internal/temporalauth.
//
// Rules, in order:
//
//   - Any Authorization or Authorization-Extras header from the caller is
//     removed, so a caller can neither present a token of its own nor reach
//     the UI's ID-token path.
//   - Only /api/ calls get the token; the page, its assets and /healthz go
//     through without one. That keeps the UI's own CSRF middleware running
//     on page loads, where it sets the _csrf cookie.
//   - The UI server skips its CSRF check on any request that carries an
//     Authorization header (server/csrf/skipper.go). So for /api/ calls with
//     an unsafe method, the proxy runs the same double-submit check the UI
//     would have run (echo's CSRF middleware: X-CSRF-Token header equal to
//     the _csrf cookie) and refuses the call if it fails.
//   - If no token is available, an /api/ call is answered 503 and never
//     forwarded without one.
package uiproxy

import (
	"context"
	"crypto/subtle"
	"log/slog"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"
)

// The UI server's CSRF names: echo v4 defaults, which it does not override
// (ui-server v2.52.0 server/server.go).
const (
	csrfCookie = "_csrf"
	csrfHeader = "X-CSRF-Token"
	// authExtrasHeader is the UI server's ID-token header (server/auth).
	authExtrasHeader = "Authorization-Extras"
	// tokenWait bounds how long a request waits for a first token.
	tokenWait = 5 * time.Second
)

// HeadersProvider returns the Temporal authorization header. Satisfied by
// *temporalauth.Provider.
type HeadersProvider interface {
	GetHeaders(ctx context.Context) (map[string]string, error)
}

type tokenKey struct{}

// New returns the proxy handler for upstream, the UI server.
func New(upstream *url.URL, tokens HeadersProvider, log *slog.Logger) http.Handler {
	rp := &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(upstream)
			r.Out.Host = r.In.Host
			r.Out.Header.Del("Authorization")
			r.Out.Header.Del(authExtrasHeader)
			if v, ok := r.In.Context().Value(tokenKey{}).(string); ok {
				r.Out.Header.Set("Authorization", v)
			}
		},
		ErrorHandler: func(w http.ResponseWriter, _ *http.Request, err error) {
			log.Error("ui upstream unreachable", "error", err)
			http.Error(w, "Temporal UI unavailable", http.StatusBadGateway)
		},
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !isAPI(r.URL.Path) {
			rp.ServeHTTP(w, r)
			return
		}
		if !safeMethod(r.Method) && !csrfOK(r) {
			http.Error(w, "missing or invalid CSRF token", http.StatusForbidden)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), tokenWait)
		h, err := tokens.GetHeaders(ctx)
		cancel()
		auth := h["authorization"]
		if err != nil || auth == "" {
			// The reason never carries a token value (temporalauth).
			log.Warn("temporal token unavailable; api call refused", "path", r.URL.Path, "error", err)
			http.Error(w, "Temporal token unavailable", http.StatusServiceUnavailable)
			return
		}
		rp.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), tokenKey{}, auth)))
	})
}

// isAPI reports whether path reaches the UI server's API routes, the only
// ones that call Temporal. Matched on the cleaned path, so "/x/../api/..."
// cannot slip past.
func isAPI(p string) bool {
	return strings.HasPrefix(cleanPath(p), "/api/")
}

func cleanPath(p string) string {
	u := url.URL{Path: p}
	c := u.JoinPath().Path // resolves "." and ".." segments
	if strings.HasSuffix(p, "/") && !strings.HasSuffix(c, "/") {
		c += "/"
	}
	return c
}

// safeMethod mirrors echo's CSRF middleware, which checks every other
// method.
func safeMethod(m string) bool {
	switch m {
	case http.MethodGet, http.MethodHead, http.MethodOptions, http.MethodTrace:
		return true
	}
	return false
}

// csrfOK is echo's double-submit check: the X-CSRF-Token header equals the
// _csrf cookie the UI server set on page load.
func csrfOK(r *http.Request) bool {
	c, err := r.Cookie(csrfCookie)
	if err != nil || c.Value == "" {
		return false
	}
	h := r.Header.Get(csrfHeader)
	return h != "" && subtle.ConstantTimeCompare([]byte(h), []byte(c.Value)) == 1
}
