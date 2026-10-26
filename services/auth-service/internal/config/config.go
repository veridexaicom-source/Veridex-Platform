package config

import (
	"fmt"
	"net"
	"reflect"
	"strings"
	"time"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	Port            string        `envconfig:"PORT" default:"8080"`
	ShutdownTimeout time.Duration `envconfig:"SHUTDOWN_TIMEOUT" default:"15s"`
	ReadTimeout     time.Duration `envconfig:"READ_TIMEOUT" default:"10s"`
	WriteTimeout    time.Duration `envconfig:"WRITE_TIMEOUT" default:"10s"`

	DatabaseURL      string `envconfig:"DATABASE_URL" required:"true"`
	DatabaseMaxConns int    `envconfig:"DATABASE_MAX_CONNS" default:"25"`
	DatabaseMinConns int    `envconfig:"DATABASE_MIN_CONNS" default:"5"`

	RedisURL string `envconfig:"REDIS_URL" required:"true"`
	// RedisCAFile is the PEM CA for a rediss:// server signed by an internal
	// CA (Veridex uses cert-manager CAs). Empty = system roots.
	RedisCAFile string `envconfig:"REDIS_CA_FILE" default:""`

	JWKSRateLimit   int           `envconfig:"JWKS_RATE_LIMIT" default:"5"`
	Audience        string        `envconfig:"AUDIENCE" required:"true"`
	Issuer          string        `envconfig:"ISSUER" required:"true"`
	TokenTTL        time.Duration `envconfig:"TOKEN_TTL" default:"15m"`
	RefreshTokenTTL time.Duration `envconfig:"REFRESH_TOKEN_TTL" default:"720h"`

	// IngestionTokenExchangeEnabled serves POST /v1/token/exchange, which mints
	// 240-second ingestion-audience tokens carrying the D98 claims (plan
	// AUTH-D98, C5). A Git-only flag, off by default; turning it off is the
	// rollback, and the auth restore runbook turns it off before restored pods
	// start (docs/runbooks/auth-restore.md).
	IngestionTokenExchangeEnabled bool `envconfig:"INGESTION_TOKEN_EXCHANGE_ENABLED" default:"false"`

	RBACCacheTTL time.Duration `envconfig:"RBAC_CACHE_TTL" default:"5m"`

	AuditHMACKey string `envconfig:"AUDIT_HMAC_KEY" required:"true"`

	OTLEndpoint    string `envconfig:"OTEL_ENDPOINT" default:""`
	MetricsEnabled bool   `envconfig:"METRICS_ENABLED" default:"true"`

	IdempotencyTTL time.Duration `envconfig:"IDEMPOTENCY_TTL" default:"24h"`

	// JWTPrivateKeyPEM is a PEM-encoded RSA private key used to sign access tokens.
	// Must be provided via the auth-jwt-signing-key SealedSecret. The corresponding
	// public key is derived at startup and served at /.well-known/jwks.json.
	JWTPrivateKeyPEM string `envconfig:"JWT_PRIVATE_KEY_PEM" required:"true"`
	// JWTPreviousPublicKeyPEM is set only during a signing-key rotation: the
	// retired key's PUBLIC PEM, published alongside the current key so
	// already-issued tokens keep verifying until they expire. See
	// auth.BuildPublicKeySet for the procedure.
	JWTPreviousPublicKeyPEM string `envconfig:"JWT_PREVIOUS_PUBLIC_KEY_PEM" default:""`
	// JWTNextPublicKeyPEM pre-publishes the next signing key (rotation step 1).
	JWTNextPublicKeyPEM string `envconfig:"JWT_NEXT_PUBLIC_KEY_PEM" default:""`

	// Two-tier login lockout, shared across replicas via Redis, applied to
	// every submitted email (existing or not). LOGIN_MAX_ATTEMPTS: per
	// (email, client source), reset by a correct password.
	// LOGIN_ACCOUNT_MAX_ATTEMPTS: per email across all sources, never reset
	// early; must be at least LOGIN_MAX_ATTEMPTS.
	LoginMaxAttempts        int           `envconfig:"LOGIN_MAX_ATTEMPTS" default:"10"`
	LoginAccountMaxAttempts int           `envconfig:"LOGIN_ACCOUNT_MAX_ATTEMPTS" default:"100"`
	LoginAttemptWindow      time.Duration `envconfig:"LOGIN_ATTEMPT_WINDOW" default:"15m"`

	// Per-user second-factor code guesses (TOTP/recovery), across every login
	// and gate challenge. Not reset by a correct password, only by a correct
	// code. 10 per 15m puts a 6-digit TOTP well out of reach of guessing.
	MFAMaxAttempts   int           `envconfig:"MFA_MAX_ATTEMPTS" default:"10"`
	MFAAttemptWindow time.Duration `envconfig:"MFA_ATTEMPT_WINDOW" default:"15m"`

	// Password-reset emails per address, so one inbox cannot be flooded by
	// requests spread over many IPs.
	ResetMaxRequests   int           `envconfig:"RESET_MAX_REQUESTS" default:"3"`
	ResetRequestWindow time.Duration `envconfig:"RESET_REQUEST_WINDOW" default:"1h"`

	// Concurrent bcrypt verifications per pod, and how long a login waits
	// for a slot before being shed with 503. Keeps a login flood from
	// starving ForwardAuth, JWKS and the probes of CPU.
	LoginVerifyConcurrency int           `envconfig:"LOGIN_VERIFY_CONCURRENCY" default:"2"`
	LoginVerifyWait        time.Duration `envconfig:"LOGIN_VERIFY_WAIT" default:"2s"`

	// Password re-checks per user on MFA disable / recovery-code regeneration.
	ReauthMaxAttempts   int           `envconfig:"REAUTH_MAX_ATTEMPTS" default:"5"`
	ReauthAttemptWindow time.Duration `envconfig:"REAUTH_ATTEMPT_WINDOW" default:"15m"`

	// TrustedProxyCIDRs lists the networks whose X-Forwarded-For is believed
	// (comma-separated CIDRs, normally the pod network Traefik runs in).
	// Empty means no forwarding header is trusted and the TCP peer is the
	// client -- behind a proxy that collapses every caller into the proxy's
	// IP, so per-IP limits become one shared limit. Parsed into
	// TrustedProxies by Load.
	TrustedProxyCIDRs string       `envconfig:"TRUSTED_PROXY_CIDRS" default:""`
	TrustedProxies    []*net.IPNet `ignored:"true"`

	// SMTP delivers password-reset emails (T-04.1). Left optional (not
	// required:true) so existing deployments that predate this feature keep
	// starting; the password-reset endpoint fails at send-time, not at boot,
	// if left unconfigured. Fill via the auth-smtp SealedSecret in production.
	SMTPHost              string        `envconfig:"SMTP_HOST" default:""`
	SMTPPort              string        `envconfig:"SMTP_PORT" default:"587"`
	SMTPUsername          string        `envconfig:"SMTP_USERNAME" default:""`
	SMTPPassword          string        `envconfig:"SMTP_PASSWORD" default:""`
	SMTPUseTLS            bool          `envconfig:"SMTP_USE_TLS" default:"true"`
	SMTPFromAddress       string        `envconfig:"SMTP_FROM_ADDRESS" required:"true"`
	SMTPFromName          string        `envconfig:"SMTP_FROM_NAME" required:"true"`
	PasswordResetTokenTTL time.Duration `envconfig:"PASSWORD_RESET_TOKEN_TTL" default:"30m"`
	PasswordResetBaseURL  string        `envconfig:"PASSWORD_RESET_BASE_URL" required:"true"`

	// MFAEncryptionKeyHex is a 32-byte AES-256-GCM key (64 hex chars) used to
	// encrypt TOTP secrets at rest. Unlike password/reset-token hashes, the
	// TOTP secret must be recoverable to verify codes, so a one-way hash
	// cannot be used here. required:true is deliberate: booting without it
	// would mean any enrolled secret becomes unrecoverable garbage. Fill via
	// the auth-mfa SealedSecret before deploying this build.
	MFAEncryptionKeyHex     string `envconfig:"MFA_ENCRYPTION_KEY_HEX" required:"true"`
	MFAEncryptionKeyVersion int    `envconfig:"MFA_ENCRYPTION_KEY_VERSION" default:"1"`
	// MFAEncryptionKeyHexPrevious/Version are optional: set both together
	// during a key rotation so existing rows (stamped with the previous
	// version) keep decrypting while new enrollments use the new current
	// key. Once every row has naturally re-enrolled onto the new version,
	// remove these two and the previous key can be safely discarded.
	MFAEncryptionKeyHexPrevious     string        `envconfig:"MFA_ENCRYPTION_KEY_HEX_PREVIOUS" default:""`
	MFAEncryptionKeyVersionPrevious int           `envconfig:"MFA_ENCRYPTION_KEY_VERSION_PREVIOUS" default:"0"`
	MFAIssuer                       string        `envconfig:"MFA_ISSUER" required:"true"`
	MFALoginChallengeTTL            time.Duration `envconfig:"MFA_LOGIN_CHALLENGE_TTL" default:"5m"`

	// SSOSecretKeyHex is a 32-byte AES-256-GCM key (64 hex chars) that
	// encrypts tenant OIDC client secrets at rest (auth-sso-key Secret,
	// SOPS-managed). Optional: unset, OIDC providers can be neither created
	// nor used, and SAML is unaffected. The _PREVIOUS pair works like the
	// MFA key's: decrypt-only during a rotation.
	SSOSecretKeyHex             string `envconfig:"SSO_SECRET_KEY_HEX" default:""`
	SSOSecretKeyVersion         int    `envconfig:"SSO_SECRET_KEY_VERSION" default:"1"`
	SSOSecretKeyHexPrevious     string `envconfig:"SSO_SECRET_KEY_HEX_PREVIOUS" default:""`
	SSOSecretKeyVersionPrevious int    `envconfig:"SSO_SECRET_KEY_VERSION_PREVIOUS" default:"0"`

	// WebAuthn (T-04.3, optional per ratified Decision 5): a phishing-resistant
	// second factor layered on the same MFA login-challenge as TOTP.
	// RPID/RPOrigin must match the real deployment origin, so they are
	// required with no default: a default would silently bind passkeys to
	// some other domain.
	WebAuthnRPID          string        `envconfig:"WEBAUTHN_RPID" required:"true"`
	WebAuthnRPDisplayName string        `envconfig:"WEBAUTHN_RP_DISPLAY_NAME" required:"true"`
	WebAuthnRPOrigin      string        `envconfig:"WEBAUTHN_RP_ORIGIN" required:"true"`
	WebAuthnSessionTTL    time.Duration `envconfig:"WEBAUTHN_SESSION_TTL" default:"5m"`

	// InternalServiceAPIKey gates the narrow /internal/v1/* endpoints used by
	// other in-cluster services (currently: notification-service resolving a
	// user_id to an email address for its SMTP dispatcher, Wave E T-05.6).
	// Deliberately a separate, narrower credential from admin JWTs — a
	// leaked key only exposes email-lookup-by-id, not the full admin API.
	// required:true: without it, /internal/v1/* would either be unreachable
	// (safe but silently broken) or the middleware would have to fail open
	// (unsafe) — failing to boot is the correct choice for an auth control.
	InternalServiceAPIKey string `envconfig:"INTERNAL_SERVICE_API_KEY" required:"true"`

	// RAGOrchestratorURL/APIKey let the admin LLM-provider-management API
	// (/v1/admin/llm-providers) reach rag-orchestrator's
	// /internal/v1/llm-providers/* surface (data-plane namespace), which
	// holds the LiteLLM master key this service must never see directly.
	// APIKey is a distinct credential from InternalServiceAPIKey (that one
	// gates calls INTO this service; this one gates calls OUT to
	// rag-orchestrator) -- sealed as auth-rag-orchestrator-internal-key
	// (k3s/manifests/auth/auth-sealed-secrets.yaml).
	RAGOrchestratorURL    string `envconfig:"RAG_ORCHESTRATOR_URL" required:"true"`
	RAGOrchestratorAPIKey string `envconfig:"RAG_ORCHESTRATOR_API_KEY" required:"true"`

	// PublicBaseURL is this service's own externally-reachable origin, used
	// to build OIDC/SAML redirect and ACS callback URLs (D164, Phase 13a) --
	// it must match the real Traefik-exposed origin, not the in-cluster
	// ClusterIP DNS name, since the browser (not another pod) follows these.
	PublicBaseURL string        `envconfig:"PUBLIC_BASE_URL" required:"true"`
	SSOStateTTL   time.Duration `envconfig:"SSO_STATE_TTL" default:"10m"`

	// TenantSuspensionGracePeriod (D168, Phase 13a): time a suspended tenant
	// has before an admin may transition it to deprovisioned. Default 30
	// days matches the platform's other grace-period conventions (e.g.
	// retention holds).
	TenantSuspensionGracePeriod time.Duration `envconfig:"TENANT_SUSPENSION_GRACE_PERIOD" default:"720h"`

	// Temporal* (D169, Phase 13a; T1a plan D2): starts TenantProvisioning
	// and TenantOffboarding on the lifecycle worker. Optional -- TemporalHost
	// empty means the offboard endpoint returns 503 and provisioning waits
	// for the hourly reconcile, rather than failing this service's boot.
	// When set, the connection is TLS to the frontend (TemporalCAFile, no
	// plaintext mode) with a token auth-service mints for itself (audience
	// TemporalTokenAudience). Names per the worker scope, section 2.2.
	TemporalHost       string `envconfig:"TEMPORAL_HOST" default:""`
	TemporalNamespace  string `envconfig:"TEMPORAL_NAMESPACE" default:"veridex"`
	TemporalTaskQueue  string `envconfig:"TEMPORAL_TASK_QUEUE" default:"temporal-worker-lifecycle"`
	TemporalCAFile     string `envconfig:"TEMPORAL_CA_FILE" default:""`
	TemporalServerName string `envconfig:"TEMPORAL_SERVER_NAME" default:""`

	// ImpersonationSessionTTL (D170, Phase 13a): hard cap on a break-glass
	// impersonation session -- enforced at the JWT layer (exp claim), not
	// just an application-level check.
	ImpersonationSessionTTL time.Duration `envconfig:"IMPERSONATION_SESSION_TTL" default:"30m"`

	// D171/D178 (Phase 13a): quota window/default limits. Per-tenant
	// overrides live in tenant_quota_usage.limit_value (seeded from
	// QuotaDefaultAPICallLimit on first use each window); these config
	// values are the platform default, not a hard cluster-wide cap.
	QuotaWindowSize          time.Duration `envconfig:"QUOTA_WINDOW_SIZE" default:"1m"`
	QuotaDefaultAPICallLimit int64         `envconfig:"QUOTA_DEFAULT_API_CALL_LIMIT" default:"1000"`

	// WorkloadIdentity* and TemporalTokenAudience (Temporal client-auth plan
	// TA-2, D8): POST /v1/workload/temporal-token. Off unless
	// WORKLOAD_IDENTITY_JWKS_URL is set; when off the route is not
	// registered at all. When on, a workload presents its projected
	// ServiceAccount token (audience WORKLOAD_IDENTITY_AUDIENCE), verified
	// offline against the cluster JWKS (gate ledger O23). TokenFile/CAFile are auth-service's own projected token and the
	// cluster CA, used only to read the JWKS.
	WorkloadIdentityJWKSURL   string `envconfig:"WORKLOAD_IDENTITY_JWKS_URL" default:""`
	WorkloadIdentityIssuer    string `envconfig:"WORKLOAD_IDENTITY_ISSUER" default:"https://kubernetes.default.svc.cluster.local"`
	WorkloadIdentityAudience  string `envconfig:"WORKLOAD_IDENTITY_AUDIENCE" default:"veridex-auth"`
	WorkloadIdentityTokenFile string `envconfig:"WORKLOAD_IDENTITY_TOKEN_FILE" default:"/var/run/secrets/workload-identity/token"`
	WorkloadIdentityCAFile    string `envconfig:"WORKLOAD_IDENTITY_CA_FILE" default:"/var/run/secrets/workload-identity/ca.crt"`
	// TemporalTokenAudience must differ from AUDIENCE: that separation is
	// what stops a user token being replayed against Temporal and a Temporal
	// token being accepted here.
	TemporalTokenAudience string `envconfig:"TEMPORAL_TOKEN_AUDIENCE" default:"temporal-frontend"`
}

