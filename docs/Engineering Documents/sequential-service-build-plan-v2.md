# Phase IS-1 — Sequential Platform Build and Promotion

## Document Control

| Field | Value |
| --- | --- |
| Status | `APPROVED` (repository owner, 2026-10-07; ledger O42) |
| Owner | Platform Architecture; execution owners assigned per deliverable |
| Created | 2026-10-06 |
| Last revised | 2026-10-07 (Section 8.6 added: Enterprise File Manager gap analysis incorporated; approved, supersedes the 2026-09-20 plan, which moved to `archive/`) |
| Target | Veridex production Kubernetes cluster; exact identity must be captured by D1 |
| Governing decisions | `docs/Engineering Documents/Initial Stages Plan.txt`; `docs/evidence/gate-ledger.md`; `docs/planning-standard.md`; architecture records referenced below |
| Supersedes | `docs/Engineering Documents/archive/sequential-service-build-plan.md` (the historical 2026-09-20 record; body unchanged apart from a superseded banner, moved to `archive/`; ledger O42) |

This revision retains the historical plan's stable unit identifiers 1–102. Units
35–37 remain withdrawn and are never reused. The identifiers are sequencing
references, not maturity claims and not authorization to deploy. The complete
dependency-valid execution order is maintained in
[`sequential-build-unit-sequence-addendum.md`](sequential-build-unit-sequence-addendum.md).

## 1. Objective

Build and promote the Veridex Document Intelligence Platform in a deterministic,
dependency-safe sequence. Each capability advances only through evidence-backed
Specified, Coded, Declared, Reconciled, Running, and Verified states. The phase
ends only when every active unit has satisfied its applicable functional and
failure gates at one tested revision and target identity, rollback has been
rehearsed, and production sign-off is recorded.

## 2. Preconditions and Dependencies

- The repository owner approved this revision on 2026-10-07 (ledger O42) and
  resolves later conflicts through append-only decisions in
  `docs/evidence/gate-ledger.md`.
- D1 establishes the intended Git revision, cluster UID, API identity, node
  inventory, canonical namespaces, and evidence root before live observations.
- SOPS + age is the only Git secret mechanism; bootstrap key custody remains
  outside Git and must be recoverable before secret-consuming workloads proceed.
- The root Argo CD application at `gitops/bootstrap/root-application.yaml` is the
  GitOps reachability root. A manifest outside its reachable tree is not Declared.
- Existing historical evidence remains immutable. Current runtime status is
  Unknown until observed afresh for the target and revision.
- Stateful promotion depends on approved storage, backup, isolated restore, and
  data-consistency contracts. Availability replicas are not backups.
- An earlier deliverable may be implemented while a later deliverable is being
  specified, but no unit may be promoted past an unmet prerequisite.

## 3. Scope

In: D1-D12. Out: unrelated website feature development, replacement of the
approved Kubernetes distribution, a second GitOps controller, certification of
legal compliance, and adoption of optional components without an approved ADR.

### 3.1 In Scope

- The full active sequence represented by stable units 1–34 and 38–102.
- Repository architecture, source, tests, GitOps declarations, live
  reconciliation, workload readiness, functional verification, recovery, and
  controlled external activation.
- Explicit disposition of optional, legacy, and orphaned components.
- Evidence retention and maturity demotion when evidence expires or inputs change.

### 3.2 Out of Scope

- Units 35–37 (Velero), which remain withdrawn by the governing decision.
- Treating the historical source-cluster inventory as current-cluster proof.
- Creating production credentials or approving production release through this
  document alone.
- Silent deletion of historical plans, gate closures, incident records, or unit IDs.

### 3.3 Prohibited Shortcuts

- Do not infer Reconciled, Running, or Verified from repository files, rendered
  manifests, local tests, Argo sync waves, or a previous cluster observation.
- Do not count a placeholder, `.gitkeep`, empty overlay, or generated shell as Coded.
- Do not count an unreachable manifest as Declared.
- Do not equate Argo `Synced` with health, ready EndpointSlices, or correct behavior.
- Do not admit external traffic before authorization, isolation, audit, recovery,
  capacity, and rollback gates pass.
- Do not use replication, serial snapshots, or successful backup creation as a
  substitute for isolated restore proof.
- Do not reuse evidence across a changed commit, plan digest, image digest, target,
  or expired observation window without a reviewed revalidation rule.

## 4. Processes Activated

