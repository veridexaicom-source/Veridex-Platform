# Unit 51: auth-service hard node spread, scheduler test (2026-10-04)

**Result: PASS, 12 of 12 checks, on a real K3s v1.36.4 scheduler** (the production K3s version, pinned in `group_vars/all.yml`). The auth-service replicas never share a node. They fall back to control-plane nodes only when the agents cannot take them, and the rule never drops availability below 2 during a rollout.

- **Why:** the status file's standing risk for item 4: both replicas ran on `veridex-agent-1` after the item 13 revert on 2026-10-04, because the rule was `ScheduleAnyway`, a preference. One node loss would have stopped the service. After the T15 pod deletions on 2026-10-04 they ran on `veridex-agent-1` and `veridex-agent-2`, by chance only.
- **Change:** `kubernetes/applications/auth-service/deployment.yaml`: `whenUnsatisfiable: DoNotSchedule` plus `matchLabelKeys: [pod-template-hash]`. No node affinity: the same owner decision as the Temporal workers (2026-10-04), so a replica may run on a control-plane node (`PreferNoSchedule`) if an agent is down. The design is the one proven for the Temporal workers in `docs/evidence/unit-66/worker-spread-scheduler-test-2026-10-04.md`.
- **Harness:** `scripts/test-temporal-worker-spread.sh`, now generic: `SPREAD_APP_DIR`, `SPREAD_NS` and `SPREAD_NAME` pick the app; the defaults keep the Temporal behaviour. It builds a throwaway 5-node K3s in Docker (3 control-plane nodes with the `PreferNoSchedule` taint, 2 agents), renders the app with `kubectl kustomize` (SOPS secrets left out), keeps the real Deployment's placement fields and rollout strategy with a pause container, and tries to break the rule. It touches no real cluster and left no container or network behind.
- **Command:** `SPREAD_APP_DIR=auth-service SPREAD_NS=veridex-auth SPREAD_NAME=auth-service bash scripts/test-temporal-worker-spread.sh`
- **Also:** a static contract test, `TestDeploymentNeverPlacesTwoReplicasOnOneNode`, fails if the rule is weakened back to a preference, is not per node, or loses `matchLabelKeys`.

## Results with the real rule

| # | Attack | Expected | Observed |
|---|---|---|---|
| 1 | 3 completed Job pods carrying the app's name label on one agent, then 6 rollouts | Never co-located | 0 of 6 co-located |
| 2 | Same 6 rollouts | No control-plane node while agents are free | 0 of 6 |
| 3 | Pod selector | `pod-template-hash` merged in by the API server | present |
| 4 | Deployment spec | Stored as written (Argo sees no drift) | kept, no `matchExpressions` |
| 5 | Scale to 3 | 3 distinct nodes | 3 distinct |
| 6 | Cordon one agent, delete its pod | Replacement on a new distinct node | PASS |
| 7 | Cordon both agents, rollout | Two distinct control-plane nodes | PASS |
| 8 | One schedulable node, rollout | Second new replica stays `Pending` | 1 Pending |
| 9 | Same | 2 available throughout (`maxUnavailable: 0`) | minimum 2 over 60 s |
| 10 | Uncordon | Recovers to 2 distinct nodes | PASS |
| 11 | Stop a node holding a replica | Replacement on a third node | PASS |
| 12 | Decoy Jobs complete | Setup check | PASS |

## Mutation: the same run with the weak rule

With `whenUnsatisfiable: ScheduleAnyway` put back in the manifest the same harness gave **7 pass, 5 fail**. It failed: 3 replicas on 3 distinct nodes; replacement on a new distinct node; second new replica stays Pending; recovers to 2 distinct nodes; replacement on a third node. So the green run is not vacuous.

## Findings

1. **The old rule did not co-locate in the test cluster either** (0 of 6, as for the Temporal workers). The test does not reproduce the live co-location, so its cause is `UNKNOWN`. The rule is a hard constraint either way. The checks that separate the two rules are the scale, cordon, one-node and node-failure ones above, not row 1.
2. **No rebalancing.** After a node recovers, a replica stays where it was until the next rollout; nothing here moves running pods.
3. **Node loss leaves one replica for about 5 minutes** (the default not-ready eviction wait).
4. **One schedulable node means one replica.** The second stays `Pending` by design.
5. **The HPA's maximum of 5 replicas needs all 5 nodes**, control-plane nodes included. With any node unavailable the 5th replica stays `Pending`; the HPA's 2 to 4 are unaffected.

## Not covered

- Real resource pressure, Cilium, the live admission policies, and the real image.
- The live rollout. It is checked after merge: Argo `auth-service` Synced and Healthy, 2 of 2 ready on two different nodes, `migrate` applied nothing.
- The harness is not wired into CI for auth-service. The static contract test runs in the Auth Service workflow; the scheduler test is run by hand with the command above.
