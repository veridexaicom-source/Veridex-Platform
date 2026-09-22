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
| **cluster-policies** (renders the O10 guard) | 9 | 0 | 1 | **310** | none set; automated syncs use Argo CD's built-in Limit 5 (see root cause) |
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
    started 2026-09-17T05:13:03Z, automated. The cause is explained below:
    Argo CD's built-in auto-sync retries (Limit 5, 5 s ×2) during a
    cross-Application ordering race.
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
- **Whether `cert-manager`'s 391 s had the same cause.** Not investigated.
  Its retry policy and first-install webhooks make a dependency wait
  plausible, but that is `ASSUMED`.

## Root cause of the 310 s `cluster-policies` sync (resolved 2026-09-22)

**Source.** Argo CD application-controller logs for `cluster-policies`,
2026-09-17T05:12–05:20Z, read from Loki with the break-glass kubeconfig
(`docs/security/incidents/2026-09-22-breakglass-read-loki.md`):

- **Query.** One `query_range` GET, returning 181 lines:
  - query `{kubernetes_namespace_name="argocd",kubernetes_container_name="argocd-application-controller"} |= "cluster-policies"`
  - start `2026-09-17T05:12:00Z`, end `2026-09-17T05:20:00Z` (UTC); limit
    5000; direction forward
  - Loki in namespace `monitoring`, fed by fluent-bit (`job="fluentbit"`)
  - log times as emitted by the controller: the JSON `time` field in UTC
- **Retained:** the unedited message timeline for those lines, with routine
  refresh, comparison and GetRepoObjs lines omitted, in
  `cluster-policies-310s-timeline-2026-09-17.txt`.
- **Raw output: NOT durably retained.** The raw response (sha256
  `1f64f17738968999ed38bd3a83b14ebec00c91a8d1ec5fcc7d0898efdefeca4c`) was
  held only in the agent's temporary session scratchpad. The hash
  identifies that response, but it cannot validate or reconstruct anything
  once the file is gone.
  - Loki itself holds the source lines until about 2026-10-01 (336 h
    retention). Re-running the query above before then reproduces them.
  - After that, the committed timeline is the only record.

`VERIFIED` from those logs:

1. **05:13:03Z.** An automated sync of `cluster-policies` to `d34e943` began.
   That revision also changed the `veridex` AppProject to permit
   `ValidatingAdmissionPolicy` and its binding (PR #57). But the AppProject is
   reconciled by a different Application, `root`, which had not applied it
   yet.
2. **Every attempt failed at once.** The error was: "resource
   admissionregistration.k8s.io:ValidatingAdmissionPolicy is not permitted in
   project". Each attempt took about 10 ms.
3. **The operation retried with exponential backoff.** Attempts ran at
   05:13:13, 05:13:33, 05:14:13 and 05:15:33Z, waiting 10, 20, 40 and 80 s.
   These are Argo CD's **built-in** auto-sync retries.
   `cluster-policies` sets no `spec.syncPolicy.retry`, and in v3.5.3 an
   automated sync then starts with `RetryStrategy{Limit: 5}`
   (`controller/appcontroller.go`, `autoSync`). Retry *k* waits
   `min(5 s × 2^k, 3 m)`: 10, 20, 40, 80 and 160 s, which is 310 s. The
   previous operation, to an older revision, had exhausted its own 5
   retries at 05:13:03Z ("Attempt #5").
4. **05:15:45–05:15:51Z.** `root` synced, and the AppProject permission took
   effect.
5. **05:18:13Z.** The next attempt, after a 160 s wait, succeeded. The final
   operation reported `sync/terminate complete` with a duration of about
   308 s, and every task applied in milliseconds.

**Cause.** A cross-Application ordering race (a child Application synced
before `root` had delivered the project permission it needed) plus Argo CD's
built-in auto-sync retry backoff. **It was not a slow or stuck apply.**

*Correction (2026-09-22, focused review X3):* an earlier version of this
file said the operation had no retries and that a retry policy "in force
then" had since been removed. Both were wrong. No policy was ever set; the
retries are Argo CD's built-in auto-sync default.

**What this means for the mechanism decision:**

- **Recorded durations mostly measure waiting.** A long `deployStartedAt` to
  `deployedAt` span can be almost entirely retry backoff on a dependency. The
  work itself can take milliseconds.
- **A sync timeout would not have lost anything here.** A 300 s timeout
  would have terminated this operation 10 s before its successful attempt.
  The retry would then have come from automated sync or self-heal, not from
  the terminated operation: a delay, not a permanent failure.
- **Retry backoff is a second delay source.** Every automated sync
  retries: up to 5 times with the built-in backoff when no
  `spec.syncPolicy.retry` is set, or per that policy when it is (for example
  15 s ×2, up to 3 m). B10-A now models it.
- **The guard's own deployment could meet this race.** It does not today:
  PR 1 does not change the AppProject, whose whitelist already permits the
  admission-policy kinds. Any later change that both widens the AppProject
  and adds resources depending on that widening can repeat it.
