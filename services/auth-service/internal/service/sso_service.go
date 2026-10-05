package service

import (
	"context"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"net/url"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/crewjam/saml"
	"github.com/google/uuid"
	"golang.org/x/oauth2"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/auth"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/cache"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

// SSOService implements D164 (Phase 13a): OIDC/SAML federated-login provider
// configuration plus the actual authentication round-trip. Every successful
// federated login terminates in the platform's own GenerateTokenPair path —
// federated identity never mints its own token format.
type SSOService struct {
	ssoStore      *store.SSOStore
	userStore     *store.UserStore
	tokenService  *TokenService
	stateStore    *cache.SSOStateStore
	publicBaseURL string
	resolver      *store.TenantResolver
}

func NewSSOService(ssoStore *store.SSOStore, userStore *store.UserStore, tokenService *TokenService, stateStore *cache.SSOStateStore, publicBaseURL string) *SSOService {
	return &SSOService{
		ssoStore:      ssoStore,
		userStore:     userStore,
		tokenService:  tokenService,
		stateStore:    stateStore,
		publicBaseURL: publicBaseURL,
	}
}

func (s *SSOService) Create(ctx context.Context, req *model.CreateSSOProviderRequest, createdBy uuid.UUID) (*model.SSOProvider, error) {
	if req.TenantID == uuid.Nil {
		return nil, fmt.Errorf("tenant_id is required")
	}
	if req.ProviderType != "oidc" && req.ProviderType != "saml" {
		return nil, fmt.Errorf("provider_type must be oidc or saml")
	}
	if err := validateProviderConfig(req.ProviderType, req.Config); err != nil {
		return nil, err
	}
	return s.ssoStore.Create(ctx, req.TenantID, req, createdBy)
}

func (s *SSOService) List(ctx context.Context, tenantID uuid.UUID) ([]model.SSOProvider, error) {
	return s.ssoStore.List(ctx, tenantID)
}

func (s *SSOService) Update(ctx context.Context, tenantID, id uuid.UUID, req *model.UpdateSSOProviderRequest) (*model.SSOProvider, error) {
	if req.Config != nil {
		existing, err := s.ssoStore.Get(ctx, tenantID, id)
		if err != nil {
			return nil, err
		}
		if err := validateProviderConfig(existing.ProviderType, *req.Config); err != nil {
			return nil, err
		}
	}
	return s.ssoStore.Update(ctx, tenantID, id, req)
}

func (s *SSOService) Delete(ctx context.Context, tenantID, id uuid.UUID) error {
	return s.ssoStore.Delete(ctx, tenantID, id)
}

func validateProviderConfig(providerType string, raw json.RawMessage) error {
	switch providerType {
	case "oidc":
		var c model.OIDCConfig
		if err := json.Unmarshal(raw, &c); err != nil {
			return fmt.Errorf("invalid oidc config: %w", err)
		}
		if c.Issuer == "" || c.ClientID == "" || c.ClientSecretRef == "" {
			return fmt.Errorf("oidc config requires issuer, client_id, client_secret_ref")
		}
	case "saml":
		var c model.SAMLConfig
		if err := json.Unmarshal(raw, &c); err != nil {
			return fmt.Errorf("invalid saml config: %w", err)
		}
		if c.EntityID == "" || c.SSOURL == "" || c.X509Cert == "" {
			return fmt.Errorf("saml config requires entity_id, sso_url, x509_cert")
		}
		if _, err := decodeSAMLCert(c.X509Cert); err != nil {
			return fmt.Errorf("invalid saml x509_cert: %w", err)
		}
	}
	return nil
}

// WithTenantResolver scopes the public login and callback flows to the
// tenant that owns the provider in the URL, resolved through a SECURITY
// DEFINER resolver (RLS design phase 3a). Without it they run unscoped.
func (s *SSOService) WithTenantResolver(r *store.TenantResolver) *SSOService {
	s.resolver = r
	return s
}

// providerScope marks ctx with the tenant that owns providerID. An unknown
// provider leaves ctx unscoped, so the lookup that follows reports it as
// before.
func (s *SSOService) providerScope(ctx context.Context, providerID uuid.UUID) (context.Context, error) {
	if s.resolver == nil {
		return ctx, nil
	}
	tenantID, err := s.resolver.SSOProviderTenant(ctx, providerID)
	switch {
	case err == nil:
		return store.WithTenant(ctx, tenantID), nil
	case errors.Is(err, store.ErrTenantNotResolved):
		return ctx, nil
	default:
		return nil, err
	}
}

func (s *SSOService) callbackURL(providerID uuid.UUID) string {
	return fmt.Sprintf("%s/v1/auth/sso/%s/callback", s.publicBaseURL, providerID)
}

// InitiateLogin builds the provider-specific redirect URL and stashes the
// CSRF/replay state server-side (Redis, short TTL) rather than trusting
// anything client-supplied at callback time.
func (s *SSOService) InitiateLogin(ctx context.Context, providerID uuid.UUID) (string, error) {
	ctx, err := s.providerScope(ctx, providerID)
	if err != nil {
		return "", err
	}
	provider, err := s.ssoStore.GetByIDAnyTenant(ctx, providerID)
	if err != nil {
		return "", err
	}
	if !provider.Enabled {
		return "", fmt.Errorf("sso provider is disabled")
	}

	switch provider.ProviderType {
	case "oidc":
		return s.initiateOIDC(ctx, provider)
	case "saml":
		return s.initiateSAML(ctx, provider)
	default:
		return "", fmt.Errorf("unsupported provider_type %q", provider.ProviderType)
	}
}

func (s *SSOService) initiateOIDC(ctx context.Context, provider *model.SSOProvider) (string, error) {
	var cfg model.OIDCConfig
	if err := json.Unmarshal(provider.Config, &cfg); err != nil {
		return "", fmt.Errorf("decode oidc config: %w", err)
	}

	oidcProvider, err := oidc.NewProvider(ctx, cfg.Issuer)
	if err != nil {
		return "", fmt.Errorf("oidc discovery: %w", err)
	}

	oauth2Cfg := oauth2.Config{
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecretPlain,
		RedirectURL:  s.callbackURL(provider.ID),
		Endpoint:     oidcProvider.Endpoint(),
		Scopes:       []string{oidc.ScopeOpenID, "email", "profile"},
	}

	verifier := oauth2.GenerateVerifier()
	state, err := s.stateStore.Create(ctx, provider.ID.String(), verifier)
	if err != nil {
		return "", err
	}

	authURL := oauth2Cfg.AuthCodeURL(state, oauth2.S256ChallengeOption(verifier))
	return authURL, nil
}

func (s *SSOService) initiateSAML(ctx context.Context, provider *model.SSOProvider) (string, error) {
	sp, err := s.buildServiceProvider(provider)
	if err != nil {
		return "", err
	}

	authnReq, err := sp.MakeAuthenticationRequest(sp.GetSSOBindingLocation(saml.HTTPRedirectBinding), saml.HTTPRedirectBinding, saml.HTTPPostBinding)
	if err != nil {
		return "", fmt.Errorf("build saml authn request: %w", err)
	}

	// The AuthnRequest's own ID is stashed as the "PKCE verifier" field so
	// the callback can validate InResponseTo -- same state-store shape as
	// OIDC, repurposed rather than adding a second store for one field.
	state, err := s.stateStore.Create(ctx, provider.ID.String(), authnReq.ID)
	if err != nil {
		return "", err
	}

	redirectURL, err := authnReq.Redirect(state, sp)
	if err != nil {
		return "", fmt.Errorf("build saml redirect: %w", err)
	}
	return redirectURL.String(), nil
}

// HandleCallback completes either flow and issues the platform's own JWT
// pair via TokenService.GenerateTokenPair -- federated identity never
// produces its own token.
func (s *SSOService) HandleCallback(ctx context.Context, providerID uuid.UUID, r *http.Request) (*model.TokenPair, error) {
	ctx, err := s.providerScope(ctx, providerID)
	if err != nil {
		return nil, err
	}
	provider, err := s.ssoStore.GetByIDAnyTenant(ctx, providerID)
	if err != nil {
		return nil, err
	}
	if provider.ID != providerID {
		return nil, fmt.Errorf("provider mismatch")
	}

	switch provider.ProviderType {
	case "oidc":
		return s.handleOIDCCallback(ctx, provider, r)
	case "saml":
		return s.handleSAMLCallback(ctx, provider, r)
	default:
		return nil, fmt.Errorf("unsupported provider_type %q", provider.ProviderType)
	}
}

func (s *SSOService) handleOIDCCallback(ctx context.Context, provider *model.SSOProvider, r *http.Request) (*model.TokenPair, error) {
	code := r.URL.Query().Get("code")
	stateParam := r.URL.Query().Get("state")
	if code == "" || stateParam == "" {
		return nil, fmt.Errorf("missing code or state")
	}

	st, err := s.stateStore.Consume(ctx, stateParam)
	if err != nil {
		return nil, err
	}
	if st.ProviderID != provider.ID.String() {
		return nil, fmt.Errorf("state does not match provider")
	}

	var cfg model.OIDCConfig
	if err := json.Unmarshal(provider.Config, &cfg); err != nil {
		return nil, fmt.Errorf("decode oidc config: %w", err)
	}

	oidcProvider, err := oidc.NewProvider(ctx, cfg.Issuer)
	if err != nil {
		return nil, fmt.Errorf("oidc discovery: %w", err)
	}

	oauth2Cfg := oauth2.Config{
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecretPlain,
		RedirectURL:  s.callbackURL(provider.ID),
		Endpoint:     oidcProvider.Endpoint(),
	}

	tok, err := oauth2Cfg.Exchange(ctx, code, oauth2.VerifierOption(st.PKCEVerifier))
	if err != nil {
		return nil, fmt.Errorf("exchange code: %w", err)
	}

	rawIDToken, ok := tok.Extra("id_token").(string)
	if !ok {
		return nil, fmt.Errorf("no id_token in token response")
	}

	verifier := oidcProvider.Verifier(&oidc.Config{ClientID: cfg.ClientID})
	idToken, err := verifier.Verify(ctx, rawIDToken)
	if err != nil {
		return nil, fmt.Errorf("verify id_token: %w", err)
	}

	var claims struct {
		Email string `json:"email"`
		Name  string `json:"name"`
	}
	if err := idToken.Claims(&claims); err != nil {
		return nil, fmt.Errorf("decode id_token claims: %w", err)
	}
	if claims.Email == "" {
		return nil, fmt.Errorf("id_token has no email claim")
	}

	user, err := s.findOrProvisionUser(ctx, provider.TenantID, claims.Email, claims.Name)
	if err != nil {
		return nil, err
	}

	return s.tokenService.GenerateTokenPair(ctx, user.ID, "sso:oidc:"+provider.ID.String(), r.RemoteAddr)
}

func (s *SSOService) handleSAMLCallback(ctx context.Context, provider *model.SSOProvider, r *http.Request) (*model.TokenPair, error) {
	stateParam := r.FormValue("RelayState")
	if stateParam == "" {
		return nil, fmt.Errorf("missing RelayState")
	}
	st, err := s.stateStore.Consume(ctx, stateParam)
	if err != nil {
		return nil, err
	}
	if st.ProviderID != provider.ID.String() {
		return nil, fmt.Errorf("state does not match provider")
	}

	sp, err := s.buildServiceProvider(provider)
	if err != nil {
		return nil, err
	}

	assertion, err := sp.ParseResponse(r, []string{st.PKCEVerifier})
	if err != nil {
		return nil, fmt.Errorf("parse/validate saml response: %w", err)
	}
	if err := requireAudienceRestriction(assertion, sp.EntityID); err != nil {
		return nil, fmt.Errorf("parse/validate saml response: %w", err)
	}
	if assertion.Subject == nil || assertion.Subject.NameID == nil || assertion.Subject.NameID.Value == "" {
		return nil, fmt.Errorf("saml assertion has no NameID")
	}

	email := assertion.Subject.NameID.Value
	displayName := email
	for _, stmt := range assertion.AttributeStatements {
		for _, attr := range stmt.Attributes {
			if attr.FriendlyName == "displayName" && len(attr.Values) > 0 {
				displayName = attr.Values[0].Value
			}
		}
	}

	user, err := s.findOrProvisionUser(ctx, provider.TenantID, email, displayName)
	if err != nil {
		return nil, err
	}

	return s.tokenService.GenerateTokenPair(ctx, user.ID, "sso:saml:"+provider.ID.String(), r.RemoteAddr)
}

// findOrProvisionUser implements the JIT-provisioning half of federated
// login: a first-time federated user gets a real users row (no usable
// password -- a random hash that can never be presented at /v1/token/create)
// rather than requiring a separate pre-registration step.
func (s *SSOService) findOrProvisionUser(ctx context.Context, tenantID uuid.UUID, email, displayName string) (*model.User, error) {
	existing, err := s.userStore.GetByEmail(ctx, tenantID, email)
	if err == nil {
		return existing, nil
	}

	randomPassword := make([]byte, 32)
	if _, err := rand.Read(randomPassword); err != nil {
		return nil, fmt.Errorf("generate placeholder credential: %w", err)
	}
	hash, err := auth.HashPassword(hex.EncodeToString(randomPassword))
	if err != nil {
		return nil, fmt.Errorf("hash placeholder credential: %w", err)
	}

	if displayName == "" {
		displayName = email
	}

	return s.userStore.Create(ctx, &model.CreateUserRequest{
		TenantID:    tenantID,
		Email:       email,
		Password:    hash,
		DisplayName: displayName,
	})
}

func (s *SSOService) buildServiceProvider(provider *model.SSOProvider) (*saml.ServiceProvider, error) {
	var cfg model.SAMLConfig
	if err := json.Unmarshal(provider.Config, &cfg); err != nil {
		return nil, fmt.Errorf("decode saml config: %w", err)
	}

	cert, err := decodeSAMLCert(cfg.X509Cert)
	if err != nil {
		return nil, err
	}

	idpMetadata := &saml.EntityDescriptor{
		EntityID: cfg.EntityID,
		IDPSSODescriptors: []saml.IDPSSODescriptor{
			{
				SSODescriptor: saml.SSODescriptor{
					RoleDescriptor: saml.RoleDescriptor{
						KeyDescriptors: []saml.KeyDescriptor{
							{
								Use: "signing",
								KeyInfo: saml.KeyInfo{
									X509Data: saml.X509Data{
										X509Certificates: []saml.X509Certificate{
											{Data: pemToBase64(cert)},
										},
									},
								},
							},
						},
					},
				},
				SingleSignOnServices: []saml.Endpoint{
					{Binding: saml.HTTPRedirectBinding, Location: cfg.SSOURL},
				},
			},
		},
	}

	acsURL, err := url.Parse(s.callbackURL(provider.ID))
	if err != nil {
		return nil, fmt.Errorf("parse acs url: %w", err)
	}

	return &saml.ServiceProvider{
		EntityID:          s.publicBaseURL + "/v1/auth/sso/metadata",
		AcsURL:            *acsURL,
		IDPMetadata:       idpMetadata,
		AuthnNameIDFormat: saml.EmailAddressNameIDFormat,
	}, nil
}

// requireAudienceRestriction refuses an assertion that names no audience. The
// SAML library checks the audience only when a restriction is present (an empty
// list counts as valid), so an assertion with none would be accepted for any
// service provider; this service accepts only assertions addressed to it
// (unit 51 finding 10). The library has already checked that a present
// restriction contains this service provider's entity ID.
func requireAudienceRestriction(a *saml.Assertion, entityID string) error {
	if a.Conditions == nil || len(a.Conditions.AudienceRestrictions) == 0 {
		return &saml.InvalidResponseError{PrivateErr: fmt.Errorf("assertion Conditions has no AudienceRestriction naming %q", entityID)}
	}
	return nil
}

func decodeSAMLCert(pemStr string) (*x509.Certificate, error) {
	block, _ := pem.Decode([]byte(pemStr))
	if block == nil {
		return nil, fmt.Errorf("no PEM block found")
	}
	return x509.ParseCertificate(block.Bytes)
}

func pemToBase64(cert *x509.Certificate) string {
	return base64.StdEncoding.EncodeToString(cert.Raw)
}
