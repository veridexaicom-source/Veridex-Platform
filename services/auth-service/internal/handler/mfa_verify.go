package handler

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/google/uuid"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/cache"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/model"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/service"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/store"
)

// MFAVerifyHandler completes a login that Login() paused on an MFA
// challenge. It is intentionally unauthenticated (the caller doesn't have a
// token yet) — the challenge ID itself, plus the code/recovery-code check,
// is the security boundary. It sits behind the same per-IP rate limiter as
// password reset for brute-force resistance.
type MFAVerifyHandler struct {
	mfaSvc         *service.MFAService
	webAuthnSvc    *service.WebAuthnService
	tokenSvc       *service.TokenService
	challengeStore *cache.MFAChallengeStore
	userStore      *store.UserStore
	auditSvc       *service.AuditService
}

func NewMFAVerifyHandler(mfaSvc *service.MFAService, webAuthnSvc *service.WebAuthnService, tokenSvc *service.TokenService, challengeStore *cache.MFAChallengeStore, userStore *store.UserStore, auditSvc *service.AuditService) *MFAVerifyHandler {
	return &MFAVerifyHandler{mfaSvc: mfaSvc, webAuthnSvc: webAuthnSvc, tokenSvc: tokenSvc, challengeStore: challengeStore, userStore: userStore, auditSvc: auditSvc}
}

// WebAuthnLoginBeginRequest carries only the login challenge — the browser
// hasn't produced an assertion yet at this step.
type WebAuthnLoginBeginRequest struct {
	ChallengeID string `json:"challenge_id" validate:"required"`
}

// WebAuthnBegin starts the WebAuthn half of an MFA challenge: it resolves
// the challenge to a user (same as the TOTP path) and returns the assertion
// options for the browser's navigator.credentials.get() call.
func (h *MFAVerifyHandler) WebAuthnBegin(w http.ResponseWriter, r *http.Request) {
	var req WebAuthnLoginBeginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ChallengeID == "" {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "challenge_id is required")
		return
	}

	userIDStr, err := h.challengeStore.Get(r.Context(), req.ChallengeID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "invalid-challenge", "MFA challenge not found or expired")
		return
	}
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "invalid-challenge", "MFA challenge not found or expired")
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

// WebAuthnFinish takes the challenge ID via a query parameter — like
// WebAuthnHandler.RegisterFinish, the body is the raw
// navigator.credentials.get() response and must not be wrapped.
func (h *MFAVerifyHandler) WebAuthnFinish(w http.ResponseWriter, r *http.Request) {
	challengeID := r.URL.Query().Get("challenge_id")
	if challengeID == "" {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "missing-field", "challenge_id query parameter is required")
		return
	}

	userIDStr, err := h.challengeStore.Get(r.Context(), challengeID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "invalid-challenge", "MFA challenge not found or expired")
		return
	}
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "invalid-challenge", "MFA challenge not found or expired")
		return
	}

	if err := h.webAuthnSvc.FinishLogin(r.Context(), userID, challengeID, r); err != nil {
		_ = h.challengeStore.RegisterFailedAttempt(r.Context(), challengeID)
		h.logAttempt(r.Context(), userID, "webauthn", false)
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "invalid-assertion", err.Error())
		return
	}

	_ = h.challengeStore.Delete(r.Context(), challengeID)
	h.logAttempt(r.Context(), userID, "webauthn", true)

	deviceInfo, ipAddress := clientInfo(r)
	pair, err := h.tokenSvc.CompleteMFALogin(r.Context(), userID, deviceInfo, ipAddress)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "login-failed", err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(pair)
}

func (h *MFAVerifyHandler) Verify(w http.ResponseWriter, r *http.Request) {
	var req model.MFAVerifyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "invalid request body")
		return
	}
	if req.ChallengeID == "" || (req.Code == "" && req.RecoveryCode == "") {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "missing-field", "challenge_id and one of code/recovery_code are required")
		return
	}

	userIDStr, err := h.challengeStore.Get(r.Context(), req.ChallengeID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "invalid-challenge", "MFA challenge not found or expired")
		return
	}
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "invalid-challenge", "MFA challenge not found or expired")
		return
	}

	method := "totp"
	var valid bool
	if req.RecoveryCode != "" {
		method = "recovery_code"
		valid, err = h.mfaSvc.VerifyRecoveryCode(r.Context(), userID, req.RecoveryCode)
	} else {
		valid, err = h.mfaSvc.VerifyTOTP(r.Context(), userID, req.Code)
	}
	if err != nil || !valid {
		_ = h.challengeStore.RegisterFailedAttempt(r.Context(), req.ChallengeID)
		h.logAttempt(r.Context(), userID, method, false)
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "invalid-code", "invalid or expired code")
		return
	}

	// Single-use: destroy the challenge before issuing tokens so it can never
	// be replayed, even if the code itself would still validate (TOTP codes
	// remain valid for the whole 30s window plus skew).
	_ = h.challengeStore.Delete(r.Context(), req.ChallengeID)
	h.logAttempt(r.Context(), userID, method, true)

	deviceInfo, ipAddress := clientInfo(r)
	pair, err := h.tokenSvc.CompleteMFALogin(r.Context(), userID, deviceInfo, ipAddress)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "login-failed", err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(pair)
}

// logAttempt records every MFA login verification, success or failure — a
// run of failures against one account is exactly the signal an admin needs
// to notice a credential-stuffing attempt against a second factor.
func (h *MFAVerifyHandler) logAttempt(ctx context.Context, userID uuid.UUID, method string, success bool) {
	recordMFAVerification(method, success)

	user, err := h.userStore.Get(ctx, userID)
	if err != nil {
		return
	}
	action := "mfa.login.verified"
	if !success {
		action = "mfa.login.failed"
	}
	h.auditSvc.Log(ctx, model.AuditEntry{
		TenantID:     user.TenantID,
		UserID:       &userID,
		Action:       action,
		ResourceType: "user",
		ResourceID:   userID.String(),
		Metadata:     map[string]interface{}{"method": method},
	})
}
