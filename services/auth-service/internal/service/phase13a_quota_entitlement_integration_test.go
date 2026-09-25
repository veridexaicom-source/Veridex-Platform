//go:build integration

// D171/D178, EG148/EG153 (Phase 13a): proves quota burst enforcement and
// license-entitlement gating against real Postgres, through the real HTTP
// middleware chain (not just the store layer in isolation).
package service_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/auth"
	authmw "github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/model"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/store"
)

func TestD171_EG148_QuotaBurst_ScriptedAgainstLowTestLimit(t *testing.T) {
	pool := newTestPool(t)
	ctx := context.Background()

	tenantStore := store.NewTenantStore(pool)
	tenant, err := tenantStore.Create(ctx, &model.CreateTenantRequest{Name: "D171 Quota Test", Slug: "d171-quota-" + uuid.NewString()})
	if err != nil {
		t.Fatalf("create tenant: %v", err)
	}

	quotaStore := store.NewQuotaStore(pool)
	const limit = int64(3)
	const windowSize = time.Minute
	windowStart := time.Now().Truncate(windowSize)

	// First `limit` requests within the window succeed.
	for i := int64(1); i <= limit; i++ {
		res, err := quotaStore.CheckAndConsume(ctx, tenant.ID, model.QuotaTypeAPICalls, windowStart, windowSize, limit)
		if err != nil {
			t.Fatalf("request %d: unexpected error: %v", i, err)
		}
		if !res.Allowed {
			t.Fatalf("request %d/%d should be allowed, got denied (used=%d limit=%d)", i, limit, res.Used, res.Limit)
		}
		if res.Used != i {
			t.Fatalf("request %d: used = %d, want %d", i, res.Used, i)
		}
	}

	// The (limit+1)th request in the SAME window must be rejected.
	res, err := quotaStore.CheckAndConsume(ctx, tenant.ID, model.QuotaTypeAPICalls, windowStart, windowSize, limit)
	if err != nil {
		t.Fatalf("burst request: unexpected error: %v", err)
	}
	if res.Allowed {
		t.Fatalf("EG148 FAILED: request %d exceeds limit %d but was allowed", limit+1, limit)
	}
	if res.Used != limit {
		t.Fatalf("breach response used = %d, want unchanged %d (breach must not increment further)", res.Used, limit)
	}

	// A DIFFERENT tenant's own window is unaffected (isolation).
	otherTenant, err := tenantStore.Create(ctx, &model.CreateTenantRequest{Name: "D171 Other Tenant", Slug: "d171-other-" + uuid.NewString()})
	if err != nil {
		t.Fatalf("create other tenant: %v", err)
	}
	otherRes, err := quotaStore.CheckAndConsume(ctx, otherTenant.ID, model.QuotaTypeAPICalls, windowStart, windowSize, limit)
	if err != nil {
		t.Fatalf("other tenant request: %v", err)
	}
	if !otherRes.Allowed {
		t.Fatal("a different tenant's quota window must be independent, but it was already exhausted")
	}
}

func TestD178_EG153_EntitlementGating_TwoTenantsDifferentLicenses(t *testing.T) {
	pool := newTestPool(t)
	ctx := context.Background()

	tenantStore := store.NewTenantStore(pool)
	standardTenant, err := tenantStore.Create(ctx, &model.CreateTenantRequest{Name: "D178 Standard", Slug: "d178-standard-" + uuid.NewString()})
	if err != nil {
		t.Fatalf("create standard tenant: %v", err)
	}
	enterpriseTenant, err := tenantStore.Create(ctx, &model.CreateTenantRequest{Name: "D178 Enterprise", Slug: "d178-enterprise-" + uuid.NewString()})
	if err != nil {
		t.Fatalf("create enterprise tenant: %v", err)
	}

	quotaStore := store.NewQuotaStore(pool)
	// migration 023 seeds 'standard' (no capabilities) and 'enterprise'
	// (sso, scim, esignature, business_rules) -- reuse those seeded rows
	// rather than inventing new licenses for this test.
	if err := quotaStore.SetEntitlement(ctx, standardTenant.ID, "standard"); err != nil {
		t.Fatalf("set standard entitlement: %v", err)
	}
	if err := quotaStore.SetEntitlement(ctx, enterpriseTenant.ID, "enterprise"); err != nil {
		t.Fatalf("set enterprise entitlement: %v", err)
	}

	handlerHit := false
	handler := authmw.QuotaAndEntitlement(quotaStore, "sso", "", time.Minute, 1000)(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			handlerHit = true
			w.WriteHeader(http.StatusOK)
		}),
	)

	doRequest := func(tenantID uuid.UUID) int {
		handlerHit = false
		req := httptest.NewRequest(http.MethodGet, "/v1/admin/sso/providers", nil)
		reqCtx := context.WithValue(req.Context(), authmw.CtxKeyUser, &auth.UserClaims{TenantID: tenantID.String()})
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req.WithContext(reqCtx))
		return rec.Code
	}

	// Standard tenant (no "sso" capability): rejected.
	if code := doRequest(standardTenant.ID); code != http.StatusForbidden {
		t.Fatalf("EG153 FAILED: standard (unlicensed) tenant got status %d, want 403", code)
	}
	if handlerHit {
		t.Fatal("EG153 FAILED: handler ran for an unlicensed tenant")
	}

	// Enterprise tenant (has "sso"): succeeds.
	if code := doRequest(enterpriseTenant.ID); code != http.StatusOK {
		t.Fatalf("EG153 FAILED: enterprise (licensed) tenant got status %d, want 200", code)
	}
	if !handlerHit {
		t.Fatal("EG153 FAILED: handler did not run for a licensed tenant")
	}
}