// WorkloadIdentityEnabled reports whether the Temporal token endpoint is on.
func (c *Config) WorkloadIdentityEnabled() bool {
	return strings.TrimSpace(c.WorkloadIdentityJWKSURL) != ""
}

func Load() (*Config, error) {
	var cfg Config
	err := envconfig.Process("", &cfg)
	if err != nil {
		return nil, err
	}
	// envconfig's required:"true" only checks that the variable exists, so
	// AUDIT_HMAC_KEY="" would boot with an empty audit-chain key and
	// ISSUER="" with an empty issuer. Treat blank as missing.
	v := reflect.ValueOf(cfg)
	for i := 0; i < v.NumField(); i++ {
		f := v.Type().Field(i)
		if f.Tag.Get("required") == "true" && f.Type.Kind() == reflect.String &&
			strings.TrimSpace(v.Field(i).String()) == "" {
			return nil, fmt.Errorf("required key %s is set but blank", f.Tag.Get("envconfig"))
		}
	}
	// A tenant's lockout cutoffs outlive TOKEN_TTL when the store is told it
	// (WithAccessTokenTTL); a store that is not assumes 24 h
	// (store.defaultCutoffTTL), so a longer-lived token would outlive them.
	if cfg.TokenTTL <= 0 || cfg.TokenTTL > 24*time.Hour {
		return nil, fmt.Errorf("TOKEN_TTL must be positive and at most 24h, got %s", cfg.TokenTTL)
	}
	// Zero or negative values would lock every account on its first attempt.
	if cfg.LoginMaxAttempts < 1 {
		return nil, fmt.Errorf("LOGIN_MAX_ATTEMPTS must be at least 1, got %d", cfg.LoginMaxAttempts)
	}
	if cfg.LoginAccountMaxAttempts < cfg.LoginMaxAttempts {
		return nil, fmt.Errorf("LOGIN_ACCOUNT_MAX_ATTEMPTS (%d) must be at least LOGIN_MAX_ATTEMPTS (%d)", cfg.LoginAccountMaxAttempts, cfg.LoginMaxAttempts)
	}
	if cfg.LoginAttemptWindow < time.Second {
		return nil, fmt.Errorf("LOGIN_ATTEMPT_WINDOW must be at least 1s, got %s", cfg.LoginAttemptWindow)
	}
	if cfg.MFAMaxAttempts < 1 {
		return nil, fmt.Errorf("MFA_MAX_ATTEMPTS must be at least 1, got %d", cfg.MFAMaxAttempts)
	}
	if cfg.MFAAttemptWindow < time.Second {
		return nil, fmt.Errorf("MFA_ATTEMPT_WINDOW must be at least 1s, got %s", cfg.MFAAttemptWindow)
	}
	if cfg.ResetMaxRequests < 1 {
		return nil, fmt.Errorf("RESET_MAX_REQUESTS must be at least 1, got %d", cfg.ResetMaxRequests)
	}
	if cfg.ResetRequestWindow < time.Second {
		return nil, fmt.Errorf("RESET_REQUEST_WINDOW must be at least 1s, got %s", cfg.ResetRequestWindow)
	}
	if cfg.LoginVerifyConcurrency < 1 {
		return nil, fmt.Errorf("LOGIN_VERIFY_CONCURRENCY must be at least 1, got %d", cfg.LoginVerifyConcurrency)
	}
	if cfg.LoginVerifyWait <= 0 {
		return nil, fmt.Errorf("LOGIN_VERIFY_WAIT must be positive, got %s", cfg.LoginVerifyWait)
	}
	if cfg.ReauthMaxAttempts < 1 {
		return nil, fmt.Errorf("REAUTH_MAX_ATTEMPTS must be at least 1, got %d", cfg.ReauthMaxAttempts)
	}
	if cfg.ReauthAttemptWindow < time.Second {
		return nil, fmt.Errorf("REAUTH_ATTEMPT_WINDOW must be at least 1s, got %s", cfg.ReauthAttemptWindow)
	}
	// "ingestion" is the audience only the token exchange mints (plan
	// AUTH-D98). If any other audience were set to it, ValidateToken would
	// accept ingestion tokens on every route (AUTH-D98 build review S3).
	for name, aud := range map[string]string{
		"AUDIENCE":                   cfg.Audience,
		"TEMPORAL_TOKEN_AUDIENCE":    cfg.TemporalTokenAudience,
		"WORKLOAD_IDENTITY_AUDIENCE": cfg.WorkloadIdentityAudience,
	} {
		if strings.TrimSpace(aud) == ingestionAudience {
			return nil, fmt.Errorf("%s must not be %q: that audience is reserved for the ingestion token exchange", name, ingestionAudience)
		}
	}
	if cfg.WorkloadIdentityEnabled() {
		if !strings.HasPrefix(cfg.WorkloadIdentityJWKSURL, "https://") {
			return nil, fmt.Errorf("WORKLOAD_IDENTITY_JWKS_URL must be https")
		}
		aud := strings.TrimSpace(cfg.TemporalTokenAudience)
		if aud == "" || aud == strings.TrimSpace(cfg.Audience) || aud == strings.TrimSpace(cfg.WorkloadIdentityAudience) {
			return nil, fmt.Errorf("TEMPORAL_TOKEN_AUDIENCE must be set and differ from AUDIENCE and WORKLOAD_IDENTITY_AUDIENCE")
		}
		if wa := strings.TrimSpace(cfg.WorkloadIdentityAudience); wa == "" || wa == strings.TrimSpace(cfg.Audience) {
			return nil, fmt.Errorf("WORKLOAD_IDENTITY_AUDIENCE must be set and differ from AUDIENCE")
		}
	}
	if err := cfg.validateTemporalClient(); err != nil {
		return nil, err
	}
	cfg.TrustedProxies, err = ParseCIDRs(cfg.TrustedProxyCIDRs)
	if err != nil {
		return nil, fmt.Errorf("TRUSTED_PROXY_CIDRS: %w", err)
	}
	return &cfg, nil
}

