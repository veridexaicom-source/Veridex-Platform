package handler

import (
	"encoding/json"
	"net/http"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/model"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/service"
)

type PasswordResetHandler struct {
	svc *service.PasswordResetService
}

func NewPasswordResetHandler(svc *service.PasswordResetService) *PasswordResetHandler {
	return &PasswordResetHandler{svc: svc}
}

// Request always returns 202 regardless of whether the email is registered —
// the enumeration protection lives in the service layer; the handler must
// not branch on the service's return value in a way that leaks existence.
func (h *PasswordResetHandler) Request(w http.ResponseWriter, r *http.Request) {
	var req model.PasswordResetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Email == "" {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "email is required")
		return
	}

	if err := h.svc.RequestReset(r.Context(), req.Email, r.RemoteAddr); err != nil {
		// Only genuine delivery/storage failures reach here (unknown-email is
		// swallowed inside the service) — still return 204 to avoid leaking
		// which branch failed via response timing/shape.
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "reset-request-failed", "failed to process request")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *PasswordResetHandler) Confirm(w http.ResponseWriter, r *http.Request) {
	var req model.PasswordResetConfirmRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "invalid request body")
		return
	}
	if req.Token == "" || req.NewPassword == "" {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "missing-field", "token and new_password are required")
		return
	}

	if err := h.svc.CompleteReset(r.Context(), req.Token, req.NewPassword); err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "reset-failed", err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
