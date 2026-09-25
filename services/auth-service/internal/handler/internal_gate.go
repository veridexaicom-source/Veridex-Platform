package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/google/uuid"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/cache"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/model"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/service"
)

// InternalGateHandler serves hitl-service's gate-signing verification
// (Phase 3b, EG-15) on the ServiceAPIKey-gated /internal/v1 group. It is a
// gate-scoped second-factor check, NOT a login: no challenge here ever
// issues a token pair, which is the whole reason these endpoints exist
// separately from /v1/auth/mfa/* (those complete a Login()-paused MFA
// challenge with CompleteMFALogin).
type InternalGateHandler struct {
	mfaSvc         *service.MFAService
	webAuthnSvc    *service.WebAuthnService
	challengeStore *cache.MFAChallengeStore
	auditSvc       *service.AuditService
	attemptLimiter *cache.AttemptLimiter
}

// WithAttemptLimiter caps code guesses per user across all challenges. Pass
// the same limiter as the login MFA handler so gate and login guesses share
// one budget.
func (h *InternalGateHandler) WithAttemptLimiter(l *cache.AttemptLimiter) *InternalGateHandler {
	h.attemptLimiter = l
	return h
}

func NewInternalGateHandler(mfaSvc *service.MFAService, webAuthnSvc *service.WebAuthnService, challengeStore *cache.MFAChallengeStore, auditSvc *service.AuditService) *InternalGateHandler {
	return &InternalGateHandler{mfaSvc: mfaSvc, webAuthnSvc: webAuthnSvc, challengeStore: challengeStore, auditSvc: auditSvc}
}

type gateChallengeRequest struct {
	UserID string `json:"user_id"`
}

// CreateChallenge issues a gate-scoped second-factor challenge for the
// reviewer. Same store and TTL/attempt-limit semantics as login MFA.
func (h *InternalGateHandler) CreateChallenge(w http.ResponseWriter, r *http.Request) {
	var req gateChallengeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.UserID == "" {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "user_id is required")
		return
	}
	if _, err := uuid.Parse(req.UserID); err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "user_id must be a UUID")
		return
	}
	id, err := h.challengeStore.Create(r.Context(), req.UserID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "challenge-failed", err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"challenge_id": id})
}

type gateVerifyRequest struct {
	ChallengeID  string `json:"challenge_id"`
	Code         string `json:"code,omitempty"`
	RecoveryCode string `json:"recovery_code,omitempty"`
}

// VerifyTOTP checks a TOTP or recovery code against a gate challenge
// (gate_auth_mode=mfa_totp). 204 on success, 401 otherwise. Single-use.
func (h *InternalGateHandler) VerifyTOTP(w http.ResponseWriter, r *http.Request) {
	var req gateVerifyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ChallengeID == "" || (req.Code == "" && req.RecoveryCode == "") {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "challenge_id and one of code/recovery_code are required")
		return
	}

	// See mfa_guard.go for why each step is atomic and in this order.
	userID, ok := reserveChallenge(w, r, h.challengeStore, req.ChallengeID, gateChallengeNotFound)
	if !ok {
		return
	}
	if !limitUserAttempts(w, r, h.attemptLimiter, userID) {
		return
	}
	if _, valid := checkSecondFactor(r.Context(), h.mfaSvc, h.challengeStore, userID, req.Code, req.RecoveryCode); !valid {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "invalid-code", "invalid or expired code")
		return
	}
	if !consumeChallenge(w, r, h.challengeStore, req.ChallengeID, gateChallengeNotFound) {
		return
	}
	resetUserAttempts(r.Context(), h.attemptLimiter, userID)
	w.WriteHeader(http.StatusNoContent)
}

// WebAuthnBegin returns assertion options for a gate challenge
// (gate_auth_mode=fido2). Mirrors the login flow's begin step without any
// login side effects.
func (h *InternalGateHandler) WebAuthnBegin(w http.ResponseWriter, r *http.Request) {
	var req gateVerifyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ChallengeID == "" {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "challenge_id is required")
		return
	}
	userID, ok := h.resolveChallenge(w, r, req.ChallengeID)
	if !ok {
		return
	}
	assertion, err := h.webAuthnSvc.BeginLogin(r.Context(), userID, req.ChallengeID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "begin-failed", err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(assertion)
}

// WebAuthnFinish verifies the browser assertion for a gate challenge. The
// body is the raw navigator.credentials.get() response (same contract as
// the login finish endpoint); challenge_id rides the query string. 204/401.
func (h *InternalGateHandler) WebAuthnFinish(w http.ResponseWriter, r *http.Request) {
	challengeID := r.URL.Query().Get("challenge_id")
	if challengeID == "" {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "missing-field", "challenge_id query parameter is required")
		return
	}
	userID, ok := reserveChallenge(w, r, h.challengeStore, challengeID, gateChallengeNotFound)
	if !ok {
		return
	}
	if err := h.webAuthnSvc.FinishLogin(r.Context(), userID, challengeID, r); err != nil {
		slog.Info("WebAuthn gate assertion rejected", "error", err)
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "invalid-assertion", "security key verification failed")
		return
	}
	if !consumeChallenge(w, r, h.challengeStore, challengeID, gateChallengeNotFound) {
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type auditLogRequest struct {
	TenantID     string                 `json:"tenant_id"`
	UserID       string                 `json:"user_id,omitempty"`
	Action       string                 `json:"action"`
	ResourceType string                 `json:"resource_type"`
	ResourceID   string                 `json:"resource_id"`
	Metadata     map[string]interface{} `json:"metadata,omitempty"`
}

// AuditLog writes one hash-chained auth_logs entry SYNCHRONOUSLY (EG-15:
// the caller must not proceed unless the row is durably persisted) and
// returns its reference hash.
func (h *InternalGateHandler) AuditLog(w http.ResponseWriter, r *http.Request) {
	var req auditLogRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.TenantID == "" || req.Action == "" {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "tenant_id and action are required")
		return
	}
	tenantID, err := uuid.Parse(req.TenantID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "tenant_id must be a UUID")
		return
	}
	entry := model.AuditEntry{
		TenantID:     tenantID,
		Action:       req.Action,
		ResourceType: req.ResourceType,
		ResourceID:   req.ResourceID,
		Metadata:     req.Metadata,
	}
	if req.UserID != "" {
		uid, err := uuid.Parse(req.UserID)
		if err != nil {
			middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "user_id must be a UUID")
			return
		}
		entry.UserID = &uid
	}

	ref, err := h.auditSvc.LogSync(r.Context(), entry)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "audit-write-failed", err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"ref": ref})
}

const gateChallengeNotFound = "gate challenge not found or expired"

// resolveChallenge maps a challenge ID to its bound user without spending an
// attempt (WebAuthn begin only), writing the 401 itself on failure.
func (h *InternalGateHandler) resolveChallenge(w http.ResponseWriter, r *http.Request, challengeID string) (uuid.UUID, bool) {
	userIDStr, err := h.challengeStore.Get(r.Context(), challengeID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "invalid-challenge", "gate challenge not found or expired")
		return uuid.Nil, false
	}
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "invalid-challenge", "gate challenge not found or expired")
		return uuid.Nil, false
	}
	return userID, true
}
