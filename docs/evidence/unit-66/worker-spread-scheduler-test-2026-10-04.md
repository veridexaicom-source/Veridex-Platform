# Unit 66: temporal-worker hard spread, scheduler test (2026-10-04)

**Result: PASS, 12/12 checks, on a real K3s v1.36.4 scheduler.** The two
worker replicas never share a node. They fall back to control-plane nodes
when the agents are unavailable, and the rule never drops availability
below 2 during a rollout.

- **Authorized by:** the repository owner, 2026-10-04 (option 1, "worker may
  run on control-plane nodes"; "authorize the commit and PR").
- **Why:** on 2026-10-04 both live replicas ran on `veridex-agent-1`. The
  rule was `ScheduleAnyway` (a preference), and agent-2 had room (47% CPU,
  39% memory requested). Read-only kubectl.
- **Change:** `kubernetes/applications/temporal-workers/deployment.yaml`
  `whenUnsatisfiable: DoNotSchedule` plus `matchLabelKeys: [pod-template-hash]`.
  No node affinity, by owner decision. The live API accepts the field
  (`kubectl explain`, v1.36.4+k3s1).
- **Harness:** `scripts/test-temporal-worker-spread.sh`. It builds a
  throwaway 5-node K3s in Docker shaped like production: 3 nodes with the
  control-plane `PreferNoSchedule` taint and 2 untainted agents. It runs the
  real manifest's placement fields with a pause container, then deletes the
  cluster. It touches no real cluster.
- **Runs:** three full runs on 2026-10-04 with the same results: a scratch
  copy, the first committed script, and the final script. In the final
  script the throwaway server generates its own join token, so no
  credential is consumed (CI's secret-register lint flagged the earlier
  fixed token). The node-failure step took 356s, 354s and 354s.

## Results

| # | Attack | Expected | Observed |
|---|---|---|---|
| 1 | 3 completed Job pods with the worker name label on one agent, then 6 rollouts | Never co-located | agent-1 + agent-2 every time; 0/6 co-located |
| 2 | Same 6 rollouts | No control-plane node while agents are free | 0/6 |
| 3 | Pod selector | API server merges `pod-template-hash` in | `matchExpressions pod-template-hash In [...]` present |
| 4 | Deployment spec | Stored as written (Argo sees no drift) | `matchLabelKeys` kept, no `matchExpressions` |
| 5 | Scale to 3 | 3 distinct nodes | agent-1, agent-2, server-1 |
| 6 | Cordon one agent, delete its pod | Replacement on a new distinct node | agent-2 + server-1 |
| 7 | Cordon both agents, rollout | Two distinct control-plane nodes | server-1 + server-2 (run 1: server-1 + server-3) |
| 8 | One schedulable node, rollout | Second new replica `Pending` | 1 Pending |
| 9 | Same | 2 available throughout (`maxUnavailable: 0`) | minimum 2 over 60s |
| 10 | Uncordon | 2 distinct nodes | agent-1 + server-1 |
| 11 | Stop a node holding a replica | Replacement on a third node | agent-2 + server-1 after 356s (run 1) and 354s (run 2) |
| 12 | Decoy Jobs complete | Setup check | PASS |

## Findings

1. **The old rule did not fail in the test cluster** (0/6 co-located). The
   test does not reproduce the live co-location, so its cause is UNKNOWN.
   The earlier idea that the Job pods skewed placement is not supported. The
   new rule is a hard constraint either way.
2. **No rebalancing.** After a node recovers, a replica stays where it was
   (row 10: still on server-1) until the next rollout. Nothing in the stack
   moves running pods.
3. **Node loss leaves one replica for about 5 minutes,** the default
   not-ready eviction wait (row 11). One replica keeps the heartbeat chain
   running.
4. **Only one schedulable node means one replica.** The second stays
   `Pending` by design. The runbook now says so.

## Not covered

- Real resource pressure, Cilium, the live admission policies, and the
  real image.
- The live rollout. It is checked after merge: `temporal-workers`
  Synced/Healthy, 2/2 on two different nodes.

## CI coverage and mutation tests (2026-10-04, later)

CI job `Temporal worker spread rule (isolated k3s)` runs the harness when
anything under `kubernetes/applications/temporal-workers/` or the harness
itself changes. The harness now tests the app as rendered by
`kubectl kustomize` (SOPS secrets and the ksops generator left out), and
all three images are pinned by digest.

To prove a green result is not vacuous, the harness was run against the
real rule and four weakened ones:

| Variant | Result |
|---|---|
| Real rule (twice) | 12/12 PASS |
| M1: old rule (`ScheduleAnyway`, no `matchLabelKeys`) | 7 FAIL |
| M2: `DoNotSchedule` without `matchLabelKeys` | 3 FAIL; in 4 of 6 rollouts a replica went to a control-plane node while agents were free |
| M3: no spread rule | 7 FAIL |
| M4: real rule in `deployment.yaml`, weakened by a kustomize patch in `kustomization.yaml` | 5 FAIL (co-located replicas); caught only because the rendered app is tested |

The classifier routes a change to the job only for those paths; it was
checked against past commits (#411's two commits: yes; an unrelated docs
commit and a kustomization-only commit, before widening: no).
