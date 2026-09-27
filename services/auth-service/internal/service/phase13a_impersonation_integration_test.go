//go:build integration

// D170/EG147 (Phase 13a): proves the break-glass impersonation token expires
// exactly at its expires_at (JWT exp claim, not just an app-level check) and
// that every action taken under it produces two audit entries (actor +
// target), against real Postgres and a real signed/verified JWT.
package service_test

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/lestrrat-go/jwx/v2/jwa"
	"github.com/lestrrat-go/jwx/v2/jwk"
	"github.com/lestrrat-go/jwx/v2/jwt"
	"github.com/redis/rueidis"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/auth"
	authmw "github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/service"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

func newTestRedisClient(t *testing.T) rueidis.Client {
	t.Helper()
	addr := os.Getenv("TEST_REDIS_ADDR")
	if addr == "" {
		addr = "localhost:16379"
	}
	client, err := rueidis.NewClient(rueidis.ClientOption{InitAddress: []string{addr}})
	if err != nil {
		t.Fatalf("connect redis: %v", err)
	}
	t.Cleanup(client.Close)
	return client
}

// testSigningKey generates a throwaway RSA key so this test can build a real
// TokenService (signs) and a real JWTService (verifies against the derived
// public JWKS) without touching the cluster's real signing key.
func testSigningKey(t *testing.T) (jwk.Key, jwk.Set) {
	t.Helper()
	raw, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate test RSA key: %v", err)
	}
	priv, err := jwk.FromRaw(raw)
	if err != nil {
		t.Fatalf("jwk.FromRaw: %v", err)
	}
	if err := priv.Set(jwk.AlgorithmKey, jwa.RS256); err != nil {
		t.Fatalf("set alg: %v", err)
	}
	if err := jwk.AssignKeyID(priv); err != nil {
		t.Fatalf("assign kid: %v", err)
	}
	pub, err := jwk.PublicKeyOf(priv)
	if err != nil {
		t.Fatalf("derive public key: %v", err)
	}
	_ = pub.Set(jwk.AlgorithmKey, jwa.RS256)
	_ = jwk.AssignKeyID(pub)
	set := jwk.NewSet()
	_ = set.AddKey(pub)
	return priv, set
}