| Process | Owner | Trigger | Inputs | Outputs | Failure destination | Change |
| --- | --- | --- | --- | --- | --- | --- |
| Baseline and decision lock | Platform Architecture | Approved phase start | Git revision, target credentials, gate ledger | Signed baseline and resolved decisions | Stop; append blocker to gate ledger | `MODIFIED` |
| Continuous integration validation | Platform Engineering/Quality | Pull request opened or updated | Changed source, manifests, schemas, plans, and CI configuration | Applicable lint, unit, schema, policy, secret-residue, render, and provenance results | Block merge; retain failed check output | `MODIFIED` |
| GitOps declaration | Platform Engineering | Capability reaches Coded | Source, manifests, parent path | Reachable immutable desired state | Pull request rejection | `MODIFIED` |
| Argo reconciliation | SRE | Approved merge and target lock | Reachable application, target revision | Application sync/health observation | Roll back Git revision; incident on unsafe drift | `VERIFIED` |
| Runtime promotion | SRE and service owner | Reconciled state proven | Workloads, Services, policies, dependencies | Available workloads and ready EndpointSlices | Disable route/consumer; rollback or forward repair | `MODIFIED` |
| Functional and failure verification | Quality and service owner | Running state proven | Test fixtures, target identity, immutable inputs | Retained verdict and raw evidence | Demote maturity; defect backlog | `MODIFIED` |
| Stateful recovery drill | Data/SRE | Backup artifact retained | Backup, keys, isolated target, runbook | Timed restore and integrity result | Quarantine artifact; block promotion | `MODIFIED` |
| External activation | Security and SRE | All prerequisite gates pass | Route, auth, rate limits, recovery evidence | Incrementally exposed service | Route disablement and incident response | `MODIFIED` |
| Production sign-off | Accountable owners | D1-D11 accepted | Evidence manifest and residual-risk decisions | Signed production decision | Remain non-production | `MODIFIED` |

## 5. Invariants

1. Git is the desired-state authority after documented bootstrap exceptions.
2. One resource has exactly one active reconciler and one accountable owner.
3. Tenant identity is derived from authenticated context and enforced at every store.
4. Authorization and safety controls fail closed; probes do not create restart storms.
5. Durable side effects use stable tenant-scoped IDs, transactional boundaries,
   idempotent consumers, and reconciliation for ambiguous external acknowledgements.
6. Stateful changes use expand/migrate/contract and preserve forward-repair options.
7. Secrets and tenant data never enter Git, command transcripts, or public evidence.
8. Backup claims require independent retention and an isolated restore test.
9. Evidence is append-only, content-addressed, scoped to target and immutable inputs,
   and states its proof class and limitations.
10. Maturity is cumulative; invalid or stale evidence demotes a capability to the
    highest state that remains proven.
11. External routes and production consumers remain disabled until their complete
    dependency closure is Verified.
12. A failed build or rollback preserves custody, audit continuity, replay safety,
    and the ability to retry without duplicate material effects.

## 6. Deliverables

| ID | Deliverable | Type | Owner | Repository path | Depends on |
| --- | --- | --- | --- | --- | --- |
| D1 | Units 1–2: target baseline, architecture reconciliation, ledger authority, canonical namespaces, capacity and optional-component decisions | contract/evidence | Platform Architecture | `docs/evidence/`; `docs/architecture/` | None |
| D2 | Units 3–12: Argo ownership, namespaces, RBAC, Cilium/DNS/node identity, Longhorn, and recovery-safe cluster substrate | manifest/runbook/evidence | Platform/SRE | `ansible/`; `gitops/bootstrap/`; `gitops/infrastructure/`; `kubernetes/cluster/`; `kubernetes/infrastructure/` | D1 |
| D3 | Units 13–23: certificates, SOPS + age, ingress, policy integrations, KEDA, and explicit ADRs for Reflector/Vault/Vaultwarden/CrowdSec/Headlamp | contract/manifest/test | Security/Platform | `docs/security/`; `gitops/infrastructure/`; `kubernetes/infrastructure/` | D2 |
| D4 | Units 24–34: audit, Loki, immutable transport, VictoriaMetrics stack, alerting, dashboards, and resource metrics | manifest/test/evidence | Observability/SRE | `gitops/infrastructure/monitoring/`; `kubernetes/infrastructure/monitoring/`; `docs/operations/` | D2, D3 |
| D5 | Units 38–50: CNPG, migrations, MinIO, NATS, Redis, Temporal, search stores, graph store, and optional model runtime with native backup contracts | contract/code/manifest/test | Data Platform/SRE | `gitops/platform/`; `kubernetes/platform/`; `gitops/vendor/` | D2, D3, D4 |
| D6 | Units 51–54: Auth Service, delayed ForwardAuth activation, transactional outbox, and one relay ownership contract | code/manifest/test | Identity/Application Platform | `services/auth-service/`; `kubernetes/applications/auth-service/`; `gitops/applications/auth-service.yaml` | D5 |
| D7 | Units 55–68: safe intake, malware scanning, file/preview/sync/notification/OCR/NLP/embedding/ranking services, workers, reconciliation, and legacy disposition | architecture/code/manifest/test | Document Processing | `services/`; `kubernetes/applications/`; `schemas/` | D5, D6 |
| D8 | Units 69–78: processing authorization, governance, metadata, policy, rules, and human-review gates | architecture/code/manifest/test | Governance | `services/`; `gitops/applications/`; `schemas/` | D6, D7 |
| D9 | Units 79–85 and 94–96: authorized search, gateway, LiteLLM, RAG, prompt-injection detection, output moderation, and PII redaction | architecture/code/manifest/test | Search/AI Safety | `services/`; `gitops/applications/`; `schemas/` | D5, D6, D8 |
| D10 | Units 86–93: WORM completion, webhooks, billing, RLHF/drift, cross-store backup/restore, and deletion/hold reconciliation | code/manifest/runbook/test | Compliance/Operations | `services/`; `docs/runbooks/`; `docs/evidence/` | D4, D5, D7, D8, D9 |
| D11 | Units 97–101: measured scaling, guarded external routes, end-to-end workflow, and reviewed orphan dispositions | manifest/test/evidence | SRE/Quality | `kubernetes/`; `gitops/`; `docs/evidence/` | D10 |
| D12 | Unit 102: full closure review, signed residual-risk acceptance, complete evidence manifest, and production decision | evidence | Platform Architecture/SRE/Security/Compliance | `docs/evidence/` | D1-D11 |

