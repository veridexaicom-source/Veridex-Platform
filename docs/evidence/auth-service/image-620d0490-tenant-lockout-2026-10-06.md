# auth-service image 620d0490: tenant lockout live (2026-10-06)

Image `sha256:620d049086ee3f330b2efe27716ebd0de31bb269e1349a277ae9e71beb525be3`
(main `8d901e5`) replaced `75824e6c` through PR #532 (merge `0210422`,
18:05 UTC). It adds only #525: a tenant that leaves `active` locks out its
users. Owner instructions: "proceed" after the section 12 write-up, then
"merge 532". The owner skipped the read-only pre-flight. The system-tenant
check was done afterwards, below.

## Status (CLAUDE.md section 10)

| Stage | Result | Evidence |
| --- | --- | --- |
| merged | yes | #532; CI: rendered manifests and admission, fast validations, namespace declarations |
| reconciled | yes | Argo CD `auth-service` Synced/Healthy since 18:08:24Z at `0210422` |
| workload healthy | yes | rollout complete; 2/2 pods on `620d0490`, 0 restarts; init `migrate` "migrations applied successfully", schema unchanged at 41; all four pins on `620d0490`; 0 ERROR log lines |
| behavior verified | partly | see below |
| recovery verified | no | rollback is a plain digest revert to `75824e6c` (no migration); not drilled |

## Live checks (2026-10-06)

| Check | Result | How |
| --- | --- | --- |
| Production cluster identity | `veridex-netcup-BREAKGLASS-admin`, verified | `Connect-VxProductionCluster` |
| System tenant | `status=active deleted=false` | read-only SQL (`BEGIN READ ONLY ... ROLLBACK`), counts only |
| Tenants by status | 3 active, 1 suspended (none deleted) | same query |
| Superadmin sign-in on the new image | **OK**: password + TOTP; token issued by `auth.veridexeai.com`; `tenant_id` = system tenant; roles `superadmin,tenant-admin`; scopes `admin:*` | `Connect-VxAuth` over the proven port-forward (`Start-VxAuthPortForward`); credentials from Bitwarden item `Veridex Auth - Platform Superadmin`; nothing secret printed |
| Admin API with that token | `GET /v1/admin/tenants` → HTTP 200 | `Invoke-VxApi` |
| Temporal worker tokens | 89 and 94 minted by the two new pods by 20:21Z; 0 errors | pod logs, read-only |
| Refusals for inactive tenants | 0 logged at 18:09Z and 20:21Z | pod logs |

The one suspended tenant's users can no longer sign in, and its existing
access tokens are revoked at ForwardAuth. This is the intended effect. The
tenant was not identified here.

## Not verified live

- A suspension and re-activation on a test tenant (sign-in refused, then
  restored; ForwardAuth denies within 15 s). This is proved in CI as
  `auth_app` (`tenant_suspension_lockout_integration_test.go`), not live. A
  live run changes production data and needs its own authorization.
- auth-service's own routes still accept an existing token until it expires
  (OIDC spec G11).
