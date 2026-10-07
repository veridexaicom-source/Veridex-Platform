# T1a tenant lifecycle: closure record (2026-10-06)

**Result: COMPLETE. Built and verified live, all 12 exit gates PASS**
(EG6 closed at 2026-10-06 23:39Z by live probes, `eg6.md`). All 12
deliverables are live.

Plan: `docs/Engineering Documents/t1a-tenant-lifecycle-plan.md`.

Live at 20:46Z:
- auth-service `75824e6c`, with its Temporal client on;
- both workers `359dff69`;
- monitoring at `505084a`.

## Exit gates

| Gate | Result | Proof class | Evidence |
| --- | --- | --- | --- |
| EG1 auth-service's client authorized, write only | PASS | integration | `eg1.md`; authorizer matrix |
| EG2 only the lifecycle worker reaches the lifecycle routes | PASS | integration | `eg2.md` |
| EG3 workflows correct and replay-safe | PASS | unit | `eg3.md`; 4 recorded histories |
| EG4 one effect per tenant | PASS | integration | `eg4.md` (dev server); live finding: the System tenant, fixed by #499 |
| EG5 manifests pass the worker lint and the k3s schema check | PASS | isolated_runtime | CI on #492 |
| EG6 network paths are least privilege | PASS | live_runtime | `eg6.md`: 14/14 PostSync probe checks at `9da82be`. The lifecycle worker reaches only the frontend 7233 and auth-service 8080 (refused: internal frontend 7236, 7243, web, NATS, auth PostgreSQL and Redis, the Kubernetes API, the internet); an unlabelled pod reaches neither |
| EG7 both clients connected and authorized live | PASS | live_runtime | drill L5/L7 (auth-service started the run; the worker suspended the tenant); 0 Temporal refusals |
| EG8 adversarial live checks | PASS | live_runtime | drill L3 (a superadmin user token and no credential get 401 on export, transitions and purge) and L4 (System tenant 400). The shared internal key is tried in tests only |
| EG9 provisioning works live | PASS | live_runtime | drill L1/L2; hourly reconciles since 2026-10-06 05:00Z |
| EG10 offboarding works live, up to the timer | PASS | live_runtime | drill L5-L7: run `tenant-offboard-988a5ffb…`, suspended, grace ends 2026-11-05T13:45:44Z; step 3: workers rolled mid-wait, reconcile ran on the new pods |
| EG11 alerts fire and the runbook exists | PASS | integration + live_runtime | vmalert-tool tests; live, TenantProvisioningFailed fired on real failures and cleared; runbook `docs/runbooks/temporal-tenant-lifecycle.md` |
| EG12 rollback works | PASS | live_runtime | step 4: client off gave 503 `temporal-unavailable`, state unchanged (`drill-clientoff-20261006T203358Z.txt`); client back on (#535) |

## Owner confirmations (Temporal web UI, 2026-10-06 20:41 EDT / 2026-10-07 00:41Z)

- **The offboarding survived every restart:** `tenant-offboard-988a5ffb-…`
  is **Running** with run ID `01a11176-8d34-7e2c-8a58-60a1a3413d13`, the run
  drill step L5 started. The same run went through the lifecycle worker
  rolls (14:58Z, 23:3xZ) and the two auth-service rolls of step 4.
- **The System-tenant fix (#499/#500) holds:** the only failed runs are the
  two System-tenant provisioning runs (05:00Z and 06:00Z, before the fix
  shipped at 06:42Z). Every hourly reconcile since has completed, through
  `tenant-provisioning-reconcile-2026-10-07T00:00:00Z`.

## Findings during T1a (all fixed)

| Finding | Fix |
| --- | --- |
| A retried "suspend" would have failed the offboarding (same-state transition refused) | `EnsureState` (#482) |
| The reconcile provisioned the System tenant (nil UUID) and failed hourly | #499 |
| The offboard handler was never wired into the router: the endpoint panicked (500) since migration | #515, plus a test that every router dependency is wired |
| The drill script's `History` helper was shadowed by a PowerShell alias, and printed a superadmin access token (15-minute, expired) | renamed helpers, scrubbed errors (`ff3d401`); `drill-run1-2026-10-06.md` |
| The monitoring CI job hit its 10-minute budget | 15 minutes, cheaper tests (#530) |

**Correction:** image update #500 said "no migration". It also shipped unit
52's migration 041 and #488. The other session recorded the right rollback
order.

## Open and residual

| Item | Owner | When |
| --- | --- | --- |
| Drill tenant `988a5ffb…` is deprovisioned and purged (no users) about 2026-11-05 unless re-activated | Platform | on 2026-11-05 |
| Offboarding export computes a checksum only; the data is not delivered | Platform | before the first production offboarding |
| Provisioning v1 does no real provisioning | ingestion-service plan | v2 |
| "Offboarding open past grace + 1 day" has no metric (runbook check) | Operations | Loki alerting |
| TM-13 rate limits | Platform | first production tenant (O31) |
