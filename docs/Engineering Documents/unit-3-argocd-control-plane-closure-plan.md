# Unit 3 Argo CD Control Plane Closure — Plan

## Document Control

| Field | Value |
| --- | --- |
| Status | `DRAFT` 2026-10-10. Not approved for build. The three scope decisions below are owner-approved; the plan itself still needs Tier 2 review and owner approval. Authorizes nothing |
| Plan ID | `UC-1` |
| Plan revision | `1` |
| Standard version | `VERIDEX-PLAN-STANDARD` 2.0.1 |
| Owner | Platform Engineering |
| Approver | Not yet approved (scope decisions only: see section 2) |
| Created | 2026-10-10 |
| Last revised | 2026-10-10 |
| Target | netcup production cluster, kube-system UID `d7d8a462-c503-49ed-a1e0-899f372f9465`, namespace `argocd` and the 12 Applications listed in section 8.1 |
| Governing decisions | `docs/evidence/sequential-build/units-3-12-closure-2026-10-08.md` (unit 3 not closed); AR-1 drill summary `docs/evidence/unit-3/drill-summary-2026-10-09.md`; AD-1 alert plan; `.claude/CLAUDE.md` sections 4, 5, 9, 10, 12 |
| Parent plan/register | `sequential-service-build-plan-v2.md`, unit 3 |
| Supersedes | None |

This plan designs the remaining work to close unit 3 as Verified. It authorizes nothing by itself. D2 changes the live control plane through Ansible and needs its own explicit authorization under `.claude/CLAUDE.md` section 12 before it runs.

# Phase UC-1

## 1. Objective

Close unit 3 (Argo CD control plane) as Verified for the checks the build plan names: repository authentication, projects, health customizations, retry policy, sync windows and controller recovery. Everything the plan does not close is recorded as an accepted residual risk with an owner and an expiry, not left implicit.

## 2. Preconditions and Dependencies

Owner decisions, recorded 2026-10-10. The owner was shown a table of three recommendations and replied "approved". The recommendations are quoted here as approved; the owner may change any of them later by a recorded decision.

| ID | Decision (approved) |
| --- | --- |
| OD-1 | **Sync windows: none declared, as a deliberate decision.** Reason: all 28 applications use automated sync with self-heal and one operator runs the cluster; a deny window would also block self-heal and root convergence during an incident. Revisit when a second operator or tenant-facing production workload appears. |
| OD-2 | **Repo-server high availability is a separate hardening phase (`AH-1`, not written), not a blocker for closing unit 3.** The overlay in the owner's main checkout (uncommitted, dated 2026-09-29) has never been reviewed or applied. Live, the repo-server has 1 replica and no PodDisruptionBudget (VERIFIED 2026-10-10). Recorded as a residual risk below. |
| OD-3 | **Accepted-residual closure for two tests:** the hung-controller test (waits for a liveness probe, which is part of AH-1) and the live firing test of `ArgoCDControllerDown` (a later phase `AD-2`, needs a controller outage over about 4 minutes and its own section 12 authorization). Each carries an owner-set expiry; the suggested review date is 2026-12-31. |

Other preconditions:

- Unit 3 is at `Running` with controller recovery Verified (VERIFIED: `drill-summary-2026-10-09.md`; 28 of 28 applications Synced and Healthy 2026-10-10).
- Break-glass write identity and the Ansible path are used only for D2, only after explicit owner authorization at run time, and never read or printed.
- The owner performs the repository token revocation in D3. The agent never handles the credential.

## 3. Scope

### 3.1 In Scope

- D1: add a retry policy to the 11 GitOps-managed Applications that lack one.
- D2: one `argocd-bootstrap` Ansible change that (a) adds the same retry policy to the Ansible-applied `root` Application and (b) pins the Argo CD images by digest.
- D3: repository authentication closure (owner revokes the old token; the agent records evidence).
- D4: unit 3 closure record with an evidence table, a residual-risk table and a Tier 2 review.

### 3.2 Out of Scope

- Sync windows (OD-1), repo-server HA and a liveness probe (OD-2, `AH-1`), the live alert firing test (OD-3, `AD-2`), a hung-controller test.
- Redis high availability, the notifications-controller and server stability (explained: `argocd-restart-root-cause-2026-10-10.md`), the Cilium probe misclassification and its compensating policy.
- Any change to Applications that already declare a retry policy.

