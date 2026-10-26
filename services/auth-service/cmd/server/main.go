package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"

	gowebauthn "github.com/go-webauthn/webauthn/webauthn"
	"github.com/google/uuid"
	"github.com/lestrrat-go/jwx/v2/jwa"
	"github.com/lestrrat-go/jwx/v2/jwk"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/temporalclient"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/auth"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/cache"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/config"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/handler"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/llmproviders"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/mailer"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/router"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/service"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/workloadidentity"
)

var (
	Version   = "dev"
	BuildTime = "unknown"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})))

	slog.Info("starting auth-service", "version", Version, "build_time", BuildTime)

	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	deps, auditSvc, err := initializeDependencies(ctx, cfg)
	if err != nil {
		slog.Error("failed to initialize dependencies", "error", err)
		os.Exit(1)
	}

	r := router.New(cfg, deps)

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      r,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		IdleTimeout:  60 * time.Second,
	}

	shutdownDone := make(chan struct{})
	go func() {
		defer close(shutdownDone)
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh

		slog.Info("shutting down...")
		shutCtx, shutCancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
		defer shutCancel()

		// Order matters: drain HTTP requests first, then background reset
		// work, and only then stop the background goroutines (JWKS refresh,
		// RBAC pub/sub, audit flush) so audit rows written while draining
		// still get flushed. The old order cancelled them first.
		if err := srv.Shutdown(shutCtx); err != nil {
			slog.Error("shutdown error", "error", err)
		}
		if err := deps.PasswordReset.Wait(shutCtx); err != nil {
			slog.Warn("password reset work did not finish before shutdown", "error", err)
		}
		// Final audit flush, after every request that could log has
		// finished and before the process exits.
		if err := auditSvc.Shutdown(shutCtx); err != nil {
			slog.Error("final audit flush did not complete before shutdown", "error", err)
		}
		cancel()
	}()

	slog.Info("listening", "addr", srv.Addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		slog.Error("server error", "error", err)
		os.Exit(1)
	}
	// ListenAndServe returns as soon as Shutdown starts; without this wait
	// main exited and killed every in-flight request mid-drain.
	<-shutdownDone

	slog.Info("server stopped")
}

