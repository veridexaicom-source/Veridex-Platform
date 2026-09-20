```yaml
gate: 12
check: G12-C12 (capacity and rebuild alerts: rule-to-receiver path under sustained degradation)
captured_utc: 2026-09-20T10:18:00Z .. 2026-09-20T10:34:00Z
repo_commit: 2e722a96966caff2da5ddbaf5db5ce39ed712719   # main after PR #105; the rule under test is the one merged in #105, `for: 1m` unchanged
plan_commit: f3a94c675163f83dc4a83c085b7266533c70566e
plan_sha256: 570f85ca54e0e67e929564e1aecf18fd4af9e52653495a4e6aeac6875a54d10f
target_identity: kube-system namespace UID d7d8a462-c503-49ed-a1e0-899f372f9465; API https://127.0.0.1:16443 (SSH tunnel to veridex-server-1, UID verified by scripts/start-netcup-kube-tunnel.ps1)
captured_by: agent (kubectl with the break-glass kubeconfig for Longhorn CR writes; reads via the recorder)
command: |
  kubectl patch nodes.longhorn.io veridex-agent-2 --type merge -p '{"spec":{"allowScheduling":false}}'
  kubectl delete replicas.longhorn.io pvc-575d286f-3f13-4d83-ba05-ee2f76a66caf-r-30541069
  ... hold ...
  kubectl patch nodes.longhorn.io veridex-agent-2 --type merge -p '{"spec":{"allowScheduling":true}}'
exit_status: 0
proof_class: live
result: PASS
limitations: see the end of this file
```

# Sustained degradation: LonghornVolumeDegraded, end to end

The earlier node-crash drill (`drill-node-failure.md`) degraded a volume for ~67 s, which recovered before the rule's `for: 1m` could be met, so the alert only reached `pending`. That is correct anti-flapping behaviour, and the `for:` was **not** changed. This test keeps a volume degraded long enough to exercise the whole path.

## Method

Fresh isolated volume `pvc-575d286f-3f13-4d83-ba05-ee2f76a66caf` (PVC `longhorn-acceptance/acc-degrade`, 3 replicas on agent-1, agent-2, server-3), 50 MiB baseline `sha256 125ef94b793dde479331ccf5c55bed5ddcb169902a6b08c725cec3d65666354a`, a writer on agent-1 appending a numbered line plus 64 KiB per second. Every PV in the cluster at the time was one of my three acceptance volumes; no production volume exists.

1. Baseline confirmed (10:18Z): volume `attached/healthy`, `vmalert` inactive, Alertmanager empty, writer advancing.
2. **10:19:03Z**: Longhorn node `veridex-agent-2` set `allowScheduling=false`, so no new replica can be placed there. Existing replicas on that node were untouched.
3. **10:19:09Z**: exactly one replica removed: the `agent-2` replica of this volume. No other volume's replica was touched.
4. Held until delivery was observed. Measured from the removal command (10:19:09Z): the delivery record is stamped 10:23:30Z (**4 min 21 s** degraded), I confirmed it at 10:23:46Z (4 min 37 s), and the volume was healthy again at 10:24:31Z by my poll (10:24:34Z is the first healthy recorder row), so about 5 min 22 s in total. All exceed the 3-minute minimum.
5. **10:24:02Z**: `allowScheduling=true` restored; the missing replica rebuilt.

## Timeline (recorder rows, changes only; full data in `raw/alert-test-timeline-2026-09-20.jsonl`)

