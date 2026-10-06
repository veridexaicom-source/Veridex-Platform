# Unit 1 (Baseline capture and target-context lock) — closure

**Closed:** 2026-10-06, on the repository owner's instruction ("close unit 1").
**Unit definition:** `docs/Engineering Documents/sequential-service-build-plan.md` unit 1 (§4, Stage A): "Record cluster identity, Kubernetes/K3s version, nodes, namespaces, CRDs, storage classes, Argo applications, Git revision, and existing workloads. Abort on context mismatch."
**Capture:** `20261006T125353Z/`, run by the owner on 2026-10-06T12:53:53Z with `scripts/capture-unit1-baseline.py --context veridex-netcup` (merged in #491), through the SSH tunnel from `scripts/start-netcup-kube-tunnel.ps1`. Committed as `ea2c416`.

Unit 1 deploys nothing, so the §3 runtime exit-gate items do not apply. It
closes on a complete, identity-locked, hash-verified capture. Closure is
recorded in this file only; no gate-ledger row was added, as with units 2
and 51.

## Requirements

| Requirement | Result | Evidence |
|---|---|---|
| Abort on context mismatch | **Met** | The script pins the kubectl context, then compares the kube-system UID before writing anything (exit 2 on a mismatch; covered by tests). Captured UID `d7d8a462-c503-49ed-a1e0-899f372f9465` equals the expected UID recorded in every closed gate since Gate 4. Context `veridex-netcup`. |
| Cluster identity | **Recorded** | `identity.json` |
| Kubernetes/K3s version | **Recorded** | `version.json`: `v1.36.4+k3s1` |
| Nodes | **Recorded** | `nodes.json`: 5 nodes, all `Ready`, all kubelet `v1.36.4+k3s1`, Ubuntu 24.04.5 LTS. 3 control-plane/etcd (`veridex-server-1..3`, taint `control-plane:PreferNoSchedule` only), 2 workers (`veridex-agent-1..2`, no taints). No node carries `node.cloudprovider.kubernetes.io/uninitialized`. None is cordoned. |
| Namespaces | **Recorded** | `namespaces.json`: 19, all `Active` |
| CRDs | **Recorded** | `crds.json`: 70 (longhorn.io 25, postgresql.cnpg.io 11, cilium.io 10, traefik.io 10, cert-manager 6, argoproj.io 3, k3s/helm.cattle.io 4, barmancloud.cnpg.io 1) |
| Storage classes | **Recorded** | `storageclasses.json`: `longhorn`, `longhorn-static`, `longhorn-strict-local`, `minio-local`. None is the default. Git declares three of them non-default (`longhorn`: `gitops/vendor/longhorn/values.yaml` `defaultClass: false` and `kubernetes/infrastructure/storage/longhorn.yaml`; `longhorn-strict-local`: `kubernetes/cluster/wave6-safeguards/storageclass-longhorn-strict-local.yaml`; `minio-local`: `kubernetes/platform/object-storage/00-storageclass.yaml`), so they match Git. `longhorn-static` is not declared in Git: Longhorn creates it itself. Git only blocks its use, with a quota of 0 PVCs in the auth, object and database safeguards. |
| Argo CD applications | **Recorded** | `argocd-applications.json`: 28, all `Synced` and `Healthy`, all at revision `f17bd1f`, all from `github.com/veridexaicom-source/Veridex-Platform` |
| Git revision | **Recorded** | `identity.json`: HEAD and `origin/main` both `f17bd1f0339d984d9676534a6dfab16a7a1f4b1e`; working tree clean |
| Existing workloads | **Recorded** | `workloads.json`: 68 (46 Deployments, 3 StatefulSets, 9 DaemonSets, 10 CronJobs). Every Deployment, StatefulSet and DaemonSet had ready equal to desired. |

## Checks run on the evidence (2026-10-06)

- `verdict.json` is `PASS` with no errors. Each of the 8 data files hashes to
  the SHA-256 recorded there, as stored in Git.
- Git against live, read from `origin/main` `f17bd1f`:
  - Argo CD `Application` names declared in Git: 28. Live: 28. No difference
    either way.
  - Every namespace marked `active` in `docs/architecture/namespace-map.yaml`
    exists live.
  - Live namespaces outside the map's `active` set: `argocd` (lifecycle
    `bootstrap` in the map) and `cilium-secrets` (not in the map; finding 1).

## Findings (recorded, not fixed here)

1. **`cilium-secrets` is not in the namespace map.** Cilium creates this
   namespace for its own secrets. `.claude/CLAUDE.md` §13 requires every
   namespace to have a named owner, a purpose and one managing path. It
   needs a map entry or a recorded exemption.
2. **17 workloads run tag-pinned, not digest-pinned, images.** These are all
   of Argo CD (`v3.5.3`, plus Dex and Redis), kube-vip (`v1.2.3`) and Longhorn
   (`v1.12.1` and its CSI sidecars). Plan §2 control 3 requires immutable
   digests in promoted environments. These belong to the units that own those
   components (3, 11, 12), not to unit 1.
3. **Plan §1's "current-cluster baseline" is superseded.** It lists five Argo
   applications and three namespaces as of 2026-09-15. This capture shows 28
   and 19. The plan is not edited here, for the same lint reason recorded in
   `docs/evidence/unit-2/closure.md`.

## Script fix found by this run

The first real run was on Windows. `write_text` turned `\n` into `\r\n`, so
the files on the owner's disk did not match the hashes in `verdict.json`.
Git converted them back to LF on commit, so the committed evidence does
match (checked above). The script now writes bytes, and the end-to-end test
checks every file's bytes against its recorded hash. A mutation that
reintroduces `\r\n` fails that test.

## Residual risks

1. This is a snapshot from 2026-10-06T12:53:53Z. It is evidence of that
   moment, not a live guarantee.
2. Image references are recorded as declared in pod templates. Running image
   IDs were not compared.
3. Findings 1 and 2 stay open until their owners act.

## Rollback

Revert the commits that added this file and `20261006T125353Z/`. Nothing in
the cluster changes.
