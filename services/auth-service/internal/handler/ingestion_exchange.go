package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/google/uuid"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/service"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

// RFC 8693 identifiers.
const (
	grantTypeTokenExchange = "urn:ietf:params:oauth:grant-type:token-exchange"
	tokenTypeAccessToken   = "urn:ietf:params:oauth:token-type:access_token"
)

// IngestionExchangeHandler serves POST /v1/token/exchange (plan AUTH-D98,
// C5). It is registered only when INGESTION_TOKEN_EXCHANGE_ENABLED is true,
// a Git-only flag that defaults to off.
type IngestionExchangeHandler struct {
	validator tokenValidator
	svc       *service.IngestionExchangeService
}

func NewIngestionExchangeHandler(v tokenValidator, svc *service.IngestionExchangeService) *IngestionExchangeHandler {
	return &IngestionExchangeHandler{validator: v, svc: svc}
}

// Exchange takes an application/x-www-form-urlencoded RFC 8693 request.
// Only a user's own access token is accepted as subject_token, for the
// audience "ingestion", and any actor_token is refused: there is no
// delegation in this plan (AUTH-D98-C).
func (h *IngestionExchangeHandler) Exchange(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeExchangeError(w, http.StatusBadRequest, "invalid_request")
		return
	}
	f := r.PostForm
	if f.Get("grant_type") != grantTypeTokenExchange {
		writeExchangeError(w, http.StatusBadRequest, "unsupported_grant_type")
		return
	}
	if f.Get("subject_token") == "" || f.Get("subject_token_type") != tokenTypeAccessToken {
		writeExchangeError(w, http.StatusBadRequest, "invalid_request")
		return
	}
	if aud := f.Get("audience"); aud != "" && aud != service.IngestionAudience {
		writeExchangeError(w, http.StatusBadRequest, "invalid_target")
		return
	}
	if f.Get("actor_token") != "" || f.Get("actor_token_type") != "" {
		writeExchangeError(w, http.StatusBadRequest, "invalid_request")
		return
	}

	claims, err := h.validator.ValidateToken(r.Context(), f.Get("subject_token"))
	if err != nil {
		writeExchangeError(w, http.StatusBadRequest, "invalid_grant")
		return
	}
	tenantID, err := uuid.Parse(claims.TenantID)
	if err != nil {
		writeExchangeError(w, http.StatusBadRequest, "invalid_grant")
		return
	}

	tok, err := h.svc.Exchange(store.WithTenant(r.Context(), tenantID), claims)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrExchangeSubjectType),
			errors.Is(err, service.ErrExchangeSubjectCutOff),
			errors.Is(err, service.ErrExchangeSubjectInactive),
			errors.Is(err, service.ErrExchangeSubjectExpired):
			writeExchangeError(w, http.StatusBadRequest, "invalid_grant")
		case errors.Is(err, service.ErrExchangeTenantBlocked):
			writeExchangeError(w, http.StatusForbidden, "access_denied")
		default:
			// A database or signing failure: fail closed, log, say nothing.
			slog.Error("ingestion token exchange failed", "error", err)
			writeExchangeError(w, http.StatusServiceUnavailable, "temporarily_unavailable")
		}
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"access_token":      tok.AccessToken,
		"issued_token_type": tokenTypeAccessToken,
		"token_type":        "Bearer",
		"expires_in":        tok.ExpiresIn,
	})
}

func writeExchangeError(w http.ResponseWriter, status int, code string) {
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, status, map[string]string{"error": code})
}
