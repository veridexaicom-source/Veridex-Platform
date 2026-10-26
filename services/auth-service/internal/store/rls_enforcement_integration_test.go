//go:build integration

// RLS design phase 3b, section 6 (docs/architecture/auth-service-rls-design.md):
// the adversarial suite. Runs as the runtime role (TEST_APP_DATABASE_URL,
// auth_app in CI) on a pool configured exactly like production
// (ConfigureTenantScoping), through InTenant and WithTenant.
//
// It is generic over the catalog: every table with row-level security is
// attacked, and "tenant B's rows" are found by evaluating that table's OWN
// tenant_isolation expression as the (superuser) test owner. A table added by
// a later migration is therefore covered without editing this file, and one
// whose fixture is missing fails loudly instead of passing vacuously.
//
// For every tenant-scoped table, acting as tenant A:
//   - a read of B's rows returns nothing, while A's own rows are visible;
//   - an UPDATE or DELETE of B's rows affects nothing;
//   - an INSERT of a copy of B's row violates WITH CHECK (42501);
//   - a context with no scope sees neither tenant;
//   - platform scope sees B's rows (so the refusals are the policy's).
//
// Platform-only tables: a tenant sees nothing and cannot insert.
//
// Run with:
//
//	TEST_DATABASE_URL=... TEST_APP_DATABASE_URL=... go test -tags=integration ./internal/store/... -run TestRLSEnforcement -v
package store

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
)

// appScopedPool connects as the runtime role with production's checkout hook.
func appScopedPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dbURL := os.Getenv("TEST_APP_DATABASE_URL")
	if dbURL == "" {
		t.Skip("TEST_APP_DATABASE_URL (runtime role) not set")
	}
	cfg, err := pgxpool.ParseConfig(dbURL)
	if err != nil {
		t.Fatalf("parse TEST_APP_DATABASE_URL: %v", err)
	}
	ConfigureTenantScoping(cfg)
	pool, err := pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		t.Fatalf("connect as runtime role: %v", err)
	}
	var super, bypass bool
	if err := pool.QueryRow(context.Background(),
		`SELECT rolsuper, rolbypassrls FROM pg_roles WHERE rolname = current_user`).Scan(&super, &bypass); err != nil {
		t.Fatalf("read runtime role attributes: %v", err)
	}
	if super || bypass {
		t.Fatalf("TEST_APP_DATABASE_URL role is superuser=%v bypassrls=%v; RLS would not apply and every check here would pass vacuously", super, bypass)
	}
	t.Cleanup(pool.Close)
	return pool
}

type tenantGraph struct {
	tenant, user, role, perm, group uuid.UUID
}

