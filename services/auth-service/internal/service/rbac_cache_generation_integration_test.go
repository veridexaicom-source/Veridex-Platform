//go:build integration

// Unit 51 "permission-cache invalidation" (migration 039): a permission
// change must stop applying at the next check, not when the cached entry's
// TTL runs out. Before 039 nothing invalidated rbac:<user>, so every
// revocation below stayed allowed for RBAC_CACHE_TTL.
//
// Checks and writes run as the runtime role auth_app through a pool built
// like production's (tenant-scoping hook, WithTenant), not as the superuser
// that seeds. The cache TTL is an hour, so a pass cannot come from expiry.
//
// Run with:
//
//	TEST_DATABASE_URL=... TEST_APP_DATABASE_URL=... TEST_REDIS_ADDR=... go test -tags=integration ./internal/service/... -run TestRBACCacheGeneration -v
package service_test

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/cache"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/service"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

type rbacGenEnv struct {
	seed, app *pgxpool.Pool
	tenantID  uuid.UUID
	ctx       context.Context // WithTenant(tenantID): the scope a tenant request runs in
	perms     *store.PermissionStore
	roles     *store.RoleStore
	groups    *store.GroupStore
	rbac      *service.RBACService
}

func newRBACGenEnv(t *testing.T) *rbacGenEnv {
	t.Helper()
	ctx := context.Background()
	seed := newTestPool(t)

	cfg, err := pgxpool.ParseConfig(mustEnv("TEST_APP_DATABASE_URL", "postgres://auth_app:test@localhost:15432/authtest?sslmode=disable"))
	if err != nil {
		t.Fatalf("parse TEST_APP_DATABASE_URL: %v", err)
	}
	store.ConfigureTenantScoping(cfg)
	app, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatalf("connect as auth_app: %v", err)
	}
	t.Cleanup(app.Close)

	tenantID := uuid.New()
	if _, err := seed.Exec(ctx, `INSERT INTO tenants (id, name, slug) VALUES ($1, $2, $3)`,
		tenantID, "RBAC generation test", "rbac-gen-"+tenantID.String()[:8]); err != nil {
		t.Fatalf("insert tenant: %v", err)
	}

	perms := store.NewPermissionStore(app)
	roles := store.NewRoleStore(app)
	return &rbacGenEnv{
		seed: seed, app: app, tenantID: tenantID,
		ctx:    store.WithTenant(ctx, tenantID),
		perms:  perms,
		roles:  roles,
		groups: store.NewGroupStore(app),
		rbac:   service.NewRBACService(cache.NewRBACCache(newTestRedis(t), time.Hour, perms), perms, roles),
	}
}

func (e *rbacGenEnv) user(t *testing.T) uuid.UUID {
	t.Helper()
	id := uuid.New()
	if _, err := e.seed.Exec(context.Background(),
		`INSERT INTO users (id, tenant_id, email, password_hash, display_name) VALUES ($1, $2, $3, 'x', 'RBAC generation user')`,
		id, e.tenantID, "rbac-gen-"+id.String()+"@example.com"); err != nil {
		t.Fatalf("insert user: %v", err)
	}
	return id
}

// grantedRole creates a permission (resource_type unique to the test) and a
// role holding it.
func (e *rbacGenEnv) grantedRole(t *testing.T) (resource string, perm *model.Permission, role *model.Role) {
	t.Helper()
	resource = "rbacgen-" + uuid.NewString()[:8]
	perm, err := e.perms.Create(e.ctx, e.tenantID, &model.CreatePermissionRequest{ResourceType: resource, Action: "read", Name: resource + ":read"})
	if err != nil {
		t.Fatalf("create permission: %v", err)
	}
	role, err = e.roles.Create(e.ctx, e.tenantID, &model.CreateRoleRequest{Name: resource + "-role"})
	if err != nil {
		t.Fatalf("create role: %v", err)
	}
	if err := e.roles.AddPermission(e.ctx, role.ID, perm.ID); err != nil {
		t.Fatalf("add permission to role: %v", err)
	}
	return resource, perm, role
}