// initializeDependencies also returns the audit service, whose Shutdown
// must run during graceful shutdown to persist its final buffered entries.
func initializeDependencies(ctx context.Context, cfg *config.Config) (*router.Dependencies, *service.AuditService, error) {
	// 1. PostgreSQL connection pool
	pool, err := store.NewPostgresPool(ctx, cfg.DatabaseURL, cfg.DatabaseMaxConns, cfg.DatabaseMinConns)
	if err != nil {
		return nil, nil, fmt.Errorf("postgres pool: %w", err)
	}

	// 2. Redis client (shared across all cache and revocation uses)
	redisClient, err := cache.NewRedisClient(ctx, cfg.RedisURL, cfg.RedisCAFile)
	if err != nil {
		return nil, nil, fmt.Errorf("redis client: %w", err)
	}

	// 3. Data stores — all backed by the shared connection pool
	userStore := store.NewUserStore(pool)
	auditStore := store.NewAuditStore(pool)
	sessionStore := store.NewSessionStore(pool)
	tokenStore := store.NewTokenStore(pool)
	apiKeyStore := store.NewAPIKeyStore(pool)
	llmProviderStore := store.NewLLMProviderStore(pool)
	ragOrchestratorClient := llmproviders.NewClient(cfg.RAGOrchestratorURL, cfg.RAGOrchestratorAPIKey)
	resetStore := store.NewPasswordResetStore(pool)
	mfaStore := store.NewMFAStore(pool)
	groupStore := store.NewGroupStore(pool)
	webAuthnStore := store.NewWebAuthnStore(pool)
	deptStore := store.NewDepartmentStore(pool)
	jobStore := store.NewJobStore(pool)
	permStore := store.NewPermissionStore(pool)
	roleStore := store.NewRoleStore(pool)
	tenantStore := store.NewTenantStore(pool).WithAccessTokenTTL(cfg.TokenTTL)
	tenantSettingsStore := store.NewTenantSettingsStore(pool)
	ssoStore := store.NewSSOStore(pool)
	scimTokenStore := store.NewSCIMTokenStore(pool)
	tenantStateStore := store.NewTenantStateStore(pool).WithAccessTokenTTL(cfg.TokenTTL)
	impersonationStore := store.NewImpersonationStore(pool)
	quotaStore := store.NewQuotaStore(pool)
	tenantResolver := store.NewTenantResolver(pool)

	// 4. RBAC cache — Redis-backed, subscribes to rbac:invalidate pub/sub channel
	rbacCache := cache.NewRBACCache(redisClient, cfg.RBACCacheTTL, permStore)
	rbacCache.StartInvalidationListener(ctx)

	// 4a. Revocation sync (unit 52 D12/D17, gate ledger O35/O36): a Redis
	// heartbeat every 15s, and the copy of the database revocation record
	// into Redis. Until its first copy sets the marker, ForwardAuth denies.
	podName, err := os.Hostname()
	if err != nil {
		return nil, nil, fmt.Errorf("pod name for the redis heartbeat: %w", err)
	}
	go service.NewRevocationSync(tokenStore, impersonationStore, redisClient, podName).Run(ctx)

	// 4b. MFA login-challenge cache — bridges password-verified login to a
	// completed TOTP/recovery-code check (T-04.2).
	mfaChallengeStore := cache.NewMFAChallengeStore(redisClient, cfg.MFALoginChallengeTTL)

	// 4d. SSO login-flow state cache (D164, Phase 13a): CSRF state + PKCE
	// verifier / SAML AuthnRequest ID bridging an initiated redirect to its
	// callback.
	ssoStateStore := cache.NewSSOStateStore(redisClient, cfg.SSOStateTTL)

	// 4c. WebAuthn ceremony session cache (T-04.3, optional second factor
	// layered on top of TOTP).
	webAuthnSessionStore := cache.NewWebAuthnSessionStore(redisClient, cfg.WebAuthnSessionTTL)

	webAuthnCfg, err := gowebauthn.New(&gowebauthn.Config{
		RPID:          cfg.WebAuthnRPID,
		RPDisplayName: cfg.WebAuthnRPDisplayName,
		RPOrigins:     []string{cfg.WebAuthnRPOrigin},
	})
	if err != nil {
		return nil, nil, fmt.Errorf("init webauthn config: %w", err)
	}

	// 5. JWT signing key — PEM RSA private key; public key served at /.well-known/jwks.json
	privKey, err := jwk.ParseKey([]byte(cfg.JWTPrivateKeyPEM), jwk.WithPEM(true))
	if err != nil {
		return nil, nil, fmt.Errorf("parse JWT private key: %w", err)
	}
	if err := privKey.Set(jwk.AlgorithmKey, jwa.RS256); err != nil {
		return nil, nil, fmt.Errorf("set signing key algorithm: %w", err)
	}
	if err := jwk.AssignKeyID(privKey); err != nil {
		return nil, nil, fmt.Errorf("assign key ID to signing key: %w", err)
	}

	// Current public key, plus the previous one during a key rotation.
	pubKeySet, err := auth.BuildPublicKeySet(privKey, cfg.JWTPreviousPublicKeyPEM, cfg.JWTNextPublicKeyPEM)
	if err != nil {
		return nil, nil, fmt.Errorf("build JWKS: %w", err)
	}

	// 6. JWKS manager — fetches public keys periodically for token validation
	// Own tokens are validated against the local key set, never a self-fetch
	// over HTTP (see auth.NewStaticJWKSManager).
	jwksManager := auth.NewStaticJWKSManager(pubKeySet)

	// 7. JWT service — validates incoming tokens against the JWKS key set
	jwtSvc := auth.NewJWTService(jwksManager, cfg.Audience, cfg.Issuer)

	// 8. Services
	auditSvc := service.NewAuditService(auditStore, cfg.AuditHMACKey)
	userSvc := service.NewUserService(userStore, roleStore, permStore)
	tenantSvc := service.NewTenantService(tenantStore, userStore, sessionStore, tokenStore, roleStore)
	bulkSvc := service.NewBulkService(userStore, jobStore)
	dsarSvc := service.NewDSARService(userStore, sessionStore, auditStore, apiKeyStore)
	rbacSvc := service.NewRBACService(rbacCache, permStore, roleStore)
	// One bcrypt budget per pod, shared by login and password re-checks.
	verifyGate := auth.NewVerifyGate(cfg.LoginVerifyConcurrency, cfg.LoginVerifyWait)
	tokenSvc := service.NewTokenService(tokenStore, userStore, roleStore, mfaStore, mfaChallengeStore, webAuthnStore, sessionStore, redisClient, privKey, pubKeySet,
		cfg.TokenTTL, cfg.RefreshTokenTTL, cfg.Audience, cfg.Issuer).
		WithLoginThrottle(
			cache.NewLoginThrottle(redisClient, cfg.LoginMaxAttempts, cfg.LoginAttemptWindow),
			cache.NewAccountLoginThrottle(redisClient, cfg.LoginAccountMaxAttempts, cfg.LoginAttemptWindow)).
		WithVerifyGate(verifyGate).
		WithTenantResolver(tenantResolver)
	mfaSvc := service.NewMFAService(mfaStore, userStore, auditSvc,
		cfg.MFAEncryptionKeyHex, cfg.MFAEncryptionKeyVersion,
		cfg.MFAEncryptionKeyHexPrevious, cfg.MFAEncryptionKeyVersionPrevious,
		cfg.MFAIssuer).
		WithReauth(cache.NewReauthLimiter(redisClient, cfg.ReauthMaxAttempts, cfg.ReauthAttemptWindow), verifyGate)
	webAuthnSvc := service.NewWebAuthnService(webAuthnCfg, webAuthnStore, userStore, webAuthnSessionStore, auditSvc)
	ssoSvc, err := service.NewSSOService(ssoStore, userStore, tokenSvc, ssoStateStore, cfg.PublicBaseURL).
		WithTenantResolver(tenantResolver).
		WithClientSecretKeys(cfg.SSOSecretKeyHex, cfg.SSOSecretKeyVersion, cfg.SSOSecretKeyHexPrevious, cfg.SSOSecretKeyVersionPrevious)
	if err != nil {
		return nil, nil, err
	}
	// Phase 16.5 D304: the single membership-termination funnel. Built once,
	// shared by every one of the four termination paths (SCIM below;
	// tenant-admin and platform-admin handlers further down) so "revoke this
	// user's credentials on termination" has exactly one implementation.
	lifecycleSvc := service.NewMembershipLifecycleService(userStore, tokenSvc, auditSvc)
	scimSvc := service.NewSCIMService(userStore, groupStore, lifecycleSvc)
	tenantStateSvc := service.NewTenantStateService(tenantStateStore, cfg.TenantSuspensionGracePeriod)
	tenantOffboardingSvc := service.NewTenantOffboardingService(userStore, dsarSvc)
	impersonationSvc := service.NewImpersonationService(impersonationStore, userStore, auditSvc, tokenSvc, redisClient, cfg.ImpersonationSessionTTL)

	// 8b. Password reset — SMTP sender config is optional at boot (see
	// config.go); RequestReset only fails at send-time if left unconfigured.
	smtpSender := mailer.NewSMTPSender(mailer.SMTPConfig{
		Host:        cfg.SMTPHost,
		Port:        cfg.SMTPPort,
		Username:    cfg.SMTPUsername,
		Password:    cfg.SMTPPassword,
		UseTLS:      cfg.SMTPUseTLS,
		FromAddress: cfg.SMTPFromAddress,
		FromName:    cfg.SMTPFromName,
	})
	passwordResetSvc := service.NewPasswordResetService(resetStore, userStore, sessionStore, tokenSvc, auditSvc,
		smtpSender, cfg.PasswordResetTokenTTL, cfg.PasswordResetBaseURL).
		WithVerifyGate(verifyGate).
		WithTenantResolver(tenantResolver)

	// 9. Revocation checker — Redis jti blocklist, fail-open on Redis errors
	revocationChecker := handler.NewRedisRevocationChecker(redisClient)

	// 10. Readiness flag — true once all deps are wired; used by /startupz probe
	var ready atomic.Bool
	ready.Store(true)

	// 11. Handlers
	healthHandler := handler.NewHealthHandler(
		func() error { return store.HealthCheck(ctx, pool) },
		func() error { return cache.HealthCheck(ctx, redisClient) },
		func() bool { return ready.Load() },
	)
	forwardAuthHandler := handler.NewForwardAuthHandler(jwtSvc, rbacCache, auditSvc, revocationChecker)
	tokenHandler := handler.NewTokenHandler(tokenSvc).WithIntrospection(jwtSvc, revocationChecker)
	clearanceStore := store.NewClearanceStore(pool)
	var ingestionExchangeHandler *handler.IngestionExchangeHandler
	if cfg.IngestionTokenExchangeEnabled {
		ingestionExchangeHandler = handler.NewIngestionExchangeHandler(jwtSvc,
			service.NewIngestionExchangeService(userStore, clearanceStore, tokenStore, privKey, cfg.Issuer))
	}
	userHandler := handler.NewUserHandler(userSvc, sessionStore, tokenStore)
	rbacHandler := handler.NewRBACHandler(rbacSvc, userStore)
	tenantEntitlementHandler := handler.NewTenantEntitlementHandler(quotaStore)
	adminUserHandler := handler.NewAdminUserHandler(userSvc, auditSvc, roleStore, lifecycleSvc)
	adminTenantHandler := handler.NewAdminTenantHandler(tenantSvc, auditSvc, cfg.TemporalTaskQueue)
	adminRoleHandler := handler.NewAdminRoleHandler(roleStore, permStore)
	adminPermHandler := handler.NewAdminPermissionHandler(permStore)
	adminDeptHandler := handler.NewAdminDepartmentHandler(deptStore)
	adminAPIKeyHandler := handler.NewAdminAPIKeyHandler(apiKeyStore)
	adminLLMProviderHandler := handler.NewAdminLLMProviderHandler(llmProviderStore, ragOrchestratorClient)
	adminBulkHandler := handler.NewAdminBulkHandler(bulkSvc)
	adminJobHandler := handler.NewAdminJobHandler(bulkSvc)
	adminSessionHandler := handler.NewAdminSessionHandler(sessionStore, tokenStore, tokenSvc)
	adminDSARHandler := handler.NewAdminDSARHandler(dsarSvc, auditSvc)
	adminAuditHandler := handler.NewAdminAuditHandler(auditSvc, auditStore)
	adminGroupHandler := handler.NewAdminGroupHandler(groupStore, userSvc)
	passwordResetHandler := handler.NewPasswordResetHandler(passwordResetSvc).
		WithPerEmailLimit(cache.NewResetRequestLimiter(redisClient, cfg.ResetMaxRequests, cfg.ResetRequestWindow))
	userAPIKeyHandler := handler.NewUserAPIKeyHandler(apiKeyStore, auditSvc)
	mfaHandler := handler.NewMFAHandler(mfaSvc)
	// One per-user second-factor budget shared by login MFA and gate signing.
	mfaAttemptLimiter := cache.NewMFAAttemptLimiter(redisClient, cfg.MFAMaxAttempts, cfg.MFAAttemptWindow)
	mfaVerifyHandler := handler.NewMFAVerifyHandler(mfaSvc, webAuthnSvc, tokenSvc, mfaChallengeStore, userStore, auditSvc).
		WithAttemptLimiter(mfaAttemptLimiter).
		WithTenantResolver(tenantResolver)
	webAuthnHandler := handler.NewWebAuthnHandler(webAuthnSvc, mfaSvc)
	internalServiceHandler := handler.NewInternalServiceHandler(userSvc, roleStore, deptStore, groupStore, tenantSvc)
	internalGateHandler := handler.NewInternalGateHandler(mfaSvc, webAuthnSvc, mfaChallengeStore, auditSvc).
		WithAttemptLimiter(mfaAttemptLimiter)
	serviceTokenHandler := handler.NewServiceTokenHandler(tokenSvc)
	// Temporal client-auth plan TA-2 (D8): off unless the JWKS URL is set.
	// When set, a verifier that cannot be built (missing CA, bad URL) stops
	// the boot rather than silently leaving the endpoint unserved.
	var workloadTemporalTokenHandler *handler.WorkloadTemporalTokenHandler
	// The same verifier guards the tenant lifecycle routes (T1a plan D3).
	// An interface, assigned only when built: a nil *Verifier inside a
	// non-nil interface would panic on the first request instead of 503.
	var workloadVerifier middleware.WorkloadVerifier
	if cfg.WorkloadIdentityEnabled() {
		verifier, err := workloadidentity.New(workloadidentity.Config{
			Issuer:    cfg.WorkloadIdentityIssuer,
			Audience:  cfg.WorkloadIdentityAudience,
			JWKSURL:   cfg.WorkloadIdentityJWKSURL,
			TokenFile: cfg.WorkloadIdentityTokenFile,
			CAFile:    cfg.WorkloadIdentityCAFile,
		})
		if err != nil {
			return nil, nil, fmt.Errorf("workload identity: %w", err)
		}
		workloadVerifier = verifier
		workloadTemporalTokenHandler = handler.NewWorkloadTemporalTokenHandler(verifier, tokenSvc, cfg.TemporalTokenAudience)
		slog.Info("workload temporal-token endpoint enabled", "issuer", cfg.WorkloadIdentityIssuer, "audience", cfg.WorkloadIdentityAudience, "temporal_audience", cfg.TemporalTokenAudience)
	}
	tenantAdminHandler := handler.NewTenantAdminHandler(userSvc, roleStore, groupStore, permStore, auditStore, tenantSettingsStore, auditSvc, lifecycleSvc)
	internalTenantOffboardingHandler := handler.NewInternalTenantOffboardingHandler(tenantStateSvc, tenantOffboardingSvc)
	adminImpersonationHandler := handler.NewAdminImpersonationHandler(impersonationSvc)
	adminSSOHandler := handler.NewAdminSSOHandler(ssoSvc)
	ssoAuthHandler := handler.NewSSOAuthHandler(ssoSvc)
	scimHandler := handler.NewSCIMHandler(scimSvc)
	adminSCIMHandler := handler.NewAdminSCIMHandler(scimTokenStore)
	adminTenantStateHandler := handler.NewAdminTenantStateHandler(tenantStateSvc, auditSvc)

	// D169: lazy Temporal connect -- offboard endpoint 503s until connected
	// rather than failing this service's own boot (matches data-consistency's
	// erasure-endpoint precedent).
	adminTenantOffboardHandler := handler.NewAdminTenantOffboardHandler(cfg.TemporalTaskQueue, cfg.TenantSuspensionGracePeriod)
	adminTenantOffboardHandler.Audit = auditSvc
	// T1a plan D2: TLS to the frontend and a token auth-service mints for
	// itself. A lazy client: it connects on first use, so a Temporal outage
	// at boot does not disable it until the next restart. A configuration
	// error (unreadable CA) is logged and leaves both paths in their
	// fallback (offboard 503, provisioning via the hourly reconcile).
	if cfg.TemporalHost != "" {
		temporalClient, err := temporalclient.New(temporalclient.Config{
			HostPort:   cfg.TemporalHost,
			Namespace:  cfg.TemporalNamespace,
			CAFile:     cfg.TemporalCAFile,
			ServerName: cfg.TemporalServerName,
		}, temporalclient.NewProvider(tokenSvc, cfg.TemporalTokenAudience))
		if err != nil {
			slog.Error("temporal client not configured; tenant-offboard endpoint will 503, tenant provisioning will fall back to hourly reconcile", "error", err)
		} else {
			adminTenantOffboardHandler.Temporal = temporalClient
			adminTenantHandler.Temporal = temporalClient
			slog.Info("temporal client configured", "host", cfg.TemporalHost, "namespace", cfg.TemporalNamespace, "task_queue", cfg.TemporalTaskQueue)
		}
	}

	return &router.Dependencies{
		Config:                    cfg,
		Health:                    healthHandler,
		ForwardAuth:               forwardAuthHandler,
		Token:                     tokenHandler,
		User:                      userHandler,
		RBAC:                      rbacHandler,
		TenantEntitlement:         tenantEntitlementHandler,
		Directory:                 handler.NewDirectoryHandler(userStore),
		InternalPrincipals:        handler.NewInternalPrincipalsHandler(userStore),
		AdminUser:                 adminUserHandler,
		AdminTenant:               adminTenantHandler,
		AdminRole:                 adminRoleHandler,
		AdminPermission:           adminPermHandler,
		AdminDepartment:           adminDeptHandler,
		AdminAPIKey:               adminAPIKeyHandler,
		AdminLLMProvider:          adminLLMProviderHandler,
		AdminBulk:                 adminBulkHandler,
		AdminJob:                  adminJobHandler,
		AdminSession:              adminSessionHandler,
		AdminDSAR:                 adminDSARHandler,
		AdminAudit:                adminAuditHandler,
		AdminGroup:                adminGroupHandler,
		PasswordReset:             passwordResetHandler,
		UserAPIKey:                userAPIKeyHandler,
		MFA:                       mfaHandler,
		MFAVerify:                 mfaVerifyHandler,
		WebAuthn:                  webAuthnHandler,
		InternalService:           internalServiceHandler,
		InternalGate:              internalGateHandler,
		ServiceToken:              serviceTokenHandler,
		WorkloadTemporalToken:     workloadTemporalTokenHandler,
		IngestionExchange:         ingestionExchangeHandler,
		Clearance:                 handler.NewClearanceHandler(userSvc, clearanceStore, roleStore, auditSvc),
		WorkloadVerifier:          workloadVerifier,
		TenantAdmin:               tenantAdminHandler,
		InternalTenantOffboarding: internalTenantOffboardingHandler,
		AdminImpersonation:        adminImpersonationHandler,
		QuotaCheck: middleware.QuotaAndEntitlement(quotaStore, "", model.QuotaTypeAPICalls,
			cfg.QuotaWindowSize, cfg.QuotaDefaultAPICallLimit),
		SSOEntitlementCheck: middleware.QuotaAndEntitlement(quotaStore, "sso", model.QuotaTypeAPICalls,
			cfg.QuotaWindowSize, cfg.QuotaDefaultAPICallLimit),
		// LogSync (not the buffered Log), matching StartSession's own
		// requirement: EG147's "produces two audit entries for every action
		// taken during it" is not a best-effort guarantee -- a query
		// immediately after the action must already see both rows.
		// G11: every revocation ForwardAuth enforces (JTI, user cutoff,
		// loaded marker; fail closed), applied to auth-service's own
		// authenticated routes. It covers ended impersonation sessions too,
		// which the narrower ImpersonationRevocationCheck handled before.
		ImpersonationRevocationCheck: middleware.RevocationCheck(revocationChecker),
		ImpersonationAudit: middleware.ImpersonationAudit(func(tenantID uuid.UUID, actorID, targetID uuid.UUID, method, path string) {
			if _, err := auditSvc.LogSync(ctx, model.AuditEntry{
				TenantID:     tenantID,
				UserID:       &targetID,
				ResourceType: "impersonated_request",
				ResourceID:   method + " " + path,
				Action:       "impersonation.request",
				Metadata:     map[string]interface{}{"actor_user_id": actorID.String()},
			}); err != nil {
				slog.Error("impersonation audit (target entry) failed", "error", err)
			}
			if _, err := auditSvc.LogSync(ctx, model.AuditEntry{
				TenantID:     tenantID,
				UserID:       &actorID,
				ResourceType: "impersonated_request",
				ResourceID:   method + " " + path,
				Action:       "impersonation.request",
				Metadata:     map[string]interface{}{"target_user_id": targetID.String()},
			}); err != nil {
				slog.Error("impersonation audit (actor entry) failed", "error", err)
			}
		}),
		AdminSSO:            adminSSOHandler,
		SSOAuth:             ssoAuthHandler,
		SCIM:                scimHandler,
		SCIMAuth:            middleware.SCIMAuth(scimTokenStore),
		AdminSCIM:           adminSCIMHandler,
		AdminTenantState:    adminTenantStateHandler,
		AdminTenantOffboard: adminTenantOffboardHandler,
		Middleware: &router.MiddlewareGroup{
			JWTValidation:    middleware.JWTValidation(jwtSvc),
			AdminGuard:       middleware.AdminGuard,
			TenantGuard:      middleware.TenantGuard,
			TenantAdminGuard: middleware.TenantAdminGuard,
			TenantScope:      middleware.TenantScope(store.WithTenant),
		},
		MetricsHandler: promhttp.Handler(),
		Redis:          redisClient,
	}, auditSvc, nil
}
