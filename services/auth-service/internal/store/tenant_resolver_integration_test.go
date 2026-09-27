//go:build integration

// RLS design phase 2c-2 (docs/architecture/auth-service-rls-design.md):
// migration 033's resolver functions, called through store.TenantResolver
// as auth_app itself -- every connection runs SET ROLE auth_app -- so the
// test exercises exactly the grants migrations 031 and 033 give the runtime
// role, however often other tests roll migrations back and forth.
//
// Run with:
//
//	TEST_DATABASE_URL=... go test -tags=integration ./internal/store/... -run TestTenantResolver -v
package store

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// authAppPool connects with the test owner URL, assumes the runtime role
// auth_app on every connection and installs the production tenant-scoping
// hook (auth_app is NOLOGIN in CI, as the migrations
// only need it to exist).
func authAppPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:postgres@localhost:15432/authtest?sslmode=disable"
	}
	cfg, err := pgxpool.ParseConfig(dbURL)
	if err != nil {
		t.Fatalf("parse TEST_DATABASE_URL: %v", err)
	}
	cfg.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
		_, err := conn.Exec(ctx, "SET ROLE auth_app")
		return err
	}
	ConfigureTenantScoping(cfg) // as NewPostgresPool: WithTenant takes effect
	pool, err := pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		t.Skipf("integration test requires postgres: %v", err)
	}
	var role string
	if err := pool.QueryRow(context.Background(), "SELECT current_user").Scan(&role); err != nil || role != "auth_app" {
		pool.Close()
		// Explicitly configured (CI): a missing auth_app is a failure, not a skip.
		if os.Getenv("TEST_DATABASE_URL") != "" {
			t.Fatalf("cannot act as auth_app (current_user %q): %v", role, err)
		}
		t.Skipf("integration test requires postgres and role auth_app: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func TestTenantResolverMapsSecretsToTenants(t *testing.T) {
	ctx := context.Background()
	owner := resolveTestPool(t)
	tenantA := seedTenant(ctx, t, owner)
	tenantB := seedTenant(ctx, t, owner)
	activeA := seedUser(ctx, t, owner, tenantA, "resolver-active-a", "active", false)
	invitedB := seedUser(ctx, t, owner, tenantB, "resolver-invited-b", "invited", false)
	deletedB := seedUser(ctx, t, owner, tenantB, "resolver-deleted-b", "active", true)
	email := func(id uuid.UUID) string { return id.String() + "@example.test" }

	refreshHash := "resolver-refresh-" + uuid.NewString()
	resetHash := "resolver-reset-" + uuid.NewString()
	scimRaw := "resolver-scim-" + uuid.NewString()
	scimSum := sha256.Sum256([]byte(scimRaw))
	ssoProvider := uuid.New()
	for _, q := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO refresh_tokens (user_id, token_hash, expires_at) VALUES ($1, $2, now() + interval '1 hour')`, []any{activeA, refreshHash}},
		{`INSERT INTO password_reset_tokens (user_id, token_hash, expires_at) VALUES ($1, $2, now() + interval '1 hour')`, []any{invitedB, resetHash}},
		{`INSERT INTO scim_tokens (tenant_id, token_hash, created_by) VALUES ($1, $2, $3)`, []any{tenantB, hex.EncodeToString(scimSum[:]), invitedB}},
		{`INSERT INTO sso_providers (id, tenant_id, provider_type, display_name, config, created_by) VALUES ($1, $2, 'oidc', $3, '{}', $4)`, []any{ssoProvider, tenantA, "resolver-" + ssoProvider.String(), activeA}},
	} {
		if _, err := owner.Exec(ctx, q.sql, q.args...); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}

	r := NewTenantResolver(authAppPool(t))
	cases := []struct {
		name    string
		resolve func(context.Context) (uuid.UUID, error)
		want    uuid.UUID // uuid.Nil: ErrTenantNotResolved
	}{
		{"login, active, case and whitespace", func(c context.Context) (uuid.UUID, error) {
			return r.LoginTenant(c, "  "+strings.ToUpper(email(activeA))+" ")
		}, tenantA},
		{"login, invited is not resolved", func(c context.Context) (uuid.UUID, error) { return r.LoginTenant(c, email(invitedB)) }, uuid.Nil},
		{"login, deleted is not resolved", func(c context.Context) (uuid.UUID, error) { return r.LoginTenant(c, email(deletedB)) }, uuid.Nil},
		{"login, unknown email", func(c context.Context) (uuid.UUID, error) {
			return r.LoginTenant(c, "nobody-"+uuid.NewString()+"@example.test")
		}, uuid.Nil},
		{"activation, invited", func(c context.Context) (uuid.UUID, error) { return r.ActivationTenant(c, email(invitedB)) }, tenantB},
		{"activation, active", func(c context.Context) (uuid.UUID, error) { return r.ActivationTenant(c, email(activeA)) }, tenantA},
		{"activation, deleted is not resolved", func(c context.Context) (uuid.UUID, error) { return r.ActivationTenant(c, email(deletedB)) }, uuid.Nil},
		{"refresh token", func(c context.Context) (uuid.UUID, error) { return r.RefreshTokenTenant(c, refreshHash) }, tenantA},
		{"refresh token, unknown", func(c context.Context) (uuid.UUID, error) {
			return r.RefreshTokenTenant(c, "unknown-"+uuid.NewString())
		}, uuid.Nil},
		{"reset token", func(c context.Context) (uuid.UUID, error) { return r.ResetTokenTenant(c, resetHash) }, tenantB},
		{"reset token, unknown", func(c context.Context) (uuid.UUID, error) { return r.ResetTokenTenant(c, "unknown-"+uuid.NewString()) }, uuid.Nil},
		{"scim token", func(c context.Context) (uuid.UUID, error) { return r.SCIMTokenTenant(c, scimRaw) }, tenantB},
		{"scim token, unknown", func(c context.Context) (uuid.UUID, error) { return r.SCIMTokenTenant(c, "unknown-"+uuid.NewString()) }, uuid.Nil},
		{"sso provider", func(c context.Context) (uuid.UUID, error) { return r.SSOProviderTenant(c, ssoProvider) }, tenantA},
		{"sso provider, unknown", func(c context.Context) (uuid.UUID, error) { return r.SSOProviderTenant(c, uuid.New()) }, uuid.Nil},
		{"user", func(c context.Context) (uuid.UUID, error) { return r.UserTenant(c, invitedB) }, tenantB},
		{"user, unknown", func(c context.Context) (uuid.UUID, error) { return r.UserTenant(c, uuid.New()) }, uuid.Nil},
	}
	for _, tc := range cases {
		got, err := tc.resolve(ctx)
		switch {
		case tc.want == uuid.Nil && !errors.Is(err, ErrTenantNotResolved):
			t.Errorf("%s: got (%v, %v), want ErrTenantNotResolved", tc.name, got, err)
		case tc.want != uuid.Nil && (err != nil || got != tc.want):
			t.Errorf("%s: got (%v, %v), want %v", tc.name, got, err, tc.want)
		}
	}

	// A resolver answers independently of the caller's own tenant scope.
	err := InTenant(ctx, r.pool, tenantA, func(c context.Context) error {
		got, err := r.ResetTokenTenant(c, resetHash)
		if err != nil || got != tenantB {
			t.Errorf("inside InTenant(A), reset token resolved to (%v, %v), want tenant B", got, err)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("InTenant: %v", err)
	}
}

func TestTenantResolverFunctionsAreHardened(t *testing.T) {
	ctx := context.Background()
	owner := resolveTestPool(t)
	rows, err := owner.Query(ctx, `
		SELECT p.proname, p.prosecdef, coalesce(array_to_string(p.proconfig, ','), ''),
		       EXISTS (SELECT 1 FROM aclexplode(coalesce(p.proacl, acldefault('f', p.proowner))) a
		               WHERE a.grantee = 0 AND a.privilege_type = 'EXECUTE'),
		       has_function_privilege('auth_app', p.oid, 'EXECUTE')
		FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace
		WHERE n.nspname = 'public' AND p.proname LIKE 'auth\_resolve\_%'
		ORDER BY p.proname`)
	if err != nil {
		t.Fatalf("query functions: %v", err)
	}
	defer rows.Close()
	seen := 0
	for rows.Next() {
		var name, config string
		var definer, public, appExec bool
		if err := rows.Scan(&name, &definer, &config, &public, &appExec); err != nil {
			t.Fatalf("scan: %v", err)
		}
		seen++
		if !definer {
			t.Errorf("%s: not SECURITY DEFINER", name)
		}
		if config != "search_path=pg_catalog, public, pg_temp" {
			t.Errorf("%s: proconfig %q, want search_path=pg_catalog, public, pg_temp", name, config)
		}
		if public {
			t.Errorf("%s: PUBLIC can EXECUTE it", name)
		}
		if !appExec {
			t.Errorf("%s: auth_app cannot EXECUTE it", name)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("rows: %v", err)
	}
	if seen != 7 {
		t.Fatalf("found %d auth_resolve_* functions, want 7 (033's five, 035's two)", seen)
	}
}
