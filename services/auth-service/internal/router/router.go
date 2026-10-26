package router

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/redis/rueidis"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/config"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/handler"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/workloadidentity"
)

// LifecycleWorker is the only workload admitted to the tenant lifecycle
// routes (T1a plan D3): the temporal-worker-lifecycle Deployment's
// ServiceAccount, whose activities run TenantOffboarding and the
// provisioning reconcile.
var LifecycleWorker = workloadidentity.Identity{Namespace: "veridex-workers", ServiceAccount: "temporal-worker-lifecycle"}

type Dependencies struct {
	Config                *config.Config
	Health                *handler.HealthHandler
	ForwardAuth           *handler.ForwardAuthHandler
	Token                 *handler.TokenHandler
	User                  *handler.UserHandler
	RBAC                  *handler.RBACHandler
	TenantEntitlement     *handler.TenantEntitlementHandler
	Directory             *handler.DirectoryHandler
	InternalPrincipals    *handler.InternalPrincipalsHandler
	AdminUser             *handler.AdminUserHandler
	AdminTenant           *handler.AdminTenantHandler
	AdminRole             *handler.AdminRoleHandler
	AdminPermission       *handler.AdminPermissionHandler
	AdminDepartment       *handler.AdminDepartmentHandler
	AdminAPIKey           *handler.AdminAPIKeyHandler
	AdminLLMProvider      *handler.AdminLLMProviderHandler
	AdminBulk             *handler.AdminBulkHandler
	AdminJob              *handler.AdminJobHandler
	AdminSession          *handler.AdminSessionHandler
	AdminDSAR             *handler.AdminDSARHandler
	AdminAudit            *handler.AdminAuditHandler
	PasswordReset         *handler.PasswordResetHandler
	UserAPIKey            *handler.UserAPIKeyHandler
	MFA                   *handler.MFAHandler
	MFAVerify             *handler.MFAVerifyHandler
	AdminGroup            *handler.AdminGroupHandler
	WebAuthn              *handler.WebAuthnHandler
	InternalService       *handler.InternalServiceHandler
	InternalGate          *handler.InternalGateHandler
	ServiceToken          *handler.ServiceTokenHandler
	WorkloadTemporalToken *handler.WorkloadTemporalTokenHandler // nil: workload identity off, route not served
	IngestionExchange     *handler.IngestionExchangeHandler     // nil: exchange flag off, route not served
	Clearance             *handler.ClearanceHandler
	// WorkloadVerifier checks projected ServiceAccount tokens on the tenant
	// lifecycle routes. nil (workload identity off): those routes answer 503.
	WorkloadVerifier             middleware.WorkloadVerifier
	TenantAdmin                  *handler.TenantAdminHandler
	InternalTenantOffboarding    *handler.InternalTenantOffboardingHandler
	AdminSSO                     *handler.AdminSSOHandler
	SSOAuth                      *handler.SSOAuthHandler
	SCIM                         *handler.SCIMHandler
	SCIMAuth                     func(http.Handler) http.Handler
	AdminSCIM                    *handler.AdminSCIMHandler
	AdminTenantState             *handler.AdminTenantStateHandler
	AdminTenantOffboard          *handler.AdminTenantOffboardHandler
	AdminImpersonation           *handler.AdminImpersonationHandler
	ImpersonationAudit           func(http.Handler) http.Handler
	ImpersonationRevocationCheck func(http.Handler) http.Handler
	QuotaCheck                   func(http.Handler) http.Handler // general api_calls metering, no capability gate
	SSOEntitlementCheck          func(http.Handler) http.Handler // capability="sso" + api_calls metering
	Middleware                   *MiddlewareGroup
	MetricsHandler               http.Handler
	// Redis backs the rate limits shared by every replica. Nil falls back
	// to per-pod limits.
	Redis rueidis.Client
}