## 7. Capability Maturity

Every material capability is evaluated against all six cumulative states:

- **Specified:** present in the architecture.
- **Coded:** substantive source exists.
- **Declared:** GitOps manifests exist and are reachable from a parent application.
- **Reconciled:** an Argo CD `Application` exists in the target cluster.
- **Running:** desired workloads are available and Services have ready EndpointSlices.
- **Verified:** the unit-specific functional and failure tests pass with retained evidence.

The table is a repository-only baseline observed on 2026-10-06. `Unknown` is
deliberate for live states. `Partial` means some capabilities in the row have
evidence at that state and the row may not be promoted as a whole.

Row-level `Partial` is permitted only as a compact progress summary during active
development. Exit Gates are evaluated at unit level: one failed, stale, missing,
or unverified mandatory unit blocks the deliverable's gate. Aggregation must not
hide a lower maturity state, and the row's effective maturity is the lowest state
proved by every mandatory capability in its scope.

### 7.1 Specified

Architecture and historical sequencing exist for all active units, but unresolved
ADRs and unit-level acceptance details in D1 remain mandatory.

### 7.2 Coded

Substantive automation, infrastructure manifests, the website, Auth Service
(`services/auth-service`), the NATS JetStream declarations service
(`services/nats-jetstream`), the Temporal worker (`services/temporal-worker`), and
the outbox library (`packages/go/outbox`) exist. No file-manager, ingestion,
preview, sync, notification, OCR, NLP, embedding, ranking, search, or metadata
service source exists; those capabilities remain Not yet coded.

### 7.3 Declared

The root recursively reaches GitOps Applications for existing infrastructure,
CNPG, MinIO, NATS, Redis, Temporal, Auth Service, and the website. Empty directories
and `.gitkeep` files do not establish declaration.

### 7.4 Reconciled

Unknown until a target-scoped Argo inventory records application name, revision,
sync and health status, target UID, and UTC observation time.

### 7.5 Running

Unknown until workload availability, successful Jobs, probes, required dependency
reachability, and ready EndpointSlices for each traffic-bearing Service are retained.

### 7.6 Verified

Unknown until unit-specific functional, isolation, recovery, security, and failure
tests pass against the tested revision and immutable runtime inputs.

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required state | Evidence |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- | --- |
| Decisions and cluster substrate (1–12) | Yes | Partial | Partial | Unknown | Unknown | Unknown | `Verified` | Historical plan; `ansible/`; `gitops/bootstrap/`; fresh D1 evidence required |
| Security, secrets, ingress and controls (13–23) | Yes | Partial | Partial | Unknown | Unknown | Unknown | `Verified` | `docs/security/`; `gitops/infrastructure/`; ADR gaps remain |
| Observability and audit (24–34) | Yes | Partial | Partial | Unknown | Unknown | Unknown | `Verified` | Monitoring declarations exist; live collection not assessed |
| Stateful data and messaging (38–50) | Yes | Partial | Partial | Unknown | Unknown | Unknown | `Verified` | CNPG, MinIO, NATS, Redis and Temporal declarations exist; other stores incomplete |
| Identity and event contracts (51–54) | Yes | Partial | Partial | Unknown | Unknown | Unknown | `Verified` | Auth source and declaration exist; relay/outbox closure not established |
| Intake and document processing (55–68) | Yes | No | No | Unknown | Unknown | Unknown | `Verified` | Source exists only for the Temporal worker (unit 66, `services/temporal-worker`); no other unit in 55–68 has substantive service source |
| Authorization, governance and HITL (69–78) | Yes | No | No | Unknown | Unknown | Unknown | `Verified` | Placeholder GitOps paths do not qualify |
| Search, RAG and AI safety (79–85, 94–96) | Yes | No | No | Unknown | Unknown | Unknown | `Verified` | Architecture/plan records only |
| Compliance and operational services (86–93) | Yes | No | No | Unknown | Unknown | Unknown | `Verified` | Runbook/evidence work exists; service capability not established |
| Scaling, exposure and closure (97–102) | Yes | Partial | Partial | Unknown | Unknown | Unknown | `Verified` | Existing safeguards are partial; production closure not established |

