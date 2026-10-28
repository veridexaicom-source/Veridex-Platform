//go:build integration

// AUTH-ROLE-1 protected gate AR-G3: a suspension never ends rolled back by
// a deadlock, and migration 044's function bodies match. Thresholds: 0
// failed suspensions in 20 runs per pair; 100% of bodies match.
//
// Plan cases (docs/evidence/auth-role-1/plan.md revision 3):
//
//   - suspension_deadlock
//   - ensure_state_changed_after_retry (carried item AR-Q15/AR-C5)
//   - migration_044_function_bodies
//
// Every suspension and every bulk writer runs as auth_app; the superuser
// pool only seeds fixtures, holds barriers (rows locked FOR UPDATE, so a
// transaction can be paused while it holds its earlier locks) and reads
// back. Interleavings are ordered by lock waits read from
// pg_blocking_pids, never by timing. Written by the independent gate-test
// implementer (see auth_role1_env_integration_test.go).
package service_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/service"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

const arRunsPerPair = 20

// arSuspFixture is one tenant with three users (u[0] and u[1] in a
// department, all three holding a tenant role, all with a clearance row and
// u[2] with an access_token_cutoffs row, so barriers have rows to lock).
type arSuspFixture struct {
	tenant, dept, role uuid.UUID
	u                  []uuid.UUID
	epochs             []int64
}

func (a *arEnv) suspensionFixture() arSuspFixture {
	a.t.Helper()
	f := arSuspFixture{tenant: a.newTenant()}
	f.dept = a.newDepartment(f.tenant)
	f.role = a.legacyRole(f.tenant, "ar-g3-"+uuid.NewString()[:8], false)
	for i := 0; i < 3; i++ {
		// No password: these users never log in, and a bcrypt hash per
		// fixture would dominate the run time.
		u := uuid.New()
		a.exec(`INSERT INTO users (id, tenant_id, email, password_hash, display_name, status) VALUES ($1, $2, $3, 'x', 'AR-G3 user', 'active')`,
			u, f.tenant, "ar-g3-"+u.String()+"@example.com")
		f.u = append(f.u, u)
		a.grantDirect(u, f.role)
		a.setLevels(u, "public", "public")
	}
	a.exec(`UPDATE users SET department_id = $1 WHERE id = ANY($2)`, f.dept, f.u[:2])
	a.exec(`INSERT INTO access_token_cutoffs (user_id, tenant_id, cutoff_at, expires_at) VALUES ($1, $2, now() - interval '1 hour', now() + interval '1 hour')`, f.u[2], f.tenant)
	for _, u := range f.u {
		f.epochs = append(f.epochs, a.epoch(u))
	}
	return f
}

// lockRow holds one row FOR UPDATE on a superuser connection.
func (a *arEnv) lockRow(sql string, args ...any) *d98Tx {
	a.t.Helper()
	x := a.beginOn(a.seed, context.Background())
	var one int
	if err := x.tx.QueryRow(context.Background(), sql, args...).Scan(&one); err != nil {
		a.t.Fatalf("barrier %q: %v", sql, err)
	}
	return x
}

// blockedBy waits until some backend waits on a lock holder holds and
// returns its pid. ok is false if done closes first or the wait limit
// passes.
func (a *arEnv) blockedBy(holder int, done <-chan struct{}) (pid int, ok bool) {
	a.t.Helper()
	deadline := time.Now().Add(d98WaitLimit)
	for time.Now().Before(deadline) {
		err := a.seed.QueryRow(context.Background(),
			`SELECT pid FROM pg_stat_activity WHERE $1 = ANY (pg_blocking_pids(pid)) LIMIT 1`, holder).Scan(&pid)
		if err == nil {
			return pid, true
		}
		select {
		case <-done:
			return 0, false
		case <-time.After(5 * time.Millisecond):
		}
	}
	return 0, false
}

func isDeadlock(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "40P01"
}

func goRun(fn func() error) (<-chan struct{}, *error) {
	done := make(chan struct{})
	errp := new(error)
	go func() {
		defer close(done)
		*errp = fn()
	}()
	return done, errp
}

func (a *arEnv) tenantStatus(tenant uuid.UUID) string {
	a.t.Helper()
	var s string
	if err := a.seed.QueryRow(context.Background(), `SELECT status FROM tenants WHERE id = $1`, tenant).Scan(&s); err != nil {
		a.t.Fatalf("read tenant status: %v", err)
	}
	return s
}

