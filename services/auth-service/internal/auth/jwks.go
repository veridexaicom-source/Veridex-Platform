package auth

import (
	"context"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/hashicorp/golang-lru/v2"
	"github.com/lestrrat-go/jwx/v2/jwk"
	"github.com/sony/gobreaker"
	"golang.org/x/time/rate"
)

type JWKSManager struct {
	validCache      *lru.Cache[string, bool]
	invalidKidCache *lru.Cache[string, bool]
	rateLimiter     *rate.Limiter
	cb              *gobreaker.CircuitBreaker
	keySet          jwk.Set
	jwksURL         string
	httpClient      *http.Client
	mu              sync.RWMutex
}

func NewJWKSManager(jwksURL string) *JWKSManager {
	validCache, _ := lru.New[string, bool](100)
	invalidKidCache, _ := lru.New[string, bool](1000)

	return &JWKSManager{
		validCache:      validCache,
		invalidKidCache: invalidKidCache,
		rateLimiter:     rate.NewLimiter(5, 10),
		cb: gobreaker.NewCircuitBreaker(gobreaker.Settings{
			Name:        "jwks-refresh",
			MaxRequests: 3,
			Interval:    60 * time.Second,
			Timeout:     30 * time.Second,
		}),
		jwksURL:    jwksURL,
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}
}

// NewStaticJWKSManager serves a fixed key set: the service's own public
// keys, built at startup from its configuration. auth-service must validate
// its own tokens this way, not by fetching its JWKS over HTTP from itself:
// on a fresh deploy or full-cluster recovery no pod is ready yet, so every
// pod's first self-fetch failed and all tokens were rejected until the next
// refresh (JWKS_TTL, 10m); during a rollout a pod could also fetch an older
// pod's set and reject its own newly signed tokens.
func NewStaticJWKSManager(set jwk.Set) *JWKSManager {
	m := NewJWKSManager("")
	m.keySet = set
	return m
}

func (m *JWKSManager) KeySet() jwk.Set {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.keySet
}

// SetKeySetForTesting installs a key set directly, bypassing the HTTP fetch
// Refresh normally performs. Test-only hook (mirrors
// TenantStateService.SetClockForTesting's precedent); production code must
// never call this.
func (m *JWKSManager) SetKeySetForTesting(set jwk.Set) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.keySet = set
}

func (m *JWKSManager) Refresh(ctx context.Context) error {
	if !m.rateLimiter.Allow() {
		return nil
	}

	_, err := m.cb.Execute(func() (interface{}, error) {
		set, err := jwk.Fetch(ctx, m.jwksURL)
		if err != nil {
			return nil, err
		}

		m.mu.Lock()
		m.keySet = set
		m.mu.Unlock()

		return nil, nil
	})
	return err
}

func (m *JWKSManager) StartRefreshLoop(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	if err := m.Refresh(ctx); err != nil {
		slog.Warn("initial JWKS refresh failed", "error", err)
	}

	for {
		select {
		case <-ticker.C:
			if err := m.Refresh(ctx); err != nil {
				slog.Warn("JWKS refresh failed", "error", err)
			}
		case <-ctx.Done():
			slog.Info("JWKS refresh loop stopped")
			return
		}
	}
}