## 8. Technical Detail

### 8.1 Architecture and Ownership

The sequence is strict at promotion boundaries:

1. D1 locks facts and decisions.
2. D2 establishes the reconciler and cluster substrate without depending on
   application-layer services.
3. D3 establishes secrets, certificates, ingress foundations, and security controls.
4. D4 makes later behavior observable and auditable.
5. D5 establishes durable stores, messaging, workflows, and tested recovery.
6. D6 establishes identity and reliable event publication.
7. D7 builds intake and deterministic processing behind disabled routes/consumers.
8. D8 establishes authorization, governance, policy, and mandatory human review.
9. D9 builds retrieval and generation only after authorization and safety boundaries.
10. D10 closes audit, backup, deletion, commercial, and operational workflows.
11. D11 proves capacity and activates exposure one service at a time.
12. D12 reviews every active predecessor; it cannot repair or waive missing evidence.

Within a deliverable, the original numeric unit order is retained except where an
explicit prerequisite requires otherwise. In particular: unit 15 precedes 13–14;
unit 42 precedes 25–26 and 38; units 56, 70, and 78 precede admission by 55;
units 94 and 96 precede 84; unit 95 precedes 85; unit 92 precedes 98. Unit 102
depends on every active unit. This ordering is a build constraint, not an Argo
sync-wave substitute; child readiness requires explicit verdict barriers.

```mermaid
flowchart TD
    D1["D1 Baseline and decisions"] --> D2["D2 Cluster substrate"]
    D2 --> D3["D3 Security and ingress"]
    D2 --> D4["D4 Observability and audit"]
    D3 --> D4
    D2 --> D5["D5 Data and messaging"]
    D3 --> D5
    D4 --> D5
    D5 --> D6["D6 Identity and events"]
    D5 --> D7["D7 Intake and processing"]
    D6 --> D7
    D6 --> D8["D8 Governance and HITL"]
    D7 --> D8
    D5 --> D9["D9 Search, RAG and AI safety"]
    D6 --> D9
    D8 --> D9
    D4 --> D10["D10 Compliance and operations"]
    D5 --> D10
    D7 --> D10
    D8 --> D10
    D9 --> D10
    D10 --> D11["D11 Scaling and exposure"]
    D1 --> D12["D12 Production closure"]
    D2 --> D12
    D3 --> D12
    D4 --> D12
    D5 --> D12
    D6 --> D12
    D7 --> D12
    D8 --> D12
    D9 --> D12
    D10 --> D12
    D11 --> D12
```

Ownership boundaries must be recorded in architecture decisions. Optional
Reflector, Vault, Vaultwarden, CrowdSec, Headlamp, Qdrant, Meilisearch, Memgraph,
and Ollama capabilities are adopted only by ADR; otherwise a superseding ledger
revision records their disposition without reusing identifiers.

Sidecars are not a default application pattern. Every per-pod sidecar must have a
named owner, a resource budget, lifecycle and failure semantics, observability,
upgrade compatibility, and an ADR or governing decision showing why a shared
service, application library, Cilium policy/encryption, or node-level agent is not
sufficient. Existing approved mechanisms—including the Argo KSOPS plugin, CNPG
Barman Cloud integration, the etcd B2 uploader, and a selected ClamAV topology—are
evaluated on those criteria rather than prohibited categorically. Network policy or
node encryption must not be represented as workload identity or application mTLS
unless the authenticated endpoint behavior is separately implemented and tested.

### 8.2 State and Data Model

PostgreSQL is authoritative for transactional metadata unless a unit-specific ADR
states otherwise. Objects use immutable tenant-scoped identifiers and versioned
metadata. Search/vector/graph stores are derived and rebuildable from an explicit
watermark. Object storage retains version, custody, malware state, legal-hold, and
deletion state. Restore processing applies retained tombstones before routes or
consumers reopen.

Cross-store recovery defines a write fence or durable event watermark, snapshot
boundaries, replay retention, and restart-safe leases. Serial snapshots do not
claim point-in-time consistency. Temporal recovery covers persistence and visibility
stores, schemas/configuration, and compatible worker versions; history export alone
does not establish server recovery.

### 8.3 API and Event Contracts

OpenAPI and event schemas are versioned under source control. Breaking changes use
parallel versions or expand/migrate/contract. Events carry stable event ID, tenant,
aggregate/version, causation/correlation, schema version, and trace context. Consumers
reject missing tenant identity, deduplicate transactionally, and expose replay/DLQ
operations. Generated clients and schema compatibility tests are retained as evidence.

### 8.4 Transactions, Idempotency, and Ordering

Database change plus event intent uses a transactional outbox. Publish-before-mark
duplicates and mark-before-publish loss are tested. Consumer effects use unique
tenant-scoped event keys. External effects use provider idempotency keys or explicit
reconciliation. Migration jobs use locks and version/checksum records. Workflow
activities are replay-safe and versioned; retries never bypass authorization or HITL.

