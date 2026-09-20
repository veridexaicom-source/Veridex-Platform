```yaml
gate: 12
check: G12-D
captured_utc: 2026-09-20T12:29:39Z
repo_commit: 249aa30c139a4ce06afa3044a697378a6a015960
plan_commit: f3a94c675163f83dc4a83c085b7266533c70566e
plan_sha256: 570f85ca54e0e67e929564e1aecf18fd4af9e52653495a4e6aeac6875a54d10f
target_identity: kube-system UID d7d8a462-c503-49ed-a1e0-899f372f9465; API https://127.0.0.1:16443
captured_by: agent (scripts/gate12-recapture.py)
command: git show 9a2eb02fbc48ad07f5c0ddfe4431293fe6ea79fa:docs/evidence/gates/gate-12/raw/* (counter logs, timelines) and the two evidence .md files
exit_status: 1
proof_class: live
result: NOT EXERCISED
limitations: see NOT EXERCISED / BLOCKED lines below
```

# Write continuity and recorded checksums, re-derived from committed raw files

- evidence ref: 9a2eb02fbc48ad07f5c0ddfe4431293fe6ea79fa = 9a2eb02fbc48ad07f5c0ddfe4431293fe6ea79fa
- alert test: first degraded row 10:19:12, first firing row 10:21:30, healthy again 10:24:34
- recorded baseline sha256 46d5adacea07... present in the evidence text: True
- recorded baseline sha256 125ef94b793d... present in the evidence text: True
- NOT EXERCISED: checksums cannot be re-run read-only (no exec, no pod creation); only the recorded outputs and raw logs are re-analysed
