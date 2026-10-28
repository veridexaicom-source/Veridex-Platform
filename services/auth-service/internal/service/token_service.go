package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/lestrrat-go/jwx/v2/jwk"
	"github.com/lestrrat-go/jwx/v2/jwt"
	"github.com/redis/rueidis"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/auth"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/cache"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

type TokenService struct {
	tokenStore        *store.TokenStore
	userStore         *store.UserStore
	roleStore         *store.RoleStore
	mfaStore          *store.MFAStore
	mfaChallengeStore *cache.MFAChallengeStore
	webAuthnStore     *store.WebAuthnStore
	sessionStore      *store.SessionStore
	redisClient       rueidis.Client
	signingKey        jwk.Key
	publicJWKS        jwk.Set
	tokenTTL          time.Duration
	refreshTokenTTL   time.Duration
	audience          string
	issuer            string
	loginThrottle     *cache.AttemptLimiter // per (email, source)
	accountThrottle   *cache.AttemptLimiter // per email, all sources
	verifyGate        *auth.VerifyGate
	tenantResolver    *store.TenantResolver
}

func NewTokenService(
	tokenStore *store.TokenStore,
	userStore *store.UserStore,
	roleStore *store.RoleStore,
	mfaStore *store.MFAStore,
	mfaChallengeStore *cache.MFAChallengeStore,
	webAuthnStore *store.WebAuthnStore,
	sessionStore *store.SessionStore,
	redisClient rueidis.Client,
	signingKey jwk.Key,
	publicJWKS jwk.Set,
	tokenTTL time.Duration,
	refreshTokenTTL time.Duration,
	audience string,
	issuer string,
) *TokenService {
	return &TokenService{
		tokenStore:        tokenStore,
		userStore:         userStore,
		roleStore:         roleStore,
		mfaStore:          mfaStore,
		mfaChallengeStore: mfaChallengeStore,
		webAuthnStore:     webAuthnStore,
		sessionStore:      sessionStore,
		redisClient:       redisClient,
		signingKey:        signingKey,
		publicJWKS:        publicJWKS,
		tokenTTL:          tokenTTL,
		refreshTokenTTL:   refreshTokenTTL,
		audience:          audience,
		issuer:            issuer,
	}
}

func (s *TokenService) Refresh(ctx context.Context, refreshToken, deviceInfo, ipAddress string) (*model.TokenPair, error) {
	hash := sha256.Sum256([]byte(refreshToken))
	tokenHash := hex.EncodeToString(hash[:])

	ctx, err := s.refreshTokenScope(ctx, tokenHash)
	if err != nil {
		return nil, fmt.Errorf("resolve refresh token tenant: %w", err)
	}
	stored, err := s.tokenStore.GetRefreshToken(ctx, tokenHash)
	if err != nil {
		return nil, fmt.Errorf("invalid refresh token: %w", err)
	}

	if time.Now().After(stored.ExpiresAt) {
		return nil, fmt.Errorf("refresh token expired")
	}

	// A token that was rotated has usage_count > 0 and is also revoked, so the
	// replay check must come before the plain revoked check or it never runs.
	// A token revoked by logout has usage_count 0 and is only refused.
	if stored.UsageCount > 0 {
		return nil, s.revokeOnRefreshReuse(ctx, stored)
	}

	if stored.RevokedAt != nil {
		return nil, fmt.Errorf("refresh token revoked")
	}

	// Consume atomically: of two concurrent uses of one token, only one wins and
	// the other is a replay.
	won, err := s.tokenStore.ConsumeRefreshToken(ctx, stored.ID)
	if err != nil {
		return nil, fmt.Errorf("revoke old token: %w", err)
	}
	if !won {
		return nil, s.revokeOnRefreshReuse(ctx, stored)
	}

	// The old session row is tied to the just-revoked refresh token; remove it
	// so it doesn't linger in the user's session list after rotation.
	if s.sessionStore != nil {
		_ = s.sessionStore.DeleteByRefreshHash(ctx, tokenHash)
	}

	pair, err := s.GenerateTokenPair(ctx, stored.UserID, deviceInfo, ipAddress)
	if err != nil {
		return nil, err
	}

	// A replay that ran its revoke sweep before the line above inserted the
	// replacement would have missed it. Every replay marks the token before it
	// sweeps, so seeing a mark here means a sweep may have missed the new pair
	// and a mark made after this check is followed by a sweep that sees it.
	after, err := s.tokenStore.GetRefreshToken(ctx, tokenHash)
	if err != nil || after.UsageCount > 1 {
		return nil, s.revokeOnRefreshReuse(ctx, stored)
	}

	return pair, nil
}

