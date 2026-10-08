# Unit 3 Argo CD Controller Recovery Drill — Plan

## Document Control

| Field | Value |
| --- | --- |
| Status | `APPROVED` 2026-10-08 for plan and harness (D1) only. The live drill (D2) is not authorized; it needs a separate explicit authorization under `.claude/CLAUDE.md` section 12. The PVC prune question in 8.1 remains `UNKNOWN` and must be answered before that authorization |
| Plan ID | `AR-1` |
| Plan revision | `1` |
| Standard version | `VERIDEX-PLAN-STANDARD` 2.0.1 |
| Owner | Platform Engineering |
| Approver | Repository owner, 2026-10-08 ("I approve", in session) |
| Created | 2026-10-08 |
| Last revised | 2026-10-08 |
| Target | netcup production cluster, kube-system UID `d7d8a462-c503-49ed-a1e0-899f372f9465`, namespace `argocd`, StatefulSet `argocd-application-controller` |
| Governing decisions | Build plan unit 3 (archived `sequential-service-build-plan.md` section 4: "verify ... controller recovery"); `docs/evidence/sequential-build/units-3-12-closure-2026-10-08.md` (unit 3 not closed); `.claude/CLAUDE.md` sections 4, 9, 10, 12 |
| Parent plan/register | `sequential-service-build-plan-v2.md`, unit 3, deliverable D2, Exit Gate EG2 |
| Supersedes | None |

This plan designs a drill. It authorizes nothing. Running it needs the owner's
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
- A harness that observes with the read-only identity and performs only the allowed actions.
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

1. No workload outside the drill target changes: no Deployment, StatefulSet or DaemonSet generation changes, and no pod other than the controller is deleted.
2. The cluster ends with the controller at 1 replica and its StatefulSet spec unchanged.
3. The outage never exceeds 300 seconds; the abort path restores replicas to 1 even on error.
4. The write identity can perform only the allowed actions; every other verb is refused before it is sent.
5. No secret is read, stored or printed.
6. Every result is recorded, including failed first attempts.

## 6. Deliverables

| ID | Outcome | Type | Owner | Repository path | Depends on | Risk tier | Model class | Gate-test owner | Tests | Maturity transition | Exit Gate | Evidence | Rollback | Closure condition |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| D1 | Drill harness: read-only observer, allowlisted actions, abort-and-restore | Script and tests | Platform Engineering | `scripts/drill-argocd-controller.py`, `tests/test_drill_argocd_controller.py` | None | A | M | Independent reviewer | Unit and mutation tests against a fake `kubectl` | Coded | EG7 | unit | Revert the commit | EG7 PASS |
| D2 | Live drill E1 and E2 with retained evidence | Evidence | Platform Engineering | `docs/evidence/unit-3/drill-<UTC stamp>/` | D1 | A | L | Independent reviewer | Live E1 and E2 | Verified | EG1 to EG6 | live_runtime | Section 14 | EG1 to EG6 PASS and review recorded |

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

The controller is installed by `ansible/roles/argocd-bootstrap` (VERIFIED, file exists). The harness (D1) is not written.

### 7.3 Declared

`N/A` for the controller: Ansible installs it and no GitOps path owns it. Alternative mechanism: the Ansible role. D1 and D2 add no manifests.

### 7.4 Reconciled

`N/A` for the controller: no Argo `Application` manages Argo CD itself (gate 10 closure, duplicate-owner check; VERIFIED live, 28 applications and none for `argocd`). Alternative: gate 10 and live Ready checks.

### 7.5 Running

VERIFIED live 2026-10-08: StatefulSet `argocd-application-controller` 1/1, all `argocd` Deployments at desired count.

### 7.6 Verified

Not met. Needs D2 evidence.

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required state | Effective maturity | Evidence |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- | --- | --- |
| Argo CD controller recovery | Yes | Yes | N/A | N/A | Yes | No | `Verified` | `Running` | `docs/evidence/sequential-build/units-3-12-closure-2026-10-08.md` |
| Drill harness | Yes | No | N/A | N/A | N/A | No | `Verified` | `Specified` | This plan |

## 8. Technical Detail

### 8.1 Architecture and Ownership

Facts (VERIFIED by live read, 2026-10-08):

- Controller: StatefulSet, 1 replica, `argocd:v3.5.3` (tag, not digest), no PVC, no resource requests or limits, readiness probe only, no liveness probe, termination grace 30 s, no PodDisruptionBudget in `argocd`.
- 28 applications, all automated with self-heal; 27 also prune (`root` among them). The default AppProject is disabled.
- No alert watches the controller being down. The only Argo alerts are `ArgoAppDegraded` and `ArgoAppReconciliationStale`, which fires on `OutOfSync` for 30 minutes (`vmalert-deployment.yaml`). A stopped controller leaves applications `Synced` and stops updating `argocd_app_info`. DOCUMENTED expectation: no alert fires; EG5 tests it.

