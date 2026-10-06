package outbox

// Database tests (plan EG1, EG5, EG8 database side, EG16 park subset, and the
// regressions found by the plan reviews R2-01, R2-02, R3-01..R3-03). They need
// a PostgreSQL 18 superuser URL in OUTBOX_TEST_DATABASE_URL. Without it they
// fail, unless -short is given: a test that silently skips proves nothing.
//
// Each run creates its own roles and database with a random suffix and drops
// them afterwards. The table owner is NOT a superuser, so row-level security
// really applies to it.

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type dbEnv struct {
	conn   *pgx.Conn // superuser, connected to the test database
	url    string    // test database URL (superuser)
	roles  Roles
	owner  string
	alice  string // a named, per-person login granted the operator role
	nobody string // a login role with no grants at all
	reg    *Registry
}

func newDBEnv(t *testing.T) *dbEnv {
	t.Helper()
	base := os.Getenv("OUTBOX_TEST_DATABASE_URL")
	if base == "" {
		if testing.Short() {
			t.Skip("OUTBOX_TEST_DATABASE_URL not set (-short)")
		}
		t.Fatal("OUTBOX_TEST_DATABASE_URL is required (a PostgreSQL 18 superuser URL); use -short to skip database tests")
	}
	ctx := context.Background()
	admin, err := pgx.Connect(ctx, base)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(func() { admin.Close(context.Background()) })
	var ver int
	if err := admin.QueryRow(ctx, "SELECT current_setting('server_version_num')::int").Scan(&ver); err != nil || ver < 180000 {
		t.Fatalf("need PostgreSQL 18, got %d (%v)", ver, err)
	}

	b := make([]byte, 4)
	_, _ = rand.Read(b)
	sfx := hex.EncodeToString(b)
	e := &dbEnv{
		roles: Roles{App: "t_app_" + sfx, Relay: "t_relay_" + sfx, Operator: "t_op_" + sfx},
		owner: "t_owner_" + sfx, alice: "t_alice_" + sfx, nobody: "t_nobody_" + sfx,
	}
	dbName := "outbox_t_" + sfx
	for _, s := range []string{
		"CREATE ROLE " + e.owner + " LOGIN NOSUPERUSER NOBYPASSRLS",
		"CREATE ROLE " + e.roles.App + " LOGIN NOSUPERUSER NOBYPASSRLS",
		"CREATE ROLE " + e.roles.Relay + " LOGIN NOSUPERUSER NOBYPASSRLS",
		"CREATE ROLE " + e.roles.Operator + " NOLOGIN NOSUPERUSER NOBYPASSRLS",
		"CREATE ROLE " + e.alice + " LOGIN NOSUPERUSER NOBYPASSRLS",
		"CREATE ROLE " + e.nobody + " LOGIN NOSUPERUSER NOBYPASSRLS",
		"GRANT " + e.roles.Operator + " TO " + e.alice,
		"CREATE DATABASE " + dbName + " OWNER " + e.owner,
	} {
		if _, err := admin.Exec(ctx, s); err != nil {
			t.Fatalf("%s: %v", s, err)
		}
	}
	t.Cleanup(func() {
		ctx := context.Background()
		_, _ = admin.Exec(ctx, "DROP DATABASE IF EXISTS "+dbName+" WITH (FORCE)")
		for _, r := range []string{e.alice, e.nobody, e.roles.App, e.roles.Relay, e.roles.Operator, e.owner} {
			_, _ = admin.Exec(ctx, "DROP ROLE IF EXISTS "+r)
		}
	})

	u, err := url.Parse(base)
	if err != nil {
		t.Fatal(err)
	}
	u.Path = "/" + dbName
	e.url = u.String()
	e.conn, err = pgx.Connect(ctx, e.url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { e.conn.Close(context.Background()) })

	up, _, err := RenderMigration(e.roles)
	if err != nil {
		t.Fatal(err)
	}
	// auth-service 031-style defaults BEFORE the migration: tables and
	// functions the owner creates would otherwise reach the app and relay.
	setup := "SET ROLE " + e.owner + ";\n" +
		"ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL ON TABLES TO " + e.roles.App + ", " + e.roles.Relay + ";\n" +
		"ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT EXECUTE ON FUNCTIONS TO " + e.roles.App + ", " + e.roles.Relay + ";\n" +
		up + "\n" +
		// a business table for the atomicity test, and one the relay must not read
		"CREATE TABLE public.biz (id uuid PRIMARY KEY, outbox_id uuid NOT NULL);\n" +
		"REVOKE ALL ON public.biz FROM " + e.roles.Relay + ";\n" +
		"RESET ROLE;"
	if _, err := e.conn.Exec(ctx, setup); err != nil {
		t.Fatalf("migration: %v", err)
	}
	e.reg = testRegistry(t)
	return e
}

