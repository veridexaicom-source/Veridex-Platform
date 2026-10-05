# Runbook: Temporal authorization

Client-auth plan TA-3 (D15). How Temporal decides who may call it, and what
to do when that goes wrong.

## How it works

- **Who decides:** the public frontend (`temporal-frontend`,
  `veridex-messaging`, port 7233) authorizes every call from a JWT.
  - Config: `gitops/vendor/temporal/values.yaml`, `server.config.authorization`.
  - `render.py` pins it exactly.
- **Where tokens come from:** auth-service, `POST /v1/workload/temporal-token`.
  - Each workload trades its projected ServiceAccount token for a 5-minute
    Temporal token.
  - Audience `temporal-frontend`; a `permissions` claim with one role per
    workload.
  - The allowlist is in
    `services/auth-service/internal/service/temporal_token.go`.

  | Workload | Role |
  | --- | --- |
  | `veridex-workers/temporal-worker` | `veridex:write` |
  | `veridex-workers/temporal-namespace-init` | `veridex:admin` |
  | `veridex-messaging/temporal-web` (UI token proxy) | `temporal-system:read` |

- **Signing keys:** the frontend checks signatures against auth-service's
  JWKS (`http://auth-service.veridex-auth.svc.cluster.local:8080/.well-known/jwks.json`),
  fetched at start-up and every minute.
  - A failed fetch keeps the previous keys.
  - A failed fetch **at start-up** leaves no keys until the next one
    succeeds.
- **Temporal's own services** (system worker, history, matching) use the
  internal frontend (`temporal-internal-frontend`, 7236). It bypasses
  authorization by design, and only pods holding the internode certificate
  can reach it.

Evidence: `docs/evidence/temporal-auth/ta3-*`.

## What the metrics can and cannot see

- **`service_errors_unauthorized`**, scraped as job `temporal-server`: the
  authorizer **denied** the call. No token, or a role or namespace the token
  doesn't hold.
- **`service_errors_authorize_failed`**: the authorizer **errored**.
- **Token-validation failures emit no metric.** That covers a bad
  signature, an expired or forged token, the wrong audience, or keys not
  loaded. They are refused before the authorizer and only logged by the
  frontend as `Authorization error`.
  - A key outage refuses the worker too, so it shows up as
    **TemporalWorkerHeartbeatStale**.

## Alerts

### TemporalAuthorizationDenied (P2, security)

A call was refused for lacking a role. Steady state is zero, because every
client holds exactly the role its calls need.

1. Read the alert's `exported_namespace` (Temporal namespace) and
   `temporal_service`.
2. Decide whether it was a real client:
   - New or changed client code calling an API outside its role: the fix is
     the client, or a reviewed allowlist change in `temporal_token.go` (with
     `TestTemporalAllowlistIsExact` and `tests/temporal-authz`).
   - The web UI hitting an API outside `temporal-system:read`: check
     whether a UI upgrade added a call.
   - Nothing expected was running: treat it as a probe. Find the caller in
     the frontend's log around the time, and check network policy.
3. Never widen a role to silence the alert without a recorded decision.

### TemporalAuthorizerErrors (P1, availability)

The authorizer itself failed, and calls are being refused. Read the frontend
log (`kubectl -n veridex-messaging logs deploy/temporal-frontend`) for
`Authorization error`. If it started with a deploy, revert that deploy
(below).

### TemporalServerMetricsDown (P2, observability)

The `temporal-server` scrape is gone, so the two alerts above can't fire.

- Check the Temporal pods are running.
- Check the vmagent target list.
- Check the `temporal-server` CiliumNetworkPolicy still admits vmagent on
  9090.

### TemporalWorkerHeartbeatStale (existing; see `temporal-worker-service.md`)

Under authorization, add these causes:

| Frontend log (`deploy/temporal-frontend`) | Cause | Do |
| --- | --- | --- |
| `error during initial retrieval of token keys` or `error while refreshing token keys` | The frontend can't fetch JWKS: auth-service down, or the egress policy `temporal-frontend-jwks` / auth-service ingress changed | Restore auth-service or the policy. Recovery is automatic within a minute of the keys being reachable; no restart needed |
| `Authorization error` for the worker, with keys loading fine | The worker's token is wrong: allowlist, audience or role changed | Check auth-service's log for `temporal token minted` / refusals for `veridex-workers/temporal-worker` |
| Worker log shows token refresh failures | The worker can't get tokens. `TemporalWorkerTokenExpiring` usually fires first | Check auth-service and the worker's egress to it |

## Rollback

- **Turn authorization off:** revert the PR that turned it on (#432, merge
  `b862525`) in Git. The frontend restarts with `noopAuthorizer` in about 5
  minutes. Client tokens stay harmless, and no workflow history is touched.
- **Never do this:** turn it off with `kubectl edit` or `helm upgrade` as
  a permanent fix (CLAUDE.md section 15).

## Network and health checks (TA-4)

- **Loopback probes:** history (7234), matching (7235) and the internal
  frontend (7236) probe their own port over loopback inside the container
  (`/usr/bin/nc -z 127.0.0.1 <port>`). The kubelet never dials these ports,
  so they don't admit `world`.
- **Why it matters:** on this cluster Cilium sometimes misreads kubelet
  probes as `world` (`kubernetes/cluster/policies/argocd-health-probes.yaml`).
  If these probes ever went back to tcpSocket, the network policy would drop
  them and restart the pods. `gitops/vendor/temporal/render.py` refuses to
  render that.
- **Never revert the probes alone:** don't revert TA-4a (#442) without
  first restoring `world` on those ports (reverting TA-4b, #444).
- **7233:** the frontend keeps its kubelet tcpSocket probes, and 7233
  admits `world`.

## Rotating auth-service's signing key

Use `scripts/rotate-auth-jwt-key.py` (one PR per step). Plan and checks:
`docs/evidence/temporal-auth/tm12-plan-2026-10-05.md`.

- **Order:** `prepublish` (the new public key as `next_public_key_pem`),
  then `switch` (sign with it; the old public key becomes
  `previous_public_key_pem`), then `retire`.
- **Waits:** after the step 1 rollout, at least 2 minutes (Temporal refetches
  keys every minute). After the step 2 rollout, at least 20 minutes (user
  access tokens live 15 minutes; Temporal tokens 5).
- **Restart:** the Secret change alone restarts nothing. The script also sets
  the pod annotation `veridex.io/jwt-key-rotation`, which rolls the pods.
- **Never delete a slot; blank it.** Argo CD keeps a key that disappears
  from the Secret's `stringData` in the live Secret. A stale `next` key equal
  to the new signing key stops auth-service from starting (2026-10-05). The
  script writes unused slots as `""`; `repair` blanks any slot a file lacks.
- **If new pods crash-loop mid-step:** the old pods keep serving; don't
  restart them (they would read the same Secret). Read the new pod's log,
  fix forward in Git.
- **If you skip the overlap:** calls carrying a token signed by an
  unpublished key are refused until the next refresh; users log in again.
- **Already tested:** a token signed by a still-published previous key is
  accepted (`tests/temporal-authz`).

## Adding a Temporal client

1. Give it its own ServiceAccount, a projected token with audience
   `veridex-auth`, and the `veridex.io/auth-client: "true"` label.
2. Add it to the allowlist with the narrowest role (roles: `read` < `write`
   < `admin`; `worker` grants nothing). Update `TestTemporalAllowlistIsExact`
   and `tests/temporal-authz/authz_test.go`.
3. Network: egress to the frontend on 7233 and to auth-service on 8080.
4. Deploy the client before relying on it. A missing role shows up as
   TemporalAuthorizationDenied.
