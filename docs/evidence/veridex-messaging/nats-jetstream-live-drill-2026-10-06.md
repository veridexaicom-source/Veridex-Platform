# NATS JetStream live negative-path drill — 2026-10-06

Result: **PASS, 31 of 31 checks**, against the live broker. Owner-approved
2026-10-06. Method: a one-off Git-committed Job (PR #521), removed again in
the PR that adds this file.

## What ran

| Item | Value |
|---|---|
| Code | `services/nats-jetstream/cmd/drill`, `internal/drill` (PR #517, merge `56aedcd`) |
| Image | `ghcr.io/veridexaicom-source/nats-jetstream-drill@sha256:f6edd67b10f2a53fd2cf5348b3294a8939e5d50c81ff740b1b1f53e06648797d` (CI run 37469374497; pod `imageID` matched) |
| Job | `veridex-messaging/drill-nats-jetstream-negative`, merge `9d05213`, started 13:32:10Z, completed 13:33:28Z, succeeded 1, backoffLimit 0 |
| Broker | `nats:2.14.7`, 3 servers, Argo CD `nats` Synced/Healthy at `9d05213` |
| Mover under test | `veridex-workers/nats-deadletter-mover`, image `nats-jetstream@sha256:e02f136a…`; no log lines and no restart (count stayed 4) during the run |
| Identities | driver `gate14` (test user, full rights in APP); targets the live `deadletter-mover` and `reconciler` users and passwords |

## What it proves

- **Dead-lettering (scope §2.4):**
  - A DOCUMENT message on a `max_deliver: 1` consumer, never acked, was not redelivered. The server stored a MAX_DELIVERIES advisory naming that sequence, and the running mover copied it to `veridex.deadletter.DOCUMENT.1` with the original payload and `X-Original-*` / `X-Consumer` headers.
  - A Terminated message took the same path via a MSG_TERMINATED advisory.
  - An acked message produced no advisory and no copy.
- **Permissions (scope Example 2, §8 adversarial):**
  - Each refusal needed the server's permissions violation for the exact subject **and** the driver confirming no effect: no message stored, no stream or consumer created, stream not deleted or purged, mover consumer still present. Probe messages were not received on refused subscriptions.
  - `deadletter-mover` was refused: publishing to another stream; stream create, delete, purge and message delete; consumer create, and deleting its own consumer; subscribing to `_INBOX.>`, `_INBOX_reconciler.>` and `veridex.>`.
  - `reconciler` was refused: publishing events; creating an undeclared stream; stream delete and purge; reading messages; consumer create (named, legacy durable and ephemeral); deleting the mover's consumer; subscribing to the mover's inbox and to advisories.
  - Each user first passed a control: it logged in and did one allowed read.
  - A wrong password and an anonymous login were rejected.
- **Cleanup:** drill consumers removed and 7 drill messages deleted (3 DOCUMENT, 2 DEADLETTER, 2 ADVISORIES); `veridex.document.drill.>` purged. The first drill message got DOCUMENT sequence 1, so DOCUMENT held no earlier data.

The same checks run in CI against an embedded `nats-server` 2.14.7. That suite also proves the drill **fails** with no mover, loosened permissions, a bad login and a reused run ID.

## Tier status after this drill

The JetStream infrastructure is now **Verified**: the broker, declared streams and consumers, the reconciler, the dead-letter mover and the generated users.

It does not cover:
- **Application messaging:** service relays, consumers, per-service users and the Gate 1 bridge. These are still only Specified; none is built.
- **Recovery:** this drill is not a recovery test (CLAUDE.md §10 `recovery verified`). NATS leader-kill recovery is evidenced separately (G14-E5).

## Residual risks

- `deadletter-mover` may read any message, from every declared stream, by sequence (`$JS.API.STREAM.MSG.GET.*`). This is by design (it copies originals), but it is wider than one stream.
- The `gate14` driver has full rights in account APP. It is test-only and must be rotated or removed before Gate 15 (O19).
- The reconciler and mover images (`nats-jetstream`) still have no CI publish path. Only the drill image is published by CI.
- The mover logs nothing when it binds or copies successfully, so its health is visible only through errors.

## Raw log

```text
{"run_id":"20261006T133214Z-19bb2bcb","url":"tls://nats.veridex-messaging.svc.cluster.local:4222"}
{"check":"preflight","result":"PASS","detail":"streams DOCUMENT, DEADLETTER, ADVISORIES and the mover consumer exist"}
{"check":"deadletter.max_deliver","result":"PASS","detail":"DOCUMENT seq 1 -\u003e DEADLETTER seq 1 (veridex.deadletter.DOCUMENT.1); advisory ADVISORIES seq 1; not redelivered"}
{"check":"deadletter.term","result":"PASS","detail":"DOCUMENT seq 2 -\u003e DEADLETTER seq 2 (veridex.deadletter.DOCUMENT.2); advisory ADVISORIES seq 2"}
{"check":"deadletter.acked_not_copied","result":"PASS","detail":"acked DOCUMENT seq 3: no advisory, no DEADLETTER copy"}
{"check":"mover.control","result":"PASS","detail":"deadletter-mover logged in and read its own consumer"}
{"check":"mover.publish_other_stream","result":"PASS","detail":"deadletter-mover: Publish to \"veridex.document.drill.forbidden.20261006T133214Z-19bb2bcb\" refused; effect absent"}
{"check":"mover.stream_create","result":"PASS","detail":"deadletter-mover: Publish to \"$JS.API.STREAM.CREATE.DRILL_EVIL\" refused; effect absent"}
{"check":"mover.stream_delete_deadletter","result":"PASS","detail":"deadletter-mover: Publish to \"$JS.API.STREAM.DELETE.DEADLETTER\" refused; effect absent"}
{"check":"mover.stream_purge_deadletter","result":"PASS","detail":"deadletter-mover: Publish to \"$JS.API.STREAM.PURGE.DEADLETTER\" refused; effect absent"}
{"check":"mover.msg_delete_deadletter","result":"PASS","detail":"deadletter-mover: Publish to \"$JS.API.STREAM.MSG.DELETE.DEADLETTER\" refused; effect absent"}
{"check":"mover.consumer_create","result":"PASS","detail":"deadletter-mover: Publish to \"$JS.API.CONSUMER.CREATE.DOCUMENT.drill-evil\" refused; effect absent"}
{"check":"mover.consumer_delete_own","result":"PASS","detail":"deadletter-mover: Publish to \"$JS.API.CONSUMER.DELETE.ADVISORIES.deadletter-mover\" refused; effect absent"}
{"check":"mover.subscribe_shared_inbox","result":"PASS","detail":"deadletter-mover: Subscription to \"_INBOX.\u003e\" refused; effect absent"}
{"check":"mover.subscribe_reconciler_inbox","result":"PASS","detail":"deadletter-mover: Subscription to \"_INBOX_reconciler.\u003e\" refused; effect absent"}
{"check":"mover.subscribe_events","result":"PASS","detail":"deadletter-mover: Subscription to \"veridex.\u003e\" refused; effect absent"}
{"check":"reconciler.control","result":"PASS","detail":"reconciler logged in and read a declared stream"}
{"check":"reconciler.publish_event","result":"PASS","detail":"reconciler: Publish to \"veridex.document.drill.forbidden-reconciler.20261006T133214Z-19bb2bcb\" refused; effect absent"}
{"check":"reconciler.stream_create_undeclared","result":"PASS","detail":"reconciler: Publish to \"$JS.API.STREAM.CREATE.DRILL_EVIL\" refused; effect absent"}
{"check":"reconciler.stream_delete","result":"PASS","detail":"reconciler: Publish to \"$JS.API.STREAM.DELETE.DOCUMENT\" refused; effect absent"}
{"check":"reconciler.stream_purge","result":"PASS","detail":"reconciler: Publish to \"$JS.API.STREAM.PURGE.DOCUMENT\" refused; effect absent"}
{"check":"reconciler.msg_get","result":"PASS","detail":"reconciler: Publish to \"$JS.API.STREAM.MSG.GET.DOCUMENT\" refused; effect absent"}
{"check":"reconciler.consumer_create_undeclared","result":"PASS","detail":"reconciler: Publish to \"$JS.API.CONSUMER.CREATE.DOCUMENT.drill-evil\" refused; effect absent"}
{"check":"reconciler.consumer_create_legacy_durable","result":"PASS","detail":"reconciler: Publish to \"$JS.API.CONSUMER.DURABLE.CREATE.DOCUMENT.drill-evil\" refused; effect absent"}
{"check":"reconciler.consumer_create_ephemeral","result":"PASS","detail":"reconciler: Publish to \"$JS.API.CONSUMER.CREATE.DOCUMENT\" refused; effect absent"}
{"check":"reconciler.consumer_delete_mover","result":"PASS","detail":"reconciler: Publish to \"$JS.API.CONSUMER.DELETE.ADVISORIES.deadletter-mover\" refused; effect absent"}
{"check":"reconciler.subscribe_mover_inbox","result":"PASS","detail":"reconciler: Subscription to \"_INBOX_deadletter-mover.\u003e\" refused; effect absent"}
{"check":"reconciler.subscribe_advisories","result":"PASS","detail":"reconciler: Subscription to \"$JS.EVENT.ADVISORY.\u003e\" refused; effect absent"}
{"check":"auth.wrong_password","result":"PASS","detail":"rejected: nats: Authorization Violation"}
{"check":"auth.anonymous","result":"PASS","detail":"rejected: nats: Authorization Violation"}
{"check":"cleanup","result":"PASS","detail":"drill consumers removed; 7 drill messages deleted"}
RESULT PASS
```
