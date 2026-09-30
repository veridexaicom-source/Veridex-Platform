```yaml
gate: 33
check: G33-C3
captured_utc: 2026-09-28T12:56:34Z
repo_commit: be08241c4674ff0610db158f53aa7c6cd40d5b83
plan_commit: 3059e184e8c09bdcccaad4163c984ca74355a9b7
plan_sha256: b40c8f2362aa7b0e3bc11b099853d898e6b570e1b396e176c97d6e70ff6e11c4
target_identity: kube-system namespace UID d7d8a462-c503-49ed-a1e0-899f372f9465; API https://127.0.0.1:16443
captured_by: agent
command: PYTHONIOENCODING=utf-8 sh -c python3 scripts/check-wave5-wave6-resolution.py --live && kubectl -n argocd get applications.argoproj.io nats temporal root -o custom-columns=NAME:.metadata.name,PATH:.spec.source.path,DEST:.spec.destination.namespace,SYNC:.status.sync.status,HEALTH:.status.health.status,REV:.status.sync.revision && kubectl get namespace veridex-workers 2>&1; kubectl -n veridex-messaging get deploy,sts -o custom-columns=KIND:.kind,NAME:.metadata.name
exit_status: 0
proof_class: live
result: PASS
limitations: Live Argo CD Application specs as read by the read-only identity; sources compared by path. The static part models Argo CD rendering and cannot prove it (build-status.md).
```

```text
Wave 5/6 resolution holds: veridex-workers (wave 5) clients, veridex-messaging (wave 6) backing; nats and temporal Applications target veridex-messaging; no namespace in two waves; live Argo CD agrees.
NAME       PATH                                    DEST                SYNC     HEALTH    REV
nats       kubernetes/platform/messaging/nats      veridex-messaging   Synced   Healthy   be08241c4674ff0610db158f53aa7c6cd40d5b83
temporal   kubernetes/platform/workflow/temporal   veridex-messaging   Synced   Healthy   be08241c4674ff0610db158f53aa7c6cd40d5b83
root       gitops                                  argocd              Synced   Healthy   be08241c4674ff0610db158f53aa7c6cd40d5b83
Error from server (NotFound): namespaces "veridex-workers" not found
KIND          NAME
Deployment    temporal-frontend
Deployment    temporal-history
Deployment    temporal-matching
Deployment    temporal-worker
StatefulSet   nats
```
