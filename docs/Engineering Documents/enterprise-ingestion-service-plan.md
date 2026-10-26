# Enterprise Ingestion Service — Evolutionary Build Plan

## Document Control

| Field | Value |
| --- | --- |
| Status | `PROPOSED` |
| Revision | v0.15 |
| Phase status | Phase IS-0 closed 2026-10-03: EG1 to EG8 and EG63 pass. The per-level key mechanism is an accepted deferral to D101, due before Phase IS-2. Phase IS-1 is not started. Evidence: `docs/evidence/ingestion/phase-is-0/audit.md` |
| Owner | Platform Engineering and Document Intelligence |
| Approvers | The v0.15 amendments to D1, D4, D6, D7, D96, the C10 design and this plan's text were approved by Daniel Gessel on 2026-10-26 (https://github.com/veridexaicom-source/Veridex-Platform/pull/754#issuecomment-6406046552); this plan as a whole stays `PROPOSED`. Daniel Gessel (`gesseld`) is the sole approver for D1, D6, and D96, under the sole-operator exception recorded in `docs/architecture/ingestion-access-model.md`. Agents are advisors only. The D96 decisions were approved 2026-10-02; D1, D4, D7, and D8 were approved on 2026-10-02. The D6 SLO targets and retention are approved as provisional. The capacity numbers were confirmed as provisional on 2026-10-02. The state-age thresholds were confirmed as provisional on 2026-10-03. The C10 and G3 designs were approved the same day. |
| Created | 2026-10-02 |
| Last revised | 2026-10-26 (status notes only) |
| Revision history | v0.2 adds the five-level classification and named eyes-only access model (D96-D105, EG63-EG67, invariants 14-19, Section 8.6). It also repairs the IS-0 maturity contradiction, the EG2/risk-table conflict, circular SLO gates, and the incomplete state machine. Existing D/EG IDs are unchanged; new IDs are appended. v0.3 renames the "restricted" storage zone to "raw zone" (it collided with the Restricted level), lets eyes-only list members skip the department check but never the clearance check, allows `department_id` but never `owner_id` in events, and adds lifecycle, separation-of-duties, key, Temporal, side-channel, and tamper-evidence requirements to D96 and its dependent deliverables. v0.4 records the approver, the sole-operator rules, and invariant 20. v0.5 applies the advisory review of D1, D4, D7, and D8: overlay flags and a rescan path in the state model, a restore rule, a per-service outbox relay, synthetic-only content until IS-8 closes, and gates EG68 to EG72. v0.6 records the approval of D1, D4, D7, and D8 on 2026-10-02, the resolution of the K3s-HA data question, and the proposed capacity numbers and state-age thresholds. v0.7 records the confirmation of the capacity numbers and adds the proposed C10 and G3 designs and the agent `model_locality` claim. v0.8 records the confirmation of the state-age thresholds, the approval of the C10 and G3 designs, and the verification of the control mapping IDs, all on 2026-10-03. v0.9 names "Top Secret reviewer #1" as the interim Top Secret compliance reviewer and "Top Secret reviewer #2" as the slot for the second human approver. v0.10 records that a real second person has been identified for "Top Secret reviewer #2" and adds the onboarding conditions in the access model. v0.11 records that Top Secret means executive-only (C-level and board), adds a Top Secret scanner pool, and adds the Top Secret operationalization checklist. <!-- provider-drift-ok: read-only source platform reference, nothing deployed there --> v0.12 renames the Top Secret level to Executive Only (schema value `executive_only`) and the reviewer slots to match. v0.13 closes Phase IS-0 and records the audit. v0.14 applies ledger O40 (2026-10-06): the outbox relay never moves an event to a DLQ; it retries with capped backoff, alerts, and only the owner's audited park takes a row out of the queue. D50, EG32 and three table rows are reworded; poison handling stays with consumers and the `DEADLETTER` stream. Existing D/EG IDs are unchanged. v0.15 applies the owner-approved gap-closure plan (`docs/evidence/ingestion/plan-v0.15-gap-closure.md` and its annex, revision 5, approved 2026-10-25 in pull request 752, ledger rows O134 to O137): false-positive appeal, release and allowlist (D107, EG74), a second scan engine (D108, EG75, invariant 22), status and usage events (D109, EG76), a quarantine review age alert (D110, EG77), pinned ClamAV settings (D111), upload-hook rules (D112), an API deprecation policy (D113, EG78) and deferred custody anchoring (D114), plus the invariant 4 exception for owner decision OD-4a and a protected-gate list. D106, EG73 and invariant 21 are placeholders reserved for the retro-rescan plan; its other reserved IDs are listed in section 11 of the v0.15 annex. Existing D/EG IDs are unchanged. |
| Parts | Phases in `enterprise-ingestion-service-plan-phases/`; architecture (D1), SLOs (D6), and access model (D96) in `docs/architecture/` |
| Target | Veridex Platform production architecture; implementation begins in non-production namespaces |
| Governing decisions | Approved stack and ordering decisions in `docs/evidence/gate-ledger.md`; repository contract in `.claude/CLAUDE.md` |
| Source implementation | Sibling `K3s-HA/services/ingestion-service`, pinned by commit in D3 before reuse <!-- provider-drift-ok: read-only source platform reference, nothing deployed there --> |
| Supersedes | No existing Veridex ingestion implementation plan |

This plan follows `docs/planning-standard.md`. Deliverable and Exit Gate
numbers are cumulative across all phases.

## 1. Objective

Build a tenant-isolated, asynchronous document-ingestion service that accepts
single, bulk, and resumable uploads into the durable raw zone; produces a
stable document identity; validates, scans, quarantines, promotes, and dispatches
documents through recoverable workflows; and proves every capability through
retained functional and failure evidence.

The implementation is an evolutionary port, not a greenfield rewrite and not a
copy-as-is exercise. It preserves the proven K3s-HA transaction, RLS, <!-- provider-drift-ok: read-only source platform reference, nothing deployed there -->
idempotency, outbox, upload-session, and Temporal patterns while replacing the
synchronous in-request scan-and-forward saga.

## 2. Preconditions and Dependencies

- Auth Service and its tenant/user identity contract reach Verified maturity.
  The contract must also supply verified clearance level, department
  membership, and revocation signals (D98); until it does, no classified
  document can be admitted.
- The `isolated_runtime` environment is named, owned, and access-controlled in
  D8 before Phase IS-2 starts. No `isolated_runtime` gate can be claimed until
  it exists.
- MinIO, NATS JetStream, Temporal, CloudNativePG, Redis, monitoring, and SOPS
  reach at least Running maturity; their recovery mechanisms reach the maturity
  required by the phase that first stores durable ingestion data.
- The outbox ownership decision in the sequential service plan is closed before
  event publication is enabled.
- The `veridex-apps` and `veridex-workers` namespace promotion bundles are
  approved and reconciled before workloads start.
- The sibling K3s-HA source revision and licensing/provenance are recorded before <!-- provider-drift-ok: read-only source platform reference, nothing deployed there -->
  any code is ported.
- No production or tenant content enters the service before Phase IS-8 closes.

## 3. Scope

### 3.1 In Scope

- Authenticated single, bulk, and resumable document admission.
- Classification, department, owner, and named eyes-only access control, from
  admission through promotion, events, and dispatch (Section 8.6).
- Durable raw/quarantine object landing before asynchronous processing.
- Stable document and upload-session identities.
- Tenant upload policy, quota, capacity, and concurrency enforcement.
- MIME, file-type, executable/script, archive, macro, encryption, checksum, and
  malware inspection.
- Real quarantine retention, rescan, custody, and disposition workflows.
- Transactional outbox, versioned event contracts, NATS delivery, DLQ, replay,
  and consumer idempotency.
- Temporal workflow start, deterministic IDs, restart sweeps, retries, and
  workflow versioning.
- Promotion from the raw zone to trusted document storage.
- Metrics, traces, SLOs, audit/custody evidence, lineage, scaling, recovery, and
  GitOps rollout.

### 3.2 Out of Scope

- OCR, NLP, entity extraction, embedding, search, and RAG implementation; this
  plan dispatches accepted documents to their owning workflows.
- General SaaS, database CDC, IoT, SFTP, Kafka Connect, Iceberg, Flink, or data
  warehouse ingestion. Those require separate source-specific plans.
- Native desktop/mobile clients; HTTP and resumable contracts remain compatible
  with future clients.
- Replacing the approved NATS, Temporal, MinIO, CloudNativePG, Redis, or Argo CD
  stack with Kafka, Airflow, Hudi, or another parallel platform.

### 3.3 Prohibited Shortcuts

- Do not copy the K3s-HA service wholesale or preserve its synchronous HTTP saga. <!-- provider-drift-ok: read-only source platform reference, nothing deployed there -->
- Do not publish `document.uploaded` before trusted storage promotion commits.
- Do not mark a document scanned from state changes alone; retain scan evidence.
- Do not move unscanned bytes into the trusted documents bucket.
- Do not infer tenant identity from client-supplied headers or object keys.
- Do not use Redis as the durable upload, workflow, or idempotency authority.
- Do not downgrade service authentication to a caller JWT after service-token or
  workload-identity failure.