func TestD170_EG147_ImpersonationExpiryAndDualActorAudit(t *testing.T) {
	pool := newTestPool(t)
	ctx := context.Background()

	tenantStore := store.NewTenantStore(pool)
	tenant, err := tenantStore.Create(ctx, &model.CreateTenantRequest{Name: "D170 Test", Slug: "d170-impersonation-" + uuid.NewString()})
	if err != nil {
		t.Fatalf("create tenant: %v", err)
	}

	userStore := store.NewUserStore(pool)
	actor, err := userStore.Create(ctx, &model.CreateUserRequest{TenantID: tenant.ID, Email: "d170-actor-" + uuid.NewString() + "@example.com", Password: "x", DisplayName: "Support Actor"})
	if err != nil {
		t.Fatalf("create actor: %v", err)
	}
	target, err := userStore.Create(ctx, &model.CreateUserRequest{TenantID: tenant.ID, Email: "d170-target-" + uuid.NewString() + "@example.com", Password: "x", DisplayName: "Tenant User"})
	if err != nil {
		t.Fatalf("create target: %v", err)
	}

	privKey, pubKeySet := testSigningKey(t)
	roleStore := store.NewRoleStore(pool)
	tokenSvc := service.NewTokenService(
		store.NewTokenStore(pool), userStore, roleStore, nil, nil, nil, store.NewSessionStore(pool),
		nil, privKey, pubKeySet, 15*time.Minute, 720*time.Hour, "test-audience", "test-issuer",
	)

	auditStore := store.NewAuditStore(pool)
	auditSvc := service.NewAuditService(auditStore, "test-hmac-key")

	const sessionTTL = 2 * time.Second
	impStore := store.NewImpersonationStore(pool)
	impSvc := service.NewImpersonationService(impStore, userStore, auditSvc, tokenSvc, nil, sessionTTL)

	sess, pair, err := impSvc.StartSession(ctx, actor.ID, &model.StartImpersonationRequest{
		TargetUserID: target.ID, Reason: "customer-reported bug, ticket #123",
	})
	if err != nil {
		t.Fatalf("StartSession: %v", err)
	}
	if sess.ExpiresAt.Sub(sess.StartedAt) != sessionTTL {
		t.Fatalf("session TTL = %v, want %v", sess.ExpiresAt.Sub(sess.StartedAt), sessionTTL)
	}

	jwksManager := auth.NewJWKSManager("")
	jwksManager.SetKeySetForTesting(pubKeySet)
	jwtSvc := auth.NewJWTService(jwksManager, "test-audience", "test-issuer")

	// Immediately after minting: token is valid, carries BOTH identities,
	// sub is the TARGET (so downstream authz behaves as the target).
	claims, err := jwtSvc.ValidateToken(ctx, pair.AccessToken)
	if err != nil {
		t.Fatalf("token should be valid immediately after minting: %v", err)
	}
	if claims.UserID != target.ID.String() {
		t.Fatalf("claims.UserID (sub) = %q, want target %q", claims.UserID, target.ID.String())
	}
	if claims.ActorUserID != actor.ID.String() {
		t.Fatalf("claims.ActorUserID = %q, want actor %q", claims.ActorUserID, actor.ID.String())
	}

	// Exercise the middleware chain for one "action taken during the
	// session": build a tiny authenticated route wrapping JWTValidation +
	// ImpersonationAudit, matching router.go's real wiring order.
	var loggedTenant, loggedActor, loggedTarget uuid.UUID
	auditLogger := func(tid uuid.UUID, aid, tgid uuid.UUID, method, path string) {
		if _, err := auditSvc.LogSync(ctx, model.AuditEntry{TenantID: tid, UserID: &aid, ResourceType: "impersonated_request", ResourceID: method + " " + path, Action: "impersonation.request", Metadata: map[string]interface{}{}}); err != nil {
			t.Errorf("LogSync (actor entry): %v", err)
		}
		if _, err := auditSvc.LogSync(ctx, model.AuditEntry{TenantID: tid, UserID: &tgid, ResourceType: "impersonated_request", ResourceID: method + " " + path, Action: "impersonation.request", Metadata: map[string]interface{}{}}); err != nil {
			t.Errorf("LogSync (target entry): %v", err)
		}
		loggedTenant, loggedActor, loggedTarget = tid, aid, tgid
	}
	handlerHit := false
	mux := http.NewServeMux()
	mux.Handle("/v1/user/info", authmw.JWTValidation(jwtSvc)(authmw.ImpersonationAudit(auditLogger)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handlerHit = true
		w.WriteHeader(http.StatusOK)
	}))))

	req := httptest.NewRequest(http.MethodGet, "/v1/user/info", nil)
	req.Header.Set("Authorization", "Bearer "+pair.AccessToken)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK || !handlerHit {
		t.Fatalf("action during valid session should succeed: status=%d handlerHit=%v", rec.Code, handlerHit)
	}
	if loggedActor != actor.ID || loggedTarget != target.ID || loggedTenant != tenant.ID {
		t.Fatalf("ImpersonationAudit did not fire with correct identities: tenant=%v actor=%v target=%v", loggedTenant, loggedActor, loggedTarget)
	}

	// Confirm the audit rows actually landed durably, distinct entries for
	// actor and target (EG147: "two audit entries (actor + target)").
	actorEntries, _, err := auditStore.Query(ctx, model.AuditQuery{UserID: &actor.ID, Limit: 100})
	if err != nil {
		t.Fatalf("query actor audit entries: %v", err)
	}
	targetEntries, _, err := auditStore.Query(ctx, model.AuditQuery{UserID: &target.ID, Limit: 100})
	if err != nil {
		t.Fatalf("query target audit entries: %v", err)
	}
	if len(actorEntries) == 0 || len(targetEntries) == 0 {
		t.Fatalf("expected at least one audit entry each for actor and target, got actor=%d target=%d", len(actorEntries), len(targetEntries))
	}

	// EG147's core assertion: past expires_at, the token is REJECTED (401
	// equivalent -- jwx's own exp validation), not just app-logic-gated.
	time.Sleep(sessionTTL + 500*time.Millisecond)
	if _, err := jwtSvc.ValidateToken(ctx, pair.AccessToken); err == nil {
		t.Fatal("EG147 FAILED: token should be rejected after expires_at, but validated successfully")
	}

	rec2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodGet, "/v1/user/info", nil)
	req2.Header.Set("Authorization", "Bearer "+pair.AccessToken)
	mux.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusUnauthorized {
		t.Fatalf("EG147 FAILED: expired impersonation token should be rejected with 401, got %d", rec2.Code)
	}
}

