# Units 53–54 — Transactional Outbox Contract and Per-Service Relay — Build Plan

## Document Control

| Field | Value |
| --- | --- |
| Status | `DRAFT` 2026-10-06, for owner review. This document authorizes nothing |
| Owner | Platform Engineering |
| Created | 2026-10-06 |
| Last revised | 2026-10-06 |
| Target | Repository (library, schema, tests) and, for the live proof only, the netcup production NATS cluster (`veridex-messaging`) |
| Governing decisions | Owner choice 2026-10-06: per-service relay for unit 54 (not yet in the gate ledger; see section 15). Ingestion approval of the per-service relay, 2026-10-02 (`docs/architecture/ingestion-service-architecture.md`). Build plan units 53 and 54 (`sequential-service-build-plan.md` lines 131–132). Repository contract `.claude/CLAUDE.md` |
| Source facts | `docs/Engineering Documents/temporal-nats-worker-scope.md` §2.1 rules 2–5, §2.4, §8, §9; `services/nats-jetstream/` (streams, generated users, live drill); `docs/evidence/veridex-messaging/nats-jetstream-live-drill-2026-10-06.md`; `services/auth-service/migrations/002_rls_policies.up.sql`; reference repo `caribrefresh-source/k3s-ha@2f269e8` `services/data-consistency/internal/relay/relay.go` and `internal/store/outbox.go` (read-only) |
| Supersedes | None |

This plan follows `docs/planning-standard.md`. It is one phase (OB-1).
Deliverable and Exit Gate numbers start at D1 and EG1. The only cluster
change is the one-off live drill in D12. That drill touches NATS and its
user configuration, so it needs its own authorization under CLAUDE.md
section 12.

# Phase OB-1

## 1. Objective

Give every service that publishes events one shared, tested way to do it:

- **Unit 53 (contract):** a service writes its business change and an outbox
  row in **one** database transaction. The contract fixes the table, the
  envelope on the wire, the subject, the event ID, retention, and the metrics.
- **Unit 54 (relay):** each publishing service runs the relay as library code
  inside its own process. The relay reads **only that service's own outbox**.
  It publishes to NATS JetStream as that service's own NATS user, which may
  publish only the event types that service writes.

Done means:

- the library is proven against real PostgreSQL and a real `nats-server`,
  including crash windows and duplicate delivery;
- the publish path is proven once against the live broker;
- a later service adopts it by adding a migration, a NATS user and a few lines
  of code, with no relay design work.

## 2. Preconditions and Dependencies

- **JetStream infrastructure — Verified.** VERIFIED: live drill, 2026-10-06,
  31/31 checks
  (`docs/evidence/veridex-messaging/nats-jetstream-live-drill-2026-10-06.md`).
  That drill also proved that generated NATS users are refused any subject
  outside their allow list.
- **Owner decision on relay ownership — taken.** Per-service relay, chosen
  2026-10-06. It must be recorded in the gate ledger before build starts
  (section 15).
- **Open decision OD-1 (relay-side dead-lettering) — must be answered before
  D4 is coded.** See section 8.4.