func (e *rbacGenEnv) allowed(t *testing.T, userID uuid.UUID, resource string) bool {
	t.Helper()
	resp, err := e.rbac.Check(e.ctx, &model.RBACCheckRequest{UserID: userID, ResourceType: resource, Action: "read"})
	if err != nil {
		t.Fatalf("rbac check: %v", err)
	}
	return resp.Allowed
}

// primeCache checks twice and requires allowed both times, so the entry is
// cached before the revocation under test.
func (e *rbacGenEnv) primeCache(t *testing.T, userID uuid.UUID, resource string) {
	t.Helper()
	for i := 0; i < 2; i++ {
		if !e.allowed(t, userID, resource) {
			t.Fatalf("positive control: check %d denied before any revocation -- the revocation assertion would prove nothing", i+1)
		}
	}
}

func (e *rbacGenEnv) generation(t *testing.T) int64 {
	t.Helper()
	var gen int64
	if err := e.seed.QueryRow(context.Background(), `SELECT generation FROM rbac_generation`).Scan(&gen); err != nil {
		t.Fatalf("read generation: %v", err)
	}
	return gen
}

func TestRBACCacheGeneration_RevocationAppliesAtNextCheck(t *testing.T) {
	e := newRBACGenEnv(t)

	t.Run("role removed from user", func(t *testing.T) {
		userID := e.user(t)
		resource, _, role := e.grantedRole(t)
		if err := e.roles.AssignToUser(e.ctx, userID, role.ID); err != nil {
			t.Fatalf("assign role: %v", err)
		}
		e.primeCache(t, userID, resource)
		if err := e.roles.RemoveFromUser(e.ctx, userID, role.ID); err != nil {
			t.Fatalf("remove role: %v", err)
		}
		if e.allowed(t, userID, resource) {
			t.Fatal("still allowed after the role was removed: stale cached permissions")
		}
	})

	t.Run("permission removed from role", func(t *testing.T) {
		userID := e.user(t)
		resource, perm, role := e.grantedRole(t)
		if err := e.roles.AssignToUser(e.ctx, userID, role.ID); err != nil {
			t.Fatalf("assign role: %v", err)
		}
		e.primeCache(t, userID, resource)
		if err := e.roles.RemovePermission(e.ctx, role.ID, perm.ID); err != nil {
			t.Fatalf("remove permission from role: %v", err)
		}
		if e.allowed(t, userID, resource) {
			t.Fatal("still allowed after the permission left the role")
		}
	})

	t.Run("user removed from group", func(t *testing.T) {
		userID := e.user(t)
		resource, _, role := e.grantedRole(t)
		group, err := e.groups.Create(e.ctx, e.tenantID, &model.CreateGroupRequest{Name: resource + "-group"})
		if err != nil {
			t.Fatalf("create group: %v", err)
		}
		if err := e.groups.AddRole(e.ctx, group.ID, role.ID); err != nil {
			t.Fatalf("add role to group: %v", err)
		}
		if err := e.groups.AddMember(e.ctx, group.ID, userID); err != nil {
			t.Fatalf("add member: %v", err)
		}
		e.primeCache(t, userID, resource)
		if err := e.groups.RemoveMember(e.ctx, group.ID, userID); err != nil {
			t.Fatalf("remove member: %v", err)
		}
		if e.allowed(t, userID, resource) {
			t.Fatal("still allowed after leaving the group")
		}
	})

	t.Run("role deleted (cascade)", func(t *testing.T) {
		userID := e.user(t)
		resource, _, role := e.grantedRole(t)
		if err := e.roles.AssignToUser(e.ctx, userID, role.ID); err != nil {
			t.Fatalf("assign role: %v", err)
		}
		e.primeCache(t, userID, resource)
		if err := e.roles.Delete(e.ctx, role.ID); err != nil {
			t.Fatalf("delete role: %v", err)
		}
		if e.allowed(t, userID, resource) {
			t.Fatal("still allowed after the role was deleted")
		}
	})

	t.Run("grant flipped to deny", func(t *testing.T) {
		userID := e.user(t)
		resource, perm, role := e.grantedRole(t)
		if err := e.roles.AssignToUser(e.ctx, userID, role.ID); err != nil {
			t.Fatalf("assign role: %v", err)
		}
		e.primeCache(t, userID, resource)
		if _, err := e.app.Exec(e.ctx, `UPDATE permissions SET granted = false WHERE id = $1`, perm.ID); err != nil {
			t.Fatalf("flip to deny: %v", err)
		}
		if e.allowed(t, userID, resource) {
			t.Fatal("still allowed after the permission became a deny")
		}
	})

	// No "deny beside a grant" case: permissions is unique on (tenant_id,
	// resource_type, action), so one tenant cannot hold both an allow and a
	// deny for the same pair; "grant flipped to deny" above is the only way
	// a deny reaches a user who was allowed.

	t.Run("direct user grant revoked", func(t *testing.T) {
		userID := e.user(t)
		resource, perm, _ := e.grantedRole(t)
		if err := e.perms.GrantUserPermission(e.ctx, userID, perm.ID); err != nil {
			t.Fatalf("grant to user: %v", err)
		}
		e.primeCache(t, userID, resource)
		if err := e.perms.RevokeUserPermission(e.ctx, userID, perm.ID); err != nil {
			t.Fatalf("revoke from user: %v", err)
		}
		if e.allowed(t, userID, resource) {
			t.Fatal("still allowed after the direct grant was revoked")
		}
	})
}

