# T1a EG4: one effect per tenant

**Result: PASS (integration, Temporal dev server v1.9.1).** Plan D5, D9.
`TestIntegrationTenantLifecycle` (CI runs it with the other integration tests).

| Check | Result |
| --- | --- |
| A second offboarding start while one runs, and after it completed, is refused (AlreadyStarted) | PASS |
| The purge's reply is lost after it committed: the activity retries (2 calls), 3 users anonymized once, the run completes | PASS |
| Re-activation during the grace period: no deprovision, no purge call, tenant stays active | PASS |
| A provisioning run that failed (tenant not active yet) is restarted by the reconcile once the tenant is active | PASS |
| A tenant that never had a start is backfilled by the reconcile | PASS |
| A second reconcile starts nothing (all existing) | PASS |
| The hourly Schedule is created once (second ensure: no-op), interval 1h, overlap SKIP, queue `temporal-worker-lifecycle` | PASS |

Grace periods run in seconds here (test bounds); the 30-day case is EG3's
simulated-time test.

## Live finding (2026-10-06): the System tenant

The first live reconcile (`tenant-provisioning-reconcile-2026-10-06T05:00:00Z`,
Completed) started three provisioning runs:
- `…104250` and `…104260` completed.
- `00000000-0000-0000-0000-000000000000` failed.

That ID is the **System tenant**: migration 004 seeds it with the nil UUID,
and auth-service lists it as active. The workflow refuses the nil ID as "no
tenant" before any call, so nothing was touched.

Being failed, the run would have been started again every hour
(`ALLOW_DUPLICATE_FAILED_ONLY`).

Fix:
- The reconcile's start activity skips the System tenant. This changes no
  workflow command, so the recorded histories still replay.
- auth-service refuses to offboard it (400 `system-tenant`).
- The integration test now lists the System tenant and checks that no run
  is ever started for it.
- Both guards are mutation-checked.

Observed in the Temporal web UI by the owner, read-only; the failed run stays
in history.
