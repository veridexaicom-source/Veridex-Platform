package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/auth"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
)

type stubEntitlementReader struct {
	ent       *model.TenantEntitlement
	err       error
	askedFor  uuid.UUID
	callCount int
}

func (s *stubEntitlementReader) GetEntitlement(_ context.Context, tenantID uuid.UUID) (*model.TenantEntitlement, error) {
	s.askedFor = tenantID
	s.callCount++
	return s.ent, s.err
}

func withClaims(tenantID string) *http.Request {
	r := httptest.NewRequest(http.MethodGet, "/v1/tenant/entitlement", nil)
	return r.WithContext(context.WithValue(r.Context(), middleware.CtxKeyUser,
		&auth.UserClaims{TenantID: tenantID}))
}

func decodeEntitlement(t *testing.T, rec *httptest.ResponseRecorder) TenantEntitlementResponse {
	t.Helper()
	var got TenantEntitlementResponse
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	return got
}

func TestTenantEntitlement_ReturnsCapabilities(t *testing.T) {
	tenant := uuid.New()
	stub := &stubEntitlementReader{ent: &model.TenantEntitlement{
		TenantID: tenant,
		License:  &model.License{Name: "enterprise", Capabilities: []string{"sso", "file-uploads"}},
	}}

	rec := httptest.NewRecorder()
	NewTenantEntitlementHandler(stub).Get(rec, withClaims(tenant.String()))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	got := decodeEntitlement(t, rec)
	if got.LicenseName != "enterprise" {
		t.Errorf("license_name = %q, want %q", got.LicenseName, "enterprise")
	}
	if len(got.Capabilities) != 2 {
		t.Errorf("capabilities = %v, want 2 entries", got.Capabilities)
	}
}

// The tenant must come from the verified claims. Accepting one from the
// request would be an IDOR against tenant licensing data on a route every
// authenticated user can reach.
func TestTenantEntitlement_TenantComesFromClaimsNotFromRequest(t *testing.T) {
	claimed, attacker := uuid.New(), uuid.New()
	stub := &stubEntitlementReader{ent: &model.TenantEntitlement{
		TenantID: claimed,
		License:  &model.License{Name: "basic", Capabilities: []string{}},
	}}

	// Every channel a caller controls names a different tenant.
	r := withClaims(claimed.String())
	q := r.URL.Query()
	q.Set("tenant_id", attacker.String())
	r.URL.RawQuery = q.Encode()
	r.Header.Set("X-Tenant-ID", attacker.String())

	NewTenantEntitlementHandler(stub).Get(httptest.NewRecorder(), r)

	if stub.askedFor != claimed {
		t.Fatalf("store was asked for tenant %s; the caller-supplied %s must be ignored",
			stub.askedFor, attacker)
	}
}

// A caller that cannot read its entitlement must not conclude it has one.
// Returning 200 with no capabilities makes every capability check fail
// closed; a 500 would push clients into an error branch where the safe
// default is easy to get wrong.
func TestTenantEntitlement_UnreadableEntitlementDeniesRatherThanErrors(t *testing.T) {
	for _, tc := range []struct {
		name string
		stub *stubEntitlementReader
	}{
		{"no entitlement configured", &stubEntitlementReader{err: errors.New("no entitlement configured for tenant")}},
		{"store fault", &stubEntitlementReader{err: errors.New("connection refused")}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			NewTenantEntitlementHandler(tc.stub).Get(rec, withClaims(uuid.New().String()))

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200", rec.Code)
			}
			got := decodeEntitlement(t, rec)
			if len(got.Capabilities) != 0 {
				t.Errorf("capabilities = %v, want empty so the client fails closed", got.Capabilities)
			}
		})
	}
}

// A JSON null would make a client iterating the list throw, so an absent
// capability set is serialized as [].
func TestTenantEntitlement_NilCapabilitiesSerializeAsEmptyArray(t *testing.T) {
	tenant := uuid.New()
	stub := &stubEntitlementReader{ent: &model.TenantEntitlement{
		TenantID: tenant,
		License:  &model.License{Name: "basic", Capabilities: nil},
	}}

	rec := httptest.NewRecorder()
	NewTenantEntitlementHandler(stub).Get(rec, withClaims(tenant.String()))

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if string(raw["capabilities"]) != "[]" {
		t.Errorf("capabilities serialized as %s, want []", raw["capabilities"])
	}
}

func TestTenantEntitlement_RejectsMissingOrMalformedClaims(t *testing.T) {
	t.Run("no claims", func(t *testing.T) {
		stub := &stubEntitlementReader{}
		rec := httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodGet, "/v1/tenant/entitlement", nil)

		NewTenantEntitlementHandler(stub).Get(rec, r)

		if rec.Code != http.StatusUnauthorized {
			t.Errorf("status = %d, want 401", rec.Code)
		}
		if stub.callCount != 0 {
			t.Error("store must not be consulted for an unauthenticated request")
		}
	})

	t.Run("malformed tenant claim", func(t *testing.T) {
		stub := &stubEntitlementReader{}
		rec := httptest.NewRecorder()

		NewTenantEntitlementHandler(stub).Get(rec, withClaims("not-a-uuid"))

		if rec.Code != http.StatusBadRequest {
			t.Errorf("status = %d, want 400", rec.Code)
		}
		if stub.callCount != 0 {
			t.Error("store must not be consulted when the tenant claim does not parse")
		}
	})
}
