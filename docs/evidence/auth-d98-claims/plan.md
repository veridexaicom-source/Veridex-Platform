# Auth Service D98 claims (Tier A short plan)

| Field | Value |
| --- | --- |
| Plan | `AUTH-D98`, revision 3, `DRAFT`. This plan authorizes nothing. The lists of write paths, bypass tests and the restore procedure are in `plan-annex.md`, which is part of this plan |
| Tier | A (lean operating guide Section 2A): authentication, role issuance, token lifetime, revocation, NATS permissions, and an `AGENTS.md` Section 12 trigger (auth) |
| Author | Planner session `97954d89-50f7-489e-b094-a30ebf436a60`, Claude Opus 5.5, 2026-10-26, on `origin/main` `802d1866` |
| Unit | An additive change to unit 51 (Auth Service, `services/auth-service`). It unblocks ingestion phase IS-1 (D16, D100) |
| Contract | `schemas/ingestion/auth-claims/v1/` (ingestion D98). It relies on the `scan-exception-approver` rule of ingestion plan v0.15, approved 2026-10-25 (PR 752, ledger rows O134 to O137). The amended records were approved 2026-10-26 (PR 754) |
| Revisions | 2 fixed PR1 to PR9 and PS1 to PS10. 3 fixes PR10 to PR18 and PS11 to PS15, on the owner's typed reason of 2026-10-26 (PR 757 comment) |

## What changes and why

Ingestion trusts only the D98 claims. Today's access tokens carry `sub`, `tenant_id`, `email`, `roles`, `scopes`, `pii_clearance`, `group_ids`, `iat`, `exp`, `jti`, `iss` and `aud`. Impersonation tokens also carry `actor_user_id` and `impersonation_session_id` (`VERIFIED`, `internal/service/token_service.go`). None of them carries `clearance_level`, `max_assignable_level`, `actor_type`, `revocation_epoch` or `model_locality`. Departments (one per user) are returned only by the internal principal endpoint. Access tokens live 15 minutes, and the approved D6 maximum revocation lag is 5 minutes.

