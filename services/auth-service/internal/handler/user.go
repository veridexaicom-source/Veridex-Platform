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

type UserHandler struct {
	userService    *service.UserService
	sessionService *store.SessionStore
	tokenStore     *store.TokenStore
}

func NewUserHandler(userSvc *service.UserService, sessionSvc *store.SessionStore, tokenStore *store.TokenStore) *UserHandler {
	return &UserHandler{
		userService:    userSvc,
		sessionService: sessionSvc,
		tokenStore:     tokenStore,
	}
}

func (h *UserHandler) Info(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "unauthorized", "user claims not found")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(claims)
}

func (h *UserHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "unauthorized", "user claims not found")
		return
	}

	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-user-id", "invalid user ID in claims")
		return
	}

	user, err := h.userService.Get(r.Context(), userID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusNotFound, "user-not-found", err.Error())
		return
	}

	profile := model.UserProfile{
		ID:           user.ID,
		Email:        user.Email,
		DisplayName:  user.DisplayName,
		DepartmentID: user.DepartmentID,
		Preferences:  user.Preferences,
		CreatedAt:    user.CreatedAt,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(profile)
}

func (h *UserHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "unauthorized", "user claims not found")
		return
	}

	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-user-id", "invalid user ID in claims")
		return
	}

	// SECURITY: decode into the self-service type, not UpdateUserRequest.
	//
	// This handler previously decoded UpdateUserRequest and passed it straight
	// to userService.Update, which writes whichever fields are present --
	// including pii_clearance, status, department_id and email. The route sits
	// on the tenant self-service surface behind JWT + TenantGuard only, so any
	// authenticated user could raise their own pii_clearance; token_service
	// stamps it into the JWT and forward_auth propagates it as
	// X-PII-Clearance to every downstream service. Unknown JSON fields are
	// ignored by encoding/json, so a request carrying them now has no effect.
	var req model.UpdateProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-request", "invalid request body")
		return
	}

	user, err := h.userService.UpdateProfile(r.Context(), userID, &req)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "update-failed", err.Error())
		return
	}

	profile := model.UserProfile{
		ID:           user.ID,
		Email:        user.Email,
		DisplayName:  user.DisplayName,
		DepartmentID: user.DepartmentID,
		Preferences:  user.Preferences,
		CreatedAt:    user.CreatedAt,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(profile)
}

func (h *UserHandler) ListSessions(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "unauthorized", "user claims not found")
		return
	}

	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-user-id", "invalid user ID in claims")
		return
	}

	sessions, err := h.sessionService.ListByUser(r.Context(), userID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusInternalServerError, "list-sessions-failed", err.Error())
		return
	}

	// Wrapped in model.ListResponse to match every other list endpoint's
	// contract -- the frontend (ProfilePage.tsx) reads response.data, so an
	// unwrapped array silently rendered as "no data" even with real rows.
	// ListByUser has no cursor pagination (a user's session count is small),
	// so pagination here is a fixed, non-paginating placeholder.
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

func (h *UserHandler) RevokeSession(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		middleware.WriteRFC7807(w, http.StatusUnauthorized, "unauthorized", "user claims not found")
		return
	}

	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-user-id", "invalid user ID in claims")
		return
	}

	sessionID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusBadRequest, "invalid-session-id", "invalid session ID")
		return
	}

	// Scoped to the caller's own user_id (RevokeForUser, not the admin-only
	// Revoke) so an authenticated user can only revoke their own sessions —
	// session IDs are not secret and must not be usable to log out other
	// users.
	refreshHash, err := h.sessionService.RevokeForUser(r.Context(), sessionID, userID)
	if err != nil {
		middleware.WriteRFC7807(w, http.StatusNotFound, "revoke-failed", err.Error())
		return
	}

	// Revoking only the user_sessions row would be cosmetic -- the device's
	// refresh token would still work. Cascade into refresh_tokens so the
	// session is actually killed, not just hidden from the list.
	if h.tokenStore != nil && refreshHash != "" {
		_ = h.tokenStore.RevokeRefreshTokenByHash(r.Context(), refreshHash)
	}

	w.WriteHeader(http.StatusNoContent)
}
