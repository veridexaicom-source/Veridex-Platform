# Ingestion Service v2 — Consolidated Capability Plan

## Document Control

| Field | Value |
| --- | --- |
| Status | `DRAFT` — no review pass has run; the plan binds nothing until the owner approves a reviewed revision |
| Plan ID and revision | `ISV2` revision 1 |
| Standard version | `VERIDEX-PLAN-STANDARD` 6.0.0 |
| Owner / approver | Platform Engineering (owner) / Daniel Gessel (`gesseld`) |
| Planner / model | DSH agent session / `deepseek-v4-flash` |
| Created / revised | 2026-10-31 12:00 UTC / 2026-10-31 12:00 UTC |
| Target | Repository only. No cluster, namespace or data-set change; Section 12 not triggered |
| Ledger rows / parent / ID registry | None new. Parent: [build plan v2](`../Engineering Documents/sequential-service-build-plan-v2.md`) unit 55, D7/EG7. [ID registry](ingestion-service-v2-id-registry.yaml) |
| Supersedes | Nothing. It amends, and does not replace, the `PROPOSED` [Enterprise Ingestion Service plan](`../Engineering Documents/enterprise-ingestion-service-plan.md`) v0.15, whose D1-D114 and EG1-EG78 keep their identifiers, meanings and approvals |

