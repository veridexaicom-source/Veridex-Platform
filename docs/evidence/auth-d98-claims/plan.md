# Auth Service D98 claims (Tier A short plan)

| Field | Value |
| --- | --- |
| Plan | `AUTH-D98`, revision 2, `DRAFT`. This plan authorizes nothing |
| Tier | A (lean operating guide Section 2A): authentication, role issuance, token lifetime, revocation, and an `AGENTS.md` Section 12 trigger (auth) |
| Author | Planner session `97954d89-50f7-489e-b094-a30ebf436a60`, Claude Opus 5.5, 2026-10-26, on `origin/main` `802d1866` |
| Unit | An additive change to unit 51 (Auth Service, `services/auth-service`). It unblocks ingestion phase IS-1 (D16, D100) |
| Contract | `schemas/ingestion/auth-claims/v1/` (ingestion D98). It relies on the `scan-exception-approver` rule of ingestion v0.15, approved 2026-10-26 (PR 754; ledger rows O134 and O135) |
| Revision 2 | Fixes the plan-review findings PR1 to PR9 and PS1 to PS10 (`plan-review-*-pass1-2026-10-26.md`) |

## What changes and why

Ingestion trusts only the D98 claims. Today's access tokens carry `sub`, `tenant_id`, `email`, `roles`, `scopes`, `pii_clearance`, `iat`, `exp`, `jti`, `iss` and `aud`; impersonation tokens also carry `actor_user_id` and `impersonation_session_id` (`VERIFIED`, `internal/service/token_service.go`). None of them carries `clearance_level`, `max_assignable_level`, `actor_type`, `revocation_epoch` or `model_locality`. Departments (one `department_id` per user) are returned only by the internal principal endpoint. Access tokens live 15 minutes; the approved D6 maximum revocation lag is 5 minutes.

| Item | Change |
| --- | --- |
| C1 Clearance | Two per-user fields: `clearance_level` (five levels) and `max_assignable_level`, kept apart from `pii_clearance`. Both are set only through a dedicated tenant-admin endpoint, never through `UpdateUser` or the user profile (PS5). Both default to `public` for new and existing users (OD-1). A tenant admin can never grant a level above their own, and nobody can grant `executive_only` until the second human approver is onboarded (access-model decisions 2, 3) |
| C2 Departments | `department_ids` (0 or 1 entries) in the ingestion token |
| C3 Principals | `actor_type` is `user`, `service` or `agent`, set when the principal is created and never changed afterwards. A service's clearance is `public` with no departments, unless a Git-pinned per-service allow-list names a level and the tenants it serves (PS8). An agent is a principal kind created only by the platform owner (OD-2), with `model_locality` (`in_cluster` or `external`) that never changes. An external agent never exceeds `internal` |
| C4 Revocation | A per-subject `revocation_epoch` in Postgres. It rises in the same transaction as every write that lowers access: the clearance endpoint, a department change on any path (tenant-admin `UpdateUser`, admin user update, SCIM), a role removal (user, group or system), user deactivation or deletion, SCIM deprovision, and tenant suspension (`revokeTenantAccessTx`, one rise per affected user) (PR7, PS5). Each rise writes an `auth.revocation.v1` event to an outbox in the `auth` database (`packages/go/outbox`, with a relay). Delivery is at least once, and consumers drop duplicates by `event_id` (PS7). Only auth-service publishes the subject: it gets its own NATS user, the shared `gate14` user is denied it, and the stream is declared in Git with retention of at least 7 days |
| C5 Exchange | A token-exchange endpoint (RFC 8693) mints tokens for the audience `ingestion` only. At exchange it reads clearance, departments, roles and status fresh from Postgres; it never uses Redis for an access decision (PR5). It refuses the request when any of these holds: the subject token is cut off under migration 041 (it fails closed if the cutoffs are not loaded, D17); the user or tenant is not active; the subject token is an impersonation, service or ingestion token (PR6, PS6, PS9). The new `exp` is at most `iat + 300` and never later than the subject token's `exp` |
| C6 Delegation | An agent or service acting for a user presents its own verified token as the RFC 8693 `actor_token`, and `act` is built only from verified tokens, never from request fields. The chain is at most two deep. Effective clearance and departments are the minimum, or the intersection, over every principal in the chain. Any external agent in the chain caps it at `internal`. A delegated token carries no approver role (PS1) |
| C7 Roles | Approver roles are issued only from role rows owned by the system tenant, matched by role ID, never by name. Create and Update both reserve every D98 role name plus `superadmin` and `tenant-admin` (PS2). `scan-exception-approver` and `break-glass-approver` are granted only by the platform owner: one named user ID pinned in Git, with an MFA step-up on each grant, never an agent or a service (PS3). Who grants `classification-approver` is OD-4. `department-admin` is granted by a tenant admin. Every role-write path is gated: tenant-admin user update, admin user and group role add, SCIM, and role rename |
| C8 Contract | An additive v1 amendment to the D98 claims schema (v1 has no consumer yet). It adds `aud` (required, const `ingestion`), `jti` (required) and an optional `act` chain, and adds `scan-exception-approver` to `roles`. The agent and delegated-token exclusions cover every approver role. New negative fixtures are added, and IS-0 EG4 is re-run (PR2, PS10). The ingestion token carries exactly these claims: `iss`, `sub`, `tenant_id`, `aud`, `jti`, `iat`, `exp`, `actor_type`, `clearance_level`, `max_assignable_level`, `department_ids`, `roles` (D98 names only), `revocation_epoch`, plus `model_locality` for agents and `act` when delegated. No `email`, `scopes`, `pii_clearance` or group IDs |

