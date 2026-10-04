# Temporal client-auth TA-3: build plan for the authorizer (2026-10-04)

**Status: PROPOSED. Nothing is built or deployed by this document.** TA-3 is
a high-risk change (CLAUDE.md section 12: auth). Each step below needs the
owner's authorization for its own PR.

- **Plan:** `docs/Engineering Documents/temporal-client-auth-plan.md`, Phase
  TA-3 (D12-D15, EG4).
- **Precondition met:** TA-2 closed. Every client presents a token
  (`ta2-closure-eg3-2026-10-04.md`).
- **Facts below are VERIFIED** against Temporal server v1.31.2 source
  (`go.temporal.io/server@v1.31.2`), the vendored chart temporal-1.6.0
  (sha256 `4ea55736…`, matches `VERSION`), the repository at `48b1f9c`, and
  the live cluster (read-only), unless labelled otherwise.

## 1. Current state

| Item | State |
| --- | --- |
| Authorizer | None configured, so `noopAuthorizer`: any caller that reaches port 7233 may call any API, including admin ones |
| Clients with tokens | `temporal-worker` (`veridex:write`), `temporal-namespace-init` (`veridex:admin`), `temporal-web` (`temporal-system:read`) |
| Callers WITHOUT tokens | (a) Temporal's own system worker (scanner, schedules, batcher), which dials the frontend through `publicClient`; (b) the chart's Job `temporal-namespace-1-6-0-39ca949e`, which creates namespace `gate14` as ServiceAccount `temporal` (Complete; reruns only if its spec changes); (c) the Gate 14 test worker `gate14-temporal-worker` (no pod running; its network rule remains) |
| Frontend network | Server pods may reach only Temporal pods, PostgreSQL and DNS (`veridex-messaging-netpol-20-temporal.yaml`); auth-service admits only the web pods from `veridex-messaging` |
| Encryption | Internode mTLS on (TA-1); Cilium WireGuard on (`enable-wireguard: true`) |
| Quota `wave6-baseline` | requests.memory 2992Mi / 4Gi, requests.cpu 1390m / 2.5 |
| Drift | Job `drill-temporal-internode-mtls-2` (TA-1 probe, created 2026-10-03) is still live; Git removed it in `affd1d2`. Harmless; deleting it is a separate, authorized action |

## 2. How the pieces work (source facts)

- **Config** (`common/config/config.go:626-650`): `global.authorization`
  takes `authorizer: default`, `claimMapper: default`,
  `permissionsClaimName` (default `permissions`), `audience`, and
  `jwtKeyProvider.keySourceURIs` / `refreshInterval`. The chart passes
  `server.config.authorization` through unchanged.
- **Audience** (`default_jwt_claim_mapper.go:197`): when `audience` is set,
  a token without that `aud` is refused.
- **Keys** (`default_token_key_provider.go`): JWKS is fetched with a plain
  `http.Get` at start-up and then every `refreshInterval`. Only RS256 and
  ES256 are accepted. If a fetch fails, the old keys are kept. If the
  start-up fetch fails, the frontend has no keys and refuses every token
  until the next refresh. An unknown `kid` does not trigger an early fetch.
  A 200 reply with an empty key set replaces the keys with nothing.
- **Internal frontend**:
  - Its gRPC server uses the **internode** mTLS settings (`service/frontend/fx.go:249-250`), so only pods holding the internode client certificate can connect.
  - It uses `NewInternalClaimMapper` instead of the JWT claim mapper (`temporal/fx.go:557-558`); this is the authorization bypass, by design.
  - With it defined, the system clients dial it with internode TLS (`common/resource/fx.go:453-484`), and `publicClient` must be empty (`config.go:681-683`). The chart handles that: `server.internal-frontend.enabled`, ports 7236 / 6936 / 7246.
- **Restarts:** every server Deployment carries `checksum/config`, so any
  config change restarts frontend, history, matching and worker. History is
  one replica, so expect a short pause in workflow progress (the heartbeat
  alert fires only after 180s plus 2m).

## 3. Proposed change, in three PRs

**Scope:** D12-D15 only. **Out of scope:** new permissions, client mTLS,
TA-4 (removing `world` from 7234 and 7235), Gate 35 namespaces, and
principal attribution in history.

### PR 1: internal frontend (D12), authorizer still off

- `server.internal-frontend.enabled: true` in `gitops/vendor/temporal/values.yaml`; re-render.
- Network policy: the new pods carry `app.kubernetes.io/component: internal-frontend`, which the existing intra-Temporal rule already covers. Kubelet probes on 7236 need the same `host, remote-node, health, world` admission as 7233 (the decision "A" probe issue). This is mitigated because 7236 accepts only internode mTLS clients.
- Quota: one more pod, about 100m CPU and 256Mi memory in requests. That
  leaves about 850Mi of request headroom, enough for a one-at-a-time
  rollout. VERIFY the peak during the rollout.
- **Proof:**
  - The system worker's frontend calls go to 7236, not 7233.
  - Schedules and the scanner keep running.
  - A pod without the internode certificate is refused on 7236: one-off Job, no client certificate, expect a TLS failure.
  - A pod from outside `veridex-messaging` is refused by network policy.
  - No heartbeat gap.

### PR 2: authorizer on (D13)

Values (sketch; exact keys from section 2):

```yaml
server:
  config:
    authorization:
      authorizer: default
      claimMapper: default
      permissionsClaimName: permissions
      audience: temporal-frontend
      jwtKeyProvider:
        keySourceURIs:
          - http://auth-service.veridex-auth.svc.cluster.local:8080/.well-known/jwks.json
        refreshInterval: 1m
```