### 3.3 Prohibited Shortcuts

- Editing any Application in the cluster by hand; changes go through Git, and `root` through the Ansible role.
- Reading, printing or handling the repository credential or any Secret.
- Claiming Verified from rendered manifests alone, or closing without the failure test in EG1.
- Running D2 without explicit authorization, or while `main` is moving without recording it.

## 4. Processes Activated

| Process | Owner | Trigger | Inputs | Outputs | Failure destination | Change |
| --- | --- | --- | --- | --- | --- | --- |
| Failed sync retry | Argo CD | A sync operation fails | Application `syncPolicy.retry` | Retries with backoff, then `Failed` | `ArgoAppDegraded` after 5 minutes | `MODIFIED` (adds retry to 12 applications) |
| Control-plane reconverge | Ansible `argocd-bootstrap` | Owner-authorized run | Role defaults, pinned digests | Reapplied Argo CD install and `root` | Rollback (section 14) | `MODIFIED` |

## 5. Invariants

1. Every Application declares `syncPolicy.retry` with a finite limit and bounded backoff, using the same shape as the existing 16.
2. No Application's source, destination, project or prune/self-heal setting changes.
3. The Ansible change is the only path to the live `root` Application and the Argo CD images; no live object is patched by hand.
4. Images are pinned by digest and the digest is read from the registry at build time, never typed from memory.
5. No secret is read, stored or printed.
6. Every result is recorded, including failed first attempts.

## 6. Deliverables

| ID | Outcome | Type | Owner | Repository path | Depends on | Risk tier | Model class | Gate-test owner | Tests | Maturity transition | Exit Gate | Evidence | Rollback | Closure condition |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| D1 | Retry policy on 11 GitOps-managed Applications | GitOps manifest | Platform Engineering | `gitops/infrastructure/` (auth-safeguards, cluster-access, cluster-namespaces, cluster-policies, monitoring, object-safeguards, policy-test, sops-age-validation, traefik, wave6-safeguards, workers-safeguards) | None | B | S | Independent reviewer | Rendered diff; live read; failure test | Reconciled | EG1 | live_runtime | Revert the commit | EG1 PASS |
| D2 | `root` retry and image digest pins through the Ansible role | Ansible change | Platform Engineering | `ansible/roles/argocd-bootstrap/`, `gitops/bootstrap/root-application.yaml` | D1 | A | M | Independent reviewer | Role check mode; live read before and after | Running | EG2 | live_runtime | Section 14 | EG2 PASS |
| D3 | Repository authentication closed and evidenced | Evidence | Owner and Platform Engineering | `docs/evidence/unit-3/repo-auth-<UTC stamp>/` | None | B | S | Independent reviewer | Owner action; applications stay Synced | Verified | EG3 | live_runtime | Not applicable | EG3 PASS |
| D4 | Closure record, residual-risk table, Tier 2 review | Evidence | Platform Engineering | `docs/evidence/unit-3/closure.md` | D1, D2, D3 | B | M | Independent reviewer | Tier 2 review | Verified | EG4 | static | Revert the commit | EG4 PASS |

## 7. Capability Maturity

Every material capability must be evaluated against all six cumulative states:

- **Specified:** present in the architecture.
- **Coded:** substantive source exists.
- **Declared:** GitOps manifests exist and are reachable from a parent application.
- **Reconciled:** an Argo CD `Application` exists in the target cluster.
- **Running:** desired workloads are available and Services have ready EndpointSlices.
- **Verified:** the unit-specific functional and failure tests pass with retained evidence.

### 7.1 Specified

Unit 3 is named in the build plan (section 4 item 3). This plan adds the closure criteria in section 13.

### 7.2 Coded

Met: `ansible/roles/argocd-bootstrap` installs Argo CD; the drill harness and alert rule are merged.

### 7.3 Declared

`N/A` for the control plane itself: Ansible installs it and no GitOps path owns it (AR-1 7.3). The 11 retry changes are declared in `gitops/`.

### 7.4 Reconciled

`N/A (exempt)` for the control plane: no Application manages Argo CD itself. The owner confirmed on 2026-10-09 that Ansible-owned units keep Reconciled as exempt. Under the literal definition it is not met; closure records the exemption and the owner's confirmation.

