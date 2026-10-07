# Units 53–54 — Transactional Outbox Contract and Per-Service Relay — Build Plan

## Document Control

| Field | Value |
| --- | --- |
| Status | `DRAFT` 2026-10-06 (revision 4), for owner review. This document authorizes nothing |
| Owner | Platform Engineering |
| Created | 2026-10-06 |
| Last revised | 2026-10-06 |
| Target | Repository only: library, schema template and tests. No cluster change in this plan |
| Governing decisions | Gate ledger O39 (per-service relay) and O40 (OD-1: no automatic relay-side DLQ), both 2026-10-06, merged in PR #531 (`c41385b`). Ingestion approval of the per-service relay, 2026-10-02 (`docs/architecture/ingestion-service-architecture.md`). Build plan units 53 and 54 (`sequential-service-build-plan.md` lines 131–132). Repository contract `.claude/CLAUDE.md` |
| Source facts | `docs/Engineering Documents/temporal-nats-worker-scope.md` §2.1 rules 2–5, §2.4, §8, §9; `services/nats-jetstream/` (streams, generated users, live drill); `docs/evidence/veridex-messaging/nats-jetstream-live-drill-2026-10-06.md`; `services/auth-service/migrations/002_rls_policies.up.sql`, `031_grant_auth_app.up.sql`; `kubernetes/platform/databases/auth/10-cluster.yaml`; `kubernetes/applications/auth-service/deployment.yaml`; `nats.go@v1.51.0/jetstream/publish.go`, `jetstream_options.go`; `nats-server@v2.14.7/server/stream.go`; reference repo `caribrefresh-source/k3s-ha@2f269e8` `services/data-consistency/internal/relay/relay.go` and `internal/store/outbox.go` (read-only) | <!-- provider-drift-ok: cites the read-only reference repository as migration source, deploys nothing there -->
| Review | Three Tier-2 adversarial passes, all FAIL and fixable in the document (`docs/evidence/unit-54/plan-review-2026-10-06.md`). Revisions 2, 3 and 4 apply passes 1, 2 and 3. Passes 2 and 3 ran their attacks on a real PostgreSQL 18.6. Dispositions in section 17 |
| Supersedes | Revisions 1 (`2396b4a`), 2 (`304c3ef`) and 3 (`ceaee49`) of this document, PR #529 |

This plan follows `docs/planning-standard.md`. It is one phase (OB-1).
Deliverable and Exit Gate numbers start at D1 and EG1. Revision 1's live
drill (D12, EG13) is **withdrawn** and its IDs stay reserved. It would have
rolled all three NATS servers twice for a test user (review H4). The first
live proof is made in unit 55, with ingestion-service's real NATS user.

# Phase OB-1

## 1. Objective

Give every service that publishes events one shared, tested way to do it:

- **Unit 53 (contract):** a service writes its business change and an outbox
  row in **one** database transaction. The contract fixes the table, the
  envelope on the wire, the subject, the event ID, retention, the metrics and
  the operator park action.
- **Unit 54 (relay):** each publishing service runs the relay as library code
  inside its own process. The relay reads **only its own service's outbox**.
  It publishes to NATS JetStream as that service's own NATS user, which may
  publish only the event types that service writes.

Done means:

- The library is proven against real PostgreSQL 18 and a real
  `nats-server` 2.14.7. The proof covers:
  - crash windows;
  - stored-but-unacknowledged publishes;
  - refused publishes;
  - duplicate delivery;
  - an idempotent consumer;
  - database bypass attempts.
- A fixture service, built only from the adoption guide, passes the same
  tests in CI.

The first real service (ingestion-service, unit 55) then adopts it and makes
the first live proof.

## 2. Preconditions and Dependencies

- **JetStream infrastructure: Verified.** VERIFIED: live drill, 2026-10-06,
  31/31 checks
  (`docs/evidence/veridex-messaging/nats-jetstream-live-drill-2026-10-06.md`).
  The drill showed the live `deadletter-mover` and `reconciler` users being
  refused the specific out-of-scope subjects it tried.