func (a *arEnv) transitions(tenant uuid.UUID) []uuid.UUID {
	a.t.Helper()
	rows, err := a.seed.Query(context.Background(), `SELECT id FROM tenant_state_transitions WHERE tenant_id = $1 ORDER BY created_at`, tenant)
	if err != nil {
		a.t.Fatalf("read transitions: %v", err)
	}
	defer rows.Close()
	var out []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			a.t.Fatalf("scan: %v", err)
		}
		out = append(out, id)
	}
	return out
}

func (a *arEnv) deadlockCount() int64 {
	a.t.Helper()
	var n int64
	_ = a.seed.QueryRow(context.Background(), `SELECT pg_stat_force_next_flush()`).Scan(new(any))
	if err := a.seed.QueryRow(context.Background(), `SELECT deadlocks FROM pg_stat_database WHERE datname = current_database()`).Scan(&n); err != nil {
		a.t.Fatalf("read deadlocks: %v", err)
	}
	return n
}

// suspensionPaths are the two ways a tenant is suspended (R8): the
// lifecycle service's EnsureState, which runs TenantStateStore.
// TransitionAtomic, and TenantStore.Update (the admin tenant update).
func (a *arEnv) suspensionPaths(actor uuid.UUID) []struct {
	name    string
	suspend func(tenant uuid.UUID) error
} {
	states := service.NewTenantStateService(store.NewTenantStateStore(a.app), 30*24*time.Hour)
	platform := store.WithPlatformScope(context.Background())
	return []struct {
		name    string
		suspend func(tenant uuid.UUID) error
	}{
		{"TransitionAtomic", func(tn uuid.UUID) error {
			_, _, err := states.EnsureState(platform, tn, &model.TransitionTenantStateRequest{ToState: "suspended", Reason: "AR-G3"}, actor)
			return err
		}},
		{"TenantStore.Update", func(tn uuid.UUID) error {
			s := "suspended"
			_, err := a.tenants.Update(platform, tn, &model.UpdateTenantRequest{Status: &s})
			return err
		}},
	}
}

// wantSuspended asserts the suspension committed: the tenant is
// suspended, every user's epoch rose, and (TransitionAtomic) one
// transition row was written.
func (a *arEnv) wantSuspended(what, path string, f arSuspFixture) bool {
	a.t.Helper()
	ok := true
	if s := a.tenantStatus(f.tenant); s != "suspended" {
		a.t.Errorf("%s: tenant status %q after the suspension, want suspended", what, s)
		ok = false
	}
	for i, u := range f.u {
		if ep := a.epoch(u); ep <= f.epochs[i] {
			a.t.Errorf("%s: user %d epoch %d -> %d, want a rise", what, i, f.epochs[i], ep)
			ok = false
		}
	}
	if path == "TransitionAtomic" {
		if n := len(a.transitions(f.tenant)); n != 1 {
			a.t.Errorf("%s: %d transition rows, want 1", what, n)
			ok = false
		}
	}
	return ok
}