### 7.5 Running

Met (VERIFIED 2026-10-10): StatefulSet and all 6 Deployments 1/1, 28 of 28 applications Synced and Healthy.

### 7.6 Verified

Not met. Needs EG1 to EG4. Controller recovery inside this capability is already Verified.

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required state | Effective maturity | Evidence |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- | --- | --- |
| Argo CD control plane (unit 3) | Yes | Yes | N/A | N/A | Yes | No | `Verified` | `Running` | `docs/evidence/unit-3/drill-summary-2026-10-09.md` |

## 8. Technical Detail

### 8.1 Architecture and Ownership

Facts (VERIFIED live 2026-10-10 unless labelled):

- 16 of 28 Applications declare `syncPolicy.retry`; 12 do not: `auth-safeguards`, `cluster-access`, `cluster-namespaces`, `cluster-policies`, `monitoring`, `object-safeguards`, `policy-test`, `root`, `sops-age-validation`, `traefik`, `wave6-safeguards`, `workers-safeguards`.
- 11 of the 12 are defined under `gitops/infrastructure/` and reconciled by `root` (VERIFIED in Git). `root` is the exception: `gitops/bootstrap/root-application.yaml` is excluded from its own path and applied by the Ansible role (`ansible/roles/argocd-bootstrap/tasks/main.yml`), so a Git edit alone does not change the live `root`. This is why `root` moves with D2.
- The existing shape (for example `gitops/applications/auth-service.yaml`): `limit: 5`, `backoff: duration 15s, factor 2, maxDuration 3m`; other applications use 10s and 2m. The plan adopts `limit: 5`, `duration: 15s`, `factor: 2`, `maxDuration: 3m` for all 12 so they match.
- Images (VERIFIED): `quay.io/argoproj/argocd:v3.5.3` (controller, server and others), `ghcr.io/dexidp/dex:v2.45.1`, `public.ecr.aws/docker/library/redis:8.2.3-alpine` are tag-pinned. Only `argocd-repo-server` runs a digest-pinned argocd image. How the Ansible role sets the other images is `UNKNOWN` and is read from the role before D2 is designed in detail.

Owning layer: D1 is Kubernetes manifests via Argo CD (section 5 of the operating contract). D2 is Ansible, because the control plane and `root` are Ansible-owned. D3 is evidence of an owner action.

Rejected alternatives: patching `root` live (hand mutation, drift); adding the repo-server HA overlay here (OD-2); sync windows (OD-1).

### 8.2 State and Data Model

None. Retry is configuration on existing Application objects.

### 8.3 API and Event Contracts

Not applicable. The Application schema field `spec.syncPolicy.retry` is existing and used by 16 Applications.

### 8.4 Transactions, Idempotency, and Ordering

D1 first, as ordinary merges: each Application update is idempotent. D2 follows: the role force-applies the upstream install on every run, so rerunning is safe but restarts Argo CD components. D3 is independent and may run in parallel. D4 last.

### 8.5 Runtime and Capacity Model

The Ansible rerun restarts the controller, server, repo-server, dex, notifications, applicationset and redis once. AR-1 measured a controller restart at 15 s Ready and about 171 s to reconcile all applications. Cluster utilization is low (measured), so capacity is not a constraint.

### 8.6 Immutable, Idempotent, and Repeatable Delivery

All changes are Git commits and one Ansible run. Digests are read from the registry at build time and recorded in the commit. Reapplying the role converges to the same state.

### 8.7 Agent-Team Loop Charter

Not applicable: single-agent builder with a separate reviewer. D2 is risk tier A (live control plane). Minimum review tier for EG2 and EG4 is 2 (different model or independent reviewer). The owner performs the Ansible run or watches it.

## 9. Failure Model