### 8.5 Runtime and Capacity Model

Resource requests, limits, disruption budgets, topology, storage headroom, queue
depth, worker concurrency, and rate limits are DOCUMENTED before Running. Initial
values are ASSUMED until measured. HPA/KEDA activation waits for trustworthy metrics,
load tests, stabilization behavior, and maximum-cost controls. RPO of one hour and
full-platform RTO of thirty minutes remain objectives until measured for stated data
volume, failure scope, and degraded capacity.

Material status claims in implementation records must be labeled `VERIFIED`,
`DOCUMENTED`, `ASSUMED`, or `UNKNOWN`.

### 8.6 Enterprise File Manager Capability Integration

Input: `K3s-HA/eng-design/Enterprise File Manager - Platform Gap Analysis & <!-- provider-drift-ok: historical source platform reference -->
Integration Plan.md` (DOC-INTEL-FILEMGR-GAP-001 v1.0, 2026-07-03), a read-only
reference. It is `DOCUMENTED` input, not current-cluster proof.

**Basis and corrections.** The source analysed the earlier Hetzner K3s-HA platform <!-- provider-drift-ok: historical source platform reference -->
with a phase 0–7 numbering. Its "Built/Running" statuses, 40–50% coverage
estimates, node capacity, OpenTofu/Terraform, Velero, and CPX32 statements do not
transfer to this target and are `UNKNOWN` here. Its capability gaps are adopted as
requirements only. Repository evidence (`VERIFIED`, 2026-10-07, `origin/main` at
`23e733d59`): `services/` holds `auth-service`, `nats-jetstream`, and
`temporal-worker`, and `packages/go/outbox` holds the outbox library. None of them
implements a file-manager, preview, sync, notification, OCR, search, or metadata
capability, so every file-manager capability below, except the auth items, is Not
yet coded. `auth-service` source already contains password reset, TOTP/WebAuthn
MFA, SSO, SCIM, API-key, session, and group handlers (`admin_group.go`); their
live state is `UNKNOWN` until D6 evidence exists, and group-based ACL integration
is not verified.

**Decision.** The owner chose the source's Option A (evolve the platform, no
parallel file manager, no fork) on 2026-10-07; it is ledger decision O41. No new unit, deliverable, or gate is created; unit
IDs are stable and the file-manager scope is carried by existing units.

| Source gap | Capability | Owning unit (stable ID) | Deliverable / gate |
| --- | --- | --- | --- |
| F1–F3, F7 | Rename, move, copy, soft delete, restore, folder hierarchy, ZIP download | 57 File Manager | D7 / EG7 |
| F6, F21 | Preview (browser-native first; Office rendering only by ADR) | 58 Preview Service | D7 / EG7 |
| F5 | Resumable (TUS) upload | 59 Client Sync Service, 55 Ingestion Service | D7 / EG7 |
| F12, F13, F27 | Persisted notifications, activity feed, email dispatch | 60 Notification Service | D7 / EG7 |
| F10, F11, F23, F25 | Tags, metadata, favorites, comments, locking | 75 Metadata Service (owner to confirm) | D8 / EG8 |
| F9 | Search API (filters, content, saved searches) | 79 Search Service, 80 Search Gateway | D9 / EG9 |
| F8 | Share links (expiry, password, download limit, revoke) | 57 File Manager; external exposure gated by 98 | D7, D11 / EG7, EG11 |
| F15–F17, F19, F20 | Password reset, MFA, OIDC, groups, API-key self-service | 51 Auth Service (already in source; groups open) | D6 / EG6 |
| F18 | SAML | 51 Auth Service for supported behavior only (archived plan unit 51); no new SAML build without a federation ADR | D6 / EG6 |
| F4, F14, F29 | File browser, dashboard, admin dashboard frontend | No unit; not in the 1–102 sequence | Unassigned |
| F24 | Duplicate detection | 57 File Manager (archived plan unit 57) | D7 / EG7 |
| F26 | Compress/extract | No unit scope; deferred | None |
| F28 | File-event webhooks | 87 Webhook Delivery Service (archived plan unit 87) | D10 / EG10 |
| F22, F31–F33 | Video transcoding, AI analysis, copilot, automation | AI analysis is D9; the rest are out of scope | D9 / EG9 |

**Rules carried over from this plan.**

- Every new endpoint needs a user story, tenant-scoped authorization, and an
  adversarial cross-tenant test before it counts as Coded.
- Rename, move, copy, delete, and restore change PostgreSQL and object state
  together: use the transactional outbox and idempotent, tenant-scoped keys;
  assert no orphaned objects, and verify checksums on moved and copied objects.
- Share links are a new unauthenticated entry point. They stay disabled until
  EG6 authorization tests and the unit 98 external-route gate pass. Tokens are
  stored hashed, scoped to one tenant and object, and revocable.
- Search is derived data: Meilisearch (and Qdrant/Memgraph) adoption needs an ADR
  (Section 8.1) and rebuild-from-watermark proof; the source's Decisions 1–5
  (folder model, preview strategy, search engine, share layer, MFA/Keycloak) are
  open ADR inputs, not adopted choices.
