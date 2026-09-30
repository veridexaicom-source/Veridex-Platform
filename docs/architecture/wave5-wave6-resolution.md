# Wave 5 / Wave 6 resolution (Gate 33)

## Decision

**Deliberate split, not the same namespace listed twice.** The plan's
Namespace rollout order names "Temporal workers and NATS clients" in Wave 5
and "CNPG, NATS, Temporal, MinIO and Longhorn" in Wave 6. They are two
different namespaces with two different jobs:

| Wave | Namespace | Holds | Never holds |
|---|---|---|---|
| 5 | `veridex-workers` | Application code that *uses* NATS and Temporal: Temporal workflow/activity workers, NATS publishers and consumers, reconcilers | a NATS server, a Temporal Server service, or their persistence |
| 6 | `veridex-messaging` | The *backing infrastructure*: NATS JetStream peers and Temporal Server (frontend, history, matching, worker) | application workers or application NATS consumers |

The same client/backing split applies to MinIO: its clients arrive with
Wave 4 (`veridex-apps`, file manager and ingestion) and its servers live in
Wave 6 `veridex-object`.

The plan's own Namespace rollout order table states this split in its
Wave 5 and Wave 6 rows, and so does `namespace-map.md`.

## Why split rather than merge

1. **Blast radius and recovery differ.** `veridex-messaging` holds durable
   state (JetStream R3 streams, Temporal's own CNPG-backed history) with a
   restore contract. `veridex-workers` is stateless and redeployable. One
   namespace would force the stricter contract, quota and change control
   onto every worker deploy.
2. **Least privilege.** Workers need only the NATS client port (4222) and
   the Temporal frontend (7233). With a namespace boundary, the declared
   policies admit exactly that from `veridex-workers` and nothing to the
   cluster routes (6222), history (7234), matching (7235) or membership
   ports. Inside one namespace that line would rest on pod labels alone.
3. **Promotion order.** Wave 5's clients can have their deny policy and RBAC
   proven before durable services go live, and stay at zero replicas until
   the Wave 6 backing services pass their own gates (namespace-map.md).
4. **It already is split.** Gate 14 deployed the servers into
   `veridex-messaging` only (below). Merging would mean moving live stateful
   services for no gain.

## Matches the real Argo CD Applications (Gate 14)

| Application | Source path | Destination | Workloads |
|---|---|---|---|
| `nats` | `kubernetes/platform/messaging/nats` | `veridex-messaging` | StatefulSet `nats` (3 peers) |
| `temporal` | `kubernetes/platform/workflow/temporal` | `veridex-messaging` | Deployments `temporal-frontend`, `-history`, `-matching`, `-worker`; Jobs `temporal-schema`, `temporal-namespace-*` |

No Application targets `veridex-workers`; the namespace is `planned` and does
not exist live. `scripts/check-wave5-wave6-resolution.py` fails CI if any of
this stops being true.

**Name trap:** the `temporal-worker` Deployment is Temporal Server's own
internal *worker service* (system workflows such as namespace deletion and
archival). It is backing infrastructure and belongs in Wave 6. It is not a
Wave 5 application worker.

## Known exception: Gate 14 test clients

Gate 14's acceptance harness runs short-lived test clients **inside**
`veridex-messaging`: the NATS test clients (label
`veridex.io/nats-client=true`) and the G14-C5 Temporal test worker Job
(`tools/gate14-temporal-worker/job.yaml`, label
`app.kubernetes.io/name=gate14-temporal-worker`). They are test-only,
ad hoc and not Argo-managed. They exist because `veridex-workers` did not.
No production client may run in `veridex-messaging`. The harness moves to
`veridex-workers` when that namespace is promoted.

## What this resolution does to enforcement

Gate 33 closing ends ordering decision O10. After that, enforcing the
declared Wave 6 policies (`kubernetes/cluster/network-policy/declared/`) is
the expected next change, one namespace at a time under the P4 Enforce step,
each separately authorized (CLAUDE.md §12). Found while resolving, to settle
in the declared set **before** enforcing `veridex-messaging`:

- **Fixed (2026-09-28):** `20-temporal.yaml` admitted no kubelet probes,
  though frontend, history and matching have TCP probes on 7233, 7234 and
  7235. Now admitted from `host, remote-node, health`, plus `world` on 7233
  only: 7233 is TLS, while 7234 and 7235 are plaintext internal gRPC, so the
  `world` misclassification workaround is not extended to them. A dropped
  probe on 7234/7235 at enforcement is the thing to watch in Hubble.
- **Fixed (2026-09-28):** the G14-C5 test worker is admitted to the
  frontend on 7233 and has its own egress-only policy.
- **Open:** the NATS test clients (`veridex.io/nats-client=true`) are
  admitted *into* NATS on 4222, but no policy gives them *egress* to it, so
  under default-deny they could not connect. NATS probes admit only
  `host, remote-node`; check them against the same `world` behaviour.
- Wave 5 client allows (NATS 4222, Temporal 7233 from `veridex-workers`)
  already exist for Temporal. For NATS they are added in `veridex-workers`'
  own promotion, since the namespace does not exist yet.

## Other Wave 6 namespaces (reviewed, unchanged)

- `longhorn-system` carries seven chart-supplied, ingress-only
  `NetworkPolicy` objects, enforced since Gate 12 (O10's recorded
  exception). They are unrelated to the NATS/Temporal overlap and stay as
  they are; Longhorn's egress policy is its own Wave 6 promotion.
- `veridex-object` (MinIO) is not an O10 namespace. Its policies are
  declared under O17 and enforced after their own live test plan.
