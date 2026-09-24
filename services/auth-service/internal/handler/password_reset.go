package handler

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/model"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/service"
)

type PasswordResetHandler struct {
	svc      *service.PasswordResetService
	inflight chan struct{}
}

const (
	// maxInflightResets bounds background reset work per replica, so a flood
	// of requests cannot pile up goroutines and SMTP connections.
	maxInflightResets = 16
	resetDispatchTTL  = 30 * time.Second
)

func NewPasswordResetHandler(svc *service.PasswordResetService) *PasswordResetHandler {
	return &PasswordResetHandler{svc: svc, inflight: make(chan struct{}, maxInflightResets)}
}

// Request always returns 204 regardless of whether the email is registered —
// the enumeration protection lives in the service layer; the handler must
// not branch on the service's return value in a way that leaks existence.
func (h *PasswordResetHandler) Request(w http.ResponseWriter, r *http.Request) {
	var req model.PasswordResetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Email == "" {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "email is required")
		return
	}

	// The lookup, token write and email send run after the response. Doing
	// them inline leaked account existence twice over: a real account waited
	// on SMTP while an unknown one returned at once (timing), and a send
	// failure returned 500 only for real accounts (status). Every caller now
	// gets the same immediate 204.
	// clientInfo strips the port: the reset row stores the IP in an inet
	// column, and "ip:port" failed that insert so no email was ever sent.
	_, ip := clientInfo(r)
	email := req.Email
	select {
	case h.inflight <- struct{}{}:
		go func() {
			defer func() { <-h.inflight }()
			ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), resetDispatchTTL)
			defer cancel()
			if err := h.svc.RequestReset(ctx, email, ip); err != nil {
				slog.Error("password reset request failed", "error", err)
			}
		}()
	default:
		slog.Warn("password reset dispatch saturated, request dropped")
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
