# Outbox contract (unit 53)

Status: D1 of `docs/Engineering Documents/unit-53-54-outbox-relay-plan.md`,
revision 4. Decisions: gate ledger O39 (per-service relay) and O40 (no
automatic relay-side DLQ). This file says what a publishing service must do
and what it may rely on. The plan holds the reasons, the review history and
the exit gates.

Implemented here: the table, roles and controls (`migrations/`), the
privilege check (`VerifyPrivileges`), the schema registry and `Write`
(D1–D3), the relay (`NewRelay`, `Relay.Run`; D4), the retention sweep
(`RunRetention`, `SweepOnce`; D5), the subject check (`cmd/check-subjects`;
D9) and an idempotent consumer fixture (`internal/fixtureconsumer`; D14).
Metrics and the adoption guide are later deliverables (D6, D11). No service
runs the relay yet, so nothing publishes in production.

## 1. What a service gets

- **One `public.outbox` table in its own database.** It is created by a
  migration rendered with `outbox.RenderMigration(Roles{App, Relay, Operator})`.
  - Commit the rendered up and down files into the service's migrations. Never
    edit them after release.
  - Run the migration as the table owner, which is the service's migration
    role.
- **Three roles**, each a CNPG managed role in the service's `Cluster` spec.
  The migration only grants and revokes, and none of the roles has
  `BYPASSRLS` or superuser.

| Role | Login | May do |
| --- | --- | --- |
| Application | yes | `INSERT` of the business columns only, for the current tenant (`app.current_tenant_id`), with a UUIDv7 `id` from the last 5 minutes |
| `<service>_outbox_relay` | yes | Read every row; update `published_at`, `attempt_count`, `next_attempt_at`, `last_error_class` and `last_error` on unpublished, unparked rows; delete published rows older than 7 days |
| `<service>_outbox_operator` | **no** | Run `outbox_park` and `outbox_unpark`, nothing else. Granted only to named per-person logins for a breakglass session; never to a shared or superuser login |

## 2. Writing an event

```go
reg, err := outbox.NewRegistry(outbox.Schema{
    AggregateType: "document",
    EventType:     "document.quarantined",
    Fields: map[string]outbox.Field{
        "document_id": {Kind: outbox.KindUUID},
        "level":       {Kind: outbox.KindEnum, Values: []string{"public", "internal"}},
    },
})
// inside the business transaction, which already set app.current_tenant_id:
id, err := reg.Write(ctx, tx, outbox.Event{
    TenantID: tenant, AggregateType: "document", AggregateID: docID,
    EventType: "document.quarantined",
    Data: map[string]any{"document_id": docID, "level": "internal"},
})
if err != nil {
    return err // and roll the business transaction back
}
```

Rules:

- `Write` takes a `pgx.Tx`, so it cannot run outside a transaction. The row
  commits or rolls back with the business change.
- **Data holds IDs and enumerations only.** The allowed kinds are `uuid`,
  `enum`, `int`, `bool` and `timestamp`, and the shape is flat (version 1).
  There is no free-text kind. Anything else is rejected with
  `ErrInvalidEvent`: an unregistered type, an unknown field, a value of the
  wrong kind, or a missing required field.
- Data is capped at 12 KiB of compact JSON in code, and at 16 KiB of jsonb
  text in the database.
- The subject is always `veridex.<aggregate_type>.<event_type>`.
  `Registry.Subjects()` lists every subject the service can write.
  - Aggregate types match `^[a-z][a-z0-9_-]{0,62}$`.
  - Event types match `^[A-Za-z][A-Za-z0-9_-]{0,62}(\.[A-Za-z0-9_-]{1,63}){0,3}$`.
  - Migrated event types keep their names. New ones end in `.v1`.
- The database repeats the shape checks: formats, subject rule, UUIDv7,
  object, size. It does **not** know the schema registry, so `Write` is the
  only supported write path.

## 3. Guarantees the database enforces

They hold for every runtime role, whatever the code does:

- The business columns never change after insert.
- `published_at` is set once, to the current time, and never cleared.
- `next_attempt_at` is never more than 2 minutes ahead.
- `attempt_count` steps by one.
- `parked_at` changes only inside the park functions.
- An unpublished row cannot be deleted.
- A parked row cannot be touched by the relay.
- The park functions:
  - run as the owner, with an empty `search_path`;
  - refuse a published, already-parked or nonexistent row;
  - fail at once (`NOWAIT`) if the relay holds the row;
  - write an append-only audit row with `session_user`, a reason and a
    ticket. The audit table refuses `UPDATE`, `DELETE` and `TRUNCATE`, even
    from the owner.

