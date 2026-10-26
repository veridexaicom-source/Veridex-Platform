# Auth Service D98 claims (Tier A short plan)

| Field | Value |
| --- | --- |
| Plan | `AUTH-D98`, revision 9, `DRAFT`. This plan authorizes nothing. The write paths and bypass tests are in `plan-annex.md`, which is part of this plan |
| Tier | A (lean operating guide Section 2A): authentication, role issuance, token lifetime, and an `AGENTS.md` Section 12 trigger (auth) |
| Author | Planner session `97954d89-50f7-489e-b094-a30ebf436a60`, Claude Opus 5.5, 2026-10-26, on `origin/main` `802d1866`; revision 9 on `origin/main` `193ff2a1` |
| Unit | An additive change to unit 51 (Auth Service, `services/auth-service`). It unblocks ingestion phase IS-1 (D16, D100) |
| Contract | `schemas/ingestion/auth-claims/v1/claims.schema.json` (ingestion D98) |
| Revisions | Revisions 1 to 4 drew 19, 9, 7 and 10 material findings (the records are in this folder). Revision 5 narrows the scope on the owner's typed decision of 2026-10-26 (option A2, PR 757 comment). The revocation event feed and the restore and failover check move to plan `AUTH-D98-B`. Owner-granted roles, the owner identity and signing key, agent principals, delegation and grant-bound MFA move to plan `AUTH-D98-C`. The findings tied to those parts move with them (annex section 3). Revision 6 fixed PR32 to PR36 and PS27 to PS30. Revision 7 fixed PR37 to PR39 and PS31 to PS33. Revision 8 fixes PR41 to PR44 and PS34. Both were made on the owner's typed reasons of 2026-10-26 (PR 757 comments). Revision 8 is built (PR 758, merged 2026-10-26, not deployed). Revision 9 adds one rule to C1: assigning `tenant-admin` resets the user's levels. It closes the remainder of build review finding R1, on the owner's choice of option B in session on 2026-10-26 |

## What changes and why

Ingestion trusts only the D98 claims. Today's access tokens carry `sub`, `tenant_id`, `email`, `roles`, `scopes`, `pii_clearance`, `group_ids`, `iat`, `exp`, `jti`, `iss` and `aud` (`VERIFIED`, `internal/service/token_service.go`). They carry no `clearance_level`, `max_assignable_level`, `actor_type`, `revocation_epoch` or departments. Access tokens live 15 minutes, against an approved D6 revocation lag of 5 minutes.

