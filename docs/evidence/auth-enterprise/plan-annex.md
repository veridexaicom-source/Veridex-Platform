# AUTH-ENT-1 annex: design, bypass tests and lifecycle

Part of `plan.md`, revision 4. Every test runs against the production schema as `auth_app` under FORCE RLS, with a positive control, and expects 0 accepted. The gate-test implementer writes them (guide 2A.4), never the builder.

## 1. Item design

| Item | Design |
| --- | --- |
| E1 | G2: the callback re-checks `enabled`. G4: rate limit on login and callback, and a cached discovery document. G5: `state` bound to the browser by a `__Host-` cookie, `SameSite=None` and `Secure` because a SAML response arrives as a cross-site POST. The cookie holds a hash input only, never a token. G6: `sso_identities` stores `(provider_id, subject)`, and later sign-ins match the subject, never the email. G8: an audit event for each provider change. G9: the callback redirects to a per-tenant allowlisted URL with a single-use code in Redis, 60-second life. The client sends a PKCE verifier hash at sign-in start and the verifier at exchange. G10: a per-provider "trust this IdP's emails" field that only a platform admin sets, with an audit event and an alert when turned on. After an SSO sign-in the IdP's `amr` and `acr` are recorded on the token. **Dialer:** one dialer for every outbound fetch (OIDC discovery, JWKS, SAML metadata, the breach API, SIEM webhooks): https only, refuses every non-public address at connect time and after a redirect, short timeout, 1 MiB. Blocked: RFC 1918, 100.64.0.0/10, 169.254.0.0/16, loopback, link-local and ULA IPv6, IPv4-mapped IPv6, the cluster pod and service CIDRs, and the netcup node public addresses. How those reach the service without copying them outside the address register is `UNKNOWN` and settled at build (`AGENTS.md` Section 2). Each library client gets the dialer explicitly. A CI check fails on `http.DefaultClient` or a new `http.Transport` outside the dialer package. It reaches nothing until E2's egress rule merges |
| E2 | `IngressRoute` on `api.veridexeai.com`, entrypoint `publicsecure` only, exact allowlist: `/v1/token/create`, `/v1/token/refresh`, `/v1/token/revoke`, `/v1/auth/sso/*`, `/v1/auth/password-reset/*`, `/v1/auth/mfa/*`, `/v1/auth/passkey/*`, `/v1/user/*`, `/v1/tenant/*`, `/scim/v2/*`, `/.well-known/jwks.json`. Everything else is unrouted, in particular `/v1/auth/forward`, `/v1/token/enrich`, `/v1/token/exchange`, `/v1/workload/*`, `/v1/admin/*`, `/internal/*`, `/metrics` and `/openapi.json`. A broad `/v1/auth/*` or `/v1/token/*` rule is a defect. Traefik's `forwardedHeaders.trustedIPs` and `proxyProtocol` stay unset, and a CI check fails if either appears. **Two ports:** an edge port is the only one that honours `X-Forwarded-For`. Port 8080 ignores it and uses the peer address, and probes, metrics and internal callers stay on it. The network policy admits only Traefik pods to the edge port. `TRUSTED_PROXY_CIDRS` applies to the edge port only. Whether a host-port connection keeps the client address is `UNKNOWN` until EG1. **EG1 client-IP test:** fail account X from network A until the per-IP limit triggers; account Y from network A is blocked; account Y from network B succeeds; Traefik's access log shows two client addresses. Egress to `world:443`, the DNS record |
| E3 | **Stable session:** a `sid` is minted at login and kept through rotation. `Refresh` updates the session row in place instead of deleting and recreating it. `sid`, `session_started_at` (default `now()`, so existing sessions count from the migration) and `auth_time` carry through. Limits: idle 30 minutes and absolute 7 days by default; `REFRESH_TOKEN_TTL` drops from 720 h to 168 h. A tenant may set idle from 15 minutes to 24 hours, absolute from 1 hour to 30 days, and an optional session cap. Platform admins: idle 15 minutes, absolute 2 hours. **Activity:** one step runs in both forward-auth and `RevocationCheck`, so the service's own routes count. It writes `last_user_activity` to Redis, at most once a minute per `sid`. A failed write counts a metric and denies nothing. The key's TTL matches the idle limit, because `auth-redis` runs `noeviction` at 128 MB. If the key prefix needs an ACL change, that is a secret change under Authorization B. Requests the front end marks as background do not count; a client that omits the mark gains only time up to the absolute limit. A refresh is never activity: it reads the Redis value, stores it on the session row, and refuses once idle has passed. If the key is missing, the row's stored value decides, never the refresh time. A token with no `sid` (issued before deploy, impersonation, service) records nothing, and a pre-deploy session counts from its row. **Cap:** a sign-in over the cap succeeds and ends the least recently active session, notifies the user naming the device, and writes an audit event. A password reset ends every session, and a change ends every other session |
| E4 | New `POST /v1/user/password`: checks the current password, revokes other sessions. Minimum 8 with the existing upper, lower and digit rules. Maximum stays 72 bytes (bcrypt), and the error says bytes. History of the last 5, compared through `VerifyGate`. Breach check on every write: the Have I Been Pwned range API, the first 5 hex characters of the SHA-1 hash only, padded, through the dialer. If that API fails, an embedded common-password list decides and a metric counts it, so an outage never blocks a reset. Existing passwords keep working until changed |
| E5a | `Login` asks for a step when the user has any factor, not only TOTP. `MFAService.Disable` is refused while a WebAuthn key remains, until E5b's flag is on, so no new passkey-only user appears. WebAuthn registration keeps its TOTP check here. Recovery codes are issued at the first factor of either kind. **Passkey records:** per credential, AAGUID, backup-eligible and backed-up flags (backed-up updated at each assertion), transports, `created_at`, `last_used_at`, a user-chosen name. Attestation stays none and no credential is refused on these fields. **Platform admins:** a factor is required in the `GenerateTokenPair` funnel, so every mint path is covered. SSO sign-in is refused for a platform-admin account, because OD-5 lets an IdP stand in for a factor and that must never apply here. **Enrollment challenge:** a platform admin with no factor who passes the password check gets a single-use 5-minute challenge, not a token. It opens only the enrollment routes under `/v1/auth/mfa/`, and no JWT exists until enrollment and a verify succeed. Alerts: every platform-admin sign-in and factor change, and any platform admin below two factors. **Factor reset** by a tenant admin, or by a platform admin for a single-admin tenant: revokes sessions, notifies the user, refused for self, a platform admin and, for a tenant admin, a higher-clearance target. **Break-glass:** the owner runs `kubectl exec` of `/app/server admin-reset --user <email>` with the break-glass kubeconfig. It clears the target's factors, ends their sessions and writes the audit row in one transaction, so it changes nothing if the audit write fails. It prints a single-use temporary password, valid 15 minutes, to the owner's terminal only. The next sign-in gets a challenge that opens only a password change and factor enrollment. An alert fires from the audit row, so it does not depend on the command. This is a direct write: the owner records it within 24 hours (`AGENTS.md` Section 4). Agents never run it. **Step-up:** `auth_time` and `amr` on user tokens only. `RequireRecentAuth` (5 minutes, with the user's factor if they have one) on factor and passkey changes, password change, API-key create, and SSO, SCIM and SIEM settings |
| E5b | Behind a flag. `RegisterBegin`'s TOTP check goes, and so does E5a's `Disable` refusal. Passwordless: discoverable credentials with user verification required, under `/v1/auth/passkey/begin` and `/finish`, no email needed. Such a login needs no second step. Older credentials without user verification stay second-factor only. A user with a passkey may remove their password; the last passkey of such a user cannot be deleted. Email reset sets a new password only: a user with a factor still needs a recovery code or a factor reset |
| E6 | `GET /Users` and `/Groups` with paging and an allowlisted filter (`eq` on `userName`, `externalId`, `displayName`), `PUT`, `DELETE /Groups`, `ServiceProviderConfig`, `ResourceTypes`, `Schemas`, `externalId`. **PATCH:** the routes exist on main; extend `/Users` beyond `active` to the mapped attributes, in the forms Entra ID sends. Duplicate create returns 409 (it returns the existing user today). Tokens gain `expires_at` (at most 1 year) and `last_used_at`, and tenant admins can issue and revoke them. SCIM cannot write a group that holds an `is_system` role. **Breaker:** when deactivations in 15 minutes pass the larger of 10 users or 20% of the tenant's active users (tenant-configurable), further ones are queued. The client gets success, so it does not retry. The tenant admin and the platform owner are alerted. The tenant admin approves or discards the queue, with step-up and an audit event. Unanswered, the queue applies after 4 hours (at most 24 hours by tenant setting), because a held leaver keeps access and a deactivation is reversible |
| E7a | When `sso_required` is set, password and passkey login and password reset are refused, except up to two named break-glass users, who must hold a factor (the one tenant-side place a factor is a condition) |
| E7b | Tenant admins manage providers under `/v1/tenant/sso/*`, behind `TenantGuard`, `TenantAdminGuard`, `TenantScope` and the `sso` entitlement. The client secret is write-only. `sso_required` becomes settable. **Verified domains:** a random token per (tenant, domain), published as a DNS TXT record; a platform admin triggers the check, and `tenant_domains` is written only on a match, recording token, time and admin. The lookup uses the cluster resolver. Re-checked daily; a domain whose record disappears is flagged and stops granting just-in-time accounts. The table is globally unique and never holds the System tenant. Just-in-time accounts need an email on a verified domain. Home-realm lookup by email domain, under the G4 limiter. IdP group to tenant-role mapping: `is_system` and D98 roles and clearance are never mappable |
| E8 | **Pull:** `GET /v1/tenant/audit/export`, cursor-based NDJSON, under a tenant-bound bearer token class built like `scim_tokens` (the existing API keys have no verifier). **Push:** one HTTPS webhook per tenant under `/v1/tenant/audit/sink`: signed JSON batches through the dialer, at-least-once, each event with a stable ID, an optional customer bearer token, sealed and write-only. **Signing keys:** up to two per tenant; a new key signs at once, with its key ID in the header; the old key retires by the tenant admin or after 7 days; create and retire need step-up and are audited; keys are sealed and write-only. One worker per tenant at a time, on a Postgres advisory lock, outside the login path. Failures back off, alert and never drop rows; pull fills any gap. The cursor follows audit chain order, never time, so a row written late is not skipped |

