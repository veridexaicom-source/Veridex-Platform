package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/store"
)

// AdminSCIMHandler mints/revokes the bearer tokens D165's SCIM surface
// authenticates with. Cross-tenant, AdminGuard-only (/v1/admin/scim/tokens),
// matching AdminSSOHandler's convention -- a platform admin issues a token
// on a tenant's behalf to hand to that tenant's IdP.
type AdminSCIMHandler struct {
	tokenStore *store.SCIMTokenStore
}

func NewAdminSCIMHandler(tokenStore *store.SCIMTokenStore) *AdminSCIMHandler {
	return &AdminSCIMHandler{tokenStore: tokenStore}
}

type createSCIMTokenRequest struct {
	TenantID uuid.UUID `json:"tenant_id" validate:"required"`
}

type createSCIMTokenResponse struct {
	ID    string `json:"id"`
	Token string `json:"token"` // returned exactly once; never retrievable again
}

func (h *AdminSCIMHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, err := adminUserIDFromContext(r)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-user", "invalid user context")
		return
	}

	var req createSCIMTokenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.TenantID == uuid.Nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "tenant_id is required")
		return
	}

	rawToken, id, err := h.tokenStore.Create(r.Context(), req.TenantID, userID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "create-failed", err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(createSCIMTokenResponse{ID: id.String(), Token: rawToken})
}

func (h *AdminSCIMHandler) Revoke(w http.ResponseWriter, r *http.Request) {
	tenantID, err := uuid.Parse(r.URL.Query().Get("tenant_id"))
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-tenant", "tenant_id query parameter is required")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-id", "invalid token ID")
		return
	}

	if err := h.tokenStore.Revoke(r.Context(), tenantID, id); err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "revoke-failed", err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
