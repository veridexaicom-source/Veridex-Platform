package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/auth"
	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/model"
)

type contextKey string

const (
	CtxKeyUser      contextKey = "user_claims"
	CtxKeyTenant    contextKey = "tenant_id"
	CtxKeyRequestID contextKey = "request_id"
)

type UserClaims = auth.UserClaims

func GetUserClaims(ctx context.Context) *UserClaims {
	claims, ok := ctx.Value(CtxKeyUser).(*UserClaims)
	if !ok {
		return nil
	}
	return claims
}

func extractBearerToken(r *http.Request) string {
	auth := r.Header.Get("Authorization")
	if !strings.HasPrefix(auth, "Bearer ") {
		return ""
	}
	return strings.TrimPrefix(auth, "Bearer ")
}

func WriteRFC7807(w http.ResponseWriter, status int, title, detail string) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	resp := model.ErrorResponse{
		Type:   "https://auth.veridexeai.com/errors/" + title,
		Title:  title,
		Status: status,
		Detail: detail,
	}
	json.NewEncoder(w).Encode(resp)
}

func JWTValidation(jwtSvc *auth.JWTService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tokenStr := extractBearerToken(r)
			if tokenStr == "" {
				WriteRFC7807(w, http.StatusUnauthorized, "missing_authorization",
					"Authorization header with Bearer token is required")
				return
			}

			claims, err := jwtSvc.ValidateToken(r.Context(), tokenStr)
			if err != nil {
				WriteProblemLogged(w, r, http.StatusUnauthorized, "invalid_token", "invalid or expired token", err)
				return
			}

			ctx := context.WithValue(r.Context(), CtxKeyUser, claims)
			ctx = context.WithValue(ctx, CtxKeyTenant, claims.TenantID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
