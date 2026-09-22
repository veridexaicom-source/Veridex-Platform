```yaml
gate: 14
check: supporting evidence for B10 rule 5 (O10 mechanism selection); not an acceptance check
captured_utc: 2026-09-22T09:17Z (read-only session; see commands)
repo_commit: 7bf541a (local); live Applications Synced at 1d09d9f
plan_commit: f3a94c6
plan_sha256: 570f85ca54e0e67e929564e1aecf18fd4af9e52653495a4e6aeac6875a54d10f
target_identity: kube-system namespace UID d7d8a462-c503-49ed-a1e0-899f372f9465; API https://127.0.0.1:16443 (SSH tunnel to veridex-server-1:6443)
captured_by: agent
command: kubectl --context veridex-netcup -n argocd get applications -o json   (identity system:serviceaccount:veridex-access:veridex-operator, read-only)
exit_status: 0
proof_class: live
result: EVIDENCE (no PASS/FAIL; informs a decision)
limitations: see "What this does not show"
```

# Argo CD sync durations, 2026-09-22

## Purpose

This is input to choosing a mechanism for the approved 600-second O10
drift-recovery objective (combined self-heal wait plus sync timeout,
`docs/security/o10-network-policy-deferral.md` B10 rule 5). It does not
select one.

## Method

One read-only read of every Argo CD Application. Each recorded history
entry's duration is `deployedAt - deployStartedAt`. That span covers the
whole operation, including any retries under the Application's retry
policy, which is the span a `controller.sync.timeout.seconds` limit would
measure.

## Results

| Application | Syncs recorded | Min (s) | Median (s) | Max (s) | Retry policy (read only for the Applications with a sync over 60 s) |
|---|---|---|---|---|---|
| cert-manager | 3 | 1 | 3 | **391** | 5 retries, backoff 15 s ×2 up to 3 m |
| cluster-access | 2 | 1 | 71 | 71 | none |
| cluster-namespaces | 8 | 0 | 0 | 1 | none |
| **cluster-policies** (renders the O10 guard) | 9 | 0 | 1 | **310** | none |
| longhorn | 3 | 1 | 1 | 1 | not checked |
| minio | 5 | 1 | 1 | 93 | 5 retries, 15 s ×2 up to 3 m |
| monitoring | 10 | 1 | 2 | 2 | not checked |
| policy-test | 8 | 1 | 1 | 2 | not checked |
| root | 10 | 7 | 7 | 12 | not checked |
| site | 5 | 1 | 1 | 140 | 5 retries, 10 s ×2 up to 2 m |
| sops-age-validation | 1 | 0 | 0 | 0 | not checked |
| traefik | 6 | 0 | 1 | 3 | not checked |

- **All syncs:** 70 recorded operations. p90 is 8 s. Two exceeded 300 s;
  none exceeded 600 s.
- **The two over 300 s:**
  - `cert-manager`, 391 s: history id 0, revision `cd5a319` (PR #53, the
    first cert-manager install with its CRDs and webhooks), started
    2026-09-17T02:08:43Z, automated. The duration includes its retry
    backoff.
  - `cluster-policies`, 310 s: history id 2, revision `d34e943` (PR #57, the
    change that first let the AppProject create ValidatingAdmissionPolicies),
    started 2026-09-17T05:13:03Z, automated. It has no retry policy, so this
    was one operation. **Why it took 310 s is UNKNOWN.**
- **Current state:** every Application's current operation is `Succeeded`
  and every Application is Synced. `policy-test` reports health `Degraded`,
  which is separate from this question and not investigated here.

## What this shows

- **A global 300 s sync timeout** would have terminated 2 of these 70
  legitimate syncs. One of them is `cluster-policies`, the Application that
  will own the O10 guard, so that timeout could itself interrupt the
  guard's reconciliation.
- **Every recorded sync finished within 391 s.** A global timeout above
  that (for example 540 s) would not have terminated any recorded sync.
  But with Argo CD's default self-heal cap of 300 s, the combined worst
  case would be 840 s, above the 600 s objective.
- **An illustration, not a proposal:** a global sync timeout plus a lower
  self-heal cap could meet 600 s. For example, a 540 s sync timeout with a
  60 s self-heal cap is 600 s combined. Whether a 60 s cap is acceptable,
  and whether 540 s covers the workloads that are not yet deployed, is not
  shown by this evidence.

## What this does not show

- **Truncated history.** Argo CD keeps only the last 10 history entries per
  Application. `root` and `monitoring` are at that limit, so older and
  possibly longer syncs are not visible.
- **Metrics not read.** vmagent scrapes Argo CD's metrics
  (`kubernetes/infrastructure/monitoring/vmagent-deployment.yaml`, job
  `argocd`, repository evidence), which would give a longer record. The
  read-only identity is denied `services/proxy` in `monitoring`, so
  VictoriaMetrics was not queried, and no broader identity was used.
- **The pathological cases the owner named** (CNPG bootstrap and recovery,
  hooks, Temporal, long multi-wave Applications). None is deployed yet, so
  none appears here. They can only be measured in a later, separately
  authorized test.
- **Why the `cluster-policies` sync took 310 s.** Its operation detail is
  not retained in the current status.
