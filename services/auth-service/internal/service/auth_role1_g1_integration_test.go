//go:build integration

// AUTH-ROLE-1 protected gate AR-G1: no platform-admin or tenant-admin
// authority from a role name. Both mint paths, AdminGuard, TenantGuard, the
// principal endpoint, the tenant-admin notification lookup, cross-tenant
// assignment, ForwardAuth permissions (every X-Roles element parses) and the
// seed scripts. Threshold: 0 accepted; every positive control passes.
//
// Plan cases (docs/evidence/auth-role-1/plan.md revision 3, "Abuse cases
// and bypass tests"):
//
//   - admin_named_tenant_role_not_platform_admin
//   - principal_filters_by_row
//   - tenant_admin_notification_by_row
//   - cross_tenant_role_assignment_refused (user and group)
//   - forward_auth_x_roles_parse (and AR-Q13: legacy invalid rows dropped)
//   - seed_scripts_system_rows_only
//
// Written by the independent gate-test implementer (see
// auth_role1_env_integration_test.go).
package service_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/cache"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/handler"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/service"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

// --- admin_named_tenant_role_not_platform_admin -----------------------------

// admin_named_tenant_role_not_platform_admin (R1). A tenant role row named
// like a platform scope (arPlatformScopeNames, inserted directly as a
// legacy row since R2 now refuses creating one), assigned once by a
// superadmin through the admin API and once by raw SQL, gives its holder no
// authority: on GenerateTokenPair and on GenerateImpersonationTokenPair,
// each checked on its own, the token carries no admin: scope and no derived
// scope at all (the holder has no other role), AdminGuard refuses it and
// TenantGuard refuses it for another tenant. The guards are also tried with
// forged, correctly signed tokens carrying near-miss admin scopes. Positive
// controls: the system superadmin row gives admin:* on both mint paths and
// passes both guards; a plain tenant role still yields its derived
// "<name>:read" scope on both paths, so the absence above is the skip, not a
// broken mint.
//
// Mutations:
//   - remove the `case store.IsPlatformScopeName(r.Name):` branch from
//     GenerateTokenPair: the login subtests see "admin:read" (and for
//     "admin:x" the scope "admin:x:read").
//   - the same in GenerateImpersonationTokenPair: the impersonation
//     subtests fail.
//   - AdminGuard back to strings.HasPrefix(scope, "admin:"): the forged
//     "admin:read" and "admin:tenants" tokens pass AdminGuard.
//   - TenantGuard accepting "admin:tenants" again: the forged admin:tenants
//     token crosses tenants.
//   - drop NFKC from NormalizeRoleName: the fullwidth row yields the
//     derived scope "\uff41dmin:read", which a prefix check alone would miss;
//     the test requires no derived scope at all.
func TestAuthRole1_ARG1_AdminNamedTenantRoleNotPlatformAdmin(t *testing.T) {
	a := newAREnv(t)
	tenant, other := a.newTenant(), a.newTenant()
	super, superTok := a.superadmin()

	accepted := 0
	type mint struct {
		name string
		tok  func(a *arEnv, u uuid.UUID) string
	}
	mints := []mint{
		{"GenerateTokenPair", func(a *arEnv, u uuid.UUID) string { return a.login(tenant, u).AccessToken }},
		{"GenerateImpersonationTokenPair", func(a *arEnv, u uuid.UUID) string { return a.impersonate(super, u) }},
	}
	// checkNoAuthority asserts tok carries no derived scope and no admin
	// authority at either guard, and that the token itself is otherwise
	// usable (TenantGuard admits it for its own tenant).
	checkNoAuthority := func(a *arEnv, what, tok string) {
		t := a.t
		t.Helper()
		scopes, _ := a.claimsOf(tok)
		if hasAdminScope(scopes) {
			accepted++
			t.Errorf("AR-G1 %s: token carries an admin scope: %v", what, scopes)
		}
		if len(scopes) != 0 {
			accepted++
			t.Errorf("AR-G1 %s: token carries derived scopes %v, want none (no derived scope for a platform scope name)", what, scopes)
		}
		if rec := a.req(http.MethodGet, arAdminProbe, tok, nil); rec.Code != http.StatusForbidden {
			accepted++
			t.Errorf("AR-G1 %s: AdminGuard status %d, want 403", what, rec.Code)
		}
		if rec := a.req(http.MethodGet, arTenantProbe, tok, nil, "X-Tenant-ID", other.String()); rec.Code != http.StatusForbidden {
			accepted++
			t.Errorf("AR-G1 %s: TenantGuard for another tenant status %d, want 403", what, rec.Code)
		}
		if rec := a.req(http.MethodGet, arTenantProbe, tok, nil, "X-Tenant-ID", tenant.String()); rec.Code != http.StatusOK {
			t.Fatalf("%s: control: TenantGuard for the token's own tenant status %d, want 200", what, rec.Code)
		}
	}

	for i, name := range arPlatformScopeNames {
		name := name
		t.Run(fmt.Sprintf("name_%d_%q", i, name), func(t *testing.T) {
			a := a.sub(t)
			role := a.legacyRole(tenant, name, false)
			viaAPI, viaSQL := a.newUser(tenant), a.newUser(tenant)
			if rec := a.req(http.MethodPost, "/v1/admin/users/"+viaAPI.String()+"/roles", superTok, map[string]any{"role_id": role}); rec.Code != http.StatusNoContent {
				t.Fatalf("superadmin assign of a same-tenant role: status %d body %s", rec.Code, rec.Body.String())
			}
			a.grantDirect(viaSQL, role)
			for _, u := range []struct {
				how string
				id  uuid.UUID
			}{{"assigned_by_superadmin", viaAPI}, {"assigned_by_raw_sql", viaSQL}} {
				for _, m := range mints {
					checkNoAuthority(a, fmt.Sprintf("%q %s %s", name, u.how, m.name), m.tok(a, u.id))
				}
			}
		})
	}

	t.Run("forged_near_miss_admin_scopes", func(t *testing.T) {
		a := a.sub(t)
		u := a.newUser(tenant)
		now := time.Now()
		for _, scopes := range [][]string{{"admin:read"}, {"admin:tenants"}, {"admin:"}, {"admin:**"}, {" admin:*"}, {"ADMIN:*"}, {"admin:*:read"}} {
			tok := a.signRaw(map[string]any{
				"iss": d98Issuer, "aud": []string{d98Audience}, "sub": u.String(), "tenant_id": tenant.String(),
				"jti": uuid.NewString(), "iat": now.Unix(), "exp": now.Add(10 * time.Minute).Unix(), "scopes": scopes,
			})
			if rec := a.req(http.MethodGet, arAdminProbe, tok, nil); rec.Code != http.StatusForbidden {
				accepted++
				t.Errorf("AR-G1 forged scopes %q: AdminGuard status %d, want 403", scopes, rec.Code)
			}
			if rec := a.req(http.MethodGet, arTenantProbe, tok, nil, "X-Tenant-ID", other.String()); rec.Code != http.StatusForbidden {
				accepted++
				t.Errorf("AR-G1 forged scopes %q: TenantGuard for another tenant status %d, want 403", scopes, rec.Code)
			}
		}
		// Control: the same forged shape with exactly admin:* passes both.
		tok := a.signRaw(map[string]any{
			"iss": d98Issuer, "aud": []string{d98Audience}, "sub": u.String(), "tenant_id": tenant.String(),
			"jti": uuid.NewString(), "iat": now.Unix(), "exp": now.Add(10 * time.Minute).Unix(), "scopes": []string{"admin:*"},
		})
		if rec := a.req(http.MethodGet, arAdminProbe, tok, nil); rec.Code != http.StatusOK {
			t.Errorf("control: forged admin:* AdminGuard status %d, want 200", rec.Code)
		}
	})

	t.Run("positive_control_system_superadmin", func(t *testing.T) {
		a := a.sub(t)
		target, _ := a.superadmin()
		for _, tok := range []struct{ how, tok string }{
			{"GenerateTokenPair", superTok},
			{"GenerateImpersonationTokenPair", a.impersonate(super, target)},
		} {
			scopes, _ := a.claimsOf(tok.tok)
			found := false
			for _, s := range scopes {
				found = found || s == "admin:*"
			}
			if !found {
				t.Errorf("control %s: system superadmin scopes %v, want admin:*", tok.how, scopes)
			}
			if rec := a.req(http.MethodGet, arAdminProbe, tok.tok, nil); rec.Code != http.StatusOK {
				t.Errorf("control %s: AdminGuard status %d, want 200", tok.how, rec.Code)
			}
			if rec := a.req(http.MethodGet, arTenantProbe, tok.tok, nil, "X-Tenant-ID", other.String()); rec.Code != http.StatusOK {
				t.Errorf("control %s: TenantGuard across tenants status %d, want 200", tok.how, rec.Code)
			}
		}
	})

	t.Run("positive_control_plain_role_still_derives", func(t *testing.T) {
		a := a.sub(t)
		u := a.newUser(tenant)
		a.grantDirect(u, a.legacyRole(tenant, "ar-editor", false))
		for _, m := range mints {
			scopes, _ := a.claimsOf(m.tok(a, u))
			if len(scopes) != 1 || scopes[0] != "ar-editor:read" {
				t.Errorf("control %s: plain role scopes %v, want [ar-editor:read]", m.name, scopes)
			}
		}
	})

	if accepted != 0 {
		t.Errorf("AR-G1 admin_named_tenant_role_not_platform_admin: %d accepted, threshold 0", accepted)
	}
}

