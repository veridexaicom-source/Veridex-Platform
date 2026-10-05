# veridex-messaging — network policy enforcement: test procedure and rollback

This is the second Wave 6 namespace to be enforced after O10 was
decommissioned (ledger O19); `veridex-derived` was first. The policies move
from `kubernetes/cluster/network-policy/declared/veridex-messaging/` to
`kubernetes/cluster/wave6-safeguards/veridex-messaging-netpol-*.yaml`, where
the `wave6-safeguards` Application (prune and selfHeal on) applies them.

It is a high-risk change under CLAUDE.md section 12 (networking): **merging
it is the enforcement.** It is the shared prerequisite for Temporal phase T1a
and for any real NATS use (scope section 2.3; O19 bounds this namespace to
test data until it is enforced).

## Owner decision "A" (2026-10-03): kubelet probe ports admit `world`

On this cluster, Cilium intermittently resolves the kubelet's probe source
as `world` instead of `host`. The root cause is recorded in
`kubernetes/cluster/policies/argocd-health-probes.yaml`; it caused 28-40
Argo CD restarts before it was found. The declared policy admitted `world`
only on Temporal's TLS port 7233. The owner chose to admit it on every
kubelet probe port whose loss would restart a stateful or core pod:

| Port | Pod | Protocol | Decision |
|---|---|---|---|
| 7233 | Temporal frontend | gRPC over TLS | `world` admitted, as declared |
| 7234 / 7235 | Temporal history / matching | plaintext internal gRPC | `world` **added**. A dropped probe restarts the pod and stalls every workflow. |
| 8222 | NATS peers | HTTPS monitor | `world` **added**. A dropped probe restarts a JetStream peer. |
| 8080 | Temporal web UI | plaintext, no login of its own | **not** widened. A dropped probe only restarts the UI. |

**Exposure from the added rules:** only sources whose Cilium identity failed
to resolve, on those ports, from inside the cluster (pod IPs are not routable
from outside). 7234 and 7235 carry no authentication; Temporal client mTLS
(scope T1a) is the control that will close that, and this rule is to be
revisited with it.

**Update (2026-10-04, client-auth plan TA-1 to TA-4, ledger O28/O29):**
- **7234/7235:** internode mTLS (TA-1), so a peer without a `temporal-ca`
  certificate fails the handshake. 7236, the internal frontend added in
  TA-3, is the same.
- **Probes:** history, matching and the internal frontend now check their
  own port over loopback inside the container (TA-4a). The kubelet no longer
  dials 7234/7235/7236.
- **`world` removed** from 7234/7235/7236 (TA-4b, #444). They admit host,
  remote-node and health.
- **7233:** keeps `world`. Every call there is authorized from a JWT since
  TA-3.
- **NATS 8222:** unchanged.

## What gets applied

| Object | Kind | Effect |
|---|---|---|
| `default-deny-ingress-egress` | NetworkPolicy | Every pod: deny all ingress and egress. |
| `allow-coredns` | NetworkPolicy | Every pod: DNS to CoreDNS only. |
| `nats-peers` | CiliumNetworkPolicy | NATS: routes 6222 between peers; clients 4222 from `veridex.io/nats-client=true` pods in this namespace; probes 8222. |
| `nats-clients` | CiliumNetworkPolicy | **New.** `veridex.io/nats-client=true` pods may reach NATS on 4222 (the `redis-clients` precedent). |
| `temporal-server` | CiliumNetworkPolicy | Temporal services talk to each other. 7233 from `veridex-workers`, the web UI and the Gate 14 test worker. Probes: `world` on 7233 only (frontend); 7234-7236 admit host/remote-node/health, since their probes run over loopback since TA-4. vmagent on 9090. Egress only to the `temporal` CNPG Cluster on 5432, plus DNS. |
| `temporal-frontend-jwks` | CiliumNetworkPolicy | **Added 2026-10-04 (TA-3).** Frontend pods only: egress to auth-service :8080 for the JWKS. |
| `gate14-temporal-worker` | CiliumNetworkPolicy | Gate 14 test worker: egress to the frontend on 7233. |
| `temporal-web` | CiliumNetworkPolicy | UI: ingress from Traefik and probes on 8080; egress to the frontend on 7233, plus DNS. |

## Current state (read 2026-10-03, before merge)

- **Pods:** 3 NATS peers; Temporal frontend, history, matching, worker and
  web (1 each); 2 completed hook Jobs. Every pod is selected by a policy.
- **No NetworkPolicy or CiliumNetworkPolicy in the namespace.**
- **Clients:**
  - Temporal: the `veridex-workers` worker, its namespace Job and its
    netprobe (all admitted). auth-service does not call Temporal
    (`TEMPORAL_HOST: ""`).
  - NATS: the Gate 14 test clients only.
- **Database:** Temporal uses
  `temporal-rw.veridex-database.svc.cluster.local:5432` (selects
  `cnpg.io/cluster=temporal`; 3 instances running). `veridex-database` is
  not enforced, so its ingress side is open.
- **Monitoring:** vmagent scrapes neither Temporal nor NATS today, so
  enforcement cannot break monitoring.
- **Blast radius:** Temporal Server (the heartbeat worker is its only real
  client), the Temporal web UI, and NATS (no application traffic). Nothing
  outside this namespace changes.

## Failure modes

| Failure | Symptom | Response |
|---|---|---|
| A probe is dropped on a port not covered | Pod not Ready, then restarts; Hubble drops from `host`, `world` or `health` | Revert |
| Temporal cannot reach its database | Frontend and history errors; heartbeat ticks stop; `TemporalWorkerHeartbeatStale` fires | Revert |
| A missed internal Temporal path | Workflows stall; heartbeat stale alert | Revert |
| The UI cannot reach the frontend | The UI loads but shows errors; workflows unaffected | Fix forward or revert |
| The API server rejects a policy | `wave6-safeguards` OutOfSync or Degraded; nothing applied | Revert; nothing was enforced |

## Live test (after `wave6-safeguards` is Synced at the merge commit)

The tests use read-only kubectl, the metrics route, and one-off GitOps probe
Jobs (the method used for the unit 66 drills). They need no break-glass.

| # | Test | Pass condition |
|---|---|---|
| T1 | Objects present | All 7 objects exist and every CiliumNetworkPolicy is `Valid=True` |
| T2 | Pods stay healthy | All NATS and Temporal pods Ready, with 0 new restarts, for 30 minutes |
| T3 | Temporal end to end | The heartbeat chain keeps ticking once a minute with no gap (frontend, matching, history and database all reachable); no TemporalWorker alert |
| T4 | Allowed client path | The `temporal-workers` netprobe still reports `RESULT PASS` on its next sync |
| T5 | Deny inside the namespace | A one-off unlabelled Job in `veridex-messaging` cannot reach NATS 4222, history 7234 or the frontend 7233 |
| T6 | Deny from another namespace | A one-off Job in a namespace with no egress policy cannot reach NATS 4222, history 7234 or the frontend 7233. Its identity resolves normally, so the `world` rules do not match it. Only traffic whose identity failed to resolve can use them (accepted under decision A). |
| T7 | Web UI | The owner opens the Temporal UI through Traefik and sees the `veridex` namespace |

## Rollback

Revert the pull request. `wave6-safeguards` prunes the 7 objects, and with
no policy selecting them the pods are unrestricted again, as before.

**Emergency only** (if Argo CD itself cannot sync): delete the objects with
the break-glass kubeconfig, record it as an emergency mutation (section 4),
and revert in Git within the hour.
