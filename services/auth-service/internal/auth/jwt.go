package auth

import (
	"context"
	"fmt"

	"github.com/lestrrat-go/jwx/v2/jwt"
)

type JWTService struct {
	jwksManager *JWKSManager
	audience    string
	issuer      string
}

func NewJWTService(jwksManager *JWKSManager, audience, issuer string) *JWTService {
	return &JWTService{
		jwksManager: jwksManager,
		audience:    audience,
		issuer:      issuer,
	}
}

type UserClaims struct {
	UserID       string   `json:"sub"`
	TenantID     string   `json:"tenant_id"`
	Email        string   `json:"email,omitempty"`
	Roles        []string `json:"roles,omitempty"`
	Scopes       []string `json:"scopes,omitempty"`
	PIIClearance int      `json:"pii_clearance"`
	IssuedAt     int64    `json:"iat"`
	Expiry       int64    `json:"exp"`
	JTI          string   `json:"jti"`
	Issuer       string   `json:"iss"`
	Audience     []string `json:"aud"`

	// ActorUserID/ImpersonationSessionID (D170, Phase 13a): populated only
	// on a break-glass impersonation token. sub/UserID is the TARGET being
	// impersonated (so downstream authorization/tenant-resolution behaves
	// exactly as if the target were acting) -- ActorUserID is who is really
	// behind the wheel, and every audit entry produced under this token must
	// record both, never just the target (see middleware.ImpersonationAudit).
	ActorUserID            string `json:"actor_user_id,omitempty"`
	ImpersonationSessionID string `json:"impersonation_session_id,omitempty"`

	// TokenType is "internal_service" on a MintServiceToken token and empty
	// on a user token. Ingestion token exchange refuses a service token as
	// its subject (plan AUTH-D98, C5).
	TokenType string `json:"token_type,omitempty"`
}

func (s *JWTService) ValidateToken(ctx context.Context, tokenStr string) (*UserClaims, error) {
	keySet := s.jwksManager.KeySet()
	if keySet == nil {
		return nil, fmt.Errorf("JWKS key set not initialized")
	}

	token, err := jwt.Parse(
		[]byte(tokenStr),
		jwt.WithKeySet(keySet),
		jwt.WithAudience(s.audience),
		jwt.WithIssuer(s.issuer),
		jwt.WithValidate(true),
	)
	if err != nil {
		return nil, fmt.Errorf("invalid token: %w", err)
	}

	required := []string{"sub", "tenant_id", "jti"}
	for _, claim := range required {
		if _, ok := token.Get(claim); !ok {
			return nil, fmt.Errorf("missing required claim: %s", claim)
		}
	}

	privateClaims := token.PrivateClaims()

	piiLevel := 0
	if v, ok := privateClaims["pii_clearance"].(float64); ok {
		piiLevel = int(v)
	}

	var roles, scopes []string
	if v, ok := privateClaims["roles"].([]interface{}); ok {
		for _, r := range v {
			if s, ok := r.(string); ok {
				roles = append(roles, s)
			}
		}
	}
	if v, ok := privateClaims["scopes"].([]interface{}); ok {
		for _, s := range v {
			if str, ok := s.(string); ok {
				scopes = append(scopes, str)
			}
		}
	}

	var email string
	if v, ok := privateClaims["email"].(string); ok {
		email = v
	}

	var tenantID string
	if v, ok := privateClaims["tenant_id"].(string); ok {
		tenantID = v
	}

	var actorUserID, impersonationSessionID, tokenType string
	if v, ok := privateClaims["token_type"].(string); ok {
		tokenType = v
	}
	if v, ok := privateClaims["actor_user_id"].(string); ok {
		actorUserID = v
	}
	if v, ok := privateClaims["impersonation_session_id"].(string); ok {
		impersonationSessionID = v
	}

	claims := &UserClaims{
		UserID:                 token.Subject(),
		TenantID:               tenantID,
		Email:                  email,
		Roles:                  roles,
		Scopes:                 scopes,
		PIIClearance:           piiLevel,
		IssuedAt:               token.IssuedAt().Unix(),
		Expiry:                 token.Expiration().Unix(),
		JTI:                    token.JwtID(),
		Issuer:                 token.Issuer(),
		Audience:               token.Audience(),
		ActorUserID:            actorUserID,
		ImpersonationSessionID: impersonationSessionID,
		TokenType:              tokenType,
	}

	return claims, nil
}
