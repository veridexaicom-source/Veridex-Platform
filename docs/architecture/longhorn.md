# Longhorn (Gate 12)

Replicated block storage for suitable PVCs. Never MinIO data volumes
(`.claude/CLAUDE.md` §6). Gate 12 builds and closes on its own evidence; final
tiering is Gate 26 and the CloudNativePG interaction is Gate 27
(`docs/evidence/gate-ledger.md`, ordering decision O6).

## Design

| Decision | Value | Why |
|---|---|---|
| Version | Longhorn 1.12.1, V1 (iSCSI) engine | `group_vars/all.yml`, Storage section |
| Replicas | 2, soft anti-affinity off | Same section; a volume never has two replicas on one node |
| Disk nodes | `veridex-agent-1`, `veridex-agent-2`, `veridex-server-3` | Three storage domains without new hardware, `capacity-budget.md` §6 |
| Manager | All five nodes | A pod on any node can attach a volume; only labelled nodes hold replicas |
| Disk path | `/var/lib/longhorn/` | Chart default, stated explicitly. MinIO gets its own path in Gate 13 |
| StorageClass | `longhorn`, **not** the default | A default would silently back a PVC that forgot its class, including a MinIO volume |
| Volume with more replicas than storage nodes | Anti-affinity holds (one replica per node); the volume **still attaches, degraded**, with `Scheduled=False` | `allowVolumeCreationWithDegradedAvailability: false` is Longhorn's documented production setting. It marks the volume `Scheduled=False` rather than refusing it (live test 2026-09-20; Longhorn volume-conditions docs). `LonghornVolumeDegraded` is the control |

## Files

| Path | Role |
|---|---|
| `gitops/vendor/longhorn/values.yaml`, `render.py`, `VERSION` | Pinned input and the script that reproduces the manifests |
| `kubernetes/infrastructure/storage/` | Rendered manifests. Never hand-edit; run `render.py` |
| `gitops/platform/longhorn/application.yaml` | Argo CD Application |
| `kubernetes/cluster/namespaces/active/longhorn-system.yaml` | Namespace, owned by `cluster-namespaces` |
| `ansible/playbooks/label-longhorn-nodes.yml`, `roles/longhorn-node-labels` | Applies the disk label declared in `longhorn_storage_nodes` |

`python gitops/vendor/longhorn/render.py --check` fails when the committed
manifests differ from a fresh render of the pinned chart.

## Changes from upstream

Listed and asserted in `render.py`; repeated in the header of each rendered file.

1. Two helm-hook Jobs removed (`longhorn-post-upgrade`, `longhorn-uninstall`);
   the pre-upgrade checker is switched off in values, as the chart's own
   `values.yaml` instructs for Argo CD. The uninstall hook must never run from
   GitOps. On an upgrade, run the post-upgrade step deliberately.
2. `Role longhorn` wildcard verbs replaced by an explicit list, because
   `veridex-deny-wildcard-roles` denies wildcards in any namespace carrying
   `veridex.io/data-classification`, a label the namespace contract requires.
3. Every CRD carries `Prune=false,Delete=false`: pruning a CRD deletes every
   volume object of that kind.
4. `ClusterRoleBinding longhorn-support-bundle` removed. It bound `cluster-admin`
   to a ServiceAccount, and `.claude/CLAUDE.md` §8 allows no standing
   cluster-admin. Admission would not have stopped it: `veridex-deny-privileged-
   rolebindings` checks namespaced RoleBindings only. Cost: Longhorn support
   bundles cannot be generated until an approved, expiring alternative exists.
5. The manager can no longer write RBAC objects: `*` on `clusterroles`,
   `clusterrolebindings` (ClusterRole) and on `roles`, `rolebindings` (Role)
   became get/list/watch.

Also: the Argo CD project gains `scheduling.k8s.io/PriorityClass` (cluster
scoped) for the chart's `longhorn-critical` PriorityClass. Longhorn's own
StorageClass and CSIDriver are created at runtime by longhorn-manager, not by
Argo CD. The PriorityClass named `longhorn-critical` is unrelated to Gate 26's
StorageClass tier of the same name.

