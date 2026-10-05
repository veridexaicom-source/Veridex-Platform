# Temporal worker service (veridex-workers)

Worker plan D10. Build plan unit 66, phase T0, ordering decision O21.

## What runs

| Object | Where | Purpose |
|---|---|---|
| Deployment `temporal-worker` (2 replicas) | `veridex-workers` | Polls task queue `temporal-worker-liveness` in Temporal namespace `veridex`; keeps `HeartbeatWorkflow` (ID `temporal-worker-heartbeat`) ticking every 60s |
| Sync-hook Job `temporal-namespace-init` | `veridex-workers` | Creates Temporal namespace `veridex` (30d retention) if missing, on every sync. Gets a `veridex:admin` Temporal token from auth-service first (TA-2 D10) |
| PostSync Job `temporal-worker-netprobe` | `veridex-workers` | Proves the worker's network policy: Temporal :7233 reachable, everything else denied (EG2) |
| Application `workers-safeguards` (wave 1) | `argocd` | Quota, limits, RBAC, enforced default deny and egress |
| Application `temporal-workers` (wave 5) | `argocd` | Everything above |

Manifests: `kubernetes/applications/temporal-workers/`,
`kubernetes/cluster/workers-safeguards/`. Code: `services/temporal-worker/`.
Queues and versions: `docs/architecture/temporal-task-queue-registry.md`.
T0 carries no tenant data.

Placement: a required spread rule keeps the two replicas on different nodes.
They may use a control-plane node when an agent is unavailable. If only one
node can take a pod, the second replica stays `Pending` by design; the first
keeps the heartbeat running. Check `kubectl get pods -n veridex-workers -o wide`.

## Health checks (read-only kubectl)

```sh
kubectl get applications -n argocd workers-safeguards temporal-workers
kubectl get deploy,pods,jobs -n veridex-workers
kubectl logs -n veridex-workers job/temporal-worker-netprobe      # ends "RESULT PASS"
kubectl logs -n veridex-workers deploy/temporal-worker --tail=20  # "heartbeat" lines, seq rising
```

Metric: `veridex_temporal_worker_heartbeat_last_tick_timestamp_seconds`
(take `max`; the replica that did not run the tick exports 0).

## Alerts

**TemporalWorkerDown (P2)**: no replica up or scraped for 5m.

1. `kubectl get pods -n veridex-workers`. Look for `ImagePullBackOff`
   (the `ghcr-pull` token expired: see below) or `CrashLoopBackOff`.
2. CrashLoop: read the log. `TEMPORAL_TLS_CA_FILE is required` or an x509
   error means the CA copy is wrong or stale (see below). `dial` or
   `connection refused` means Temporal is down: check the `temporal`
   Application in `veridex-messaging`.
3. Running but not scraped: check the `temporal-worker-metrics` Service has
   endpoints and the vmagent target list.

**TemporalWorkerHeartbeatStale (P2)**: workers up, but no tick for over 3
minutes (or the gauge is missing).

1. Worker logs: `heartbeat chain not running; retrying` means the start
   fails (read its error). Each replica re-starts an ended chain every 5 min.
2. Temporal Web (`temporal-web`), namespace `veridex`, workflow
   `temporal-worker-heartbeat`: a workflow task failing with a
   non-determinism error means a deployed code change broke replay. Roll the
   image back (below); never edit history.
3. Activity failures are retried without limit; their errors are in the
   worker log.

**TemporalWorkerTokenExpiring (P2)**: a replica has under 90 seconds left on
its Temporal token, so its refreshes are failing (TA-2, gate ledger O24). At
expiry its Temporal calls fail with `Unavailable` and retry until a token is
issued.

1. Worker log: each failed exchange says why, for example `auth-service
   answered 401 invalid-workload-token` (the projected token was refused),
   `403 workload-not-permitted` (the ServiceAccount is not on auth-service's
   allowlist), `503 workload-identity-unavailable` (auth-service cannot read
   the cluster JWKS) or `auth-service unreachable` (network or pod down).
