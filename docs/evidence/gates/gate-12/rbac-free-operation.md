```yaml
gate: 12
check: G12-RBAC (the Longhorn manager operates without RBAC write permissions; closes the tracked hardening finding)
captured_utc: 2026-09-20T10:53:26Z .. 2026-09-20T11:09:00Z
repo_commit: 3277119a87922b3d529a3b926b6dad5d3a9825bf   # main after PR #106 (merged 10:56:13Z); PR #107 was merged just before (e0be742)
plan_commit: f3a94c675163f83dc4a83c085b7266533c70566e
plan_sha256: 570f85ca54e0e67e929564e1aecf18fd4af9e52653495a4e6aeac6875a54d10f
target_identity: kube-system namespace UID d7d8a462-c503-49ed-a1e0-899f372f9465; API https://127.0.0.1:16443 (SSH tunnel to veridex-server-1, UID verified by scripts/start-netcup-kube-tunnel.ps1)
captured_by: agent (break-glass kubeconfig for impersonation, pod restarts, and Longhorn CR writes)
command: kubectl auth can-i ... --as=system:serviceaccount:longhorn-system:longhorn-service-account (before and after); kubectl create clusterrolebinding/rolebinding ... --as=... --dry-run=server; pod restarts; PVC create; replica delete
exit_status: 0
proof_class: live
result: PASS
limitations: see the end of this file
```

# The Longhorn manager cannot write RBAC objects, and Longhorn still works

PR #106 changed `render.py` so the rendered ClusterRole `longhorn-role` and Role `longhorn` no longer grant write verbs on `roles`, `rolebindings`, `clusterroles` and `clusterrolebindings`. Upstream granted `*` on the cluster-scoped pair and on the namespaced pair. This is the live test the PR left open.

## Before and after: what the manager's ServiceAccount may do

Measured with `kubectl auth can-i --as=system:serviceaccount:longhorn-system:longhorn-service-account`. Before at 10:54Z, after at 11:00Z (Argo synced #106 at about 11:00).

| Capability | Before (#105 state) | After (#106) |
|---|---|---|
| create `clusterrolebindings` | **yes** | **no** |
| update `clusterroles` | **yes** | **no** |
| delete `clusterrolebindings` | **yes** | **no** |
| `bind` `clusterroles/cluster-admin` | **yes** | **no** |
| `escalate` `clusterroles` | **yes** | **no** |
| create `rolebindings` in `longhorn-system` | **yes** | **no** |
| create `roles` in `longhorn-system` | **yes** | **no** |
| update `volumes.longhorn.io` | yes | yes |
| create `replicas.longhorn.io` | yes | yes |
| update `nodes.longhorn.io` | yes | yes |
| create `pods` in `longhorn-system` | yes | yes |
| create `validatingwebhookconfigurations` | yes | yes |
| update `persistentvolumes` | yes | yes |
| get `secrets` in `longhorn-system` | yes | yes |
| list `clusterroles` | yes | yes |

The "before" row is itself a finding: the manager could bind itself to `cluster-admin` through the API in the deployed state (all seven RBAC writes were `yes`).

Live rules after sync: `ClusterRole longhorn-role`: `roles, rolebindings` and `clusterrolebindings, clusterroles`, each `[get, list, watch]`. `Role longhorn`: `roles, rolebindings` `[get, list, watch]`.

## Adversarial attempts as the manager's identity (server-side dry-run, nothing persisted)

```text
create clusterrolebinding lh-escalation-test --clusterrole=cluster-admin --serviceaccount=longhorn-system:longhorn-service-account
  -> error: clusterrolebindings.rbac.authorization.k8s.io is forbidden: User "system:serviceaccount:longhorn-system:longhorn-service-account" cannot create resource "clusterrolebindings" ...
create rolebinding lh-escalation-test --clusterrole=admin (namespace longhorn-system)
  -> error: rolebindings.rbac.authorization.k8s.io is forbidden: User "system:serviceaccount:longhorn-system:longhorn-service-account" cannot create resource "rolebindings" ...
positive control: create configmap lh-rbac-probe (namespace longhorn-system)
  -> configmap/lh-rbac-probe created (server dry run)
```

## Does Longhorn still work? (all after the sync)

1. **Startup and reconcile paths.** At 11:01:27Z a manager (`veridex-server-1`) and the driver-deployer were deleted. Both came back: managers 5/5, driver-deployer 1/1, all 35 pods in `longhorn-system` Running by 11:02:03Z.
2. **No RBAC errors.** Every pod's log (35 pods, all containers) since 10:57Z: **0** lines matching `is forbidden` or `forbidden:`. Baseline before the change, same scan: 0. No Kubernetes Warning event mentioning Longhorn and forbidden or unauthorized.
3. **New volume.** PVC `longhorn-acceptance/acc-rbac`, StorageClass `longhorn` (2 replicas), provisioned and attached to agent-1, `attached/healthy`.
4. **Write and checksum.** 40 MiB, `sha256 f3d571c3d76f0e5fdbb63b963effc8d0750d0c53c3d1db14e678279a90d38095`.
5. **Forced rebuild.** At 11:06:01Z the replica on `veridex-agent-2` was deleted with scheduling enabled everywhere. The volume went `attached/degraded`, and Longhorn rebuilt it to `healthy` with 2 running replicas by 11:06:35Z (34 s), unaided.
6. **Checksum after rebuild:** `blob: OK`.
7. Longhorn node conditions `Ready`, `Schedulable`, `RequiredPackages`, `KernelModulesLoaded`, `Multipathd`: True on all five nodes. All 5 nodes Ready; Argo apps Healthy (a transient `policy-test` Degraded flap while its verifier Jobs run cleared within a minute).

## Limitations (what this does not prove)

- The window is about 15 minutes after the sync. A Longhorn code path that needs an RBAC write and runs rarely (an upgrade, support-bundle creation, backup-target setup, a first-time feature) would not have run. The 0-line log scan covers what did run; it is not a proof for paths that did not. Re-scan the logs after Longhorn upgrades.
- This closes the API path to `cluster-admin`. The manager is still privileged, runs as root and mounts `/etc`, `/dev`, `/proc` and `/boot` from the host, and its ClusterRole still reads Secrets and can delete Pods and write Nodes, PVs and admission webhook configurations. `longhorn-system` remains node-root-equivalent trust (see `docs/architecture/longhorn.md`).
- The break-glass credential was used for impersonation checks, pod restarts and Longhorn CR writes. Nothing was left changed by the impersonation checks (dry-run only).
- Verifier independence: Tier 0.
