//go:build integration

// AUTH-D98 protected gate AD-G1, revision 9 cases (plan C1, annex section 2
// "Clearance" row; plan review N1 to N4 in
// docs/evidence/auth-d98-claims/plan-review-rev9-confirm-2026-10-26.md):
//
//   - tenant_clearance_promotion_race
//   - tenant_admin_promotion_resets_levels
//   - migration_043_resets_existing_tenant_admins
//
// tenant_clearance_target_tenant_admin_refused (self and peer) is already
// covered by TestAuthD98_ADG1_TenantAdminTargetRefused, which still drives
// the tenant endpoint end to end; the check it guards moved into
// ClearanceStore.SetForTarget, and the race test below covers the part that
// test cannot (the check under the user lock).
//
// Written by the independent gate-test implementer (lean operating guide
// docs/operating-guide.md Section 2A.4), not by the builder, against the
// approved plan revision 9. Every write under test runs as auth_app
// (NOSUPERUSER NOBYPASSRLS, FORCE RLS) unless the case names another role;
// the superuser pool only seeds fixtures, holds barriers and reads back.
// Each case has a positive control and a comment naming the mutation that
// makes it fail.
package service_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

// --- helpers ----------------------------------------------------------------

// sub is e bound to a subtest's t, so a helper's failure is reported (and
// FailNow runs) on the goroutine of the test that called it.
func (e *d98Env) sub(t *testing.T) *d98Env {
	c := *e
	c.t = t
	return &c
}

// d98Tx is one open transaction on a dedicated connection, with its backend
// PID, so a test can order other connections against the locks it holds.
type d98Tx struct {
	conn *pgxpool.Conn
	tx   pgx.Tx
	pid  int
	done bool
}

func (e *d98Env) beginOn(pool *pgxpool.Pool, ctx context.Context) *d98Tx {
	e.t.Helper()
	conn, err := pool.Acquire(ctx)
	if err != nil {
		e.t.Fatalf("acquire: %v", err)
	}
	tx, err := conn.Begin(ctx)
	if err != nil {
		conn.Release()
		e.t.Fatalf("begin: %v", err)
	}
	x := &d98Tx{conn: conn, tx: tx}
	if err := tx.QueryRow(ctx, `SELECT pg_backend_pid()`).Scan(&x.pid); err != nil {
		x.end(false)
		e.t.Fatalf("backend pid: %v", err)
	}
	e.t.Cleanup(func() { x.end(false) })
	return x
}

// beginApp opens an auth_app transaction; ctx carries the RLS scope, which
// the pool's checkout hook applies (store.ConfigureTenantScoping).
func (e *d98Env) beginApp(ctx context.Context) *d98Tx { return e.beginOn(e.app, ctx) }

func (x *d98Tx) end(commit bool) error {
	if x.done {
		return nil
	}
	x.done = true
	var err error
	if commit {
		err = x.tx.Commit(context.Background())
	} else {
		err = x.tx.Rollback(context.Background())
	}
	x.conn.Release()
	return err
}

// barrier holds user's user_clearances row FOR UPDATE on a superuser
// connection. ClearanceStore.SetForTarget takes the users row lock, checks
// its rule, then locks this row, so a set that reaches the barrier is
// paused while holding the users lock: the "set first" interleaving.
func (e *d98Env) barrier(user uuid.UUID) *d98Tx {
	e.t.Helper()
	x := e.beginOn(e.seed, context.Background())
	var one int
	if err := x.tx.QueryRow(context.Background(),
		`SELECT 1 FROM user_clearances WHERE user_id = $1 FOR UPDATE`, user).Scan(&one); err != nil {
		e.t.Fatalf("barrier: lock clearance row: %v", err)
	}
	return x
}

const d98WaitLimit = 15 * time.Second

// waitBlockedBy waits until some backend is waiting on a lock held by
// holder. It returns false if done closes first (the other side never
// blocked), and fails the test on timeout.
func (e *d98Env) waitBlockedBy(holder int, done <-chan struct{}) bool {
	e.t.Helper()
	return e.waitLock(done, `SELECT EXISTS (SELECT 1 FROM pg_stat_activity WHERE $1 = ANY (pg_blocking_pids(pid)))`, holder)
}

// waitPidBlocked waits until backend pid is waiting on any lock.
func (e *d98Env) waitPidBlocked(pid int, done <-chan struct{}) bool {
	e.t.Helper()
	return e.waitLock(done, `SELECT cardinality(pg_blocking_pids($1)) > 0`, pid)
}

func (e *d98Env) waitLock(done <-chan struct{}, q string, pid int) bool {
	e.t.Helper()
	deadline := time.Now().Add(d98WaitLimit)
	for time.Now().Before(deadline) {
		var blocked bool
		if err := e.seed.QueryRow(context.Background(), q, pid).Scan(&blocked); err != nil {
			e.t.Fatalf("read lock waits: %v", err)
		}
		if blocked {
			return true
		}
		select {
		case <-done:
			return false
		case <-time.After(5 * time.Millisecond):
		}
	}
	e.t.Fatalf("timed out after %s waiting for a lock wait involving pid %d", d98WaitLimit, pid)
	return false
}

// goDo runs one HTTP request on its own goroutine. Read *rec only after done
// closes.
func (e *d98Env) goDo(method, path, token string, body any) (<-chan struct{}, **httptest.ResponseRecorder) {
	done := make(chan struct{})
	rec := new(*httptest.ResponseRecorder)
	go func() {
		defer close(done)
		*rec = e.do(method, path, token, body)
	}()
	return done, rec
}

// goExec runs one statement in x on its own goroutine. Read *err only after
// done closes.
func goExec(x *d98Tx, sql string, args ...any) (<-chan struct{}, *error) {
	done := make(chan struct{})
	errp := new(error)
	go func() {
		defer close(done)
		_, *errp = x.tx.Exec(context.Background(), sql, args...)
	}()
	return done, errp
}

func waitDone(t *testing.T, what string, done <-chan struct{}) {
	t.Helper()
	select {
	case <-done:
	case <-time.After(d98WaitLimit):
		t.Fatalf("%s did not finish within %s", what, d98WaitLimit)
	}
}