| Item | Change |
| --- | --- |
| C1 Clearance | Per-user `clearance_level` and `max_assignable_level` (always at or below `clearance_level`), kept apart from `pii_clearance`. They are set only through a dedicated tenant-admin endpoint, never through `UpdateUser` or the user profile. Both default to `public` (OD-1). A tenant admin never grants a level above their own. `executive_only` stays ungrantable until the second human approver is onboarded |
| C2 Departments | `department_ids` (0 or 1 entries) in the ingestion token |
| C3 Principals | `actor_type` is set at creation and never changes. Services get `public` and no departments unless the privileged-principals file (C9) names a level and tenants. Agents are created only by the platform owner, with a `model_locality` that never changes. An external agent never exceeds `internal`. An agent authenticates with workload identity (in cluster) or with a client credential issued by the platform owner (external) |
| C4 Revocation | A per-subject `revocation_epoch` in Postgres. It rises in the same transaction as every write that lowers access (the list is in annex section 1). Each rise writes an `auth.revocation.v1` event to an outbox in the `auth` database, sent by a relay. A lowering is acknowledged to the admin only after its event is in JetStream; otherwise the change reports "pending" and keeps retrying. Delivery is at least once, and consumers drop duplicates by `event_id`. Only auth-service may publish on the subject or change the stream: its own NATS user publishes, and every other user is denied publish and the stream's purge, delete, message-delete and update API. The `gate14` user gets an allow-list (PS15) |
| C5 Exchange | An RFC 8693 endpoint mints tokens for the audience `ingestion` only. It reads clearance, departments, roles and status fresh from Postgres, never from Redis. It refuses an impersonation, service or ingestion subject token, a subject cut off under migration 041 (fail closed if the cutoffs are not loaded), and an inactive user or tenant. The new `exp` is at most `iat + 300` and never later than the subject token's `exp`. It is closed while the restore gate (C10) is closed |
| C6 Delegation | `act` is built only from a verified `actor_token`. That token must belong to an agent or a service, never to a user and never be an impersonation or ingestion token. The actor's tenant must equal the subject's tenant, and the actor needs an act-for grant for that tenant. The platform owner creates act-for grants for agents; the C9 file sets them for services (PS13). The chain is at most two deep. Effective clearance and departments are the minimum or intersection over the chain, and an external agent caps it at `internal`. A delegated token carries no approver role |
| C7 Roles | Approver roles come only from role rows owned by the system tenant, matched by ID. Create and Update reserve every D98 role name, `superadmin` and `tenant-admin`. Only the platform owner grants `scan-exception-approver` and `break-glass-approver`, and a fresh MFA assertion (WebAuthn or TOTP) in the grant request itself is required. That assertion is new work; only login MFA exists today. The grant path refuses impersonation, service, agent and delegated tokens (PS12). OD-4 decides who grants `classification-approver`. A tenant admin grants `department-admin`. Every role-write path is gated (annex section 1) |
| C8 Contract | An additive v1 amendment to both D98 schemas, which have no consumer yet. Claims: `aud` (required, const `ingestion`), `jti` (required), an optional `act`, `scan-exception-approver` in `roles`, and the agent and delegated exclusions covering every approver role. Revocation: a new kind `role_removed`; every write path maps to a named kind (annex section 1) (PR12). Negative fixtures are added, and IS-0 EG4 is re-run. The ingestion token carries exactly `iss`, `sub`, `tenant_id`, `aud`, `jti`, `iat`, `exp`, `actor_type`, `clearance_level`, `max_assignable_level`, `department_ids`, `roles` (D98 names only), `revocation_epoch`, plus `model_locality` for agents and `act` when delegated |
| C9 Privileged-principals file | One file in Git holds the platform-owner user ID (OD-5), the per-service clearance allow-list and the service act-for grants. The build adds it to CODEOWNERS and proposes a ledger row that puts it on the owner-only merge list (rows O89 and O121), so agents cannot change it (PR17, PS12) |
| C10 Restore gate | At every startup, auth-service compares a restore marker and its highest epoch with the revocation stream. The marker is the database's system identifier and timeline, stored in a table. If the marker changed, the stream is ahead, or the stream cannot be read, exchange stays closed and the replay runs (annex section 2) (PR11, PS14). A replay sets every subject named in an event after the restore point to the most restrictive state: `public`, no departments and no approver roles, until an admin resets it (PR10, PS11) |

## Left out

- Ingestion's own checks (D16, D100, D102).
- Eyes-only revocation, which ingestion owns.
- The 15-minute TTL for other audiences.
- ForwardAuth headers.
- The signing key and JWKS.
- Any deployment.
- The pre-existing `superadmin` rename hole on main, which has its own fix.

## Assets and trust boundaries

**Assets:**
- clearance, department and role data in the `auth` database (tenant data);
- the privileged-principals file;
- the exchange path;
- the revocation epoch, the outbox, the relay and the stream;
- the new auth-service NATS credential (SOPS).

**Boundaries:**
- tenant admin to the admin API;
- the platform owner to the grant path;
- a client, agent or service to the exchange endpoint;
- auth-service to NATS;
- NATS to ingestion;
- the Auth Service to ingestion.

## Abuse cases and bypass tests

The named tests and their thresholds are in annex section 3. Every case must be refused (0 accepted), or meet the rate named there. They cover self-service, role escalation, the owner pin and the grant path, clearance limits, agents and delegation (including cross-tenant actors), every exchange refusal, revocation on every write path, forged publishing and stream purge, tenancy, and the restore gate.

## Section 12 view

- **Current state:** unit 51 is closed Verified. The live image and schema are read at build start, with a standing read. Migrations end at 041.
- **Blast radius:**
  - every login and role-admin action;
  - NATS permissions for every APP-account user: the `gate14` allow-list can break a consumer that relies on a missing permission.
  - The change is additive, so existing tokens and audiences are unchanged.
