// Package temporalauth gives the worker a Temporal token (Temporal
// client-auth plan TA-2, D9). It exchanges the pod's own projected
// ServiceAccount token at auth-service (POST /v1/workload/temporal-token,
// D8) for a short-lived token, and the Temporal SDK sends that token as
// "authorization: Bearer ..." on every gRPC call (client.HeadersProvider).
//
// Off unless configured (internal/config, TEMPORAL_AUTH_TOKEN_URL). Temporal
// ignores the header until its authorizer is turned on (Phase TA-3).
package temporalauth

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"go.temporal.io/api/serviceerror"
)

// Tuning. A token lives 5 minutes (auth-service); it is refreshed once half
// its life has passed, so an auth-service outage shorter than about half a
// lifetime costs nothing (threat model TM-11).
const (
	// retryAfter spaces refresh attempts after a failure, so a down
	// auth-service is not hit on every gRPC call.
	retryAfter = 5 * time.Second
	// maxLifetime caps what the worker believes about expires_in.
	maxLifetime = time.Hour
	// expirySlack treats a token as expired slightly early, for clock skew
	// and call latency.
	expirySlack = 10 * time.Second
	// maxBody bounds the response read.
	maxBody = 64 << 10
)

// Config names auth-service's endpoint and the pod's projected token.
type Config struct {
	// URL is auth-service's POST /v1/workload/temporal-token.
	URL string
	// TokenFile is the projected ServiceAccount token (audience
	// veridex-auth). Read on every exchange: the kubelet rotates it.
	TokenFile string
}

// Provider implements client.HeadersProvider.
type Provider struct {
	cfg    Config
	client *http.Client
	now    func() time.Time

	mu        sync.Mutex
	token     string
	expiry    time.Time     // when the token stops being usable (minus slack)
	refreshAt time.Time     // when to start refreshing
	nextTry   time.Time     // earliest next exchange after a failure
	lastErr   error         // why the last exchange failed (no token values)
	inflight  chan struct{} // non-nil while an exchange runs; closed when it ends

	failures prometheus.Counter
	expiresG prometheus.Gauge
}

// New builds a Provider and registers its metrics on reg.
func New(cfg Config, reg prometheus.Registerer) (*Provider, error) {
	if cfg.URL == "" || cfg.TokenFile == "" {
		return nil, errors.New("temporalauth: url and token file are required")
	}
	p := &Provider{
		cfg: cfg,
		client: &http.Client{
			Timeout: 5 * time.Second,
			// Never follow a redirect: the projected token goes to the
			// configured URL and nowhere else.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		now: time.Now,
		failures: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "temporal_worker_token_refresh_failures_total",
			Help: "Failed exchanges of the projected ServiceAccount token for a Temporal token.",
		}),
		expiresG: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "temporal_worker_token_expiry_timestamp_seconds",
			Help: "Unix time at which the worker's current Temporal token expires (0: none).",
		}),
	}
	for _, c := range []prometheus.Collector{p.failures, p.expiresG} {
		if err := reg.Register(c); err != nil {
			return nil, fmt.Errorf("temporalauth: register metric: %w", err)
		}
	}
	return p, nil
}

// GetHeaders returns the authorization header.
//
// While the current token is usable it is returned at once; a due refresh
// runs in the background, so a slow or hung auth-service never delays a
// call (threat model TM-11). With no usable token the call waits for the one
// shared exchange. If that fails, or the next attempt is not yet due (failed
// attempts are spaced by retryAfter), it returns Unavailable, which the SDK
// retries with backoff. A call never goes out without a token.
func (p *Provider) GetHeaders(ctx context.Context) (map[string]string, error) {
	p.mu.Lock()
	now := p.now()
	valid := p.token != "" && now.Before(p.expiry)
	if (!valid || !now.Before(p.refreshAt)) && p.inflight == nil && !now.Before(p.nextTry) {
		p.inflight = make(chan struct{})
		go p.exchange(p.inflight)
	}
	if valid {
		tok := p.token
		p.mu.Unlock()
		return bearerHeader(tok), nil
	}
	wait := p.inflight
	p.mu.Unlock()
	if wait == nil {
		return nil, p.unavailable()
	}
	select {
	case <-wait:
	case <-ctx.Done():
		return nil, serviceerror.NewUnavailable("temporal token unavailable: " + ctx.Err().Error())
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.token == "" || !p.now().Before(p.expiry) {
		return nil, p.unavailableLocked()
	}
	return bearerHeader(p.token), nil
}

func bearerHeader(tok string) map[string]string {
	return map[string]string{"authorization": "Bearer " + tok}
}

func (p *Provider) unavailable() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.unavailableLocked()
}

func (p *Provider) unavailableLocked() error {
	reason := "waiting to retry the exchange"
	if p.lastErr != nil {
		reason = p.lastErr.Error()
	}
	return serviceerror.NewUnavailable("temporal token unavailable: " + reason)
}

// exchange runs one exchange without holding the lock, records the result
// and signals done.
func (p *Provider) exchange(done chan struct{}) {
	tok, life, err := p.fetch()
	p.mu.Lock()
	defer p.mu.Unlock()
	now := p.now()
	if err != nil {
		p.failures.Inc()
		p.lastErr = err
		p.nextTry = now.Add(retryAfter)
	} else {
		p.token, p.lastErr, p.nextTry = tok, nil, time.Time{}
		p.expiry = now.Add(life - expirySlack)
		p.refreshAt = now.Add(life / 2)
		p.expiresG.Set(float64(now.Add(life).Unix()))
	}
	p.inflight = nil
	close(done)
}

// settle waits for a running exchange to finish (tests).
func (p *Provider) settle() {
	p.mu.Lock()
	wait := p.inflight
	p.mu.Unlock()
	if wait != nil {
		<-wait
	}
}

type tokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
}

// fetch exchanges the projected token for a Temporal token and its
// lifetime. Errors never carry a token value. Detached from every caller's
// context; the client timeout bounds it.
func (p *Provider) fetch() (string, time.Duration, error) {
	sa, err := os.ReadFile(p.cfg.TokenFile)
	if err != nil {
		return "", 0, fmt.Errorf("read projected token: %w", err)
	}
	satok := strings.TrimSpace(string(sa))
	if satok == "" {
		return "", 0, errors.New("projected token file is empty")
	}
	req, err := http.NewRequest(http.MethodPost, p.cfg.URL, http.NoBody)
	if err != nil {
		return "", 0, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+satok)
	resp, err := p.client.Do(req)
	if err != nil {
		return "", 0, fmt.Errorf("auth-service unreachable: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody))
	if err != nil {
		return "", 0, fmt.Errorf("read response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		var problem struct {
			Title string `json:"title"`
		}
		_ = json.Unmarshal(body, &problem)
		return "", 0, fmt.Errorf("auth-service answered %d %s", resp.StatusCode, problem.Title)
	}
	var tr tokenResponse
	dec := json.NewDecoder(bytes.NewReader(body))
	if err := dec.Decode(&tr); err != nil {
		return "", 0, fmt.Errorf("decode response: %w", err)
	}
	if tr.AccessToken == "" || strings.ContainsAny(tr.AccessToken, " \t\r\n") || !strings.EqualFold(tr.TokenType, "Bearer") {
		return "", 0, errors.New("auth-service returned no usable bearer token")
	}
	life := time.Duration(tr.ExpiresIn) * time.Second
	if life <= 2*expirySlack {
		return "", 0, fmt.Errorf("auth-service returned expires_in %d, too short to use", tr.ExpiresIn)
	}
	if life > maxLifetime {
		life = maxLifetime
	}
	return tr.AccessToken, life, nil
}
