# Declared, not enforced (ordering decision O10)

Network policies for the Wave 6 namespaces Gate 14 uses. They are reviewed
and validated in Git, but **no Argo CD Application sources this directory**,
so none of them is rendered or applied while O10 is active. On Cilium, any
policy that selects an endpoint, including an allow, puts that direction into
default-deny, so a policy that exists live is enforced.

| Namespace | O10 state |
|---|---|
| `cnpg-system` | DECLARED, not ENFORCED |
| `veridex-database` | DECLARED, not ENFORCED |
| `veridex-messaging` | DECLARED, not ENFORCED |
| `veridex-derived` | DECLARED, not ENFORCED |

`veridex-object/` is here for a different reason. It is **not** an O10
namespace and the O10 guard does not cover it. Its policies are declared
under ordering decision O17 and wait only for the live tests in
`docs/data-plane/minio-network-policy-test-plan.md`. `lint-wave6-network-deferral.py`
does not check it.

`scripts/lint-wave6-network-deferral.py` checks, per namespace, as a
best-effort early warning (it models Argo CD rendering and cannot prove it;
the admission guard in `kubernetes/cluster/policies/o10-network-policy-deferral.yaml`
is what actually refuses these policies — see
`docs/security/o10-network-policy-deferral.md`):

- **DECLARED**: default-deny for ingress and egress, DNS egress only to CoreDNS,
  and at least one allow policy selecting every registered workload.
- **ENFORCED = false**: no Application, including the root app, would render
  a `NetworkPolicy` or `CiliumNetworkPolicy` for the namespace, nor a
  `CiliumClusterwideNetworkPolicy` whose endpoint selector could match it.

CI cannot prove a policy set is *complete*; Gate 33's peer review is the check
for that. Enforcement begins only when Gate 33 authorizes it, by moving these
files under a source path in a reviewed change.

O10 ends when Gate 33 closes and expires `2026-10-31T23:59:59Z`.
