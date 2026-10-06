# T1a EG6: network paths are least privilege (live)

**Result: PASS (live_runtime), 14/14 checks.** Sync operation at `9da82be` (#539), 2026-10-06 23:39Z, PostSync hooks in Application `temporal-workers`. Each probe pod carries the workload's labels, so Cilium applied the real policies (`kubernetes/applications/temporal-workers/lifecycle-netprobe-job.yaml`). Every deny target is a listening Service. Target: netcup production (kube-system UID d7d8a462-c503-49ed-a1e0-899f372f9465).

## temporal-worker-lifecycle-netprobe (the lifecycle worker's labels)

```
PASS allow temporal-frontend.veridex-messaging.svc.cluster.local:7233 reachable
PASS allow auth-service.veridex-auth.svc.cluster.local:8080 reachable
PASS deny temporal-internal-frontend.veridex-messaging.svc.cluster.local:7236 blocked
PASS deny temporal-frontend.veridex-messaging.svc.cluster.local:7243 blocked
PASS deny temporal-web.veridex-messaging.svc.cluster.local:8080 blocked
PASS deny nats.veridex-messaging.svc.cluster.local:4222 blocked
PASS deny auth-rw.veridex-auth.svc.cluster.local:5432 blocked
PASS deny auth-redis.veridex-auth.svc.cluster.local:6379 blocked
PASS deny kubernetes.default.svc.cluster.local:443 blocked
PASS deny 1.1.1.1:443 blocked
RESULT PASS
```

## temporal-worker-unlabelled-netprobe (no workload labels)

```
PASS dns resolves
PASS deny auth-service.veridex-auth.svc.cluster.local:8080 blocked
PASS deny temporal-frontend.veridex-messaging.svc.cluster.local:7233 blocked
PASS deny 1.1.1.1:443 blocked
RESULT PASS
```

**Limits:**

- The frontend's ingress from `veridex-auth` (auth-service pods only) is proven live from the allowed side only (EG7: auth-service started runs); the refused side is proven in CI (Declared network policies, isolated k3s).
- #538 alone did not run the probes: Argo CD leaves hooks out of its diff, so a hook-only commit triggers no sync. #539 forced the sync.