**The table owner can bypass all of this**, by disabling triggers or RLS. That
is a recorded residual risk: the owner is the migration credential, used only
through migrations and breakglass.

## 4. What a service must also do

- **Run `VerifyPrivileges` in CI** against its latest migration. A later bulk
  `GRANT` (for example auth-service `031`'s `ON ALL TABLES` and default
  privileges) then fails the build instead of silently re-opening the outbox.
- **Consumers dedupe by envelope `id`.** The stream drops a repeat only within
  2 minutes of first storing it. The relay design (plan 8.4) does not bound
  copies beyond that.
- **Never migrate down in production.** The down file drops every unpublished
  event.

## 5. Envelope on the wire

The relay (D4) publishes this envelope:

```json
{
  "envelope_version": 1,
  "id": "<outbox id, UUIDv7>",
  "tenant_id": "<uuid>",
  "aggregate_type": "document",
  "aggregate_id": "<uuid>",
  "event_type": "document.quarantined",
  "occurred_at": "<RFC 3339, UTC>",
  "data": { }
}
```

Headers:

- `Nats-Msg-Id`: the `id`.
- `Veridex-Tenant-Id`: the tenant.
- `Veridex-Envelope-Version`: `1`.

## 6. Tests

`go test ./...` needs `OUTBOX_TEST_DATABASE_URL`, a PostgreSQL 18 superuser
URL. Each run creates its own roles and database and removes them afterwards.
Without the URL the database tests fail rather than skip; `-short` skips them
on purpose.

The database tests apply `031`-style default privileges for tables and
functions **before** the migration, and attack:

- the application role;
- the relay role;
- `PUBLIC`;
- an unprivileged login;
- the owner, for the guard trigger and the audit table.

Every defect found in the plan's three review passes is a test.

## 7. Running the relay (D4)

```go
r, err := outbox.NewRelay(outbox.RelayConfig{
    DB:      relayPool,             // a pgxpool logged in as <service>_outbox_relay
    NATSURL: url, NATSUser: user, NATSPassword: pw,
    NATSOptions: []nats.Option{nats.RootCAs(caFile)},
})
go r.Run(ctx) // returns when ctx is cancelled
```

- **Connection.** The relay opens its **own** NATS connection, with:
  - inbox `_INBOX_<user>`;
  - its own JetStream context, with a 5 s per-message ack timeout.

  Never give it a shared connection.
- **Each loop:**
  - It leases up to 100 fresh rows and up to 20 retries in one short
    statement.
  - It publishes outside any transaction.
  - One goroutine marks results:
    - an ack, or an ack flagged `Duplicate`, sets `published_at`;
    - a failure records `timeout`, `no_stream` or `nats_error`, plus a backoff
      of `min(2^attempt, 60) s` with up to 10 s of jitter.
- **Breaker.** After 20 consecutive failures, a subject is left alone for
  30 s, then probed with one row. Its rows stay unpublished and keep counting
  toward the alerts.
- **Stopping.** A normal stop waits up to one ack timeout for in-flight
  publishes. Rows it leased but could not mark are claimed again after the
  30 s lease.
- **Defaults.** All of the above are defaults. `RelayConfig` refuses a lease
  or backoff beyond the guard trigger's 2-minute limit.
- **Stats.** `Relay.Stats()` returns the counters that D6 will export.

## 8. Retention (D5)

Run `outbox.RunRetention(ctx, relayPool, time.Hour, logger)` beside the
relay. It deletes published rows older than 7 days, in batches of 1,000. The
database's delete policy refuses anything else, so a sweep can never remove
an unpublished or parked row.

## 9. Subject check in CI (D9)

1. Write the registry's subjects to a file, one per line, using
   `Registry.Subjects()`.
2. Run:

   ```text
   go run ./packages/go/outbox/cmd/check-subjects \
       -declarations services/nats-jetstream/declarations \
       -user <service NATS user> -subjects <file>
   ```

It exits 1 unless every subject:

- is held by exactly one declared stream;
- is in the service's own publish list;
- is in no other declared user's list.

## 10. Consumers

A consumer must:

- write a processed-event marker, keyed by envelope `id`, and its effect in
  **one** transaction;
- acknowledge only after that commit;
- skip the effect when the marker already exists.

`internal/fixtureconsumer` is the tested reference for this pattern. It is
not a production consumer.

