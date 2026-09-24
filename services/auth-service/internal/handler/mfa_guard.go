package handler

import (
	"context"
	"log/slog"
	"math"
	"net/http"
	"strconv"

	"github.com/google/uuid"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/cache"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/service"
)

// The second-factor steps shared by login MFA (mfa_verify.go) and HITL gate
// signing (internal_gate.go), so the two cannot drift apart. Order matters:
//
//  1. reserveChallenge  -- atomically spend one of the challenge's attempts
//  2. limitUserAttempts -- spend one of the user's attempts across challenges
//  3. checkSecondFactor -- verify the code; a TOTP code is accepted once only
//  4. consumeChallenge  -- atomically take the challenge; one winner only

func reserveChallenge(w http.ResponseWriter, r *http.Request, store *cache.MFAChallengeStore, id, notFound string) (uuid.UUID, bool) {
	userIDStr, err := store.Reserve(r.Context(), id)
	if err == nil {
		if userID, perr := uuid.Parse(userIDStr); perr == nil {
			return userID, true
		}
	}
	middleware.WriteRFC7807(w, http.StatusUnauthorized, "invalid-challenge", notFound)
	return uuid.Nil, false
}

// limitUserAttempts writes 429 and returns false when the user has used up
// their code guesses. A nil limiter or a Redis error lets the request
// through: the per-challenge cap still applies.
func limitUserAttempts(w http.ResponseWriter, r *http.Request, l *cache.AttemptLimiter, userID uuid.UUID) bool {
	if l == nil {
		return true
	}
	allowed, retryAfter, err := l.Attempt(r.Context(), userID.String())
	if err != nil {
		slog.Warn("MFA attempt limiter unavailable", "error", err)
		return true
	}
	if !allowed {
		secs := int(math.Ceil(retryAfter.Seconds()))
		if secs < 1 {
			secs = 1
		}
		w.Header().Set("Retry-After", strconv.Itoa(secs))
		middleware.WriteRFC7807(w, http.StatusTooManyRequests, "mfa-throttled", "too many verification attempts, try again later")
		return false
	}
	return true
}

// checkSecondFactor verifies a recovery code or TOTP code. A TOTP code that
// validates is then claimed; a second use inside the replay window fails,
// and so does a failure to record the claim (fail closed).
func checkSecondFactor(ctx context.Context, mfaSvc *service.MFAService, store *cache.MFAChallengeStore, userID uuid.UUID, code, recoveryCode string) (method string, valid bool) {
	if recoveryCode != "" {
		ok, err := mfaSvc.VerifyRecoveryCode(ctx, userID, recoveryCode)
		return "recovery_code", err == nil && ok
	}
	ok, err := mfaSvc.VerifyTOTP(ctx, userID, code)
	if err != nil || !ok {
		return "totp", false
	}
	first, err := store.ClaimTOTPCode(ctx, userID.String(), code)
	if err != nil {
		slog.Error("TOTP replay check failed; rejecting code", "error", err)
		return "totp", false
	}
	return "totp", first
}

// consumeChallenge takes the challenge after a successful check. Only one
// of several concurrent successful requests gets true.
func consumeChallenge(w http.ResponseWriter, r *http.Request, store *cache.MFAChallengeStore, id, notFound string) bool {
	ok, err := store.Consume(r.Context(), id)
	if err != nil {
		slog.Error("consume MFA challenge", "error", err)
	}
	if !ok {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "invalid-challenge", notFound)
		return false
	}
	return true
}

func resetUserAttempts(ctx context.Context, l *cache.AttemptLimiter, userID uuid.UUID) {
	if l == nil {
		return
	}
	if err := l.Reset(ctx, userID.String()); err != nil {
		slog.Warn("reset MFA attempt limiter", "error", err)
	}
}