// revokeOnRefreshReuse revokes every refresh token and session of the user and
// cuts off their outstanding access tokens, then returns the refusal.
func (s *TokenService) revokeOnRefreshReuse(ctx context.Context, stored *model.RefreshToken) error {
	userID := stored.UserID
	// Mark first, sweep second: see Refresh, which checks the mark after it
	// has issued its replacement.
	_ = s.tokenStore.MarkRefreshTokenReplayed(ctx, stored.ID)
	// Replay detected: cut off outstanding access tokens for this user so
	// ForwardAuth rejects them without waiting for TTL expiry. The refusal
	// stands either way; a failure to record the cutoff is logged loudly.
	if err := s.recordUserRevocation(ctx, userID); err != nil {
		slog.Error("refresh replay: access-token cutoff NOT recorded", "user_id", userID, "error", err)
	}
	_, _ = s.tokenStore.RevokeAllUserTokens(ctx, userID)
	_ = s.tokenStore.RevokeAllUserSessions(ctx, userID)
	return fmt.Errorf("refresh token reuse detected: all tokens revoked")
}

func (s *TokenService) Revoke(ctx context.Context, refreshToken string) error {
	hash := sha256.Sum256([]byte(refreshToken))
	tokenHash := hex.EncodeToString(hash[:])

	ctx, err := s.refreshTokenScope(ctx, tokenHash)
	if err != nil {
		return fmt.Errorf("resolve refresh token tenant: %w", err)
	}
	stored, err := s.tokenStore.GetRefreshToken(ctx, tokenHash)
	if err != nil {
		return fmt.Errorf("refresh token not found: %w", err)
	}

	// Cutoff first: recording it twice is harmless, but a refresh token
	// already revoked cannot be revoked again, so the other order would leave
	// a failed cutoff impossible to retry.
	if err := s.recordUserRevocation(ctx, stored.UserID); err != nil {
		return err
	}
	return s.tokenStore.RevokeRefreshToken(ctx, stored.ID)
}

func (s *TokenService) RevokeAllUserTokens(ctx context.Context, userID uuid.UUID) (int, error) {
	if err := s.recordUserRevocation(ctx, userID); err != nil {
		return 0, err
	}
	return s.tokenStore.RevokeAllUserTokens(ctx, userID)
}

// RevokeAllUserSessions exposes tokenStore's existing method (already called
// internally from Refresh's own reuse-detection path at line 95) to other
// callers in this package -- Phase 16.5's MembershipLifecycleService, so
// membership termination can revoke the UserSession bookkeeping rows the
// same way replay detection already does, without reaching into tokenStore
// directly and bypassing this service's own layering.
func (s *TokenService) RevokeAllUserSessions(ctx context.Context, userID uuid.UUID) error {
	return s.tokenStore.RevokeAllUserSessions(ctx, userID)
}

// recordUserRevocation cuts off every access token userID was issued at or
// before now. forward_auth.go's revocationChecker compares a presented
// token's own iat against this value, so a fresh login or refresh after it
// mints a later token and is unaffected.
//
// The database row is the durable record (unit 52 D16/D17, gate ledger
// O36) and is written first: if it fails, the revocation did not happen and
// the caller gets the error. The Redis copy follows. If that fails, the
// revocation still stands, because the marker is removed so ForwardAuth
// denies everything until RevocationSync has copied the database back; and
// if the marker cannot be removed either (Redis unreachable), ForwardAuth
// cannot read Redis and denies anyway, and the next sync tick repairs the
// copy (D15).
func (s *TokenService) recordUserRevocation(ctx context.Context, userID uuid.UUID) error {
	cutoff := time.Now().Truncate(time.Second)
	if err := s.tokenStore.RecordAccessCutoff(ctx, userID, cutoff, cutoff.Add(s.tokenTTL)); err != nil {
		return err
	}
	if s.redisClient == nil {
		return nil
	}
	rc := cache.NewRevocationCache(s.redisClient)
	if err := rc.WriteUserCutoff(ctx, userID, cutoff, s.tokenTTL); err != nil {
		revocationCacheWriteFailures.WithLabelValues("user").Inc()
		slog.Warn("revocation reached the database but not Redis; forcing a rebuild", "user_id", userID, "error", err)
		if derr := rc.InvalidateMarker(ctx); derr != nil {
			slog.Warn("could not remove the revocation marker", "error", derr)
		}
	}
	return nil
}

