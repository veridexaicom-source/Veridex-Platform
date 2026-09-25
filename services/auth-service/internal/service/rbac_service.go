package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/cache"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/model"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/store"
)

type RBACService struct {
	rbacCache     *cache.RBACCache
	permStore     *store.PermissionStore
	roleStore     *store.RoleStore
	checkDuration prometheus.Histogram
}

// Registers via prometheus.Register (not promauto, which panics on a
// duplicate) and reuses the existing collector on AlreadyRegisteredError --
// same fix, same reason, as handler.NewRedisRevocationChecker: production
// calls this exactly once at startup, but more than one integration test in
// one process constructing an RBACService (or a ForwardAuthHandler that
// depends on it) would otherwise panic the whole test binary with
// "duplicate metrics collector registration attempted". Fixed at the same
// time this was found true of NewRedisRevocationChecker, rather than left
// as a second latent instance of the identical bug.
func NewRBACService(rbacCache *cache.RBACCache, permStore *store.PermissionStore, roleStore *store.RoleStore) *RBACService {
	histogram := prometheus.NewHistogram(prometheus.HistogramOpts{
		Name:    "rbac_check_duration_ms",
		Help:    "Duration of RBAC permission checks in milliseconds",
		Buckets: prometheus.DefBuckets,
	})
	if err := prometheus.Register(histogram); err != nil {
		if are, ok := err.(prometheus.AlreadyRegisteredError); ok {
			histogram = are.ExistingCollector.(prometheus.Histogram)
		} else {
			panic(err)
		}
	}
	return &RBACService{
		rbacCache:     rbacCache,
		permStore:     permStore,
		roleStore:     roleStore,
		checkDuration: histogram,
	}
}

func (s *RBACService) Check(ctx context.Context, req *model.RBACCheckRequest) (*model.RBACCheckResponse, error) {
	start := time.Now()
	defer func() {
		s.checkDuration.Observe(float64(time.Since(start).Milliseconds()))
	}()

	permissions, err := s.rbacCache.GetPermissions(ctx, req.UserID)
	if err != nil {
		return nil, fmt.Errorf("get permissions: %w", err)
	}

	for _, p := range permissions {
		if p.ResourceType == req.ResourceType && p.Action == req.Action && !p.Granted {
			return &model.RBACCheckResponse{
				Allowed: false,
				Reason:  fmt.Sprintf("explicit deny for %s:%s", req.ResourceType, req.Action),
			}, nil
		}
	}

	for _, p := range permissions {
		if p.ResourceType == req.ResourceType && p.Action == req.Action && p.Granted {
			return &model.RBACCheckResponse{
				Allowed: true,
				Reason:  fmt.Sprintf("explicit allow for %s:%s", req.ResourceType, req.Action),
			}, nil
		}
	}

	return &model.RBACCheckResponse{
		Allowed: false,
		Reason:  fmt.Sprintf("no matching permission for %s:%s", req.ResourceType, req.Action),
	}, nil
}

func (s *RBACService) ListRoles(ctx context.Context, tenantID uuid.UUID) ([]model.Role, error) {
	return s.roleStore.List(ctx, tenantID)
}

func (s *RBACService) ListUserPermissions(ctx context.Context, userID uuid.UUID) ([]model.Permission, error) {
	return s.rbacCache.GetPermissions(ctx, userID)
}
