package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/service"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/workloadidentity"
)

// WorkloadVerifier checks a projected ServiceAccount token. Satisfied by
// *workloadidentity.Verifier.
type WorkloadVerifier interface {
	Verify(ctx context.Context, raw string) (workloadidentity.Identity, error)
}

// TemporalTokenMinter issues Temporal tokens. Satisfied by *service.TokenService.
type TemporalTokenMinter interface {
	MintTemporalToken(id workloadidentity.Identity, audience string) (string, int, string, []string, error)
}

// WorkloadTemporalTokenHandler serves POST /v1/workload/temporal-token
// (Temporal client-auth plan TA-2, D8). The caller's own projected
// ServiceAccount token, as a Bearer, is the only credential: no API key, no
// request body. auth-service verifies it offline against the cluster JWKS
// (gate ledger O23), looks the workload up in the one allowlist
// (service.TemporalPermissionsFor) and returns a short-lived token
// for Temporal's frontend.
type WorkloadTemporalTokenHandler struct {
	verifier WorkloadVerifier
	minter   TemporalTokenMinter
	audience string
}

func NewWorkloadTemporalTokenHandler(v WorkloadVerifier, m TemporalTokenMinter, temporalAudience string) *WorkloadTemporalTokenHandler {
	return &WorkloadTemporalTokenHandler{verifier: v, minter: m, audience: temporalAudience}
}

type temporalTokenResponse struct {
	AccessToken string   `json:"access_token"`
	TokenType   string   `json:"token_type"`
	ExpiresIn   int      `json:"expires_in"`
	Permissions []string `json:"permissions"`
}

// Mint implements POST /v1/workload/temporal-token.
//
// 401 for any token problem (missing, malformed, forged, expired, wrong
// audience); the reason goes to the log, never to the caller. 503 when the
// cluster keys cannot be loaded (our outage, not the caller's fault). 403 for a
// genuine workload that holds no Temporal permissions. Token values are never
// logged.
func (h *WorkloadTemporalTokenHandler) Mint(w http.ResponseWriter, r *http.Request) {
	raw, ok := bearer(r)
	if !ok {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "missing-workload-token", "a projected ServiceAccount token is required as a Bearer credential")
		return
	}

	id, err := h.verifier.Verify(r.Context(), raw)
	if errors.Is(err, workloadidentity.ErrKeysUnavailable) {
		slog.Error("workload identity keys unavailable", "error", err)
		middleware.WriteRFC7807(w, http.StatusServiceUnavailable, "workload-identity-unavailable", "workload identity cannot be checked right now; retry later")
		return
	}
	if err != nil {
		slog.Warn("workload identity refused", "remote_addr", r.RemoteAddr, "error", err)
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "invalid-workload-token", "the workload token was not accepted")
		return
	}

	if _, allowed := service.TemporalPermissionsFor(id); !allowed {
		slog.Warn("temporal token refused: workload not permitted",
			"workload", id.Key(), "remote_addr", r.RemoteAddr)
		middleware.WriteRFC7807(w, http.StatusForbidden, "workload-not-permitted", "this workload holds no Temporal permissions")
		return
	}

	token, expiresIn, jti, perms, err := h.minter.MintTemporalToken(id, h.audience)
	if err != nil {
		slog.Error("temporal token mint failed", "workload", id.Key(), "error", err)
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "mint-failed", "could not issue a Temporal token")
		return
	}

	// Every mint is audit-logged, like service tokens: who got which
	// Temporal permissions, when, and under which jti.
	slog.Info("temporal token minted",
		"workload", id.Key(),
		"jti", jti,
		"permissions", strings.Join(perms, ","),
		"audience", h.audience,
		"expires_in_s", expiresIn,
		"remote_addr", r.RemoteAddr,
	)

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(temporalTokenResponse{
		AccessToken: token,
		TokenType:   "Bearer",
		ExpiresIn:   expiresIn,
		Permissions: perms,
	})
}

// bearer extracts a single Bearer credential. Anything else (another scheme,
// an empty value, embedded spaces) is treated as missing.
func bearer(r *http.Request) (string, bool) {
	h := r.Header.Get("Authorization")
	const prefix = "Bearer "
	if len(h) <= len(prefix) || !strings.EqualFold(h[:len(prefix)], prefix) {
		return "", false
	}
	raw := strings.TrimSpace(h[len(prefix):])
	if raw == "" || strings.ContainsAny(raw, " \t") {
		return "", false
	}
	return raw, true
}