- The source's wave order and 14–18 week estimate are discarded. Sequencing
  follows D6 → D7 → D8 → D9 with the existing gates; durations are `ASSUMED`.

**Open items for the owner.** (1) Assign a unit or decision for the file-browser
and dashboard frontend (F4, F14, F29) and decide whether compress/extract (F26)
stays deferred; the plan cannot add units. (2) Confirm unit 75 as owner of
tags/metadata/favorites/comments/locking.

## 9. Failure Model

| Failure | Durable state | Caller result | Retry/recovery owner | Reconciliation | Alert threshold |
| --- | --- | --- | --- | --- | --- |
| Wrong target or revision | No mutation; failed evidence run retained | Build blocked | Platform Architecture | Re-capture D1 | Immediate |
| Argo render/sync failure | Last accepted Git state remains authority | Promotion blocked | Platform/SRE | Correct Git or revert revision | One failed promotion |
| Dependency unavailable | Request rejected or durable work remains pending | Bounded retry or 503 | Service owner | Backoff, circuit breaker, DLQ/replay | SLO burn or queue-age limit |
| Authorization/policy unavailable | No privileged effect | Deny/503; never allow | Security/service owner | Restore policy dependency and replay safe work | Immediate for bypass attempt |
| Duplicate or ambiguous event acknowledgement | Outbox and dedup state retained | Accepted/pending without duplicate effect | Application Platform | Provider/internal reconciliation | Any duplicate material effect |
| Stateful node/store loss | Authoritative log/object versions retained | Service unavailable or degraded | Data Platform/SRE | Failover, isolated restore, replay from watermark | RPO/RTO objective threatened |
| Partial cross-store restore | Target remains isolated | No external traffic | Data Platform | Apply tombstones, rebuild derived stores, verify watermark | Immediate |
| Evidence missing, stale, or tampered | Historical evidence retained; current verdict invalid | Maturity demoted | Evidence owner | Re-run on trusted collector | Immediate |
| External activation regression | Durable work preserved; route disabled | 503 or maintenance response | SRE | Disable route/consumer, rollback or forward repair | Error/SLO threshold or security event |

## 10. Observability and SLOs

| SLI | SLO/threshold | Measurement | Alert | Dashboard |
| --- | --- | --- | --- | --- |
| GitOps reconciliation | All promoted Applications Synced and Healthy at intended revision | Argo application metrics and retained inventory | Any drift beyond approved window | Platform/GitOps |
| Workload availability | Desired replicas available; required EndpointSlices ready | kube-state metrics and API evidence | Availability below desired beyond rollout window | Platform/workloads |
| API success and latency | Unit-specific target; no target invented here | RED metrics by route/tenant class | Multi-window burn-rate rule | Service SLO |
| Queue/workflow delay | Unit-specific maximum age and DLQ zero-growth target | NATS/Temporal queue and workflow metrics | Oldest-work age or DLQ growth | Processing/workflows |
| Authorization/isolation | Zero unauthorized successful access | Deny/audit counters plus negative probes | Any confirmed bypass | Security |
| Backup freshness | Within documented RPO objective | Native backup timestamps and integrity results | Age approaches/exceeds objective | Recovery |
| Restore duration/correctness | Within documented RTO objective and all integrity checks pass | Isolated drill evidence | Any failed check or objective breach | Recovery |
| Evidence freshness | Every active verdict within its declared window | Evidence index | Missing/expired/tampered verdict | Release readiness |

Exact service SLOs and alert thresholds are deliverables of their owning unit and
must be approved before external activation; absence of a threshold blocks Verified.

## 11. Security and Privacy

- Authentication and authorization: Auth Service issues and verifies identities;
  deny-wins policy, token expiry/revocation, trusted-proxy boundaries, and negative
  tests are mandatory before ForwardAuth activation.
- Tenant isolation: FORCE RLS/non-owner database credentials, tenant-prefixed object
  access, store filters, cache-key isolation, and adversarial cross-tenant tests.
- Network/workload identity: default deny, explicit dependency allowlists, restricted
  Pod Security, least-privilege service accounts, and tested probe/DNS exceptions.
- Secrets/encryption: SOPS + age in Git, scoped runtime identities, rotation and
  independently rehearsed recovery; plaintext is prohibited from evidence.
- Data/PII: classification, redaction before unauthorized logging/model providers,
  retention, legal hold, deletion tombstones, and restore-aware deletion reconciliation.
- Abuse controls: request/body/token limits, malware scanning, rate limits, provider
  spend caps, prompt-injection defenses, and output moderation.
- Audit/custody: append-only sequence-aware events, anchored checkpoints, gap
  detection, safe audit levels, custody transitions, and independent retention.

## 12. Migration and Compatibility

- Current-to-target transition: inventory current owners, introduce the target owner
  with pruning disabled where required, prove exactly one active reconciler, then
  retire the former owner through reviewed Git history.