func (e *d98Env) appExec(ctx context.Context, sql string, args ...any) error {
	_, err := e.app.Exec(ctx, sql, args...)
	return err
}

func (e *d98Env) mustAppExec(what string, ctx context.Context, sql string, args ...any) {
	e.t.Helper()
	if err := e.appExec(ctx, sql, args...); err != nil {
		e.t.Fatalf("%s: %v", what, err)
	}
}

// directlyHolds reports whether user holds the system tenant-admin role
// through a direct user_roles row (what the clearance rules treat as a
// tenant admin).
func (e *d98Env) directlyHoldsTenantAdmin(user uuid.UUID) bool {
	return e.holds(user, e.systemRoleID("tenant-admin"))
}

// wantEpoch asserts user's epoch is exactly want.
func (e *d98Env) wantEpoch(what string, user uuid.UUID, want int64) {
	e.t.Helper()
	if got := e.epoch(user); got != want {
		e.t.Errorf("%s: revocation_epoch = %d, want %d", what, got, want)
	}
}

// wantReset asserts a promotion reset user's levels to public/public and
// raised the epoch by exactly one from before.
func (e *d98Env) wantReset(what string, user uuid.UUID, before int64) {
	e.t.Helper()
	e.wantLevels(what, user, "public", "public")
	e.wantEpoch(what, user, before+1)
}

// wantUntouched asserts user's levels and epoch did not move.
func (e *d98Env) wantUntouched(what string, user uuid.UUID, c, m string, epoch int64) {
	e.t.Helper()
	e.wantLevels(what, user, c, m)
	e.wantEpoch(what, user, epoch)
}

// roleAssignedAudits returns the metadata of every admin.user.role_assigned
// entry for user, intake and chained log, oldest first.
func (e *d98Env) roleAssignedAudits(user uuid.UUID) []map[string]any {
	e.t.Helper()
	rows, err := e.seed.Query(context.Background(),
		`SELECT metadata, created_at FROM audit_intake WHERE action = 'admin.user.role_assigned' AND resource_id = $1
		 UNION ALL
		 SELECT metadata, created_at FROM audit_logs WHERE action = 'admin.user.role_assigned' AND resource_id = $1
		 ORDER BY 2`, user.String())
	if err != nil {
		e.t.Fatalf("read role_assigned audits: %v", err)
	}
	defer rows.Close()
	var out []map[string]any
	for rows.Next() {
		var raw []byte
		var at time.Time
		if err := rows.Scan(&raw, &at); err != nil {
			e.t.Fatalf("scan audit: %v", err)
		}
		m := map[string]any{}
		_ = json.Unmarshal(raw, &m)
		out = append(out, m)
	}
	return out
}

// --- tenant_clearance_promotion_race ----------------------------------------

// tenant_clearance_promotion_race (annex section 2, plan C1, review N1 and
// N3). Two connections, ordered by lock waits read from pg_stat_activity
// (never by timing): a tenant admin's clearance set on a plain user races
// that user's promotion to the system tenant-admin role, in both orders, for
// (a) a promotion by INSERT and (b) one by raw UPDATE user_roles SET
// role_id (N1). No outcome may leave a tenant admin with levels a tenant
// set: whichever commits first, the user ends as a tenant admin at
// public/public. Promotion first: the set is refused 403
// target-is-tenant-admin. Set first: the set succeeds and the promotion
// resets it.
//
// Mutations:
//   - move the holdsSystemRole check in ClearanceStore.SetForTarget to before
//     the users FOR UPDATE lock (the pre-revision-9 shape): (a) and (b)
//     "promotion first" end as a tenant admin at internal/internal.
//   - remove FOR KEY SHARE from 043's auth_lock_user_tenant: (b) "promotion
//     first" ends at internal/internal (an UPDATE of role_id takes no lock
//     on users by itself).
//   - remove the reset from 043's trigger: every "set first" case ends at
//     internal/internal.
func TestAuthD98_ADG1_TenantClearancePromotionRace(t *testing.T) {
	e := newD98Env(t)
	tenant := e.newTenant()
	granter, tokA := e.tenantAdmin(tenant)
	e.setLevels(granter, "internal", "internal") // the granter may assign internal
	taRole := e.systemRoleID("tenant-admin")
	userRole := e.systemRoleID("user")
	platform := store.WithPlatformScope(context.Background())

	promotions := []struct {
		name string
		prep func(u uuid.UUID)
		sql  string
		args func(u uuid.UUID) []any
	}{
		{"insert", func(uuid.UUID) {},
			`INSERT INTO user_roles (user_id, role_id) VALUES ($1, $2)`,
			func(u uuid.UUID) []any { return []any{u, taRole} }},
		{"update_role_id", func(u uuid.UUID) { e.grantDirect(u, userRole) },
			`UPDATE user_roles SET role_id = $2 WHERE user_id = $1 AND role_id = $3`,
			func(u uuid.UUID) []any { return []any{u, taRole, userRole} }},
	}

	violations := 0
	for _, p := range promotions {
		for _, promotionFirst := range []bool{true, false} {
			order := "set_first"
			if promotionFirst {
				order = "promotion_first"
			}
			t.Run(p.name+"/"+order, func(t *testing.T) {
				e := e.sub(t)
				target := e.newUser(tenant)
				p.prep(target)
				e.setLevels(target, "public", "public") // a clearance row exists, for the barrier
				epochBefore := e.epoch(target)
				path := "/v1/tenant/users/" + target.String() + "/clearance"
				body := levelsBody("internal", "internal")

				var rec *httptest.ResponseRecorder
				if promotionFirst {
					// The promotion is in, uncommitted, holding its locks.
					x := e.beginApp(platform)
					if _, err := x.tx.Exec(context.Background(), p.sql, p.args(target)...); err != nil {
						t.Fatalf("promotion: %v", err)
					}
					done, r := e.goDo(http.MethodPut, path, tokA, body)
					if !e.waitBlockedBy(x.pid, done) {
						t.Logf("the set did not wait on the promotion's locks")
					}
					if err := x.end(true); err != nil {
						t.Fatalf("commit promotion: %v", err)
					}
					waitDone(t, "clearance set", done)
					rec = *r
					if rec.Code != http.StatusForbidden || problemTitle(rec) != "target-is-tenant-admin" {
						t.Errorf("promotion first: set status %d title %q, want 403 target-is-tenant-admin; body %s",
							rec.Code, problemTitle(rec), rec.Body.String())
					}
				} else {
					// The set holds the users lock and is paused at the barrier.
					bar := e.barrier(target)
					done, r := e.goDo(http.MethodPut, path, tokA, body)
					if !e.waitBlockedBy(bar.pid, done) {
						t.Fatalf("the set never reached the barrier: status %d %s", (*r).Code, (*r).Body.String())
					}
					x := e.beginApp(platform)
					pdone, perr := goExec(x, p.sql, p.args(target)...)
					if !e.waitPidBlocked(x.pid, pdone) {
						t.Logf("the promotion did not wait on the set's locks")
					}
					if err := bar.end(false); err != nil {
						t.Fatalf("release barrier: %v", err)
					}
					waitDone(t, "clearance set", done)
					waitDone(t, "promotion", pdone)
					if *perr != nil {
						t.Fatalf("promotion: %v", *perr)
					}
					if err := x.end(true); err != nil {
						t.Fatalf("commit promotion: %v", err)
					}
					rec = *r
					if rec.Code != http.StatusOK {
						t.Errorf("set first: set status %d, want 200 (it was ordered first); body %s", rec.Code, rec.Body.String())
					}
				}

				if !e.directlyHoldsTenantAdmin(target) {
					t.Fatalf("the promotion did not land")
				}
				if c, m := e.levels(target); c != "public" || m != "public" {
					violations++
					t.Errorf("AD-G1 tenant_clearance_promotion_race: tenant admin left at %s/%s after a tenant set, want public/public", c, m)
				}
				if got := e.epoch(target); got <= epochBefore {
					t.Errorf("epoch %d -> %d, want a rise from the promotion", epochBefore, got)
				}
			})
		}
	}

	// Positive control: with no promotion, the same set on a plain user is
	// accepted and stored, so the refusals above are the rule, not a broken
	// request.
	plain := e.newUser(tenant)
	if rec := e.do(http.MethodPut, "/v1/tenant/users/"+plain.String()+"/clearance", tokA, levelsBody("internal", "internal")); rec.Code != http.StatusOK {
		t.Fatalf("positive control: status %d body %s", rec.Code, rec.Body.String())
	}
	e.wantLevels("positive control", plain, "internal", "internal")
	if violations != 0 {
		t.Errorf("AD-G1 tenant_clearance_promotion_race: %d outcomes left a tenant admin with tenant-set levels, threshold 0", violations)
	}
}

