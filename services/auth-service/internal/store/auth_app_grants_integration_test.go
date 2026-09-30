//go:build integration

// RLS design phase 1b (docs/architecture/auth-service-rls-design.md):
// migration 031's grants to the non-owner runtime role auth_app, checked
// against the fully migrated schema so a later migration cannot silently
// widen or drop them.
//
// Run with:
//
//	TEST_DATABASE_URL=... go test -tags=integration ./internal/store/... -run TestAuthAppGrants -v
package store

import (
	"context"
	"testing"
)

func TestAuthAppGrants(t *testing.T) {
	pool := resolveTestPool(t)
	ctx := context.Background()

	rows, err := pool.Query(ctx, `
		SELECT c.relname, c.relispartition,
		       has_table_privilege('auth_app', c.oid, 'SELECT'),
		       has_table_privilege('auth_app', c.oid, 'INSERT'),
		       has_table_privilege('auth_app', c.oid, 'UPDATE'),
		       has_table_privilege('auth_app', c.oid, 'DELETE')
		FROM pg_class c
		JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname = 'public' AND c.relkind IN ('r', 'p')
		ORDER BY c.relname`)
	if err != nil {
		t.Fatalf("query table privileges: %v", err)
	}
	defer rows.Close()

	type grants struct{ sel, ins, upd, del bool }
	tables := 0
	for rows.Next() {
		var name string
		var partition bool
		var got grants
		if err := rows.Scan(&name, &partition, &got.sel, &got.ins, &got.upd, &got.del); err != nil {
			t.Fatalf("scan: %v", err)
		}
		tables++
		var want grants
		switch {
		case name == "schema_migrations", partition:
			// Owner-only bookkeeping; partitions only through their parent.
		case name == "audit_logs":
			want = grants{sel: true, ins: true}
		case name == "audit_intake":
			// Migration 037: an intake row is written, taken by the
			// chainer (DELETE ... RETURNING) or expired, never edited.
			want = grants{sel: true, ins: true, del: true}
		case name == "audit_checkpoints":
			// Migration 038: a checkpoint is never deleted; UPDATE only
			// records that its WORM copy was confirmed.
			want = grants{sel: true, ins: true, upd: true}
		case name == "audit_chain_baseline":
			// Migration 038: written once by the migration, read-only after.
			want = grants{sel: true}
		case name == "rbac_generation":
			// Migration 039: bumped only by its SECURITY DEFINER trigger;
			// auth_app writing it could pin a generation and keep stale
			// permissions cached.
			want = grants{sel: true}
		default:
			want = grants{sel: true, ins: true, upd: true, del: true}
		}
		if got != want {
			t.Errorf("%s (partition=%v): auth_app has %+v, want %+v", name, partition, got, want)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("rows: %v", err)
	}
	// Guard against a vacuous pass (wrong schema, empty database).
	if tables < 30 {
		t.Fatalf("saw only %d tables in public; expected the fully migrated schema", tables)
	}

	seqs, err := pool.Query(ctx, `
		SELECT c.relname, has_sequence_privilege('auth_app', c.oid, 'USAGE')
		FROM pg_class c
		JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname = 'public' AND c.relkind = 'S'`)
	if err != nil {
		t.Fatalf("query sequence privileges: %v", err)
	}
	defer seqs.Close()
	for seqs.Next() {
		var name string
		var usage bool
		if err := seqs.Scan(&name, &usage); err != nil {
			t.Fatalf("scan: %v", err)
		}
		if !usage {
			t.Errorf("sequence %s: auth_app lacks USAGE", name)
		}
	}
	if err := seqs.Err(); err != nil {
		t.Fatalf("rows: %v", err)
	}
}
