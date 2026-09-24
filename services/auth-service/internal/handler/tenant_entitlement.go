package handler

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/model"
)

// TenantEntitlementHandler serves the caller's own tenant entitlement.
//
// D3G-21. The capability set has been enforced since Phase 13a — middleware
// rejects a request whose tenant lacks the required capability — but nothing
// ever exposed it for reading, so a client could only discover an entitlement
// by attempting the action and being refused. The workspace's own
// EntitlementGate consequently shipped hardcoded to `entitled`, which meant it
// rendered its unavailable state for nobody and gated nothing.
// EntitlementReader is the one thing this handler needs from the store.
//
// Narrowed to an interface so the handler's behaviour — particularly that a
// failed read denies rather than errors — is testable without a database.
// Follows the same pattern as file-manager's FileUIDResolver.
type EntitlementReader interface {
	GetEntitlement(ctx context.Context, tenantID uuid.UUID) (*model.TenantEntitlement, error)
}

type TenantEntitlementHandler struct {
	quota EntitlementReader
}

func NewTenantEntitlementHandler(quota EntitlementReader) *TenantEntitlementHandler {
	return &TenantEntitlementHandler{quota: quota}
}

// TenantEntitlementResponse is the read shape.
//
// Deliberately narrower than model.TenantEntitlement: license_id and
// updated_at are provisioning details a workspace has no use for, and the
// question a caller actually has is "may I do X". Capabilities answer that;
// the licence name is included because the unavailable state can then say
// which plan the tenant is on rather than only that something is unavailable.
type TenantEntitlementResponse struct {
	TenantID     string   `json:"tenant_id"`
	LicenseName  string   `json:"license_name"`
	Capabilities []string `json:"capabilities"`
}

// Get serves GET /v1/tenant/entitlement.
//
// The tenant is taken from the verified JWT claims, never from a parameter.
// A tenant-supplied identifier here would be a straightforward IDOR — the
// capability set is tenant-scoped licensing data, and this route sits on the
// self-service surface where every authenticated user reaches it.
func (h *TenantEntitlementHandler) Get(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "unauthorized", "user claims not found")
		return
	}

	tenantID, err := uuid.Parse(claims.TenantID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-tenant", "invalid tenant ID in claims")
		return
	}

	ent, err := h.quota.GetEntitlement(r.Context(), tenantID)
	if err != nil {
		// A tenant with no entitlement row is not an error state for the
		// caller: it means no capabilities, which is a legitimate answer and
		// the one that makes the client fail closed. Returning 500 here would
		// instead push the client into an error branch, and a client that
		// cannot read its entitlement must not assume it has one.
		//
		// GetEntitlement does not distinguish "no row" from a store fault by
		// error type, so both land here. That is the safe direction: the
		// response is identical and denies by default either way.
		writeJSON(w, http.StatusOK, TenantEntitlementResponse{
			TenantID:     tenantID.String(),
			LicenseName:  "",
			Capabilities: []string{},
		})
		return
	}

	caps := ent.License.Capabilities
	if caps == nil {
		// Never emit null for a list the client will iterate.
		caps = []string{}
	}

	writeJSON(w, http.StatusOK, TenantEntitlementResponse{
		TenantID:     ent.TenantID.String(),
		LicenseName:  ent.License.Name,
		Capabilities: caps,
	})
}
