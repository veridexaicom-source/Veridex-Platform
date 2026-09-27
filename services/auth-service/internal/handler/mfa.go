package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/google/uuid"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/service"
)

// MFAHandler exposes the authenticated self-service MFA enrollment surface.
// Every operation is scoped to the caller's own JWT identity.
type MFAHandler struct {
	mfaSvc *service.MFAService
}

func NewMFAHandler(mfaSvc *service.MFAService) *MFAHandler {
	return &MFAHandler{mfaSvc: mfaSvc}
}

// Health runs the MFA subsystem's synthetic self-check (encryption
// round-trip for the current and, if configured, previous key; a TOTP
// generate/validate self-test; and the key_version distribution used to
// gate key rotation). It's registered under AdminGuard, not self-service —
// see docs/runbooks/mfa-key-rotation.md and
// docs/runbooks/mfa-webauthn-staging-validation.md for how it's used.
//
// 503 is reserved for report.Healthy == false — the live login path
// (current-key round-trip or the TOTP self-test) is broken. A previous-key
// or key-version-query failure only degrades (report.Degraded, still HTTP
// 200) since it only matters mid-rotation; see MFAHealthReport's doc
// comment for why these are deliberately not the same signal.
//
// Do not wire this endpoint to a Kubernetes liveness/readiness probe: a
// degraded-but-not-unhealthy rotation misconfiguration should surface as a
// stable, actionable signal in this response body, not as a pod restart —
// restarting the process would not fix a bad previous-key value and would
// just crash-loop instead of leaving a debuggable state. Use /healthz and
// /readyz (handler/health.go) for probes.
func (h *MFAHandler) Health(w http.ResponseWriter, r *http.Request) {
	report := h.mfaSvc.HealthCheck(r.Context())

	w.Header().Set("Content-Type", "application/json")
	if !report.Healthy {
		w.WriteHeader(http.StatusServiceUnavailable)
	}
	json.NewEncoder(w).Encode(report)
}

func (h *MFAHandler) Status(w http.ResponseWriter, r *http.Request) {
	userID, ok := callerUserID(r)
	if !ok {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "missing-claims", "no authenticated user")
		return
	}

	status, err := h.mfaSvc.Status(r.Context(), userID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "status-failed", err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(status)
}

func (h *MFAHandler) EnrollTOTP(w http.ResponseWriter, r *http.Request) {
	userID, ok := callerUserID(r)
	if !ok {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "missing-claims", "no authenticated user")
		return
	}
	claims := middleware.GetUserClaims(r.Context())

	resp, err := h.mfaSvc.Enroll(r.Context(), userID, claims.Email)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "enroll-failed", err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (h *MFAHandler) ConfirmEnroll(w http.ResponseWriter, r *http.Request) {
	userID, ok := callerUserID(r)
	if !ok {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "missing-claims", "no authenticated user")
		return
	}
	claims := middleware.GetUserClaims(r.Context())
	tenantID, _ := uuid.Parse(claims.TenantID)

	var req model.MFAConfirmRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Code == "" {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "code is required")
		return
	}

	codes, err := h.mfaSvc.ConfirmEnroll(r.Context(), userID, tenantID, req.Code)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "confirm-failed", err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(model.MFAConfirmResponse{RecoveryCodes: codes})
}

func (h *MFAHandler) Disable(w http.ResponseWriter, r *http.Request) {
	userID, ok := callerUserID(r)
	if !ok {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "missing-claims", "no authenticated user")
		return
	}
	claims := middleware.GetUserClaims(r.Context())
	tenantID, _ := uuid.Parse(claims.TenantID)

	var req model.MFADisableRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Password == "" {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "password is required")
		return
	}

	if err := h.mfaSvc.Disable(r.Context(), userID, tenantID, req.Password); err != nil {
		if errors.Is(err, service.ErrReauthThrottled) {
			middleware.WriteRFC7807(w, http.StatusTooManyRequests, "reauth-throttled", err.Error())
			return
		}
		middleware.WriteRFC7807(w, http.StatusBadRequest, "disable-failed", err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *MFAHandler) RegenerateRecoveryCodes(w http.ResponseWriter, r *http.Request) {
	userID, ok := callerUserID(r)
	if !ok {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "missing-claims", "no authenticated user")
		return
	}
	claims := middleware.GetUserClaims(r.Context())
	tenantID, _ := uuid.Parse(claims.TenantID)

	var req model.MFARegenerateRecoveryCodesRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Password == "" {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "password is required")
		return
	}

	codes, err := h.mfaSvc.RegenerateRecoveryCodes(r.Context(), userID, tenantID, req.Password)
	if err != nil {
		if errors.Is(err, service.ErrReauthThrottled) {
			middleware.WriteRFC7807(w, http.StatusTooManyRequests, "reauth-throttled", err.Error())
			return
		}
		middleware.WriteRFC7807(w, http.StatusBadRequest, "regenerate-failed", err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(model.MFARegenerateRecoveryCodesResponse{RecoveryCodes: codes})
}
