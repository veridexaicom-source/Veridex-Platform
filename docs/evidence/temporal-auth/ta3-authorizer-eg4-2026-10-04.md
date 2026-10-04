# Temporal client-auth TA-3: frontend authorizer and EG4 — evidence (2026-10-04)

**Result: EG4 PASS for D12-D14. D15 (alerts and runbook) is still open, so
TA-3 is not closed.**

The public Temporal frontend authorizes every call from an auth-service JWT:
- Unauthorized calls are refused live; authorized ones succeed.
- Temporal's system workflows run through the internal frontend.
- The heartbeat had no gap.

Proof class: `integration` (real code on both sides) and `live_runtime`
(read-only kubectl, `vm-readonly`, one-off drill Job). No break-glass.

- **Plan:** `ta3-build-plan-2026-10-04.md`; client-auth plan EG4 ("Unauthorized calls are refused; authorized ones succeed; system workflows run").
- **Decisions:** gate ledger O28.
- **PR 1** (internal frontend): `ta3-pr1-internal-frontend-2026-10-04.md`.

## Changes (each merged after the owner's confirmation)

| PR | Merge | What |
| --- | --- | --- |
| #430 (2a) | `214797b`, 18:26:19Z | Frontend egress to auth-service :8080; auth-service ingress from frontend pods. Split from 2b so the keys are reachable before the frontend first needs them |
| #432 (2b) | `b862525`, 18:51:02Z | `global.authorization`: default authorizer and claim mapper, `permissions`, audience `temporal-frontend`, JWKS from auth-service, refreshed every 1m. `render.py` pins it; `tests/temporal-authz/` |
| #433 (3a) | `3ed80bf`, 20:46:31Z | One-off adversarial Job, removed by this PR |

## Before merge: real code on both sides (#432)

`tests/temporal-authz/run.sh`:
- **Token side:** auth-service's own code (`main.go` key steps, `BuildPublicKeySet`, `MintTemporalToken`) writes a JWKS and tokens.
- **Decision side:** Temporal v1.31.2's own interceptor, configured from the rendered `temporal.yaml`, decides 30 cases (every client's real calls; role, namespace and cluster-scope overreach; no, wrong-audience, expired, unpublished-key, tampered and garbage tokens; the previous rotation key).

It also covers:
- JWKS down at start, then recovered with no restart.
- A failed refresh keeps the keys.
- A control proving the audience is what refuses a wrong-audience token.

Mutation-checked: weakening the worker's or UI's role fails it. `render.py`
stops on a wrong or missing audience, another refresh interval, or an extra
key URL.

## Live: rollout of #432

| # | Check | Result |
| --- | --- | --- |
| 1 | Argo CD | `temporal` Synced/Healthy at `b862525` |
| 2 | Live config | `temporal-config` holds the reviewed block exactly |
| 3 | Frontend | `temporal-frontend-86bfdb6d8f-d29bq` started 18:52:18. 0 key-load errors, 0 restarts. "Not using any authorizer" no longer logged |
| 4 | Worker authorized | Heartbeat tick at **18:54:36, with only the authorizing frontend running**. 0 denials in the app worker's logs |
| 5 | Heartbeat | Longest age 113.6s from 18:50 to 20:56 (alert: >180s for 2m). 0 token refresh failures. No Temporal alert fired |
| 6 | System workflows | The system worker's workers started (internal frontend, PR 1) |
| 7 | Restarts | 0 on every Temporal server pod at 20:56 |

## Live: auth-service redeployed mid-test (#434, another session)

#434 pinned a new auth-service image (`29af7a62…`, the refresh-token reuse
fix); pods started 20:32. auth-service is the token issuer and the JWKS
source.

| Check | Result |
| --- | --- |
| Tokens from the new pods | The worker kept getting them |
| Frontend | 0 authorization or key errors |
| Worker refresh | 0 failures |
| Heartbeat | Longest age 108.8s |

The signing key is unchanged.

## Live: adversarial drill (#433), 20:50:39-20:55:47Z

Run as the heartbeat worker's own identity (ServiceAccount `temporal-worker`,
`veridex:write`), with its labels. Every refusal is on a read-only call.

| # | Credential | Call | Result |
| --- | --- | --- | --- |
| 1 | none | describe `veridex` | REFUSED |
| 2 | none | GetSystemInfo (health) | ALLOWED |
| 3 | garbage | describe `veridex` | REFUSED |
| 4 | Kubernetes ServiceAccount JWT | describe `veridex` | REFUSED |
| 5 | worker token | describe `veridex` | ALLOWED |
| 6 | worker token | describe `gate14` | REFUSED |
| 7 | worker token | list namespaces | REFUSED |
| 8 | forged: payload set to `temporal-system:admin`, original signature | describe `gate14` | REFUSED |
| 9 | `alg=none`, admin payload, no signature | describe `gate14` | REFUSED |
| 10 | the worker token after its `exp` (waited 303s) | describe `veridex` | REFUSED |

`RESULT PASS`; no token in the log.

The frontend logged 5 "Authorization error" lines. That matches the five
cases refused by the claim mapper (3, 4, 8, 9, 10). Cases 1, 6 and 7 are
refused by the authorizer, which doesn't log.

## Not yet verified

- **The web UI under the authorizer.** No `temporal-web` token has been
  minted since 18:52, so nobody has loaded the UI since enforcement began.
  The UI's role (`temporal-system:read`) is proven against the real
  authorizer in `tests/temporal-authz` (ListNamespaces, GetClusterInfo,
  ListWorkflowExecutions, DescribeNamespace allowed; writes refused). It
  needs one live page load.
- **D15:** alerts on denied requests and key-refresh failures, and the
  runbook. Temporal Server isn't scraped by vmagent yet.

## Residual

- JWKS over in-cluster HTTP (O28, TM-9).
- 7246 open to Temporal's own server pods (O28).
- Principal attribution deferred.
- Live drift: TA-1's `drill-temporal-internode-mtls-2` (PostSync hook,
  not pruned).
