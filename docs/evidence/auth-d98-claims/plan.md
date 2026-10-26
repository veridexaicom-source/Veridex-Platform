# Auth Service D98 claims (Tier A short plan)

| Field | Value |
| --- | --- |
| Plan | `AUTH-D98`, revision 4, `DRAFT`. This plan authorizes nothing. The lists of write paths, bypass tests and the restore procedure are in `plan-annex.md`, which is part of this plan |
| Tier | A (lean operating guide Section 2A): authentication, role issuance, token lifetime, revocation, NATS permissions, and an `AGENTS.md` Section 12 trigger (auth) |
| Author | Planner session `97954d89-50f7-489e-b094-a30ebf436a60`, Claude Opus 5.5, 2026-10-26, on `origin/main` `802d1866` |
| Unit | An additive change to unit 51 (Auth Service, `services/auth-service`). It unblocks ingestion phase IS-1 (D16, D100) |
| Contract | `schemas/ingestion/auth-claims/v1/` (ingestion D98). It relies on the `scan-exception-approver` rule of ingestion plan v0.15, approved 2026-10-25 (PR 752, ledger rows O134 to O137). The amended records were approved 2026-10-26 (PR 754) |
| Revisions | 2 fixed PR1 to PR9 and PS1 to PS10. 3 fixed PR10 to PR18 and PS11 to PS15, on the owner's typed reason of 2026-10-26 (PR 757 comment). 4 fixes PR19 to PR23 and PS16 to PS20; the owner chose option 1 for PS18 (an owner-held signing key) |

## What changes and why

Ingestion trusts only the D98 claims. Today's access tokens carry `sub`, `tenant_id`, `email`, `roles`, `scopes`, `pii_clearance`, `group_ids`, `iat`, `exp`, `jti`, `iss` and `aud`. Impersonation tokens also carry `actor_user_id` and `impersonation_session_id` (`VERIFIED`, `internal/service/token_service.go`). None of them carries `clearance_level`, `max_assignable_level`, `actor_type`, `revocation_epoch` or `model_locality`. Departments (one per user) are returned only by the internal principal endpoint. Access tokens live 15 minutes, and the approved D6 maximum revocation lag is 5 minutes.

| Item | Change |
| --- | --- |
| C1 Clearance | Per-user `clearance_level` and `max_assignable_level` (always at or below `clearance_level`), kept apart from `pii_clearance`. They are set only through a dedicated tenant-admin endpoint, never through `UpdateUser` or the user profile. Both default to `public` (OD-1). A tenant admin never grants a level above their own. `executive_only` stays ungrantable until the second human approver is onboarded |
| C2 Departments | `department_ids` (0 or 1 entries) in the ingestion token |
| C3 Principals | `actor_type` is set at creation and never changes. Services get `public` and no departments unless the privileged-principals file (C9) names a level and tenants. Agents are created only by the platform owner, with a `model_locality` that never changes. An external agent never exceeds `internal`. An agent authenticates with workload identity (in cluster) or with a client credential issued by the platform owner (external) |
| C4 Revocation | A per-subject `revocation_epoch` in Postgres. It rises in the same transaction as every write that lowers access (the list is in annex section 1). Each rise writes an `auth.revocation.v1` event to an outbox in the `auth` database, sent by a relay. Events go to one subject per user (`auth.revocation.v1.<tenant>.<subject>`), and the stream keeps the last event per subject. A lowering is acknowledged to the admin only after its event is in JetStream. Until then it reads "not confirmed". After 60 seconds (`ASSUMED`) it reads "failed, redo" and the owner is alerted (PS17). Delivery is at least once, and consumers drop duplicates by `event_id`. Only auth-service may publish on the subject or change the stream: its own NATS user publishes, and every other user is denied publish and the stream's purge, delete, message-delete and update API. The `gate14` user gets an allow-list (PS15) |
| C5 Exchange | An RFC 8693 endpoint mints tokens for the audience `ingestion` only. It reads clearance, departments, roles and status fresh from Postgres, never from Redis. It refuses an impersonation, service or ingestion subject token, a subject cut off under migration 041 (fail closed if the cutoffs are not loaded), and an inactive user or tenant. The new `exp` is at most `iat + 300` and never later than the subject token's `exp`. It is closed while the C10 revocation check holds it closed |
| C6 Delegation | `act` is built only from a verified `actor_token`. That token must belong to an agent or a service, never to a user and never be an impersonation or ingestion token. The actor's tenant must equal the subject's tenant, and the actor needs an act-for grant for that tenant. The platform owner creates act-for grants for agents; the C9 file sets them for services (PS13). The chain is at most two deep. Effective clearance and departments are the minimum or intersection over the chain, and an external agent caps it at `internal`. A delegated token carries no approver role |
| C7 Roles | Approver roles come only from direct `user_roles` rows that point at role rows owned by the system tenant, matched by ID; a role held through a group never counts as a D98 role (PS19). Create and Update reserve every D98 role name, `superadmin` and `tenant-admin`. Only the platform owner grants `scan-exception-approver` and `break-glass-approver`. Each grant needs a WebAuthn assertion whose challenge is bound to the grantee, the role, a single-use nonce and a 2-minute expiry. TOTP and recovery codes are refused for grants. Per-request binding is new work; WebAuthn exists today only for login (PS20). The grant path refuses impersonation, service, agent and delegated tokens (PS12). OD-4 decides who grants `classification-approver`. A tenant admin grants `department-admin`. Every role-write path is gated (annex section 1) |
| C8 Contract | An additive v1 amendment to both D98 schemas, which have no consumer yet. Claims: `aud` (required, const `ingestion`), `jti` (required), an optional `act`, `scan-exception-approver` in `roles`, and the agent and delegated exclusions covering every approver role. Revocation: a new kind `role_removed`; every write path maps to a named kind (annex section 1) (PR12). Negative fixtures are added, and IS-0 EG4 is re-run. The ingestion token carries exactly `iss`, `sub`, `tenant_id`, `aud`, `jti`, `iat`, `exp`, `actor_type`, `clearance_level`, `max_assignable_level`, `department_ids`, `roles` (D98 names only), `revocation_epoch`, plus `model_locality` for agents and `act` when delegated |
| C9 Privileged-principals file | One file in Git holds the platform-owner user ID (OD-5), the per-service clearance allow-list and the service act-for grants. It carries a detached signature from a key that only the owner holds, on a hardware token and never on an agent's machine (owner's choice, option 1). auth-service refuses to start, or to reload the file, unless the signature verifies. A required CI check verifies it too. CODEOWNERS is not relied on, because code-owner review is off. Trust in the key: auth-service records the key's fingerprint in Postgres the first time it starts, and accepts a new key only with a rotation statement signed by the current key. The owner provides the first key under Authorization 2, as a credential-custody decision with its own ledger row (PR20, PS18) |
| C10 Revocation check | One check covers a restore and a failover alike (PR19, PS16). It runs at every startup, after every database reconnect, and every 60 seconds. For each subject it compares the subject's Postgres epoch with the last event in the stream for that subject. Any subject whose stream epoch is higher lost a lowering: it is set to the most restrictive state (`public`, no departments, no approver roles) and its epoch goes above the stream's. Tenant admins and the owner are notified (PR21). Only affected subjects are demoted, so a failover that lost nothing demotes nobody. Exchange stays closed while the stream cannot be read, and until the first check since the last database connection completes (annex section 2) |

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
- the new auth-service NATS credential (SOPS);
- the external agents' client credentials (SOPS, rotated with D70; PR22);
- the owner's C9 signing key (the owner only) and the stored fingerprint.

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

