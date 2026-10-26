# AUTH-D98 build: evidence

| Field | Value |
| --- | --- |
| Plan | `AUTH-D98`, revision 8, commit `0724f5a0eb287ec150ec8894d4a1f1e79211deab`, approved 2026-10-26 (PR 757 comment; PR 757 merged at `b7e8ba5a`; rows O138, O139) |
| Tier | A (lean operating guide 2A.4 and 2A.5) |
| Role | Builder, Claude Code session `97954d89-50f7-489e-b094-a30ebf436a60` (`claude-opus-5-5`) |
| Base | `origin/main` at `b7e8ba5a` |
| Authorization 1 | Quoted below |
| Proof class | `unit` locally; `integration` in CI (no local Docker). Nothing is deployed: Authorization 2 is needed for that |

## Authorization 1 (AGENTS.md Section 12)

The owner typed this in an interactive turn of this session on 2026-10-26 (recorded 07:50 UTC):

> I authorize building AUTH-D98 (approved revision 8): code, migrations, the D98 claims schema, tests and docs/runbooks/auth-restore.md in services/auth-service and schemas/ingestion/auth-claims/v1, local and CI only, no cluster writes and no secret reads, valid until 2026-11-02.

No cluster write and no secret read was made. One file outside the named paths changed: a dated update in `docs/evidence/ingestion/phase-is-1/entry-conditions.md`, which the approved plan requires (PR43). It is an evidence note, not a trigger area.

## What was built

| Item | Where |
| --- | --- |
| C1 Clearance | `migrations/042_user_clearances.up.sql` (table `user_clearances`, FORCE RLS with `tenant_isolation` and `platform_scope`, CHECK that `max_assignable_level` is at or below `clearance_level`); `internal/store/clearance_store.go`; `internal/handler/clearance.go`: `PUT /v1/tenant/users/{id}/clearance` (limited by the granter's own `max_assignable_level`; `executive_only` refused) and `PUT /v1/admin/users/{id}/ingestion-clearance` (capped at `internal`; refuses a self-target, impersonation and service tokens, and any target that is not an active tenant admin of a customer tenant; audit entry plus the `auth_platform_clearance_set_total` counter) |
| Create paths store `public` (PS34) | Structural. The levels live in their own table, which no create, invite, SCIM, SSO or user-update statement names, so a new user has no row, and no row means `public` |
| C2 Departments | `department_ids` from `users.department_id`, in the ingestion token |
| C3 Actor type | `actor_type` `user` in the ingestion token. Service tokens are refused at exchange, and no agent principal exists |
| C4 Revocation epoch | `user_clearances.revocation_epoch`. Migration 042's triggers raise it in the same transaction on every write path in annex section 1, whichever code path makes it: department change, a user leaving active, deletion, a direct `user_roles` row removed (a role deletion cascades), and a tenant leaving active. The clearance endpoints raise it when they lower a level |
| C5 Exchange | `internal/service/ingestion_exchange.go` and `internal/handler/ingestion_exchange.go`: `POST /v1/token/exchange` (RFC 8693, form-encoded), served only when `INGESTION_TOKEN_EXCHANGE_ENABLED` is true (default false). It reads everything fresh from Postgres under the subject's tenant scope. It refuses impersonation, service and ingestion subject tokens and any `actor_token`. It refuses a subject at or before its migration 041 cutoff (read from Postgres; an error fails closed), and an inactive user or tenant. `exp` is at most `iat + 240` and never after the subject's `exp`. Rate limited like the other token routes |
| C6 Roles | `internal/store/role_store.go`: the D98 names, `superadmin` and `tenant-admin` are reserved on Create and Update, compared case-folded and trimmed, so the rename-to-`superadmin` hole on main is closed. The tenant-admin rename returns 422. A D98 role is issued only from a direct `user_roles` row on a system-tenant role row. Only `department-admin` is issuable, and migration 042 seeds it. Gated tenant-admin `department-admin` grant and revoke: `POST` and `DELETE /v1/tenant/users/{id}/department-admin` |
| C7 Contract | `schemas/ingestion/auth-claims/v1/claims.schema.json`: `aud` (always `ingestion`) and `jti` added, `scan-exception-approver` added, and the agent exclusion widened to every approver role |
| Runbook | `docs/runbooks/auth-restore.md` |
| Claims plumbing | `internal/auth/jwt.go`: the verified claims now carry `token_type`; `internal/store/access_cutoff_store.go`: `AccessCutoffFor` |
| API contract | `internal/handler/openapi.json`: the four new routes. The exchange route is served only with the flag, so the drift test, which builds the router without it, does not see it |

## Builder deviations from the approved text

1. **Triggers instead of a call on each write path (C4).** The epoch rises in database triggers, so a path added later cannot skip it. This is stronger than the plan text.
2. **Levels in their own table (C1, PS34).** The create paths needed no change, because none of them can name the columns.
3. **Reserved-name block computed at each exchange.** The plan said to count reserved-name tenant roles in platform scope at startup and after each rename or delete, and block the tenant until the count is 0. The build instead counts that tenant's roles at every exchange, in the subject's own tenant scope, where RLS shows exactly those roles. A query error fails closed. The block is always current, so PR42 and PS36 (re-checking after a rename or a delete) cannot arise.
4. **`aud` and `jti` optional in the v1 schema (C7).** The plan said "required". The existing v1 compatibility test (`test_v1_never_drops_a_property_or_requires_a_new_one`, part of IS-0 EG4) forbids requiring a new field in v1, and it fails if they are required. The issuer always sets both, and AD-G2 tests that.
5. **Owner alert.** The alert signal is an audit entry flagged `owner_alert` plus the counter `auth_platform_clearance_set_total`. The alert rule that pages on it is a monitoring manifest, which belongs to Authorization 2.
6. **Same-granter refusal not built (PR41).** `user_roles` keeps no granter, and that gap is accepted by row O138 (PR45).

## Checks run (local)

- `go build ./...`, `go vet ./internal/... ./cmd/...`, and `go vet -tags integration ./...`: clean.
- `go test -count=1 ./...` (unit): pass, except `TestVerifyPasswordConstantTime_NoTimingOracle` in `internal/auth`. That one is a timing test of code this change does not touch, and it passed three times running alone (`-count=3`); it is flaky on this laptop.
- `pytest tests/test_ingestion_classification_schemas.py`: 68 passed, including the v1 compatibility guard.
- Integration tests (Postgres) run in CI only, because Docker is not available here.

## Protected gate tests (2A.4)

The builder wrote no protected gate test. AD-G1 to AD-G6 and the IS-0 EG4 negative fixtures are written by an independent gate-test implementer in this pull request, from the annex test list. The builder's own tests cover two helpers only: `LevelRank` and `NormalizeRoleName`.

## Not done here

- Deployment (Authorization 2).
- The owner-alert rule.
- The lows PS35 (granter record) and PR46 (one-superadmin note), which are covered by O138 and OD-7.
- The follow-up plans AUTH-D98-B and AUTH-D98-C.

## Builder fixes after the gate tests (2026-10-26)

The independent gate-test implementer's tests (head 42377f9e) found three defects. The builder fixed them without editing any gate test:

1. Migration 042's seed of the system `department-admin` role ran without platform scope, so FORCE RLS refused it when the migration ran as the owner. The seed (and the down migration's delete) now set `app.platform_scope` first, as migration 038 does.
2. A superadmin, whose own tenant is the system tenant, could create approver-named roles there and grant them (AD-G1). `RoleStore.Create` now refuses every D98 role name in every tenant (the one `department-admin` row comes only from migration 042), and `RoleStore.AssignToUser` refuses any role named as an approver role (`ErrRoleNotGrantable`, 422 `role-not-grantable` on the admin assign route).
3. Nothing tied `user_clearances.tenant_id` to the user's own tenant (AD-G5). A BEFORE INSERT/UPDATE trigger now refuses a row whose tenant differs from the user's.

