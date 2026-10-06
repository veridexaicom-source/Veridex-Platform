# Units 53–54 — Transactional Outbox Contract and Per-Service Relay — Build Plan

## Document Control

| Field | Value |
| --- | --- |
| Status | `DRAFT` 2026-10-06 (revision 2), for owner review. This document authorizes nothing |
| Owner | Platform Engineering |
| Created | 2026-10-06 |
| Last revised | 2026-10-06 |
| Target | Repository only: library, schema template and tests. No cluster change in this plan |
| Governing decisions | Owner choice 2026-10-06: per-service relay for unit 54. OD-1 proposed answer, 2026-10-06: no automatic relay-side DLQ (section 8.4). Neither is in the gate ledger yet (section 15). Ingestion approval of the per-service relay, 2026-10-02 (`docs/architecture/ingestion-service-architecture.md`). Build plan units 53 and 54 (`sequential-service-build-plan.md` lines 131–132). Repository contract `.claude/CLAUDE.md` |
| Source facts | `docs/Engineering Documents/temporal-nats-worker-scope.md` §2.1 rules 2–5, §2.4, §8, §9; `services/nats-jetstream/` (streams, generated users, live drill); `docs/evidence/veridex-messaging/nats-jetstream-live-drill-2026-10-06.md`; `services/auth-service/migrations/002_rls_policies.up.sql`, `031_grant_auth_app.up.sql`; `kubernetes/platform/databases/auth/10-cluster.yaml`; `nats.go@v1.51.0/jetstream/publish.go`; reference repo `caribrefresh-source/k3s-ha@2f269e8` `services/data-consistency/internal/relay/relay.go` and `internal/store/outbox.go` (read-only) |
| Review | Tier-2 adversarial review of revision 1: FAIL, fixable in the document (`docs/evidence/unit-54/plan-review-2026-10-06.md`). Revision 2 applies every finding (section 17) |
| Supersedes | Revision 1 of this document (PR #529, commit `2396b4a`) |

This plan follows `docs/planning-standard.md`. It is one phase (OB-1).
Deliverable and Exit Gate numbers start at D1 and EG1. Revision 1's live
drill (D12, EG13) is **withdrawn** and its IDs stay reserved: it would have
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

- the library is proven against real PostgreSQL 18 and a real `nats-server`
  2.14.7, including crash windows, late acks, refused publishes, duplicate
  delivery and an idempotent consumer;
- a fixture service, built only from the adoption guide, passes the same
  tests in CI.

The first real service (ingestion-service, unit 55) then adopts it and makes
the first live proof.

## 2. Preconditions and Dependencies

- **JetStream infrastructure — Verified.** VERIFIED: live drill, 2026-10-06,
  31/31 checks
  (`docs/evidence/veridex-messaging/nats-jetstream-live-drill-2026-10-06.md`).
  That drill showed the live `deadletter-mover` and `reconciler` users being
  refused the specific out-of-scope subjects it tried.
- **Relay ownership decision — taken by the owner 2026-10-06 (per-service).**
  It must be recorded in the gate ledger before D2 is merged.
- **OD-1 — proposed answer in section 8.4. Owner ratification needed before
  D4 is coded.** It is a real conflict with the ingestion plan (deliverable 50 and exit gate 32
  there require "moves poison events to DLQ"; VERIFIED,
  `enterprise-ingestion-service-plan.md` lines 232 and 527). The ledger entry
  must also change those two ingestion rows (section 15).
- **No publishing service exists yet.** VERIFIED: no service in this
  repository writes outbox rows. auth-service has no outbox; its
  `tenant_admin.*` names are audit actions (scope §1).
- **No cluster dependency.** This plan changes nothing in the cluster.

## 3. Scope

### 3.1 In Scope

- The outbox table, CHECK constraints, grants and RLS: a migration template
  each service copies into its own migrations directory, plus the CNPG
  managed-role snippet for the relay role.
- A Go library, `packages/go/outbox`, that provides:
  - `Write`, which takes a `pgx.Tx`, so it cannot run outside a transaction;
  - a per-event-type schema registry, the allowlist of what `data` may hold;
  - the relay loop;
  - the retention sweep;
  - the owner-only park and unpark functions;
  - metrics.
- The event envelope and subject rule (unit 53 contract).
- Tests against real PostgreSQL 18 and an embedded `nats-server` 2.14.7:
  - unit tests;
  - integration tests;
  - adversarial tests: crash windows, late acks, more than 4,000 refused
    publishes, a missing stream, grant and RLS bypass attempts, an
    idempotent fixture consumer.
- A subject and permission CI check (D9). Every subject a service can write
  must map to exactly one declared stream and be in exactly one NATS user's
  publish list. It runs on the library's fixtures now and on each adopter
  later.
- A fixture adopter module built only from `ADOPTING.md`, built and tested
  in CI.

### 3.2 Out of Scope

- **Adoption by any real service.** Each service adopts the library in its
  own unit, starting with ingestion-service (unit 55). Unit 55 also makes the
  first live proof (section 7.6).
- **Real consumers.** Each consuming service owns its handlers. This plan
  proves the idempotent-consumer pattern on a fixture (EG15) only.
- **notification-service's direct publisher.** It reads its own
  `email_delivery_events` table today and moves to this library in its own
  migration.
- **Level-based subject partitioning** (the ingestion plan's partitioning
  deliverable). The contract stores the subject on the row, so that scheme
  changes only the service's subject function.
- **A tenant or user event stream** (scope §2.4).
- **Changing stream settings.** The 2-minute duplicate window stays. The relay
  is designed around it (section 8.4).

### 3.3 Prohibited Shortcuts

- Publishing over core NATS (`Publish`) instead of a JetStream publish that
  waits for the stream's ack.
- Publishing asynchronously without a per-message ack timeout (review H2).
- Marking a row published before the stream acks it. The one exception is an
  ack flagged `Duplicate`, which means the stream already has the message.
- Any automatic path that removes, parks or skips a row. Only the audited
  owner park action may take a row out of the publish queue.
- One relay reading another service's outbox, or a shared outbox table.
- A relay role with `BYPASSRLS` or superuser rights, or a table-wide
  `INSERT` for the application role.
- Giving the relay's NATS user a wildcard broader than the service's own
  event types.
- Event data outside the registered schema for its event type.
- Calling integration tests "production validation". The plan reaches
  integration-class Verified only. Live proof is unit 55's.

## 4. Processes Activated

| Process | Owner | Trigger | Inputs | Outputs | Failure destination | Change |
| --- | --- | --- | --- | --- | --- | --- |
| Outbox write | Publishing service | Business change | `pgx.Tx`, registered event type, tenant, IDs-only data | One `outbox` row in the same transaction | Transaction rolls back with the business change | `NEW` |
| Outbox relay | Publishing service (library) | Poll tick, 1 s | Due, unparked, unpublished rows of this service only | JetStream message with `Nats-Msg-Id` = row ID; row marked published | Row stays unpublished; capped backoff; alerts by age and attempts; owner may park (OD-1) | `NEW` |
| Retention sweep | Publishing service (library) | Hourly | Published rows older than 7 days | Rows deleted in batches | Retried next hour; alert on backlog | `NEW` |
| Park / unpark | Service owner (operator) | Recorded decision | Row ID, reason, ticket | Row excluded from (or returned to) the relay; audit row written | Manual | `NEW` |

## 5. Invariants

1. A business change and its outbox row commit together or not at all.
2. A row is marked published only after JetStream acknowledges the message
   into a stream. An ack flagged `Duplicate` counts.
3. Every committed row is published at least once unless the owner parks it
   through the audited park function. No other code path drops, skips or
   deletes an unpublished row, and the database enforces this (CHECK
   constraints, column grants, policies).
4. A message's `Nats-Msg-Id` is the outbox row ID. Every retry of a row
   happens inside the stream's 2-minute duplicate window, so the stream keeps
   one copy unless a relay process is down for longer than the window.
5. A service's relay reads and changes only its own service's `outbox` table,
   through a role that can do nothing else.
6. The application role can insert only the business columns of outbox rows,
   and only for the current tenant. It cannot read, update or delete them.
7. Event data matches its event type's registered schema: IDs, enumerations,
   integers, booleans and timestamps only. No free text, content or personal
   data.
8. Every subject a service can write is in exactly one declared stream and in
   exactly one NATS user's publish list.
9. Consumers may get duplicates and out-of-order events. This plan promises no
   exactly-once delivery and no ordering (scope rules 5 and 6).

## 6. Deliverables

| ID | Deliverable | Type | Owner | Repository path | Depends on |
| --- | --- | --- | --- | --- | --- |
| D1 | Outbox contract: table, constraints, grants, RLS, envelope, subject rule, schema registry, retention, park action, metrics (sections 8.2–8.4, 10) | contract | Platform Engineering | `packages/go/outbox/CONTRACT.md` | None |
| D2 | Migration template (up/down): table, CHECK constraints, indexes, `REVOKE ALL` then column-level grants, RLS policies (relay read/update; separate delete policy for retention only), the park audit table and functions; plus the CNPG managed-role snippet for the relay role | migration | Platform Engineering | `packages/go/outbox/migrations/` | D1 |
| D3 | `Write(ctx, tx pgx.Tx, Event)` with a per-event-type schema registry (allowlist), subject validation and a 16 KiB cap | code | Platform Engineering | `packages/go/outbox/` | D1 |
| D4 | Relay loop: claim with `FOR UPDATE SKIP LOCKED`; async JetStream publish with a per-message ack timeout; mark each row as its ack resolves; treat an ack flagged `Duplicate` as success; capped backoff; pending-map check every cycle | code | Platform Engineering | `packages/go/outbox/` | D1, OD-1 |
| D5 | Retention sweep: published rows older than 7 days, batched deletes, under the delete-only policy | code | Platform Engineering | `packages/go/outbox/` | D1 |
| D6 | Metrics and alert rule templates (section 10) | code/manifest template | Platform Engineering | `packages/go/outbox/`, `packages/go/outbox/alerts/` | D4, D5 |
| D7 | Integration tests: PostgreSQL 18 (the CNPG image's major version) and embedded `nats-server` 2.14.7 with generated users | test | Platform Engineering | `packages/go/outbox/` | D2–D5 |
| D8 | Adversarial tests: crash before mark, late ack past the timeout, more than 4,000 refused publishes, two relays on one table, missing stream, grant and RLS bypass attempts, constraint bypass attempts | test | Platform Engineering | `packages/go/outbox/` | D7 |
| D9 | Subject and permission CI check: each subject a service's subject function can build maps to exactly one stream, appears in that service's NATS user publish list, and appears in no other user's list | code/CI | Platform Engineering | `packages/go/outbox/cmd/check-subjects`, workflow | D1 |
| D10 | CI workflow for the library and the fixture adopter: fmt, vet, unit, integration with a digest-pinned `postgres:18` image, and the fixture adopter's build and tests | CI | Platform Engineering | `.github/workflows/outbox.yml` | D7, D8, D11 |
| D11 | Adoption guide plus a fixture adopter module built only from it. The guide covers: copy the migration; declare the CNPG relay role; declare the NATS user; register event schemas; wire `Write` and `Relay`; add alerts; build from the repository root with only the service and the library in context; add `packages/go/outbox/**` to the service workflow's path filters; add a standing outbox-privilege test; the CNPG restore step (section 9) | runbook/test | Platform Engineering | `packages/go/outbox/ADOPTING.md`, `packages/go/outbox/internal/fixtureadopter/` | D1–D6 |
| D12 | **Withdrawn** (review H4). Was the live relay drill; the live proof moves to unit 55 | — | — | — | — |
| D13 | Build proof: the fixture adopter builds from a repository-root context that holds only the adopter and the library, with the `replace` resolving under `-mod=readonly`, cold (`--no-cache`) | test | Platform Engineering | `packages/go/outbox/internal/fixtureadopter/Dockerfile`, CI | D3, D11 |
| D14 | Idempotent fixture consumer (scope Example 3: processed-event marker and effect in one transaction) used to prove at-least-once delivery plus idempotent effects, as build plan unit 54 requires | test | Platform Engineering | `packages/go/outbox/internal/fixtureconsumer/` | D7 |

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
| Outbox contract (unit 53) | Yes | No | N/A | N/A | N/A | No | `Verified` (integration class) | D1, D7, D8, D11 |
| Relay library (unit 54) | Yes | No | N/A | N/A | N/A | No | `Verified` (integration class) | D4, D7, D8, D14 |
| Relay in a real service | Yes | No | No | No | No | No | Out of scope here: `Verified` live in each adopting unit, first unit 55 | — |

`N/A` reasons: the contract and the library are code and documents with no
workload of their own. They run only inside an adopting service, so Declared,
Reconciled and Running belong to that service's unit. That is why their
Verified state here is **integration class**, not live. Section 7.6 says what
remains for the live state.

### 7.1 Specified

Scope §2.1 rules 2–5, §2.4 and §9; this plan; the owner's per-service relay
choice. Specified: Yes.

### 7.2 Coded

D2–D6, D9, D11, D13 and D14. Tests must have run, not merely exist (D7, D8,
D10).

### 7.3 Declared

Not applicable in this plan: no manifests. Each adopting unit declares its
NATS user, CNPG relay role and alerts.

### 7.4 Reconciled

Not applicable in this plan, for the same reason.

### 7.5 Running

Not applicable in this plan, for the same reason.

### 7.6 Verified

Gates EG1–EG12, EG14 and EG15 must pass in CI, with the run's results copied
into `docs/evidence/unit-54/`. Limits, stated in the evidence:

- the broker is an embedded `nats-server`, not the live cluster;
- the database is PostgreSQL 18 in CI, not CNPG.

Unit 55 makes the first live proof against its real CNPG database and its
real NATS user. Its gates must include:

- EG1–EG7 again;
- a live refused-publish check;
- the CNPG restore step.

## 8. Technical Detail

### 8.1 Architecture and Ownership

```text
service process
  business handler --pgx.Tx--> outbox.Write --(same transaction)--> outbox table
  outbox.Relay (goroutine) --relay DB role--> outbox table (this service only)
                           --NATS user <service>--> JetStream (declared streams)
operator --owner role--> outbox_park() / outbox_unpark() --> outbox + outbox_park_audit
```

- **Library location.** It is its own Go module,
  `github.com/veridexaicom-source/veridex-platform/packages/go/outbox`.
  Services import it through a `replace` directive to the local path.
- **Build context.** Today each service image builds with its own directory
  as context (VERIFIED: `services/auth-service/Dockerfile`; the
  `nats-jetstream` workflow's working directory). No `replace` directive
  exists today (VERIFIED). Adopters will build from the repository root with
  a context limited to the service and the library. D13 proves this.
- **CI coupling.** Service workflows filter on their own path (VERIFIED:
  `nats-jetstream.yml`). Every adopter therefore adds
  `packages/go/outbox/**` to its path filters (D11), so a library change
  re-tests and rebuilds every adopter.
- **Rejected alternatives.**
  - *One central relay* (the reference repo's data-consistency). It needs
    credentials for every service database, cross-tenant reads and publish
    rights on all of `veridex.>`. The owner rejected it on 2026-10-06.
  - *A Temporal activity relay.* It turns every event into a workflow run and
    does not cover services that do not use Temporal.
  - *Vendored copies of the library in each service.* They drift.
  - *A NATS operator.* NACK is not in the Approved Stack.

### 8.2 State and Data Model

One `outbox` table per service database (D2):

| Column | Type | Rule |
| --- | --- | --- |
| `id` | `uuid` PK | UUIDv7, generated by `Write`; becomes `Nats-Msg-Id` and the envelope `id` |
| `tenant_id` | `uuid NOT NULL` | RLS `WITH CHECK`: equal to `current_setting('app.current_tenant_id')`, which fails closed when unset |
| `aggregate_type` | `text NOT NULL` | Subject token, e.g. `document` |
| `aggregate_id` | `uuid NOT NULL` | |
| `event_type` | `text NOT NULL` | Migrated types unchanged; new types end in `.v1` (scope §2.2) |
| `envelope_version` | `smallint NOT NULL DEFAULT 1` | CHECK `= 1`; changes only by a new plan |
| `subject` | `text NOT NULL` | CHECK `subject ~ '^veridex\.[A-Za-z0-9_-]+(\.[A-Za-z0-9_-]+)+$'` (no wildcards); built by the service's subject function |
| `data` | `jsonb NOT NULL` | CHECK `jsonb_typeof(data) = 'object' AND octet_length(data::text) <= 16384` |
| `occurred_at` | `timestamptz NOT NULL DEFAULT clock_timestamp()` | Not writable by the application role |
| `published_at` | `timestamptz NULL` | Relay only |
| `attempt_count` | `int NOT NULL DEFAULT 0` | Relay only |
| `next_attempt_at` | `timestamptz NOT NULL DEFAULT clock_timestamp()` | Relay only |
| `last_error_class` | `text NULL` | Relay only. `timeout`, `no_stream`, `nats_error` or `unknown` |
| `last_error` | `text NULL` | Relay only; at most 1 KiB, never payload content |
| `parked_at` | `timestamptz NULL` | Park function only |

Indexes:

- `(next_attempt_at, id) WHERE published_at IS NULL AND parked_at IS NULL`,
  matching the claim query's order (review L3);
- `(published_at) WHERE published_at IS NOT NULL`, for retention.

`outbox_park_audit` holds:

- `id`, `outbox_id`, `action` (`park` or `unpark`);
- `actor`, `reason` and `ticket`, all non-empty;
- `at`.

The application role cannot read it.

Roles, grants and RLS:

- **Roles come from CNPG, not the migration.** Each role is a CNPG managed
  role in the service's `Cluster` spec (`.spec.managed.roles`, with a
  `passwordSecret`, `bypassrls: false`), as `auth_app` is today (VERIFIED:
  `kubernetes/platform/databases/auth/10-cluster.yaml`). The migration only
  grants and revokes.
- **Default and bulk privileges are overridden.** auth-service's migration
  `031_grant_auth_app.up.sql` uses both `GRANT ... ON ALL TABLES IN SCHEMA
  public` and `ALTER DEFAULT PRIVILEGES` for `auth_app` (VERIFIED). So D2:
  - runs `REVOKE ALL ON outbox, outbox_park_audit FROM <app role>`;
  - then grants only what is listed below;
  - each adopter adds a standing CI test that checks the outbox privileges
    at its latest migration (D11). A later bulk `GRANT` then fails CI
    instead of silently re-granting.
- **Application role:**
  - `GRANT INSERT (id, tenant_id, aggregate_type, aggregate_id, event_type, subject, data)`
    only. It has no right to set `published_at`, `next_attempt_at`,
    `attempt_count`, `occurred_at`, `parked_at` or the error columns
    (review H1);
  - policy `outbox_tenant_insert` `FOR INSERT TO <app role> WITH CHECK (tenant_id = current_setting('app.current_tenant_id')::uuid)`;
  - `Write` uses a plain `INSERT` with no `RETURNING` and no
    `ON CONFLICT`. Both would need `SELECT`.
- **Relay role (`<service>_outbox_relay`):**
  - `GRANT SELECT` and `UPDATE (published_at, attempt_count, next_attempt_at, last_error_class, last_error)`
    on `outbox` only;
  - `DELETE` on `outbox` under its own policy;
  - nothing on any other table, including `outbox_park_audit`.
- **Relay policies:**
  - `outbox_relay_select` `FOR SELECT TO <relay role> USING (true)`, and
    `outbox_relay_update` `FOR UPDATE TO <relay role> USING (parked_at IS NULL)`.
    A PostgreSQL policy covers one command, so these are two policies. A
    parked row cannot be changed by the relay;
  - `outbox_relay_delete` `FOR DELETE TO <relay role> USING (published_at IS NOT NULL AND published_at < clock_timestamp() - interval '7 days')`.
    The database itself refuses to delete an unpublished row, whatever the
    sweep's query says (review M1).
- **Park functions.** `outbox_park(id, reason, ticket)` and
  `outbox_unpark(id, reason, ticket)`:
  - `SECURITY DEFINER`, owned by the table owner;
  - `EXECUTE` granted to no runtime role;
  - an operator runs them as the owner role, through the breakglass path,
    with a ticket;
  - each sets or clears `parked_at` and writes `outbox_park_audit` in the
    same transaction.
  - The table uses `FORCE ROW LEVEL SECURITY`, so the owner role needs its
    own policy (`outbox_owner_all TO <owner role> USING (true)`) for these
    functions to see rows (review L1).
- **Limitation, stated honestly.** The application and relay credentials sit
  in the same pod. The split protects against SQL injection through the
  application pool and against code mistakes. It does not protect against a
  compromised process.

Retention: published rows are deleted after 7 days, matching every event
stream's `max_age` (VERIFIED: `services/nats-jetstream/declarations/streams/*.json`;
`DEADLETTER` keeps 30 days and has no outbox). Parked and unpublished rows are
never deleted by code.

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
- `Veridex-Tenant-Id`: so a consumer can route or reject before decoding.
- `Veridex-Envelope-Version`: `1`.

Schema registry (D3, review M8):

- Each service registers every event type it writes. A registration gives
  the event type, its aggregate type, and the allowed `data` fields with
  their kinds: `uuid`, `enum(<values>)`, `int`, `bool` or `timestamp`.
  Nesting is allowed only for these kinds.
- `Write` rejects:
  - an unregistered event type;
  - an unknown field;
  - a value of the wrong kind;
  - free-form strings of any kind.
- This replaces revision 1's field-name denylist, which let
  `{"note": "free text"}` through.

Subject:

- The default is `veridex.<aggregate_type>.<event_type>`, the scope §2.2 rule.
- Each service supplies its subject function. `Write` stores the subject it
  builds, and the CHECK constraint re-validates it in the database. The relay
  publishes the stored subject unchanged.
- A later subject scheme changes only the service's subject function.

Compatibility:

- Adding an optional field to a registered schema is compatible.
- Removing or renaming a field, or changing its meaning, needs a new event
  type with a new version suffix.
- Rows keep the subject and `envelope_version` they were written with, so
  mixed-version pods can share one table.

### 8.4 Transactions, Idempotency, and Ordering

**Write.** `Write` takes a `pgx.Tx`, so it cannot run outside the caller's
transaction. When an event fails validation, `Write` returns an error and
the caller's transaction rolls back. The CHECK constraints repeat the
validation in the database, so SQL that skips `Write` is refused too.

**Relay cycle (D4), as the relay role:**

1. Begin a transaction.
2. Claim up to 50 rows:
   `SELECT ... WHERE published_at IS NULL AND parked_at IS NULL AND next_attempt_at <= clock_timestamp() ORDER BY next_attempt_at, id LIMIT 50 FOR UPDATE SKIP LOCKED`.
3. Publish each row asynchronously, with `Nats-Msg-Id` = `id` and a
   **per-message ack timeout of 5 seconds**
   (`jetstream.WithPublishAsyncTimeout`). Without it, nats.go v1.51 never
   times out an async publish that gets no reply, such as a refused subject.
   Each such publish stays pending for good, and after 4,000 pending every
   publish on the connection fails with `ErrTooManyStalledMsgs` (VERIFIED:
   `nats.go@v1.51.0/jetstream/publish.go` lines 318–356, `jetstream.go`
   line 485; review H2).
4. As each ack resolves, update that row in the same transaction:
   - ack, or ack flagged `Duplicate`: `published_at = clock_timestamp()`;
   - error or timeout: `attempt_count + 1`, `last_error_class`, `last_error`,
     and `next_attempt_at = clock_timestamp() + min(2^attempt × 1 s, 60 s)`
     plus jitter of up to 10 s.
5. Wait until every row is resolved. The per-message timeout bounds this at
   about 5 seconds plus round trips.
6. Check the publisher's pending count is 0, then commit. A nonzero count is
   logged as an error and counted.

**Why this is safe.**

- **Crash before commit.** Nothing is marked and the locks are released. The
  rows are published again on the next cycle, and the stream drops the copy
  if the retry comes within 2 minutes.
- **Late ack (no crash; review H3).** The message is stored, but the ack comes
  after the 5-second timeout, so the row is marked failed. Its retry comes
  within at most 70 seconds, the 60-second cap plus jitter. That is inside the
  2-minute duplicate window, so the stream drops the copy and acks with
  `Duplicate`, which marks the row published.
- **Persistently late acks** (a slow quorum) therefore cannot fill the stream
  with copies: every retry is inside the window.
- **When the stream keeps a second copy.** Only when a relay process stays
  down for longer than 2 minutes between publishing and committing. Consumers
  then dedupe by envelope `id` (scope Example 3, proven by EG15).
- **Two or more relays** (several pods of one service): `SKIP LOCKED` gives
  each row to one claimer at a time. No leader election is needed.
- **Bounded transaction time.** About 5 seconds plus round trips. No
  `idle_in_transaction_session_timeout` or `statement_timeout` is set on the
  app clusters today (VERIFIED by the review: grep of the CNPG cluster specs).
- **A refused row costs only its own timeout.** Other rows in the batch
  resolve as their acks arrive and are marked at once (review M3).

**Ordering.** None is promised (invariant 9). Rows are published roughly in
`next_attempt_at` order, and a retried row can follow later rows.

**OD-1 — proposed answer: no automatic relay-side DLQ.** Owner ratification
is needed (section 15). A row that cannot be published stays in the outbox:

- it is retried with capped backoff (one attempt per 60–70 s);
- it raises alerts by age and by attempt count, labelled by failure class
  (section 10);
- it holds up no other row, because there is no ordering and claims skip
  locked rows;
- only the owner's audited park action can take it out of the queue, and
  unpark puts it back.

Why:

1. **Validation happens at write time.** `Write`, the schema registry and the
   CHECK constraints refuse bad rows. A message that NATS rejects as too large
   cannot occur: the 16 KiB cap is far below the server's `max_payload`
   (VERIFIED: the rendered `nats.yaml` sets none, so the server default of
   1 MiB applies, DOCUMENTED). So the failures a relay meets are
   infrastructure or configuration failures:
   - NATS down;
   - a stream missing;
   - a permission missing.
   Those are fixed by fixing the platform. Moving the row aside hides the
   fault and adds a manual replay step.
2. **One replay store.** A second dead-letter store next to the `DEADLETTER`
   stream would give the same data two recovery mechanisms (CLAUDE.md §9
   point 3). Parking is a state of the row, not a second store. Consumer-side
   poison messages still go to `DEADLETTER`.
3. **Industry practice** (DOCUMENTED, general knowledge, not re-checked here):
   - Debezium's default `errors.tolerance=none` stops a source connector
     instead of dropping or dead-lettering.
   - Kafka Connect offers a dead-letter queue only for sink connectors.
   - Outbox-pattern guidance places poison handling at the consumer.

The answer changes the ingestion plan. Its deliverable 50 ("retry, DLQ, and replay") and
exit gate 32 ("moves poison events to DLQ") must be reworded to match: relay
retries, alerts, and owner park; consumer-side poison goes to `DEADLETTER`.
That change is part of the ledger entry, not a one-line clarification
(review H5).

### 8.5 Runtime and Capacity Model

- The relay runs in-process, one goroutine per service pod.
- CPU and memory: ASSUMED small next to the service, and measured in D7 at
  1,000 rows per second. A service's requests are not raised without a
  measurement.
- Database load per pod:
  - one claim query per second, using the partial index;
  - one hourly batched delete.
- The table-wide gauges come from one `COUNT` query per minute in the sweep
  goroutine, not on every scrape (review L8).
- Backpressure:
  - if NATS is slow, rows time out individually and back off;
  - business writes are never blocked;
  - the outbox grows until NATS recovers, and the age alert fires.
- A stuck row costs one publish attempt a minute, so database growth from it
  is negligible.
- JetStream capacity is unchanged: the stream budget is scope §2.4's.

## 9. Failure Model

| Failure | Durable state | Caller result | Retry/recovery owner | Reconciliation | Alert threshold |
| --- | --- | --- | --- | --- | --- |
| Business transaction fails | Neither change nor row | Error to caller | Caller | None needed | Service's own error rate |
| Invalid event at write | Neither (rolled back by `Write` or a CHECK) | Error to caller | Service developer | CI tests | Service's own error rate |
| NATS unavailable | Row unpublished | Business call already succeeded | Relay backoff | Automatic on recovery | Oldest unpublished > 2 min warning, > 10 min page |
| Subject has no stream | Row unpublished, class `no_stream` | Succeeded | Operator: add the stream or fix the subject | Relay retries until fixed | Age alert plus attempts ≥ 10 by class; D9 should prevent it |
| Relay NATS user lacks the subject | Row unpublished, class `timeout`; a separate permission-violation counter from the connection's error handler | Succeeded | Operator: fix the user declaration | Relay retries | Same; D9 should prevent it |
| Ack later than the 5 s timeout | Message in stream, row marked failed | Succeeded | Relay retry within 70 s | Stream dedup, ack flagged `Duplicate` | None alone; the timeout rate is a metric |
| Relay crashes after ack, before commit | Message in stream, row unpublished | Succeeded | Relay republishes | Stream dedup within 2 min, else consumer dedup | None (expected) |
| A row that can never be published | Row unpublished, attempts climbing | Succeeded | Owner decides: fix the platform, or park through the audited function | Unpark returns it to the queue | Attempts ≥ 10 by class |
| Retention sweep fails | Published rows kept longer | Succeeded | Next hourly run | Automatic | Published rows > 2× daily volume |
| Database unavailable | Business writes fail; relay idle | Error to caller | Service and CNPG | CNPG recovery | Service and CNPG alerts |
| CNPG point-in-time restore of an adopter's database (review M9) | Outbox rolled back to the restore point; the stream keeps events published after it; unpublished rows at the restore point republish | Not applicable | Adopter's restore runbook | Before reopening writes, the adopter compares the stream's last published `id` per subject with the restored outbox and records which consumer effects refer to rolled-back changes. Consumers re-reconcile from the owning service | Restore runbook step; part of each adopter's recovery drill |

## 10. Observability and SLOs

| SLI | SLO/threshold | Measurement | Alert | Dashboard |
| --- | --- | --- | --- | --- |
| Publish delay | 99% of rows published within 30 s of commit (PROPOSED) | `outbox_publish_delay_seconds` histogram (`published_at - occurred_at`, both from `clock_timestamp()`) | Burn-rate alert per service (D6 template) | Per-service Grafana panel |
| Oldest unpublished row age | < 2 min | `outbox_oldest_unpublished_age_seconds` gauge (per minute, from the sweep goroutine) | Warning > 2 min, page > 10 min | Same |
| Stuck rows | 0 | `outbox_stuck_rows{class}` gauge (attempts ≥ 10, unparked) | Warning on > 0 | Same |
| Parked rows | 0 | `outbox_parked_rows` gauge | Warning on > 0 (a parked row is a recorded exception, not a resting state) | Same |
| Publish outcome | Trend only | `outbox_publish_total{result="ok|duplicate|timeout|no_stream|nats_error"}` | Non-ok ratio > 5% over 10 min | Same |
| Permission violations | 0 | `outbox_nats_permission_violations_total`, from the connection's async error handler | Any increase | Same |
| Pending acks at cycle end | 0 | `outbox_pending_acks_at_commit` | Any nonzero | Same |
| Retention backlog | < 2× daily published volume | `outbox_published_rows` gauge | Warning on breach | Same |

Labels are `service`, `subject_aggregate` and `class` only. They never carry
a tenant or an ID. Gauges are table-wide, so alert rules use `max()` across
pods, not `sum()` (review L8).

## 11. Security and Privacy

- **Authentication and authorization.**
  - Each service's relay uses its own NATS user. Its publish list holds only
    the service's own event types: per event type, not per aggregate, because
    several services share aggregates (scope §2.4).
  - The user has no stream or consumer management rights.
  - It subscribes only to its own reply inbox `_INBOX_<user>.>`. The library
    sets `CustomInboxPrefix`, without which acks never arrive (VERIFIED: the
    generator enforces own-inbox subscribe, `users.go`).
  - D9 checks the publish lists for uniqueness and against the subject
    function.
- **Tenant isolation.** The application role may insert only business
  columns, only for the current tenant. The relay role may read across
  tenants on the `outbox` table only. EG5 attempts the bypasses:
  - against the production-equivalent migration;
  - with a `031`-style bulk grant and default privileges applied both
    *before and after* the migration (review M2);
  - covering the application role selecting, updating, deleting,
    truncating, inserting for another tenant, and setting relay-only
    columns;
  - covering the relay role deleting an unpublished row, updating a
    non-granted column, reading another table, and calling the park
    functions.
- **Network and workload identity.** Services reach NATS 4222 under the
  per-client label rules in scope §2.5. TLS to NATS is pinned with the NATS
  CA, as the mover does.
- **Secrets.** Each adopting service adds:
  - one NATS password;
  - one relay database password.
  Both use SOPS + age and are registered in `docs/security/secret-register.yml`
  in the adopting unit. This plan adds no secret.
- **Data and PII.** The schema registry allows no free text (invariant 7,
  enforced by D3 and EG8). JetStream is not encrypted at rest (VERIFIED: the
  rendered `nats.yaml` has no cipher or key), which is why this rule exists.
- **Abuse controls.**
  - a 16 KiB cap in code and in a CHECK constraint;
  - batch, per-message timeout and pending caps.
- **Audit.** Park and unpark write `outbox_park_audit` with actor, reason and
  ticket. Outbox rows themselves are not an audit log: they are deleted after
  7 days.

## 12. Migration and Compatibility

- **Current to target.** Nothing publishes today, so there is no cutover.
  Each adopter applies D2 as a normal forward migration.
- **Database evolution.**
  - Expand-only. A new column is added nullable or with a default; the table
    is never rewritten.
  - Released migrations are never edited (CLAUDE.md §4).
  - Each adopter's standing privilege test (D11) guards later bulk grants.
- **Mixed versions.** Rows keep their stored subject and `envelope_version`.
  A relay publishes any row whatever pod version wrote it.
- **Event compatibility.** Section 8.3. D9 fails CI when a new subject has no
  stream or no publish permission.
- **Backfill.** None. Events are not backfilled for changes made before
  adoption.
- **Point of no return.** None in this plan. For a service, it is the first
  consumer that depends on its events, in that service's unit.

## 13. Exit Gates

| ID | Assertion | Method/command | Proof class | Pass threshold | Deliverables |
| --- | --- | --- | --- | --- | --- |
| EG1 | A business change and its outbox row commit or roll back together | Integration test: forced rollback after `Write`; forced failure of `Write` | integration | 0 orphan rows, 0 changes without a row, over 1,000 runs | D2, D3, D7 |
| EG2 | Every committed row is published at least once | 10,000 rows; relay killed at random points 20 times; run to empty | integration | 10,000 distinct `id`s in the stream; 0 rows unpublished at the end | D4, D7 |
| EG3 | A late ack does not leave a second copy in the stream | Run with the per-message timeout set below the embedded server's ack latency (1 ms), so acks arrive after the timeout; then restore 5 s and run to empty | integration | Stream holds exactly 1 message per `id`; the row is marked published via an ack flagged `Duplicate` | D4, D8 |
| EG4 | Two relays never claim the same row in one cycle, and no row is skipped | Two relays on one table, 10,000 rows. Each relay logs `(cycle, id)` on claim, and the test counts publish calls per `id` on the client side | integration | Each `id` claimed by at most one relay per cycle; client-side publish count per `id` = 1 with no crash; every `id` published | D4, D7 |
| EG5 | Grants, CHECK constraints and RLS hold against bypass attempts | The cases in section 11, with `031`-style grants applied before and after the migration | integration | Every attempt refused; each control action succeeds | D2, D8 |
| EG6 | A missing stream never loses a row | Publish to a subject with no stream | integration | Row unpublished; class `no_stream`; published once the stream is added | D4, D8 |
| EG7 | Refused publishes cannot stall the relay | More than 4,000 rows on a subject the relay user may not publish, then 100 good rows | integration | Good rows published within 30 s; refused rows unpublished with class `timeout`; pending acks at commit = 0; permission-violation counter > 0 | D4, D8 |
| EG8 | `Write` and the database reject invalid events | Unregistered type, unknown field, wrong kind, free-text string, bad subject, wildcard, oversize, non-object, each through `Write` and through raw SQL as the application role | unit | All rejected; transaction rolls back | D3, D2 |
| EG9 | Retention deletes only published rows past retention, and the database refuses anything else | Mixed rows; sweep run; then a hand-written `DELETE` of an unpublished row as the relay role | integration | Only published rows older than 7 days deleted; the hand-written delete removes 0 rows | D5, D7 |
| EG10 | Metrics report the real state | Scrape during EG2, EG6 and EG7, with two relay pods | integration | Gauges match database counts; `max()` across pods equals the true value | D6, D7 |
| EG11 | Every writable subject maps to exactly one stream and exactly one user's publish list | D9 against fixtures: a good one, a missing stream, an overlapping stream, a subject missing from the user, a subject in two users | static | Good fixture passes; the four bad fixtures each fail with the right reason | D9, D10 |
| EG12 | An adopter builds from a narrow repository-root context and resolves the library under `-mod=readonly` | D13 cold build (`--no-cache`) of the fixture adopter. Assert the context holds only the adopter and the library | integration | Build succeeds; the context check passes; deleting the library from the context fails the build | D13 |
| EG13 | **Withdrawn** (review H4). Was the live relay drill; moved to unit 55 | None | live_runtime | Not run | D12 |
| EG14 | The adoption guide is complete and executable | CI builds and tests the fixture adopter, written only from `ADOPTING.md`: privilege test, path filter, alerts, `Write`/`Relay` wiring | integration | Fixture adopter passes EG1, EG2, EG5 and EG7. A guide step removed from the fixture fails CI | D1, D11, D10 |
| EG15 | At-least-once delivery plus idempotent effects (build plan unit 54) | Fixture consumer (D14) reads every event from EG2's crash run and a forced replay; it applies an effect counter per `id` | integration | Each `id`'s effect applied exactly once, despite redeliveries | D14, D7 |
| EG16 | The park action is owner-only, audited and reversible | Park and unpark as the owner role with a reason and ticket; attempt both as the application and relay roles; attempt with an empty reason | integration | Owner: row leaves the queue, then returns and publishes; audit rows written. Others and empty reason: refused | D2, D4, D8 |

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
- no service `go.mod` references the library (`git grep`).

## 15. Residual Risks and Deferred Work

| Risk/work | Severity | Temporary control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |
| The per-service relay choice and OD-1 are not in the gate ledger; OD-1 also requires rewording ingestion deliverable 50 and exit gate 32 | High | D2 is not merged and D4 is not coded until both are recorded | Owner | Before D2 | OB-1 |
| No live proof in this plan | Medium | Integration-class Verified only, stated in 7.6; unit 55 owns live proof | Unit 55 | Unit 55 closure | Unit 55 |
| Application and relay roles share one pod | Low | SQL-level separation only; stated in 8.2 | Platform Engineering | Accepted | — |
| A later adopter migration re-grants the application role on `outbox` | Medium | Standing privilege test in each adopter (D11, EG14) | Each adopter | Each adoption | Each adopting unit |
| Second copy in the stream when a relay is down longer than 2 minutes mid-commit | Low | Consumers dedupe by envelope `id` (EG15) | Each consuming service | Accepted | Each consumer unit |
| CNPG PITR of an adopter rolls the outbox back while the stream keeps later events | Medium | Section 9 restore row; each adopter's runbook and recovery drill | Each adopter | Each adoption | Each adopting unit |
| notification-service's direct publisher is not covered | Low | Moves to the library in its own migration | notification-service unit | Its unit | Its unit |
| The `nats-jetstream` reconciler/mover image has no CI publish path, and NATS users in `values.yaml` have no CI check against `generate-users` output (found 2026-10-06, review H4) | Medium | Hand-pinned digests; hand-maintained users | Platform Engineering | Before the first adopter's NATS user is added (unit 55) | Separate change |
| Adding any NATS user rolls all three NATS servers (passwords are env vars from the `nats-users` Secret on the StatefulSet; VERIFIED, `values.yaml`) | Medium | Each adopter's NATS user change is a high-risk operation under CLAUDE.md §12, with its own authorization | Each adopter | Each adoption | Each adopting unit |
| The `gate14` full-rights test user must go before Gate 15 (O19), so live cleanups cannot rely on it | Low | This plan no longer needs it | Platform Engineering | Gate 15 | Gate 15 |

## 16. Evidence Manifest

| Evidence | D/EG | Proof class | Commit | Image digest | Target identity | UTC window | Result |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `docs/evidence/unit-54/plan-review-2026-10-06.md` | Plan revision 1 | review | `2396b4a` | N/A | N/A | 2026-10-06 | `FAIL` (fixable); applied in revision 2 |
| `docs/evidence/unit-54/integration-<date>.md` | D7, D8, D14, EG1–EG11, EG15, EG16 | integration/static | Pending | N/A | CI runner, digest-pinned `postgres:18` and `nats-server` 2.14.7 | Pending | Pending |
| `docs/evidence/unit-54/adopter-<date>.md` | D11, D13, EG12, EG14 | integration | Pending | Pending | CI runner | Pending | Pending |

Evidence holds no secrets and no tenant data; all payloads are synthetic.

## 17. Review Disposition (revision 2)

| Finding | Disposition |
| --- | --- |
| H1 table-wide INSERT | Fixed: column-level INSERT, CHECK constraints (8.2), EG5/EG8 |
| H2 no async ack timeout | Fixed: 5 s per-message timeout, pending check (8.4), EG7 |
| H3 incomplete duplicate model | Fixed: backoff capped at 60 s + 10 s jitter inside the 2-minute window; `Duplicate` ack = success (8.4), EG3 |
| H4 live drill rolls NATS twice; wrong rollback | Accepted: D12/EG13 withdrawn, live proof moved to unit 55; NATS-user roll and missing users check recorded (15) |
| H5 OD-1 conflict understated | Fixed: real conflict; ledger entry must reword ingestion deliverable 50 and exit gate 32 (2, 8.4, 15) |
| M1 relay can delete unpublished rows | Fixed: delete-only policy (8.2), EG9 |
| M2 narrow, one-time revoke | Fixed: `REVOKE ALL` plus a standing adopter privilege test (8.2, D11), EG5 before and after |
| M3 failures hold up batches | Fixed: rows marked as acks resolve (8.4), EG7 |
| M4 EG4 not falsifiable | Fixed: claim log and client-side publish count (EG4) |
| M5 EG12 proves the wrong thing | Fixed: cold build, context and `-mod=readonly` assertions (EG12) |
| M6 library changes do not trigger adopters | Fixed: path-filter step in D11, fixture adopter in D10 |
| M7 idempotent effects not proven | Fixed: D14, EG15 |
| M8 invariants 7 and 8 ungated | Fixed: schema registry (8.3, EG8); D9 uniqueness and user-list checks (EG11) |
| M9 recovery missing | Fixed: restore row in 9; residual in 15 |
| L1 no owner policy or discard path | Fixed: audited park functions and owner policy (8.2), EG16 |
| L2 `now()` is transaction time | Fixed: `clock_timestamp()` |
| L3 index does not match the claim order | Fixed: `(next_attempt_at, id)` partial index |
| L4 no `envelope_version` column | Fixed: column added |
| L5 `denied` not readable from the future | Fixed: `timeout` class plus a permission-violation counter |
| L6 EG14 not falsifiable | Fixed: CI fixture adopter, with step removal failing CI |
| L7 overclaim on refusals | Fixed: reworded (2) |
| L8 gauge summing and scrape cost | Fixed: per-minute gauges from the sweep; `max()` in rules |
