//go:build integration

// /v1/rbac/check trusted the target user_id from the request body, and the
// permission cache was keyed by user alone, so a tenant-B user could read a
// tenant-A user's permissions (found by unit 51's in-cluster test T6b against
// production, 2026-10-01). Runs as the runtime role auth_app through the
// production tenant-scoping middleware.
//
// Run with:
//
//	TEST_DATABASE_URL=... TEST_APP_DATABASE_URL=... TEST_REDIS_ADDR=... go test -tags=integration ./internal/service/... -run TestRBACCheckBinding -v
package service_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/auth"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/cache"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/handler"
	authmw "github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

type bindingEnv struct {
	*rbacGenEnv
	tenantB  uuid.UUID
	handler  *handler.RBACHandler
	resource string
	member   uuid.UUID // tenant A, holds the permission
	member2  uuid.UUID // tenant A
	memberB  uuid.UUID // tenant B
}

func newBindingEnv(t *testing.T) *bindingEnv {
	t.Helper()
	e := newRBACGenEnv(t)
	tenantB := uuid.New()
	if _, err := e.seed.Exec(context.Background(), `INSERT INTO tenants (id, name, slug) VALUES ($1, 'binding B', $2)`, tenantB, "bind-b-"+tenantB.String()[:8]); err != nil {
		t.Fatal(err)
	}
	b := &bindingEnv{rbacGenEnv: e, tenantB: tenantB, handler: handler.NewRBACHandler(e.rbac, store.NewUserStore(e.app))}
	resource, _, role := e.grantedRole(t)
	b.resource = resource
	b.member, b.member2 = e.user(t), e.user(t)
	if err := e.roles.AssignToUser(e.ctx, b.member, role.ID); err != nil {
		t.Fatal(err)
	}
	b.memberB = uuid.New()
	if _, err := e.seed.Exec(context.Background(),
		`INSERT INTO users (id, tenant_id, email, password_hash, display_name) VALUES ($1, $2, $3, 'x', 'binding B user')`,
		b.memberB, tenantB, "bind-b-"+b.memberB.String()+"@example.com"); err != nil {
		t.Fatal(err)
	}
	return b
}

// check calls POST /v1/rbac/check as caller (in callerTenant, optionally a
// tenant admin) about target.
func (b *bindingEnv) check(t *testing.T, caller, callerTenant uuid.UUID, tenantAdmin bool, target uuid.UUID) (int, map[string]any) {
	t.Helper()
	roles := []string(nil)
	if tenantAdmin {
		roles = []string{"tenant-admin"}
	}
	return b.checkAs(t, b.handler, &auth.UserClaims{UserID: caller.String(), TenantID: callerTenant.String(), Roles: roles}, target)
}