// ingestionAudience mirrors service.IngestionAudience (config cannot import
// service).
const ingestionAudience = "ingestion"

// validateTemporalClient fails the boot on a half-configured Temporal
// client: with TEMPORAL_HOST set, every call needs TLS and a token the
// frontend accepts, so a missing CA or a token audience that a user token
// could also carry is a configuration error, not something to find on the
// first offboard request.
func (c *Config) validateTemporalClient() error {
	if strings.TrimSpace(c.TemporalHost) == "" {
		return nil
	}
	if strings.TrimSpace(c.TemporalCAFile) == "" {
		return fmt.Errorf("TEMPORAL_CA_FILE must be set when TEMPORAL_HOST is set (no plaintext mode)")
	}
	if strings.TrimSpace(c.TemporalNamespace) == "" || strings.TrimSpace(c.TemporalTaskQueue) == "" {
		return fmt.Errorf("TEMPORAL_NAMESPACE and TEMPORAL_TASK_QUEUE must be set when TEMPORAL_HOST is set")
	}
	aud := strings.TrimSpace(c.TemporalTokenAudience)
	if aud == "" || aud == strings.TrimSpace(c.Audience) || aud == strings.TrimSpace(c.WorkloadIdentityAudience) {
		return fmt.Errorf("TEMPORAL_TOKEN_AUDIENCE must be set and differ from AUDIENCE and WORKLOAD_IDENTITY_AUDIENCE")
	}
	return nil
}

// ParseCIDRs parses a comma-separated CIDR list. Any invalid entry is an
// error: silently dropping one would quietly change who is trusted.
func ParseCIDRs(s string) ([]*net.IPNet, error) {
	var out []*net.IPNet
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		_, n, err := net.ParseCIDR(part)
		if err != nil {
			return nil, fmt.Errorf("invalid CIDR %q: %w", part, err)
		}
		out = append(out, n)
	}
	return out, nil
}