// suspension_deadlock (R7, R8). Each suspension path runs against each bulk
// writer (a clearance set, a department deletion, a role-delete cascade, a
// user deactivation), in both orders, arRunsPerPair times per pair:
//   - writer_first: the writer holds its locks uncommitted (an auth_app
//     transaction running the statements its store runs; the clearance set
//     is the real ClearanceStore.SetForTarget, paused by a barrier on the
//     target's clearance row after it locked the users row). The
//     suspension starts and is seen waiting on the writer
//     (pg_blocking_pids); then the writer commits.
//   - suspension_first: the suspension is paused by a barrier on an
//     access_token_cutoffs row, after its status update and epoch trigger
//     (it holds the tenant's users FOR KEY SHARE and their clearance rows);
//     the writer, through its real store or service path, starts and is
//     seen waiting on the suspension; then the barrier is released.
//
// The suspension always ends committed; a writer either commits or fails
// with a deadlock (40P01) only, which the plan accepts (R8).
//
// The forced_victim case makes the suspension the deadlock victim on
// purpose: a superuser transaction holds a clearance row the suspension's
// trigger needs, waits on the tenants row the suspension updated, and has a
// long deadlock_timeout so the suspension's backend detects the cycle and
// aborts first. R8's retry must then commit the suspension, once (one
// transition row, one epoch rise per user).
//
// Mutations:
//   - deadlockAttempts = 1 (or retryOnDeadlock returning the first error):
//     every forced_victim run fails.
//   - remove retryOnDeadlock from TenantStore.Update or from
//     TenantStateStore.TransitionAtomic: that path's forced_victim runs fail.
//   - 044's ORDER BY / FOR KEY SHARE are pinned by
//     migration_044_function_bodies below.
func TestAuthRole1_ARG3_SuspensionDeadlock(t *testing.T) {
	a := newAREnv(t)
	ctx := context.Background()
	actor, _ := a.superadmin()
	deadlocksBefore := a.deadlockCount()
	failed := map[string]int{}

	type writer struct {
		name string
		// held runs the writer's statements in x, uncommitted.
		held func(a *arEnv, x *d98Tx, f arSuspFixture) error
		// run is the writer's real store or service path.
		run func(a *arEnv, f arSuspFixture) error
	}
	writers := []writer{
		{"clearance_set", nil, func(a *arEnv, f arSuspFixture) error {
			_, err := a.clear.SetForTarget(store.WithTenant(ctx, f.tenant), f.u[0], "internal", "internal", nil, store.TargetNotTenantAdmin)
			return err
		}},
		{"department_deletion", func(a *arEnv, x *d98Tx, f arSuspFixture) error {
			if _, err := x.tx.Exec(ctx, `UPDATE users SET department_id = NULL WHERE department_id = $1`, f.dept); err != nil {
				return err
			}
			_, err := x.tx.Exec(ctx, `DELETE FROM departments WHERE id = $1`, f.dept)
			return err
		}, func(a *arEnv, f arSuspFixture) error {
			return store.NewDepartmentStore(a.app).Delete(store.WithTenant(ctx, f.tenant), f.dept)
		}},
		{"role_delete_cascade", func(a *arEnv, x *d98Tx, f arSuspFixture) error {
			_, err := x.tx.Exec(ctx, `DELETE FROM roles WHERE id = $1`, f.role)
			return err
		}, func(a *arEnv, f arSuspFixture) error {
			return a.roles.Delete(store.WithTenant(ctx, f.tenant), f.role)
		}},
		{"user_deactivation", func(a *arEnv, x *d98Tx, f arSuspFixture) error {
			_, err := x.tx.Exec(ctx, `UPDATE users SET status = 'inactive', updated_at = NOW() WHERE id = $1`, f.u[1])
			return err
		}, func(a *arEnv, f arSuspFixture) error {
			_, err := a.life.Deactivate(store.WithTenant(ctx, f.tenant), f.u[1], nil, service.SourceTenantAdmin)
			return err
		}},
	}

	for _, sp := range a.suspensionPaths(actor) {
		for _, w := range writers {
			for _, order := range []string{"writer_first", "suspension_first"} {
				sp, w, order := sp, w, order
				pair := sp.name + "/" + w.name + "/" + order
				t.Run(pair, func(t *testing.T) {
					a := a.sub(t)
					waited := 0
					for run := 0; run < arRunsPerPair; run++ {
						f := a.suspensionFixture()
						what := fmt.Sprintf("%s run %d", pair, run)
						var suspErr, writerErr error
						switch order {
						case "writer_first":
							var release func() error
							var holder int
							var wDone <-chan struct{}
							var wErr *error
							if w.held != nil {
								x := a.beginApp(store.WithTenant(ctx, f.tenant))
								if err := w.held(a, x, f); err != nil {
									t.Fatalf("%s: writer: %v", what, err)
								}
								holder, release = x.pid, func() error { return x.end(true) }
							} else {
								bar := a.lockRow(`SELECT 1 FROM user_clearances WHERE user_id = $1 FOR UPDATE`, f.u[0])
								wDone, wErr = goRun(func() error { return w.run(a, f) })
								pid, ok := a.blockedBy(bar.pid, wDone)
								if !ok {
									t.Fatalf("%s: the clearance set never reached the barrier (err %v)", what, *wErr)
								}
								holder, release = pid, func() error { return bar.end(false) }
							}
							sDone, sErr := goRun(func() error { return sp.suspend(f.tenant) })
							if _, ok := a.blockedBy(holder, sDone); ok {
								waited++
							}
							if err := release(); err != nil {
								t.Fatalf("%s: release writer: %v", what, err)
							}
							if wDone != nil {
								waitDone(t, what+" writer", wDone)
								writerErr = *wErr
							}
							waitDone(t, what+" suspension", sDone)
							suspErr = *sErr
						case "suspension_first":
							bar := a.lockRow(`SELECT 1 FROM access_token_cutoffs WHERE user_id = $1 FOR UPDATE`, f.u[2])
							sDone, sErr := goRun(func() error { return sp.suspend(f.tenant) })
							suspPid, ok := a.blockedBy(bar.pid, sDone)
							if !ok {
								t.Fatalf("%s: the suspension never reached the barrier (err %v)", what, *sErr)
							}
							wDone, wErr := goRun(func() error { return w.run(a, f) })
							if _, ok := a.blockedBy(suspPid, wDone); ok {
								waited++
							}
							if err := bar.end(false); err != nil {
								t.Fatalf("%s: release barrier: %v", what, err)
							}
							waitDone(t, what+" suspension", sDone)
							waitDone(t, what+" writer", wDone)
							suspErr, writerErr = *sErr, *wErr
						}
						if suspErr != nil {
							failed[sp.name]++
							t.Errorf("AR-G3 suspension_deadlock %s: the suspension failed: %v", what, suspErr)
							continue
						}
						if writerErr != nil && !isDeadlock(writerErr) {
							t.Errorf("%s: the writer failed with something other than a deadlock: %v", what, writerErr)
						}
						if !a.wantSuspended("AR-G3 suspension_deadlock "+what, sp.name, f) {
							failed[sp.name]++
						}
					}
					t.Logf("%s: %d of %d runs waited on the other side's locks", pair, waited, arRunsPerPair)
					if waited == 0 {
						t.Errorf("%s: no run ever waited on the other side, so the pair was not interleaved", pair)
					}
				})
			}
		}

		sp := sp
		t.Run(sp.name+"/forced_victim", func(t *testing.T) {
			a := a.sub(t)
			for run := 0; run < arRunsPerPair; run++ {
				f := a.suspensionFixture()
				what := fmt.Sprintf("%s/forced_victim run %d", sp.name, run)
				x := a.beginOn(a.seed, ctx)
				if _, err := x.tx.Exec(ctx, `SET LOCAL deadlock_timeout = '60s'`); err != nil {
					t.Fatalf("deadlock_timeout: %v", err)
				}
				var one int
				if err := x.tx.QueryRow(ctx, `SELECT 1 FROM user_clearances WHERE user_id = $1 FOR UPDATE`, f.u[1]).Scan(&one); err != nil {
					t.Fatalf("barrier: %v", err)
				}
				sDone, sErr := goRun(func() error { return sp.suspend(f.tenant) })
				if !a.waitBlockedBy(x.pid, sDone) {
					t.Fatalf("%s: the suspension did not wait on the barrier (err %v)", what, *sErr)
				}
				// Close the cycle: the barrier now waits on the tenants row the
				// suspension updated. The suspension waited first, so its
				// backend detects the deadlock and is the victim.
				xDone, xErr := goExec(x, `UPDATE tenants SET name = name WHERE id = $1`, f.tenant)
				waitDone(t, what+" barrier update (returns once the suspension's first attempt is aborted)", xDone)
				if *xErr != nil {
					t.Fatalf("%s: barrier update: %v", what, *xErr)
				}
				if err := x.end(true); err != nil {
					t.Fatalf("%s: commit barrier: %v", what, err)
				}
				waitDone(t, what+" suspension", sDone)
				if *sErr != nil {
					failed[sp.name]++
					t.Errorf("AR-G3 suspension_deadlock %s: the suspension ended rolled back: %v", what, *sErr)
					continue
				}
				if !a.wantSuspended("AR-G3 suspension_deadlock "+what, sp.name, f) {
					failed[sp.name]++
				}
				for i, u := range f.u {
					if ep := a.epoch(u); ep != f.epochs[i]+1 {
						t.Errorf("%s: user %d epoch %d -> %d, want exactly one rise (the aborted attempt applied nothing)", what, i, f.epochs[i], ep)
					}
				}
			}
		})
	}

	t.Logf("deadlocks recorded by Postgres during the test: %d", a.deadlockCount()-deadlocksBefore)
	for path, n := range failed {
		if n != 0 {
			t.Errorf("AR-G3 suspension_deadlock: %d failed suspensions on %s, threshold 0", n, path)
		}
	}
}

