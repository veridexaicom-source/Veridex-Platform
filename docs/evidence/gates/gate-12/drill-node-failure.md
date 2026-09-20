```yaml
gate: 12
check: G12-C9..C12 (fail one storage node; verify data; rebuild; alerts)
captured_utc: 2026-09-20T09:46:45Z .. 2026-09-20T09:56:00Z
repo_commit: 2e722a96966caff2da5ddbaf5db5ce39ed712719   # main after PR #105; PR #106 (RBAC narrowing) NOT deployed
plan_commit: f3a94c675163f83dc4a83c085b7266533c70566e
plan_sha256: 570f85ca54e0e67e929564e1aecf18fd4af9e52653495a4e6aeac6875a54d10f
target_identity: kube-system namespace UID d7d8a462-c503-49ed-a1e0-899f372f9465; API https://127.0.0.1:16443 (SSH tunnel to veridex-server-1 :6443, scripts/start-netcup-kube-tunnel.ps1; UID verified by that script)
captured_by: agent (crash command executed by the agent on the repository owner's explicit chat instruction, 2026-09-20)
command: ssh -i ~/.ssh/veridex_netcup_ed25519 root@152.53.142.131 'echo b > /proc/sysrq-trigger'   # 152.53.142.131 = veridex-server-3 (ansible/inventory/production/hosts.yml)
exit_status: 255   # expected: connection reset by the kernel reboot
proof_class: live
result: PASS for C9, C10, C11; FAIL for C12 (the degraded alert did not fire)
limitations: see the end of this file
```

# Gate 12: unclean crash of a storage node

## Setup (verified immediately before, 09:46:24-09:46:32Z)

- Volume `pvc-89fa76a5-2f60-4ba2-b91f-bb810a7305e9` (PVC `longhorn-acceptance/acc-three`, StorageClass `acc-three-replica`, `numberOfReplicas: 3`), attached to `veridex-agent-1`, robustness `healthy`, replicas `running` on `veridex-server-3`, `veridex-agent-1`, `veridex-agent-2`, none with `failedAt`.
- Baseline: 300 MiB random file `blob`, `sha256 46d5adacea077ebcf323b39e685ac455e6d63c8d39054dce16b967415cb4e436`, written before the crash and re-verified `blob: OK` at 09:39 by a freshly started pod.
- Writer `drill-writer3` (pinned to agent-1, so not on the crashed node): appends a numbered, timestamped line and 64 KiB every second, with `sync`.
- Cluster: 5 nodes Ready, 10 Argo apps Synced/Healthy, etcd 3 healthy voters (leader `veridex-server-2`, checked earlier in the session, ~5 ms).
- Crash target `veridex-server-3` was an etcd follower.

## Timeline (recorder `raw/drill-timeline-2026-09-20.jsonl`, one row per ~10 s)

| UTC | Observation |
|---|---|
| 09:46:45 | Crash issued (T0). ssh: `Connection reset by peer` |
| 09:46:49 - 09:46:58 | Writer stalls 9 s (largest gap in the log), then resumes on its own |
| 09:47:17 | Volume `attached/degraded`; server-3 replica `running(failed)` (T0 + 32 s) |
| 09:47:56 | server-3 replica `running` again; volume still `degraded` |
| 09:48:24 | Volume `attached/healthy`, 3 replicas running (T0 + 99 s) |
| 09:48:00 - 09:48:45 | `LonghornVolumeDegraded` **pending** in the VictoriaMetrics `ALERTS` series (15 s step), then gone. The recorder polls vmalert's own API, which listed it `pending` in its rows from 09:48:24 through 09:49:03 and not in the 09:49:31 row: two sources, a few tens of seconds apart |
| 09:48:00 - 09:48:15 | `LonghornMetricsMissing` pending in the `ALERTS` series; the recorder listed it `pending` in the 09:48:24 row and not in the 09:49:03 row |

`LonghornVolumeDegraded` and `LonghornMetricsMissing` **never reached `firing`**.

The Kubernetes API never marked server-3 NotReady: its `Ready` condition `lastTransitionTime` is unchanged at `2026-09-15T22:06:56Z`. The reboot is proven by `status.nodeInfo.bootID`, which changed from `112104d7-5765-4851-8b89-e4825cdcb41d` to `d5b8b264-7ead-40f6-8716-d9015f74c7e3`.

## Data integrity (G12-C10)

```text
$ sha256sum -c blob.sha256      # in the live pod, 09:54Z, after recovery
blob: OK
46d5adacea077ebcf323b39e685ac455e6d63c8d39054dce16b967415cb4e436  blob
```

Write log (`raw/drill-writer-counter3.log`): 1002 entries, counter strictly consecutive 1..1002 (no lost write), largest inter-write gap 9 s (09:46:49 -> 09:46:58), 119 writes inside 09:46:30-09:48:40. The volume attached to the workload node was never detached.

## What VictoriaMetrics saw (query_range, 5 s step)

`longhorn_volume_robustness{state="degraded",pvc="acc-three"} == 1` was scraped from 09:47:35 to ~09:48:30, about 60 s. vmalert's first evaluation that saw it was 09:48:00; with `for: 1m` it needed to stay degraded until 09:49:00, but the volume was healthy again at 09:48:24. So a real 67 s degradation (Longhorn's own state, 09:47:17-09:48:24) never satisfied a 1-minute `for` once scrape and evaluation delay are added.

## etcd during the event (VictoriaMetrics, job `etcd`)

| | before (09:40-09:46:30) | during (09:46:45-09:50) | after (09:50:30-09:54) |
|---|---|---|---|
| WAL fsync p99, max, server-1 / -2 / -3 | 0.008 / 0.008 / 0.008 s | 0.008 / 0.008 / 0.008 s | 0.011 / 0.009 / 0.010 s |

`up{job="etcd"}` for server-3 was 0 for 4 samples (~60 s); server-1 and server-2 never dropped. `etcd_server_leader_changes_seen_total` did not change on any member in the 10 minutes covering the crash (server-2 stayed leader). This does **not** test the residual risk of replica I/O sharing server-3's disk with etcd under load: the volume held 300 MiB and the rebuild delta was small.

## Longhorn node conditions after the reboot (09:55Z)

`KernelModulesLoaded: True` on all five nodes (the `dm_crypt` fix, refreshed by the manager restart). `Multipathd: False`, reason `MultipathdIsRunning`, `lastTransitionTime 2026-09-20T07:53:44Z` on all five, including server-3 whose manager restarted with the reboot. The host applied the sd* blacklist and asserted the live daemon carries it (`multipathd show config`, 08:35Z), but Longhorn's own check still reports the condition.

## Limitations (what this does not prove)

- One crash, one node, a 300 MiB volume with a light writer. Not a measurement of rebuild time under load or of recovery of a large volume.
- The node returned inside Kubernetes' grace period, so pod-rescheduling behaviour on a NotReady node was **not** exercised: the writer lived on another node by design.
- The degraded alert did not fire; no capacity alert was exercised (disks are at 3-4% used).
- Only the recorder's rows and the queries above are evidence. The drill writer at 09:22 completing and the volume detaching earlier that day was a normal writer exit, not a failure.
- Verifier independence: Tier 0 (same context). Gate 12 is high-risk, so Tier 2 or higher, or the owner's recorded acceptance of a lower tier, is required before `close`.