- Do not call repository rendering Reconciled, workload health Verified, or
  mocked tests production evidence.
- Do not accept a classification level, department, owner, or eyes-only list
  from the client as authoritative, and do not default a missing label.
- Do not import provider- or domain-specific references (for example Hetzner
  or `entrepeai.com`) from K3s-HA; the repository's provider-drift lint is a <!-- provider-drift-ok: read-only source platform reference, nothing deployed there -->
  required check.

## 4. Processes Activated

| Process | Owner | Trigger | Inputs | Outputs | Failure destination | Change |
| --- | --- | --- | --- | --- | --- | --- |
| Upload admission | ingestion-service | Authenticated upload request | Identity, policy, byte stream, metadata | Upload/document IDs and durable raw object | Retryable admission state or rejection | `MIGRATED` |
| Resumable upload finalization | client-sync-service + ingestion-service | Completed upload session | Tenant-scoped session and checksum | Exactly one document identity | Reconciliation queue | `MIGRATED` |
| Content risk evaluation | ingestion-service | Durable raw object | Bytes, declared metadata, tenant policy | Risk verdict and evidence | Security quarantine | `MODIFIED` |
| Malware scanning | ingestion scanner worker | Scan-pending object | Immutable raw object version | Clean/infected/error verdict | Quarantine or retry | `MODIFIED` |
| Trusted promotion | ingestion worker + file-manager | Clean, policy-accepted verdict | Raw object and evidence | Trusted object registration | Reconciliation queue | `NEW` |
| Document processing dispatch | ingestion-service | Trusted promotion commit | Document/tenant/trace identity | `ProcessDocument` workflow | Restart sweep | `MIGRATED` |
| Event publication | outbox relay | Committed outbox row | Versioned event envelope | NATS JetStream event | Retry with capped backoff and alerts; owner park only (ledger O40) | `MIGRATED` |
| Quarantine rescan | ingestion worker | Authorized rescan request | Retained object and custody context | New scan verdict | Retry/quarantine | `NEW` |
| Intake expiry and cleanup | Temporal worker | Schedule | Expired sessions/raw objects | Released quota and custody event | Retry and operator alert | `MIGRATED` |
| Classification assignment and reclassification | ingestion-service + Auth Service | Admission, or authorized reclassification request | Verified claims, proposed level, department, owner, eyes-only list | Server-validated label and custody record | Rejection, or pending second approval | `NEW` |
| Break-glass operator access | Security | Approved, time-boxed request | Approver identity, reason, scope, expiry | Logged temporary access and custody record | Denied or expired access | `NEW` |

## 5. Invariants

1. Tenant identity comes only from a verified identity and is enforced by the
   database, object layout, messages, workflows, and negative tests.
2. A successful admission has a stable document ID and durable immutable raw
   bytes before the service acknowledges it.
3. Replaying a session or finalization returns the same document and never
   creates another document or trusted object.
4. Unscanned, infected, unknown, corrupt, or policy-rejected content never
   enters trusted document storage. The one exception is a named-signature
   false positive released under owner decision OD-4a (D107): a disposition by
   a holder of the `scan-exception-approver` role who did not upload the
   document, citing every detection of a current verdict made with all-match
   scanning on, each with the false-positive reason; or, at Public and Internal
   only, unexpired and unrevoked allowlist entries that match every such
   detection by name at or above their ruleset floor, none of them created by
   the uploader (OD-4b). Here the uploader is every principal in the upload's
   delegation chain. A `Heuristics.*` name, a Go inspection rejection,
   or any detection that is not a named signature is never released this way.
5. A scan verdict identifies every scan engine and every ruleset or signature
   digest, the object version, checksum, time, result, and reason.
6. `document.uploaded` means trusted storage is durably registered; admission
   uses a distinct versioned event.
7. Business state and its outbox event commit atomically.
8. Every non-terminal state has a bounded automated reconciliation path.
9. Delivery is at least once; consumers and workflow starts are idempotent.
10. Quarantine bytes are inaccessible to ordinary users and retained only for
    the approved period.
11. Rescan performs a real scan of the retained immutable object; a request is
    never recorded as `INTEGRITY_VERIFIED` before a clean result.
12. No secret, bearer token, raw PII, or document content enters logs, metrics,
    traces, or event envelopes.
13. Rollback never deletes the only durable copy of an admitted document. Raw
    bytes are deleted only after registry-confirmed trusted promotion or a
    recorded terminal disposition under the D6 retention rule, never by age
    alone while they are the sole copy.
14. Every document has exactly one classification level from the five-level
    scale (Public, Internal, Confidential, Restricted, Executive Only), set by the
    server. A missing or invalid label is rejected, never defaulted.
15. A read requires tenant match and clearance at or above the document
    level. At Confidential and above it also requires membership in the
    document's department or, where the document has an eyes-only list,
    membership in that list. Public and Internal documents are readable by any
    tenant member with sufficient clearance. A list member from another
    department is allowed; a list member below the required clearance is not.
    The check runs on every read against claims no older than the D6 maximum
    revocation lag; older claims are refused, and no other cached decision is
    authoritative. The only exception is D105 break-glass, which is recorded and
    time-boxed.
16. A client can never set or lower a label. Raising needs an authorized
    actor. Lowering needs a second approver who is neither the owner nor the
    requester, plus a reason. Labels, owners, and eyes-only changes are
    append-only history with a custody record.
17. A denied read is indistinguishable from a read of a document that does not
    exist, on every API including status.
18. Events carry the level, `department_id`, and document ID at most. Logs,
    metrics, and traces carry the level and document ID at most. None of them
    carries `owner_id`, eyes-only list members, or content. The one addition:
    the D109 status event also carries the tenant, the state and the names of
    the overlay flags in the D1 table, plus the D49 envelope fields, and nothing
    more.
19. Derived artifacts (thumbnails, extracted text, embeddings, index entries)
    inherit the source label. A document is never dispatched to a consumer that
    does not enforce its level.
20. Content at Confidential and above is never sent to an external model
    service. An agent is its own identity with its own clearance, and no
    agent can approve a change or act as a second approver.
21. Reserved for the retro-rescan plan.
22. An engine error, a limit hit, an encryption or other `Heuristics.*`
    finding, a skipped file, or a missing ruleset is never a clean verdict, and
    no allowlist entry can make it one. "Every engine" means every engine
    enabled in Git when the verdict is made, and the verdict records which
    engines were enabled.

## 6. Deliverables

