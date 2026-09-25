//go:build integration

// T-19a (phase-3b.1-t19-scope-aware-routing-decision-record.md, S1) extends
// GetUserPrincipal with department_ids/group_ids so hitl-service's reviewer-
// eligibility engine can match a document's scope against a reviewer's real
// organizational membership. These tests exercise the real HTTP chain
// (wave_e_internal_service_integration_test.go's own established pattern)
// plus, for the two cross-tenant cases, the real database constraint V028
// adds -- direct SQL, bypassing the Go layer entirely, the same
// independent-verification posture this codebase's other structural
// constraints (T-10's authorization-state graph, T-14c's break-glass
// approver-distinctness) are tested with.
package service_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/auth"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/handler"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/model"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/service"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/store"
)

type principalTestFixture struct {
	pool        *pgxpool.Pool
	tenantStore *store.TenantStore
	userStore   *store.UserStore
	roleStore   *store.RoleStore
	deptStore   *store.DepartmentStore
	groupStore  *store.GroupStore
	userSvc     *service.UserService
	router      chi.Router
}

func newPrincipalTestFixture(t *testing.T) *principalTestFixture {
	t.Helper()
	pool := newTestPool(t)
	roleStore := store.NewRoleStore(pool)
	deptStore := store.NewDepartmentStore(pool)
	groupStore := store.NewGroupStore(pool)
	userStore := store.NewUserStore(pool)
	userSvc := service.NewUserService(userStore, roleStore, store.NewPermissionStore(pool))

	internalHandler := handler.NewInternalServiceHandler(userSvc, roleStore, deptStore, groupStore)
	adminGroupHandler := handler.NewAdminGroupHandler(groupStore, userSvc)

	r := chi.NewRouter()
	r.Route("/internal/v1", func(r chi.Router) {
		r.Use(middleware.ServiceAPIKey(testServiceAPIKey))
		r.Get("/users/{id}/principal", internalHandler.GetUserPrincipal)
	})
	r.Route("/v1/admin", func(r chi.Router) {
		r.Use(withFakeAdminClaims(&auth.UserClaims{UserID: uuid.NewString(), Scopes: []string{"admin:*"}}))
		r.Use(middleware.AdminGuard)
		r.Post("/groups/{id}/members", adminGroupHandler.AddMember)
	})

	return &principalTestFixture{
		pool: pool, tenantStore: store.NewTenantStore(pool), userStore: userStore,
		roleStore: roleStore, deptStore: deptStore, groupStore: groupStore, userSvc: userSvc, router: r,
	}
}

func (f *principalTestFixture) mustCreateTenant(t *testing.T, name string) uuid.UUID {
	t.Helper()
	tenant, err := f.tenantStore.Create(context.Background(), &model.CreateTenantRequest{
		Name: name, Slug: "t19a-" + uuid.NewString(),
	})
	if err != nil {
		t.Fatalf("create tenant %s: %v", name, err)
	}
	return tenant.ID
}

func (f *principalTestFixture) mustCreateUser(t *testing.T, tenantID uuid.UUID) uuid.UUID {
	t.Helper()
	user, err := f.userStore.Create(context.Background(), &model.CreateUserRequest{
		TenantID: tenantID, Email: "t19a-" + uuid.NewString() + "@example.com",
		Password: "correct horse battery staple", DisplayName: "T-19a Test User",
	})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	return user.ID
}

