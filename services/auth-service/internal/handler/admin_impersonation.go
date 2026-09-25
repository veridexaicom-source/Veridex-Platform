package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/lestrrat-go/jwx/v2/jwt"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/model"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/service"
)

// AdminImpersonationHandler is D170's /v1/admin/impersonation/sessions
// surface -- AdminGuard-only, cross-tenant (a platform support/admin user
// impersonates INTO a tenant, so there is no tenant context to bind from
// yet when the session starts).
type AdminImpersonationHandler struct {
	impersonationService *service.ImpersonationService
}

func NewAdminImpersonationHandler(svc *service.ImpersonationService) *AdminImpersonationHandler {
	return &AdminImpersonationHandler{impersonationService: svc}
}

func (h *AdminImpersonationHandler) Start(w http.ResponseWriter, r *http.Request) {
	actorID, err := adminUserIDFromContext(r)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-user", "invalid user context")
		return
	}

	var req model.StartImpersonationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "invalid request body")
		return
	}
	if req.Reason == "" {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "missing-reason", "reason is required (break-glass access must be attributable)")
		return
	}

	sess, pair, err := h.impersonationService.StartSession(r.Context(), actorID, &req)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "start-failed", err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"session":      sess,
		"access_token": pair.AccessToken,
		"expires_in":   pair.ExpiresIn,
		"token_type":   pair.TokenType,
	})
}

func (h *AdminImpersonationHandler) End(w http.ResponseWriter, r *http.Request) {
	actorID, err := adminUserIDFromContext(r)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-user", "invalid user context")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-id", "invalid session ID")
		return
	}

	// Best-effort JTI extraction from the request's own bearer token, if the
	// caller presents the impersonation token itself to end its own session
	// (the more common case); falls back to ending without JTI revocation
	// (DB ended_at + audit entry still happen -- only the early-revocation
	// half is skipped) if a different admin ends someone else's session
	// without holding that token.
	var jti uuid.UUID
	if tokenStr := extractBearerTokenForEnd(r); tokenStr != "" {
		if tok, err := jwt.Parse([]byte(tokenStr), jwt.WithVerify(false), jwt.WithValidate(false)); err == nil {
			if parsed, err := uuid.Parse(tok.JwtID()); err == nil {
				jti = parsed
			}
		}
	}

	if err := h.impersonationService.EndSession(r.Context(), id, jti, actorID); err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "end-failed", err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func extractBearerTokenForEnd(r *http.Request) string {
	const prefix = "Bearer "
	auth := r.Header.Get("Authorization")
	if len(auth) > len(prefix) && auth[:len(prefix)] == prefix {
		return auth[len(prefix):]
	}
	return ""
}