- Egress: frontend pods only (`component: frontend`) to auth-service TCP
  8080. Ingress on auth-service: the same pods, nothing else from
  `veridex-messaging`'s server pods. The JWKS route is `GET
  /.well-known/jwks.json` (`services/auth-service/internal/router/router.go:109`).
  The repo has no L7 (HTTP-path) rules today; adding one is optional.
- **Callers without tokens, decided before merge:**
  - (b) The chart namespace Job. Either drop it from the render, since the
    `gate14` namespace already exists (Gate 14 is closed, O20 cleanup), or
    accept that any future rerun fails. **Owner decision.**
  - (c) The Gate 14 test worker. Re-running G14-C5 after TA-3 would need a
    token. Accept, since Gate 14 is closed.
- **Order on the day:**
  1. Confirm PR 1 is healthy.
  2. Confirm auth-service is Ready.
  3. Merge PR 2.
  4. Watch the heartbeat, auth-service issuance, and frontend logs for
     `error during initial retrieval of token keys`.

### PR 3: adversarial Job, alerts, runbook (D14, D15)

- **One-off Job, run as never-allowlisted identities.** Expected results:

  | Call | Expected |
  | --- | --- |
  | No token | `PermissionDenied` |
  | Expired token | Refused |
  | Token for another audience (an auth-service API-audience token, the same key as EG3 case B) | Refused |
  | Kubernetes ServiceAccount token (unknown key) | Refused |
  | UI token (`temporal-system:read`) calling StartWorkflowExecution | Refused |
  | Worker token (`veridex:write`) calling RegisterNamespace | Refused |
  | Worker token calling DescribeNamespace in `veridex` | Allowed |

- Then the heartbeat continues, schedules run through the internal
  frontend, and the UI still lists workflows.
- Alert on denied requests from the frontend's authorization metrics, and
  on `error while refreshing token keys`. VERIFY: whether vmagent scrapes
  Temporal server metrics today (the policy admits vmagent on 9090; the
  plan said "not scraped").
- Runbook: symptoms, the rollback below, and the JWKS failure modes.

## 4. Benefits

- Closes "any reachable client can call any Temporal API" (plan residual
  risk, severity High).
- Each workload holds only its role: the worker can't register namespaces,
  and the UI can't start or terminate workflows.

## 5. Risks and failure modes

| Failure | Effect | Detection | Response |
| --- | --- | --- | --- |
| A caller without a token was missed | `PermissionDenied` for it | Denied-request alert; heartbeat if it is the worker | Revert PR 2 |
| Internal frontend misconfigured | System workflows (schedules, scanner) stall | Frontend/worker logs; schedule lag | Revert PR 1 (authorizer still off) |
| JWKS unreachable when the frontend starts | All tokens refused for up to `refreshInterval` (1m) | Frontend log line; heartbeat | Self-heals on refresh; if it doesn't, revert PR 2 |
| auth-service rotates its key without overlap | All tokens refused | Denied-request alert | auth-service publishes old and new keys together |
| auth-service serves an empty key set | All tokens refused | Same | Revert PR 2 |
| JWKS tampered in transit (TM-9) | Forged tokens accepted | None | Mitigated: in-cluster only, WireGuard between nodes, egress pinned to auth-service. Accept, or move JWKS to HTTPS (**owner decision**) |
| Server restart on each config change | Short pause in workflow progress | Heartbeat | Expected; no action |

**Blast radius:** every Temporal client in the cluster. Today that's the
heartbeat worker, the namespace Job and the UI. No tenant data is in
Temporal (O15/O16), and workflow history is never deleted by these changes.

## 6. Owning layer

The vendored chart render (`gitops/vendor/temporal/`) and K8s network
policies (`kubernetes/cluster/wave6-safeguards/`,
`kubernetes/cluster/auth-safeguards/`). Through Argo CD only.

## 7. Rollback

- **PR 2:** revert in Git. The authorizer returns to `noopAuthorizer` on
  the next sync. The frontend restarts, about 5 minutes end to end (Argo
  poll plus restart). Tokens stay harmless.
- **PR 1:** revert in Git. `publicClient` returns, and the system worker
  dials 7233 again.
- No `kubectl` mutation is part of any rollback.

## 8. Validation (CLAUDE.md section 11 order)

| Stage | Check |
| --- | --- |
| Static | `render.py --check`; all repo lints; the rendered config holds the authorization block and `internal-frontend` service, and no `publicClient` |
| Unit | A Go test with the real `NewDefaultAuthorizer` and `NewDefaultJWTClaimMapper` from v1.31.2, the planned `audience`, and RS256 keys. Extends the TA-2 role test with audience-set and audience-missing cases |
| Integration | The rendered config in a local Temporal 1.31.2 (Docker) with a fake JWKS: allowed and refused calls; JWKS down at start-up, then up |
| Adversarial | PR 3's Job, live |
| Recovery | Revert drill: revert PR 2 in Git, confirm clients still work, re-apply. Dated evidence |

## 9. Residual risks

- Principal attribution in history is deferred (plan TA-3 section 15).
- `write` also allows terminate, reset and signal in `veridex` (TM-7).
- The UI can read every namespace (O25).
- JWKS is plain HTTP (TM-9), pending the decision above.
- Live drift: `drill-temporal-internode-mtls-2`.

## Owner decisions needed

1. **Chart namespace Job (`gate14`):** drop it from the render (recommended,
   since the namespace exists and Gate 14 is closed) or keep it and accept
   that a rerun fails.
2. **JWKS transport:** accept in-cluster HTTP with WireGuard and pinned
   egress (recommended for now), or require HTTPS first.
3. **Authorization to build PR 1** (internal frontend, authorizer off).
