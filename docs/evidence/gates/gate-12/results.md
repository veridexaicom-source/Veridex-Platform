# Gate 12 (Longhorn): acceptance results, 2026-09-20

Build-mode results. **Not a closure record: Gate 12 is not closed and no ledger row exists.**
Target: kube-system UID `d7d8a462-c503-49ed-a1e0-899f372f9465`. Repo: `main` @ `3277119a87922b3d529a3b926b6dad5d3a9825bf` (PR #106 merged 10:56Z, after #107 `e0be742` and #105 `2e722a9`). The C1-C11 checks below ran on the #105 state; the C5, C12 and RBAC runs are on the states named in their own files.
Plan: `docs/Engineering Documents/Initial Stages Plan.txt` @ `f3a94c675163f83dc4a83c085b7266533c70566e`, sha256 `570f85ca54e0e67e929564e1aecf18fd4af9e52653495a4e6aeac6875a54d10f`.
Ordering decision O6 applies (Gate 12 closes on its own evidence).

Verdicts are for this run. Evidence text lives in `drill-node-failure.md` (C9-C12) and, for the rest, in the live outputs recorded in the session; a timestamped scripted re-capture is still owed before `close`.

| Check | Plan item | Verdict | Basis |
|---|---|---|---|
| G12-C1 | Pinned Longhorn uses declared disks and at least three eligible nodes | **PASS** | Manager/UI images `v1.12.1`; `nodes.longhorn.io`: default disk `/var/lib/longhorn/`, Ready and Schedulable, on exactly agent-1, agent-2, server-3; server-1/-2 have 0 disks |
| G12-C2 | Replica anti-affinity works | **PASS** | 2-replica volume: 2 distinct nodes. 3-replica volume: 3 distinct nodes. Adversarial 4-replica volume on 3 storage nodes: 3 replicas on 3 distinct nodes, the 4th unscheduled (`Scheduled=False`, `ReplicaSchedulingFailure`) |
| G12-C3 | MinIO paths are excluded | **NOT PROVEN** | No MinIO exists. Only proven: Longhorn's single path is `/var/lib/longhorn/` and its class is not the default. Final proof belongs to Gate 13 |
| G12-C4 | Default StorageClass selection is deliberate | **PASS** | `longhorn` has `is-default-class: "false"`; adversarial: a PVC with no class stayed `Pending` |
| G12-C5 | Preflight | **FAIL** (one open finding) | Longhorn's node conditions are all True on all 5 nodes after `dm_crypt` was loaded and `multipathd` disabled and masked (`multipathd-disable.md`). But `longhornctl check preflight` v1.12.1, run on 2026-09-20 11:33Z, reports an **error on all five nodes: `[KernelModules] nfs is not loaded`** (needed for RWX volumes and NFS backup targets; every volume here is RWO). It confirms multipathd inactive and `dm_crypt` loaded. A decision is pending: load and persist `nfs`, or record it as not applicable. Details: `preflight-longhornctl.md` |
| G12-C6 | Create PVC | **PASS** | `acc-data`, `acc-three` bound |
| G12-C7 | Write data | **PASS** | 200 MiB and 300 MiB with recorded sha256 |
| G12-C8 | Detach / reschedule | **PASS** | Pod deleted, volume detached and reattached on another node, checksum matched |
| G12-C9 | Fail one storage node | **PASS** | Unclean SysRq reboot of server-3 at 09:46:45Z; `bootID` changed |
| G12-C10 | Verify data | **PASS** | sha256 `blob: OK`; 1002 consecutive writes, none lost |
| G12-C11 | Rebuild | **PASS** | Replica failed 09:47:17Z, back 09:47:56Z, volume healthy 09:48:24Z (67 s degraded) |
| G12-C12 | Rebuild and capacity alerts | **PASS for the degraded/rebuild path; capacity alert not fired** | Sustained degradation (4m37s): pending 10:20:00, firing 10:21:00, delivered to the `ops` receiver (alert-sink) 10:23:30, recovered, resolved delivered 10:33:30; checksum and 570 consecutive writes intact; `for: 1m` unchanged. The crash drill alone (67 s) had only reached `pending`. `LonghornDiskUsageHigh`, `LonghornVolumeFaulted`, `LonghornNodeNotReady` and `LonghornMetricsMissing` are loaded and healthy but were **not shown to fire**. Details: `alert-sustained-degradation.md` |

Stop condition (verbatim): "MinIO backed by Longhorn, replicas share a node/path, fewer than three eligible domains without accepted risk, or failed recovery." **Not triggered:** no MinIO exists; replicas were on distinct nodes; three eligible domains; recovery succeeded.

## Blocking Gate 12 closure

Resolved since the previous version of this file:

- **PR #106** (manager cannot write RBAC objects) is merged and tested live: all seven RBAC writes went yes to no, escalation attempts were Forbidden, and Longhorn restarted, provisioned a new volume and rebuilt a replica with 0 `forbidden` log lines. See `rbac-free-operation.md`.
- **PR #107** (disable and mask `multipathd`) is merged; `main` now matches the hosts.

Still open:

1. **C12 residual:** the capacity alert (and faulted, node-not-ready, metrics-missing) has not been shown to fire. Decide whether Gate 12 needs that or accepts the degraded-path proof.
2. **`longhornctl check preflight`** now run (from server-1; `preflight-longhornctl.md`) and reports one error on all five nodes: the `nfs` module is not loaded. Load and persist it (the `dm_crypt` precedent), or record it as not applicable to an RWO-only cluster.
3. **Independent verification** must be Tier 2 or higher, and the owner has ruled out a lower tier or a recorded acceptance. The package for a clean-context verifier is `verifier-package.md`. The read-only identity cannot read `longhorn.io` objects until PR #108 merges.
4. **C3 deferral** to Gate 13 is a proposal only (`verifier-package.md`, section 7) and is not yet authorized by the owner; until it is, C3 is `NOT EXERCISED` and blocks closure.
5. **RBAC test window** was about 15 minutes; rarely-run Longhorn paths (upgrade, support bundle, backup target) have not been exercised.
6. The timestamped scripted re-capture now exists (`scripts/gate12-recapture.py` in PR #108, outputs in `recapture-*/`): read-only in code, self-checked, identical across two runs. It re-checks C1, C2, C4, C5, RBAC, health and alert rules, but cannot re-run checksums (no exec) and cannot re-observe the crash drill or the sustained-degradation test. The acceptance fixtures must be cleaned up only after a Tier 2+ `CLOSE`.
7. The Gate 10 / Gate 11 tracked exceptions are unaffected by this work.

## Findings recorded outside the checks

- **IO contention:** while a heavy writer (300 MiB burst, then 2 MiB/s with `sync`) ran on agent-1, the Gate 32 hubble verifier failed 10 consecutive runs (last success 08:41:10Z), and passed again once the writer stopped. Correlation, not a proven cause.
- **`allow-volume-creation-with-degraded-availability=false`** marks `Scheduled=False`; it does not refuse the attach (Longhorn docs; live test).
- **Runtime images** (CSI sidecars, instance manager, engine) are pinned by tag, not digest; `longhorn-static` StorageClass is created at runtime by upstream and is not in Git.
- **Longhorn's environment check** runs on its own schedule (observed transitions at :53 and :23 past the hour), so a host fix can take up to ~30 minutes to show in node conditions; no manager restart is needed.
- **Break-glass scope, still active:** namespace `longhorn-acceptance` (PVCs `acc-data`, `acc-nodefault`, `acc-three`, `acc-degrade`, `acc-rbac`; the pod `rbac-writer` is still running on agent-1), cluster-scoped StorageClass `acc-three-replica`, plus three local `kubectl port-forward` processes (vmsingle, vmalert, alertmanager). The RBAC test also restarted one manager and the driver-deployer and deleted one replica of `acc-rbac`. Two Longhorn node settings were changed and restored during the alert test (`veridex-agent-2` `allowScheduling` false, then true). Expiry: end of this run, on the owner's instruction. Nothing has been cleaned up.