// The generation must move in the commit that changes permissions, never
// before it: a check that saw the new generation while the change was still
// uncommitted would cache the old permissions under it.
func TestRBACCacheGeneration_BumpsAtCommitOncePerTransaction(t *testing.T) {
	e := newRBACGenEnv(t)
	userA, userB := e.user(t), e.user(t)
	resource, _, role := e.grantedRole(t)
	for _, u := range []uuid.UUID{userA, userB} {
		if err := e.roles.AssignToUser(e.ctx, u, role.ID); err != nil {
			t.Fatalf("assign role: %v", err)
		}
	}
	e.primeCache(t, userA, resource)

	before := e.generation(t)
	err := store.InTenant(context.Background(), e.app, e.tenantID, func(ctx context.Context) error {
		if err := e.roles.RemoveFromUser(ctx, userA, role.ID); err != nil {
			return err
		}
		if err := e.roles.RemoveFromUser(ctx, userB, role.ID); err != nil {
			return err
		}
		if got := e.generation(t); got != before {
			return fmt.Errorf("generation %d visible before commit (was %d)", got, before)
		}
		// A check from another connection meanwhile: it must still see the
		// committed state (allowed), and must not cache anything that
		// outlives the commit.
		if !e.allowed(t, userA, resource) {
			return fmt.Errorf("uncommitted revocation visible to another transaction")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := e.generation(t); got != before+1 {
		t.Fatalf("generation = %d after a two-write commit, want exactly %d", got, before+1)
	}
	if e.allowed(t, userA, resource) {
		t.Fatal("still allowed after commit: the entry cached during the transaction survived")
	}
}

func TestRBACCacheGeneration_RolledBackWritesDoNotBump(t *testing.T) {
	e := newRBACGenEnv(t)
	userID := e.user(t)
	_, _, role := e.grantedRole(t)
	before := e.generation(t)

	tx, err := e.app.Begin(e.ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(e.ctx, `INSERT INTO user_roles (user_id, role_id) VALUES ($1, $2)`, userID, role.ID); err != nil {
		t.Fatal(err)
	}
	if err := tx.Rollback(e.ctx); err != nil {
		t.Fatal(err)
	}
	if got := e.generation(t); got != before {
		t.Fatalf("generation moved to %d on a rolled-back write (was %d)", got, before)
	}
}

// With constraints made IMMEDIATE the trigger fires mid-transaction and sets
// its once-per-transaction marker. If a savepoint rollback undid the bump but
// not the marker, a later write in the same transaction would commit without
// a bump.
func TestRBACCacheGeneration_SavepointRollbackDoesNotSuppressBump(t *testing.T) {
	e := newRBACGenEnv(t)
	userA, userB := e.user(t), e.user(t)
	resource, _, role := e.grantedRole(t)
	if err := e.roles.AssignToUser(e.ctx, userB, role.ID); err != nil {
		t.Fatalf("assign role: %v", err)
	}
	e.primeCache(t, userB, resource)
	before := e.generation(t)

	tx, err := e.app.Begin(e.ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(e.ctx) //nolint:errcheck
	for _, q := range []string{
		`SET CONSTRAINTS ALL IMMEDIATE`,
		`SAVEPOINT s1`,
		fmt.Sprintf(`INSERT INTO user_roles (user_id, role_id) VALUES ('%s', '%s')`, userA, role.ID),
		`ROLLBACK TO SAVEPOINT s1`,
		fmt.Sprintf(`DELETE FROM user_roles WHERE user_id = '%s' AND role_id = '%s'`, userB, role.ID),
	} {
		if _, err := tx.Exec(e.ctx, q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	if err := tx.Commit(e.ctx); err != nil {
		t.Fatal(err)
	}
	if got := e.generation(t); got != before+1 {
		t.Fatalf("generation = %d, want %d: the rolled-back savepoint suppressed the committed write's bump", got, before+1)
	}
	if e.allowed(t, userB, resource) {
		t.Fatal("still allowed after the committed removal")
	}
}

func TestRBACCacheGeneration_TruncateBumps(t *testing.T) {
	e := newRBACGenEnv(t)
	ctx := context.Background()
	tx, err := e.seed.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	var before, after int64
	if err := tx.QueryRow(ctx, `SELECT generation FROM rbac_generation`).Scan(&before); err != nil {
		t.Fatal(err)
	}
	// Rolled back below: only the trigger's effect inside the transaction is read.
	if _, err := tx.Exec(ctx, `TRUNCATE group_members`); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, `SELECT generation FROM rbac_generation`).Scan(&after); err != nil {
		t.Fatal(err)
	}
	if after != before+1 {
		t.Fatalf("TRUNCATE moved generation %d -> %d, want +1", before, after)
	}
}

// The runtime role must not be able to hold the generation still (so stale
// entries keep hitting) or switch the triggers off.
func TestRBACCacheGeneration_RuntimeRoleCannotTamper(t *testing.T) {
	e := newRBACGenEnv(t)
	for _, q := range []string{
		`UPDATE rbac_generation SET generation = 1`,
		`DELETE FROM rbac_generation`,
		`INSERT INTO rbac_generation (singleton, generation) VALUES (true, 1)`,
		`TRUNCATE rbac_generation`,
		`ALTER TABLE user_roles DISABLE TRIGGER rbac_generation_bump`,
		`DROP TRIGGER rbac_generation_bump ON user_roles`,
		`SELECT auth_bump_rbac_generation()`,
		`CREATE OR REPLACE FUNCTION auth_bump_rbac_generation() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RETURN NULL; END $$`,
	} {
		_, err := e.app.Exec(e.ctx, q)
		if err == nil {
			t.Errorf("auth_app ran %q; want it refused", q)
			continue
		}
		msg := err.Error()
		if !strings.Contains(msg, "permission denied") && !strings.Contains(msg, "must be owner") &&
			!strings.Contains(msg, "trigger functions can only be called as triggers") {
			t.Errorf("%q failed for an unexpected reason: %v", q, err)
		}
	}
}

// Concurrent RBAC writers, each touching several rows: the commit-time bump
// must not deadlock them, and each commit bumps.
func TestRBACCacheGeneration_ConcurrentWritersDoNotDeadlock(t *testing.T) {
	e := newRBACGenEnv(t)
	_, _, roleX := e.grantedRole(t)
	_, _, roleY := e.grantedRole(t)
	const writers = 8
	users := make([]uuid.UUID, writers)
	for i := range users {
		users[i] = e.user(t)
	}
	before := e.generation(t)

	var wg sync.WaitGroup
	errs := make(chan error, writers)
	for i := 0; i < writers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			// Opposite role order on alternate writers.
			first, second := roleX.ID, roleY.ID
			if i%2 == 1 {
				first, second = second, first
			}
			errs <- store.InTenant(context.Background(), e.app, e.tenantID, func(ctx context.Context) error {
				if err := e.roles.AssignToUser(ctx, users[i], first); err != nil {
					return err
				}
				time.Sleep(20 * time.Millisecond) // widen the overlap
				return e.roles.AssignToUser(ctx, users[i], second)
			})
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Errorf("writer failed: %v", err)
		}
	}
	if got := e.generation(t); got != before+writers {
		t.Fatalf("generation = %d after %d committed writers, want %d", got, writers, before+writers)
	}
}

// The lock-order case the deferred trigger exists for. A locks p1, B locks
// p2, then A needs p2. With a bump inside the statement, A would already hold
// the counter row and B would block on it holding p2: a deadlock (40P01).
// Bumping at commit, B finishes and A proceeds.
func TestRBACCacheGeneration_CrossLockedWritersDoNotDeadlock(t *testing.T) {
	e := newRBACGenEnv(t)
	_, p1, _ := e.grantedRole(t)
	_, p2, _ := e.grantedRole(t)
	before := e.generation(t)

	txA, err := e.app.Begin(e.ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer txA.Rollback(e.ctx) //nolint:errcheck
	txB, err := e.app.Begin(e.ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer txB.Rollback(e.ctx) //nolint:errcheck

	if _, err := txA.Exec(e.ctx, `UPDATE permissions SET description = 'a' WHERE id = $1`, p1.ID); err != nil {
		t.Fatalf("A locks p1: %v", err)
	}
	bLocked := make(chan error, 1)
	go func() {
		_, err := txB.Exec(e.ctx, `UPDATE permissions SET description = 'b' WHERE id = $1`, p2.ID)
		bLocked <- err
	}()
	select {
	case err := <-bLocked:
		if err != nil {
			t.Fatalf("B locks p2: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("B blocked writing p2 while A held only p1: the bump is taking the counter row inside the statement")
	}

	aDone := make(chan error, 1)
	go func() {
		if _, err := txA.Exec(e.ctx, `UPDATE permissions SET description = 'a' WHERE id = $1`, p2.ID); err != nil {
			aDone <- err
			return
		}
		aDone <- txA.Commit(e.ctx)
	}()
	time.Sleep(200 * time.Millisecond) // let A block on p2
	if err := txB.Commit(e.ctx); err != nil {
		t.Fatalf("B commit: %v", err)
	}
	select {
	case err := <-aDone:
		if err != nil {
			t.Fatalf("A: %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("A never finished after B committed")
	}
	if got := e.generation(t); got != before+2 {
		t.Fatalf("generation = %d after two commits, want %d", got, before+2)
	}
}

// Even the owner (the migration role) cannot remove the counter row, which
// would fail every permission check, or lower it, which would bring stale
// cached entries back. Each attempt runs in a rolled-back transaction.
func TestRBACCacheGeneration_OwnerCannotRemoveOrLowerCounter(t *testing.T) {
	ctx := context.Background()
	owner, err := pgxpool.New(ctx, mustEnv("TEST_OWNER_DATABASE_URL", "postgres://authuser:test@localhost:15432/authtest?sslmode=disable"))
	if err != nil {
		t.Fatalf("connect as owner: %v", err)
	}
	t.Cleanup(owner.Close)

	try := func(q string) error {
		tx, err := owner.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(ctx) //nolint:errcheck
		_, err = tx.Exec(ctx, q)
		return err
	}
	for _, q := range []string{
		`DELETE FROM rbac_generation`,
		`TRUNCATE rbac_generation`,
		`UPDATE rbac_generation SET generation = generation - 1`,
		`UPDATE rbac_generation SET generation = generation`,
	} {
		err := try(q)
		if err == nil || !strings.Contains(err.Error(), "counter row is permanent and only increases") {
			t.Errorf("owner ran %q: err = %v, want the guard's refusal", q, err)
		}
	}
	if err := try(`UPDATE rbac_generation SET generation = generation + 1`); err != nil {
		t.Errorf("owner increment refused: %v", err)
	}
}
