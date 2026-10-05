// Temporal client-auth plan TA-2 (D8): unit tests for Temporal token minting.
package service_test

import (
	"testing"
	"time"

	"github.com/lestrrat-go/jwx/v2/jwt"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/service"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/workloadidentity"
)

const temporalAudience = "temporal-frontend"

var heartbeatWorker = workloadidentity.Identity{Namespace: "veridex-workers", ServiceAccount: "temporal-worker"}

func TestTemporalTokenCarriesExactlyWhatTemporalReads(t *testing.T) {
	svc, keys := newSigningTokenService(t)
	signed, expiresIn, jti, perms, err := svc.MintTemporalToken(heartbeatWorker, temporalAudience)
	if err != nil {
		t.Fatal(err)
	}
	tok, err := jwt.Parse([]byte(signed), jwt.WithKeySet(keys), jwt.WithAudience(temporalAudience), jwt.WithIssuer(testIssuer), jwt.WithValidate(true))
	if err != nil {
		t.Fatalf("Temporal-side validation failed: %v", err)
	}
	if tok.Subject() != "system:serviceaccount:veridex-workers:temporal-worker" || tok.JwtID() != jti {
		t.Errorf("sub %q jti %q", tok.Subject(), tok.JwtID())
	}
	got, _ := tok.Get("permissions")
	list, _ := got.([]any)
	if len(list) != 1 || list[0] != "veridex:write" || len(perms) != 1 || perms[0] != "veridex:write" {
		t.Errorf("permissions claim %v, returned %v; want exactly [veridex:write]", got, perms)
	}
	if ttl := time.Until(tok.Expiration()); ttl <= 0 || ttl > 5*time.Minute+time.Second || expiresIn != 300 {
		t.Errorf("lifetime %s / expires_in %d, want at most 5m / 300", ttl, expiresIn)
	}
	if _, ok := tok.Get("tenant_id"); ok {
		t.Error("a Temporal token must carry no tenant_id")
	}
}

// The Temporal token must be useless everywhere else: it fails the
// service's own audience, so ValidateToken-style checks refuse it.
func TestTemporalTokenIsRefusedByTheServiceAudience(t *testing.T) {
	svc, keys := newSigningTokenService(t)
	signed, _, _, _, err := svc.MintTemporalToken(heartbeatWorker, temporalAudience)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := jwt.Parse([]byte(signed), jwt.WithKeySet(keys), jwt.WithAudience(testAudience), jwt.WithIssuer(testIssuer), jwt.WithValidate(true)); err == nil {
		t.Error("a Temporal token validated under the service's own audience")
	}
}

func TestOnlyAllowlistedWorkloadsGetTemporalTokens(t *testing.T) {
	svc, _ := newSigningTokenService(t)
	for _, id := range []workloadidentity.Identity{
		{Namespace: "veridex-workers", ServiceAccount: "default"},
		{Namespace: "veridex-workers", ServiceAccount: "temporal-web"},              // the UI's name, wrong namespace
		{Namespace: "veridex-messaging", ServiceAccount: "temporal-namespace-init"}, // right name, wrong namespace
		{Namespace: "veridex-auth", ServiceAccount: "temporal-worker"},              // right name, wrong namespace
		{Namespace: "veridex-messaging", ServiceAccount: "temporal"},
	} {
		if _, _, _, _, err := svc.MintTemporalToken(id, temporalAudience); err == nil {
			t.Errorf("%s was minted a Temporal token", id.Key())
		}
	}
}

func TestTemporalAudienceMustBeDistinct(t *testing.T) {
	svc, _ := newSigningTokenService(t)
	for _, aud := range []string{"", testAudience} {
		if _, _, _, _, err := svc.MintTemporalToken(heartbeatWorker, aud); err == nil {
			t.Errorf("audience %q accepted", aud)
		}
	}
}

func TestPermissionsAreCopiedNotShared(t *testing.T) {
	p, ok := service.TemporalPermissionsFor(heartbeatWorker)
	if !ok {
		t.Fatal("heartbeat worker not allowlisted")
	}
	p[0] = "veridex:admin"
	if again, _ := service.TemporalPermissionsFor(heartbeatWorker); again[0] != "veridex:write" {
		t.Error("caller mutation leaked into the allowlist")
	}
}

