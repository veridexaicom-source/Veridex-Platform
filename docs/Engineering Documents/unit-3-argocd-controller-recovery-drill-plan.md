# Unit 3 Argo CD Controller Recovery Drill — Plan

## Document Control

| Field | Value |
| --- | --- |
| Status | `APPROVED` 2026-10-08 for plan and harness (D1). Live drill (D2) authorized by the repository owner on 2026-10-09 in session ("I authorize live drill under .claude/CLAUDE.md §12"); scope, blast radius and expiry are in 8.1. The PVC prune question in 8.1 is answered from Git and rated low risk, `ASSUMED` (the manifest facts are `VERIFIED`, the Argo CD, CNPG and Kubernetes behaviour is `DOCUMENTED`); two live reads remain, both covered by EG1 preflight |
| Plan ID | `AR-1` |
| Plan revision | `2` (2026-10-09: EG3 +2 amendment, drill executed, maturity row and results recorded; revision 1 is in Git history) |
| Standard version | `VERIDEX-PLAN-STANDARD` 2.0.1 |
| Owner | Platform Engineering |
| Approver | Repository owner, 2026-10-08 ("I approve", in session) |
| Created | 2026-10-08 |
| Last revised | 2026-10-10 |
| Target | netcup production cluster, kube-system UID `d7d8a462-c503-49ed-a1e0-899f372f9465`, namespace `argocd`, StatefulSet `argocd-application-controller` |
| Governing decisions | Build plan unit 3 (archived `sequential-service-build-plan.md` section 4: "verify ... controller recovery"); `docs/evidence/sequential-build/units-3-12-closure-2026-10-08.md` (unit 3 not closed); `.claude/CLAUDE.md` sections 4, 9, 10, 12 |
| Parent plan/register | `sequential-service-build-plan-v2.md`, unit 3, deliverable D2, Exit Gate EG2 |
| Supersedes | None |

This plan designs a drill. It authorizes nothing by itself; the 2026-10-09 authorization is recorded in the Status row and in 8.1. Running it needs the owner's
explicit authorization under `.claude/CLAUDE.md` section 12, recorded with
scope, blast radius and expiry.

# Phase AR-1

## 1. Objective

Prove, with retained live evidence, that when the Argo CD application controller
stops, by crash or by a bounded outage, it comes back on its own, resumes
reconciling all 28 applications, repairs drift that happened while it was down,
and changes nothing else. Record what an operator can and cannot see during the
outage.

## 2. Preconditions and Dependencies

- Unit 1 baseline and the 2026-10-08 closure summary: 28 applications Synced and Healthy. Required: `Running` (VERIFIED live 2026-10-08).
- Break-glass write identity (`~/.kube/veridex-netcup-breakglass.yaml`), used only for the three allowed actions in 8.1. Never read or printed. Required: owner authorization at run time.
- Read-only identity `veridex-access:veridex-operator` for all observation (VERIFIED: it can list pods and Applications).
- `main` is frozen for the window: no merge to `origin/main` between preflight and the end of the last experiment.
- The unit 3 stability findings (`argocd-notifications-controller` 54 restarts, `argocd-server` 8) are known and not part of this plan.

## 3. Scope

### 3.1 In Scope

- E1, crash recovery: delete the controller pod once and observe recovery.
- E2, bounded outage: scale the controller to 0 for at most 300 seconds, create one drift on a disposable Argo-managed resource in `veridex-policy-test`, scale back to 1, observe catch-up.
- A harness that observes with the read-only identity and performs only the allowed actions (D1), and a dedicated drift-target ConfigMap declared in Git (D3).
- Evidence under `docs/evidence/unit-3/`.

### 3.2 Out of Scope

- Repo-server, Redis, Dex, API server and notifications controller failure. Owner: a later Argo CD plan.
- Retry policy on the 12 applications without one, sync windows, repository credential, tag-pinned images. These are other unit 3 findings and need owner decisions.
- Adding a controller-down alert, a liveness probe, resource limits or a PodDisruptionBudget. The drill records the gap (EG5); changing them is a separate change.
- Hung-controller behaviour. There is no liveness probe (VERIFIED), so a pod delete does not test it.

