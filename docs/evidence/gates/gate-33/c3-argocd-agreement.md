```yaml
gate: 33
check: G33-C3
captured_utc: 2026-09-28T11:56:56Z
repo_commit: 85ac954ea6a2acdc6811a92cfa5a8b55c42f6248
plan_commit: f3a94c675163f83dc4a83c085b7266533c70566e
plan_sha256: 570f85ca54e0e67e929564e1aecf18fd4af9e52653495a4e6aeac6875a54d10f
target_identity: kube-system namespace UID d7d8a462-c503-49ed-a1e0-899f372f9465; API https://127.0.0.1:16443
captured_by: agent
command: sh -c python3 scripts/check-wave5-wave6-resolution.py --live && kubectl -n argocd get applications.argoproj.io nats temporal -o custom-columns=NAME:.metadata.name,PATH:.spec.source.path,DEST:.spec.destination.namespace,SYNC:.status.sync.status,HEALTH:.status.health.status,REV:.status.sync.revision && kubectl get namespace veridex-workers 2>&1; kubectl -n veridex-messaging get deploy,sts -o custom-columns=KIND:.kind,NAME:.metadata.name
exit_status: 0
proof_class: live
result: PASS
limitations: Live Argo CD Application specs as read by the read-only identity; Application sources are compared by path.
```

```text
Wave 5/6 resolution holds: veridex-workers (wave 5) clients, veridex-messaging (wave 6) backing; nats and temporal Applications target veridex-messaging; no namespace in two waves; live Argo CD agrees.
NAME       PATH                                    DEST                SYNC     HEALTH    REV
nats       kubernetes/platform/messaging/nats      veridex-messaging   Synced   Healthy   f517aa6d2ed8e45e42e00a417088dc853acf07c5
temporal   kubernetes/platform/workflow/temporal   veridex-messaging   Synced   Healthy   f517aa6d2ed8e45e42e00a417088dc853acf07c5
Error from server (NotFound): namespaces "veridex-workers" not found
KIND          NAME
Deployment    temporal-frontend
Deployment    temporal-history
Deployment    temporal-matching
Deployment    temporal-worker
StatefulSet   nats
```
