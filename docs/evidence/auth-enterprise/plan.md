# Auth Service enterprise identity (Tier A short plan)

| Field | Value |
| --- | --- |
| Plan | `AUTH-ENT-1`, revision 4, `DRAFT`. This plan authorizes nothing. `plan-annex.md` is part of this plan: it holds the item design, bypass tests and lifecycle checks |
| Tier | A (lean operating guide Section 2A): authentication, sessions, passkeys, tenant isolation, network policy and a public route, all `AGENTS.md` Section 12 triggers. Each pull request is outside the app lane (guide 2B.2: new tables need grants and it changes login controls), unless both reviewers say otherwise for that pull request |
| Author | Planner function, session `7a8bebb8-c028-4d40-98b9-7961ea4a9536`, Claude Opus 5.5, 2026-10-30, on `origin/main` `9ff53666`. Revision 3 came from a separate session, supplied by the owner. Revision 4 adopts it and corrects it against the code |
| Unit | Additive change to unit 51 (Auth Service). No new stack component (`AGENTS.md` Section 6). Authentik runs only inside CI as a test IdP and is never deployed |
| Depends on | PR 764 (AUTH-ROLE-1) merged, then the AUTH-ROLE-1 and AUTH-D98 deploy. Migrations start after whatever main holds at build (045 or later, since PR 764 adds 044). The public login routes belong to unit 98's external-route gate, and E2 coordinates with it |

## Revision 4 changes to revision 3

| Ref | Correction |
| --- | --- |
| F-09 | Tokens carry no session ID and rotation recreates the session row, so E3 adds a stable `sid`. Activity is recorded on the auth service's own routes as well as forward-auth |
| OD-1 | A factor requirement needs a way to enroll without a token, so a single-use challenge is added. `S1` runs before deploy. "Two each" now reads: at least two registered factors of any kind |
| F-02 | `MFAService.Disable` leaves WebAuthn keys, so passkey-only users can exist today. E5a closes that, and `S2` counts them |
| F-18, F-19 | Rewritten to fit `store/db.go`, `platform_scope` and migration 033. The dedicated definer role is dropped: 033's reviewed pattern stays. The RLS lint test is extended, not replaced |
| F-20 | The two-port code is added to Authorization A |
| CI | `.github/` and `scripts/check-*` changes get their own authorization |
| F-17 | Real binary path. The alert comes from the audit row. The Section 4 record is required |
| F-01 | The limit stays 72 bytes, which meets 64 characters for ASCII only |
| F-11 | Threshold is the larger of the two numbers. A held deactivation has a time limit |
| F-08 | PATCH routes exist; E6 extends them |
| Other | Item design moved to the annex for length. Okta org identifier removed. More ledger rows listed |

## What changes and why

`VERIFIED` on `origin/main` `9ff53666`: a customer cannot use this service today. Nothing routes the public internet to it: `api.veridexeai.com` has no route, `app.veridexeai.com` is still proposed, and no front end exists on main (`apps/` holds only `site`). The network policy has no egress on 443, so OIDC discovery cannot reach a real IdP. No sign-in through a real IdP has ever been done. `docs/architecture/oidc-sso.md` gaps G1, G2, G4, G5, G6, G8, G9 and G10 are still open in the code.

**Edge** (`VERIFIED` in the repo, live state `UNKNOWN`): ServiceLB is disabled, and Traefik takes 80 and 443 on host ports through entrypoints `web` and `publicsecure`. `TRUSTED_PROXY_CIDRS` is the whole pod network. NodePort 32537 is Traefik's `websecure` entrypoint and must never carry auth routes.

**MFA stays optional for every tenant user.** No tenant policy, forced enrollment or grace period exists. A user who turns on a factor must use it. Step-up applies to everyone. The one standing exception is platform admins, who must hold a factor (OD-1).

| Item | Change (design in annex section 1) |
| --- | --- |
| E1 SSO hardening and dialer | Closes G2, G4, G5, G6, G8, G9 and G10; PKCE-bound 60-second code; one outbound dialer, enforced by a CI check |
| E2 Public path | Exact-path `IngressRoute` on `publicsecure` only, DNS, egress to `world:443`, an edge port for Traefik alone. Live only after E1 is deployed |
| E3 Sessions | Stable `sid`, idle 30 minutes and absolute 7 days by default, tenant bounds, session cap, shorter limits for platform admins |
| E4 Passwords | Change-password endpoint, minimum 8, history of 5, breach check on every write |
| E5a Any-factor login | Login asks for any factor, recovery codes for either kind, platform-admin factor rule, factor reset, break-glass reset, step-up, passkey records |
| E5b Passkeys | Behind a flag: passkeys without TOTP, passwordless sign-in, optional password removal |
| E6 SCIM | List, filter, PUT, extended PATCH, group delete, discovery, token expiry, deactivation breaker |
| E7a `sso_required` enforcement | Ships before any endpoint can set the column |
| E7b Tenant SSO | Self-service providers, DNS-verified domains, home-realm lookup, group-to-role mapping |
| E8 Audit to SIEM | Pull export and a signed webhook with two-key rotation |

