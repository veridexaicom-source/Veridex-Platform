# Temporal and NATS workers — scope

Status: PROPOSED. Plan only; nothing is built, deployed or authorized by this
document. Each phase needs its own authorization under `AGENTS.md`
§12 (the owner's own interactive message, §16) and an ordering decision like O15.
Date: 2026-09-28 (revision 2: stream table, workflow starts and permissions
re-checked against code; see Appendix, Pass 6 onward).
Relates to: sequential-service-build-plan.md units 43, 44, 54, 66, 91, 93;
the Temporal worker plan (`temporal-worker-service-plan.md`, unmerged branch
`claude/focused-mccarthy-wfijzm`, commit `47662bd`), whose Phase TW-1/TW-2
this document keeps as phase T0.

Evidence labels follow CLAUDE.md §1. "Reference repo" means
`caribrefresh-source/k3s-ha` at `2f269e8` (read-only source of the code <!-- provider-drift-ok: cites the read-only reference repository as migration source, deploys nothing there -->
being migrated). Reference paths below are under its `services/`.

---

## 1. Current state

| Fact | Label | Where |
|---|---|---|
| Temporal Server runs in `veridex-messaging`. Frontend serves TLS; client certificates are not required (`requireClientAuth: false`). | VERIFIED | `kubernetes/platform/workflow/temporal/temporal.yaml`, `02-frontend-tls.yaml` |
| The comment "Temporal's frontend has no TLS or authentication in this build" is out of date, and so is the worker plan's §0, which repeats it. | VERIFIED | `gitops/platform/temporal/application.yaml:19` |
| The only Temporal namespace is `gate14` (test, 3-day retention). No worker exists. | VERIFIED (repo) | same; `tools/gate14-temporal-worker/` |
| NATS: 3 servers, JetStream file store `max_file_store: 8Gi` on a 10Gi `longhorn-strict-local` PVC per server. Client port 4222 is TLS, password auth, no client certificates. No encryption at rest configured. | VERIFIED | `kubernetes/platform/messaging/nats/nats.yaml` |
| NATS account `APP` has one user, `gate14`. No streams or consumers are declared. | VERIFIED | same |
| `veridex-messaging` holds **test data only** until its network policies are enforced; each namespace's enforcement is its own authorized change. `test-only-O10` credentials must be rotated or deleted before Gate 15 closes. | DOCUMENTED | `docs/evidence/gate-ledger.md` row O19 |
| `veridex-workers` is still a planned namespace. | VERIFIED | `kubernetes/cluster/namespaces/planned/veridex-workers.yaml` |
| Declared Temporal policy admits every pod in `veridex-workers` on 7233, and `world` on 7233 (kubelet-probe workaround). It does not admit `veridex-auth`. | VERIFIED | `kubernetes/cluster/network-policy/declared/veridex-messaging/20-temporal.yaml` |
| Declared NATS policy admits 4222 only from `veridex.io/nats-client=true` pods **in `veridex-messaging`** (a label-only selector in a namespaced policy matches that namespace only). | VERIFIED (label semantics DOCUMENTED, Cilium docs) | `.../veridex-messaging/10-nats.yaml` |
| auth-service here already starts `TenantOffboardingWorkflow` directly through a Temporal client. Defaults: namespace `dip`, task queue `standard_default`; disabled when `TEMPORAL_HOST` is empty. | VERIFIED | `services/auth-service/internal/config/config.go` |
| auth-service has no outbox. Its `tenant_admin.*` names are audit-log actions, not published events. | VERIFIED | `services/auth-service/internal/handler/tenant_admin.go` |

What the reference repo does (VERIFIED by reading its code):

- **12 workflows in three services.** `temporal-workers` registers
  ProcessDocument (with HITL gates), FileIngestion, TrashSweep, CryptoErase,
  TenantProvisioning, TenantProvisioningReconcile, TenantOffboarding,
  UploadSessionExpiry and UploadBatchExpiry. `preview-service` runs its own
  worker for PreviewConversion. `governance-service` runs its own worker for
  ExportWorkflow and TransitionWorkflow.
- **Workflows are started directly, not from NATS events.** Each owning
  service calls the Temporal client with a deterministic workflow ID:
  - ingestion-service starts ProcessDocument
    (`ingestion-service/internal/temporal/starter.go:80`,
    `ALLOW_DUPLICATE_FAILED_ONLY`). A sweep restarts documents whose workflow
    never started (`temporal_workflow_id IS NULL`, `ingestion_service.go:550`).
  - auth-service starts tenant provisioning and offboarding.
  - data-consistency starts CryptoErase as `gdpr-erase-<document>`.
  - file-manager starts PreviewConversion.
  - governance-service starts its export and lifecycle workflows.
  - temporal-workers starts four cron workflows at start-up with
    `CronSchedule`: TrashSweep daily; TenantProvisioningReconcile,
    UploadSessionExpiry and UploadBatchExpiry hourly.
- **FileIngestion is a stub with no starter.** It is registered
  (`temporal-workers/internal/workers/file_workflows.go:24`), but no code
  starts it.
- **Outbox and relay.** Services write events to an outbox table in the same
  transaction as the change. **data-consistency** is the generic relay: it
  republishes every row to JetStream at
  `docintel.<aggregate_type>.<event_type>` (`data-consistency/internal/relay/relay.go:110`).
  Event types can contain dots, so subjects have a variable number of tokens.
  Example: file-manager's quarantine consumer reads exactly
  `docintel.document.document.quarantined`
  (`file-manager/internal/consumer/quarantine_projection.go:44`).
- **Several services publish the same aggregate** (details in §2.4), and
  temporal-workers itself writes outbox rows.
- **One publisher bypasses the outbox relay.** notification-service polls
  its own `email_delivery_events` table and publishes
  `docintel.email_provider_event.<type>` directly; the payload includes the
  recipient's e-mail address
  (`notification-service/internal/emaileventrelay/relay.go:90`).
- **Consumers** (JetStream unless noted): file-manager
  (`document.document.quarantined`); data-consistency search sync
  (`document`, `embedding`, `entity`); rag-orchestrator (`document`);
  processing-authorization (`document.document.*`, and a plain core-NATS
  subscription on `processing_authorization_mode.>` for cache invalidation);
  hitl-service (`processing-authorization-decision.>`); temporal-workers'
  Gate 1 bridge (`gate1_review_decision.>`); notification-service
  (`docintel.>`, everything).
- **Event payloads carry file names.** `document.uploaded` and
  `document.quarantined` include `filename`
  (`ingestion-service/internal/service/ingestion_service.go`, `eventPayload`
  and `quarantineEventPayload`).
- `temporal-workers/internal/gate1signal` is the one NATS→Temporal bridge. It
  consumes `docintel.gate1_review_decision.>`, acts on
  `hitl.gate1.approved.v1` / `rejected.v1`, and signals the waiting
  ProcessDocument workflow (`gate1-decision`). It subscribes with
  `DeliverNew`, so decisions published before it first starts are skipped.
- ProcessDocument runs Continue-As-New after **every third completed gate**
  (`hitl_gates.go`), carrying progress in its input, and guards each step
  with `workflow.GetVersion`.
- Several services create JetStream streams at start-up (`AddStream`), and
  more than one uses the wildcard `docintel.>`. Their own tests record that
  overlapping wildcard streams misroute messages.
- temporal-workers depends on **Vault** (`internal/vaultdek`, data-encryption
  keys) and **Ollama** (`internal/ollamaclient`, model `phi4-mini`). Neither is
  in the Approved Stack (CLAUDE.md §6).

---

## 2. Proposed change

Scope boundary. **Included:** Temporal workflows and task queues, workflow
start paths, NATS streams, consumers and users, the Gate 1 bridge,
dead-lettering, and the network paths they need. **Excluded:** the unit 54
relay decision (framed in §9, not made); Gate 35; mTLS design; the key
manager and LLM serving decisions; a tenant event stream; FileIngestion's
trigger; fixing the worker plan's stale §0 (listed in §9).

### 2.1 Rules

1. **Temporal** runs work with several steps, waits (timers, human approval)
   or retries. **NATS** announces that something happened. NATS never holds
   workflow state; Temporal is never the event bus.
2. **Events carry IDs, not content.** No document text, file names, e-mail
   addresses or other personal data in an event body: JetStream here is not
   encrypted at rest. Consumers fetch details from the owning service. The
   reference breaks this (file names, a recipient e-mail; §1), so the
   migrated payloads drop those fields, and every consumer that reads them is changed in the same
   service migration.
3. **Streams and consumers are declared in Git.** Applications get no
   permission to create, change or delete either.
4. **One NATS user per service**, allowed to publish only the exact event
   types it writes (§2.4).
5. **Every event is published once per source row (outbox, or
   notification-service's own event table), with `Nats-Msg-Id` set to that
   row's ID**, so the stream's duplicate window drops a re-publish. Every
   publish is a JetStream publish that waits for the stream's ack, never a
   core-NATS publish, so a subject with no stream is an error, not a silent
   drop. Consumers are still idempotent (CLAUDE.md §7) because the duplicate
   window is short.
6. **Consumers never assume order.** JetStream redelivery can reorder
   messages; a handler must cope with, say, a delete arriving before an
   update.
7. **The service that owns a change starts its workflow directly**, with a
   workflow ID built from the thing it acts on, and a sweep restarts any start
   that failed (the reference pattern, §1). NATS is used to reach a workflow
   only for signals (the Gate 1 bridge). A new event-triggered start needs its
   own decision.
8. **Every workflow and every event carries the tenant ID.** One Temporal
   namespace for all tenants is recommended; Gate 35 must confirm it before
   any phase that handles tenant data. **Confirmed 2026-10-05** (Gate 35 step
   (a), ledger O30, `docs/architecture/tenant-isolation-model.md`): one
   namespace, `veridex`. Workflow payloads carry tenant identifiers only until
   payload encryption is decided.

### 2.2 Names

Existing names disagree (auth-service: `dip` / `standard_default`; worker
plan D5 suggests e.g. `veridex-workers` as the namespace). This scope fixes
them. auth-service's defaults change in the same change that enables its
Temporal client, and the worker plan's D5 uses the namespace below:

| Thing | Name |
|---|---|
| Temporal namespace (production) | `veridex` |
| Task queues | `<owning-service>-<purpose>` (worker plan D6). temporal-workers: `temporal-worker-liveness`, `-lifecycle`, `-intake`, `-document`, `-document-priority`, `-hitl`. Service-owned workers: `preview-service-conversion`, `governance-service-workflows`. |
| Subjects | `veridex.<aggregate_type>.<event_type>`: the reference relay rule with a new prefix. Event types are migrated **unchanged** (consumers compare them exactly, e.g. `quarantine_projection.go`). New event types end in a version, `.v1`. |
| Streams | one per event area, grouping related aggregate types (§2.4) |

### 2.3 Temporal scope, in build order

| Phase | Workflows (who starts them) | Queue | Hard prerequisites |
|---|---|---|---|
| T0 Foundation | `HeartbeatWorkflow` (the worker itself). T0 = TW-1/TW-2 of the worker plan, including its EG1–EG12. | `-liveness` | `veridex-workers` promoted; ordering decision |
| T1a Tenant lifecycle | TenantProvisioning, TenantOffboarding (auth-service); TenantProvisioningReconcile (hourly, the worker) | `-lifecycle` | T0 closed; **Temporal client mTLS + authorizer**; Gate 35; `veridex-messaging` network policies enforced (O19); Temporal ingress from `veridex-auth` |
| T1b Crypto-erase | CryptoErase (data-consistency, `gdpr-erase-<document>`) | `-lifecycle` | T1a; a recorded decision on the key manager (Vault is not approved) |
| T2 Intake sweeps | UploadSessionExpiry, UploadBatchExpiry (hourly), TrashSweep (daily), all started by the worker | `-intake` | ingestion-service and client-sync-service migrated (they own the upload tables); MinIO documents bucket and scoped keys (Gate 18); outbox relay (unit 54), because temporal-workers writes `upload_batch` and `document` events |
| T3 Document pipeline | ProcessDocument with HITL gates (ingestion-service, plus its restart sweep) | `-document`, `-document-priority`, `-hitl` | OCR, NLP, PII, hitl-service, processing-authorization migrated; a recorded decision on LLM serving (Ollama is not approved); the Gate 1 bridge |
| With their services | PreviewConversion (file-manager starts; preview-service runs); governance ExportWorkflow and TransitionWorkflow (governance-service) | service-owned queues (§2.2) | the owning service's migration; same namespace, mTLS identity and naming rules |
| Later | GDPR deletion (unit 93), backup orchestrator (unit 91) | own queues | their own decisions |

Excluded: FileIngestion (a stub with no starter in the reference; it needs
its own design first) and the reference `gpu_tasks` stub queue (no GPU
exists).

Scheduled workflows: the reference uses `CronSchedule`. Whether to keep it or
move to Temporal Schedules is decided in T2, before the first scheduled
workflow ships.

Why mTLS moves from "residual risk" to a T1a prerequisite: the frontend
admits `world` on 7233 and checks no client identity, so any reachable client
can start, signal or terminate any workflow. That is tolerable for a
heartbeat (T0); it is not tolerable once workflows act on tenants.

**Status (2026-10-04):** this prerequisite is met as decided. The
client-auth plan chose tokens, not client mTLS (gate ledger O22 D3). Since
TA-3, every call to the frontend is authorized from a short-lived
auth-service JWT with one role per workload
(`docs/evidence/temporal-auth/ta3-closure-2026-10-04.md`). The other T1a
prerequisites are tracked in `docs/evidence/temporal-auth/closure.md`.

### 2.4 NATS scope

The reference publishes everything into one stream, `docintel-events`
(`file-manager/internal/config/config.go`). This scope splits it into six
streams by event area, plus dead-letter and a store for JetStream's
delivery-failure advisories, so each area gets its own
retention, size cap and permissions. Publishers, aggregate types and
consumers below are VERIFIED from every outbox write (`INSERT INTO outbox`,
`AggregateType:`), direct publish and subscription in the reference:

| Stream | Subjects (`veridex.` + aggregate + `.>`) | Publishers (outbox) | Consumers | Needed from |
|---|---|---|---|---|
| `DOCUMENT` | `document`, `entity`, `embedding` | ingestion-service (`document.uploaded`, `document.quarantined`); temporal-workers (`DocumentDeletionRequested`, `DocumentRejectedAsTrash`, `DocumentTrashSoftDeleted`, `DocumentProcessingCanceled`, `HITLEscalation.*`, other document events; `entity` `extracted`); file-manager (`entity` `superseded`) | file-manager (quarantine projection), data-consistency (search sync), rag-orchestrator (cache invalidation), processing-authorization, notification-service | T2 |
| `FILE` | `file`, `folder`, `share`, `comment` | file-manager | notification-service | T2 |
| `UPLOAD_BATCH` | `upload_batch` | client-sync-service, ingestion-service, temporal-workers (`upload_batch.released`) | notification-service | T2 |
| `HITL` | `gate1_review`, `gate1_review_decision`, `gate1_transaction`, `gate1_breakglass_grant`, `gate1_sample_defect_scope` | hitl-service | Gate 1 bridge (`gate1_review_decision` only), notification-service | T3 |
| `AUTHZ` | `processing_authorization_mode`, `processing-authorization-policy`, `processing-authorization-decision` | processing-authorization | hitl-service (`processing-authorization-decision`), processing-authorization (mode cache invalidation), notification-service | T3 |
| `NOTIFICATION` | `email_provider_event` | notification-service (direct publish from its own table, not the outbox) | UNKNOWN: no consumer found in the reference | with notification-service |
| `DEADLETTER` | `veridex.deadletter.>` | the dead-letter mover only | operators | T2 |
| `ADVISORIES` | `$JS.EVENT.ADVISORY.CONSUMER.MAX_DELIVERIES.>`, `$JS.EVENT.ADVISORY.CONSUMER.MSG_TERMINATED.>` | the NATS server | the dead-letter mover | T2 |

Notes on the table:

- `embedding` has consumers (data-consistency) and appears in erasure code,
  but no outbox write for it was found. It stays in `DOCUMENT` so a future
  publisher needs no new stream. UNKNOWN: which service will publish it.
- Aggregate names are used exactly as the reference writes them, including
  the hyphens in the processing-authorization names (valid in NATS subject
  tokens; DOCUMENTED, NATS docs).
- Not in scope: a tenant/user event stream. auth-service has no outbox; its
  `tenant_admin.*` names are audit records (§1). Adding one is a separate
  change.
- A JetStream consumer belongs to exactly one stream. notification-service
  reads everything today (`docintel.>`), so it gets one declared consumer
  per stream it needs, not one wildcard subscription.
- processing-authorization's core-NATS subscription (cache invalidation,
  with a TTL fallback) is the one allowed non-JetStream subscriber. Its
  user may subscribe only to `veridex.processing_authorization_mode.>`.
- Each consumer uses the narrowest filter that matches its exact subject,
  e.g. `veridex.document.document.quarantined` with **no** trailing `.>`
  (a trailing `.>` needs at least one more token, so it would match nothing).

**Every event must land in a stream.** An aggregate type missing from the
table means the publish finds no stream. The relay (or direct publisher)
treats that as a failure: it keeps the row, retries, and alerts; it never
marks the row sent. A CI check lists every `aggregate_type` written by each
migrated service, and every subject built by a direct publish, and fails if
one is not in exactly one stream's subjects (§8).

**Publish rights are per event type, not per aggregate**, because two or three
services write the same aggregate. With a relay inside each service, each NATS
user may publish only the exact subjects of the event types that service
writes (Example 2). With one generic relay (the reference's
data-consistency), that relay holds publish rights on all of `veridex.>` and
rule 4 then only holds for consumers. That is why §9 recommends per-service
relays. temporal-workers writes outbox rows too, so it needs a relay and a
NATS user as well.

Storage budget: every stream has 3 replicas, so **each server stores a copy
of every stream**. The sum of all `max_bytes` must stay under the 8 GiB
per-server store: 5 × 1 GiB + 512 MiB `NOTIFICATION` + 512 MiB dead-letter
+ 64 MiB `ADVISORIES` = 6.0625 GiB, leaving about 1.94 GiB headroom. Adding a stream later means shrinking another or growing the
store. Event volume per area is UNKNOWN until services run, so the 1 GiB caps
are starting values, checked against the 80% alert.
Alert at 80% of each stream's `max_bytes`, because `discard: old` evicts
unprocessed messages silently.

Consumers: durable, pull, explicit ack, `ack_wait: 30s`, declared in Git
beside their stream. The Gate 1 bridge uses `deliver_policy: all`, so it
does not skip decisions published before it first starts (the reference uses
`DeliverNew`). Other consumers choose `all` or `new` in their declaration; a
new `all` consumer replays up to 7 days, which idempotent handlers absorb.
Two kinds:

| Kind | Retry | On failure |
|---|---|---|
| Normal consumer | `max_deliver: 5`, `backoff: [5s, 30s, 2m, 10m]` | dead-letter mover copies the message to `DEADLETTER` |
| Gate 1 bridge | `max_deliver: -1` (unlimited), `backoff` capped at 5m | a Temporal outage only delays; a malformed message is `Term`-ed and dead-lettered at once |

The bridge is unlimited on purpose: with a limit, a Temporal outage longer
than the backoff total would dead-letter every valid decision.

Dead-lettering is not automatic in JetStream (DOCUMENTED, NATS docs). When a
message hits `max_deliver`, or a handler terminates it, NATS publishes an
advisory (`$JS.EVENT.ADVISORY.CONSUMER.MAX_DELIVERIES.<stream>.<consumer>` or
`…MSG_TERMINATED…`) carrying the stream sequence. NATS sends an advisory
only to subscribers connected at that moment, so the `ADVISORIES` stream
stores them (7 days, 64 MiB); a mover that was down catches up from it. A
small **dead-letter mover** consumes that stream, reads the original message
by sequence and copies it to `DEADLETTER`. It must run before the original ages out or is
evicted, which is why the 80% alert above matters.

### 2.5 Where things run

| Component | Namespace | Reaches (egress) |
|---|---|---|
| Temporal workers, one Deployment per queue group | `veridex-workers` | Temporal 7233; NATS 4222 from T2 (its own outbox relay); and **per phase** only the services its activities call: T1a auth-service internal API; T2 file-manager, MinIO; T3 OCR, NLP, PII, hitl-service, processing-authorization |
| Gate 1 bridge | `veridex-workers` | NATS 4222, Temporal 7233 |
| Dead-letter mover | `veridex-workers` | NATS 4222 |
| Stream/consumer reconciler (CronJob) | `veridex-messaging` | NATS 4222 |
| Services that start workflows (auth-service, ingestion-service, data-consistency, file-manager, governance-service) | each service's own namespace | Temporal 7233 |
| Services with their own worker (preview-service, governance-service) | each service's own namespace | Temporal 7233 |
| Services with an outbox relay, a direct publisher or a consumer (file-manager, ingestion-service, client-sync-service, hitl-service, processing-authorization, notification-service, data-consistency, rag-orchestrator) | each service's own namespace | NATS 4222 |

Each egress rule names the target namespace **and** its pod label; never a
namespace-wide allow. The matching ingress rules on NATS and Temporal are
added in the same change, labelled per client (this also narrows today's
namespace-wide `veridex-workers` rule on Temporal). `veridex-workers` policies
are enforced at promotion (worker plan D3).

---

## 3. Examples

### Example 1 — stream declared in Git

```json
{
  "name": "DOCUMENT",
  "subjects": ["veridex.document.>", "veridex.entity.>", "veridex.embedding.>"],
  "retention": "limits",
  "storage": "file",
  "num_replicas": 3,
  "max_age": 604800000000000,
  "max_bytes": 1073741824,
  "duplicate_window": 120000000000,
  "discard": "old"
}
```

Keep 7 days, cap at 1 GiB, 3 copies, drop re-publishes of the same
`Nats-Msg-Id` within 2 minutes. Durations are nanoseconds (JSON form of the
`nats` CLI and server API; DOCUMENTED). No two streams may share a subject;
the reconciler refuses a config where they overlap.

The reconciler follows the MinIO bucket-policy CronJob pattern: it creates a
missing stream, edits one whose editable fields drift, and **fails loudly
without deleting** when a field that cannot be edited in place (for example
storage type) differs. Which fields are editable is DOCUMENTED, not yet
VERIFIED on NATS 2.14; the reconciler's own test proves it. A NATS operator
(NACK) would do this too, but it is not in the Approved Stack.

### Example 2 — a NATS user limited to its event types

file-manager publishes its own events (per-service relay, §2.4) and reads
`document.quarantined` through its declared consumer:

```
{user: file-manager, password: $NATS_FILE_MANAGER_PASSWORD, permissions: {
  publish: {allow: [
    "veridex.file.>", "veridex.folder.>", "veridex.share.>", "veridex.comment.>",
    "veridex.entity.superseded",
    "$JS.API.INFO",
    "$JS.API.CONSUMER.INFO.DOCUMENT.file-manager-quarantine",
    "$JS.API.CONSUMER.MSG.NEXT.DOCUMENT.file-manager-quarantine",
    "$JS.ACK.DOCUMENT.file-manager-quarantine.>"
  ]},
  subscribe: {allow: ["_INBOX_file-manager.>"]}
}}
```

- file-manager is the only publisher of `file`, `folder`, `share` and
  `comment`, so a whole-aggregate wildcard is safe there. `entity` is shared
  with temporal-workers, so file-manager gets only its one event type.
- The consumer's filter is exactly `veridex.document.document.quarantined`.
- It has no `$JS.API.STREAM.*` or `$JS.API.CONSUMER.CREATE.*`, so it can
  create neither a stream nor a consumer.
- It subscribes only to its **own inbox prefix**, set in the client
  (`nats.CustomInboxPrefix("_INBOX_file-manager")`). A plain `_INBOX.>`
  would let it read the replies of every other user in the account,
  including pull replies that carry other services' messages.

Status: ASSUMED from NATS documentation. Before any service uses it, a test
must show the service works **and** is refused when it publishes another
service's event type, creates a stream or consumer, or subscribes to
another service's inbox.

### Example 3 — an idempotent consumer

```go
func handle(ctx context.Context, msg jetstream.Msg) {
    ev, err := decode(msg.Data())
    if err != nil {
        msg.Term() // malformed: never retry, dead-letter now
        return
    }
    err = db.InTx(ctx, func(tx pgx.Tx) error {
        if seen, err := processedEvents.Insert(ctx, tx, ev.ID); err != nil || seen {
            return err // seen == true: already done, nothing to do
        }
        return applyEffect(ctx, tx, ev) // same transaction as the marker
    })
    if err != nil {
        msg.NakWithDelay(30 * time.Second)
        return
    }
    msg.Ack()
}
```

The marker and the effect commit together, so a crash between them cannot
double-apply. Where the effect is not in the same database (a webhook, a
Temporal signal), the target must dedupe instead.

### Example 4 — starting a workflow from the owning service

```go
// ingestion-service, after the document row and its outbox event commit.
id := workflowid.ProcessDocument(docID) // "docproc-" + UUIDv5(docID), as the reference
_, err := tc.ExecuteWorkflow(ctx, client.StartWorkflowOptions{
    ID:                    id,
    TaskQueue:             "temporal-worker-document",
    WorkflowIDReusePolicy: enumspb.WORKFLOW_ID_REUSE_POLICY_ALLOW_DUPLICATE_FAILED_ONLY,
    TypedSearchAttributes: temporal.NewSearchAttributes(tenantIDKey.ValueSet(tenantID.String())),
}, "ProcessDocumentWorkflow", in)
var started *serviceerror.WorkflowExecutionAlreadyStarted
if err != nil && !errors.As(err, &started) {
    return err // the restart sweep picks the document up later
}
```

Choices, and why:

- The ID function lives in one shared package. The reference copies it into
  ingestion-service and hitl-service (`starter.go:21`,
  `gate_handler.go:25`), each with its own UUID namespace constant; if the
  copies ever differ, signals miss the workflow. A test pins the output for a
  known document ID.
- This is the reference's own pattern (§1), kept: the starting service knows
  the moment its change commits; a NATS hop would add a component without
  adding safety.
- The start happens after the commit, so it can fail. A **restart sweep**
  starts any document still marked "no workflow" (the reference's
  `temporal_workflow_id IS NULL` query). The deterministic ID makes the sweep
  and a late first start harmless together.
- `ALLOW_DUPLICATE_FAILED_ONLY`, not `REJECT_DUPLICATE`: a run that failed can
  be started again for the same document; a completed or running one cannot.
- The `TenantId` search attribute must be registered on the `veridex`
  namespace before the first start, or the start fails.
- The ID blocks repeats only while Temporal still holds the closed run. The
  namespace's retention must be longer than the longest time a sweep can
  retry an old record: **set it to 30 days**.

### Example 5 — human review

ProcessDocument waits for the `gate1-decision` signal. hitl-service writes the
decision and an outbox row in one transaction; the relay publishes it on
`veridex.gate1_review_decision.<event_type>`; the bridge acts only on
`hitl.gate1.approved.v1` / `rejected.v1` and signals the workflow whose ID it
rebuilds from the event (the reference's `gate1signal` package does this).
Signalling a workflow that has already moved on is a no-op to acknowledge,
not an error to retry. The workflow runs Continue-As-New after every third
completed gate, as the reference does, and every step change goes behind
`workflow.GetVersion`. State carried across Continue-As-New includes a
generation counter, so idempotency keys stay unique across runs (the worker
plan's TW-2 rule).

### Example 6 — shutdown

Workers stop polling on SIGTERM and let running activities finish. The pod's
`terminationGracePeriodSeconds` must exceed the longest activity timeout
(5 minutes for OCR and the PII sweep in the reference), or a deploy kills
activities mid-way and they rerun.

---

## 4. Benefits

- Each phase can be delivered and proven on its own, with its prerequisites
  named up front.
- A repeated start or event cannot run a workflow twice or apply an effect
  twice.
- Streams, consumers and permissions are reproducible from Git, fixing the
  reference repo's stream-ownership bug.
- No service can publish another service's events, even where they share an
  aggregate.

## 5. Risks

| Risk | Mitigation in this scope |
|---|---|
| T3 needs six services and two unapproved components (key manager, LLM serving) | Hard prerequisites per phase (§2.3); T1b and T3 cannot start without the decisions |
| One shared Temporal namespace: one tenant's burst delays others | Per-tenant start rate limit in the starting services; priority queue for urgent documents; revisit at Gate 35 |
| 8 GiB JetStream store per server | Budget in §2.4; 80% alert per stream |
| Temporal clients unauthenticated today | mTLS + authorizer is a T1a prerequisite |
| Tenant data in `veridex-messaging` before its policies are enforced | Enforcement is a T1a prerequisite (O19) |
| NATS permission subjects unverified | Example 2's allow-and-refuse test before first use |
| An outbox row whose aggregate has no stream | Relay fails loudly and keeps the row; CI check (§8) |
| Dropping file names and recipients from payloads breaks a consumer that reads them | Payload and consumers change in the same service migration; consumer tests |

## 6. Owning layer (§5)

Git and Argo CD for streams, consumers, NATS users, workers and network
policy; NATS server config for users and permissions; application code for
workflows, activities, relays and consumers.

## 7. Rollback

Each phase reverts in Git. Temporal namespaces and workflow history are never
deleted as part of a rollback. Streams are not deleted by the reconciler;
removing one is a separate, authorized action.

## 8. Validation (per phase, §11 order)

1. **Static:**
   - schema lint of stream, consumer and user config;
   - no two streams share a subject;
   - every `aggregate_type` a migrated service writes, and every direct
     publish subject, is in exactly one stream, and every event type it
     writes is in exactly one NATS user's publish list;
   - no core-NATS `Publish` on a `veridex.` subject;
   - no service calls `AddStream` or holds stream-admin rights;
   - no event payload field named like a file name, e-mail, recipient or
     text body (a starting list, extended per service);
   - no service subscribes with a wildcard spanning more than one stream.
2. **Unit:** workflow replay tests from recorded histories.
3. **Integration:** a repeated start gives one workflow run, and a failed
   start is picked up by the sweep (Example 4); a repeated message gives one
   effect (Example 3).
4. **Adversarial:**
   - a user publishing another service's event type, creating a stream or
     consumer, or reading another inbox is refused;
   - a malformed message lands in `DEADLETTER`, and a Temporal outage does
     not;
   - an outbox row with an unknown aggregate type stays unsent and alerts;
   - killing a worker mid-activity gives exactly one effect;
   - a v1 run survives a v2 deploy (worker plan EG9, EG12);
   - after mTLS, a client without a valid certificate is refused.
5. **Recovery:** restart one NATS server and one Temporal pod under load;
   no message or run is lost.

Metrics and alerts, per phase: consumer lag and redelivery count, dead-letter
depth, stream bytes vs `max_bytes`, unsent outbox rows by age, workflow
failure rate, and Temporal schedule-to-start latency per task queue.

## 9. Residual risks and open decisions

- **Unit 54: who runs the outbox relay.** Recommended: a relay inside each
  publishing service (shared library code), so each service can publish only
  its own event types. The alternative is one generic relay (data-consistency,
  as in the reference), which needs publish rights on all of `veridex.>`.
  Needed before T2.
- Gate 35 (tenant model), the key manager (T1b) and LLM serving (T3).
- Temporal mTLS design, including the authorizer that limits each client to
  its namespace and workflows.
- `CronSchedule` or Temporal Schedules (T2).
- FileIngestion: what should trigger it, if it is kept at all.
- Who publishes `embedding` events, and who consumes `email_provider_event` (both UNKNOWN).
- NATS permission subjects and stream-edit rules: DOCUMENTED, to be VERIFIED
  by the tests in §8.
- Outside this document: the worker plan's §0 (Temporal "plaintext", O10 as
  active, the closed-gate list) and the comment at
  `gitops/platform/temporal/application.yaml:19` are out of date and should
  be corrected in their own change.

---

## Appendix — adversarial review log

The first draft was the scope given in chat on 2026-09-28. It was reviewed in
five passes, each a fresh adversarial read of the previous revision, with
claims checked against this repo and the reference repo's code. Revision 2
(Pass 6 onward) re-checked the Pass 5 fixes against code.

### Pass 1 — against the chat draft (checked against code)

| # | Finding | Fix |
|---|---|---|
| 1 | Subjects were invented (`veridex.file.uploaded`). The reference relay publishes `docintel.<aggregate_type>.<event_type>`. | §2.2 keeps the relay rule with a new prefix; §2.4 streams follow real aggregate types |
| 2 | Misstated the reference relay as a Temporal activity. It is data-consistency; `WriteOutboxEvent` only writes the row. | §1, §9 |
| 3 | Continue-As-New was described as "if the wait runs long". The reference does it after every third gate. | §1, Example 5 |
| 4 | `REJECT_DUPLICATE` would block restarting a failed run. | Example 4 uses `ALLOW_DUPLICATE_FAILED_ONLY` |
| 5 | Dedupe by workflow ID fails once Temporal's retention drops the closed run. | 30-day retention (Example 4) |
| 6 | `Nak()` with no delay makes a hot redelivery loop. | `NakWithDelay` plus consumer `backoff` |
| 7 | Claimed dead-lettering was automatic. It is not. | Dead-letter mover on advisories (§2.4) |
| 8 | Duplicate window needs `Nats-Msg-Id`; not stated. | Rule 5 |
| 9 | Apps could not create consumers under Example 2, yet consumers were not declared anywhere. Permission list incomplete. | Consumers declared in Git; `INFO` subjects added; marked ASSUMED with a test |
| 10 | Worker egress "Temporal, NATS, DNS only" is wrong from T1 on: activities call other services. | Per-phase egress (§2.5) |
| 11 | auth-service already calls Temporal directly, but the declared Temporal policy does not admit `veridex-auth`; the NATS policy admits same-namespace clients only. | §1 facts; ingress added with each client (§2.5) |
| 12 | Names clashed with auth-service's `dip` / `standard_default` and the T0 plan's convention. | §2.2 |
| 13 | Vault and Ollama dependencies were not mentioned; neither is approved. | §1; T1b and T3 prerequisites |
| 14 | Temporal client auth was a residual risk although 7233 admits `world`. | Made a T1a prerequisite (§2.3) |
| 15 | `TenantId` search attribute must be registered; field name was outdated. | Example 4 |
| 16 | Nothing kept personal data out of an unencrypted event store. | Rule 2 |
| 17 | No observability. | Metrics list in §8 |
| 18 | `TENANT` stream had no publisher: auth-service has no outbox. | Removed; recorded as out of scope |
| 19 | Stream reconcile could not handle fields that cannot be edited. | Reconciler fails loudly, never deletes (Example 1) |

### Pass 2 — against the Pass 1 revision

| # | Finding | Fix |
|---|---|---|
| 20 | With `max_deliver: 5`, a Temporal outage longer than the backoff total dead-letters every valid event. | Bridge consumer is unlimited; only malformed input is dead-lettered (§2.4) |
| 21 | R3 storage math was missing: every server stores every stream. | Budget in §2.4 |
| 22 | One shared Temporal namespace lets one tenant starve others. | Per-tenant start rate limit; Risks table |
| 23 | Consumers could assume ordering, which redelivery breaks. | Rule 6 |
| 24 | Graceful shutdown was unspecified; deploys would kill long activities. | Example 6 |

### Pass 3 — against the Pass 2 revision

| # | Finding | Fix |
|---|---|---|
| 25 | `discard: old` can evict a message before the dead-letter mover copies it. | 80% alert per stream; stated in §2.4 |
| 26 | Declared Temporal ingress admits all of `veridex-workers`, not labelled clients. | Labelled ingress added with each client (§2.5) |
| 27 | mTLS alone does not stop one client acting on another's workflows. | Authorizer named in §2.3 and §9 |
| 28 | CryptoErase was bundled into T1 although it needs an unapproved key manager. | Split into T1a / T1b |

### Pass 4 — against the Pass 3 revision

| # | Finding | Fix |
|---|---|---|
| 29 | Signalling a finished workflow was not handled; the bridge could retry forever. | Example 5: acknowledge, not retry |
| 30 | Validation lacked a check that no service keeps stream-admin rights. | §8 static check |

### Pass 5 — against the Pass 4 revision (checked against the reference's outbox writes)

| # | Finding | Fix |
|---|---|---|
| 31 | `DOCUMENT` publisher was wrong: `document.uploaded` and `document.quarantined` come from ingestion-service, not file-manager. | Stream table corrected (§2.4) |
| 32 | Two event areas were missing: `file.*` (file-manager) and `upload_batch.*` (client-sync-service). | `FILE` and `UPLOAD_BATCH` streams added |
| 33 | `AUTHZ` subject used an invented aggregate name. The reference uses `processing_authorization_mode`. | Subject corrected |
| 34 | Example 2 pointed file-manager's quarantine consumer at `HITL`; it reads `DOCUMENT`. | Example 2 corrected, with a subject filter |
| 35 | A generic relay needs publish rights on every subject, which quietly breaks rule 4. | Stated in §2.4; per-service relay recommended in §9 |
| 36 | T2 did not list the services that publish the events it reacts to. | ingestion-service and client-sync-service added to T2 prerequisites |

Pass 5 stopped at the agreed limit with its own fixes unreviewed.

### Pass 6 — re-check of the Pass 5 fixes against code

| # | Finding | Fix |
|---|---|---|
| 37 | Example 2's filter `veridex.document.document.quarantined.>` matched nothing: the real subject has no further token (`quarantine_projection.go:44`). | Exact filter, no `.>` (§2.4, Example 2) |
| 38 | Shared aggregates: `document` also from temporal-workers; `upload_batch` also from ingestion-service and temporal-workers; `entity` from file-manager and temporal-workers. | All publishers listed (§2.4) |
| 39 | Aggregates with no stream: `folder`, `share`, `comment`, `entity`, `processing-authorization-policy`, `processing-authorization-decision`, and four `gate1_*` aggregates besides `gate1_review_decision`. | Added to the six streams by area (§2.4) |
| 40 | Per-aggregate publish rights cannot separate services that share an aggregate. | Rights per event type (rule 4, §2.4, Example 2) |
| 41 | `subscribe: _INBOX.>` let a service read other users' replies. | Per-service inbox prefix (Example 2) |
| 42 | Example 4 bridged `document.uploaded` to FileIngestion. In the reference, FileIngestion is a stub nothing starts, and every workflow is started directly by its owning service. | Rule 7; Example 4 shows the direct start with restart sweep; FileIngestion excluded (§2.3) |
| 43 | Missing Temporal clients and workers: ingestion-service, data-consistency, file-manager, governance-service start workflows; preview-service and governance-service run workers. | §1, §2.3, §2.5 |
| 44 | Event payloads carry file names, breaking rule 2. | Rule 2 names the migration change; §8 static check; Risks |
| 45 | `veridex-messaging` may hold test data only until enforced (O19). | T1a prerequisite; §1; Risks |
| 46 | §2.2 required `.v1` on every event type, which would rename all migrated events and break consumers that compare them exactly. | Migrated unchanged; `.v1` only for new types (§2.2) |
| 47 | The reference bridge uses `DeliverNew`, so decisions sent before its first start are lost. | `deliver_policy: all` on declared consumers (§2.4) |
| 48 | temporal-workers writes outbox rows, so it needs a relay, a NATS user and NATS egress. | §2.4, §2.5, T2 prerequisites |

### Pass 7 — hardening read of revision 2 (checked against the reference's subscriptions)

| # | Finding | Fix |
|---|---|---|
| 49 | notification-service publishes `email_provider_event` directly, outside the outbox; no stream held it. | `NOTIFICATION` stream; storage budget 6 GiB of 8 (§2.4) |
| 50 | That payload carries the recipient's e-mail, breaking rule 2. | Rule 2 and §8 static check name it |
| 51 | Consumer columns were incomplete or wrong: rag-orchestrator, processing-authorization and hitl-service were missing; data-consistency does not read `FILE`. | Consumer columns rebuilt from every subscription (§1, §2.4) |
| 52 | notification-service subscribes to everything, but a JetStream consumer binds to one stream. | One declared consumer per stream; §8 check against cross-stream wildcards |
| 53 | processing-authorization uses a plain core-NATS subscription, which "consumers declared in Git" did not cover. | Named as the one allowed exception, with a scoped subscribe permission (§2.4) |
| 54 | Example 4 invented the workflow ID format. The reference uses `docproc-<UUIDv5>`, copied in two services that must agree for signals to arrive. | One shared ID function with a pinned test (Example 4) |
| 55 | `deliver_policy: all` on every consumer would replay 7 days whenever a consumer is added. | `all` required for the bridge only; others choose (§2.4) |
| 56 | Governance queue named `-audit` although it also runs lifecycle transitions. | `governance-service-workflows` (§2.2) |

### Owner decision — 2026-10-01

| # | Finding | Fix |
|---|---|---|
| 59 | Advisories are not stored by NATS: a dead-letter mover that is down misses them, and those messages are never dead-lettered. Raised while building the declarations (`services/nats-jetstream/declarations`). | `ADVISORIES` stream added (§2.4 table and budget); kept by owner decision 2026-10-01 |

### Pass 8 — adversarial read of the Pass 7 revision

| # | Finding | Fix |
|---|---|---|
| 57 | The "no stream is an error" guarantee holds only for JetStream publishes; a core-NATS publish to a subject with no stream is dropped silently. (The reference email relay does use JetStream: `notification-service/internal/consumer/consumer.go:75`.) | Rule 5: JetStream publish with ack only; §8 check against core `Publish` |
| 58 | The email relay sets no `Nats-Msg-Id`, and the CI check covered outbox writes only, not direct publish subjects. | Rule 5 covers every source row; CI check covers direct publish subjects (§2.4, §8) |

Attacks that did not find a fault in Pass 8: stream count against the
storage budget (5 × 1 GiB + 2 × 512 MiB = 6 GiB); the Gate 1 bridge filter
against the hitl-service outbox writes; `processing-authorization-decision`
publisher (processing-authorization, `store/outbox.go:38`) against its
consumer (hitl-service, `gate1/handoff/contract.go:64`).

### Status after Pass 8

Pass 8 found two minor faults and no structural ones; both are fixed above.
Three reviews of revision 2 ran (Passes 6–8) inside the five-pass limit.
Still open, and not closable by reading code: the NATS permission subjects,
the per-user inbox prefix and the stream-edit rules are DOCUMENTED or
ASSUMED until the §8 tests run on the real NATS 2.14 servers; who publishes
`embedding` and who consumes `email_provider_event` is UNKNOWN.