| Item | Change |
| --- | --- |
| C1 Clearance | Per-user `clearance_level` and `max_assignable_level`, kept apart from `pii_clearance`. `max_assignable_level` is always at or below `clearance_level`. Both are set only through a dedicated tenant-admin endpoint, never through `UpdateUser` or the user profile. Both default to `public` (OD-1). Every create and provisioning path stores `public` for both, and `user` or `service` for `actor_type`, and ignores any level or `actor_type` it receives. That covers admin create, tenant-admin invite, SCIM create and patch, and SSO account creation (PS34). A tenant admin never grants a level above their own `max_assignable_level`. A tenant admin, in this plan, is a user with a direct `user_roles` row on the system tenant's `is_system` `tenant-admin` role; a group-held `tenant-admin` makes nobody a tenant admin (it reaches no token and no tenant-admin check). A tenant admin's own levels are set only through a platform admin endpoint, by a caller that passes `AdminGuard` (a superadmin; see OD-8), never above `internal` until AUTH-D98-C pins the owner identity (PR37, PS32). The tenant endpoint refuses any target that holds `tenant-admin`, self included, and the platform endpoint requires one. Both checks run inside the clearance write transaction, after the target's `users` row is locked `FOR UPDATE`: a promotion's `user_roles` insert takes `FOR KEY SHARE` on that row, so the two serialize, and the check sees any promotion that committed first. When the system `tenant-admin` role is assigned to a user, that user's `clearance_level` and `max_assignable_level` reset to `public` and the epoch rises, in the same transaction. The reset is an `AFTER INSERT OR UPDATE OF user_id, role_id` row trigger on `user_roles` (migration 043), so it covers every writer, including the ops and seed scripts' direct SQL. It is keyed on the system role's ID, never its name, takes the tenant from `users.tenant_id`, runs as the invoker with a fixed `search_path`, and raises an error (failing the assignment) if it cannot read the user or write the row. Re-assigning a role the user already holds inserts nothing and changes nothing. Removing and re-adding `tenant-admin` also wipes levels the platform path set; that is fail-safe, and the platform path sets them again. The admin role-assign audit entry records the levels the reset lowered. Migration 043 also resets, once, every current holder of the system `tenant-admin` role who has a `user_clearances` row. So a level a tenant admin set on a plain user never survives that user's promotion, and every tenant admin's levels come from the platform endpoint (revision 9, build review R1, plan review P1 to P5 and Q1 to Q6). That endpoint refuses a self-target, an impersonation token and a service token. The target must already hold `tenant-admin` in a customer tenant. It also refuses when the same superadmin granted the target's `tenant-admin` role (PR41); that refusal is not built, and row O138 accepts the gap until AUTH-D98-C or 2027-01-31, so one superadmin can promote and then set, with the owner alert and the `internal` cap as the only controls. Every use writes an audit entry and alerts the owner. So nobody reaches `confidential` or above in this plan (OD-7). `executive_only` stays ungrantable until the second human approver is onboarded |
| C2 Departments | `department_ids` (0 or 1 entries) in the ingestion token |
| C3 Actor type | `actor_type` is `user` for user tokens and `service` for `MintServiceToken`, and it never changes. Services get `public` and no departments. No agent principal can be created in this plan (AUTH-D98-C) |
| C4 Revocation | A per-subject `revocation_epoch` in Postgres. It rises in the same transaction as every write that lowers access (annex section 1), and the token carries it. There is no event feed in this plan. Revocation works through C5: every ingestion token lives at most 240 seconds and is built from a fresh Postgres read, so a lowering reaches every token within the approved 5-minute lag, with room for verifier clock skew (C5). D98's rule that a revocation applies "on the next read" is not met until AUTH-D98-B, and IS-1 must not claim it (OD-3) |
| C5 Exchange | An RFC 8693 endpoint mints tokens for the audience `ingestion` only. Each exchange reads clearance, departments, roles, epoch and status fresh from Postgres, never from Redis or from the subject token. The only accepted subject is a user access token. It refuses impersonation, service and ingestion tokens, and refuses any `actor_token` (no delegation in this plan). It also refuses a subject cut off under migration 041 (fail closed if the cutoffs are not loaded), and an inactive user or tenant. The new `exp` is at most `iat + 240`, which leaves 60 seconds for verifier clock skew inside the 5-minute lag, and never later than the subject token's `exp` (PR35, PS27). A Git-only flag turns the endpoint off |
| C6 Roles | Create and Update both reserve every D98 role name, `superadmin` and `tenant-admin`. This also closes the `superadmin` rename hole on main; if its separate fix lands first, C6 extends it. A D98 role is issued only from a direct `user_roles` row that points at a role row owned by the system tenant, matched by role ID, never by name and never through a group. A migration seeds the system `department-admin` row. An expand-only check counts tenant-owned roles that already carry a reserved name, compared case-folded and trimmed. It runs in platform scope, and fails closed if that scope cannot be set (PS31). For each tenant where the count is above 0, it reports the count only (no names) and refuses exchange for that tenant's users. It re-runs at every startup and after every role rename, and the block lifts when the count reaches 0 (PR38, PR42). Issuance also filters out every approver role (PR32, PS28). No approver role (`classification-approver`, `break-glass-approver`, `scan-exception-approver`) can be granted or issued in this plan, so no token carries one (fail closed) until AUTH-D98-C. Downgrades are prohibited anyway until a second human exists (access-model decision 2). A tenant admin grants `department-admin` to users of their own tenant only, through a gated endpoint (PS29) |
| C7 Contract | An additive v1 amendment to the D98 claims schema, which has no consumer yet. It adds `aud` (required, const `ingestion`) and `jti` (required), adds `scan-exception-approver` to `roles`, and extends the agent exclusion to every approver role. It adds negative fixtures, and re-runs IS-0 EG4. The ingestion token carries exactly `iss`, `sub`, `tenant_id`, `aud`, `jti`, `iat`, `exp`, `actor_type`, `clearance_level`, `max_assignable_level`, `department_ids`, `roles` (D98 names only, so at most `department-admin`) and `revocation_epoch` |