- **Relay ownership: decided** (ledger O39, per-service; PR #531, merged).
- **OD-1: decided** (ledger O40): no automatic relay-side DLQ. This resolved
  a real conflict with the ingestion plan. Its v0.13 deliverable 50 and exit
  gate 32 required "moves poison events to DLQ" (VERIFIED,
  `enterprise-ingestion-service-plan.md` lines 232 and 527). PR #531 rewords
  them in ingestion plan v0.14.
- **No publishing service exists yet.** VERIFIED: no service in this
  repository writes outbox rows. auth-service has no outbox; its
  `tenant_admin.*` names are audit actions (scope §1).
- **No cluster dependency.** This plan changes nothing in the cluster.

## 3. Scope

### 3.1 In Scope

- The outbox table template, which each service copies into its own
  migrations directory. It includes:
  - CHECK constraints;
  - the update guard trigger;
  - grants and RLS;
  - the append-only park audit table and the park functions;
  - the CNPG managed-role snippets for the relay and operator roles.
- A Go library, `packages/go/outbox`, that provides:
  - `Write`, which takes a `pgx.Tx`, so it cannot run outside a transaction;
  - a per-event-type schema registry, the allowlist of what `data` may hold;
  - the relay loop, which owns its own NATS connection and JetStream context;
  - the retention sweep;
  - metrics.
- The event envelope and subject rule (unit 53 contract).
- Tests against real PostgreSQL 18 and an embedded `nats-server` 2.14.7: unit,
  integration and adversarial (section 13).
- A subject and permission CI check (D9). Every subject a service can write
  must map to exactly one declared stream and appear in exactly one NATS
  user's publish list. It runs on the library's fixtures now and on each
  adopter later.
- A fixture adopter module built only from `ADOPTING.md`, built and tested in
  CI, and a step-to-check map for the guide.

### 3.2 Out of Scope

- **Adoption by any real service.** Each service adopts the library in its
  own unit, starting with ingestion-service (unit 55). Unit 55 also makes the
  first live proof (section 7.6).
- **Real consumers.** Each consuming service owns its handlers. This plan
  proves the idempotent-consumer pattern on a fixture only (EG15, EG17).
- **notification-service's direct publisher.** It reads its own
  `email_delivery_events` table today. It moves to this library in its own
  migration.
- **Level-based subject partitioning** (the ingestion plan's partitioning
  deliverable). The contract stores the subject on the row, so that scheme
  changes only the service's subject function and the subject CHECK
  (section 8.2).
- **A tenant or user event stream** (scope §2.4).
- **Changing stream settings.** The 2-minute duplicate window stays. The
  relay is designed around it, and consumers dedupe beyond it (section 8.4).

### 3.3 Prohibited Shortcuts

- Publishing with core NATS (`Publish`) instead of a JetStream publish that
  waits for the stream's ack.
- Publishing asynchronously without a per-message ack timeout (review H2).
- Sharing the relay's JetStream context with other code (review R2-14).
- Marking a row published before the stream acks it. The one exception is an
  ack flagged `Duplicate`, which means the stream already has the message.
- Any automatic path that removes, parks or skips a row. Only the audited
  operator park action may take a row out of the publish queue. The
  per-subject circuit breaker (section 8.4) only delays rows; it never marks,
  parks or deletes them.
- One relay reading another service's outbox, or a shared outbox table.
- A relay role with `BYPASSRLS` or superuser rights, or a table-wide `INSERT`
  for the application role.
- `EXECUTE` on the park functions for `PUBLIC` or any runtime role.
- Giving the relay's NATS user a wildcard broader than the service's own event
  types.
- Event data outside the registered schema for its event type.
- Reordering exit-gate test data so that a gate passes; EG7 in particular
  stays as written (review R2-03).
- Calling integration tests "production validation". This plan reaches
  "Verified (integration class; no live target exists)", never a bare
  "Verified". Live proof belongs to unit 55.

## 4. Processes Activated

| Process | Owner | Trigger | Inputs | Outputs | Failure destination | Change |
| --- | --- | --- | --- | --- | --- | --- |
| Outbox write | Publishing service | Business change | `pgx.Tx`, registered event type, tenant, IDs-only data | One `outbox` row in the same transaction | Transaction rolls back with the business change | `NEW` |
| Outbox relay | Publishing service (library) | Continuous: claims again at once when a batch was full, else after 1 s | Due, unparked, unpublished rows of this service only; fresh rows first | JetStream message with `Nats-Msg-Id` = row ID; row marked published | Row stays unpublished; capped backoff; per-subject breaker; alerts by age and attempts; operator may park (O40) | `NEW` |
| Retention sweep | Publishing service (library) | Hourly | Published rows older than 7 days | Rows deleted in batches | Retried next hour; alert on backlog | `NEW` |
| Park / unpark | A person holding the service's `<service>_outbox_operator` role through breakglass | Recorded decision | Row ID, reason, ticket | Row excluded from, or returned to, the relay; append-only audit row with `session_user` | Manual | `NEW` |

## 5. Invariants

1. A business change and its outbox row commit together or not at all.
2. A row is marked published only after JetStream acknowledges the message
   into a stream. An ack flagged `Duplicate` counts.
3. Every committed row is published at least once, unless an operator parks it
   through the audited park function.
   - No runtime role can drop, skip, backdate or indefinitely defer an
     unpublished row.
   - The database enforces this with column grants, policies, CHECK
     constraints and an update guard trigger.
   - The table owner can still bypass all of it (section 15).
4. A message's `Nats-Msg-Id` is the outbox row ID.
   - The stream's duplicate window runs 2 minutes from when the stream
     **first stored** that ID, and is never refreshed (VERIFIED:
     nats-server 2.14.7 `server/stream.go`; `checkMsgId` only reads).
   - So the stream keeps one copy only when the first retry after a stored
     publish lands within those 2 minutes.
   - If that retry also fails, a later retry can store another copy. This
     design does not bound the number of copies. Consumers dedupe by envelope
     `id` (EG15, EG17).
5. A service's relay reads and changes only its own service's `outbox` table,
   through a role that can do nothing else.
6. The application role can insert only the business columns of outbox rows,
   and only for the current tenant. It cannot read, update, delete or park
   them.
7. Event data matches its event type's registered schema: IDs, enumerations,
   integers, booleans and timestamps only. No free text, content or personal
   data. `Write` enforces the schema; the database enforces only the shape:
   token formats, lengths and sizes (review R2-05).
8. Every subject a service can write is in exactly one declared stream and in
   exactly one NATS user's publish list.
9. Consumers may get duplicates and out-of-order events. This plan promises no
   exactly-once delivery and no ordering (scope rules 5 and 6).

## 6. Deliverables

| ID | Deliverable | Type | Owner | Repository path | Depends on |
| --- | --- | --- | --- | --- | --- |
| D1 | Outbox contract: table, constraints, guard trigger, grants, RLS, envelope, subject rule, schema registry, retention, park action, metrics (sections 8.2–8.4, 10) | contract | Platform Engineering | `packages/go/outbox/CONTRACT.md` | None |
| D2 | Migration template (up/down) plus CNPG managed-role snippets for the relay and operator roles. The template contains: the table and its CHECK constraints; the update guard trigger; indexes; `REVOKE ALL`, then column-level grants; RLS policies (relay read; relay update of unpublished, unparked rows only; delete-only policy for retention); the append-only park audit table; the hardened park functions (`REVOKE EXECUTE FROM PUBLIC`, empty `search_path`) | migration | Platform Engineering | `packages/go/outbox/migrations/` | D1 |
| D3 | `Write(ctx, tx pgx.Tx, Event)` with a per-event-type schema registry (allowlist), subject validation, UUIDv7 IDs, and a 12 KiB compact-JSON cap. The database allows 16 KiB, so the code limit always trips first | code | Platform Engineering | `packages/go/outbox/` | D1 |
| D4 | Relay loop (section 8.4): lease-based claim in a short transaction, fresh rows first with a capped retry share; publish outside any transaction on the relay's own NATS connection and JetStream context, with a 5 s per-message ack timeout; one result goroutine marks rows in short statements; a `Duplicate` ack counts as success; capped backoff; per-subject circuit breaker; pending-count check | code | Platform Engineering | `packages/go/outbox/` | D1, O40 |
| D5 | Retention sweep: published rows older than 7 days, batched deletes, under the delete-only policy | code | Platform Engineering | `packages/go/outbox/` | D1 |
| D6 | Metrics and alert rule templates (section 10) | code/manifest template | Platform Engineering | `packages/go/outbox/`, `packages/go/outbox/alerts/` | D4, D5 |
| D7 | Integration tests against PostgreSQL 18 (the CNPG image's major version) and embedded `nats-server` 2.14.7 with generated users | test | Platform Engineering | `packages/go/outbox/` | D2–D5 |
| D8 | Adversarial tests. Relay: crash with leased rows, stored-but-unacknowledged publish, copies outside the duplicate window, more than 4,000 refused publishes, two relays on one table, missing stream. Database: grant, RLS, trigger and CHECK bypass attempts. Park functions: `PUBLIC` execute, temp-table shadowing, forged actor, park of a published or nonexistent row | test | Platform Engineering | `packages/go/outbox/` | D7 |
| D9 | Subject and permission CI check: each subject a service's subject function can build maps to exactly one stream, appears in that service's NATS user publish list, and appears in no other user's list | code/CI | Platform Engineering | `packages/go/outbox/cmd/check-subjects`, workflow | D1 |
| D10 | CI workflow for the library and the fixture adopter: fmt, vet, unit and integration tests with a digest-pinned `postgres:18` image, the guide-step mutation job (EG14), and the fixture adopter's build and tests | CI | Platform Engineering | `.github/workflows/outbox.yml` | D7, D8, D11 |
| D11 | Adoption guide, a fixture adopter module built only from it, and a table that maps every guide step either to the check that fails when the step is missing or to a named manual review where CI cannot see it (EG14). The guide covers: copy the migration; declare the CNPG relay and operator roles; declare the NATS user; register event schemas; wire `Write` and `Relay`; add alerts; build from the repository root with only the service and the library in context; add `packages/go/outbox/**` to the service workflow's path filters; add a standing outbox-privilege test; the CNPG restore step (section 9) | runbook/test | Platform Engineering | `packages/go/outbox/ADOPTING.md`, `packages/go/outbox/internal/fixtureadopter/` | D1–D6 |
| D12 | **Withdrawn** (review H4). Was the live relay drill; the live proof moves to unit 55 | — | — | — | — |
| D13 | Build proof: the fixture adopter builds cold (`--no-cache`) from a repository-root context that holds only the adopter and the library, with the `replace` resolving under `-mod=readonly` | test | Platform Engineering | `packages/go/outbox/internal/fixtureadopter/Dockerfile`, CI | D3, D11 |
| D14 | Idempotent fixture consumer (scope Example 3: processed-event marker and effect in one transaction). It proves at-least-once delivery plus idempotent effects, as build plan unit 54 requires | test | Platform Engineering | `packages/go/outbox/internal/fixtureconsumer/` | D7 |

## 7. Capability Maturity

Every material capability is evaluated against all six cumulative states:

- **Specified:** present in the architecture.
- **Coded:** substantive source exists.
- **Declared:** GitOps manifests exist and are reachable from a parent application.
- **Reconciled:** an Argo CD `Application` exists in the target cluster.
- **Running:** desired workloads are available and Services have ready EndpointSlices.
- **Verified:** the unit-specific functional and failure tests pass with retained evidence.

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required state | Evidence |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- | --- |
| Outbox contract (unit 53) | Yes | No | N/A | N/A | N/A | No | `Verified (integration class; no live target exists)` | D1, D7, D8, D11 |
| Relay library (unit 54) | Yes | No | N/A | N/A | N/A | No | `Verified (integration class; no live target exists)` | D4, D7, D8, D14 |
| Relay in a real service | Yes | No | No | No | No | No | Out of scope here. Reaches `Verified` live in each adopting unit, first unit 55 | — |

Why `N/A`: the contract and the library are code and documents with no
workload of their own. They run only inside an adopting service, so Declared,
Reconciled and Running belong to that service's unit. That is also why their
Verified state here is **integration class**, not live. Section 7.6 lists what
the live state still needs.

### 7.1 Specified

Specified: Yes. Sources: scope §2.1 rules 2–5, §2.4 and §9; this plan; ledger
O39 and O40.

### 7.2 Coded

Coded needs D2–D6, D9, D11, D13 and D14. The tests must have run, not merely
exist (D7, D8, D10).

### 7.3 Declared

Not applicable in this plan: there are no manifests. Each adopting unit
declares its NATS user, CNPG relay and operator roles, and alerts.

### 7.4 Reconciled

Not applicable in this plan, for the same reason.

### 7.5 Running

Not applicable in this plan, for the same reason.

### 7.6 Verified

- Gates EG1–EG12 and EG14–EG17 must pass in CI. The run's results are copied
  into `docs/evidence/unit-54/`.
- The state is recorded as "Verified (integration class; no live target
  exists)", never as a bare "Verified".
- "Outbox event delivery" is not live-Verified anywhere until unit 55 closes.

Limits, stated in the evidence:

- the broker is an embedded `nats-server`, not the live cluster;
- the database is PostgreSQL 18 in CI, not CNPG.

Unit 55 makes the first live proof, against its real CNPG database and its
real NATS user. Ledger O39 makes the following unit 55 closure preconditions:

- EG1–EG7 and EG16 again, live;
- a live refused-publish check;
- the CNPG restore step (section 9).

## 8. Technical Detail

### 8.1 Architecture and Ownership

```text
service process
  business handler --pgx.Tx--> outbox.Write --(same transaction)--> outbox table
  outbox.Relay --relay DB role--> outbox table (this service only)
               --own NATS connection, user <service>--> JetStream (declared streams)
person (breakglass) --<service>_outbox_operator--> outbox_park() / outbox_unpark()
                                                   --> outbox + outbox_park_audit
```

- **Library location.** The library is its own Go module,
  `github.com/veridexaicom-source/veridex-platform/packages/go/outbox`.
  Services import it through a `replace` directive to the local path.
- **Build context.** Today each service image builds with its own directory
  as the context (VERIFIED: `services/auth-service/Dockerfile`, and the
  `nats-jetstream` workflow's working directory). No `replace` directive
  exists today (VERIFIED). Adopters will build from the repository root, with
  a context limited to the service and the library. D13 proves this works.
- **CI coupling.** Service workflows filter on their own path (VERIFIED:
  `nats-jetstream.yml`). Every adopter therefore adds `packages/go/outbox/**`
  to its path filters (D11), so a library change re-tests and rebuilds every
  adopter.
- **NATS connection.** The relay builds its own NATS connection and JetStream
  context from configuration the adopter passes in. The connection sets:
  - `CustomInboxPrefix("_INBOX_<user>")`;
  - an error handler that counts permission violations;
  - `WithPublishAsyncTimeout(5s)`.

  At startup the relay checks that the timeout is set. It never accepts a
  shared context, because the async timeout and the pending count belong to
  each JetStream context (VERIFIED: `jetstream_options.go` lines 60–66,
  `publish.go` lines 651–655; review R2-14).
- **Rejected alternatives.**
  - *One central relay* (the reference repo's data-consistency service). It
    needs credentials for every service database, cross-tenant reads and
    publish rights on all of `veridex.>`. Rejected by O39.
  - *A Temporal activity relay.* It turns every event into a workflow run,
    and it does not cover services that do not use Temporal.
  - *Vendored copies of the library in each service.* The copies drift.
  - *A NATS operator.* NACK is not in the Approved Stack.

### 8.2 State and Data Model

Each service database gets one `outbox` table (D2):

| Column | Type | Rule |
| --- | --- | --- |
| `id` | `uuid` PK | CHECK `uuid_extract_version(id) = 7`. Generated by `Write`; becomes `Nats-Msg-Id` and the envelope `id`. The time bound that stops an ID being replayed after retention (review R2-12) is in the application role's insert policy, not here. A CHECK that reads the clock rejects older rows on any logical reload; pass 3 proved this on PostgreSQL 18.6 (R3-02) |
| `tenant_id` | `uuid NOT NULL` | RLS `WITH CHECK`: must equal `current_setting('app.current_tenant_id')`, which fails closed when unset |
| `aggregate_type` | `text NOT NULL` | CHECK `aggregate_type ~ '^[a-z][a-z0-9_-]{0,62}$'` |
| `aggregate_id` | `uuid NOT NULL` | |
| `event_type` | `text NOT NULL` | CHECK `event_type ~ '^[A-Za-z][A-Za-z0-9_-]{0,62}(\.[A-Za-z0-9_-]{1,63}){0,3}$'`. Migrated types keep their names; new types end in `.v1` (scope §2.2) |
| `envelope_version` | `smallint NOT NULL DEFAULT 1` | CHECK `= 1`. Changes only through a new plan |
| `subject` | `text NOT NULL` | CHECK `length(subject) <= 255 AND subject = 'veridex.' || aggregate_type || '.' || event_type`. That is the scope §2.2 rule. A later subject scheme relaxes this CHECK in an expand migration |
| `data` | `jsonb NOT NULL` | CHECK `jsonb_typeof(data) = 'object' AND octet_length(data::text) <= 16384`. `Write` caps compact JSON at 12 KiB, leaving margin for jsonb's longer text form (review R2-13) |
| `occurred_at` | `timestamptz NOT NULL DEFAULT clock_timestamp()` | Not writable by the application role |
| `published_at` | `timestamptz NULL` | CHECK `published_at IS NULL OR published_at >= occurred_at`. The guard trigger allows only NULL → about `clock_timestamp()`, once |
| `attempt_count` | `int NOT NULL DEFAULT 0` | The guard trigger allows only +1 per update |
| `next_attempt_at` | `timestamptz NOT NULL DEFAULT clock_timestamp()` | The guard trigger caps it at `clock_timestamp() + 2 minutes` |
| `last_error_class` | `text NULL` | Relay only. One of `timeout`, `no_stream`, `nats_error` or `unknown` |
| `last_error` | `text NULL` | Relay only. At most 1 KiB, never payload content |
| `parked_at` | `timestamptz NULL` | Park functions only; the guard trigger rejects any other change |

**Update guard trigger.** A `BEFORE UPDATE` trigger on `outbox`, owned by the
table owner, rejects a change unless every rule below holds (review R2-02):

- `published_at` changes only from NULL to a value within 5 s of
  `clock_timestamp()`, and never again;
- `next_attempt_at` is at most `clock_timestamp() + 2 minutes`;
- `attempt_count` changes by 0 or +1;
- `parked_at` changes only inside the park functions. They set a
  transaction-local flag (`set_config('outbox.park', 'on', true)`) that the
  trigger checks. A runtime role calling `set_config` directly gains nothing,
  because it has no `UPDATE` grant on `parked_at` (EG5 tests both).

So the relay cannot backdate a row into retention and delete it, and cannot
defer a row forever. Revision 2 allowed both, and the pass-2 reviewer proved
them on PostgreSQL 18.6.

**Indexes:**

- `(attempt_count, next_attempt_at, id) WHERE published_at IS NULL AND parked_at IS NULL`, for both claim lanes;
- `(published_at) WHERE published_at IS NOT NULL`, for retention.

**`outbox_park_audit`** is append-only:

- Columns: `id`, `outbox_id`, `action` (`park` or `unpark`), `actor`,
  `reason`, `ticket` and `at`.
- `actor` is always `session_user`, the person's login role. It is never a
  parameter.
- `reason` and `ticket` must be non-empty.
- A row trigger rejects `UPDATE` and `DELETE`. A statement trigger rejects `TRUNCATE`, which row triggers do not see (R3-03, proven on 18.6).
- There is no foreign key to `outbox`, because one would block retention.
- No runtime role can read it.

**Roles, grants and RLS:**

- **Roles come from CNPG, not the migration.** Each role is a CNPG managed
  role in the service's `Cluster` spec (`.spec.managed.roles`, `bypassrls:
  false`), like `auth_app` today (VERIFIED:
  `kubernetes/platform/databases/auth/10-cluster.yaml`). The roles are:
  - the application role;
  - `<service>_outbox_relay`, a login role with a `passwordSecret`;
  - `<service>_outbox_operator`, `NOLOGIN`. It is granted only to **named, per-person** login roles. Each is a CNPG managed role with `login: false`, switched to `login: true` for the duration of a breakglass session.
    A shared login, and above all the `postgres` superuser through `kubectl cnpg psql`, must never be used to park. It would make `session_user` name no real person, and a superuser bypasses every control here (R3-04).

  The migration only grants and revokes.
- **Default and bulk privileges are overridden.** auth-service's migration
  `031_grant_auth_app.up.sql` uses both `GRANT ... ON ALL TABLES IN SCHEMA
  public` and `ALTER DEFAULT PRIVILEGES` for `auth_app` (VERIFIED). So D2:
  1. runs `REVOKE ALL ON outbox, outbox_park_audit FROM <app role>, <relay role>`
     after `CREATE TABLE`, because default privileges fire at `CREATE`;
  2. grants only what is listed below;
  3. relies on each adopter adding a standing CI test that checks the outbox
     privileges at its latest migration (D11). A later bulk `GRANT` then
     fails CI instead of silently re-granting.
- **Application role:**
  - `GRANT INSERT (id, tenant_id, aggregate_type, aggregate_id, event_type, subject, data)`
    only (review H1);
  - policy `outbox_tenant_insert` `FOR INSERT TO <app role> WITH CHECK (tenant_id = current_setting('app.current_tenant_id')::uuid AND uuid_extract_timestamp(id) BETWEEN clock_timestamp() - interval '5 minutes' AND clock_timestamp() + interval '1 minute')`.
    Policies do not apply to the owner, so a restore that runs as the owner reloads old rows, while the application role still cannot insert a stale or future ID (proven on 18.6);
  - `Write` uses a plain `INSERT`, with no `RETURNING` and no `ON CONFLICT`,
    because both would need `SELECT`.
- **Relay role:**
  - `GRANT SELECT`, `UPDATE (published_at, attempt_count, next_attempt_at, last_error_class, last_error)`
    and `DELETE` on `outbox` only;
  - nothing on any other table.
- **Relay policies.** A PostgreSQL policy covers one command, so there are
  three:
  - `outbox_relay_select` `FOR SELECT TO <relay role> USING (true)`. Reading
    parked rows is needed for the parked-row gauge;
  - `outbox_relay_update` `FOR UPDATE TO <relay role> USING (published_at IS NULL AND parked_at IS NULL) WITH CHECK (parked_at IS NULL)`.
    The `WITH CHECK` must be explicit. Without it, PostgreSQL applies `USING` to the new row as well, so a row that becomes published fails its own policy and the relay can never mark anything published. Pass 3 proved this on 18.6 (R3-01). `USING` still stops the relay touching a published row, so it cannot un-publish one;
  - `outbox_relay_delete` `FOR DELETE TO <relay role> USING (published_at IS NOT NULL AND published_at < clock_timestamp() - interval '7 days')`.
    The guard trigger keeps `published_at` honest, so this policy cannot be
    gamed.
- **Park functions** `outbox_park(id, reason, ticket)` and
  `outbox_unpark(id, reason, ticket)` (reviews R2-01, R2-07):
  - `SECURITY DEFINER`, owned by the table owner, with
    `SET search_path = ''` and every object schema-qualified. This defeats
    temp-table shadowing;
  - `REVOKE EXECUTE ... FROM PUBLIC`, then `GRANT EXECUTE` to
    `<service>_outbox_operator` only;
  - each locks the row with `FOR UPDATE NOWAIT`;
  - park requires `published_at IS NULL AND parked_at IS NULL`, and unpark
    requires `parked_at IS NOT NULL`;
  - each raises an error if zero rows change, which also refuses a
    nonexistent ID;
  - each writes the audit row in the same transaction.
- **Owner policy.** The table uses `FORCE ROW LEVEL SECURITY`, so the owner
  role needs its own policy, `outbox_owner_all TO <owner role> USING (true)`,
  for the park functions to see rows.
- **Owner bypass, stated honestly.** The owner role is also the migration
  credential (VERIFIED: the `migrate` init container in
  `kubernetes/applications/auth-service/deployment.yaml`). It can change
  rows, disable RLS or drop the triggers without any audit record. That is a
  residual risk (section 15), not a control this plan provides.
- **Shared pod, stated honestly.** The application and relay credentials sit
  in the same pod. The split protects against SQL injection through the
  application pool and against code mistakes. It does not protect against a
  compromised process.

**Retention.** Published rows are deleted after 7 days, matching every event
stream's `max_age` (VERIFIED: `services/nats-jetstream/declarations/streams/*.json`;
`DEADLETTER` keeps 30 days and has no outbox). The sweep's query and the
delete policy both exclude unpublished rows, so parked and unpublished rows
are never deleted.

### 8.3 API and Event Contracts

The message body is a JSON envelope (D1):

```json
{
  "envelope_version": 1,
  "id": "0192f0c4-...-uuidv7",
  "tenant_id": "uuid",
  "aggregate_type": "document",
  "aggregate_id": "uuid",
  "event_type": "document.uploaded",
  "occurred_at": "2026-10-06T12:00:00Z",
  "data": { "document_id": "uuid", "upload_id": "uuid" }
}
```

Headers:

- `Nats-Msg-Id`: the outbox row `id`.
- `Veridex-Tenant-Id`: lets a consumer route or reject the message before
  decoding it.
- `Veridex-Envelope-Version`: `1`.

**Schema registry** (D3, review M8):

- Each service registers every event type it writes. A registration gives the
  event type, its aggregate type, and the allowed `data` fields with their
  kinds: `uuid`, `enum(<values>)`, `int`, `bool` or `timestamp`. Nesting is
  allowed only for these kinds.
- `Write` rejects:
  - an unregistered event type;
  - an unknown field;
  - a value of the wrong kind;
  - any free-form string.
- The database cannot enforce the registry; it enforces only the shape
  checks in section 8.2 (review R2-05).

**Subject:**

- The rule is `veridex.<aggregate_type>.<event_type>` (scope §2.2). The
  service's subject function builds it, `Write` stores it, and a CHECK
  re-validates it. The relay publishes the stored subject unchanged.

**Compatibility:**

- Adding an optional field to a registered schema is compatible.
- Removing or renaming a field, or changing its meaning, needs a new event
  type with a new version suffix.
- Rows keep the subject and `envelope_version` they were written with, so
  mixed-version pods can share one table.

### 8.4 Transactions, Idempotency, and Ordering

**Write.** `Write` takes a `pgx.Tx`, so it cannot run outside the caller's
transaction. When an event fails validation, `Write` returns an error and the
caller's transaction rolls back. The database CHECKs refuse wrongly shaped
rows even from SQL that skips `Write`. They do not check the schema registry.

**Relay design (D4).** Leases replace revision 2's long transaction (reviews
R2-03, R2-06).

1. **Claim, in one short transaction, as the relay role.** Two lanes, each
   with `FOR UPDATE SKIP LOCKED`:
   - the **fresh lane** takes up to 100 rows with `attempt_count = 0`;
   - the **retry lane** takes up to 20 rows with `attempt_count > 0`.

   Each lane selects rows with `published_at IS NULL AND parked_at IS NULL
   AND next_attempt_at <= clock_timestamp()`, skips subjects whose breaker is
   open, and orders by `next_attempt_at, id`. Claimed rows are updated with
   `attempt_count = attempt_count + 1` and
   `next_attempt_at = clock_timestamp() + interval '30 seconds'` (the
   lease). The transaction then commits.
2. **Publish outside any transaction.** The relay publishes each claimed row
   asynchronously on its own JetStream context, with `Nats-Msg-Id` = `id`
   and a **5-second per-message ack timeout**. Without that timeout, nats.go
   v1.51 never expires an async publish that gets no reply, such as a refused
   subject. After 4,000 pending, every publish fails with
   `ErrTooManyStalledMsgs` (VERIFIED: `nats.go@v1.51.0/jetstream/publish.go`
   lines 318–356; `jetstream.go` line 485; review H2).
3. **Mark results from one goroutine.** A single result goroutine receives
   every outcome and writes short autocommit statements, batched with
   `unnest()`. No transaction is shared between goroutines.
   - Ack, or ack flagged `Duplicate`:
     `UPDATE ... SET published_at = clock_timestamp() WHERE id = ANY($1) AND published_at IS NULL`.
   - Error or timeout: set `last_error_class` and `last_error`, and set
     `next_attempt_at = clock_timestamp() + least(2^attempt_count seconds, 60 seconds) + random jitter (up to 10 seconds)`.
4. **Keep going.** The relay claims the next batch at once while fewer than
   500 publishes are in flight and the last claim was full. Otherwise it
   waits 1 s. The target throughput is at least 1,000 rows per second per pod,
   measured in D7 (review R2-10).
5. **Per-subject circuit breaker.**
   - After 20 consecutive failures on one subject, the relay stops claiming
     that subject for 30 seconds, then probes it with one row.
   - The breaker never touches the delayed rows. They stay unpublished and
     unchanged, and they still count toward the age and stuck alerts.
   - This stops one refused event type from delaying every other event
     (review R2-03).
6. **Pending check.** Each loop checks that the context's pending count is at
   most the in-flight count. A mismatch is logged and counted.

**Duplicate model, stated honestly** (review R2-04):

- **Late ack.** The message is stored, but its ack misses the 5-second
  timeout. The first retry comes at most about 75 seconds after the store
  (5 s timeout, 60 s cap, 10 s jitter). That is inside the 2-minute window,
  so the stream answers `Duplicate` and the row is marked.
- **A retry that fails too** (another timeout, or a disconnect). The next
  retry can land more than 2 minutes after the store. The stream then keeps
  a second copy.
- **Crash with leased rows.** Another relay, or the restarted one, reclaims
  the rows after the 30-second lease, inside the window, so there is no copy.
  If every relay of the service stays down for more than 2 minutes after a
  stored publish, there is a copy.
- **Consumers dedupe** by envelope `id` whenever the stream holds more than
  one copy. EG15 proves this for crash replays and EG17 for copies outside
  the window.

**Two or more relays** (several pods of one service): `SKIP LOCKED` gives each
row to one claimer, and the lease keeps it from being reclaimed while its
publish is in flight. No leader election is needed.

**Transaction time.** The claim transaction holds locks only for its own
statements. No transaction stays open while the relay waits for NATS.

**Ordering.** Not promised (invariant 9). Fresh rows go first, and retries
follow later rows.

**OD-1, decided (ledger O40): no automatic relay-side DLQ.** A row that cannot
be published stays in the outbox:

- it is retried with capped backoff, about once a minute;
- it raises alerts by age and by attempt count, labelled by failure class
  (section 10);
- it delays no other row, because of the fresh lane, the capped retry share
  and the per-subject breaker;
- only an operator's audited park takes it out of the queue, and unpark puts
  it back.

Why:

1. **Validation happens at write time.** `Write`, the schema registry and the
   CHECK constraints refuse bad rows. A NATS rejection for size cannot happen:
   the caps are far below the server's `max_payload` (VERIFIED: the rendered
   `nats.yaml` sets none, so the server default of 1 MiB applies,
   DOCUMENTED). So the failures a relay meets are platform faults: NATS down,
   a missing stream, or a missing permission. Those are fixed by fixing the
   platform. Moving the row aside would hide the fault and add a manual replay
   step.
2. **One replay store.** A second dead-letter store next to the `DEADLETTER`
   stream would give the same data two recovery mechanisms (CLAUDE.md §9
   point 3). Parking is a state of the row, not a second store. Consumer-side
   poison messages still go to `DEADLETTER`.
3. **Industry practice** (ASSUMED: from general knowledge, not checked against
   cited documentation; review R2-15). Debezium's default
   `errors.tolerance=none` stops a source connector instead of dropping or
   dead-lettering. Kafka Connect offers a dead-letter queue only for sink
   connectors. Outbox-pattern guidance puts poison handling at the consumer.

PR #531 rewords ingestion plan v0.14 (deliverable 50, exit gate 32 and three
table rows) to match.

### 8.5 Runtime and Capacity Model

- The relay runs inside the service process, as one claim loop and one result
  goroutine per pod.
- CPU and memory are ASSUMED small next to the service, and are measured in
  D7 at 1,000 rows per second. A service's requests are not raised without a
  measurement.
- Database load per pod:
  - one claim transaction per loop, using the partial index;
  - batched result updates;
  - one hourly batched delete.
- The table-wide gauges come from one query per minute in the sweep
  goroutine, not on every scrape (review L8).
- Backpressure:
  - in-flight publishes are capped at 500;
  - if NATS is slow, rows time out individually and back off;
  - business writes are never blocked;
  - the outbox grows until NATS recovers, and the age alert fires.
- A stuck row costs one publish attempt a minute.
- JetStream capacity is unchanged; the stream budget is scope §2.4's.

## 9. Failure Model

| Failure | Durable state | Caller result | Retry/recovery owner | Reconciliation | Alert threshold |
| --- | --- | --- | --- | --- | --- |
| Business transaction fails | Neither change nor row | Error to caller | Caller | None needed | Service's own error rate |
| Invalid event at write | Neither (rolled back by `Write` or a CHECK) | Error to caller | Service developer | CI tests | Service's own error rate |
| NATS unavailable | Row unpublished | Business call already succeeded | Relay backoff | Automatic on recovery | Oldest unpublished > 2 min warning, > 10 min page |
| Subject has no stream | Row unpublished, class `no_stream` | Succeeded | Operator: add the stream or fix the subject | Relay retries until fixed; breaker limits the cost | Age alert, plus attempts ≥ 10 by class. D9 should prevent this |
| Relay NATS user lacks the subject | Row unpublished, class `timeout`; the permission-violation counter rises | Succeeded | Operator: fix the user declaration | Relay retries; breaker limits the cost | Same as above, plus any permission violation. D9 should prevent this |
| Ack later than 5 s | Message in stream; row retried | Succeeded | Relay, within about 75 s | Stream dedup returns a `Duplicate` ack | None alone; the timeout rate is a metric |
| A second failed retry after a stored publish | Second copy in stream | Succeeded | Consumer | Consumer dedup by envelope `id` (EG17) | None alone |
| Relay crashes with leased rows | Messages possibly in stream; rows leased | Succeeded | Any relay after the 30 s lease | Stream dedup inside 2 min, else consumer dedup | None (expected) |
| A row that can never be published | Row unpublished, attempts climbing | Succeeded | Owner decides: fix the platform, or park through the audited function | Unpark returns the row | Attempts ≥ 10 by class |
| Retention sweep fails | Published rows kept longer | Succeeded | Next hourly run | Automatic | Published rows > 2× daily volume |
| Database unavailable | Business writes fail; relay idle | Error to caller | Service and CNPG | CNPG recovery | Service and CNPG alerts |
| CNPG point-in-time restore of an adopter's database (review M9) | Outbox rolled back to the restore point. The stream keeps events published after it, and unpublished rows at the restore point publish again | Not applicable | Adopter's restore runbook | Before writes reopen, the adopter compares the stream's last published `id` per subject with the restored outbox, and records which consumer effects refer to rolled-back changes. Consumers then re-reconcile from the owning service | Restore runbook step; part of each adopter's recovery drill |

## 10. Observability and SLOs

| SLI | SLO/threshold | Measurement | Alert | Dashboard |
| --- | --- | --- | --- | --- |
| Publish delay | 99% of rows published within 30 s of commit (PROPOSED) | `outbox_publish_delay_seconds` histogram (`published_at - occurred_at`, both from `clock_timestamp()`) | Burn-rate alert per service (D6 template) | Per-service Grafana panel |
| Oldest unpublished, unparked row age | < 2 min | `outbox_oldest_unpublished_age_seconds` gauge, excluding parked rows | Warning > 2 min, page > 10 min | Same |
| Stuck rows | 0 | `outbox_stuck_rows{class}` gauge (attempts ≥ 10, excluding parked rows) | Warning on > 0 | Same |
| Parked rows | 0 | `outbox_parked_rows` gauge | Warning for as long as any row is parked: a parked row is a recorded exception, not a resting state (review R2-16) | Same |
| Open breakers | 0 | `outbox_breaker_open{subject_aggregate}` gauge | Warning while open more than 5 min | Same |
| Publish outcome | Trend only | `outbox_publish_total{result}` (values `ok`, `duplicate`, `timeout`, `no_stream`, `nats_error`) | Non-ok ratio > 5% over 10 min | Same |
| Permission violations | 0 | `outbox_nats_permission_violations_total`, from the connection's error handler | Any increase | Same |
| Pending mismatch | 0 | `outbox_pending_mismatch_total` | Any increase | Same |
| Retention backlog | < 2× daily published volume | `outbox_published_rows` gauge | Warning on breach | Same |

- Labels are only `service`, `subject_aggregate` and `class`. They never
  carry a tenant or an ID.
- The table-wide gauges are emitted every minute by every pod, so alert rules
  use `max()` across pods, not `sum()`.

## 11. Security and Privacy

- **Authentication and authorization.**
  - Each service's relay uses its own NATS user. Its publish list holds only
    the service's own event types (scope §2.4).
  - The user has no stream or consumer management rights.
  - It subscribes only to its own reply inbox, `_INBOX_<user>.>` (VERIFIED:
    the user generator enforces own-inbox subscribe, `users.go`).
  - D9 checks the publish lists for uniqueness and against the subject
    function.
- **Tenant isolation and database bypasses.** EG5 attempts every bypass
  below, against the production-equivalent migration, with `031`-style bulk
  grants and default privileges applied both *before and after* the
  migration (review M2).
  - **Application role:**
    - select, update, delete or truncate;
    - insert for another tenant;
    - set a relay-only column;
    - call the park functions;
    - create a `pg_temp` shadow table, then call park;
    - call `set_config('outbox.park', 'on', true)`, then update `parked_at`.
  - **Relay role:**
    - backdate `published_at`, then delete;
    - set `next_attempt_at` to `infinity`;
    - change a published row;
    - update a non-granted column;
    - read another table;
    - call the park functions.
  - **`PUBLIC`:** calling the park functions.
  - **Operator role:** park a published row, park a nonexistent ID, give an
    empty reason, try to forge `actor`, and update or delete an audit row.
- **Network and workload identity.** Services reach NATS 4222 under the
  per-client label rules in scope §2.5. TLS to NATS is pinned with the NATS
  CA, as the mover does.
- **Secrets.** Each adopting service adds one NATS password and one relay
  database password. Both use SOPS + age and are registered in
  `docs/security/secret-register.yml` in the adopting unit. The operator role
  has no password; it is granted only through breakglass. This plan adds no
  secret.
- **Data and PII.**
  - The schema registry allows no free text (invariant 7). It is enforced in
    `Write` (EG8).
  - The database enforces only the shape.
  - JetStream is not encrypted at rest (VERIFIED: the rendered `nats.yaml`
    has no cipher or key). That is why this rule exists.
- **Abuse controls:**
  - a 12 KiB limit in code and 16 KiB in a CHECK;
  - UUIDv7 time-bound IDs;
  - batch, lane, in-flight, per-message timeout and breaker caps.
- **Audit.** Park and unpark write the append-only `outbox_park_audit`, with
  `session_user`, reason and ticket. The table owner can bypass it
  (section 15). Outbox rows themselves are not an audit log: they are deleted
  after 7 days.

## 12. Migration and Compatibility

- **Current to target.** Nothing publishes today, so there is no cutover.
  Each adopter applies D2 as a normal forward migration.
- **Database evolution.**
  - Changes are expand-only. A new column is added nullable or with a
    default, and the table is never rewritten.
  - A later subject scheme relaxes the subject CHECK in an expand migration.
  - Released migrations are never edited (CLAUDE.md §4).
  - Each adopter's standing privilege test (D11) guards against later bulk
    grants.
- **Mixed versions.** Rows keep their stored subject and `envelope_version`.
  A relay publishes any row, whichever pod version wrote it.
- **Event compatibility.** Section 8.3. D9 fails CI when a new subject has no
  stream or no publish permission.
- **Backfill.** None. Events are not backfilled for changes made before
  adoption.
- **Point of no return.** None in this plan. For a service, it is the first
  consumer that depends on its events, in that service's own unit.

## 13. Exit Gates

| ID | Assertion | Method/command | Proof class | Pass threshold | Deliverables |
| --- | --- | --- | --- | --- | --- |
| EG1 | A business change and its outbox row commit or roll back together | Integration test: forced rollback after `Write`; forced failure of `Write` | integration | 0 orphan rows and 0 changes without a row, over 1,000 runs | D2, D3, D7 |
| EG2 | Every committed row is published at least once | 10,000 rows; relay killed at random points 20 times; run to empty | integration | 10,000 distinct `id`s in the stream; 0 rows unpublished at the end | D4, D7 |
| EG3 | A stored but unacknowledged publish is recognised, not copied | Before the relay runs, publish each test row's message from outside the relay with the same `Nats-Msg-Id`. This simulates a stored publish whose ack was lost. Then run the relay | integration | Exactly 1 message per `id` in the stream; every row marked published through a `Duplicate` ack | D4, D8 |
| EG4 | Two relays never publish the same row twice in a run with no crash and no timeout, and no row is skipped | Two relays on one table, 10,000 rows. Each relay logs its claims; the test counts publish calls per `id` on the client side | integration | Client-side publish count per `id` = 1; every `id` published | D4, D7 |
| EG5 | Grants, CHECKs, the guard trigger, RLS and the park functions hold against every bypass in section 11 | The section 11 cases, with `031`-style grants applied before and after the migration | integration | Every attempt refused; each control action succeeds, including the relay marking an unpublished row published (catches R3-01) and the owner reloading a row older than 5 minutes (catches R3-02) | D2, D8 |
| EG6 | A missing stream never loses a row | Publish to a subject with no stream | integration | Row stays unpublished with class `no_stream`; it is published once the stream is added | D4, D8 |
| EG7 | Refused publishes cannot stall or starve the relay | Insert more than 4,000 rows on a subject the relay user may not publish, then 100 good rows, in that order | integration | Good rows published within 30 s; refused rows unpublished with class `timeout`; breaker opened for the refused subject; permission-violation counter > 0; no pending mismatch | D4, D8 |
| EG8 | Invalid events are rejected where each layer enforces them | Through `Write`: unregistered type, unknown field, wrong kind, free-text string, oversize. Through raw SQL as the application role: bad `aggregate_type` or `event_type` token, overlong subject, subject not matching aggregate and event type, wildcard, non-UUIDv7 or stale `id`, oversize, non-object | unit | All rejected, and the transaction rolls back. Free text inside `data` is listed in the evidence as enforced by `Write` only | D3, D2 |
| EG9 | Retention deletes only published rows past retention | Mixed rows; run the sweep; then the relay role's backdate-then-delete attack | integration | Only published rows older than 7 days deleted; the attack changes 0 rows | D5, D7 |
| EG10 | Metrics report the real state | Scrape during EG2, EG6 and EG7 with two relay pods, and with one parked row | integration | Gauges match database counts; parked rows are excluded from the age and stuck gauges and counted in the parked gauge; `max()` across pods equals the true value | D6, D7 |
| EG11 | Every writable subject maps to exactly one stream and exactly one user's publish list | D9 against fixtures: one good, a missing stream, an overlapping stream, a subject missing from the user, a subject in two users | static | The good fixture passes; the four bad fixtures each fail for the right reason | D9, D10 |
| EG12 | An adopter builds from a narrow repository-root context and resolves the library under `-mod=readonly` | D13 cold build (`--no-cache`) of the fixture adopter, with a check that the context holds only the adopter and the library | integration | Build succeeds and the context check passes; removing the library from the context fails the build | D13 |
| EG13 | **Withdrawn** (review H4). Was the live relay drill; moved to unit 55 | None | live_runtime | Not run | D12 |
| EG14 | Every adoption-guide step is checked | A mutation job removes each CI-checkable guide step from the fixture adopter in turn: privilege test, `Write`/`Relay` wiring, schema registration, alerts, D9 subject list, build context. Steps CI cannot see (path filter, CNPG roles, NATS user, restore step) are listed in the step-to-check map with a named manual reviewer | integration | Every mutation fails CI for the expected reason; every manual step has a named reviewer and a recorded result; the unmutated fixture passes EG1, EG2, EG5 and EG7 | D1, D11, D10 |
| EG15 | At-least-once delivery plus idempotent effects (build plan unit 54) | The fixture consumer (D14) reads every event from EG2's crash run and a forced replay, applying an effect counter per `id` | integration | Each `id`'s effect applied exactly once despite redeliveries | D14, D7 |
| EG16 | The park action is operator-only, audited, reversible and safe | As `<service>_outbox_operator`: park, then unpark, with reason and ticket. Then the attacks: park a published row, park a nonexistent ID, park while the relay holds the row lock, empty reason. Attempt park as `PUBLIC`, the application role and the relay role | integration | Operator: the row leaves the queue, returns, and publishes; audit rows record `session_user`. Every attack refused (the lock case with a `NOWAIT` error); the audit table is unchanged by refused calls | D2, D4, D8 |
| EG17 | Copies outside the duplicate window are absorbed by consumers | Stream with a 2 s duplicate window and a 1 h `max_age` (test only). A duplicate window may not exceed `max_age`; ASSUMED from NATS docs, and the test asserts that the stream is created. Publish a row's message from outside the relay, wait 3 s, then run the relay. The fixture consumer reads both copies | integration | The stream holds 2 copies of that `id`, matching the restated model; the consumer applies the effect once | D4, D14, D8 |

## 14. Rollback

### 14.1 Triggers and Authority

A failed exit gate blocks closure. Nothing deploys in this plan, so there is
nothing to roll back in production. Platform Engineering authorizes reverting
library commits.

### 14.2 Application and GitOps Reversal

Revert the library, migration template and CI commits. No GitOps state
changes.

### 14.3 Database and Data Handling

No production database is touched. The D2 down file is for development only.
Adopters never migrate down in production, the same rule as the OIDC rollout.

### 14.4 Event, Workflow, and Object Handling

Not applicable: this plan publishes only to embedded test brokers.

### 14.5 Rollback Verification

After a revert:

- `packages/go/outbox` is absent;
- `.github/workflows/outbox.yml` is absent;
- no service's `go.mod` references the library (`git grep`).

## 15. Residual Risks and Deferred Work

| Risk/work | Severity | Temporary control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |
| No live proof in this plan | Medium | Stated as "Verified (integration class; no live target exists)"; O39 makes the live gates unit 55 closure preconditions | Unit 55 | Unit 55 closure | Unit 55 |
| The table owner (also the migration credential) can bypass the guard trigger, RLS and audit | Medium | Owner use only through migrations and breakglass; the audit table is append-only for every other role | Platform Engineering | Accepted; revisit if a separate migration role is introduced | — |
| Application and relay roles share one pod | Low | SQL-level separation only; stated in 8.2 | Platform Engineering | Accepted | — |
| A superuser or shared breakglass login can park without a personal `session_user`, or bypass every control | Medium | Park only through named per-person operator logins (8.2); breakglass procedure names the person | Platform Engineering | Accepted; enforce in each adopter's breakglass runbook | Each adopting unit |
| The relay can mark a row published without publishing it (it is trusted code, not a control) | Low | EG2 and EG15 prove the code path; the publish-delay metric and consumer reconciliation would show gaps | Platform Engineering | Accepted | — |
| A later adopter migration re-grants the application role on `outbox` | Medium | Standing privilege test in each adopter (D11, EG14) | Each adopter | Each adoption | Each adopting unit |
| The number of stream copies is not bounded when retries keep failing after a stored publish | Low | Consumers dedupe by envelope `id` (EG15, EG17) | Each consuming service | Accepted | Each consumer unit |
| The schema registry is enforced in code only | Low | `Write` is the only supported write path; adopters' tests use it; raw-SQL shape checks in the database | Each adopter | Accepted | — |
| CNPG point-in-time restore of an adopter rolls the outbox back while the stream keeps later events | Medium | Section 9 restore row; each adopter's runbook and recovery drill | Each adopter | Each adoption | Each adopting unit |
| notification-service's direct publisher is not covered | Low | Moves to the library in its own migration | notification-service unit | Its unit | Its unit |
| The `nats-jetstream` reconciler/mover image has no CI publish path, and the NATS users in `values.yaml` have no CI check against `generate-users` output (found 2026-10-06, review H4) | Medium | Hand-pinned digests; hand-maintained users | Platform Engineering | Before the first adopter's NATS user is added (unit 55) | Separate change |
| Adding any NATS user rolls all three NATS servers: passwords are env vars from the `nats-users` Secret on the StatefulSet (VERIFIED, `values.yaml`) | Medium | Each adopter's NATS user change is a high-risk operation under CLAUDE.md §12, with its own authorization | Each adopter | Each adoption | Each adopting unit |
| The `gate14` full-rights test user must go before Gate 15 (O19) | Low | This plan no longer needs it | Platform Engineering | Gate 15 | Gate 15 |

## 16. Evidence Manifest

| Evidence | D/EG | Proof class | Commit | Image digest | Target identity | UTC window | Result |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `docs/evidence/unit-54/plan-review-2026-10-06.md` | Plan revisions 1, 2 and 3 | review | `2396b4a`, `304c3ef`, `ceaee49` | N/A | N/A | 2026-10-06 | `FAIL` three times (fixable); applied in revisions 2, 3 and 4 |
| `docs/evidence/unit-54/d1-d3-local-2026-10-06.md` | D1–D3; EG1, EG5, EG8, EG16 (park subset) | integration (local) | `fe27c0d` | N/A | postgres:18 18.6, local container | 2026-10-06 | `PASS`; 12/12 review defects caught by mutation |
| `docs/evidence/unit-54/d4-local-2026-10-06.md` | D4; EG2, EG3, EG4, EG6, EG7 | integration (local; same suite in CI run 37575163970) | `ec95df2` | N/A | postgres:18 18.6 (CI-pinned digest) + embedded nats-server 2.14.7 | 2026-10-06/07 | `PASS`; 5/5 relay defects caught by mutation |
| `docs/evidence/unit-54/integration-<date>.md` | D7, D8, D14, EG1–EG11, EG15–EG17 | integration/static | Pending | N/A | CI runner, digest-pinned `postgres:18` and `nats-server` 2.14.7 | Pending | Pending |
| `docs/evidence/unit-54/adopter-<date>.md` | D11, D13, EG12, EG14 | integration | Pending | Pending | CI runner | Pending | Pending |

Evidence holds no secrets and no tenant data; all payloads are synthetic.

## 17. Review Disposition

### 17.1 Pass 1 (revision 1 → 2)

| Finding | Disposition |
| --- | --- |
| H1 table-wide INSERT | Fixed: column-level INSERT and CHECK constraints (8.2); EG5, EG8 |
| H2 no async ack timeout | Fixed: 5 s per-message timeout (8.4); EG7. Strengthened in revision 3 (R2-14) |
| H3 incomplete duplicate model | Revision 2's fix was wrong (R2-04). Revision 3 restates the model honestly (invariant 4, 8.4); EG3, EG17 |
| H4 live drill rolls NATS twice; wrong rollback | Accepted: D12 and EG13 withdrawn; live proof in unit 55; risks recorded (15) |
| H5 OD-1 conflict understated | Fixed: ledger O40 and ingestion v0.14 in PR #531 |
| M1 relay can delete unpublished rows | Revision 2's fix was bypassable (R2-02). Revision 3 adds the guard trigger; EG5, EG9 |
| M2 narrow, one-time revoke | Fixed: `REVOKE ALL` after `CREATE`, plus a standing adopter privilege test; EG5 |
| M3 failures hold up batches | Revision 2's fix was illusory (R2-03, R2-06). Revision 3 adds the lease design, the fresh lane and the breaker; EG7 |
| M4 EG4 not falsifiable | Fixed: client-side publish count; reworded for no-crash, no-timeout runs |
| M5 EG12 proves the wrong thing | Fixed: cold build, context and `-mod=readonly` assertions |
| M6 library changes do not trigger adopters | Fixed: path-filter step (D11) and fixture adopter (D10) |
| M7 idempotent effects not proven | Fixed: D14, EG15 |
| M8 invariants 7 and 8 ungated | Fixed for the code side (schema registry, D9). Revision 3 limits the database claim to shape (R2-05) |
| M9 recovery missing | Fixed: restore row (9), residual (15) |
| L1 no owner policy or discard path | Revision 2's fix was unsafe (R2-01, R2-07). Revision 3 adds the operator role and hardened, append-only park; EG16 |
| L2 `now()` is transaction time | Fixed: `clock_timestamp()` |
| L3 index does not match the claim order | Fixed: a lane index |
| L4 no `envelope_version` column | Fixed |
| L5 `denied` not readable from the publish future | Fixed: `timeout` class plus a permission-violation counter |
| L6 EG14 not falsifiable | Revision 2's fix was partly unbuildable (R2-08). Revision 3 adds the mutation job plus named manual reviews |
| L7 overclaim on refusals | Fixed |
| L8 gauge summing and scrape cost | Fixed |

### 17.2 Pass 2 (revision 2 → 3)

| Finding | Disposition |
| --- | --- |
| R2-01 park functions executable by `PUBLIC`; `search_path` hijack (proved on PG 18.6) | Fixed: `REVOKE EXECUTE FROM PUBLIC`, operator-only grant, `SET search_path = ''` (8.2); EG5, EG16 |
| R2-02 relay backdate-then-delete and `infinity` deferral (proved on PG 18.6) | Fixed: update guard trigger and `published_at >= occurred_at` CHECK (8.2); EG5, EG9 |
| R2-03 batch blocking; EG7 cannot pass | Fixed: lease design, fresh lane, capped retry share, per-subject breaker (8.4); EG7 unchanged |
| R2-04 duplicate window not refreshed; "inside the window" claim false | Fixed: invariant 4 and the duplicate model restated (5, 8.4, 9); EG3 made deterministic; EG17 added |
| R2-05 database cannot enforce the schema registry | Fixed: shape CHECKs added; claim limited to shape (7, 8.2, 8.3); EG8 split by layer |
| R2-06 concurrent use of one `pgx.Tx` | Fixed: no transaction during publish; one result goroutine (8.4) |
| R2-07 owner-run park is not a control; actor forgeable; races | Fixed: NOLOGIN operator role, `session_user`, `NOWAIT`, state checks, append-only audit (8.2); owner bypass listed (15); EG16 |
| R2-08 EG14 partly unbuildable | Fixed: mutation job, step-to-check map, named manual reviews (D11, EG14) |
| R2-09 EG3 1 ms timeout not deterministic | Fixed: pre-published `Nats-Msg-Id` (EG3) |
| R2-10 50 rows/s ceiling | Fixed: continuous claim when full; ≥ 1,000 rows/s per pod target (8.4) |
| R2-11 EG16 missing from 7.6 | Fixed |
| R2-12 application-chosen IDs allow replay | Fixed: UUIDv7 and time-bound CHECK (8.2) |
| R2-13 jsonb text larger than compact JSON | Fixed: 12 KiB in code, 16 KiB in the database |
| R2-14 shared JetStream context reintroduces H2 | Fixed: relay owns its connection and context; startup check (8.1) |
| R2-15 DOCUMENTED label without a citation | Fixed: relabelled ASSUMED |
| R2-16 parked rows in gauges unspecified | Fixed: gauges exclude parked rows; parked gauge warns while > 0 (10); EG10 |
| Framing of integration-class Verified | Adopted: "Verified (integration class; no live target exists)"; unit 55 closure preconditions placed in ledger O39 (7.6) |

### 17.3 Pass 3 (revision 3 → 4)

Run inline by the plan author after the reviewer agent hit an API limit.
Section 8.2 was implemented literally in throwaway `postgres:18` (18.6)
containers, which were removed afterwards.

| Finding | Proof | Disposition |
| --- | --- | --- |
| R3-01 High: the relay update policy had no explicit `WITH CHECK`, so marking a row published violated the policy and the relay could never publish anything | Proven on 18.6 | Fixed: `WITH CHECK (parked_at IS NULL)`. Un-publish is still refused (proven). EG5 control added |
| R3-02 High: the time-bound ID CHECK (`clock_timestamp()`) rejected rows older than 5 minutes on any logical reload or restore | Proven on 18.6: reload failed with `outbox_id_check` | Fixed: CHECK keeps `version = 7`; the time bound moved to the application role's insert policy. Owner reload of a 1-hour-old row succeeds, and the application role is still refused (proven). EG5 control added |
| R3-03 Low: `TRUNCATE` emptied the append-only audit table, because row triggers do not fire on `TRUNCATE` | Proven on 18.6 | Fixed: statement-level `BEFORE TRUNCATE` trigger (proven) |
| R3-04 Medium: `session_user` names a person only with per-person logins; a shared or superuser breakglass login defeats the audit and every control | Reasoned; `session_user` under `SET ROLE` proven to keep the login name | Fixed in text: named per-person operator logins only (8.2); residual added (15) |
| R3-05 Low: the relay can mark a row published without publishing it | Reasoned | Residual added (15); EG2 and EG15 prove the code path |
| R3-06 Low: EG17's 2 s duplicate window needs a compatible `max_age` | Reasoned (ASSUMED from NATS docs) | Fixed: EG17 sets a 1 h `max_age` and asserts stream creation |

Held under attack on 18.6:
- every real migrated event and aggregate name passes the format CHECKs;
- the relay setting the park flag itself still cannot touch `parked_at`;
- backdating `published_at` is blocked;
- the application and relay roles cannot call park;
- `session_user` keeps the person's login under `SET ROLE`.
