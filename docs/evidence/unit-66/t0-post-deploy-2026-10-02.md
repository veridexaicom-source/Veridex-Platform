# Unit 66 phase T0: post-deploy evidence (2026-10-02)

Live evidence for the T0 deployment (PR #350, merge `444994f`) and its
follow-ups (PR #353, merge `c071ca8`). Ordering decision O21.

- **Collected by:** Claude Opus (the author), using the read-only
  `veridex-operator` identity through `scripts/start-netcup-kube-tunnel.ps1`
  (cluster UID verified).
- **Metrics:** read through the `vm-readonly` route.
- **Not used:** break-glass access, and any write to the cluster.

**Summary:** T0 is **Reconciled and Running**, its network policy is proven
live, and its monitoring is live. It is **not yet Verified**: the TW-2
drills (listed at the end) are still to do.

## Results (CLAUDE.md section 10, in order)

| # | Check | Result | Evidence (UTC) |
|---|---|---|---|
| 1 | Applications Synced/Healthy at the merged revision | PASS | At `444994f` (14:24Z): `cluster-namespaces`, `workers-safeguards` and `temporal-workers` were all Synced/Healthy. After #353, at `c071ca8`: `temporal-workers` synced 16:24:26Z and `monitoring` 16:24:34Z, both "successfully synced". |
| 2 | Safeguards before workload (promotion invariant, O21 condition 1) | PASS | NetworkPolicies and the ResourceQuota were created 13:23:52Z and the CiliumNetworkPolicies 13:23:53Z. The first pod (the namespace Job) started 13:24:06Z and the workers 13:24:10Z. |
| 3 | Temporal namespace `veridex` registered | PASS | Job `temporal-namespace-init` Complete (1/1, 4s). Log: "unable to describe namespace veridex: Namespace veridex is not found." then "Namespace veridex successfully registered." |
| 4 | Workloads Running | PASS | Deployment `temporal-worker` 2/2, on `veridex-agent-1` and `veridex-agent-2`, 0 restarts. Namespace `active`, Pod Security `restricted`. Quota in use: 3/12 pods, 100m/500m CPU requests. |
| 5 | Heartbeat ticks once per sequence (EG3) | PASS | Both replicas logged the same chain (run `01a0fcc9-70eb-77a5-950a-b2feef884616`). At 14:26Z there were 63 distinct ticks, seq 0-62, generation 0, about 1 per minute, with **0 duplicates and 0 gaps** across both pods, and no WARN or ERROR lines. |
| 6 | Network policy enforced live (EG2) | PASS | PostSync Job `temporal-worker-netprobe`, run 16:23:48Z, passed on its first attempt (it runs under the worker's own policy). **Allowed:** `temporal-frontend:7233`. **Blocked:** `temporal-frontend:7243`, `temporal-web:8080`, `nats:4222`, `auth-service.veridex-auth:8080`, `kubernetes.default:443`, `1.1.1.1:443`. Result: `RESULT PASS`. kube-state-metrics shows the probe pod `Succeeded`. |
| 7 | Scraped and alerting (D14) | PASS | 16:26:18Z: `up{job="temporal-worker"}` = 1 for both pods, and the last tick was 24s old. `TemporalWorkerDown` and `TemporalWorkerHeartbeatStale` were briefly *pending*, because the rules loaded before the first scrape. They cleared at 16:26:52Z without firing, with the last tick then 59s old. |
| 8 | No drift after a repeat reconcile (EG6) | PASS | `temporal-workers` re-reconciled 16:26:31Z, after its 16:24:26Z sync, with all 7 non-hook resources Synced. `workers-safeguards` was re-evaluated at the new revision `c071ca8` and needed no sync: its last operation is still 13:23:53Z, with 9/9 resources Synced. |

## Not yet proven (T0 is not Verified)

These change the cluster, so each needs its own authorization:

- **EG4/EG10:** kill a worker mid-activity, and get exactly one recorded tick
  afterwards.
- **EG7/EG8:** the reconfigure signal and Continue-As-New, live. The first run
  continues as new at tick 200, around 16:45Z, so its history can be read
  after that.
- **EG9/EG12:** a live v1-to-v2 rollout and rollback. So far this is proven
  only by replay tests.
- **EG11:** scale the workers to 0 in a declared window and confirm the alert
  fires and then clears.

Known residuals:

- Tier 2 #350 finding 1 (the `ghcr-pull` Secret has no sync-wave) stays
  accepted.
- The worker plan's stale text is unedited, because the new plan-template
  check needs the plan restructured first.