**Order:** the table's order. E2 follows E1, because it exposes the routes E1 hardens. E4 and E8 use the E1 dialer. E7a follows E5a, because break-glass users need a factor. Each is one pull request, or a few if a reviewer asks, and each deploys through its own owner-merged deploy pull request.

## Left out

- A front end. E1's production redirect, reset links and the WebAuthn origin all need `app.veridexeai.com`. `WEBAUTHN_RPID` is already `veridexeai.com`, so passkeys survive that move. A test sign-in page closes EG2 and EG3 sooner; EG5 waits for the front end.
- Mandatory MFA for tenant users, a tenant MFA policy, and hardware security keys for anyone. Passkey records keep a later "hardware keys only" policy possible.
- Native Splunk HEC, Datadog and Sentinel formats. Password expiry. A breach check at login.
- Replacing the service with Authentik, Clerk or Keycloak.
- Plans AUTH-D98-B and AUTH-D98-C, a KMS or HSM, Redis HA, SLOs, load tests, a pen test, compliance work. The Auth threat model is written with E1, in this folder.
- `tenant_admin_settings.sso_enabled` and `sso_config`: nothing but the settings endpoint reads them (`ASSUMED` until build). They stay, and E7 uses new columns.
- NodePort 32537 exposure itself (already in `docs/security/open-remediation-register.md`).

## Assets and trust boundaries

Assets: credentials and factors, sessions, tenant membership and roles, SSO and SIEM secrets and signing keys, SCIM and export tokens, domain verification tokens, the deactivation queue, audit rows. New or widened boundaries: public internet to Traefik to the edge port; auth-service to customer IdPs, customer SIEMs and the breach API; tenant admin to outbound URLs, a new trust in tenant-supplied addresses and assertions; customer directory to SCIM; owner terminal to the break-glass command.

## Section 12 view

- **Current state:** read at each build start with standing reads. The live cluster could not be read on 2026-10-30 (tunnel down). Git pins an image of 2026-10-06 code.
- **Blast radius:** every login, refresh and token, and the first public exposure of this service. Users sign in again more often.
- **Failure modes:** an IdP outage under `sso_required` stops a tenant's sign-ins; a user loses every way in; a platform admin is locked out; a bad IdP mapping or SCIM client deprovisions many users; a held deactivation leaves a leaver active; the route exposes an unintended path or entrypoint; the egress rule is used for SSRF; a limiter trusts a spoofed client IP; a SIEM outage builds a backlog; new tables miss purge, erasure or restore; a policy leaks with no tenant set; a pre-tenant lookup returns too much.
- **Validation:** Section 11 order. Integration tests as `auth_app` under FORCE RLS on the production schema, each annex test, and a mutation test per protected gate. E2 also needs a rendered-route test and a live probe of each forbidden path.
- **Pre-deploy counts (tenant-data reads, each under its own authorization, numbers only):** `S1`, before E5a: platform-admin accounts with no factor, which must be 0 or each admin enrolls first. `S2`, before E5a: users with a WebAuthn key and no TOTP, because their login changes.

## Recovery test (stateful)

Every new table joins the `auth` restore check (G14-AR table list and `docs/runbooks/auth-restore.md`). The restore test re-runs after E8, with the new tables compared to the source and `auth_app` access confirmed. `auth` keeps one restore mechanism (CNPG PITR). Each migration is tested up, down and up. Since an earlier restore can undo a later access change (row O139), the runbook gains a review of `tenant_domains`, `sso_identities`, passkey credentials, tenant settings and token rows. A restored SIEM cursor re-sends events rather than skipping them. The runbook also gains the break-glass procedure, owner only.

## Rollback

Migrations are expand-only. Roll back by reverting the image digest through Git. Never `migrate -down` a released migration. E2 rolls back by reverting the route, DNS and policy. Tenant controls default off. The E3 limits and E4 rules apply at deploy and lock nobody out, since a session just ends at its limit. The platform-admin factor rule also applies at deploy, so it needs `S1` first.

- **E5b to E5a:** safe. E5a checks every factor. Users who removed their password are stranded while E5b is off; they use email reset with a recovery code, or a factor reset.
- **E5a to the pre-plan image:** the old image checks TOTP only, so every user in `S2` signs in with a password alone again, and the platform-admin rule goes. This needs the owner's decision.
- **E7b to E7a:** safe. E7a keeps enforcing.
- **E7a to the pre-plan image:** `sso_required` stops being enforced with no error. The rollback record lists those tenants, and the owner decides.

## Protected gates (2A.4)

