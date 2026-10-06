# OIDC single sign-on (auth-service)

Status: **implemented, not behavior-verified live** (2026-10-06; tenant lockout added the same day). Specifies the
OIDC part of auth-service's federated login: what it does, the rules it
enforces, and how each rule is verified. SAML shares the provider table and the
login state store; its protocol rules are out of scope here.

Source of truth for every statement below is the code on `main` at the commit
this document was merged with. Where this document and the code disagree, the
code wins and this document is wrong (CLAUDE.md section 1).

| | |
| --- | --- |
| Code | `services/auth-service/internal/service/sso_service.go`, `internal/auth/sso_crypto.go`, `internal/cache/sso_state_store.go`, `internal/store/sso_store.go`, `internal/handler/admin_sso.go`, `internal/handler/sso_auth.go` |
| Schema | migrations `019_sso_providers` (table, RLS), `035`/`036` (platform scope, RLS enforced), `040_sso_client_secret` |
| Decisions | gate ledger **O37** (secret storage, option B); owner decision 2026-10-05 "a" (strict `email_verified`) |
| Changes | #474 (secrets), #479 (`auth-sso-key`), #484 (first deploy), #488 (nonce, `email_verified`), #501 (rollback order) |
| Live image | `66e0a62f` (contains the code of #474 and #488); schema 41 |
| Evidence | `docs/evidence/auth-service/oidc-verification-2026-10-06.md` |

## 1. Scope

**In:** platform admins configuring a tenant's OIDC identity provider (IdP), the
browser sign-in through that IdP, and the account it lands in.

**Out:**
- SAML protocol rules (`TestSAMLACS_*` cover them).
- SCIM provisioning.
- Password, MFA and WebAuthn login.
- What the issued token unlocks. That is ForwardAuth and RBAC (unit 52).

## 2. Actors and trust

| Actor | Trusted for | Not trusted for |
| --- | --- | --- |
| Platform admin (`admin:*` scope) | Creating and changing any tenant's providers, including the client secret | — |
| The tenant's IdP | Saying who the user is and that they control the email (`email_verified`) | Anything about other tenants |
| The browser | Carrying the redirect and the callback | Everything it sends: `state`, `code` and errors are all checked server-side |
| auth-service | Holding the client secret and the login state; issuing the platform's own tokens | — |

A federated login always ends in the platform's own token pair
(`TokenService.GenerateTokenPair`). An IdP token is never passed on as a
platform token.

## 3. Interfaces

| Route | Auth | Purpose |
| --- | --- | --- |
| `GET /v1/admin/sso/providers?tenant_id=` | JWT + `AdminGuard` | List one tenant's providers |
| `POST /v1/admin/sso/providers` | JWT + `AdminGuard` | Create a provider |
| `PATCH /v1/admin/sso/providers/{id}?tenant_id=` | JWT + `AdminGuard` | Change name, config, enabled or secret |
| `DELETE /v1/admin/sso/providers/{id}?tenant_id=` | JWT + `AdminGuard` | Delete a provider |
| `GET /v1/auth/sso/{provider_id}/login` | **Public** | Redirect (302) to the IdP |
| `GET /v1/auth/sso/{provider_id}/callback` | **Public** | Finish the login; returns the token pair as JSON |

The login and callback routes are public by design: they issue the first
token, so they cannot require one. Tenant admins cannot manage providers;
only platform admins can.

**Create request (OIDC):**

```json
{
  "tenant_id": "<uuid>",
  "provider_type": "oidc",
  "display_name": "Acme Okta",
  "config": { "issuer": "https://acme.okta.com", "client_id": "0oa..." },
  "client_secret": "<write-only>",
  "enabled": true
}
```

**Responses** never contain the secret or its ciphertext. They report
`"has_client_secret": true|false`.

The redirect URI to register at the IdP is
`{PUBLIC_BASE_URL}/v1/auth/sso/{provider_id}/callback`. In production that is
`https://api.veridexeai.com/v1/auth/sso/{id}/callback`. See section 10, G1:
that host is not routed today.

## 4. Data model

`sso_providers` (one row per provider):

| Column | Rule |
| --- | --- |
| `id`, `tenant_id` | The id is chosen by the service before insert, because the secret's ciphertext is bound to it |
| `provider_type` | `oidc` or `saml` (CHECK) |
| `display_name` | Unique per tenant |
| `config` | JSONB. OIDC: exactly `issuer` and `client_id`. Never a secret |
| `enabled` | Default `false` |
| `client_secret_encrypted`, `client_secret_key_version` | Set together or not at all (CHECK); OIDC rows only (CHECK) |

Row-level security is enabled and FORCEd. Policies `tenant_isolation` and
`platform_scope` apply, with no bypass. The public login routes find their
row through the SECURITY DEFINER resolver `auth_resolve_sso_provider_tenant`,
and then run scoped to that tenant.

## 5. Provider configuration rules

| # | Rule | Where |
| --- | --- | --- |
| C1 | OIDC `config` is decoded strictly: any key other than `issuer` and `client_id` is refused, so a secret cannot end up in `config` | `validateProviderConfig` |
| C2 | `issuer` must be an `https` URL with a host: the secret is sent to the token endpoint that the issuer's discovery document names | `validateProviderConfig` |
| C3 | Create needs a `client_secret` (not blank, at most 4096 bytes). SAML refuses one | `Create`, `validateClientSecret` |
| C4 | Changing `issuer` or `client_id` needs a new `client_secret` in the same request, so an old IdP's secret is never sent to a new one | `Update`, `oidcEndpointChanged` |
| C5 | An OIDC update only applies if `config` is still the version it was checked against (compare-and-set), so a concurrent issuer change cannot pair with the wrong secret | `SSOStore.Update` (`expectConfig`) |
| C6 | Every admin operation is bound to the `tenant_id` given; a provider cannot be read, changed or deleted through another tenant's id | `SSOStore` (`WHERE id AND tenant_id`) |

## 6. Client secret handling (ledger O37)

- **Encryption:** AES-256-GCM, a random 96-bit nonce per seal.
- **Binding:** the associated data is
  `veridex.sso.oidc-client-secret.v1|<tenant_id>|<provider_id>`. A ciphertext
  copied to another row fails to decrypt, and is never sent anywhere.
- **Key:** `SSO_SECRET_KEY_HEX` from the SOPS Secret `auth-sso-key`.
  - Optional: without it, OIDC providers can be neither created nor used.
  - A malformed key stops the service at startup.
- **Rotation:** set the new key as current (with a new version), and the old
  one as `SSO_SECRET_KEY_HEX_PREVIOUS` with its version. The previous key
  only decrypts. Re-set each provider's secret, then remove the previous key.
- **Loss of the key:** every stored secret is unrecoverable. Tenant admins
  re-enter them. The key's own recovery is the general SOPS + age path
  (unproven, CLAUDE.md section 2).
- **Fail closed:** no secret, no key for the row's version, or a failed
  decrypt each stop the login before any request to the IdP.

## 7. Sign-in flow

```
browser            auth-service                        Redis            IdP
  | GET .../login     |                                   |               |
  |------------------>| provider enabled? secret opens?   |               |
  |                   | discovery (issuer)                |-------------->|
  |                   | state, PKCE verifier, nonce ----->| SET EX 10m    |
  |<-- 302 to IdP ----| (code_challenge S256, nonce)      |               |
  |-------------------------------------------- sign in ----------------->|
  |<----------------------------- 302 callback?code&state ----------------|
  | GET .../callback  |                                   |               |
  |------------------>| GETDEL state -------------------->|               |
  |                   | state.provider == this provider?  |               |
  |                   | token exchange (client secret, PKCE verifier) --->|
  |                   | verify ID token; nonce; email; email_verified     |
  |                   | find or provision user; user active?              |
  |<-- 200 token pair-|                                                   |
```

### Login start (`InitiateLogin`)

| # | Rule |
| --- | --- |
| L1 | The provider must exist and be `enabled` |
| L2 | Its client secret must open (section 6), checked before redirecting so a provider that cannot finish fails before the user signs in |
| L3 | A fresh random `state` (192 bits) and `nonce` (192 bits), and a PKCE verifier (S256), are stored together in Redis for `SSO_STATE_TTL` (default 10 minutes), with the provider id |
| L4 | Scopes requested: `openid email profile` |

### Callback (`HandleCallback`)

| # | Rule |
| --- | --- |
| K1 | `code` and `state` are required |
| K2 | The state is consumed with `GETDEL`: it works once, even under concurrent callbacks. A failed callback also spends it |
| K3 | The state must belong to this provider. A login started on one provider cannot finish on another, even another tenant's provider using the same IdP and client |
| K4 | The code is exchanged with the client secret and the PKCE verifier. A code from another login fails PKCE at the IdP |
| K5 | The ID token must verify: signature against the issuer's JWKS, `iss`, `aud` = `client_id`, and not expired (go-oidc verifier) |
| K6 | The ID token's `nonce` must equal the login's nonce (constant-time compare). A state with no nonce is refused |
| K7 | `email` must be present and non-empty |
| K8 | `email_verified` must be the JSON `true` or the string `"true"`. Missing, `false`, `null` and anything else are refused. IdPs that do not send the claim (for example Microsoft Entra ID) cannot be used |
| K9 | The account is looked up in **the provider's tenant only**, by email, case-insensitively. If none exists, one is created: status `active`, no roles, a random unusable password. Nothing is looked up or created unless the tenant is active (K12) |
| K10 | Only an `active` account gets tokens. `suspended`, `inactive` and `invited` are refused (`GenerateTokenPair`) |
| K11 | The response is the platform token pair as JSON. The session is tagged `sso:oidc:<provider_id>` |
| K12 | The provider's tenant must be `active` and not deleted. Otherwise nothing is provisioned and no token is issued (`findOrProvisionUser`, `GenerateTokenPair`). This is the platform-wide tenant lockout below |

### Tenant lockout (platform-wide)

Owner decision, 2026-10-06: a tenant that leaves `active` locks out every one
of its users. This applies to all sign-in methods, not only OIDC.

- **No new tokens.** `GenerateTokenPair`, through which password, MFA, SSO and
  refresh all mint, refuses a user whose tenant is not active or is deleted.
- **Existing tokens revoked.** Every change away from `active` writes one
  access-token cutoff per user of the tenant (`access_token_cutoffs`), in the
  same transaction as the change: the D168 state machine (used by T1a's
  offboarding), the admin tenant update, and soft delete.
  - The cutoff is set 30 seconds after the change, to cover a login caught
    mid-flight. The rows are kept 24 hours; `TOKEN_TTL` is capped at 24 hours.
  - `RevocationSync` copies the cutoffs into Redis within 15 seconds, and
    ForwardAuth then denies the tokens.
- **The system tenant** (`00000000-…`) holds the platform superadmins. It can
  never leave `active` or be deleted (`ErrSystemTenantImmutable`).
- **Re-activation** restores sign-in. A token issued within the 30-second
  margin is still refused by ForwardAuth until the margin passes.

### Errors

The browser sees only "single sign-on could not be started" (400) or "single
sign-on could not be completed" (401). The real reason is logged
server-side (`WriteProblemLogged`). No error carries the secret or the key.

## 8. Threats and controls

| Threat | Control | Rule |
| --- | --- | --- |
| Secret read from the database, an API response or a log | Encrypted at rest, write-only API, never logged | C1, section 6 |
| Secret sent to a third party | https issuer; new secret on issuer change; compare-and-set; ciphertext bound to the row | C2, C4, C5, section 6 |
| Forged or replayed ID token | Signature, `iss`, `aud`, `exp`; nonce | K5, K6 |
| Callback replay or CSRF on the callback | Single-use state | K2 |
| Authorization code interception or injection | PKCE S256 | K4 |
| Cross-provider or cross-tenant login confusion | State bound to the provider; account lookup in the provider's tenant | K3, K9 |
| Account takeover through an unverified email | `email_verified` required | K8 |
| A disabled account signs in through SSO | Active-only token issuance | K10 |
| Error messages leak internals | Generic public errors | Errors |

## 9. Verification

Each rule is covered by an automated test that fails if the rule is removed.
The mutation checks are recorded in the evidence file.

| Rules | Tests (`internal/...`) |
| --- | --- |
| C1, C2 | `service/sso_service_test.go` `TestValidateProviderConfig_*` |
| C3 | `TestOIDCSecret_CreateRefusesUnsafeInput`, `TestClientSecret_FailsClosed` |
| C4 | `TestOIDCSecret_ChangingTheIdPNeedsANewSecret`, `TestOIDCEndpointChanged` |
| C5 | `TestOIDCSecret_ConcurrentIssuerChangeCannotPairTheWrongSecret` |
| C6 | `TestOIDCVerify_ProviderLifecycle/admin_operations_are_bound_to_the_provider's_tenant` |
| Section 6 | `auth/sso_crypto_test.go`, `TestWithClientSecretKeys`, `TestOIDCSecret_NeverStoredOrReturnedInPlaintext`, `_CiphertextCopiedToAnotherRowIsNeverSent`, `_KeyRotation`, `_RowWithoutASecretRefusesLogin`, `_TableConstraints` |
| Routes and guards | `router/sso_route_test.go` |
| L1 | `TestOIDCVerify_ProviderLifecycle` (disabled, deleted) |
| L2 | `TestOIDCSecret_RowWithoutASecretRefusesLogin` |
| L3 | `TestOIDCClaims_AuthorizationRequestCarriesAFreshNonce`, `cache` `TestSSOStateStore_Consume_AtomicSingleUse` |
| K1 | `TestOIDCVerify_MissingCallbackParametersAreRefused` |
| K2, K3 | `TestOIDCVerify_StateIsSingleUseAndProviderBound`, `TestOIDCVerify_StateCannotCrossToAnotherTenantsProviderOnTheSameIdP` |
| K4 | `TestOIDCVerify_CodeInjectionFailsPKCE`, `TestOIDCSecret_LoginSendsTheStoredSecret`, `_WrongSecretIsRefusedByTheIdPAndLeavesNoSession` |
| K5, K7 | `TestOIDCVerify_IDTokenIntegrityIsEnforced` |
| K6, K8 | `TestOIDCClaims_*` |
| K9, K10 | `TestOIDCVerify_AccountRules`, `TestOIDCClaims_UnverifiedEmailCannotTakeOverAnExistingAccount` |
| K12, tenant lockout | `TestOIDCVerify_SuspendedTenantCannotSignIn`, `service/tenant_suspension_lockout_integration_test.go` (runs as `auth_app` under RLS, through ForwardAuth) |
| Errors | `TestSSO_ErrorsNotLeaked` |

The integration tests run against real PostgreSQL and Redis with an
in-process IdP (`internal/testutil/oidcidp`). That IdP enforces client
authentication, one-time codes and PKCE, and can send malformed tokens on
purpose.

**Live:** the deployment is verified (pods, schema, the O16 database audit).
**No sign-in through a real IdP has been done** (section 10, G1).

## 10. Known gaps (2026-10-06)

| # | Gap | Effect | Proposed fix |
| --- | --- | --- | --- |
| G1 | `api.veridexeai.com` has no ingress route; no browser can reach the login or callback routes | OIDC cannot be used or verified live | A Traefik route for the auth-service public paths. Networking change, CLAUDE.md section 12; belongs with unit 52 and its ForwardAuth binding |
| G2 | A login started before a provider is disabled can still finish after it: the callback does not re-check `enabled` | Up to `SSO_STATE_TTL` (10 min) | Check `enabled` in `HandleCallback` |
| G3 | **Closed (2026-10-06).** It was platform-wide: nothing checked the tenant's status | — | Tenant lockout (section 7) |
| G4 | No rate limit on the public login and callback routes. Each login call writes a Redis key and fetches the IdP's discovery document | Abuse can grow Redis memory and outbound traffic | The shared rate limiter used on password login |
| G5 | `state` is not tied to the browser that started the login (no cookie) | Login CSRF: an attacker can make a victim's browser complete the attacker's login. Limited today because the callback returns JSON rather than setting a session | A short-lived, HttpOnly, SameSite cookie holding a hash of the state, checked at callback |
| G6 | Accounts are linked by email only; the IdP's `sub` is not stored | If an IdP reassigns an email, the new holder signs in as the old account | Store `(provider_id, sub)` on first sign-in and match on it afterwards |
| G7 | Platform MFA is not asked after an SSO login | Second-factor strength is the IdP's | Accepted by design unless decided otherwise; record the decision |
| G8 | Admin create, update and delete of providers write no audit event | Configuration changes leave no trace in the audit chain | An audit event per change, through the existing audit service |
| G9 | The callback returns tokens as a JSON body; there is no redirect to a front end | A browser shows raw JSON; integration with the front end is undefined | Defined with the front end's sign-in page |
| G10 | `email_verified` is strict | Entra ID tenants cannot use OIDC | A per-provider "trust this IdP's emails" setting, only if needed (owner decision 2026-10-05) |
| G11 | auth-service's own API middleware does not check access-token cutoffs; only ForwardAuth does | After a suspension, or a logout, an existing token still works on auth-service's own routes until it expires (`TOKEN_TTL`, 15 min) | Check the cutoff in the JWT middleware as ForwardAuth does; unit 52's design |

## 11. Operations

- **Configuration:** `PUBLIC_BASE_URL`, `SSO_STATE_TTL` (default 10m),
  `SSO_SECRET_KEY_HEX`, `SSO_SECRET_KEY_VERSION` (default 1), and the two
  `_PREVIOUS` variables used for rotation.
- **Rollback:** a digest revert alone fails on a schema the old image does not
  know. Use the three-step order in `kubernetes/applications/auth-service/README.md`.
  Never `migrate -down`.
- **Key custody:** `auth-sso-key` is SOPS + age. Generate it with
  `scripts/new-auth-secrets.py --sso-key`; check it with `--verify`.

## 12. Capability maturity

| Level | State | Evidence |
| --- | --- | --- |
| Specified | Yes | This document |
| Coded | Yes | Section header |
| Declared | Yes | `kubernetes/applications/auth-service/` (env, `auth-sso-key`) |
| Reconciled | Yes | Argo CD `auth-service` Synced/Healthy |
| Running | Yes, inside the cluster only | 2/2 pods on `66e0a62f`; no public route (G1) |
| Verified | **No** | Every rule is verified by automated tests; there has been no live sign-in through a real IdP (G1) |
