# Auth Service D98-C: owner grants, agents and delegation (Tier A short plan)

| Field | Value |
| --- | --- |
| Plan | `AUTH-D98-C`, revision 1, `DRAFT`. This plan authorizes nothing. `plan-annex.md` is part of it: the pin file, write paths, bypass tests, finding map, files and tables, order against other plans, and the evidence labels |
| Tier | A (lean operating guide Section 2A). Auth and signing-key custody are `AGENTS.md` Section 12 triggers and security-controlling paths. Outside the app lane (guide 2B.1: it changes `kubernetes/`, `scripts/` and `.github/`; 2B.2: role, grant and key handling), except that the reviewers may place C-0 in it. The owner merges the rest |
| Author | Planner function, session `42b1f8ae-20be-49c9-91c8-682f0bb5fd1f`, Claude Sonnet 5.5, 2026-10-31, on `origin/main` `9ff53666` |
| Unit | An additive change to unit 51 (Auth Service). It unblocks ingestion D107 and clearance above `internal` (AUTH-D98 OD-7), and replaces the platform clearance path, which closes ledger row O138 |
| Depends on | PR 764 (AUTH-ROLE-1) merged first (annex section 5). AUTH-D98 code is merged and not deployed (O148) |
| Moved findings | PR4, PR17, PR20, PR22, PR26, PR28, PR30, PS1, PS3, PS8 (allow-list part), PS12, PS13, PS18, PS20, PS21, PS22, PS25 and PR46, each mapped in annex section 4 |

## Why the owner is a key, not a login

Every role and level C adds must come from "the platform owner" (access model, D107). Four facts decide what that can mean:

- Branch protection has 0 required approvals and code-owner review off (`VERIFIED` today), and the owner and the agents share one GitHub account (guide 2B accepted residual). Git cannot tell them apart.
- Operator tooling (`scripts/VeridexAuthOps.psm1`) sends a superadmin token as a bearer, so an agent session that runs or reads it can hold one (PS3; `ASSUMED`). No superadmin login can be the grant authority.
- No browser page in the repository can run a WebAuthn ceremony against the Auth API (`apps/` holds only `site/`), so a per-request WebAuthn grant, as AUTH-D98 revisions 3 and 4 drafted, has no client.
- The one thing an agent cannot produce is a touch-required signature from a hardware key the owner holds.

So the platform owner is a signing key. The owner signs a pin file offline; Auth Service checks it against an anchor kept outside the database and outside the code it runs. No API route grants an owner role or raises a level. This is OD-1; the online alternative is in annex section 7.

## What changes

