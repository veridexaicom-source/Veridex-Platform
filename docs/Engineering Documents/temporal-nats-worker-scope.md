# Temporal and NATS workers — scope

Status: PROPOSED. Plan only; nothing is built, deployed or authorized by this
document. Each phase needs its own authorization under `.claude/CLAUDE.md`
§12 and an ordering decision like O15.
Date: 2026-09-28.
Relates to: sequential-service-build-plan.md units 43, 44, 54, 66, 91, 93;
the Temporal worker plan (`temporal-worker-service-plan.md`, unmerged branch
`claude/focused-mccarthy-wfijzm`, commit `47662bd`), whose Phase TW-1/TW-2
this document keeps as phase T0.

Evidence labels follow CLAUDE.md §1. "Reference repo" means
`caribrefresh-source/k3s-ha` at `2f269e8` (read-only source of the code <!-- provider-drift-ok: cites the read-only reference repository as migration source, deploys nothing there -->
being migrated).

---

## 1. Current state

| Fact | Label | Where |
|---|---|---|
| Temporal Server runs in `veridex-messaging`. Frontend serves TLS; client certificates are not required (`requireClientAuth: false`). | VERIFIED | `kubernetes/platform/workflow/temporal/temporal.yaml` |
| The only Temporal namespace is `gate14` (test, 3-day retention). No worker exists. | VERIFIED (repo) | same; `tools/gate14-temporal-worker/` |
| NATS: 3 servers, JetStream file store `max_file_store: 8Gi` on a 10Gi `longhorn-strict-local` PVC per server. Client port 4222 is TLS, password auth, no client certificates. No encryption at rest configured. | VERIFIED | `kubernetes/platform/messaging/nats/nats.yaml` |
| NATS account `APP` has one user, `gate14`. No streams or consumers are declared. | VERIFIED | same |
| `veridex-workers` is still a planned namespace. | VERIFIED | `kubernetes/cluster/namespaces/planned/veridex-workers.yaml` |
| Declared Temporal policy admits every pod in `veridex-workers` on 7233, and `world` on 7233 (kubelet-probe workaround). It does not admit `veridex-auth`. | VERIFIED | `kubernetes/cluster/network-policy/declared/veridex-messaging/20-temporal.yaml` |
| Declared NATS policy admits 4222 only from `veridex.io/nats-client=true` pods **in `veridex-messaging`** (a label-only selector in a namespaced policy matches that namespace only). | VERIFIED (label semantics DOCUMENTED, Cilium docs) | `.../veridex-messaging/10-nats.yaml` |
| auth-service here already starts `TenantOffboardingWorkflow` directly through a Temporal client. Defaults: namespace `dip`, task queue `standard_default`; disabled when `TEMPORAL_HOST` is empty. | VERIFIED | `services/auth-service/internal/config/config.go` |
| auth-service has no outbox. Its `tenant_admin.*` names are audit-log actions, not published events. | VERIFIED | `services/auth-service/internal/handler/tenant_admin.go` |

What the reference repo does (VERIFIED by reading its code):

- `temporal-workers` registers 10 workflows on 5 workers (`internal/workers/`):
  ProcessDocument, FileIngestion, TrashSweep, CryptoErase, TenantOffboarding,
  TenantProvisioning, TenantProvisioningReconcile, UploadSessionExpiry,
  UploadBatchExpiry, plus the HITL gates inside ProcessDocument. The only task
  queue name in code is `hitl_waiting`; the rest come from configuration.
- Services write events to an **outbox table** in the same transaction as the
  change. **data-consistency** is the generic relay: it republishes every
  outbox row to JetStream at `docintel.<aggregate_type>.<event_type>`, e.g.
  `docintel.document.document.quarantined`
  (`file-manager/internal/consumer/quarantine_projection.go`).
  The `WriteOutboxEvent` Temporal activity only writes an outbox row; it is not
  the relay.
- `temporal-workers/internal/gate1signal` is a NATS→Temporal bridge: it
  consumes hitl-service's `hitl.gate1.approved.v1` / `rejected.v1` events and
  signals the waiting ProcessDocument workflow (`gate1-decision`).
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

### 2.1 Rules

1. **Temporal** runs work with several steps, waits (timers, human approval)
   or retries. **NATS** announces that something happened. NATS never holds
   workflow state; Temporal is never the event bus.