- Database evolution: expand schema, deploy compatible readers/writers, backfill and
  reconcile, then contract only after rollback and retention windows expire.
- Mixed-version behavior: each service records supported API, event, database,
  workflow, chart/operator, CRD, and backup-plugin combinations.
- API/event compatibility: compatibility tests and consumer inventory precede removal.
- Backfill and reconciliation: resumable cursors, deterministic batches, stable keys,
  progress metrics, repair audit records, and safe reruns.
- Cutover and point of no return: external routes/consumers remain disabled until
  evidence passes; irreversible migration requires backup plus isolated restore and
  an explicit accountable-owner decision.

## 13. Exit Gates

| ID | Assertion | Method/command | Proof class | Pass threshold | Evidence |
| --- | --- | --- | --- | --- | --- |
| EG1 | Target and architecture decisions are complete and internally consistent | Review target capture, gate ledger, ADRs, dependency graph | static | All required fields decided; no unresolved ordering conflict | D1 |
| EG2 | Cluster substrate is reproducible, reachable through GitOps, recoverable, and failure-tested | Render/lint; Argo inventory; CNI/DNS/storage/failover probes | live_runtime | All units 3–12 Verified at one target/revision | D2 |
| EG3 | Secret, certificate, ingress, and security foundations fail safely and recover | Decryption recovery, issuance renewal, policy and ingress negative tests | live_runtime | All adopted units 13–23 Verified; ADRs close optional units | D3 |
| EG4 | Audit and observability detect controlled failures without unexplained gaps | Inject alert/log/audit cases; query retained metrics/logs and delivery evidence | live_runtime | Units 24–34 Verified; controlled alerts delivered and recovered | D4 |
| EG5 | Data and messaging survive failure and isolated restore within documented objectives | Native backup/PITR/snapshot, failover, replay and compatibility drills | live_runtime | Units 38–50 Verified; no replication-only backup claim | D5 |
| EG6 | Identity and event publication are tenant-safe and idempotent | Auth negative tests, RLS tests, outbox crash-window and duplicate-delivery tests | integration | Units 51–54 Verified; ForwardAuth remains gated until runtime proof | D6 |
| EG7 | Intake and processing reject unsafe work and resume without duplicate effects | Clean/infected/malformed fixtures, worker loss, replay, isolation and reconciliation tests | integration | Units 55–68 Verified; admission fails closed | D7 |
| EG8 | Governance and human-review rules cannot be bypassed | Policy outage, concurrency, escalation, timeout, mode and mandatory-gate tests | integration | Units 69–78 Verified | D8 |
| EG9 | Search/RAG preserve authorization, citations, safety, privacy and degraded behavior | Cross-tenant, injection, PII, moderation, provider outage and citation tests | integration | Units 79–85 and 94–96 Verified | D9 |
| EG10 | Audit retention, operational workflows, backup/restore and deletion are coherent | Gap/truncation, webhook/billing idempotency, full restore and deletion-after-restore tests | live_runtime | Units 86–93 Verified; recovery objectives measured | D10 |
| EG11 | Capacity is measured and external exposure is reversible | Load/scale tests, one-route-at-a-time probes, full workflow, orphan-reference scan | live_runtime | Units 97–101 Verified; rollback rehearsal passes | D11 |
| EG12 | Production closure is complete and authorized | Independent evidence-manifest review and signatures | live_runtime | D1-D11 accepted; no active unit below Verified; risks authorized | D12 |

All gates are mandatory. Static, unit, or integration proof may advance earlier
states but cannot establish live Reconciled, Running, or Verified where live-runtime
behavior is material.

## 14. Rollback

### 14.1 Triggers and Authority

Security bypass, tenant leakage, custody loss, corrupt migration, unmet availability,
unbounded duplicate effects, failed recovery, unexplained evidence drift, or SLO burn
triggers rollback or route/consumer disablement. SRE may perform emergency containment;
the service owner and Platform Architecture authorize steady-state rollback/repair.

### 14.2 Application and GitOps Reversal

Disable the affected external route and consumers first. Revert to the last accepted
Git revision through normal review, observe Argo convergence, and retain both failed
and recovery evidence. Do not imperatively patch desired state except under the
documented break-glass procedure; reconcile any break-glass change back into Git.

### 14.3 Database and Data Handling

Prefer forward repair for unsafe down migrations. Keep expanded schemas through the
compatibility window. Before irreversible change, retain and verify native backups.
Restore into isolation, use a distinct archive identity, reconcile the event watermark,
apply deletion tombstones, and rebuild derived stores before exposure.

### 14.4 Event, Workflow, and Object Handling

Pause admission without deleting durable work. Drain or fence publishers/consumers at
a recorded watermark. Preserve outbox, broker, workflow, object versions, DLQs, and
idempotency records. Resume only compatible workers and reconcile ambiguous effects.

### 14.5 Rollback Verification