type MiddlewareGroup struct {
	JWTValidation    func(http.Handler) http.Handler
	AdminGuard       func(http.Handler) http.Handler
	TenantGuard      func(http.Handler) http.Handler
	TenantAdminGuard func(http.Handler) http.Handler
	// TenantScope RLS-scopes a request's store calls to its authenticated
	// tenant (RLS design phase 2c-3c). Runs after TenantGuard / SCIMAuth.
	TenantScope func(http.Handler) http.Handler
}

func New(cfg *config.Config, deps *Dependencies) *chi.Mux {
	r := chi.NewRouter()

	// Global middleware
	r.Use(chiMiddleware.RequestID)
	// ClientIP, not chiMiddleware.RealIP: RealIP trusts client-supplied
	// forwarding headers from anyone (see middleware/client_ip.go).
	r.Use(middleware.ClientIP(cfg.TrustedProxies))
	// 1 MiB is far above any JSON body this API takes; the bulk import is
	// the one multipart upload (ParseMultipartForm(32 MiB) + form overhead).
	r.Use(middleware.MaxBody(1<<20, map[string]int64{"/v1/admin/users/bulk": 33 << 20}))
	r.Use(chiMiddleware.Logger)
	r.Use(chiMiddleware.Recoverer)
	r.Use(chiMiddleware.Timeout(10 * time.Second))
	r.Use(middleware.SecurityHeaders)
	r.Use(middleware.MetricsMiddleware)

	// Probes
	r.Get("/health", deps.Health.Liveness)
	r.Get("/healthz", deps.Health.Liveness)
	r.Get("/readyz", deps.Health.Readiness)
	r.Get("/startupz", deps.Health.Startup)

	// Metrics
	r.Get("/metrics", deps.MetricsHandler.ServeHTTP)

	// OpenAPI spec (Phase 11)
	r.Get("/openapi.json", handler.OpenAPI)

	// JWKS
	r.Get("/.well-known/jwks.json", deps.Token.JWKSHandler)

	// Internal service-to-service API — a separate credential class from
	// end-user JWTs and admin scopes (middleware.ServiceAPIKey, not
	// JWTAuth/AdminGuard), except the tenant lifecycle routes, which take
	// the lifecycle worker's workload identity instead (T1a plan D3). Never routed externally; Traefik must not expose
	// this path outside the cluster (see auth-ingressroute.yaml's internal-
	// only endpoint list).
	r.Route("/internal/v1", func(r chi.Router) {
		// T1a plan D3: TenantOffboardingWorkflow's narrow surface (D169).
		// Only the lifecycle worker's own workload identity opens it; the
		// shared API key, which opens every other route here, does not.
		r.Group(func(r chi.Router) {
			r.Use(middleware.RequireWorkload(deps.WorkloadVerifier, LifecycleWorker))
			r.Post("/tenants/{id}/export", deps.InternalTenantOffboarding.Export)
			r.Post("/tenants/{id}/transitions", deps.InternalTenantOffboarding.Transition)
			r.Post("/tenants/{id}/purge", deps.InternalTenantOffboarding.Purge)
		})
		// All active tenants regardless of type: the provisioning
		// reconcile (lifecycle worker), and key holders as before. Separate
		// from customer-ids below, whose customer-only filter its own caller
		// depends on.
		r.With(middleware.ServiceAPIKeyOrWorkload(cfg.InternalServiceAPIKey, deps.WorkloadVerifier, LifecycleWorker)).
			Get("/tenants/active-ids", deps.InternalService.ListActiveTenantIDs)

		r.Group(func(r chi.Router) {
			r.Use(middleware.ServiceAPIKey(cfg.InternalServiceAPIKey))
			r.Get("/users/{id}/email", deps.InternalService.GetUserEmail)
			r.Get("/users/{id}/principal", deps.InternalService.GetUserPrincipal)
			// Cross-service ACL principal validation. file-manager owns
			// document_acl_grants but not users/groups/roles -- those are this
			// service's tables, in a different database -- so it cannot validate
			// a grant's principal locally, which is what its own SQL attempted.
			r.Post("/principals/validate", deps.InternalPrincipals.Validate)
			r.Get("/tenants/customer-ids", deps.InternalService.ListActiveCustomerTenantIDs)
			// hitl-service's manual-escalation notification: "the supervisor" is
			// every active tenant-admin for the review's tenant.
			r.Get("/tenants/{id}/admin-user-ids", deps.InternalService.ListTenantAdminUserIDs)

			// HITL gate-signing (Phase 3b, EG-15): gate-scoped second-factor
			// verification + the synchronous hash-chained audit write. These
			// never issue tokens — see InternalGateHandler.
			r.Post("/gate/challenge", deps.InternalGate.CreateChallenge)
			r.Post("/gate/mfa/verify", deps.InternalGate.VerifyTOTP)
			r.Post("/gate/webauthn/begin", deps.InternalGate.WebAuthnBegin)
			r.Post("/gate/webauthn/finish", deps.InternalGate.WebAuthnFinish)
			r.Post("/audit/log", deps.InternalGate.AuditLog)

			// Phase 3e EG-63: independent hash-chain verification, called by
			// the audit-chain-verify CronJob (docintel namespace).
			r.Get("/audit/verify-chain", deps.InternalGate.VerifyAuditChain)

			// Independent anchoring and full-history verification (migration
			// 038), called by the audit-worm-anchor and audit-worm-verify
			// CronJobs (docs/architecture/auth-audit-design.md section 5).
			r.Post("/audit/checkpoints", deps.InternalGate.CreateAuditCheckpoint)
			r.Get("/audit/checkpoints/pending", deps.InternalGate.PendingAuditCheckpoints)
			r.Post("/audit/checkpoints/{seq}/anchored", deps.InternalGate.ConfirmAuditCheckpoint)
			r.Post("/audit/verify-full", deps.InternalGate.VerifyAuditFull)

			// Service-token minting (Phase 3c, EG-31): short-lived tenant-scoped
			// JWTs for in-cluster service callers. Rate limited per caller IP
			// (~8/s, burst 50) so a faulty/looping worker can't turn auth-service
			// into a token-minting hot loop — well above legitimate demand, which
			// is further reduced by the workers' own per-tenant token cache.
			r.Group(func(r chi.Router) {
				r.Use(middleware.SharedRateLimiter(deps.Redis, "service-tokens", 8, 50))
				r.Post("/service-tokens", deps.ServiceToken.Mint)
			})
		})
	})

	// D165 (Phase 13a): SCIM 2.0 provisioning surface, RFC 7644 canonical
	// path (/scim/v2/*, not under /v1) -- bearer-token auth scoped per
	// tenant, a distinct credential class from end-user JWTs.
	r.Route("/scim/v2", func(r chi.Router) {
		r.Use(deps.SCIMAuth)
		r.Use(deps.Middleware.TenantScope)
		r.Post("/Users", deps.SCIM.CreateUser)
		r.Get("/Users/{id}", deps.SCIM.GetUser)
		r.Patch("/Users/{id}", deps.SCIM.PatchUser)
		r.Delete("/Users/{id}", deps.SCIM.DeleteUser)
		r.Post("/Groups", deps.SCIM.CreateGroup)
		r.Get("/Groups/{id}", deps.SCIM.GetGroup)
		r.Patch("/Groups/{id}", deps.SCIM.PatchGroup)
	})

	// v1 API
	r.Route("/v1", func(r chi.Router) {
		// Public token endpoints — no auth required
		r.Post("/token/create", deps.Token.Login)
		r.Post("/token/refresh", deps.Token.Refresh)
		r.Post("/token/revoke", deps.Token.Revoke)
		r.Post("/token/enrich", deps.Token.Enrich)

		// Ingestion token exchange (plan AUTH-D98, C5): served only when
		// INGESTION_TOKEN_EXCHANGE_ENABLED is set. The subject token in the
		// body is the only credential, verified by the handler.
		if deps.IngestionExchange != nil {
			r.Group(func(r chi.Router) {
				r.Use(middleware.SharedRateLimiter(deps.Redis, "ingestion-token-exchange", 8, 50))
				r.Post("/token/exchange", deps.IngestionExchange.Exchange)
			})
		}

		// Temporal tokens for in-cluster workloads (Temporal client-auth plan
		// TA-2, D8). The caller's projected ServiceAccount token is the only
		// credential, so this sits outside /internal/v1 (no shared API key).
		// Registered only when workload identity is configured; rate limited
		// like service-tokens, and each verification is local (the JWKS is
		// cached), so a flood cannot reach the API server.
		if deps.WorkloadTemporalToken != nil {
			r.Group(func(r chi.Router) {
				r.Use(middleware.SharedRateLimiter(deps.Redis, "workload-temporal-token", 8, 50))
				r.Post("/workload/temporal-token", deps.WorkloadTemporalToken.Mint)
			})
		}

		// Password reset — public, no auth (that's the point). Per-IP rate
		// limited to blunt email-spam/token-guessing abuse; the service layer
		// adds enumeration protection on top (never reveals account existence).
		r.Group(func(r chi.Router) {
			r.Use(middleware.SharedRateLimiter(deps.Redis, "password-reset", 1, 5))
			r.Post("/auth/password-reset/request", deps.PasswordReset.Request)
			r.Post("/auth/password-reset/confirm", deps.PasswordReset.Confirm)
		})

		// MFA login verification — public (no token issued yet); the
		// challenge ID plus code check is the security boundary. Rate
		// limited to blunt brute-force guessing of 6-digit TOTP codes.
		r.Group(func(r chi.Router) {
			r.Use(middleware.SharedRateLimiter(deps.Redis, "mfa-verify", 1, 5))
			r.Post("/auth/mfa/verify", deps.MFAVerify.Verify)
			r.Post("/auth/mfa/webauthn/begin", deps.MFAVerify.WebAuthnBegin)
			r.Post("/auth/mfa/webauthn/finish", deps.MFAVerify.WebAuthnFinish)
		})

		// ForwardAuth — validates token, injects X-User-ID / X-Tenant-ID / X-Roles headers
		r.Get("/auth/forward", deps.ForwardAuth.Handle)

		// D164 (Phase 13a) federated login — public by construction (a login
		// flow cannot require the JWT it is about to issue). Every provider
		// lookup is scoped to a specific pre-configured provider ID and every
		// callback re-validates server-side state (cache.SSOStateStore).
		r.Get("/auth/sso/{provider_id}/login", deps.SSOAuth.Login)
		r.Get("/auth/sso/{provider_id}/callback", deps.SSOAuth.Callback)
		r.Post("/auth/sso/{provider_id}/callback", deps.SSOAuth.Callback) // SAML POST binding

		// Authenticated routes — JWT required
		r.Group(func(r chi.Router) {
			r.Use(deps.Middleware.JWTValidation)
			// D170: an early-terminated impersonation session must stop
			// working immediately against auth-service's own routes, not
			// just against OTHER services' ForwardAuth checks. Must run
			// before ImpersonationAudit so a revoked token never reaches
			// (and never gets logged by) the handler.
			r.Use(deps.ImpersonationRevocationCheck)
			// D170/EG147: every authenticated request made under a
			// break-glass impersonation token gets a dual-actor audit row,
			// regardless of which route below is hit.
			r.Use(deps.ImpersonationAudit)

			// Tenant-scoped self-service routes — TenantGuard enforces that
			// X-Tenant-ID header matches the JWT tenant claim, blocking
			// cross-tenant data access at the auth service boundary.
			r.Group(func(r chi.Router) {
				r.Use(deps.Middleware.TenantGuard)
				r.Use(deps.Middleware.TenantScope)
				// D171 (Phase 13a): general API-call quota metering for the
				// tenant self-service surface -- no capability gate here.
				r.Use(deps.QuotaCheck)

				r.Get("/user/info", deps.User.Info)
				r.Get("/user/profile", deps.User.GetProfile)
				r.Put("/user/profile", deps.User.UpdateProfile)
				r.Get("/user/sessions", deps.User.ListSessions)
				r.Delete("/user/sessions/{id}", deps.User.RevokeSession)

				// D3G-21: lets a client read the capability set that has been
				// enforced since 13a but never exposed, so an unavailable
				// state can be rendered before an action is attempted rather
				// than after it is refused.
				r.Get("/tenant/entitlement", deps.TenantEntitlement.Get)

				// Phase 16.2/D293: resolve known user IDs to names within the
				// caller's own tenant. Sits in this group, not the
				// TenantAdminGuard group below, precisely because ordinary
				// members are who need it -- /v1/tenant/users is admin-only,
				// which is why owner/actor fields render raw UUIDs today.
				// Resolve-only and capped; it cannot enumerate a tenant.
				r.Post("/directory/resolve", deps.Directory.Resolve)

				r.Post("/rbac/check", deps.RBAC.Check)
				r.Get("/rbac/roles", deps.RBAC.ListRoles)
				r.Get("/rbac/permissions", deps.RBAC.ListPermissions)

				r.Get("/user/api-keys", deps.UserAPIKey.List)
				r.Post("/user/api-keys", deps.UserAPIKey.Create)
				r.Delete("/user/api-keys/{id}", deps.UserAPIKey.Delete)
				r.Post("/user/api-keys/{id}/rotate", deps.UserAPIKey.Rotate)

				r.Get("/user/mfa/status", deps.MFA.Status)
				r.Post("/user/mfa/totp/enroll", deps.MFA.EnrollTOTP)
				r.Post("/user/mfa/totp/confirm", deps.MFA.ConfirmEnroll)
				r.Post("/user/mfa/disable", deps.MFA.Disable)
				r.Post("/user/mfa/recovery-codes/regenerate", deps.MFA.RegenerateRecoveryCodes)

				r.Post("/user/mfa/webauthn/register/begin", deps.WebAuthn.RegisterBegin)
				r.Post("/user/mfa/webauthn/register/finish", deps.WebAuthn.RegisterFinish)
				r.Get("/user/mfa/webauthn/credentials", deps.WebAuthn.ListCredentials)
				r.Delete("/user/mfa/webauthn/credentials/{id}", deps.WebAuthn.DeleteCredential)
			})

			// Tenant-admin routes (Phase 3a.5) — tenant-scoped administration.
			// Guard order matters: TenantGuard binds X-Tenant-ID to the JWT
			// tenant claim, then TenantAdminGuard requires the tenant-admin
			// role. Every handler additionally binds queries to the JWT
			// tenant, so the DB never sees a client-chosen tenant ID.
			r.Group(func(r chi.Router) {
				r.Use(deps.Middleware.TenantGuard)
				r.Use(deps.Middleware.TenantAdminGuard)
				r.Use(deps.Middleware.TenantScope)

				r.Get("/tenant/users", deps.TenantAdmin.ListUsers)
				r.Post("/tenant/users", deps.TenantAdmin.InviteUser)
				r.Get("/tenant/users/{id}", deps.TenantAdmin.GetUser)
				r.Put("/tenant/users/{id}", deps.TenantAdmin.UpdateUser)
				r.Delete("/tenant/users/{id}", deps.TenantAdmin.DeactivateUser)

				r.Get("/tenant/roles", deps.TenantAdmin.ListRoles)
				r.Post("/tenant/roles", deps.TenantAdmin.CreateRole)
				r.Put("/tenant/roles/{id}", deps.TenantAdmin.UpdateRole)
				r.Delete("/tenant/roles/{id}", deps.TenantAdmin.DeleteRole)

				r.Get("/tenant/groups", deps.TenantAdmin.ListGroups)
				r.Post("/tenant/groups", deps.TenantAdmin.CreateGroup)
				r.Get("/tenant/groups/{id}/members", deps.TenantAdmin.ListGroupMembers)
				r.Post("/tenant/groups/{id}/members", deps.TenantAdmin.AddGroupMember)
				r.Delete("/tenant/groups/{id}/members/{user_id}", deps.TenantAdmin.RemoveGroupMember)

				// Ingestion D98 clearance and the department-admin role (plan
				// AUTH-D98, C1 and C6).
				r.Put("/tenant/users/{id}/clearance", deps.Clearance.SetTenantClearance)
				r.Post("/tenant/users/{id}/department-admin", deps.Clearance.GrantDepartmentAdmin)
				r.Delete("/tenant/users/{id}/department-admin", deps.Clearance.RevokeDepartmentAdmin)

				r.Get("/tenant/permissions", deps.TenantAdmin.ListPermissions)
				r.Post("/tenant/permissions", deps.TenantAdmin.CreatePermission)

				r.Get("/tenant/audit", deps.TenantAdmin.QueryAudit)

				// D178 (Phase 13a): tenant/settings includes the SSO
				// toggle/config (migration 013's sso_enabled/sso_config) --
				// gated on the "sso" license capability, same middleware
				// layer as the quota check per the brief.
				r.Group(func(r chi.Router) {
					r.Use(deps.SSOEntitlementCheck)
					r.Get("/tenant/settings", deps.TenantAdmin.GetSettings)
					r.Put("/tenant/settings", deps.TenantAdmin.UpdateSettings)
				})
			})

			// Admin routes — cross-tenant by design; AdminGuard enforces admin:* scope.
			// TenantGuard is intentionally excluded here: admins operate across tenants
			// and may not send an X-Tenant-ID for tenant-list or cross-tenant operations.
			r.Group(func(r chi.Router) {
				r.Use(deps.Middleware.AdminGuard)

				r.Get("/admin/users", deps.AdminUser.List)
				r.Post("/admin/users", deps.AdminUser.Create)
				r.Get("/admin/users/{id}", deps.AdminUser.Get)
				r.Put("/admin/users/{id}", deps.AdminUser.Update)
				r.Delete("/admin/users/{id}", deps.AdminUser.Delete)
				r.Post("/admin/users/{id}/roles", deps.AdminUser.AssignRole)
				r.Delete("/admin/users/{id}/roles/{role_id}", deps.AdminUser.RemoveRole)

				r.Get("/admin/tenants", deps.AdminTenant.List)
				r.Post("/admin/tenants", deps.AdminTenant.Create)
				r.Put("/admin/tenants/{id}", deps.AdminTenant.Update)
				r.Delete("/admin/tenants/{id}", deps.AdminTenant.Delete)

				// D168 (Phase 13a): explicit tenant state machine.
				r.Post("/admin/tenants/{id}/transitions", deps.AdminTenantState.Transition)
				r.Get("/admin/tenants/{id}/transitions", deps.AdminTenantState.History)

				// D169: starts the export -> suspend -> retention-hold ->
				// deprovision -> purge Temporal workflow.
				r.Post("/admin/tenants/{id}/offboard", deps.AdminTenantOffboard.Offboard)

				// D170: break-glass tenant impersonation.
				r.Post("/admin/impersonation/sessions", deps.AdminImpersonation.Start)
				r.Delete("/admin/impersonation/sessions/{id}", deps.AdminImpersonation.End)

				// D164 (Phase 13a): SSO/SAML federated-login provider config.
				r.Get("/admin/sso/providers", deps.AdminSSO.List)
				r.Post("/admin/sso/providers", deps.AdminSSO.Create)
				r.Patch("/admin/sso/providers/{id}", deps.AdminSSO.Update)
				r.Delete("/admin/sso/providers/{id}", deps.AdminSSO.Delete)

				r.Post("/admin/scim/tokens", deps.AdminSCIM.Create)
				r.Delete("/admin/scim/tokens/{id}", deps.AdminSCIM.Revoke)

				r.Get("/admin/roles", deps.AdminRole.List)
				r.Post("/admin/roles", deps.AdminRole.Create)
				r.Delete("/admin/roles/{id}", deps.AdminRole.Delete)

				r.Get("/admin/groups", deps.AdminGroup.List)
				r.Post("/admin/groups", deps.AdminGroup.Create)
				r.Put("/admin/groups/{id}", deps.AdminGroup.Update)
				r.Delete("/admin/groups/{id}", deps.AdminGroup.Delete)
				r.Get("/admin/groups/{id}/members", deps.AdminGroup.ListMembers)
				r.Post("/admin/groups/{id}/members", deps.AdminGroup.AddMember)
				r.Delete("/admin/groups/{id}/members/{user_id}", deps.AdminGroup.RemoveMember)
				r.Get("/admin/groups/{id}/roles", deps.AdminGroup.ListRoles)
				r.Post("/admin/groups/{id}/roles", deps.AdminGroup.AddRole)
				r.Delete("/admin/groups/{id}/roles/{role_id}", deps.AdminGroup.RemoveRole)

				r.Get("/admin/permissions", deps.AdminPermission.List)
				r.Post("/admin/permissions", deps.AdminPermission.Create)
				r.Delete("/admin/permissions/{id}", deps.AdminPermission.Delete)

				r.Get("/admin/departments", deps.AdminDepartment.List)
				r.Post("/admin/departments", deps.AdminDepartment.Create)
				r.Put("/admin/departments/{id}", deps.AdminDepartment.Update)
				r.Delete("/admin/departments/{id}", deps.AdminDepartment.Delete)

				r.Get("/admin/api-keys", deps.AdminAPIKey.List)
				r.Post("/admin/api-keys", deps.AdminAPIKey.Create)
				r.Delete("/admin/api-keys/{id}", deps.AdminAPIKey.Delete)

				r.Post("/admin/llm-providers/discover", deps.AdminLLMProvider.Discover)
				r.Get("/admin/llm-providers/models", deps.AdminLLMProvider.List)
				r.Post("/admin/llm-providers/models", deps.AdminLLMProvider.Create)
				r.Delete("/admin/llm-providers/models/{id}", deps.AdminLLMProvider.Delete)
				r.Get("/admin/llm-providers/default", deps.AdminLLMProvider.GetDefault)
				r.Put("/admin/llm-providers/default", deps.AdminLLMProvider.SetDefault)

				r.Post("/admin/users/bulk", deps.AdminBulk.Import)
				r.Get("/admin/jobs/{id}", deps.AdminJob.Get)

				r.Get("/admin/users/{id}/sessions", deps.AdminSession.List)
				r.Delete("/admin/users/{id}/sessions/{session_id}", deps.AdminSession.Revoke)
				r.Post("/admin/users/{id}/sessions/revoke-all", deps.AdminSession.RevokeAll)
				r.Post("/admin/users/{id}/tokens/revoke", deps.AdminSession.RevokeTokens)

				r.Post("/admin/users/clearance", deps.AdminDSAR.SetClearance)
				// Ingestion D98 clearance of a tenant admin, capped at internal
				// until AUTH-D98-C (C1).
				r.Put("/admin/users/{id}/ingestion-clearance", deps.Clearance.SetPlatformClearance)
				r.Post("/admin/dsar/access", deps.AdminDSAR.AccessExport)
				r.Post("/admin/dsar/erase", deps.AdminDSAR.Erase)
				r.Get("/admin/audit", deps.AdminAudit.Query)

				r.Get("/admin/mfa/health", deps.MFA.Health)
			})
		})
	})

	return r
}
