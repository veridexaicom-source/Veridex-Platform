# Temporal task-queue registry

Status: code only. Nothing here is deployed; the `veridex` Temporal
namespace and the `veridex-workers` namespace do not exist yet.

Source of truth for names: `services/temporal-worker/internal/queues`.
Naming rule: `<owning-service>-<purpose>` (Temporal/NATS scope §2.2).

| Queue | Owner | Workflows | Started by | Revision |
|---|---|---|---|---|
| `temporal-worker-liveness` | temporal-worker | `HeartbeatWorkflow` (ID `temporal-worker-heartbeat`, one chain per namespace) | every worker replica at start-up; a running chain is reused | v2 |

Later queues (scope §2.3) are added here, and to `internal/queues`, only when
a workflow that runs on them is built.

## HeartbeatWorkflow

- Ticks every interval (default 60 s, bounds 1 s – 1 h); the
  `reconfigure-interval` signal changes it on the running chain.
- Each tick runs `RecordHeartbeat` and, from v2, `PublishHeartbeatMetric`.
  Both are monotonic, so a retried tick changes nothing.
- Continue-As-New after 200 ticks (or when the server suggests it). The
  idempotency key `(chain, generation, seq)` stays unique across runs; chain
  is the first run ID, so a restarted chain never collides with a failed one.
- Start policy: reuse `ALLOW_DUPLICATE_FAILED_ONLY`, conflict `USE_EXISTING`.

## Versioning

| Revision | Change ID (`workflow.GetVersion`) | What changed |
|---|---|---|
| v1 | — | ticks, signal, Continue-As-New |
| v2 | `publish-heartbeat-metric` | adds `PublishHeartbeatMetric` per tick; decided once per run, so a v1 run stays v1 and its successor takes v2 |

Every revision's histories, recorded on a real dev server, are in
`internal/heartbeat/testdata` and replayed by `TestReplayRecordedHistories`.
CI refuses a change that edits or deletes one. Change IDs are never reused
or removed while a run that recorded one can still replay.

## Detection if it silently stops

`veridex_temporal_worker_heartbeat_last_tick_timestamp_seconds` (per
replica; take `max`). Proposed alert, not yet in the alert rules:
`time() - max(veridex_temporal_worker_heartbeat_last_tick_timestamp_seconds) > 3 * interval`,
plus an absent-series alert, so a worker that never started also pages.
