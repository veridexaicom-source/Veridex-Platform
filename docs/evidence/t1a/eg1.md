# T1a EG1: auth-service's Temporal client is authorized, write only

**Result: PASS (integration).** Plan: `docs/Engineering Documents/t1a-tenant-lifecycle-plan.md` (D1, D2).
Not yet live: the client stays off (`TEMPORAL_HOST: ""`) until D7.

## Checks

| Check | Method | Result |
| --- | --- | --- |
| Temporal's real authorizer (server v1.31.2, rendered config) allows auth-service to start and describe workflows in `veridex` | `tests/temporal-authz/run.sh`, 6 new rows | PASS |
| It refuses auth-service: register or update a namespace, `gate14`, list namespaces | same | PASS (refused) |
| Lifecycle worker: poll, start, CreateSchedule and DescribeSchedule allowed; namespace admin, `gate14`, search attributes refused | same, 9 new rows | PASS |
| The new rows execute (not skipped) | one expectation flipped | the matrix fails, as it should |
| auth-service's role is not reachable through `POST /v1/workload/temporal-token` | `TestSelfIdentityIsNotServedByTheEndpoint` | PASS |
| The self token carries exactly `veridex:write`, lives at most 5m, is refused under the service's own audience | `TestSelfTemporalTokenCarriesWriteOnly` | PASS |
| The allowlist is exactly four workloads | `TestTemporalAllowlistIsExact` | PASS |
| TLS trusts only the frontend CA (an unrelated CA and a wrong server name are refused); no plaintext mode | `internal/temporalclient` tests, real handshakes | PASS |
| Token refreshed at half-life; a failed refresh rides on the cached token, never sends one within 10s of expiry | provider tests | PASS |
| A half-configured client stops the boot (no CA, blank names, reused audience) | `TestLoad_TemporalClient` | PASS |
| Offboarding input holds identifiers only; the reason goes to the audit chain; a second run is refused (409) | `tenant_workflow_start_test.go` | PASS |

## Limitations

- The matrix runs by hand (`run.sh`), not in CI, as in TA-3.
- Live proof is EG7 and EG8.