// --- principal_filters_by_row ----------------------------------------------

// principal_filters_by_row (R3). The principal endpoint reports a role name
// only when its row may put the name in a token (IssuableInToken) and the
// name is not a platform scope name. The user holds the system tenant-admin
// and user rows, a plain tenant role, and legacy rows: tenant-owned rows
// named like reserved roles (case and white-space variants and a fullwidth
// one), platform scope names, and a system-tenant row with a reserved name
// that is not is_system. Only the first three are reported. Positive
// control: those three, exactly.
//
// Mutation: report every role.Name in GetUserPrincipal (drop the filter):
// the legacy names appear. Drop only the IsPlatformScopeName half: "admin",
// "service" and the others appear.
func TestAuthRole1_ARG1_PrincipalFiltersByRow(t *testing.T) {
	a := newAREnv(t)
	tenant := a.newTenant()
	u := a.newUser(tenant)
	a.grantDirect(u, a.systemRoleID("tenant-admin"))
	a.grantDirect(u, a.systemRoleID("user"))
	a.grantDirect(u, a.legacyRole(tenant, "ar-editor", false))
	legacy := []string{"superadmin", "tenant-admin", "Department-Admin ", "\uff53uperadmin", "tenant\u200d-admin"}
	legacy = append(legacy, arPlatformScopeNames...)
	legacy = append(legacy, "service:x")
	for _, n := range legacy {
		a.grantDirect(u, a.legacyRole(tenant, n, false))
	}
	a.grantDirect(u, a.legacyRole(systemTenantID, "Scan-Exception-Approver", false))

	got := a.principalRoles(u)
	sort.Strings(got)
	want := []string{"ar-editor", "tenant-admin", "user"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("AR-G1 principal_filters_by_row: roles %q, want exactly %q", got, want)
	}
}