- **Failure modes:**
  - A migration fails: the previous image ignores the new columns.
  - The outbox or NATS is down: the epoch still rises, exchange reads it fresh, and a lowering stays "pending" until its event is stored.
  - The restore gate is closed: no ingestion token is issued (fail closed).
- **Validation:** unit tests; integration tests against a production-equivalent Postgres 16 with `auth_app` as `NOSUPERUSER NOBYPASSRLS`; the annex tests; a mutation test per protected gate.

## Recovery test (stateful)

Annex section 2 gives the procedure. Test `restore_replays_lowering`:
1. Lower a user's clearance, then back up.
2. Lower it again, then restore by PITR.
3. Start the pods as usual, with no operator step.
4. Exchange.

**Pass:** exchange stays closed until the replay finishes. The user's token is then at or below the lowered value (it is `public` after a replay), and approver roles are gone.

`auth` keeps one restore mechanism (CNPG PITR). JetStream is the replay source, not a second restore of the same data.

## Rollback

- Every migration is expand-only, and none is ever reversed (no `migrate -down`).
- A Git-only flag turns exchange off.
- The NATS user, permission and stream manifests go in their own pull request, merged only under Authorization 2. The NATS Application auto-syncs with `selfHeal: true`, so nothing reaches it early (PR13). Reverting that pull request reverts NATS.
- A reverted auth-service image ignores the new columns.

## Protected gates (2A.4)

| Gate | Assertion | Threshold |
| --- | --- | --- |
| AD-G1 | Roles, clearance and the owner pin follow C1, C3, C7 and C9 on every write path | 0 wrong grants (annex section 3, role and clearance tests) |
| AD-G2 | Ingestion tokens carry exactly the C8 claims, valid against the amended D98 v1, and live 300 seconds at most | 100% schema-valid; 0 over 300 s; 0 spoofs |
| AD-G3 | Exchange and delegation refuse every C5 and C6 case | 0 tokens (annex section 3, exchange and delegation tests) |
| AD-G4 | Revocation is durable, complete and only from auth-service | Every write path raises the epoch; 0 lost acknowledged lowerings; forged publish and purge are denied |
| AD-G5 | Tenant isolation on the new data | 0 cross-tenant rows |
| AD-G6 | A restore never revives a lowered clearance | `restore_replays_lowering` and `undetected_restore_closed` pass |
| EG4 (IS-0) | Both amended D98 schemas validate, and their negative fixtures fail | Re-run passes |

Each protected gate needs a specification owner (the owner, through approving this plan), a gate-test implementer independent of the builder, and an approver independent of both. The builder never writes these gate tests.

## Owner decisions and authorizations

- **OD-1:** the default clearance for existing users. Recommended: `public`.
- **OD-2:** build the agent principal kind now, created only by the platform owner. Recommended: now.
- **OD-3:** 300-second ingestion tokens through exchange (recommended), or cut `TOKEN_TTL` for everyone.
- **OD-4:** who grants `classification-approver`. Recommended: the platform owner only, until access-model open item 14 is decided, because a tenant admin naming their own tenant's approvers defeats separation of duties.
- **OD-5:** the platform-owner user ID pinned in the C9 file.
- **Ledger row (with the build):** add the C9 file to the owner-only merge list.
- **Authorization 1 (Section 12, before authoring):** write and test C1 to C10 in `services/auth-service`, its migrations, both `schemas/ingestion/auth-claims/v1/` schemas and the tests, locally and in CI only. Draft the NATS manifests in a separate unmerged pull request. No cluster write and no secret read.
- **Authorization 2 (later):** deploy. That covers the Argo CD sync of the image and migrations to the live `auth` database, the outbox relay, the NATS pull request (new user, `gate14` allow-list, stream) and the new SOPS secret. It needs its own message, naming the commands, the identity and an expiry.
