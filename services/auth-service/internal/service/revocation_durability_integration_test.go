//go:build integration

// Unit 52 D12 and D15-D17 (gate ledger O35, O36; plan EG16, EG22, EG23):
// revocations are recorded in the database first, survive the loss of
// auth-redis's copy, and ForwardAuth denies while the copy is incomplete.
// Run with TEST_DATABASE_URL, TEST_APP_DATABASE_URL and TEST_REDIS_ADDR set;
// the stores use the auth_app runtime role, so RLS applies as in production.
package service_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lestrrat-go/jwx/v2/jwk"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/redis/rueidis"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/auth"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/cache"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/handler"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/service"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

type revEnv struct {
	seed, app        *pgxpool.Pool
	redis            rueidis.Client
	tenantA, tenantB uuid.UUID
	userA, userB     uuid.UUID
	tokens           *service.TokenService
	sync             *service.RevocationSync
	fa               *handler.ForwardAuthHandler
	privKey          jwk.Key
	pubKeys          jwk.Set
}

// markRevocationLoaded sets the marker for tests that use ForwardAuth with a
// real Redis but do not run RevocationSync.
func markRevocationLoaded(t *testing.T, client rueidis.Client) {
	t.Helper()
	if err := client.Do(context.Background(), client.B().Set().Key(cache.RevocationMarkerKey).Value("test").Build()).Error(); err != nil {
		t.Fatalf("set revocation marker: %v", err)
	}
}

func newAppPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	cfg, err := pgxpool.ParseConfig(mustEnv("TEST_APP_DATABASE_URL", "postgres://auth_app:test@localhost:15432/authtest?sslmode=disable"))
	if err != nil {
		t.Fatalf("parse TEST_APP_DATABASE_URL: %v", err)
	}
	store.ConfigureTenantScoping(cfg)
	app, err := pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		t.Fatalf("connect as auth_app: %v", err)
	}
	t.Cleanup(app.Close)
	return app
}

func newRevEnv(t *testing.T) *revEnv {
	t.Helper()
	e := &revEnv{seed: newTestPool(t), app: newAppPool(t), redis: newTestRedis(t)}
	e.tenantA, e.userA, _ = createTestTenantAndUser(t, e.seed, "rev-a-"+uuid.NewString()+"@example.com")
	e.tenantB, e.userB, _ = createTestTenantAndUser(t, e.seed, "rev-b-"+uuid.NewString()+"@example.com")
	e.privKey, e.pubKeys = testSigningKey(t)
	e.tokens = service.NewTokenService(
		store.NewTokenStore(e.app), store.NewUserStore(e.app), store.NewRoleStore(e.app), nil, nil, nil,
		store.NewSessionStore(e.app), e.redis, e.privKey, e.pubKeys, 15*time.Minute, 720*time.Hour, "test-audience", "test-issuer")
	e.sync = service.NewRevocationSync(store.NewTokenStore(e.app), store.NewImpersonationStore(e.app), e.redis, "test-"+uuid.NewString())
	jwks := auth.NewJWKSManager("")
	jwks.SetKeySetForTesting(e.pubKeys)
	auditSvc := service.NewAuditService(store.NewAuditStore(e.seed), "test-revocation-durability-hmac")
	e.fa = handler.NewForwardAuthHandler(auth.NewJWTService(jwks, "test-audience", "test-issuer"),
		noopRBACCache{}, auditSvc, handler.NewRedisRevocationChecker(e.redis))
	t.Cleanup(func() {
		ctx := context.Background()
		e.redis.Do(ctx, e.redis.B().Del().Key("revoked:user:"+e.userA.String(), "revoked:user:"+e.userB.String()).Build())
		e.seed.Exec(ctx, `DELETE FROM access_token_cutoffs WHERE user_id = ANY($1)`, []uuid.UUID{e.userA, e.userB})
	})
	if !e.sync.Tick(context.Background()) {
		t.Fatal("first sync tick did not load the revocation copy")
	}
	return e
}

