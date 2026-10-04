# Temporal client-auth TA-2 D10: namespace Job token — evidence (2026-10-04)

**Result: deployed and verified live (PR #418, merge `e4cad65`, 13:52:11Z).**
Local proof class `integration` (real Job image and script, fake
auth-service and Temporal frontend, 14/14). Live proof class `live_runtime`:
see "After merge". Temporal's authorizer is still off, so Temporal does not
yet check the token.

- **Plan:** `docs/Engineering Documents/temporal-client-auth-plan.md`, TA-2
  D10. Phase TA-3's precondition is that every client presents a token.
- **Decision:** gate ledger O26 amends O24 decision (1) ("the namespace Job
  is unchanged").
- **History:** another session built D10 on 2026-10-03 (`0705b9a`, branch
  `ccr-be42398b-a3snhc-d10-namespace-job`). It never reached main. On
  2026-10-04 the owner said "go ahead" to taking it over. This PR
  cherry-picks it onto `232cf58` and hardens it.

## Deploy-order check

The commit says to merge only once auth-service maps the Job to
`veridex:admin`. VERIFIED on 2026-10-04:

- Both live auth-service pods run
  `veridex-auth-service@sha256:52748b33…84bd` (read-only kubectl).
- That digest was published for main `cdf81d8` (pin commit `62649c6`).
- `cdf81d8` contains `"veridex-workers/temporal-namespace-init":
  {"veridex:admin"}` in `services/auth-service/internal/service/temporal_token.go`.

## Hardening loop

| Round | Finding | Fix | Attack that proves it |
| --- | --- | --- | --- |
| 1 | A missing token file did not stop the script: `cat` failed inside the header argument, and the script still sent `Bearer ` (empty) to auth-service | Read the token into a variable first (`set -e` stops on failure), and refuse an empty one | `no-sa-token`, `empty-sa-token`: exit 1, no call to auth-service or Temporal |
| 1 | BusyBox `wget` follows a redirect and re-sends the identity token to the new host (observed: a fake attacker host received it) | None possible: BusyBox `wget` cannot turn redirects off, and the image has no `curl`. Accepted in O26 | Manual case, see Residual |
| 1 | Proxy variables could reroute the request | `wget -Y off` | Static review |
| 2 | The token was used as returned. A hostile reply could hold shell text or CR/LF | Accept only `[A-Za-z0-9._-]`, the JWT alphabet | `shell-inject`, `crlf-inject`: exit 1, no Temporal call, no command ran |
| 2 | A reply with two `access_token` lines gave a two-line token, and the CLI failed | Take the first match (`head -n 1`) | `two-tokens`: passes; fails without the fix |
| 3 | Could the charset check refuse a real token? | No change needed | 2,000 RS256 tokens signed with `lestrrat-go/jwx/v2` v2.1.3 (auth-service's library and version): 0 refused |
| 4 | Harness: a start-up race (Job connected before the fake listened); a `-mod=mod` build | Fake writes its CA only after listening; `-mod=readonly`; images pinned by digest | Two consecutive full runs, 14/14 |

**Mutation check.** The harness was run against the script as first
committed (`0705b9a`). It failed 5 cases: `two-tokens`, `shell-inject`,
`crlf-inject`, `no-sa-token`, `empty-sa-token`. So each fix above is tested.

## Test

`tests/temporal-namespace-job-token/run.sh` reads the image and script from
`namespace-job.yaml`, so it cannot drift from the manifest. It runs the Job
as UID 1000 with a read-only root. It checks the exit code, the number of
Temporal calls and that each carries the token, the number of auth-service
calls, the expected message, and that no token is printed.

| Case | Result |
| --- | --- |
| `missing`: namespace absent | Describe, then Register; token on all 4 calls; exit 0 |
| `exists`: namespace present (rerun) | Describe only, no Register; exit 0 (idempotent) |
| `pretty-json`, `two-tokens` | Token found; exit 0 |
| `authz-denied`: Temporal refuses (TA-3 preview) | Exit 1 |
| `auth-403`, `no-token-field`, `empty-token`, `auth-hangs` (10s timeout), `auth-down` | Exit 1, no Temporal call |
| `shell-inject`, `crlf-inject` | Exit 1, no Temporal call |
| `no-sa-token`, `empty-sa-token` | Exit 1, no auth-service call |

Repo checks on the branch, all passing: `lint-provider-drift`,
`lint-namespaces`, `lint-kustomization-complete`, `lint-namespace-contract`,
`lint-network-policy-api-inventory`, `lint-wave6-network-deferral`,
`lint-appproject-resource-permissions`, `lint-appproject-capability-ordering`,
`lint-secret-register`, `lint-ksops-overlay`, `check-wave5-wave6-resolution`,
`test-declared-network-policies` (21/21), five unit-test modules, and
`kubeconform -strict` on the five changed manifests. The new
`workload-baseline` RoleBinding subject was checked by reading
`kubernetes/cluster/policies/rbac-guard.yaml`. It binds a Role, not a
ClusterRole, and the ServiceAccount is in the binding's own namespace, so
both rules allow it. CI's RBAC-guard test covers the policy itself, so it
does not run for this PR.

## After merge (verified 2026-10-04, read-only kubectl and `vm-readonly`)

| # | Check | Result |
| --- | --- | --- |
| 1 | Argo CD sync | `temporal-workers` and `workers-safeguards` Synced/Healthy at `e4cad65` |
| 2 | Namespace Job | First pod (13:56:13) failed, `wget: download timed out`; second pod (13:56:34) succeeded and printed the `veridex` namespace (Registered, 720h). Job 1/1. See finding below |
| 3 | auth-service | 13:56:34 `temporal token minted`, workload `veridex-workers/temporal-namespace-init`, permissions `veridex:admin`, audience `temporal-frontend`, 300s |
| 4 | No token in logs | 0 occurrences of `eyJ` in both Job pods' logs |
| 5 | Netprobe | Runs as `temporal-worker-netprobe`; auth-service :8080 allowed; `RESULT PASS` |
| 6 | Heartbeat | Last tick 21s old at 13:58:06; no Temporal alert firing; worker pods not restarted (started 07:04) |

**Finding: the two apps synced out of order.** `temporal-workers` synced
`e4cad65` about 20s before `workers-safeguards`, which carries the Job's
new egress rule. The first pod could not reach auth-service and timed out;
the Job's retry (backoff limit 6) succeeded once the rule landed. No harm,
but a future change that adds egress and its use in one PR can expect the
same first failure.

**Rollback:** revert the PR. The Job goes back to calling Temporal without a
token, which works while the authorizer is off. Workflow history is
untouched.

## Residual

- **Redirects (accepted, O26).** Only a compromised auth-service can send
  one, and the Job's egress reaches only the frontend and auth-service.
- **The identity token is in `wget`'s argument list**, so the same pod can
  see it in `/proc`. The pod has one container; the token lives 600s and is
  refused by the API server (audience `veridex-auth`).
- **The harness is not in CI.** It needs Docker and about 2 minutes.
- **TA-2 is still open:** D11's UI proxy needs its image digest
  (`UI_PROXY_IMAGE = None`), and EG3 must then be shown for every client.