// ErrInvalidCredentials is the only failure a caller may see for a wrong
// email or password; it never says which one was wrong.
var ErrInvalidCredentials = errors.New("invalid credentials")

// LoginThrottledError means the account has used up its attempts for the
// current window. It is returned for any submitted email, existing or not.
type LoginThrottledError struct{ RetryAfter time.Duration }

func (e *LoginThrottledError) Error() string { return "too many login attempts" }

// ErrLoginBusy means the pod is at its password-verification limit; the
// request was shed without touching the account or its attempt counter.
var ErrLoginBusy = errors.New("login temporarily unavailable")

// WithVerifyGate bounds concurrent bcrypt work on Login.
func (s *TokenService) WithVerifyGate(g *auth.VerifyGate) *TokenService {
	s.verifyGate = g
	return s
}

// WithTenantResolver scopes the pre-tenant paths -- Login, Refresh, Revoke --
// to the tenant their email or refresh token belongs to, resolved through
// the SECURITY DEFINER resolvers (RLS design phase 2c-3b). Without it they run
// unscoped, as before.
func (s *TokenService) WithTenantResolver(r *store.TenantResolver) *TokenService {
	s.tenantResolver = r
	return s
}

// refreshTokenScope marks ctx with the tenant a refresh token belongs to. An
// unknown token leaves ctx unscoped, so the store lookup that follows reports
// it exactly as before.
func (s *TokenService) refreshTokenScope(ctx context.Context, tokenHash string) (context.Context, error) {
	if s.tenantResolver == nil {
		return ctx, nil
	}
	tenantID, err := s.tenantResolver.RefreshTokenTenant(ctx, tokenHash)
	switch {
	case err == nil:
		return store.WithTenant(ctx, tenantID), nil
	case errors.Is(err, store.ErrTenantNotResolved):
		return ctx, nil
	default:
		return nil, err
	}
}

// WithLoginThrottle enables the two-tier lockout on Login: perSource
// limits attempts per (email, client source) and perAccount bounds attempts
// per email from all sources. A single-tier per-account lock let anyone
// lock any user out with a handful of guesses; now one source can only lock
// itself, and locking the real user takes a distributed attack large
// enough to hit the account cap. Either may be nil.
func (s *TokenService) WithLoginThrottle(perSource, perAccount *cache.AttemptLimiter) *TokenService {
	s.loginThrottle, s.accountThrottle = perSource, perAccount
	return s
}

// sourceSubject keys the per-source tier.
func sourceSubject(email, ipAddress string) string {
	return strings.ToLower(strings.TrimSpace(email)) + "|" + auth.ClientSubject(ipAddress)
}

// reserveLoginAttempt applies both tiers. A locked source is refused before
// the account tier is touched, so one source hammering away cannot spend
// the account-wide budget. Redis errors fail open (login must not depend on
// the cache); the edge per-IP limit still applies.
func (s *TokenService) reserveLoginAttempt(ctx context.Context, email, ipAddress string) error {
	for _, tier := range []struct {
		l       *cache.AttemptLimiter
		subject string
	}{
		{s.loginThrottle, sourceSubject(email, ipAddress)},
		{s.accountThrottle, email},
	} {
		if tier.l == nil {
			continue
		}
		allowed, retryAfter, err := tier.l.Attempt(ctx, tier.subject)
		switch {
		case err != nil:
			slog.Warn("login throttle unavailable, continuing without it", "error", err)
		case !allowed:
			return &LoginThrottledError{RetryAfter: retryAfter}
		}
	}
	return nil
}