## Order of operations

1. Verify the disk layout on the three storage nodes (host access; not done yet).
2. `ansible-playbook playbooks/label-longhorn-nodes.yml` from `ansible/`.
3. Merge. Argo CD syncs automatically. Longhorn reads its default settings
   once, on first start, so step 2 must come first.

Settings changed after first start go through Longhorn `Setting` objects, not
through a re-render.

## Security posture

Closed in the render (`render.py` asserts it; a tampered render that adds an
RBAC write anywhere is stopped):

- No standing `cluster-admin` binding (change 4).
- The manager's ServiceAccount cannot write RBAC objects, cluster-wide or in
  `longhorn-system` (change 5). Upstream's `*` on `clusterroles` and
  `clusterrolebindings` let it bind itself to `cluster-admin` through the API.
  Whether Longhorn works without that is proven live, not assumed: see the
  Gate 12 evidence for the run after this change.

Inherent, not fixable in this repo: the manager is privileged, runs as root and
mounts `/etc`, `/dev`, `/proc` and `/boot` from the host, and its ClusterRole
still reads Secrets and can delete Pods, write Nodes and PersistentVolumes, and
create/patch/delete admission webhook configurations cluster-wide. Treat
`longhorn-system` as node-root-equivalent. Narrowing those would break the
operator; the answer is that nothing else may run in that namespace.

## Preflight findings (live, 2026-09-20)

Longhorn's own node check on all five nodes reported two failures. Both are
fixed by `ansible/playbooks/prepare-longhorn-hosts.yml`
(`roles/longhorn-host-prereqs`), which applies to every node because a volume's
iSCSI device appears on whichever node runs the pod:

- **`multipathd` running** with a known Longhorn issue: it can claim the iSCSI
  devices and make mount fail with "device busy". The role **disables and masks**
  `multipathd.service` and `multipathd.socket`. Longhorn's guidance is to disable
  multipath when it is not needed, and its node check warns whenever the service
  runs. An `sd*` blacklist was tried first: the live daemon carried it, but
  Longhorn still reported the condition on all five nodes, including one whose
  manager had restarted. The role first asserts, on every run, that the host has
  no multipath dependency (root not on `/dev/mapper`, no `mpath` block devices,
  no device-mapper multipath targets) and refuses to proceed otherwise. All five
  nodes have a single virtio disk (`vda`), verified 2026-09-20.
- **`dm_crypt` not loaded.** Needed only for volume encryption, which is not
  used, but the node condition stays False until it is loaded. Loaded and
  persisted through its own `modules-load.d` file.
- **`nfs` not loaded.** `longhornctl check preflight` v1.12.1 reports this as an
  error on all five nodes; Longhorn's own node conditions do not show it. Needed
  for RWX volumes and NFS backup targets, neither used today. Loaded and
  persisted alongside `dm_crypt`, so RWX support does not depend on the kernel
  loading the module on first use.

## Not proven yet

- Whether Longhorn works with read-only RBAC on `roles`/`rolebindings`/
  `clusterroles`/`clusterrolebindings` (no `bind`/`escalate`). Zero forbidden
  lines in the manager and driver-deployer logs after the first install
  covered the namespaced verb change; the write-removal is proven by the run
  after this change.
- Whether the six upstream NetworkPolicies (`restrictInternalTraffic`, chart
  default) work under Cilium on this cluster. Left at the upstream default.
- Disk layout on the three nodes, including whether etcd on `veridex-server-3`
  shares a device with replica data.
- Longhorn's own CPU/memory overhead (`capacity-budget.md` §8 item 2).
- Runtime-created images (CSI sidecars, instance manager, engine) are pinned by
  tag, not digest.
- `pod-security.kubernetes.io/enforce: privileged` is not set on the namespace;
  it relies on the cluster's current default.