func (f *principalTestFixture) getPrincipal(t *testing.T, userID uuid.UUID) (status string, roles, departmentIDs, groupIDs []string, code int) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/internal/v1/users/"+userID.String()+"/principal", nil)
	req.Header.Set("X-Internal-API-Key", testServiceAPIKey)
	rec := httptest.NewRecorder()
	f.router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		return "", nil, nil, nil, rec.Code
	}
	var body struct {
		Status        string   `json:"status"`
		Roles         []string `json:"roles"`
		DepartmentIDs []string `json:"department_ids"`
		GroupIDs      []string `json:"group_ids"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode principal response: %v", err)
	}
	return body.Status, body.Roles, body.DepartmentIDs, body.GroupIDs, rec.Code
}

// --- Baseline: the extension actually surfaces real membership. ------------

func TestGetUserPrincipal_ReturnsGroupAndDepartmentIDs(t *testing.T) {
	f := newPrincipalTestFixture(t)
	ctx := context.Background()
	tenantID := f.mustCreateTenant(t, "T19a Baseline")
	userID := f.mustCreateUser(t, tenantID)

	dept, err := f.deptStore.Create(ctx, tenantID, &model.CreateDepartmentRequest{Name: "Legal"})
	if err != nil {
		t.Fatalf("create department: %v", err)
	}
	if _, err := f.userStore.Update(ctx, userID, &model.UpdateUserRequest{DepartmentID: &dept.ID}); err != nil {
		t.Fatalf("assign department: %v", err)
	}

	group, err := f.groupStore.Create(ctx, tenantID, &model.CreateGroupRequest{Name: "Compliance Reviewers"})
	if err != nil {
		t.Fatalf("create group: %v", err)
	}
	if err := f.groupStore.AddMember(ctx, group.ID, userID); err != nil {
		t.Fatalf("add member: %v", err)
	}

	_, _, departmentIDs, groupIDs, code := f.getPrincipal(t, userID)
	if code != http.StatusOK {
		t.Fatalf("status = %d, want 200", code)
	}
	if len(departmentIDs) != 1 || departmentIDs[0] != dept.ID.String() {
		t.Fatalf("department_ids = %v, want exactly [%s]", departmentIDs, dept.ID)
	}
	if len(groupIDs) != 1 || groupIDs[0] != group.ID.String() {
		t.Fatalf("group_ids = %v, want exactly [%s]", groupIDs, group.ID)
	}
}

// --- Tenant isolation: a user never surfaces another tenant's membership. --

func TestGetUserPrincipal_TenantIsolation_NoDepartmentOrGroupLeakage(t *testing.T) {
	f := newPrincipalTestFixture(t)
	ctx := context.Background()
	tenantA := f.mustCreateTenant(t, "T19a Tenant A")
	tenantB := f.mustCreateTenant(t, "T19a Tenant B")

	userA := f.mustCreateUser(t, tenantA)
	groupB, err := f.groupStore.Create(ctx, tenantB, &model.CreateGroupRequest{Name: "Tenant B Group"})
	if err != nil {
		t.Fatalf("create group in tenant B: %v", err)
	}
	deptB, err := f.deptStore.Create(ctx, tenantB, &model.CreateDepartmentRequest{Name: "Tenant B Dept"})
	if err != nil {
		t.Fatalf("create department in tenant B: %v", err)
	}
	_ = deptB

	// userA is in tenant A and holds NO membership anywhere. GetPrincipal
	// must return empty arrays, never anything derived from tenant B's data
	// merely because it exists in the same database.
	_, _, departmentIDs, groupIDs, code := f.getPrincipal(t, userA)
	if code != http.StatusOK {
		t.Fatalf("status = %d, want 200", code)
	}
	if len(departmentIDs) != 0 {
		t.Fatalf("department_ids = %v, want empty for a user with none assigned", departmentIDs)
	}
	if len(groupIDs) != 0 {
		t.Fatalf("group_ids = %v, want empty -- tenant B's group must never appear for a tenant A user", groupIDs)
	}
	_ = groupB
}

// --- Role-name collision: identical role names in two tenants must not merge. ---

func TestGetUserPrincipal_RoleNameCollisionAcrossTenants_DoesNotLeak(t *testing.T) {
	f := newPrincipalTestFixture(t)
	ctx := context.Background()
	tenantA := f.mustCreateTenant(t, "T19a Role Collision A")
	tenantB := f.mustCreateTenant(t, "T19a Role Collision B")

	// Both tenants independently name a role "manager" -- legal, since roles
	// are only unique per (tenant_id, name), not globally (role_store.go).
	roleA, err := f.roleStore.Create(ctx, tenantA, &model.CreateRoleRequest{Name: "manager"})
	if err != nil {
		t.Fatalf("create role in tenant A: %v", err)
	}
	roleB, err := f.roleStore.Create(ctx, tenantB, &model.CreateRoleRequest{Name: "manager"})
	if err != nil {
		t.Fatalf("create role in tenant B: %v", err)
	}
	if roleA.Name != roleB.Name {
		t.Fatalf("test setup invariant broken: expected identical role names, got %q and %q", roleA.Name, roleB.Name)
	}

	userA := f.mustCreateUser(t, tenantA)
	if err := f.roleStore.AssignToUser(ctx, userA, roleA.ID); err != nil {
		t.Fatalf("assign role to user: %v", err)
	}

	_, roles, _, _, code := f.getPrincipal(t, userA)
	if code != http.StatusOK {
		t.Fatalf("status = %d, want 200", code)
	}
	if len(roles) != 1 || roles[0] != "manager" {
		t.Fatalf("roles = %v, want exactly one %q -- a same-named role in another tenant must not appear or double-count", roles, "manager")
	}
}

// --- Duplicate membership: AddMember is idempotent, GetPrincipal reflects that. ---

func TestGetUserPrincipal_DuplicateGroupMembershipIsIdempotent(t *testing.T) {
	f := newPrincipalTestFixture(t)
	ctx := context.Background()
	tenantID := f.mustCreateTenant(t, "T19a Duplicate Membership")
	userID := f.mustCreateUser(t, tenantID)
	group, err := f.groupStore.Create(ctx, tenantID, &model.CreateGroupRequest{Name: "Idempotency Test Group"})
	if err != nil {
		t.Fatalf("create group: %v", err)
	}

	if err := f.groupStore.AddMember(ctx, group.ID, userID); err != nil {
		t.Fatalf("first AddMember: %v", err)
	}
	if err := f.groupStore.AddMember(ctx, group.ID, userID); err != nil {
		t.Fatalf("second AddMember (must be a no-op, not an error): %v", err)
	}

	_, _, _, groupIDs, code := f.getPrincipal(t, userID)
	if code != http.StatusOK {
		t.Fatalf("status = %d, want 200", code)
	}
	if len(groupIDs) != 1 {
		t.Fatalf("group_ids = %v, want exactly one entry -- duplicate AddMember must not duplicate membership", groupIDs)
	}
}

// --- Disabled user: status is reported truthfully, never normalized away. ---

func TestGetUserPrincipal_DisabledUserStatusReflectedTruthfully(t *testing.T) {
	f := newPrincipalTestFixture(t)
	ctx := context.Background()
	tenantID := f.mustCreateTenant(t, "T19a Disabled User")
	userID := f.mustCreateUser(t, tenantID)

	suspended := "suspended"
	if _, err := f.userStore.Update(ctx, userID, &model.UpdateUserRequest{Status: &suspended}); err != nil {
		t.Fatalf("suspend user: %v", err)
	}

	status, _, _, _, code := f.getPrincipal(t, userID)
	if code != http.StatusOK {
		t.Fatalf("status = %d, want 200 -- a suspended user is still a resolvable principal, just not an eligible one", code)
	}
	if status != "suspended" {
		t.Fatalf("status = %q, want %q -- callers (T-14c revalidation, T-19 eligibility) depend on this being truthful, not normalized to active", status, "suspended")
	}
}

// --- Cross-tenant membership: refused at the Go layer (platform-admin route). ---

func TestAdminGroupHandler_AddMember_CrossTenantRejected(t *testing.T) {
	f := newPrincipalTestFixture(t)
	ctx := context.Background()
	tenantA := f.mustCreateTenant(t, "T19a CrossTenant Go A")
	tenantB := f.mustCreateTenant(t, "T19a CrossTenant Go B")
	groupA, err := f.groupStore.Create(ctx, tenantA, &model.CreateGroupRequest{Name: "Tenant A Group"})
	if err != nil {
		t.Fatalf("create group: %v", err)
	}
	userB := f.mustCreateUser(t, tenantB)

	body, _ := json.Marshal(model.AddGroupMemberRequest{UserID: userB})
	req := httptest.NewRequest(http.MethodPost, "/v1/admin/groups/"+groupA.ID.String()+"/members", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	f.router.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403 (cross-tenant-denied), body: %s", rec.Code, rec.Body.String())
	}

	members, err := f.groupStore.ListMembers(ctx, groupA.ID)
	if err != nil {
		t.Fatalf("list members: %v", err)
	}
	if len(members) != 0 {
		t.Fatalf("group has %d member(s) after a rejected cross-tenant add, want 0", len(members))
	}
}

// --- Cross-tenant membership: refused at the DATABASE layer, bypassing Go entirely. ---

func TestGroupStore_AddMember_CrossTenantRejectedByDatabaseConstraint(t *testing.T) {
	f := newPrincipalTestFixture(t)
	ctx := context.Background()
	tenantA := f.mustCreateTenant(t, "T19a CrossTenant DB A")
	tenantB := f.mustCreateTenant(t, "T19a CrossTenant DB B")
	groupA, err := f.groupStore.Create(ctx, tenantA, &model.CreateGroupRequest{Name: "Tenant A Group DB Test"})
	if err != nil {
		t.Fatalf("create group: %v", err)
	}
	userB := f.mustCreateUser(t, tenantB)

	// Direct SQL, mirroring GroupStore.AddMember's own statement plus the new
	// tenant_id column -- but deliberately asserting the WRONG tenant_id
	// (tenant A, the group's tenant) against userB (tenant B), to prove the
	// V028 composite FK to users(id, tenant_id) is what refuses this, not
	// merely a Go-layer check that a raw SQL client could bypass.
	_, err = f.pool.Exec(ctx,
		`INSERT INTO group_members (group_id, user_id, tenant_id) VALUES ($1, $2, $3)`,
		groupA.ID, userB, tenantA,
	)
	if err == nil {
		t.Fatalf("cross-tenant group_members insert unexpectedly succeeded -- V028's composite FK to users(id, tenant_id) did not fire")
	}

	members, listErr := f.groupStore.ListMembers(ctx, groupA.ID)
	if listErr != nil {
		t.Fatalf("list members: %v", listErr)
	}
	if len(members) != 0 {
		t.Fatalf("group has %d member(s) after a DB-rejected insert, want 0", len(members))
	}
}