| Item | Change |
| --- | --- |
| P1 Owner key and pin file | The owner signs `owner-pin.json` (detached signature; annex section 1). It is a mounted ConfigMap, read at start and every 60 seconds. It is accepted only if the signature verifies against a key whose SHA-256 fingerprint is in the anchor setting `OWNER_PIN_KEY_FPRS` (one, or two during a rotation), `serial` is at least the highest applied, and the content validates. **The anchor is out of band (PS21, PR26):** it is in a credential-custody ledger row, in a constant of a new owner-merged check `scripts/check-owner-pin.py`, and in the manifest; CI fails if the three differ, the file does not verify, or `serial` does not rise. No table stores a first-seen key, so there is no trust on first use. A bad update keeps the last good file and alerts; a start with none runs with owner state off (PR28). Losing the key blocks privileged changes (safe); recovery is a new key and an owner-merged anchor change |
| P2 Reconciler and grant records | After each verified load an idempotent job, under an advisory lock, makes the database match the file. New table `owner_grants` has one row per `grant_id` (unique forever). A grant removed from the file or by a superadmin is revoked and never revived; only a new `grant_id` grants again. Lowerings raise `revocation_epoch` in the same transaction (annex section 2). **Issuance needs both the row and the loaded verified file**, so a planted, stale or restored row grants nothing the owner did not sign. Every owner role and level thus has a granter record (row O138) |
| P3 Owner-granted roles | One role is grantable: `scan-exception-approver`, a system-tenant `is_system` row seeded by a migration (ROLE-1 R2 stops every API from creating it). It is issued only while an active `owner_grants` row, the same `grant_id` in the loaded file and an unexpired `not_after` agree. Only the reconciler inserts its `user_roles` row: a `BEFORE INSERT` trigger refuses it without an active grant. That is a tripwire against a holder of the database credentials (residual R-2); the file check is the boundary. It appears only in ingestion exchange tokens, never in an access token, impersonation token, the principal endpoint or `X-Roles`. Grantee: an active human user of a customer tenant who does not hold `tenant-admin`; a later `tenant-admin` assignment revokes the grant. Never an agent or service. `classification-approver` and `break-glass-approver` are not seeded and not grantable (PR4, OD-3) |
| P4 Levels above internal | `PUT /v1/admin/users/{id}/ingestion-clearance` is removed. The file's `tenant_admin_levels` set a tenant admin's levels, up to `restricted` (never `executive_only`), only while the target holds the system `tenant-admin` role, reusing `ClearanceStore.SetForTarget`'s lock order. Tenant admins still grant up to their own `max_assignable_level`. **For users the exchange issues `min(stored level, tenant ceiling)`:** a tenant's ceiling is `internal` unless the loaded file names a tenant admin of that tenant with a higher `clearance_level` (then the highest such). With no verified pin every ceiling is `internal`, and a planted level is not issued. PR46 is settled: the owner is the one granter, so no second superadmin is needed. A second signer exists only when a second human is onboarded, by an owner-signed anchor change and a ledger row |
| P5 Services and agents | `POST /v1/workload/ingestion-token`, authenticated by a projected ServiceAccount token checked offline by `workloadidentity.Verifier` (the TA-2 pattern), mints tokens for principals in the file. A **service** entry: workload, maximum level (default `public`), tenants (an explicit list above `public`), `act_for`. An **agent** entry: `agent_id`, tenant, workload, `model_locality`, level (`external` capped at `internal`; never above `restricted`), at most one department, `act_for`. Agents hold no role. `actor_type`, `model_locality` and tenant never change for an `agent_id`; a file that changes one is refused whole. Subjects without a `users` row get `principal_epochs`. Agents outside the cluster with a client credential are left out, so no new secret (PR22). Flag `INGESTION_WORKLOAD_TOKEN_ENABLED`, default off (PS8, PR17) |
| P6 Delegation | The exchange accepts an `actor_token` that is the actor's projected ServiceAccount token, checked as in P5. The actor must be in the file with `act_for`, in the subject's tenant (a service: the tenant is in its list); the chain is two deep. The result: `sub` is the user; `act` is `{sub, actor_type, revocation_epoch}` built only from the verified actor; top-level `actor_type` and `model_locality` describe the actor; `clearance_level` is the minimum over the chain, with an external agent capped at `internal`; departments are the intersection; `roles` is empty; `exp` is at most `iat + 240` and not after the subject's or actor's `exp`. Refused: an impersonation, ingestion, service or user token as actor; a service or ingestion token as subject. Flag `INGESTION_DELEGATION_ENABLED`, default off (PS1, PS13) |
| P7 Privileged passkeys (PS25) | A **privileged account** holds an owner-granted role or a level above `internal`. For it, WebAuthn registration and deletion need a fresh assertion (at most 2 minutes old, user verification required, single use, bound to the user and the action) from one of its existing credentials, or, with none, a fresh single-use TOTP code. Privilege is tested at request time, begin and finish alike. Each change is audited and notified. Other users stay as they are: AUTH-ENT-1's step-up covers them (annex section 6) |
| P8 Contract and signing key | An additive v1 amendment: an optional `act` object (`sub`, `actor_type`, `revocation_epoch`) with negative fixtures; IS-0 EG4 re-runs. **The JWT signing key is unchanged** (OD-8): one RS256 key still signs user, service and ingestion tokens, so anyone who can read `auth-jwt-signing-key` can forge any claim, an approver role included. That stays with its SOPS custody and rotation script. C adds no secret; the owner's key is the only new key, and only its public fingerprint enters Git |

