# kubectl access — daily identity and break-glass

Two credentials, deliberately kept apart. Evidence labels per
`.claude/CLAUDE.md` §1.

| | Daily | Break-glass |
|---|---|---|
| Identity | ServiceAccount `veridex-access/veridex-operator` | k3s built-in `system:admin` certificate |
| Rights | **Read-only** (`veridex-operator-read`): get/list/watch, **no Secrets, no exec**; plus GET-only VictoriaMetrics queries through `vm-readonly`, and HTTP GET/POST to the `auth-service` API through the service proxy (both below) | Full cluster-admin (`system:masters`) |
| Revocable | **Yes** — delete the token Secret | **No** — only by rotating k3s's certificates |
| Kubeconfig | `~/.kube/config`, context `veridex-netcup` | `~/.kube/veridex-netcup-breakglass.yaml` only |
| Use for | looking at the cluster | exec, emergency mutations, anything read-only cannot do |

## Why

Until 2026-09-18 the default kubeconfig authenticated as `system:admin`: a
standing cluster-admin credential that cannot be revoked.
`.claude/CLAUDE.md` §8 says cluster-admin has no standing legitimate use
outside a recorded, expiring emergency mutation. The certificate is kept —
there is no other way to recover the cluster — but it is no longer what an
ordinary `kubectl` reaches.

Keeping it in a **separate file**, not a second context in the same file, is
the point: `kubectl config use-context` cannot reach it by accident, and every
break-glass command has to name `--kubeconfig` explicitly, which also makes it
easy to record.

## Daily use

Nothing changes. `kubectl get pods -A`, logs, Argo CD Applications, Cilium
policies, events — all readable. `scripts/start-netcup-kube-tunnel.ps1` still
works: its identity check only reads the `kube-system` namespace.

Secrets are not readable, and that is intended: read access to Secrets would
expose ServiceAccount tokens and repository credentials, which would make this
identity admin-equivalent in practice.

## Reading metrics (VictoriaMetrics)

`kubectl top` does not work here (metrics-server is disabled). Metrics are
read through `vm-readonly`, a vmauth proxy in `monitoring` that forwards only
the query paths (`/api/v1/query`, `query_range`, `series`, `labels`,
`label/<name>/values`, `status/buildinfo`) to vmsingle, and vmalert's
`/api/v1/rules` and `/api/v1/alerts` (rule health and firing/pending alerts)
to vmalert. The daily identity may send HTTP GET to that one Service (Role
`veridex-operator-vm-query`), and nothing else: no POST, no proxy to vmsingle
or vmalert themselves or to any other Service or pod. Writes, deletes,
snapshots, force-merge and vmalert's `/-/reload` are therefore out of reach.
`scripts/test-vm-readonly-route.py` proves this in an isolated k3s on every
CI run.

```powershell
kubectl get --raw "/api/v1/namespaces/monitoring/services/vm-readonly:http/proxy/api/v1/query?query=up"
```

```powershell
kubectl get --raw "/api/v1/namespaces/monitoring/services/vm-readonly:http/proxy/api/v1/alerts"
```

URL-encode the query (for example with `[uri]::EscapeDataString(...)`).

## Calling auth-service (service proxy)

The website prototype (apps/site in the veridex-site repo) signs in
against the real auth-service, and its live verification needs the API
from the workstation. The daily identity may send HTTP GET and POST to
a Service called `auth-service` (Role
`veridex-operator-auth-api-proxy`, owner decision 2026-10-05), and
nothing else: no other Service, no PUT, PATCH or DELETE, and no pod
tunnel of any kind -- `pods/portforward` stays impossible, which also
means no auth-redis or auth-CNPG reach. Like vm-readonly, the Service
name is stable, so the grant is narrowed by `resourceNames` instead of
granting port-forward.

```powershell
kubectl get --raw "/api/v1/namespaces/veridex-auth/services/http:auth-service:8080/proxy/openapi.json"
```

POSTs go through the same prefix (kubectl proxy or an equivalent local
forwarder), for example `.../proxy/v1/token/create`. Revoke by removing
the block from `kubernetes/cluster/access/operator.yaml` through a
reviewed change.

## Break-glass use

```powershell
kubectl --kubeconfig $HOME\.kube\veridex-netcup-breakglass.yaml <command>
```

Record each use per `AGENTS.md` §4 rule (5): an agent's use, even read-only, falls under rule (2) and is recorded within 24 hours quoting the owner's message, which the owner confirms; the owner's own use is recorded within 24 hours with the fields of `docs/security/emergency-access-record-template.md`, and rule (1) applies in full only when that use is an emergency mutation — who, why, what changed.

## Rotating or revoking the daily token

```powershell
kubectl --kubeconfig $HOME\.kube\veridex-netcup-breakglass.yaml `
  -n veridex-access delete secret veridex-operator-token
```

The old token stops working at once. The Secret is Git-managed, so Argo CD's
`selfHeal` recreates it within a sync interval with a **new** token. Copy the
new value into `~/.kube/config` as the `veridex-operator` user's `token`.

Deleting the Secret is therefore both "revoke" (if the token leaked) and
"rotate" (on a schedule). To revoke permanently, remove the binding in
`kubernetes/cluster/access/operator.yaml` through a reviewed change.

## When a new CRD appears

`veridex-operator-read` lists every non-core API group explicitly. A CRD added
in a new group is **not** readable until its group is added to that list. That
is deliberate: new access comes from a reviewed change, not silently.

## Out of scope

- **The old K3s-HA cluster** is a separate context, <!-- provider-drift-ok: documents the read-only reference context separation -->
  `k3s-ha-READONLY-reference`. It is a read-only reference and never a change <!-- provider-drift-ok: documents the read-only reference context separation -->
  target. It was renamed from `default` on 2026-09-18 so no tool that picks
  "the default context" can reach it.
- **Short-lived tokens.** Minting them needs `create` on
  `serviceaccounts/token`, which this identity lacks, so every session would
  start by using break-glass. Worth revisiting if an identity provider (OIDC)
  is ever added.