func (s *TokenService) Login(ctx context.Context, email, password, deviceInfo, ipAddress string) (*model.LoginResult, error) {
	// Take a verification slot first, so a shed request neither spends the
	// account's attempts nor reveals anything about it.
	if s.verifyGate != nil {
		release, err := s.verifyGate.Acquire(ctx)
		if err != nil {
			return nil, ErrLoginBusy
		}
		defer release()
	}
	if err := s.reserveLoginAttempt(ctx, email, ipAddress); err != nil {
		return nil, err
	}

	// Scope to the email's tenant (RLS design phase 2c-3b). An unknown email
	// leaves ctx unscoped and the lookup below still runs, so the known and
	// unknown paths make the same queries and the same bcrypt call.
	if s.tenantResolver != nil {
		tenantID, rErr := s.tenantResolver.LoginTenant(ctx, email)
		switch {
		case rErr == nil:
			ctx = store.WithTenant(ctx, tenantID)
		case !errors.Is(rErr, store.ErrTenantNotResolved):
			return nil, fmt.Errorf("look up user: %w", rErr)
		}
	}
	user, err := s.userStore.GetByEmailGlobal(ctx, email)
	if err != nil && !errors.Is(err, store.ErrUserNotFound) {
		// A database failure is not "wrong password": report it as an
		// internal error instead of a 401 that hides the outage. It does
		// not depend on the account, so it is not an existence oracle.
		return nil, fmt.Errorf("look up user: %w", err)
	}
	found := err == nil
	hash := ""
	if found {
		hash = user.PasswordHash
	}
	// Runs a full bcrypt even when the user is missing, so timing does not
	// reveal whether the account exists.
	if !auth.VerifyPasswordConstantTime(hash, found, password) {
		return nil, ErrInvalidCredentials
	}

	// Only the per-source tier resets. Resetting the account tier would let
	// the real user's own login hand a distributed attacker a fresh budget.
	if s.loginThrottle != nil {
		if rErr := s.loginThrottle.Reset(ctx, sourceSubject(email, ipAddress)); rErr != nil {
			slog.Warn("login throttle reset failed", "error", rErr)
		}
	}

	if s.mfaStore != nil {
		mfa, mfaErr := s.mfaStore.Get(ctx, user.ID)
		if mfaErr == nil && mfa.TOTPEnabled {
			challengeID, chErr := s.mfaChallengeStore.Create(ctx, user.ID.String())
			if chErr != nil {
				return nil, fmt.Errorf("create MFA challenge: %w", chErr)
			}

			webAuthnAvailable := false
			if s.webAuthnStore != nil {
				if creds, waErr := s.webAuthnStore.ListByUser(ctx, user.ID); waErr == nil {
					webAuthnAvailable = len(creds) > 0
				}
			}

			return &model.LoginResult{MFARequired: true, ChallengeID: challengeID, WebAuthnAvailable: webAuthnAvailable}, nil
		}
	}

	pair, err := s.GenerateTokenPair(ctx, user.ID, deviceInfo, ipAddress)
	if err != nil {
		return nil, err
	}
	return &model.LoginResult{TokenPair: pair}, nil
}

// CompleteMFALogin resolves a login challenge to its bound user and issues
// tokens. The caller must have already verified the TOTP/recovery code and
// is responsible for deleting the challenge on success (single-use).
func (s *TokenService) CompleteMFALogin(ctx context.Context, userID uuid.UUID, deviceInfo, ipAddress string) (*model.TokenPair, error) {
	return s.GenerateTokenPair(ctx, userID, deviceInfo, ipAddress)
}