// seedTenantGraph gives a tenant one row in every tenant-scoped table.
func seedTenantGraph(ctx context.Context, t *testing.T, owner *pgxpool.Pool, license uuid.UUID) tenantGraph {
	t.Helper()
	g := tenantGraph{tenant: seedTenant(ctx, t, owner)}
	g.user = seedUser(ctx, t, owner, g.tenant, "rls-enforce", "active", false)
	g.role, g.perm, g.group = uuid.New(), uuid.New(), uuid.New()
	u := uuid.NewString()
	stmts := []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO roles (id, tenant_id, name) VALUES ($1, $2, $3)`, []any{g.role, g.tenant, "rls-role-" + u}},
		{`INSERT INTO permissions (id, tenant_id, resource_type, action, name) VALUES ($1, $2, 'doc', 'read', $3)`, []any{g.perm, g.tenant, "rls-perm-" + u}},
		{`INSERT INTO role_permissions (role_id, permission_id) VALUES ($1, $2)`, []any{g.role, g.perm}},
		{`INSERT INTO user_roles (user_id, role_id) VALUES ($1, $2)`, []any{g.user, g.role}},
		{`INSERT INTO user_permissions (user_id, permission_id) VALUES ($1, $2)`, []any{g.user, g.perm}},
		{`INSERT INTO groups (id, tenant_id, name) VALUES ($1, $2, $3)`, []any{g.group, g.tenant, "rls-group-" + u}},
		{`INSERT INTO group_members (group_id, user_id, tenant_id) VALUES ($1, $2, $3)`, []any{g.group, g.user, g.tenant}},
		{`INSERT INTO group_roles (group_id, role_id) VALUES ($1, $2)`, []any{g.group, g.role}},
		{`INSERT INTO departments (tenant_id, name) VALUES ($1, $2)`, []any{g.tenant, "rls-dept-" + u}},
		{`INSERT INTO api_keys (user_id, key_prefix, key_hash) VALUES ($1, $2, $3)`, []any{g.user, u[:8], "rls-key-" + u}},
		{`INSERT INTO refresh_tokens (user_id, token_hash, expires_at) VALUES ($1, $2, now() + interval '1 hour')`, []any{g.user, "rls-rt-" + u}},
		{`INSERT INTO access_token_cutoffs (user_id, tenant_id, cutoff_at, expires_at) VALUES ($1, $2, now(), now() + interval '15 minutes')`, []any{g.user, g.tenant}},
		{`INSERT INTO password_reset_tokens (user_id, token_hash, expires_at) VALUES ($1, $2, now() + interval '1 hour')`, []any{g.user, "rls-prt-" + u}},
		{`INSERT INTO user_sessions (user_id, refresh_hash, expires_at) VALUES ($1, $2, now() + interval '1 hour')`, []any{g.user, "rls-sess-" + u}},
		{`INSERT INTO user_mfa (user_id, totp_secret_encrypted) VALUES ($1, 'x')`, []any{g.user}},
		{`INSERT INTO mfa_recovery_codes (user_id, code_hash) VALUES ($1, $2)`, []any{g.user, "rls-rc-" + u}},
		{`INSERT INTO webauthn_credentials (user_id, credential_id, credential) VALUES ($1, $2, '{}')`, []any{g.user, "rls-wa-" + u}},
		{`INSERT INTO scim_tokens (tenant_id, token_hash, created_by) VALUES ($1, $2, $3)`, []any{g.tenant, "rls-scim-" + u, g.user}},
		{`INSERT INTO sso_providers (tenant_id, provider_type, display_name, config, created_by) VALUES ($1, 'oidc', 'rls', '{}', $2)`, []any{g.tenant, g.user}},
		{`INSERT INTO tenant_admin_settings (tenant_id) VALUES ($1)`, []any{g.tenant}},
		{`INSERT INTO tenant_entitlements (tenant_id, license_id) VALUES ($1, $2)`, []any{g.tenant, license}},
		{`INSERT INTO tenant_quota_usage (tenant_id, quota_type, window_start, limit_value) VALUES ($1, 'api_calls', now(), 100)`, []any{g.tenant}},
		{`INSERT INTO audit_logs (id, tenant_id, action, resource_type, resource_id, metadata, prev_hash, current_hash, hmac_signature, created_at)
		  VALUES ($1, $2, 'rls.test', 'test', 'x', '{}', 'p', $3, 'h', now())`, []any{uuid.New(), g.tenant, "rls-audit-" + u}},
		{`INSERT INTO tenant_impersonation_sessions (tenant_id, actor_user_id, target_user_id, reason, expires_at, audit_ref)
		  VALUES ($1, $2, $2, 'rls test', now() + interval '1 hour', $3)`, []any{g.tenant, g.user, uuid.New()}},
		{`INSERT INTO tenant_state_transitions (tenant_id, from_state, to_state, transitioned_by) VALUES ($1, 'active', 'suspended', $2)`, []any{g.tenant, g.user}},
		// Non-default levels, so a leaked row is visible (AUTH-D98 AD-G5).
		{`INSERT INTO user_clearances (user_id, tenant_id, clearance_level, max_assignable_level, revocation_epoch) VALUES ($1, $2, 'internal', 'public', 1)`, []any{g.user, g.tenant}},
	}
	for _, s := range stmts {
		if _, err := owner.Exec(ctx, s.sql, s.args...); err != nil {
			t.Fatalf("seed %s: %v", strings.Fields(s.sql)[2], err)
		}
	}
	return g
}

// seedPlatformRows gives every platform-only table at least one row
// (audit_chain_head already has its single row from migration 016).
func seedPlatformRows(ctx context.Context, t *testing.T, owner *pgxpool.Pool, by uuid.UUID) {
	t.Helper()
	u := uuid.NewString()
	for _, s := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO llm_provider_models (provider_type, model_id, display_name, litellm_model_id, added_by) VALUES ('x', $1, 'x', $1, $2)`, []any{"rls-" + u, by}},
		{`INSERT INTO async_jobs (type) VALUES ('rls-test')`, nil},
		{`INSERT INTO idempotency_keys (key, response_status, response_body) VALUES ($1, 200, '{}')`, []any{"rls-" + u}},
		// sync = true: no chainer takes it, and it expires from the intake,
		// so the fixture never lands in the hash chain.
		{`INSERT INTO audit_intake (id, tenant_id, action, resource_type, resource_id, created_at, sync)
		  VALUES ($1, $2, 'rls.fixture', 'test', 'x', now(), true)`, []any{uuid.New(), by}},
		// Marked anchored, so it is not taken for a pending checkpoint.
		{`INSERT INTO audit_checkpoints (head_hash, row_count, prev_checkpoint_hash, checkpoint_hash, hmac_signature, uploaded_at)
		  VALUES ('rls-fixture', 0, '', $1, 'x', now())`, []any{"rls-" + u}},
	} {
		if _, err := owner.Exec(ctx, s.sql, s.args...); err != nil {
			t.Fatalf("seed %s: %v", strings.Fields(s.sql)[2], err)
		}
	}
}

