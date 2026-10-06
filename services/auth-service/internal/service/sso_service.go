package service

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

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

	// secretKeys holds the OIDC client-secret keys by version; new secrets
	// are sealed with secretKeyVersion. Empty means OIDC providers can be
	// neither created nor used.
	secretKeys       map[int][]byte
	secretKeyVersion int
}

// maxClientSecretLen caps an OIDC client secret. Real ones are well under
// 1 KiB; the cap keeps a stray paste of a key file out of the database.
const maxClientSecretLen = 4096

var errNoSecretKey = errors.New("oidc client-secret encryption key is not configured")

// WithClientSecretKeys sets the AES-256-GCM keys that seal OIDC client
// secrets. currentHex may be empty (OIDC then stays off). previousHex, when
// set, only decrypts: it lets rows sealed before a key rotation keep working
// until an admin re-sets their secret. Same rotation model as the MFA key.
func (s *SSOService) WithClientSecretKeys(currentHex string, currentVersion int, previousHex string, previousVersion int) (*SSOService, error) {
	if currentHex == "" {
		if previousHex != "" {
			return nil, fmt.Errorf("SSO_SECRET_KEY_HEX_PREVIOUS is set without SSO_SECRET_KEY_HEX")
		}
		return s, nil
	}
	if currentVersion < 1 {
		return nil, fmt.Errorf("SSO_SECRET_KEY_VERSION must be at least 1, got %d", currentVersion)
	}
	cur, err := auth.ParseSSOSecretKey(currentHex)
	if err != nil {
		return nil, fmt.Errorf("SSO_SECRET_KEY_HEX: %w", err)
	}
	keys := map[int][]byte{currentVersion: cur}
	if previousHex != "" {
		if previousVersion < 1 || previousVersion == currentVersion {
			return nil, fmt.Errorf("SSO_SECRET_KEY_VERSION_PREVIOUS must be at least 1 and differ from SSO_SECRET_KEY_VERSION, got %d", previousVersion)
		}
		prev, err := auth.ParseSSOSecretKey(previousHex)
		if err != nil {
			return nil, fmt.Errorf("SSO_SECRET_KEY_HEX_PREVIOUS: %w", err)
		}
		if string(prev) == string(cur) {
			return nil, fmt.Errorf("SSO_SECRET_KEY_HEX_PREVIOUS must differ from SSO_SECRET_KEY_HEX")
		}
		keys[previousVersion] = prev
	}
	s.secretKeys, s.secretKeyVersion = keys, currentVersion
	return s, nil
}

// clientSecretAAD binds a sealed secret to its row. Moving the ciphertext to
// another provider or tenant makes it fail to open.
func clientSecretAAD(tenantID, providerID uuid.UUID) []byte {
	return []byte("veridex.sso.oidc-client-secret.v1|" + tenantID.String() + "|" + providerID.String())
}

func (s *SSOService) sealClientSecret(tenantID, providerID uuid.UUID, secret string) (*store.SSOClientSecret, error) {
	if err := validateClientSecret(secret); err != nil {
		return nil, err
	}
	key, ok := s.secretKeys[s.secretKeyVersion]
	if !ok {
		return nil, errNoSecretKey
	}
	enc, err := auth.SealSSOSecret(key, secret, clientSecretAAD(tenantID, providerID))
	if err != nil {
		return nil, err
	}
	return &store.SSOClientSecret{Encrypted: enc, KeyVersion: s.secretKeyVersion}, nil
}

// clientSecret opens provider's stored secret. It fails closed: no secret,
// no key for its version, or a failed decrypt all stop the login.
func (s *SSOService) clientSecret(provider *model.SSOProvider) (string, error) {
	if provider.ClientSecretEncrypted == nil || provider.ClientSecretKeyVersion == nil {
		return "", fmt.Errorf("oidc provider has no client secret set")
	}
	key, ok := s.secretKeys[*provider.ClientSecretKeyVersion]
	if !ok {
		return "", fmt.Errorf("no oidc client-secret key for version %d", *provider.ClientSecretKeyVersion)
	}
	return auth.OpenSSOSecret(key, *provider.ClientSecretEncrypted, clientSecretAAD(provider.TenantID, provider.ID))
}

func validateClientSecret(secret string) error {
	if strings.TrimSpace(secret) == "" {
		return fmt.Errorf("client_secret is required for oidc")
	}
	if len(secret) > maxClientSecretLen {
		return fmt.Errorf("client_secret is longer than %d bytes", maxClientSecretLen)
	}
	return nil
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
	id := uuid.New()
	var secret *store.SSOClientSecret
	switch req.ProviderType {
	case "oidc":
		var err error
		if secret, err = s.sealClientSecret(req.TenantID, id, req.ClientSecret); err != nil {
			return nil, err
		}
	case "saml":
		if req.ClientSecret != "" {
			return nil, fmt.Errorf("client_secret applies to oidc providers only")
		}
	}
	return s.ssoStore.Create(ctx, id, req.TenantID, req, secret, createdBy)
}

func (s *SSOService) List(ctx context.Context, tenantID uuid.UUID) ([]model.SSOProvider, error) {
	return s.ssoStore.List(ctx, tenantID)
}

