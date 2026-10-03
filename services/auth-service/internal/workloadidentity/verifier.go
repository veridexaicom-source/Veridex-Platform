// Package workloadidentity verifies a Kubernetes projected ServiceAccount
// token offline, against the cluster's published service-account JWKS
// (Temporal client-auth plan TA-2; gate ledger O23, 2026-10-03: offline
// verification, no TokenReview, no new RBAC).
//
// The workload proves who it is with its own short-lived, audience-bound
// projected token. auth-service fetches the public keys from the API server
// (/openid/v1/jwks), which the built-in system:service-account-issuer-discovery
// role lets every ServiceAccount read, using its own projected token and the
// cluster CA. Nothing here can mint, only check.
//
// Accepted limitation (threat model TM-6): offline verification cannot see a
// deleted pod, so a stolen projected token stays valid until it expires. The
// workload's projected token lifetime is kept short to bound that.
package workloadidentity

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/lestrrat-go/jwx/v2/jwa"
	"github.com/lestrrat-go/jwx/v2/jwk"
	"github.com/lestrrat-go/jwx/v2/jwt"
)

// Config names the cluster's issuer and keys and auth-service's own
// credential for reading them.
type Config struct {
	// Issuer is the cluster's service-account issuer
	// (https://kubernetes.default.svc.cluster.local on this cluster).
	Issuer string
	// Audience is the audience the workload must request for its projected
	// token. A token for any other audience (the API server's default, for
	// example) is refused, so a workload's general API token cannot be
	// replayed here.
	Audience string
	// JWKSURL is the API server's /openid/v1/jwks.
	JWKSURL string
	// TokenFile is auth-service's own projected token, presented as a bearer
	// to read the JWKS. Re-read on every fetch, so kubelet rotation applies.
	TokenFile string
	// CAFile is the cluster CA that signs the API server certificate. The only
	// trusted root: never the system roots, never InsecureSkipVerify.
	CAFile string
}

// Identity is the verified workload.
type Identity struct {
	Namespace      string
	ServiceAccount string
}

// Key is the allowlist key, "<namespace>/<serviceaccount>".
func (i Identity) Key() string { return i.Namespace + "/" + i.ServiceAccount }

// Subject is the Kubernetes username, system:serviceaccount:<ns>:<sa>.
func (i Identity) Subject() string {
	return "system:serviceaccount:" + i.Namespace + ":" + i.ServiceAccount
}

// ErrInvalidToken wraps every verification failure; callers answer 401.
var ErrInvalidToken = errors.New("invalid workload identity token")

// ErrKeysUnavailable means the cluster keys could not be loaded at all: an
// outage on this side, not a bad token. Callers answer 503.
var ErrKeysUnavailable = errors.New("workload identity keys unavailable")

// Kubernetes names: DNS-1123 labels (namespace) and subdomains (ServiceAccount).
var subjectRE = regexp.MustCompile(`^system:serviceaccount:([a-z0-9]([-a-z0-9]*[a-z0-9])?):([a-z0-9]([-a-z0-9.]*[a-z0-9])?)$`)

// refetchInterval bounds how often an unknown key ID can trigger a fetch, so
// a stream of forged tokens with random kids cannot hammer the API server.
const refetchInterval = 30 * time.Second

// Verifier checks projected ServiceAccount tokens.
type Verifier struct {
	cfg    Config
	client *http.Client
	now    func() time.Time

	mu          sync.Mutex
	set         jwk.Set
	lastAttempt time.Time
}

// New builds a Verifier. It reads the CA now (a missing or empty CA is a
// configuration error, not something to discover on the first request); the
// first key fetch happens lazily.
func New(cfg Config) (*Verifier, error) {
	for name, v := range map[string]string{"issuer": cfg.Issuer, "audience": cfg.Audience, "jwks url": cfg.JWKSURL, "token file": cfg.TokenFile, "ca file": cfg.CAFile} {
		if strings.TrimSpace(v) == "" {
			return nil, fmt.Errorf("workload identity: %s is required", name)
		}
	}
	if !strings.HasPrefix(cfg.JWKSURL, "https://") {
		return nil, fmt.Errorf("workload identity: jwks url must be https")
	}
	pem, err := os.ReadFile(cfg.CAFile)
	if err != nil {
		return nil, fmt.Errorf("workload identity: read ca: %w", err)
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(pem) {
		return nil, fmt.Errorf("workload identity: %s holds no PEM certificate", cfg.CAFile)
	}
	transport := &http.Transport{TLSClientConfig: &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12}}
	return &Verifier{
		cfg: cfg,
		client: &http.Client{
			Timeout:   10 * time.Second,
			Transport: bearerTransport{tokenFile: cfg.TokenFile, next: transport},
		},
		now: time.Now,
	}, nil
}

