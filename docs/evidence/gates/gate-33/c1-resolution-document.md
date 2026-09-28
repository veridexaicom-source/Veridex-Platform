```yaml
gate: 33
check: G33-C1
captured_utc: 2026-09-28T11:56:48Z
repo_commit: 85ac954ea6a2acdc6811a92cfa5a8b55c42f6248
plan_commit: f3a94c675163f83dc4a83c085b7266533c70566e
plan_sha256: 570f85ca54e0e67e929564e1aecf18fd4af9e52653495a4e6aeac6875a54d10f
target_identity: kube-system namespace UID d7d8a462-c503-49ed-a1e0-899f372f9465; API https://127.0.0.1:16443
captured_by: agent
command: sh -c python3 scripts/check-wave5-wave6-resolution.py && grep -n -A3 "^## Decision" docs/architecture/wave5-wave6-resolution.md && grep -n "^| \`nats\`\|^| \`temporal\`" docs/architecture/wave5-wave6-resolution.md
exit_status: 0
proof_class: live
result: PASS
limitations: Checks the document states a decision and names each Application; whether the reasoning is sound is for review.
```

```text
Wave 5/6 resolution holds: veridex-workers (wave 5) clients, veridex-messaging (wave 6) backing; nats and temporal Applications target veridex-messaging; no namespace in two waves.
3:## Decision
4-
5-**Deliberate split, not the same namespace listed twice.** The plan's
6-Namespace rollout order names "Temporal workers and NATS clients" in Wave 5
42:| `nats` | `kubernetes/platform/messaging/nats` | `veridex-messaging` | StatefulSet `nats` (3 peers) |
43:| `temporal` | `kubernetes/platform/workflow/temporal` | `veridex-messaging` | Deployments `temporal-frontend`, `-history`, `-matching`, `-worker`; Jobs `temporal-schema`, `temporal-namespace-*` |
```
