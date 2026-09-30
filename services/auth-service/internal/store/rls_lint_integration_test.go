//go:build integration

// RLS lint (docs/architecture/auth-service-rls-design.md, section 6): after
// every migration has run, the catalog must satisfy the phase 3b invariants.
// It reads the database, not the SQL files, so it holds however a later
// migration is written -- CREATE TABLE, CREATE TABLE AS, a partition, a
// rename -- and it runs in CI's integration step on every change.
//
// A table fails unless it is exactly one of:
//   - FORCEd, with row-level security enabled and at least one policy; or
//   - commented 'rls-exempt: <reason>' and without row-level security.
//
// And for every FORCEd table:
//   - a tenant_id column means a tenant_isolation policy, unless the table
//     is commented 'rls-platform-only: <reason>';
//   - tenant_isolation has a WITH CHECK equal to its USING;
//   - no policy is named admin_bypass;
//   - no policy admits every row (USING true) except migration 033/035's
//     SELECT-only definer_lookup, granted to the table owner alone.
//
// Run with:
//
//	TEST_DATABASE_URL=... go test -tags=integration ./internal/store/... -run TestRLSLint -v
package store

import (
	"context"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
)

// minReasonLen keeps a classification comment from being a bare marker.
const minReasonLen = 20

func TestRLSLint(t *testing.T) {
	ctx := context.Background()
	owner := resolveTestPool(t)

	type table struct {
		name, owner, comment    string
		rls, force, hasTenantID bool
		policies                int
	}
	rows, err := owner.Query(ctx, `
		SELECT c.relname, pg_get_userbyid(c.relowner), coalesce(obj_description(c.oid, 'pg_class'), ''),
		       c.relrowsecurity, c.relforcerowsecurity,
		       EXISTS (SELECT 1 FROM pg_attribute a WHERE a.attrelid = c.oid AND a.attname = 'tenant_id' AND NOT a.attisdropped),
		       (SELECT count(*) FROM pg_policy p WHERE p.polrelid = c.oid)
		FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname = 'public' AND c.relkind IN ('r', 'p') AND NOT c.relispartition
		  AND c.relname <> 'schema_migrations'
		ORDER BY c.relname`)
	if err != nil {
		t.Fatalf("read catalog: %v", err)
	}
	tables, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (table, error) {
		var x table
		return x, r.Scan(&x.name, &x.owner, &x.comment, &x.rls, &x.force, &x.hasTenantID, &x.policies)
	})
	if err != nil {
		t.Fatalf("collect catalog: %v", err)
	}
	if len(tables) < 30 {
		t.Fatalf("only %d tables found; migrations not applied?", len(tables))
	}

	reason := func(comment, marker string) (string, bool) {
		if !strings.HasPrefix(comment, marker) {
			return "", false
		}
		return strings.TrimSpace(strings.TrimPrefix(comment, marker)), true
	}

	for _, tb := range tables {
		exempt, isExempt := reason(tb.comment, "rls-exempt:")
		platformOnly, isPlatformOnly := reason(tb.comment, "rls-platform-only:")
		switch {
		case isExempt:
			if len(exempt) < minReasonLen {
				t.Errorf("%s: rls-exempt needs a real reason, got %q", tb.name, exempt)
			}
			if tb.rls || tb.policies > 0 {
				t.Errorf("%s: marked rls-exempt but has row-level security (%v) or %d policies; choose one", tb.name, tb.rls, tb.policies)
			}
			continue
		case !tb.rls || !tb.force:
			t.Errorf("%s: row-level security enabled=%v forced=%v; FORCE it with policies, or comment it 'rls-exempt: <reason>' in its migration", tb.name, tb.rls, tb.force)
			continue
		case tb.policies == 0:
			t.Errorf("%s: FORCEd with no policy, so it is unusable", tb.name)
		}
		if isPlatformOnly && len(platformOnly) < minReasonLen {
			t.Errorf("%s: rls-platform-only needs a real reason, got %q", tb.name, platformOnly)
		}

		var qual, check *string
		err := owner.QueryRow(ctx,
			`SELECT qual, with_check FROM pg_policies WHERE schemaname = 'public' AND tablename = $1 AND policyname = 'tenant_isolation'`,
			tb.name).Scan(&qual, &check)
		hasIsolation := err == nil
		if err != nil && err != pgx.ErrNoRows {
			t.Fatalf("%s: read tenant_isolation: %v", tb.name, err)
		}
		switch {
		case tb.hasTenantID && !hasIsolation && !isPlatformOnly:
			t.Errorf("%s: has tenant_id but no tenant_isolation policy; add one, or comment it 'rls-platform-only: <reason>'", tb.name)
		case hasIsolation && isPlatformOnly:
			t.Errorf("%s: marked rls-platform-only but has a tenant_isolation policy; choose one", tb.name)
		case hasIsolation && (check == nil || qual == nil || *check != *qual):
			t.Errorf("%s: tenant_isolation WITH CHECK %v differs from USING %v; writes must be checked like reads", tb.name, check, qual)
		}
	}

	// Policies across the schema.
	prow, err := owner.Query(ctx, `
		SELECT p.tablename, p.policyname, p.cmd, p.roles::text[], coalesce(p.qual, ''), pg_get_userbyid(c.relowner)
		FROM pg_policies p
		JOIN pg_class c ON c.relname = p.tablename
		JOIN pg_namespace n ON n.oid = c.relnamespace AND n.nspname = p.schemaname
		WHERE p.schemaname = 'public'`)
	if err != nil {
		t.Fatalf("read policies: %v", err)
	}
	type policy struct {
		table, name, cmd, qual, owner string
		roles                         []string
	}
	policies, err := pgx.CollectRows(prow, func(r pgx.CollectableRow) (policy, error) {
		var p policy
		return p, r.Scan(&p.table, &p.name, &p.cmd, &p.roles, &p.qual, &p.owner)
	})
	if err != nil {
		t.Fatalf("collect policies: %v", err)
	}
	for _, p := range policies {
		if p.name == "admin_bypass" {
			t.Errorf("%s: admin_bypass policy present; phase 3b removed every blanket bypass", p.table)
		}
		if p.qual == "true" {
			ownerOnly := len(p.roles) == 1 && p.roles[0] == p.owner
			if p.name != "definer_lookup" || p.cmd != "SELECT" || !ownerOnly {
				t.Errorf("%s: policy %s admits every row (cmd %s, roles %v); only the owner's SELECT-only definer_lookup may", p.table, p.name, p.cmd, p.roles)
			}
		}
	}
}
