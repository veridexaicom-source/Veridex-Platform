# Runbook: tenant lifecycle on Temporal (T1a)

Plan: `docs/Engineering Documents/t1a-tenant-lifecycle-plan.md`. Code:
`services/temporal-worker/internal/lifecycle` (worker),
`services/auth-service` (starter).

## What runs

| Thing | Where | Started by |
| --- | --- | --- |
| `TenantOffboardingWorkflow`, ID `tenant-offboard-<tenant>` | Deployment `temporal-worker-lifecycle` (`veridex-workers`), queue `temporal-worker-lifecycle`, namespace `veridex` | `POST /v1/admin/tenants/{id}/offboard` (superadmin) |
| `TenantProvisioningWorkflow`, ID `tenant-provision-v1-<tenant>` | same | tenant create, at once; and the reconcile |
| `TenantProvisioningReconcileWorkflow` | same | Schedule `tenant-provisioning-reconcile`, hourly, overlap SKIP |

- **Offboarding** exports the tenant and suspends it. It then sleeps for the
  grace period (`TENANT_SUSPENSION_GRACE_PERIOD`, 30 days) plus 1 minute,
  deprovisions the tenant, and purges (anonymizes) its users.
- **The purge runs only after auth-service accepts the deprovision.**
- **Provisioning v1** is a guard step only: the tenant must be active.
- **The System tenant** (nil UUID) is never provisioned or offboarded.

## Inspect

- **A run:** Temporal web UI, namespace `veridex`, search the workflow ID.
- **The tenant's state:** `GET /v1/admin/tenants/{id}/transitions`
  (superadmin), or
  `scripts/Invoke-T1aLifecycleDrill.ps1 -Step Status -TenantId <id>`.
- **Reconcile freshness:**
  `veridex_tenant_reconcile_last_success_timestamp_seconds`, job
  `temporal-worker-lifecycle`.

## Cancel an offboarding

Re-activate the tenant before its grace period ends:
`POST /v1/admin/tenants/{id}/transitions {"to_state":"active"}`.

- When the timer fires, auth-service refuses the deprovision (409). The run
  fails before the purge, and nothing is deleted.
- **TenantOffboardingFailed** fires then. That is expected; confirm the
  tenant's last transition is `active`.
- A failed run may be started again: offboard again when needed.

**Never terminate a run to cancel it.** Terminating leaves the tenant
suspended, with no run left to finish the offboarding or to undo it.
Re-activate instead.

## Alerts

| Alert | Severity | Meaning | Do |
| --- | --- | --- | --- |
| TemporalLifecycleWorkerDown | P2 | No lifecycle worker scraped for 5m | `kubectl -n veridex-workers get deploy temporal-worker-lifecycle`, then the pods' logs. Runs wait on their queue; nothing is lost. |
| TenantOffboardingFailed | P2 | An offboarding failed, timed out or was terminated | Read the run's failure in the UI. A 409 on `deprovisioned` means it was cancelled by re-activation (expected). Any other cause: fix it, then offboard again. |
| TenantProvisioningFailed | P3 | A provisioning or reconcile run failed | Read the failure. `TenantNotActive` means the tenant is not active: expected for a deleted or suspended tenant. The reconcile retries hourly. |
| TenantReconcileStale | P3 | No reconcile has completed for over 2 hours | Check the Schedule exists and is not paused (UI, Schedules). Check the last reconcile run's failure. |
| TenantReconcileNeverSucceeded | P3 | No reconcile has completed since the workers started, for 2 hours | As above. |

Failures that emit no alert:
- A run stuck *before* its timer cannot happen. The timer lives on the
  Temporal server.
- An offboarding that never resumes after its timer (a Temporal fault)
  shows as no `deprovisioned` transition after the grace end. Check
  suspended tenants' grace ends with `-Step Status`.

## Change the Schedule

The workers create `tenant-provisioning-reconcile` when it is missing and
never change an existing one. To pause or delete it, use the Temporal UI or
CLI with an admin token, run as a one-off Job added through Git (the method of the
TA-3 drills, `docs/evidence/temporal-auth/ta3-authorizer-eg4-2026-10-04.md`),
since no operator holds
a Temporal admin role. A deleted Schedule is re-created within 10 minutes by
a running worker, so stop the workers first to remove it for good.

## Add a provisioning step (v2)

1. Add the idempotent step to `provisioningSteps`.
2. Bump `ProvisioningVersion` in **both** `lifecycle/workflows.go` and
   auth-service's `TenantProvisioningVersion`, with their pinned ID tests.
3. Record a new history (`UPDATE_HISTORY=1`, a new revision).

Every active tenant then gets a v2 run from the next reconcile.

## Restart the workers

Change the `veridex.io/restart` annotation in
`kubernetes/applications/temporal-workers/lifecycle-deployment.yaml` (Git).
Sleeping runs are unaffected: they live on the Temporal server, and replay
safety is tested in CI.

## Roll back

| What | How | Effect |
| --- | --- | --- |
| auth-service's client | `TEMPORAL_HOST: ""` in `kubernetes/applications/auth-service/configmap.yaml` | Offboard answers 503. Tenant create still succeeds; the reconcile provisions it. Open runs continue. |
| The lifecycle worker | Revert its Deployment | Runs wait on the queue and resume when a worker returns. Remove the Schedule as above, or leave it (its runs wait too). |
| A purge | Not reversible | The 30-day grace period and re-activation are the protection. |
