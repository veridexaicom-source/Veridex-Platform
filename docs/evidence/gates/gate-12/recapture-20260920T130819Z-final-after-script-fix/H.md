```yaml
gate: 12
check: G12-H
captured_utc: 2026-09-20T13:08:19Z
repo_commit: 3cdebc4d79408532e8659aff50f4cbc7195e19d2
plan_commit: f3a94c675163f83dc4a83c085b7266533c70566e
plan_sha256: 570f85ca54e0e67e929564e1aecf18fd4af9e52653495a4e6aeac6875a54d10f
target_identity: kube-system UID d7d8a462-c503-49ed-a1e0-899f372f9465; API https://127.0.0.1:16443
captured_by: agent (scripts/gate12-recapture.py)
command: kubectl get pods -n longhorn-system; kubectl get applications -n argocd; kubectl logs <every pod> --all-containers --since=6h
exit_status: 0
proof_class: live
result: PASS
limitations: see NOT EXERCISED / BLOCKED lines below
```

# Longhorn workload health, GitOps state and RBAC errors in logs

- pods in longhorn-system: 35; not Running/Ready: none
- argo cert-manager: Synced/Healthy
- argo cluster-access: Synced/Healthy
- argo cluster-namespaces: Synced/Healthy
- argo cluster-policies: Synced/Healthy
- argo longhorn: Synced/Healthy
- argo monitoring: Synced/Healthy
- argo policy-test: Synced/Healthy
- argo root: Synced/Healthy
- argo site: Synced/Healthy
- argo traefik: Synced/Healthy
- lines matching 'forbidden' in the last 6h across 35 pods: 0