Allowed actions for the write identity, nothing else:

1. `delete pod argocd-application-controller-0 -n argocd`
2. `scale statefulset argocd-application-controller -n argocd --replicas=0|1`
3. `delete <kind>/<name> -n veridex-policy-test` for the single drift target recorded at preflight.

Drift target: a disposable, Argo-tracked, non-workload resource in `veridex-policy-test`, chosen from a live listing at preflight. Candidate `configmap/policy-admission-verifier` is `ASSUMED`: its tracking and its use by the admission CronJob must be checked before use.

Rejected alternatives: GitOps-delivered Job with delete rights (grants standing pod-delete rights in `argocd` to prove a one-off); editing the StatefulSet (drift on an Ansible-owned object); killing a node (far larger blast radius, already covered by gate 5).

Worst case if that assumption is wrong: 27 applications prune, among them `main-cnpg`, `auth-cnpg` and `minio`, which own stateful objects. Whether a prune could remove a PVC is `UNKNOWN`. The owner should confirm this before authorizing; the control is the EG1 requirement that nothing is OutOfSync.

Why a restart should be safe, `ASSUMED` until D2: on start the controller rebuilds its cache and compares Git to live. With Git equal to live it should change nothing. A failed manifest render is a comparison error, not an empty desired state, so it should not prune. EG3 tests this.

### 8.2 State and Data Model

Preflight snapshot (hashes and counts only, no secrets): Application name, sync and health status, revision, `operationState.finishedAt`; sorted `name/generation` of every Deployment, StatefulSet and DaemonSet; pod UIDs outside Job and CronJob pods; the controller StatefulSet spec hash; `origin/main` SHA; `argocd_app_info` series count.

### 8.3 API and Event Contracts

Not applicable: the drill adds no API or event. Output is `verdict.json` with one record per EG, plus raw captures with SHA-256.

### 8.4 Transactions, Idempotency, and Ordering

Order: preflight, E1, wait for steady state, E2. E2 starts only if E1 passed. The restore step (scale to 1) is idempotent and runs in a `finally`. A rerun creates a new timestamped directory and never overwrites one.

### 8.5 Runtime and Capacity Model

Controller has no resource limits (VERIFIED), so recovery time on a restart under load is unbounded in theory; E1 measures it once. Thresholds in section 13 are provisional (`ASSUMED`, no baseline exists); the owner can change them before authorizing.

### 8.6 Immutable, Idempotent, and Repeatable Delivery

D1 pins nothing external (standard library and `kubectl` only). It checks the kube-system UID first and exits 2 on mismatch, as `scripts/capture-units-8-9-hubble.py` does. Clean-build reproduction: `python scripts/drill-argocd-controller.py --self-test` needs no cluster. The drill itself is repeatable and leaves no residue (EG6).

### 8.7 Agent-Team Loop Charter

Not applicable: single-agent builder with a separate reviewer. Risk tier A (live control plane, destructive recovery). Minimum review tier for EG2 to EG6 is 2 (different model or independent reviewer). The human owner performs or directly watches the break-glass steps.

## 9. Failure Model

| Failure | Durable state | Caller result | Retry/recovery owner | Reconciliation | Alert threshold |
| --- | --- | --- | --- | --- | --- |
| Pod does not return after E1 (image pull from `quay.io`, scheduling) | Controller absent; apps keep running | Abort drill | Operator | `scale ... --replicas=1`, then check node and image | None exists; operator watch |
| Scale-to-1 does not take effect | Replicas 0 | Abort | Operator | Same command; Ansible `argocd-bootstrap` reconverges the spec | None exists |
| Operator session dies at replicas 0 | Replicas 0 | None | Operator | Documented one-line restore, section 14 | None exists. Cap 300 s is by discipline, not alarm |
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