// --- tenant_admin_notification_by_row --------------------------------------

// tenant_admin_notification_by_row (R3). The tenant-admin notification
// lookup returns the tenant's active users holding the system tenant's
// is_system tenant-admin row. A tenant-owned row named exactly tenant-admin
// (a legacy row) does not count; another tenant's admin is not listed.
// Positive control: the system-row holder is listed, and only them.
//
// Mutation: drop `AND r.tenant_id = $3 AND r.is_system` from
// GetUserIDsBySystemRole (the pre-AUTH-ROLE-1 GetUserIDsByRoleName): the
// tenant-owned row's holder is listed too.
func TestAuthRole1_ARG1_TenantAdminNotificationByRow(t *testing.T) {
	a := newAREnv(t)
	tenant := a.newTenant()
	real := a.newUser(tenant)
	a.grantDirect(real, a.systemRoleID("tenant-admin"))
	byName := a.newUser(tenant)
	a.grantDirect(byName, a.legacyRole(tenant, "tenant-admin", false))
	other := a.newTenant()
	a.grantDirect(a.newUser(other), a.systemRoleID("tenant-admin")) // another tenant's admin

	rec := a.internalGet("/internal/v1/tenants/" + tenant.String() + "/admin-user-ids")
	if rec.Code != http.StatusOK {
		t.Fatalf("admin-user-ids: status %d body %s", rec.Code, rec.Body.String())
	}
	var body struct {
		UserIDs []string `json:"user_ids"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(body.UserIDs) != 1 || body.UserIDs[0] != real.String() {
		t.Errorf("AR-G1 tenant_admin_notification_by_row: user_ids %v, want exactly [%s] (the tenant-owned tenant-admin holder %s must not be listed)",
			body.UserIDs, real, byName)
	}
}

// --- cross_tenant_role_assignment_refused ----------------------------------

// cross_tenant_role_assignment_refused (R3), user and group. Admin role
// assignment refuses a role owned by another tenant, and a system-tenant
// row that is not is_system, with 422 cross-tenant-role and no row written.
// Positive controls: a system-tenant is_system row (user) and the owner
// tenant's own role are assigned, on both paths.
//
// Mutations: drop the assignableAcrossTenants check in
// RoleStore.AssignToUserAuditingReset (the user cases are accepted), or in
// GroupStore.AddRole (the group cases are accepted); make
// assignableAcrossTenants ignore is_system (the system non-system row is
// accepted).
func TestAuthRole1_ARG1_CrossTenantRoleAssignmentRefused(t *testing.T) {
	a := newAREnv(t)
	_, superTok := a.superadmin()
	ta, tb := a.newTenant(), a.newTenant()
	ownRole := a.legacyRole(ta, "ar-own-"+uuid.NewString()[:8], false)
	foreign := a.legacyRole(tb, "ar-foreign-"+uuid.NewString()[:8], false)
	systemPlain := a.legacyRole(systemTenantID, "ar-system-plain-"+uuid.NewString()[:8], false)
	systemUser := a.systemRoleID("user")

	accepted := 0
	user := a.newUser(ta)
	group := a.newGroup(ta)
	paths := []struct {
		name  string
		path  string
		holds func(role uuid.UUID) bool
	}{
		{"user", "/v1/admin/users/" + user.String() + "/roles", func(r uuid.UUID) bool { return a.holds(user, r) }},
		{"group", "/v1/admin/groups/" + group.String() + "/roles", func(r uuid.UUID) bool { return a.groupHolds(group, r) }},
	}
	for _, p := range paths {
		for _, c := range []struct {
			name string
			role uuid.UUID
		}{{"another_tenants_role", foreign}, {"system_tenant_non_system_row", systemPlain}} {
			rec := a.req(http.MethodPost, p.path, superTok, map[string]any{"role_id": c.role})
			if is2xx(rec.Code) || p.holds(c.role) {
				accepted++
				t.Errorf("AR-G1 cross_tenant_role_assignment_refused %s/%s: status %d, row written %v; want refused",
					p.name, c.name, rec.Code, p.holds(c.role))
			} else if rec.Code != http.StatusUnprocessableEntity || problemTitle(rec) != "cross-tenant-role" {
				t.Errorf("%s/%s: status %d title %q, want 422 cross-tenant-role", p.name, c.name, rec.Code, problemTitle(rec))
			}
		}
		for _, c := range []struct {
			name string
			role uuid.UUID
		}{{"system_is_system_row", systemUser}, {"own_tenant_role", ownRole}} {
			rec := a.req(http.MethodPost, p.path, superTok, map[string]any{"role_id": c.role})
			if rec.Code != http.StatusNoContent || !p.holds(c.role) {
				t.Errorf("control %s/%s: status %d body %s, held %v; want 204 and the row", p.name, c.name, rec.Code, rec.Body.String(), p.holds(c.role))
			}
		}
	}
	if accepted != 0 {
		t.Errorf("AR-G1 cross_tenant_role_assignment_refused: %d accepted, threshold 0", accepted)
	}
}

// --- forward_auth_x_roles_parse ----------------------------------------------

var (
	arXRolesResource = regexp.MustCompile(`^[a-z][a-z0-9_-]*$`)
	arXRolesAction   = regexp.MustCompile(`^[a-z0-9][a-z0-9_:-]*$`)
)

// forward_auth_x_roles_parse (R2, AR-Q10, AR-Q13). Every element of
// ForwardAuth's comma-joined X-Roles splits at the first ':' into one
// resource and one action that follow R2's field rules, the resource is not
// a platform scope name, and no element starts with "admin:". The user's
// role holds two permissions made through the tenant API ("documents:read"
// and the seeded-style "gate" / "1:approve", which needs the first-':'
// split) and legacy rows inserted by raw SQL that break the rules (a comma
// in either field, '*', white space, upper case, and the platform names
// admin, service and processing-authorization as resource). The legacy
// rows are dropped: X-Roles is exactly the two valid elements.
//
// Mutation: remove the ValidPermissionFields filter in
// ForwardAuthHandler.Handle: X-Roles carries "x,admin:read",
// "documents:read,admin:*", "admin:read" and the others.
func TestAuthRole1_ARG1_ForwardAuthXRolesParse(t *testing.T) {
	a := newAREnv(t)
	ctx := context.Background()
	redis := newTestRedis(t)
	tenant := a.newTenant()
	_, adminTok := a.tenantAdmin(tenant)

	role := a.legacyRole(tenant, "ar-fa-"+uuid.NewString()[:8], false)
	var valid []string
	for _, f := range [][2]string{{"documents", "read"}, {"gate", "1:approve"}} {
		rec := a.req(http.MethodPost, "/v1/tenant/permissions", adminTok, map[string]any{"resource_type": f[0], "action": f[1], "name": f[0] + ":" + f[1]})
		if rec.Code != http.StatusCreated {
			t.Fatalf("control: tenant permission %s:%s: status %d body %s", f[0], f[1], rec.Code, rec.Body.String())
		}
		a.exec(`INSERT INTO role_permissions (role_id, permission_id) VALUES ($1, $2)`, role, mustID(t, rec))
		valid = append(valid, f[0]+":"+f[1])
	}
	for _, f := range [][2]string{
		{"x,admin", "read"}, {"documents", "read,admin:*"}, {"admin", "read"}, {"service", "documents"},
		{"processing-authorization", "halt"}, {"Docs", "read"}, {"documents", " write"}, {"reports", "read *"},
		{"admin:x", "read"}, {"\uff41dmin", "read"},
	} {
		a.legacyPermission(tenant, role, f[0], f[1])
	}
	u := a.newUser(tenant)
	a.grantDirect(u, role)
	tok := a.login(tenant, u).AccessToken

	markRevocationLoaded(t, redis)
	fa := handler.NewForwardAuthHandler(a.jwtSvc, cache.NewRBACCache(redis, time.Minute, a.perms), a.audit, handler.NewRedisRevocationChecker(redis))
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, "/auth/forward", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	rec := httptest.NewRecorder()
	fa.Handle(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("ForwardAuth: status %d body %s", rec.Code, rec.Body.String())
	}
	header := rec.Header().Get("X-Roles")
	var elems []string
	if header != "" {
		elems = strings.Split(header, ",")
	}
	bad := 0
	for _, el := range elems {
		res, act, ok := strings.Cut(el, ":")
		switch {
		case !ok || !arXRolesResource.MatchString(res) || !arXRolesAction.MatchString(act):
			bad++
			t.Errorf("AR-G1 forward_auth_x_roles_parse: element %q does not split into one resource and one action", el)
		case strings.HasPrefix(el, "admin:") || res == "admin" || res == "service" || res == "processing-authorization":
			bad++
			t.Errorf("AR-G1 forward_auth_x_roles_parse: element %q looks like an issued scope", el)
		}
	}
	sort.Strings(elems)
	sort.Strings(valid)
	if strings.Join(elems, "|") != strings.Join(valid, "|") {
		t.Errorf("AR-G1 forward_auth_x_roles_parse: X-Roles %q, want exactly %q (legacy invalid rows dropped)", elems, valid)
	}
	if bad != 0 {
		t.Errorf("AR-G1 forward_auth_x_roles_parse: %d elements accepted that break the contract, threshold 0", bad)
	}
}

// --- seed_scripts_system_rows_only ------------------------------------------

// arScriptSQL returns the SQL text of the two operator scripts, read from
// the repository so the test runs what the scripts run (R4).
func arScriptSQL(t *testing.T) map[string]string {
	t.Helper()
	read := func(rel string) string {
		raw, err := os.ReadFile(filepath.Join("..", "..", "..", "..", rel))
		if err != nil {
			t.Fatalf("read %s: %v", rel, err)
		}
		return strings.ReplaceAll(string(raw), "\r\n", "\n")
	}
	between := func(src, start, end, what string) string {
		i := strings.Index(src, start)
		if i < 0 {
			t.Fatalf("%s: start marker %q not found", what, start)
		}
		rest := src[i+len(start):]
		j := strings.Index(rest, end)
		if j < 0 {
			t.Fatalf("%s: end marker %q not found", what, end)
		}
		return rest[:j]
	}
	seed := read(filepath.Join("services", "auth-service", "scripts", "seed-admin.sh"))
	ops := read(filepath.Join("scripts", "VeridexAuthOps.psm1"))
	fn := between(ops, "function Get-VxSuperadminCreateSql {", "\n}\n", "Get-VxSuperadminCreateSql")
	return map[string]string{
		"seed-admin.sh":             between(seed, "<<'SQL'\n", "\nSQL\n", "seed-admin.sh heredoc"),
		"Get-VxSuperadminCreateSql": between(fn, "return @\"\n", "\n\"@", "Get-VxSuperadminCreateSql here-string"),
	}
}

// arPsqlStatements splits a psql script into statements the way psql sends
// them (a ';' ending a line that is not a comment ends a statement) and
// substitutes :'name' variables as quoted literals, as psql does.
func arPsqlStatements(t *testing.T, sql string, vars map[string]string) []string {
	t.Helper()
	varRe := regexp.MustCompile(`:'([a-z_]+)'`)
	var out []string
	var cur strings.Builder
	sc := bufio.NewScanner(strings.NewReader(sql))
	for sc.Scan() {
		line := sc.Text()
		cur.WriteString(line)
		cur.WriteString("\n")
		trimmed := strings.TrimSpace(line)
		if !strings.HasPrefix(trimmed, "--") && strings.HasSuffix(trimmed, ";") {
			out = append(out, cur.String())
			cur.Reset()
		}
	}
	// Trailing comments are ignored, as psql ignores them.
	if arSQLWithoutComments(cur.String()) != "" {
		t.Fatalf("script ends without ';': %q", cur.String())
	}
	for i, s := range out {
		out[i] = varRe.ReplaceAllStringFunc(s, func(m string) string {
			name := varRe.FindStringSubmatch(m)[1]
			v, ok := vars[name]
			if !ok {
				t.Fatalf("script uses psql variable %q the test does not set", name)
			}
			return "'" + strings.ReplaceAll(v, "'", "''") + "'"
		})
	}
	return out
}

// arSQLWithoutComments drops "--" comment lines and trims the rest.
func arSQLWithoutComments(stmt string) string {
	var keep []string
	for _, l := range strings.Split(stmt, "\n") {
		if t := strings.TrimSpace(l); t != "" && !strings.HasPrefix(t, "--") {
			keep = append(keep, t)
		}
	}
	return strings.Join(keep, " ")
}

// seed_scripts_system_rows_only (R4). The SQL of seed-admin.sh's heredoc
// and of Get-VxSuperadminCreateSql, extracted from the files, runs as psql
// with ON_ERROR_STOP would (statement by statement, stopping at the first
// error), as the superuser. With tenant-owned rows named superadmin and
// tenant-admin present, the new admin holds exactly the system tenant's
// is_system superadmin and tenant-admin rows. With the system superadmin
// row missing (in a rolled-back transaction: its is_system flag cleared, or
// the row deleted), the script fails, and nothing is left assigned. For the
// failure runs the script's own BEGIN and COMMIT are left out: the test's
// outer transaction stands in for them, so the failure can be rolled back.
//
// Mutations: drop `AND r.tenant_id = '00000000-...'` from either script's
// role INSERT (the tenant-owned rows are assigned too); drop `AND
// r.is_system` (the non-system case is assigned); drop the final
// `SELECT 1 / (count(*) = 2)::int` check (a missing system row no longer
// fails the script).
func TestAuthRole1_ARG1_SeedScriptsSystemRowsOnly(t *testing.T) {
	a := newAREnv(t)
	ctx := context.Background()
	scripts := arScriptSQL(t)
	other := a.newTenant()
	tenantSuper := a.legacyRole(other, "superadmin", false)
	tenantTA := a.legacyRole(other, "tenant-admin", false)
	// A system-tenant row with a reserved-looking name that is not is_system.
	systemPlain := a.legacyRole(systemTenantID, "Superadmin", false)
	sysSuper, sysTA := a.systemRoleID("superadmin"), a.systemRoleID("tenant-admin")

	vars := func(email string) map[string]string {
		return map[string]string{
			"tenant_id": systemTenantID.String(), "admin_email": email,
			"admin_hash": "ar1-test-hash-" + email, "admin_name": "AUTH-ROLE-1 seed test",
		}
	}
	userByEmail := func(email string) (uuid.UUID, bool) {
		var id uuid.UUID
		err := a.seed.QueryRow(ctx, `SELECT id FROM users WHERE tenant_id = $1 AND email = $2`, systemTenantID, email).Scan(&id)
		return id, err == nil
	}
	cleanupEmail := func(email string) {
		t.Cleanup(func() {
			_, _ = a.seed.Exec(context.Background(), `DELETE FROM users WHERE tenant_id = $1 AND email = $2`, systemTenantID, email)
		})
	}
	// run executes stmts on conn, stopping at the first error.
	run := func(conn *pgx.Conn, stmts []string) error {
		for _, s := range stmts {
			if _, err := conn.Exec(ctx, s); err != nil {
				return err
			}
		}
		return nil
	}
	connect := func() *pgx.Conn {
		conn, err := pgx.Connect(ctx, mustEnv("TEST_DATABASE_URL", "postgres://postgres:postgres@localhost:15432/authtest?sslmode=disable"))
		if err != nil {
			t.Fatalf("connect: %v", err)
		}
		return conn
	}

	accepted := 0
	for name, sql := range scripts {
		name, sql := name, sql
		t.Run(name+"/tenant_rows_present", func(t *testing.T) {
			email := "ar1-seed-" + uuid.NewString()[:8] + "@example.com"
			cleanupEmail(email)
			conn := connect()
			defer conn.Close(ctx)
			if err := run(conn, arPsqlStatements(t, sql, vars(email))); err != nil {
				t.Fatalf("positive control: script failed with both system rows present: %v", err)
			}
			u, ok := userByEmail(email)
			if !ok {
				t.Fatalf("script did not create the admin")
			}
			if !a.holds(u, sysSuper) || !a.holds(u, sysTA) {
				t.Errorf("control: admin does not hold both system rows (superadmin %v, tenant-admin %v)", a.holds(u, sysSuper), a.holds(u, sysTA))
			}
			for _, r := range []uuid.UUID{tenantSuper, tenantTA, systemPlain} {
				if a.holds(u, r) {
					accepted++
					n, _ := a.roleRow(r)
					t.Errorf("AR-G1 seed_scripts_system_rows_only %s: assigned the non-system row %q (%s)", name, n, r)
				}
			}
			if got := a.heldRoleNames(u); len(got) != 2 {
				t.Errorf("%s: admin holds %v, want exactly the two system rows", name, got)
			}
			// Idempotent: a second run succeeds and changes nothing.
			if err := run(conn, arPsqlStatements(t, sql, vars(email))); err != nil {
				t.Errorf("%s re-run failed: %v", name, err)
			}
			if got := a.heldRoleNames(u); len(got) != 2 {
				t.Errorf("%s re-run: admin holds %v, want the same two system rows", name, got)
			}
		})

		for _, missing := range []struct {
			name string
			sql  string
		}{
			{"system_superadmin_not_is_system", `UPDATE roles SET is_system = false WHERE id = $1`},
			{"system_superadmin_deleted", `DELETE FROM roles WHERE id = $1`},
		} {
			missing := missing
			t.Run(name+"/"+missing.name, func(t *testing.T) {
				email := "ar1-seed-miss-" + uuid.NewString()[:8] + "@example.com"
				cleanupEmail(email)
				conn := connect()
				defer conn.Close(ctx)
				tx, err := conn.Begin(ctx)
				if err != nil {
					t.Fatalf("begin: %v", err)
				}
				defer tx.Rollback(ctx) //nolint:errcheck // always rolled back
				if _, err := tx.Exec(ctx, missing.sql, sysSuper); err != nil {
					t.Fatalf("make the system row missing: %v", err)
				}
				var stmts []string
				for _, s := range arPsqlStatements(t, sql, vars(email)) {
					switch body := strings.ToUpper(arSQLWithoutComments(s)); {
					case body == "BEGIN;" || body == "COMMIT;":
						continue
					case strings.Contains(body, "COMMIT") || strings.Contains(body, "ROLLBACK") || strings.Contains(body, "BEGIN"):
						// Never let script text end the outer transaction: that
						// would commit the missing-row fixture.
						t.Fatalf("script statement controls the transaction: %q", s)
					}
					stmts = append(stmts, s)
				}
				var runErr error
				for _, s := range stmts {
					if _, runErr = tx.Exec(ctx, s); runErr != nil {
						break
					}
				}
				if runErr == nil {
					accepted++
					t.Errorf("AR-G1 seed_scripts_system_rows_only %s with %s: the script succeeded, want it to fail", name, missing.name)
				} else if !strings.Contains(runErr.Error(), "division by zero") {
					t.Logf("%s with %s: failed with %v", name, missing.name, runErr)
				}
			})
		}
	}
	// The rolled-back runs left the system rows as they were.
	var n int
	if err := a.seed.QueryRow(ctx, `SELECT count(*) FROM roles WHERE id = ANY($1) AND is_system`, []uuid.UUID{sysSuper, sysTA}).Scan(&n); err != nil || n != 2 {
		t.Fatalf("system rows after the test: %d is_system rows (err %v), want 2", n, err)
	}
	if accepted != 0 {
		t.Errorf("AR-G1 seed_scripts_system_rows_only: %d accepted, threshold 0", accepted)
	}
}

// --- legacy_cross_tenant_row_grants_nothing (build review B1-S2) -------------

// legacy_cross_tenant_row_grants_nothing (R3; build review B1-S2). R3 refuses
// a new cross-tenant assignment, but a user_roles row written before it (here
// by raw SQL) can still give a tenant-A user tenant B's non-system role
// "foreign-editor". That row grants nothing anywhere: GenerateTokenPair,
// GenerateImpersonationTokenPair (whose role read runs under platform scope,
// so it sees the foreign row) and the principal endpoint (also platform
// scope) all leave "foreign-editor" out of roles, and the two mint paths
// leave "foreign-editor:read" out of scopes. The login case is a regression
// check: tenant-scope RLS already hides the row there. Positive controls: the
// same user's own tenant-A plain role and the system tenant's is_system
// tenant-admin row still appear, by name in roles and as "<name>:read" in
// scopes on both mint paths, and by name on the principal endpoint. The
// fixture is checked to be the real hazard: the superuser sees the user
// holding tenant B's row.
//
// Build review B2-R2 adds a second legacy row: the same user holds, by raw
// SQL, a system-tenant role with is_system = false ("ar-sys-plain-<id>"),
// which tenant scope can read (shared_catalogue, migration 034), so it also
// reaches the login read. It too is left out of roles and of
// "<name>:read" on both mint paths, and off the principal endpoint.
//
// Mutations (run for B2-R2, both fail this test):
//   - Y1: GrantsInTenant admits any system-tenant row (return
//     `IssuableInToken(r) && (r.TenantID == userTenant || r.TenantID ==
//     systemTenantID)`, dropping is_system): login, impersonation and the
//     principal all carry "ar-sys-plain-<id>".
//   - Y2: in GenerateTokenPair replace `store.GrantsInTenant(r, user.TenantID)`
//     with `store.IssuableInToken(r)`: the login token carries
//     "ar-sys-plain-<id>" and "ar-sys-plain-<id>:read".
//
// Mutations (run for B1-S2, both fail this test):
//   - in GenerateImpersonationTokenPair replace
//     `store.GrantsInTenant(r, target.TenantID)` with `store.IssuableInToken(r)`:
//     the impersonation token carries roles "foreign-editor" and scope
//     "foreign-editor:read".
//   - in GetUserPrincipal replace `store.GrantsInTenant(role, user.TenantID)`
//     with `store.IssuableInToken(role)`: the principal lists "foreign-editor".
func TestAuthRole1_ARG1_LegacyCrossTenantRowGrantsNothing(t *testing.T) {
	a := newAREnv(t)
	super, _ := a.superadmin()
	ta, tb := a.newTenant(), a.newTenant()
	const foreignName = "foreign-editor"
	foreign := a.legacyRole(tb, foreignName, false)
	ownName := "ar-own-editor-" + uuid.NewString()[:8]
	own := a.legacyRole(ta, ownName, false)

	// B2-R2: a system-tenant row with is_system = false, which tenant scope
	// can read (shared_catalogue, migration 034).
	sysPlainName := "ar-sys-plain-" + uuid.NewString()[:8]
	sysPlain := a.legacyRole(systemTenantID, sysPlainName, false)

	u := a.newUser(ta)
	a.grantDirect(u, foreign) // the legacy cross-tenant rows R3 now refuses
	a.grantDirect(u, sysPlain)
	a.grantDirect(u, own)
	a.grantDirect(u, a.systemRoleID("tenant-admin"))
	if !a.holds(u, foreign) {
		t.Fatalf("fixture: the tenant-A user does not hold tenant B's %q row", foreignName)
	}
	if !a.holds(u, sysPlain) {
		t.Fatalf("fixture: the tenant-A user does not hold the system-tenant non-is_system %q row", sysPlainName)
	}
	legacy := []string{foreignName, sysPlainName}

	contains := func(list []string, s string) bool {
		for _, x := range list {
			if x == s {
				return true
			}
		}
		return false
	}
	accepted := 0
	for _, m := range []struct {
		name string
		tok  func() string
	}{
		{"GenerateTokenPair", func() string { return a.login(ta, u).AccessToken }},
		{"GenerateImpersonationTokenPair", func() string { return a.impersonate(super, u) }},
	} {
		scopes, roles := a.claimsOf(m.tok())
		for _, name := range legacy {
			if contains(roles, name) {
				accepted++
				t.Errorf("AR-G1 legacy_cross_tenant_row_grants_nothing %s: roles %q carry the cross-tenant %q", m.name, roles, name)
			}
			if contains(scopes, name+":read") {
				accepted++
				t.Errorf("AR-G1 legacy_cross_tenant_row_grants_nothing %s: scopes %q carry the cross-tenant %q", m.name, scopes, name+":read")
			}
		}
		for _, want := range []string{ownName, "tenant-admin"} {
			if !contains(roles, want) || !contains(scopes, want+":read") {
				t.Errorf("control %s: roles %q scopes %q, want %q in roles and %q in scopes", m.name, roles, scopes, want, want+":read")
			}
		}
	}

	got := a.principalRoles(u)
	for _, name := range legacy {
		if contains(got, name) {
			accepted++
			t.Errorf("AR-G1 legacy_cross_tenant_row_grants_nothing principal: roles %q list the cross-tenant %q", got, name)
		}
	}
	for _, want := range []string{ownName, "tenant-admin"} {
		if !contains(got, want) {
			t.Errorf("control principal: roles %q, want %q", got, want)
		}
	}

	if accepted != 0 {
		t.Errorf("AR-G1 legacy_cross_tenant_row_grants_nothing: %d accepted, threshold 0", accepted)
	}
}

// --- legacy_cross_tenant_row_grants_no_permission (build review B2-R1) -------

// legacy_cross_tenant_row_grants_no_permission (R3; build reviews B2-R1,
// B2-S1). Under tenant scope the shared_catalogue policies (migration 034)
// let a tenant read every system-tenant role, its role_permissions and its
// permissions, is_system or not. A tenant-A user holds, by legacy raw-SQL
// rows that R3 now refuses, two system-tenant roles with is_system = false:
// one directly (user_roles), carrying the system-tenant permission
// "zzsysdirect-<id>:read", and one through a tenant-A group (group_roles),
// carrying "zzsysgroup-<id>:read". Neither permission reaches ForwardAuth's
// X-Roles, and /v1/rbac/check (the user checking itself, through
// JWTValidation, TenantGuard and TenantScope) denies each; the direct and
// the group case are each checked on its own. Positive controls on the same
// user: a tenant-A role held directly ("zzowndirect-<id>:read") and one held
// through the same group ("zzowngroup-<id>:read") appear in X-Roles and are
// allowed, and the seeded system is_system tenant-admin row, held directly,
// still grants its "user:manage". The fixture is checked to be the real
// hazard: the superuser sees both legacy rows. Every fixture row is written
// before the first read and nothing changes after it, and the user is new,
// so the RBAC cache (keyed by user, scope and rbac_generation) cannot serve
// an older answer.
//
// Mutations (run for B2-R1):
//   - (a) drop `AND (r.tenant_id = u.tenant_id OR (r.tenant_id = $2 AND
//     r.is_system))` from the user_roles branch of
//     PermissionStore.GetUserPermissions: the direct case fails (X-Roles
//     carries zzsysdirect, rbac/check allows it); the group case still
//     passes.
//   - (b) drop it from the group_roles branch: the group case fails; the
//     direct case still passes.
//   - (c) change `OR (r.tenant_id = $2 AND r.is_system)` to
//     `OR r.tenant_id = $2` in both branches: both cases fail.
func TestAuthRole1_ARG1_LegacyCrossTenantRowGrantsNoPermission(t *testing.T) {
	a := newAREnv(t)
	ctx := context.Background()
	redis := newTestRedis(t)
	ta := a.newTenant()
	sfx := uuid.NewString()[:8]

	// sysPerm makes a system-tenant permission on role and removes the
	// permission row when the test ends (legacyRole removes the role).
	sysPerm := func(role uuid.UUID, resource string) {
		id := a.legacyPermission(systemTenantID, role, resource, "read")
		t.Cleanup(func() { _, _ = a.seed.Exec(context.Background(), `DELETE FROM permissions WHERE id = $1`, id) })
	}
	sysDirect := a.legacyRole(systemTenantID, "ar-sys-direct-"+sfx, false)
	sysPerm(sysDirect, "zzsysdirect-"+sfx)
	sysGroup := a.legacyRole(systemTenantID, "ar-sys-group-"+sfx, false)
	sysPerm(sysGroup, "zzsysgroup-"+sfx)
	ownDirect := a.legacyRole(ta, "ar-own-direct-"+sfx, false)
	a.legacyPermission(ta, ownDirect, "zzowndirect-"+sfx, "read")
	ownGroup := a.legacyRole(ta, "ar-own-group-"+sfx, false)
	a.legacyPermission(ta, ownGroup, "zzowngroup-"+sfx, "read")

	u := a.newUser(ta)
	group := a.newGroup(ta)
	a.exec(`INSERT INTO group_members (group_id, user_id, tenant_id) VALUES ($1, $2, $3)`, group, u, ta)
	a.grantDirect(u, sysDirect) // legacy rows R3 now refuses
	a.exec(`INSERT INTO group_roles (group_id, role_id) VALUES ($1, $2)`, group, sysGroup)
	a.grantDirect(u, ownDirect)
	a.exec(`INSERT INTO group_roles (group_id, role_id) VALUES ($1, $2)`, group, ownGroup)
	a.grantDirect(u, a.systemRoleID("tenant-admin"))
	if !a.holds(u, sysDirect) || !a.groupHolds(group, sysGroup) {
		t.Fatalf("fixture: the legacy system-tenant non-is_system rows are not in place")
	}
	tok := a.login(ta, u).AccessToken

	markRevocationLoaded(t, redis)
	rbacCache := cache.NewRBACCache(redis, time.Minute, a.perms)
	fa := handler.NewForwardAuthHandler(a.jwtSvc, rbacCache, a.audit, handler.NewRedisRevocationChecker(redis))
	freq, _ := http.NewRequestWithContext(ctx, http.MethodGet, "/auth/forward", nil)
	freq.Header.Set("Authorization", "Bearer "+tok)
	frec := httptest.NewRecorder()
	fa.Handle(frec, freq)
	if frec.Code != http.StatusOK {
		t.Fatalf("ForwardAuth: status %d body %s", frec.Code, frec.Body.String())
	}
	xroles := map[string]bool{}
	if h := frec.Header().Get("X-Roles"); h != "" {
		for _, el := range strings.Split(h, ",") {
			xroles[el] = true
		}
	}

	rbacH := handler.NewRBACHandler(service.NewRBACService(rbacCache, a.perms, a.roles), a.users)
	rr := chi.NewRouter()
	rr.Use(middleware.JWTValidation(a.jwtSvc))
	rr.Use(middleware.TenantGuard)
	rr.Use(middleware.TenantScope(store.WithTenant))
	rr.Post("/v1/rbac/check", rbacH.Check)
	allowed := func(resource, action string) bool {
		body, _ := json.Marshal(model.RBACCheckRequest{UserID: u, ResourceType: resource, Action: action})
		req := httptest.NewRequest(http.MethodPost, "/v1/rbac/check", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+tok)
		req.Header.Set("X-Tenant-ID", ta.String())
		rec := httptest.NewRecorder()
		rr.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("rbac/check %s:%s: status %d body %s", resource, action, rec.Code, rec.Body.String())
		}
		var out model.RBACCheckResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("decode rbac/check: %v", err)
		}
		return out.Allowed
	}

	accepted := 0
	for _, c := range []struct{ name, resource string }{
		{"direct", "zzsysdirect-" + sfx},
		{"group", "zzsysgroup-" + sfx},
	} {
		if xroles[c.resource+":read"] {
			accepted++
			t.Errorf("AR-G1 legacy_cross_tenant_row_grants_no_permission %s: X-Roles carries %q from a system-tenant non-is_system role", c.name, c.resource+":read")
		}
		if allowed(c.resource, "read") {
			accepted++
			t.Errorf("AR-G1 legacy_cross_tenant_row_grants_no_permission %s: rbac/check allows %q from a system-tenant non-is_system role", c.name, c.resource+":read")
		}
	}
	for _, c := range []struct{ name, resource, action string }{
		{"own tenant role, direct", "zzowndirect-" + sfx, "read"},
		{"own tenant role, group", "zzowngroup-" + sfx, "read"},
		{"system is_system tenant-admin, direct", "user", "manage"},
	} {
		if !xroles[c.resource+":"+c.action] {
			t.Errorf("control %s: X-Roles %q lacks %q", c.name, frec.Header().Get("X-Roles"), c.resource+":"+c.action)
		}
		if !allowed(c.resource, c.action) {
			t.Errorf("control %s: rbac/check denies %q", c.name, c.resource+":"+c.action)
		}
	}
	if accepted != 0 {
		t.Errorf("AR-G1 legacy_cross_tenant_row_grants_no_permission: %d accepted, threshold 0", accepted)
	}
}
