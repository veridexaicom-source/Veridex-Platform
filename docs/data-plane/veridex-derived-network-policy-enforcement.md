# veridex-derived — network policy enforcement: test plan and rollback

First Wave 6 namespace enforced after O10 was decommissioned (ledger O19).
The policies move from `kubernetes/cluster/network-policy/declared/veridex-derived/`
to `kubernetes/cluster/wave6-safeguards/veridex-derived-netpol-*.yaml`, where
the `wave6-safeguards` Application (prune and selfHeal on) applies them.
High-risk change (CLAUDE.md §12: networking): merging it **is** the
enforcement.

## What gets applied

| Object | Kind | Effect |
|---|---|---|
| `default-deny-ingress-egress` | NetworkPolicy | every pod: deny all ingress and egress |
| `allow-coredns` | NetworkPolicy | every pod: DNS to CoreDNS only |
| `redis-cache` | NetworkPolicy | Redis: ingress on 6379 from `veridex.io/redis-client=true` pods in this namespace; no egress beyond DNS |
| `redis-cache-probes` | CiliumNetworkPolicy | Redis: kubelet probes on 6379 from `host, remote-node, health, world` |
| `redis-clients` | NetworkPolicy | `veridex.io/redis-client=true` pods: egress to Redis on 6379 |

## Current state (read 2026-09-28, before merge)

- One workload: Deployment `redis-cache`, 1/1 Ready, 0 restarts, TLS-only on
  6379.
- Its only clients are the Gate 14 test Jobs in this namespace
  (`tools/gate14-data-harness`, label `veridex.io/redis-client=true`).
  Nothing else in the repository or the live cluster connects to it.
- No NetworkPolicy or CiliumNetworkPolicy in the namespace.

**Blast radius:** `redis-cache` and its test clients. No application uses
Redis yet.

## Failure modes and what they look like

| Failure | Symptom | Response |
|---|---|---|
| Probes dropped | `redis-cache` not Ready, then restarts; Hubble drops to 6379 from host/world | rollback |
| Clients blocked | Gate 14 Redis checks time out | rollback, fix the client rule |
| Policy rejected by the API server | `wave6-safeguards` OutOfSync/Degraded; no policy applied | revert; nothing was enforced |

## Live test (run after Argo CD shows `wave6-safeguards` Synced at the merge commit)

The probe pods need write access, so the owner runs them with the break-glass
kubeconfig, recorded as a verification action. Each uses the Redis image the
Deployment already pins, which ships `redis-cli`.

```yaml
# probe.yaml -- set NAME, NAMESPACE and LABEL per test below
apiVersion: v1
kind: Pod
metadata:
  name: NAME
  namespace: NAMESPACE
  labels: {LABEL}
spec:
  restartPolicy: Never
  automountServiceAccountToken: false
  securityContext:
    runAsNonRoot: true
    runAsUser: 999
    seccompProfile: {type: RuntimeDefault}
  containers:
    - name: probe
      image: redis:8.8.3-alpine@sha256:72cb9be22a83a93d233f434b1c954544b0a8da98a9c600ba95a5a43a6d4d32d4
      command: ["sh", "-c", "timeout 8 redis-cli --tls --insecure -h redis-cache.veridex-derived.svc -p 6379 PING; echo rc=$?"]
      securityContext:
        allowPrivilegeEscalation: false
        readOnlyRootFilesystem: true
        capabilities: {drop: [ALL]}
      resources:
        requests: {cpu: 10m, memory: 16Mi}
        limits: {cpu: 100m, memory: 32Mi}
```

A reachable Redis answers `NOAUTH Authentication required.` (connected over
TLS, no credentials sent). A blocked connection times out (`rc=124`) or
reports it could not connect.

| # | Test | Pass condition |
|---|---|---|
| T1 | Objects present | the five objects above exist in `veridex-derived` |
| T2 | Redis stays healthy | Ready, 0 new restarts, for 30 minutes |
| T3 | Allowed client | pod in `veridex-derived` with `veridex.io/redis-client: "true"` gets `NOAUTH` |
| T4 | Unlabelled pod, same namespace | pod in `veridex-derived` without the label times out |
| T5 | Other namespace | labelled pod in `veridex-policy-test` times out |
| T6 | Gate 14 Redis checks | the Gate 14 harness Redis steps pass |
| T7 | Hubble | drops appear only for T4/T5; no drop to 6379 from host, remote-node, health or world |

Delete the probe pods after each test. T5 may be blocked by
`veridex-policy-test`'s own egress policy before it reaches Redis; Hubble
(T7) shows which side dropped it.

## Rollback

Revert the pull request. `wave6-safeguards` prunes the five objects, and with
no policy selecting them the pods are unrestricted again, as before.

Emergency only (if Argo CD itself cannot sync): delete the five objects with
the break-glass kubeconfig, record it as an emergency mutation (§4), and revert
in Git within the hour.
