package middleware

// AUTH-ROLE-1 protected gate AR-G1, unit level (plan revision 3, R1):
// AdminGuard and TenantGuard's cross-tenant check admit only the exact
// scope admin:*. Written by the independent gate-test implementer (lean
// operating guide Section 2A.4, ledger row O141), not by the builder.
//
// Mutations: AdminGuard back to strings.HasPrefix(scope, "admin:") (the
// "admin:read", "admin:tenants", "admin:" and "admin:x:read" cases pass);
// TenantGuard accepting "admin:tenants" again, or any prefix match (the
// cross-tenant cases pass).

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

var arNearMissAdminScopes = [][]string{
	nil, {}, {"admin:read"}, {"admin:tenants"}, {"admin:"}, {"admin:**"}, {"admin:* "}, {" admin:*"},
	{"ADMIN:*"}, {"Admin:*"}, {"admin:x:read"}, {"admin"}, {"admin*"}, {"user:*", "service:documents"},
	{"processing-authorization:halt"}, {"\uff41dmin:*"},
}

func arRun(guard func(http.Handler) http.Handler, claims *UserClaims, tenantHeader string) (int, bool) {
	reached := false
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		reached = true
		w.WriteHeader(http.StatusOK)
	})
	r := httptest.NewRequest(http.MethodGet, "/x", nil)
	if tenantHeader != "" {
		r.Header.Set("X-Tenant-ID", tenantHeader)
	}
	if claims != nil {
		r = r.WithContext(context.WithValue(r.Context(), CtxKeyUser, claims))
	}
	rec := httptest.NewRecorder()
	guard(next).ServeHTTP(rec, r)
	return rec.Code, reached
}

const (
	arTenantA = "11111111-1111-4111-8111-111111111111"
	arTenantB = "22222222-2222-4222-8222-222222222222"
)

func TestAuthRole1_AdminGuardExactScopeOnly(t *testing.T) {
	for _, scopes := range arNearMissAdminScopes {
		code, reached := arRun(AdminGuard, &UserClaims{TenantID: arTenantA, Roles: []string{"admin"}, Scopes: scopes}, "")
		if reached || code != http.StatusForbidden {
			t.Errorf("AR-G1 AdminGuard admitted scopes %q (status %d)", scopes, code)
		}
	}
	// Positive control: exactly admin:*, alone or among other scopes.
	for _, scopes := range [][]string{{"admin:*"}, {"user:*", "admin:*"}} {
		if code, reached := arRun(AdminGuard, &UserClaims{TenantID: arTenantA, Scopes: scopes}, ""); !reached || code != http.StatusOK {
			t.Errorf("control: AdminGuard refused %q (status %d)", scopes, code)
		}
	}
	if code, reached := arRun(AdminGuard, nil, ""); reached || code != http.StatusForbidden {
		t.Errorf("AdminGuard admitted a request without claims (status %d)", code)
	}
}

func TestAuthRole1_TenantGuardCrossTenantExactScopeOnly(t *testing.T) {
	for _, scopes := range arNearMissAdminScopes {
		code, reached := arRun(TenantGuard, &UserClaims{TenantID: arTenantA, Scopes: scopes}, arTenantB)
		if reached || code != http.StatusForbidden {
			t.Errorf("AR-G1 TenantGuard let scopes %q cross tenants (status %d)", scopes, code)
		}
		// Control: the same token for its own tenant passes.
		if code, reached := arRun(TenantGuard, &UserClaims{TenantID: arTenantA, Scopes: scopes}, arTenantA); !reached || code != http.StatusOK {
			t.Errorf("control: TenantGuard refused scopes %q for their own tenant (status %d)", scopes, code)
		}
	}
	if code, reached := arRun(TenantGuard, &UserClaims{TenantID: arTenantA, Scopes: []string{"admin:*"}}, arTenantB); !reached || code != http.StatusOK {
		t.Errorf("control: TenantGuard refused admin:* across tenants (status %d)", code)
	}
}
