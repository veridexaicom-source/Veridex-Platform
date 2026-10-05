// Package temporalclient connects auth-service to Temporal as an authorized
// client (T1a plan D2): TLS to the frontend, verified against the frontend
// CA only, and a short-lived token auth-service mints for itself
// (service.MintSelfTemporalToken). It starts TenantProvisioning and
// TenantOffboarding; it never runs a worker.
package temporalclient

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"os"
	"sync"
	"time"

	"go.temporal.io/sdk/client"
)

// SelfTokenMinter issues auth-service's own Temporal token. Satisfied by
// *service.TokenService.
type SelfTokenMinter interface {
	MintSelfTemporalToken(audience string) (token string, expires time.Time, err error)
}

// earlyExpiry treats a cached token as expired this long before its real
// expiry, so a call never leaves with a token that dies in flight.
const earlyExpiry = 10 * time.Second

// Provider is a client.HeadersProvider: every Temporal call carries
// "authorization: Bearer <token>". Minting is in-process (a signature, no
// network), so the token is refreshed at half its life; if a refresh fails,
// the cached token is used until earlyExpiry before it expires, then the
// call fails rather than leaving without a token.
type Provider struct {
	minter   SelfTokenMinter
	audience string
	now      func() time.Time

	mu        sync.Mutex
	token     string
	refreshAt time.Time
	expires   time.Time
}

// NewProvider builds a Provider. The audience must be the frontend's
// (temporal-frontend); MintSelfTemporalToken refuses the service's own.
func NewProvider(m SelfTokenMinter, audience string) *Provider {
	return &Provider{minter: m, audience: audience, now: time.Now}
}

// GetHeaders implements client.HeadersProvider.
func (p *Provider) GetHeaders(context.Context) (map[string]string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	now := p.now()
	if p.token == "" || !now.Before(p.refreshAt) {
		tok, exp, err := p.minter.MintSelfTemporalToken(p.audience)
		switch {
		case err == nil && exp.After(now):
			p.token, p.expires = tok, exp
			p.refreshAt = now.Add(exp.Sub(now) / 2)
		case p.token != "" && now.Before(p.expires.Add(-earlyExpiry)):
			// Keep the cached token; the next call tries again.
		case err == nil:
			return nil, errors.New("temporal token: minted token already expired")
		default:
			return nil, fmt.Errorf("temporal token: %w", err)
		}
	}
	if !now.Before(p.expires.Add(-earlyExpiry)) {
		return nil, errors.New("temporal token: no usable token")
	}
	return map[string]string{"authorization": "Bearer " + p.token}, nil
}

// TLSConfig verifies the frontend against caFile only: never the system
// roots, never InsecureSkipVerify, and there is no plaintext mode (an empty
// caFile is an error). TLS 1.3, as the worker's client.
func TLSConfig(caFile, serverName string) (*tls.Config, error) {
	if caFile == "" {
		return nil, errors.New("no CA file: the Temporal connection always uses TLS")
	}
	pem, err := os.ReadFile(caFile)
	if err != nil {
		return nil, err
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(pem) {
		return nil, fmt.Errorf("%s holds no PEM certificate", caFile)
	}
	return &tls.Config{RootCAs: pool, ServerName: serverName, MinVersion: tls.VersionTLS13}, nil
}

// HeadersProvider is the SDK's per-call header hook (client.Options
// HeadersProvider; the SDK keeps the type internal in v1.47).
type HeadersProvider interface {
	GetHeaders(ctx context.Context) (map[string]string, error)
}

// Config is what New needs.
type Config struct {
	HostPort   string
	Namespace  string
	CAFile     string
	ServerName string // empty: the host part of HostPort
}

// Options builds the client options. Split from New so a test can check
// them without a server.
func Options(cfg Config, headers HeadersProvider) (client.Options, error) {
	if cfg.HostPort == "" || cfg.Namespace == "" {
		return client.Options{}, errors.New("temporal: host and namespace are required")
	}
	if headers == nil {
		return client.Options{}, errors.New("temporal: a token provider is required")
	}
	tlsCfg, err := TLSConfig(cfg.CAFile, cfg.ServerName)
	if err != nil {
		return client.Options{}, fmt.Errorf("temporal tls: %w", err)
	}
	return client.Options{
		HostPort:          cfg.HostPort,
		Namespace:         cfg.Namespace,
		HeadersProvider:   headers,
		ConnectionOptions: client.ConnectionOptions{TLS: tlsCfg},
	}, nil
}

// New returns a lazy client: it connects on first use, so a Temporal outage
// while auth-service boots does not leave the client disabled until the next
// restart. Errors here are configuration errors only.
func New(cfg Config, headers HeadersProvider) (client.Client, error) {
	opts, err := Options(cfg, headers)
	if err != nil {
		return nil, err
	}
	return client.NewLazyClient(opts)
}