| Failure | Durable state | Caller result | Retry/recovery owner | Reconciliation | Alert threshold |
| --- | --- | --- | --- | --- | --- |
| A retry setting is wrong and a sync loops | Application retries up to the limit then `Failed` | Bounded by `limit: 5` and `maxDuration: 3m` | Operator | Revert the commit | `ArgoAppDegraded` after 5 minutes |
| The Ansible run changes more than the retry and image fields | Control plane differs from plan | Detected by the before and after reads | Operator | Section 14 | None; read comparison |
| A digest does not match the intended tag | Wrong image pulled | Pods fail to start or run unexpected code | Builder | Verify the digest against the registry for the tag before the run | Pod not Ready |
| Argo CD cannot restart after the rerun (image pull from `quay.io`, scheduling) | Control plane down; applications keep running | Abort | Operator | Rerun the role at the previous values | None for a stopped controller before AD-1 lands in production; `ArgoCDControllerDown` now exists (P1, logged only) |
| `root` retry applied but root diverges from Git | `root` OutOfSync | Visible in status | Operator | Role reapplies from `origin/main` | `ArgoAppReconciliationStale` after 30 minutes |
| Owner revokes the old token before the new credential works | Repo fetch fails; no Application can sync | Applications stay at the last revision | Owner | Restore access; see D3 order of steps | `ArgoAppReconciliationStale` after 30 minutes |
| The failure test is run against a production Application | Real Application disturbed | Prohibited | Reviewer | Use a disposable Application only | Not applicable |

## 10. Observability and SLOs

| SLI | SLO/threshold | Measurement | Alert | Dashboard |
| --- | --- | --- | --- | --- |
| Applications declaring retry | 28 of 28 | `kubectl get applications` read | None | Not applicable |
| Applications Synced and Healthy | 28 of 28 before and after every change | Same read | `ArgoAppDegraded`, `ArgoAppReconciliationStale` | "Applications Synced" panel |
| Controller up | `up{job="argocd"}` = 1 | VictoriaMetrics | `ArgoCDControllerDown` | Platform dashboard |

## 11. Security and Privacy

- Authentication and authorization: read-only identity for all observation. D2 uses the Ansible path and break-glass identity only after authorization.
- Secrets: the repository credential is never read by the agent. Evidence stores counts, revisions and statuses.
- Supply chain: D2 reduces tag mutability risk by pinning digests.
- Data/PII: none.
- Audit/custody: break-glass use is recorded with reason, scope, blast radius and expiry (`.claude/CLAUDE.md` section 4).

## 12. Migration and Compatibility

- Current-to-target transition: add one field to 12 Applications; change image references from tags to digests.
- Mixed-version: during the rerun, components restart one at a time under their Deployments.
- Cutover and point of no return: none; each change reverts.

## 13. Exit Gates

| ID | Assertion | D/invariant | Maturity transition | Method/command | Proof class | Pass threshold | Evidence | Validity/revalidation triggers | Result |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| EG1 | The 11 GitOps-managed Applications retry failed syncs and stay Synced | D1, INV-1, INV-2 | Reconciled | Read all Applications; one failure test on a disposable Application (method `UNKNOWN`, designed and reviewed before D1 builds: an Application whose sync fails on purpose must show retries up to the limit with backoff, then `Failed`, without touching a production Application) | live_runtime | 39 of 39 reads agree: retry present on 11, others unchanged; 28 of 28 Synced and Healthy; the failure test shows at most 5 retries and a bounded duration | `docs/evidence/unit-3/retry-<UTC stamp>/` | New Application added | `PENDING` |
| EG2 | `root` has the retry policy and all Argo CD images are digest-pinned, with nothing else changed | D2, INV-3, INV-4 | Running | Read `root` and every `argocd` pod image before and after; compare StatefulSet and Deployment specs | live_runtime | `root` has retry; every container image in `argocd` has a `@sha256:` digest equal to the registry digest for its tag; all workloads 1/1; 28 of 28 Synced and Healthy; no other spec difference | `docs/evidence/unit-3/control-plane-<UTC stamp>/` | Role or version change | `PENDING` |
| EG3 | The old repository token is revoked and Applications still sync | D3, INV-5 | Verified | Owner revokes; agent reads Application status and revisions | live_runtime | Owner's statement recorded verbatim; 28 of 28 Synced at a revision newer than the revocation; no repo fetch error in Application conditions | `docs/evidence/unit-3/repo-auth-<UTC stamp>/` | Credential change | `PENDING` |
| EG4 | Closure record is complete and reviewed | D4 | Verified | Tier 2 review of the closure record | static | Evidence table links EG1 to EG3 and the AR-1 and AD-1 results; residual risks each have an owner and an expiry; independent review recorded with no open important findings | `docs/evidence/unit-3/closure.md` | Any change to EG1 to EG3 | `PENDING` |