2. **Events carry IDs, not content.** No document text, file names, e-mail
   addresses or other personal data in an event body: JetStream here is not
   encrypted at rest. Consumers fetch details from the owning service.
3. **Streams and consumers are declared in Git.** Applications get no
   permission to create, change or delete either.
4. **One NATS user per service**, allowed only its own subjects.
5. **Every event is published once per outbox row, with `Nats-Msg-Id` set to
   the outbox event ID**, so the stream's duplicate window drops a
   re-publish. Consumers are still idempotent (CLAUDE.md §7) because the
   duplicate window is short.
6. **Consumers never assume order.** JetStream redelivery can reorder
   messages; a handler must cope with, say, a delete arriving before an
   update.
7. **A workflow started by an event has an ID built from the event**, so a
   repeated event cannot start a second run (§3, example 4).
8. **Every workflow and every event carries the tenant ID.** One Temporal
   namespace for all tenants is recommended; Gate 35 must confirm it before
   any phase that handles tenant data.

### 2.2 Names

Existing names disagree (auth-service: `dip` / `standard_default`; T0 plan:
`<owning-service>-<purpose>`). This scope fixes them, and auth-service's
defaults are changed in the same change that enables its Temporal client:

| Thing | Name |
|---|---|
| Temporal namespace (production) | `veridex` |
| Task queues | `temporal-worker-<purpose>`: `-liveness`, `-lifecycle`, `-intake`, `-document`, `-document-priority`, `-hitl` |
| Subjects | `veridex.<aggregate_type>.<event_type>` — the reference relay rule with a new prefix. Event types end in a version: `.v1`. |
| Streams | one per aggregate type (§2.4) |

### 2.3 Temporal scope, in build order

| Phase | Workflows | Queue | Hard prerequisites |
|---|---|---|---|
| T0 Foundation | `HeartbeatWorkflow` (T0 = TW-1/TW-2 of the existing plan) | `-liveness` | `veridex-workers` promoted; ordering decision |
| T1a Tenant lifecycle | TenantProvisioning, ProvisioningReconcile, TenantOffboarding | `-lifecycle` | T0 closed; **Temporal client mTLS + authorizer**; Gate 35; Temporal ingress from `veridex-auth` |
| T1b Crypto-erase | CryptoErase | `-lifecycle` | T1a; a recorded decision on the key manager (Vault is not approved) |
| T2 File intake | FileIngestion, UploadSessionExpiry, UploadBatchExpiry, TrashSweep | `-intake` | file-manager, ingestion-service and client-sync-service migrated (they publish the events T2 reacts to); MinIO documents bucket and scoped keys (Gate 18); outbox relay (unit 54) |
| T3 Document pipeline | ProcessDocument with HITL gates (classify, OCR, NLP, PII sweep, quality) | `-document`, `-document-priority`, `-hitl` | OCR, NLP, PII, hitl-service, processing-authorization migrated; a recorded decision on LLM serving (Ollama is not approved) |
| Later | GDPR deletion (unit 93), backup orchestrator (unit 91) | own queues | their own decisions |

Excluded: the reference `gpu_tasks` stub queue (no GPU exists).

Why mTLS moves from "residual risk" to a T1a prerequisite: the frontend
admits `world` on 7233 and checks no client identity, so any reachable client
can start, signal or terminate any workflow. That is tolerable for a
heartbeat (T0); it is not tolerable once workflows act on tenants.

### 2.4 NATS scope

