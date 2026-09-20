```yaml
gate: 12
check: G12-SC
captured_utc: 2026-09-20T12:29:39Z
repo_commit: 249aa30c139a4ce06afa3044a697378a6a015960
plan_commit: f3a94c675163f83dc4a83c085b7266533c70566e
plan_sha256: 570f85ca54e0e67e929564e1aecf18fd4af9e52653495a4e6aeac6875a54d10f
target_identity: kube-system UID d7d8a462-c503-49ed-a1e0-899f372f9465; API https://127.0.0.1:16443
captured_by: agent (scripts/gate12-recapture.py)
command: regex over this file's k(...)/kj(...) call sites
exit_status: 0
proof_class: live
result: PASS
limitations: see NOT EXERCISED / BLOCKED lines below
```

# read-only self-check of this script

- kubectl verbs used: ['config', 'get', 'logs']
- k() whitelists: api-resources, get, logs, version and `config view --minify -o jsonpath`
