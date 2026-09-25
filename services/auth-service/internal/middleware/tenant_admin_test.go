package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func requestWithClaims(claims *UserClaims) *http.Request {
	r := httptest.NewRequest(http.MethodGet, "/v1/tenant/users", nil)
	if claims != nil {
		r = r.WithContext(context.WithValue(r.Context(), CtxKeyUser, claims))
	}
	return r
}

func runTenantAdminGuard(t *testing.T, claims *UserClaims) (*httptest.ResponseRecorder, bool) {
	t.Helper()
	reached := false
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		reached = true
		w.WriteHeader(http.StatusOK)
	})
	rec := httptest.NewRecorder()
	TenantAdminGuard(next).ServeHTTP(rec, requestWithClaims(claims))
	return rec, reached
}

// EG-33/EG-34: a valid tenant-admin for its own tenant is allowed through.
func TestTenantAdminGuard_TenantAdminAllowed(t *testing.T) {
	rec, reached := runTenantAdminGuard(t, &UserClaims{
		TenantID: "11111111-1111-4111-8111-111111111111",
		Roles:    []string{"tenant-admin"},
	})
	if !reached || rec.Code != http.StatusOK {
		t.Fatalf("expected pass-through, got status %d (reached=%v)", rec.Code, reached)
	}
}

// EG-34: superadmin (platform admin) WITHOUT tenant-admin is rejected from
// /v1/tenant/* — platform admins use /v1/admin/*.
func TestTenantAdminGuard_PlatformAdminOnlyDenied(t *testing.T) {
	rec, reached := runTenantAdminGuard(t, &UserClaims{
		TenantID: "11111111-1111-4111-8111-111111111111",
		Roles:    []string{"superadmin"},
		Scopes:   []string{"admin:*"},
	})
	if reached || rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got status %d (reached=%v)", rec.Code, reached)
	}
}

// EG-36: a token missing tenant_id is rejected rather than defaulting to any tenant.
func TestTenantAdminGuard_MissingTenantIDDenied(t *testing.T) {
	rec, reached := runTenantAdminGuard(t, &UserClaims{
		TenantID: "",
		Roles:    []string{"tenant-admin"},
	})
	if reached || rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got status %d (reached=%v)", rec.Code, reached)
	}
}

// Missing/expired JWT (no claims in context) → 401.
func TestTenantAdminGuard_NoClaimsUnauthorized(t *testing.T) {
	rec, reached := runTenantAdminGuard(t, nil)
	if reached || rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got status %d (reached=%v)", rec.Code, reached)
	}
}

// Plain user role is rejected.
func TestTenantAdminGuard_PlainUserDenied(t *testing.T) {
	rec, reached := runTenantAdminGuard(t, &UserClaims{
		TenantID: "11111111-1111-4111-8111-111111111111",
		Roles:    []string{"user"},
	})
	if reached || rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got status %d (reached=%v)", rec.Code, reached)
	}
}

// EG-34 (reverse direction): a tenant-admin-only token must be rejected by
// AdminGuard — tenant-admin scopes never carry the admin: prefix.
func TestAdminGuard_TenantAdminOnlyDenied(t *testing.T) {
	reached := false
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		reached = true
	})
	rec := httptest.NewRecorder()
	AdminGuard(next).ServeHTTP(rec, requestWithClaims(&UserClaims{
		TenantID: "11111111-1111-4111-8111-111111111111",
		Roles:    []string{"tenant-admin"},
		Scopes:   []string{"tenant-admin:read"},
	}))
	if reached || rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 from AdminGuard, got status %d (reached=%v)", rec.Code, reached)
	}
}

// EG-33 (guard-chain half): the /v1/tenant/* middleware chain is
// TenantGuard → TenantAdminGuard. A tenant-admin JWT for Tenant A calling
// with Tenant B's X-Tenant-ID must be stopped by TenantGuard with 403
// before any handler runs.
func TestTenantChain_CrossTenantHeaderDenied(t *testing.T) {
	reached := false
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		reached = true
	})
	chain := TenantGuard(TenantAdminGuard(next))

	r := httptest.NewRequest(http.MethodGet, "/v1/tenant/users", nil)
	r.Header.Set("X-Tenant-ID", "22222222-2222-4222-8222-222222222222") // Tenant B
	r = r.WithContext(context.WithValue(r.Context(), CtxKeyUser, &UserClaims{
		TenantID: "11111111-1111-4111-8111-111111111111", // Tenant A
		Roles:    []string{"tenant-admin"},
	}))
	rec := httptest.NewRecorder()
	chain.ServeHTTP(rec, r)

	if reached || rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 cross-tenant, got status %d (reached=%v)", rec.Code, reached)
	}
}

// Same chain with a matching X-Tenant-ID passes through.
func TestTenantChain_SameTenantAllowed(t *testing.T) {
	reached := false
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		reached = true
		w.WriteHeader(http.StatusOK)
	})
	chain := TenantGuard(TenantAdminGuard(next))

	r := httptest.NewRequest(http.MethodGet, "/v1/tenant/users", nil)
	r.Header.Set("X-Tenant-ID", "11111111-1111-4111-8111-111111111111")
	r = r.WithContext(context.WithValue(r.Context(), CtxKeyUser, &UserClaims{
		TenantID: "11111111-1111-4111-8111-111111111111",
		Roles:    []string{"tenant-admin"},
	}))
	rec := httptest.NewRecorder()
	chain.ServeHTTP(rec, r)

	if !reached || rec.Code != http.StatusOK {
		t.Fatalf("expected pass-through, got status %d (reached=%v)", rec.Code, reached)
	}
}

// Companion: superadmin's real issued scope ("admin:*" after the
// GenerateTokenPair fix) passes AdminGuard — without the fix this scope was
// never issued and /v1/admin/* was unreachable for everyone.
func TestAdminGuard_SuperadminAllowed(t *testing.T) {
	reached := false
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		reached = true
		w.WriteHeader(http.StatusOK)
	})
	rec := httptest.NewRecorder()
	AdminGuard(next).ServeHTTP(rec, requestWithClaims(&UserClaims{
		TenantID: "11111111-1111-4111-8111-111111111111",
		Roles:    []string{"superadmin"},
		Scopes:   []string{"admin:*"},
	}))
	if !reached || rec.Code != http.StatusOK {
		t.Fatalf("expected pass-through, got status %d (reached=%v)", rec.Code, reached)
	}
}