### 3.3 Prohibited Shortcuts

- Running E2 with unrecorded `main` movement, or with any application not Synced.
- Counting a Ready pod as recovery without checking application reconciliation (`Argo Synced alone is never sufficient`).
- Using `kubectl edit` or `patch` on the StatefulSet, or leaving replicas at 0.
- Reading Secrets, or printing the break-glass file.
- Re-running a failed experiment to get a pass without recording the first result.

## 4. Processes Activated

| Process | Owner | Trigger | Inputs | Outputs | Failure destination | Change |
| --- | --- | --- | --- | --- | --- | --- |
| Controller recovery drill | Platform Engineering | Owner authorization | Preflight snapshot | Evidence record | Abort and restore (14) | `NEW` |

## 5. Invariants

1. No workload outside the drill target changes: no Deployment, StatefulSet or DaemonSet generation changes, and no pod other than the controller is deleted. Amendment 2026-10-09: in E2 only, the controller StatefulSet's own generation must rise by exactly 2 (its two scale calls); that object is the drill target, and any other object or amount is a change. See `docs/evidence/unit-3/e2-first-run-fail-2026-10-09.md`.
2. The cluster ends with the controller at 1 replica and its StatefulSet spec unchanged.
3. The harness stops creating outage work at a deadline of 165 seconds after scale-to-0 (the 300-second cap minus a 135-second margin for four kubectl calls of up to 30 seconds each: the drift delete, the absent check, scale to 1 and the confirming read). It rejects `--dwell` above 165. Every kubectl child runs in its own process group, so a Ctrl-C at the terminal reaches this script only and cannot kill the restore command. On Windows only Ctrl-C is shielded: Ctrl-Break also reaches kubectl (VERIFIED by the round 4 reviewer), each press costs one of the 3 restore attempts, and the failure is loud; do not press it during a restore. On Windows, Ctrl-C also waits for the kubectl call that is running (up to 30 seconds inside the outage, 120 seconds elsewhere); the script also holds SIGINT, SIGTERM, SIGHUP and SIGBREAK while it restores replicas to 1 (3 attempts, each confirmed by a read). During that hold, which can last about 210 seconds in the worst case, only SIGKILL stops the script. With slow API calls the outage can still pass 300 seconds: the evidence then records outage_s and EG4 FAILS. That case is detected, not prevented. SIGKILL, power loss and, on Windows, closing the terminal window cannot be handled; the restore command in 14.2 covers them. A few microseconds remain between an error and the start of the hold, in which an interrupt is not held (accepted).
4. The write identity can perform only the allowed actions, and only after the kube-system UID read through the break-glass file itself equals the expected UID; every other verb is refused before it is sent.
5. No secret is read, stored or printed.
6. Every result is recorded, including failed first attempts.

## 6. Deliverables

| ID | Outcome | Type | Owner | Repository path | Depends on | Risk tier | Model class | Gate-test owner | Tests | Maturity transition | Exit Gate | Evidence | Rollback | Closure condition |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| D1 | Drill harness: read-only observer, allowlisted actions, abort-and-restore | Script and tests | Platform Engineering | `scripts/drill-argocd-controller.py`, `tests/test_drill_argocd_controller.py` | None | A | M | Independent reviewer | Unit and mutation tests against a fake cluster | Coded | EG7 | unit | Revert the commit | EG7 PASS |
| D2 | Live drill E1 and E2 with retained evidence | Evidence | Platform Engineering | `docs/evidence/unit-3/drill-<UTC stamp>/` | D1, D3 | A | L | Independent reviewer | Live E1 and E2 | Verified | EG1 to EG6 | live_runtime | Section 14 | EG1 to EG6 PASS and review recorded |
| D3 | Dedicated drift target: one ConfigMap in `veridex-policy-test`, declared in Git, mounted by nothing | GitOps manifest | Platform Engineering | `kubernetes/cluster/policy-test/` (`argocd-drill-drift-target.yaml`) | None | A | S | Independent reviewer | Rendered-manifest lint; live: tracked by `policy-test` | Declared | EG1 | static | Revert the commit | EG1 PASS |

