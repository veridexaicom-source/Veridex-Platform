package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/auth"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/mailer"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

type PasswordResetService struct {
	resetStore     *store.PasswordResetStore
	userStore      *store.UserStore
	sessionStore   *store.SessionStore
	tokenSvc       *TokenService
	auditSvc       *AuditService
	sender         mailer.Sender
	tokenTTL       time.Duration
	baseURL        string
	verifyGate     *auth.VerifyGate
	tenantResolver *store.TenantResolver
}

func NewPasswordResetService(
	resetStore *store.PasswordResetStore,
	userStore *store.UserStore,
	sessionStore *store.SessionStore,
	tokenSvc *TokenService,
	auditSvc *AuditService,
	sender mailer.Sender,
	tokenTTL time.Duration,
	baseURL string,
) *PasswordResetService {
	return &PasswordResetService{
		resetStore:   resetStore,
		userStore:    userStore,
		sessionStore: sessionStore,
		tokenSvc:     tokenSvc,
		auditSvc:     auditSvc,
		sender:       sender,
		tokenTTL:     tokenTTL,
		baseURL:      baseURL,
	}
}

// ErrWeakPassword: the new password fails the password policy.
var ErrWeakPassword = errors.New("password does not meet requirements")

// ErrResetBusy means the pod is at its bcrypt limit; try again shortly.
var ErrResetBusy = errors.New("password reset temporarily unavailable")

// WithTenantResolver scopes RequestReset and CompleteReset to the tenant of
// the email or reset token (RLS design phase 2c-3b). Without it they run
// unscoped, as before.
func (s *PasswordResetService) WithTenantResolver(r *store.TenantResolver) *PasswordResetService {
	s.tenantResolver = r
	return s
}

// WithVerifyGate makes the new-password hash share login's bcrypt budget.
func (s *PasswordResetService) WithVerifyGate(g *auth.VerifyGate) *PasswordResetService {
	s.verifyGate = g
	return s
}

// RequestReset never reveals whether the email is registered: it always
// returns nil to the caller. If a matching active-or-invited user exists, a
// reset token is issued and emailed; otherwise this is a silent no-op. This
// is a deliberate user-enumeration defense, not a bug — do not add a "not
// found" error path here. Invited users must be able to reach this (the
// link doubles as their activation link); suspended/inactive accounts must
// not, which is why this uses GetActivatableByEmailGlobal rather than
// GetByEmailGlobal.
func (s *PasswordResetService) RequestReset(ctx context.Context, email, ipAddress string) error {
	// Scope to the email's tenant; an unknown email (or a resolver failure)
	// leaves ctx unscoped and falls through to the same silent no-op.
	if s.tenantResolver != nil {
		if tenantID, err := s.tenantResolver.ActivationTenant(ctx, email); err == nil {
			ctx = store.WithTenant(ctx, tenantID)
		} else if !errors.Is(err, store.ErrTenantNotResolved) {
			slog.Error("resolve tenant for password reset request", "error", err)
		}
	}
	user, err := s.userStore.GetActivatableByEmailGlobal(ctx, email)
	if err != nil {
		slog.Info("password reset requested for unknown or non-activatable email", "ip", ipAddress)
		return nil
	}

	token, err := auth.GenerateResetToken()
	if err != nil {
		return fmt.Errorf("generate reset token: %w", err)
	}
	tokenHash := auth.HashResetToken(token)

	if _, err := s.resetStore.Create(ctx, user.ID, tokenHash, ipAddress, s.tokenTTL); err != nil {
		return fmt.Errorf("store reset token: %w", err)
	}

	s.auditSvc.Log(ctx, model.AuditEntry{
		TenantID:     user.TenantID,
		UserID:       &user.ID,
		Action:       "password_reset.requested",
		ResourceType: "user",
		ResourceID:   user.ID.String(),
	})

	resetLink := fmt.Sprintf("%s?token=%s", s.baseURL, token)
	body := fmt.Sprintf(
		"A password reset was requested for your account.\n\n"+
			"Reset your password: %s\n\n"+
			"This link expires in %s. If you did not request this, you can ignore this email.",
		resetLink, s.tokenTTL.String(),
	)

	if err := s.sender.Send(user.Email, "Reset your password", body); err != nil {
		slog.Error("failed to send password reset/activation email", "user_id", user.ID, "error", err)
		return fmt.Errorf("send reset email: %w", err)
	}
	return nil
}

func (s *PasswordResetService) CompleteReset(ctx context.Context, token, newPassword string) error {
	if err := auth.ValidatePasswordStrength(newPassword); err != nil {
		return fmt.Errorf("%w: %v", ErrWeakPassword, err)
	}

	tokenHash := auth.HashResetToken(token)
	// Scope to the reset token's tenant; an unknown token leaves ctx unscoped,
	// and IsUsable below refuses it exactly as before.
	if s.tenantResolver != nil {
		tenantID, err := s.tenantResolver.ResetTokenTenant(ctx, tokenHash)
		switch {
		case err == nil:
			ctx = store.WithTenant(ctx, tenantID)
		case !errors.Is(err, store.ErrTenantNotResolved):
			return fmt.Errorf("resolve reset token tenant: %w", err)
		}
	}
	// Refuse a bogus token before bcrypt: hashing first let any caller burn
	// ~250ms of CPU per request with a made-up token.
	usable, err := s.resetStore.IsUsable(ctx, tokenHash)
	if err != nil {
		return err
	}
	if !usable {
		return store.ErrResetTokenInvalid
	}
	if s.verifyGate != nil {
		release, gerr := s.verifyGate.Acquire(ctx)
		if gerr != nil {
			return ErrResetBusy
		}
		defer release()
	}
	passwordHash, err := auth.HashPassword(newPassword)
	if err != nil {
		return fmt.Errorf("hash new password: %w", err)
	}

	// Token consumption, the password change, and the invited->active
	// transition (if any) commit or fail together — see
	// PasswordResetStore.CompleteActivation's doc comment for why this must
	// be one transaction rather than three sequential calls.
	userID, tenantID, activated, err := s.resetStore.CompleteActivation(ctx, tokenHash, passwordHash)
	if err != nil {
		return err
	}

	// A stolen refresh token or live session must not survive a password
	// reset — revoke everything so the only way back in is the new password.
	if _, err := s.tokenSvc.RevokeAllUserTokens(ctx, userID); err != nil {
		slog.Error("failed to revoke refresh tokens after password reset", "user_id", userID, "error", err)
	}
	if _, err := s.sessionStore.RevokeAllByUser(ctx, userID); err != nil {
		slog.Error("failed to revoke sessions after password reset", "user_id", userID, "error", err)
	}

	action := "password_reset.completed"
	if activated {
		action = "user.activated"
	}
	s.auditSvc.Log(ctx, model.AuditEntry{
		TenantID:     tenantID,
		UserID:       &userID,
		Action:       action,
		ResourceType: "user",
		ResourceID:   userID.String(),
	})

	return nil
}
