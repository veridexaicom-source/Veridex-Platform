package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/model"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/service"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/store"
)

type AdminSessionHandler struct {
	sessionStore *store.SessionStore
	tokenStore   *store.TokenStore
	tokenSvc     *service.TokenService
}

func NewAdminSessionHandler(sessionStore *store.SessionStore, tokenStore *store.TokenStore, tokenSvc *service.TokenService) *AdminSessionHandler {
	return &AdminSessionHandler{
		sessionStore: sessionStore,
		tokenStore:   tokenStore,
		tokenSvc:     tokenSvc,
	}
}

func (h *AdminSessionHandler) List(w http.ResponseWriter, r *http.Request) {
	userIDStr := chi.URLParam(r, "id")
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-user-id", "invalid user ID")
		return
	}

	sessions, err := h.sessionStore.ListByUser(r.Context(), userID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "list-failed", err.Error())
		return
	}

	// Wrapped in model.ListResponse to match every other list endpoint's
	// contract and UserSessionsPage.tsx's data?.data read -- same shape
	// mismatch as UserHandler.ListSessions (user.go).
	resp := model.ListResponse{
		Data: sessions,
		Pagination: model.Pagination{
			HasMore: false,
			Limit:   len(sessions),
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (h *AdminSessionHandler) Revoke(w http.ResponseWriter, r *http.Request) {
	sessionIDStr := chi.URLParam(r, "id")
	sessionID, err := uuid.Parse(sessionIDStr)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-session-id", "invalid session ID")
		return
	}

	refreshHash, err := h.sessionStore.Revoke(r.Context(), sessionID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "revoke-failed", err.Error())
		return
	}

	// Same cascade rationale as the self-service revoke in user.go: deleting
	// only the user_sessions row leaves the device's refresh token live.
	if h.tokenStore != nil && refreshHash != "" {
		_ = h.tokenStore.RevokeRefreshTokenByHash(r.Context(), refreshHash)
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *AdminSessionHandler) RevokeAll(w http.ResponseWriter, r *http.Request) {
	userIDStr := chi.URLParam(r, "id")
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-user-id", "invalid user ID")
		return
	}

	refreshHashes, err := h.sessionStore.RevokeAllByUser(r.Context(), userID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "revoke-all-failed", err.Error())
		return
	}

	if h.tokenStore != nil {
		for _, hash := range refreshHashes {
			_ = h.tokenStore.RevokeRefreshTokenByHash(r.Context(), hash)
		}
	}

	// UserSessionsPage.tsx reads r.revoked from the response body; a bare 204
	// decodes to undefined client-side and throws on that read.
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]int{"revoked": len(refreshHashes)})
}

func (h *AdminSessionHandler) RevokeTokens(w http.ResponseWriter, r *http.Request) {
	userIDStr := chi.URLParam(r, "id")
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-user-id", "invalid user ID")
		return
	}

	// RevokeAllUserTokens revokes DB refresh tokens AND writes revoked:user:<id>
	// to Redis so ForwardAuth immediately rejects outstanding access tokens.
	count, err := h.tokenSvc.RevokeAllUserTokens(r.Context(), userID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "revoke-tokens-failed", err.Error())
		return
	}

	// Same reason as RevokeAll above: UserSessionsPage.tsx reads r.revoked.
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]int{"revoked": count})
}
