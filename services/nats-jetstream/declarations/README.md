# JetStream declarations

Status: implemented and tested (code-in-Git; nothing deployed). The reconciler,
dead-letter mover, validator and user generator are in this module
(`services/nats-jetstream`); the streams, consumers and users below are the
declarative source they act on. This is the NATS infrastructure half of the
Temporal/NATS scope
([temporal-nats-worker-scope.md](../../../docs/Engineering%20Documents/temporal-nats-worker-scope.md)).

## Streams

One file per stream in the NATS server API JSON form (durations in nanoseconds).
Every stream has 3 replicas, so every server holds every stream; the budget is
checked by the validator against the 8 GiB `max_file_store` in
`kubernetes/platform/messaging/nats/nats.yaml`.

| Stream | Subjects | max_bytes |
|---|---|---|
| DOCUMENT | veridex.document.>, veridex.entity.>, veridex.embedding.> | 1 GiB |
| FILE | veridex.file.>, veridex.folder.>, veridex.share.>, veridex.comment.> | 1 GiB |
| UPLOAD_BATCH | veridex.upload_batch.> | 1 GiB |
| HITL | veridex.gate1_*.> (5 aggregates) | 1 GiB |
| AUTHZ | veridex.processing_authorization_mode.>, -policy.>, -decision.> | 1 GiB |
| NOTIFICATION | veridex.email_provider_event.> | 512 MiB |
| DEADLETTER | veridex.deadletter.> | 512 MiB, 30 days |
| ADVISORIES | $JS.EVENT.ADVISORY.CONSUMER.MAX_DELIVERIES.>, ...MSG_TERMINATED.> | 64 MiB |

Budget: 5 x 1 GiB + 2 x 512 MiB + 64 MiB = 6.06 GiB of 8 GiB. `DEADLETTER` keeps
30 days (the scope set no age).

## What is implemented here

- **Validator** (`internal/declarations`): schema, no subject overlap between any
  two streams, and the budget check. Runs in CI (`TestValidateCommittedDeclarations`)
  and before the reconciler applies anything.
- **Reconciler** (`cmd/reconcile`): creates missing streams/consumers, updates
  editable drift in place, and fails loudly without deleting on un-editable drift
  (storage type). Never deletes. Verified idempotent against a real embedded
  `nats-server` 2.14.7.
- **Dead-letter mover** (`cmd/mover`): consumes the `ADVISORIES` stream's
  `deadletter-mover` durable, reads each dead-lettered original by sequence, and
  copies it to `DEADLETTER` with a `Nats-Msg-Id` (idempotent). Verified
  end-to-end against a real embedded server.
- **Live drill** (`cmd/drill`): the scope §8 adversarial checks against a real
  broker: max_deliver and Term are dead-lettered by the running mover, an acked
  message is not, and the generated `deadletter-mover` and `reconciler` users
  are refused out-of-scope publishes, stream/consumer management and other
  users' inboxes (each refusal confirmed by the server's permissions violation
  and by the absent effect). CI proves it passes against the committed
  declarations and fails with no mover, loosened permissions, a bad login or a
  reused run ID. Image `nats-jetstream-drill`, run as a one-off Job.
- **User generator** (`cmd/generate-users`): renders the `accounts.APP.users`
  array. The `reconciler` user's stream/consumer management rights are generated
  from the declarations; the `deadletter-mover` user is declared. Passwords are
  `$NATS_<USER>_PASSWORD` refs; the operator seals the real values into the
  `nats-users` Secret with SOPS + age (never in Git).

## Consumers

Two infrastructure consumers are declared (the machinery's own):

- `ADVISORIES` / `deadletter-mover` — the mover; `max_deliver: -1` so a NATS
  outage cannot dead-letter an advisory before the mover copies the original.
- `DEADLETTER` / `operator-replay` — operator inspection/replay.

The per-service consumers from scope §2.4 (file-manager quarantine, data-consistency
search sync, rag-orchestrator, processing-authorization, hitl-service, Gate 1
bridge, notification-service) are **deferred to service migration** — one consumer
JSON each — because their handlers and NATS users do not exist yet.

## Not implemented (separate tranches, per scope)

- **Outbox relay** (unit 54): deferred pending the relay-ownership decision and the
  publishing services' migration.
- **Per-service NATS users**: the generator supports them; the declarations land
  with each service.

## nats.go version

`github.com/nats-io/nats.go` is at **v1.51.0** (not the reference repo's v1.38.0):
the embedded `nats-server/v2@v2.14.7` integration-test dependency requires it.
The client API used here is stable across both.