Local checks: `go build`, `go vet` (with and without `-tags integration`) and `go test ./...` pass; `TestVerifyPasswordConstantTime` failed once from timing and then passed 3/3. Integration gate tests run in CI.

## Builder fix after the RLS guard fixture (2026-10-26)

An independent gate-test implementer added `user_clearances` rows to the RLS guard's `seedTenantGraph` (1e9ef8ea). The guard then showed that the tenant-check trigger, which fires before RLS, refused a cross-tenant insert with its own error instead of the policy's 42501. The trigger now leaves a row outside the writer's scope to RLS and checks only rows that RLS would admit. Locally on a fresh database: `internal/store` passes (RLS guard included), all 20 AUTH-D98 gate tests pass, and a probe in tenant A's scope that labels a tenant-B user as tenant A is still refused by the trigger.

## Build review round 1: fixes (2026-10-26)

First passes on `040adc72`: Reviewer CHANGES REQUIRED (`build-review-reviewer-pass1-2026-10-26.md`), Security Reviewer APPROVE WITH FIXES (`build-review-security-pass1-2026-10-26.md`). One fix round:

| Finding | Fix or record |
| --- | --- |
| R1 | `SetTenantClearance` refuses a target that holds the system `tenant-admin` role, self included (403 `target-is-tenant-admin`). Open for the planner or owner: a tenant admin can still set a plain user's levels (up to their own limit), and a superadmin can later promote that user. Closing that changes C1, so it is not done here. |
| R2 | Gate-test implementer provenance, below. |
| R3 | Recorded as a hard precondition of deployment, below. The audit entry stays best-effort like the other admin paths; the alert signal is the in-process counter, which is incremented before the audit write. |
| R4, S5 | The IS-1 entry conditions now require ingestion's verifier to check the signature, `aud = ingestion` and a non-empty `jti`. No owner record accepts the change of C7's "required" to optional; the owner decides it (2A.3). |
| R5 | For the gate-test implementer (an AD-G1 case that reaches the count). |
| R6, S2 | `ReservedNameRoleCount` now compares in Go with `NormalizeRoleName`, the same rule as Create and Update. Open: zero-width and lookalike names are not refused; tokens are unaffected because they use system rows by exact name. |
| R7 | Rollback note corrected below. |
| R8 | The runbook now says the restore test has not run and the runbook is unproven. |
| R9 | Open, low: the granter's limit is read outside the write transaction, and exchange reads are separate statements. |
| R10 | No change. |
| S1 | Login and impersonation tokens now take a reserved role name (`superadmin`, `tenant-admin`, the D98 names) only from the system tenant's own `is_system` row (`store.IssuableInToken`), so `admin:*` and `TenantAdminGuard` no longer trust a tenant-owned row with that name. Open: whether such a row exists in production needs an owner-authorized tenant-data read; after this fix it would grant nothing. |
| S3 | Config refuses to start if `AUDIENCE`, `TEMPORAL_TOKEN_AUDIENCE` or `WORKLOAD_IDENTITY_AUDIENCE` is `ingestion`. The deployed values are `auth.veridexeai.com`, `temporal-frontend` and `veridex-auth`. |
| S4 | Exchange refuses a system-tenant subject. |
| S6 | Every migration 042 function sets `search_path = pg_catalog, public`. |
| S7, S8 | Recorded; S8: only the owner merges (the PR changes `.github/`). |