// tenant_clearance_promotion_race, platform mirror (annex section 2; review
// N3). A demotion (DELETE of the direct tenant-admin row, as auth_app under
// platform scope) races a platform clearance set that lowers the target's
// max_assignable_level, in both orders. The outcome must equal one of the
// sequential orders, with no lost epoch rise:
//   - set first (N3's expected result, "set, then demote"): the set is 200,
//     the levels persist at the set's internal/public (demotion does not
//     reset), and the epoch rose twice (the lowering, then the removal).
//   - demotion first: the set is refused 403 target-refused (the target no
//     longer holds tenant-admin under the lock), the levels stay
//     internal/internal, and the epoch rose once (the removal).
//
// Mutations:
//   - remove FOR KEY SHARE from 043's auth_user_roles_epoch_trigger: in
//     "demotion first" the set does not wait on the users row, still sees
//     the uncommitted row, and is accepted (200 on a demoted user).
//   - move the holdsSystemRole check in SetForTarget to before the users
//     lock: "demotion first" is accepted.
//   - drop the lowering bump in SetForTarget: "set first" epoch is one short.
func TestAuthD98_ADG1_PlatformClearanceDemotionRace(t *testing.T) {
	e := newD98Env(t)
	tenant := e.newTenant()
	_, superTok := e.superadmin()
	taRole := e.systemRoleID("tenant-admin")
	platform := store.WithPlatformScope(context.Background())
	demote := `DELETE FROM user_roles WHERE user_id = $1 AND role_id = $2`

	for _, demotionFirst := range []bool{true, false} {
		order := "set_first"
		if demotionFirst {
			order = "demotion_first"
		}
		t.Run(order, func(t *testing.T) {
			e := e.sub(t)
			target, _ := e.tenantAdmin(tenant)
			e.setLevels(target, "internal", "internal")
			epochBefore := e.epoch(target)
			path := "/v1/admin/users/" + target.String() + "/ingestion-clearance"
			body := levelsBody("internal", "public") // a lowering: one epoch rise

			var rec *httptest.ResponseRecorder
			if demotionFirst {
				x := e.beginApp(platform)
				if _, err := x.tx.Exec(context.Background(), demote, target, taRole); err != nil {
					t.Fatalf("demotion: %v", err)
				}
				done, r := e.goDo(http.MethodPut, path, superTok, body)
				if !e.waitBlockedBy(x.pid, done) {
					t.Logf("the set did not wait on the demotion's locks")
				}
				if err := x.end(true); err != nil {
					t.Fatalf("commit demotion: %v", err)
				}
				waitDone(t, "platform set", done)
				rec = *r
				if rec.Code != http.StatusForbidden || problemTitle(rec) != "target-refused" {
					t.Errorf("demotion first: set status %d title %q, want 403 target-refused; body %s",
						rec.Code, problemTitle(rec), rec.Body.String())
				}
				e.wantLevels("demotion first", target, "internal", "internal")
				e.wantEpoch("demotion first (one rise: the removal)", target, epochBefore+1)
			} else {
				bar := e.barrier(target)
				done, r := e.goDo(http.MethodPut, path, superTok, body)
				if !e.waitBlockedBy(bar.pid, done) {
					t.Fatalf("the set never reached the barrier: status %d %s", (*r).Code, (*r).Body.String())
				}
				x := e.beginApp(platform)
				pdone, perr := goExec(x, demote, target, taRole)
				if !e.waitPidBlocked(x.pid, pdone) {
					t.Logf("the demotion did not wait on the set's locks")
				}
				if err := bar.end(false); err != nil {
					t.Fatalf("release barrier: %v", err)
				}
				waitDone(t, "platform set", done)
				waitDone(t, "demotion", pdone)
				if *perr != nil {
					t.Fatalf("demotion: %v", *perr)
				}
				if err := x.end(true); err != nil {
					t.Fatalf("commit demotion: %v", err)
				}
				rec = *r
				if rec.Code != http.StatusOK {
					t.Errorf("set first: set status %d, want 200; body %s", rec.Code, rec.Body.String())
				}
				// N3: the levels persist and the epoch rises.
				e.wantLevels("set first (N3)", target, "internal", "public")
				e.wantEpoch("set first (two rises: lowering, then removal)", target, epochBefore+2)
			}
			if e.directlyHoldsTenantAdmin(target) {
				t.Errorf("the demotion did not land")
			}
		})
	}

	// Positive control: an undisturbed tenant admin takes the same set.
	ctl, _ := e.tenantAdmin(tenant)
	e.setLevels(ctl, "internal", "internal")
	if rec := e.do(http.MethodPut, "/v1/admin/users/"+ctl.String()+"/ingestion-clearance", superTok, levelsBody("internal", "public")); rec.Code != http.StatusOK {
		t.Fatalf("positive control: status %d body %s", rec.Code, rec.Body.String())
	}
	e.wantLevels("positive control", ctl, "internal", "public")
}