// as runs fn in a transaction as role (and, if session is set, with that
// session_user), with the tenant context set, and always rolls back unless
// commit is true.
func (e *dbEnv) as(t *testing.T, session, role string, tenant uuid.UUID, commit bool, fn func(tx pgx.Tx) error) error {
	t.Helper()
	ctx := context.Background()
	tx, err := e.conn.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if session != "" {
		if _, err := tx.Exec(ctx, "SET LOCAL SESSION AUTHORIZATION "+session); err != nil {
			t.Fatal(err)
		}
	}
	if role != "" {
		if _, err := tx.Exec(ctx, "SET LOCAL ROLE "+role); err != nil {
			t.Fatal(err)
		}
	}
	if tenant != uuid.Nil {
		if _, err := tx.Exec(ctx, "SELECT set_config('app.current_tenant_id', $1, true)", tenant.String()); err != nil {
			t.Fatal(err)
		}
	}
	if err := fn(tx); err != nil {
		return err
	}
	if commit {
		return tx.Commit(ctx)
	}
	return nil
}

func sqlstate(err error) string {
	var pe *pgconn.PgError
	if errors.As(err, &pe) {
		return pe.Code
	}
	return ""
}

// expectState asserts err carries one of the given SQLSTATEs.
func expectState(t *testing.T, what string, err error, states ...string) {
	t.Helper()
	got := sqlstate(err)
	for _, s := range states {
		if got == s {
			return
		}
	}
	t.Errorf("%s: want SQLSTATE %v, got %q (%v)", what, states, got, err)
}

const (
	insufficientPrivilege = "42501"
	checkViolation        = "23514"
	lockNotAvailable      = "55P03"
	noDataFound           = "P0002"
	invalidParameterValue = "22023"
)

// writeRow commits one valid outbox row as the app role and returns its id.
func (e *dbEnv) writeRow(t *testing.T, tenant uuid.UUID) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	err := e.as(t, "", e.roles.App, tenant, true, func(tx pgx.Tx) error {
		ev := validEvent()
		ev.TenantID = tenant
		var err error
		id, err = e.reg.Write(context.Background(), tx, ev)
		return err
	})
	if err != nil {
		t.Fatalf("write: %v", err)
	}
	return id
}

func (e *dbEnv) exec(tx pgx.Tx, sql string, args ...any) (int64, error) {
	tag, err := tx.Exec(context.Background(), sql, args...)
	return tag.RowsAffected(), err
}

func TestDBPrivileges(t *testing.T) {
	e := newDBEnv(t)
	ctx := context.Background()
	if err := VerifyPrivileges(ctx, e.conn, e.roles); err != nil {
		t.Fatalf("fresh migration fails the privilege check: %v", err)
	}
	// A later bulk grant, as in auth-service 031, must be caught.
	for _, grant := range []string{
		"GRANT ALL ON ALL TABLES IN SCHEMA public TO " + e.roles.App,
		"GRANT EXECUTE ON ALL FUNCTIONS IN SCHEMA public TO PUBLIC",
		"GRANT UPDATE (parked_at) ON public.outbox TO " + e.roles.Relay,
		"ALTER TABLE public.outbox DISABLE TRIGGER outbox_guard",
	} {
		tx, err := e.conn.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec(ctx, "SET LOCAL ROLE "+e.owner+"; "+grant); err != nil {
			t.Fatalf("%s: %v", grant, err)
		}
		if err := VerifyPrivileges(ctx, tx, e.roles); err == nil {
			t.Errorf("privilege check missed: %s", grant)
		}
		_ = tx.Rollback(ctx)
	}
}