// bearerTransport adds auth-service's own projected token to each request,
// read fresh each time so the kubelet's rotation of the file applies.
type bearerTransport struct {
	tokenFile string
	next      http.RoundTripper
}

func (b bearerTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	tok, err := os.ReadFile(b.tokenFile)
	if err != nil {
		return nil, fmt.Errorf("read projected token: %w", err)
	}
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+strings.TrimSpace(string(tok)))
	return b.next.RoundTrip(r)
}

// Verify checks raw and returns the workload it names. A failure wraps
// ErrInvalidToken, or ErrKeysUnavailable when no keys could be loaded; the
// cause is for logs, never for the caller.
func (v *Verifier) Verify(ctx context.Context, raw string) (Identity, error) {
	set, err := v.keys(ctx, false)
	if err != nil {
		return Identity{}, fmt.Errorf("%w: %v", ErrKeysUnavailable, err)
	}
	tok, err := v.parse(raw, set)
	if err != nil && isUnknownKey(err) {
		// A rotated key: fetch once more (rate-limited) and retry.
		if set, ferr := v.keys(ctx, true); ferr == nil {
			tok, err = v.parse(raw, set)
		}
	}
	if err != nil {
		return Identity{}, fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}
	m := subjectRE.FindStringSubmatch(tok.Subject())
	if m == nil {
		return Identity{}, fmt.Errorf("%w: subject %q is not a ServiceAccount", ErrInvalidToken, tok.Subject())
	}
	return Identity{Namespace: m[1], ServiceAccount: m[3]}, nil
}

func (v *Verifier) parse(raw string, set jwk.Set) (jwt.Token, error) {
	return jwt.Parse([]byte(raw),
		jwt.WithKeySet(set),
		jwt.WithIssuer(v.cfg.Issuer),
		jwt.WithAudience(v.cfg.Audience),
		jwt.WithValidate(true),
		jwt.WithClock(jwt.ClockFunc(v.now)),
		jwt.WithAcceptableSkew(30*time.Second),
		jwt.WithRequiredClaim("exp"),
		jwt.WithRequiredClaim("sub"),
	)
}

func isUnknownKey(err error) bool {
	s := err.Error()
	return strings.Contains(s, "failed to find key") || strings.Contains(s, "key not found") || strings.Contains(s, "could not find matching key")
}

// keys returns the cached key set, fetching it when there is none, or when
// force is set. Every fetch ATTEMPT, failed or not, counts against
// refetchInterval: otherwise an unreachable API server would turn each
// request (or each forged kid) into a new fetch. The cost: if the first
// fetch fails, requests are refused for up to refetchInterval.
func (v *Verifier) keys(ctx context.Context, force bool) (jwk.Set, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	due := v.lastAttempt.IsZero() || v.now().Sub(v.lastAttempt) >= refetchInterval
	if v.set != nil && (!force || !due) {
		return v.set, nil
	}
	if !due {
		return nil, errors.New("jwks unavailable; next fetch attempt not yet due")
	}
	v.lastAttempt = v.now()
	// Detached from the caller: one caller hanging up must not spend the
	// attempt for everyone. The client timeout still bounds it.
	set, err := jwk.Fetch(context.WithoutCancel(ctx), v.cfg.JWKSURL, jwk.WithHTTPClient(v.client))
	if err != nil {
		if v.set != nil {
			return v.set, nil // keep serving the last good set
		}
		return nil, err
	}
	// Only RSA signing keys are trusted: a set that offered a symmetric key
	// would let a token be forged with the public material as an HMAC secret.
	for i := 0; i < set.Len(); i++ {
		k, _ := set.Key(i)
		if k.KeyType() != jwa.RSA {
			return nil, fmt.Errorf("jwks key %d has type %s; only RSA is accepted", i, k.KeyType())
		}
	}
	v.set = set
	return set, nil
}
