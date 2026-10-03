# Temporal client-auth TA-2: role check and namespace Job token — evidence (2026-10-03)

**Result: two fixes built, and one blocker found. TA-2 is not closed.**
Nothing here was deployed or checked against the live cluster. Every result
below is local: `static` or `unit` proof class.

- **Plan:** `docs/Engineering Documents/temporal-client-auth-plan.md`, Phase
  TA-2 (D8, D10, D11; EG3), and Phase TA-3's precondition ("every client
  presents a valid token").
- **Why now:** the owner asked to build TA-3. TA-3's precondition is not
  met (D10 and D11 are missing, and EG3 has no evidence), so the owner chose
  to finish TA-2 first (2026-10-03 session: "Finish TA-2 first").

## Finding 1: the worker's role would be refused (fixed)

TA-2 (#395) gave the heartbeat worker `veridex:worker`. VERIFIED against
Temporal server v1.31.2 source (`common/authorization/roles.go`,
`default_authorizer.go`, `common/api/metadata.go`):

- The roles are bit flags, worker=1, read=2, write=4, admin=8. A call is
  allowed when the caller's role is at least the API's required role
  (`hasRole >= getRequiredRole(...)`).
- No code path gives `RoleWorker` any rights. So `worker` ranks below `read`
  and is refused every namespace API, polling included.
- Polling, completing tasks and starting workflows need `write`.
  `RegisterNamespace` needs `admin`. `GetSystemInfo` is always allowed (a
  health-check API).

**Method.** A throwaway Go test calls the real `NewDefaultAuthorizer()` and
`NewDefaultJWTClaimMapper()` from `go.temporal.io/server@v1.31.2`. The tokens
are RS256 JWTs shaped like `MintTemporalToken`'s output, with audience
`temporal-frontend`.

| Token | Call | Allowed |
| --- | --- | --- |
| `veridex:worker` | PollWorkflowTaskQueue, DescribeNamespace, StartWorkflowExecution | No (all three) |
| `veridex:write` | Poll/Respond workflow and activity tasks, StartWorkflowExecution, SignalWorkflowExecution, RecordActivityTaskHeartbeat | Yes |
| `veridex:write` | RegisterNamespace | No |
| `veridex:admin` | DescribeNamespace, RegisterNamespace | Yes |
| `veridex:admin`, wrong audience (`veridex-auth`) | DescribeNamespace | No |
| `veridex:admin`, expired | DescribeNamespace | No |
| `other:admin` | DescribeNamespace in `veridex` | No |
| `veridex:admin`, signed by an unknown key | DescribeNamespace | No |
| any `veridex:*` role | ListNamespaces, GetClusterInfo (cluster scope) | No |

**Fix.** The worker now holds `veridex:write`
(`services/auth-service/internal/service/temporal_token.go`). Accepted:
`write` also allows terminate, reset and signal in `veridex`. The default
authorizer has no narrower role (threat model TM-7, updated).

**Test.** `TestTemporalAllowlistIsExact` pins each workload to exactly one
role. Mutation checks: switching the worker back to `veridex:worker` fails 3
tests; adding a second role to the namespace Job fails 1. `go vet ./...` and
`go test ./...` pass for auth-service.

## D10: namespace Job token (built, not deployed)

- auth-service maps `veridex-workers/temporal-namespace-init` to
  `veridex:admin`.
- `namespace-job.yaml` projects a 600s token with audience `veridex-auth`.
  The Job trades it for a Temporal token with busybox `wget`, and passes that
  token to the CLI as `TEMPORAL_API_KEY`. If no token comes back, the Job
  fails.
- The Job's CiliumNetworkPolicy admits auth-service on 8080, and the Job
  carries `veridex.io/auth-client: "true"`, which auth-service's ingress
  rule requires.
- The PostSync netprobe Job used the same ServiceAccount. It now has its own,
  `temporal-worker-netprobe`, with no token and bound to the empty baseline
  Role, so the admin mapping covers the namespace Job alone.

**Tool check.** VERIFIED from the pinned image
`temporalio/admin-tools:1.31.2@sha256:dbc5fcd6…` (amd64 layers, pulled from
Docker Hub):

- Alpine 3.23.5, BusyBox v1.37.0. Its `wget` supports `--post-data` and
  `--header`.
- `temporal version 1.7.3 (Server 1.31.2)`. It accepts `--api-key`.
- `sed`, `cat` and `sh` are present.
- There is no `curl` or `jq`.

**Script test.** The Job's exact script, taken from the manifest, ran in a
chroot of that image filesystem. Two fakes stood in for the real services: a
TLS gRPC Temporal frontend that logs each call's `authorization` header, and
an auth-service that checks the projected token.

| Case | Exit | Observed |
| --- | --- | --- |
| auth-service returns a token | 0 | `GetSystemInfo`, `DescribeNamespace` and `RegisterNamespace` each carried `Bearer <token>`; namespace registered |
| Second run, namespace exists | 0 | Described, not registered again (1 RegisterNamespace across both runs) |
| auth-service answers 403 | 1 | `wget: server returned error: HTTP/1.0 403 Forbidden`; Temporal never called |
| auth-service returns 200 with no `access_token` | 1 | `auth-service returned no Temporal token`; Temporal never called |
| auth-service down | 1 | `wget: can't connect to remote host`; Temporal never called |
| Token in Job output | — | Not present in any run |

One bug was found and fixed during this test. The first version parsed only
`"access_token":"…"` with no space after the colon. auth-service's Go
encoder writes no spaces, so production would have worked, but the parse was
fragile. It now accepts whitespace around the colon.

## Finding 2, D11: the web UI cannot hold a refreshing token

Update, same day: the owner chose a token proxy beside the UI. It is built
and tested in `ta2-ui-token-proxy-2026-10-03.md`, which also confirms the
UI calls `ListNamespaces` and `GetClusterInfo` on every page load.

VERIFIED from the UI server source, `github.com/temporalio/ui-server/v2@v2.52.0`
(the image is `temporalio/ui:2.52.0`):

- With its own auth off, the UI server forwards only the `Authorization`
  header that arrives with the browser's request (`server/server.go:60`,
  through grpc-gateway). It has no setting to fetch or refresh a token
  itself.
- Its only built-in token source is OIDC sign-in. auth-service is not an OIDC
  provider (gate ledger O22).

Temporal tokens live 5 minutes (`temporalTokenTTL`), so a fixed header, for
example a Traefik header middleware, would stop working within minutes. A
long-lived token is forbidden without a recorded decision (plan section
3.3). D11 needs an owner decision before it can be built.

Two more facts bear on that decision:

- From the role check above: `veridex:read` is refused the cluster-scoped
  `ListNamespaces` and `GetClusterInfo`.
- The UI calls those on every page load (VERIFIED later, in a browser), so
  a `veridex:read`-only UI shows an error page once the authorizer is on.
- The UI runs as ServiceAccount `temporal`, which every Temporal server pod
  shares. Allowlisting it would hand a token to all of them, so the UI needs
  its own ServiceAccount first.

## Not done, and why

- **Deploy.** Merging these changes deploys them: new auth-service image,
  the Job's egress, the Job's token. That needs the owner's authorization.
  Gate ledger O24 recorded "the namespace Job is unchanged", and this
  changes it.
- **EG3.** EG3 needs every client, the UI included, holding a valid token
  live. It cannot pass until D11 is built and deployed.
- **TA-3.** Not started. Its precondition is EG3.
