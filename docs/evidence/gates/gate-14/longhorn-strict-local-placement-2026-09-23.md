# Gate 14 — `longhorn-strict-local` placement test, 2026-09-23

**Result: PASS.** On `veridex-server-3`, a volume from `longhorn-strict-local`
gets exactly one Longhorn replica, on the node its pod was scheduled to.

This proves the assumption the StorageClass header labels `ASSUMED`
(`kubernetes/cluster/wave6-safeguards/storageclass-longhorn-strict-local.yaml`):
"with WaitForFirstConsumer, Longhorn places the single replica on the
scheduled node's disk." It is prerequisite 3 in `gitops/platform/cnpg/cluster.yaml`
and step 4 of the owner's fixed Gate 14 order, authorized separately by the
owner on 2026-09-23 ("Placement test first").

| | |
|---|---|
| Target | kube-system namespace UID `d7d8a462-c503-49ed-a1e0-899f372f9465` |
| Mutating identity | break-glass `system:admin`, recorded in `docs/security/incidents/2026-09-23-breakglass-placement-test.md` |
| Verifying identity | default read-only `veridex-operator` for every observation |
| Window | 2026-09-23T00:41:43Z to 00:43:23Z (100 s) |
| Namespace | `veridex-database` — the namespace the Cluster will use, so its quota, LimitRange and Pod Security `restricted` enforcement all applied |

## Method

One PVC (`g14-placement-test`, 1Gi, `longhorn-strict-local`) and one pod
pinned to `veridex-server-3` with `nodeSelector`, compliant with Pod Security
`restricted` (non-root UID 65534, `RuntimeDefault` seccomp, all capabilities
dropped, read-only root filesystem, no service-account token), using the
digest-pinned busybox image the sops-age-validation canary already runs. The
pod wrote a marker file to the volume.

`veridex-server-3` was chosen because the StorageClass header names it: it is
one of the three Longhorn disk nodes, has the smallest disk (~251 GiB) and is
a control-plane node, so it is the placement most likely to go wrong.

## Observations (read-only identity)

| | |
|---|---|
| PVC | Bound ~2 s after creation; volume `pvc-57781490-df89-4331-8953-f4be6dd69a2a` |
| Pod | Running on `veridex-server-3` 37 s after creation |
| Volume | `numberOfReplicas: 1`, `dataLocality: strict-local`, attached to `veridex-server-3`, state attached / robustness healthy |
| Replicas | exactly one, `pvc-57781490-…-r-5299b5f0`, `nodeID: veridex-server-3`, `diskPath: /var/lib/longhorn/`, running |
| Write path | marker written and read back as UID 65534, so `fsGroup` ownership works on this class |

## Retain behaviour, observed during cleanup

Deleting the PVC left the PV `Released` and the Longhorn volume `detached`,
not deleted. That is the protection the StorageClass header describes for a
CloudNativePG re-clone: deleting a failed instance's PVC does not by itself
delete the only local copy of its data. Both were then removed deliberately.

## Cleanup and before/after

Pod, PVC, the Released PV and the orphaned Longhorn volume were deleted in
that order.

| | Before | After |
|---|---|---|
| PVCs in `veridex-database` | 0 | 0 |
| Pods in `veridex-database` | 0 | 0 |
| PVs claimed from `veridex-database` | 0 | 0 |
| Longhorn volumes | 6 | 6 — identical set |
| Longhorn replicas | 14 | 14 |
| Replicas of the test volume | — | 0 |
| `longhorn-strict-local` PVC quota used | 0 | 0 |
| Argo CD Applications Synced/Healthy | 14/14 | 14/14 |

## Finding: the Cluster's control-plane toleration is inert

`veridex-server-3` carries `node-role.kubernetes.io/control-plane` with effect
**`PreferNoSchedule`**, not `NoSchedule`. The toleration in
`kubernetes/platform/databases/cluster/10-cluster.yaml` names
`effect: NoSchedule`, and a toleration only matches a taint of the same effect,
so it matches nothing. It is harmless — `PreferNoSchedule` is a soft
preference, and the Cluster's required anti-affinity across the three Longhorn
disk nodes forces the third instance onto `veridex-server-3` anyway — but the
manifest's comment misdescribes the taint. Not changed here; the manifest's
scheduling spec is out of this test's scope.

## What this does not prove

- Placement on `veridex-agent-1` and `veridex-agent-2`. Same StorageClass and
  Longhorn version, so the same behaviour is expected; the Cluster's first
  deployment will show all three.
- Behaviour when the scheduled node's disk is full or unschedulable in
  Longhorn. With `strict-local`, the expected outcome is a volume that cannot
  attach and a pod left Pending, not a replica placed elsewhere.
- Anything about CloudNativePG itself.