| ID | Deliverable | Type | Owner | Repository path | Depends on |
| --- | --- | --- | --- | --- | --- |
| D1 | Approved ingestion architecture and state machine | contract | Architecture | this plan + `docs/architecture/ingestion-service-architecture.md` | None |
| D2 | K3s-HA reuse/gap matrix | evidence | Ingestion team | `docs/evidence/ingestion/reuse-matrix.md` | D1 <!-- provider-drift-ok: read-only source platform reference, nothing deployed there --> |
| D3 | Pinned source commit, provenance, and accepted/rejected file inventory | evidence | Ingestion team | `docs/evidence/ingestion/source-provenance.md` | D2 |
| D4 | Threat model and abuse cases, including access-control abuse (read-up, label spoofing, owner reassignment, eyes-only enumeration, confused deputy) | security | Security | `docs/security/ingestion-threat-model.md` | D1, D96 |
| D5 | Versioned upload, document, verdict, event, and workflow-completion contracts, under the public API deprecation policy of D113 | contract | API/data owners | `schemas/ingestion/` | D1 |
| D6 | SLO, capacity, retention, and data-classification decisions, approved as provisional and re-baselined from measurements (D73, D92); includes maximum revocation lag, retention per level, and label review period | decision | Product/platform | `docs/architecture/ingestion-service-slos.md` | D1 |
| D7 | Failure-injection matrix | test plan | Reliability | `docs/testing/ingestion-failure-matrix.md` | D1, D4 |
| D8 | Migration/cutover and rollback decision record | decision | Platform | `docs/architecture/ingestion-migration.md` | D2-D7 |
| D9 | Ingestion service module and configuration | code | Ingestion team | `services/ingestion-service/` | D3-D8 |
| D10 | Runtime non-owner database role and owner-only migration role | migration/secret interface | Data | service migrations + SOPS manifests | D9 |
| D11 | Tenant-scoped transaction helper and production-role RLS tests | code/test | Data | ingestion store/tests | D10 |
| D12 | Document/upload-session schema and legal state transitions | migration | Data | ingestion migrations | D5, D10 |
| D13 | Tenant policy, quota, admission, and capacity stores | code | Ingestion team | ingestion store/service | D11-D12 |
| D14 | Transactional outbox writer with versioned envelope | code | Ingestion team | ingestion store | D5, D11-D12 |
| D15 | Exactly-once session finalization and checksum conflict handling | code/test | Ingestion team | ingestion service/tests | D11-D14 |
| D16 | Auth and service-identity clients with no authentication downgrade | code/test | Security | ingestion auth clients | D9 |
| D17 | Baseline metrics, tracing, RFC 7807 errors, and health contracts | code/contract | Ingestion team | ingestion handlers/metrics | D9 |
| D18 | Raw-zone bucket/prefix architecture | contract/manifest | Object storage | MinIO manifests/policies | D4-D8 |
| D19 | Streaming admission writer with bounded memory | code | Ingestion team | ingestion admission package | D13-D18 |
| D20 | Atomic admitted record and `ingestion.admitted.v1` outbox event | code/test | Ingestion team | ingestion service/store | D14, D19 |
| D21 | `202 Accepted` single-upload API and status resource | API | Ingestion team | OpenAPI + handlers | D5, D19-D20 |
| D22 | Admission idempotency and ambiguous-response reconciliation | code/test | Ingestion team | ingestion service/tests | D15, D19-D21 |
| D23 | Per-tenant/user concurrency and byte-rate admission control | code/test | Ingestion team | ingestion policy/admission | D13, D19 |
| D24 | Global raw-capacity and queue-age backpressure | code/test | Platform | ingestion admission/metrics | D6, D19 |
| D25 | Orphan raw-object and incomplete-admission reconciler | workflow/test | Ingestion team | worker/workflow | D18-D22 |
| D26 | Raw object retention and automatic expiry policy | manifest/runbook | Object storage | MinIO policy + runbook | D6, D18 |
| D27 | Admission load and memory profile harness, with a mixed-level corpus | test/tool | Performance | `tools/ingestion-loadtest/` | D19-D24 |
| D28 | Client retry, polling, and status contract; polling stays the status channel until units 60, 87 and 88 deliver D109 events to people and billing, and changes follow D113 | contract | API owners | schema/OpenAPI | D21-D22 |
| D29 | Admission dashboards and alerts | observability | Platform | monitoring manifests | D17, D23-D27 |
| D30 | Content inspection library wired into every path | code | Security | ingestion inspection package | D4 |
| D31 | Executable and script magic enforcement | code/test | Security | inspection tests | D30 |
| D32 | MIME/extension/polyglot mismatch policy | code/test | Security | inspection tests | D30 |
| D33 | Bounded archive parser: entry count, nesting, paths, encryption, expansion | code/test | Security | inspection archive package | D30 |
| D34 | Macro and malformed-container inspection | code/test | Security | inspection tests | D30 |
| D35 | ClamAV protocol parser separating `OK`, `FOUND`, `ERROR`, and unknown, with the fixed verdict order of D108 (every `Heuristics.*` name and every unmapped name is `REJECTED`) and the pinned settings of D111 | code/test | Security | ingestion ClamAV client | D30 |
| D36 | Signature freshness and scanner circuit state with fail-closed evidence | code/test | Security | scanner service/circuit | D35 |
| D37 | Scanner worker with retry/backoff and bounded concurrency in the sandbox in `docs/security/ingestion-scanner-sandbox-design.md`, running every engine of D108 | worker | Ingestion team | ingestion worker | D18-D20, D30-D36 |
| D38 | Quarantine object isolation, retention, custody, and authorized access | code/manifest | Security | object policies/service | D18, D37 |
| D39 | Durable real rescan workflow and verdict history | workflow/API | Ingestion team | Temporal worker + handler | D37-D38 |
| D40 | Security verdict schemas and events | contract | Security/data | `schemas/ingestion/verdict/` | D5, D35-D39 |
| D41 | Malware, archive-bomb, polyglot, stale-signature, and scanner-outage corpus, plus oversize, encrypted zip and PDF, scan-time-limit and zero-rules fixtures (D108, D111) | tests | Security | ingestion fixtures/tests | D31-D40 |
| D42 | Trusted object promotion contract and File Manager interface, carrying the label and requiring File Manager to enforce it on every read | contract | Ingestion/File Manager | schemas/OpenAPI | D5, D38-D40 |
| D43 | Idempotent raw-to-trusted promotion | code/test | Ingestion/File Manager | services/packages | D42 |
| D44 | Atomic storage registration and `document.uploaded.v1` event | code/test | Ingestion/File Manager | service stores | D14, D43 |
| D45 | Compensation/reconciliation for ambiguous promotion outcomes | worker/test | Ingestion team | ingestion worker | D43-D44 |
| D46 | Shared deterministic ProcessDocument workflow ID package | package/test | Workflow owners | `packages/workflowid/` | D5 |
| D47 | Direct Temporal workflow start after promotion commit | code/test | Ingestion team | ingestion Temporal client | D44, D46 |
| D48 | Workflow-start restart sweep and retention rule | worker/test | Ingestion team | ingestion reconciler | D47 |
| D49 | Versioned event envelope with correlation, causation, and trace context, used by the D109 events | contract/code | Data | schemas/packages | D5, D14 |
| D50 | Per-service outbox relay (shared library): capped-backoff retry, alerts by age and attempts, audited owner park; consumer poison events go to the `DEADLETTER` stream and replay from there (ledger O40) | integration | Ingestion team + Data Consistency | relay manifests/tests | D14, D49 |
| D51 | Consumer idempotency contract and compatibility suite | contract/test | Event consumers | schemas/tests | D49-D50 |
| D52 | End-to-end custody and lineage identifiers, with append-only hash-chained custody records | code/test | Governance | services/schemas | D38, D44, D49 |
| D53 | Processing-dispatch dashboards and alerts | observability | Platform | monitoring manifests | D47-D52 |
| D54 | Workflow/event recovery runbook | runbook | Operations | `docs/runbooks/ingestion-recovery.md` | D45-D53 |
| D55 | Resumable session API compatibility implementation, with the label fixed at session creation; a hook-based upload server follows D112 | code/test | Client Sync | client-sync/ingestion | D15, D21-D28 |
| D56 | Server-authoritative offset and structured conflict response | code/test | Client Sync | client-sync | D55 |
| D57 | Cross-replica chunk serialization | code/test | Client Sync | client-sync store | D55-D56 |
| D58 | Exactly-once resumable finalization into asynchronous admission | code/test | Client Sync | client-sync/ingestion | D15, D55-D57 |
| D59 | Bulk admission with server-side file/byte caps and one label per batch | code/test | Ingestion team | ingestion bulk service | D19-D24 |
| D60 | Partial-batch result and per-file idempotency contracts | contract/test | API owners | schemas/OpenAPI | D59 |
| D61 | Session/batch expiry workflows and raw multipart cleanup | workflow/test | Workflow owners | Temporal worker | D25-D26, D55-D60 |
| D62 | Browser queue compatibility and migration fixtures | test/contract | Frontend | app contract tests | D28, D55-D60 |
| D63 | Multi-replica, lost-response, duplicate, and restart test suite | test | Reliability | integration tests | D55-D62 |
| D64 | Resumable/bulk operations runbook | runbook | Operations | `docs/runbooks/ingestion-uploads.md` | D55-D63 |
| D65 | Complete ingestion SLI recording rules | observability | Platform | monitoring rules | D6, D17, D29, D53 |
| D66 | Alerts for backlog, stuck states, raw capacity, scanner health, DLQ, SLO burn, quarantine review age (D110), and the hard-abort detectors in D8 | observability | Platform | monitoring rules | D65 |
| D67 | Capacity model and KEDA/HPA scaling policy | manifest/decision | Platform | Kubernetes + docs | D6, D27, D65 |
| D68 | Pod disruption, anti-affinity, budgets, and graceful shutdown | manifest/test | Platform | Kubernetes | D67 |
| D69 | Network policies and authenticated service transport | manifest/test | Security | Kubernetes | D16, D68 |
| D70 | SOPS secret interfaces and rotation procedures, plus per-level data-key backup, rotation, and loss procedures | manifest/runbook | Security | Kubernetes/docs | D16, D69 |
| D71 | Database, raw object, trusted object, and event recovery procedures that preserve per-level separation | runbook/test | Operations | docs/evidence | D26, D54 |
| D72 | Chaos/failure-injection harness | test/tool | Reliability | tools/tests | D7, D68-D71 |
| D73 | Performance, soak, and noisy-neighbor suite, including label-check and eyes-only join cost | test | Performance | tests/evidence | D27, D67-D72 |
| D74 | Cost, retention, and storage-tier review | evidence/decision | Platform | docs/evidence | D6, D26, D73 |
| D75 | Operational readiness dashboard and on-call runbook | dashboard/runbook | Operations | monitoring/docs | D65-D74 |
| D76 | Ingestion namespace promotion bundle | manifest | Platform | `kubernetes/cluster/` | D68-D70 |
| D77 | Ingestion application manifests and Kustomize overlay | manifest | Platform | `kubernetes/applications/ingestion-service/` | D9-D75 |
| D78 | Argo CD AppProject permission change as separate verified stage | GitOps | Platform | `gitops/` | D76-D77 |
| D79 | Argo CD Application with digest-pinned images | GitOps | Platform | `gitops/` | D78 |
| D80 | Database expand migration and compatibility deployment | migration/deploy | Data | migrations/GitOps | D10-D15, D79 |
| D81 | Dark deployment with external admission disabled | deploy/evidence | Platform | GitOps/evidence | D79-D80 |
| D82 | Synthetic canary admission and processing path | test/evidence | Reliability | tests/evidence | D81 |
| D83 | Shadow/dual-read comparison without duplicate writes | migration/test | Ingestion team | service/evidence | D82 |
| D84 | Progressive synthetic-traffic ramp and abort thresholds; real-tenant cohorts follow IS-8 closure | rollout | Platform | GitOps/runbook | D83 |
| D85 | Legacy K3s-HA behavior compatibility and data migration report | evidence | Ingestion team | docs/evidence | D83-D84 <!-- provider-drift-ok: read-only source platform reference, nothing deployed there --> |
| D86 | Legacy synchronous-path disablement | code/config | Ingestion team | service/GitOps | D84-D85 |
| D87 | Contract migration/cleanup after rollback window | migration | Data/API | schemas/migrations | D86 |
| D88 | Cutover and rollback evidence package | evidence | Operations | docs/evidence | D80-D87 |
| D89 | Full adversarial acceptance suite, including the D104 access-control suite | test/evidence | Independent reviewer | tests/evidence | D1-D88, D96-D105 |
| D90 | Restore and replay drill | test/evidence | Operations | docs/evidence | D71, D89 |
| D91 | Security review and threat-model closure | review/evidence | Security | docs/evidence | D4, D89-D90 |
| D92 | Capacity/SLO observation window | evidence | Platform | docs/evidence | D65-D75, D89 |
| D93 | Second Argo CD sync with zero material drift | evidence | Platform | docs/evidence | D79-D92 |
| D94 | Residual-risk register with owners and expiries | governance | Owners | docs/security | D89-D93 |
| D95 | Final closure record and maturity matrix | evidence | Plan owner | `docs/evidence/ingestion/closure.md` | D1-D94, D96-D114 |
| D96 | Access-control model decision: five levels with harm definitions, departments, owner, named eyes-only list, assignment, reclassification, downgrade approver role, fail-closed rules, the lifecycle and edge-case rules in Section 8.6, and a mapping to NIST SP 800-53 and ISO/IEC 27001 controls | decision | Security + Architecture | `docs/architecture/ingestion-access-model.md` | D1 |
| D97 | Classification contract schemas: level, department, owner, eyes-only reference, label history, event label fields, and the label and list management API | contract | API/data owners | `schemas/ingestion/classification/` | D5, D96 |
| D98 | Auth Service claims contract: clearance level, department membership, eyes-only identity resolution, and revocation, and agent model locality | contract | Auth + Security | `schemas/ingestion/auth-claims/` | D96 |
| D99 | Classification, owner, department, review date, and eyes-only schema with RLS, an indexed list join, and append-only label history | migration | Data | ingestion migrations | D12, D96-D98 |
| D100 | Label authorization, reclassification, second-approver downgrade with separation of duties, and orphan-owner and list-member handling | code/test | Ingestion team | ingestion service/store | D16, D99 |
| D101 | Per-level raw, quarantine, and trusted storage separation (Confidential and above) with separate credentials and keys, with the data-key lifecycle and the cross-level object-move workflow | contract/manifest | Object storage + Security | MinIO manifests/policies | D18, D96 |
| D102 | Label enforcement on every read path with existence hiding, including status, quarantine, and rescan | code/test | Ingestion team | ingestion handlers/store | D21, D99-D101 |
| D103 | Event and subject partitioning by level, the no-dispatch-to-non-enforcing-consumer gate, and Temporal payload encryption and visibility rules for Restricted and Executive Only, and the model gateway in `docs/security/ingestion-model-egress-design.md` | contract/test | Data + Architecture | schemas/NATS topology | D49, D97, D102 |
| D104 | Access-control adversarial suite, including timing, size, and quota side channels, started at the database layer in IS-1 and extended in every later phase | test | Security | ingestion tests | D99-D100 |
| D105 | Break-glass operator access (two approvers at Executive Only, maximum duration, mandatory alert), scanner access custody, and hash-chained access audit trail | code/runbook | Security + Operations | service + docs | D38, D102 |
| D106 | Reserved for the retro-rescan plan (`plan-v0.16-retro-rescan.md`, pull request 753); no work and no maturity claim until that plan is approved | reserved | Plan owner | None | None |
| D107 | False-positive handling (rules: plan v0.15 annex sections 1 and 2, as stated here): one state-only appeal per document that suspends retention expiry for at most 90 days (`ASSUMED`, OD-2); the OD-4a release by a `scan-exception-approver` who is not in the upload's delegation chain (subject or any actor; the upload record keeps that full chain from the claims, which needs an addition to the D98 contract before D107 is built), citing every detection of a current all-match verdict; a per-tenant, per-level, hash-pinned allowlist for named signatures only, each entry expiring within 30 days (`ASSUMED`, OD-2); at Public and Internal only, entries serve as the disposition when unexpired, unrevoked entries match every detection of a current verdict by name at or above their ruleset floor and no matching entry's creator uploaded the document (OD-4b); every create, revoke and release is a hash-chained custody record (D105) with an alert, written to an append-only journal in a separate versioned bucket; a create takes effect only after its journal write, and a revoke suspends the entry at once | code/test | Security + Ingestion team | ingestion service/store, journal bucket | D38, D39, D98, D105 |
| D108 | Multi-engine verdict: ClamAV plus a standalone YARA runner in the same sandbox pod, the fixed result order, rules in Git compiled in CI and pinned by digest, zero rules is an error, and the engine interface for a later second engine (OD-1); "every engine" means every engine enabled in Git when the verdict is made, recorded in the verdict; turning an engine off, removing, replacing or narrowing a ruleset, or setting any D111 value looser than its pinned baseline is a Tier A security-control change that only the owner merges (lean guide 2A.8). The rules and settings live in this repository. Before any engine is enabled, D108 puts their paths on the owner-only merge list (a CODEOWNERS entry and a ledger row, both merged by the owner). A CI check, a backstop to 2A.8, refuses any such change unless a ledger row naming it is already on the base branch, merged in an earlier pull request (annex section 3) | code/test | Security | scanner service, rules repository | D35-D37 |
| D109 | `document.status.changed.v1` and `ingestion.usage.v1` through the outbox, with the fixed field lists, level partitioning, rounding and 5-document floor of annex section 6; the usage totals count Public, Internal and Confidential documents only | contract/code | Data + Ingestion team | schemas/outbox | D49, D103 |
| D110 | Quarantine review age alert: alert at 24 hours, page at 72 hours (`ASSUMED`, OD-2) | observability | Platform | monitoring rules | D38, D66 |
| D111 | ClamAV settings pinned in Git: exceeds-maximum heuristic and `alert-encrypted` on, `clamd` limits no looser than the Go inspection limits, `StreamMaxLength` at least the 100 MiB maximum file size, the `Scan*` options named, and all-match scanning on so every signature and heuristic match is reported (`AllMatchScan`, with heuristic precedence set so a heuristic alert is never hidden by a signature match; setting names `DOCUMENTED` from the ClamAV configuration reference and checked by fixture) (annex section 3) | manifest/test | Security | scanner manifests | D35, D37 |
| D112 | Upload-hook rules for a hook-based upload server: every request authorized against the session row, tenant and label from verified claims, each level its own instance, staging prefix, credential and key, with no shared staging bucket, lost hooks recovered by the reconciler (annex section 7) | code/test | Client Sync | client-sync/ingestion | D55-D58 |
| D113 | Public API deprecation policy: at least 90 days notice (`ASSUMED`, OD-2) and the `Sunset` header (RFC 8594) | contract | API owners | `docs/architecture/` | D5 |
| D114 | Anchor the heads of both custody chains (D52 custody records and the D105 access and allowlist audit trail) in audit WORM storage (deferred until unit 86 exists) | code/runbook | Governance | audit storage | D52, D105 |