// arForcedVictimRunsR8 is the forced_victim run count for the two R8 paths
// below. Kept small: each run waits out one default deadlock_timeout, and the
// package's CI time under -race is already long (build review B1-R2).
const arForcedVictimRunsR8 = 3

// suspension_deadlock, forced_victim for the other two R8 paths (build
// review B1-R2): TenantStore.SoftDelete and TenantStateStore.Insert. As in
// TestAuthRole1_ARG3_SuspensionDeadlock's forced_victim, a superuser
// transaction holds a clearance row the tenants epoch trigger needs, waits
// on the tenants row the operation updated, and has a long deadlock_timeout,
// so Postgres aborts the operation's first attempt. The barrier's UPDATE can
// only return once that attempt is aborted (the attempt waits on the
// barrier, so it cannot commit), so every run makes the operation the
// victim. The operation must still succeed through R8's retry, applied once:
// SoftDelete leaves deleted_at set and every user's epoch exactly one higher;
// Insert leaves the tenant suspended, exactly its one transition row, and
// every epoch exactly one higher.
//
// Mutations (run for B1-R2): call SoftDelete's transaction body once
// instead of through retryOnDeadlock: the SoftDelete runs fail with 40P01.
// The same in TenantStateStore.Insert: the Insert runs fail with 40P01.
func TestAuthRole1_ARG3_ForcedVictimSoftDeleteAndInsert(t *testing.T) {
	a := newAREnv(t)
	ctx := context.Background()
	actor, _ := a.superadmin()
	platform := store.WithPlatformScope(ctx)
	states := store.NewTenantStateStore(a.app)
	deadlocksBefore := a.deadlockCount()

	type op struct {
		name string
		run  func(f arSuspFixture) (check func(what string), err error)
	}
	ops := []op{
		{"TenantStore.SoftDelete", func(f arSuspFixture) (func(string), error) {
			err := a.tenants.SoftDelete(platform, f.tenant)
			return func(what string) {
				var deleted bool
				if err := a.seed.QueryRow(ctx, `SELECT deleted_at IS NOT NULL FROM tenants WHERE id = $1`, f.tenant).Scan(&deleted); err != nil || !deleted {
					t.Errorf("AR-G3 suspension_deadlock %s: tenant deleted_at set %v (err %v), want set", what, deleted, err)
				}
			}, err
		}},
		{"TenantStateStore.Insert", func(f arSuspFixture) (func(string), error) {
			grace := time.Now().Add(30 * 24 * time.Hour)
			tr := &model.TenantStateTransition{ID: uuid.New(), TenantID: f.tenant, FromState: "active", ToState: "suspended",
				GracePeriodEndsAt: &grace, TransitionedBy: actor, Reason: "AR-G3 B1-R2"}
			err := states.Insert(platform, tr)
			return func(what string) {
				if s := a.tenantStatus(f.tenant); s != "suspended" {
					t.Errorf("AR-G3 suspension_deadlock %s: tenant status %q, want suspended", what, s)
				}
				if ids := a.transitions(f.tenant); len(ids) != 1 || ids[0] != tr.ID {
					t.Errorf("AR-G3 suspension_deadlock %s: transitions %v, want exactly [%s]", what, ids, tr.ID)
				}
			}, err
		}},
	}

	failed := map[string]int{}
	for _, o := range ops {
		o := o
		t.Run(o.name+"/forced_victim", func(t *testing.T) {
			a := a.sub(t)
			for run := 0; run < arForcedVictimRunsR8; run++ {
				f := a.suspensionFixture()
				what := fmt.Sprintf("%s/forced_victim run %d", o.name, run)
				x := a.beginOn(a.seed, ctx)
				if _, err := x.tx.Exec(ctx, `SET LOCAL deadlock_timeout = '60s'`); err != nil {
					t.Fatalf("deadlock_timeout: %v", err)
				}
				var one int
				if err := x.tx.QueryRow(ctx, `SELECT 1 FROM user_clearances WHERE user_id = $1 FOR UPDATE`, f.u[1]).Scan(&one); err != nil {
					t.Fatalf("barrier: %v", err)
				}
				var check func(string)
				oDone, oErr := goRun(func() error {
					var err error
					check, err = o.run(f)
					return err
				})
				if !a.waitBlockedBy(x.pid, oDone) {
					t.Fatalf("%s: the operation did not wait on the barrier (err %v)", what, *oErr)
				}
				// Close the cycle; returns only once the operation's first
				// attempt is aborted as the deadlock victim.
				xDone, xErr := goExec(x, `UPDATE tenants SET name = name WHERE id = $1`, f.tenant)
				waitDone(t, what+" barrier update (returns once the operation's first attempt is aborted)", xDone)
				if *xErr != nil {
					t.Fatalf("%s: barrier update: %v", what, *xErr)
				}
				if err := x.end(true); err != nil {
					t.Fatalf("%s: commit barrier: %v", what, err)
				}
				waitDone(t, what+" operation", oDone)
				if *oErr != nil {
					failed[o.name]++
					t.Errorf("AR-G3 suspension_deadlock %s: the operation ended rolled back: %v", what, *oErr)
					continue
				}
				check(what)
				for i, u := range f.u {
					if ep := a.epoch(u); ep != f.epochs[i]+1 {
						failed[o.name]++
						t.Errorf("AR-G3 suspension_deadlock %s: user %d epoch %d -> %d, want exactly one rise", what, i, f.epochs[i], ep)
					}
				}
			}
		})
	}

	t.Logf("deadlocks recorded by Postgres during the test: %d", a.deadlockCount()-deadlocksBefore)
	for _, o := range ops {
		if n := failed[o.name]; n != 0 {
			t.Errorf("AR-G3 suspension_deadlock forced_victim: %d failures on %s, threshold 0", n, o.name)
		}
	}
}

