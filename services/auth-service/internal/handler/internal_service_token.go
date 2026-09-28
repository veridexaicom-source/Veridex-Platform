package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/google/uuid"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/service"
)

// ServiceTokenHandler serves POST /internal/v1/service-tokens (Phase 3c,
// EG-31): mints short-lived tenant-scoped JWTs for in-cluster service
// callers (currently temporal-workers resolving presigned document URLs
// from file-manager). Gated by middleware.ServiceAPIKey like the rest of
// /internal/v1 — the API key is the credential; the request body is
// metadata that scopes and audits the minted token.
type ServiceTokenHandler struct {
	tokenService *service.TokenService
}

func NewServiceTokenHandler(tokenService *service.TokenService) *ServiceTokenHandler {
	return &ServiceTokenHandler{tokenService: tokenService}
}

type serviceTokenRequest struct {
	TenantID string `json:"tenant_id"`
	Service  string `json:"service"`
	// Purpose/WorkflowID/Activity are optional audit metadata: they cost the
	// caller one line each and make the mint audit log answer "which workflow
	// asked for this token and why" during an investigation, instead of only
	// "some worker minted a token for tenant X".
	Purpose    string `json:"purpose,omitempty"`
	WorkflowID string `json:"workflow_id,omitempty"`
	Activity   string `json:"activity,omitempty"`
	// Scope requests an elevated scope beyond the default "service:documents".
	// Almost always omitted. TokenService.MintServiceToken enforces the actual
	// allowlist — this handler passes the value through without judging it, so
	// there is exactly one place (allowedElevatedScopes) that decides who can
	// get what.
	Scope string `json:"scope,omitempty"`
}

type serviceTokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
}

// Mint implements POST /internal/v1/service-tokens.
func (h *ServiceTokenHandler) Mint(w http.ResponseWriter, r *http.Request) {
	var req serviceTokenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-body", "request body must be valid JSON")
		return
	}

	if req.Service == "" {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "missing-service", "service name is required")
		return
	}

	tenantID, err := uuid.Parse(req.TenantID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-tenant-id", "tenant_id must be a valid UUID")
		return
	}

	token, expiresIn, jti, err := h.tokenService.MintServiceToken(tenantID, req.Service, req.Purpose, req.Scope)
	if err != nil {
		// A rejected elevated-scope request is a client error (this caller is
		// not on the allowlist for the scope it asked for), not a server fault —
		// distinct from mint-failed below, which is this service's own signing
		// failure.
		slog.Warn("service token scope request refused",
			"service", req.Service, "tenant_id", tenantID.String(), "scope", req.Scope,
			"remote_addr", r.RemoteAddr, "error", err)
		middleware.WriteRFC7807(w, http.StatusForbidden, "scope-not-permitted", err.Error())
		return
	}

	// Every mint is audit-logged: a service token grants tenant-scoped access
	// to downstream services, so its issuance must be reconstructable. scope is
	// logged even though it's usually empty (=> "service:documents") — an
	// elevated-scope mint is exactly the event this log line most needs to
	// make reconstructable.
	slog.Info("service token minted",
		"service", req.Service,
		"tenant_id", tenantID.String(),
		"jti", jti,
		"purpose", req.Purpose,
		"workflow_id", req.WorkflowID,
		"activity", req.Activity,
		"scope", req.Scope,
		"expires_in_s", expiresIn,
		"remote_addr", r.RemoteAddr,
	)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(serviceTokenResponse{
		AccessToken: token,
		TokenType:   "Bearer",
		ExpiresIn:   expiresIn,
	})
}
