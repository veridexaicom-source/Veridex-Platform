package service

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"

	"github.com/go-webauthn/webauthn/protocol"
	gowebauthn "github.com/go-webauthn/webauthn/webauthn"
	"github.com/google/uuid"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/cache"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

// credentialIDString encodes a raw WebAuthn credential ID for storage/lookup
// as our unique credential_id column value.
func credentialIDString(id []byte) string {
	return base64.RawURLEncoding.EncodeToString(id)
}

// ErrWebAuthnCounterNotAdvanced means a login assertion carried a signature
// counter that did not go up past the stored one. That is how a cloned
// authenticator shows up, so the login is refused (unit 51 finding 9).
var ErrWebAuthnCounterNotAdvanced = errors.New("webauthn signature counter did not advance: possible cloned authenticator")

type WebAuthnService struct {
	webAuthn     *gowebauthn.WebAuthn
	credStore    *store.WebAuthnStore
	userStore    *store.UserStore
	sessionStore *cache.WebAuthnSessionStore
	auditSvc     *AuditService
}

func NewWebAuthnService(webAuthn *gowebauthn.WebAuthn, credStore *store.WebAuthnStore, userStore *store.UserStore, sessionStore *cache.WebAuthnSessionStore, auditSvc *AuditService) *WebAuthnService {
	return &WebAuthnService{
		webAuthn:     webAuthn,
		credStore:    credStore,
		userStore:    userStore,
		sessionStore: sessionStore,
		auditSvc:     auditSvc,
	}
}

func (s *WebAuthnService) loadUser(ctx context.Context, userID uuid.UUID) (*webauthnUser, error) {
	user, err := s.userStore.Get(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}
	creds, err := s.credStore.ListByUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list WebAuthn credentials: %w", err)
	}
	return &webauthnUser{user: user, credentials: creds}, nil
}

// BeginRegistration starts an enrollment ceremony: it excludes the user's
// existing credentials so a security key already registered can't be
// re-enrolled, and stores the ceremony's SessionData for FinishRegistration
// to validate against.
func (s *WebAuthnService) BeginRegistration(ctx context.Context, userID uuid.UUID) (*protocol.CredentialCreation, error) {
	wu, err := s.loadUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	creation, session, err := s.webAuthn.BeginRegistration(wu)
	if err != nil {
		return nil, fmt.Errorf("begin WebAuthn registration: %w", err)
	}

	if err := s.sessionStore.PutRegistration(ctx, userID.String(), session); err != nil {
		return nil, fmt.Errorf("store registration session: %w", err)
	}

	return creation, nil
}

// FinishRegistration validates the browser's response and, on success,
// persists the new credential under a caller-supplied nickname.
func (s *WebAuthnService) FinishRegistration(ctx context.Context, userID uuid.UUID, name string, r *http.Request) error {
	wu, err := s.loadUser(ctx, userID)
	if err != nil {
		return err
	}

	session, err := s.sessionStore.GetRegistration(ctx, userID.String())
	if err != nil {
		return fmt.Errorf("no registration in progress: %w", err)
	}

	credential, err := s.webAuthn.FinishRegistration(wu, *session, r)
	if err != nil {
		return fmt.Errorf("verify registration: %w", err)
	}
	s.sessionStore.DeleteRegistration(ctx, userID.String())

	rec := &model.WebAuthnCredentialRecord{
		UserID:       userID,
		CredentialID: credentialIDString(credential.ID),
		Name:         name,
		Credential:   *credential,
	}
	if err := s.credStore.Create(ctx, rec); err != nil {
		return fmt.Errorf("store credential: %w", err)
	}

	user, err := s.userStore.Get(ctx, userID)
	if err == nil {
		s.auditSvc.Log(ctx, model.AuditEntry{
			TenantID:     user.TenantID,
			UserID:       &userID,
			Action:       "mfa.webauthn.registered",
			ResourceType: "user",
			ResourceID:   userID.String(),
			Metadata:     map[string]interface{}{"name": name},
		})
	}
	return nil
}

