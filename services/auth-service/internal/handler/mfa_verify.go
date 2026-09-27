package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/google/uuid"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/cache"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/service"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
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
	attemptLimiter *cache.AttemptLimiter
	resolver       *store.TenantResolver
}

func NewMFAVerifyHandler(mfaSvc *service.MFAService, webAuthnSvc *service.WebAuthnService, tokenSvc *service.TokenService, challengeStore *cache.MFAChallengeStore, userStore *store.UserStore, auditSvc *service.AuditService) *MFAVerifyHandler {
	return &MFAVerifyHandler{mfaSvc: mfaSvc, webAuthnSvc: webAuthnSvc, tokenSvc: tokenSvc, challengeStore: challengeStore, userStore: userStore, auditSvc: auditSvc}
}

// WithAttemptLimiter caps code guesses per user across all challenges.
func (h *MFAVerifyHandler) WithAttemptLimiter(l *cache.AttemptLimiter) *MFAVerifyHandler {
	h.attemptLimiter = l
	return h
}

// WithTenantResolver scopes each verification to the challenged user's
// tenant, resolved through a SECURITY DEFINER resolver (RLS design phase 3a):
// the Redis challenge yields a user id and nothing else. Without it the
// flows run unscoped.
func (h *MFAVerifyHandler) WithTenantResolver(r *store.TenantResolver) *MFAVerifyHandler {
	h.resolver = r
	return h
}

// scopeToUser returns r scoped to userID's tenant. A user that no longer
// resolves leaves r unscoped; the store calls that follow then fail as they
// did before.
func (h *MFAVerifyHandler) scopeToUser(r *http.Request, userID uuid.UUID) *http.Request {
	if h.resolver == nil {
		return r
	}
	tenantID, err := h.resolver.UserTenant(r.Context(), userID)
	if err != nil {
		if !errors.Is(err, store.ErrTenantNotResolved) {
			slog.Error("resolve MFA user tenant", "error", err)
		}
		return r
	}
	return r.WithContext(store.WithTenant(r.Context(), tenantID))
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
	r = h.scopeToUser(r, userID)

	assertion, err := h.webAuthnSvc.BeginLogin(r.Context(), userID, req.ChallengeID)
	if err != nil {
		middleware.WriteProblemLogged(w, r, http.StatusBadRequest, "begin-failed", "security key sign-in could not be started", err)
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

	userID, ok := reserveChallenge(w, r, h.challengeStore, challengeID, "MFA challenge not found or expired")
	if !ok {
		return
	}
	r = h.scopeToUser(r, userID)

	if err := h.webAuthnSvc.FinishLogin(r.Context(), userID, challengeID, r); err != nil {
		slog.Info("WebAuthn login assertion rejected", "error", err)
		h.logAttempt(r.Context(), userID, "webauthn", false)
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "invalid-assertion", "security key verification failed")
		return
	}
	if !consumeChallenge(w, r, h.challengeStore, challengeID, "MFA challenge not found or expired") {
		return
	}
	h.logAttempt(r.Context(), userID, "webauthn", true)

	deviceInfo, ipAddress := clientInfo(r)
	pair, err := h.tokenSvc.CompleteMFALogin(r.Context(), userID, deviceInfo, ipAddress)
	if err != nil {
		slog.Error("complete MFA login", "error", err)
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "login-failed", "login could not be completed")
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

	// See mfa_guard.go for why each step is atomic and in this order.
	userID, ok := reserveChallenge(w, r, h.challengeStore, req.ChallengeID, "MFA challenge not found or expired")
	if !ok {
		return
	}
	r = h.scopeToUser(r, userID)
	if !limitUserAttempts(w, r, h.attemptLimiter, userID) {
		return
	}
	method, valid := checkSecondFactor(r.Context(), h.mfaSvc, h.challengeStore, userID, req.Code, req.RecoveryCode)
	if !valid {
		h.logAttempt(r.Context(), userID, method, false)
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "invalid-code", "invalid or expired code")
		return
	}
	if !consumeChallenge(w, r, h.challengeStore, req.ChallengeID, "MFA challenge not found or expired") {
		return
	}
	resetUserAttempts(r.Context(), h.attemptLimiter, userID)
	h.logAttempt(r.Context(), userID, method, true)

	deviceInfo, ipAddress := clientInfo(r)
	pair, err := h.tokenSvc.CompleteMFALogin(r.Context(), userID, deviceInfo, ipAddress)
	if err != nil {
		slog.Error("complete MFA login", "error", err)
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "login-failed", "login could not be completed")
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