func (e *revEnv) scope(tenant uuid.UUID) context.Context {
	return store.WithTenant(context.Background(), tenant)
}

func (e *revEnv) accessToken(t *testing.T, tenant, user uuid.UUID) string {
	t.Helper()
	pair, err := e.tokens.GenerateTokenPair(e.scope(tenant), user, "test-device", "127.0.0.1")
	if err != nil {
		t.Fatalf("GenerateTokenPair: %v", err)
	}
	return pair.AccessToken
}

func (e *revEnv) forward(token string) int {
	req := httptest.NewRequest(http.MethodGet, "/v1/auth/forward", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	e.fa.Handle(rec, req)
	return rec.Code
}

// loseRedisCopy removes what a Redis restart would: the marker, the epoch
// and the revocation keys this test uses.
func (e *revEnv) loseRedisCopy(t *testing.T, extra ...string) {
	t.Helper()
	keys := append([]string{cache.RevocationMarkerKey, "revoked:epoch",
		"revoked:user:" + e.userA.String(), "revoked:user:" + e.userB.String()}, extra...)
	if err := e.redis.Do(context.Background(), e.redis.B().Del().Key(keys...).Build()).Error(); err != nil {
		t.Fatal(err)
	}
}

func expectStatus(t *testing.T, what string, got, want int) {
	t.Helper()
	if got != want {
		t.Fatalf("%s: status %d, want %d", what, got, want)
	}
}

// EG23: a user-wide cutoff survives the loss of the Redis copy.
func TestRevocationSurvivesRedisLoss(t *testing.T) {
	e := newRevEnv(t)
	tokA := e.accessToken(t, e.tenantA, e.userA)
	tokB := e.accessToken(t, e.tenantB, e.userB)
	expectStatus(t, "A before revocation", e.forward(tokA), http.StatusOK)

	if _, err := e.tokens.RevokeAllUserTokens(e.scope(e.tenantA), e.userA); err != nil {
		t.Fatalf("RevokeAllUserTokens: %v", err)
	}
	expectStatus(t, "A after revocation", e.forward(tokA), http.StatusUnauthorized)
	var rows int
	if err := e.seed.QueryRow(context.Background(), `SELECT count(*) FROM access_token_cutoffs WHERE user_id = $1 AND tenant_id = $2`, e.userA, e.tenantA).Scan(&rows); err != nil || rows != 1 {
		t.Fatalf("durable cutoff rows %d, err %v; want 1", rows, err)
	}

	e.loseRedisCopy(t)
	expectStatus(t, "A while the copy is lost", e.forward(tokA), http.StatusServiceUnavailable)
	expectStatus(t, "B while the copy is lost", e.forward(tokB), http.StatusServiceUnavailable)

	if !e.sync.Tick(context.Background()) {
		t.Fatal("rebuild did not set the marker")
	}
	expectStatus(t, "A after rebuild", e.forward(tokA), http.StatusUnauthorized)
	expectStatus(t, "B after rebuild", e.forward(tokB), http.StatusOK)

	// A login after the cutoff is not affected.
	time.Sleep(1100 * time.Millisecond)
	expectStatus(t, "A new login", e.forward(e.accessToken(t, e.tenantA, e.userA)), http.StatusOK)
}

// EG23: an ended impersonation session's token survives the loss too.
func TestRevokedImpersonationTokenSurvivesRedisLoss(t *testing.T) {
	e := newRevEnv(t)
	ctx := context.Background()
	jti := uuid.New()
	if _, err := e.seed.Exec(ctx, `INSERT INTO tenant_impersonation_sessions
		(tenant_id, actor_user_id, target_user_id, reason, started_at, expires_at, ended_at, audit_ref, token_jti)
		VALUES ($1, $2, $2, 'revocation durability test', now() - interval '1 minute', now() + interval '10 minutes', now(), $3, $4)`,
		e.tenantA, e.userA, uuid.New(), jti); err != nil {
		t.Fatalf("seed ended session: %v", err)
	}
	checker := handler.NewRedisRevocationChecker(e.redis)
	e.loseRedisCopy(t, "revoked:jti:"+jti.String())
	if loaded, _ := checker.Loaded(ctx); loaded {
		t.Fatal("marker still present after the loss")
	}
	if !e.sync.Tick(ctx) {
		t.Fatal("rebuild did not set the marker")
	}
	if revoked, err := checker.IsRevoked(ctx, jti.String()); err != nil || !revoked {
		t.Fatalf("ended session's token after rebuild: revoked=%v err=%v", revoked, err)
	}
	t.Cleanup(func() { e.redis.Do(ctx, e.redis.B().Del().Key("revoked:jti:"+jti.String()).Build()) })
}

// EG23: a copy from the database never lowers a cutoff written meanwhile,
// and a rebuild that a restart interrupts does not mark the new instance.
func TestRebuildKeepsLaterCutoffAndDetectsRestart(t *testing.T) {
	e := newRevEnv(t)
	ctx := context.Background()
	rc := cache.NewRevocationCache(e.redis)
	older := time.Now().Add(-10 * time.Minute).Truncate(time.Second)
	newer := time.Now().Truncate(time.Second)
	if err := store.NewTokenStore(e.app).RecordAccessCutoff(e.scope(e.tenantA), e.userA, older, older.Add(15*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := rc.WriteUserCutoff(ctx, e.userA, newer, time.Minute); err != nil {
		t.Fatal(err)
	}
	e.sync.Tick(ctx) // reconcile copies the older database value
	got, err := e.redis.Do(ctx, e.redis.B().Get().Key("revoked:user:"+e.userA.String()).Build()).ToString()
	if err != nil || got != strconv.FormatInt(newer.Unix(), 10) {
		t.Fatalf("cutoff after reconcile %q (err %v), want the later %d", got, err, newer.Unix())
	}

	e.loseRedisCopy(t)
	epoch, err := rc.BeginRebuild(ctx)
	if err != nil {
		t.Fatal(err)
	}
	e.redis.Do(ctx, e.redis.B().Del().Key("revoked:epoch").Build()) // a restart mid-rebuild
	if set, err := rc.FinishRebuild(ctx, epoch); err != nil || set {
		t.Fatalf("marker set after a restart mid-rebuild (set=%v err=%v)", set, err)
	}
	if loaded, _ := rc.Loaded(ctx); loaded {
		t.Fatal("marker present after an interrupted rebuild")
	}
}

// EG22: a revocation whose Redis write fails is still enforced.
func TestRevocationWhenRedisRefusesWrites(t *testing.T) {
	e := newRevEnv(t)
	ctx := context.Background()
	tokA := e.accessToken(t, e.tenantA, e.userA)

	// auth-redis is noeviction: when full it refuses writes but allows DEL.
	cfg := func(args ...string) {
		if err := e.redis.Do(ctx, e.redis.B().Arbitrary("CONFIG", "SET").Args(args...).Build()).Error(); err != nil {
			t.Fatalf("CONFIG SET %v: %v", args, err)
		}
	}
	cfg("maxmemory-policy", "noeviction")
	cfg("maxmemory", "1")
	restored := false
	restore := func() {
		if !restored {
			cfg("maxmemory", "0")
			restored = true
		}
	}
	t.Cleanup(restore)

	if _, err := e.tokens.RevokeAllUserTokens(e.scope(e.tenantA), e.userA); err != nil {
		t.Fatalf("RevokeAllUserTokens must succeed once the database has it: %v", err)
	}
	expectStatus(t, "A while Redis refuses writes", e.forward(tokA), http.StatusServiceUnavailable)
	restore()
	if !e.sync.Tick(ctx) {
		t.Fatal("rebuild after recovery did not set the marker")
	}
	expectStatus(t, "A after recovery", e.forward(tokA), http.StatusUnauthorized)
}

// EG22: Redis unreachable during the revocation; the next tick repairs it.
func TestRevocationWhenRedisUnreachable(t *testing.T) {
	e := newRevEnv(t)
	ctx := context.Background()
	tokA := e.accessToken(t, e.tenantA, e.userA)

	dead := newTestRedis(t)
	dead.Close()
	offline := service.NewTokenService(
		store.NewTokenStore(e.app), store.NewUserStore(e.app), store.NewRoleStore(e.app), nil, nil, nil,
		store.NewSessionStore(e.app), dead, e.privKey, e.pubKeys, 15*time.Minute, 720*time.Hour, "test-audience", "test-issuer")
	if _, err := offline.RevokeAllUserTokens(e.scope(e.tenantA), e.userA); err != nil {
		t.Fatalf("RevokeAllUserTokens must succeed once the database has it: %v", err)
	}
	e.sync.Tick(ctx)
	expectStatus(t, "A after the next tick", e.forward(tokA), http.StatusUnauthorized)
}

// EG22: if the database write fails, the revocation fails and says so.
func TestRevocationFailsWithoutDatabaseRecord(t *testing.T) {
	e := newRevEnv(t)
	// Unscoped: under FORCEd RLS the user is invisible, so nothing is recorded.
	_, err := e.tokens.RevokeAllUserTokens(context.Background(), e.userA)
	if !errors.Is(err, store.ErrCutoffUserNotVisible) {
		t.Fatalf("unscoped revocation: err %v, want ErrCutoffUserNotVisible", err)
	}
	if n, _ := e.redis.Do(context.Background(), e.redis.B().Exists().Key("revoked:user:"+e.userA.String()).Build()).AsInt64(); n != 0 {
		t.Fatal("Redis was written although the database was not")
	}
}

// EG23: tenant isolation on access_token_cutoffs, as the runtime role.
func TestAccessCutoffsTenantIsolation(t *testing.T) {
	e := newRevEnv(t)
	ctx := context.Background()
	ts := store.NewTokenStore(e.app)
	now := time.Now().Truncate(time.Second)

	if err := ts.RecordAccessCutoff(e.scope(e.tenantA), e.userB, now, now.Add(time.Minute)); !errors.Is(err, store.ErrCutoffUserNotVisible) {
		t.Fatalf("tenant A recording tenant B's user: %v", err)
	}
	if _, err := e.app.Exec(e.scope(e.tenantA), `INSERT INTO access_token_cutoffs VALUES ($1, $2, $3, $4)`,
		e.userB, e.tenantB, now, now.Add(time.Minute)); err == nil {
		t.Fatal("tenant A inserted a row for tenant B")
	}
	if _, err := e.seed.Exec(ctx, `INSERT INTO access_token_cutoffs VALUES ($1, $2, $3, $4)`,
		e.userB, e.tenantB, now, now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	count := func(c context.Context) int {
		var n int
		if err := e.app.QueryRow(c, `SELECT count(*) FROM access_token_cutoffs WHERE user_id = $1`, e.userB).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if n := count(e.scope(e.tenantA)); n != 0 {
		t.Fatalf("tenant A sees %d of tenant B's rows", n)
	}
	if n := count(ctx); n != 0 {
		t.Fatalf("unscoped sees %d rows", n)
	}
	if n := count(e.scope(e.tenantB)); n != 1 {
		t.Fatalf("tenant B sees %d of its own rows, want 1", n)
	}
	if n := count(store.WithPlatformScope(ctx)); n != 1 {
		t.Fatalf("platform scope sees %d rows, want 1", n)
	}
	for _, q := range []string{
		`UPDATE access_token_cutoffs SET cutoff_at = cutoff_at - interval '1 hour' WHERE user_id = $1`,
		`DELETE FROM access_token_cutoffs WHERE user_id = $1`,
	} {
		tag, err := e.app.Exec(e.scope(e.tenantA), q, e.userB)
		if err != nil || tag.RowsAffected() != 0 {
			t.Fatalf("tenant A changed tenant B's row (%q): affected %d, err %v", q, tag.RowsAffected(), err)
		}
	}
}

func metricValue(t *testing.T, name string) float64 {
	t.Helper()
	families, err := prometheus.DefaultGatherer.Gather()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range families {
		if f.GetName() != name {
			continue
		}
		var sum float64
		for _, m := range f.GetMetric() {
			switch {
			case m.GetGauge() != nil:
				sum += m.GetGauge().GetValue()
			case m.GetCounter() != nil:
				sum += m.GetCounter().GetValue()
			}
		}
		return sum
	}
	t.Fatalf("metric %s not registered", name)
	return 0
}

// EG16: the heartbeat succeeds only when its commands do.
func TestRedisHeartbeat(t *testing.T) {
	e := newRevEnv(t)
	ctx := context.Background()

	before := metricValue(t, "auth_redis_heartbeat_last_success_timestamp_seconds")
	time.Sleep(1100 * time.Millisecond)
	e.sync.Tick(ctx)
	if after := metricValue(t, "auth_redis_heartbeat_last_success_timestamp_seconds"); after <= before {
		t.Fatalf("last success did not advance while Redis is up (%v -> %v)", before, after)
	}

	failures := func() float64 { return metricValue(t, "auth_redis_heartbeat_failures_total") }

	// Stopped: a closed client.
	dead := newTestRedis(t)
	dead.Close()
	f0 := failures()
	service.NewRevocationSync(store.NewTokenStore(e.app), store.NewImpersonationStore(e.app), dead, "dead").Tick(ctx)
	if failures() <= f0 {
		t.Fatal("no failure counted with Redis unreachable")
	}

	// Full: SET refused under noeviction.
	cfg := func(args ...string) {
		if err := e.redis.Do(ctx, e.redis.B().Arbitrary("CONFIG", "SET").Args(args...).Build()).Error(); err != nil {
			t.Fatalf("CONFIG SET %v: %v", args, err)
		}
	}
	cfg("maxmemory-policy", "noeviction")
	cfg("maxmemory", "1")
	f1 := failures()
	last := metricValue(t, "auth_redis_heartbeat_last_success_timestamp_seconds")
	time.Sleep(1100 * time.Millisecond)
	e.sync.Tick(ctx)
	cfg("maxmemory", "0")
	if failures() <= f1 {
		t.Fatal("no failure counted with Redis refusing writes")
	}
	if got := metricValue(t, "auth_redis_heartbeat_last_success_timestamp_seconds"); got != last {
		t.Fatal("last success advanced while Redis refused writes")
	}

	// An ACL user that may PING but not touch revocation keys.
	pw := uuid.NewString()
	user := "hb-" + uuid.NewString()[:8]
	if err := e.redis.Do(ctx, e.redis.B().Arbitrary("ACL", "SETUSER").Args(user, "on", ">"+pw, "~other:*", "+@all").Build()).Error(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { e.redis.Do(ctx, e.redis.B().Arbitrary("ACL", "DELUSER").Args(user).Build()) })
	limited, err := rueidis.NewClient(rueidis.ClientOption{
		InitAddress: []string{mustEnv("TEST_REDIS_ADDR", "localhost:16379")}, Username: user, Password: pw, DisableCache: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(limited.Close)
	if err := limited.Do(ctx, limited.B().Ping().Build()).Error(); err != nil {
		t.Fatalf("control: the limited user cannot PING: %v", err)
	}
	f2 := failures()
	service.NewRevocationSync(store.NewTokenStore(e.app), store.NewImpersonationStore(e.app), limited, "acl").Tick(ctx)
	if failures() <= f2 {
		t.Fatal("no failure counted for a user without rights on the revocation keys")
	}
}