| Gate | Assertion | Threshold |
| --- | --- | --- |
| AE-G1 | SSO: no sign-in without bound state, on a disabled provider, by a reassigned email, or by an unverified domain; no auto-bind to a privileged account; no code exchange without the matching PKCE verifier or after 60 seconds | 0 accepted; positive controls pass |
| AE-G2 | Public path: forbidden paths and other entrypoints unreachable; the dialer reaches no non-public address; spoofed `X-Forwarded-For` moves no limiter or audit address on either port; only Traefik reaches the edge port | 0 reached |
| AE-G3 | Sessions: no refresh past the absolute or idle limit; a refresh is never activity; `sid`, `auth_time` and `session_started_at` survive rotation; the cap ends the least recently active session | 0 accepted |
| AE-G4 | Passwords: the rules hold on every write path; only the hash prefix leaves the service | 0 accepted |
| AE-G5 | Passkeys and step-up: no login without user verification, a valid assertion and an active user and tenant; a user with any factor always steps through it; no stale `auth_time` passes; no credential answers for another tenant; no platform-admin token without a factor; the enrollment challenge opens nothing else; break-glass changes nothing unless its audit row commits, and its temporary password is single use and expires | 0 accepted |
| AE-G6 | SCIM and export: no cross-tenant read or write, no write to an `is_system` group, no expired or revoked token accepted; a burst above the threshold leaves users active until approval or the time limit | 0 accepted |
| AE-G7 | Tenant SSO: `sso_required` has no local path but break-glass; mapping grants no reserved role or clearance; no `tenant_domains` row without a matching TXT record; a removed record stops just-in-time accounts | 0 accepted |
| AE-G8 | Lifecycle and separation: every new table passes annex section 2, and every pre-tenant lookup returns one tenant ID at most | 100% of tables and functions |

Each gate needs the three roles of 2A.4, with row O141 for the implementer.

**Live proof:** EG1 route and forbidden-path probes including NodePort 32537, and the two-account client-IP test (annex section 1, E2). EG2 a real OIDC and a real SAML sign-in, each against Okta and Entra ID, through the test sign-in page until a front end exists. EG3 a SCIM provision and deprovision from both. EG4 the restore test. EG5 a real passkey on a real device, which waits for the front end. EG6 delivery to a real SIEM collector. CI runs SSO and SCIM regression against Authentik on every pull request, which is no substitute for EG2 or EG3. Maturity stays unclaimed until these exist. OIDC stays not Verified until EG2, and passkeys until EG5.

## Owner decisions and authorizations

Decisions as stated in revision 3, which the owner supplied on 2026-10-30. Each is quoted from the owner's typed message in the pull request (guide 2.2). A file does not stand in for that.

| Decision | Status |
| --- | --- |
| OD-1 | Amended. No tenant user must hold a second factor. Platform admins must hold one, passkey preferred, authenticator app accepted, and should register at least two; idle 15 minutes and absolute 2 hours; alerts on sign-in, on factor change and while below two; recovery by break-glass. No hardware keys. A stolen password can enroll a factor on a factor-less platform admin account, which is why `S1` must be 0. Ledger row |
| OD-2 | Accepted: "trust this IdP's emails" (G10), platform admin only, with an audit event and an alert when turned on |
| OD-3 | Accepted: egress to `world:443`, with the dialer and its CI check as the control. Ledger row |
| OD-4 | Accepted: send a 5-character SHA-1 prefix to Have I Been Pwned. Ledger row |
| OD-5 | Accepted: no platform MFA after an SSO login; the IdP's `amr` and `acr` are recorded on the token. Ledger row |
| OD-6 | Accepted, amended. Authentik inside CI only. Okta Integrator Free org, kept active by a monthly CI sign-in. Entra ID 30-day trial when E6 and E7 are ready. An open-source SIEM collector outside the cluster when E8 is ready. The owner holds all admin credentials, CI gets scoped tokens as secrets, and agents create no accounts |
| OD-7 | Accepted exception: minimum 8 with upper, lower and digit, against NIST SP 800-63B-4 on single-factor length (15) and composition. The 72-byte limit stays, so a multi-byte password can be shorter than 64 characters. Compensating controls: breach check on every write, history of 5, login rate limits, the 7-day absolute session. Review trigger: a contract or audit requiring alignment. Ledger row |
| F-13 | Accepted low risk: home-realm domain enumeration, rate limited. Ledger row |

- **Authorization A (Section 12, before authoring):** E1, E3, E4, E5a, E5b, E6, E7a, E7b and E8, the two-port listener code of E2, and the test sign-in page source, in `services/auth-service`, local and CI only. No cluster writes and no secret reads.
- **Authorization B:** authoring and merging the E2 manifests (`IngressRoute`, DNS, egress policy, edge-port policy, Deployment and Service ports), the `REFRESH_TOKEN_TTL` change, and any `auth-redis` ACL change.
- **Authorization CI:** the workflow, Authentik job, CI secrets and `scripts/check-*` changes. The owner's OK before any push that touches `.github/` (`AGENTS.md` Section 12), and the owner merges.
- **Authorization C (per action):** each deploy, `S1`, `S2`, each live test, the test sign-in host and its allowlist entry, and new test fixtures (row O20 allows them only for unit 51's tests), each in its own message.

## Open actions before Authorization A

1. Two fresh plan reviews on one commit, then the owner's approval by SHA (guide 2A.2, 2A.3).
2. Ledger rows above.
3. Okta org: admin MFA on; confirm SAML, OIDC and SCIM provisioning are available; 2 or 3 test users and a group.