### Tenant separation

- **New tables:** `tenant_isolation` compares `tenant_id` to `app.current_tenant_id`, with no `IS NULL` or empty-string branch, so an unset tenant returns no rows and writes are refused. A table that a platform admin must reach (`tenant_domains`, factor reset targets) adds the `platform_scope` policy in migration 035's exact form, which admits rows only under `app.platform_scope = 'all'`. New store code runs through the existing scoping: `store.InTenant`, which is transaction-local, or a scoped context under the `applyTenant` checkout hook. `rls_lint_integration_test.go` is extended to fail on a new policy with an `IS NULL` branch; its existing `rls-exempt` and `rls-platform-only` rules stay.
- **Lookups before the tenant is known:** migration 033's pattern: `SECURITY DEFINER`, owned by the migration runner, `definer_lookup` policy `FOR SELECT TO CURRENT_USER`, pinned `search_path`, EXECUTE for `auth_app` only, one key in, one tenant ID out, nothing else. The service then scopes to that tenant and re-reads under RLS. Email login, reset token, refresh token and SCIM token already exist there. New ones: passkey credential ID (E5b), home-realm domain (E7b), export token hash (E8). Tests: an unknown key returns nothing, and a mutation that widens the result fails.

## 2. Bypass tests

| Item | Test | Attack it stops |
| --- | --- | --- |
| E1 | `sso_state_other_browser_refused` | Login CSRF. OIDC redirect and SAML cross-site POST both covered, each with a positive control that a real browser-style request carries the cookie |
| E1 | `sso_disabled_provider_mid_login_refused` | A login started before a disable finishes after it |
| E1 | `sso_subject_mismatch_refused` | An IdP reassigns an email, and the new holder gets the old account |
| E1 | `sso_code_single_use`, `sso_code_pkce_required`, `sso_code_expires_60s`, `sso_return_url_not_allowlisted` | A code replayed, stolen from a URL or log, or used late; tokens sent to an attacker's URL |
| E1 | `sso_login_rate_limited`, `sso_discovery_cached` | Redis growth and IdP fetches driven by anonymous callers |
| E1 | `sso_provider_change_audited`, `trust_emails_alert_fires` | A provider change with no trace |
| E1 | `dialer_blocked_ranges` | SSRF to each blocked range, including node addresses, the metadata address and IPv6 mapped forms; a redirect to one; a DNS answer that changes between lookup and connect. Run for discovery, JWKS, SAML metadata, the breach client and the webhook |
| E1 | `dialer_only_client_check` | A new outbound client bypassing the dialer fails CI |
| E2 | `public_route_forbidden_paths` | Each forbidden path with case, encoding and double-slash variants. Every router path not on the allowlist is probed from a list built from the router, so a new route starts unrouted |
| E2 | `route_entrypoint_pinned` | An auth path reachable on NodePort 32537 or any other entrypoint |
| E2 | `forwarded_for_each_port` | A forged `X-Forwarded-For` on the edge port from a non-Traefik peer, and on 8080 from anyone, moves no limiter or audit address |
| E2 | `edge_port_traefik_only` | Any other pod reaches the edge port |
| E2 | `traefik_forwarded_config_check` | `forwardedHeaders.trustedIPs` or `proxyProtocol` appears |
| E3 | `sid_survives_rotation`, `absolute_limit_survives_rotation`, `refresh_keeps_auth_time` | Endless life through rotation; refreshing to pass step-up |
| E3 | `idle_limit_refresh_only_client_ended` | A stolen refresh token refreshed on a timer stays alive |
| E3 | `activity_counted_on_own_routes` | A working user or platform admin on `/v1/user/*`, `/v1/tenant/*` or `/v1/admin/*` is ended as idle |
| E3 | `activity_key_lost_uses_stored_value` | A Redis restart extends a session |
| E3 | `session_cap_ends_least_active` | Concurrent logins passing the cap, races included; the wrong session ended; no notice |
| E3 | `platform_admin_limits_not_tenant_set` | A tenant setting loosens a platform admin's limits |
| E3 | `tenant_session_bounds_refused` | A limit outside the bounds, or idle above absolute |
| E3 | `password_change_ends_sessions` | A thief keeps a session after a change |
| E4 | `password_rules_every_write_path` | Change, reset, admin create, bulk import and invite activation, each with a breached password, a short one and a reused one |
| E4 | `change_password_wrong_current_throttled` | A stolen token used to guess the current password |
| E4 | `breach_check_sends_prefix_only` | Inspects the outbound request: 5 hex characters, padding on, no password or full hash, none in logs |
| E4 | `breach_api_down_uses_embedded_list` | An outage opens the check, or blocks a reset |
| E5a | `any_factor_is_required_at_login` | A user with only a passkey and a password skips the second step, which `TOTPEnabled` allows today |
| E5a | `disable_refused_with_webauthn` | Creating a passkey-only user before E5b |
| E5a | `no_factor_user_logs_in` | Positive control that MFA stays optional: a tenant user with no factor signs in, and no path forces enrollment |
| E5a | `platform_admin_no_token_without_factor` | `Login`, `Refresh`, MFA completion and an SSO callback each refuse, including a provider on the System tenant before E7b |
| E5a | `enrollment_challenge_scope` | The challenge used on another route, reused, used after 5 minutes, used for another user, or obtained by a tenant user |
| E5a | `platform_admin_below_two_alert` | The alert does not fire |
| E5a | `factor_reset_targets_refused` | Self, a platform admin, a higher-clearance target, another tenant |
| E5a | `break_glass_audit_atomic`, `break_glass_temp_password` | A failed audit write leaves a change; the password reused, used late, or logged |
| E5a | `break_glass_challenge_scope`, `break_glass_alert_from_row` | The challenge opens anything but a password change and enrollment; no alert |
| E5a | `stale_auth_time_refused` | Every `RequireRecentAuth` route, with a token older than 5 minutes |
| E5a | `recovery_code_paths` | A used code, another user's code. `VerifyTOTP` for a user with no TOTP fails |
| E5a | `exchange_token_claims_unchanged` | `sid`, `auth_time` or `amr` leak into exchange tokens and fail the D98 schema |
| E5a | `gate_signing_webauthn_user` | The HITL gate works with a key alone and stays single use |
| E5b | `passkey_requires_user_verification` | An assertion without the UV flag, and an older second-factor credential, at the passwordless route |
| E5b | `passkey_assertion_tampered_refused` | Wrong origin, wrong RP ID, replayed challenge, regressed sign counter, a challenge from another session |
| E5b | `passkey_inactive_refused` | A suspended user or tenant |
| E5b | `passkey_tenant_resolved_from_credential` | A credential resolves one tenant only; no answer reveals whether a user exists |
| E5b | `passkey_registration_needs_recent_auth` | A stolen access token adds an attacker's passkey. The user is notified. Checked against AUTH-D98-C finding PS25 |
| E5b | `last_way_in_kept`, `email_reset_does_not_skip_factor` | Removing the last way in; a mailbox thief signs in past a factor |
| E5b | `flag_off_refuses_passkey_routes` | Rollback to E5a leaves a live route |
| E6 | `scim_filter_allowlist` | Injection, or a filter outside the three `eq` forms |
| E6 | `scim_cross_tenant_ids_404`, `scim_rate_limited` | One tenant's token on another's IDs, and enumeration |
| E6 | `scim_system_role_group_refused` | Adding a user to a group that holds `tenant-admin`, by `PATCH`, `PUT` or `Create` |
| E6 | `scim_expired_token_refused`, `scim_put_cannot_set_password_or_roles` | Old tokens, and mass assignment |
| E6 | `scim_patch_forms` | Entra ID and Okta PATCH forms, and an unknown path refused |
| E6 | `breaker_holds_burst`, `breaker_small_tenant_not_tripped`, `breaker_time_limit_applies` | Mass deprovisioning; 2 leavers in a 5-user tenant held; a queue left forever |
| E6 | `breaker_counts_every_path`, `breaker_approval_needs_step_up` | A burst split across `DELETE`, `PATCH` and `PUT`; a stolen token approving a queue |
| E7a | `sso_required_local_paths_refused` | Password login, passkey login, reset request and confirm, and a reset token issued before the setting |
| E7a | `break_glass_needs_factor`, `same_email_two_tenants_policy` | Break-glass without a factor; the setting of the tenant the login resolves to is the one applied |
| E7a | `sso_required_not_settable_in_e7a` | An endpoint sets the column early |
| E7b | `tenant_sso_other_tenant_refused`, `secret_never_returned` | Cross-tenant provider writes, and client secret reads |
| E7b | `system_tenant_sso_refused` | A tenant admin path to a platform account |
| E7b | `domain_needs_txt_match`, `domain_unique_global`, `domain_tenant_admin_cannot_write` | A tenant claiming someone else's domain |
| E7b | `domain_record_removed_stops_jit` | A lapsed domain keeps granting accounts |
| E7b | `jit_foreign_domain_refused` | A rogue IdP creating `ceo@victim.example` in its own tenant, which misleads the `email` claim downstream |
| E7b | `sso_bind_privileged_refused` | A tenant admin adds an IdP and signs in as a higher-clearance user or another tenant admin. Accounts with a non-default clearance or a system role never bind by email; a platform admin links them |
| E7b | `group_map_reserved_refused`, `group_map_removal_revokes` | Mapping `is_system` or D98 roles; a removed group keeps its access |
| E7b | `realm_lookup_uniform` | Known and unknown domains answer in the same shape, under the limiter |
| E8 | `export_other_tenant_cursor_refused` | A cursor from tenant A used by tenant B |
| E8 | `export_token_purpose_bound`, `export_rate_limited`, `export_self_audited` | An export token on another route, a bulk drain, and an export with no trace |
| E8 | `sink_only_own_tenant_rows` | A sink receives another tenant's rows, under concurrent workers |
| E8 | `sink_no_row_skipped_or_lost` | A row chained late, a worker killed mid-batch, a restart, a 24-hour outage: every row arrives, duplicates carry the same ID |
| E8 | `sink_secret_never_returned`, `sink_signature_verifies`, `sink_key_rotation` | Reading a secret back; a forged batch; both keys valid during rotation, a retired key refused |
| E8 | `sink_outage_login_unaffected`, `sink_change_needs_recent_auth` | A hung SIEM slows login; a stolen token redirects a tenant's audit stream |
| All | `rollback_e5b_to_e5a`, `rollback_e7b_to_e7a` | Each split rollback keeps its control on real data |

