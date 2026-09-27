package store

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrTenantNotResolved means the secret maps to no tenant. Callers keep their
// existing not-found behaviour (including login's enumeration-safe path).
var ErrTenantNotResolved = errors.New("tenant not resolved")

// TenantResolver maps a pre-tenant secret -- a login email, or a reset,
// refresh or SCIM token -- to its tenant through migration 033's SECURITY
// DEFINER functions, the runtime role's only cross-tenant path
// (docs/architecture/auth-service-rls-design.md, phase 2c-2). It returns the
// tenant id and nothing else; callers then run the normal store method inside
// InTenant, which applies every validity check.
type TenantResolver struct {
	pool *pgxpool.Pool
}

func NewTenantResolver(pool *pgxpool.Pool) *TenantResolver {
	return &TenantResolver{pool: pool}
}

// resolve calls one resolver function; fn is always a constant from this file.
func (r *TenantResolver) resolve(ctx context.Context, fn, arg string) (uuid.UUID, error) {
	var tenantID *uuid.UUID
	if err := db(ctx, r.pool).QueryRow(ctx, "SELECT "+fn+"($1)", arg).Scan(&tenantID); err != nil {
		return uuid.Nil, fmt.Errorf("resolve tenant (%s): %w", fn, err)
	}
	if tenantID == nil {
		return uuid.Nil, ErrTenantNotResolved
	}
	return *tenantID, nil
}

// LoginTenant is UserStore.GetByEmailGlobal's rule: the earliest-created
// active account with this email. The email is trimmed the same way.
func (r *TenantResolver) LoginTenant(ctx context.Context, email string) (uuid.UUID, error) {
	return r.resolve(ctx, "auth_resolve_login_tenant", strings.TrimSpace(email))
}

// ActivationTenant is UserStore.GetActivatableByEmailGlobal's rule: as
// LoginTenant, but 'invited' accounts too.
func (r *TenantResolver) ActivationTenant(ctx context.Context, email string) (uuid.UUID, error) {
	return r.resolve(ctx, "auth_resolve_activation_tenant", strings.TrimSpace(email))
}

// ResetTokenTenant maps a password-reset token hash to its user's tenant.
func (r *TenantResolver) ResetTokenTenant(ctx context.Context, tokenHash string) (uuid.UUID, error) {
	return r.resolve(ctx, "auth_resolve_reset_token_tenant", tokenHash)
}

// RefreshTokenTenant maps a refresh token hash to its user's tenant.
func (r *TenantResolver) RefreshTokenTenant(ctx context.Context, tokenHash string) (uuid.UUID, error) {
	return r.resolve(ctx, "auth_resolve_refresh_token_tenant", tokenHash)
}

// SCIMTokenTenant maps a raw SCIM bearer token to its tenant, hashing it the
// way SCIMTokenStore.ResolveTenant does.
func (r *TenantResolver) SCIMTokenTenant(ctx context.Context, rawToken string) (uuid.UUID, error) {
	hash := sha256.Sum256([]byte(rawToken))
	return r.resolve(ctx, "auth_resolve_scim_token_tenant", hex.EncodeToString(hash[:]))
}

// SSOProviderTenant maps an SSO provider id -- the tenant selector on the
// public login/callback routes -- to its tenant (migration 034).
func (r *TenantResolver) SSOProviderTenant(ctx context.Context, providerID uuid.UUID) (uuid.UUID, error) {
	return r.resolve(ctx, "auth_resolve_sso_provider_tenant", providerID.String())
}

// UserTenant maps a user id to its tenant, for MFA login verification, where
// the Redis challenge yields a user id and nothing else (migration 034).
func (r *TenantResolver) UserTenant(ctx context.Context, userID uuid.UUID) (uuid.UUID, error) {
	return r.resolve(ctx, "auth_resolve_user_tenant", userID.String())
}