Local checks after the fixes: `go build`, `go vet` (both tag sets) and unit tests pass; on a fresh database the integration suites of `internal/store`, `internal/service`, `internal/handler`, `internal/middleware` and `internal/router` pass, including every AUTH-D98 gate test and the RLS guard.

### Gate-test implementer provenance (R2)

Both gate-test commits were made by subagents spawned by the builder session (`97954d89-50f7-489e-b094-a30ebf436a60`). Each was a fresh general-purpose agent, not a fork, so it started without the builder's conversation, and each ran on `claude-opus-5-5` (model IDs counted in its transcript):

| Commit | Content | Subagent |
| --- | --- | --- |
| `42377f9e` | AD-G1 to AD-G5, the EG4 fixtures, the restore test plan | `agent-ad5b56bdacff43971` |
| `1e9ef8ea` | `user_clearances` rows in the RLS guard | `agent-a3a5d47a2fb56a495` |
| `087458ef` | Gate cases for the first build review (R1, S1, S3, S4, R5), each proven by a mutation that reverts its fix | `agent-a52975504d3b748b6` |

None is the builder, the Reviewer (`agent-a663b6d45a8b11cdb`) or the Security Reviewer (`agent-afa63a90c42a9849a`). All share the same model and the same parent session; whether that is independent enough for 2A.4 is the owner's call.

### Deployment precondition (R3)

The clearance and `department-admin` endpoints are not behind the exchange flag, so they go live with the image. The vmalert rule on `auth_platform_clearance_set_total` must ship in the same sync as the image. Authorization 2 must name both; deploying the image without the rule leaves row O138's compensating control absent.

### Rollback note (R7)

Reverting the image does not stop migration 042's epoch triggers: they keep writing `user_clearances`. Every write is tenant-matched under RLS, and the old image never reads the table, so no failure is known. The plan's "a reverted image ignores the new columns" is true only of the application.

## Final review passes (2026-10-26)

Final full-context passes on `2eedd003` (CI green): Reviewer APPROVE WITH FIXES (`build-review-reviewer-final-2026-10-26.md`), Security Reviewer APPROVE (`build-review-security-final-2026-10-26.md`). That is two passes per role, within 2A.5.

| Finding | Decision |
| --- | --- |
| F2 | Fixed: the provenance paragraph now says "None". |
| F1 | Open, for a separate change. `GetUserPrincipal` (`internal/handler/internal_service.go`) returns role names unfiltered to hitl-service's break-glass revalidation, so a pre-existing tenant row named `superadmin` or `tenant-admin` would be reported as that role. |
| T1 | Open, for the same separate change. Any role name becomes a `<name>:read` scope, and `AdminGuard` admits any `admin:` prefix, so a tenant role named `admin`, once a superadmin assigns it, passes `AdminGuard`. Older than this PR. |
| T2, T3 | Recorded (T3 is a notification leak only). |

F1 and T1 are left out of this PR on purpose: both predate it and lie outside plan AUTH-D98, and fixing them here would put an unreviewed code head in front of the owner's merge. They are one fix ("role authority by row, not by name"), a security-controlling path that needs the owner's authorization as its own change.
