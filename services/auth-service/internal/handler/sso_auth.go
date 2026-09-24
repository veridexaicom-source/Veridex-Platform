package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/service"
)

// SSOAuthHandler serves D164's public, unauthenticated federated-login
// surface: GET /v1/auth/sso/{provider_id}/login (redirect to IdP) and
// GET /v1/auth/sso/{provider_id}/callback (exchange for the platform's own
// JWT pair). No JWT is required to reach these -- that is the point of a
// login flow -- but every provider lookup is scoped to a specific,
// pre-configured provider ID, and every callback re-validates server-side
// state (cache.SSOStateStore), so nothing here trusts client-supplied
// tenant/user identity directly.
type SSOAuthHandler struct {
	ssoService *service.SSOService
}

func NewSSOAuthHandler(svc *service.SSOService) *SSOAuthHandler {
	return &SSOAuthHandler{ssoService: svc}
}

func (h *SSOAuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	providerID, err := uuid.Parse(chi.URLParam(r, "provider_id"))
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-provider-id", "invalid provider ID")
		return
	}

	redirectURL, err := h.ssoService.InitiateLogin(r.Context(), providerID)
	if err != nil {
		middleware.WriteProblemLogged(w, r, http.StatusBadRequest, "sso-initiate-failed", "single sign-on could not be started", err)
		return
	}

	http.Redirect(w, r, redirectURL, http.StatusFound)
}

func (h *SSOAuthHandler) Callback(w http.ResponseWriter, r *http.Request) {
	providerID, err := uuid.Parse(chi.URLParam(r, "provider_id"))
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-provider-id", "invalid provider ID")
		return
	}

	pair, err := h.ssoService.HandleCallback(r.Context(), providerID, r)
	if err != nil {
		middleware.WriteProblemLogged(w, r, http.StatusUnauthorized, "sso-callback-failed", "single sign-on could not be completed", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(pair)
}
