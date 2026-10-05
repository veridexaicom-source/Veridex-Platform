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
