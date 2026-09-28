//go:build integration

// D170's break-glass impersonation start endpoint has two authorization
// preconditions -- a non-empty Reason (admin_impersonation.go's own
// handler-level check) and an admin:*-scoped actor (AdminGuard) -- that are
// each individually exercised elsewhere (TestAdminGuard_TenantAdminOnlyDenied
// in middleware/tenant_admin_test.go proves AdminGuard in isolation; nothing
// exercises Reason-rejection at all), but nothing proves them through the
// real HTTP handler + router middleware chain together for this specific
// endpoint. TestD170_EG147_ImpersonationExpiryAndDualActorAudit and
// TestD170_EarlyTermination_RevokesAccessImmediately (same package) both call
// ImpersonationService.StartSession directly, bypassing the handler and
// AdminGuard entirely, so neither check is actually proven end-to-end for
// this endpoint. Found 2026-07-31 during a Phase 13b Stage 5 readiness
// review; both checks were already correctly implemented in production
// code -- this closes the test-coverage gap, not a code defect.
//
// The five cases below (operator-specified) establish the intended
// precedence between the two controls, not just that each independently
// works: authorization (AdminGuard) is wired as outer middleware, so it must
// reject before the handler's own Reason validation ever runs -- proven by
// TestD170_StartSession_NonAdminActorWithEmptyReason_RejectedByAuthzNotBodyValidation
// asserting 403 (admin-required), not 400 (missing-reason).
package service_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/auth"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/handler"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/service"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

// newImpersonationTestRouter wires the real AdminImpersonationHandler behind
// the real AdminGuard middleware, matching router.go's actual composition
// order exactly. claimsFn receives the real actor user's ID (a genuine row
// in `users`, required because tenant_impersonation_sessions.actor_user_id
// is a foreign key -- a synthetic UUID here causes a 23503 FK violation for
// any case that actually reaches the INSERT, i.e. the positive-control case)
// and returns the claims to attach, or nil to simulate a request with no
// authentication middleware attached at all.
func newImpersonationTestRouter(t *testing.T, claimsFn func(actorID uuid.UUID) *auth.UserClaims) (*chi.Mux, uuid.UUID) {
	t.Helper()
	pool := newTestPool(t)
	ctx := context.Background()

	tenantStore := store.NewTenantStore(pool)
	tenant, err := tenantStore.Create(ctx, &model.CreateTenantRequest{Name: "D170 Authz Test", Slug: "d170-authz-" + uuid.NewString()})
	if err != nil {
		t.Fatalf("create tenant: %v", err)
	}
	userStore := store.NewUserStore(pool)
	target, err := userStore.Create(ctx, &model.CreateUserRequest{TenantID: tenant.ID, Email: "d170-authz-target-" + uuid.NewString() + "@example.com", Password: "x", DisplayName: "Target"})
	if err != nil {
		t.Fatalf("create target: %v", err)
	}
	actorUser, err := userStore.Create(ctx, &model.CreateUserRequest{TenantID: tenant.ID, Email: "d170-authz-actor-" + uuid.NewString() + "@example.com", Password: "x", DisplayName: "Actor"})
	if err != nil {
		t.Fatalf("create actor: %v", err)
	}

	privKey, pubKeySet := testSigningKey(t)
	roleStore := store.NewRoleStore(pool)
	tokenSvc := service.NewTokenService(
		store.NewTokenStore(pool), userStore, roleStore, nil, nil, nil, store.NewSessionStore(pool),
		nil, privKey, pubKeySet, 15*time.Minute, 720*time.Hour, "test-audience", "test-issuer",
	)
	auditStore := store.NewAuditStore(pool)
	auditSvc := service.NewAuditService(auditStore, "test-hmac-key")
	impStore := store.NewImpersonationStore(pool)
	impSvc := service.NewImpersonationService(impStore, userStore, auditSvc, tokenSvc, nil, 15*time.Minute)
	impHandler := handler.NewAdminImpersonationHandler(impSvc)

	r := chi.NewRouter()
	r.Route("/v1/admin", func(r chi.Router) {
		if claims := claimsFn(actorUser.ID); claims != nil {
			r.Use(withFakeAdminClaims(claims))
		}
		r.Use(middleware.AdminGuard)
		r.Post("/impersonation/sessions", impHandler.Start)
	})
	return r, target.ID
}

