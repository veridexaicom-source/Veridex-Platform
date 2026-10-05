# Ledger O16: audit of the six requirements, 2026-10-05

**Purpose.** Ledger row O15 condition 3, as extended by O16, bars tenant or production data in the auth database and the unit 52 ForwardAuth binding until six requirements are met and their evidence is part of unit 51's exit gate. Unit 51 is closed (O32). This report audits each requirement so the owner can decide whether the bar is satisfied. **It is not a decision, and it does not lift anything.**

**Method and labels.** Repository reads at `origin/main`; a local Postgres 16 built from the repo's migrations (schema version 39, the live schema version per the status file) with the two production roles; the Auth Service integration tests run against it; read-only reads of the live cluster through `vm-readonly` and `kubectl get`. `VERIFIED` is used only for what was observed directly in code, the local schema, test runs or the live cluster. The live auth database itself was **not** read: the read-only identity cannot reach it. A read-only script for that is part of this change (section 4).

## 1. Result

| # | O16 requirement | Repository and local-schema evidence | Live evidence | Verdict |
|---|---|---|---|---|
| 1 | Runtime role is non-owner, non-superuser, non-`BYPASSRLS`; migrations applied by the owner | `VERIFIED` | Not read: needs section 4 (R1a to R1c) | **Met in the repo; live check pending** |
| 2 | Tenant set per transaction with `set_config(..., true)`, never session-wide on a pooled connection | `VERIFIED`, **but by a different mechanism than the wording** | Counter read (section 3) | **Met in substance, not literally: a recorded design decision the owner should acknowledge** |
| 3 | `admin_bypass` removed, RLS FORCEd on every tenant-scoped table | `VERIFIED` | Not read: needs section 4 (R3a to R3d) | **Met in the repo; live check pending** |
| 4 | Pre-tenant paths use a narrow, reviewed cross-tenant mechanism, not a blanket bypass | `VERIFIED` | Not read: needs section 4 (R4a, R4b) | **Met in the repo; live check pending** |
| 5 | Every table without RLS is classified, with the reason recorded | `VERIFIED`, with one small gap | Not read: needs section 4 (R5) | **Met, one gap: `schema_migrations` has no recorded reason in the database** |
| 6 | Adversarial tests as the real runtime role through the real code path | `VERIFIED` (passes today and in CI) | Cross-tenant T6a and T6b through the real API, 13 of 13 on 2026-10-05 | **Met** |

## 2. Requirement by requirement

**1. Role.** `kubernetes/platform/databases/auth/10-cluster.yaml` declares the managed role `auth_app` with `login: true`, `superuser: false`, `bypassrls: false`, `inherit: false`, `createdb: false`, `createrole: false`, `replication: false`, and a separate owner secret (`authuser`). The Deployment's `migrate` init container reads `auth-db-credentials`; the `auth-service` container reads `auth-db-app-url`. In the local schema every table is owned by `authuser`, and `auth_app` owns none. **What is not verified:** the two Secrets are SOPS-encrypted, so which role is inside `auth-db-app-url` is `DOCUMENTED` by the manifest and the design, not read. The live check R1c answers it: a connection as `auth_app` is open and no superuser or `BYPASSRLS` role other than `postgres` is connected.

**2. Tenant context.** O16 asked for a transaction-local setting. The implementation is two mechanisms (`services/auth-service/internal/store/db.go`):
- `InTenant` runs `set_config('app.current_tenant_id', $1, true)` inside one transaction, for flows that need several statements to be atomic.
- A pool `BeforeAcquire` hook (`applyTenant`) runs `set_config(..., false)`, which **is session-wide**, on **every** checkout: the acquiring context's tenant and platform mark, or the empty string when it has none. A failed write destroys the connection instead of handing it out with a stale scope. The last value written is cached on the connection to skip the round trip when unchanged.

The design records this as a decision of 2026-09-27 (phase 2c-3), with the rejected alternatives (a transaction per request changes commit semantics and holds a connection through bcrypt and Redis; one `InTenant` per store method means rewriting 129 methods into closures) in `docs/architecture/auth-service-rls-design.md` section 2. What O16 was protecting against is a tenant leaking across requests on a pooled connection, and the hook closes that by resetting on every checkout. Checked directly:
- There is exactly one pool in the service (`internal/store/postgres.go:24`), and it installs the hook through `ConfigureTenantScoping`. `VERIFIED` by search.
- The only `set_config` calls outside tests are the hook (session) and `InTenant` (transaction). `VERIFIED` by search.
- `TestTenantHookScopesEveryCheckout`, `TestInTenantScopesStoreMethods`, `TestInTenantRejectsReentry` and `TestPlatformScopeHookSetsAndClears` pass against the local schema as `auth_app`.

**The honest reading:** the literal words of O16 requirement 2 ("never session-wide") are not met; the purpose is, by a different, recorded and tested mechanism. Whether to accept that as satisfying O16 is the owner's call. The residual risks of the hook design: it relies on the connection's cached value matching the session; any future code that issues its own session-wide `set_config` would break that (none exists today), and a code path that obtained a connection without the pool would skip the hook (none exists; one pool).

**3. Bypass and FORCE.** On the local schema built from the repo's migrations: 33 base tables have RLS enabled **and forced**; none is enabled but unforced; no policy is named like `admin_bypass`; no FORCEd table is left without a policy. The policy families are `tenant_isolation` (25), `platform_scope` (33), `shared_catalogue` (3, SELECT-only, the shared System catalogue) and `definer_lookup` (5). The only policies that admit every row (`USING true`) are the five SELECT-only `definer_lookup` policies, granted to the table owner role alone. The CI test `TestRLSLint` enforces all of this against the catalog on every change and passes.