// EG1: a business change and its outbox row commit or roll back together.
func TestDBWriteAtomic(t *testing.T) {
	e := newDBEnv(t)
	ctx := context.Background()
	if _, err := e.conn.Exec(ctx, "GRANT INSERT ON public.biz TO "+e.roles.App); err != nil {
		t.Fatal(err)
	}
	tenant := uuid.New()
	committed := 0
	for i := 0; i < 1000; i++ {
		mode := i % 3 // 0 commit, 1 roll back after Write, 2 Write fails validation
		err := e.as(t, "", e.roles.App, tenant, mode == 0, func(tx pgx.Tx) error {
			ev := validEvent()
			ev.TenantID = tenant
			if mode == 2 {
				ev.Data["note"] = "free text"
			}
			id, err := e.reg.Write(ctx, tx, ev)
			if err != nil {
				return err
			}
			_, err = tx.Exec(ctx, "INSERT INTO public.biz (id, outbox_id) VALUES ($1, $2)", uuid.New(), id)
			return err
		})
		switch mode {
		case 0:
			if err != nil {
				t.Fatalf("run %d: %v", i, err)
			}
			committed++
		case 1:
			if err != nil {
				t.Fatalf("run %d: %v", i, err)
			}
		case 2:
			if !errors.Is(err, ErrInvalidEvent) {
				t.Fatalf("run %d: want ErrInvalidEvent, got %v", i, err)
			}
		}
	}
	var outbox, biz, matched int
	if err := e.conn.QueryRow(ctx, `SELECT (SELECT count(*) FROM public.outbox), (SELECT count(*) FROM public.biz),
		(SELECT count(*) FROM public.biz b JOIN public.outbox o ON o.id = b.outbox_id)`).Scan(&outbox, &biz, &matched); err != nil {
		t.Fatal(err)
	}
	if outbox != committed || biz != committed || matched != committed {
		t.Fatalf("outbox=%d biz=%d matched=%d, want all %d", outbox, biz, matched, committed)
	}
}

// EG5: the application role.
func TestDBApplicationAttacks(t *testing.T) {
	e := newDBEnv(t)
	ctx := context.Background()
	tenantA, tenantB := uuid.New(), uuid.New()
	id := e.writeRow(t, tenantA) // control: Write as the app role works

	for _, c := range []struct {
		what, sql string
		states    []string
	}{
		{"select", "SELECT count(*) FROM public.outbox", []string{insufficientPrivilege}},
		{"update", "UPDATE public.outbox SET subject = subject", []string{insufficientPrivilege}},
		{"delete", "DELETE FROM public.outbox", []string{insufficientPrivilege}},
		{"truncate", "TRUNCATE public.outbox", []string{insufficientPrivilege}},
		{"read audit", "SELECT count(*) FROM public.outbox_park_audit", []string{insufficientPrivilege}},
		{"park", fmt.Sprintf("SELECT public.outbox_park('%s', 'r', 't')", id), []string{insufficientPrivilege}},
		{"set relay-only column on insert", `INSERT INTO public.outbox (id, tenant_id, aggregate_type, aggregate_id, event_type, subject, data, published_at)
			VALUES (uuidv7(), current_setting('app.current_tenant_id')::uuid, 'document', gen_random_uuid(), 'x', 'veridex.document.x', '{}', clock_timestamp())`, []string{insufficientPrivilege}},
		{"park flag then parked_at", "SELECT set_config('outbox.park', 'on', true); UPDATE public.outbox SET parked_at = now()", []string{insufficientPrivilege}},
		{"stale id (replay after retention)", `INSERT INTO public.outbox (id, tenant_id, aggregate_type, aggregate_id, event_type, subject, data)
			VALUES (uuidv7(interval '-1 hour'), current_setting('app.current_tenant_id')::uuid, 'document', gen_random_uuid(), 'x', 'veridex.document.x', '{}')`, []string{insufficientPrivilege}},
		{"future id", `INSERT INTO public.outbox (id, tenant_id, aggregate_type, aggregate_id, event_type, subject, data)
			VALUES (uuidv7(interval '1 hour'), current_setting('app.current_tenant_id')::uuid, 'document', gen_random_uuid(), 'x', 'veridex.document.x', '{}')`, []string{insufficientPrivilege}},
	} {
		err := e.as(t, "", e.roles.App, tenantA, false, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, c.sql)
			return err
		})
		expectState(t, "app "+c.what, err, c.states...)
	}

	// Another tenant's row, through Write.
	err := e.as(t, "", e.roles.App, tenantA, false, func(tx pgx.Tx) error {
		ev := validEvent()
		ev.TenantID = tenantB
		_, err := e.reg.Write(ctx, tx, ev)
		return err
	})
	expectState(t, "app insert for another tenant", err, insufficientPrivilege)

	// No tenant context: fails closed.
	err = e.as(t, "", e.roles.App, uuid.Nil, false, func(tx pgx.Tx) error {
		_, err := e.reg.Write(ctx, tx, validEvent())
		return err
	})
	if err == nil {
		t.Error("app insert without tenant context succeeded")
	}
}

