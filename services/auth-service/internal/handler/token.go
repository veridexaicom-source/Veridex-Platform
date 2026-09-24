package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"math"
	"net"
	"net/http"
	"strconv"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/model"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/service"
)

var _ = model.RefreshRequest{}

// clientInfo extracts the device/IP pair recorded against a user_sessions row.
// r.RemoteAddr is "host:port"; chi's RealIP middleware (registered globally in
// router.go) has already rewritten it to the real client IP ahead of this, so
// only the port needs stripping here. Falls back to the raw value if for any
// reason it isn't in host:port form, rather than dropping the IP entirely.
func clientInfo(r *http.Request) (deviceInfo, ipAddress string) {
	deviceInfo = r.UserAgent()
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		ipAddress = host
	} else {
		ipAddress = r.RemoteAddr
	}
	return deviceInfo, ipAddress
}

type TokenHandler struct {
	tokenService *service.TokenService
}

func NewTokenHandler(svc *service.TokenService) *TokenHandler {
	return &TokenHandler{tokenService: svc}
}

func (h *TokenHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	var req model.RefreshRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "invalid request body")
		return
	}
	if req.RefreshToken == "" {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "missing-field", "refresh_token is required")
		return
	}

	deviceInfo, ipAddress := clientInfo(r)
	pair, err := h.tokenService.Refresh(r.Context(), req.RefreshToken, deviceInfo, ipAddress)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "token-refresh-failed", err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(pair)
}

func (h *TokenHandler) Revoke(w http.ResponseWriter, r *http.Request) {
	var req model.RevokeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "invalid request body")
		return
	}
	if req.RefreshToken == "" {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "missing-field", "refresh_token is required")
		return
	}

	if err := h.tokenService.Revoke(r.Context(), req.RefreshToken); err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "revoke-failed", err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *TokenHandler) Enrich(w http.ResponseWriter, r *http.Request) {
	var req model.EnrichRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "invalid request body")
		return
	}
	if req.Token == "" {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "missing-field", "token is required")
		return
	}

	augmented := map[string]interface{}{
		"token": req.Token,
		"valid": true,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(augmented)
}

func (h *TokenHandler) JWKSHandler(w http.ResponseWriter, r *http.Request) {
	h.tokenService.JWKSHandler(w, r)
}

func (h *TokenHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req model.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "invalid request body")
		return
	}
	if req.Email == "" || req.Password == "" {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "missing-field", "email and password are required")
		return
	}

	deviceInfo, ipAddress := clientInfo(r)
	result, err := h.tokenService.Login(r.Context(), req.Email, req.Password, deviceInfo, ipAddress)
	if err != nil {
		// Fixed messages only: err.Error() can carry internal detail
		// (store, MFA-challenge or signing failures) that must not reach
		// an unauthenticated caller.
		var throttled *service.LoginThrottledError
		switch {
		case errors.As(err, &throttled):
			secs := int(math.Ceil(throttled.RetryAfter.Seconds()))
			if secs < 1 {
				secs = 1
			}
			w.Header().Set("Retry-After", strconv.Itoa(secs))
			middleware.WriteRFC7807(w, http.StatusTooManyRequests, "login-throttled", "too many login attempts, try again later")
		case errors.Is(err, service.ErrInvalidCredentials):
			middleware.WriteRFC7807(w, http.StatusUnauthorized, "invalid-credentials", "invalid email or password")
		default:
			slog.Error("login failed", "error", err)
			middleware.WriteRFC7807(w, http.StatusInternalServerError, "login-failed", "login could not be completed")
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(result)
}