func (s *TokenService) GenerateTokenPair(ctx context.Context, userID uuid.UUID, deviceInfo, ipAddress string) (*model.TokenPair, error) {
	user, err := s.userStore.Get(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}
	// This is the one funnel every token-minting path shares (password login,
	// MFA/WebAuthn completion, SSO callback provisioning) -- Login's own
	// status='active' gate lives in GetByEmailGlobal, but SSOService's
	// findOrProvisionUser resolves users via UserStore.GetByEmail/Get, which
	// have no status filter at all, and called straight into this function.
	// An invited (never-activated) or suspended/inactive account authenticating
	// via SSO would otherwise get a fully-valid token pair without ever
	// completing activation, silently defeating the invited/active status
	// gate this service is built around.
	if user.Status != "active" {
		return nil, fmt.Errorf("account is not active")
	}
	// A suspended, deprovisioned or deleted tenant locks every one of its
	// users out, whichever path is minting (password, MFA, SSO, refresh).
	// Existing tokens are revoked when the tenant leaves active
	// (store.revokeTenantAccessTx).
	active, err := s.userStore.TenantIsActive(ctx, user.TenantID)
	if err != nil {
		return nil, err
	}
	if !active {
		return nil, fmt.Errorf("tenant is not active")
	}

	roles, err := s.roleStore.GetByUser(ctx, userID)
	if err != nil {
		roles = []model.Role{}
	}

	roleNames := make([]string, 0, len(roles))
	scopes := make([]string, 0, len(roles))
	for _, r := range roles {
		if !store.GrantsInTenant(r, user.TenantID) {
			continue
		}
		roleNames = append(roleNames, r.Name)
		switch {
		// The seeded platform-admin role is "superadmin" (004_seed_data), not
		// "admin" — the old case "admin" branch was unreachable, which left
		// AdminGuard's admin: prefix check unsatisfiable by any real token.
		case r.Name == "superadmin":
			scopes = append(scopes, model.ScopeAdminAll)
		case r.Name == "user":
			scopes = append(scopes, model.ScopeUserAll)
		case store.IsPlatformScopeName(r.Name):
			// No derived scope may look like an issued one: a role named
			// "admin" would otherwise yield "admin:read" (AUTH-ROLE-1, R1).
		default:
			scopes = append(scopes, r.Name+":read")
		}
	}

	groupIDs, err := s.roleStore.GetGroupIDsByUser(ctx, userID)
	if err != nil {
		groupIDs = []uuid.UUID{}
	}
	now := time.Now()
	exp := now.Add(s.tokenTTL)

	tok, err := jwt.NewBuilder().
		Subject(userID.String()).
		Issuer(s.issuer).
		Audience([]string{s.audience}).
		Expiration(exp).
		IssuedAt(now).
		JwtID(uuid.New().String()).
		Claim("tenant_id", user.TenantID.String()).
		Claim("email", user.Email).
		Claim("pii_clearance", user.PIIClearance).
		Claim("roles", roleNames).
		Claim("group_ids", groupIDs).
		Claim("scopes", scopes).
		Build()
	if err != nil {
		return nil, fmt.Errorf("build jwt: %w", err)
	}

	signed, err := jwt.Sign(tok, jwt.WithKey(s.signingKey.Algorithm(), s.signingKey))
	if err != nil {
		return nil, fmt.Errorf("sign jwt: %w", err)
	}

	refreshBytes := make([]byte, 32)
	if _, err := rand.Read(refreshBytes); err != nil {
		return nil, fmt.Errorf("generate refresh token: %w", err)
	}
	refreshToken := hex.EncodeToString(refreshBytes)

	refreshHash := sha256.Sum256([]byte(refreshToken))
	refreshTokenHash := hex.EncodeToString(refreshHash[:])

	if err := s.tokenStore.CreateRefreshToken(ctx, userID, refreshTokenHash, now.Add(s.refreshTokenTTL)); err != nil {
		return nil, fmt.Errorf("store refresh token: %w", err)
	}

	// Best-effort: the user_sessions row backs the self-service "my sessions"
	// list/revoke UI, not the actual auth boundary (refresh_tokens above is),
	// so a failure here shouldn't fail the login/refresh itself.
	if s.sessionStore != nil {
		_, _ = s.sessionStore.Create(ctx, userID, refreshTokenHash, deviceInfo, ipAddress, now.Add(s.refreshTokenTTL))
	}

	return &model.TokenPair{
		AccessToken:  string(signed),
		RefreshToken: refreshToken,
		ExpiresIn:    int(s.tokenTTL.Seconds()),
		TokenType:    "Bearer",
	}, nil
}

