package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/lestrrat-go/jwx/v2/jwk"
	"github.com/lestrrat-go/jwx/v2/jwt"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/auth"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

// IngestionAudience is the only audience the exchange mints for.
const IngestionAudience = "ingestion"

// IngestionTokenMaxTTL caps an ingestion token. 240 s leaves 60 s for the
// verifier's clock skew inside the approved 5-minute revocation lag (plan
// AUTH-D98, C5; ingestion D6). Ingestion IS-1 (D16) must verify with 60 s
// of skew or less.
const IngestionTokenMaxTTL = 240 * time.Second

// Refusals. Each is a fail-closed outcome of the exchange; the handler maps
// them all to 4xx without saying which check failed beyond the code.
var (
	ErrExchangeSubjectType     = errors.New("subject token type not accepted")
	ErrExchangeSubjectCutOff   = errors.New("subject token is cut off")
	ErrExchangeSubjectInactive = errors.New("subject or tenant is not active")
	ErrExchangeTenantBlocked   = errors.New("tenant holds roles with reserved names; rename them first")
	ErrExchangeSubjectExpired  = errors.New("subject token too close to expiry")
)

// IngestionToken is a minted ingestion token.
type IngestionToken struct {
	AccessToken string
	ExpiresIn   int
}

// IngestionExchangeService mints ingestion-audience tokens from a user's own
// access token (RFC 8693 token exchange; plan AUTH-D98, C5). Every claim it
// issues is read fresh from Postgres under the subject's tenant scope, never
// from Redis or from the subject token.
type IngestionExchangeService struct {
	userStore      *store.UserStore
	clearanceStore *store.ClearanceStore
	tokenStore     *store.TokenStore
	signingKey     jwk.Key
	issuer         string
	now            func() time.Time
}

func NewIngestionExchangeService(userStore *store.UserStore, clearanceStore *store.ClearanceStore, tokenStore *store.TokenStore, signingKey jwk.Key, issuer string) *IngestionExchangeService {
	return &IngestionExchangeService{
		userStore:      userStore,
		clearanceStore: clearanceStore,
		tokenStore:     tokenStore,
		signingKey:     signingKey,
		issuer:         issuer,
		now:            time.Now,
	}
}

// CheckSubjectType refuses every subject token that is not a user's own
// access token: an impersonation token (it carries the target's identity
// and would skip D105 break-glass), a service token, and an ingestion token
// (no re-exchange). An ingestion token also fails the verifier's audience
// check before it gets here; the check is repeated so this function alone
// states the rule.
func CheckSubjectType(c *auth.UserClaims) error {
	if c.ActorUserID != "" || c.ImpersonationSessionID != "" || c.TokenType != "" {
		return ErrExchangeSubjectType
	}
	for _, a := range c.Audience {
		if a == IngestionAudience {
			return ErrExchangeSubjectType
		}
	}
	return nil
}

// IngestionExpiry is the new token's exp: at most IngestionTokenMaxTTL after
// now, and never later than the subject token's own exp.
func IngestionExpiry(now time.Time, subjectExp int64) time.Time {
	exp := now.Add(IngestionTokenMaxTTL)
	if s := time.Unix(subjectExp, 0); s.Before(exp) {
		exp = s
	}
	return exp
}

// Exchange verifies the rest of C5 for an already signature-checked subject
// and mints the ingestion token. ctx must carry the subject's tenant scope
// (store.WithTenant with the subject's tenant_id claim); a user in another
// tenant is then invisible and refused.
func (s *IngestionExchangeService) Exchange(ctx context.Context, subject *auth.UserClaims) (*IngestionToken, error) {
	if err := CheckSubjectType(subject); err != nil {
		return nil, err
	}
	userID, err := uuid.Parse(subject.UserID)
	if err != nil {
		return nil, ErrExchangeSubjectType
	}
	tenantID, err := uuid.Parse(subject.TenantID)
	if err != nil {
		return nil, ErrExchangeSubjectType
	}
	// The system tenant holds platform operators, not tenant content, so
	// ingestion never sees it as a tenant (AUTH-D98 build review S4).
	if tenantID == uuid.Nil {
		return nil, ErrExchangeSubjectInactive
	}

	user, err := s.userStore.Get(ctx, userID)
	if err != nil {
		if errors.Is(err, store.ErrUserNotFound) {
			return nil, ErrExchangeSubjectInactive
		}
		return nil, err
	}
	if user.TenantID != tenantID || user.Status != "active" {
		return nil, ErrExchangeSubjectInactive
	}
	active, err := s.userStore.TenantIsActive(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	if !active {
		return nil, ErrExchangeSubjectInactive
	}

	// Migration 041's durable cutoff (logout, admin cutoff, refresh replay,
	// tenant suspension), read from Postgres. A read error fails closed.
	cutoff, has, err := s.tokenStore.AccessCutoffFor(ctx, userID)
	if err != nil {
		return nil, err
	}
	if has && !time.Unix(subject.IssuedAt, 0).After(cutoff) {
		return nil, ErrExchangeSubjectCutOff
	}

	blocked, err := s.clearanceStore.ReservedNameRoleCount(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	if blocked > 0 {
		return nil, ErrExchangeTenantBlocked
	}

	clearance, err := s.clearanceStore.Get(ctx, userID)
	if err != nil {
		return nil, err
	}
	roles, err := s.clearanceStore.IssuedD98Roles(ctx, userID)
	if err != nil {
		return nil, err
	}
	departments := []string{}
	if user.DepartmentID != nil {
		departments = append(departments, user.DepartmentID.String())
	}

	now := s.now()
	exp := IngestionExpiry(now, subject.Expiry)
	if !exp.After(now) {
		return nil, ErrExchangeSubjectExpired
	}

	tok, err := jwt.NewBuilder().
		Issuer(s.issuer).
		Subject(userID.String()).
		Audience([]string{IngestionAudience}).
		JwtID(uuid.New().String()).
		IssuedAt(now).
		Expiration(exp).
		Claim("tenant_id", tenantID.String()).
		Claim("actor_type", "user").
		Claim("clearance_level", clearance.ClearanceLevel).
		Claim("max_assignable_level", clearance.MaxAssignableLevel).
		Claim("department_ids", departments).
		Claim("roles", roles).
		Claim("revocation_epoch", clearance.RevocationEpoch).
		Build()
	if err != nil {
		return nil, fmt.Errorf("build ingestion jwt: %w", err)
	}
	signed, err := jwt.Sign(tok, jwt.WithKey(s.signingKey.Algorithm(), s.signingKey))
	if err != nil {
		return nil, fmt.Errorf("sign ingestion jwt: %w", err)
	}
	return &IngestionToken{AccessToken: string(signed), ExpiresIn: int(exp.Sub(now).Seconds())}, nil
}