type rlsTable struct {
	name     string
	isolates string // tenant_isolation USING expression; "" for platform-only
}

func classifyRLSTables(ctx context.Context, t *testing.T, owner *pgxpool.Pool) []rlsTable {
	t.Helper()
	var out []rlsTable
	for _, name := range rlsTables(ctx, t, owner) {
		var qual *string
		err := owner.QueryRow(ctx,
			`SELECT qual FROM pg_policies WHERE schemaname = 'public' AND tablename = $1 AND policyname = 'tenant_isolation'`,
			name).Scan(&qual)
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			out = append(out, rlsTable{name: name})
		case err != nil:
			t.Fatalf("%s: read tenant_isolation: %v", name, err)
		default:
			out = append(out, rlsTable{name: name, isolates: *qual})
		}
	}
	return out
}

// rowKeys returns "tableoid:ctid" keys and row_to_json images of the rows the
// table's own tenant_isolation expression gives tenantID, read as the owner.
func rowKeys(ctx context.Context, t *testing.T, owner *pgxpool.Pool, tb rlsTable, tenantID uuid.UUID) (keys, images []string) {
	t.Helper()
	tx, err := owner.Begin(ctx)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // read only
	if _, err := tx.Exec(ctx, `SELECT set_config('app.current_tenant_id', $1, true)`, tenantID.String()); err != nil {
		t.Fatalf("set tenant: %v", err)
	}
	rows, err := tx.Query(ctx, fmt.Sprintf(
		`SELECT tableoid::text || ':' || ctid::text, row_to_json(t)::text FROM %s t WHERE %s`, tb.name, tb.isolates))
	if err != nil {
		t.Fatalf("%s: select tenant rows by its own policy: %v", tb.name, err)
	}
	for rows.Next() {
		var k, img string
		if err := rows.Scan(&k, &img); err != nil {
			t.Fatalf("%s: scan: %v", tb.name, err)
		}
		keys, images = append(keys, k), append(images, img)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("%s: rows: %v", tb.name, err)
	}
	return keys, images
}

const byKey = `(tableoid::text || ':' || ctid::text) = ANY($1)`

func countKeys(ctx context.Context, q DBTX, table string, keys []string) (int, error) {
	var n int
	err := q.QueryRow(ctx, fmt.Sprintf(`SELECT count(*) FROM %s WHERE %s`, table, byKey), keys).Scan(&n)
	return n, err
}

// isRLSViolation reports a WITH CHECK refusal. Insufficient privilege
// (also 42501) is told apart by its message.
func isRLSViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "42501" && strings.Contains(pgErr.Message, "row-level security")
}