## 7. Capability Maturity

Every phase and build verification uses these exact definitions:

- **Specified:** present in the architecture.
- **Coded:** substantive source exists.
- **Declared:** GitOps manifests exist and are reachable from a parent application.
- **Reconciled:** an Argo CD `Application` exists in the target cluster.
- **Running:** desired workloads are available and Services have ready EndpointSlices.
- **Verified:** the unit-specific functional and failure tests pass with retained evidence.

### 7.1 Specified

This plan specifies the target architecture. A phase is Specified only after its
open decisions are closed and its contracts, invariants, failure behavior, and
Exit Gates are approved.

### 7.2 Coded

K3s-HA contains reusable substantive reference code, but that does not make the <!-- provider-drift-ok: read-only source platform reference, nothing deployed there -->
Veridex target Coded. Target maturity advances only when reviewed source and
tests exist in this repository.

### 7.3 Declared

Target manifests must be reachable through the intended Kustomize and parent
Argo CD source paths. Orphan manifests do not qualify.

### 7.4 Reconciled

The target-cluster Argo CD Application must report the intended Git revision.
Local renders, CI, and committed YAML do not qualify.

### 7.5 Running

Deployments/StatefulSets must be available, Jobs successful, Services backed by
ready EndpointSlices, and intended dependency paths reachable.

### 7.6 Verified