```text
10:17:57 | attached/healthy ['agent-1=running', 'agent-2=running', 'server-3=running'] | vm=0 | vmalert=inactive | AM=none
10:19:12 | attached/degraded ['agent-1=running', 'server-3=running'] | vm=0 | vmalert=inactive | AM=none
10:20:05 | attached/degraded ['agent-1=running', 'server-3=running'] | vm=1 | vmalert=inactive | AM=none
10:20:26 | attached/degraded ['agent-1=running', 'server-3=running'] | vm=1 | vmalert=['pending@10:20:00'] | AM=none
10:21:30 | attached/degraded ['agent-1=running', 'server-3=running'] | vm=1 | vmalert=['firing@10:20:00'] | AM=["active rcv=['ops'] since=10:21:00"]
10:24:02 | attached/degraded ['agent-1=running', 'agent-2=running', 'server-3=running'] | vm=1 | vmalert=['firing@10:20:00'] | AM=["active rcv=['ops'] since=10:21:00"]
10:24:34 | attached/healthy ['agent-1=running', 'agent-2=running', 'server-3=running'] | vm=1 | vmalert=['firing@10:20:00'] | AM=["active rcv=['ops'] since=10:21:00"]
10:24:55 | attached/healthy ['agent-1=running', 'agent-2=running', 'server-3=running'] | vm=0 | vmalert=['firing@10:20:00'] | AM=["active rcv=['ops'] since=10:21:00"]
10:25:27 | attached/healthy ['agent-1=running', 'agent-2=running', 'server-3=running'] | vm=0 | vmalert=inactive | AM=none
```

| Transition | UTC | Notes |
|---|---|---|
| Longhorn reports `degraded` | 10:19:12 | 3 s after the replica was removed |
| VictoriaMetrics first sees `longhorn_volume_robustness{state="degraded"} == 1` | 10:20:05 | 56 s of scrape and metric-export delay |
| inactive -> **pending** (vmalert) | activeAt 10:20:00 | first evaluation that saw it |
| pending -> **firing** (vmalert) | 10:21:00 (row 10:21:30) | after the 1-minute `for` |
| Alertmanager active, receiver `ops` | 10:21:00 | severity P2 route |
| **Delivered to the receiver** (alert-sink) | 10:23:30 | after the P2 route's 2 m `group_wait` |
| volume `healthy` | 10:24:31 (my 4 s poll); first recorder row 10:24:34 | 29 s after scheduling was restored (32 s by the recorder) |
| vmalert -> inactive, Alertmanager empty | 10:25:27 | |
| **Resolved delivered to the receiver** | 10:33:30 | P2 route `group_interval` is 10 m |

## Delivery to the configured receiver (`alert-sink`, verbatim records in `raw/alert-sink-delivered-2026-09-20.jsonl`)

The Alertmanager P2 route is receiver `ops`, a webhook to `alert-sink.monitoring.svc:9095`, which logs one JSON line per alert (the audit trail scraped into Loki). No external channel (Slack, email, PagerDuty) is configured in this cluster, so **the alert-sink is the complete configured receiver path** and that is what is proven here.

```text
FIRING   receiver=ops startsAt=2026-09-20T10:21:00Z endsAt=0001-01-01T00:00:00Z delivered=2026-09-20T10:23:30.891142+00:00
RESOLVED receiver=ops startsAt=2026-09-20T10:21:00Z endsAt=2026-09-20T10:25:00Z delivered=2026-09-20T10:33:30.892278+00:00
```

## After restore

- Volume `attached/healthy`, replicas on `veridex-server-3`, `veridex-agent-2`, `veridex-agent-1` all `running`.
- Checksum: `blob: OK`, `125ef94b793dde479331ccf5c55bed5ddcb169902a6b08c725cec3d65666354a`.
- Writer log (`raw/degrade-writer-counter.log`): 570 entries, counter consecutive 1..570, no gap over 2 s, 335 writes inside 10:19:00-10:24:40 (about 340 possible).
- Longhorn node scheduling restored on all five nodes.
- Other volumes: `acc-data` and `acc-three` were already detached (their writers had finished) and stayed so; no replica of theirs was touched.

## Limitations

- One alert (`LonghornVolumeDegraded`, P2). The other four Longhorn rules were **not** fired: `LonghornVolumeFaulted`, `LonghornNodeNotReady`, `LonghornDiskUsageHigh` (disks are at 3-4% used) and `LonghornMetricsMissing` (it reached `pending` in the crash drill only). The capacity alert is therefore loaded and evaluating (`health=ok`, expression returns data) but has **not been shown to fire**.
- No human is paged: the receiver is a log sink. Delivery here means received-and-recorded, not read.
- The alert took about 4.5 minutes from degradation to receiver (56 s metric delay + up to 30 s evaluation + 60 s `for` + 120 s `group_wait`), and the resolved notice 10 minutes after recovery. A degradation shorter than about 2.5 minutes will not page. That is a design property, recorded here.
- Verifier independence: Tier 0.