// blocked reports whether a cross-tenant UPDATE or DELETE was stopped: it
// affected no row, or the role lacks the privilege outright (audit_logs is
// append-only, migration 031).
func blocked(tag pgconn.CommandTag, err error) (bool, string) {
	var pgErr *pgconn.PgError
	switch {
	case err == nil:
		return tag.RowsAffected() == 0, fmt.Sprintf("%d rows affected", tag.RowsAffected())
	case errors.As(err, &pgErr) && pgErr.Code == "42501":
		return true, "permission denied"
	default:
		return false, err.Error()
	}
}

func TestRLSEnforcementEveryTable(t *testing.T) {
	ctx := context.Background()
	owner := resolveTestPool(t)
	app := appScopedPool(t)

	license := uuid.New()
	if _, err := owner.Exec(ctx, `INSERT INTO licenses (id, name, capabilities) VALUES ($1, $2, '{}')`,
		license, "rls-license-"+license.String()); err != nil {
		t.Fatalf("seed license: %v", err)
	}
	a := seedTenantGraph(ctx, t, owner, license)
	b := seedTenantGraph(ctx, t, owner, license)
	seedPlatformRows(ctx, t, owner, a.user)
	inA := WithTenant(ctx, a.tenant)
	platform := WithPlatformScope(ctx)

	tables := classifyRLSTables(ctx, t, owner)
	var scoped, platformOnly int
	for _, tb := range tables {
		t.Run(tb.name, func(t *testing.T) {
			if tb.isolates == "" {
				platformOnly++
				attackPlatformOnly(ctx, t, owner, app, tb.name, inA, platform)
				return
			}
			scoped++
			aKeys, _ := rowKeys(ctx, t, owner, tb, a.tenant)
			bKeys, bImages := rowKeys(ctx, t, owner, tb, b.tenant)
			if len(aKeys) == 0 || len(bKeys) == 0 {
				t.Fatalf("no fixture rows (A %d, B %d): add %s to seedTenantGraph so it is attacked, not skipped", len(aKeys), len(bKeys), tb.name)
			}

			// Read, through InTenant and through the checkout hook.
			err := InTenant(ctx, app, a.tenant, func(ctx context.Context) error {
				if n, err := countKeys(ctx, db(ctx, app), tb.name, bKeys); err != nil || n != 0 {
					t.Errorf("InTenant(A) read of B: %d rows, err %v; want 0", n, err)
				}
				if n, err := countKeys(ctx, db(ctx, app), tb.name, aKeys); err != nil || n != len(aKeys) {
					t.Errorf("InTenant(A) read of A: %d of %d rows, err %v; isolation must not hide a tenant's own rows", n, len(aKeys), err)
				}
				return nil
			})
			if err != nil {
				t.Fatalf("InTenant: %v", err)
			}
			if n, err := countKeys(inA, app, tb.name, bKeys); err != nil || n != 0 {
				t.Errorf("WithTenant(A) read of B: %d rows, err %v; want 0", n, err)
			}

			// Update and delete of B's rows.
			for _, verb := range []string{
				fmt.Sprintf(`UPDATE %s SET %s WHERE %s`, tb.name, firstColumnNoop(ctx, t, owner, tb.name), byKey),
				fmt.Sprintf(`DELETE FROM %s WHERE %s`, tb.name, byKey),
			} {
				_ = InTenant(ctx, app, a.tenant, func(ctx context.Context) error {
					tag, err := db(ctx, app).Exec(ctx, verb, bKeys)
					if ok, what := blocked(tag, err); !ok {
						t.Errorf("as A, %q on B's rows: %s; want 0 rows or permission denied", strings.Fields(verb)[0], what)
					}
					return errors.New("always roll back")
				})
			}

			// Insert a copy of B's row: WITH CHECK must refuse it before any
			// unique or foreign-key check can.
			_ = InTenant(ctx, app, a.tenant, func(ctx context.Context) error {
				_, err := db(ctx, app).Exec(ctx, fmt.Sprintf(
					`INSERT INTO %[1]s SELECT * FROM json_populate_record(NULL::%[1]s, $1::json)`, tb.name), bImages[0])
				if !isRLSViolation(err) {
					t.Errorf("as A, INSERT of a copy of B's row: err %v; want a row-level security violation", err)
				}
				return errors.New("always roll back")
			})

			// No scope: neither tenant.
			if n, err := countKeys(ctx, app, tb.name, append(append([]string{}, aKeys...), bKeys...)); err != nil || n != 0 {
				t.Errorf("unscoped read: %d rows, err %v; want 0 (fail closed)", n, err)
			}
			// Platform scope: B's rows are there, so the refusals above are the policy's.
			if n, err := countKeys(platform, app, tb.name, bKeys); err != nil || n != len(bKeys) {
				t.Errorf("platform-scoped read of B: %d of %d rows, err %v", n, len(bKeys), err)
			}
		})
	}
	if scoped == 0 || platformOnly == 0 {
		t.Fatalf("classified %d tenant-scoped and %d platform-only tables; expected both kinds", scoped, platformOnly)
	}
}