Each phase's functional and failure Exit Gates must pass with retained evidence.
The final service is not Verified from component health or happy-path upload
alone.

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required state | Evidence |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- | --- |
| Architecture and contracts | Yes | Yes | N/A | N/A | N/A | Yes | Specified (approved, including the v0.15 amendments of 2026-10-25, approved 2026-10-26; the v0.15 contracts are not yet Coded); contract schemas Coded and Verified by unit tests | D1-D8, D96-D98, EG1-EG8, EG63 |
| Classification and access control | Yes | No | No | No | No | No | Verified | D96-D105, EG63-EG67 |
| Tenant-safe transactional core | Yes | No | No | No | No | No | Verified | Phase IS-1 |
| Durable asynchronous admission | Yes | No | No | No | No | No | Verified | Phase IS-2 |
| Inspection and quarantine | Yes | No | No | No | No | No | Verified | Phase IS-3 |
| Promotion, events, and workflow dispatch | Yes | No | No | No | No | No | Verified | Phase IS-4 |
| Resumable and bulk uploads | Yes | No | No | No | No | No | Verified | Phase IS-5 |
| Operations, scaling, and recovery | Yes | No | No | No | No | No | Verified | Phase IS-6 |
| GitOps rollout and migration | Yes | No | No | No | No | No | Verified | Phase IS-7 |
| Production acceptance | Yes | No | No | No | No | No | Verified | Phase IS-8 |

Design artifacts such as D1-D8 and D96-D98 cannot be Verified, because
Verified requires functional and failure tests. They are approved by named
approvers and remain Specified. Only the contract schemas have unit tests, so
only they reach Verified in Phase IS-0. The classification row advances through
EG63-EG67 in Phases IS-0 to IS-4 and is re-run in IS-8.

## 8. Technical Detail

### 8.1 Architecture and Ownership

Moved verbatim to [ingestion-service-architecture.md](../architecture/ingestion-service-architecture.md) (deliverable D1).

### 8.2 State and Data Model

Moved verbatim to [ingestion-service-architecture.md](../architecture/ingestion-service-architecture.md) (deliverable D1). The document lifecycle and upload-session states defined there are binding.

### 8.3 API and Event Contracts

- Single admission returns `202`, stable `document_id`, `upload_id`, status URL,
  and retry guidance.
- Resumable APIs preserve server-authoritative offsets and exactly-once
  finalization.
- Bulk responses expose stable per-file results and never hide partial failure.
- Events use versioned JSON Schema and a shared envelope containing event,
  aggregate, tenant, correlation, causation, trace, schema, and occurrence
  identities.
- Filenames are classified metadata and must be reviewed before appearing in
  events; raw content and secrets are forbidden. Filenames of Restricted and
  Executive Only documents never appear in events.
- Every document and upload-session contract carries `classification_level`,
  `department_id`, and `owner_id`, plus an eyes-only list reference where one
  applies. The event envelope carries the level, `department_id`, and document
  ID, never `owner_id` or list members (Section 8.6, invariant 18).

### 8.4 Transactions, Idempotency, and Ordering

- Admission record and admission event commit in one database transaction.
- Object creation precedes acknowledgement; database/object ambiguity is
  reconciled by immutable object identity and checksum.
- `(tenant_id, source_upload_session_id)` provides finalization uniqueness.
- Outbox idempotency keys distinguish one-time state transitions from repeated
  aggregate events.
- Temporal IDs derive from the canonical document ID in one shared package.
- Consumers record idempotent effects atomically where possible.

### 8.5 Runtime and Capacity Model

- The API streams to object storage with bounded buffers; it never constructs a
  second full multipart copy.
- Admission, scan, promotion, and processing have independent concurrency pools.
- Backpressure considers raw capacity, queue age, scanner saturation, database
  pool pressure, and tenant quotas.
- Scaling uses queue/backlog and latency signals, with bounded fallback and
  disruption controls.
- Per-tenant and per-user limits that use Redis for speed are backed by a
  database ceiling, so a Redis loss resets counters but never removes the cap.

### 8.6 Classification and Access Control

Maintained in [ingestion-access-model.md](../architecture/ingestion-access-model.md) (deliverable D96). Summary: five levels (Public, Internal, Confidential, Restricted, Executive Only), a department, an owner, and an optional named eyes-only list; the read rule is invariant 15.

## 9. Failure Model

| Failure | Durable state | Caller-visible result | Retry/recovery owner | Reconciliation | Alert threshold |
| --- | --- | --- | --- | --- | --- |
| Client disconnect before raw commit | No admission | Connection failure | Client | Orphan multipart cleanup | Rate anomaly |
| Raw commit succeeds, DB commit fails | Orphan raw version | Retryable failure | Admission reconciler | Match upload/object identity or delete after grace | Oldest orphan threshold |
| DB commits, response lost | Admitted | Client retries same key | API | Return existing document | Replay-error rate |
| Scanner unavailable | `RETRY_WAIT` | Status remains pending | Scanner worker | Backoff/circuit probe | Availability/SLO burn |
| Scanner unknown/error response | `RETRY_WAIT` | Pending, never malware claim | Scanner worker | Retry/DLQ/operator | Retry exhaustion |
| Malware found | `QUARANTINED` | Safe rejection/status | Security workflow | Custody, retention, then disposition to `QUARANTINED_FINAL` | Detection metrics, not outage page |
| Auth claims unavailable or stale at admission | No admission | Retryable rejection (fail closed) | Client retry | None; no label is defaulted | Auth error rate |
| Clearance or department revoked mid-session | Existing state kept | Next read denied as not found | Auth Service | Per-read check; sessions finalize under the creation-time label | Revocation lag |
| Downgrade approval pending or abandoned | Label unchanged | Status unchanged | Owner and approver | Expire the request; label never lowers on timeout | Oldest pending request |
| Level change interrupted mid-move | `label_move_pending` | Pending to authorized callers, not found to others; stricter label applies | Reconciler | Complete or roll back the move | Any stuck move |
| Label store and object location disagree | `reconciliation_required` | Pending to authorized callers, not found to others; access denied | Reconciler | Apply the stricter of the two labels, then repair | Any mismatch |
| Promotion response ambiguous | `RECONCILIATION_REQUIRED` | Pending | Promotion reconciler | Query File Manager registry/object | Age threshold |
| Workflow start fails | Promoted, no workflow ID | Pending processing | Restart sweep | Deterministic start | Oldest undispatched document |
| Outbox/NATS unavailable | Committed unsent event | No data loss | Relay | Backoff and alert; never moved automatically; owner park (O40) | Lag/SLO burn |
| Pod/node loss | Durable current state | Retry/poll | Kubernetes/workers | Lease/state recovery | Availability threshold |
| Raw capacity exhausted | No new admission | `429`/`503` + `Retry-After` | Capacity owner | Lifecycle/scale/incident | Forecast and hard limit |
| Rollback during in-flight work | Durable compatible state | Status preserved | Rollback operator | Old/new mixed-version rules | Any incompatible state |

## 10. Observability and SLOs

| SLI | Initial target to approve in D6 | Measurement | Alert | Dashboard |
| --- | --- | --- | --- | --- |
| Durable admission availability | Proposed 99.9% | Successful durable admissions / valid attempts | Multi-window burn | Ingestion overview |
| Admission latency | Proposed p95 <= 5s excluding client transfer | Request end minus final byte receipt | Burn/latency | Admission |
| Scan verdict latency | Proposed p95 <= 2m | Raw stored to verdict | Queue-age burn | Security intake |
| Promotion latency | Proposed p95 <= 1m after clean verdict | Verdict to trusted registration | Backlog | Promotion |
| Dispatch latency | Proposed p95 <= 30s after promotion | Promotion to workflow ID | Stuck dispatch | Workflow |
| Stuck non-terminal records | Zero older than state threshold | State-age queries | Page when breached | Reconciliation |
| Cross-tenant violations | Zero | Adversarial tests/audit | Immediate page | Security |
| Access-control violations (read above clearance, outside department, off eyes-only list) | Zero | Adversarial tests/audit | Immediate page | Security |
| Outbox/DLQ | No silent loss; relay rows never dropped or moved automatically (O40); consumer DLQ bounded | Lag/depth/retry metrics | Warning/page by age | Events |
| Quarantine review age (D110) | Proposed: no document waits for review longer than 24 h | Oldest `QUARANTINED` document without a disposition | Alert at 24 h, page at 72 h | Security intake |

Final numerical SLOs require measured capacity and owner approval. D6 is
approved as provisional in Phase IS-0 with a named approver. Gates that cite D6
values (EG15, EG18, EG43) test against the provisional values. The values are
re-baselined from measurements at EG43 and confirmed at EG59. Any change is
recorded and does not silently relax a passed gate.

## 11. Security and Privacy

- JWT/workload identity supplies tenant and actor identity; spoofed headers are
  ignored and negatively tested.
- Runtime database roles are non-owner, non-superuser, and `NOBYPASSRLS`; tenant
  context is transaction-local.
- Raw/quarantine credentials cannot read trusted objects and ordinary service
  credentials cannot read quarantine bytes.
- Network paths are deny-first and use authenticated TLS where supported.
- SOPS + age is the sole secret mechanism; rotations include overlap and
  negative tests for retired credentials.
