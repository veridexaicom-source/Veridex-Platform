# T1a Tenant Lifecycle Plan

## Document Control

| Field | Value |
| --- | --- |
| Status | `ACTIVE`: D1-D12 live; EG1-EG5 and EG7-EG12 PASS, EG6 open (live network probes); see `docs/evidence/t1a/closure.md` (2026-10-06) |
| Owner | Platform |
| Created | 2026-10-05 |
| Last revised | 2026-10-05 |
| Target | netcup production cluster: namespaces `veridex-auth`, `veridex-workers`, `veridex-messaging`; Temporal namespace `veridex` |
| Governing decisions | `docs/Engineering Documents/temporal-nats-worker-scope.md` sections 2.1-2.5 (phase T1a); gate ledger O19, O21, O22, O28, O30, O31; owner decision 2026-10-05 "all three now" (build TenantProvisioning and its reconcile in T1a even though their first real step arrives with ingestion-service) |
| Supersedes | None |

# Phase TL-1: T1a tenant lifecycle

## 1. Objective

auth-service starts tenant lifecycle workflows on Temporal as an authorized
client, and a dedicated lifecycle worker runs them:

- **TenantOffboarding:** export, suspend, wait out the grace period,
  deprovision, purge.
- **TenantProvisioning:** a versioned list of provisioning steps. In v1 the
  list holds only a guard that the tenant exists and is active. The first
  real step, ingestion-service's default upload policy, arrives with
  ingestion-service.
- **TenantProvisioningReconcile:** hourly. It starts provisioning for any
  active tenant that has no successful run.

Every call is authenticated and authorized, and no step is repeated with a
second effect.

## 2. Preconditions and Dependencies

- Temporal client authentication and authorizer: **Verified** (plan closed;
  `docs/evidence/temporal-auth/closure.md`). It includes TM-11 and TM-12
  (2026-10-05).
- T0 (heartbeat worker, EG1-EG12): **Verified** 2026-10-05
  (`docs/evidence/unit-66/t0-closure-2026-10-05.md`).
- Gate 35 tenant model: decided (O30). Tenant ID in every workflow ID and
  input; one namespace, `veridex`.
- `veridex-messaging` policies enforced (O19): **Verified** 2026-10-03.
- Temporal namespace `veridex` with 30-day retention: **Running**
  (`kubernetes/applications/temporal-workers/namespace-job.yaml`).
- TM-13 (no rate limits) is accepted until the first production tenant
  (O31). T1a creates no production tenant.

## 3. Scope

### 3.1 In Scope

In: D1-D12. Out: section 3.2.


- **auth-service as a Temporal client:**
  - TLS to the frontend, with an in-process workload token (role
    `veridex:write`);
  - a lazy client, so a Temporal outage at boot does not disable it until
    restart;
  - names fixed to `veridex` and `temporal-worker-lifecycle` (scope
    section 2.2).
- **A lifecycle worker**, a second Deployment of the `temporal-worker` image
  on queue `temporal-worker-lifecycle`, with its own ServiceAccount, role and
  egress.
- **The three workflows and their activities.**
- **auth-service's tenant lifecycle routes:** authenticated by the lifecycle
  worker's workload identity instead of the shared internal API key.
- **The reconcile's hourly schedule.**
- **Supporting work:** network policies, alerts, runbook, tests and drills.

### 3.2 Out of Scope

- ingestion-service's upload-policy provisioning step. It is added with
  ingestion-service (its plan), as provisioning v2.
- Delivering the offboarding export to the tenant. Today the export
  computes only a checksum (section 15).
- The `TenantId` search attribute. Tenant ID is carried in the workflow ID
  and input. The attribute is needed first in T3 (scope Example 4).
- CryptoErase (T1b), intake sweeps (T2), payload encryption (TM-15), and
  rate limits (TM-13).

### 3.3 Prohibited Shortcuts

