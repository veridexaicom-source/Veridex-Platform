// Command ui-token-proxy runs next to the Temporal web UI, in the same pod,
// and puts a read-only Temporal token on the UI's API calls (Temporal
// client-auth plan TA-2, D11). See internal/uiproxy for the rules.
//
// Configuration (environment):
//
//	UI_PROXY_LISTEN              address to serve on (default :8080)
//	UI_PROXY_UPSTREAM            the UI server (default http://127.0.0.1:8081)
//	TEMPORAL_AUTH_TOKEN_URL      auth-service's token endpoint (required)
//	TEMPORAL_AUTH_SA_TOKEN_FILE  projected ServiceAccount token
//	                             (default /var/run/secrets/veridex-auth/token)
//
// On SIGTERM it stops accepting connections and lets running requests finish
// for up to 10s.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/veridexaicom-source/veridex-platform/services/temporal-worker/internal/config"
	"github.com/veridexaicom-source/veridex-platform/services/temporal-worker/internal/temporalauth"
	"github.com/veridexaicom-source/veridex-platform/services/temporal-worker/internal/uiproxy"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	if err := run(log, os.Getenv); err != nil {
		log.Error("ui-token-proxy stopped", "error", err)
		os.Exit(1)
	}
}

type settings struct {
	listen    string
	upstream  *url.URL
	tokenURL  string
	tokenFile string
}

func load(getenv func(string) string) (settings, error) {
	s := settings{
		listen:    or(getenv("UI_PROXY_LISTEN"), ":8080"),
		tokenURL:  getenv("TEMPORAL_AUTH_TOKEN_URL"),
		tokenFile: or(getenv("TEMPORAL_AUTH_SA_TOKEN_FILE"), config.DefaultAuthSATokenFile),
	}
	if s.tokenURL == "" {
		return s, errors.New("TEMPORAL_AUTH_TOKEN_URL is required")
	}
	if err := config.CheckAuthTokenURL(s.tokenURL); err != nil {
		return s, err
	}
	raw := or(getenv("UI_PROXY_UPSTREAM"), "http://127.0.0.1:8081")
	u, err := url.Parse(raw)
	// The upstream is the UI container in the same pod: loopback only, so
	// the token never leaves the pod except towards Temporal.
	if err != nil || u.Scheme != "http" || u.Path != "" || (u.Hostname() != "127.0.0.1" && u.Hostname() != "localhost") || u.Port() == "" {
		return s, fmt.Errorf("UI_PROXY_UPSTREAM=%q must be http://127.0.0.1:<port>", raw)
	}
	s.upstream = u
	return s, nil
}

func run(log *slog.Logger, getenv func(string) string) error {
	s, err := load(getenv)
	if err != nil {
		return err
	}
	// The provider's refresh metrics stay in a private registry: the UI pod
	// is not scraped (alerting on UI token refresh is deliverable D15).
	tokens, err := temporalauth.New(temporalauth.Config{URL: s.tokenURL, TokenFile: s.tokenFile}, prometheus.NewRegistry())
	if err != nil {
		return err
	}
	srv := &http.Server{
		Addr:              s.listen,
		Handler:           uiproxy.New(s.upstream, tokens, log),
		ReadHeaderTimeout: 10 * time.Second,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	errc := make(chan error, 1)
	go func() { errc <- srv.ListenAndServe() }()
	log.Info("ui-token-proxy started", "listen", s.listen, "upstream", s.upstream.String(), "token_url", s.tokenURL)
	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	sctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(sctx)
}

func or(v, def string) string {
	if v == "" {
		return def
	}
	return v
}
