# Temporal task-queue registry

Status: deployed 2026-10-02 (PR #350, merge `444994f`; ordering decision
O21, phase T0). The `veridex` Temporal namespace exists with 30-day
retention, and two worker replicas run in `veridex-workers`.

Source of truth for names: `services/temporal-worker/internal/queues`.
Naming rule: `<owning-service>-<purpose>` (Temporal/NATS scope §2.2,
[temporal-nats-worker-scope.md](../Engineering%20Documents/temporal-nats-worker-scope.md); worker plan:
[temporal-worker-service-plan.md](../Engineering%20Documents/temporal-worker-service-plan.md)).

| Queue | Owner | Workflows | Started by | Revision |
|---|---|---|---|---|
| `temporal-worker-liveness` | temporal-worker | `HeartbeatWorkflow` (ID `temporal-worker-heartbeat`, one chain per namespace) | every worker replica, at start-up and every 5 min (`KeepRunning`); a running chain is reused, an ended one restarted | v4 |
| `temporal-worker-lifecycle` | temporal-worker (`WORKER_QUEUE_GROUP=lifecycle`, its own Deployment) | `TenantOffboardingWorkflow` (ID `tenant-offboard-<tenant>`), `TenantProvisioningWorkflow` (ID `tenant-provision-v1-<tenant>`), `TenantProvisioningReconcileWorkflow` | auth-service (offboard, tenant create); the reconcile by the Schedule `tenant-provisioning-reconcile`, hourly, overlap SKIP | v1 (code only, not deployed; T1a D4) |

Later queues (scope §2.3) are added here, and to `internal/queues`, only when
a workflow that runs on them is built.

## Tenant lifecycle (T1a)

Plan: `docs/Engineering Documents/t1a-tenant-lifecycle-plan.md`. Code:
`services/temporal-worker/internal/lifecycle`.

- **Offboarding:** export, suspend, sleep grace + 1 minute, deprovision,
  purge. The purge runs only after auth-service accepts the deprovision. A
  tenant re-activated during the grace period is refused (409, final), so
  the run fails before anything is deleted.
- **Start policy (both, set by auth-service):**
  - reuse `ALLOW_DUPLICATE_FAILED_ONLY`, with an error when already
    started;
  - a running or completed run is never repeated; a failed one may be.
- **Provisioning:** v1 runs one guard step (the tenant is active). A new
  step bumps the version in the ID, so the reconcile provisions every
  tenant again.
- **Reconcile:** lists active tenants and starts provisioning where no run of
  the current version is running or completed. Records
  `veridex_tenant_reconcile_last_success_timestamp_seconds` only on success.
- **Activities:**
  - they call auth-service's lifecycle routes with the pod's projected
    token (read fresh per call);
  - 400, 404, 409 and 422 are final, everything else retries;
  - every one is idempotent.
- **Replay:**
  - `testdata/lifecycle-v1-*-history.json`, recorded on a dev server
    (`UPDATE_HISTORY=1`);
  - append-only, as for the heartbeat;
  - recorded with second-long grace bounds, which the replay test sets too.

## HeartbeatWorkflow

- Ticks every interval (default 60 s, bounds 1 s – 1 h); the
  `reconfigure-interval` signal changes it on the running chain. From v3 the
  next tick is due at last tick + interval, so signals cannot postpone ticks,
  and a run continues as new after 500 signals of any kind, valid, invalid
  or undecodable (or when the server suggests it). The cap bounds a run's
  history by signal count, not size, and signals that arrive while an
  activity runs are counted (and applied) when it ends. The new run ticks at
  once, so a flood can bring a tick forward (one per 500 signals) but never
  delay or lose one.
- Each tick runs `RecordHeartbeat` and, from v2, `PublishHeartbeatMetric`.
  Both are monotonic, so a retried tick changes nothing.
- Continue-As-New after 200 ticks (or when the server suggests it). The
  idempotency key `(chain, generation, seq)` stays unique across runs; chain
  is the first run ID, so a restarted chain never collides with a failed one.
- Start policy: reuse `ALLOW_DUPLICATE_FAILED_ONLY`, conflict `USE_EXISTING`.
  A terminated or failed chain is restarted within 5 min by any running
  worker, so to stop the chain for good, stop the workers first.

## Versioning

| Revision | Change ID (`workflow.GetVersion`) | What changed |
|---|---|---|
| v1 | — | ticks, signal, Continue-As-New |
| v2 | `publish-heartbeat-metric` | adds `PublishHeartbeatMetric` per tick; decided once per run, so a v1 run stays v1 and its successor takes v2 |
| v3 | `bounded-signal-wait` | the wait counts from the last tick, and a run continues as new after `MaxSignalsPerRun` (500) signals; decided once per run |
| v4 | `tick-interval` | each tick carries the interval in effect (logged by `RecordHeartbeat`); **command-neutral** (an activity input only), so the v3 image can still run a v4 chain; decided once per run |

Every revision's histories, recorded on a real dev server, are in
`internal/heartbeat/testdata` and replayed by `TestReplayRecordedHistories`.
CI (`.github/workflows/temporal-worker.yml`; worker plan D9 calls it
`temporal-worker-service.yml`) refuses a change that edits or deletes one, and
the recording test refuses to overwrite one. Change IDs are never reused
or removed while a run that recorded one can still replay.

### Rollback rule

Rolling back the worker image is safe for a chain that has already run a
newer version only if that version is **command-neutral**: it changes
activity inputs or local logic, but never which commands (activities,
timers, child workflows, signals sent) the workflow issues, or their order.
The Go SDK (v1.49) skips a version marker that the older code never asks for
and does not compare activity inputs, but it fails any replay whose commands
differ (`TMPRL1100`). That leaves the chain stuck until a compatible worker
returns. This was checked by experiment on 2026-10-02: replaying v3
histories without the v3 `GetVersion` call passes, and replaying a
command-changing v4 with the v3 build fails.

- **Command-neutral version** (v4): roll back to the previous image directly.
  `TestRollbackBuildReplaysV4Histories` keeps this true in CI by replaying
  every v4 history with the v3 build.
- **Command-changing version**: the rollback target must be a build that
  already contains the new `GetVersion` branch. Ship that branch switched off
  for new runs first, then switch it on in a later release, and roll back to
  the first release only. Never roll back to an image older than the newest
  command-changing version a live run has recorded.

## Detection if it silently stops

`veridex_temporal_worker_heartbeat_last_tick_timestamp_seconds` (per
replica; take `max`), scraped by vmagent job `temporal-worker`. Alert
rules (group `temporal-worker` in
`kubernetes/infrastructure/monitoring/vmalert-deployment.yaml`, tested in
`tests/vmalert/temporal-worker.test.yml`):

- `TemporalWorkerHeartbeatStale` (P2): `time() - max(...) > 180` held 2m,
  or the gauge is absent, so a worker that never published also pages.
- `TemporalWorkerDown` (P2): no `up` target, or none scraped, for 5m.

Worker plan D14 says "longer than its declared interval"; 3 × the 60s
interval is used instead, so that one slow or retried tick does not page.
Triage: `docs/runbooks/temporal-worker-service.md`.