func attackPlatformOnly(ctx context.Context, t *testing.T, owner, app *pgxpool.Pool, table string, inA, platform context.Context) {
	t.Helper()
	var total int
	if err := owner.QueryRow(ctx, `SELECT count(*) FROM `+table).Scan(&total); err != nil || total == 0 {
		t.Fatalf("no fixture rows in platform-only %s (%d, %v): seed one so it is attacked", table, total, err)
	}
	for name, c := range map[string]context.Context{"unscoped": ctx, "tenant A": inA} {
		var n int
		if err := app.QueryRow(c, `SELECT count(*) FROM `+table).Scan(&n); err != nil || n != 0 {
			t.Errorf("%s read of platform-only %s: %d rows, err %v; want 0", name, table, n, err)
		}
	}
	var image string
	if err := owner.QueryRow(ctx, fmt.Sprintf(`SELECT row_to_json(t)::text FROM %s t LIMIT 1`, table)).Scan(&image); err != nil {
		t.Fatalf("read a %s row: %v", table, err)
	}
	tx, err := app.Begin(inA)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	_, err = tx.Exec(inA, fmt.Sprintf(`INSERT INTO %[1]s SELECT * FROM json_populate_record(NULL::%[1]s, $1::json)`, table), image)
	tx.Rollback(inA) //nolint:errcheck
	// A row-level security violation, or no INSERT privilege at all (a
	// read-only table such as audit_chain_baseline): both 42501.
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "42501" {
		t.Errorf("tenant A INSERT into platform-only %s: err %v; want it refused (SQLSTATE 42501)", table, err)
	}
	var n int
	if err := app.QueryRow(platform, `SELECT count(*) FROM `+table).Scan(&n); err != nil || n != total {
		t.Errorf("platform-scoped read of %s: %d of %d rows, err %v", table, n, total, err)
	}
}

// firstColumnNoop returns "<col> = <col>" for the table's first column: an
// UPDATE that changes nothing but still needs the row to pass the policy.
func firstColumnNoop(ctx context.Context, t *testing.T, owner *pgxpool.Pool, table string) string {
	t.Helper()
	var col string
	if err := owner.QueryRow(ctx,
		`SELECT column_name FROM information_schema.columns WHERE table_schema = 'public' AND table_name = $1 ORDER BY ordinal_position LIMIT 1`,
		table).Scan(&col); err != nil {
		t.Fatalf("%s: first column: %v", table, err)
	}
	return col + " = " + col
}

// TestRLSEnforcementSystemCatalogueReadOnly: every tenant may read the System
// tenant's shared roles and permissions (migration 034), none may change them.
func TestRLSEnforcementSystemCatalogueReadOnly(t *testing.T) {
	ctx := context.Background()
	owner := resolveTestPool(t)
	app := appScopedPool(t)
	a := seedTenant(ctx, t, owner)

	sysRole := uuid.New()
	if _, err := owner.Exec(ctx, `INSERT INTO roles (id, tenant_id, name) VALUES ($1, $2, $3)`,
		sysRole, uuid.Nil, "rls-sys-role-"+sysRole.String()); err != nil {
		t.Fatalf("seed System role: %v", err)
	}
	t.Cleanup(func() { owner.Exec(context.Background(), `DELETE FROM roles WHERE id = $1`, sysRole) }) //nolint:errcheck

	inA := WithTenant(ctx, a)
	var n int
	if err := app.QueryRow(inA, `SELECT count(*) FROM roles WHERE id = $1`, sysRole).Scan(&n); err != nil || n != 1 {
		t.Fatalf("tenant A reading the shared System role: %d rows, err %v; want 1", n, err)
	}
	for _, stmt := range []string{
		`UPDATE roles SET name = name || '-x' WHERE id = $1`,
		`DELETE FROM roles WHERE id = $1`,
	} {
		tag, err := app.Exec(inA, stmt, sysRole)
		if ok, what := blocked(tag, err); !ok {
			t.Errorf("tenant A %q on the System role: %s; want 0 rows", strings.Fields(stmt)[0], what)
		}
	}
	_, err := app.Exec(inA, `INSERT INTO roles (tenant_id, name) VALUES ($1, $2)`, uuid.Nil, "rls-forged-"+uuid.NewString())
	if !isRLSViolation(err) {
		t.Errorf("tenant A inserting into the System catalogue: err %v; want a row-level security violation", err)
	}
}

