package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/redis/rueidis"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

type RBACCache struct {
	client      rueidis.Client
	ttl         time.Duration
	permStore   *store.PermissionStore
	cacheHits   prometheus.Counter
	cacheMisses prometheus.Counter
}

// registerOrReuseCounter registers via prometheus.Register (not promauto,
// which panics on a duplicate) and returns the already-registered collector
// on AlreadyRegisteredError. Same fix as handler.NewRedisRevocationChecker
// and service.NewRBACService, for the same reason: production constructs
// each of these exactly once at startup, but more than one integration test
// in one process constructing an RBACCache -- this session's own Control 7
// test did, alongside a pre-existing one -- panics the whole test binary
// otherwise.
func registerOrReuseCounter(opts prometheus.CounterOpts) prometheus.Counter {
	c := prometheus.NewCounter(opts)
	if err := prometheus.Register(c); err != nil {
		if are, ok := err.(prometheus.AlreadyRegisteredError); ok {
			return are.ExistingCollector.(prometheus.Counter)
		}
		panic(err)
	}
	return c
}

func NewRBACCache(client rueidis.Client, ttl time.Duration, permStore *store.PermissionStore) *RBACCache {
	return &RBACCache{
		client:    client,
		ttl:       ttl,
		permStore: permStore,
		cacheHits: registerOrReuseCounter(prometheus.CounterOpts{
			Name: "rbac_cache_hits_total",
			Help: "Total number of RBAC cache hits",
		}),
		cacheMisses: registerOrReuseCounter(prometheus.CounterOpts{
			Name: "rbac_cache_misses_total",
			Help: "Total number of RBAC cache misses",
		}),
	}
}

// GetPermissions returns userID's effective permissions, cached under a key
// that carries the database's RBAC generation (migration 039). Every write
// to a permission table bumps the generation in the same commit, so the
// next call misses and reloads: a revoked permission stops applying at once,
// not when the entry's TTL runs out. Reading the generation costs one
// single-row query per call; if it fails the call fails, rather than falling
// back to an entry that may be stale.
func (c *RBACCache) GetPermissions(ctx context.Context, userID uuid.UUID) ([]model.Permission, error) {
	gen, err := c.permStore.RBACGeneration(ctx)
	if err != nil {
		return nil, fmt.Errorf("get rbac generation: %w", err)
	}
	// The scope is part of the key: the same user read under another
	// tenant's RLS scope yields no rows, and caching that under the bare
	// user id let one tenant's lookup be served to, or poison, another's.
	key := fmt.Sprintf("rbac:g%d:%s:%s", gen, store.ScopeKey(ctx), userID.String())

	data, err := c.client.Do(ctx, c.client.B().Get().Key(key).Build()).AsBytes()
	if err == nil {
		c.cacheHits.Inc()
		var perms []model.Permission
		if err := json.Unmarshal(data, &perms); err != nil {
			return nil, fmt.Errorf("unmarshal cached permissions: %w", err)
		}
		return perms, nil
	}

	c.cacheMisses.Inc()

	perms, err := c.permStore.GetUserPermissions(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get user permissions: %w", err)
	}

	// Stored under the generation read above. If a write committed in
	// between, perms may already reflect it, and either way later calls read
	// the newer generation and never see this entry.
	encoded, err := json.Marshal(perms)
	if err != nil {
		return nil, fmt.Errorf("marshal permissions: %w", err)
	}
	if err := c.client.Do(ctx, c.client.B().Set().Key(key).Value(string(encoded)).Ex(c.ttl).Build()).Error(); err != nil {
		return nil, err
	}

	return perms, nil
}

func (c *RBACCache) StartInvalidationListener(ctx context.Context) {
	ch := make(chan rueidis.PubSubMessage)
	sub := c.client.B().Subscribe().Channel("rbac:invalidate", "pii:invalidate").Build()

	go func() {
		err := c.client.Receive(ctx, sub, func(msg rueidis.PubSubMessage) {
			ch <- msg
		})
		if err != nil {
			return
		}
	}()

	go func() {
		for {
			select {
			case msg := <-ch:
				userID, err := uuid.Parse(msg.Message)
				if err != nil {
					continue
				}
				key := fmt.Sprintf("rbac:%s", userID.String())
				_ = c.client.Do(ctx, c.client.B().Del().Key(key).Build()).Error()
			case <-ctx.Done():
				return
			}
		}
	}()
}