// EG5: the relay role, including R2-02 (backdate then delete, infinite
// deferral) and R3-01 (the relay must be able to mark a row published).
func TestDBRelayAttacks(t *testing.T) {
	e := newDBEnv(t)
	ctx := context.Background()
	tenant := uuid.New()
	id := e.writeRow(t, tenant)
	relay := func(sql string, args ...any) (int64, error) {
		var n int64
		err := e.as(t, "", e.roles.Relay, uuid.Nil, true, func(tx pgx.Tx) error {
			var err error
			n, err = e.exec(tx, sql, args...)
			return err
		})
		return n, err
	}

	_, err := relay("UPDATE public.outbox SET published_at = '2000-01-01' WHERE id = $1", id)
	expectState(t, "relay backdate published_at", err, checkViolation)
	_, err = relay("UPDATE public.outbox SET next_attempt_at = 'infinity' WHERE id = $1", id)
	expectState(t, "relay defer forever", err, checkViolation)
	_, err = relay("UPDATE public.outbox SET attempt_count = attempt_count + 2 WHERE id = $1", id)
	expectState(t, "relay attempt_count +2", err, checkViolation)
	_, err = relay("UPDATE public.outbox SET subject = 'veridex.document.other' WHERE id = $1", id)
	expectState(t, "relay change business column", err, insufficientPrivilege)
	_, err = relay("UPDATE public.outbox SET parked_at = now() WHERE id = $1", id)
	expectState(t, "relay set parked_at", err, insufficientPrivilege)
	_, err = relay("SELECT set_config('outbox.park', 'on', true); UPDATE public.outbox SET parked_at = now()")
	expectState(t, "relay park flag then parked_at", err, insufficientPrivilege)
	_, err = relay("INSERT INTO public.outbox (id, tenant_id, aggregate_type, aggregate_id, event_type, subject, data) VALUES (uuidv7(), gen_random_uuid(), 'document', gen_random_uuid(), 'x', 'veridex.document.x', '{}')")
	expectState(t, "relay insert", err, insufficientPrivilege)
	_, err = relay("SELECT count(*) FROM public.biz")
	expectState(t, "relay read another table", err, insufficientPrivilege)
	_, err = relay(fmt.Sprintf("SELECT public.outbox_park('%s', 'r', 't')", id))
	expectState(t, "relay park", err, insufficientPrivilege)
	_, err = relay("TRUNCATE public.outbox")
	expectState(t, "relay truncate", err, insufficientPrivilege)
	if n, err := relay("DELETE FROM public.outbox WHERE id = $1", id); err != nil || n != 0 {
		t.Errorf("relay delete unpublished row: n=%d err=%v, want 0 rows", n, err)
	}

	// Control (R3-01): lease, retry bookkeeping and marking published work.
	if n, err := relay("UPDATE public.outbox SET attempt_count = attempt_count + 1, next_attempt_at = clock_timestamp() + interval '30 seconds' WHERE id = $1", id); err != nil || n != 1 {
		t.Fatalf("relay lease: n=%d err=%v", n, err)
	}
	if n, err := relay("UPDATE public.outbox SET last_error_class = 'timeout', last_error = 'x', next_attempt_at = clock_timestamp() + interval '70 seconds' WHERE id = $1", id); err != nil || n != 1 {
		t.Fatalf("relay record failure: n=%d err=%v", n, err)
	}
	if n, err := relay("UPDATE public.outbox SET published_at = clock_timestamp() WHERE id = $1 AND published_at IS NULL", id); err != nil || n != 1 {
		t.Fatalf("relay mark published: n=%d err=%v (R3-01 regression?)", n, err)
	}
	// A published row is final for the relay.
	if n, err := relay("UPDATE public.outbox SET published_at = NULL WHERE id = $1", id); err != nil || n != 0 {
		t.Errorf("relay un-publish: n=%d err=%v, want 0 rows", n, err)
	}
	if n, err := relay("DELETE FROM public.outbox WHERE id = $1", id); err != nil || n != 0 {
		t.Errorf("relay delete freshly published row: n=%d err=%v, want 0 rows (retention is 7 days)", n, err)
	}

	// Retention: a row published 8 days ago (inserted by the owner, as a
	// restore would) is deletable by the relay.
	old := uuid.New()
	_, err = e.conn.Exec(ctx, `SET ROLE `+e.owner+`;
		INSERT INTO public.outbox (id, tenant_id, aggregate_type, aggregate_id, event_type, subject, data, occurred_at, published_at)
		VALUES (uuidv7(interval '-9 days'), '`+old.String()+`', 'document', gen_random_uuid(), 'x', 'veridex.document.x', '{}', clock_timestamp() - interval '9 days', clock_timestamp() - interval '8 days');
		RESET ROLE;`)
	if err != nil {
		t.Fatalf("owner insert of an old published row (R3-02 control): %v", err)
	}
	if n, err := relay("DELETE FROM public.outbox WHERE tenant_id = $1", old); err != nil || n != 1 {
		t.Errorf("relay retention delete: n=%d err=%v, want 1", n, err)
	}
}