- Running lifecycle workflows on the heartbeat worker, or giving it auth-service
  egress (it keeps T0's minimal reach).
- Giving the lifecycle worker the shared `INTERNAL_SERVICE_API_KEY`. That key
  opens every `/internal/v1` route, including gate, MFA and audit.
- Putting free text (the offboarding `reason`) or personal data into
  workflow input or history.
- Proving the purge path only on a real tenant, or shortening the grace
  period for non-test tenants to make a drill finish.
- Hand-applying manifests, or `kubectl exec` writes, as evidence.

## 4. Processes Activated

| Process | Owner | Trigger | Inputs | Outputs | Failure destination | Change |
| --- | --- | --- | --- | --- | --- | --- |
| Offboard request | auth-service | `POST /v1/admin/tenants/{id}/offboard` (admin) | tenant ID, actor ID; reason stored in audit only | `202` + workflow ID `tenant-offboard-<tenant>` | `503` if Temporal is unreachable; the admin retries | `MODIFIED` |
| TenantOffboardingWorkflow | lifecycle worker | started by auth-service | `{tenant_id, requested_by, grace_period}` | export checksum, purge count | activity retries; then the workflow fails, alerts, and an operator restarts it (deterministic ID) | `MIGRATED` |
| Provision on create | auth-service | `POST /v1/admin/tenants` commits | tenant ID | workflow `tenant-provision-v1-<tenant>` | best effort; the reconcile is the backstop | `MODIFIED` |
| TenantProvisioningWorkflow | lifecycle worker | auth-service, or the reconcile | `{tenant_id}` | steps of version v1 done | activity retries; then fails, and the reconcile restarts it | `MIGRATED` |
| TenantProvisioningReconcile | lifecycle worker | Temporal Schedule, hourly | active tenant IDs | count started | the next hourly run | `NEW` |

## 5. Invariants

1. **Every Temporal call carries a valid token** for exactly one allowlisted
   identity: auth-service `veridex-auth/auth-service`, and the worker
   `veridex-workers/temporal-worker-lifecycle`. Each has `veridex:write`, and
   neither has `admin`.
2. **The lifecycle routes accept only the lifecycle worker's workload
   identity.** The shared internal key, the heartbeat worker and every other
   identity are refused.
3. **One effect per tenant and workflow.** IDs are deterministic
   (`tenant-offboard-<tenant>`, `tenant-provision-v<N>-<tenant>`). A repeated
   start never creates a second run, and every activity is idempotent.
4. **No tenant is purged before its grace period ends.** auth-service refuses
   the `deprovisioned` transition early (state machine). The workflow sleeps
   grace + 1 minute.
5. **Workflow history holds identifiers only:** tenant IDs, user IDs and
   counts. Never a reason, name or e-mail.
6. **A worker deploy never breaks a running workflow.** Changes go behind
   `workflow.GetVersion`, and replay tests use recorded histories.
7. **Every change reverses through Git**, except a completed purge, which is
   irreversible by design (section 14.3).

## 6. Deliverables

| ID | Deliverable | Type | Owner | Repository path | Depends on |
| --- | --- | --- | --- | --- | --- |
| D1 | Temporal roles (`veridex:write`): an allowlist entry for `veridex-workers/temporal-worker-lifecycle`; auth-service's own role minted in-process and kept OUT of the allowlist the token endpoint serves (so no projected token can obtain it over HTTP); authorizer matrix rows | code/test | Platform | `services/auth-service/internal/service/temporal_token.go`, `tests/temporal-authz/` | None |
| D2 | auth-service Temporal client: TLS with the frontend CA, an in-process token provider (refresh at half-life), a lazy client, names `veridex` and `temporal-worker-lifecycle`; offboard input without `reason` (kept in audit); provisioning ID `tenant-provision-v1-<tenant>` | code/test | Platform | `services/auth-service/cmd/server/main.go`, `internal/temporalclient/` (new), `internal/handler/admin_tenant*.go` | D1 |
| D3 | Lifecycle routes (`/internal/v1/tenants/{id}/export`, `/transitions`, `/purge`, `/tenants/active-ids`) behind a workload-identity check that admits only the lifecycle worker; shared key refused on the three write routes | code/test | Platform | `services/auth-service/internal/router/router.go`, `internal/middleware/` | None |
| D4 | Lifecycle package: three workflows, activities (HTTP to auth-service with the projected token; `EnsureProvisioningStarted` through the worker's client), queue `temporal-worker-lifecycle`, queue-group selection in `cmd/worker` | code/test | Platform | `services/temporal-worker/internal/lifecycle/` (new), `internal/queues/`, `cmd/worker/` | D3 |
| D5 | Replay and integration tests: Temporal test suite with time skipping (full offboarding including purge), duplicate starts, a failed start picked up by the reconcile, a killed activity, v1 to v2 replay | test | Platform | `services/temporal-worker/internal/lifecycle/*_test.go` | D4 |
| D6 | Lifecycle worker manifests: Deployment (image by digest, 2 replicas, Pod Security restricted), ServiceAccount, PDB, projected token (audience `veridex-auth`), auth-service CA, Temporal CA; EG5 lint and schema check cover them | manifest | Platform | `kubernetes/applications/temporal-workers/lifecycle-*.yaml` | D4 |
| D7 | auth-service client manifests: env, frontend CA ConfigMap in `veridex-auth` | manifest | Platform | `kubernetes/applications/auth-service/` | D2 |
| D8 | Network policies: worker to auth-service 8080 and frontend 7233; auth-service to frontend 7233; frontend ingress from `veridex-auth` (pod label `app.kubernetes.io/name: auth-service`) and from the lifecycle worker (pod label). Each rule names the namespace and the pod label | manifest | Security | `kubernetes/cluster/workers-safeguards/`, `auth-safeguards/`, `wave6-safeguards/veridex-messaging-netpol-20-temporal.yaml` | D6, D7 |
| D9 | Reconcile schedule: a Temporal Schedule `tenant-provisioning-reconcile`, hourly, overlap `SKIP`, created idempotently at worker start | code | Platform | `services/temporal-worker/internal/lifecycle/schedule.go` | D4 |
| D10 | Alerts: lifecycle worker down; a workflow failed, timed out or was terminated (offboarding P2, provisioning P3, from Temporal Server's outcome counters); reconcile not completed in 2 hours, or never since start (P3); vmalert unit tests. ("Offboarding open past grace + 1 day" has no metric; it is a runbook check instead.) | manifest/test | Operations | `kubernetes/infrastructure/monitoring/vmalert-deployment.yaml`, `tests/vmalert/` | D6 |
| D11 | Runbook: start, inspect and restart a lifecycle workflow; a stuck offboarding; adding provisioning step v2; rollback | runbook | Platform | `docs/runbooks/temporal-tenant-lifecycle.md` | D9, D10 |
| D12 | Live drills and evidence (EG7-EG12) | evidence | Platform | `docs/evidence/t1a/` | D8, D11 |

## 7. Capability Maturity

Every material capability must be evaluated against all six cumulative states:

- **Specified:** present in the architecture.
- **Coded:** substantive source exists.
- **Declared:** GitOps manifests exist and are reachable from a parent application.
- **Reconciled:** an Argo CD `Application` exists in the target cluster.
- **Running:** desired workloads are available and Services have ready EndpointSlices.
- **Verified:** the unit-specific functional and failure tests pass with retained evidence.

### 7.1 Specified

This plan, plus scope sections 2.1-2.5. The acceptance criteria are the exit
gates in section 13.

### 7.2 Coded

- auth-service already starts both workflows. The client is plain: no TLS, no
  token, names `dip` and `standard_default`
  (`cmd/server/main.go:331`, VERIFIED). Against the live authorizer it
  would be refused, so it counts as Coded only in part.
- The internal tenant routes exist behind the shared key (VERIFIED,
  `router.go:145-147`).
- No workflow code exists here; the reference repo has it, read-only.

### 7.3 Declared

- auth-service: Application `auth-service`.
- The lifecycle worker: Application `temporal-workers`.
- Policies: their safeguard Applications.

All are reachable from the app-of-apps.

### 7.4 Reconciled

Recorded per PR: Application, revision, Synced/Healthy and time.

### 7.5 Running

- Lifecycle worker: 2/2 ready and polling `temporal-worker-lifecycle`.
- auth-service: its client connected; a start succeeds.

### 7.6 Verified

Exit gates EG1-EG12, with evidence in `docs/evidence/t1a/`.

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required state | Evidence |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- | --- |
| auth-service Temporal client (TLS + token) | Yes | No | No | No | No | No | `Verified` | EG1, EG7 |
| Lifecycle route authentication (workload identity) | Yes | No | No | No | No | No | `Verified` | EG2, EG8 |
| TenantOffboardingWorkflow | Yes | No | No | No | No | No | `Verified` | EG3, EG4, EG10 |
| TenantProvisioningWorkflow (v1 guard only) | Yes | No | No | No | No | No | `Verified` | EG3, EG9 |
| TenantProvisioningReconcile (hourly) | Yes | No | No | No | No | No | `Verified` | EG4, EG9 |
| Lifecycle worker deployment | Yes | No | No | No | No | No | `Verified` | EG5, EG7 |
| Network paths (least privilege) | Yes | No | No | No | No | No | `Verified` | EG6, EG8 |
| Alerts and runbook | Yes | No | No | No | No | No | `Verified` | EG11 |
| Rollback | Yes | No | No | No | No | No | `Verified` | EG12 |

## 8. Technical Detail

### 8.1 Architecture and Ownership

- **auth-service** owns tenant state and starts the workflows (scope rule 7).
  It never runs a worker.
- **Lifecycle worker:** the `temporal-worker` image, started with
  `WORKER_QUEUE_GROUP=lifecycle`. It is a second Deployment, so the
  heartbeat worker keeps T0's reach (Temporal only).
- **Activities call auth-service over HTTP** with the worker's projected
  ServiceAccount token (audience `veridex-auth`). auth-service already
  verifies those tokens for the Temporal token endpoint
  (`internal/workloadidentity`).

**Rejected alternatives:**
- The shared internal key: too broad (prohibited, section 3.3).
- One worker for all queues: it would give the heartbeat worker auth-service
  egress.
- A NATS-triggered start: scope rule 7.
- `CronSchedule`: legacy. A Schedule is visible, pausable and supports
  overlap control.

**Decision moved forward:** scope section 2.3 said the cron-versus-Schedule
choice would be made in T2, before the first scheduled workflow. The
reconcile is now that first scheduled workflow, so the choice is made here
(D9). It needs the owner's approval with this plan.

### 8.2 State and Data Model

- Tenant states are auth-service's existing state machine (`active`,
  `suspended`, `deprovisioned`), with atomic transitions (`TransitionAtomic`,
  VERIFIED).
- No schema change.
- **Purge** anonymizes every user of the tenant (`PurgeTenantUsers`,
  VERIFIED); it is irreversible.
- **Grace period** is `TENANT_SUSPENSION_GRACE_PERIOD`, default 720h
  (VERIFIED). An offboarding run stays open about 30 days. Namespace
  retention (30 days) applies only after a run closes.
- Whether the internal tenant routes run under an RLS tenant binding or
  unscoped is UNKNOWN. It is checked in D3, and the `AuthDatabaseUnscopedQuery`
  alert must stay quiet for them (EG8).

### 8.3 API and Event Contracts

- **Workflow inputs (JSON, field names fixed):**
  - `TenantOffboardingInput{tenant_id, requested_by, grace_period}`. `reason`
    is removed; it goes to the audit log.
  - `TenantProvisioningInput{tenant_id}`.
- auth-service duplicates these types on purpose (separate modules). A test
  in each module pins the JSON shape and the ID functions.
- **Provisioning version:** `v1` = [guard]. Adding a step bumps it to `v2`.
  The ID then changes, so the reconcile provisions every tenant again under
  v2. Steps must be idempotent upserts.
- **No events.** T1a publishes nothing to NATS.

### 8.4 Transactions, Idempotency, and Ordering

- **Starts:**
  - auth-service starts after its commit.
  - Offboarding: a duplicate start returns `WorkflowExecutionAlreadyStarted`,
    which is reported as `409`.
  - Provisioning uses `ALLOW_DUPLICATE_FAILED_ONLY`, so a failed run can be
    restarted by the reconcile.
- **Activities are idempotent:**
  - export is read-only;
  - a transition to the current state is a no-op (verified in D3 tests, or
    made so);
  - purge re-anonymizes already-anonymized users harmlessly.
- **The reconcile** lists active tenants, then calls
  `EnsureProvisioningStarted` per tenant. That activity treats
  "already started" as done.

### 8.5 Runtime and Capacity Model

- **Lifecycle worker:** 2 replicas, about 50m CPU and 64Mi (the heartbeat
  worker's measured size), capped by limits.
- **Load:** tenant counts are single digits. The reconcile sends about one
  page of IDs per hour.
- **auth-service:** 2-5 replicas (HPA), each with one lazy client and one
  cached token.

## 9. Failure Model

| Failure | Durable state | Caller result | Retry/recovery owner | Reconciliation | Alert threshold |
| --- | --- | --- | --- | --- | --- |
| Temporal unreachable at offboard request | tenant unchanged | `503` | admin retries | none needed | existing Temporal alerts |
| Temporal unreachable at tenant create | tenant row committed | `201`; start skipped and logged | reconcile | hourly | reconcile-not-completed (2h) |
| auth-service down during an activity | workflow state in Temporal | n/a | activity retry (5 attempts, backoff), then workflow failure | operator restart by deterministic ID | workflow-failed |
| Worker killed mid-activity | activity retried on another replica | n/a | Temporal | idempotent activity | none (EG10 proves one effect) |
| Worker deploy during the 30-day sleep | timer in Temporal | n/a | replay on the new worker | `GetVersion` | replay tests (CI) |
| Token mint failure (auth-service or worker) | none | calls refused until refresh | provider retry every 5s | automatic | existing refresh-failure alerts |
| Early `deprovisioned` transition | refused by auth-service | activity error | workflow (it never asks early) | n/a | workflow-failed |
| Schedule missing or paused | none | reconcile stops | worker re-creates it at start | idempotent create | reconcile-not-completed (2h) |

## 10. Observability and SLOs

| SLI | SLO/threshold | Measurement | Alert | Dashboard |
| --- | --- | --- | --- | --- |
| Lifecycle worker up | 2/2 | `up{job="temporal-worker-lifecycle"}` | down 5m: P2 | Temporal |
| Workflow failures | 0 | Temporal SDK `temporal_workflow_failed` by type | offboarding P2, provisioning P3 | Temporal |
| Reconcile freshness | completed within 2h | worker metric `veridex_tenant_reconcile_last_success_timestamp_seconds` | over 2h: P3 | Temporal |
| Stuck offboarding | closed by grace + 1 day | worker gauge of open offboarding runs past their deadline | over 0: P2 | Temporal |
| Refused calls | 0 | `service_errors_unauthorized` (existing) | existing TemporalAuthorizationDenied | Temporal |

## 11. Security and Privacy

- **Authentication and authorization:**
  - Temporal: each identity is on the allowlist with `veridex:write` only.
  - Negative tests: either identity calling an admin API (namespace
    register) is refused; the heartbeat identity on the lifecycle routes is
    refused; the shared key on the purge route is refused; a non-admin user
    calling the offboard endpoint is refused.
- **Tenant isolation:**
  - Workflows act on one tenant ID each.
  - Purge filters by tenant (`UserFilter{TenantID}`). EG8 attempts a purge
    of tenant B carrying tenant A's workflow and expects only B to be
    affected, by design.
  - Temporal is not an isolation boundary (tenant isolation model).
- **Network:** each path names its namespace and pod label (D8). An
  unlabelled pod in the same namespace is refused (EG6).
- **Secrets:** no new secret. Projected tokens (1 hour, kubelet-rotated) and
  the existing signing key.
- **Data and PII:**
  - Workflow history carries identifiers only (invariant 5).
  - The offboarding `reason` moves to the audit log.
  - The export checksum is a hash, not data.
- **Abuse:** offboarding is admin-only, and one run per tenant. TM-13
  remains accepted.
- **Audit:** every start and transition is audit-logged by auth-service
  (existing chain).

## 12. Migration and Compatibility

- **Current to target:** today auth-service's client is configured but
  disabled (`TEMPORAL_HOST: ""`, VERIFIED in `kubernetes/applications/auth-service/configmap.yaml`). Enabling it is
  new behavior, so no running workflow exists to migrate.
- **Database:** no change.
- **Mixed versions:** auth-service and the worker deploy separately. The
  worker ships first (D6 before D7). An auth-service start before the worker
  is live waits on the queue; it does not fail.
- **Compatibility:** pinned JSON-shape tests on both sides.
- **Backfill:** the first reconcile provisions every existing active tenant
  under v1.
- **Point of no return:** a purge. Drills purge only test tenants.

## 13. Exit Gates

| ID | Assertion | Method/command | Proof class | Pass threshold | Evidence |
| --- | --- | --- | --- | --- | --- |
| EG1 | auth-service's client sends a valid token over TLS and is authorized; it holds no admin role | unit tests + `tests/temporal-authz` matrix rows | integration | all pass; admin calls refused | D1, D2; `docs/evidence/t1a/eg1.md` |
| EG2 | Only the lifecycle worker identity reaches the lifecycle routes | handler tests with real verifier and forged, expired, wrong-audience and other-SA tokens, plus the shared key | integration | only the right SA passes | D3; `docs/evidence/t1a/eg2.md` |
| EG3 | Workflows are correct and replay-safe | time-skipping test suite (full offboarding including purge, provisioning v1), replay of recorded histories | unit | all pass in CI | D4, D5; `docs/evidence/t1a/eg3.md` |
| EG4 | One effect per tenant | duplicate starts; failed start picked up by the reconcile; killed activity | integration | one run; one effect | D5, D9; `docs/evidence/t1a/eg4.md` |
| EG5 | Manifests pass the worker lint and the k3s schema check | `lint-temporal-workers-manifests.py`, `test-temporal-workers-schema.sh` (CI, required) | isolated_runtime | pass | D6; CI run |
| EG6 | Network paths are least privilege | live probes from labelled and unlabelled pods to auth-service 8080 and frontend 7233 | live_runtime | only labelled pods connect | D8; `docs/evidence/t1a/eg6.md` |
| EG7 | Both clients connected and authorized live | worker polling; auth-service start succeeds; 0 refused calls | live_runtime | 30-minute watch clean | D6, D7; `docs/evidence/t1a/eg7.md` |
| EG8 | Adversarial live checks | shared key on purge; heartbeat SA on lifecycle routes; admin API with either token; no `AuthDatabaseUnscopedQuery` from lifecycle routes | live_runtime | all refused or quiet | D3, D8; `docs/evidence/t1a/eg8.md` |
| EG9 | Provisioning works live | create test tenant: workflow completes; block the start and wait for the reconcile to backfill it | live_runtime | both complete | D9; `docs/evidence/t1a/eg9.md` |
| EG10 | Offboarding works live on a test tenant | offboard a test tenant: export and suspend run, the timer is set; the purge path is proven in EG3; a worker restart during the sleep keeps the run | live_runtime | run reaches the timer and survives the restart | D4; `docs/evidence/t1a/eg10.md` |
| EG11 | Alerts fire and the runbook works | vmalert unit tests; a deliberately failed provisioning run raises the alert | live_runtime | alert fires and clears | D10, D11; `docs/evidence/t1a/eg11.md` |
| EG12 | Rollback works | revert D7 (client off): the offboard endpoint returns `503`, creates still succeed; restore | live_runtime | as stated, no drift | D7, D12; `docs/evidence/t1a/eg12.md` |

## 14. Rollback

### 14.1 Triggers and Authority

- **Triggers:**
  - any refused call from a T1a identity;
  - a wrong-tenant effect;
  - a worker crash loop;
  - a failed exit gate.
- **Authority:** the owner (CLAUDE.md section 12: auth). An emergency follows
  section 4.

### 14.2 Application and GitOps Reversal

Revert the PRs in reverse order. Each is independent:
1. Policies (D8).
2. auth-service client (D7). The offboard endpoint returns `503`, and creates
   still succeed.
3. Worker (D6). Runs pause on the queue.
4. Routes (D3). Before reverting D3, revert the worker first, or its
   activities fail.

### 14.3 Database and Data Handling

- No schema change.
- A completed purge cannot be rolled back. Drills use test tenants only, and
  the 30-day grace period is the protection for real tenants.

### 14.4 Event, Workflow, and Object Handling

- **Open offboarding runs** survive a worker revert. They wait on their
  timer or the queue and resume when a worker returns.
- **To stop one:** cancel it by ID (runbook). Cancelling never purges.
- **Provisioning runs** are idempotent and can be dropped.

### 14.5 Rollback Verification

EG12, plus the following after any revert:
- Argo Synced/Healthy;
- 0 refused calls;
- no unexpected tenant-state transitions in the audit log.

## 15. Residual Risks and Deferred Work

| Risk/work | Severity | Temporary control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |
| Offboarding export computes a checksum only; the data is not delivered | Medium | No production tenant; owner informed | Platform | Before the first production offboarding | Export delivery (MinIO) |
| Provisioning v1 does no real provisioning | Low | Owner decision 2026-10-05 | Platform | ingestion-service build | ingestion-service plan (v2 step) |
| Purge is irreversible | High | Admin-only start, 30-day grace, test tenants only in drills | Platform | Permanent by design | N/A |
| No `TenantId` search attribute | Low | Tenant ID in the workflow ID | Platform | T3 | T3 |
| Workload tokens are bearer credentials inside the cluster | Medium | 1-hour projected tokens, network policy, allowlist | Security | Client mTLS decision | Later |
| TM-13 rate limits | Medium | O31 | Platform | First production tenant | O31 |

## 16. Evidence Manifest

| Evidence | D/EG | Proof class | Commit | Image digest | Target identity | UTC window | Result |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `docs/evidence/t1a/closure.md` and the per-gate files | D1-D12 / EG1-EG12 | as per gate | per PR (#478-#535) | auth-service `75824e6c`; worker `359dff69` | netcup production (kube-system UID d7d8a462-…) | 2026-10-05 to 2026-10-06 | `PARTIAL`: EG6 open |
