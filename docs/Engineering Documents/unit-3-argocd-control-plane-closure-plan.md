# Unit 3 Argo CD Control Plane Closure — Plan

## Document Control

| Field | Value |
| --- | --- |
| Status | `DRAFT` revision 4, 2026-10-10. Not approved for build. Tier 2 rounds 1 and 2 (both REQUEST CHANGES) addressed; OD-4 resolved by the owner; OD-5 (corrected token handling) is open for the owner; a round 3 Tier 2 review and the owner's plan approval are still needed. Authorizes nothing |
| Plan ID | `UC-1` |
| Plan revision | `4` (revision 2: round 1 findings; 3: OD-4 resolved; 4: round 2 findings and corrected token facts; earlier revisions are in Git history, PR #596) |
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

Owner decisions, recorded 2026-10-10. These are the agent's recommendations: the agent presented a table of three recommendations and the owner replied with the single word "approved". The text below is the agent's wording of what was approved, not the owner's own words. The owner may change any of them later by a recorded decision.

| ID | Decision (approved) |
| --- | --- |
| OD-1 | **Sync windows: none declared, as a deliberate decision.** Reason: all 28 applications use automated sync with self-heal and one operator runs the cluster; a deny window would also block self-heal and root convergence during an incident. Revisit when a second operator or tenant-facing production workload appears. |
| OD-2 | **Repo-server high availability is a separate hardening phase (`AH-1`, not written), not a blocker for closing unit 3.** The overlay in the owner's main checkout (uncommitted, dated 2026-09-29) has never been reviewed or applied. Live, the repo-server has 1 replica and no PodDisruptionBudget (VERIFIED 2026-10-10). Recorded as a residual risk below. |
| OD-3 | **Accepted-residual closure for two tests:** the hung-controller test (waits for a liveness probe, which is part of AH-1) and the live firing test of `ArgoCDControllerDown` (a later phase `AD-2`, needs a controller outage over about 4 minutes and its own `AGENTS.md` section 12 authorization, which is the owner's own interactive message under section 16). Each carries an owner-set expiry (OD-4). |
| OD-4 | **Resolved 2026-10-10.** The agent presented a table of expiry dates and three rules (authorizations at run time, token handling, revocation order); the owner replied, verbatim: "adopt the table and rules". The adopted content is: (a) expiry dates in section 15; (b) authorizations are not given in advance: the EG1 failure test is authorized when D1 merges, as a 30-minute window using break-glass only to create and delete the one test Application, and D2 is authorized after plan approval and build review in the AR-1 shape (24-hour expiry, `main` frozen, owner at the keyboard, previous tags recorded first, rollback command ready); (c) the new token is a fine-grained, read-only-Contents, single-repository token of at most 90 days, recorded in the secret register with an owner and an expiry, created and exported by the owner and never seen by the agent; (d) D3 revokes in this order: confirm the new token works from a fresh fetch, revoke the exposed token, then revoke the pre-move token. | **Correction 2026-10-10 (Tier 2 round 2):** rules (c) and (d) rested on wrong facts. The secret register shows the current Argo CD token was already rotated on 2026-09-25 (fine-grained, Contents read-only, this repository only, validated read-only, expires 2026-12-24) and is not the exposed one; the exposed token is the pre-move token (owner `caribrefresh-source`, expires 2026-12-14), which no longer backs Argo CD. So D2 does not install a new token and D3 does not depend on D2. The corrected handling is OD-5 and needs the owner's confirmation. Rules (a) and (b) stand. |
| OD-5 | **Open: needs the owner's confirmation.** Proposed corrected token handling: (i) D2 reuses the current token unchanged, exported by the owner in their own terminal; (ii) the owner revokes the exposed pre-move token on GitHub (an owner action; the register says its workstation copy is already removed), after confirming it has no other users (CI, the other cluster; `UNKNOWN`); (iii) the owner states the status of the Gate 10 broad classic PAT and revokes it if still live (`UNKNOWN`); (iv) the current token's expiry, 2026-12-24, gets its own rotation task before 2026-12-15, separate from this plan; (v) the owner records the token's settings (repository, permissions, expiry) by statement. |

Other preconditions:

- Unit 3 is at `Running` with controller recovery Verified (VERIFIED: `drill-summary-2026-10-09.md`; 28 of 28 applications Synced and Healthy 2026-10-10).
- Break-glass write identity and the Ansible path are used only for D2, only after explicit owner authorization at run time, and never read or printed.
- The owner performs the repository token revocations in D3 and runs the Ansible play in their own terminal in D2. The agent never holds a credential or the cluster age key, and only reads cluster state afterwards.

## 3. Scope

### 3.1 In Scope

- D1: add a retry policy to the 11 GitOps-managed Applications that lack one.
- D2: one `argocd-bootstrap` Ansible change that (a) adds the retry policy to the Ansible-applied `root` Application and (b) pins every Argo CD image by digest in a separate rendered copy of the checksum-verified upstream manifest. The repository credential is reapplied unchanged from the owner's current token.
- D3: repository authentication closure, independent of D2: the owner revokes the exposed pre-move token (and the Gate 10 classic PAT if still live); the agent records evidence.
- D4: unit 3 closure record with an evidence table, a residual-risk table and a Tier 2 review.

### 3.2 Out of Scope

- Sync windows (OD-1), repo-server HA and a liveness probe (OD-2, `AH-1`), the live alert firing test (OD-3, `AD-2`), a hung-controller test.
- Redis high availability, the notifications-controller and server stability (explained: `argocd-restart-root-cause-2026-10-10.md`), the Cilium probe misclassification and its compensating policy.
- Any change to Applications that already declare a retry policy.

### 3.3 Prohibited Shortcuts

- Editing any Application in the cluster by hand; changes go through Git, and `root` through the Ansible role. The one exception is the time-boxed test Application of EG1, created by the owner or under the owner's explicit break-glass authorization, recorded as a `.claude/CLAUDE.md` section 4 mutation with an expiry, and deleted within the window.
- Reading, printing or handling the repository credential or any Secret.
- Claiming Verified from rendered manifests alone, or closing without the failure test in EG1.
- Running D2 without explicit authorization, or while `main` is moving without recording it.
- Making the test Application a child of `root` or giving it a sync wave. A failing child freezes later waves (the health script reports it Progressing).

## 4. Processes Activated

| Process | Owner | Trigger | Inputs | Outputs | Failure destination | Change |
| --- | --- | --- | --- | --- | --- | --- |
| Failed sync retry | Argo CD | A sync operation fails | Application `syncPolicy.retry` | Retries with backoff (about 6.75 minutes in total), then `Failed` | `ArgoAppReconciliationStale` after 30 minutes of OutOfSync (a failed sync is OutOfSync, not Degraded) | `MODIFIED` (adds retry to 12 applications) |
| Control-plane reconverge | Ansible `argocd-bootstrap` | Owner-authorized run in the owner's terminal | Role defaults, a digest-pinned render of the verified manifest, the owner's current token | Reapplied Argo CD install, `root` and repository credential (unchanged) | Rollback (section 14) | `MODIFIED` |

## 5. Invariants

1. Every Application declares `syncPolicy.retry` with a finite limit and bounded backoff. The 12 new blocks use limit 5, duration 15s, factor 2, maxDuration 3m, which 15 of the existing 16 already use; `site` uses 10s and 2m and is left unchanged.
2. No Application's source, destination, project or prune/self-heal setting changes.
3. The Ansible change is the only path to the live `root` Application and the Argo CD images; no live object is patched by hand.
4. Images are pinned by digest. Each digest is the multi-arch index digest read from the registry for the tag at build time, never typed from memory, and is compared with the running pods' `imageID` before the run; any tag drift is recorded.
   The digest-pinned manifest is produced by substituting images in the checksum-verified upstream `install.yaml` and asserting the exact number of substitutions for each image, including the `copyutil` and `secret-init` init containers, dex and redis. It is applied under the same field manager as the existing install, so a rerun is a no-op.
5. No secret is read, stored or printed.
6. Every result is recorded, including failed first attempts.

## 6. Deliverables

| ID | Outcome | Type | Owner | Repository path | Depends on | Risk tier | Model class | Gate-test owner | Tests | Maturity transition | Exit Gate | Evidence | Rollback | Closure condition |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| D1 | Retry policy on 11 GitOps-managed Applications, with a time-boxed failure test | GitOps manifest and test | Platform Engineering | `gitops/infrastructure/` (auth-safeguards, cluster-access, cluster-namespaces, cluster-policies, monitoring, object-safeguards, policy-test, sops-age-validation, traefik, wave6-safeguards, workers-safeguards) | None | B | S | Independent reviewer | Rendered diff; live read; EG1 failure test | Reconciled | EG1 | live_runtime | Revert the commit | EG1 PASS |
| D2 | `root` retry and a digest-pinned render of the verified Argo CD manifest, through the Ansible role, run by the owner | Ansible change | Platform Engineering | `ansible/roles/argocd-bootstrap/`, `gitops/bootstrap/root-application.yaml` | D1 | A | M | Independent reviewer | Role check mode; substitution-count assertions; generation and pod-UID comparison before and after | Running | EG2 | live_runtime | Section 14 | EG2 PASS |
| D3 | Exposed pre-move token revoked (and the Gate 10 classic PAT if live) and Applications still syncing, evidenced | Evidence | Owner and Platform Engineering | `docs/evidence/unit-3/repo-auth-<UTC stamp>/` | OD-5 | B | S | Independent reviewer | Owner action; applications stay Synced | Verified | EG3 | live_runtime | Not applicable | EG3 PASS |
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
- The existing 16 are nearly uniform (VERIFIED by the round 1 review): 15 use `limit: 5`, `duration: 15s`, `factor: 2`, `maxDuration: 3m`; only `site` uses 10s and 2m. The 12 new blocks use the majority shape.
- Images (VERIFIED live and in the role): `quay.io/argoproj/argocd:v3.5.3`, `ghcr.io/dexidp/dex:v2.45.1` and `public.ecr.aws/docker/library/redis:8.2.3-alpine` are tags. The repo-server main container is still on a tag; only its `ksops` sidecar and init container use digests (`argocd_ksops_*` in the role defaults). The role has no image setting of its own: images come only from the checksum-verified upstream `install.yaml` (`argocd_install_manifest_sha256`), applied server-side with `--force-conflicts`. A separate digest overlay, like the ksops one, would be taken back to the tag on every run, so the pins must be made in a rendered copy of the verified manifest applied under the same manager.
- Every role run requires `ARGOCD_REPO_USERNAME` and `ARGOCD_REPO_PAT`, validates the token and reapplies the repository credential (`tasks/main.yml`, `repo-credential.yaml.j2`), so D2 reapplies whatever token the owner exports. Token facts (VERIFIED in `docs/security/secret-register.yml`, `ARGOCD_REPO_PAT` entry): the token Argo CD uses now was rotated live on 2026-09-25, is fine-grained, Contents read-only on this repository only, was validated read-only, and expires 2026-12-24. The exposed token (2026-09-24 incident) is the earlier pre-move token (owner `caribrefresh-source`, expires 2026-12-14); it no longer backs Argo CD, its workstation copy was removed, and its revocation on GitHub is an owner action. The incident record still says it was not rotated and is stale. The superseded broad classic PAT from Gate 10 is a third token whose revocation status is `UNKNOWN`.
- `argocd-cm` and `argocd-rbac-cm` keys are owned only by the role's field managers (VERIFIED by the round 1 review), so a rerun does not clobber unknown live configuration.

Owning layer: D1 is Kubernetes manifests via Argo CD (section 5 of the operating contract). D2 is Ansible, because the control plane, `root` and the repository credential are Ansible-owned. D3 is evidence of an owner action.

D2 deploy steps: merging `gitops/bootstrap/root-application.yaml` opens a gap between Git and the live `root` until the role runs, because the role reads it from `origin/main`. The run keeps `argocd_ksops_enabled` off: server-side apply never removes fields another manager owns (the role says so, `tasks/main.yml` ksops section; the rollback template does the same), so the existing ksops sidecar stays, and EG2 checks it. Turning ksops on would require the owner to export the cluster age private key and would reapply that Secret with `--force-conflicts`, with only a format check; that is outside this plan.

Rejected alternatives: patching `root` live (hand mutation, drift); adding the repo-server HA overlay here (OD-2); sync windows (OD-1).

### 8.2 State and Data Model

None. Retry is configuration on existing Application objects.

### 8.3 API and Event Contracts

Not applicable. The Application schema field `spec.syncPolicy.retry` is existing and used by 16 Applications.

### 8.4 Transactions, Idempotency, and Ordering

D1 first, as ordinary merges: each Application update is idempotent. D2 follows. An unchanged server-side apply is a no-op, so a rerun with unchanged images restarts nothing; the restart comes from the image change. D3 does not depend on D2: Argo CD already uses the current token, so the exposed pre-move token can be revoked at any time once OD-5 is confirmed; the owner may do it first. D4 last.

### 8.5 Runtime and Capacity Model

The image change touches all seven Argo CD workloads at about the same time. Live, each Deployment uses RollingUpdate 25% / 25%, so with one replica the old pod stays until the new one is Ready (one surge pod, no planned gap). The exceptions are the notifications controller (Recreate) and the controller StatefulSet (about 15 s Ready in AR-1, then about 171 s to reconcile all applications). Cluster utilization is low (measured), so capacity is not a constraint.

### 8.6 Immutable, Idempotent, and Repeatable Delivery

All changes are Git commits and one Ansible run. Digests are read from the registry at build time and recorded in the commit. Reapplying the role converges to the same state.

### 8.7 Agent-Team Loop Charter

Not applicable: single-agent builder with a separate reviewer. D2 is risk tier A (live control plane). Minimum review tier for EG2 and EG4 is 2 (different model or independent reviewer). The owner runs the Ansible play in their own terminal; the agent does not run it and holds no credential.

## 9. Failure Model

| Failure | Durable state | Caller result | Retry/recovery owner | Reconciliation | Alert threshold |
| --- | --- | --- | --- | --- | --- |
| A retry setting is wrong and a sync loops | Application retries up to the limit then `Failed` | Bounded by `limit: 5` and `maxDuration: 3m` (about 6.75 minutes in total) | Operator | Revert the commit | `ArgoAppReconciliationStale` after 30 minutes OutOfSync; `ArgoAppDegraded` fires only on health Degraded |
| The Ansible run changes more than the retry and image fields | Control plane differs from plan | Detected by the before and after reads | Operator | Section 14 | None; read comparison |
| A digest does not match the intended tag | Wrong image pulled | Pods fail to start or run unexpected code | Builder | Verify the digest against the registry for the tag before the run | Pod not Ready |
| Argo CD cannot restart after the rerun (image pull from `quay.io`, scheduling) | Control plane down; applications keep running | Abort | Operator | Rerun the role with the previous tags and a valid token exported at that time | `ArgoCDControllerDown` (P1, logged only) |
| The digest substitution misses or doubles an image reference | Mixed tag and digest, or a wrong image | Caught by the exact substitution-count assertions before any apply | Builder | Fix the render; nothing was applied | Not applicable |
| The owner exports the wrong, expired or over-scoped token to the role | Repository credential replaced by a bad one | The role's validator fails the run before apply if the token is classic or can write Git refs; it does not check single-repository scope, permissions or lifetime, and its result is not logged (the task is `no_log`) | Owner | Export the current valid token and rerun | `ArgoAppReconciliationStale` after 30 minutes |
| `root` retry applied but root diverges from Git | `root` OutOfSync | Visible in status | Operator | Role reapplies from `origin/main` | `ArgoAppReconciliationStale` after 30 minutes |
| Owner revokes a token that is still in use somewhere (CI, another cluster; `UNKNOWN`) | That consumer stops fetching | Argo CD is not affected because it uses the current token | Owner | Confirm other users before revoking; revoke the exposed pre-move token only | The consumer's own failure |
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
- Mixed-version: during the rerun all workloads roll at once under their own Deployments; the older and newer images differ only by the pin, which resolves the same tag.
- Cutover and point of no return: none; each change reverts.

## 13. Exit Gates

| ID | Assertion | D/invariant | Maturity transition | Method/command | Proof class | Pass threshold | Evidence | Validity/revalidation triggers | Result |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| EG1 | The 11 GitOps-managed Applications retry failed syncs and stay Synced | D1, INV-1, INV-2 | Reconciled | Read all Applications. Failure test (pinned, owner-authorized and time-boxed): the owner creates one test Application in project `veridex`, destination `veridex-policy-test`, no sync wave, not a child of `root`, with no `resources-finalizer`, `syncPolicy.automated` so retries happen without a hand-triggered sync, and the same retry block, sourced from a throwaway branch of this repository whose manifest is a NodePort Service with a unique name that nothing `policy-test` tracks (it has prune and self-heal on) that `veridex-deny-nodeport` rejects at admission. Capture `operationState.retryCount`, timestamps and the exact denial message naming `veridex-deny-nodeport`, then delete the Application and the branch well inside 30 minutes (the OutOfSync alert threshold); Applications total 29 during the window. The authorization is recorded under `.claude/CLAUDE.md` section 4 with an expiry | live_runtime | Retry present on 11 and unchanged elsewhere; 28 of 28 Synced and Healthy; the test shows at most 5 retries within about 6.75 minutes, then `Failed`; the test Application and branch are gone afterwards and `root` was unaffected | `docs/evidence/unit-3/retry-<UTC stamp>/` | New Application added | `PENDING` |
| EG2 | `root` has the retry policy, all Argo CD images are digest-pinned, and nothing else changed | D2, INV-3, INV-4 | Running | Read `root` and every `argocd` container and init container image before and after; compare StatefulSet and Deployment specs; compare each digest with the registry and with the pods' `imageID`; a second role run changes nothing, proven by comparing each workload's `metadata.generation`, ReplicaSet or ControllerRevision hash and pod UIDs before and after (not by Ansible's changed count: some tasks are `changed_when: true` every run and server-side apply reports an apply whether or not anything changed) | live_runtime | `root` has retry; every container and init container image in `argocd` has an `@sha256:` digest equal to the registry index digest for its tag (the ksops sidecar and `install-ksops` are digest-only: compare them with the role defaults); the ksops sidecar is still present; all workloads 1/1; 28 of 28 Synced and Healthy; no other spec difference; the substitution counts were 8 argocd, 1 dex, 1 redis; the second run leaves generations, hashes and pod UIDs unchanged | `docs/evidence/unit-3/control-plane-<UTC stamp>/` | Role or version change | `PENDING` |
| EG3 | The exposed token is revoked and Applications still sync from a fresh fetch | D3, INV-5 | Verified | Owner revokes the exposed pre-move token (and the Gate 10 classic PAT if live), each named by its register entry, after confirming other users; a commit is pushed after the revocation; agent reads Application status | live_runtime | Owner's statement recorded verbatim with the revocation time and the settings of the current token (repository, permissions, expiry); 28 of 28 Synced at a revision from the commit pushed after the revocation, with `status.reconciledAt` later than the revocation time; no repo fetch error in Application conditions. The role's validator is cited only for what it checks (not classic, can read, cannot write refs) | `docs/evidence/unit-3/repo-auth-<UTC stamp>/` | Credential change | `PENDING` |
| EG4 | Closure record is complete, current and reviewed | D4 | Verified | Re-read projects, health customization and sync windows after D2; Tier 2 review of the closure record | static | Re-read: project `default` disabled, `veridex` destinations exact, `readonly` role present, the health customization key present, no sync windows (OD-1); evidence table links EG1 to EG3 and the AR-1 and AD-1 results; residual risks each have an owner and an owner-set expiry date; independent review recorded with no open important findings | `docs/evidence/unit-3/closure.md` | Any change to EG1 to EG3 | `PENDING` |

## 14. Rollback

### 14.1 Triggers and Authority

Abort or revert on any of: an Application not Synced after a change and not recovering within 10 minutes, a component not Ready 5 minutes after the Ansible run, an unexpected spec difference in EG2. The owner authorizes any rerun.

### 14.2 Application and GitOps Reversal

D1: revert the commit; Argo CD removes the retry blocks. D2: rollback means reverting the render change so the checksum-verified upstream manifest is applied again with its tags, then the owner reruns the role. This is a second control-plane restart and needs the owner's valid token exported at that time. A tag may resolve to a different digest by then. The pre-change specs and running image IDs are recorded in the evidence before the run.

### 14.3 Database and Data Handling

Not applicable: the control plane keeps no durable state beyond Redis cache and the API server.

### 14.4 Event, Workflow, and Object Handling

Not applicable.

### 14.5 Rollback Verification

28 of 28 Applications Synced and Healthy; images and `root` spec equal to the pre-change capture.

## 15. Residual Risks and Deferred Work

| Risk/work | Severity | Temporary control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |
| Repo-server is a single replica with no PodDisruptionBudget; Redis is single replica (OD-2) | Medium | Argo CD recovers on restart (drill); `ArgoCDControllerDown` covers the controller only | Platform Engineering | 2026-12-31 (OD-4) | `AH-1` (not written) |
| Hung controller untested; no liveness probe (OD-3) | Medium | None; stopped-controller alert exists | Platform Engineering | 2026-12-31 (OD-4) | `AH-1` |
| `ArgoCDControllerDown` firing and delivery not shown; P1 is logged only (OD-3) | Medium | Unit tests and a live load check | Platform Engineering | 2026-12-31 (OD-4) | `AD-2` (not written) |
| No sync windows by decision (OD-1) | Low | Revisit trigger: second operator or tenant-facing production workload | Owner | Trigger-based; review 2027-03-31 (OD-4) | Not applicable |
| Reconciled is exempt for the control plane (Ansible-owned) | Low | Owner confirmation 2026-10-09 | Owner | Not applicable | Not applicable |
| The Cilium probe misclassification is not shown fixed; compensating policy `argocd-allow-health-probes` remains | Medium | Policy is live | Cilium owner | 2026-12-31 (OD-4) | Separate Cilium work |
| The image change restarts all Argo CD workloads at once; rollback is a second restart | Medium | Rollback in section 14; explicit authorization; low utilization | Operator | Each run | This plan |
| The exposed pre-move token (owner `caribrefresh-source`) stays valid until revoked or until it expires on 2026-12-14; it no longer backs Argo CD | Medium | Owner-accepted risk (incident record, now stale) | Owner | 2026-11-07 for revocation; hard stop 2026-12-14 (OD-4) | D3 |
| The current Argo CD repository token expires on 2026-12-24; Argo CD stops syncing then | High | None | Owner | Rotate before 2026-12-15 | A separate token-rotation task |
| The Gate 10 broad classic PAT: revocation status unknown | Medium | Owner states its status | Owner | 2026-11-07 | D3 |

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