// EG8, database side: shape checks hold even for SQL that skips Write. Run as
// the owner so the app insert policy does not mask the CHECKs.
func TestDBShapeChecks(t *testing.T) {
	e := newDBEnv(t)
	ctx := context.Background()
	long := strings.Repeat("a", 63)
	cases := map[string]string{
		"bad aggregate token": `'Doc', 'x', 'veridex.Doc.x', '{}'`,
		"bad event token":     `'document', 'x y', 'veridex.document.x y', '{}'`,
		"wildcard event":      `'document', 'x.>', 'veridex.document.x.>', '{}'`,
		"subject mismatch":    `'document', 'x', 'veridex.file.x', '{}'`,
		"overlong subject":    fmt.Sprintf(`'%[1]s', '%[1]s.%[1]s.%[1]s.%[1]s', 'veridex.%[1]s.%[1]s.%[1]s.%[1]s.%[1]s', '{}'`, long),
		"non-object data":     `'document', 'x', 'veridex.document.x', '[]'`,
		"oversize data":       `'document', 'x', 'veridex.document.x', jsonb_build_object('pad', repeat('z', 17000))`,
	}
	for name, vals := range cases {
		_, err := e.conn.Exec(ctx, "SET ROLE "+e.owner+"; INSERT INTO public.outbox (id, tenant_id, aggregate_type, event_type, subject, data, aggregate_id) VALUES (uuidv7(), gen_random_uuid(), "+vals+", gen_random_uuid())")
		_, _ = e.conn.Exec(ctx, "RESET ROLE")
		expectState(t, name, err, checkViolation)
	}
	_, err := e.conn.Exec(ctx, "SET ROLE "+e.owner+"; INSERT INTO public.outbox (id, tenant_id, aggregate_type, aggregate_id, event_type, subject, data) VALUES (gen_random_uuid(), gen_random_uuid(), 'document', gen_random_uuid(), 'x', 'veridex.document.x', '{}')")
	_, _ = e.conn.Exec(ctx, "RESET ROLE")
	expectState(t, "non-v7 id", err, checkViolation)

	// The owner is bound by the guard trigger too.
	id := e.writeRow(t, uuid.New())
	_, err = e.conn.Exec(ctx, "SET ROLE "+e.owner+"; UPDATE public.outbox SET subject = 'veridex.document.other' WHERE id = '"+id.String()+"'")
	_, _ = e.conn.Exec(ctx, "RESET ROLE")
	expectState(t, "owner changes a business column", err, checkViolation)
}

