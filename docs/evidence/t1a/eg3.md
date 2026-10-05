# T1a EG3: the lifecycle workflows are correct and replay-safe

**Result: PASS (unit, integration).** Plan D4, D5. Code only: no worker
runs the lifecycle queue yet (D6).

| Check | Method | Result |
| --- | --- | --- |
| Offboarding order: export, suspend, deprovision, purge; deprovision no earlier than grace + 1 minute (simulated 30 days) | `TestOffboardingRunsInOrderAndWaitsTheGracePeriod` | PASS |
| A refused deprovision (tenant re-activated) is final: the run fails, the purge never runs, no retry | `TestOffboardingNeverPurgesAfterARefusedDeprovision` | PASS |
| Transient auth-service failures retry, then the run completes | `TestOffboardingRetriesTransientFailures` | PASS |
| Bad input (no tenant, no actor, grace missing or under 1 minute) fails before any effect | `TestOffboardingRefusesBadInputBeforeAnyEffect` | PASS |
| Provisioning v1: active tenant completes; inactive tenant fails once, final | `TestProvisioningV1` | PASS |
| Reconcile counts; no success recorded on failure | `TestReconcile` | PASS |
| Activities: exact routes, body fields, token re-read per call; final vs retryable statuses; only the problem title reaches errors (no detail, no token); oversize reply refused | `activities_test.go` | PASS |
| Workflow IDs pinned identically in auth-service and the worker | `TestWorkflowIDsMatchAuthService`, `TestLifecycleWorkflowIDsArePinned` | PASS |
| Recorded histories (offboarding, cancelled offboarding, provisioning, reconcile) replay | `TestReplayRecordedHistories` | PASS |
| auth-service: a same-state transition is a no-op (retry-safe), the grace period is not extended, every refusal holds; re-activation blocks the deprovision | `TestT1a_EnsureStateIsIdempotent_LivePostgres`, `TestT1a_ReactivationCancelsTheDeprovision_LivePostgres` | PASS locally on PostgreSQL 16; CI reruns them |

## Mutation checks (worker)

14 of 14 guards caught. The guards removed:
- a purge after a refused deprovision;
- no grace margin;
- no grace minimum;
- no actor check;
- 409 retried;
- the problem detail leaked;
- the token cached;
- an inactive tenant passing the guard;
- an already-started run counted as a failure;
- a failed start swallowed;
- a duplicate reuse policy;
- reconcile success recorded early;
- the lifecycle group without a token;
- plain http off-cluster.

## Limitations

- The auth-service integration tests ran locally against an existing
  test PostgreSQL container on port 15432 (`ds1-pg`, another session's).
  They added a few uniquely named test tenants there.
- The transition handler's 200-vs-201 mapping has no unit test.
