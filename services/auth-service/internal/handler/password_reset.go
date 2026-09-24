package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/cache"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/model"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/service"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/store"
)

type PasswordResetHandler struct {
	svc      *service.PasswordResetService
	inflight chan struct{}
	wg       sync.WaitGroup
	perEmail *cache.AttemptLimiter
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

// WithPerEmailLimit caps reset requests per email address. The per-IP limit
// alone lets requests spread over many addresses flood one victim's inbox.
// It is enforced in the background work, after the uniform 204, so being
// capped is invisible to the caller and cannot become an existence oracle.
func (h *PasswordResetHandler) WithPerEmailLimit(l *cache.AttemptLimiter) *PasswordResetHandler {
	h.perEmail = l
	return h
}

// Wait blocks until background reset work finishes or ctx ends. Call it
// during shutdown, after the HTTP server has stopped accepting requests.
func (h *PasswordResetHandler) Wait(ctx context.Context) error {
	done := make(chan struct{})
	go func() {
		h.wg.Wait()
		close(done)
	}()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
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
		h.wg.Add(1)
		go func() {
			defer h.wg.Done()
			defer func() { <-h.inflight }()
			ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), resetDispatchTTL)
			defer cancel()
			if h.perEmail != nil {
				// Redis errors fail open: the per-IP limit still applies.
				if allowed, _, err := h.perEmail.Attempt(ctx, email); err == nil && !allowed {
					slog.Warn("password reset per-email limit reached, request dropped")
					return
				}
			}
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
		switch {
		case errors.Is(err, service.ErrResetBusy):
			w.Header().Set("Retry-After", "1")
			middleware.WriteRFC7807(w, http.StatusServiceUnavailable, "reset-busy", "try again shortly")
		case errors.Is(err, store.ErrResetTokenInvalid), errors.Is(err, service.ErrWeakPassword):
			middleware.WriteRFC7807(w, http.StatusBadRequest, "reset-failed", err.Error())
		default:
			// Internal failures (database, hashing) stay in the logs.
			slog.Error("password reset confirm failed", "error", err)
			middleware.WriteRFC7807(w, http.StatusInternalServerError, "reset-failed", "password reset could not be completed")
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