// EG16 (park subset) and R2-01 / R2-07 / R3-03.
func TestDBPark(t *testing.T) {
	e := newDBEnv(t)
	ctx := context.Background()
	tenant := uuid.New()
	id := e.writeRow(t, tenant)
	operator := func(sql string) error {
		return e.as(t, e.alice, e.roles.Operator, uuid.Nil, true, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, sql)
			return err
		})
	}
	park := fmt.Sprintf("SELECT public.outbox_park('%s', 'stuck since deploy', 'INC-1')", id)

	// Roles that must not park.
	for _, who := range []string{e.nobody, e.roles.App, e.roles.Relay} {
		err := e.as(t, "", who, uuid.Nil, false, func(tx pgx.Tx) error { _, err := tx.Exec(ctx, park); return err })
		expectState(t, who+" park", err, insufficientPrivilege)
	}
	// Bad input.
	expectState(t, "empty reason", operator(fmt.Sprintf("SELECT public.outbox_park('%s', ' ', 'INC-1')", id)), invalidParameterValue)
	expectState(t, "nonexistent row", operator(fmt.Sprintf("SELECT public.outbox_park('%s', 'r', 't')", uuid.New())), noDataFound)

	// Row locked by a relay: NOWAIT refuses instead of racing.
	other, err := pgx.Connect(ctx, e.url)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close(ctx)
	lockTx, err := other.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := lockTx.Exec(ctx, "SET LOCAL ROLE "+e.roles.Relay+"; SELECT 1 FROM public.outbox WHERE id = '"+id.String()+"' FOR UPDATE"); err != nil {
		t.Fatal(err)
	}
	expectState(t, "park a locked row", operator(park), lockNotAvailable)
	_ = lockTx.Rollback(ctx)

	// Temp-table shadowing (R2-01): the audit row must land in the real table.
	err = e.as(t, e.alice, e.roles.Operator, uuid.Nil, true, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "CREATE TEMP TABLE outbox_park_audit (outbox_id uuid, action text, actor text, reason text, ticket text)"); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, park)
		return err
	})
	if err != nil {
		t.Fatalf("operator park: %v", err)
	}
	var actor string
	var parked bool
	if err := e.conn.QueryRow(ctx, "SELECT actor FROM public.outbox_park_audit WHERE outbox_id = $1 AND action = 'park'", id).Scan(&actor); err != nil {
		t.Fatalf("real audit table has no park row (shadowed?): %v", err)
	}
	if actor != e.alice {
		t.Errorf("audit actor %q, want the person's login %q", actor, e.alice)
	}
	if err := e.conn.QueryRow(ctx, "SELECT parked_at IS NOT NULL FROM public.outbox WHERE id = $1", id).Scan(&parked); err != nil || !parked {
		t.Fatalf("row not parked: %v", err)
	}
	// A parked row is out of the relay's reach.
	err = e.as(t, "", e.roles.Relay, uuid.Nil, true, func(tx pgx.Tx) error {
		n, err := e.exec(tx, "UPDATE public.outbox SET published_at = clock_timestamp() WHERE id = $1", id)
		if err == nil && n != 0 {
			return fmt.Errorf("relay updated a parked row")
		}
		return err
	})
	if err != nil {
		t.Error(err)
	}
	expectState(t, "park twice", operator(park), noDataFound)

	// Unpark returns it to the queue.
	if err := operator(fmt.Sprintf("SELECT public.outbox_unpark('%s', 'stream fixed', 'INC-1')", id)); err != nil {
		t.Fatalf("unpark: %v", err)
	}
	var due bool
	if err := e.conn.QueryRow(ctx, "SELECT parked_at IS NULL AND next_attempt_at <= clock_timestamp() FROM public.outbox WHERE id = $1", id).Scan(&due); err != nil || !due {
		t.Fatalf("unparked row not due: %v", err)
	}

	// Published rows cannot be parked.
	if err := e.as(t, "", e.roles.Relay, uuid.Nil, true, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, "UPDATE public.outbox SET published_at = clock_timestamp() WHERE id = $1", id)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	expectState(t, "park a published row", operator(park), noDataFound)

	// The audit table is append-only, even for the owner (R3-03).
	for _, s := range []string{
		"UPDATE public.outbox_park_audit SET actor = 'someone else'",
		"DELETE FROM public.outbox_park_audit",
		"TRUNCATE public.outbox_park_audit",
	} {
		_, err := e.conn.Exec(ctx, "SET ROLE "+e.owner+"; "+s)
		_, _ = e.conn.Exec(ctx, "RESET ROLE")
		expectState(t, "owner "+strings.Fields(s)[0]+" audit", err, insufficientPrivilege)
	}
	var audits int
	_ = e.conn.QueryRow(ctx, "SELECT count(*) FROM public.outbox_park_audit").Scan(&audits)
	if audits != 2 {
		t.Errorf("audit rows %d, want 2 (park, unpark)", audits)
	}
}
