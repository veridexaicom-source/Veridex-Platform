package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/service"
)

// WebAuthnHandler exposes the authenticated self-service WebAuthn enrollment
// surface. Every operation is scoped to the caller's own JWT identity.
type WebAuthnHandler struct {
	svc    *service.WebAuthnService
	mfaSvc *service.MFAService
}

func NewWebAuthnHandler(svc *service.WebAuthnService, mfaSvc *service.MFAService) *WebAuthnHandler {
	return &WebAuthnHandler{svc: svc, mfaSvc: mfaSvc}
}

// RegisterBegin requires TOTP to already be enabled — per the ratified Wave D
// roadmap, WebAuthn is a second factor layered on top of TOTP, not a
// standalone MFA method, so enrollment without TOTP first would create a
// factor the login flow's MFA gate never checks for.
func (h *WebAuthnHandler) RegisterBegin(w http.ResponseWriter, r *http.Request) {
	userID, ok := callerUserID(r)
	if !ok {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "missing-claims", "no authenticated user")
		return
	}

	status, err := h.mfaSvc.Status(r.Context(), userID)
	if err != nil || !status.TOTPEnabled {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "totp-required", "enable TOTP before adding a WebAuthn security key")
		return
	}

	creation, err := h.svc.BeginRegistration(r.Context(), userID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "begin-failed", err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(creation)
}

// RegisterFinish takes the credential nickname via a query parameter, not
// the JSON body — the body is the raw navigator.credentials.create()
// response, which webauthn.FinishRegistration parses itself and must not be
// wrapped in an envelope.
func (h *WebAuthnHandler) RegisterFinish(w http.ResponseWriter, r *http.Request) {
	userID, ok := callerUserID(r)
	if !ok {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "missing-claims", "no authenticated user")
		return
	}

	name := r.URL.Query().Get("name")
	if name == "" {
		name = "Security key"
	}

	if err := h.svc.FinishRegistration(r.Context(), userID, name, r); err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "register-failed", err.Error())
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func (h *WebAuthnHandler) ListCredentials(w http.ResponseWriter, r *http.Request) {
	userID, ok := callerUserID(r)
	if !ok {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "missing-claims", "no authenticated user")
		return
	}

	creds, err := h.svc.ListCredentials(r.Context(), userID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "list-failed", err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(creds)
}

func (h *WebAuthnHandler) DeleteCredential(w http.ResponseWriter, r *http.Request) {
	userID, ok := callerUserID(r)
	if !ok {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "missing-claims", "no authenticated user")
		return
	}

	credID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-id", "invalid credential ID")
		return
	}

	if err := h.svc.DeleteCredential(r.Context(), userID, credID); err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "delete-failed", err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