## Left out

- Ingestion's own checks: D16, D100 and D102, built in IS-1 and later.
- Eyes-only revocation, which ingestion owns.
- The 15-minute TTL for other audiences.
- ForwardAuth headers. Ingestion verifies the JWT itself.
- The signing key and JWKS, which are unchanged.
- Any deployment.
- The pre-existing `superadmin` rename hole found by this review: it is reported for its own fix, and C7 only prevents the D98 names from repeating it.

## Assets and trust boundaries

**Assets:**
- user clearance, department and role data in the `auth` database (tenant data);
- the platform-owner pin;
- the token issuance and exchange path;
- the revocation epoch, its outbox, its relay, and the auth-service NATS credential (a new secret, SOPS).

**Boundaries:**
- tenant admin to the admin API;
- a client, agent or service to the exchange endpoint;
- auth-service to NATS;
- NATS to ingestion;
- the Auth Service to ingestion (token claims).

## Abuse cases and named bypass tests

Each test must pass with 0 accepted (or 100% where a rate is named).

- **Self-service:** `clearance_self_set` (a user sets their own clearance, department or role); `admin_update_new_fields` (a new field set through `UpdateUser`).
- **Role escalation:** `role_rename_to_approver`, `role_create_reserved_name`, `approver_role_grant` (by a tenant admin or a plain superadmin, on every role-write path), `owner_grant_needs_mfa`.
- **Clearance:** `clearance_above_granter`, `executive_only_grant_blocked`.
- **Agents and delegation:** `agent_caps`, `external_agent_in_chain`, `delegated_clearance_min`, `act_forged_actor`, `act_chain_complete`, `delegated_no_role`.
- **Exchange:** `exchange_after_revocation`, `exchange_after_lowering` (the new token carries the lowered value), `exchange_after_logout`, `exchange_impersonation`, `exchange_service_token`, `reexchange_refused`, `exchange_cross_tenant`, `ingestion_ttl_cap`, `actor_type_spoof`.
- **Revocation:** `epoch_monotonic`, with one case per write path in C4; `dept_move_epoch`; `revocation_event_atomic` (kill points before and after commit, 1 or more deliveries, no loss); `forged_publish_denied` (`gate14` publishing the subject is refused).
- **Tenancy:** `rls_new_columns`, 0 cross-tenant rows through the runtime role.

## Section 12 view

- **Current state:** unit 51 is closed Verified. The live image and schema version are read at build start, with a standing read. Migrations end at 041.
- **Blast radius:** every login, every role-admin action and NATS permissions for the APP account. The change is additive, so existing tokens and audiences are unchanged. Migrations are expand-only.
- **Failure modes:**
  - A migration fails: the previous image ignores the new columns.
  - The outbox or NATS is down: the epoch still rises in Postgres, exchange reads it fresh, and the 300-second cap bounds staleness.
  - Exchange fails: no token is issued (fail closed).
  - The cutoffs are not loaded: exchange refuses.
