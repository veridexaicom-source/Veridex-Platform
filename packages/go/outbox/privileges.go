package outbox

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
)

// Querier is the subset of pgx used to inspect privileges.
type Querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// VerifyPrivileges is the standing privilege test every adopter runs in CI
// against its latest migration (plan D11). It fails when a later migration,
// such as a bulk GRANT ... ON ALL TABLES or a default privilege, has widened
// access to the outbox, or when a control from the migration is missing.
func VerifyPrivileges(ctx context.Context, q Querier, r Roles) error {
	if err := r.validate(); err != nil {
		return err
	}
	var problems []string
	check := func(desc, sql string, want bool, args ...any) {
		var got bool
		if err := q.QueryRow(ctx, sql, args...).Scan(&got); err != nil {
			problems = append(problems, fmt.Sprintf("%s: %v", desc, err))
			return
		}
		if got != want {
			problems = append(problems, fmt.Sprintf("%s: got %v, want %v", desc, got, want))
		}
	}
	tablePriv := `SELECT has_table_privilege($1, $2, $3)`
	colPriv := `SELECT has_column_privilege($1, 'public.outbox', $2, $3)`

	for _, p := range []string{"SELECT", "UPDATE", "DELETE", "TRUNCATE", "REFERENCES", "TRIGGER"} {
		check("app "+p+" on outbox", tablePriv, false, r.App, "public.outbox", p)
	}
	for _, c := range []string{"id", "tenant_id", "aggregate_type", "aggregate_id", "event_type", "subject", "data"} {
		check("app INSERT("+c+")", colPriv, true, r.App, c, "INSERT")
	}
	for _, c := range []string{"envelope_version", "occurred_at", "published_at", "attempt_count", "next_attempt_at", "last_error_class", "last_error", "parked_at"} {
		check("app INSERT("+c+")", colPriv, false, r.App, c, "INSERT")
	}
	for _, p := range []string{"INSERT", "TRUNCATE", "REFERENCES", "TRIGGER"} {
		check("relay "+p+" on outbox", tablePriv, false, r.Relay, "public.outbox", p)
	}
	check("relay SELECT on outbox", tablePriv, true, r.Relay, "public.outbox", "SELECT")
	check("relay DELETE on outbox", tablePriv, true, r.Relay, "public.outbox", "DELETE")
	for _, c := range []string{"published_at", "attempt_count", "next_attempt_at", "last_error_class", "last_error"} {
		check("relay UPDATE("+c+")", colPriv, true, r.Relay, c, "UPDATE")
	}
	for _, c := range []string{"id", "tenant_id", "aggregate_type", "aggregate_id", "event_type", "envelope_version", "subject", "data", "occurred_at", "parked_at"} {
		check("relay UPDATE("+c+")", colPriv, false, r.Relay, c, "UPDATE")
	}
	for _, role := range []string{r.App, r.Relay, r.Operator} {
		for _, p := range []string{"SELECT", "INSERT", "UPDATE", "DELETE", "TRUNCATE"} {
			check(role+" "+p+" on outbox_park_audit", tablePriv, false, role, "public.outbox_park_audit", p)
		}
	}
	for _, fn := range []string{"public.outbox_park(uuid,text,text)", "public.outbox_unpark(uuid,text,text)"} {
		check("operator EXECUTE "+fn, `SELECT has_function_privilege($1, $2, 'EXECUTE')`, true, r.Operator, fn)
		check("app EXECUTE "+fn, `SELECT has_function_privilege($1, $2, 'EXECUTE')`, false, r.App, fn)
		check("relay EXECUTE "+fn, `SELECT has_function_privilege($1, $2, 'EXECUTE')`, false, r.Relay, fn)
		check("PUBLIC EXECUTE "+fn, `SELECT EXISTS (
			SELECT 1 FROM pg_proc p, aclexplode(coalesce(p.proacl, acldefault('f', p.proowner))) a
			WHERE p.oid = $1::regprocedure AND a.grantee = 0 AND a.privilege_type = 'EXECUTE')`, false, fn)
		check("SECURITY DEFINER "+fn, `SELECT prosecdef FROM pg_proc WHERE oid = $1::regprocedure`, true, fn)
		check("empty search_path "+fn, `SELECT coalesce('search_path=""' = ANY(proconfig), false) FROM pg_proc WHERE oid = $1::regprocedure`, true, fn)
	}
	check("outbox RLS enabled and forced", `SELECT relrowsecurity AND relforcerowsecurity FROM pg_class WHERE oid = 'public.outbox'::regclass`, true)
	for _, tg := range []struct{ table, name string }{
		{"public.outbox", "outbox_guard"},
		{"public.outbox_park_audit", "outbox_park_audit_no_change"},
		{"public.outbox_park_audit", "outbox_park_audit_no_truncate"},
	} {
		check("trigger "+tg.name+" enabled", `SELECT EXISTS (SELECT 1 FROM pg_trigger WHERE tgrelid = $1::regclass AND tgname = $2 AND tgenabled <> 'D')`, true, tg.table, tg.name)
	}
	for _, role := range []string{r.App, r.Relay, r.Operator} {
		check(role+" has no BYPASSRLS or superuser", `SELECT rolbypassrls OR rolsuper FROM pg_roles WHERE rolname = $1`, false, role)
	}
	check("operator is NOLOGIN", `SELECT rolcanlogin FROM pg_roles WHERE rolname = $1`, false, r.Operator)

	if len(problems) > 0 {
		return errors.New("outbox privileges: " + strings.Join(problems, "; "))
	}
	return nil
}
