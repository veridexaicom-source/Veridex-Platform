```yaml
gate: 12
check: G12-D
captured_utc: 2026-09-20T13:08:19Z
repo_commit: 3cdebc4d79408532e8659aff50f4cbc7195e19d2
plan_commit: f3a94c675163f83dc4a83c085b7266533c70566e
plan_sha256: 570f85ca54e0e67e929564e1aecf18fd4af9e52653495a4e6aeac6875a54d10f
target_identity: kube-system UID d7d8a462-c503-49ed-a1e0-899f372f9465; API https://127.0.0.1:16443
captured_by: agent (scripts/gate12-recapture.py)
command: git show origin/docs/gate-12-acceptance-evidence:docs/evidence/gates/gate-12/raw/* (counter logs, timelines, capture output)
exit_status: 1
proof_class: live
result: NOT EXERCISED
limitations: see NOT EXERCISED / BLOCKED lines below
```

# Write continuity and the raw capture, re-derived from committed raw files

- evidence ref: origin/docs/gate-12-acceptance-evidence = 0099cd067fcaa78331ca4a84b186ff2d1340589b
- drill-writer-counter3.log: 1002 entries, consecutive 1..N: True, largest gap 9 s
- degrade-writer-counter.log: 570 entries, consecutive 1..N: True, largest gap 2 s
- alert test: first degraded row 10:19:12, first firing row 10:21:30, healthy again 10:24:34
- capture: checksum written 0021f9676d0e..., checksum verified on the reader 0021f9676d0e...
- C2 adversarial: 3 of 3 scheduled replicas on distinct nodes, plus an unscheduled replica
- NOT EXERCISED: checksums of the drill volumes cannot be re-run read-only (no exec, no pod creation); only the raw capture's own written-vs-verified checksum is compared