## 7. Capability Maturity

Every material capability must be evaluated against all six cumulative states:

- **Specified:** present in the architecture.
- **Coded:** substantive source exists.
- **Declared:** GitOps manifests exist and are reachable from a parent application.
- **Reconciled:** an Argo CD `Application` exists in the target cluster.
- **Running:** desired workloads are available and Services have ready EndpointSlices.
- **Verified:** the unit-specific functional and failure tests pass with retained evidence.

### 7.1 Specified

Controller recovery is a named requirement of unit 3. This plan adds the
acceptance criteria in section 13.

### 7.2 Coded

The controller is installed by `ansible/roles/argocd-bootstrap` (VERIFIED, file exists). Harness D1 is written and unit-tested against a fake cluster (180 tests). It was run live on 2026-10-09 (see 7.6).

### 7.3 Declared

`N/A` for the controller: Ansible installs it and no GitOps path owns it. Alternative mechanism: the Ansible role. D1 and D2 add no manifests.

### 7.4 Reconciled

`N/A` for the controller: no Argo `Application` manages Argo CD itself (gate 10 closure, duplicate-owner check; VERIFIED live, 28 applications and none for `argocd`). Alternative: gate 10 and live Ready checks.

### 7.5 Running

VERIFIED live 2026-10-08: StatefulSet `argocd-application-controller` 1/1, all `argocd` Deployments at desired count.

### 7.6 Verified

Met for controller recovery only (2026-10-09, `docs/evidence/unit-3/drill-summary-2026-10-09.md`): E1 crash recovery and E2 bounded outage with drift repair passed; Tier 2 review recorded in `docs/evidence/unit-3/tier2-drill-2026-10-09.md` (REQUEST CHANGES, fixed) and `tier2-pr585-2026-10-10.md` (REQUEST CHANGES, fixed). Not proven: hung controller, outages over 165 s, node loss. This does not make unit 3 Verified: its other items stay open.

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required state | Effective maturity | Evidence |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- | --- | --- |
| Argo CD controller recovery | Yes | Yes | N/A | N/A | Yes | Yes | `Verified` | `Verified` | `docs/evidence/unit-3/drill-summary-2026-10-09.md` |
| Drill harness | Yes | Yes | N/A | N/A | N/A | No | `Verified` | `Coded` | `tests/test_drill_argocd_controller.py`; `docs/evidence/unit-3/tier2-pr575-2026-10-08.md` |

## 8. Technical Detail

### 8.1 Architecture and Ownership

Facts (VERIFIED by live read, 2026-10-08):

- Controller: StatefulSet, 1 replica, `argocd:v3.5.3` (tag, not digest), no PVC, no resource requests or limits, readiness probe only, no liveness probe, termination grace 30 s, no PodDisruptionBudget in `argocd`.
- 28 applications, all automated with self-heal; 27 also prune (`root` among them). The default AppProject is disabled.
- No alert watches the controller being down. The only Argo alerts are `ArgoAppDegraded` and `ArgoAppReconciliationStale`, which fires on `OutOfSync` for 30 minutes (`vmalert-deployment.yaml`). A stopped controller leaves applications `Synced` and stops updating `argocd_app_info`. DOCUMENTED expectation: no alert fires; EG5 tests it.

Allowed actions for the write identity, nothing else, and only after `verify_breakglass` read the kube-system UID through the break-glass file and it matched:

1. `delete pod argocd-application-controller-0 -n argocd`
2. `scale statefulset argocd-application-controller -n argocd --replicas=0|1`
3. `delete <kind>/<name> -n veridex-policy-test` for the single drift target recorded at preflight.