## Left out

- AUTH-D98-B: the revocation feed, outbox, NATS and restore check. C raises the epoch and sends nothing (annex section 6).
- `classification-approver`, `break-glass-approver`, `executive_only`, downgrades and any two-person approval: they wait for access-model checklist item 14 and the second human.
- Cascade: lowering a tenant admin does not lower users the admin raised earlier (existing behaviour; the owner can now cause it).
- An owner console, an online grant API, client-credential agents, and any change to the JWT key or JWKS. Ingestion's own checks (D16, D102). Any deployment.

## Assets, boundaries and abuse cases

- **Assets:** the owner's signing key (the owner only; never in Git or the cluster); the anchor fingerprint (public); the pin file (IDs only); `owner_grants`, `principal_epochs`, `user_clearances` and `user_roles` (tenant data); the JWT signing key (unchanged).
- **Boundaries:** owner to Git (a signature, not an account); Git and CI to the ConfigMap; workload to the Auth API; tenant admin and superadmin to the admin API (they cannot raise); the agent session to the owner (one account, R-1).
- **Abuse cases** (every one refused, named in annex section 3): an unsigned, wrong-key, rolled-back or re-keyed pin; any other writer of an owner role or level, a superadmin with any token type included; an owner role in a non-ingestion token; a tenant admin, agent or system-tenant grantee; a forged `act`; a cross-tenant or external-model chain; a wrong actor token type; a stolen token adding a passkey; a lowering without an epoch rise; cross-tenant rows; a restore.

## Section 12 view

- **Current state:** unit 51 is closed Verified. The pinned image still dates from 2026-10-06 (O148). Main's migrations end at 043 and PR 764 adds 044. No live read was made (`UNKNOWN`); image and schema are read at build start with a standing read.
- **Blast radius:** owner-granted issuance (new); the exchange level cap (changes nothing today, since no user is above `internal`); WebAuthn changes of privileged accounts (new); a mounted ConfigMap. Logins, tokens and audiences are unchanged. Migrations are expand-only.
- **Failure modes:** an unverifiable or missing pin turns owner state off (fail closed). A failed reconcile changes nothing and alerts; a superadmin removal still lowers at once. A stale ConfigMap shows in `auth_owner_pin_serial`, which the owner compares with Git. The database down: the exchange fails closed.
- **Validation:** unit tests; integration tests on Postgres 16 with `auth_app` as `NOSUPERUSER NOBYPASSRLS`; every annex test; a mutation test per protected gate.

## Recovery test (stateful)

`restore_pin_reconcile`, in the isolated runtime of `docs/evidence/auth-d98-claims/restore-test-plan.md`: restore an `auth` backup taken before a pin change, start the pods, and check that the next reconcile makes grants, levels and principals equal the current file, that a grant revoked after the backup stays revoked, and that tokens captured before the restore live at most 240 seconds. `auth` keeps one restore mechanism (CNPG PITR).

## Rollback

- Every migration is expand-only; no `migrate -down`. Removing a trigger is a new forward migration.
- Git flags turn off the reconciler (`OWNER_PIN_ENABLED`), the workload endpoint and delegation. With the reconciler off, owner roles stop being issued and levels fall to `internal`.
- A reverted image ignores the new tables. The `user_roles` trigger stays and refuses every writer without an active grant, whichever image runs, and no image from before AUTH-D98 can mint an ingestion token.
- An owner-signed empty pin (`serial` plus 1) removes all owner state. A pin cannot go back to a lower `serial`.

## Protected gates (2A.4)

| Gate | Assertion | Threshold |
| --- | --- | --- |
| ADC-G1 | The pin is accepted only if signed by the anchored key with a rising serial | 0 unsigned, wrong-key, rolled-back or malformed files accepted; 0 runtime-written trust anchors |
| ADC-G2 | Owner roles and levels above `internal` come only from the reconciler | 0 grants from any other path; 0 owner roles in non-ingestion tokens |
| ADC-G3 | Workload tokens and delegation follow P5 and P6 | 0 tokens in the refused cases; chain level equals the minimum in 100% of cases |
| ADC-G4 | Every C lowering raises the epoch in the same transaction | 100% of annex section 2 paths |
| ADC-G5 | Tenant isolation on the new tables | 0 cross-tenant rows |
| ADC-G6 | `restore_pin_reconcile` passes | Pass |
| ADC-G7 | A privileged account's passkey changes need a fresh assertion | 0 changes without one |
| EG4 (IS-0) | The amended D98 schema validates and its negative fixtures fail | Re-run passes |