- Authentication and authorization: read-only identity observes; break-glass identity is used for 3 allowlisted verbs. Negative test: the harness refuses every other verb, any Secret or ConfigMap read, impersonation and `--raw` flags (EG7).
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
| EG1 | Preflight is clean | D2, INV-1, INV-6 | Running | Harness `preflight` | live_runtime | 28/28 Synced and Healthy at one revision equal to `origin/main`; no Application has an OutOfSync resource, so a restart has nothing to prune; controller 1/1 and its node recorded; no sync operation running; target UID matches; drift target is tracked and disposable | `docs/evidence/unit-3/drill-<UTC stamp>/preflight.json` | New revision, target or window | `PENDING` |
| EG2 | E1: controller returns and resumes reconciling | D2, INV-1 | Verified | Delete pod; poll with read-only identity | live_runtime | Ready within 120 s; all 28 apps reconciled within 300 s; 28/28 Synced and Healthy after | `e1.json` | Controller image, config or node change | `PENDING` |
| EG3 | Neither experiment changes anything else | D2, INV-1 | Verified | Compare snapshots before and after | live_runtime | Zero generation changes; zero other pod deletions; `origin/main` SHA unchanged; otherwise INVALID, not PASS | `e1.json`, `e2.json` | Same as EG2 | `PENDING` |
| EG4 | E2: drift made during the outage is repaired without manual sync | D2, INV-2, INV-3 | Verified | Scale to 0; delete target; scale to 1; poll | live_runtime | Outage at most 300 s; target recreated within 300 s of return; the Application's `operationState.operation.initiatedBy.automated` is true and `operationState.finishedAt` is after the controller returned | `e2.json` | Self-heal setting change on the owning app | `PENDING` |
| EG5 | Outage visibility is recorded | D2, INV-6 | Verified | Query VictoriaMetrics (read-only route; `ASSUMED` usable by the read-only identity, to be proven at preflight) for `argocd_app_info` and vmalert state across the E2 window | live_runtime | Record exists; any alert gap is written to residual risks. A missing alert is a finding, not a failure | `visibility.json` | Alert rule change | `PENDING` |
| EG6 | Clean end state | D2, INV-2, INV-5 | Verified | Compare end state with preflight | live_runtime | Replicas 1; StatefulSet spec hash equal to preflight; no residue; no Secret read; break-glass use logged | `end-state.json` | None | `PENDING` |
| EG7 | The harness fails closed | D1, INV-4 | Coded | Fake `kubectl` tests plus mutation tests | unit | Refuses wrong UID, forbidden verbs, Secret reads, impersonation and `--raw`; restores replicas on exception and on timeout; restore is idempotent | `tests/test_drill_argocd_controller.py` output | Harness change | `PENDING` |

## 14. Rollback

### 14.1 Triggers and Authority

Abort on any of: pod not Ready 120 s past threshold, outage reaching 300 s, any application not Synced after return at 300 s, an unexpected workload change, an unrelated incident. The operator may abort at any time; the owner authorizes restarting.

### 14.2 Application and GitOps Reversal

There is no Git change. Restore command (break-glass): `kubectl -n argocd scale statefulset argocd-application-controller --replicas=1`. If the StatefulSet spec was altered, rerun the `argocd-bootstrap` Ansible role (idempotent).

### 14.3 Database and Data Handling

Not applicable: the controller keeps no durable state (no PVC; state is in Redis and the API server).

### 14.4 Event, Workflow, and Object Handling

The drift target is recreated by Argo CD. If it is not, recreate it with a manual sync of its owning application by an authorized identity.

### 14.5 Rollback Verification

EG6: replicas 1, spec hash equal to preflight, 28/28 Synced and Healthy, drift target present.

## 15. Residual Risks and Deferred Work

| Risk/work | Severity | Temporary control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |
| No alert for a stopped controller (`ASSUMED`, EG5 tests) | High | Operator watch during the drill | Platform Engineering | Owner to set | Separate alerting change |
| No liveness probe, limits or PDB on the controller (VERIFIED) | Medium | None | Platform Engineering | Owner to set | Separate Argo CD hardening |
| Hung controller untested | Medium | None | Platform Engineering | Owner to set | Later drill |
| Thresholds 120 s and 300 s are guesses | Low | First run measures; owner may change | Owner | Before authorization | This plan |
| Outage cap relies on the operator, not an alarm | Medium | Second terminal and the restore command in 14.2 | Operator | Each run | This plan |
| A single run is one sample | Low | Rerun after any controller change | Platform Engineering | Not applicable | Later |

## 16. Evidence Manifest

| Evidence | D/EG | Plan revision | Proof class | Tested commit | Image digest | Target identity | UTC window | Captured by | Commands | SHA-256/immutable ID | Retention | Result | Limitations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `docs/evidence/unit-3/drill-<UTC stamp>/` | D2, EG1 to EG6 | 1 | `live_runtime` | Not yet run | Not applicable (tag `v3.5.3`) | kube-system UID `d7d8a462-c503-49ed-a1e0-899f372f9465` | Not yet run | Operator and harness | `drill-argocd-controller.py` | Not yet run | Repository history | `PARTIAL` | Not yet run |

### Closure Readiness and Verdict Reference

- Mandatory Exit Gates: all `PENDING`
- Required capability maturity: not met
- Rollback viability: designed, not rehearsed
- Residual-risk authorization: pending
- Evidence Manifest: incomplete
- Readiness: `OPEN`
- Closure record: Not yet created
- Closure verdict/UTC/approver: Not yet created