The Planner / model row states the model that wrote this revision. The
validator at `0fe521c7` accepts only `claude-opus-5-5` there, so that one check
fails until the recorded validator change (deliverable D.PS8.4, "Plan template
lint accepts any declared planner model") merges. Recording another model's name
would be a false record, so this packet states the truth and accepts the failure.

This packet consolidates the 24 reviewed ingestion records into one working
plan for **unit 55 and after**, and adds fifteen capabilities that close gaps
the reviewed set already names. It renumbers nothing: the baseline deliverables
D1-D114, exit gates EG1-EG78 and invariants 1-22 are inherited by reference and
stay in force exactly as written. New work uses the `D.ISV2.n` and `EG.ISV2.n`
scope, which is unique to this packet.

## Decisions

### Open Decisions

#### PD-1: Should admission accept presigned direct-to-store uploads, keeping the API out of the byte path?
- Decider: repository owner. This changes approved architecture D1, so only an owner decision binds it.
- Needed by: D.ISV2.1, before Phase IS-2 opens.

| Option | What it means | Ramifications (benefits, costs, risks, reversibility) |
| --- | --- | --- |
| A | Presigned upload for files above a size floor, streaming API retained below it | Removes the API from 100 MiB paths, so admission memory stops bounding throughput; needs finalize-record discipline and a new failure class (content stored, finalize lost); reversible per route |
| B | Keep the streaming API as the only path | No architectural change and no new approval; every upload still passes through the API's memory budget, so capacity scales with replicas rather than storage |

- Recommended: Option A — the reviewed failure model already reconciles orphan raw objects (D25, invariant 2), so the new failure class has an owner, and it removes the plan's tightest capacity constraint.

#### PD-2: Should admission deduplicate identical bytes within a tenant and level?
- Decider: repository owner (touches D5 contracts and invariant 3).
- Needed by: D.ISV2.2, before Phase IS-2.

| Option | What it means | Ramifications (benefits, costs, risks, reversibility) |
| --- | --- | --- |
| A | One stored object per (`tenant`, `level`, `sha256`), reference counted, new document identity per upload | Large storage saving and faster repeats; a shared object means an erasure request must not break another document, so deletion becomes reference-aware; the deleted-resurrection rule needs explicit tests |
| B | Every upload stores its own bytes | Simplest invariant story; storage grows linearly and the same contract may be uploaded many times |

- Recommended: Option A — with reference counting, the cheapest capacity win available, and the risk lands in D26/D124, which already own deletion.

#### PD-3: Who executes verdict revalidation when an engine or ruleset changes?
- Decider: repository owner, with the retro-rescan plan owner.
- Needed by: D.ISV2.3, before Phase IS-4.

| Option | What it means | Ramifications (benefits, costs, risks, reversibility) |
| --- | --- | --- |
| A | This plan ships the query interface only; the retro-rescan plan (`plan-v0.16-retro-rescan.md`, PR 753, parked) executes campaigns | Keeps D106 and EG73 reserved and honest; leaves RA-1 open until that plan lands |
| B | This plan executes campaigns itself | Closes RA-1 sooner; takes ownership of D106/EG73 from a parked plan and needs that plan withdrawn first |

- Recommended: Option A — building an interface is reversible; seizing another plan's reserved IDs is not.

#### PD-4: Which workload identity mechanism authenticates in-cluster callers?
- Decider: repository owner. Security-controlling; wait for the EG.ISV2.4 probe results.
- Needed by: D.ISV2.4, before Phase IS-1 closes, so threat S4 stops being an accepted risk before IS-7.

| Option | What it means | Ramifications (benefits, costs, risks, reversibility) |
| --- | --- | --- |
| A | Cilium mutual authentication for the ingestion namespaces | Platform-native and no new component; capability in this cluster is `UNKNOWN` until probed |
| B | Per-service tokens plus deny-first policy | Provable today; tokens are a shared secret with rotation cost, and S4 stays partially open |
| C | SPIFFE/SPIRE | Strong identity; a new component outside the approved stack, so it needs its own decision first |

- Recommended: Option A — probe it first and fall back to B; A is the only option that closes S4 without adding a component.

#### PD-5: How are per-level data keys held for Confidential and above?
- Decider: repository owner, with counsel for the Executive Only tier.
- Needed by: D.ISV2.5, before Phase IS-2, so the D101 deferral that let EG63 pass closes.

| Option | What it means | Ramifications (benefits, costs, risks, reversibility) |
| --- | --- | --- |
| A | Platform-held per-level keys in SOPS, separate per level | Fits the existing secret mechanism; a platform operator can still read content, which is exactly what the access model flags for Executive Only |
| B | Per-tenant keys for Restricted and above, platform-held per-level keys below | An operator cannot read tenant content without the tenant; adds key custody, escrow and loss procedures to D70 and a recovery drill to EG.ISV2.5 |
| C | External KMS | Strongest custody; a new component and a new failure mode on the admission path |

- Recommended: Option B — it is the access model's own recommendation for the top tier, and A leaves the risk it names unresolved.

#### PD-6: What does admission do while the scanner is unavailable?
- Decider: repository owner.
- Needed by: D.ISV2.9, before Phase IS-3.

| Option | What it means | Ramifications (benefits, costs, risks, reversibility) |
| --- | --- | --- |
| A | Per-tenant policy: `queue` (accept to the raw zone, state `retry_wait`) or `reject` (`503` with `Retry-After`); default `reject`, time-boxed and recorded | Tenants who can tolerate delay keep working; a long outage fills the raw zone, so the raw cap and queue-age alert must hold |
| B | One global rule: fail closed and reject | Simplest and safest; every tenant stops admitting during a scanner outage, which the current SLO cannot express |

- Recommended: Option A — with `reject` as the default, it makes the existing behaviour a choice rather than an accident, and never yields a clean verdict.

#### PD-7: Should this packet replace the v0.15 plan as the governing document?
- Decider: repository owner.
- Needed by: the first build task on unit 55.

| Option | What it means | Ramifications (benefits, costs, risks, reversibility) |
| --- | --- | --- |
| A | This packet governs from IS-2 onward; v0.15 governs IS-0 and IS-1 as written | No re-approval of approved text; two documents to read until v0.15 is retired |
| B | This packet supersedes v0.15 wholesale | One reference; forces re-approval of D1, D4, D6, D96, C10 and G3 text that is already approved, and re-points every citation in the ledger and the unit registry |
| C | Keep v0.15 and add these capabilities to it as v0.16 | Keeps one document; a 78-gate, 114-deliverable file grows further and its review cost grows with it |

- Recommended: Option A — it adds capability without spending approvals already paid for.

### Closed Decisions

None closed.

## 1. Objective

Give unit 55 one governing plan that inherits the 24 reviewed records, and add
the fifteen capabilities that close gaps those records name: admission that does
not scale with API memory, storage that does not duplicate bytes, verdicts that
can be re-examined when scanners change, identity and key custody decided before
they block a phase, and operations that keep working during a scanner outage.

## 2. Preconditions and Dependencies

- Baseline inherited: D1-D114, EG1-EG78, invariants 1-22, and approvals recorded in the [architecture](`../architecture/ingestion-service-architecture.md`), [access model](`../architecture/ingestion-access-model.md`), [SLOs](`../architecture/ingestion-service-slos.md`), [threat model](`../security/ingestion-threat-model.md`), [failure matrix](`../testing/ingestion-failure-matrix.md`), C10 and G3 designs.
- IS-0 closed 2026-10-03 (EG1-EG8, EG63). IS-1 not started.
- Auth Service Verified, and the D98 claims contract plus the `ingestion` audience token exchange reach Coded and deployed (D.ISV2.6).
- Units 56, 70 and 78 Verified before unit 55 admits traffic (build plan v2, addendum).
- Units 53 and 54 at integration-class Verified; unit 55 is their first live proof (ledger O39).
- `isolated_runtime` named and owned (D8) before IS-2.

## 3. Scope

### 3.1 In Scope

Everything the baseline plan puts in scope, plus: presigned admission; admission
dedupe with reference-counted objects; the verdict-revalidation query interface;
workload identity and per-level key custody decisions; the binding D98 dependency;
status push with polling sunset; batch and HEAD status; degraded-mode admission;
quarantine legal hold and erasure; per-level SLOs and cost attribution; a
continuous canary and reconciliation-health API; a third engine slot; evidence
revalidation; and a fuzz corpus for the parsers.

### 3.2 Out of Scope

Verdict-revalidation execution (PD-3 Option A). Retro-rescan backfill of earlier
clean verdicts, which stays with the parked retro-rescan plan and reserved D106
and EG73. OCR, NLP, embeddings, search, RAG. Native clients. Replacement of any
approved stack component.

### 3.3 Prohibited Shortcuts

No capability in this packet may be claimed while its baseline gate is unearned.
A presigned upload may not be acknowledged before its finalize record commits.
Dedupe may never return a document from another tenant, another level, or a
deleted state. Degraded mode may never record a clean verdict, and may never be
left on without an expiry. A revalidation campaign result may never be written
outside the dispositions D107 already governs.

### 3.4 Applicability

| Area | Applies? | Reason / alternative proof |
| --- | --- | --- |
| Runtime | Yes | Admission, scanner and worker paths change under PD-1, PD-6 |
| Security | Yes | D.ISV2.1, .2, .4, .5, .9, .13 touch auth, keys, tenancy and verdicts |
| Tenancy | Yes | Dedupe and erasure cross the tenant boundary |
| Migration | Yes | D.ISV2.2 changes stored-object ownership; reference counting needs a backfill rule |
| Stateful work and recovery | Yes | Erasure, reference counting and revalidation touch persisted state; recovery drill required |
| Section 12 trigger | No | No cluster, persistence, CRD, secret or TLS change is authored here; every step that would need one states the five items and stops for the owner |
| Agent-Team | No | No orchestration profile opted in |

## 4. Processes Activated

| Process | Owner | Trigger | Inputs | Outputs | Failure destination | Change |
| --- | --- | --- | --- | --- | --- | --- |
| Presigned admission | Ingestion | Authorized upload start above the size floor | Claims, policy, checksum | Short-lived upload grant plus pending upload row | Expiry and orphan reconciler | `NEW` |
| Presigned finalize | Ingestion | Client reports completion | Upload ID, object version, checksum | Document identity or a reconciliation task | D25 reconciler | `NEW` |
| Admission dedupe | Ingestion | Finalize with a known checksum | Tenant, level, checksum | Existing document identity plus one reference | Reference-integrity alert | `NEW` |
| Verdict revalidation query | Ingestion | Engine or ruleset digest change | Engine and ruleset deltas | Candidate document set, read-only | Ops backlog | `NEW` |
| Degraded admission | Ingestion + Security | Scanner unavailable past the probe bound | Tenant policy, outage state | Queued or rejected admission, recorded | D66 alerts | `MODIFIED` |
| Continuous canary | Reliability | Schedule | Synthetic corpus per level | Pass/fail per level | Alert | `NEW` |

## 5. Invariants

23. A presigned upload is acknowledged only after its finalize record commits, and the record binds tenant, level, object version and checksum.
24. Deduplication never returns a document across tenants, across levels, or from a deleted or quarantined state; an erasure removes content only when its last reference is gone.
25. Revalidation reads state and never writes a document's state, verdict or label outside the dispositions D107 governs.
26. Degraded mode is explicit, per tenant, time-bounded, recorded, and can never produce a clean verdict.
27. Every capability claim in this packet carries an expiry; evidence older than its declared window demotes the capability to the highest state still proved.

## 6. Deliverables

| ID | Outcome | Owner/layer/path | Dependencies | Risk/auth | Gate-test owner | Tests | Maturity | Exit Gate | Evidence | IIR | Repair | Closure |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| D.ISV2.1 | Presigned admission keeps the API out of the byte path above the size floor | Ingestion / `services/ingestion-service` | D1, D19, D21, D22 | Tier A, auth-relevant, owner decides PD-1 | Recorded review, protected | Grant forgery, wrong tenant, wrong level, expired grant, finalize replay, checksum mismatch, 10 GiB burst | Coded → isolated Verified | EG.ISV2.1 | `docs/evidence/ingestion-service-v2/d-isv2-1/` | Deterministic finalize key, idempotent replay, second run no diff | Revoke the route, grants expire in 15 minutes or less | Every case passes at one revision |
| D.ISV2.2 | Identical bytes within a tenant and level store once and are reference counted | Ingestion + Data / store and deletion | D12, D26, D.ISV2.1 | Tier A, tenancy and data loss | Recorded review, protected | Cross-tenant, cross-level, deleted-state, concurrent finalize, erasure with two references | Coded → isolated Verified | EG.ISV2.2 | `docs/evidence/ingestion-service-v2/d-isv2-2/` | One reference per admitted document, counted exactly once | Disable dedupe per tenant, keep reference counts | Reference count and object count reconcile |
| D.ISV2.3 | A read-only query returns documents whose verdicts predate a given engine or ruleset digest | Ingestion + Security | D40, D108, D.ISV2.13 | Tier B, security-relevant | Ingestion team | Digest change, missing digest, invalidated ruleset, pagination, empty set | Coded → integration Verified | EG.ISV2.3 | `docs/evidence/ingestion-service-v2/d-isv2-3/` | Same query, same result; no writes | Query is read-only; schema change is expand-only | Query answers correctly on a seeded corpus |
| D.ISV2.4 | In-cluster callers authenticate with a decided mechanism, retiring threat S4 | Security + Platform | D16, D69 | Tier A, auth | Recorded review, protected | Impersonation, replay, wrong identity, missing identity, rotated credential | Coded → isolated Verified | EG.ISV2.4 | `docs/evidence/ingestion-service-v2/d-isv2-4/` | Identity is per workload and stable across restarts | Revert to the prior policy; both paths denied by default | Every negative probe denied |
| D.ISV2.5 | Per-level key custody is decided and implemented with a loss procedure | Security + Object storage | D18, D70, D101 | Tier A, secrets and data loss | Recorded review, protected | Wrong-level key, lost key, rotation overlap, restore with old key | Coded → isolated Verified | EG.ISV2.5 | `docs/evidence/ingestion-service-v2/d-isv2-5/` | Key identifiers pinned per level; rotation is repeatable | Escrow restores readability; documented loss procedure | Rotation and loss drill both pass |
| D.ISV2.6 | The D98 claims contract and token exchange are a hard, tested dependency | Auth + Ingestion | D16, D98 | Tier A, auth | Recorded review | Missing claim, wrong audience, long-lived token, stale claims, revocation lag | Coded → integration Verified | EG.ISV2.6 | `docs/evidence/ingestion-service-v2/d-isv2-6/` | Contract versioned; verifier deterministic | Admission fails closed if claims are absent | Every claim refusal tested |
| D.ISV2.7 | Status reaches clients by push, and polling carries a sunset date | Ingestion + API owners | D28, D109, D113 | Tier B | API owners | Event delivery, missed event, duplicate, out-of-order, polling deprecation notice | Coded → integration Verified | EG.ISV2.7 | `docs/evidence/ingestion-service-v2/d-isv2-7/` | Push is repeatable; polling remains correct | Keep polling until the sunset passes | Same state through both channels |
| D.ISV2.8 | Batch status, pagination and a HEAD existence check that cannot distinguish denied from missing | Ingestion + API owners | D21, D102 | Tier B, tenancy | Ingestion team | Cross-tenant batch, pagination boundary, HEAD on denied, timing and size equality | Coded → integration Verified | EG.ISV2.8 | `docs/evidence/ingestion-service-v2/d-isv2-8/` | Pagination stable across calls | Additive endpoints; removal is a versioned change | Timing, size and quota effects identical |
| D.ISV2.9 | Admission behaviour during a scanner outage is an explicit, recorded, per-tenant policy | Ingestion + Security | D24, D36, D66 | Tier A, security | Recorded review | Queue mode, reject mode, policy change mid-outage, cap breach, never-clean | Coded → isolated Verified | EG.ISV2.9 | `docs/evidence/ingestion-service-v2/d-isv2-9/` | Policy is declarative in Git and repeatable | Expiry returns every tenant to `reject` | No clean verdict in any mode |
| D.ISV2.10 | Quarantine bytes obey legal hold, and erasure removes content only after hold clears | Governance + Ingestion | D6, D26, D93 | Tier A, data loss and compliance | Recorded review, protected | Hold then expire, erase under hold, erase with shared reference, restore under hold | Coded → isolated Verified | EG.ISV2.10 | `docs/evidence/ingestion-service-v2/d-isv2-10/` | Hold is append-only and survives restore | Hold can be lifted only by recorded authority | Held data never deleted; erased data never returns |
| D.ISV2.11 | Every level has its own SLI and alert set, and stored bytes are attributed per tenant | Platform + Ingestion | D29, D65, D66, D109 | Tier B | Platform | Per-level burn, low-volume levels, attribution drift, rounding floor | Coded → isolated Verified | EG.ISV2.11 | `docs/evidence/ingestion-service-v2/d-isv2-11/` | Rules generated once from one source | Rules are declarative; revert is one commit | Alerts fire per level and attribution matches storage |
| D.ISV2.12 | A continuous synthetic canary exercises every level, and a health endpoint reports reconciliation state | Reliability | D82, D25 | Tier B | Reliability | Canary per level, stuck reconciler, dead canary, false green | Coded → live Verified | EG.ISV2.12 | `docs/evidence/ingestion-service-v2/d-isv2-12/` | Canary is idempotent and self-cleaning | Disable the canary; earlier runs leave no residue | Stuck state is reported, not hidden |
| D.ISV2.13 | A third engine fits behind the existing interface, with a mutation corpus that proves rules still bite | Security | D108, D111 | Tier A, security control | Recorded review, protected | Engine off, rules removed, rules narrowed, heuristic precedence, mutation corpus | Coded → isolated Verified | EG.ISV2.13 | `docs/evidence/ingestion-service-v2/d-isv2-13/` | Engine registry pinned by digest | Turn the engine off in Git; verdicts record it | Every mutation changes the verdict |
| D.ISV2.14 | Every verdict and gate carries a revalidation window, and expiry demotes the claim | Plan owner + Quality | D95 | Tier C | Quality | Expired evidence, changed input, re-run, demotion recorded | Coded → static Verified | EG.ISV2.14 | `docs/evidence/ingestion-service-v2/d-isv2-14/` | Demotion is a recorded transition, never silent | Restore by re-running the gate | Expiry demotes within one tick |
| D.ISV2.15 | Parsers carry a property-based and fuzz corpus in CI, seeded from real verdicts | Security | D30-D35, D41 | Tier B, security-relevant | Security | Generated archives, polyglots, ClamAV grammar, crash regressions | Coded → integration Verified | EG.ISV2.15 | `docs/evidence/ingestion-service-v2/d-isv2-15/` | Corpus is seeded and reproducible | Corpus is additive; failures block merge | No crash, hang or clean verdict on overflow |

## 7. Capability Maturity

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required | Effective | Evidence |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Baseline D1-D114, EG1-EG78 | Yes | No | No | No | No | No | Verified | Specified | v0.15 plan, phase IS-0 audit |
| Presigned admission | Yes | No | No | No | No | No | Verified | Specified | This packet, PD-1 |
| Admission dedupe | Yes | No | No | No | No | No | Verified | Specified | This packet, PD-2 |
| Workload identity | Yes | No | No | No | No | No | Verified | Specified | This packet, PD-4 |
| Per-level keys | Yes | No | No | No | No | No | Verified | Specified | This packet, PD-5 |
| Degraded admission | Yes | No | No | No | No | No | Verified | Specified | This packet, PD-6 |

Specified evidence includes the architecture and a plan-review record. A review
may be `independent` (a session that did not author the change) or `same session`
(the authoring session reviews its own change), and either mode is gate-valid
when the mode is recorded truthfully. This revision has neither yet.

## Unit Register

| Unit | Packet or record | Status | Effective maturity | Last verified revision | Updated (UTC) |
| --- | --- | --- | --- | --- | --- |
| 55 | This packet, with the v0.15 plan as baseline | `PLANNED` | Specified | none | 2026-10-31 12:00 |

## 8. Technical Detail

### 8.1 Architecture and Ownership

Unaffected unless PD-1 chooses Option A: then the admission API issues grants
and the object store receives bytes, while ingestion still owns identity,
policy, verdicts, reconciliation and dispatch. File Manager keeps trusted
registration. One owner per resource, one reconciler per resource.

### 8.2 State and Data Model

New persisted items: an `upload_grant` row (expiry, tenant, level, expected
checksum, size ceiling); a `blob_reference` count per stored object; a
`tenant_admission_policy` row for degraded mode; a `legal_hold` row per
document with append-only transitions. No existing column changes meaning.

### 8.3 API and Event Contracts

Additive: `POST /v1/uploads/{id}/grant`, `POST /v1/uploads/{id}/finalize`,
`GET /v1/documents:batch` with cursors, `HEAD /v1/documents/{id}`, and
`GET /v1/ingestion/health`. Event changes stay inside D109's fixed field lists;
status push reuses `document.status.changed.v1` and adds no field.

### 8.4 Transactions, Idempotency, and Ordering

Finalize is one transaction: verify object version and checksum, settle dedupe,
write the document row, write the outbox event. A lost finalize is recovered by
the D25 reconciler from object metadata, never by trusting the client. Grant and
finalize keys are deterministic and tenant-scoped.

### 8.5 Runtime and Capacity

Presigned admission moves memory pressure from the API to the object store, so
the admission memory budget becomes a per-request bound rather than a
throughput ceiling. Dedupe lowers raw-zone growth. Degraded mode adds a queue-age
budget bounded by the raw cap.

### 8.6 IIR Delivery

Every deliverable is a declarative change plus a test: grants and policies are
Git state, reference counts are derived and reconcilable, canary and revalidation
windows are recorded with an expiry, and a second apply produces no diff.

### 8.7 Agent-Team Charter

Not applicable: no orchestration profile is opted into.

## 9. Failure Model

| Failure | Durable state | Caller result | Retry/recovery owner | Reconciliation | Alert |
| --- | --- | --- | --- | --- | --- |
| Grant forged or replayed | No upload row change | 403 | Client | None | Any hit pages |
| Object stored, finalize lost | Orphan object with metadata | Client polls and sees pending | Ingestion reconciler | Rebuild the row from object metadata and the checksum | Oldest orphan |
| Duplicate finalize | One document, one reference | Same document identity | API | Idempotent key | Replay-error rate |
| Reference count drift | Object plus rows disagree | Pending to authorized callers | Reconciler | Recompute from rows; never delete while any reference exists | Any mismatch |
| Scanner outage under queue policy | Raw bytes, `retry_wait` | Accepted, pending | Scanner worker | Circuit probe then drain | Queue age and cap |
| Scanner outage under reject policy | No admission | 503 with `Retry-After` | Client | None | Availability burn |
| Policy changed mid-outage | Recorded policy version | Applies from the next admission | Operations | Reconciler applies the recorded version | Any unexpected mode |
| Erasure under legal hold | Hold record | Refused | Governance | Hold survives restore | Any hold breach |

## 10. Observability and SLOs

| SLI | Threshold | Measurement | Alert | Dashboard |
| --- | --- | --- | --- | --- |
| Per-level admission availability | 99.9% per level | Successful durable admissions per level | Burn per level | Ingestion per level |
| Finalize completion | p95 within 60 s of object write | Object write to document row | Stuck finalize age | Admission |
| Dedupe hit rate | Recorded, not a target | Hits per thousand admissions | Unexpected drop | Admission |
| Orphan objects | Zero older than the bounded grace | Reconciler state | Any beyond bound | Reconciliation |
| Degraded-mode duration | No tenant above 1 h without a recorded decision | Policy and outage records | Duration breach | Security intake |
| Revalidation backlog | Recorded per ruleset change | Candidate count over time | Unbounded growth | Security intake |
| Canary per level | Green every interval | Synthetic round trip | Any failure | Reliability |
| Reconciliation health | Reported by `/v1/ingestion/health` | Stuck counts by state | Any stuck beyond threshold | Operations |

## 11. Security and Privacy

New assets: upload grants, blob reference counts, key custody, legal holds.
Boundaries unchanged from D1. Grants are bearer capabilities and are therefore
short-lived, single-use, tenant- and level-scoped, bound to an expected checksum
and a size ceiling, and useless once the upload row is finalised or expired.
Dedupe is a tenancy surface, so it is tested for cross-tenant and cross-level
return, for deleted-state resurrection, and for timing or size difference
between hit and miss. Key custody changes follow PD-5 and are reviewed as a
security-controlling path. Degraded mode never weakens a verdict. Erasure and
legal hold are tested together, including across a restore. Every new endpoint
gets a user story, tenant-scoped authorization and an adversarial cross-tenant
test before it counts as Coded.

## 12. Migration and Compatibility

Existing raw objects keep their current ownership until a backfill computes
reference counts; until that completes, dedupe is disabled and deletion stays
reference-blind, which is today's behaviour. Grants and policies are additive
tables. Polling keeps working until D113's 90-day notice elapses. Every change
here is expand-only; nothing is contracted inside this packet.

## 13. Exit Gates

| ID | Assertion | D/invariant | Maturity | Method | Proof class | Protected? / owner | Threshold | Evidence | Revalidation | Result |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| EG.ISV2.1 | A presigned upload cannot be acknowledged without a committed finalize record | D.ISV2.1 / 2, 23 | Verified | Kill-point and adversarial suite | isolated_runtime | Protected / recorded review | Zero acknowledged documents without a row | `d-isv2-1/` | Any change to finalize | Pending |
| EG.ISV2.2 | Dedupe never crosses tenant or level and never resurrects a deletion | D.ISV2.2 / 3, 24 | Verified | Adversarial corpus plus concurrency | isolated_runtime | Protected / recorded review | 100% refusals, references exact | `d-isv2-2/` | Any change to the store | Pending |
| EG.ISV2.3 | Revalidation returns exactly the documents whose verdicts predate the digest | D.ISV2.3 / 5, 25 | Verified | Seeded corpus | integration | Ingestion team | Exact set, zero writes | `d-isv2-3/` | Any verdict schema change | Pending |
| EG.ISV2.4 | In-cluster impersonation, replay and missing identity are all denied | D.ISV2.4 / 1, 12 | Verified | Adversarial probes | isolated_runtime | Protected / recorded review | All attacks denied | `d-isv2-4/` | Any credential change | Pending |
| EG.ISV2.5 | A wrong-level key cannot read another level, and a lost key is recoverable | D.ISV2.5 / 14, 15 | Verified | Key drill plus restore | isolated_runtime | Protected / recorded review | Zero cross-level reads; drill passes | `d-isv2-5/` | Any custody change | Pending |
| EG.ISV2.6 | Admission fails closed without a valid `ingestion`-audience token and required claims | D.ISV2.6 / 1, 15 | Verified | Contract and negative tests | integration | Recorded review | Zero admissions on any claim defect | `d-isv2-6/` | Any claims schema change | Pending |
| EG.ISV2.7 | Status arrives by push and matches polling for the same document | D.ISV2.7 / 9, 18 | Verified | Delivery and comparison suite | integration | API owners | Identical state, no leaked field | `d-isv2-7/` | Any event change | Pending |
| EG.ISV2.8 | Batch, pagination and HEAD leak nothing across tenants | D.ISV2.8 / 17, 18 | Verified | Adversarial plus timing | isolated_runtime | Ingestion team | Identical outcome for denied and missing | `d-isv2-8/` | Any endpoint change | Pending |
| EG.ISV2.9 | Degraded mode never yields a clean verdict and always expires | D.ISV2.9 / 22, 26 | Verified | Outage injection in both modes | isolated_runtime | Protected / recorded review | Zero clean verdicts, every mode recorded | `d-isv2-9/` | Any policy change | Pending |
| EG.ISV2.10 | Held data is never deleted and erased data never returns, including across a restore | D.ISV2.10 / 13, 10 | Verified | Hold and erase drill with restore | isolated_runtime | Protected / recorded review | Zero hold breaches, zero resurrections | `d-isv2-10/` | Any retention change | Pending |
| EG.ISV2.11 | Every level has firing alerts and storage attribution reconciles | D.ISV2.11 / 12 | Verified | Rule tests plus storage audit | isolated_runtime | Platform | All alerts fire, attribution exact | `d-isv2-11/` | Any rule change | Pending |
| EG.ISV2.12 | The canary proves every level and the health endpoint never reports green while stuck | D.ISV2.12 / 8 | Verified | Canary plus injected stall | live_runtime | Reliability | Stall reported, canary self-cleans | `d-isv2-12/` | Any state change | Pending |
| EG.ISV2.13 | A third engine cannot be silently weakened, and each mutation changes the verdict | D.ISV2.13 / 22 | Verified | Mutation corpus plus CI guard | isolated_runtime | Protected / recorded review | Every mutation caught | `d-isv2-13/` | Any ruleset change | Pending |
| EG.ISV2.14 | Expired evidence demotes the claim it supported | D.ISV2.14 / 27 | Verified | Expiry simulation | static | Quality | Demotion recorded, never silent | `d-isv2-14/` | Every tick | Pending |
| EG.ISV2.15 | Parsers never crash, hang or return clean on generated overflow | D.ISV2.15 / 22 | Verified | Fuzz and property tests | integration | Security | Zero crashes, zero clean verdicts | `d-isv2-15/` | Corpus change | Pending |

### Protected Gate Ownership

| Gate/path | Builder | Specification owner | Test implementer | Approver/CODEOWNER | Review mode and result |
| --- | --- | --- | --- | --- | --- |
| EG.ISV2.1, .2, .4, .5, .9, .10, .13 | Ingestion team | Named in the build packet | Named in the build packet | Owner | `same session` or `independent`, recorded when the gate runs |

One session or one person may hold the builder, specification-owner and approver
roles. What is required is that the review mode is recorded truthfully: a run by
the authoring session is recorded as `same session` and is never described as
`independent`. A protected gate still needs its own review pass, and that pass
still records every finding, whether or not it was independent.

## 14. Rollback

Triggers: any acknowledged document without a row, any cross-tenant or
cross-level dedupe return, any resurrection of erased content, any clean verdict
under degraded mode, reference drift, or a key drill failure. Each feature is
independently revertible: grants by revoking the route, dedupe by the per-tenant
switch, degraded mode by expiring the policy, and key custody by reverting to the
prior key set with both sets readable during overlap. Rollback never deletes the
only durable copy (invariant 13), never lowers a label, and is verified by
re-running the affected gate.

## 15. Residual Risks and Deferred Work

| Risk/work | Severity | Control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |
| Presigned admission introduces a new failure class (content without finalize) | Medium | D25 reconciler and a kill-point gate | Ingestion | EG.ISV2.1 | IS-2 |
| Dedupe turns deletion into a reference problem | Medium | Reference reconciliation and D.ISV2.10 | Data | EG.ISV2.2 | IS-2 |
| Revalidation execution is deferred to a parked plan, so RA-1 stays open | Medium | Interface only, no claim | Plan owner | Retro-rescan plan reaches Verified | Future plan |
| A same-session review can miss what an independent one would catch | Medium | The mode is recorded truthfully, and each protected gate gets its own pass with findings listed | Plan owner | Each protected gate | IS-8 |
| Per-level key custody unresolved blocks Confidential and above | High | No such data before D.ISV2.5 | Security | EG.ISV2.5 | IS-2 |
| Degraded mode could hide an outage | Medium | Time bound, recorded policy, queue-age alert | Ingestion | EG.ISV2.9 | IS-3 |
| This packet has no review pass | Medium | Status `DRAFT`; nothing binds | Plan owner | One reviewed revision | Now |

## 16. Evidence Manifest

| Evidence | D/EG | Packet rev | Proof | Commit/image | Target | UTC | Captured by | Invocation | Hash/ID | Retention | Result | Limits |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `docs/evidence/ingestion-service-v2/review-pass-1/` | Whole packet | 1 | review | n/a | repository | 2026-10-31 | reviewer | plan review | pending | repository | Pending | No pass yet |

### Review Manifest

| Seq | Counter | Role / security-pass status | Pass type | Packet hash | Candidate SHA | Reviewer / independence | Scope | Findings/status | Cost/budget | Verdict | UTC | Evidence |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | 1 | Reviewer | Full Context Review | pending | pending | pending | whole packet | pending | n/a | Pending | — | — |

### Execution authorization preflight

| Authority class | Command/resource scope | Identity | Expiry | Current-session evidence | Status |
| --- | --- | --- | --- | --- | --- |
| Repository write (local) | `docs/plans/` authoring only | DSH agent | n/a | this session | `PRESENT` |
| Cluster mutation | none authored | n/a | n/a | none | `AUTHORIZATION_REQUIRED` |

### Closure readiness

Not ready: no gate has a result, no review pass has run, and the protected-gate
roles are unnamed.
