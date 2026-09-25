package handler

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/google/uuid"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/store"
)

// maxValidatePrincipals caps one batch. An ACL replace carries one principal
// per grant; a document with more than this many distinct grants is not a
// case this endpoint needs to serve in a single call.
const maxValidatePrincipals = 500

// InternalPrincipalsHandler serves POST /internal/v1/principals/validate --
// "do these ACL principals exist in this tenant?"
//
// This exists because file-manager cannot answer that question. users, groups
// and roles are auth-service tables in authdb; file-manager runs against a
// separate Postgres instance (dipdb) with no foreign-data wrapper. Its
// DocumentACLStore.ValidatePrincipals nonetheless queried those three
// relations locally, so it could only ever fail with `relation ... does not
// exist` -- latent rather than user-visible only because no traffic had
// reached PUT /v1/documents/{id}/acl (verified: zero such requests and zero
// such errors in 30 days of production logs).
//
// A separate handler from InternalServiceHandler purely to avoid widening
// that type's existing variadic constructor; the route sits in the same
// ServiceAPIKey-gated /internal/v1 group and is never routed externally.
type principalValidationStore interface {
	ValidatePrincipalResults(context.Context, uuid.UUID, []store.PrincipalRef) ([]store.PrincipalValidationResult, error)
}

type InternalPrincipalsHandler struct {
	users principalValidationStore
}

func NewInternalPrincipalsHandler(users principalValidationStore) *InternalPrincipalsHandler {
	return &InternalPrincipalsHandler{users: users}
}

type validatePrincipalsRequest struct {
	TenantID   string               `json:"tenant_id"`
	Principals []store.PrincipalRef `json:"principals"`
}

type principalVerdict struct {
	Type   string `json:"type"`
	Key    string `json:"key"`
	Valid  bool   `json:"valid"`
	Reason string `json:"reason"`
}

type validatePrincipalsResponse struct {
	Results []principalVerdict `json:"results"`
}

// Validate reports, per principal, whether it exists in the named tenant.
//
// tenant_id is supplied in the body rather than derived from a JWT because
// the caller is a service holding a service API key, not an end user with a
// tenant claim. That is the same trust model every other /internal/v1 route
// already uses: the network boundary plus the shared key is the control, and
// the calling service is responsible for having established the tenant from
// its own request context before asking.
//
// Returns verdicts, not an error, for invalid principals -- the caller needs
// to know *which* grant was bad in order to say so, and a 400 for the whole
// batch would throw that away.
func (h *InternalPrincipalsHandler) Validate(w http.ResponseWriter, r *http.Request) {
	var req validatePrincipalsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request-body", "request body is not valid JSON")
		return
	}
	tenantID, err := uuid.Parse(req.TenantID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-tenant-id", "tenant_id must be a UUID")
		return
	}
	if len(req.Principals) > maxValidatePrincipals {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "too-many-principals",
			"at most 500 principals may be validated in one request")
		return
	}

	verdicts, err := h.users.ValidatePrincipalResults(r.Context(), tenantID, req.Principals)
	if err != nil {
		// Deliberately no detail: the caller fails closed on any non-200, and
		// the specific SQL failure belongs in this service's logs, not in a
		// cross-service response body.
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "principal-validation-failed",
			"principal validation could not be completed")
		return
	}

	results := make([]principalVerdict, len(req.Principals))
	for i, p := range req.Principals {
		results[i] = principalVerdict{Type: p.Type, Key: p.Key, Valid: verdicts[i].Valid, Reason: verdicts[i].Reason}
	}
	writeJSON(w, http.StatusOK, validatePrincipalsResponse{Results: results})
}