## Left out

- **AUTH-D98-B:** the revocation event feed, the outbox and NATS, and the restore and failover check.
- **AUTH-D98-C:**
  - owner-granted roles and their grant path;
  - the platform-owner identity and the signing key;
  - agent principals and `model_locality`;
  - delegation and `act`;
  - the service clearance allow-list;
  - grant-bound WebAuthn, including the registration finding PS25.
- Ingestion's own checks (D16, D100, D102).
- The 15-minute TTL for other audiences.
- ForwardAuth headers.
- The token signing key and JWKS (unchanged).
- Any deployment.

## Assets and trust boundaries

- **Assets:** clearance, department, role and epoch data in the `auth` database (tenant data), and the exchange path.
- **Boundaries:** tenant admin to the admin API; client to the exchange endpoint; Auth Service to ingestion (token claims).
- No new secret and no NATS change.

## Abuse cases and bypass tests

The named tests are in annex section 2, and every case must be refused (0 accepted). They cover:
- self-service;
- role escalation by create, rename or group, by a tenant admin and by a plain superadmin, on every role-write path;
- any approver role in a token;
- clearance limits;
- every exchange refusal;
- the 240-second cap;
- an epoch rise on every write path;
- tenancy.

## Section 12 view

- **Current state:** unit 51 is closed Verified. The live image and schema are read at build start, with a standing read. On main, migrations end at 042 (revision 8, merged, not deployed); revision 9 adds the expand-only migration 043.
- **Deploy precondition:** migrations 042 and 043 and the revision 9 image deploy together. No deploy ever carries 042 without 043 (plan review P2).
- **Blast radius:** every login and role-admin action. The change is additive, so existing tokens and audiences are unchanged. Migrations are expand-only.
- **Failure modes:**
  - A migration fails: the previous image ignores the new columns.
  - Exchange fails, the cutoffs are not loaded, or the database is down: no ingestion token is issued (fail closed).
- **Validation:**
  - unit tests;
  - integration tests against a production-equivalent Postgres 16 with `auth_app` as `NOSUPERUSER NOBYPASSRLS` (as in `.github/workflows/auth-service.yml`);
  - every annex test;
  - a mutation test for each protected gate.

## Recovery test (stateful)

Test `restore_new_columns` runs in an isolated runtime:

1. PITR-restore an `auth` backup taken after the migration.
2. Check that the new columns, RLS and the epoch rule all work.
3. Check that exchange issues tokens from the restored values.
4. Check that tokens captured before the restore carry an `exp` at most 240 seconds after their `iat` (PR36).

Known effect, accepted under OD-6: a restore brings back any access change made after the restore point. No record of those changes is known to survive the restore (`UNKNOWN`). The audit log (`audit_intake`, `audit_logs`) is in the same database, and WORM holds only checkpoints (migration 038), which show that rows were lost but not which ones (PR33, PS30). The loss is bounded by how far the chosen restore point is behind the last archived WAL segment. A base backup runs daily at 04:30 UTC (`kubernetes/platform/databases/auth/11-objectstore.yaml`), and WAL is archived continuously. The real bound is unmeasured. Until AUTH-D98-B is built, the build adds a new runbook, `docs/runbooks/auth-restore.md`, based on `docs/evidence/unit-51/auth-restore-method.md`. Before the restored pods start, the runbook turns exchange off with its Git flag (PS33). The owner then compares the WORM checkpoints. Exchange is turned back on only when the checkpoints show no lost rows, or after every tenant admin has reviewed every user's clearance, departments and roles and the review is recorded. `auth` keeps one restore mechanism (CNPG PITR).