// GenerateImpersonationTokenPair mints a break-glass token (D170, Phase
// 13a): sub is the TARGET user (so authorization/tenant resolution downstream
// behaves exactly as if the target were acting), but the token additionally
// carries actor_user_id and impersonation_session_id so every audit entry
// written under it can be attributed to who is really acting, never just the
// target. No refresh token is issued -- unlike a normal login, this session
// has a hard, non-renewable expiry enforced at the JWT layer (exp claim),
// matching the brief's explicit requirement.
//
// Returns the minted token's JTI alongside the pair so the caller can persist
// it on the session row. Without that, EndSession has no way to learn the JTI
// for a session it did not itself mint, and early revocation silently no-ops
// for every non-admin target (Phase 13b Stage 5; see migration 027).
func (s *TokenService) GenerateImpersonationTokenPair(ctx context.Context, actorID, targetID, sessionID uuid.UUID, expiresAt time.Time) (*model.TokenPair, uuid.UUID, error) {
	target, err := s.userStore.Get(ctx, targetID)
	if err != nil {
		return nil, uuid.Nil, fmt.Errorf("get target user: %w", err)
	}
	// Same status gate as GenerateTokenPair, and for the same reason: this is
	// a second, independent token-minting path (impersonation) that would
	// otherwise mint a fully-valid token for an invited/suspended/inactive
	// target regardless of the actor's own authorization. Found during the
	// final diff review for Phase 13c invite activation.
	if target.Status != "active" {
		return nil, uuid.Nil, fmt.Errorf("target account is not active")
	}

	roles, err := s.roleStore.GetByUser(ctx, targetID)
	if err != nil {
		roles = []model.Role{}
	}
	roleNames := make([]string, 0, len(roles))
	scopes := make([]string, 0, len(roles))
	for _, r := range roles {
		// This read runs under platform scope, so it also sees a legacy
		// cross-tenant row; GrantsInTenant drops it (B1-S2).
		if !store.GrantsInTenant(r, target.TenantID) {
			continue
		}
		roleNames = append(roleNames, r.Name)
		switch {
		case r.Name == "superadmin":
			scopes = append(scopes, model.ScopeAdminAll)
		case r.Name == "user":
			scopes = append(scopes, model.ScopeUserAll)
		case store.IsPlatformScopeName(r.Name):
			// As in GenerateTokenPair (AUTH-ROLE-1, R1).
		default:
			scopes = append(scopes, r.Name+":read")
		}
	}

	groupIDs, err := s.roleStore.GetGroupIDsByUser(ctx, targetID)
	if err != nil {
		groupIDs = []uuid.UUID{}
	}
	now := time.Now()
	jti := uuid.New()
	tok, err := jwt.NewBuilder().
		Subject(targetID.String()).
		Issuer(s.issuer).
		Audience([]string{s.audience}).
		Expiration(expiresAt).
		IssuedAt(now).
		JwtID(jti.String()).
		Claim("tenant_id", target.TenantID.String()).
		Claim("email", target.Email).
		Claim("pii_clearance", target.PIIClearance).
		Claim("roles", roleNames).
		Claim("group_ids", groupIDs).
		Claim("scopes", scopes).
		Claim("actor_user_id", actorID.String()).
		Claim("impersonation_session_id", sessionID.String()).
		Build()
	if err != nil {
		return nil, uuid.Nil, fmt.Errorf("build impersonation jwt: %w", err)
	}

	signed, err := jwt.Sign(tok, jwt.WithKey(s.signingKey.Algorithm(), s.signingKey))
	if err != nil {
		return nil, uuid.Nil, fmt.Errorf("sign impersonation jwt: %w", err)
	}

	return &model.TokenPair{
		AccessToken: string(signed),
		ExpiresIn:   int(time.Until(expiresAt).Seconds()),
		TokenType:   "Bearer",
	}, jti, nil
}

// serviceTokenTTL is deliberately short: a service token is presented once,
// at the instant a worker calls another service (e.g. file-manager's
// presigned-URL endpoint) — it is NOT held for the duration of long-running
// work (the presigned URL that comes back has its own independent expiry).
// 5 minutes bounds the blast radius of a leaked token while keeping mint
// traffic low when a burst of activities shares the per-tenant cache on the
// worker side (docs/build/phases/phase-3c-service-auth-decision.md).
const serviceTokenTTL = 5 * time.Minute

// serviceAccountNamespace seeds deterministic (UUIDv5) service-account
// subject IDs: the same service name always yields the same sub claim, so
// audit trails and any future per-service authorization stay stable across
// restarts. Never mint a random sub for a service.
var serviceAccountNamespace = uuid.NewSHA1(uuid.NameSpaceDNS, []byte("service-accounts.auth.veridexeai.com"))

// ServiceAccountID returns the stable UUIDv5 subject for a named service.
func ServiceAccountID(serviceName string) uuid.UUID {
	return uuid.NewSHA1(serviceAccountNamespace, []byte(serviceName))
}

