# JetStream declarations

Status: declarations only. No reconciler, mover or NATS users exist yet; nothing is applied.

One file per stream, in the NATS server API's JSON form (durations in nanoseconds), from
the Temporal/NATS scope §2.4
([temporal-nats-worker-scope.md](../../../docs/Engineering%20Documents/temporal-nats-worker-scope.md)).
Two changes from that scope:

- `ADVISORIES` (64 MiB, new): JetStream publishes max-deliveries and terminated advisories
  only to subscribers connected at that moment. A dead-letter mover that is down would miss
  them, and those messages would never be dead-lettered. Storing the advisories lets the
  mover catch up.
- `DEADLETTER` keeps 30 days (the scope set no age).

Budget: 5 x 1 GiB + 2 x 512 MiB + 64 MiB = 6.06 GiB of the 8 GiB `max_file_store` per server
(every stream has 3 replicas, so every server holds every stream).

To do: validator (no subject overlap, budget vs `nats.yaml`), reconciler (create/update,
never delete), dead-letter mover, generated user permissions, and an integration test on a
3-server `nats:2.14.7` cluster that also tries the permission bypasses.