## 3. Lifecycle of every new table

`AE-G8` runs over a list built from the migrations, so a new table cannot be forgotten: `sso_identities`, `tenant_domains`, `password_history`, SSO group mappings, export tokens, SIEM sinks, cursors and keys, the deactivation queue, and whatever else the build adds. `webauthn_credentials` joins the list, because E5b reads it before a tenant is known. E1 single-use codes and E3 activity live in Redis with a short TTL, so neither is a durable record.

| Check | Test |
| --- | --- |
| RLS | `new_tables_force_rls`, and per table `no_tenant_reads_nothing`, `no_tenant_writes_refused` |
| Lookups | `lookup_unknown_key_empty`, `lookup_returns_one_tenant_id` per function |
| Offboarding | `offboard_purges_new_tables`: the sink stops delivering before the tenant is purged |
| DSAR | `dsar_erases_personal_rows`: `password_history`, `sso_identities`, passkey credentials |
| Restore | `restore_tables_compared`: part of the restore test in `plan.md` |
| Audit | `new_admin_actions_audited`: each new write path writes one event, with the actor |

## 4. Lock-out recovery

| Situation | Way back |
| --- | --- |
| A tenant's IdP is down under `sso_required` | A named break-glass user signs in with a password or passkey and a factor, and turns the setting off |
| A user lost their passkey | Password with a recovery code, or email reset with a recovery code, or a factor reset |
| A user removed their password and lost their passkey | Email reset sets a password, then a recovery code or a factor reset completes the login. Email alone never gets past a factor |
| A tenant admin lost every factor | Another tenant admin resets them, or a platform admin for a single-admin tenant, audited |
| A platform admin lost a factor | Their second factor, then re-enroll. An alert fires while below two |
| A platform admin lost every factor | Recovery codes, then the owner's break-glass reset |
| A SCIM client deactivated many users | The breaker holds the burst, the tenant discards the queue and revokes the token, and already-deactivated users are reactivated. Soft delete only, so nothing is lost |
| A SIEM stays down | Delivery backs off and alerts, rows stay in `audit_logs`, and pull fills the gap |