// ensure_state_changed_after_retry (R8, AR-Q15/AR-C5). EnsureState's first
// attempt is made the deadlock victim while another writer is about to move
// the tenant to the requested state: a superuser transaction holds a
// clearance row the attempt's trigger needs, then asks for the tenant's
// TransitionAtomic advisory lock, which the attempt holds (a long
// deadlock_timeout makes the attempt the victim). The other writer then
// suspends the tenant itself and commits, before the retry can read the
// latest state. The retry must decide again and report changed=false (the
// tenant already is suspended), return the other writer's transition, and
// write none of its own. Positive control: an uncontended EnsureState on an
// active tenant reports changed=true, and a repeat reports changed=false.
//
// Mutations: delete `changed = false` at the top of EnsureState's decide
// (the retry reports changed=true); deadlockAttempts = 1 (EnsureState
// returns the deadlock error).
func TestAuthRole1_ARG3_EnsureStateChangedAfterRetry(t *testing.T) {
	a := newAREnv(t)
	ctx := context.Background()
	actor, _ := a.superadmin()
	states := service.NewTenantStateService(store.NewTenantStateStore(a.app), 30*24*time.Hour)
	platform := store.WithPlatformScope(ctx)
	suspend := &model.TransitionTenantStateRequest{ToState: "suspended", Reason: "AR-C5"}

	t.Run("positive_control", func(t *testing.T) {
		a := a.sub(t)
		f := a.suspensionFixture()
		if _, changed, err := states.EnsureState(platform, f.tenant, suspend, actor); err != nil || !changed {
			t.Fatalf("control: first EnsureState: changed=%v err=%v, want true, nil", changed, err)
		}
		if _, changed, err := states.EnsureState(platform, f.tenant, suspend, actor); err != nil || changed {
			t.Fatalf("control: repeat EnsureState: changed=%v err=%v, want false, nil", changed, err)
		}
	})

	for run := 0; run < 5; run++ {
		t.Run(fmt.Sprintf("retry_after_other_writer_%d", run), func(t *testing.T) {
			a := a.sub(t)
			f := a.suspensionFixture()
			x := a.beginOn(a.seed, ctx)
			if _, err := x.tx.Exec(ctx, `SET LOCAL deadlock_timeout = '60s'`); err != nil {
				t.Fatalf("deadlock_timeout: %v", err)
			}
			var one int
			if err := x.tx.QueryRow(ctx, `SELECT 1 FROM user_clearances WHERE user_id = $1 FOR UPDATE`, f.u[1]).Scan(&one); err != nil {
				t.Fatalf("barrier: %v", err)
			}
			type result struct {
				tr      *model.TenantStateTransition
				changed bool
				err     error
			}
			res := make(chan result, 1)
			go func() {
				tr, changed, err := states.EnsureState(platform, f.tenant, suspend, actor)
				res <- result{tr, changed, err}
			}()
			never := make(chan struct{})
			if !a.waitBlockedBy(x.pid, never) {
				t.Fatalf("the first attempt did not wait on the barrier")
			}
			// The other writer asks for the advisory lock the first attempt
			// holds: a deadlock, which aborts the first attempt.
			lDone, lErr := goExec(x, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, f.tenant.String())
			waitDone(t, "advisory lock (granted once the first attempt is aborted)", lDone)
			if *lErr != nil {
				t.Fatalf("advisory lock: %v", *lErr)
			}
			// Holding the lock, the other writer suspends the tenant, so the
			// retry, which now waits on the lock, reads it as suspended.
			other := uuid.New()
			if _, err := x.tx.Exec(ctx,
				`INSERT INTO tenant_state_transitions (id, tenant_id, from_state, to_state, grace_period_ends_at, transitioned_by, reason)
				 VALUES ($1, $2, 'active', 'suspended', now() + interval '30 days', $3, 'AR-C5 other writer')`,
				other, f.tenant, actor); err != nil {
				t.Fatalf("other writer transition: %v", err)
			}
			if _, err := x.tx.Exec(ctx, `UPDATE tenants SET status = 'suspended', updated_at = now() WHERE id = $1`, f.tenant); err != nil {
				t.Fatalf("other writer status: %v", err)
			}
			if err := x.end(true); err != nil {
				t.Fatalf("commit other writer: %v", err)
			}
			var r result
			select {
			case r = <-res:
			case <-time.After(d98WaitLimit):
				t.Fatalf("EnsureState did not return")
			}
			if r.err != nil {
				t.Fatalf("AR-G3 ensure_state_changed_after_retry: EnsureState failed after the deadlock: %v", r.err)
			}
			if r.changed {
				t.Errorf("AR-G3 ensure_state_changed_after_retry: changed=true after a retry found the tenant already suspended by another writer")
			}
			if r.tr == nil || r.tr.ID != other {
				t.Errorf("AR-G3 ensure_state_changed_after_retry: returned transition %v, want the other writer's %s", r.tr, other)
			}
			if ids := a.transitions(f.tenant); len(ids) != 1 || ids[0] != other {
				t.Errorf("AR-G3 ensure_state_changed_after_retry: transitions %v, want only the other writer's %s", ids, other)
			}
		})
	}
}