Prove the previous revision is reconciled and Running; routes enforce authentication;
tenant isolation and negative tests pass; queues/workflows make safe progress; no
duplicate material effect occurred; audit sequence continuity holds; and restored data
matches the recorded watermark. Retain timing, commands, target identity, and limits.

## 15. Residual Risks and Deferred Work

| Risk/work | Severity | Temporary control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |
| Live cluster state was not inspected for this revision | Critical | All live maturity remains Unknown; no production claim | SRE | Before EG2 | IS-1 |
| Most planned application services have no substantive source | Critical | Keep routes and consumers absent; sequence coding through D7-D10 | Application owners | Before EG7-EG10 | IS-1 |
| Optional component adoption/disposition is incomplete | High | Require ADR; no placeholder counts as implementation | Platform Architecture | Before affected gate | IS-1 |
| Cross-store consistency protocol is not yet proven | Critical | No full-platform recovery claim; isolated drills only | Data Platform | Before EG10 | IS-1 |
| Evidence hashes do not authenticate collectors | High | Trusted runner, signed attestation, restricted append-only storage | Security/SRE | Before EG12 | IS-1 |
| RPO/RTO values are objectives, not measurements | High | No SLO claim; retain drill volume, scope and duration | SRE/Data Platform | Before EG10 | IS-1 |
| Unit-to-gate ownership differs across historical ledgers | High | D1 produces reviewed crosswalk; historical IDs remain immutable | Platform Architecture | Before EG1 | IS-1 |
| Legal hold/deletion applicability requires counsel | High | Conservative retention and no compliance certification | Compliance | Before EG10 | IS-1 |
| File-manager frontend, SAML, and F24/F26/F28 have no owning unit (Section 8.6) | Medium | Not built; recorded as unassigned, no placeholder | Platform Architecture | Before EG7 | IS-1 |

## 16. Evidence Manifest

Evidence paths below are required destinations, not claims that evidence already
exists. Each manifest entry must identify the plan revision, tested commit, immutable
image digest where applicable, target identity, UTC interval, commands, proof class,
result, and limitations.

Trusted automated collection is preferred for repeatable observations and should
run in the existing CI/CD or cluster automation path where practical. Automation
does not by itself authenticate a claim: collectors must be pinned, least-privileged,
identified, and bound to immutable inputs, with signed attestations when available.
Manually collected recovery, incident, or break-glass evidence is permitted only
when it records the operator, commands, target, UTC window, raw outputs, corrections,
limitations, independent review, and content digests. All evidence follows the same
append-only retention and redaction requirements regardless of collection method.

| Evidence | D/EG | Proof class | Commit | Image digest | Target identity | UTC window | Result |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `docs/evidence/sequential-build/is-1/eg-01/manifest.json` | D1 / EG1 | static | Pending | N/A | Pending D1 | Pending | `PARTIAL` |
| `docs/evidence/sequential-build/is-1/eg-02/manifest.json` | D2 / EG2 | live_runtime | Pending | Pending | Pending D1 | Pending | `PARTIAL` |
| `docs/evidence/sequential-build/is-1/eg-03/manifest.json` | D3 / EG3 | live_runtime | Pending | Pending | Pending D1 | Pending | `PARTIAL` |
| `docs/evidence/sequential-build/is-1/eg-04/manifest.json` | D4 / EG4 | live_runtime | Pending | Pending | Pending D1 | Pending | `PARTIAL` |
| `docs/evidence/sequential-build/is-1/eg-05/manifest.json` | D5 / EG5 | live_runtime | Pending | Pending | Pending D1 | Pending | `PARTIAL` |
| `docs/evidence/sequential-build/is-1/eg-06/manifest.json` | D6 / EG6 | integration | Pending | Pending | Pending D1 | Pending | `PARTIAL` |
| `docs/evidence/sequential-build/is-1/eg-07/manifest.json` | D7 / EG7 | integration | Pending | Pending | Pending D1 | Pending | `PARTIAL` |
| `docs/evidence/sequential-build/is-1/eg-08/manifest.json` | D8 / EG8 | integration | Pending | Pending | Pending D1 | Pending | `PARTIAL` |
| `docs/evidence/sequential-build/is-1/eg-09/manifest.json` | D9 / EG9 | integration | Pending | Pending | Pending D1 | Pending | `PARTIAL` |
| `docs/evidence/sequential-build/is-1/eg-10/manifest.json` | D10 / EG10 | live_runtime | Pending | Pending | Pending D1 | Pending | `PARTIAL` |
| `docs/evidence/sequential-build/is-1/eg-11/manifest.json` | D11 / EG11 | live_runtime | Pending | Pending | Pending D1 | Pending | `PARTIAL` |
| `docs/evidence/sequential-build/is-1/eg-12/manifest.json` | D12 / EG12 | live_runtime | Pending | Pending | Pending D1 | Pending | `PARTIAL` |

Evidence must be immutable or content-addressed, contain no secrets or tenant data,
and state its limitations. `PARTIAL` entries above describe an unexecuted plan and
must never be interpreted as gate passage.
