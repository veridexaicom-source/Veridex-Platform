package service

import (
	"context"
	"log/slog"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/redis/rueidis"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/cache"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

// RevocationSync keeps auth-redis's revocation copy whole and says when it
// cannot (unit 52 D12 and D17, gate ledger O35 and O36). Each tick:
//
//  1. Heartbeat (D12): EXISTS and SET on this pod's sentinel key, the same
//     kind of commands the revocation path uses, on the same client. This
//     covers TLS, the network path, the ACL user's key rights and the write
//     path (auth-redis refuses writes when full), which PING would not. It
//     runs whether or not any request arrives.
//  2. Rebuild or reconcile (D17): copy every unexpired cutoff and revoked
//     impersonation token from the database into Redis, keeping the later
//     value of each. If the marker was missing (a restart or flush), set it
//     afterwards, so ForwardAuth stops denying. Running the copy on every
//     tick also repairs a revocation whose Redis write failed while its
//     marker invalidation failed too, within one interval.
//  3. Delete database rows that no longer cover any token.
type RevocationSync struct {
	tokens   *store.TokenStore
	imps     *store.ImpersonationStore
	cache    *cache.RevocationCache
	client   rueidis.Client
	pod      string
	interval time.Duration
	timeout  time.Duration
	now      func() time.Time
}

var (
	heartbeatLastSuccess = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "auth_redis_heartbeat_last_success_timestamp_seconds",
		Help: "Unix time of this pod's last successful Redis heartbeat (EXISTS and SET on its sentinel key). Starts at process start, so a pod that never reaches Redis goes stale.",
	})
	heartbeatFailures = promauto.NewCounter(prometheus.CounterOpts{
		Name: "auth_redis_heartbeat_failures_total",
		Help: "Redis heartbeats that failed (either command errored or timed out).",
	})
	revocationLoaded = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "auth_revocation_loaded",
		Help: "1 if this pod last saw the revocation marker in Redis (ForwardAuth can decide), 0 if not (ForwardAuth denies).",
	})
	revocationRebuilds = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "auth_revocation_rebuilds_total",
		Help: "Copies of the database revocation record into Redis, by kind (rebuild: marker was missing; reconcile: periodic) and result.",
	}, []string{"kind", "result"})
)

func init() {
	heartbeatLastSuccess.Set(float64(time.Now().Unix()))
}

// HeartbeatKey is this pod's sentinel. It sits under the revocation prefix
// so the ACL path is the same, but it can never match a real token: JTIs are
// UUIDs, and revocation checks read exact keys.
func HeartbeatKey(pod string) string { return "revoked:jti:hb:" + pod }

func NewRevocationSync(tokens *store.TokenStore, imps *store.ImpersonationStore, client rueidis.Client, pod string) *RevocationSync {
	return &RevocationSync{
		tokens: tokens, imps: imps, client: client, cache: cache.NewRevocationCache(client),
		pod: pod, interval: 15 * time.Second, timeout: 5 * time.Second, now: time.Now,
	}
}

// Run ticks at once and then every interval until ctx ends.
func (s *RevocationSync) Run(ctx context.Context) {
	t := time.NewTicker(s.interval)
	defer t.Stop()
	for {
		s.Tick(ctx)
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// Tick runs one heartbeat and one copy. It reports whether the marker is
// set afterwards.
func (s *RevocationSync) Tick(ctx context.Context) bool {
	s.heartbeat(ctx)

	cctx, cancel := context.WithTimeout(ctx, s.timeout)
	loaded, err := s.cache.Loaded(cctx)
	cancel()
	if err != nil {
		revocationLoaded.Set(0)
		slog.Warn("revocation: cannot read the Redis marker", "error", err)
		return false
	}

	kind := "reconcile"
	if !loaded {
		kind = "rebuild"
	}
	ok := s.copyAll(ctx, kind, !loaded)
	if !loaded {
		loaded = ok
	}
	if loaded {
		revocationLoaded.Set(1)
	} else {
		revocationLoaded.Set(0)
	}

	pctx, cancel := context.WithTimeout(store.WithPlatformScope(ctx), s.timeout)
	defer cancel()
	if _, err := s.tokens.DeleteExpiredAccessCutoffs(pctx, s.now()); err != nil {
		slog.Warn("revocation: deleting expired cutoffs failed", "error", err)
	}
	return loaded
}

func (s *RevocationSync) heartbeat(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()
	key := HeartbeatKey(s.pod)
	err := s.client.Do(ctx, s.client.B().Exists().Key(key).Build()).Error()
	if err == nil {
		err = s.client.Do(ctx, s.client.B().Set().Key(key).Value("1").ExSeconds(60).Build()).Error()
	}
	if err != nil {
		heartbeatFailures.Inc()
		slog.Warn("redis heartbeat failed", "error", err)
		return
	}
	heartbeatLastSuccess.Set(float64(s.now().Unix()))
}

// copyAll copies the database record into Redis. With mark, it brackets the
// copy with the epoch check and sets the marker at the end. It reports
// whether everything was copied (and, with mark, the marker set).
func (s *RevocationSync) copyAll(ctx context.Context, kind string, mark bool) bool {
	ctx, cancel := context.WithTimeout(ctx, 4*s.timeout)
	defer cancel()
	fail := func(step string, err error) bool {
		revocationRebuilds.WithLabelValues(kind, "error").Inc()
		slog.Warn("revocation: copy from the database failed", "kind", kind, "step", step, "error", err)
		return false
	}

	var epoch string
	if mark {
		var err error
		if epoch, err = s.cache.BeginRebuild(ctx); err != nil {
			return fail("begin", err)
		}
	}

	now := s.now()
	pctx := store.WithPlatformScope(ctx)
	cutoffs, err := s.tokens.ActiveAccessCutoffs(pctx, now)
	if err != nil {
		return fail("read cutoffs", err)
	}
	jtis, err := s.imps.ActiveRevokedJTIs(pctx, now)
	if err != nil {
		return fail("read impersonation tokens", err)
	}
	for _, c := range cutoffs {
		if err := s.cache.WriteUserCutoff(ctx, c.UserID, c.CutoffAt, c.ExpiresAt.Sub(now)); err != nil {
			return fail("write cutoff", err)
		}
	}
	for _, j := range jtis {
		if err := s.cache.WriteRevokedJTI(ctx, j.JTI, j.ExpiresAt.Sub(now)); err != nil {
			return fail("write impersonation token", err)
		}
	}

	if mark {
		set, err := s.cache.FinishRebuild(ctx, epoch)
		if err != nil {
			return fail("set marker", err)
		}
		if !set {
			// Redis restarted during the copy; the next tick starts again.
			revocationRebuilds.WithLabelValues(kind, "restarted").Inc()
			return false
		}
		slog.Info("revocation: Redis rebuilt from the database", "cutoffs", len(cutoffs), "impersonation_tokens", len(jtis))
	}
	revocationRebuilds.WithLabelValues(kind, "ok").Inc()
	return true
}

// revocationCacheWriteFailures counts revocations that reached the database
// but whose Redis copy failed (unit 52 D15); each one also removes the
// marker, so ForwardAuth denies until the copy is rebuilt.
var revocationCacheWriteFailures = promauto.NewCounterVec(prometheus.CounterOpts{
	Name: "auth_revocation_cache_write_failures_total",
	Help: "Revocations recorded in the database whose Redis copy failed, by kind (user, jti).",
}, []string{"kind"})