Drift target: a ConfigMap in `veridex-policy-test`, Argo-tracked (the annotation tracking id must name this object and the `--drift-app`), that nothing mounts. `configmap/policy-admission-verifier` is **not** usable: the admission CronJob mounts it (VERIFIED, `kubernetes/cluster/policy-test/admission-verification.yaml:154`), so deleting it would fail the admission Jobs during the outage, and those Job pods are outside EG3. A dedicated ConfigMap is therefore built first (D3). The harness accepts only `configmap` as a drift kind.

Break-glass pinning: `verify_breakglass` reads the file's current-context once, reads the kube-system UID through that context, and every mutation then names `--kubeconfig <file> --context <that context>`. The check is repeated right before E1 and before E2, so a file edited in between experiments is caught. It pins the context name only: an edit of that context's cluster or server entry during one experiment is not detected, and the script never reads the file. Reads always use the read-only context.

Rejected alternatives: GitOps-delivered Job with delete rights (grants standing pod-delete rights in `argocd` to prove a one-off); editing the StatefulSet (drift on an Ansible-owned object); killing a node (far larger blast radius, already covered by gate 5).

Why a restart should be safe, `ASSUMED` until D2: on start the controller rebuilds its cache and compares Git to live. With Git equal to live it should change nothing. A failed manifest render is a comparison error, not an empty desired state, so it should not prune. EG3 tests this.

Worst case if that assumption is wrong: 27 applications prune, among them `main-cnpg`, `auth-cnpg` and `minio`, which own stateful objects. Whether a prune could remove a PVC was `UNKNOWN` on 2026-10-08; see the 2026-10-09 PVC prune answer below. the control is the EG1 requirement that nothing is OutOfSync.

PVC prune answer (2026-10-09, rating `ASSUMED`, risk low; the manifest facts below are `VERIFIED` against `origin/main`, the controller behaviour is `DOCUMENTED`; live reads still open). Controls found:
1. The three CNPG `Cluster` objects (`kubernetes/platform/databases/{auth,cluster,temporal}/10-cluster.yaml`) carry `Prune=false,Delete=false`. Deleting a Cluster would delete its PVCs through owner references, so this is the main control. None sets `inheritedMetadata`, so the PVCs get no Argo tracking from us.
2. MinIO and NATS PVCs come from StatefulSet `volumeClaimTemplates` with no Argo labels or annotations. Neither StatefulSet sets `persistentVolumeClaimRetentionPolicy`, so a pruned StatefulSet leaves its PVCs by the Kubernetes default (Retain, `DOCUMENTED`).
3. The only PVCs declared in Git are `loki-pvc.yaml` and `vmsingle-pvc.yaml`, both `Prune=false,Delete=false`.
4. Gap: `object-storage/01-persistentvolumes.yaml` declares four cluster-scoped MinIO PVs that Argo CD tracks without `Prune=false`. They use the Retain reclaim policy and the pv-protection finalizer, so the data should survive a prune, but the PV objects are prunable.
Still `UNKNOWN`: the live `application.resourceTrackingMethod` in `argocd-cm` and whether any live PVC or PV carries a tracking marker. EG1 records every PVC and requires nothing OutOfSync.

Section 12 authorization (owner, 2026-10-09, in session). Current state: sections 2 and 8.1. Scope: E1 and E2 only, using the three allowed actions above. Blast radius: the Argo CD application controller (intended outage cap 300 s, not enforced if the harness is killed; see section 15) and the drift ConfigMap `argocd-drill-drift-target` (D3); worst case if the restart assumption is wrong: 27 applications prune (8.1). Failure modes: section 9. Validation: section 13. Rollback: section 14. Expiry: 24 hours after the merge of D3; the absolute UTC time is written to the evidence directory at merge, and a new authorization is needed after it. Preconditions: D3 merged and tracked by `policy-test`, `main` frozen for the window, the owner at the keyboard for break-glass steps.

### 8.2 State and Data Model