- **Validation:** unit tests; integration tests against a production-equivalent Postgres 16 with owner and `auth_app` roles (`NOSUPERUSER NOBYPASSRLS`, as in `.github/workflows/auth-service.yml`); every bypass test above; and a mutation test for each protected gate.

## Recovery test (stateful)

A PITR restore of `auth` can lose lowerings made after the restore point (PR1, PS4). The rule after any restore:
- The exchange endpoint stays closed (fail closed).
- auth-service replays every `auth.revocation.v1` event newer than the restore point from JetStream, re-applies each lowering, and sets every subject's epoch above the highest epoch in the stream.
- It reopens only when the replay is complete and at least 300 seconds have passed since the restore began, so no token issued before the restore is still valid.
- If the stream cannot cover the gap, exchange stays closed until the owner decides.

The component under test is auth-service's exchange restore gate. Test `restore_replays_lowering`, in an isolated runtime:
1. Lower a user's clearance, then back up.
2. Lower it again, then restore.
3. Exchange.

Pass: the token carries the second, lowered value, and exchange is refused until the gate opens.

`auth` keeps one restore mechanism (CNPG PITR); JetStream is the source of the replay, not a second restore of the same data.

## Rollback

- Every migration is expand-only, and released migrations are never reversed (no `migrate -down`).
- A Git-only config flag turns exchange off. Ingestion does not consume these claims until IS-1.
- The NATS permission change is reverted in Git.
- A reverted image ignores the new columns.

## Protected gates (2A.4)

| Gate | Assertion | Threshold |
| --- | --- | --- |
| AD-G1 | Roles and clearance are issued only as C1, C3 and C7 say, on every write path | 0 wrong grants across the role-escalation and clearance tests |
| AD-G2 | Ingestion tokens carry exactly the C8 claims, valid against the amended D98 v1, and live 300 seconds at most | 100% schema-valid; 0 over 300 s; 0 spoofs |
| AD-G3 | Exchange and delegation refuse every case in C5 and C6 | 0 tokens across the exchange and delegation tests |
| AD-G4 | Revocation is durable, complete and only from auth-service | Every write path raises the epoch; 0 lost events; `forged_publish_denied` passes |
| AD-G5 | Tenant isolation on the new data | `rls_new_columns`: 0 rows |
| AD-G6 | A restore never revives a lowered clearance | `restore_replays_lowering` passes |
| EG4 (IS-0) | The amended D98 schema validates, and the negative fixtures fail | Re-run passes |

Each protected gate needs a specification owner (the owner, through approving this plan), a gate-test implementer independent of the builder, and an approver independent of both. The builder never writes these gate tests.

## Owner decisions and authorizations

- **OD-1:** the default clearance for existing users. Recommended: `public`, so nobody gains access by default.
- **OD-2:** build the `agent` principal kind now, created only by the platform owner. Recommended: now.
- **OD-3:** meet the 5-minute lag with 300-second ingestion tokens through exchange (recommended), or cut `TOKEN_TTL` for everyone.
- **OD-4:** who grants `classification-approver`. Options: the platform owner only, until access-model open item 14 (the tenant-side approver split) is decided; or a tenant admin. Recommended: the platform owner only, because a tenant admin granting approvers to their own tenant defeats separation of duties.
- **OD-5:** the platform-owner identity. You confirm which user ID is pinned in Git.
- **Authorization 1 (Section 12, before authoring):** write and test C1 to C8 in `services/auth-service`, its migrations, `schemas/ingestion/auth-claims/v1/`, the NATS permission and stream manifests in Git, and the tests, locally and in CI only. No cluster write, no secret read.
- **Authorization 2 (later):** deploy. That covers the Argo CD sync of the new image, the migrations to the live `auth` database, the outbox relay, the NATS user and permissions, and the new SOPS secret. It needs its own message, naming the commands, the identity and an expiry.