- Filename and metadata handling is classified; raw PII/content is absent from
  telemetry and event envelopes.
- Archive limits, request ceilings, concurrency, quotas, and byte rates resist
  resource exhaustion.
- Custody records distinguish request, attempt, clean, infected, rejected,
  promoted, deleted, label change, eyes-only change, access denial, break-glass,
  and operator override actions.
- Raw and quarantine objects are encrypted at rest. Per-level keys follow
  Section 8.6 and D101.
- Scanners run sandboxed with no network egress except the approved signature
  mirror. Signature updates come from a pinned, verified source.
- Tenant erasure and legal hold are decided in D6 and reconciled with immutable
  custody history before any classified data is admitted.
- Access-control rules in Section 8.6 apply to every API, worker, event, and
  operator path. No path is exempt.
- A verdict is clean only when every engine returns OK (invariant 22, D108).
  Scan rules come from Git, are pinned by digest and verified at load. The
  YARA runner holds no credentials and reaches only the scanner pod's egress
  list. Its off switch, the rulesets and the D111 settings change only in this
  repository, only the owner merges such a change, and a CI check backs that
  rule (D108).
- A false-positive release and every allowlist entry need the
  `scan-exception-approver` role (the uploader in these rules is every
  principal in the upload's delegation chain). The Auth Service issues it only on the
  platform owner's grant, never to an agent and never to a tenant admin, and a
  tenant admin cannot grant it. No holder acts on a document or hash they
  uploaded, and from Confidential up the holder also needs the level's
  clearance. Tenant admins cannot read or create entries, with or without the
  role (D107).

## 12. Migration and Compatibility

- Pin and audit K3s-HA source; port narrow packages and behavior with provenance. <!-- provider-drift-ok: read-only source platform reference, nothing deployed there -->
- Preserve compatible upload/session identifiers and RFC 7807 error semantics
  where safe; explicitly version incompatible changes.
- Use expand/migrate/contract database changes. Old and new application versions
  must coexist through the rollback window.
- Deploy dark, run synthetic canaries, then shadow compatible reads and compare
  outcomes without dual-writing document identities.
- Enable traffic progressively by tenant/cohort with automatic abort thresholds.
  Until Phase IS-8 closes only synthetic content is admitted; real-tenant
  cohorts start after closure is authorized.
- Disable the legacy synchronous path only after replay, restart, and rollback
  evidence passes.
- Contract/delete legacy fields and paths only after the rollback window.

## 13. Exit Gates

| ID | Assertion | Method/command | Proof class | Pass threshold | Evidence |
| --- | --- | --- | --- | --- | --- |
| EG1 | K3s-HA reuse inventory pins a retrievable commit and classifies every imported behavior | Source audit | static | No unclassified copied package | D2-D3 <!-- provider-drift-ok: read-only source platform reference, nothing deployed there --> |
| EG2 | Architecture resolves ownership, state transitions, raw/trusted boundary, relay ownership, and rescan semantics | Review | static | No blocking `UNKNOWN`; workload mTLS mechanism is the only accepted deferral, with expiry before IS-7 | D1, D5-D8 |
| EG3 | Threat model covers tenant escape, malware, archive bombs, polyglots, spoofing, exhaustion, access-control abuse, and recovery | Adversarial review | static | All threats controlled or explicitly rejected | D4 |
| EG4 | Contracts validate and compatibility tests reject breaking changes | Schema tests | unit | Positive and negative fixtures pass | D5 |
| EG5 | Proposed SLO/capacity/retention values have accountable approval as provisional values | Decision review | static | D6 approved as provisional by a named approver, with re-baseline at EG43 | D6 |
| EG6 | Failure matrix covers every external-call and transaction boundary | Review | static | No unowned failure | D7 |
| EG7 | Migration and rollback design preserves admitted bytes and identities | Failure review | static | No data-loss rollback path | D8 |
| EG8 | Phase IS-0 maturity reaches required state | Matrix audit | static | Architecture approved and Specified; contract schemas Verified by EG4; no capability claimed beyond that | D1-D8, D96-D98 |
| EG9 | Runtime role cannot bypass RLS and cross-tenant reads/writes fail through real code paths | Postgres integration | integration | All attacks denied | D10-D12 |
| EG10 | Document, event, and idempotency writes are atomic under injected crashes | Transaction tests | integration | No partial commit | D12-D15 |
| EG11 | Concurrent finalization produces one document and stable replay result | Concurrency test | integration | Exactly one identity/event | D15 |
| EG12 | Service-auth failure does not downgrade or forward stale caller authority | Negative auth test | integration | Fail closed and retryable | D16 |
| EG13 | Errors and telemetry contain no secrets, content, or raw PII | Static/dynamic scan | integration | Zero prohibited residue | D17 |
| EG14 | Phase IS-1 maturity reaches Verified | Matrix audit | integration | All target rows Verified | D9-D17 |
| EG15 | Admission streams maximum allowed files within the memory budget | Load profile | isolated_runtime | Approved RSS/concurrency threshold | D19, D27 |
| EG16 | Acknowledged admission always has durable raw bytes and one stable identity | Kill-point suite | integration | Zero acknowledged loss/duplicates | D19-D22 |
| EG17 | Tenant and global admission controls reject overload with `Retry-After` | Saturation test | isolated_runtime | Bounded memory/queue/database use | D23-D24 |
| EG18 | Orphans and ambiguous admissions converge within the approved bound | Failure injection | isolated_runtime | Zero stale objects after bound | D25-D26 |
| EG19 | Admission dashboards and alerts detect backlog/capacity failure | Alert delivery test | isolated_runtime | Alert delivered within threshold | D29 |
| EG20 | Phase IS-2 maturity reaches Verified | Matrix audit | isolated_runtime | All target rows Verified | D18-D29 |
| EG21 | Executable/script content is blocked regardless of extension | Adversarial corpus | integration | 100% blocked | D30-D32, D41 |
| EG22 | Archive limits stop traversal, encryption bypass, nesting, and expansion bombs, including encrypted zip and PDF fixtures | Adversarial corpus | integration | 100% controlled without exhaustion | D33-D34, D41, D111 |
| EG23 | ClamAV `FOUND`, `OK`, `ERROR`, timeout, and unknown responses map correctly; every `Heuristics.*` name maps to `REJECTED`; an over-limit file is never clean | Protocol tests | integration | No error classified as malware/clean | D35-D37, D111 |
| EG24 | Stale signatures, zero loaded rules, and open circuit fail closed without losing admitted bytes | Failure injection | isolated_runtime | Retry/quarantine state converges | D36-D38, D108 |
| EG25 | Rescan reads retained bytes, executes a scan, and records verdict after outcome | End-to-end test | isolated_runtime | No state-only rescan or premature verification | D38-D40 |
| EG26 | Quarantine is unreadable through ordinary document/user paths | Access attacks | integration | All unauthorized reads denied | D38 |
| EG27 | Phase IS-3 maturity reaches Verified | Matrix audit | isolated_runtime | All target rows Verified; the reserved D106 and EG73 are excluded | D30-D41 |
| EG28 | Clean object promotion is idempotent and registry-backed | Integration test | integration | One trusted object/registration | D42-D45 |
| EG29 | `document.uploaded.v1` cannot precede trusted registration | Kill-point test | integration | Zero premature events | D44-D45 |
| EG30 | Workflow start/restart uses one deterministic ID and recovers lost starts | Temporal integration | isolated_runtime | One active/completed workflow | D46-D48 |
| EG31 | Every emitted subject maps to exactly one stream and incompatible payloads fail CI | Contract/topology test | integration | Complete unique coverage | D49-D51 |
| EG32 | Relay retries with capped jitter, never drops or moves a row automatically, alerts by age and attempts, and audits owner park/unpark; consumer poison events land in `DEADLETTER` and replay safely (ledger O40) | Failure injection | isolated_runtime | No loss or duplicate effect | D50-D51 |
| EG33 | Trace/correlation/custody identity follows admission through dispatch | Trace test | isolated_runtime | Complete linked journey | D52-D53 |
| EG34 | Phase IS-4 maturity reaches Verified | Matrix audit | isolated_runtime | All target rows Verified | D42-D54 |
| EG35 | Offset conflicts return the canonical machine-readable reconciliation response | API test | integration | Exact versioned contract | D55-D56 |
| EG36 | Cross-replica concurrent chunks cannot corrupt or double-commit ranges | Concurrency test | isolated_runtime | One ordered byte sequence | D57 |
| EG37 | Repeated finalization returns the same asynchronously admitted document, including lost and forged upload-hook cases; with a hook-based upload server, another tenant's session URL and another level's staging area are unreachable | End-to-end and adversarial test (`hook_loss_exactly_once`, `session_url_authz`, `staging_per_level`) | isolated_runtime | One document/raw object; 0 cross-tenant HEAD, PATCH or DELETE succeeds; 0 cross-level staging reads | D58, D112 |
| EG38 | Bulk limits and partial results remain tenant-safe and per-file idempotent | Adversarial test | integration | Correct stable per-file results | D59-D60 |
| EG39 | Expired sessions/batches release reservations and remove incomplete raw uploads | Scheduled workflow test | isolated_runtime | Converges within bound | D61 |
| EG40 | Client retry/restart uses server authority without duplicate transfer after ambiguity | Browser/integration test | isolated_runtime | Correct resume and completion | D62-D63 |
| EG41 | Phase IS-5 maturity reaches Verified | Matrix audit | isolated_runtime | All target rows Verified | D55-D64 |
| EG42 | SLI rules and alerts detect each declared failure with bounded delivery time | Alert tests | isolated_runtime | All mandatory alerts delivered | D65-D66 |
| EG43 | Scaling absorbs measured load without violating SLO or tenant fairness | Load/soak | isolated_runtime | Provisional D6 target sustained, and D6 re-baselined from the measurements | D67, D73 |
| EG44 | Pod/node termination preserves admitted data and converges work | Chaos test | isolated_runtime | Zero loss; bounded recovery | D68, D72 |
| EG45 | Unauthorized east-west paths and retired credentials fail | Network/rotation tests | isolated_runtime | All negative probes denied | D69-D70 |
| EG46 | Database/object/event restore and replay meet approved RPO/RTO | Recovery drill | isolated_runtime | Targets met or phase blocked | D71-D72 |
| EG47 | Cost/retention model covers raw, quarantine, trusted, event, and evidence data | Review | static | No unbounded class | D74 |
| EG48 | Phase IS-6 maturity reaches Verified | Matrix audit | isolated_runtime | All target rows Verified | D65-D75 |
| EG49 | Namespace promotion lands safeguards before workload | Ordering test/live observation | live_runtime | No unprotected pod interval | D76-D79 |
| EG50 | Parent Argo CD path reaches every ingestion manifest | Render/live inventory | live_runtime | No orphan resource | D77-D79 |
| EG51 | Application reports intended revision Synced/Healthy and workloads/endpoints are ready | Argo/Kubernetes capture | live_runtime | Reconciled and Running | D79-D82 |
| EG52 | Dark canary completes admission, scan, promotion, event, and workflow without external traffic | Live canary | live_runtime | Complete successful trace | D82 |
| EG53 | Progressive rollout aborts on injected threshold and rolls back without identity/data loss | Rollout drill | live_runtime | Automated/manual abort succeeds, and in-flight workflows replay on the reverted worker | D83-D88 |
| EG54 | Legacy compatibility report has no unresolved correctness blocker | Comparison | live_runtime | All differences dispositioned | D85 |
| EG55 | Phase IS-7 maturity reaches Verified | Matrix audit | live_runtime | All target rows Verified | D76-D88 |
| EG56 | Full adversarial suite passes on digest-pinned deployed images | Independent test | live_runtime | All mandatory cases pass | D89 |
| EG57 | Restore/replay drill proves documented RPO/RTO and idempotent recovery | Recovery drill | live_runtime | Targets met; second run clean | D90 |
| EG58 | Security review closes the threat model with no unaccepted critical/high risk | Independent review of live evidence | live_runtime | Zero unaccepted critical/high | D91 |
| EG59 | Observation window meets SLOs without backlog, capacity, or fairness breach | Production-like observation | live_runtime | D6 thresholds met | D92 |
| EG60 | Second Argo sync has zero material drift | Argo comparison | live_runtime | Zero material diff | D93 |
| EG61 | Every residual risk has owner, control, expiry, and closure phase | Governance audit | static | Complete register | D94, D114 |
| EG62 | Final maturity matrix and evidence manifest are complete and internally consistent | Closure audit | static | All required capabilities Verified; the reserved D106 and EG73 and the deferred D114 are excluded and listed | D95 |
| EG63 | Access model is approved: five levels, harm definitions, eyes-only rules, fail-closed default, downgrade approver, and clearance source are decided | Decision review | static | D96 approved by named approvers; D97-D98 schemas validate; no blocking `UNKNOWN` | D96-D98 |
| EG64 | The runtime role cannot read above clearance, outside department, or off an eyes-only list; client-supplied labels are ignored; single-approver downgrade fails | Postgres integration | integration | All attacks denied through real code paths, including a list member from another department below the required clearance, an approver who is also the owner, a claim older than the maximum revocation lag, a lowering below Restricted that leaves a list in place, and a read by an uploader or owner who fails the read rule; Public and Internal remain readable tenant-wide | D99-D100, D104 |
| EG65 | A credential for one level cannot read another level's objects; a denied read is indistinguishable from not found | Access attacks | isolated_runtime | All unauthorized reads denied with identical responses, timing, size, and quota effects; an interrupted level move never leaves the object readable at the lower level | D100-D102 |
| EG66 | Scanner and operator access to Confidential and above is logged; operators cannot read content without break-glass | Access attacks and audit review | isolated_runtime | Zero unlogged or unauthorized content reads; break-glass expires on time, alerts, and needs two approvers at Executive Only | D105 |
| EG67 | Events and subjects are partitioned by level, no event carries list members, and classified documents are not dispatched to a non-enforcing consumer; the status event of D109 is included | Contract/topology and kill-point test | integration | Zero leaks and zero unsafe dispatches | D103, D109 |
| EG68 | `AVAILABLE` is reachable only through the workflow owner's completion event; early, duplicate, and forged completion events are rejected | Integration test | integration | Zero documents available without a valid completion event | D47, D48, D52 |
| EG69 | Infected content, and a clean rescan of quarantined content, never reach trusted storage without a recorded disposition that cites a clean verdict, or every detection of a current verdict with the false-positive reason (OD-4a), or at Public and Internal only allowlist entries matching every detection (OD-4b); a release covering a `Heuristics.*` name or a Go rejection, or resting on a verdict not made with all-match scanning, is refused | Adversarial corpus | isolated_runtime | Zero promotions without such a disposition | D38, D39, D41, D107 |
| EG70 | No Confidential-or-above content reaches an external model service | Egress probes from workers and agent identities | isolated_runtime | All egress attempts blocked and logged | D103 |
| EG71 | Retention, erasure, and legal hold survive a restore; the orphan deleter stays disabled until reconciliation; no deletion removes the only copy; allowlist entries and revocations are rebuilt from the journal and suspended until re-confirmed | Restore drill | isolated_runtime | Zero acknowledged documents lost; held data not deleted; erased data stays erased; 0 revoked entries honoured; with the journal unreadable, no entry honoured | D26, D71, D72, D107 |
| EG72 | A hostile file cannot make the scanner, including the YARA runner, reach the cluster API, other tenants' data, or any network except the signature mirror; the quarantine move leaves no readable raw copy | Containment test | isolated_runtime | All probes denied | D37, D38, D41, D108 |
| EG73 | Reserved for the retro-rescan plan; not a gate, and never counted as passed, until that plan defines it | None | static | Not applicable while reserved | D106 |
| EG74 | Only a named-signature entry made by a `scan-exception-approver` is honoured; scope is per tenant and level; revoked and expired entries are never honoured; a false-positive release must cite every detection of a current verdict; entries serve as a disposition only at Public and Internal and only when they match every detection; allowlist custody records are hash-chained | Adversarial (`allowlist_bypass`) | isolated_runtime | 0 incorrect honours or releases across agent, uploader, ordinary tenant user, tenant admin with or without the role, cross-tenant, heuristic-class, expired and revoked cases, and these: a tenant admin granting the role to self or another, an agent on a holder's delegated token, a holder without the level's clearance, an entry used as a disposition at Confidential or above, entries covering only some detections, an entry whose creator uploaded the document, a holder whose agent or service uploaded the document on a delegated token, a holder who is the actor while another user is the subject, a chain through two agents, an entry used for a verdict below its ruleset floor, a create while the journal is down (never honoured), and a revoke while the journal is down (entry suspended at once); a release that omits any detection, cites an old verdict, or covers a `Heuristics.*` or Go rejection is refused (100%); a tampered allowlist custody record is detected (100%) | D107 |
| EG75 | Any engine FOUND gives quarantine; any error, outage, over-limit, encrypted, unmapped heuristic or zero-rules case never ends clean; the ruleset digest is in every verdict | Corpus and failure injection; for the change guard, a CI mutation test (static) | isolated_runtime | 100% not clean on the corpus; 0 clean on a skipped file; digest present in 100% of verdicts; each of the four guarded changes (engine off, ruleset removed, ruleset replaced or narrowed, a D111 value looser than baseline) fails CI when the naming ledger row is absent from the base branch or arrives in the same pull request (100%) | D108, D111 |
| EG76 | Status and usage events carry only the allowed fields; status events are partitioned by level; the usage event carries no level and counts only Public, Internal and Confidential documents; neither reveals anything by size, timing or a single upload | Contract, residue and side-channel test | integration | 0 prohibited fields; identical responses and sizes for an existing and a missing Executive Only document; the usage event for a day with one Restricted upload equals the event for a day with none | D109 |
| EG77 | An alert fires when a document waits for review beyond the age threshold | Alert delivery test | isolated_runtime | Alert delivered within the D66 bound at 24 h and the page at 72 h | D110 |
| EG78 | The API deprecation policy states a minimum notice (90 days, `ASSUMED`) and the `Sunset` header (RFC 8594) | Static review | static | Policy present and approved | D113 |

EG73 is a reserved placeholder. The other IDs reserved for the retro-rescan plan are listed in section 11 of the v0.15 annex.

**Protected gates (lean operating guide Section 2A.4).** EG22, EG23, EG24,
EG37, EG67, EG69, EG71, EG72, EG74, EG75 and EG76 are protected: verdict path,
release path, recovery, and tenancy and level isolation (EG76 per ledger row
O134). Each needs a specification owner who is not the builder, a gate-test
implementer independent of the builder and the specification owner, and an
approver independent of both. The builder never writes or edits these gate tests.

## 14. Rollback

### 14.1 Triggers and Authority

Rollback triggers include tenant-isolation failure, acknowledged data loss,
unsafe promotion, false scan verdicts, SLO/capacity breach beyond D84 limits,
unbounded reconciliation, or incompatible client behavior. The named rollout
owner authorizes traffic rollback; destructive data action requires separate
explicit authorization.

### 14.2 Application and GitOps Reversal

Set admission traffic to zero through the version-controlled routing/feature
control, retain status reads and reconcilers, and revert the application revision
through Git. Argo CD performs reconciliation. Do not delete the namespace,
database, buckets, or durable queues as an application rollback step.

### 14.3 Database and Data Handling

Use expand/migrate/contract sequencing so the prior image remains compatible
through the rollback window. Prefer forward repair. Never reverse a released
migration that would discard admitted identities, events, verdicts, or custody
history. Take and validate backups before irreversible contract cleanup.

### 14.4 Event, Workflow, and Object Handling

Stop new admission while allowing compatible reconcilers and workers to drain.
Rollback never lowers a label or widens access: the prior version must still
enforce labels, or admission stays disabled. Preserve raw/quarantine objects,
outbox rows, DLQ entries, and Temporal histories.
Versioned consumers must tolerate events emitted before rollback. Any object
cleanup occurs only after database/object reconciliation proves it is orphaned, and never during a post-restore hold.

### 14.5 Rollback Verification

Prove that the prior admission path serves its supported cohort, status reads
work, no admitted object is missing, no document identity duplicated, no unsafe
object promoted, outbox/queues converge, Argo CD is Synced/Healthy, and the
rollback leaves no unauthorized drift.

## 15. Residual Risks and Deferred Work

| Risk/work | Severity | Temporary control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |
| Final SLO values lack workload measurements | Medium | D6 approved as provisional; re-baseline at EG43 and EG59 | Product/platform | Phase IS-6 | IS-6 |
| Source commit/licensing not yet pinned | High | No K3s-HA code import before D3 | Ingestion lead | Phase IS-0 | IS-0 <!-- provider-drift-ok: read-only source platform reference, nothing deployed there --> |
| Relay ownership: ingestion adopts a per-service relay (approved 2026-10-02); the platform-wide unit 54 decision must not contradict it | Medium | No generic relay is deployed for ingestion | Daniel Gessel | Phase IS-0 | IS-0 |
| Clearance and department source is the Auth Service (decided 2026-10-02); the D98 claims contract is not written | High | No classified admission before D98 | Daniel Gessel | Phase IS-0 | IS-0 |
| Sole operator: a second human is identified but not onboarded | High | Downgrades prohibited; Executive Only not admittable; Restricted break-glass has one approver with alert and tamper-evident log; agents advisory only; ends when the reviewer #2 onboarding conditions are met | Daniel Gessel | Before any real Confidential-or-above admission | IS-8 |
| Corporate-law needs for executive-only content (privilege, material non-public information, board-record retention) not yet reviewed by counsel | Medium | Executive Only means C-level and board only (decision 20), so no government regime applies; Executive Only stays not admittable until a second human approver is onboarded and counsel confirms retention | Daniel Gessel | Before any Executive Only admission | IS-8 |
| External model services could receive classified content | Medium | Confidential and above never leave; only Public and Internal may, until a private or contracted option is decided | Daniel Gessel | Before any agent processes classified content | IS-4 |
| Downstream consumers (File Manager, search, embeddings) may not enforce labels | High | No dispatch of Restricted or Executive Only documents until D103 gate passes | Architecture | Before IS-4 | IS-4 |
| Retention values are best-practice defaults, not confirmed by counsel; the capacity model and the state-age thresholds are confirmed as provisional; SLO targets, revocation lag (5 min), and review period (12 months) are provisional | Medium | EG5 needs only the re-baseline at EG43; no real classified admission before counsel or product confirms retention | Daniel Gessel | Before any real Confidential-or-above admission | IS-8 |
| Per-level key mechanism undecided | High | No Confidential-and-above data before D101 | Object storage | Phase IS-2 | IS-2 |
| Workload mTLS mechanism may require a platform decision | High | Deny-first policies and TLS; no production data | Security | Before IS-7 | IS-6/IS-7 |
| Production-scale corpus is not yet available | Medium | Synthetic/adversarial corpus plus staged limits | Security/performance | Before IS-8 | IS-8 |
| General connector/CDC ingestion is excluded | Low | Separate architecture plan | Product | Unscheduled | Future plan |
| RA-1: no retro rescan of earlier clean verdicts, and documents scanned while the YARA runner was off stay unrescanned | Medium | Synthetic content only until IS-8; the YARA off switch is Git-only and only the owner merges a change to it (D108), so every off period is listed in Git; quarantine rescan (D39) unchanged | Daniel Gessel | First of 2027-01-31, the start of IS-8 or real-tenant admission, or the retro-rescan plan reaching Verified (ledger row O137) | Retro-rescan plan |
| Billing readers of `ingestion.usage.v1` see rounded daily tenant volume, which hints at one hidden upload at the 5-document floor | Low | Rounding, floor, no level breakdown, and Restricted and Executive Only left out of the totals (D109); EG76 | Daniel Gessel | 2027-01-31 (ledger row O136) | IS-4 |
| Usage totals leave out Restricted and Executive Only documents, so billing for those levels needs another source | Low | Nothing is billed from those levels until billing units 87 and 88 decide the source | Daniel Gessel | Before unit 87 is planned | Future plan |
| Custody chain heads (D52 and D105) are not anchored in audit WORM storage (D114) | Medium | Hash-chained records (D52, D105) | Governance | When unit 86 exists | Future plan |
| Journal object lock support, tusd HEAD and PATCH authorization, and whether the ClamAV exceeds-maximum heuristic covers the scan-time limit are `UNCONFIRMED` | Medium | Each blocks its deliverable until settled: object lock before D101, tusd before D55 is designed, the scan-time fixture before D111 | Platform; Client Sync; plan author | Before D101, D55 and D111 respectively | IS-2, IS-3, IS-5 |

## 16. Evidence Manifest

| Evidence | D/EG | Proof class | Commit | Image digest | Target identity | UTC window | Result |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `docs/evidence/ingestion/reuse-matrix.md` | D2/EG1 | static | `82bd653daeb8` | N/A | repository | 2026-10-03 14:17 UTC | Pass |
| `docs/architecture/ingestion-access-model.md` | D96-D98/EG63 | static | `82bd653daeb8` | N/A | repository | 2026-10-03 14:17 UTC | Pass; key mechanism deferred |
| `docs/evidence/ingestion/phase-is-0/audit.md` | D1-D8, D96-D98/EG1-EG8, EG63 | static | `82bd653daeb8` | N/A | repository | 2026-10-03 14:17 UTC | Pass; key mechanism deferred |
| `docs/evidence/ingestion/phase-is-1/` | D9-D17, D99-D100, D104/EG9-EG14, EG64 | integration | Pending | N/A | isolated database/services | Pending | Pending |
| `docs/evidence/ingestion/phase-is-2/` | D18-D29, D101-D102, D113/EG15-EG20, EG65, EG78 | isolated_runtime | Pending | Pending | isolated environment | Pending | Pending |
| `docs/evidence/ingestion/phase-is-3/` | D30-D41, D105, D107, D108, D111/EG21-EG27, EG66, EG69, EG72, EG74, EG75 | isolated_runtime | Pending | Pending | isolated environment | Pending | Pending |
| `docs/evidence/ingestion/phase-is-4/` | D42-D54, D103, D109/EG28-EG34, EG67, EG68, EG70, EG76 | isolated_runtime | Pending | Pending | isolated environment | Pending | Pending |
| `docs/evidence/ingestion/phase-is-5/` | D55-D64, D112/EG35-EG41 | isolated_runtime | Pending | Pending | isolated environment | Pending | Pending |
| `docs/evidence/ingestion/phase-is-6/` | D65-D75, D110/EG42-EG48, EG71, EG77 | isolated_runtime | Pending | Pending | isolated environment | Pending | Pending |
| `docs/evidence/ingestion/phase-is-7/` | D76-D88/EG49-EG55 | live_runtime | Pending | Pending | target cluster | Pending | Pending |
| `docs/evidence/ingestion/closure.md` | D89-D95, D114/EG56-EG62 | live_runtime | Pending | Pending | target cluster | Pending | Pending |