Preflight snapshot (hashes and counts only, no secrets): Application name, sync and health status, revision, `operationState` finish time, automation flag and OutOfSync resource count; per-Application resource count; sorted `name/generation` of every Deployment, StatefulSet and DaemonSet; pod UIDs outside Job-owned pods and the controller pod; every PVC with its UID and whether it is being deleted; the controller StatefulSet spec hash and pod UID; the oldest and newest `status.reconciledAt` age (clock check); `origin/main` SHA. The `argocd_app_info` series count and alert state are captured by the operator in the EG5 visibility step, not by the harness.

### 8.3 API and Event Contracts

Not applicable: the drill adds no API or event. The harness writes `preflight.json`, `e1.json` or `e2.json`, `end-state.json` and `verdict.json`, with `SHA256SUMS.json`. A partial or interrupted run is still written (result `ERROR`), except when the terminal hangs up and the restore also fails, because the loud message then cannot be written to stderr and the error stops the evidence write. That double failure is a known limit. `visibility.json` (EG5) is captured by the operator with command, time and result, because the metrics route is `ASSUMED` and the harness does not call it.

### 8.4 Transactions, Idempotency, and Ordering

Order: preflight, E1, wait for steady state, E2. E2 starts only if E1 passed: `e2` requires `--e1-evidence`: a whole PASS `e1` run (e1, end state and verdict all PASS) on the same cluster, drift target and application, from the last 24 hours and not from the future, checked against its hashes. The hashes sit beside the files, so this catches mistakes and edits, not someone who recomputes them. A controller that does not stop after scale to 0, or a drift deletion that leaves the target present, makes E2 fail before it can count as an outage. The restore step (scale to 1, confirmed by a read, up to 3 attempts) is idempotent and runs in a `finally`. If it fails the harness prints the restore command to stderr. A rerun creates a new timestamped directory and never overwrites one.

### 8.5 Runtime and Capacity Model

Controller has no resource limits (VERIFIED), so recovery time on a restart under load is unbounded in theory; E1 measures it once. Thresholds in section 13 are provisional (`ASSUMED`, no baseline exists); the owner can change them before authorizing.

Reconcile cadence (observed read-only by the Tier 2 reviewer on 2026-10-08, `VERIFIED` for that day): `argocd-cm` sets no `timeout.reconciliation`, and across the 28 applications the oldest `status.reconciledAt` ranged from 173 to 259 seconds in eight steady-state samples. Whether a restarted controller forces an immediate refresh in v3.5.3 is `UNKNOWN`. If it does not, the 300-second reconcile threshold mostly measures the refresh cadence and leaves about 40 seconds of headroom, so a false FAIL is possible. The owner may raise the threshold before authorizing; preflight records the oldest and newest reconcile age and fails if this machine's clock is behind the server by more than 30 seconds or the oldest age exceeds 600 seconds. The experiments do not depend on clock agreement: E1 measures reconciliation against the API server's own Ready time for the new pod, and E2 measures the repairing operation against the new pod's server-side creation time. The local clock is used only for durations and budgets.

### 8.6 Immutable, Idempotent, and Repeatable Delivery

D1 pins nothing external (standard library and `kubectl` only). It checks the kube-system UID first and exits 2 on mismatch, as `scripts/capture-units-8-9-hubble.py` does. Clean-build reproduction: `python scripts/drill-argocd-controller.py --self-test` needs no cluster. The drill itself is repeatable and leaves no residue (EG6).

### 8.7 Agent-Team Loop Charter

Not applicable: single-agent builder with a separate reviewer. Risk tier A (live control plane, destructive recovery). Minimum review tier for EG2 to EG6 is 2 (different model or independent reviewer). The human owner performs or directly watches the break-glass steps.

## 9. Failure Model

