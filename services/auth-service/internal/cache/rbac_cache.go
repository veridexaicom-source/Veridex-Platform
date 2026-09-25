package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/redis/rueidis"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/model"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/store"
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

func (c *RBACCache) GetPermissions(ctx context.Context, userID uuid.UUID) ([]model.Permission, error) {
	key := fmt.Sprintf("rbac:%s", userID.String())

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

	if err := c.SetPermissions(ctx, userID, perms); err != nil {
		return nil, err
	}

	return perms, nil
}

func (c *RBACCache) SetPermissions(ctx context.Context, userID uuid.UUID, perms []model.Permission) error {
	key := fmt.Sprintf("rbac:%s", userID.String())

	data, err := json.Marshal(perms)
	if err != nil {
		return fmt.Errorf("marshal permissions: %w", err)
	}

	return c.client.Do(ctx, c.client.B().Set().Key(key).Value(string(data)).Ex(c.ttl).Build()).Error()
}

func (c *RBACCache) Invalidate(ctx context.Context, userID uuid.UUID) error {
	key := fmt.Sprintf("rbac:%s", userID.String())

	if err := c.client.Do(ctx, c.client.B().Del().Key(key).Build()).Error(); err != nil {
		return fmt.Errorf("del rbac cache: %w", err)
	}

	return c.client.Do(ctx, c.client.B().Publish().Channel("rbac:invalidate").Message(userID.String()).Build()).Error()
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
