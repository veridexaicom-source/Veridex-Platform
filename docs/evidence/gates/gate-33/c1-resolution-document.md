```yaml
gate: 33
check: G33-C1
captured_utc: 2026-09-28T12:38:31Z
repo_commit: 8661df581adba14bc8c416ab6a35b87a9a012ea8
plan_commit: 3059e184e8c09bdcccaad4163c984ca74355a9b7
plan_sha256: b40c8f2362aa7b0e3bc11b099853d898e6b570e1b396e176c97d6e70ff6e11c4
target_identity: kube-system namespace UID d7d8a462-c503-49ed-a1e0-899f372f9465; API https://127.0.0.1:16443
captured_by: agent
command: PYTHONIOENCODING=utf-8 sh -c python3 scripts/check-wave5-wave6-resolution.py && grep -n -A3 "^## Decision" docs/architecture/wave5-wave6-resolution.md && grep -n "^| \`nats\`\|^| \`temporal\`" docs/architecture/wave5-wave6-resolution.md
exit_status: 0
proof_class: live
result: PASS
limitations: Checks the document states a decision and names each Application; whether the reasoning is sound was reviewed at Tier 2 (build-status.md).
```

```text
Wave 5/6 resolution holds: veridex-workers (wave 5) clients, veridex-messaging (wave 6) backing; nats and temporal Applications target veridex-messaging; no namespace in two waves.
3:## Decision
4-
5-**Deliberate split, not the same namespace listed twice.** The plan's
6-Namespace rollout order names "Temporal workers and NATS clients" in Wave 5
45:| `nats` | `kubernetes/platform/messaging/nats` | `veridex-messaging` | StatefulSet `nats` (3 peers) |
46:| `temporal` | `kubernetes/platform/workflow/temporal` | `veridex-messaging` | Deployments `temporal-frontend`, `-history`, `-matching`, `-worker`; Jobs `temporal-schema`, `temporal-namespace-*` |
```