Streams (subjects follow the reference relay's aggregate types):

The reference publishes everything into one stream, `docintel-events`
(`file-manager/internal/config/config.go`). This scope splits it by aggregate
type so each area gets its own retention, size cap and permissions.
Publishers and aggregate types below are VERIFIED from the reference's outbox
writes:

| Stream | Subjects | Publisher (outbox) | Example events | Consumers | Needed from |
|---|---|---|---|---|---|
| `DOCUMENT` | `veridex.document.>` | ingestion-service | `document.uploaded`, `document.quarantined` | temporal bridge (start FileIngestion), file-manager (quarantine projection), data-consistency, notification | T2 |
| `FILE` | `veridex.file.>` | file-manager | `file.renamed`, `file.moved`, `file.deleted`, `file.restored`, `file.purge_requested` | data-consistency, notification | T2 |
| `UPLOAD_BATCH` | `veridex.upload_batch.>` | client-sync-service | `upload_batch.created`, `.admitted`, `.released`, `.rejected` | temporal bridge (batch expiry), notification | T2 |
| `HITL` | `veridex.gate1_review.>`, `veridex.gate1_review_decision.>` and hitl-service's other `gate1_*` aggregates | hitl-service | `hitl.gate1.approved.v1`, `hitl.gate1.rejected.v1` | temporal bridge (signal `gate1-decision`), notification | T3 |
| `AUTHZ` | `veridex.processing_authorization_mode.>` | processing-authorization | mode changes | processing-authorization's own consumers | T3 |
| `DEADLETTER` | `veridex.deadletter.>` | the dead-letter mover only | copies of failed messages | operators | T2 |

Not in scope: a tenant/user event stream. auth-service has no outbox; its
`tenant_admin.*` names are audit records (§1). Adding one is a separate change.
The full event list per stream is re-read from each service's outbox writes
when that service is migrated.

Publish rights depend on unit 54. With **one generic relay** (the reference's
data-consistency), that relay must hold publish rights on every `veridex.>`
subject, so rule 4 only holds for consumers. With **a relay inside each
service**, each service publishes only its own aggregate. That is why §9
recommends per-service relays.

Storage budget: every stream has 3 replicas, so **each server stores a copy
of every stream**. The sum of all `max_bytes` must stay under the 8 GiB
per-server store: 5 × 1 GiB + 512 MiB dead-letter = 5.5 GiB, leaving 2.5 GiB
headroom.
Alert at 80% of each stream's `max_bytes`, because `discard: old` evicts
unprocessed messages silently.

Consumers: durable, pull, explicit ack, `ack_wait: 30s`, declared in Git
beside their stream. Two kinds:

| Kind | Retry | On failure |
|---|---|---|
| Normal consumer | `max_deliver: 5`, `backoff: [5s, 30s, 2m, 10m]` | dead-letter mover copies the message to `DEADLETTER` |
| Temporal bridge | `max_deliver: -1` (unlimited), `backoff` capped at 5m | a Temporal outage only delays; a malformed message is `Term`-ed and dead-lettered at once |

The bridge is unlimited on purpose: with a limit, a Temporal outage longer
than the backoff total would dead-letter every valid event.

Dead-lettering is not automatic in JetStream (DOCUMENTED, NATS docs). When a
message hits `max_deliver`, or a handler terminates it, NATS publishes an
advisory (`$JS.EVENT.ADVISORY.CONSUMER.MAX_DELIVERIES.<stream>.<consumer>` or
`…MSG_TERMINATED…`) carrying the stream sequence. A small **dead-letter
mover** consumes those advisories, reads the original message by sequence and
copies it to `DEADLETTER`. It must run before the original ages out or is
evicted, which is why the 80% alert above matters.

### 2.5 Where things run

| Component | Namespace | Reaches (egress) |
|---|---|---|
| Temporal workers, one Deployment per queue group | `veridex-workers` | Temporal 7233; and **per phase** only the services its activities call: T1a auth-service internal API; T2 file-manager, MinIO; T3 OCR, NLP, PII, hitl-service, processing-authorization |
| NATS→Temporal bridge | `veridex-workers` | NATS 4222, Temporal 7233 |
| Dead-letter mover | `veridex-workers` | NATS 4222 |
| Stream/consumer reconciler (CronJob) | `veridex-messaging` | NATS 4222 |
| Service-owned consumers (e.g. file-manager's quarantine projection) | the owning service's namespace | NATS 4222 |

Each egress rule names the target namespace **and** its pod label; never a
namespace-wide allow. The matching ingress rules on NATS and Temporal are
added in the same change, labelled per client (this also narrows today's
namespace-wide `veridex-workers` rule on Temporal).

---

## 3. Examples

### Example 1 — stream declared in Git

```json
{
  "name": "DOCUMENT",
  "subjects": ["veridex.document.>"],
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
`nats` CLI and server API; DOCUMENTED).

The reconciler follows the MinIO bucket-policy CronJob pattern: it creates a
missing stream, edits one whose editable fields drift, and **fails loudly
without deleting** when a field that cannot be edited in place (for example
storage type) differs. Which fields are editable is DOCUMENTED, not yet
VERIFIED on NATS 2.14; the reconciler's own test proves it. A NATS operator
(NACK) would do this too, but it is not in the Approved Stack.

### Example 2 — a NATS user limited to its subjects

file-manager publishes its own `file` events (per-service relay, §2.4) and
reads `document.quarantined` through its declared consumer:

```
{user: file-manager, password: $NATS_FILE_MANAGER_PASSWORD, permissions: {
  publish: {allow: [
    "veridex.file.>",
    "$JS.API.INFO",
    "$JS.API.CONSUMER.INFO.DOCUMENT.file-manager-quarantine",
    "$JS.API.CONSUMER.MSG.NEXT.DOCUMENT.file-manager-quarantine",
    "$JS.ACK.DOCUMENT.file-manager-quarantine.>"
  ]},
  subscribe: {allow: ["_INBOX.>"]}
}}
```

It cannot publish another service's events, and has no `$JS.API.STREAM.*` or
`$JS.API.CONSUMER.CREATE.*`, so it can create neither a stream nor a
consumer. The consumer uses `filter_subject:
veridex.document.document.quarantined.>` so it receives only what it needs. Status: ASSUMED from NATS documentation. Before any
service uses it, a test must show the service works **and** is refused when
it tries to publish another subject or create a stream.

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
Temporal start), the target must dedupe instead — for Temporal, by workflow ID.

### Example 4 — NATS→Temporal bridge

```go
// veridex.document.document.uploaded.v1 -> FileIngestionWorkflow,
// once per file version.
id := fmt.Sprintf("file-ingest/%s/%s/%s", ev.TenantID, ev.FileID, ev.VersionID)
_, err := tc.ExecuteWorkflow(ctx, client.StartWorkflowOptions{
    ID:                    id,
    TaskQueue:             "temporal-worker-intake",
    WorkflowIDReusePolicy: enumspb.WORKFLOW_ID_REUSE_POLICY_ALLOW_DUPLICATE_FAILED_ONLY,
    TypedSearchAttributes: temporal.NewSearchAttributes(tenantIDKey.ValueSet(ev.TenantID)),
}, "FileIngestionWorkflow", in)
switch {
case err == nil, temporal.IsWorkflowExecutionAlreadyStartedError(err):
    msg.Ack() // repeat event: no second run
case isTransient(err):
    msg.NakWithDelay(backoff(msg)) // Temporal unavailable: wait, do not dead-letter
default:
    msg.Term() // bad input: dead-letter
}
```

Choices, and why:

- `ALLOW_DUPLICATE_FAILED_ONLY`, not `REJECT_DUPLICATE`: a run that failed can
  be started again for the same file version; a completed or running one
  cannot.
- The `TenantId` search attribute must be registered on the `veridex`
  namespace before the first start, or the start fails.
- The ID blocks repeats only while Temporal still holds the closed run. The
  namespace's retention must be longer than the stream's `max_age`
  (7 days): **set it to 30 days**, so an event can never outlive the record
  that dedupes it.

### Example 5 — human review

ProcessDocument waits for the `gate1-decision` signal. hitl-service writes the
decision and an outbox row in one transaction; the relay publishes it; the
bridge signals the workflow whose ID it rebuilds from the event (the
reference's `gate1signal` package does exactly this). Signalling a workflow
that has already moved on is a no-op to acknowledge, not an error to retry.
The workflow runs Continue-As-New after every third completed gate, as the
reference does, and every step change goes behind `workflow.GetVersion`.

### Example 6 — shutdown

Workers stop polling on SIGTERM and let running activities finish. The pod's
`terminationGracePeriodSeconds` must exceed the longest activity timeout
(5 minutes for OCR and the PII sweep in the reference), or a deploy kills
activities mid-way and they rerun.

---

## 4. Benefits

- Each phase can be delivered and proven on its own, with its prerequisites
  named up front.
- A repeated event cannot run a workflow twice or apply an effect twice.
- Streams, consumers and permissions are reproducible from Git, fixing the
  reference repo's stream-ownership bug.

## 5. Risks

| Risk | Mitigation in this scope |
|---|---|
| T3 needs six services and two unapproved components (key manager, LLM serving) | Hard prerequisites per phase (§2.3); T1b and T3 cannot start without the decisions |
| One shared Temporal namespace: one tenant's burst delays others | Bridge rate-limits starts per tenant; priority queue for urgent documents; revisit at Gate 35 |
| 8 GiB JetStream store per server | Budget in §2.4; 80% alert per stream |
| Temporal clients unauthenticated today | mTLS + authorizer is a T1a prerequisite |
| NATS permission subjects unverified | Example 2's allow-and-refuse test before first use |

## 6. Owning layer (§5)

Git and Argo CD for streams, consumers, NATS users, workers and network
policy; NATS server config for users and permissions; application code for
workflows, activities and consumers.

## 7. Rollback

Each phase reverts in Git. Temporal namespaces and workflow history are never
deleted as part of a rollback. Streams are not deleted by the reconciler;
removing one is a separate, authorized action.

## 8. Validation (per phase, §11 order)

1. **Static:** schema lint of stream, consumer and user config; a CI check
   that no service calls `AddStream` or holds stream-admin rights.
2. **Unit:** workflow replay tests from recorded histories.
3. **Integration:** a repeated event gives one workflow run (Example 4); a
   repeated message gives one effect (Example 3).
4. **Adversarial:**
   - a user publishing outside its subjects, or creating a stream, is refused;
   - a malformed message lands in `DEADLETTER`, and a Temporal outage does
     not;
   - killing a worker mid-activity gives exactly one effect;
   - a v1 run survives a v2 deploy;
   - after mTLS, a client without a valid certificate is refused.
5. **Recovery:** restart one NATS server and one Temporal pod under load;
   no message or run is lost.

Metrics and alerts, per phase: consumer lag and redelivery count, dead-letter
depth, stream bytes vs `max_bytes`, workflow failure rate, and Temporal
schedule-to-start latency per task queue.

## 9. Residual risks and open decisions

- Unit 54: who runs the outbox relay. Recommended: a relay inside each
  publishing service (shared library code), so each service can publish only
  its own aggregate. The alternative is one generic relay (data-consistency,
  as in the reference), which needs publish rights on all of `veridex.>`.
  Needed before T2.
- Gate 35 (tenant model), the key manager (T1b) and LLM serving (T3).
- Temporal mTLS design, including the authorizer that limits each client to
  its namespace and workflows.
- NATS permission subjects and stream-edit rules: DOCUMENTED, to be VERIFIED
  by the tests in §8.

---

## Appendix — adversarial review log

The first draft was the scope given in chat on 2026-09-28. It was reviewed in
five passes, each a fresh adversarial read of the previous revision, with
claims checked against this repo and the reference repo's code.

### Pass 1 — against the chat draft (checked against code)

| # | Finding | Fix |
|---|---|---|
| 1 | Subjects were invented (`veridex.file.uploaded`). The reference relay publishes `docintel.<aggregate_type>.<event_type>`. | §2.2 keeps the relay rule with a new prefix; §2.4 streams follow real aggregate types |
| 2 | Misstated the reference relay as a Temporal activity. It is data-consistency; `WriteOutboxEvent` only writes the row. | §1, §9 |
| 3 | Continue-As-New was described as "if the wait runs long". The reference does it after every third gate. | §1, Example 5 |
| 4 | `REJECT_DUPLICATE` would block restarting a failed run. | Example 4 uses `ALLOW_DUPLICATE_FAILED_ONLY` |
| 5 | Dedupe by workflow ID fails once Temporal's retention drops the closed run. | 30-day retention > 7-day stream age (Example 4) |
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
| 20 | With `max_deliver: 5`, a Temporal outage longer than the backoff total dead-letters every valid event. | Bridge consumer is unlimited; only malformed input is dead-lettered (§2.4, Example 4) |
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
| 32 | Two event areas were missing: `file.*` (file-manager) and `upload_batch.*` (client-sync-service). | `FILE` and `UPLOAD_BATCH` streams added; storage budget recomputed (5.5 GiB of 8 GiB) |
| 33 | `AUTHZ` subject used an invented aggregate name. The reference uses `processing_authorization_mode`. | Subject corrected |
| 34 | Example 2 pointed file-manager's quarantine consumer at `HITL`; it reads `DOCUMENT`. | Example 2 corrected, with a subject filter |
| 35 | A generic relay needs publish rights on every subject, which quietly breaks rule 4. | Stated in §2.4; per-service relay recommended in §9 |
| 36 | T2 did not list the services that publish the events it reacts to. | ingestion-service and client-sync-service added to T2 prerequisites |

Stopped after five passes, the agreed limit. Pass 5 still found material
errors, so the Pass 5 fixes have not had their own adversarial read. The
next reviewer should start there: the stream table in §2.4 and Example 2.