**4. Cross-tenant mechanism.** Nine `SECURITY DEFINER` functions exist, owned by the owner role: seven `auth_resolve_*_tenant` resolvers (activation, login, refresh token, reset token, SCIM token, SSO provider, user), `audit_ensure_partitions`, and `auth_bump_rbac_generation`. `EXECUTE` is held by `authuser` and `auth_app` only (the bump function by `authuser` only); none is executable by `PUBLIC`. This is the narrow, named mechanism, not a blanket bypass.

**5. Classification.** Three base tables have no RLS. `licenses` and `rbac_generation` carry a database comment `rls-exempt: <reason>` (global reference data; one global counter). `schema_migrations` (the migration tool's own table) has **no comment**: the lint excludes it by name in code (`rls_lint_integration_test.go:53`), so its classification is recorded in a test, not in the database or a document. A small gap, not a leak. `TestRLSLint` fails any other table without a policy or an exemption reason.

**6. Adversarial tests.** These run as `auth_app` (`TEST_APP_DATABASE_URL`) against the production schema, and passed on 2026-10-05: `TestRLSEnforcementEveryTable` (every one of the 33 tables: as tenant A, a read of tenant B rows returns nothing and an update, delete or insert of them is refused), `TestRLSEnforcementStoreMethods` (the real store code), `TestRLSEnforcementSystemCatalogueReadOnly`, `TestRLSEnforcementPartitionsNotReachable`, `TestRLSPoliciesSafeForNonOwner`, `TestRLSLint`, `TestPlatformScopeEnforcement`. They also run in the Auth Service CI job with the same two roles. Through the live API, cross-tenant T6a and T6b passed 13 of 13 on 2026-10-05 (`in-cluster-t1-t8-t16-20261005T060534Z.txt`).

## 3. Live read: unscoped checkouts

`auth_db_unscoped_checkouts_total`, summed over the two live pods (about five hours of uptime, since the 02:26Z rollout, which includes the 2026-10-05 test runs), read through `vm-readonly` on 2026-10-05:

| method | count | meaning |
|---|---|---|
| `other` | 7702 | readiness pings and transaction starts (the design's expected category) |
| `resolver` | 32 | the tenant resolvers, unscoped by design |
| `UserStore.GetByEmailGlobal` | 5 | login for an email that matched no tenant |
| `UserStore.GetActivatableByEmailGlobal` | 3 | the same, for activation |
| `PasswordResetStore.IsUsable` | 2 | reset token that matched no tenant |
| `SSOStore.GetByIDAnyTenant` | 2 | unknown SSO provider (check T11) |
| `TokenStore.GetRefreshToken` | 1 | refresh token that matched no tenant |

The design says "An unknown secret leaves the context unscoped, and the original lookup still runs and fails as before", and its enforcement entry condition on 2026-09-28 was only `method="other"` in production. Six named methods now appear, each with a small count and each a pre-tenant path for an identifier that resolved to no tenant. That is consistent with the design, and with FORCE and no bypass those queries return nothing. The association with the test runs is inferred from the method names and the counts; the counter does not record the cause. Not automated: nothing alerts on a **new** unscoped method.

## 4. The live catalog check

`scripts/Test-AuthRlsLive.ps1` (new, owner-run, break-glass kubeconfig, no Bitwarden) runs `scripts/auth-rls-live-audit.sql` on the auth primary. Every statement is a `SELECT` inside `BEGIN READ ONLY ... ROLLBACK`; the script refuses to send a file that contains a statement that could write, and the first check proves the transaction was read only. It checks R1a to R1c, R3a to R3d, R4a, R4b and R5 (12 lines) and writes `docs/evidence/unit-51/o16-live-audit-<utc>.txt`. Run:

```
.\scripts\Test-AuthRlsLive.ps1
```

Tested here against the local schema: 11 of 11 checks pass on the healthy schema; seven deliberate violations each produce the matching `FAIL` (BYPASSRLS on the runtime role; FORCE removed from a table; an `admin_bypass` policy re-added; a definer function granted to `PUBLIC`; a new table with no RLS and no reason; the runtime role owning a table; RLS enabled on a table with no policy); with no `auth_app` connection R1c fails; a catalog snapshot is identical before and after a run; a SQL file with a write statement, a file not wrapped in a read-only transaction, and a kubeconfig for another cluster are each refused (`scripts/tests/auth-ops/Test-AuthRlsLive.ps1`, 7 of 7).

## 5. What would still need deciding

1. Run the live catalog check (section 4) and keep its evidence. Until it has run, requirements 1, 3, 4 and 5 are met in the repository and the local schema, not read in the live database.
2. Decide whether requirement 2's recorded mechanism satisfies it (section 2).
3. Decide whether the missing recorded reason for `schema_migrations` matters; the smallest fix is a line in the RLS design doc, not a database change.
4. Only then decide whether O15 condition 3 and O16 are satisfied. That decision, if made, is a new ledger row; row O32 deliberately made none.

## 6. Limits

- The local schema is built from the repo's migrations, not read from the live database; the two should match (the live migration version was 39 on 2026-09-29), and the live check is what proves it.
- The repo tests run as the CI roles, which mirror but are not the production roles' secrets.
- The live metric read covers about five hours of pod uptime.
- Only the auth database is in scope. Other services' tenant isolation (the O17 items 23 to 25) is not covered.
