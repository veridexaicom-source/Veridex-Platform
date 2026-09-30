# P1: scheduled drift check for the O10 guard (G14-B11)

> **Retired 2026-09-28 (ordering decision O19).** O10 ended when Gate 33 closed, and O19
> removed the controls this document describes: the O10 admission guard, the scheduled
> drift check and its alerts, the expiry workflow and the `deferred-O10` annotations.
> Kept as the record of how O10 was enforced. The archived guard is
> `tests/fixtures/o10-guard-2026-09-28.yaml`.

**State: G14-B11 PASS** (2026-09-25,
`docs/evidence/gates/gate-14/b11-2026-09-25.md`). The check runs every 5
minutes in `monitoring`; a test drift page reached the owner's phone 6 s after
sending, and the missed-run alert was shown to fire. This is one Gate 14
check, not Gate 14 closure.

P1 is a Gate 14 closure prerequisite and the alert branch of decision O11:
within 600 seconds of unauthorized guard drift, either the guard is restored
and that restoration is verified, or a high-severity actionable incident alert
is **successfully delivered**.

## Why it was blocked (resolved 2026-09-25: the receiver exists)

`VERIFIED` 2026-09-22, read-only, from the live `monitoring/alertmanager-config`
ConfigMap: all five receivers (`default`, `page`, `ops-urgent`, `ops`,
`review`) deliver to one webhook, `http://alert-sink.monitoring.svc:9095/`,
which writes each alert as a JSON line to stdout, collected by Fluent Bit into
Loki. The configuration says so itself: the receivers are deliberately no-op,
because no external notification channel is approved or configured.

A firing alert is therefore visible in Alertmanager's API and searchable in
Loki, but **nothing reaches a human**. O11 requires delivery, so P1 cannot be
satisfied by scheduling a check against the current alert path.

Per the owner's instruction, no destination was created or assumed.

## Decided design, to build once a receiver exists (owner decision, 2026-09-22)

- **Where it runs: an in-cluster CronJob.** A self-hosted runner would make
  monitoring depend on the operator workstation, the SSH tunnel and the runner
  being up. A CronJob queries the API server locally and keeps working while
  the workstation is offline.
- **Identity:** a dedicated ServiceAccount, read-only and narrowly scoped to
  what B9 and B10 read (the admission policies and bindings, the guard's
  Application, `argocd-cm` and `argocd-cmd-params-cm`, NetworkPolicies and
  CiliumNetworkPolicies in the four namespaces). Evidence must include a
  **denied** write attempt by that identity.
- **What it runs:** G14-B9 and G14-B10 while O10 is active.
- **Failure path:** through the existing monitoring and Alertmanager path to
  the human receiver configured at that time. Not a new, parallel channel.
- **Dead-man detection:** an alert when no successful run reports within the
  interval.
- **Acceptance (G14-B11) needs all five recorded:** where it runs and why that
  is independent of what it checks; the read-only identity with its recorded
  denied write; the alert destination with a **received** test alert; the
  missed-run detection with a recorded test that it fires; and the interval.
  The test alert must reach the verified receiver within 600 seconds.

## What was built (2026-09-25)

**The check** (`tools/o10-drift-check/drift_check.py`, image built by
`.github/workflows/o10-drift-check.yml`) runs each time:

- **G14-B9, read-only form.** The six `veridex-o10-*` objects exist, keep
  `failurePolicy: Fail` and `validationActions: [Deny]`, bind the policy they
  are named after, still select the four namespaces, report no type-checking
  warnings, and carry no Argo CD annotation except `tracking-id`. Argo CD
  reports `cluster-policies` Synced, and each guard object Synced, from a
  reconcile under 600 s old. No NetworkPolicy or CiliumNetworkPolicy exists in
  the four namespaces.
- **G14-B10, live form.** Every live-configuration rule of
  `scripts/check-o10-argocd-config.py`. The repository-evidence inputs (P1
  and B10-B records) are not evaluated in the cluster.

Two deliberate limits. First, B9's server-side dry run is **not** run: it
needs create permission, and this identity is read-only. It stays a manual,
authorized step. Second, field-by-field equality with Git comes from Argo
CD's own diff. B10, in the same run, proves nothing suppresses that diff for
the guard kinds, and a stale reconcile fails the check.

**Result handling.** PASS resolves the alert and exits 0. Drift, or any read
that fails, posts `O10GuardDrift` (P0, class `security`) to Alertmanager and
exits 1. An unknown guard state pages; it never passes. The alert carries the
seven fields P1 requires: guard object, detected difference, cluster
identity, detection time, elapsed time (bounded by the last passing run),
Argo CD sync state, and this runbook.