// --- migration_044_function_bodies -----------------------------------------

// arPinnedTenantsTrigger is the body R7 requires for
// auth_tenants_epoch_trigger: one statement that locks the tenant's users
// FOR KEY SHARE in id order and upserts their clearance rows in user_id
// order. Compared with white space collapsed.
const arPinnedTenantsTrigger = `
BEGIN
    INSERT INTO user_clearances (user_id, tenant_id, revocation_epoch)
    SELECT l.id, l.tenant_id, 1
    FROM (SELECT u.id, u.tenant_id FROM users u WHERE u.tenant_id = NEW.id ORDER BY u.id FOR KEY SHARE) l
    ORDER BY l.id
    ON CONFLICT (user_id) DO UPDATE
        SET revocation_epoch = user_clearances.revocation_epoch + 1, updated_at = NOW();
    RETURN NULL;
END;
`

// arPinnedUserRolesLock is 043's lock in auth_user_roles_epoch_trigger
// (plan review N1), which 044 must leave in place.
const arPinnedUserRolesLock = `SELECT tenant_id INTO v_tenant FROM users WHERE id = OLD.user_id FOR KEY SHARE;`

var arFuncDefRe = regexp.MustCompile(`(?s)FUNCTION\s+(\w+)\([^)]*\)\s+RETURNS.*?SET search_path = ([^\n]*?) AS \$\$(.*?)\$\$;`)