func (s *WebAuthnService) ListCredentials(ctx context.Context, userID uuid.UUID) ([]model.WebAuthnCredentialRecord, error) {
	return s.credStore.ListByUser(ctx, userID)
}

func (s *WebAuthnService) DeleteCredential(ctx context.Context, userID, credentialRecordID uuid.UUID) error {
	deleted, err := s.credStore.DeleteOwned(ctx, credentialRecordID, userID)
	if err != nil {
		return fmt.Errorf("delete credential: %w", err)
	}
	if !deleted {
		return fmt.Errorf("credential not found")
	}
	return nil
}

// HasCredentials reports whether a user has any WebAuthn credential
// enrolled — used by the login flow to decide whether to offer WebAuthn as
// an MFA option alongside TOTP.
func (s *WebAuthnService) HasCredentials(ctx context.Context, userID uuid.UUID) (bool, error) {
	creds, err := s.credStore.ListByUser(ctx, userID)
	if err != nil {
		return false, err
	}
	return len(creds) > 0, nil
}

// BeginLogin starts an authentication ceremony for a user already resolved
// from an MFA login challenge (see MFAChallengeStore) — WebAuthn here is a
// second-factor check, not a passwordless/discoverable login.
func (s *WebAuthnService) BeginLogin(ctx context.Context, userID uuid.UUID, challengeID string) (*protocol.CredentialAssertion, error) {
	wu, err := s.loadUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	if len(wu.credentials) == 0 {
		return nil, fmt.Errorf("no WebAuthn credentials enrolled")
	}

	assertion, session, err := s.webAuthn.BeginLogin(wu)
	if err != nil {
		return nil, fmt.Errorf("begin WebAuthn login: %w", err)
	}

	if err := s.sessionStore.PutLogin(ctx, challengeID, session); err != nil {
		return nil, fmt.Errorf("store login session: %w", err)
	}
	return assertion, nil
}

// FinishLogin validates the browser's assertion and persists the updated
// signature counter — a stale/replayed counter is exactly how cloned
// authenticators are detected, so skipping the persisted update would
// silently disable that protection. A counter that does not advance past the
// stored one (and the stored one is not 0) is refused with
// ErrWebAuthnCounterNotAdvanced: the library keeps the higher stored value and
// raises CloneWarning, which is persisted and audited. An authenticator that
// has no counter (always 0, as most synced passkeys) is unaffected. Only the
// assertion that regresses is refused; a later assertion whose counter is
// higher is accepted.
func (s *WebAuthnService) FinishLogin(ctx context.Context, userID uuid.UUID, challengeID string, r *http.Request) error {
	wu, err := s.loadUser(ctx, userID)
	if err != nil {
		return err
	}

	session, err := s.sessionStore.GetLogin(ctx, challengeID)
	if err != nil {
		return fmt.Errorf("no WebAuthn login in progress: %w", err)
	}

	credential, err := s.webAuthn.FinishLogin(wu, *session, r)
	if err != nil {
		return fmt.Errorf("verify WebAuthn assertion: %w", err)
	}
	s.sessionStore.DeleteLogin(ctx, challengeID)

	for _, rec := range wu.credentials {
		if rec.CredentialID == credentialIDString(credential.ID) {
			stored := rec.Credential.Authenticator.SignCount
			rec.Credential = *credential
			if err := s.credStore.Touch(ctx, rec.ID, rec); err != nil {
				return fmt.Errorf("update credential after login: %w", err)
			}
			if stored != 0 && credential.Authenticator.SignCount <= stored {
				if user, err := s.userStore.Get(ctx, userID); err == nil {
					s.auditSvc.Log(ctx, model.AuditEntry{
						TenantID:     user.TenantID,
						UserID:       &userID,
						Action:       "mfa.webauthn.clone_suspected",
						ResourceType: "user",
						ResourceID:   userID.String(),
						Metadata:     map[string]interface{}{"name": rec.Name, "stored_counter": stored},
					})
				}
				return ErrWebAuthnCounterNotAdvanced
			}
			break
		}
	}
	return nil
}