**Pass:** exchange stays closed until the check completes, and the user's token is then at or below the lowered value (`public`), with approver roles gone. `failover_not_mass_demotion` checks that a CNPG switchover that lost no lowering demotes nobody. `per_subject_gap_detected` checks that one subject's gap is found even when another subject has a higher epoch.

`auth` keeps one restore mechanism (CNPG PITR). JetStream is the replay source, not a second restore of the same data.

## Rollback

- Every migration is expand-only, and none is ever reversed (no `migrate -down`).
- A Git-only flag turns exchange off.
- The NATS user, permission and stream manifests go in their own pull request, merged only under Authorization 2. The NATS Application auto-syncs with `selfHeal: true`, so nothing reaches it early (PR13). Reverting that pull request reverts NATS.
- A reverted auth-service image ignores the new columns.

## Protected gates (2A.4)

| Gate | Assertion | Threshold |
| --- | --- | --- |
| AD-G1 | Roles, clearance and the owner pin follow C1, C3, C7 and C9 on every write path | 0 wrong grants (annex section 3, role and clearance tests); 0 unsigned or re-keyed C9 files accepted |
| AD-G2 | Ingestion tokens carry exactly the C8 claims, valid against the amended D98 v1, and live 300 seconds at most | 100% schema-valid; 0 over 300 s; 0 spoofs |
| AD-G3 | Exchange and delegation refuse every C5 and C6 case | 0 tokens (annex section 3, exchange and delegation tests) |
| AD-G4 | Revocation is durable, complete and only from auth-service | Every write path raises the epoch; 0 lost acknowledged lowerings; forged publish and purge are denied |
| AD-G5 | Tenant isolation on the new data | 0 cross-tenant rows |
| AD-G6 | A restore or failover never revives a lowered clearance, and a failover that lost nothing demotes nobody | `restore_replays_lowering`, `per_subject_gap_detected`, `failover_not_mass_demotion` and `pending_lowering_after_restore_surfaced` pass |
| EG4 (IS-0) | Both amended D98 schemas validate, and their negative fixtures fail | Re-run passes |

Each protected gate needs a specification owner (the owner, through approving this plan), a gate-test implementer independent of the builder, and an approver independent of both. The builder never writes these gate tests.

## Owner decisions and authorizations

- **OD-1:** the default clearance for existing users. Recommended: `public`.
- **OD-2:** build the agent principal kind now, created only by the platform owner. Recommended: now.
- **OD-3:** 300-second ingestion tokens through exchange (recommended), or cut `TOKEN_TTL` for everyone.
- **OD-4:** who grants `classification-approver`. Recommended: the platform owner only, until access-model open item 14 is decided, because a tenant admin naming their own tenant's approvers defeats separation of duties.
- **OD-5:** the platform-owner user ID pinned in the C9 file.
- **OD-6:** accept residual risk R-1. A lowering whose commit and outbox row are both lost in a restore before the relay sends it (a window of seconds) is not revived by the check. The admin saw "not confirmed" and then "failed, redo". Recommended: accept, with a ledger row at approval. The alternative is a synchronous publish before commit, which adds a NATS dependency to every admin write.
- **Ledger rows:** a credential-custody row for the owner's C9 signing key, with the build; and the OD-6 acceptance row, at approval.
- **Authorization 1 (Section 12, before authoring):** write and test C1 to C10 in `services/auth-service`, its migrations, both `schemas/ingestion/auth-claims/v1/` schemas and the tests, locally and in CI only. Draft the NATS manifests in a separate unmerged pull request. No cluster write and no secret read.
- **Authorization 2 (later):** deploy. That covers the Argo CD sync of the image and migrations to the live `auth` database, the outbox relay, the NATS pull request (new user, `gate14` allow-list with an inventory of every consumer it affects, the stream; PR23), the new SOPS secrets, and the first C9 public key from the owner. It needs its own message, naming the commands, the identity and an expiry.
