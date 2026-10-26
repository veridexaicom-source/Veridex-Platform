# Auth Service D98 claims (Tier A short plan)

| Field | Value |
| --- | --- |
| Plan | `AUTH-D98`, revision 1, `DRAFT`. This plan authorizes nothing |
| Tier | A (lean operating guide Section 2A): authentication, role issuance, token lifetime, and an `AGENTS.md` Section 12 trigger (auth) |
| Author | Planner session `97954d89-50f7-489e-b094-a30ebf436a60`, Claude Opus 5.5, 2026-10-26, on `origin/main` `802d1866` |
| Unit | An additive change to unit 51 (Auth Service, `services/auth-service`). It unblocks ingestion phase IS-1 (D16, D100) |
| Contract | `schemas/ingestion/auth-claims/v1/claims.schema.json` and `revocation.schema.json` (ingestion D98) |

## What changes and why

Ingestion trusts only the D98 claims. The Auth Service issues `sub`, `tenant_id`, `roles`, `pii_clearance`, `iat`, `exp`, `jti`, `iss` and `aud` (`internal/auth/jwt.go`, `internal/service/token_service.go`). It issues none of the following (`VERIFIED`, `origin/main`): `clearance_level`, `actor_type`, `revocation_epoch` and `model_locality`. Departments exist (one `department_id` per user), but only the internal principal endpoint returns them, not the token. Access tokens live 15 minutes (`TOKEN_TTL`), and the approved D6 maximum revocation lag is 5 minutes.

| Item | Change |
| --- | --- |
| C1 Clearance | A five-level `clearance_level` per user (public to executive_only), stored apart from `pii_clearance`. A tenant admin sets it through the admin API (access-model decision 13); users never set their own. The default for every new and existing user is `public` (fail closed, OD-1) |
| C2 Departments | `department_ids` (0 or 1 entries, from `department_id`) in the ingestion token |
| C3 Actor type | `actor_type`: `user` for user tokens and `service` for `MintServiceToken`. `agent` is a principal kind that only the platform owner can create (OD-2) |
| C4 Model locality | `model_locality` (`in_cluster` or `external`) on agent principals only. External caps clearance at `internal` (invariant 20) |
| C5 Revocation | A per-subject `revocation_epoch` in Postgres. It rises in the same transaction that lowers clearance, removes a department or disables a subject. An `auth.revocation.v1` event (D98 revocation schema; kinds `clearance_lowered`, `department_removed`, `subject_disabled`) goes out through the transactional outbox (`packages/go/outbox`) to NATS. Redis is never the record (`AGENTS.md` Section 7). `eyes_only_removed` belongs to ingestion and is not emitted here |
| C6 Ingestion tokens | A token-exchange endpoint (RFC 8693) issues tokens with audience `ingestion`, where `exp - iat` is at most 300 seconds (the D6 lag). They carry the D98 claims and the full delegation chain in `act`, which v0.15 D107 needs. Tokens for other audiences keep 15 minutes (OD-3) |
| C7 Roles | It issues `classification-approver`, `break-glass-approver`, `department-admin` and `scan-exception-approver`. Only the platform owner grants `scan-exception-approver`; never to an agent or a tenant admin, and a tenant admin cannot grant it. No agent ever holds an approver role. A delegated or exchanged token never carries an approver role |
| C8 Contract | An additive v1 amendment to the D98 claims schema: `scan-exception-approver` in `roles`, and an optional `act` chain. v1 has no consumer yet. The EG4 schema tests are extended, and IS-0 EG4 is re-run |

## Left out

Ingestion's own checks (D16, D100, D102, built in IS-1 and later), eyes-only revocation, the existing 15-minute TTL for other audiences, ForwardAuth headers (ingestion verifies the JWT itself), the signing key and JWKS (unchanged), and any deployment. Deployment needs its own authorization after the build.

## Assets and trust boundaries

Assets: user clearance, department and role data in the `auth` database (tenant data); the token issuance path; the revocation epoch and its event feed. Boundaries: tenant admin to the admin API; client to the token exchange endpoint; Auth Service to NATS (revocation feed); Auth Service to ingestion (token claims).

## Abuse cases and named bypass tests