| Failure | Durable state | Caller result | Retry/recovery owner | Reconciliation | Alert threshold |
| --- | --- | --- | --- | --- | --- |
| Pod does not return after E1 (image pull from `quay.io`, scheduling) | Controller absent; apps keep running | Abort drill | Operator | `scale ... --replicas=1`, then check node and image | None exists; operator watch |
| Scale-to-1 does not take effect | Replicas 0 | Abort | Operator | Same command; Ansible `argocd-bootstrap` reconverges the spec | None exists |
| Operator session ends at replicas 0 | Replicas 0 | None | Harness for Ctrl-C, SIGTERM and SIGHUP (a second interrupt during the restore is held); operator for SIGKILL, power loss and, on Windows, closing the terminal window | Restore command in 14.2 | None exists. The deadline limits new outage work; the outage can still pass 300 s with slow API calls, which EG4 records as a FAIL |
| Break-glass file points at another cluster | Another cluster could change | Refused before any change | Harness | UID read through the break-glass file must match | Not applicable |
| Restore fails | Replicas 0 | FAIL, loud stderr message with the restore command | Operator | Run the command; check node and image | None exists |
| Restart changes a workload (unexpected prune or sync) | Workload changed | EG3 FAIL | Owner | Revert through Git; stop all drills | Argo health and workload alerts |
| `main` moves during window | Controller deploys the new revision, which is normal | EG3 INVALID | Planner | Rerun in a new window | Not applicable |
| Drift not repaired after return | Resource missing | EG4 FAIL | Owner | Manual sync by an authorized identity; open a finding | `ArgoAppReconciliationStale` after 30 m |
| Restart prunes a stateful object | Possible data loss (`UNKNOWN` whether PVCs are prunable) | EG3 FAIL | Owner | Restore from each component's native backup (CNPG, MinIO) | Component alerts |
| Harness bug sends a forbidden verb | Unknown | Block | Reviewer | EG7 mutation tests | Not applicable |

## 10. Observability and SLOs

| SLI | SLO/threshold | Measurement | Alert | Dashboard |
| --- | --- | --- | --- | --- |
| Controller Ready after pod delete | at most 120 s (`ASSUMED`) | Pod Ready time minus delete time | None | Platform dashboard, controller panels |
| All 28 apps reconciled after return | at most 300 s (`ASSUMED`) | `status.reconciledAt` newer than return time | None | "Applications Synced" panel |
| Outage length (E2) | at most 300 s | Harness clock | None | Not applicable |
| Alert during outage | Recorded, not a target | VictoriaMetrics series and vmalert state | Not applicable | Not applicable |

## 11. Security and Privacy

- Authentication and authorization: read-only identity observes; break-glass identity is used for 3 allowlisted verbs. Negative test: the harness refuses every other verb, any Secret read (checked on every argument, in any position; a ConfigMap is read only when it is the drift target), impersonation, `--raw` and any flag that redirects the call to another server or user (EG7).
- Tenant isolation: not applicable; the drift target is a synthetic resource in a synthetic namespace.
- Network/workload identity: unchanged.
- Secrets/encryption: the break-glass file path is passed by the operator and never read, printed or committed. Evidence stores counts and hashes.
- Data/PII: none.
- Abuse controls: hard 300 s outage cap; single drift target.
- Audit/custody: break-glass use is recorded with reason, scope, blast radius and expiry (`.claude/CLAUDE.md` section 4); the API audit log (gate 4 closure, audit event proof) holds the mutations.

## 12. Migration and Compatibility

- Current-to-target transition: none; no desired state changes.
- Database evolution, mixed-version, API compatibility, backfill: not applicable.
- Cutover and point of no return: none. Every action reverses with `scale --replicas=1` or recreation by Argo.

## 13. Exit Gates

