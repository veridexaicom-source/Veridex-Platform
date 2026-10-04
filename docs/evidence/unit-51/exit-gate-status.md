# Unit 51 (Auth Service) — exit-gate status

**Captured:** 2026-09-29T21:13Z, read-only identity (`veridex-operator`), no cluster writes.
**Source revision:** `origin/main` `c2c9f556b93b04b5166efc1ccedc5ed3de213411`. Argo revision at the 2026-10-03 re-capture: `fff798763c27dbc60d24f8b48d11f2fd505da333`.
**Last updated:** 2026-10-04T22:00Z. Item 9 is met (EG3 evidenced). All live checks T9 to T15 passed on the current image `29af7a62` (10 of 10; finding 8 fixed, #431 and #434). Live items 9 and 10 checks ran on 2026-10-04: 9 of 10 passed on the earlier image `52748b33` (T9 and T10 passed on re-run; T13b found a defect, since fixed). Item 6 met on 2026-10-04 (probes saved). Item 13 was met by the rehearsal on 2026-10-04. The baseline image since changed again (#405), so the item 2 to 5 captures above predate it. Items 2 to 5, 7, and 8 were re-captured on 2026-10-03 against image `40a471b6`, deployed at 20:44Z after Temporal workload-token work (TA-2). The in-cluster tests behind items 9 and 10 ran on the previous image `4e524fd0` and need re-running on `40a471b6`. Item 1 was met by CI, item 11 by the restore test on 2026-10-03.
**Gate definition:** `docs/Engineering Documents/sequential-service-build-plan.md` §3 (standard exit gate) and unit 51 (line 129).
**Verdict:** **NOT PASSED.** Of 13 standard items, 12 are met (1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13) and 1 is partial (10). Closing needs the items in section 6.

This file records status only. It is not a closure.

## 1. Standard exit gate (plan §3)

| # | Item | Status | Evidence |
|---|---|---|---|
| 1 | Rendered-manifest validation and policy results | **Met (isolated-cluster result, 2026-10-03)** | CI job `Auth Service rendered manifests and admission (isolated k3s)` (PR #393, merge `6ff3464`), run 37138703104 on commit `eac5f2d1`: 57 of 57 checks pass. It renders the unit without its SOPS secrets, checks names, namespace, and digest-pinned images, and admits every object and pod template against a throwaway k3s carrying the committed namespace, admission policies, and safeguards baseline. Four negative controls were each refused by the named mechanism. Retained as the artifact `auth-service-admission-eac5f2d1ba899beb311d958a1a2ee10594a6ea55` (rendered manifests, `report.md`, `report.json`) until 2027-01-01. It does not cover the encrypted secrets, Cilium network policy, or runtime behavior. |
| 2 | Commit SHA and immutable digests | **Met (re-captured on the current image, 2026-10-04T06:34Z)** | Init `migrate` and container `auth-service` both run `ghcr.io/veridexaicom-source/veridex-auth-service@sha256:52748b333236f92f92f0b17429a4017045cec8bafb46cb27e10210c3069c84bd` (the live pods and `origin/main` `115ff22` agree). Commit `62649c6` (#405) pinned it as "the image built from #401 (cdf81d8)". Limit: the comment above the image in `deployment.yaml` still names run 37145341946, which this file earlier tied to `40a471b6`, so that comment is stale or mislabelled and the build run for `52748b33` is not confirmed here. Deployment generation 17 = observed 17. |
| 3 | Argo revision, Synced, Healthy | **Met (re-captured 2026-10-04T06:34Z)** | `auth-service`, `auth-cnpg`, `auth-redis`, `auth-safeguards`: all `Synced`, `Healthy`, last operation `Succeeded`, at `fdfeb78d0b5c`, the head of `main` when captured (`115ff22` followed with this file's own change only). |
| 4 | Rollout, replicas, readiness, restarts | **Met (re-captured 2026-10-04T06:34Z)** | spec 2 / ready 2; generation 17 = observed 17. Pods `auth-service-cd84d646b-rbssd` and `-n8qtf`, ready, 0 restarts, created 2026-10-04T05:48Z by the item 13 revert. **Both pods are on `veridex-agent-1`**: the topology spread is the soft `ScheduleAnyway`, so one node loss would take both. This is a standing risk, not an item 4 failure. |
| 5 | Ready EndpointSlices | **Met (re-captured 2026-10-04T06:34Z)** | Seven slices, every endpoint ready: `auth-service` (2), `auth-service-metrics` (2), `auth-rw` (1), `auth-ro` (2), `auth-r` (3), `auth-redis` (1), `auth-metrics` (3). |
| 6 | In-cluster readiness, dependency and negative-connectivity tests | **Met (2026-10-04)** | Readiness and dependencies as in items 4 and 7 (both pods ready, migrations applied). Negative connectivity: four probe pods created by the owner on image `52748b33` at 07:00:55Z, each timed out with curl exit 28 against `auth-service:8080`, `auth-redis:6379`, `auth-rw:5432` and egress to `1.1.1.1:443`; the pods were deleted (none left, `count/pods` 9 of 16 afterwards). Evidence: `item6-negative-connectivity-20261004T070055Z.txt`. Limit: a timeout shows the packets were dropped, not which policy dropped them, and there is no allowed-source positive control in this run. |
| 7 | Structured-log check | **Met (current pods, re-captured 2026-10-03T23:07Z)** | 0 `error`, `warn`, `fatal`, or `panic` lines in either `auth-service` container since start (2026-10-03T20:44Z): 2,804 and 2,801 lines. `migrate`: "migrations applied successfully" at 20:44:21Z. Counts only were taken. Loki history for replaced pods still needs Grafana admin. |
| 8 | VictoriaMetrics scrape and loaded alert rules | **Met (re-captured 2026-10-03T23:07Z)** | Through `vm-readonly`: `up` = 1 for all 5 targets (2 `auth-service`, 3 CNPG exporters). vmalert has 4 auth rule groups loaded: `auth-audit` (2), `auth-audit-anchor` (4), `auth-audit-capture` (6), `auth-service` (5), 17 rules. |
| 9 | Unit-specific happy/failure/retry/restart/duplicate tests | **Met (2026-10-04)** | **CI (2026-10-04):** a full WebAuthn registration and login ceremony (#415) and the SAML assertion consumer with an in-process IdP (#417), each with its refusals, pass against real Postgres and Redis. **Live (owner run, 2026-10-04, image `52748b33`, `live-items-9-10-20261004T160943Z.txt` and the earlier identical run `…T160706Z.txt`):** T11 SAML refusals PASS; T12 provider inventory PASS (0 SSO providers in the system tenant and both fixture tenants; other tenants not read); T13a second use of a refresh token refused PASS; T14 migrate init container PASS; T15 pod deletion PASS (token still accepted, minimum 1 ready endpoint, 0 restarts). **T9 and T10 PASS on re-run (owner, 2026-10-04 16:55Z and 17:00Z, image `52748b33`, `live-items-9-10-20261004T165537Z.txt` and `…T170049Z.txt`; the first run failed for a harness defect, now fixed in #424):** on the live relying party a registration for the wrong origin and one for the wrong ceremony type were each refused for that reason, and no credential was stored. **T13 PASS on the fix (owner run, 2026-10-04T20:49Z, image `29af7a62`, `live-items-9-10-20261004T204957Z.txt`):** T13a, a second use of a refresh token is refused (first 200, second 401), and T13b, the replacement token is refused too (401). This closes finding 8 (section 6). The earlier T13b failure ran on `52748b33`. **Full set on the current image (owner run, 2026-10-04T21:11Z, image `29af7a62`, `live-items-9-10-20261004T211112Z.txt`; an identical second run at 21:13Z, `…T211329Z.txt`, also 10 of 10): 10 of 10 PASS** (T9, T10, T11, T12, T13a, T13b, T14, T15a, T15b, T15c); T15 deleted pod `auth-service-6f7dcd788-27smg`, minimum 1 ready endpoint, 0 restarts, and a read-only check afterward found 2 of 2 ready, Synced and Healthy. **Plan gate EG3 met (agent, local, 2026-10-04, `eg3-mutations-2026-10-04.md`):** widening the WebAuthn origins, widening the SAML audience, removing the SAML request binding, and removing the state-to-provider binding each fail exactly the test named for that control; the baseline of 12 tests passes before and after. Limits are in that file (other controls not mutated; finding 10 is a missing audience, which is not tested). Gates EG1 and EG2 are the CI runs of #415 and #417, EG4 and EG5 are T9 to T12 above, EG8 is T13 to T15. Not covered by design: a replayed WebAuthn challenge live and a replayed TOTP code. |
| 10 | Tenant-isolation and authorization tests | Partial | In-cluster: T6a and T6b (cross-tenant refusal, incl. `/v1/rbac/check`) passed 2026-10-01 (§2); they need a re-run on image `52748b33`. **CI (2026-10-04):** deny-wins as the non-owner runtime role (#419): a flipped grant is an explicit deny, flipping back restores the allow, a deny beats every route, and a deny in another tenant does not reach this one. Open: the same behavior live (one recorded owner write on a fixture permission), and the re-run of T1 to T8. |
| 11 | Persistence and restore evidence | **Met (2026-10-03; agent-captured under owner authorization)** | G14-AR PASS, 24 of 24 clauses, run `20261003T200637Z-d173f1ac`, repo commit `a284134` (the current `main`), evidence `g14-ar-20261003t200637z-d173f1ac.txt`. A point-in-time restore of the `auth` database to T = 20:06:47Z took 20m24s. All 15 identity and RBAC tables matched the source, recovery stopped at the target time, and only the read-only restore key was used. Cleanup was recorded, and a read-only check afterward found the cluster `auth` at 3 of 3 with no restore objects left. The first attempt was BLOCKED by the pod quota (`g14-ar-20261003t200406z-6e5bfdcf.txt`). Limits: auth-service was not pointed at the restore, and session, token, idempotency, job, and audit tables were not compared. |
| 12 | Second-sync no-diff | **Met (2026-10-04)** | Owner forced a hard refresh and an explicit sync pinned to `fdfeb78d0b5c` (head of `main`, 06:23:54Z, Succeeded). Every synced resource Synced; Deployment generation 17 unchanged; same pods; replicas 2 (autoscaler-owned); revision unchanged; Argo Synced/Healthy. Argo CD's last write on every managed resource predates the baseline. The first check run (`second-sync-diff-20261004T062449Z.txt`) FAILED because it compared `resourceVersion`, which also moves on controller status updates (CronJob schedule, HPA metrics); generations were unchanged and the checker was changed to test Argo CD's own writes (`second-sync-diff-20261004T062601Z.txt`, PASS). Limit: encrypted secrets are covered by resource version only. |
| 13 | Rollback or roll-forward rehearsal | **Met (2026-10-04)** | Harmless pod-template annotation merged (#403, `e612659`), then reverted through Git (#407, `35a8a74`). Forward: hash `cd84d646b` to `664d445589`; revert: back to `cd84d646b`. Both runs: 7 of 7 criteria pass (never below 2 of 2 available, at least 2 ready endpoints, 0 restarts, quota peak 11 of 16, Synced/Healthy). Argo showed `Degraded` for about 30 s after the forward rollout with no unhealthy resource (autoscaler had no CPU metrics for new pods). Evidence: `rehearsal-forward-20261004T054102Z.txt`, `rehearsal-revert-20261004T054944Z.txt`. Availability judged from Deployment and EndpointSlice status, not HTTP requests. |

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
| 2026-10-03 20:03Z | Agent session, owner-authorized (as reported) | `veridex-netcup-breakglass.yaml` | Item 6: four negative-connectivity probe pods | Writes: four short-lived pods in `veridex-auth`, deleted after | 4 of 4 denied (curl exit 28); output not saved |
| 2026-10-04 07:00Z | Repository owner, own terminal | `veridex-netcup-breakglass.yaml` | `scripts/Invoke-Unit51NegativeConnectivity.ps1` (#410, main da9aa85) | Writes: four short-lived pods in `veridex-auth`, deleted after | 4 of 4 timed out (curl exit 28); output saved |
| 2026-10-03 20:04Z | Agent session, owner-authorized (as reported) | `veridex-netcup-breakglass.yaml` | Item 11 attempt 1: `gate14-data-harness -checks ar -allow-test-write -allow-create` | None: stopped at a precondition | BLOCKED: quota `count/pods` free 0 (`g14-ar-20261003t200406z-6e5bfdcf.txt`) |
| 2026-10-03 20:24Z | Agent session, owner-authorized (as reported) | `veridex-netcup-breakglass.yaml` | Deleted nine Completed audit CronJob pods to free quota headroom | Write: deletion of nine finished pods in `veridex-auth` | Unblocked the restore |
| 2026-10-03 20:06-20:27Z | Agent session, owner-authorized (as reported) | `veridex-netcup-breakglass.yaml` | Item 11 attempt 2: the same harness command, repo commit `a284134` | Writes: a restore Cluster, Secret, ObjectStore, PVCs, PVs, and Longhorn volumes, all deleted by the harness; two WAL switches and one empty transaction on the source; no row written to production authdb | **PASS**, 24 of 24 clauses (`g14-ar-20261003t200637z-d173f1ac.txt`) |
| 2026-10-04 20:49Z | Repository owner, own terminal | `veridex-netcup-breakglass.yaml` | `scripts/Invoke-Unit51LiveChecks.ps1 -Checks T13` (main `3ed80bf`) against fixture set 15352174, image `29af7a62` | Write: one refresh-token rotation and one replay on fixture user a-member2; the replay revokes that user's refresh tokens, sessions and access tokens | 2 passed, 0 failed: T13a first 200 / second 401; T13b replacement 401 (`live-items-9-10-20261004T204957Z.txt`) |
| 2026-10-04 21:11Z | Repository owner, own terminal | `veridex-netcup-breakglass.yaml` | `scripts/Invoke-Unit51LiveChecks.ps1` (all checks; main `7b51012`) against fixture set 15352174, image `29af7a62` | Writes: fixture logins, one transient WebAuthn ceremony session on the superadmin (no credential stored), refresh-token rotation and replay on a-member2, deletion of pod `auth-service-6f7dcd788-27smg` (T15) | 10 passed, 0 failed (`live-items-9-10-20261004T211112Z.txt`); read-only check after: 2 of 2 ready, 0 restarts |
| 2026-10-04 21:13Z | Repository owner, own terminal | `veridex-netcup-breakglass.yaml` | `scripts/Invoke-Unit51LiveChecks.ps1` (all checks, a second run two minutes after the first; repo commit `bf46360`) against fixture set 15352174, image `29af7a62` | Same writes as the 21:11Z run; T15 deleted pod `auth-service-6f7dcd788-zkmxw` | 10 passed, 0 failed (`live-items-9-10-20261004T211329Z.txt`); T15b minimum ready endpoints 2; read-only check after: 2 of 2 ready, 0 restarts |

The 2026-10-03 rows are as reported by the agent session that ran them, and the owner confirms them. Open question for the owner: how the read-only B2 restore key reached the harness. The method requires it in the environment and never printed; the evidence records its values as not recorded.

An earlier paste wrapped the same command in `Bash( … )`. PowerShell ran the query, then passed its output to WSL bash as a command, which failed (`39: No such file or directory`). No state changed.

## 5. Open items that need the owner (as of 2026-10-01)

- Re-capture items 2–7 against image `4e524fd0` (read-only).
- Remaining in-cluster tests: WebAuthn/SAML and negative connectivity (item 6). Each run needs a probe pod: a cluster write.
- Fixture cleanup for set 15352174 with the recorded check that ledger O20 condition 3 requires.
- Second-sync and rollback rehearsal need Argo writes.
- Loki history for replaced pods needs Grafana admin.

## 6. Re-capture on 2026-10-03 and what is needed to close

**Captured:** 2026-10-03T16:29Z, read-only identity `veridex-operator`, no cluster writes. Metrics
were read through `vm-readonly` (the `services/proxy` path of the default identity is
forbidden for `vm-readonly:8427`; the named port `vm-readonly:http` works). Log reads
took counts only.

**Findings**

1. Items 2, 3, 4, 5, 7, and 8 hold against image `4e524fd0`.
2. Both replicas share `veridex-agent-1` (item 4). Proposed fix: a hard anti-affinity
   rule, or `DoNotSchedule` in the topology spread, through Git.
3. Argo is at `fff7987` while `main` has moved on. Check the sync policy for this
   Application before the second-sync check, so the check runs against the commit
   you intend.
4. Item 1 is now met: the CI job added in PR #393 stores the rendered manifests and the
   admission results as an artifact on every run that touches the unit.
5. **Pod quota exhaustion (found 2026-10-03).** `auth-baseline` sets `count/pods: 16`, and
   `count/pods` counts finished pods. Each of the three audit CronJobs keeps 3 successful and
   3 failed jobs, so finished pods alone fill the quota at steady state (about 15 of 16 with the
   6 running pods). On 2026-10-03 the restore harness stopped at `count/pods` free 0, and the
   `audit-chain-verify` CronJob was failing to schedule. A rolling update, an HPA scale-out (up
   to 5 replicas), or the rollback rehearsal would meet the same wall. The finished pods were
   deleted by hand to proceed. The lasting fix is in Git: lower the history limits on the three
   CronJobs. It is proposed in its own pull request and needs the owner's decision.
6. **The quota fix is live (verified 2026-10-03T23:07Z).** After PR #400 the three audit CronJobs keep 1 successful and 1 failed job,
   and `count/pods` is 8 of 16 (6 running, 2 finished). The block that stopped the restore test is gone.
7. **The image under this unit changed on 2026-10-03.** Temporal work (TA-2) bumped it to `40a471b6` at 20:44Z, and TA-2
   turned on Temporal workload tokens in the live deployment (commit `194463d`). Three consequences: (a) the in-cluster
   tests T1 to T8 behind items 9 and 10 ran on `4e524fd0` and must be re-run on `40a471b6`; (b) the previous image is
   still the recorded rollback target and the new image adds no migration, but rolling back to it would remove the
   token endpoint that TA-2 turned on, so ask the TA-2 owner before any image rollback; (c) the item 13 rehearsal should
   use a harmless pod-template annotation, not an image change, and be coordinated with the other work on this service.
8. **Refresh-token reuse detection never fires (found live 2026-10-04, T13b).** `TokenService.Refresh` revokes a rotated token and checks `RevokedAt` first, so a replayed old token is refused as "revoked". The reuse branch that revokes every token of the user is guarded by `UsageCount > 0`, and nothing in non-test code ever writes `usage_count`, so that branch is unreachable. Result live: after the old token was replayed, the replacement token still returned HTTP 200. Effect: a stolen token that is replayed after the legitimate client rotated it is refused, but the thief's own newer token is not revoked. Needs an owner decision and its own change.
   **Fixed and verified live.** PR #431 (`d1fa96c`): rotation consumes the token in one UPDATE, the reuse check runs before the revoked check, and every replay marks the token before sweeping the user's tokens; the rotating request re-checks the mark after issuing its replacement (CI caught a race in the first version). Deployed by #434 (`4dffa23`, image `29af7a62`, no migration). Live: T13a and T13b PASS on 2026-10-04T20:49Z (`live-items-9-10-20261004T204957Z.txt`). Owner decision: a detected reuse revokes all of the user's tokens. Limit: two simultaneous uses of one token leave that user with no live token (fails safe), and a logout racing a refresh can do the same.
9. **A WebAuthn login whose counter goes backwards is accepted** (CI test `TestWebAuthnCeremony_LowerCounterIsRecordedNotRefused`, #415): the library keeps the higher counter and sets `CloneWarning`; `FinishLogin` never reads it.
10. **The SAML verifier accepts an assertion with no audience restriction** (recorded in the `samlidp` self-test, #417); the service adds no check of its own.

**What I cannot close.** Closing needs the items below. Each needs a cluster write or
the owner's break-glass credential, and the default identity is read-only.

| Item | What is needed | Who |
| --- | --- | --- |
| 12 | A second Argo sync that shows no diff, run when Argo is at the commit under test | Owner, Argo write |
| 13 | A rollback or roll-forward rehearsal. Proposed: a harmless Git change, observe the rollout, then roll it forward or revert through Git | Owner, Argo write |
| 6 | Re-run the negative-connectivity probes and keep the output (they passed 4 of 4 on 2026-10-03 but were not saved) | Owner, probe pod |
| 9 | WebAuthn and SAML in-cluster tests (done 2026-10-04, see item 9) | Owner, probe pod |
| 10 | Deny-wins RBAC in the cluster (today CI only) | Owner, probe pod |

This file records status only. It is not a closure.
