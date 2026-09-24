# Gate 14 criterion change: G14-E1, cluster-scoped stage-2 objects

**Decision (2026-09-24):** the repository owner accepts this clarification of G14-E1. The owner's words in session were "accept E1 as clarified".

This record follows the acceptance spec's rule for changing a criterion after a live run: state the old and new criterion, why it changed, and whether any run had already been observed. It is a separate commit, and it records no result.

> **Where the spec lives.** `docs/evidence/gates/gate-14/acceptance-spec.md` exists only on branch `feat/gate-14-06-acceptance-spec` (last commit `5086629`, 2026-09-22). It is not on `main`, although documents on `main` cite it. Until the spec lands on `main`, this file is the authoritative record of the change, and the spec must adopt it when it lands.

## Old criterion

G14-E1 PASS requires that "each stage started only after the one before it was ready". The spec's stage table puts these in stage 2: "`wave6-safeguards` objects (ResourceQuota, LimitRange, StorageClass)". Stage 2 therefore had to start after stage 1, the four Namespaces.

## New criterion

Stage 2's **namespaced** objects (the ResourceQuotas and LimitRanges) must be created after stage 1, the four Namespaces. Stage 2's **cluster-scoped** object, the StorageClass `longhorn-strict-local`, has no dependency on stage 1 and is exempt from the "after stage 1" clause. It must still exist before stage 3 starts, and before any PVC uses it.

Nothing else in G14-E1 changes. That includes stages 3–5, "ready before the next stage started", and "NATS and Redis created after stage 2".

## Why

- **E1 exists** so that safeguards are in place before workloads. A StorageClass is not inside a namespace and does nothing until a PVC asks for it.
- **Live, `VERIFIED` 2026-09-24:**
  - The StorageClass was created at 2026-09-22T15:47:54Z and the namespaces at 15:48:06Z.
  - The namespaced safeguards were created at 15:48:26Z, after the namespaces.
  - The first PVC of the class was created at 2026-09-23T00:54:26Z, about 9 h after its per-class PVC quotas existed. The placement test at 00:41Z came earlier, but still hours after the quotas.
  - No workload, pod or volume preceded its safeguards.
- **The early StorageClass is not the root problem.** Argo CD applied a cluster-scoped object before the namespace app's contents synced, and the namespaced objects were saved only by retry. That ordering gap is recorded separately as a remediation finding. It is not waived by this change.

## Run already observed

Yes. G14-E1 ran on 2026-09-24T15:31:36Z (`g14-e1-20260924t153136z-19d0731f.txt`) and was FAIL on the old criterion, for this reason alone. That evidence stays as it is. E1 is re-run under the new criterion and recorded as a new evidence file.