// The allowlist is exact: each workload holds one role. Only the UI's is
// system-wide, and it is read.
// `worker` would be refused polling by Temporal's default authorizer, so the
// heartbeat worker holds `write`; only the namespace Job holds `admin`; the
// web UI holds system `read` (ledger O25) and nothing that writes.
func TestTemporalAllowlistIsExact(t *testing.T) {
	want := map[workloadidentity.Identity]string{
		heartbeatWorker: "veridex:write",
		{Namespace: "veridex-workers", ServiceAccount: "temporal-namespace-init"}:   "veridex:admin",
		{Namespace: "veridex-messaging", ServiceAccount: "temporal-web"}:            "temporal-system:read",
		{Namespace: "veridex-workers", ServiceAccount: "temporal-worker-lifecycle"}: "veridex:write",
	}
	for id, role := range want {
		p, ok := service.TemporalPermissionsFor(id)
		if !ok || len(p) != 1 || p[0] != role {
			t.Errorf("%s holds %v, want exactly [%s]", id.Key(), p, role)
		}
	}
	// Exact: nothing beyond these four.
	got := service.TemporalAllowlist()
	if len(got) != len(want) {
		t.Errorf("allowlist holds %d workloads %v, want exactly %d", len(got), got, len(want))
	}
	for _, k := range got {
		found := false
		for id := range want {
			found = found || id.Key() == k
		}
		if !found {
			t.Errorf("unexpected allowlist entry %s", k)
		}
	}
}

var selfIdentity = workloadidentity.Identity{Namespace: "veridex-auth", ServiceAccount: "auth-service"}

// auth-service's own role is minted in-process only. If it were in the
// allowlist, POST /v1/workload/temporal-token would hand it to anyone
// holding auth-service's projected ServiceAccount token.
func TestSelfIdentityIsNotServedByTheEndpoint(t *testing.T) {
	if p, ok := service.TemporalPermissionsFor(selfIdentity); ok {
		t.Fatalf("veridex-auth/auth-service is allowlisted with %v", p)
	}
	svc, _ := newSigningTokenService(t)
	if _, _, _, _, err := svc.MintTemporalToken(selfIdentity, temporalAudience); err == nil {
		t.Error("the workload path minted auth-service's own role")
	}
}

func TestSelfTemporalTokenCarriesWriteOnly(t *testing.T) {
	svc, keys := newSigningTokenService(t)
	signed, expires, err := svc.MintSelfTemporalToken(temporalAudience)
	if err != nil {
		t.Fatal(err)
	}
	tok, err := jwt.Parse([]byte(signed), jwt.WithKeySet(keys), jwt.WithAudience(temporalAudience), jwt.WithIssuer(testIssuer), jwt.WithValidate(true))
	if err != nil {
		t.Fatalf("Temporal-side validation failed: %v", err)
	}
	if tok.Subject() != "system:serviceaccount:veridex-auth:auth-service" {
		t.Errorf("sub %q", tok.Subject())
	}
	got, _ := tok.Get("permissions")
	list, _ := got.([]any)
	if len(list) != 1 || list[0] != "veridex:write" {
		t.Errorf("permissions claim %v, want exactly [veridex:write]", got)
	}
	if d := expires.Sub(tok.Expiration()); d < -time.Second || d > time.Second {
		t.Errorf("returned expiry %s, token expiry %s", expires, tok.Expiration())
	}
	if ttl := time.Until(tok.Expiration()); ttl <= 0 || ttl > 5*time.Minute+time.Second {
		t.Errorf("lifetime %s, want at most 5m", ttl)
	}
	if _, ok := tok.Get("tenant_id"); ok {
		t.Error("a Temporal token must carry no tenant_id")
	}
	// Refused under the service's own audience, like every Temporal token.
	if _, err := jwt.Parse([]byte(signed), jwt.WithKeySet(keys), jwt.WithAudience(testAudience), jwt.WithIssuer(testIssuer), jwt.WithValidate(true)); err == nil {
		t.Error("the self token validated under the service's own audience")
	}
	for _, aud := range []string{"", testAudience} {
		if _, _, err := svc.MintSelfTemporalToken(aud); err == nil {
			t.Errorf("audience %q accepted", aud)
		}
	}
}