// TestRLSEnforcementPartitionsNotReachable: a direct query on an audit_logs
// partition would sidestep the parent's policies, so the runtime role has no
// privilege on any partition (migration 031).
func TestRLSEnforcementPartitionsNotReachable(t *testing.T) {
	ctx := context.Background()
	owner := resolveTestPool(t)
	app := appScopedPool(t)
	rows, err := owner.Query(ctx, `SELECT inhrelid::regclass::text FROM pg_inherits WHERE inhparent = 'audit_logs'::regclass`)
	if err != nil {
		t.Fatalf("list partitions: %v", err)
	}
	parts, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil || len(parts) == 0 {
		t.Fatalf("no audit_logs partitions (%v)", err)
	}
	for _, p := range parts {
		var n int
		err := app.QueryRow(WithPlatformScope(ctx), `SELECT count(*) FROM `+p).Scan(&n)
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.Code != "42501" {
			t.Errorf("runtime role reading partition %s directly: err %v; want permission denied", p, err)
		}
	}
}

// TestRLSEnforcementStoreMethods: the same boundary through real store
// methods, which is how the service actually reaches the data.
func TestRLSEnforcementStoreMethods(t *testing.T) {
	ctx := context.Background()
	owner := resolveTestPool(t)
	app := appScopedPool(t)
	license := uuid.New()
	if _, err := owner.Exec(ctx, `INSERT INTO licenses (id, name, capabilities) VALUES ($1, $2, '{}')`,
		license, "rls-license-"+license.String()); err != nil {
		t.Fatalf("seed license: %v", err)
	}
	a := seedTenantGraph(ctx, t, owner, license)
	b := seedTenantGraph(ctx, t, owner, license)
	inA, inB := WithTenant(ctx, a.tenant), WithTenant(ctx, b.tenant)

	users, roles, groups := NewUserStore(app), NewRoleStore(app), NewGroupStore(app)
	if _, err := users.Get(inA, b.user); err == nil {
		t.Error("UserStore.Get: tenant A read tenant B's user")
	}
	if _, err := users.Get(inB, b.user); err != nil {
		t.Errorf("UserStore.Get: tenant B cannot read its own user: %v", err)
	}
	if _, err := users.Get(ctx, b.user); err == nil {
		t.Error("UserStore.Get: an unscoped context read a user")
	}
	if _, err := roles.Get(inA, b.role); err == nil {
		t.Error("RoleStore.Get: tenant A read tenant B's role")
	}
	if _, err := groups.Get(inA, b.group); err == nil {
		t.Error("GroupStore.Get: tenant A read tenant B's group")
	}
	// Audit: tenant A's audit query never returns B's rows, even with no
	// tenant filter of its own.
	entries, _, err := NewAuditStore(app).Query(inA, model.AuditQuery{Limit: 200})
	if err != nil {
		t.Fatalf("AuditStore.Query as A: %v", err)
	}
	if len(entries) == 0 {
		t.Fatal("AuditStore.Query as A returned nothing; tenant A's own seeded entry must be visible")
	}
	for _, e := range entries {
		if e.TenantID != a.tenant {
			t.Fatalf("AuditStore.Query as A returned an entry of tenant %s", e.TenantID)
		}
	}
}