**Checker fix in the same change.** The guard-annotation rule failed on
`argocd.argoproj.io/tracking-id`, which Argo CD writes on every object, so
a live B10 run could never pass (VERIFIED 2026-09-25 against all six live
objects). It now allows `tracking-id` only. Any other `argocd.argoproj.io/*`
annotation still fails, which is stricter than the acceptance spec, not
weaker.

**Tested.** 33 tests for the check (20 attack cases), plus the existing B10
suite, 160 in all, run inside the image in CI. A read-only dry run against
the live cluster on 2026-09-25 as the operator identity returned PASS.

## Deployment (owner authorized 2026-09-25, "deploy the drift check")

It touches RBAC, so CLAUDE.md section 12 applies. Contents:

- **Where:** CronJob `monitoring/o10-drift-check`, every 5 minutes,
  `concurrencyPolicy: Forbid`, no retries. Worst case from drift to page is
  about 5 minutes plus run time, inside the 600 s objective.
- **Identity:** ServiceAccount `monitoring/o10-drift-check`, get/list only,
  no Secrets:
  - ClusterRole: get the six guard objects by name, get namespace
    `kube-system`, and list NetworkPolicies and CiliumNetworkPolicies.
    Cluster-scoped because the RBAC guard refuses a RoleBinding in the four
    data-classified namespaces that names a ServiceAccount from another
    namespace (the same reason as `veridex-operator-vm-query`).
  - Role in `argocd`: get `argocd-cm`, `argocd-cmd-params-cm`, Application
    `cluster-policies`, AppProject `veridex`. `argocd` has no
    data-classification label, so a namespaced Role is allowed there.
  - Role in `monitoring`: get its own CronJob (elapsed-time field).
  - Evidence must record one denied write.
- **Image:** `ghcr.io/veridexaicom-source/o10-drift-check@sha256:2897...8935`
  (merge 808083e, 2026-09-26), a private package pulled with the `ghcr-pull`
  Secret on ServiceAccount `o10-drift-check`. It carries the committed guard
  file and compares every live guard object with it field by field (Tier 2
  review fix, PR #256). The previous image,
  `ghcr.io/caribrefresh-source/o10-drift-check@sha256:1338...51a5` (merge
  f4441c1), trusted Argo CD's Synced status for content drift.
- **Missed-run alerts:** kube-state-metrics gains `cronjobs` (STABLE metric
  `kube_cronjob_status_last_successful_time`, DOCUMENTED for v2.20.0, to be
  VERIFIED live). `O10DriftCheckMissed` (P0) fires when the last passing run
  is over 12 minutes old. `O10DriftCheckMetricsMissing` (P0) fires when no
  passing run is recorded for 15 minutes. `O10GuardDrift` inhibits both,
  so a drift pages once.
- **Registration:** `workload-namespace-map.yaml` entry and the monitoring
  kustomization list.

**Live evidence still owed for G14-B11** (after the change syncs):

1. First scheduled run PASS, from the Job log.
2. A denied write by `system:serviceaccount:monitoring:o10-drift-check`
   (`kubectl auth can-i --as` plus one real attempt, both refused).
3. A test `O10GuardDrift` received on the owner's phone within 600 s. The
   guard is never changed for this: the test is an alert posted with the
   check's own labels.
4. The missed-run alert shown to fire: suspend the CronJob through Git, or
   show the rule firing with a shortened threshold, and record which.
5. The interval (5 minutes) and the Job history as the record of it.

## When O10GuardDrift fires

1. Read `detected_difference`. A line starting `check could not complete`
   means the guard state is **unknown**, not that it drifted: fix the check's
   access or the API path first, then rerun.
2. Otherwise, assume unauthorized drift until proven otherwise. Do not
   "fix" it by hand. Git is the source of truth; Argo CD self-heal restores
   the guard within about 300 s if it can.
3. Confirm with G14-B9 (`docs/evidence/gates/gate-14/b9-2026-09-22.md`
   describes the checks) and find who changed what: Kubernetes audit log
   and events in Loki, and Argo CD's sync history for `cluster-policies`.
4. The alert clears on the next passing run. Record the incident under
   `docs/security/incidents/`.

## What unblocked it (done 2026-09-25)

An approved human notification channel with its credential, wired into
Alertmanager as a receiver, and proven by a test alert that a person
actually receives. That is its own change and needs its own authorization.

Until then G14-B10 stays `FAIL` (its alert branch cannot be satisfied), O10's
guard drift is detected only when someone runs B9 and B10 by hand, and Gate 14
cannot close.