Each gate needs three roles: a specification owner (the owner, by approving this plan), a gate-test implementer independent of the builder (row O141), and an approver independent of both. The builder never writes these tests.

## Owner decisions and authorizations

**OD-2 to OD-9 decided 2026-10-31, recorded 12:11 UTC:** the owner typed "follow recommendations on OD-2 to OD-9" in an interactive turn of the planner session (quoted in the PR 781 comment). Each of those bullets below is decided as its recommendation. This is not a plan approval and authorizes nothing. Still owed, by the owner: the OD-2 key and its custody ledger row, the OD-7 lane-exclusion pull request, and the OD-9 acceptance row, which goes in a ledger pending file with the approval, not in this plan.

- **OD-1 Grant authority. Decided 2026-10-31 12:09 UTC: offline signature.** The owner typed "Approve OD-1" in an interactive turn of the planner session, in reply to the question whether grants are made by an owner-signed key and not by a WebAuthn ceremony (quoted in the PR 781 comment). It decides this one option only and approves nothing else. Alternative not taken: a per-request WebAuthn ceremony on an API route, which needs a client that does not exist and brings PS12, PS20, PS25 and PR30 back in full (annex section 7).
- **OD-2 Key custody.** The owner generates the hardware-held key and records its fingerprint in a credential-custody ledger row. The plan names no key material or custody place.
- **OD-3 Roles.** Recommended: only `scan-exception-approver` now (D107 needs it). The other two wait for checklist item 14 and the second human.
- **OD-4 Level cap.** Recommended: `restricted` for the file's tenant-admin levels; `executive_only` stays blocked.
- **OD-5 Agents and delegation.** Recommended: keep them in C, built last (C-4, C-5, each behind a flag), so D107 does not wait for them. The owner may split them out.
- **OD-6 Order against the AUTH-D98 deploy.** Row O138 ends at this plan's approval. Recommended: the first pull request (C-0) turns the old platform route off by a Git flag, so AUTH-D98 and ROLE-1 deploy without the gap. Ingestion IS-1 then tests at `public` until C-2 ships.
- **OD-7 Lane exclusion (PS22).** Recommended: an owner-merged pull request lists the pin verifier, reconciler, grant store and their tests as never in the app lane (guide 2B.1, `scripts/check-app-lane-paths.py`), so a later agent-merged lane change cannot weaken them.
- **OD-8 JWT key.** Recommended: unchanged. A separate ingestion key protects nothing against a pod-secret leak, since both keys sit in one pod.
- **OD-9 Accept two residuals** (one ledger row at approval). **R-1:** the anchor's integrity rests on the owner-only merge of the manifest and `scripts/check-*`, a process control with one shared account; the owner compares the metric `auth_owner_pin_info` with the offline custody copy after every deploy that touches auth-service. **R-2:** a holder of the `auth_app` database credential can plant rows; the loaded file still bounds what is issued. Recommended: accept both.
- **Authorization A (Section 12, before authoring):** write and test P1 to P8 in `services/auth-service`, its migrations, the claims schema, `scripts/check-owner-pin.py`, the manifests (unmerged) and `docs/runbooks/owner-pin.md`, locally and in CI only. A branch that touches `.github/` needs the owner's OK before the push (`AGENTS.md` Section 12). No cluster write, no secret read.
- **Authorization B (Section 12, a tenant-data read):** the first pin names user IDs that must be read from the `auth` database, IDs only. It needs its own message.
- **Authorization C (later):** deploy (Argo CD sync of image, migrations and ConfigMap), in its own message naming the commands, the identity and an expiry. The owner merges every deploy pull request.
