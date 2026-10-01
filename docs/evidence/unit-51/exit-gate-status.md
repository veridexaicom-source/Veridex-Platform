# Unit 51 (Auth Service) — exit-gate status

**Captured:** 2026-09-29T21:13Z, read-only identity (`veridex-operator`), no cluster writes.
**Source revision:** `origin/main` `c2c9f556b93b04b5166efc1ccedc5ed3de213411`.
**Last updated:** 2026-10-01 (items 8, 9, 10 and §2 from the 2026-10-01 runs). Items 2–7 still show the 2026-09-29 capture, taken before image `4e524fd0` (#338) was deployed. Re-capture them against the current image before closure.
**Gate definition:** `docs/Engineering Documents/sequential-service-build-plan.md` §3 (standard exit gate) and unit 51 (line 129).
**Verdict:** **NOT PASSED.** Of 13 standard items, 6 are met as captured (items 2–5 and 7 need re-capture, see above), 4 are partial (6, 9, 10, 11) and 3 are open (1, 12, 13). The permission-cache defect found here (§3) was fixed, deployed and passed its in-cluster test (T5a/T5b, 2026-10-01).

This file records status only. It is not a closure.

## 1. Standard exit gate (plan §3)

| # | Item | Status | Evidence |
|---|---|---|---|
| 1 | Rendered-manifest validation and policy results | Open | Not captured in this run. |
| 2 | Commit SHA and immutable digests | **Met (2026-09-29; re-capture needed)** | Deployment `auth-service` init `migrate` and container `auth-service` both `ghcr.io/veridexaicom-source/veridex-auth-service@sha256:81d4e6c1ca66819f166a5020acdbaafb9852e7910f68009dbb5f8b37db7f940b`; running pods report the same `imageID`. Superseded: Git now pins `sha256:4e524fd0874f44bf69e9c8f51bfb3c0cf258d5c66941f66476ee0fa4f539cbe8` (#338) in `deployment.yaml` and `audit-worm-cronjobs.yaml`; the running pods' `imageID` has not been re-captured. Gap: the binary logs `version: dev`, `build_time: unknown` (build is not stamped; the digest still identifies it). |
| 3 | Argo revision, Synced, Healthy | **Met (2026-09-29; re-capture needed)** | `auth-service`, `auth-cnpg`, `auth-redis`, `auth-safeguards`: all `rev=c2c9f55…`, `Synced`, `Healthy`, last operation `Succeeded`. Path `kubernetes/applications/auth-service`, reconciled 2026-09-29T21:11:54Z. |
| 4 | Rollout, replicas, readiness, restarts | **Met** | spec 2 / ready 2 / available 2 / updated 2, generation 10 = observed 10. Pods `…-5wx6l` (veridex-agent-1) and `…-vpcxz` (veridex-agent-2), ready, 0 restarts. HPA 2–5 at 2% CPU. PDB `auth-service` minAvailable 1. |
| 5 | Ready EndpointSlices | **Met** | `auth-service` 8080 (2 endpoints), `auth-service-metrics` 8080 (2), `auth-rw` (1), `auth-ro` (2), `auth-r` (3), `auth-redis` (1), `auth-metrics` (3). |
| 6 | In-cluster readiness, dependency and negative-connectivity tests | Partial | Startup probe 200 in both pod logs; migrations applied. Default-deny plus 5 valid CiliumNetworkPolicies present. No negative-connectivity test run (needs a probe pod: a cluster write). |
| 7 | Structured-log check | **Met (current pods)** | 0 `error`/`warn`/`fatal`/`panic` lines in either `auth-service` container since start (2026-09-29T14:06Z); `migrate`: "migrations applied successfully". Loki (earlier pods) not queried: needs Grafana admin. |
| 8 | VictoriaMetrics scrape and loaded alert rules | **Met** | Scrape: `up` = 1 for both auth-service targets and all 3 CNPG exporters. Rules: audit-chain groups (`auth-audit`, `auth-audit-capture`, `auth-audit-anchor`) plus the `auth-service` group (#341, merged f6f5232). Read live 2026-10-01 from vmalert's own metrics: Argo `monitoring` Synced/Healthy at f6f5232, config reload successful, all 5 auth-service rules loaded with 0 evaluation errors and none firing (AuthServiceDown, AuthServiceReplicaDown, AuthRevocationCheckFailingOpen, AuthServiceServerErrors, AuthDatabaseUnscopedQuery). |
| 9 | Unit-specific happy/failure/retry/restart/duplicate tests | Partial | In-cluster: JWT/JWKS, expiry, JTI revocation, cache invalidation and tenant isolation met (§2, 11/11 on 2026-10-01). Open: WebAuthn/SAML in-cluster; no separate retry, restart or duplicate test recorded. |
| 10 | Tenant-isolation and authorization tests | Partial | In-cluster: T6a and T6b (cross-tenant refusal, incl. `/v1/rbac/check`) passed 2026-10-01 (§2). Deny-wins RBAC is covered by CI integration tests only, not exercised in-cluster. |
| 11 | Persistence and restore evidence | Partial | CNPG `auth`: `ContinuousArchiving=True`, `LastBackupSucceeded=True`; nightly backups completed 2026-09-27, 28, 29. No restore test for `auth` recorded. |
| 12 | Second-sync no-diff | Open | Needs an Argo sync (write). |
| 13 | Rollback or roll-forward rehearsal | Open | Needs a write. |

Resource use (VictoriaMetrics, 24h): working set peak 11.7 MiB against 128Mi request / 512Mi limit; CPU throttling 0.

## 2. Unit-specific requirements (plan unit 51)

CI: workflow `auth-service` on `main` succeeded for the live commit (run 36603829436, unit + `-race` integration). This is unit/integration evidence, not in-cluster verification.

| Requirement | Existing test coverage (CI) | In-cluster |
|---|---|---|
| JWT / JWKS | `TestStaticJWKSManager_ValidatesWithoutNetwork`, `TestBuildPublicKeySet_*`, `TestRotation_NoRejectionWindow` | **Met** (T1a, T1b, T2; 2026-10-01 13:15Z) |
| Expiration | Invite and impersonation expiry only; **no access-token `exp` rejection test found** | **Met** (T8: 401 after the 905 s lifetime, 2026-10-01 13:58Z) |
| JTI revocation | `TestD170_*`, `TestMembershipLifecycle_ForwardAuthCutoff_*`, refresh/revoke tests | **Met** (T3 refresh revoke, T4 access cutoff) |
| Deny-wins RBAC | Logic present; integration tests for a grant flipped to deny (#324) and an attached deny permission (#331). The schema allows one row per (tenant, resource, action), so deny-beside-allow cannot occur | Met at integration level; not separately exercised in-cluster |
| Permission-cache invalidation | Fixed (#324); cache now keyed by RLS scope (#336) | **Met** (T5a/T5b: revoked at the next call) |
| Tenant isolation | `TestRLSPoliciesSafeForNonOwner`, cross-tenant tests, #336 binding tests | **Met** (T6a; T6b failed 10:16Z, found the /v1/rbac/check leak, fixed #336/#338, passed 13:15Z). Tier 2: `tier2-pr336-2026-10-01.md` |
| WebAuthn / SAML | `TestWaveD_WebAuthn_*`, `TestValidateProviderConfig_SAML` (config only) | Open |

## 3. Blocking defect: RBAC permission cache is never invalidated

- `internal/cache/rbac_cache.go`: effective permissions are cached in Redis under `rbac:<userID>` for `RBAC_CACHE_TTL` (default `5m`, `internal/config/config.go:34`).
- `RBACCache.Invalidate` has **no production caller** (repository search). The pub/sub listener started in `cmd/server/main.go:154` therefore never receives a message.
- Effect: after a role, group membership, group role or permission is removed, `POST /v1/rbac/check` can still return `allowed` for up to 5 minutes per user.
- Scope: effective permissions come from six tables (`permissions`, `user_permissions`, `role_permissions`, `user_roles`, `group_roles`, `group_members`, `internal/store/permission_store.go:119`), and role or group writes change many users at once, so per-user invalidation calls would be easy to miss.

**Fixed and deployed (2026-09-29).**

- Fix: PR #324 (merge `a6b5483`), migration 039 `rbac_generation`, with 14 adversarial integration tests and mutation tests (see PR).
- Deploy: PR #325 (merge `ed93b87`), image `sha256:a4b4d38b573981693e23cbf5d6f69efd4e45e0293da5b5a47cddd035a44a3f81`.
- Rollout, read-only at 22:27Z: Argo `auth-service` Synced/Healthy at `ed93b87`. Pods `auth-service-bf4c48684-blwbf` and `-pv62f` are ready on the new digest with 0 restarts. The `migrate` init container exited without error on both. 0 error/warn lines. `up` = 1 on both. The `audit-worm-anchor` and `audit-worm-verify` CronJobs are on the new digest.
- Schema, by break-glass read-only query (`psql -d authdb` in `auth-1`), run by the owner in their own terminal on 2026-09-29. It returned `schema_migrations` = `39|f`, `rbac_generation.generation` = `1` (no RBAC write since the migration), and 14 `rbac_generation%` triggers (12 bump + 2 guard).
- Still open: the in-cluster revocation test. No RBAC traffic exists yet (`rbac_cache_*` counters at 0).

## 4. Break-glass log

| When (UTC) | Who | Credential | Action | Scope | Result |
|---|---|---|---|---|---|
| 2026-09-29 | Repository owner, own terminal | `veridex-netcup-breakglass.yaml` | `kubectl exec auth-1 -c postgres -- psql -d authdb -tAc "SELECT version, dirty FROM schema_migrations; SELECT generation FROM rbac_generation; SELECT count(*) FROM pg_trigger WHERE tgname LIKE 'rbac_generation%';"` | Read-only, 3 SELECTs | `39\|f`, `1`, `14` |
| 2026-09-30 | Repository owner, own terminal | `veridex-netcup-breakglass.yaml` (context `veridex-netcup-BREAKGLASS-admin`) | `scripts/New-AuthSuperadmin.ps1 -Email gesseldaniel@gmail.com` (tooling from #326, #328): read-only precheck; INSERT of the System-tenant superadmin (roles superadmin + tenant-admin) with a locally computed bcrypt hash over kubectl exec stdin; port-forward to svc/auth-service; TOTP MFA enrollment through the API | Write: one user row, two user_roles rows, MFA enrollment. Raw SQL bypasses the audit log (bootstrap path, as seed-admin.sh) | Account created on the first run (20:59Z); that run and one more stopped before MFA confirm on a script bug (bw omits empty fields; fixed in #328). Final run 22:01-22:02Z: enroll 200, confirm 201, MFA login 200, a password-only login now answers mfa_required. Password, TOTP secret and recovery codes held in Bitwarden item 'Veridex Auth - Platform Superadmin'; none printed. |
| 2026-09-30 | Repository owner, own terminal | `veridex-netcup-breakglass.yaml` (port-forward only) | `scripts/New-Unit51TestFixtures.ps1` (#329, main e5de32b): superadmin login with MFA from Bitwarden, then audited admin API only (no SQL) | Write via admin API: tenants `unit51-test-a-15352174` (523d24d2-15ba-4019-bc78-8a46763ef49c) and `unit51-test-b-15352174` (29e57f25-ea7d-446f-ac5d-bb5e3adbc083), type test; per tenant one admin (System `tenant-admin` role) and two members, `unit51-<a|b>-<role>-15352174@example.com`. Ledger O20 test data | All 6 accounts log in with their Bitwarden passwords; tokens checked for tenant, exact roles, no admin:* scope. Credentials in Bitwarden folder 'Veridex Auth - unit51-test'; none printed. To be removed by the unit-51 cleanup. |
| 2026-10-01 10:16Z | Repository owner, own terminal | `veridex-netcup-breakglass.yaml` (port-forward; one probe pod) | `scripts/Invoke-Unit51InClusterTests.ps1` (#332, main bf0a68f) against fixture set 15352174, auth-service image e700fd1a (#331, #334) | Writes inside the fixture tenants: a test permission and role (role deleted), a role grant/removal on a-member1, a token cutoff on a-member2; one probe pod in veridex-auth (deleted) | 9 passed, 1 failed: T1a 401x4; T1b 200; T2 headers replaced; T3 revoke 204 / refresh 401; T4 200 -> cutoff -> 401; T5a allowed=True; T5b allowed=False at the next call; T6a 403/403; **T6b FAIL: tenant B learned a tenant-A user's permission via /v1/rbac/check (200, allowed=True)**; T7 probe timed out (curl 28, policy enforced); T8 not run. |
| 2026-10-01 13:15Z | Repository owner, own terminal | `veridex-netcup-breakglass.yaml` (port-forward; one probe pod) | `scripts/Invoke-Unit51InClusterTests.ps1` against fixture set 15352174, auth-service image 4e524fd0 (#336, #338) | Same writes as the 10:16Z run, inside the fixture tenants; probe pod deleted | **10 passed, 0 failed.** T1a 401x4; T1b 200; T2 headers replaced; T3 204/401; T4 200 -> cutoff -> 401; T5a allowed=True; T5b allowed=False at the next call; T6a 403/403; **T6b 403 (fixed by #336)**; T7 probe timed out (curl 28). T8 not run. Bitwarden's API returned a transient 503 for its server config; the CLI unlocked from its local copy and the run was unaffected. |
| 2026-10-01 13:42-13:58Z | Repository owner, own terminal | `veridex-netcup-breakglass.yaml` (port-forward; one probe pod) | `scripts/Invoke-Unit51InClusterTests.ps1 -WaitForExpiry` against fixture set 15352174, auth-service image 4e524fd0 (#336, #338) | Same writes as the earlier runs, inside the fixture tenants; probe pod deleted | **11 passed, 0 failed, the first complete run including T8.** T1-T7 as at 13:15Z (T6b 403); **T8: an expired access token is refused, 401 after the full 905 s lifetime.** |
| 2026-10-01 18:11-18:27Z | Repository owner, own terminal | `veridex-netcup-breakglass.yaml` (port-forward; one probe pod) | `scripts/Invoke-Unit51InClusterTests.ps1 -WaitForExpiry` against fixture set 15352174, auth-service image 4e524fd0, after the auth-service alert rules went live (#341) | Same writes as the earlier runs, inside the fixture tenants; probe pod deleted | **11 passed, 0 failed**, a repeat of the 13:58Z result (T5b next-call deny in 3058 ms; T8 401 at 905 s). No auth-service alert fired during the run. |

An earlier paste wrapped the same command in `Bash( … )`. PowerShell ran the query, then passed its output to WSL bash as a command, which failed (`39: No such file or directory`). No state changed.

## 5. Open items that need the owner

- Re-capture items 2–7 against image `4e524fd0` (read-only).
- Remaining in-cluster tests: WebAuthn/SAML and negative connectivity (item 6). Each run needs a probe pod: a cluster write.
- Fixture cleanup for set 15352174 with the recorded check that ledger O20 condition 3 requires.
- Second-sync and rollback rehearsal need Argo writes.
- Loki history for replaced pods needs Grafana admin.