2. auth-service: pods Ready, and its log lines `workload identity refused` or
   `workload identity keys unavailable`.
3. `temporal_worker_token_refresh_failures_total` shows how long it has been
   failing. Temporal's authorizer is on (TA-3, 2026-10-04): a worker without
   a valid token is refused, so rolling back to an image without the token
   provider no longer helps. Restore auth-service or the worker's path to it
   (`docs/runbooks/temporal-authorization.md`).

## Procedures

**Re-copy the Temporal CA** (cert-manager reissued it; workers and the Job
fail TLS verification). Needs Secret read in `veridex-messaging`
(break-glass), then a normal PR updating
`kubernetes/applications/temporal-workers/temporal-ca-configmap.yaml`:

```sh
kubectl --kubeconfig ~/.kube/veridex-netcup-breakglass.yaml get secret temporal-frontend-tls \
  -n veridex-messaging -o jsonpath='{.data.ca\.crt}' | base64 -d
```

**Rotate the pull credential** (token `Veridex-GHCR-pull` expires
2026-12-25). In WSL, from a checkout of the branch:

```sh
python3 scripts/new-ghcr-pull-secret.py --token-file ~/.config/veridex/ghcr-pull-token \
  --only veridex-workers --rotate --sops /mnt/c/Users/Daniel/bin/sops.exe
```

**Ship a new image**: merge the change to `services/temporal-worker/` (CI
publishes `sha-<commit>` and prints the digest), then a PR that pins the new
digest in `deployment.yaml`. Workflow changes go behind
`workflow.GetVersion` with a recorded replay history (registry doc).
Before rolling an image back, check the registry doc's **Rollback rule**: an
older image is safe only if every newer version is command-neutral.

**Stop the heartbeat for good**: scale the Deployment to 0 through Git
first; otherwise any replica restarts the chain within 5 min.

**Rollback**: revert the change in Git; Argo CD reconciles. The Namespace
is kept (`Prune=false,Delete=false`), and the Temporal namespace `veridex`
and its workflow history are never deleted as part of a rollback.

## Namespace Job failures

`temporal-namespace-init` is a Sync hook, so while it fails, Argo CD does not
sync the rest of `temporal-workers`. It fails before calling Temporal when it
cannot get a token (TA-2 D10):

- `wget: server returned error: HTTP/1.1 401` or `403`: auth-service refused
  the Job's projected token, or `veridex-workers/temporal-namespace-init` is
  not on its allowlist. Its log says which (`workload identity refused` or
  `temporal token refused`).
- `wget: can't connect to remote host` or `bad address`: auth-service is down
  or the Job's egress to it is missing.
- `auth-service returned no Temporal token`: auth-service answered 200
  without an `access_token`. Check its version.
- `auth-service returned a malformed Temporal token`: the token held
  characters a JWT never has. Treat auth-service as suspect.
- `cat: can't open '/var/run/secrets/veridex-auth/token'` or `projected
  ServiceAccount token is empty`: the kubelet did not project the Job's
  identity token. Check the pod's volumes and events.

Local test of all these paths: `tests/temporal-namespace-job-token/run.sh`.

Fix auth-service, then re-sync. The namespace already exists, so a failed
Job does not stop the running worker. Temporal's authorizer is on (TA-3), so
the Job needs a valid `veridex:admin` token to do anything.

## Netprobe failures

**TemporalWorkerNetprobeFailed (P2, security)** fires when the probe failed
and did not pass on its retry. `temporal-worker-netprobe` fails the sync
when a result is wrong:

- `FAIL allow ... NOT reachable`: the worker's own path is broken (policy,
  Temporal down, DNS).
- `FAIL deny ... REACHABLE`: the policy no longer blocks that target. Treat
  it as a security regression: find which change widened egress.
- `name does not resolve (inconclusive)`: a target Service was renamed or
  removed; update the probe's target list.
