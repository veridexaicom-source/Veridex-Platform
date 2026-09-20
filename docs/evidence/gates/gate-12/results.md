# Gate 12 (Longhorn): acceptance results, 2026-09-20

Build-mode results, kept as the working record. **The closure record is `closure.md`**, written after an independent Tier 2 verification returned CLOSE on 2026-09-20; the ledger row is in `docs/evidence/gate-ledger.md` (D111-D121, EG119-EG130). Where this file and `closure.md` differ, `closure.md` governs.
Target: kube-system UID `d7d8a462-c503-49ed-a1e0-899f372f9465`. Repo: `main` @ `249aa30c139a4ce06afa3044a697378a6a015960` (PR #109 merged 12:00Z, after #108 `0a68510`, #106 `3277119`, #107 `e0be742`, #105 `2e722a9`). The C1-C11 checks ran on the #105 state and are re-checked by the recapture on the current state; the C5, C12 and RBAC runs are on the states named in their own files.
Plan: `docs/Engineering Documents/Initial Stages Plan.txt` @ `f3a94c675163f83dc4a83c085b7266533c70566e`, sha256 `570f85ca54e0e67e929564e1aecf18fd4af9e52653495a4e6aeac6875a54d10f`.
Ordering decision O6 applies (Gate 12 closes on its own evidence).

Verdicts are for this run. Evidence: `drill-node-failure.md` (C9-C11), `alert-sustained-degradation.md` and `capacity-alert-firing.md` (C12), `multipathd-disable.md` and `preflight-longhornctl.md` (C5), `rbac-free-operation.md` (hardening), the `recapture-*/` directories (C1, C2, C4, C5, RBAC, health, alert rules re-checked read-only), and `raw/`. C6-C8 rest on the live outputs of the acceptance runs; the recapture cannot re-run them. The independent verifier package is `verifier-package.md`.

| Check | Plan item | Verdict | Basis |
|---|---|---|---|
| G12-C1 | Pinned Longhorn uses declared disks and at least three eligible nodes | **PASS** | Manager/UI images `v1.12.1`; `nodes.longhorn.io`: default disk `/var/lib/longhorn/`, Ready and Schedulable, on exactly agent-1, agent-2, server-3; server-1/-2 have 0 disks |
| G12-C2 | Replica anti-affinity works | **PASS** | Adversarial (fresh scripted capture, `acceptance-c2-c6-c8.md`): a volume asking for 4 replicas on the 3 storage nodes got 3 replicas on 3 distinct nodes and the 4th stayed unscheduled (`Scheduled=False`, `ReplicaSchedulingFailure`) although the disks had 237-486 GiB free; servers 1 and 2 hold no disk. Static check over every existing volume by the recapture: no volume has two replicas on one node |
| G12-C3 | MinIO paths are excluded | **DEFERRED to Gate 13** (owner-authorized 2026-09-20; not a Gate 12 pass) | No MinIO exists, so exclusion cannot be shown behaviourally. Established here: Longhorn's only data path is `/var/lib/longhorn/`, its class is not the default (a PVC naming no class stays Pending), and no MinIO-claimed PV is Longhorn-backed. Gate 13 must show MinIO's data volumes are not Longhorn-backed and its paths do not overlap `/var/lib/longhorn/`. Wording: `verifier-package.md` section 7 |
| G12-C4 | Default StorageClass selection is deliberate | **PASS** | `longhorn` has `is-default-class: "false"`; adversarial: a PVC with no class stayed `Pending` |
| G12-C5 | Preflight | **PASS** | Longhorn's node conditions are all True on all 5 nodes after `dm_crypt` was loaded and `multipathd` disabled and masked (`multipathd-disable.md`). `longhornctl check preflight` v1.12.1 first reported an error on all five nodes (`[KernelModules] nfs is not loaded`); PR #109 loads and persists the module, and the re-run at 12:02Z is **0 errors, 0 warnings on all five nodes**. Details: `preflight-longhornctl.md` |
| G12-C6 | Create PVC | **PASS** | Fresh scripted capture: PVC `acc-c68` (StorageClass `longhorn`) `Bound` in 27 s (`acceptance-c2-c6-c8.md`, `raw/c6-c8-c2-capture-2026-09-20.txt`); `acc-data`, `acc-three`, `acc-degrade`, `acc-rbac` also bound |
| G12-C7 | Write data | **PASS** | Fresh scripted capture: 50 MiB with `conv=fsync`, sha256 `0021f967...13ca`, volume `attached/healthy` with 2 replicas on 2 nodes; earlier runs wrote 200, 300 and 50 MiB with recorded checksums (`drill-node-failure.md`, `alert-sustained-degradation.md`) |
| G12-C8 | Detach / reschedule | **PASS** | Fresh scripted capture: writer on agent-1 deleted, volume `detaching`, reader pinned to agent-2 attached it and printed `blob: OK` with the same sha256, volume `attached/healthy` on agent-2 (`acceptance-c2-c6-c8.md`). Also proven on `acc-degrade` across agent-2 and server-1 (`multipathd-disable.md`) |
| G12-C9 | Fail one storage node | **PASS** | Unclean SysRq reboot of server-3 at 09:46:45Z; `bootID` changed |
| G12-C10 | Verify data | **PASS** | After the crash drill: `sha256sum -c` printed `blob: OK` for baseline `46d5adac...e436`; writer log `raw/drill-writer-counter3.log` (now committed; it had been silently excluded by `.gitignore`'s `*.log`) has 1002 entries, strictly consecutive 1..1002, largest gap 9 s. The recapture re-derives the continuity from that committed file |
| G12-C11 | Rebuild | **PASS** | Replica failed 09:47:17Z, back 09:47:56Z, volume healthy 09:48:24Z (67 s degraded) |
| G12-C12 | Rebuild and capacity alerts | **PASS** | Rebuild path: sustained degradation (4m21s to delivery, about 5m22s in total) went pending 10:20:00, firing 10:21:00, delivered to the `ops` receiver (alert-sink) 10:23:30, resolved delivered 10:33:30; checksum and 570 consecutive writes intact; `for: 1m` unchanged (`alert-sustained-degradation.md`). Capacity path: a temporary copy of `LonghornDiskUsageHigh` with only the threshold lowered (70 to 1) went pending, then firing after the unchanged `for: 10m`, was delivered to `ops` for all three storage disks at 12:16:55 and resolved at 12:26:55; production rule untouched, all temporary objects removed (`capacity-alert-firing.md`). The plan does not name the faulted, node-not-ready or metrics-missing alerts; they are installed and evaluable and were not fired. The 70% constant itself has not fired in production |

Stop condition (verbatim): "MinIO backed by Longhorn, replicas share a node/path, fewer than three eligible domains without accepted risk, or failed recovery." **Not triggered:** no MinIO exists; replicas were on distinct nodes; three eligible domains; recovery succeeded.

## Blocking Gate 12 closure

Resolved since the previous version of this file:

- **PR #106** (manager cannot write RBAC objects) is merged and tested live: all seven RBAC writes went yes to no, escalation attempts were Forbidden, and Longhorn restarted, provisioned a new volume and rebuilt a replica with 0 `forbidden` log lines. See `rbac-free-operation.md`.
- **PR #107** (disable and mask `multipathd`) is merged; `main` now matches the hosts.

Still open:

1. **Alerts not fired:** the faulted, node-not-ready and metrics-missing alerts (installed, evaluable, not named by the plan) and the literal 70% threshold of the capacity alert. The verifier decides whether that matters; my reading of the plan text is that it does not.
2. **Independent verification** must be Tier 2 or higher, and the owner has ruled out a lower tier or a recorded acceptance. The package for a clean-context verifier is `verifier-package.md`. PR #108 is merged: the default read-only identity can now read `longhorn.io` objects and the recapture passes with it.
3. **C3 deferral** to Gate 13 was **authorized by the owner** on 2026-09-20 (chat: "I agree with all your suggestions proceed as recommended", in reply to the request to authorize the wording in `verifier-package.md` section 7). It is recorded as DEFERRED to Gate 13, not as a Gate 12 pass.
4. **RBAC test window** was about 15 minutes; rarely-run Longhorn paths (upgrade, support bundle, backup target) have not been exercised.
5. The timestamped scripted re-capture exists and is merged (`scripts/gate12-recapture.py`, PR #108; outputs in `recapture-*/`): read-only in code, self-checked, identical across two runs. It re-checks C1, C2, C4, C5, RBAC, health and alert rules, but cannot re-run checksums (no exec) and cannot re-observe the crash drill or the sustained-degradation test. The acceptance fixtures must be cleaned up only after a Tier 2+ `CLOSE`.
6. The Gate 10 / Gate 11 tracked exceptions are unaffected by this work.

## Findings recorded outside the checks

- **IO contention:** while a heavy writer (300 MiB burst, then 2 MiB/s with `sync`) ran on agent-1, the Gate 32 hubble verifier failed 10 consecutive runs (last success 08:41:10Z), and passed again once the writer stopped. Correlation, not a proven cause.
- **`allow-volume-creation-with-degraded-availability=false`** marks `Scheduled=False`; it does not refuse the attach (Longhorn docs; live test).
- **Runtime images** (CSI sidecars, instance manager, engine) are pinned by tag, not digest; `longhorn-static` StorageClass is created at runtime by upstream and is not in Git.
- **Longhorn's environment check** runs on its own schedule (observed transitions at :53 and :23 past the hour), so a host fix can take up to ~30 minutes to show in node conditions; no manager restart is needed.
- **Break-glass scope, still active:** namespace `longhorn-acceptance` (PVCs `acc-data`, `acc-nodefault`, `acc-three`, `acc-degrade`, `acc-rbac`; the pod `rbac-writer` is still running on agent-1), cluster-scoped StorageClass `acc-three-replica`, plus local `kubectl port-forward` processes (vmsingle, vmalert, alertmanager, and one to the removed capacity-test pod). The temporary capacity-test Deployment and ConfigMap in `monitoring` were created and already deleted (verified 0 left). The RBAC test also restarted one manager and the driver-deployer and deleted one replica of `acc-rbac`. Two Longhorn node settings were changed and restored during the alert test (`veridex-agent-2` `allowScheduling` false, then true). Expiry: end of this run, on the owner's instruction. Nothing has been cleaned up.