// allowedElevatedScopes restricts which named service may request which
// scope beyond the default "service:documents" every mint gets. Each entry
// here is a standing grant of elevated capability to one specific service
// and must be justified the same way the hitl-service entry was: a written
// decision record (D-4, 2026-08-11), not an inline judgment call. Do not add
// an entry without one — this map is the actual enforcement point for every
// service-token privilege on the platform beyond the shared default.
//
// "processing-authorization:halt" is the one exception carved into
// processing-authorization-service's otherwise absolute "tenant admin and
// nothing else" halt invariant (EG-PA-19), scoped to exactly the caller that
// needs it (hitl-service, D3B.1-08's sampled-defect response) and exactly
// the one action it needs (halt — never recover, never any other mutating
// mode endpoint; processing-authorization-service enforces that boundary on
// its own side, this map only controls who can even ask for the scope).
var allowedElevatedScopes = map[string]string{
	"hitl-service": model.ScopeProcessingAuthorizationHalt,
}

// MintServiceToken issues a short-lived, tenant-scoped JWT for an in-cluster
// service caller (Phase 3c, EG-31 service-to-service auth). The token is
// signed with the SAME key as end-user tokens and carries the same
// iss/aud/sub/tenant_id/jti shape, so downstream validators (file-manager's
// JWTAuth) accept it with ZERO changes — one signer, one JWKS, one trust
// chain, no parallel auth path.
//
// Deliberately NO tenant-existence lookup here: the caller (a trusted
// in-cluster service behind ServiceAPIKey) already holds the tenant UUID
// from its own workflow input, and a wrong tenant fails safely downstream —
// file-manager's Postgres RLS simply matches no rows. Checking it here would
// couple auth-service to tenant data for no security gain.
//
// No refresh token is issued and nothing is persisted: service tokens are
// mint-per-use (cached briefly caller-side), not sessions.
//
// scope is almost always "" — every existing caller (temporal-workers,
// rag-orchestrator, notification-service, etc.) gets exactly the same
// "service:documents" scope it always has, unchanged. A non-empty scope is
// only ever honored for a (serviceName, scope) pair present in
// allowedElevatedScopes; any other combination is refused outright rather
// than silently downgraded to the default, so a typo'd or unauthorized scope
// request fails loudly instead of minting a token the caller didn't ask for
// and might trust.
func (s *TokenService) MintServiceToken(tenantID uuid.UUID, serviceName, purpose, scope string) (accessToken string, expiresIn int, jti string, err error) {
	grantedScope := "service:documents"
	if scope != "" {
		allowed, ok := allowedElevatedScopes[serviceName]
		if !ok || allowed != scope {
			return "", 0, "", fmt.Errorf("service %q is not permitted to request scope %q", serviceName, scope)
		}
		grantedScope = scope
	}

	now := time.Now()
	jti = uuid.New().String()

	builder := jwt.NewBuilder().
		Subject(ServiceAccountID(serviceName).String()).
		Issuer(s.issuer).
		Audience([]string{s.audience}).
		Expiration(now.Add(serviceTokenTTL)).
		IssuedAt(now).
		JwtID(jti).
		Claim("tenant_id", tenantID.String()).
		// token_type distinguishes machine principals from end users for
		// auditing/metrics/future policy WITHOUT any downstream validator
		// having to care about it today.
		Claim("token_type", "internal_service").
		Claim("service", serviceName).
		Claim("scopes", []string{grantedScope})
	if purpose != "" {
		builder = builder.Claim("purpose", purpose)
	}

	tok, err := builder.Build()
	if err != nil {
		return "", 0, "", fmt.Errorf("build service jwt: %w", err)
	}

	signed, err := jwt.Sign(tok, jwt.WithKey(s.signingKey.Algorithm(), s.signingKey))
	if err != nil {
		return "", 0, "", fmt.Errorf("sign service jwt: %w", err)
	}

	return string(signed), int(serviceTokenTTL.Seconds()), jti, nil
}

func (s *TokenService) JWKSHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/jwk-set+json")

	if s.publicJWKS == nil {
		http.Error(w, `{"keys":[]}`, http.StatusOK)
		return
	}

	json.NewEncoder(w).Encode(s.publicJWKS)
}