| Abuse | Test | Pass threshold |
| --- | --- | --- |
| A user raises their own clearance, department or role through profile update | `clearance_self_set` | 0 accepted |
| A tenant admin grants `scan-exception-approver` or an approver role to self or another, or grants clearance above their own | `approver_role_grant` | 0 accepted |
| An agent gets an approver role, or clearance above `internal` with an external model | `agent_caps` | 0 issued |
| Exchange after revocation, with an expired or revoked subject token, or for another tenant | `exchange_after_revocation`, `exchange_cross_tenant` | 0 tokens issued |
| A delegated or exchanged token carries an approver role, or drops an actor from `act` | `delegated_no_role`, `act_chain_complete` | 0 cases |
| A service token claims `actor_type` `user`, or an ingestion token lives longer than 300 seconds | `actor_type_spoof`, `ingestion_ttl_cap` | 0 cases |
| A clearance is lowered without the epoch rising, or the event is lost at a crash between commit and publish | `epoch_monotonic`, `revocation_event_atomic` (kill points before and after commit) | Epoch rises 100%; 1 event per change after restart, no loss |
| Cross-tenant read or write of the new columns through the runtime role | `rls_new_columns` | 0 rows |

## Section 12 view

- **Current state:** unit 51 is closed Verified. The live image and schema version are read at build start, with a standing read. Migrations reach 041.
- **Blast radius:** every login and token refresh. The change is additive, so existing tokens and audiences are unchanged. New columns, a table and the outbox are expand-only.
- **Failure modes:**
  - A migration fails: the previous image ignores the new columns.
  - The outbox or NATS is down: the epoch still rises in Postgres, and the 300-second ingestion token cap bounds how stale a claim can be.
  - The exchange endpoint fails: no ingestion token is issued (fail closed).
- **Validation:** unit tests; integration tests against a production-equivalent Postgres 16 with owner and `auth_app` roles (`NOSUPERUSER NOBYPASSRLS`, as `.github/workflows/auth-service.yml` does); the bypass tests above; and a mutation test for each protected gate.

## Recovery test (stateful)

A restore must never move an epoch backwards. If it did, a revoked claim would become valid again. Rule: after any `auth` database restore, the global epoch floor rises past every pre-restore value, and ingestion tokens issued before the restore are refused. Test `restore_epoch_floor`, in an isolated runtime: restore a backup, then present a pre-restore ingestion token. Pass: 0 accepted. Then the next clearance lowering emits its event once. The `auth` CNPG cluster has one restore mechanism (CNPG PITR), and this test adds none.

## Rollback

Every migration is expand-only, and released migrations are never reversed (no `migrate -down`). A Git-only config flag turns the exchange endpoint off. Ingestion does not consume these claims until IS-1, so turning it off affects no live path. A reverted image ignores the new columns.

## Protected gates (2A.4)

| Gate | Assertion | Threshold |
| --- | --- | --- |
| AD-G1 | Approver and scan-exception roles are issued only as C7 says | 0 wrong issuances across `approver_role_grant`, `agent_caps`, `delegated_no_role` |
| AD-G2 | Ingestion tokens carry correct D98 claims and live 300 seconds at most | 100% schema-valid (D98 v1); 0 over 300 s; 0 `actor_type` spoofs |
| AD-G3 | Revocation is durable and complete | `epoch_monotonic` and `revocation_event_atomic` pass; 0 lost events |
| AD-G4 | Tenant isolation on the new data | `rls_new_columns`: 0 rows |
| AD-G5 | Restore never revives a revoked claim | `restore_epoch_floor`: 0 accepted |
| EG4 (IS-0) | The amended D98 schema validates, and the negative fixtures fail | Re-run passes |

Each protected gate needs a specification owner (the owner, through approving this plan), a gate-test implementer independent of the builder, and an approver independent of both. The builder never writes these gate tests.

## Owner decisions and authorizations

- **OD-1:** the default clearance for existing users. Recommended: `public`, so that nobody gains access by default. Tenant admins raise it.
- **OD-2:** build the `agent` principal kind now (created only by the platform owner, with `model_locality`), or later. Recommended: now, so that ingestion can tell agents apart from day one.
- **OD-3:** meet the 5-minute lag with short ingestion-audience tokens through exchange (recommended), or cut `TOKEN_TTL` for everyone (more logins, wider blast radius).
- **Authorization 1 (Section 12, before authoring):** write and test C1 to C8 in `services/auth-service`, its migrations, `schemas/ingestion/auth-claims/v1/` and tests, locally and in CI only. No cluster write, no secret read.
- **Authorization 2 (later):** deploy, meaning the Argo CD sync of the new image and migrations to the live `auth` database. It needs its own message, naming the commands, the identity and an expiry.