- **No publishing service exists yet.** VERIFIED: no service in this
  repository writes outbox rows. auth-service has no outbox; its
  `tenant_admin.*` names are audit actions (scope §1). So this plan cannot
  make any real service's events Running. The first real adoption is
  ingestion-service (unit 55; the ingestion plan's outbox-writer and relay deliverables).
- **CNPG** for the adopting services is not needed by this plan. The live
  proof runs PostgreSQL inside the drill pod (D12). This avoids touching the
  shared CNPG clusters.

## 3. Scope

### 3.1 In Scope

- The outbox table, roles and RLS: a migration template each service copies
  into its own migrations directory.
- A Go library, `packages/go/outbox`, that provides:
  - `Write`, which takes a `pgx.Tx`, so it cannot be called outside a
    transaction;
  - the relay loop;
  - the retention sweep;
  - metrics.
- The event envelope and subject rule (unit 53 contract).
- Tests at three levels:
  - unit;
  - integration against a real PostgreSQL (same major version as the CNPG
    image) and an embedded `nats-server` 2.14.7;
  - adversarial: crash windows, duplicates, a refused publish, RLS bypass
    attempts.
- A CI check that every subject a service can write maps to exactly one
  declared stream (scope §8 static check), run against the library's own
  test fixtures now and against each adopting service later.
- A one-off live drill (D12) that runs the library's relay against the live
  NATS cluster as a dedicated, publish-limited NATS user.

### 3.2 Out of Scope

- Adopting the library in any service. Each service adopts it in its own
  unit, starting with ingestion-service (unit 55).
- Consumers and their handlers. These belong to each consuming service; the
  idempotent-consumer pattern is scope Example 3.
- notification-service's direct publisher from its own `email_delivery_events`
  table. It moves to this library in its own migration.
- Level-based subject partitioning (the ingestion plan's level-partitioning deliverable). The contract stores
  the subject on the row (section 8.3), so that scheme can change subject building
  without changing the relay.
- A tenant or user event stream (scope §2.4 notes).
- Temporal-started workflows. Rule 7 of the scope is unchanged: services start
  workflows directly, not from events.

### 3.3 Prohibited Shortcuts

- A core-NATS `Publish` instead of a JetStream publish that waits for the
  stream's ack. A core publish to a subject with no stream is lost silently.
- Marking a row published before the stream acks it.
- One relay reading another service's outbox, or a shared outbox table across
  services.
- A relay database role with `BYPASSRLS` or superuser rights.
- Giving the relay's NATS user a wildcard broader than the service's own
  event types.
- Event bodies with document text, file names, e-mail addresses or other
  personal data (scope rule 2).
- Calling the library tests "production validation": they are integration
  proof. Only D12 touches the live broker, and it uses an in-pod database,
  not production data.

## 4. Processes Activated

| Process | Owner | Trigger | Inputs | Outputs | Failure destination | Change |
| --- | --- | --- | --- | --- | --- | --- |
| Outbox write | Publishing service | Business change | `pgx.Tx`, event (tenant, aggregate, type, IDs-only data) | One `outbox` row in the same transaction | Transaction rolls back with the business change | `NEW` |
| Outbox relay | Publishing service (library) | Poll tick, 1 s | Due unpublished rows of this service only | JetStream message with `Nats-Msg-Id` = row ID; row marked published | Row stays unpublished, backoff, alert by age (OD-1) | `NEW` |
| Retention sweep | Publishing service (library) | Hourly | Published rows older than retention | Rows deleted in batches | Retried next hour; alert if published-row count grows | `NEW` |

## 5. Invariants

1. A business change and its outbox row commit together or not at all.
2. A row is marked published only after JetStream acknowledged the message
   into a stream.
3. Every committed row is published at least once, unless an operator removes
   it by a recorded action. No code path drops a row.
4. A message's `Nats-Msg-Id` is the outbox row ID. A re-publish of the same
   row within the stream's duplicate window (2 minutes) is dropped by the
   stream.
5. A service's relay reads and updates only its own service's `outbox` table,
   through a role that can do nothing else.
6. The application role can insert outbox rows only for the current tenant
   and cannot read or update them.
7. Event data carries IDs and enumerations only, never content or personal
   data.
8. Every subject a service can write is in exactly one declared stream and in
   exactly one NATS user's publish list.
9. Consumers may receive duplicates and out-of-order events. This plan does
   not promise exactly-once delivery or any ordering (scope rules 5 and 6).

## 6. Deliverables

| ID | Deliverable | Type | Owner | Repository path | Depends on |
| --- | --- | --- | --- | --- | --- |
| D1 | Outbox contract: table, roles, RLS, envelope, subject rule, retention, metrics (sections 8.2–8.4, 10) | contract | Platform Engineering | `packages/go/outbox/CONTRACT.md` | None |
| D2 | Migration template (up/down) with the table, indexes, grants, the explicit revoke of default privileges from the application role, and RLS policies; plus the CNPG managed-role snippet for the relay role | migration | Platform Engineering | `packages/go/outbox/migrations/` | D1 |
| D3 | `Write(ctx, tx pgx.Tx, Event)` with validation: tenant set, subject valid and built by the service's subject function, data is a JSON object under 16 KiB, denied field names absent | code | Platform Engineering | `packages/go/outbox/` | D1 |
| D4 | Relay loop: claim with `FOR UPDATE SKIP LOCKED`, async JetStream publish with per-batch deadline, mark on ack, backoff on failure, OD-1 behavior | code | Platform Engineering | `packages/go/outbox/` | D1, OD-1 |
| D5 | Retention sweep (published rows older than 7 days, batched deletes) | code | Platform Engineering | `packages/go/outbox/` | D1 |
| D6 | Metrics and alert rule templates (section 10) | code/manifest template | Platform Engineering | `packages/go/outbox/`, `packages/go/outbox/alerts/` | D4, D5 |
| D7 | Integration tests: real PostgreSQL + embedded `nats-server` 2.14.7 with generated users | test | Platform Engineering | `packages/go/outbox/` | D2–D5 |
| D8 | Adversarial tests: crash before mark, crash mid-batch, two relays on one table, refused publish, missing stream, RLS bypass attempts | test | Platform Engineering | `packages/go/outbox/` | D7 |
| D9 | Subject-coverage CI check: every subject a service's subject function can build maps to exactly one stream in `services/nats-jetstream/declarations/streams/` | code/CI | Platform Engineering | `scripts/` or `packages/go/outbox/cmd/check-subjects`, workflow | D1 |
| D10 | CI workflow for the module (fmt, vet, unit, integration with a pinned `postgres` image) | CI | Platform Engineering | `.github/workflows/outbox.yml` | D7, D8 |
| D11 | Adoption guide: the exact steps a service takes (copy migration, add NATS user declaration, wire `Write` and `Relay`, add alerts, add a build context that includes the library) | runbook | Platform Engineering | `packages/go/outbox/ADOPTING.md` | D1–D6, D13 |
| D12 | Live relay drill: a one-off Job that runs the library's relay against the live NATS cluster as a dedicated `outbox-drill` NATS user (publish only `veridex.document.drill.outbox.>`), with PostgreSQL in the same pod; removed after its log is captured | test/evidence | Platform Engineering | `packages/go/outbox/cmd/drill`, a temporary Job, `docs/evidence/unit-54/` | D4, D7, D8 |
| D13 | Build proof: a test image that imports the library from a service-style module builds reproducibly by digest (proves the build-context choice in section 8.1) | test | Platform Engineering | `packages/go/outbox/`, CI | D3 |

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
| Outbox contract (unit 53) | Yes | No | N/A | N/A | N/A | No | `Verified` (integration + live drill) | D1, D7, D8, D12 |
| Relay library (unit 54) | Yes | No | No (D12 only) | No (D12 only) | No (D12 only) | No | `Verified` (integration + live drill) | D4, D7, D8, D12 |
| Relay in a real service | Yes | No | No | No | No | No | Out of scope here: reaches `Verified` in each adopting unit (first: unit 55) | — |

`N/A` for the contract: a contract is a document plus code. It has no workload
of its own, so Declared, Reconciled and Running do not apply. The relay library
has no standing workload either. Its Declared, Reconciled and Running states
exist only for the D12 drill Job, which is removed afterwards.

### 7.1 Specified

Scope §2.1 rules 2–5, §2.4 and §9, this plan, and the owner's per-service
relay choice. Specified: Yes.

### 7.2 Coded

D2–D6 and D9. Tests must have run, not merely exist (D7, D8, D10).

### 7.3 Declared

D12 only: the drill Job manifest, reachable from the `nats` Application, plus
the `outbox-drill` user in `services/nats-jetstream/declarations/users/` and
the re-rendered NATS config.

### 7.4 Reconciled

D12 only: the `nats` Application Synced/Healthy at the commit that adds the
drill Job.

### 7.5 Running

D12 only: the Job completes. There is no Service, so no EndpointSlice applies.

### 7.6 Verified

- Integration and adversarial gates EG1–EG12 pass in CI, with the run's
  results copied into `docs/evidence/unit-54/`.
- The live drill EG13 passes, with its log retained.
- Limitation, stated in the evidence: the live drill uses an in-pod
  PostgreSQL, not a CNPG cluster. Each adopting service re-proves EG1–EG4
  against its own CNPG database in its own unit.

## 8. Technical Detail

### 8.1 Architecture and Ownership

```text
service process
  business handler --pgx.Tx--> outbox.Write --(same transaction)--> outbox table
  outbox.Relay (goroutine) --relay DB role--> outbox table (this service only)
                           --NATS user <service>--> JetStream (declared streams)
```

- **Library location.** It goes in its own Go module,
  `github.com/veridexaicom-source/veridex-platform/packages/go/outbox`.
  Services import it with a `replace` directive to the local path.
- **Build context.** Today each service image builds with its own directory
  as the Docker context (VERIFIED: `services/auth-service/Dockerfile`, and
  `services/nats-jetstream` is the same). A `replace` to `../../packages/...`
  is outside that context. Adopting services therefore build with the
  repository root as context and copy only their own directory and the
  library. ASSUMED workable until D13 proves it.
- **Rejected alternatives.**
  - *One central relay* (the reference repo's data-consistency service). It
    needs credentials for every service database, cross-tenant reads and
    publish rights on all of `veridex.>`. The owner rejected it on
    2026-10-06.
  - *A Temporal activity relay.* It turns every event into a workflow run,
    and it does not cover services that do not use Temporal.
  - *Vendoring a copy of the library into each service.* The copies drift.
  - *A NATS operator.* NACK is not in the Approved Stack.

### 8.2 State and Data Model

One `outbox` table per service database (D2):

| Column | Type | Rule |
| --- | --- | --- |
| `id` | `uuid` PK | UUIDv7, generated by `Write`; becomes `Nats-Msg-Id` and the envelope `id` |
| `tenant_id` | `uuid NOT NULL` | Must equal `current_setting('app.current_tenant_id')` on insert (RLS `WITH CHECK`) |
| `aggregate_type` | `text NOT NULL` | Subject token, e.g. `document` |
| `aggregate_id` | `uuid NOT NULL` | |
| `event_type` | `text NOT NULL` | Migrated types unchanged; new types end in `.v1` (scope §2.2) |
| `subject` | `text NOT NULL` | Built by the service's subject function at write time (section 8.3) |
| `data` | `jsonb NOT NULL` | IDs and enumerations only; at most 16 KiB |
| `occurred_at` | `timestamptz NOT NULL DEFAULT now()` | |
| `published_at` | `timestamptz NULL` | Set only after the stream's ack |
| `attempt_count` | `int NOT NULL DEFAULT 0` | |
| `next_attempt_at` | `timestamptz NOT NULL DEFAULT now()` | Backoff |
| `last_error` | `text NULL` | Truncated to 1 KiB; no payload content |

Indexes:
- `(next_attempt_at) WHERE published_at IS NULL`, for claiming;
- `(published_at) WHERE published_at IS NOT NULL`, for the retention sweep.

Roles and RLS (D2), following the app/owner role split auth-service already
uses (VERIFIED: `auth-db-app-credentials`, `auth-db-owner-credentials`):

- The table has `ENABLE ROW LEVEL SECURITY` and `FORCE ROW LEVEL SECURITY`.
- **Roles are not created by the migration.** Each role is a CNPG managed
  role in the service's `Cluster` spec (`.spec.managed.roles`, with a
  `passwordSecret`), as `auth_app` is today (VERIFIED:
  `kubernetes/platform/databases/auth/10-cluster.yaml`). The migration only
  grants and revokes.
- **Default privileges must be overridden.** auth-service's migration
  `031_grant_auth_app.up.sql` sets
  `ALTER DEFAULT PRIVILEGES ... GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO auth_app`
  (VERIFIED). A new `outbox` table would silently give the application role
  read, update and delete. So the D2 migration explicitly runs
  `REVOKE SELECT, UPDATE, DELETE, TRUNCATE ON outbox FROM <app role>` after
  creating the table, and EG5 proves it.
- **Application role:**
  - `GRANT INSERT` only. `Write` uses a plain `INSERT` with no `RETURNING`,
    because `RETURNING` needs `SELECT`;
  - policy `outbox_tenant_insert` `FOR INSERT ... WITH CHECK (tenant_id = current_setting('app.current_tenant_id')::uuid)`;
  - no `SELECT`, `UPDATE` or `DELETE`.
- **Relay role (`<service>_outbox_relay`):**
  - `GRANT SELECT, DELETE` and `UPDATE (published_at, attempt_count, next_attempt_at, last_error)` on `outbox` only;
  - `NOBYPASSRLS`;
  - policy `outbox_relay` `TO <service>_outbox_relay USING (true)`, which
    reads across tenants on this one table only;
  - no grants on any other table.
- **Limitation, stated honestly.** Both roles' credentials sit in the same
  pod. The split protects against SQL injection through the application
  pool and against code mistakes. It does not protect against a compromised
  process.

Retention: published rows are deleted after 7 days, matching the streams'
`max_age`. Unpublished rows are never deleted by code.

### 8.3 API and Event Contracts

The envelope is the message body, JSON (D1):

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

Subject:
- The default is `veridex.<aggregate_type>.<event_type>`, the scope §2.2 rule.
- Each service supplies its subject function. `Write` validates the result:
  - every token is valid;
  - there is no wildcard;
  - it has the `veridex.` prefix.
- `Write` stores the subject on the row, and the relay publishes the stored
  subject unchanged. A later subject scheme (for example level partitioning in
  the ingestion plan) changes only the service's subject function.
- Mixed-version rows keep the subject they were written with.

Compatibility:
- Adding a field to `data` is compatible.
- Removing or renaming a field, or changing its meaning, needs a new event
  type with a new version suffix.
- `envelope_version` changes only by a new plan.

### 8.4 Transactions, Idempotency, and Ordering

Write: `Write` takes a `pgx.Tx`, so it cannot run outside the caller's
transaction. It returns an error, and the caller's transaction rolls back,
when:
- the subject is invalid;
- `data` is not an object or is too large;
- `data` contains a denied field name (`filename`, `file_name`, `email`,
  `recipient`, `text`, `body`, `content`; extended per service, scope §8).

Relay cycle (D4), as the relay role:

1. Begin a transaction.
2. Claim up to 50 rows:
   `SELECT ... WHERE published_at IS NULL AND next_attempt_at <= now()
   ORDER BY next_attempt_at, id LIMIT 50 FOR UPDATE SKIP LOCKED`.
3. Publish each row with JetStream async publish, `Nats-Msg-Id` = `id`.
   Wait for every ack within a 10-second batch deadline.
4. For each acked row, set `published_at = now()`.
5. For each failed or timed-out row:
   - `attempt_count + 1`;
   - `next_attempt_at = now() + min(2^attempt × 1 s, 5 min)`, with jitter;
   - `last_error`, truncated.
6. Commit.

Why this is safe:
- **Crash before commit.** Nothing is marked, the locks are released, and
  the rows are published again on the next cycle. Within 2 minutes the
  stream drops the duplicate (`Nats-Msg-Id`). After that, consumers must
  dedupe by envelope `id` (scope Example 3).
- **Two or more relays** (several pods of one service): `SKIP LOCKED` gives
  each row to one claimer at a time. No leader election is needed.
- **Bounded lock time.** A transaction is open for at most the 10-second
  batch deadline plus the database round trips.

Ordering: none is promised (invariant 9). Rows are published roughly in
`next_attempt_at` order. A retried row can follow later rows.

**OD-1 — what happens after repeated publish failures. Owner decision
needed.** Two plans disagree:

- `temporal-nats-worker-scope.md` §2.4: the relay keeps the row, retries and
  alerts, and never marks it sent.
- `enterprise-ingestion-service-plan.md` (Process table "Retry then DLQ";
  failure table "Backoff then DLQ"): the relay moves a row to a DLQ after
  retries.

Recommendation: **no relay-side DLQ**. The row retries forever with capped
backoff and pages by age:
- A publish failure is an infrastructure problem (NATS down, missing stream,
  missing permission), not a bad message. `Write` already validated the
  payload. Moving the row aside would hide the problem and need a manual
  replay.
- A second dead-letter store, next to the `DEADLETTER` stream, is a second
  recovery mechanism for the same data (CLAUDE.md §9 point 3).
- Under this reading, the ingestion plan's "DLQ" means the consumer-side
  `DEADLETTER` stream. If accepted, the ingestion plan's two cells get a
  one-line clarification in their own change.

### 8.5 Runtime and Capacity Model

- The relay runs in-process, one goroutine per service pod.
- CPU and memory: ASSUMED negligible next to the service. This is measured in
  D7 at 1,000 rows per second. The service's existing requests are not raised
  without a measurement (memory: size from measurements).
- Database load per pod:
  - one claim query per second when the outbox is idle, using the partial
    index;
  - one hourly batched delete.
- Backpressure:
  - if NATS is slow, batches time out and back off;
  - business writes are never blocked by the relay;
  - the outbox grows until NATS recovers, bounded only by database size and
    caught by the age alert.
- JetStream capacity is unchanged: the stream budget is in the scope §2.4
  storage table.

## 9. Failure Model

| Failure | Durable state | Caller result | Retry/recovery owner | Reconciliation | Alert threshold |
| --- | --- | --- | --- | --- | --- |
| Business transaction fails | Neither change nor row | Error to caller | Caller | None needed | Service's own error rate |
| Invalid event at write | Neither (transaction rolls back) | Error to caller | Service developer | CI tests | Service's own error rate |
| NATS unavailable | Row unpublished | Business call already succeeded | Relay backoff | Automatic on recovery | Oldest unpublished > 2 min warning, > 10 min page |
| Subject has no stream | Row unpublished, `last_error` "no stream" | Succeeded | Operator: add stream or fix subject | Relay retries until fixed | Same age alert; D9 should prevent it |
| Relay NATS user lacks the subject | Row unpublished, ack timeout | Succeeded | Operator: fix user declaration | Relay retries | Same age alert; D9 + EG7 prevent it |
| Relay crashes after ack, before commit | Row unpublished, message in stream | Succeeded | Relay republishes | Stream dedup (≤ 2 min) or consumer dedup | None (expected) |
| Two relays on one table | Rows locked per claimer | Succeeded | `SKIP LOCKED` | None needed | None |
| Retention sweep fails | Published rows kept longer | Succeeded | Next hourly run | Automatic | Published-row count > 2× daily volume |
| Database unavailable | Business writes fail; relay idle | Error to caller | Service and CNPG | CNPG recovery | Service and CNPG alerts |

## 10. Observability and SLOs

| SLI | SLO/threshold | Measurement | Alert | Dashboard |
| --- | --- | --- | --- | --- |
| Publish delay | 99% of rows published within 30 s of commit (PROPOSED) | `outbox_publish_delay_seconds` histogram (`published_at - occurred_at`) | Burn-rate alert per service (D6 template) | Per-service Grafana panel |
| Oldest unpublished row age | < 2 min | `outbox_oldest_unpublished_age_seconds` gauge | Warning > 2 min, page > 10 min | Same |
| Unpublished rows | Trend only | `outbox_unpublished_rows` gauge | None alone | Same |
| Publish outcome | Trend only | `outbox_publish_total{result="ok|timeout|no_stream|denied|error"}` | Ratio of non-ok > 5% over 10 min | Same |
| Retention backlog | < 2× daily published volume | `outbox_published_rows` gauge | Warning on breach | Same |

Labels are `service` and `subject_aggregate` only, never tenant or IDs, to
keep cardinality bounded.

## 11. Security and Privacy

- **Authentication and authorization.** Each service's relay uses its own
  NATS user. That user's publish list holds only the service's own event
  types (per event type, not per aggregate, because several services share
  aggregates; scope §2.4). It has no stream or consumer management rights.
  It subscribes only to its own reply inbox `_INBOX_<user>.>`: the library
  sets `CustomInboxPrefix`, without which JetStream acks never arrive and every
  publish times out. The live drill proved such users are refused other
  subjects (VERIFIED, 2026-10-06). EG7 re-proves it for the relay path.
- **Tenant isolation.** The application role can only insert for the current
  tenant (RLS `WITH CHECK`). The relay role reads across tenants on the
  `outbox` table only. EG5 attempts the bypasses: the application role reads,
  updates, or inserts for another tenant; the relay role reads any other
  table. These run against the production-equivalent migration, not a
  relaxed test schema (CLAUDE.md §8).
- **Network and workload identity.**
  - Services reach NATS 4222 under the per-client label rules in scope §2.5.
  - TLS to NATS is pinned with the NATS CA, as the mover does.
- **Secrets.** One new NATS password per adopting service, plus one relay
  database password per service. Both are SOPS + age, registered in
  `docs/security/secret-register.yml` in the adopting unit. D12 adds one
  short-lived `outbox-drill` password, removed with the drill.
- **Data and PII.** IDs only (invariant 7), enforced at write time (D3) and
  in CI (D9 extends the scope §8 denied-field check). JetStream is not
  encrypted at rest (VERIFIED: `nats.yaml`), which is why this rule exists.
- **Abuse controls.**
  - a 16 KiB payload cap;
  - batch size and deadline caps;
  - no per-tenant publish rate limit here. The per-tenant start rate limit
    in scope §5 is for Temporal starts.
- **Audit.** Not an audit log: outbox rows are deleted after 7 days. Services
  that need an audit trail keep their own (auth-service's `tenant_admin.*`
  audit actions stay where they are).

## 12. Migration and Compatibility

- **Current to target.** Nothing publishes today, so there is no cutover. Each
  adopting service applies the D2 migration as a normal forward migration.
- **Database evolution.** Expand-only. A later column is added nullable with
  a default. The table is never rewritten in place. Released migrations are
  never edited (CLAUDE.md §4).
- **Mixed versions.** Old and new service pods share one table. Rows keep
  their stored subject and envelope version, and a relay publishes any row
  regardless of which pod version wrote it.
- **Event compatibility.** Section 8.3. D9 fails CI when a new subject has no
  stream.
- **Backfill.** None. Events are not backfilled for changes made before a
  service adopts the outbox.
- **Point of no return.** None in this plan. For a service, the point of no
  return is the first consumer that depends on its events. That belongs to
  the service's unit.

## 13. Exit Gates

| ID | Assertion | Method/command | Proof class | Pass threshold | Deliverables |
| --- | --- | --- | --- | --- | --- |
| EG1 | A business change and its outbox row commit or roll back together | Integration test: forced rollback after `Write`; forced failure of `Write` | integration | 0 orphan rows, 0 changes without a row, over 1,000 runs | D2, D3, D7 |
| EG2 | Every committed row is published at least once | 10,000 rows, relay killed at random points 20 times, then run to empty | integration | 10,000 distinct `id`s in the stream; 0 rows unpublished at the end | D4, D7 |
| EG3 | Duplicates within the window are dropped by the stream | Crash after ack and before commit, restart within 2 min | integration | Stream holds 1 message per `id` | D4, D7 |
| EG4 | Two relays never both publish a row in one cycle, and none is skipped | Two relays on one table, 10,000 rows | integration | Every `id` published, 0 double-claims inside one cycle (duplicates only after a crash) | D4, D7 |
| EG5 | RLS and grants hold against bypass attempts, including with default privileges like `031_grant_auth_app` in place | Application role: select, update, delete, truncate, insert for another tenant. Relay role: select another table, update a non-granted column. Run with an `ALTER DEFAULT PRIVILEGES` grant to the application role applied before the migration | integration | Every attempt refused; control attempts succeed | D2, D8 |
| EG6 | Missing stream never loses a row | Publish to a subject with no stream | integration | Row unpublished, `last_error` set, `result="no_stream"` counted; published after the stream is added | D4, D8 |
| EG7 | A publish the NATS user is not allowed is never marked sent | Relay user without the subject in its list | integration | Row unpublished, `result="denied"` or `timeout` counted | D4, D8 |
| EG8 | `Write` rejects invalid events | Bad subject, wildcard, oversize, non-object, each denied field name | unit | All rejected; transaction rolls back | D3 |
| EG9 | Retention deletes only published rows past retention | Mixed rows, sweep run | integration | Only published rows older than 7 days deleted | D5, D7 |
| EG10 | Metrics report the real state | Scrape during EG2 and EG6 | integration | Gauges and counters match database and stream counts | D6, D7 |
| EG11 | Every subject a fixture service writes maps to exactly one stream | D9 against fixtures with a missing and an overlapping subject | static | Good fixture passes; both bad fixtures fail | D9, D10 |
| EG12 | A service-style module that imports the library builds reproducibly by digest | D13 build twice from one commit | integration | Same digest both times | D13 |
| EG13 | The relay publishes to the live broker as a publish-limited user, keeps rows on refusal, and leaves no drill data | D12 live drill: publish to allowed subject (ack, row marked, message present); publish to a refused subject (row kept); cleanup | live_runtime | All checks PASS; drill subjects purged; `outbox-drill` user removed afterwards | D12 |
| EG14 | The contract and adoption guide are complete: a fixture service built only from `CONTRACT.md` and `ADOPTING.md` works | A reviewer who did not write the library builds a fixture service from the two documents alone, then runs EG1-EG4 and EG5 against it | integration | EG1-EG5 pass on the fixture; every gap found is fixed in the documents | D1, D11 |

## 14. Rollback

### 14.1 Triggers and Authority

Any failed exit gate before closure blocks closure; there is nothing to roll
back in production because nothing adopts the library in this plan. For D12,
a trigger is any drill check failing in a way that leaves data or a user
behind; the owner authorizes the drill and its removal.

### 14.2 Application and GitOps Reversal

- The library and CI: revert the commits.
- D12: revert the PR that added the drill Job and the `outbox-drill` user.
  Argo CD prunes the Job, and the reconciler regenerates users without
  `outbox-drill`.

### 14.3 Database and Data Handling

No production database is touched. The D2 migration has a down file for
development use only. Adopting services never migrate down in production
(the same rule as the OIDC rollout).

### 14.4 Event, Workflow, and Object Handling

The D12 drill publishes only to `veridex.document.drill.outbox.>` in the
DOCUMENT stream, deletes its messages by sequence, and purges that subject.
No consumer reads drill subjects.

### 14.5 Rollback Verification

After D12's removal:
- `outbox-drill` is absent from the rendered NATS config;
- the drill Job and pod are gone;
- the DOCUMENT stream holds no `veridex.document.drill.>` messages, checked
  through the existing NATS drill's driver path.

## 15. Residual Risks and Deferred Work

| Risk/work | Severity | Temporary control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |
| The owner's per-service relay choice is not yet in the gate ledger | Medium | This plan cites it | Owner | Before D2 is merged | OB-1 |
| OD-1 (relay-side DLQ) contradicts the ingestion plan | Medium | D4 is not coded until it is answered | Owner | Before D4 | OB-1 |
| Relay and application roles share one pod | Low | SQL-level separation only; stated in 8.2 | Platform Engineering | Accepted | — |
| An adopting service's existing default privileges re-grant the application role on `outbox` | High if missed | D2 revoke + EG5; the ADOPTING guide makes it a checklist item | Each adopting unit | Each adoption | Each adopting unit |
| Duplicates after the 2-minute window | Low | Consumers dedupe by envelope `id` (scope Example 3) | Each consuming service | Accepted | Each consumer unit |
| Build context change for adopting services is unproven | Medium | D13/EG12 | Platform Engineering | OB-1 | OB-1 |
| Live proof uses in-pod PostgreSQL, not CNPG | Low | Each adopting unit re-runs EG1–EG4 on its CNPG database | Each adopting unit | Unit 55 | Unit 55 |
| notification-service's direct publisher is not covered | Low | Out of scope; moves to the library in its migration | notification-service unit | Its unit | Its unit |
| `nats-jetstream` reconciler/mover image has no CI publish path (found 2026-10-06) | Low | Hand-pinned digests | Platform Engineering | Separate change | — |

## 16. Evidence Manifest

| Evidence | D/EG | Proof class | Commit | Image digest | Target identity | UTC window | Result |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `docs/evidence/unit-54/integration-<date>.md` | D7, D8, EG1–EG11, EG14 | integration/adversarial/static | Pending | N/A | CI runner, pinned `postgres` and `nats-server` 2.14.7 | Pending | Pending |
| `docs/evidence/unit-54/build-<date>.md` | D13, EG12 | integration | Pending | Pending | CI runner | Pending | Pending |
| `docs/evidence/unit-54/live-drill-<date>.md` | D12, EG13 | live_runtime | Pending | Pending | netcup cluster (`kube-system` UID `d7d8a462-…`) | Pending | Pending |

Evidence holds no secrets and no tenant data; drill payloads are synthetic.