// arMigrationFunctions parses every function a migration file defines:
// name -> body (the text between $$ and $$).
func arMigrationFunctions(t *testing.T, file string) map[string]string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "migrations", file))
	if err != nil {
		t.Fatalf("read %s: %v", file, err)
	}
	src := strings.ReplaceAll(string(raw), "\r\n", "\n")
	out := map[string]string{}
	for _, m := range arFuncDefRe.FindAllStringSubmatch(src, -1) {
		out[m[1]] = m[3] // a later definition in the same file wins
	}
	if n := strings.Count(src, "FUNCTION "); n == 0 || len(out) == 0 {
		t.Fatalf("%s: no function definitions parsed", file)
	}
	return out
}

func collapse(s string) string { return strings.Join(strings.Fields(s), " ") }

// migration_044_function_bodies (R7). pg_get_functiondef of every function
// migrations 042, 043 and 044 own matches its expected body, and every one
// sets search_path to exactly pg_catalog, public, pg_temp (pg_temp last):
//   - the four 042 functions 044 re-creates (auth_level_rank,
//     auth_user_clearances_tenant_check, auth_bump_revocation_epoch,
//     auth_users_epoch_trigger) have 042's body exactly: 044 changed only
//     search_path;
//   - auth_tenants_epoch_trigger has the pinned R7 body (arPinnedTenantsTrigger);
//   - 043's functions have 043's body exactly, and
//     auth_user_roles_epoch_trigger still takes 043's users FOR KEY SHARE
//     lock (arPinnedUserRolesLock).
//
// The function list is read from the three migration files, and must be
// exactly these nine.
//
// Mutations: remove `ORDER BY u.id` or `FOR KEY SHARE` (or the outer
// `ORDER BY l.id`) from 044's auth_tenants_epoch_trigger; change any body
// in 044 beyond search_path; leave pg_temp out of any search_path; drop
// FOR KEY SHARE from 043's auth_user_roles_epoch_trigger. Each makes a
// body or search_path mismatch (after a fresh migrate).
func TestAuthRole1_ARG3_Migration044FunctionBodies(t *testing.T) {
	a := newAREnv(t)
	ctx := context.Background()
	m042 := arMigrationFunctions(t, "042_user_clearances.up.sql")
	m043 := arMigrationFunctions(t, "043_tenant_admin_promotion_reset.up.sql")
	m044 := arMigrationFunctions(t, "044_role_authority_functions.up.sql")

	names := map[string]bool{}
	for _, m := range []map[string]string{m042, m043, m044} {
		for n := range m {
			names[n] = true
		}
	}
	var list []string
	for n := range names {
		list = append(list, n)
	}
	sort.Strings(list)
	want := []string{
		"auth_bump_revocation_epoch", "auth_level_rank", "auth_lock_user_tenant", "auth_system_tenant_admin_role_id",
		"auth_tenants_epoch_trigger", "auth_user_clearances_tenant_check", "auth_user_roles_epoch_trigger",
		"auth_user_roles_tenant_admin_trigger", "auth_users_epoch_trigger",
	}
	if strings.Join(list, ",") != strings.Join(want, ",") {
		t.Fatalf("functions owned by 042/043/044 = %v, want %v", list, want)
	}
	reCreated := []string{"auth_level_rank", "auth_user_clearances_tenant_check", "auth_bump_revocation_epoch", "auth_users_epoch_trigger"}

	type expect struct {
		body  string
		exact bool
	}
	expected := map[string]expect{}
	for _, n := range reCreated {
		if _, ok := m044[n]; !ok {
			t.Errorf("AR-G3 migration_044_function_bodies: 044 does not re-create %s", n)
		}
		expected[n] = expect{m042[n], true}
	}
	for n, body := range m043 {
		expected[n] = expect{body, true}
	}
	expected["auth_tenants_epoch_trigger"] = expect{arPinnedTenantsTrigger, false}
	for n := range m044 {
		if _, ok := m043[n]; ok {
			t.Errorf("AR-G3 migration_044_function_bodies: 044 touches 043's function %s", n)
		}
	}

	matched := 0
	defRe := regexp.MustCompile(`(?s)\n SET search_path TO ([^\n]*)\n.*AS \$function\$(.*)\$function\$`)
	for _, n := range want {
		var def string
		if err := a.seed.QueryRow(ctx, `SELECT pg_get_functiondef(p.oid) FROM pg_proc p JOIN pg_namespace ns ON ns.oid = p.pronamespace
			WHERE ns.nspname = 'public' AND p.proname = $1`, n).Scan(&def); err != nil {
			t.Errorf("AR-G3 migration_044_function_bodies: %s: %v", n, err)
			continue
		}
		m := defRe.FindStringSubmatch(def)
		if m == nil {
			t.Errorf("AR-G3 migration_044_function_bodies: %s has no search_path or body in %q", n, def)
			continue
		}
		ok := true
		if m[1] != `'pg_catalog', 'public', 'pg_temp'` {
			ok = false
			t.Errorf("AR-G3 migration_044_function_bodies: %s search_path is %s, want 'pg_catalog', 'public', 'pg_temp'", n, m[1])
		}
		exp := expected[n]
		got := strings.ReplaceAll(m[2], "\r\n", "\n")
		if (exp.exact && got != exp.body) || (!exp.exact && collapse(got) != collapse(exp.body)) {
			ok = false
			t.Errorf("AR-G3 migration_044_function_bodies: %s body differs.\n got: %q\nwant: %q", n, got, exp.body)
		}
		if n == "auth_user_roles_epoch_trigger" && !strings.Contains(collapse(got), collapse(arPinnedUserRolesLock)) {
			ok = false
			t.Errorf("AR-G3 migration_044_function_bodies: auth_user_roles_epoch_trigger lost 043's lock %q", arPinnedUserRolesLock)
		}
		if ok {
			matched++
		}
	}
	// 044 changed only search_path for the re-created 042 functions.
	for _, n := range reCreated {
		if m044[n] != m042[n] {
			t.Errorf("AR-G3 migration_044_function_bodies: 044's %s body is not 042's", n)
		}
	}
	if matched != len(want) {
		t.Errorf("AR-G3 migration_044_function_bodies: %d of %d bodies match, threshold 100%%", matched, len(want))
	}
}
