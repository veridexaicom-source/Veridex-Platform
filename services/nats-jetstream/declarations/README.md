# JetStream declarations

Status: declarations only. No reconciler, mover or NATS users exist yet; nothing is applied.

One file per stream, in the NATS server API's JSON form (durations in nanoseconds), from
the Temporal/NATS scope §2.4
([temporal-nats-worker-scope.md](../../../docs/Engineering%20Documents/temporal-nats-worker-scope.md)).
`ADVISORIES` (64 MiB) stores JetStream's max-deliveries and terminated advisories, which
NATS sends only to subscribers connected at that moment, so a dead-letter mover that was
down can catch up. It was added here and kept by owner decision 2026-10-01 (scope §2.4,
change-log row 59).

One change from the scope, not yet decided:

- `DEADLETTER` keeps 30 days (the scope set no age).

Budget: 5 x 1 GiB + 2 x 512 MiB + 64 MiB = 6.06 GiB of the 8 GiB `max_file_store` per server
(every stream has 3 replicas, so every server holds every stream).

To do: validator (no subject overlap, budget vs `nats.yaml`), reconciler (create/update,
never delete), dead-letter mover, generated user permissions, and an integration test on a
3-server `nats:2.14.7` cluster that also tries the permission bypasses.