# Temporal client-auth TA-2 closure: D11 live and EG3 for every client (2026-10-04)

**Result: PASS. TA-2 is closed.** Every Temporal client obtains and
refreshes a short-lived token, while Temporal's authorizer is still off.
Proof class: `live_runtime`, observed with read-only kubectl and the
read-only VictoriaMetrics route (`vm-readonly`). No break-glass.

- **Plan:** `docs/Engineering Documents/temporal-client-auth-plan.md`, Phase
  TA-2 (D8-D11), EG3: "Every client obtains and refreshes a token, with
  authorization still off".
- **Earlier TA-2 evidence:** `ta2-deploy-2026-10-03.md` (D8, D9, the
  refusal cases), `ta2-permissions-2026-10-03.md`,
  `ta2-ui-token-proxy-2026-10-03.md` (D11 build),
  `ta2-d10-namespace-job-2026-10-04.md` (D10 live).
- **Decisions:** gate ledger O23-O27.

## D11 deploy (PR #422, merge `48b1f9c`, 15:58:12Z)

| # | Check | Result |
| --- | --- | --- |
| 1 | Argo CD | `temporal` Synced/Healthy at `48b1f9c` |
| 2 | Rollout | New pod `temporal-web-5d57b699f5-779mx` Ready before the old pod (`…6c77d8bd79-ftlj4`, running since 2026-09-29) was removed; both containers Ready, 0 restarts |
| 3 | Identity | ServiceAccount `temporal-web`, label `veridex.io/auth-client=true` |
| 4 | Image | `ui-token-proxy` runs `veridex-temporal-worker@sha256:3ba2793b…` (GHCR tag `sha-cdf81d8…`). It was pulled with the new production Secret `temporal-web-ghcr-pull` (ledger O27), not the NATS test-only `ghcr-pull`. This supersedes the "existing `ghcr-pull`" line in `ta2-ui-token-proxy-2026-10-03.md` |
| 5 | No token in logs | 0 occurrences of `eyJ` in the proxy log |
| 6 | UI behavior | The owner loaded https://temporal.veridexeai.com at 16:25Z (12:25 GMT-4). It opened on namespace `veridex` and listed 16 workflows (`temporal-worker-heartbeat`: 1 Running, 15 Continued-as-New). Task Failures 0, no Start Workflow button, UI 2.52.0 |

The proxy fetches its token on the first `/api/` call, not at start-up
(`internal/temporalauth/provider.go`, `GetHeaders`). So the first token
appears when the UI is first used.

## EG3: every client, auth-service issuance log

Window: the auth-service pods' logs from 16:06:53Z (when they started) to
16:27Z. Each line is a `temporal token minted` record.

| Client | Source pod IP | Tokens | Role | Audience | Lifetime | Refresh interval |
| --- | --- | --- | --- | --- | --- | --- |
| `veridex-workers/temporal-worker` | 10.44.3.183 | 6 (16:11:24-16:26:24) | `veridex:write` | `temporal-frontend` | 300s | 180s |
| `veridex-workers/temporal-worker` | 10.44.4.80 | 5 (16:12:13-16:24:13) | `veridex:write` | `temporal-frontend` | 300s | 180s |
| `veridex-messaging/temporal-web` | 10.44.4.151 | 4 (16:14:07-16:25:12) | `temporal-system:read` | `temporal-frontend` | 300s | 216-229s |
| `veridex-workers/temporal-namespace-init` | 10.44.4.244 | 1 (13:56:34) | `veridex:admin` | `temporal-frontend` | 300s | Not needed: one-shot Sync hook, completes in seconds (D10 evidence) |

Every role matches `TestTemporalAllowlistIsExact` and ledger O25. No refusal
or error for these workloads in the window.

**Worker refresh across an auth-service restart.** Both auth-service pods
were replaced at 16:06 and 16:09. Same ReplicaSet and image, nodes Ready, no
eviction event, no Git change. They were probably deleted by the parallel
unit-51 session's live checks; this PR does not investigate further. Over
the 3 hours that include it:

- `increase(temporal_worker_token_refresh_failures_total[3h])`: 0 on both
  worker pods.
- Lowest token headroom (`temporal_worker_token_expiry_timestamp_seconds -
  time()`, 1h): 84s and 103s. That is above 0, and matches the known ~80s
  dip between long polls.
- Heartbeat age at 16:27Z: 58s. No Temporal alert firing.

**Refusals** (EG3's negative side) were proven on 2026-10-04 01:53-01:56Z:
401/401/401/403 (`ta2-deploy-2026-10-03.md`, check 8). auth-service's
refusal code has not changed since: the live image is still `52748b33…`.

## Capability maturity

Token issuance and client use (D8-D11): **Verified**.

## Residual

- Temporal still ignores every token until TA-3 turns its authorizer on.
- The UI's token refresh is not alerted: its metrics stay in a private
  registry (D15).
- The token exchange is plain in-cluster HTTP (threat model TM-9).
- The cause of the 16:06 and 16:09 auth-service pod replacements is
  UNKNOWN. No client was affected.