func (b *bindingEnv) checkAs(t *testing.T, h *handler.RBACHandler, claims *auth.UserClaims, target uuid.UUID) (int, map[string]any) {
	t.Helper()
	r := chi.NewRouter()
	r.Use(withFakeAdminClaims(claims))
	r.Use(authmw.TenantScope(store.WithTenant))
	r.Post("/v1/rbac/check", h.Check)
	body, _ := json.Marshal(model.RBACCheckRequest{UserID: target, ResourceType: b.resource, Action: "read"})
	req := httptest.NewRequest(http.MethodPost, "/v1/rbac/check", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

func TestRBACCheckBinding_WhoMayCheckWhom(t *testing.T) {
	b := newBindingEnv(t)
	adminA, adminB := uuid.New(), uuid.New() // ids need not exist: authority comes from the token

	cases := []struct {
		name        string
		caller      uuid.UUID
		tenant      uuid.UUID
		tenantAdmin bool
		target      uuid.UUID
		wantStatus  int
		wantAllowed any
	}{
		{"a member checks itself", b.member, b.tenantID, false, b.member, 200, true},
		{"a member checks another member of its tenant", b.member2, b.tenantID, false, b.member, 403, nil},
		{"a tenant admin checks a user of its tenant", adminA, b.tenantID, true, b.member, 200, true},
		{"another tenant's admin checks a tenant-A user (T6b)", adminB, b.tenantB, true, b.member, 404, nil},
		{"another tenant's member checks a tenant-A user (T6b)", b.memberB, b.tenantB, false, b.member, 403, nil},
		{"a tenant admin checks a user that does not exist", adminA, b.tenantID, true, uuid.New(), 404, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			code, out := b.check(t, c.caller, c.tenant, c.tenantAdmin, c.target)
			if code != c.wantStatus {
				t.Fatalf("status %d (%v), want %d", code, out, c.wantStatus)
			}
			if c.wantAllowed != nil && out["allowed"] != c.wantAllowed {
				t.Fatalf("allowed = %v, want %v", out["allowed"], c.wantAllowed)
			}
		})
	}

	// Missing and other-tenant targets are indistinguishable.
	_, missing := b.check(t, adminB, b.tenantB, true, uuid.New())
	_, foreign := b.check(t, adminB, b.tenantB, true, b.member)
	if missing["type"] != foreign["type"] || missing["detail"] != foreign["detail"] {
		t.Fatalf("missing (%v) and other-tenant (%v) targets are distinguishable", missing, foreign)
	}
}

// The cache is keyed by RLS scope: a lookup of a tenant-A user under tenant
// B's scope (which sees no rows) must not be served to tenant A afterwards.
func TestRBACCheckBinding_CacheIsKeyedByScope(t *testing.T) {
	b := newBindingEnv(t)
	c := cache.NewRBACCache(newTestRedis(t), time.Hour, b.perms)

	underB, err := c.GetPermissions(store.WithTenant(context.Background(), b.tenantB), b.member)
	if err != nil {
		t.Fatal(err)
	}
	if len(underB) != 0 {
		t.Fatalf("tenant B's scope sees %d of a tenant-A user's permissions", len(underB))
	}
	underA, err := c.GetPermissions(b.ctx, b.member)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, p := range underA {
		if p.ResourceType == b.resource {
			found = true
		}
	}
	if !found {
		t.Fatalf("after a tenant-B lookup, tenant A sees %d permissions without %s: the cache entry was poisoned", len(underA), b.resource)
	}

	// And the reverse: tenant A's cached answer is never served to tenant B.
	again, err := c.GetPermissions(store.WithTenant(context.Background(), b.tenantB), b.member)
	if err != nil {
		t.Fatal(err)
	}
	if len(again) != 0 {
		t.Fatalf("tenant B was served tenant A's cached permissions (%d)", len(again))
	}
}


// The platform superadmin (System tenant, superadmin + tenant-admin) is a
// tenant admin of the System tenant only: a user of another tenant is a 404.
func TestRBACCheckBinding_SuperadminIsBoundToTheSystemTenant(t *testing.T) {
	b := newBindingEnv(t)
	claims := &auth.UserClaims{UserID: uuid.NewString(), TenantID: uuid.Nil.String(), Roles: []string{"superadmin", "tenant-admin"}, Scopes: []string{"admin:*"}}
	code, out := b.checkAs(t, b.handler, claims, b.member)
	if code != http.StatusNotFound {
		t.Fatalf("superadmin checking a tenant-A user: status %d (%v), want 404", code, out)
	}
}

// A database failure while looking up the target is a 500, not a 404 that
// would hide the outage.
func TestRBACCheckBinding_LookupFailureIsNotNotFound(t *testing.T) {
	b := newBindingEnv(t)
	cfg, err := pgxpool.ParseConfig(mustEnv("TEST_APP_DATABASE_URL", "postgres://auth_app:test@localhost:15432/authtest?sslmode=disable"))
	if err != nil {
		t.Fatal(err)
	}
	store.ConfigureTenantScoping(cfg)
	dead, err := pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	dead.Close() // every query on it now fails
	h := handler.NewRBACHandler(b.rbac, store.NewUserStore(dead))
	code, out := b.checkAs(t, h, &auth.UserClaims{UserID: uuid.NewString(), TenantID: b.tenantID.String(), Roles: []string{"tenant-admin"}}, b.member)
	if code != http.StatusInternalServerError {
		t.Fatalf("lookup on a failed database: status %d (%v), want 500", code, out)
	}
}