| ID | Assertion | D/invariant | Maturity transition | Method/command | Proof class | Pass threshold | Evidence | Validity/revalidation triggers | Result |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| EG1 | Preflight is clean | D2, D3, INV-1, INV-6 | Running | Harness `preflight` | live_runtime | 28/28 Synced and Healthy at one revision equal to `origin/main`; no Application has an OutOfSync resource, so a restart has nothing to prune; controller 1/1 and its node recorded; no PVC being deleted; local clock not more than 30 s behind the server and the oldest reconcile age at most 600 s; drift target present and tracked by the named Application (full tracking-id match); no sync operation running; target UID matches; drift target is tracked and disposable | `docs/evidence/unit-3/drill-<UTC stamp>/preflight.json` | New revision, target or window | `PASS` (preflight in each folder: 170204Z at `8b06932` for E1; the preflight.json in 182942Z and 184421Z at `7b55f21` for the E2 runs) |
| EG2 | E1: controller returns and resumes reconciling | D2, INV-1 | Verified | Delete pod; poll with read-only identity | live_runtime | Ready within 120 s; all 28 apps reconciled within 300 s; 28/28 Synced and Healthy after | `e1.json` | Controller image, config or node change | `PASS` (drill-20261009T171106Z) |
| EG3 | Neither experiment changes anything else | D2, INV-1 | Verified | Compare snapshots before and after | live_runtime | Zero generation changes (amendment 2026-10-09: in E2 only, the controller StatefulSet generation must rise by exactly 2, from the two scale calls; any other object or amount fails); zero other pod deletions; PVC set and deletion state unchanged; per-Application resource counts unchanged; `origin/main` SHA unchanged; otherwise INVALID, not PASS | `e1.json`, `e2.json` | Same as EG2 | `PASS` (E1 and both passing E2 runs; amended +2 allowance) |
| EG4 | E2: drift made during the outage is repaired without manual sync | D2, INV-2, INV-3 | Verified | Scale to 0; delete target; scale to 1; poll | live_runtime | Outage at most 300 s; target recreated within 300 s of return; the Application's `operationState.operation.initiatedBy.automated` is true and `operationState.finishedAt` is after the controller returned | `e2.json` | Self-heal setting change on the owning app | `PASS` (drill-20261009T182942Z and 184421Z; first run 171832Z FAIL retained) |
| EG5 | Outage visibility is recorded | D2, INV-6 | Verified | Operator runs a read-only query of VictoriaMetrics (read-only route; `ASSUMED` usable by the read-only identity, to be proven at preflight) for `argocd_app_info` and vmalert state across the E2 window | live_runtime | Record exists; any alert gap is written to residual risks. A missing alert is a finding, not a failure | `visibility.json` (operator-captured) | Alert rule change | `PASS` (record exists; finding: no alert for a stopped controller, see 15) |
| EG6 | Clean end state | D2, INV-2, INV-5 | Verified | Compare end state with preflight | live_runtime | Replicas 1; controller Ready; StatefulSet spec hash equal to preflight; 28/28 Synced and Healthy; drift target present; no Secret read; break-glass use logged | `end-state.json` | None | `PASS` (every run) |
| EG7 | The harness fails closed | D1, INV-4 | Coded | Fake `kubectl` tests plus mutation tests | unit | Refuses a wrong read UID, a break-glass file for another cluster, forbidden verbs, Secret reads in any position, redirecting flags, impersonation and `--raw`; e2 without valid e1 evidence; restores replicas on exception, interrupt and signal, holds a second interrupt during the restore (in-process signal) and runs every kubectl child in its own process group (a real group SIGINT on POSIX), retries and confirms, and prints the restore command when replicas do not end at 1; a read error is never taken as 'controller down' or 'drift absent'; E2 waits for the operation record; the outage deadline holds; partial runs are recorded; restore is idempotent | `tests/test_drill_argocd_controller.py` output | Harness change | `PASS` (180 passed, 2 skipped) |

## 14. Rollback

### 14.1 Triggers and Authority

Abort on any of: pod not Ready 120 s past threshold, outage reaching 300 s, any application not Synced after return at 300 s, an unexpected workload change, an unrelated incident. The operator may abort at any time; the owner authorizes restarting.

### 14.2 Application and GitOps Reversal

There is no Git change. Restore command (break-glass; the default kubectl context is read-only and will be refused): `kubectl --kubeconfig <break-glass file> --context <its context> -n argocd scale statefulset argocd-application-controller --replicas=1`. If the StatefulSet spec was altered, rerun the `argocd-bootstrap` Ansible role (idempotent).

### 14.3 Database and Data Handling

Not applicable: the controller keeps no durable state (no PVC; state is in Redis and the API server).

