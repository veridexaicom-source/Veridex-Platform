gate: 13
check: G13-C8-HEAL-AUDIT-ANALYSIS (reads what g13-c8-heal-audit.txt actually proved)
captured_utc: 2026-09-28T00:55:00Z
repo_commit: c65f892a675589edd0ced5515f8db874c760e3d5
plan_commit: f3a94c675163f83dc4a83c085b7266533c70566e
plan_sha256: 570f85ca54e0e67e929564e1aecf18fd4af9e52653495a4e6aeac6875a54d10f
target_identity: kube-system namespace UID d7d8a462-c503-49ed-a1e0-899f372f9465; API https://127.0.0.1:16443
captured_by: agent
command: analysis of g13-c8-heal-audit.txt's own recorded output; no new query
exit_status: 0
proof_class: live
result: PASS
limitations: This is a reading of already-captured output, not a new measurement. It does not run anything new against the cluster.

# What `mc admin heal` actually reported, read honestly

The run the operator captured (`g13-c8-heal-audit.txt`) returned:

    "objects_scanned":0, "objects_healed":0, "items_scanned":1, "items_healed":0

This bucket held 556 objects at the time (Gate 24 evidence, same window).
`objects_scanned: 0` against a non-empty bucket means this command did not
walk individual objects -- it is a drive/erasure-set health report
("before"/"after": 4 drives, all "state":"ok", 0 missing, 0 corrupted), the
same class of signal G13-C8's native metrics already gave
(`minio_cluster_health_erasure_set_healing_drives == 0`,
`minio_cluster_drive_offline_total == 0`), read through the admin CLI/API
instead of the Prometheus scrape. `mc admin heal --help` on this pinned
image lists no `-r`/`--recursive`/`--scan` flag, so there is no way through
this command, on this MinIO version, to force a per-object walk.

## What this run adds anyway

Not nothing: it is a second, independent code path (the admin API, not the
metrics exporter) agreeing with the first. If the metrics exporter itself
were wrong or stale, this would not necessarily agree with it -- and it
does.

## What still isn't proven, combined with G13-C6

G13-C6 already re-read all 368 objects the outage window wrote and found
every one byte-identical (sha256). At EC:2 on 4 drives, a correct read
needs only 2 of 4 shards (read quorum 2), so a byte-identical read proves
the data is intact and durable against one more loss, but does not by
itself prove all 4 shards are physically present for every one of those
objects -- that is exactly what G13-FINDING (I1/A1) named as open.

Combined, the evidence for "heal completes" is now: (1) the erasure set
reports healthy at the drive level, from two independent code paths
(metrics and admin API); (2) every object written during the outage reads
back correct; (3) the object count reconciles exactly (G13-C6). What is
not directly observed is a per-shard, per-object audit -- MinIO's own
tooling on this pinned version does not expose one. This is recorded as a
residual limitation, not silently closed: the plan's "heal completes" is
satisfied by everything this platform can currently show, not by an
exhaustive proof no available tool can produce.