func (s *SSOService) Update(ctx context.Context, tenantID, id uuid.UUID, req *model.UpdateSSOProviderRequest) (*model.SSOProvider, error) {
	var secret *store.SSOClientSecret
	var expectConfig json.RawMessage
	if req.Config != nil || req.ClientSecret != nil {
		existing, err := s.ssoStore.Get(ctx, tenantID, id)
		if err != nil {
			return nil, err
		}
		if req.Config != nil {
			if err := validateProviderConfig(existing.ProviderType, *req.Config); err != nil {
				return nil, err
			}
		}
		if existing.ProviderType != "oidc" {
			if req.ClientSecret != nil {
				return nil, fmt.Errorf("client_secret applies to oidc providers only")
			}
		} else {
			if req.ClientSecret == nil && req.Config != nil && oidcEndpointChanged(existing.Config, *req.Config) {
				// The stored secret was issued by the old IdP; sending it to
				// a new issuer or client would hand it to a third party.
				return nil, fmt.Errorf("changing issuer or client_id requires a new client_secret")
			}
			if req.ClientSecret != nil {
				if secret, err = s.sealClientSecret(tenantID, id, *req.ClientSecret); err != nil {
					return nil, err
				}
			}
			// Both checks above were made against this config; the write
			// only lands if it is still the stored one.
			expectConfig = existing.Config
		}
	}
	return s.ssoStore.Update(ctx, tenantID, id, req, secret, expectConfig)
}

// emailVerified accepts only the JSON boolean true, or the string "true"
// that some IdPs send. Missing, false, null or anything else is unverified.
func emailVerified(raw json.RawMessage) bool {
	switch strings.TrimSpace(string(raw)) {
	case "true", `"true"`:
		return true
	}
	return false
}

// oidcEndpointChanged reports whether next names a different issuer or
// client_id than prev. An unreadable prev counts as changed.
func oidcEndpointChanged(prev, next json.RawMessage) bool {
	var a, b model.OIDCConfig
	if json.Unmarshal(prev, &a) != nil || json.Unmarshal(next, &b) != nil {
		return true
	}
	return a.Issuer != b.Issuer || a.ClientID != b.ClientID
}

func (s *SSOService) Delete(ctx context.Context, tenantID, id uuid.UUID) error {
	return s.ssoStore.Delete(ctx, tenantID, id)
}

func validateProviderConfig(providerType string, raw json.RawMessage) error {
	switch providerType {
	case "oidc":
		// Strict: an unknown key, such as a client_secret pasted into
		// config, is refused rather than stored as plaintext JSON.
		var c model.OIDCConfig
		dec := json.NewDecoder(strings.NewReader(string(raw)))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&c); err != nil {
			return fmt.Errorf("invalid oidc config: only issuer and client_id are allowed; send the secret as client_secret")
		}
		if dec.More() {
			return fmt.Errorf("invalid oidc config: trailing data")
		}
		if c.Issuer == "" || c.ClientID == "" {
			return fmt.Errorf("oidc config requires issuer and client_id")
		}
		// The client secret goes to the token endpoint this issuer
		// advertises; plain http would send it in clear.
		if u, err := url.Parse(c.Issuer); err != nil || u.Scheme != "https" || u.Host == "" {
			return fmt.Errorf("oidc issuer must be an https URL")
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
	// Checked before the redirect so a provider that cannot finish a login
	// fails here, not after the user has signed in at their IdP.
	clientSecret, err := s.clientSecret(provider)
	if err != nil {
		return "", err
	}

	oidcProvider, err := oidc.NewProvider(ctx, cfg.Issuer)
	if err != nil {
		return "", fmt.Errorf("oidc discovery: %w", err)
	}

	oauth2Cfg := oauth2.Config{
		ClientID:     cfg.ClientID,
		ClientSecret: clientSecret,
		RedirectURL:  s.callbackURL(provider.ID),
		Endpoint:     oidcProvider.Endpoint(),
		Scopes:       []string{oidc.ScopeOpenID, "email", "profile"},
	}

	verifier := oauth2.GenerateVerifier()
	state, nonce, err := s.stateStore.CreateOIDC(ctx, provider.ID.String(), verifier)
	if err != nil {
		return "", err
	}

	authURL := oauth2Cfg.AuthCodeURL(state, oauth2.S256ChallengeOption(verifier), oidc.Nonce(nonce))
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
	clientSecret, err := s.clientSecret(provider)
	if err != nil {
		return nil, err
	}

	oidcProvider, err := oidc.NewProvider(ctx, cfg.Issuer)
	if err != nil {
		return nil, fmt.Errorf("oidc discovery: %w", err)
	}

	oauth2Cfg := oauth2.Config{
		ClientID:     cfg.ClientID,
		ClientSecret: clientSecret,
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

	// go-oidc's verifier does not check the nonce. A state issued before
	// nonces existed carries none and is refused, never waved through.
	if st.Nonce == "" || subtle.ConstantTimeCompare([]byte(idToken.Nonce), []byte(st.Nonce)) != 1 {
		return nil, fmt.Errorf("id_token nonce does not match this login")
	}

	var claims struct {
		Email         string          `json:"email"`
		EmailVerified json.RawMessage `json:"email_verified"`
		Name          string          `json:"name"`
	}
	if err := idToken.Claims(&claims); err != nil {
		return nil, fmt.Errorf("decode id_token claims: %w", err)
	}
	if claims.Email == "" {
		return nil, fmt.Errorf("id_token has no email claim")
	}
	// The email selects (or creates) the account, so the IdP must vouch
	// that the user controls it. Without this, anyone able to set an
	// unverified email at the tenant's IdP signs in as that account.
	if !emailVerified(claims.EmailVerified) {
		return nil, fmt.Errorf("id_token email is not verified by the identity provider")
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
	// Checked before anything is created: a suspended tenant gets no new
	// accounts, not just no tokens (GenerateTokenPair refuses those too).
	active, err := s.userStore.TenantIsActive(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	if !active {
		return nil, fmt.Errorf("tenant is not active")
	}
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