## 14. Rollback

### 14.1 Triggers and Authority

Abort or revert on any of: an Application not Synced after a change and not recovering within 10 minutes, a component not Ready 5 minutes after the Ansible run, an unexpected spec difference in EG2. The owner authorizes any rerun.

### 14.2 Application and GitOps Reversal

D1: revert the commit; Argo CD removes the retry blocks. D2: revert the Ansible change and rerun the role (idempotent) at the previous values; the previous image tags are recorded in the evidence before the run.

### 14.3 Database and Data Handling

Not applicable: the control plane keeps no durable state beyond Redis cache and the API server.

### 14.4 Event, Workflow, and Object Handling

Not applicable.

### 14.5 Rollback Verification

28 of 28 Applications Synced and Healthy; images and `root` spec equal to the pre-change capture.

## 15. Residual Risks and Deferred Work

| Risk/work | Severity | Temporary control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |
| Repo-server is a single replica with no PodDisruptionBudget; Redis is single replica (OD-2) | Medium | Argo CD recovers on restart (drill); `ArgoCDControllerDown` covers the controller only | Platform Engineering | Owner to set; suggested review 2026-12-31 | `AH-1` (not written) |
| Hung controller untested; no liveness probe (OD-3) | Medium | None; stopped-controller alert exists | Platform Engineering | Owner to set; suggested review 2026-12-31 | `AH-1` |
| `ArgoCDControllerDown` firing and delivery not shown; P1 is logged only (OD-3) | Medium | Unit tests and a live load check | Platform Engineering | Owner to set; suggested review 2026-12-31 | `AD-2` (not written) |
| No sync windows by decision (OD-1) | Low | Revisit trigger: second operator or tenant-facing production workload | Owner | Revisit on trigger | Not applicable |
| Reconciled is exempt for the control plane (Ansible-owned) | Low | Owner confirmation 2026-10-09 | Owner | Not applicable | Not applicable |
| The Cilium probe misclassification is not shown fixed; compensating policy `argocd-allow-health-probes` remains | Medium | Policy is live | Cilium owner | Owner to set | Separate Cilium work |
| Ansible rerun restarts the control plane once | Medium | Rollback in section 14; explicit authorization | Operator | Each run | This plan |

## 16. Evidence Manifest

| Evidence | D/EG | Plan revision | Proof class | Tested commit | Image digest | Target identity | UTC window | Captured by | Commands | SHA-256/immutable ID | Retention | Result | Limitations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `docs/evidence/unit-3/retry-<UTC stamp>/` | D1, EG1 | 1 | `live_runtime` | Not yet run | Not applicable | kube-system UID `d7d8a462-c503-49ed-a1e0-899f372f9465` | Not yet run | Builder | Read-only queries and the failure test | Not yet run | Repository history | `PARTIAL` | Not yet run |
| `docs/evidence/unit-3/control-plane-<UTC stamp>/` | D2, EG2 | 1 | `live_runtime` | Not yet run | Recorded at build time | kube-system UID `d7d8a462-c503-49ed-a1e0-899f372f9465` | Not yet run | Builder and owner | Ansible run and reads | Not yet run | Repository history | `PARTIAL` | Not yet run |
| `docs/evidence/unit-3/repo-auth-<UTC stamp>/` | D3, EG3 | 1 | `live_runtime` | Not yet run | Not applicable | kube-system UID `d7d8a462-c503-49ed-a1e0-899f372f9465` | Not yet run | Owner and builder | Owner action; status reads | Not yet run | Repository history | `PARTIAL` | Not yet run |
| `docs/evidence/unit-3/closure.md` | D4, EG4 | 1 | `static` | Not yet run | Not applicable | kube-system UID `d7d8a462-c503-49ed-a1e0-899f372f9465` | Not yet run | Builder | Tier 2 review | Not yet run | Repository history | `PARTIAL` | Not yet run |

### Closure Readiness and Verdict Reference

- Mandatory Exit Gates: all `PENDING`
- Required capability maturity: not met
- Rollback viability: designed, not rehearsed
- Residual-risk authorization: pending
- Evidence Manifest: incomplete
- Readiness: `OPEN`
- Closure record: Not yet created
- Closure verdict/UTC/approver: Not yet created