## Rollback

- Every migration is expand-only, and none is ever reversed (no `migrate -down`).
- The exchange flag turns exchange off. Ingestion does not consume these claims until IS-1.
- A reverted image ignores the new columns. The migration 042 and 043 triggers stay and keep writing `user_clearances`; the old image never reads it. Removing a trigger is a new forward migration.

## Protected gates (2A.4)

| Gate | Assertion | Threshold |
| --- | --- | --- |
| AD-G1 | Roles and clearance follow C1, C3 and C6 on every write path; no token carries an approver role or a role that came from a tenant-owned row | 0 wrong grants; 0 approver roles and 0 tenant-row roles in any token |
| AD-G2 | Ingestion tokens carry exactly the C7 claims, are valid against the amended D98 v1, and live 240 seconds at most | 100% schema-valid; 0 over 240 s; 0 `actor_type` spoofs |
| AD-G3 | Exchange refuses every C5 case | 0 tokens across the exchange tests |
| AD-G4 | Every lowering path raises the epoch in the same transaction | 100% of the annex section 1 paths |
| AD-G5 | Tenant isolation on the new data | 0 cross-tenant rows |
| AD-G6 | `restore_new_columns` passes | Pass |
| EG4 (IS-0) | The amended D98 schema validates, and its negative fixtures fail | Re-run passes |

Each protected gate needs three people:
- a specification owner (the owner, through approving this plan);
- a gate-test implementer independent of the builder;
- an approver independent of both.

The builder never writes these gate tests.

## Owner decisions and authorizations

- **OD-1:** the default clearance for existing users. Recommended: `public`.
- **OD-3:** 240-second ingestion tokens through exchange (recommended), or cut `TOKEN_TTL` for everyone. Either way, D98's "applied on the next read" waits for AUTH-D98-B, and IS-1 must not claim it.
- **OD-6:** accept that, until AUTH-D98-B is built, an `auth` restore brings back access changes made after the restore point. Those changes cannot be listed afterwards. The mitigation is the full review above, and it depends on the runbook being followed. A restore that skips it reopens exchange at once (PR44). It needs a ledger row at approval. Recommended: accept, because it is the normal recovery-point effect, and the review makes it visible.
- **OD-7:** accept that no approver role and no agent principal exist until AUTH-D98-C, and that no user's clearance can go above `internal` until then. Until then, a superadmin can still make an Internal-cleared tenant admin in any tenant, through a tenant admin granted by a different superadmin. Internal is readable tenant-wide (decision 8). Each use alerts the owner (PR41). Ingestion admits synthetic content only until IS-8. The ingestion features that need them (the IS-3 false-positive release, break-glass, downgrades) wait, and so do service callers of ingestion, because exchange refuses service tokens (PR34). Recommended: accept.
- **Authorization 1 (Section 12, before authoring):** write and test C1 to C7 in `services/auth-service`, its migrations, the D98 claims schema, the tests and the new runbook `docs/runbooks/auth-restore.md`, locally and in CI only (PR39). The build also adds a line to `docs/evidence/ingestion/phase-is-1/entry-conditions.md`: IS-1 (D16) verifies ingestion tokens with 60 seconds of clock skew or less (PR43). No cluster write and no secret read.
- **OD-8:** the platform endpoint trusts `AdminGuard`, which today admits any `admin:` scope, and any role name becomes a `<name>:read` scope (build review T1). A tenant role named `admin`, once a superadmin assigns it, passes `AdminGuard` and can promote and set `internal` (still alerted). Choose: deploy only after the separate T1 and F1 fix (recommended), or accept the risk until then with a ledger row.
- **Authorization 3 (Section 12, before authoring revision 9):** write and test migration 043 and its gate tests in `services/auth-service`, locally and in CI only. No cluster write and no secret read. Authorization 1 covers revision 8 only.
- **Authorization 2 (later):** deploy, meaning the Argo CD sync of the new image and migrations to the live `auth` database. It needs its own message, naming the commands, the identity and an expiry.
