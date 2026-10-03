# Temporal client-auth TA-2 D11: web UI token proxy — evidence (2026-10-03)

**Result: built and tested locally; switched off until its image exists.**
Nothing is deployed. The tests below ran against the real UI server binary
from the pinned image, with fake Temporal and auth-service.

- **Plan:** `docs/Engineering Documents/temporal-client-auth-plan.md`, TA-2
  D11. Gate ledger O22 D2 recorded "a dedicated read-only token
  (`veridex:read`)". O25 (same day) widens it to `temporal-system:read`; see
  the last section.
- **Owner decision:** 2026-10-03 session, "As you recommend": a proxy beside
  the UI that fetches and refreshes a short-lived read-only token, with its
  own ServiceAccount.

## Why a proxy

VERIFIED from `github.com/temporalio/ui-server/v2@v2.52.0`, the version in
`temporalio/ui:2.52.0`:

- With its own sign-in off, the UI server forwards only the `Authorization`
  header that arrives with the browser's request (`server/server.go:60`,
  through grpc-gateway). It cannot fetch or refresh a token.
- Temporal tokens live 5 minutes, so a fixed header would expire.
- The chart (temporal 1.6.0, `web-deployment.yaml`) has no sidecar option,
  and every Temporal pod shares ServiceAccount `temporal`.

## What was built

| Piece | Where |
| --- | --- |
| Proxy logic (header rules, CSRF check) | `services/temporal-worker/internal/uiproxy/` |
| Proxy command, in the worker image as `/ui-token-proxy` | `services/temporal-worker/cmd/ui-token-proxy/`, `Dockerfile` |
| Token fetch and refresh: the worker's existing provider, reused | `internal/temporalauth` |
| Sidecar, UI moved to 8081, own ServiceAccount, projected token, `veridex.io/auth-client` label, UI defaults to `veridex` with write actions hidden. Applied only when `UI_PROXY_IMAGE` is set (now `None`) | `gitops/vendor/temporal/render.py` |
| ServiceAccount `temporal-web` (pulls with the existing `ghcr-pull` Secret) | `kubernetes/platform/workflow/temporal/05-web-serviceaccount.yaml` |
| `veridex-messaging/temporal-web` → `temporal-system:read` (O25) | `services/auth-service/internal/service/temporal_token.go` |
| Web egress to auth-service 8080; 8081 open to kubelet probes only | `kubernetes/cluster/wave6-safeguards/veridex-messaging-netpol-30-temporal-web.yaml` |
| auth-service admits the web pods only (not the Temporal server pods) | `kubernetes/cluster/auth-safeguards/10-netpol-auth-service.yaml` |

## Security rule found during the build

The UI server skips its CSRF check whenever a request carries
`Authorization` (`server/csrf/skipper.go`). Traefik strips the basic-auth
header (`removeHeader: true`), so today CSRF is on. A proxy that added the
header to every request would switch it off. The proxy therefore:

- adds the token to `/api/` calls only, so page loads still pass through the
  UI's CSRF middleware, which sets the `_csrf` cookie;
- for `/api/` calls with an unsafe method, runs the same double-submit check
  itself (`X-CSRF-Token` must equal the `_csrf` cookie) and refuses on a
  mismatch;
- strips any caller-supplied `Authorization` and `Authorization-Extras`;
- answers 503 rather than forward an `/api/` call without a token.

## Tests

**Unit tests** (`go test -race ./...` in `services/temporal-worker`: pass):

- A caller's own token is replaced.
- Non-API paths never get the token.
- POST, PUT, PATCH and DELETE need a matching CSRF pair: 4 bad pairs are
  refused, 1 good pair passes.
- With no token, nothing is forwarded.
- Dot segments cannot dodge the API rule.
- The config refuses a non-loopback upstream and an off-cluster plain-http
  token URL.

**Render** (`render.py`, using the same `alpine/helm:3.19.0@sha256:aef9…`
binary, run without Docker):

- `--check` passes with the proxy off; `temporal.yaml` is unchanged.
- With a dummy digest, the render is clean: no YAML anchors, and yamllint
  passes.
- 10 mutations of the rendered web pod are each refused by the new
  assertions: token in the UI container, UI on 8080, remote upstream, wrong
  ServiceAccount, automount on, missing label, write actions on, wrong token
  audience, image by tag, and UI TLS verification off.

**End to end in a real browser** (headless Chromium):

- Setup: UI server from `temporalio/ui:2.52.0@sha256:fc47…` on 8081, the
  proxy on 8080, a fake auth-service, and a fake TLS Temporal frontend that
  logs each call's `authorization`.
- The page loads and the `_csrf` cookie is set.
- Every Temporal call carried the proxy's token: `GetClusterInfo`,
  `ListNamespaces`, `GetSystemInfo`, `DescribeNamespace`,
  `CountWorkflowExecutions` and `ListWorkflowExecutions`.
- auth-service was called once. The workflows page rendered.
- A same-origin POST without `X-CSRF-Token` got 403 from the proxy. With the
  header, it was forwarded to the UI.

## Resolved: the UI needs cluster-wide read (ledger O25)

Same browser test, but with the fake frontend refusing `GetClusterInfo` and
`ListNamespaces` the way Temporal's default authorizer refuses a
`veridex:read` token (PermissionDenied):

- The UI shows only "500 Uh oh. There's an error".
- From the role check (`ta2-permissions-2026-10-03.md`): both calls are
  cluster-scoped and need the system read role, `temporal-system:read`.
  VERIFIED against server v1.31.2's authorizer.
- Not yet checked against a real Temporal server with the authorizer on.

So `veridex:read`, as O22 D2 recorded, would work until TA-3 and then fail.

**Decision (owner, 2026-10-03, "Yes"; gate ledger O25).** The UI holds
`temporal-system:read`. Checked against server v1.31.2's real claim mapper
and authorizer, with a token in that shape:

- Allowed: GetClusterInfo, ListNamespaces, GetSystemInfo, DescribeNamespace,
  ListWorkflowExecutions, CountWorkflowExecutions,
  GetWorkflowExecutionHistory, DescribeWorkflowExecution,
  GetSearchAttributes and ListSchedules.
- Refused: StartWorkflowExecution, SignalWorkflowExecution,
  TerminateWorkflowExecution, ResetWorkflowExecution,
  RequestCancelWorkflowExecution, RegisterNamespace, UpdateNamespace,
  DeleteSchedule, PollWorkflowTaskQueue and StartBatchOperation.

Accepted: the UI can read every namespace, `gate14` (test data) and
`temporal-system` included. `TestTemporalAllowlistIsExact` pins the role;
changing it to `temporal-system:write` fails the test.

## Deploy order

Each step is its own merge, and each needs the owner's authorization:

1. Merge the code. CI publishes a worker image containing `/ui-token-proxy`
   and a new auth-service image.
2. Pin the new auth-service digest. Wait until it is live.
3. Set `UI_PROXY_IMAGE` to the new worker digest, re-render with
   `render.py`, and merge.

Rollback: set `UI_PROXY_IMAGE = None` and re-render. The UI then returns to
its current shape.