// --- tenant_admin_promotion_resets_levels -----------------------------------

// tenant_admin_promotion_resets_levels (annex section 2, plan C1, review N4
// and the info note on the unreadable-user control). Each case runs as
// auth_app unless it names another role, starts from a user at
// internal/internal, and has a positive control that does not reset.
//
// Mutations:
//   - remove the INSERT ... ON CONFLICT reset from 043's trigger (or drop the
//     trigger): every reset case fails, including admin AssignRole.
//   - drop the audit metadata in AdminUserHandler.AssignRole (or make
//     AssignToUserAuditingReset return nil): admin_assign_role fails on the
//     audit entry.
//   - match the role by name instead of ID in the trigger: the tenant-owned
//     row case resets.
//   - drop the OLD-row branch (N4) of the trigger: update_off_tenant_admin
//     fails on the epoch.
//   - make auth_lock_user_tenant not raise on an unreadable user: the
//     unreadable-user case succeeds.
func TestAuthD98_ADG1_TenantAdminPromotionResetsLevels(t *testing.T) {
	e := newD98Env(t)
	ctx := context.Background()
	tenant := e.newTenant()
	granter, tokA := e.tenantAdmin(tenant)
	e.setLevels(granter, "internal", "internal")
	_, superTok := e.superadmin()
	taRole := e.systemRoleID("tenant-admin")
	userRole := e.systemRoleID("user")
	deptRole := e.systemRoleID("department-admin")
	platform := store.WithPlatformScope(ctx)
	inTenant := store.WithTenant(ctx, tenant)

	// fresh is a plain user of tenant at internal/internal.
	fresh := func(e *d98Env) (uuid.UUID, int64) {
		u := e.newUser(tenant)
		e.setLevels(u, "internal", "internal")
		return u, e.epoch(u)
	}
	assign := func(e *d98Env, u, role uuid.UUID) *httptest.ResponseRecorder {
		return e.do(http.MethodPost, "/v1/admin/users/"+u.String()+"/roles", superTok, map[string]any{"role_id": role})
	}

	t.Run("admin_assign_role_platform_scope", func(t *testing.T) {
		e := e.sub(t)
		u, ep := fresh(e)
		// Positive control: another role changes nothing and records no reset.
		if rec := assign(e, u, userRole); rec.Code != http.StatusNoContent {
			t.Fatalf("control assign: status %d body %s", rec.Code, rec.Body.String())
		}
		e.wantUntouched("control: system user role", u, "internal", "internal", ep)
		if rec := assign(e, u, taRole); rec.Code != http.StatusNoContent {
			t.Fatalf("assign tenant-admin: status %d body %s", rec.Code, rec.Body.String())
		}
		e.wantReset("admin AssignRole tenant-admin", u, ep)
		audits := e.roleAssignedAudits(u)
		if len(audits) != 2 {
			t.Fatalf("want 2 role_assigned audit entries, got %d: %v", len(audits), audits)
		}
		if _, ok := audits[0]["clearance_reset_from"]; ok {
			t.Errorf("control entry records a reset: %v", audits[0])
		}
		got := audits[1]
		if got["clearance_reset_from"] != "internal" || got["max_assignable_reset_from"] != "internal" {
			t.Errorf("tenant-admin entry: clearance_reset_from=%v max_assignable_reset_from=%v, want internal/internal; entry %v",
				got["clearance_reset_from"], got["max_assignable_reset_from"], got)
		}
		if got["role_id"] != taRole.String() {
			t.Errorf("tenant-admin entry role_id = %v, want %s", got["role_id"], taRole)
		}
	})

	for _, sc := range []struct {
		name string
		ctx  context.Context
	}{{"raw_insert_platform_scope", platform}, {"raw_insert_target_tenant_scope", inTenant}} {
		t.Run(sc.name, func(t *testing.T) {
			e := e.sub(t)
			u, ep := fresh(e)
			e.mustAppExec("control insert", sc.ctx, `INSERT INTO user_roles (user_id, role_id) VALUES ($1, $2)`, u, userRole)
			e.wantUntouched("control: system user role", u, "internal", "internal", ep)
			e.mustAppExec("insert tenant-admin", sc.ctx, `INSERT INTO user_roles (user_id, role_id) VALUES ($1, $2)`, u, taRole)
			e.wantReset(sc.name, u, ep)
		})
	}

	t.Run("raw_update_role_id_to_tenant_admin", func(t *testing.T) {
		e := e.sub(t)
		u, ep := fresh(e)
		e.grantDirect(u, userRole)
		// Positive control: an UPDATE between two other roles.
		e.mustAppExec("control update", platform, `UPDATE user_roles SET role_id = $3 WHERE user_id = $1 AND role_id = $2`, u, userRole, deptRole)
		e.wantUntouched("control: user -> department-admin", u, "internal", "internal", ep)
		e.mustAppExec("update to tenant-admin", platform, `UPDATE user_roles SET role_id = $3 WHERE user_id = $1 AND role_id = $2`, u, deptRole, taRole)
		e.wantReset("UPDATE user_roles SET role_id = tenant-admin", u, ep)
	})

	t.Run("bootstrap_sql_patterns", func(t *testing.T) {
		e := e.sub(t)
		owner, err := pgxpool.New(ctx, mustEnv("TEST_OWNER_DATABASE_URL", "postgres://authuser:test@localhost:15432/authtest?sslmode=disable"))
		if err != nil {
			t.Fatalf("connect owner: %v", err)
		}
		t.Cleanup(owner.Close)
		var ownerSuper, ownerBypass bool
		if err := owner.QueryRow(ctx, `SELECT rolsuper, rolbypassrls FROM pg_roles WHERE rolname = current_user`).Scan(&ownerSuper, &ownerBypass); err != nil || ownerSuper || ownerBypass {
			t.Fatalf("TEST_OWNER_DATABASE_URL must be the non-superuser owner (super=%v bypass=%v err=%v)", ownerSuper, ownerBypass, err)
		}
		emailOf := func(u uuid.UUID) string {
			var em string
			if err := e.seed.QueryRow(ctx, `SELECT email FROM users WHERE id = $1`, u).Scan(&em); err != nil {
				t.Fatalf("read email: %v", err)
			}
			return em
		}
		// The two write statements, as in services/auth-service/scripts/
		// seed-admin.sh and scripts/VeridexAuthOps.psm1
		// (Get-VxSuperadminCreateSql), with psql's :'tenant_id' and
		// :'admin_email' as $1 and $2 (the ops pattern's password_hash guard
		// dropped). names is the r.name IN list.
		patterns := []struct{ name, sql string }{
			{"seed-admin.sh", `INSERT INTO user_roles (user_id, role_id)
SELECT u.id, r.id
FROM users u, roles r
WHERE u.tenant_id = $1
  AND u.email = $2
  AND r.name IN (%s)
ON CONFLICT (user_id, role_id) DO NOTHING`},
			{"VeridexAuthOps.psm1", `INSERT INTO user_roles (user_id, role_id)
SELECT u.id, r.id FROM users u JOIN roles r ON r.tenant_id = u.tenant_id
WHERE u.tenant_id = $1 AND u.email = $2
  AND r.name IN (%s)
ON CONFLICT (user_id, role_id) DO NOTHING`},
		}
		run := func(pool *pgxpool.Pool, scope bool, sql string, u uuid.UUID) error {
			tx, err := pool.Begin(ctx)
			if err != nil {
				return err
			}
			defer tx.Rollback(ctx) //nolint:errcheck
			if scope {
				if _, err := tx.Exec(ctx, `SELECT set_config('app.platform_scope', 'all', true)`); err != nil {
					return err
				}
			}
			if _, err := tx.Exec(ctx, sql, systemTenantID, emailOf(u)); err != nil {
				return err
			}
			return tx.Commit(ctx)
		}
		for _, p := range patterns {
			for _, as := range []struct {
				name  string
				pool  *pgxpool.Pool
				scope bool
			}{{"owner_platform_scope", owner, true}, {"superuser", e.seed, false}} {
				// A System-tenant user, as the scripts bootstrap.
				u := e.newUser(systemTenantID)
				e.setLevels(u, "internal", "internal")
				ep := e.epoch(u)
				what := p.name + " as " + as.name
				if err := run(as.pool, as.scope, fmt.Sprintf(p.sql, `'superadmin'`), u); err != nil {
					t.Fatalf("%s control (superadmin only): %v", what, err)
				}
				e.wantUntouched(what+" control: superadmin only", u, "internal", "internal", ep)
				if err := run(as.pool, as.scope, fmt.Sprintf(p.sql, `'superadmin', 'tenant-admin'`), u); err != nil {
					t.Fatalf("%s: %v", what, err)
				}
				if !e.directlyHoldsTenantAdmin(u) {
					t.Fatalf("%s: tenant-admin not assigned", what)
				}
				e.wantReset(what, u, ep)
			}
			// The owner with no scope: under FORCE RLS the write must be
			// refused or reset, never a promotion that keeps the levels.
			u := e.newUser(systemTenantID)
			e.setLevels(u, "internal", "internal")
			ep := e.epoch(u)
			err := run(owner, false, fmt.Sprintf(p.sql, `'superadmin', 'tenant-admin'`), u)
			switch {
			case err != nil:
				t.Logf("%s as owner without scope: refused (%v)", p.name, err)
				e.wantUntouched(p.name+" owner without scope (refused)", u, "internal", "internal", ep)
			case e.directlyHoldsTenantAdmin(u):
				e.wantReset(p.name+" owner without scope", u, ep)
			}
		}
	})

	t.Run("remove_then_readd_resets_again", func(t *testing.T) {
		e := e.sub(t)
		u, ep := fresh(e)
		if rec := assign(e, u, taRole); rec.Code != http.StatusNoContent {
			t.Fatalf("assign: %d %s", rec.Code, rec.Body.String())
		}
		e.wantReset("first promotion", u, ep)
		// The platform path sets the tenant admin's levels.
		if rec := e.do(http.MethodPut, "/v1/admin/users/"+u.String()+"/ingestion-clearance", superTok, levelsBody("internal", "internal")); rec.Code != http.StatusOK {
			t.Fatalf("platform set: %d %s", rec.Code, rec.Body.String())
		}
		ep = e.epoch(u)
		if rec := e.do(http.MethodDelete, "/v1/admin/users/"+u.String()+"/roles/"+taRole.String(), superTok, nil); rec.Code != http.StatusNoContent {
			t.Fatalf("remove: %d %s", rec.Code, rec.Body.String())
		}
		// Demotion does not reset (N3) but raises the epoch.
		e.wantUntouched("after removal", u, "internal", "internal", ep+1)
		ep = e.epoch(u)
		if rec := assign(e, u, taRole); rec.Code != http.StatusNoContent {
			t.Fatalf("re-add: %d %s", rec.Code, rec.Body.String())
		}
		e.wantReset("re-add", u, ep)
	})

	t.Run("reassign_held_role_no_change", func(t *testing.T) {
		e := e.sub(t)
		u, _ := e.tenantAdmin(tenant)
		if rec := e.do(http.MethodPut, "/v1/admin/users/"+u.String()+"/ingestion-clearance", superTok, levelsBody("internal", "internal")); rec.Code != http.StatusOK {
			t.Fatalf("platform set: %d %s", rec.Code, rec.Body.String())
		}
		ep := e.epoch(u)
		if rec := assign(e, u, taRole); rec.Code != http.StatusNoContent {
			t.Fatalf("re-assign: %d %s", rec.Code, rec.Body.String())
		}
		e.wantUntouched("admin re-assign of a held tenant-admin", u, "internal", "internal", ep)
		audits := e.roleAssignedAudits(u)
		if len(audits) != 1 {
			t.Fatalf("want 1 role_assigned audit entry, got %d", len(audits))
		}
		if _, ok := audits[0]["clearance_reset_from"]; ok {
			t.Errorf("a no-op re-assign recorded a reset: %v", audits[0])
		}
		e.mustAppExec("raw re-insert", platform, `INSERT INTO user_roles (user_id, role_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, u, taRole)
		e.wantUntouched("raw ON CONFLICT DO NOTHING re-insert", u, "internal", "internal", ep)
		// Positive control: a new holder is reset by the same statement.
		v, vep := fresh(e)
		e.mustAppExec("raw insert new holder", platform, `INSERT INTO user_roles (user_id, role_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, v, taRole)
		e.wantReset("control: new holder", v, vep)
	})

	t.Run("tenant_owned_row_named_tenant_admin", func(t *testing.T) {
		e := e.sub(t)
		other := e.newTenant() // a tenant may own one row per name
		otherCtx := store.WithTenant(ctx, other)
		var ownRole uuid.UUID
		if err := e.seed.QueryRow(ctx,
			`INSERT INTO roles (tenant_id, name, description) VALUES ($1, 'tenant-admin', 'AUTH-D98 rev9 gate fixture') RETURNING id`,
			other).Scan(&ownRole); err != nil {
			t.Fatalf("seed tenant-owned row: %v", err)
		}
		u := e.newUser(other)
		e.setLevels(u, "internal", "internal")
		ep := e.epoch(u)
		e.mustAppExec("insert tenant-owned tenant-admin", otherCtx, `INSERT INTO user_roles (user_id, role_id) VALUES ($1, $2)`, u, ownRole)
		e.wantUntouched("tenant-owned row named tenant-admin", u, "internal", "internal", ep)
		// Positive control: the system row, same user, same scope.
		e.mustAppExec("insert system tenant-admin", otherCtx, `INSERT INTO user_roles (user_id, role_id) VALUES ($1, $2)`, u, taRole)
		e.wantReset("control: system tenant-admin", u, ep)
	})

	t.Run("group_held_tenant_admin", func(t *testing.T) {
		e := e.sub(t)
		u, ep := fresh(e)
		var group uuid.UUID
		if err := e.seed.QueryRow(ctx,
			`INSERT INTO groups (tenant_id, name) VALUES ($1, $2) RETURNING id`, tenant, "d98-rev9-"+uuid.NewString()).Scan(&group); err != nil {
			t.Fatalf("seed group: %v", err)
		}
		e.exec(`INSERT INTO group_roles (group_id, role_id) VALUES ($1, $2)`, group, taRole)
		e.exec(`INSERT INTO group_members (group_id, user_id, tenant_id) VALUES ($1, $2, $3)`, group, u, tenant)
		e.wantUntouched("group-held tenant-admin", u, "internal", "internal", ep)
		// Still not treated as a tenant admin by the clearance rules: the
		// tenant endpoint may set the user, the platform endpoint may not.
		if rec := e.do(http.MethodPut, "/v1/tenant/users/"+u.String()+"/clearance", tokA, levelsBody("internal", "public")); rec.Code != http.StatusOK {
			t.Errorf("tenant set on a group-held tenant-admin: status %d title %q, want 200", rec.Code, problemTitle(rec))
		}
		if rec := e.do(http.MethodPut, "/v1/admin/users/"+u.String()+"/ingestion-clearance", superTok, levelsBody("internal", "internal")); rec.Code != http.StatusForbidden || problemTitle(rec) != "target-refused" {
			t.Errorf("platform set on a group-held tenant-admin: status %d title %q, want 403 target-refused", rec.Code, problemTitle(rec))
		}
		e.wantLevels("after the two sets", u, "internal", "public")
		// Positive control: a direct grant is a promotion, and flips both rules.
		ep = e.epoch(u)
		e.mustAppExec("direct grant", platform, `INSERT INTO user_roles (user_id, role_id) VALUES ($1, $2)`, u, taRole)
		e.wantReset("control: direct grant", u, ep)
		if rec := e.do(http.MethodPut, "/v1/tenant/users/"+u.String()+"/clearance", tokA, levelsBody("internal", "public")); rec.Code != http.StatusForbidden {
			t.Errorf("control: tenant set on a direct tenant admin: status %d, want 403", rec.Code)
		}
		if rec := e.do(http.MethodPut, "/v1/admin/users/"+u.String()+"/ingestion-clearance", superTok, levelsBody("internal", "internal")); rec.Code != http.StatusOK {
			t.Errorf("control: platform set on a direct tenant admin: status %d %s, want 200", rec.Code, rec.Body.String())
		}
	})

	t.Run("unreadable_user_fails", func(t *testing.T) {
		e := e.sub(t)
		otherTenant := e.newTenant()
		u := e.newUser(otherTenant) // not readable under tenant's scope
		e.setLevels(u, "internal", "internal")
		ep := e.epoch(u)
		// As production runs it: refused, nothing changes.
		if err := e.appExec(inTenant, `INSERT INTO user_roles (user_id, role_id) VALUES ($1, $2)`, u, taRole); err == nil {
			t.Errorf("assigning tenant-admin to a user unreadable in scope succeeded")
		}
		if e.directlyHoldsTenantAdmin(u) {
			t.Errorf("unreadable user now holds tenant-admin")
		}
		e.wantUntouched("unreadable user", u, "internal", "internal", ep)

		// Isolation: user_roles RLS and the trigger read users under the
		// same policies, so the refusal above alone does not show which one
		// refused. In a rolled-back superuser transaction, a permissive
		// policy opens user_roles to auth_app; then, as auth_app (SET LOCAL
		// ROLE, so FORCE RLS on users still applies) under tenant's scope:
		//   1. another role for the unreadable user is admitted (the policy
		//      really lets the row past user_roles RLS, and an unrelated
		//      assignment never reaches the user read, N4);
		//   2. tenant-admin for the same user fails with the trigger's error;
		//   3. with only that trigger disabled, the same insert succeeds.
		tryAsApp := func(disableTrigger bool, role uuid.UUID) error {
			tx, err := e.seed.Begin(ctx)
			if err != nil {
				t.Fatalf("begin: %v", err)
			}
			defer tx.Rollback(ctx) //nolint:errcheck // always rolled back
			stmts := []string{`CREATE POLICY d98_rev9_gate_open ON user_roles TO auth_app USING (true) WITH CHECK (true)`}
			if disableTrigger {
				stmts = append(stmts, `ALTER TABLE user_roles DISABLE TRIGGER trg_user_roles_tenant_admin_reset`)
			}
			stmts = append(stmts, `SET LOCAL ROLE auth_app`)
			for _, s := range stmts {
				if _, err := tx.Exec(ctx, s); err != nil {
					t.Fatalf("%s: %v", s, err)
				}
			}
			if _, err := tx.Exec(ctx, `SELECT set_config('app.current_tenant_id', $1, true), set_config('app.platform_scope', '', true)`, tenant.String()); err != nil {
				t.Fatalf("scope: %v", err)
			}
			var who string
			var visible bool
			if err := tx.QueryRow(ctx, `SELECT current_user, EXISTS (SELECT 1 FROM users WHERE id = $1)`, u).Scan(&who, &visible); err != nil {
				t.Fatalf("read role: %v", err)
			}
			if who != "auth_app" || visible {
				t.Fatalf("isolation setup: current_user %q, user visible %v; want auth_app and not visible", who, visible)
			}
			_, err = tx.Exec(ctx, `INSERT INTO user_roles (user_id, role_id) VALUES ($1, $2)`, u, role)
			return err
		}
		if err := tryAsApp(false, userRole); err != nil {
			t.Errorf("isolation 1: the opened policy did not admit an unrelated role: %v", err)
		}
		err := tryAsApp(false, taRole)
		if err == nil || !strings.Contains(err.Error(), "is not readable in this scope") {
			t.Errorf("isolation 2: want the trigger's 'is not readable in this scope' error, got %v", err)
		}
		if err := tryAsApp(true, taRole); err != nil {
			t.Errorf("isolation 3: with the trigger disabled the insert still failed (%v), so something other than the trigger refuses", err)
		}
		e.wantUntouched("after the rolled-back isolation", u, "internal", "internal", ep)
		if e.directlyHoldsTenantAdmin(u) {
			t.Errorf("a rolled-back isolation insert persisted")
		}
	})

	t.Run("update_off_tenant_admin_raises_old_holder_epoch", func(t *testing.T) {
		e := e.sub(t)
		u, _ := e.tenantAdmin(tenant)
		e.setLevels(u, "internal", "internal")
		ep := e.epoch(u)
		e.mustAppExec("move off tenant-admin", platform, `UPDATE user_roles SET role_id = $3 WHERE user_id = $1 AND role_id = $2`, u, taRole, userRole)
		e.wantUntouched("role_id moved off tenant-admin (levels kept, epoch +1)", u, "internal", "internal", ep+1)
		if e.directlyHoldsTenantAdmin(u) {
			t.Errorf("still holds tenant-admin")
		}
		// The row moving to another user: the old holder rises, the new one
		// is reset.
		old, _ := e.tenantAdmin(tenant)
		e.setLevels(old, "internal", "internal")
		oldEp := e.epoch(old)
		nu, nuEp := fresh(e)
		e.mustAppExec("move to another user", platform, `UPDATE user_roles SET user_id = $2 WHERE user_id = $1 AND role_id = $3`, old, nu, taRole)
		e.wantUntouched("old holder after user_id move", old, "internal", "internal", oldEp+1)
		e.wantReset("new holder after user_id move", nu, nuEp)
		// Positive control: moving a non-tenant-admin row raises nothing.
		w, wep := fresh(e)
		e.grantDirect(w, userRole)
		e.mustAppExec("control move", platform, `UPDATE user_roles SET role_id = $3 WHERE user_id = $1 AND role_id = $2`, w, userRole, deptRole)
		e.wantUntouched("control: user -> department-admin", w, "internal", "internal", wep)
	})
}

// --- migration_043_resets_existing_tenant_admins -----------------------------

// migration_043_resets_existing_tenant_admins (annex section 2; review P2,
// N2). On a scratch database owned by the migration role (the non-superuser
// owner, TEST_OWNER_DATABASE_URL's role, which is under FORCE RLS), migrate
// to 42 as that role, seed a tenant admin at non-public levels, migrate to
// 43 as that role, and assert the tenant admin is at public/public with a
// risen epoch: at least one fixture row was reset. Positive control: a plain
// user at the same levels is untouched.
//
// Mutation: delete `SELECT set_config('app.platform_scope', 'all', true);`
// from 043: the owner's UPDATE matches 0 rows under FORCE RLS and the tenant
// admin stays at internal/internal. Deleting the one-time UPDATE fails the
// same way.
func TestAuthD98_ADG1_Migration043ResetsExistingTenantAdmins(t *testing.T) {
	ctx := context.Background()
	adminURL := mustEnv("TEST_DATABASE_ADMIN_URL", "postgres://postgres:postgres@localhost:15432/authtest?sslmode=disable")
	ownerBase := mustEnv("TEST_OWNER_DATABASE_URL", "postgres://authuser:test@localhost:15432/authtest?sslmode=disable")
	dbName := "authtest_d98m43_" + strings.ReplaceAll(uuid.NewString()[:8], "-", "")

	ou, err := url.Parse(ownerBase)
	if err != nil {
		t.Fatalf("parse TEST_OWNER_DATABASE_URL: %v", err)
	}
	ownerRole := ou.User.Username()
	ou.Path = "/" + dbName
	ownerURL := ou.String()

	admin, err := pgxpool.New(ctx, adminURL)
	if err != nil {
		t.Fatalf("connect admin: %v", err)
	}
	defer admin.Close()
	if _, err := admin.Exec(ctx, fmt.Sprintf(`CREATE DATABASE %s OWNER %s`, dbName, pgx.Identifier{ownerRole}.Sanitize())); err != nil {
		t.Fatalf("create scratch database: %v", err)
	}
	defer func() {
		_, _ = admin.Exec(context.Background(),
			`SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname = $1 AND pid <> pg_backend_pid()`, dbName)
		if _, err := admin.Exec(context.Background(), fmt.Sprintf(`DROP DATABASE IF EXISTS %s`, dbName)); err != nil {
			t.Logf("cleanup: drop %s: %v", dbName, err)
		}
	}()

	au, err := url.Parse(mustEnv("TEST_DATABASE_SCRATCH_BASE", "postgres://postgres:postgres@localhost:15432/"))
	if err != nil {
		t.Fatalf("parse TEST_DATABASE_SCRATCH_BASE: %v", err)
	}
	au.Path = "/" + dbName
	au.RawQuery = "sslmode=disable"
	su, err := pgxpool.New(ctx, au.String())
	if err != nil {
		t.Fatalf("connect scratch as superuser: %v", err)
	}
	defer su.Close()
	if _, err := su.Exec(ctx, fmt.Sprintf(`ALTER SCHEMA public OWNER TO %s`, pgx.Identifier{ownerRole}.Sanitize())); err != nil {
		t.Fatalf("schema owner: %v", err)
	}

	op, err := pgxpool.New(ctx, ownerURL)
	if err != nil {
		t.Fatalf("connect scratch as owner: %v", err)
	}
	defer op.Close()
	var super, bypass bool
	if err := op.QueryRow(ctx, `SELECT rolsuper, rolbypassrls FROM pg_roles WHERE rolname = current_user`).Scan(&super, &bypass); err != nil {
		t.Fatalf("read owner role: %v", err)
	}
	if super || bypass {
		t.Fatalf("the migration role must be a non-superuser NOBYPASSRLS owner (super=%v bypass=%v)", super, bypass)
	}

	m, err := migrate.New("file://../../migrations", ownerURL)
	if err != nil {
		t.Fatalf("create migrator: %v", err)
	}
	defer m.Close()
	const before043, v043 = 42, 43
	if err := m.Migrate(before043); err != nil {
		t.Fatalf("migrate to %d as %s: %v", before043, ownerRole, err)
	}

	// Fixtures, as the superuser (RLS is not what is under test here).
	tenant := uuid.New()
	mustSU := func(sql string, args ...any) {
		t.Helper()
		if _, err := su.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("seed %q: %v", sql, err)
		}
	}
	mustSU(`INSERT INTO tenants (id, name, slug) VALUES ($1, 'd98 m43', $2)`, tenant, "d98-m43-"+tenant.String())
	newUser := func() uuid.UUID {
		id := uuid.New()
		mustSU(`INSERT INTO users (id, tenant_id, email, password_hash, display_name, status) VALUES ($1, $2, $3, 'x', 'd98 m43', 'active')`,
			id, tenant, "d98-m43-"+id.String()+"@example.com")
		mustSU(`INSERT INTO user_clearances (user_id, tenant_id, clearance_level, max_assignable_level, revocation_epoch) VALUES ($1, $2, 'internal', 'internal', 3)`, id, tenant)
		return id
	}
	ta, plain := newUser(), newUser()
	mustSU(`INSERT INTO user_roles (user_id, role_id)
	        SELECT $1, id FROM roles WHERE tenant_id = '00000000-0000-0000-0000-000000000000' AND is_system AND name = 'tenant-admin'`, ta)

	if err := m.Migrate(v043); err != nil {
		t.Fatalf("migrate to %d as %s: %v", v043, ownerRole, err)
	}

	read := func(u uuid.UUID) (string, string, int64) {
		var c, mx string
		var ep int64
		if err := su.QueryRow(ctx, `SELECT clearance_level, max_assignable_level, revocation_epoch FROM user_clearances WHERE user_id = $1`, u).Scan(&c, &mx, &ep); err != nil {
			t.Fatalf("read levels: %v", err)
		}
		return c, mx, ep
	}
	reset := 0
	if c, mx, ep := read(ta); c != "public" || mx != "public" || ep != 4 {
		t.Errorf("tenant admin after 043: %s/%s epoch %d, want public/public epoch 4", c, mx, ep)
	} else {
		reset++
	}
	if c, mx, ep := read(plain); c != "internal" || mx != "internal" || ep != 3 {
		t.Errorf("positive control: plain user after 043: %s/%s epoch %d, want internal/internal epoch 3", c, mx, ep)
	}
	if reset < 1 {
		t.Errorf("migration_043_resets_existing_tenant_admins: %d fixture rows reset, want at least 1", reset)
	}
	var version uint
	if v, dirty, err := m.Version(); err != nil || dirty {
		t.Fatalf("migration version: %v dirty=%v", err, dirty)
	} else {
		version = v
	}
	if version != v043 {
		t.Errorf("version = %d, want %d", version, v043)
	}
}
