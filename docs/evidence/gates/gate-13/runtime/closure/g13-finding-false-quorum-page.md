gate: 13
check: G13-FINDING-1 (regression against Gate 24, found during G13-C4/C5)
captured_utc: 2026-09-27T21:54:45Z
repo_commit: ca44b6532b9cec96a6cfe75a37641c13ba32042f
plan_commit: f3a94c675163f83dc4a83c085b7266533c70566e
plan_sha256: 570f85ca54e0e67e929564e1aecf18fd4af9e52653495a4e6aeac6875a54d10f
target_identity: kube-system namespace UID d7d8a462-c503-49ed-a1e0-899f372f9465; API https://127.0.0.1:16443
captured_by: agent
command: vm-readonly queries (query_range, 15 s step) of minio_cluster_drive_online_total, minio_cluster_drive_offline_total, ALERTS{alertname=~"MinIO.*"}, alertmanager_notifications_total; kubectl logs deploy/alert-sink --since=15m (alert name and summary only)
exit_status: 0
proof_class: live
result: FAIL (Gate 24 invariant G24-C9 does not hold in a real one-instance loss)
limitations: One occurrence, one restart. Why the restarted server exported a two-drive view after it was Ready is not established (ASSUMED: its cluster metrics are computed or cached from its startup view before all peers connect). The survivors' series never dropped below 4 during the ~50 s outage, so drive-offline detection from the survivors' side is also unproven at this resolution.

# A single-instance restart delivers a false P0 MinIOWriteQuorumLost

## What happened (VERIFIED)

| UTC | Event | Source |
|---|---|---|
| 21:48:56 | G13-C4 hard-stops minio-3 (grace 0) | g13-c4.txt |
| 21:48:56-21:49:26 | 4 writers: 322 writes succeed, 0 errors | g13-c4.txt |
| 21:49:30-21:50:15 | MinIOPodCountLow pending (for: not reached) | ALERTS |
| 21:49:45-21:51:30 | restarted minio-3 (new IP 10.44.2.36) exports online=2, offline=2 | query_range |
| ~21:50 | G13-C5: all 4 Ready; post-heal object written and verified | g13-c5.txt |
| 21:50:00-21:50:45 | MinIOWriteQuorumLost pending on instance 10.44.2.36 only | ALERTS |
| 21:51:00-21:51:45 | MinIOWriteQuorumLost **firing** (P0) | ALERTS |
| 21:51 | Alertmanager webhook: 4 notifications, 0 failed; alert-sink logs "MinIO has only 2 drive(s) online: below write quorum" | alertmanager_notifications_total, alert-sink log |
| 21:52:17 | G13-C6: all 368 objects byte-identical; 372 listed (4 in-doubt) | g13-c6.txt |

The other three servers (10.44.4.5, 10.44.3.198, 10.44.0.73) reported
online=4 throughout. The set kept write quorum the whole time: every write
during and after the outage succeeded.

## Why it contradicts Gate 24

Rule (live == repository): `minio_cluster_drive_online_total < 3`, for 1m,
P0. G24-C9 asserted "one lost keeps write quorum and must not [fire]" by
pinning the value to 3. The expression is evaluated per series, so one
server's own (wrong) view is enough to page. A routine single-pod restart
(rollout, node drain, OOM) can therefore page P0 for a set that is healthy.

## Candidate fix (not applied; Gate 24's to decide)

Evaluate quorum across servers, not per server: for example
`max(minio_cluster_drive_online_total) < 3` (quorum is lost only if no
server sees three drives), with a boundary test in which one series is
pinned to 2 while the others stay at 4.