// TestD170_EarlyTermination_RevokesAccessImmediately closes the gap an
// adversarial review found: EndSession wrote a Redis revocation key that
// NOTHING on auth-service's own request path ever consulted, so a manually-
// ended impersonation session kept working until natural JWT expiry. Proves
// the fix: ImpersonationRevocationCheck, wired right after JWTValidation,
// rejects the token immediately after EndSession -- well before its natural
// expires_at.
func TestD170_EarlyTermination_RevokesAccessImmediately(t *testing.T) {
	pool := newTestPool(t)
	ctx := context.Background()
	redisClient := newTestRedisClient(t)

	tenantStore := store.NewTenantStore(pool)
	tenant, err := tenantStore.Create(ctx, &model.CreateTenantRequest{Name: "D170 EarlyEnd Test", Slug: "d170-earlyend-" + uuid.NewString()})
	if err != nil {
		t.Fatalf("create tenant: %v", err)
	}
	userStore := store.NewUserStore(pool)
	actor, err := userStore.Create(ctx, &model.CreateUserRequest{TenantID: tenant.ID, Email: "d170-ee-actor-" + uuid.NewString() + "@example.com", Password: "x", DisplayName: "Actor"})
	if err != nil {
		t.Fatalf("create actor: %v", err)
	}
	target, err := userStore.Create(ctx, &model.CreateUserRequest{TenantID: tenant.ID, Email: "d170-ee-target-" + uuid.NewString() + "@example.com", Password: "x", DisplayName: "Target"})
	if err != nil {
		t.Fatalf("create target: %v", err)
	}

	privKey, pubKeySet := testSigningKey(t)
	roleStore := store.NewRoleStore(pool)
	tokenSvc := service.NewTokenService(
		store.NewTokenStore(pool), userStore, roleStore, nil, nil, nil, store.NewSessionStore(pool),
		nil, privKey, pubKeySet, 15*time.Minute, 720*time.Hour, "test-audience", "test-issuer",
	)
	auditStore := store.NewAuditStore(pool)
	auditSvc := service.NewAuditService(auditStore, "test-hmac-key")

	const sessionTTL = 30 * time.Minute // long TTL: proves rejection is from the revocation check, not natural expiry
	impStore := store.NewImpersonationStore(pool)
	impSvc := service.NewImpersonationService(impStore, userStore, auditSvc, tokenSvc, redisClient, sessionTTL)

	sess, pair, err := impSvc.StartSession(ctx, actor.ID, &model.StartImpersonationRequest{TargetUserID: target.ID, Reason: "test early end"})
	if err != nil {
		t.Fatalf("StartSession: %v", err)
	}

	jwksManager := auth.NewJWKSManager("")
	jwksManager.SetKeySetForTesting(pubKeySet)
	jwtSvc := auth.NewJWTService(jwksManager, "test-audience", "test-issuer")

	mux := http.NewServeMux()
	mux.Handle("/v1/user/info", authmw.JWTValidation(jwtSvc)(authmw.ImpersonationRevocationCheck(redisClient)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))))

	// Before ending: request succeeds.
	req := httptest.NewRequest(http.MethodGet, "/v1/user/info", nil)
	req.Header.Set("Authorization", "Bearer "+pair.AccessToken)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("request before EndSession should succeed, got %d", rec.Code)
	}

	// Extract the JTI the same way admin_impersonation.go's End handler does.
	tok, err := jwt.Parse([]byte(pair.AccessToken), jwt.WithVerify(false), jwt.WithValidate(false))
	if err != nil {
		t.Fatalf("parse token for jti: %v", err)
	}
	jti, err := uuid.Parse(tok.JwtID())
	if err != nil {
		t.Fatalf("parse jti: %v", err)
	}

	if err := impSvc.EndSession(ctx, sess.ID, jti, actor.ID); err != nil {
		t.Fatalf("EndSession: %v", err)
	}

	// After ending: the SAME still-unexpired token must now be rejected.
	req2 := httptest.NewRequest(http.MethodGet, "/v1/user/info", nil)
	req2.Header.Set("Authorization", "Bearer "+pair.AccessToken)
	rec2 := httptest.NewRecorder()
	mux.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 immediately after EndSession (token still has %v left on its natural TTL), got %d", sessionTTL, rec2.Code)
	}
}
