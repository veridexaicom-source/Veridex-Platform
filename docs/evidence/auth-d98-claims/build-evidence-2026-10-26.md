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
