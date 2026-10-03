# Declared, not enforced

Network policies for the Wave 6 namespaces, written under ordering decision
O10. O10 ended when Gate 33 closed (2026-09-28) and its admission guard was
removed under O19. They are reviewed in Git and schema-validated by
`scripts/test-declared-network-policies.py`, but **no Argo CD Application
sources this directory**, so none is applied. A namespace is enforced by
moving its files into its safeguards Application in its own reviewed,
separately authorized change. On Cilium, any
policy that selects an endpoint, including an allow, puts that direction into
default-deny, so a policy that exists live is enforced.

| Namespace | State |
|---|---|
| `cnpg-system` | DECLARED, not ENFORCED |
| `veridex-database` | DECLARED, not ENFORCED |
| `veridex-messaging` | ENFORCED 2026-10-03 — moved to `wave6-safeguards/veridex-messaging-netpol-*.yaml` |
| `veridex-derived` | ENFORCED 2026-09-28 — moved to `wave6-safeguards/veridex-derived-netpol-*.yaml` |

`veridex-object/` was never an O10 namespace; its policies are declared under
ordering decision O17 and wait for the live tests in
`docs/data-plane/minio-network-policy-test-plan.md`.

Before a namespace is enforced: the policy set must be complete for every
workload there (CI cannot prove completeness; review does), each gap recorded
in `docs/architecture/wave5-wave6-resolution.md` must be closed, and the
enforcement change must carry a live test and a rollback plan.