func postStartSession(t *testing.T, r *chi.Mux, targetID uuid.UUID, reason string) *httptest.ResponseRecorder {
	t.Helper()
	body, _ := json.Marshal(model.StartImpersonationRequest{TargetUserID: targetID, Reason: reason})
	req := httptest.NewRequest(http.MethodPost, "/v1/admin/impersonation/sessions", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

// Case 1 (positive control): an authorized admin with a valid reason
// actually starts a session through the real handler -- without this, the
// four negative cases below would be vacuous (they could all "pass" simply
// because the route was broken for everyone).
func TestD170_StartSession_AuthorizedAdminValidReason_Succeeds(t *testing.T) {
	r, targetID := newImpersonationTestRouter(t, func(actorID uuid.UUID) *auth.UserClaims {
		return &auth.UserClaims{UserID: actorID.String(), Scopes: []string{"admin:*"}}
	})

	rec := postStartSession(t, r, targetID, "customer-reported bug, ticket #123")
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 for authorized admin + valid reason, got %d, body: %s", rec.Code, rec.Body.String())
	}
	var resp map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp["access_token"] == nil || resp["session"] == nil {
		t.Fatalf("expected session + access_token in response, got: %s", rec.Body.String())
	}
}

// Case 2: break-glass access must be attributable -- an empty Reason is
// rejected before a session is ever created (admin_impersonation.go:40-43).
func TestD170_StartSession_RejectsEmptyReason(t *testing.T) {
	r, targetID := newImpersonationTestRouter(t, func(actorID uuid.UUID) *auth.UserClaims {
		return &auth.UserClaims{UserID: actorID.String(), Scopes: []string{"admin:*"}}
	})

	rec := postStartSession(t, r, targetID, "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for empty reason, got %d, body: %s", rec.Code, rec.Body.String())
	}
}

// Case 3: only an admin:*-scoped actor can start a break-glass session --
// AdminGuard rejects a non-admin actor before the handler ever runs
// (router.go wires /admin/impersonation/sessions behind AdminGuard).
func TestD170_StartSession_RejectsNonAdminActor(t *testing.T) {
	r, targetID := newImpersonationTestRouter(t, func(actorID uuid.UUID) *auth.UserClaims {
		return &auth.UserClaims{UserID: actorID.String(), TenantID: uuid.NewString(), Roles: []string{"tenant-admin"}}
	})

	rec := postStartSession(t, r, targetID, "customer-reported bug, ticket #123")
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-admin actor, got %d, body: %s", rec.Code, rec.Body.String())
	}
}

// Case 4: a request with no authentication at all is rejected -- AdminGuard's
// claims == nil branch, exercised with no fake-claims middleware attached at
// all (not just a claims value with empty fields).
func TestD170_StartSession_RejectsAnonymousRequest(t *testing.T) {
	r, targetID := newImpersonationTestRouter(t, func(actorID uuid.UUID) *auth.UserClaims { return nil })

	rec := postStartSession(t, r, targetID, "customer-reported bug, ticket #123")
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for anonymous request, got %d, body: %s", rec.Code, rec.Body.String())
	}
}

// Case 5: establishes precedence between the two controls. AdminGuard is
// wired as outer middleware ahead of the handler (router.go), so a
// non-admin actor must be rejected on authorization grounds (403
// admin-required) even when the request body is ALSO invalid (empty
// reason) -- the handler's Reason check must never run for an unauthorized
// caller. Getting this backwards (400 missing-reason) would mean an
// unauthorized caller learns something about request validation before
// being authenticated/authorized, and would mean AdminGuard is not actually
// the outermost check.
func TestD170_StartSession_NonAdminActorWithEmptyReason_RejectedByAuthzNotBodyValidation(t *testing.T) {
	r, targetID := newImpersonationTestRouter(t, func(actorID uuid.UUID) *auth.UserClaims {
		return &auth.UserClaims{UserID: actorID.String(), TenantID: uuid.NewString(), Roles: []string{"tenant-admin"}}
	})

	rec := postStartSession(t, r, targetID, "")
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 (authorization must be checked before body validation), got %d, body: %s", rec.Code, rec.Body.String())
	}
}