### 14.4 Event, Workflow, and Object Handling

The drift target is recreated by Argo CD. If it is not, recreate it with a manual sync of its owning application by an authorized identity.

### 14.5 Rollback Verification

EG6: replicas 1, spec hash equal to preflight, 28/28 Synced and Healthy, drift target present.

## 15. Residual Risks and Deferred Work

| Risk/work | Severity | Temporary control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |
| No alert for a stopped controller (`VERIFIED` by EG5: none fired during a 68 s outage; `count(argocd_app_info)` shows a gap) | High | None; an `absent(argocd_app_info)` rule would see it | Platform Engineering | Owner to set | Separate alerting change |
| No liveness probe, limits or PDB on the controller (VERIFIED) | Medium | None | Platform Engineering | Owner to set | Separate Argo CD hardening |
| Hung controller untested | Medium | None | Platform Engineering | Owner to set | Later drill |
| On an E2 run where scale to 0 failed, EG3 cannot see outside edits to the controller StatefulSet that net +2 (that run already fails; the end-state spec hash is the backstop) | Low | End-state `spec_unchanged` | Platform Engineering | Not applicable | Later |
| Thresholds 120 s and 300 s were provisional; measured: Ready 13 to 15 s, reconcile 171 s, repair under 33 s | Low | Owner may tighten after more runs | Owner | Not applicable | Later |
| No alarm enforces the outage cap; a SIGKILL, power loss or closed Windows terminal leaves the controller at 0 | Medium | Second terminal and the restore command in 14.2 | Operator | Each run | This plan |
| The fake cluster differed from real Argo CD in one respect: the real API server bumps the StatefulSet generation on each scale (found by the first E2, fixed in PR #584) | Low | Harness now run live three times | Platform Engineering | Not applicable | Later |
| EG3 sees workloads, pods, PVCs and per-Application resource counts, not every object kind | Low | Resource counts catch a prune inside an Application | Platform Engineering | Not applicable | Later |
| One E1 and two passing E2 runs on 2026-10-09 are few samples | Low | Rerun after any controller change | Platform Engineering | Not applicable | Later |
| Argo CD images are tag-pinned (`v3.5.3`), so Verified is not tied to a digest | Low | Evidence records the tag and cluster UID | Platform Engineering | Not applicable | Argo CD hardening |
| The measured repair time (1.0 s) is a polling artefact, and `end-state.json` carries no timestamp | Low | Pod and operation timestamps in the summary | Platform Engineering | Not applicable | Later |

## 16. Evidence Manifest

| Evidence | D/EG | Plan revision | Proof class | Tested commit | Image digest | Target identity | UTC window | Captured by | Commands | SHA-256/immutable ID | Retention | Result | Limitations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `docs/evidence/unit-3/drill-<UTC stamp>/` (five folders, see the drill summary) | D2, EG1 to EG6 | 1 | `live_runtime` | Harness `8b06932` (preflight, E1) and `7b55f21` (E2); `DOCUMENTED`: inferred from the recorded `main_sha`, no harness version is recorded in the evidence | Not applicable (tag `v3.5.3`) | kube-system UID `d7d8a462-c503-49ed-a1e0-899f372f9465` | 2026-10-09 17:02Z to 18:48Z | Operator and harness | `drill-argocd-controller.py` | `SHA256SUMS.json` in each folder; `VISIBILITY-SHA256.txt` for visibility.json | Repository history | `PASS` | Controller restart and 68 to 71 s outages only; main moved between E1 and E2 (owner accepted) |

### Closure Readiness and Verdict Reference

- Mandatory Exit Gates: EG1 to EG7 `PASS`
- Required capability maturity: met for controller recovery only. The Drill harness row requires Verified and is still `Coded`. Unit 3 as a whole is not Verified
- Rollback viability: designed, not rehearsed
- Residual-risk authorization: pending
- Evidence Manifest: complete for D2; pending merge of PR #585
- Readiness: `OPEN`
- Closure record: Not yet created
- Closure verdict/UTC/approver: Not yet created
