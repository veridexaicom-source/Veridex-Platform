package handler

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/service"
)

// AdminSSOHandler is D164's /v1/admin/sso/providers CRUD. Per the brief's
// literal API path, this sits under the existing /admin/* AdminGuard-only
// group (cross-tenant by design, matching /admin/tenants and /admin/users) --
// NOT /v1/tenant/*, even though sso_providers rows are tenant-owned: a
// platform admin configures federation on a tenant's behalf, so tenant_id is
// an explicit request field/query param here rather than bound from the
// caller's own JWT tenant claim (there is none -- AdminGuard routes have no
// TenantGuard in front of them).
type AdminSSOHandler struct {
	ssoService *service.SSOService
}

func NewAdminSSOHandler(svc *service.SSOService) *AdminSSOHandler {
	return &AdminSSOHandler{ssoService: svc}
}

func adminUserIDFromContext(r *http.Request) (uuid.UUID, error) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		return uuid.UUID{}, fmt.Errorf("no user claims in context")
	}
	return uuid.Parse(claims.UserID)
}

func (h *AdminSSOHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, err := adminUserIDFromContext(r)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-user", "invalid user context")
		return
	}

	var req model.CreateSSOProviderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "invalid request body")
		return
	}

	provider, err := h.ssoService.Create(r.Context(), &req, userID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "create-failed", err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(provider)
}

func (h *AdminSSOHandler) List(w http.ResponseWriter, r *http.Request) {
	tenantID, err := uuid.Parse(r.URL.Query().Get("tenant_id"))
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-tenant", "tenant_id query parameter is required")
		return
	}

	providers, err := h.ssoService.List(r.Context(), tenantID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "list-failed", err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(providers)
}

func (h *AdminSSOHandler) Update(w http.ResponseWriter, r *http.Request) {
	tenantID, err := uuid.Parse(r.URL.Query().Get("tenant_id"))
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-tenant", "tenant_id query parameter is required")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-id", "invalid provider ID")
		return
	}

	var req model.UpdateSSOProviderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "invalid request body")
		return
	}

	provider, err := h.ssoService.Update(r.Context(), tenantID, id, &req)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "update-failed", err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(provider)
}

func (h *AdminSSOHandler) Delete(w http.ResponseWriter, r *http.Request) {
	tenantID, err := uuid.Parse(r.URL.Query().Get("tenant_id"))
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-tenant", "tenant_id query parameter is required")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-id", "invalid provider ID")
		return
	}

	if err := h.ssoService.Delete(r.Context(), tenantID, id); err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "delete-failed", err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
