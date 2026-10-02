# Unit 66 phase T0: EG4 / EG10, worker loss mid-activity (2026-10-02)

**Result: PASS at integration proof class. Not a live proof.**

The repository owner chose this on 2026-10-02 (option "A"): record EG4/EG10
from the existing integration test, with the live EG11 drill as the live
complement. A live drill was considered and rejected, for two reasons:

- **Timing.** A heartbeat activity lasts about 75 ms: a tick scheduled at
  17:54:36.049Z was recorded at 17:54:36.122Z. A pod deletion from a Job
  cannot reliably land inside that window, so it would mostly test
  between-tick failover, which EG11 already showed.
- **Permissions.** Deleting pods would need a new RoleBinding in
  `veridex-workers`, a data-classified namespace guarded by
  `veridex-deny-privileged-rolebindings`.

The other option (B) was an env-gated crash hook in the worker. It was not
chosen, because it would put deliberate crash code into the production
binary.

## The proof

`TestIntegrationHeartbeatChain`
(`services/temporal-worker/internal/heartbeat/integration_test.go`) runs
against a real Temporal dev server (CLI 1.9.1, pinned by sha256), not a mock.
In it:

1. **Worker 1 dies mid-activity.** It receives tick seq 4 and hangs, as if its
   process had died: the effect is not applied and no completion is sent.
   The test then stops it.
2. **Worker 2 retries the tick.** Worker 2 starts, and Temporal re-dispatches
   seq 4 to it after the 10s start-to-close timeout. The test fails unless
   the attempt number is 2 or more, so it really was a retry.
3. **Every effect lands exactly once, in order.** Every tick's effect, applied
   by either worker, is checked to be exactly once and in order:
   `Seq == i`, the same chain, and the right generation across
   Continue-As-New.

| EG | Plan text | Covered by |
|---|---|---|
| EG4 | Restarting the worker mid-activity, before the activity acks, gives one retry and exactly one completion for that seq: no duplicate effect, no lost tick | Steps 1-3 |
| EG10 | Killing the worker while `RecordHeartbeat` runs, before it acks, gives exactly one recorded heartbeat for that (generation, seq) after redispatch | Steps 1-3, with the (chain, generation, seq) key checked per tick |

## It ran against the deployed code

CI run **37007502398** (workflow `temporal-worker`, `main` at `d46b3cc`,
2026-10-02):

- Job "Test worker (unit, replay, dev-server integration)" ran
  `go test -race -tags integration -run Integration`. Package
  `internal/heartbeat` reported `ok` in 18.8s. The test ran; it was not
  skipped.
- **The same run** published the image that is deployed:
  `ghcr.io/veridexaicom-source/veridex-temporal-worker@sha256:6541188368305514e591c24a09901dc29ef188abe4bb03886a174594a0c60ea5`,
  pinned in `kubernetes/applications/temporal-workers/deployment.yaml`.
- The test runs again on every change to `services/temporal-worker/`, so a
  regression fails CI before it can be published.

## Live complement

The EG11 drill (`eg11-drill-2026-10-02.md`) removed **all** workers for
about 13 minutes mid-chain. The same chain resumed with no duplicate and no
gap in seq. That is live, but it is loss *between* activities, not *during*
one.

## Proof-class statement

This closes EG4 and EG10 at **integration** class: a real Temporal server
and real worker code, in CI. It is **not** live-cluster evidence of a
mid-activity kill. Under CLAUDE.md section 15 it must not be called
"production validation".
