```yaml
gate: 12
check: G12-C12b (capacity alert: rule expression fires and is delivered to the receiver)
captured_utc: 2026-09-20T12:04:28Z .. 2026-09-20T12:27:24Z
repo_commit: 249aa30c139a4ce06afa3044a697378a6a015960   # main after PR #109; the production rule under test is the one merged in #105
plan_commit: f3a94c675163f83dc4a83c085b7266533c70566e
plan_sha256: 570f85ca54e0e67e929564e1aecf18fd4af9e52653495a4e6aeac6875a54d10f
target_identity: kube-system namespace UID d7d8a462-c503-49ed-a1e0-899f372f9465; API https://127.0.0.1:16443 (SSH tunnel to veridex-server-1, UID verified by scripts/start-netcup-kube-tunnel.ps1)
captured_by: agent (break-glass kubeconfig, temporary objects in the monitoring namespace)
command: kubectl apply -f raw/capacity-test-copy-manifest-2026-09-20.yaml ... kubectl delete deployment vmalert-capacity-test; kubectl delete configmap vmalert-capacity-test-rules
exit_status: 0
proof_class: live (real metrics, real Alertmanager, real receiver) with a lowered threshold, so not a test of the 70% value itself
result: PASS
limitations: see the end of this file
```

# Capacity alert: fired and delivered through the real path

The plan's acceptance names "rebuild and capacity alerts". The rebuild path was proven by the sustained-degradation test. The capacity alert, `LonghornDiskUsageHigh` (`longhorn_disk_usage_bytes / longhorn_disk_capacity_bytes * 100 > 70`, `for: 10m`, P2, class `capacity`), could not fire naturally: the storage disks are at 3-4% used and there is no safe way to fill 70% of ~500 GB. The owner authorized a test with a temporary in-cluster copy of the rule.

## Method (`raw/capacity-test-copy-manifest-2026-09-20.yaml`)

A temporary `vmalert` Deployment in `monitoring`, identical to production vmalert (same digest-pinned image `victoriametrics/vmalert:v1.152.0@sha256:fcb589f1...`, same security context and resource limits, same datasource `vmsingle`, same notifier `alertmanager`), running one rule that is the production rule with **only the threshold changed, 70 to 1**. `for: 10m`, severity `P2`, class `capacity` and the expression are unchanged. Deliberate differences:

- No `remoteWrite`/`remoteRead`, so the copy writes nothing into production VictoriaMetrics.
- Label `test_copy: "true"` and a summary beginning "TEST COPY", so its alerts cannot be mistaken for real ones.
- Distinct pod label, so no production scrape job, Service or rule selects it.
- `configCheckInterval` 10 s (production 30 s), so the threshold could be flipped back quickly.

The production vmalert, its rules ConfigMap, vmagent and Alertmanager were not modified (verified at the end: production rule still `> 70`, `for: 10m`).

## Timeline (UTC)

| Time | Event |
|---|---|
| 12:04:28 | temporary Deployment and ConfigMap created |
| 12:04:00 | first evaluation: `pending` (activeAt 12:04:00) |
| 12:14:00 | `pending` -> **firing** after the 10-minute `for` |
| about 12:15 | Alertmanager holds 3 alerts (one per storage disk), route P2, receiver `ops` |
| **12:16:55** | **FIRING delivered to the receiver** (alert-sink), one record per disk: `veridex-server-3`, `veridex-agent-2`, `veridex-agent-1` |
| 12:17:55 | test copy's threshold flipped back to 70 (test copy only) |
| 12:18:42 | test vmalert reports no active alerts |
| **12:26:55** | **RESOLVED delivered to the receiver** for all three (`endsAt 12:20:25`); P2 route `group_interval` is 10 m |
| 12:27:24 | Deployment deleted; ConfigMap deleted 12:28 (first `kubectl delete` mis-typed, corrected) |

Delivered records (verbatim in `raw/capacity-alert-sink-delivered-2026-09-20.jsonl`):

```text
FIRING   receiver=ops node=veridex-server-3 startsAt=12:14:00 delivered=12:16:55
FIRING   receiver=ops node=veridex-agent-2  startsAt=12:14:00 delivered=12:16:55
FIRING   receiver=ops node=veridex-agent-1  startsAt=12:14:00 delivered=12:16:55
RESOLVED receiver=ops node=veridex-server-3 startsAt=12:14:00 endsAt=12:20:25 delivered=12:26:55
RESOLVED receiver=ops node=veridex-agent-2  startsAt=12:14:00 endsAt=12:20:25 delivered=12:26:55
RESOLVED receiver=ops node=veridex-agent-1  startsAt=12:14:00 endsAt=12:20:25 delivered=12:26:55
```

## Cleanup verified

0 temporary objects left in `monitoring` (Deployment, ConfigMap, pods, Services), 0 objects anywhere carrying label `veridex.io/temporary=gate-12-capacity-alert-test-2026-09-20`, 0 Alertmanager alerts still carrying `test_copy`, production vmalert/vmagent/alertmanager Running, Argo `monitoring` Synced/Healthy.

## What this proves, and what it does not

- Proves: the capacity expression evaluates against real Longhorn metrics and yields one series per storage disk; with the production `for: 10m` and P2 severity it goes pending, then firing; Alertmanager routes it to receiver `ops`; the receiver records it; and it resolves and the resolution is delivered.
- Does not prove: that the production 70% threshold fires at 70% (it cannot until a disk is really that full; the only difference from production is the constant); or that a human is notified (the receiver is a log sink, as recorded in `alert-sustained-degradation.md`).
- Three test alerts reached the real receiver (labelled `test_copy`). They are in the alert-sink audit log and Loki; they are not real capacity problems.
- The faulted, node-not-ready and metrics-missing alerts remain unexercised; the plan does not name them.
- Verifier independence: Tier 0.
