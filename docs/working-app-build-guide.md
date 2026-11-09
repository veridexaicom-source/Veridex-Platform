# Working App Build Guide

| Field | Value |
| --- | --- |
| Status | `INFORMATIONAL` (non-authoritative index) |
| Purpose | One reading order for building the working application: where the build stands, how the design fits together, what to build next and in what order, and what to check. It points to the records that govern and creates none of its own. |
| Supersedes | Nothing |
| Maintainer | Platform Architecture, as owner of the governing build plan. This is a convenience assignment, not a ledger decision. |
| Created | 2026-10-18 |
| Facts read at | `origin/main` at `062933a8` (2026-10-18). Repository facts were read from files at that revision. The live cluster was not observed. |
| Authority | None. See the disclaimer below. |

**Disclaimer.** This guide does not approve, authorize, build, promote, close or
waive anything. It changes no maturity state, unit sequence, gate, ledger
decision or contract rule. The status of a unit comes only from its packet,
status record or closure record (`plan-and-phase-standard.md`, Section 2). When
this guide and a record it links to disagree, the record wins and this guide has
a defect: fix the guide. For precedence between rules, read
[`AGENTS.md`](../AGENTS.md) Section 0; it is not restated here. Decisions are
linked, never copied ([artifact authority](governance/artifact-authority.md)).

**Evidence labels** follow `AGENTS.md` Section 1. Here `VERIFIED` means read or
counted in a repository file at the base revision (or read through a read-only
GitHub API call on 2026-10-18); it is never a statement about the live cluster.
`DOCUMENTED` means a repository document says so and this guide did not re-check
it. Live cluster state is `UNKNOWN` unless a dated record is cited. Appendix B
lists the commands that reproduce each count.

## How to use this guide

| Role | Read first | Produces |
| --- | --- | --- |
| Planner | Sections 2, 4 and 5 | A packet from the canonical scaffold (`plan-and-phase-standard.md`, Section 12) |
| Builder | Sections 6.1, 4 (the unit's row) and the unit's packet | Code, tests and evidence for one unit or deliverable |
| Reviewer / Verifier | Sections 6.2 to 6.5 and 7 | An independent review of the exact candidate; never the author |
| Owner | Sections 2.6 and 6.3 | Typed authorizations, ledger rows, approvals, merges and closures |

Roles are repository roles, not vendors ([`AGENTS.md`](../AGENTS.md), "Agent
Roles Are Tool-Neutral"). The entry point for building is
[`build-workflow.md`](build-workflow.md): invoke it with exactly one phase or
unit identifier (for example `build-phase Unit 15 from <packet path>`), never a
range. Read Sections 1 to 3 for orientation, Sections 4 to 6 while building, and
Section 7 when auditing.

## 1. Executive Summary

### 1.1 What the platform is

Veridex is a multi-tenant document-intelligence platform. Documents enter
through a guarded intake, are scanned and processed by durable workflows, and
become searchable and reviewable. AI features sit behind authorization and
safety controls. It runs on a five-node K3s cluster at netcup (three
control-plane servers, two agents; `VERIFIED`, `ansible/inventory/production/hosts.yml`),
is reconciled from Git by Argo CD, and uses the approved stack in Section 3.1.
Sources: [`AGENTS.md`](../AGENTS.md) Section 6 and the
[build plan](Engineering%20Documents/sequential-service-build-plan-v2.md)
Sections 1 and 8.1.

### 1.2 Where the build stands

| Measure | Value | Label | Source |
| --- | --- | --- | --- |
| Unit identifiers | 102: 93 active, 2 deferred, 7 withdrawn | `VERIFIED` | [dashboard summary](verification/README.md) |
| Active units by VR-1 historical state | `CLOSED` 10, `IN_PROGRESS` 2 (units 3, 11), `BLOCKED` 1 (unit 51), `NOT_STARTED` 80 | `VERIFIED`, historical | [dashboard](verification/README.md), [registry](verification/units.yaml) |
| Cluster gates (separate ledger) | 36 gates (0 to 35); 20 distinct gates closed (Gate 24 closed twice); last closed Gate 33 on 2026-09-28; last allocated D168 / EG207 | `VERIFIED` | [gate ledger](evidence/gate-ledger.md), Position and Closed gates |
| Decision rows | 77 (O1 to O77); the latest is dated 2026-10-18 | `VERIFIED` | [gate ledger](evidence/gate-ledger.md) |
| Application source in the repository | `services/`: auth-service, nats-jetstream, temporal-worker; `packages/go/`: outbox; `apps/`: site (the public website) | `VERIFIED` | directory listing |
| Not coded | No file-manager, ingestion, preview, sync, notification, OCR, NLP, embedding, ranking, search, metadata or later service source. `kubernetes/applications/{file-manager,frontend,ingestion-service}` and `gitops/platform/{qdrant,meilisearch,memgraph,ollama}` hold only `.gitkeep`. | `VERIFIED` | directory listing |
| Argo CD Applications declared in Git | 28 (declared is not reconciled) | `VERIFIED` | parsed manifests under `gitops/` and `kubernetes/` |
| SOPS-encrypted secret files | 34 | `VERIFIED` | `git ls-files` |
| NATS streams declared | 8, 3 replicas each, 6.06 GiB of an 8 GiB file-store budget | `VERIFIED` | [declarations README](../services/nats-jetstream/declarations/README.md) |
| Site map | 7 surfaces, 8 connections, 60 routes; only the public site is coded | `DOCUMENTED` | [delivery strategy](architecture/site-map-delivery-strategy.md) |
| Open pull requests | 3: #577 (unit 11), #591 (unit 15), #673 (agent-contract plan record) | `VERIFIED` | `gh pr list`, 2026-10-18 |
| Branch protection on `main` | 9 required checks, 0 required approvals, code-owner review off, `enforce_admins` on | `VERIFIED` | GitHub API, 2026-10-18 |
| Live cluster state | `UNKNOWN` in this guide. Latest dated live records: [NATS JetStream drill](evidence/veridex-messaging/nats-jetstream-live-drill-2026-10-06.md) (31 of 31 checks, 2026-10-06), [T1a closure](evidence/t1a/closure.md) (2026-10-06), [Argo CD controller recovery drill](evidence/unit-3/drill-summary-2026-10-09.md) (2026-10-09) | `UNKNOWN` | dated records |

Read the registry rows with care. `NOT_STARTED` means "no VR-1 anchor", which
asserts nothing ([dashboard](verification/README.md), "Historical status"). Units
38 to 50 show `NOT_STARTED` although Gates 13, 14 and 22 to 24 closed real work
for MinIO, CloudNativePG, NATS, Redis and Temporal: the two ledgers were written
separately, and the archived plan's
[crosswalk](Engineering%20Documents/archive/sequential-service-build-plan.md)
(Section 8, historical) says a unit counts as verified only when its owning gate
closed or its own evidence exists. Turning gate evidence into unit-level records
is Phase 0 task P0-8 (Section 4.1).

### 1.3 What the working app consists of

The plan defines done as production sign-off (unit 102). For day-to-day work
this guide uses the nearest documented slice, the site map's W4 exit: "a
tenant-isolated upload-to-document workflow survives retry and restart"
([delivery strategy](architecture/site-map-delivery-strategy.md), Section 9).
That loop needs the layers below; "Today" is the repository state, not a live
claim.

| Layer | What it contains | Today (repository) |
| --- | --- | --- |
| Substrate | K3s, Cilium, CoreDNS, Longhorn, Argo CD, node identity | Source and manifests exist; units 3 and 11 still open |
| Security foundation | SOPS + age, cert-manager, Route 53 DNS-01, Traefik | Source and manifests exist; no unit-level closure records |
| Observability | VictoriaMetrics, vmalert, Alertmanager, Grafana, Loki, Fluent Bit | Manifests exist; no unit-level closure records |
| Data and messaging | CloudNativePG, MinIO, NATS JetStream, Redis, Temporal | Manifests and gate closures exist; optional stores not started |
| Identity and events | auth-service, ForwardAuth, transactional outbox and relay | auth-service and the outbox library coded (the unit 51 status file records a live deployment, 2026-10-05); no ForwardAuth Middleware declared |
| Intake and processing | Ingestion, ClamAV scan, file manager, preview, OCR, workers | Only the Temporal worker is coded |
| Governance and review | Processing authorization, metadata, policy, rules, HITL | Not coded |
| Search and AI | Search, RAG, LiteLLM, safety controls | Not coded |
| Surfaces | Seven frontend bundles | Only the public site is coded |

### 1.4 The near-term critical path

1. **Finish the substrate (Phase 0, Section 4.1).** Exit Gate EG2 needs units 3
   to 12 Verified at one target and revision; units 3 and 11 are the holdouts.
2. **Make the paper trail match the work.** Write the missing unit 51 closure
   record, reconcile packet approvals and the addendum register, and write
   unit-level records for work already closed as cluster gates.
3. **Security foundation (D3).** Unit 15 (SOPS + age) first, then units 13, 14,
   19 and 20 (addendum positions 13 to 17).
4. **Identity and events (D6).** Close unit 51, activate ForwardAuth (unit 52),
   and prove the outbox and relay (units 53, 54). Per ledger row O39, units 53
   and 54 can reach only an integration-class Verified until the first adopter,
   unit 55, re-runs their live checks.
5. **Intake (D7 and D8).** Units 56, 70 and 78 must be Verified before unit 55
   admits anything (addendum, "Ordering constraints represented").
6. **First surfaces.** The browser surface has no recorded owner or source
   location; that decision must precede the first browser task (plan Section
   8.7.7, barrier 8).

### 1.5 Key risks

| Risk | Why it matters | Source |
| --- | --- | --- |
| Live state is unobserved | Every live maturity state is `UNKNOWN`; repository files and local tests cannot prove Reconciled, Running or Verified | [build plan](Engineering%20Documents/sequential-service-build-plan-v2.md), Sections 3.3 and 15 |
| Most services have no source | Among units 55 to 96, only unit 66 (Temporal workers) has substantive source; `services/` still holds three services | [build plan](Engineering%20Documents/sequential-service-build-plan-v2.md) Section 7.2 (baseline 2026-10-06); Section 1.2 |
| Two ledgers disagree | Gate-closed work shows as `NOT_STARTED` at unit level; unit-to-gate ownership differs | Section 1.2; plan Section 15 |
| No full-cluster recovery runbook | `docs/data-plane/backup-dr-runbook.md` does not exist (`VERIFIED`: not in `git ls-files`); RPO 1 h / RTO 30 m are targets, not measurements | [`AGENTS.md`](../AGENTS.md) Sections 2 and 9 |
| Secret-recovery custody is interim | The recovery key sits in a cloud-synced vault with one holder; the owner accepted this in writing | ledger row O46 |
| One human builder | Separation of duties for the protected paths is deferred under O14 until 2027-03-31 or a second trusted human | ledger row O14 |
| Merge gate is CI only | `main` needs 9 passing checks and no approval; code-owner review is off | Section 1.2; Section 6.6 |
| Unowned frontend | Six of seven surfaces have no source; the browser-surface owner and source location are undecided; admin and reviewer network allowlists and non-public hostnames are undecided | [delivery strategy](architecture/site-map-delivery-strategy.md), Sections 3 and 9 (W0) |
| Optional stores need decisions | Qdrant, Meilisearch, Memgraph and Ollama are not on the approved stack; unit 48 gates search | `AGENTS.md` Section 6; plan Section 8.1 |

## 2. Strategy

### 2.1 Governing principles

- **GitOps.** Git is the source of truth. The live cluster is evidence to check
  Git against, never an alternate source. Changes to reconciled resources go
  through Argo CD ([`AGENTS.md`](../AGENTS.md) Section 4).
- **Immutable, Idempotent, Repeatable (IIR).** Permanent changes are
  declarative, version-controlled, repeatable and reversible (`AGENTS.md`
  Section 4; Standard Section 4).
- **Evidence over assertion.** Every material claim is labelled `VERIFIED`,
  `DOCUMENTED`, `ASSUMED` or `UNKNOWN`; documentation never upgrades a claim
  past `DOCUMENTED` (`AGENTS.md` Section 1).
- **Six cumulative maturity states.** `Specified`, `Coded`, `Declared`,
  `Reconciled`, `Running`, `Verified`. Definitions and the rules for `N/A` are in
  Standard Section 5; the exact wording is not repeated here. Do not infer
  Reconciled, Running or live Verified from files or local tests.
- **Promotion invariant.** No unit is promoted past an unmet prerequisite, and
  no production pod starts until its namespace's deny policy and its DNS, probe,
  monitoring, quota, ServiceAccount and RBAC controls have landed as one bundle
  ([build plan](Engineering%20Documents/sequential-service-build-plan-v2.md),
  Section 2; [namespace map](architecture/namespace-map.md), "Promotion
  invariant"). External routes and production consumers stay disabled until their
  whole dependency closure is Verified (plan invariant 11).

### 2.2 The decision ledger and why it governs

[`gate-ledger.md`](evidence/gate-ledger.md) is the single, append-only decision
ledger for the whole repository (row O48). A row binds the operating contract
only when it is merged to `main` under a new ID after the last row, edits no
earlier row, and quotes the owner's own interactive message that names the
decision ([`AGENTS.md`](../AGENTS.md), "Governing Decisions"). Never infer a
decision from code, a merged pull request, a passing test or a chat. To correct
or reverse a decision, append a row that names the prior ID. Use the ledger to
settle "was this decided?" before asking the owner.

### 2.3 Sequencing strategy

- **Order comes from the addendum.** The
  [addendum](Engineering%20Documents/sequential-build-unit-sequence-addendum.md)
  lists 93 active units by execution position. A unit ID is a stable name, not a
  position. Section 4 follows positions.
- **Develop in parallel, promote in order.** Independent units may be developed
  in parallel; promotion evidence must respect every prerequisite and barrier,
  and Argo sync order alone is not evidence that a predecessor is Running or
  Verified (addendum, closing paragraph of "Ordering constraints represented").
- **Barriers that bind the app.**
  - Unit 11 precedes the Cilium, DNS, Argo and storage assumptions tied to node
    identity; unit 15 precedes cert-manager consumers and Route 53 issuer
    material; unit 42 precedes durable Loki and WORM use.
  - Units 56, 70 and 78 precede unit 55; units 94 and 96 precede unit 84; unit
    95 precedes unit 85; unit 92 precedes the unit 98 external-route gate.
  - Unit 56 precedes unit 58 (no Office conversion before the malware scan is
    Verified); units 53 and 54 precede unit 57; unit 75 precedes unit 57 for tags,
    favorites, comments and locks; unit 48 precedes units 79 and 80; unit 61
    precedes unit 79.
  - Share links activate only after units 51 to 54, unit 92 and the unit 98 gate.
  - Unit 102 is terminal and depends on every other active unit.
- **Two ledgers.** Cluster gates 0 to 35 and numbered units 1 to 102 track
  different things. The unit registry is derived from the addendum and anchors;
  closure of work done under a gate must be recorded at unit level before the
  registry can show it (Section 4.1, P0-8).

### 2.4 Risk tiers and the hardening loop

Before recommending a coding step, harden it ([`AGENTS.md`](../AGENTS.md)
Section 14; Standard Section 14). Tier A work, every Section 12 trigger and
every security-controlling path run the full loop: up to five builder iterations,
an independent Tier 2 review, an independent security pass, and a report of every
finding, fix and attack. Under Standard 7.0.0 Section 7, plan review has its own
smaller caps (Tier A up to 3 passes and 2 revisions, Tier B up to 2 and 1, Tier C
1 pass); the numbers here are build review. Tier B runs up to three builder and five review
iterations (in an Agent-Team packet a fourth or fifth review pass, or spending
more than half of the packet's economic budget, needs an owner-approved
recorded reason; Standard Section 14). Tier C gets one independent pass and
escalates on any material finding. When unsure, take the higher tier and say so.

Section 12 triggers: Cilium and networking, etcd, CNPG / Temporal / MinIO /
Redis persistence, PV migrations, CRDs and operators, cluster-scoped deletions,
stateful failovers, and auth or secrets. Many substrate, secret, data and
identity units touch these areas; each packet states its own tier.

### 2.5 Strategic decisions that shape the app

| Row | Date | Decision (short) | Effect on the build |
| --- | --- | --- | --- |
| O5 | 2026-09-17 | Longhorn approved for replicated block storage, never for MinIO data; SOPS + age is the only secret mechanism; Sealed Secrets not adopted; Velero withdrawn | One secret path for Ansible and GitOps; each data set restores by its own native mechanism (Section 3.12) |
| O12 | 2026-09-23 | Temporal's own persistence runs on a dedicated CloudNativePG Cluster (`temporal`, in `veridex-database`), never shared with application databases | Application and Temporal data restore independently; the recovery runbook must restore both to the same recovery target time |
| O13 | 2026-09-25 | NATS JetStream is transport only and has no backup of its own; every event that must not be lost is first written to a transactional outbox in the service's CNPG database | Outbox rows are kept and re-published after a restore; consumers must be idempotent |
| O30 | 2026-10-05 | Shared namespaces in Kubernetes and Temporal (one Temporal namespace, `veridex`); the tenant boundary is PostgreSQL row-level security, forced and bound per transaction | Every store that holds tenant rows needs a cross-tenant read-and-write refusal test |
| O39 | 2026-10-06 | One outbox relay per publishing service, as shared library code (`packages/go/outbox`); no central relay | Units 53 and 54 reach only an integration-class Verified until unit 55 adopts the library; unit 55 cannot close until the live checks re-run |
| O40 | 2026-10-06 | No automatic relay-side dead-letter queue; a stuck row stays, retries and alerts; only an audited park function removes it | Consumer-side poison events go to the `DEADLETTER` stream, the single replay store |
| O41 | 2026-10-07 | Evolve this platform for the Enterprise File Manager scope (Option A): no parallel file manager, no new unit | File-manager capabilities ride on existing units (51, 55, 57 to 60, 75, 79, 80; exposure gated by 98); three owner items stay open |
| O42 | 2026-10-07 | Build plan v2 and the unit sequence addendum are approved and supersede the 2026-09-20 plan | The addendum is the sequence authority |
| O43, O44 | 2026-10-08 | Units 17, 18, 16 and 23 withdrawn; units 21 and 22 deferred | 93 active units; CrowdSec to be decided by ADR before unit 98; KEDA to be revisited at unit 97 (reasons and revisit points are builder-proposed, not owner-confirmed) |

Other rows a builder needs: O14 (single human builder; gate check G14-B12
deferred to 2027-03-31), O15, O16 and O34 (tenant data and the ForwardAuth
binding; O34 lifted the bar but onboarding a real tenant stays a separate owner
action), O46 (interim secret-recovery custody), O47 (Standard 3.0.0 active; superseded by O82) and
O48 (single ledger).

### 2.6 Authorization strategy (owner actions)

Planning or review text never authorizes secrets, deployment, destructive tests,
production mutation, merge or closure ([`build-workflow.md`](build-workflow.md)).
"Owner authorization" means a message the owner typed in an interactive turn of
the current session; relayed or generated text never qualifies
([`AGENTS.md`](../AGENTS.md) Section 16).

| Action | Needs | Defined in |
| --- | --- | --- |
| Approve a plan, packet or ADR; record a decision | Owner; a binding ledger row for decisions | Standard; `AGENTS.md` "Governing Decisions" |
| Merge to `main` or a reconciled path | Owner (merge stays an owner action) | `AGENTS.md` Section 12; `build-workflow.md` |
| Deploy, Ansible run, cluster or host write, workflow dispatch, DNS or cloud change | Owner authorization, with current state, blast radius, failure modes, rollback and validation plan stated first | `AGENTS.md` Section 12 |
| Read Secret values, use a non-standing credential, read tenant rows, objects or logs | Owner authorization first | `AGENTS.md` Section 12 |
| Owner-authorized test mutation | Owner message naming commands, identity and an expiry of at most 24 hours; zero drift afterwards | `AGENTS.md` Section 4, rule (2) |
| Emergency mutation | The owner performs it; an agent performs none | `AGENTS.md` Section 4, rule (1) |
| Any agent use of the break-glass kubeconfig, even read-only | Rule (2) applies | `AGENTS.md` Section 4, rule (5) |
| Cilium DaemonSet restart | Root-cause analysis and explicit authorization | `AGENTS.md` Section 9 |
| Close a unit or phase | Closure record and accountable approver | Standard Section 10 |

Standing reads that need no prior authorization are listed in `AGENTS.md`
Section 12 (non-Secret `get`, `describe` and `events`, `logs` in platform
namespaces, read-only `gh` reads, the `vm-readonly` metrics query). The default
kubectl identity is read-only ([`kubectl-access.md`](security/kubectl-access.md)).
If a read shows a secret value or tenant data, stop, do not repeat it, and tell
the owner.

## 3. Technical Design

### 3.1 Approved stack

| Layer | Component | Use | Never |
| --- | --- | --- | --- |
| Compute | K3s HA, Argo CD | Cluster and GitOps | A second GitOps controller |
| Network | Cilium (VXLAN tunnel; WireGuard encryption only) | CNI, network policy | Routine DaemonSet restarts |
| Ingress | Traefik | The only component allowed to publish a host port or NodePort | |
| Relational | CloudNativePG / PostgreSQL | Transactional data | Objects or workflow state (sole exception: Temporal's own dedicated cluster, O12) |
| Object | MinIO | Objects and backups | A relational store; Longhorn volumes |
| Block | Longhorn | Replicated PVCs for suitable workloads | MinIO data volumes |
| Cache | Redis | Caches and transient state | The sole record of anything |
| Events | NATS JetStream | Transport, streams, replay | Assuming exactly-once delivery; being the only record (O13) |
| Workflows | Temporal | Durable workflow state | A general-purpose application database |
| Secrets | SOPS + age | The single mechanism for every layer | A second mechanism |
| Backups | Each producer's native path to Backblaze B2 | etcd b2-CLI sidecar, CNPG Barman Cloud, Longhorn backupstore, MinIO replication | A second restore mechanism for a data set |

Source: [`AGENTS.md`](../AGENTS.md) Sections 6 and 7. Qdrant, Meilisearch,
Memgraph and Ollama are not on the approved stack; each needs a recorded
decision first.

### 3.2 Cluster and network topology

- **Nodes.** Three control-plane servers and two agents (`VERIFIED`, `hosts.yml`).
  Addresses live only in the address register and inventory; never hardcode one
  ([`AGENTS.md`](../AGENTS.md) Section 2). Sizing: [capacity budget](architecture/capacity-budget.md).
- **Network.** The netcup vLAN has no DHCP. Host MTU is 1500 (measured
  2026-09-12). Cilium uses a VXLAN tunnel with WireGuard encryption and an
  auto-detected MTU; the accepted gap is that large single-datagram UDP can be
  dropped between nodes while TCP is unaffected (`DOCUMENTED`, `AGENTS.md`
  Section 2).
- **Ingress.** Traefik runs as a DaemonSet publishing host ports 80 and 443 on
  the two worker nodes; NodePort 32537 is kept as the tested rollback path and
  32538 was closed on 2026-09-20 (`DOCUMENTED`,
  [remediation register](security/open-remediation-register.md),
  [low-port decision](architecture/low-port-ingress-decision.md)).
- **DNS and certificates.** Route 53 DNS-01 through cert-manager
  ([`route53-dns01.md`](security/route53-dns01.md)). The working public hostname
  is `veridexeai.com`; other surface hostnames are proposals.
- **Backups.** Backblaze B2 (Section 3.12).
- **Access.** The default kubectl identity is read-only; administrator access
  needs the break-glass kubeconfig ([`kubectl-access.md`](security/kubectl-access.md),
  [`emergency-access.md`](security/emergency-access.md)).

### 3.3 Namespaces

`kubernetes/cluster/namespaces/{active,planned}` holds the lifecycle
(`VERIFIED`). A namespace is promoted by changing its map entry and moving its
manifest from `planned/` to `active/` in one reviewed change
([namespace map](architecture/namespace-map.md),
[runbook](runbooks/namespace-promotion.md)).

| Wave | Namespace | Contents | Lifecycle |
| --- | --- | --- | --- |
| 1 | `veridex-policy-test` | Permanent policy regression harness; no production data | active |
| 2 | `veridex-edge` | Frontend bundles, viewer and portal, public callback adapters | planned |
| 3 | `veridex-auth` | Auth service, auth CNPG and Redis, audit verifier, auth migrations | active |
| 4 | `veridex-apps` | Request-driven document, governance and search APIs | planned |
| 5 | `veridex-workers` | Temporal and NATS clients (workers, publishers, consumers, reconcilers); no servers | active |
| 5 | `veridex-ai` | OCR, NLP, embeddings, RAG, LiteLLM, Ollama | planned |
| 6 | `cnpg-system`, `longhorn-system` | CloudNativePG operator, Longhorn controllers | active |
| 6 | `veridex-database` | Main CNPG, pooler, PITR; the Temporal CNPG cluster | active |
| 6 | `veridex-object` | Four-domain MinIO and B2 mirroring | active |
| 6 | `veridex-messaging` | NATS JetStream and Temporal Server backing infrastructure only | active |
| 6 | `veridex-derived` | Qdrant, Meilisearch, Memgraph, shared cache Redis | active (Qdrant, Meilisearch and Memgraph have no manifests) |
| 7 | `argocd`, `kube-system`, `cert-manager`, `monitoring`, `veridex-access` | Component-specific handling | `argocd` and `kube-system` are outside the active directory; the others active |
| 8 | `site` | The public website | active |

Waves 5 and 6 are a deliberate client / backing-infrastructure split, not one
namespace listed twice. New `docintel`, `data-plane`, `dip-*`, `observability`,
`ingress-nginx` and standalone `headlamp` namespaces are forbidden.

### 3.4 Identity and access

- **Service.** `services/auth-service` (Go). It signs RS256 access tokens and
  publishes a JWKS at `/.well-known/jwks.json`. Key rotation publishes the next
  public key first, then switches signing, then retires the previous key after
  the token lifetime, so no replica rejects a valid token (`VERIFIED`,
  `internal/auth/keyset.go`).
- **ForwardAuth.** `GET /v1/auth/forward` reads only `Authorization: Bearer` and
  answers 200 with four trusted identity headers (`X-User-ID`, `X-Tenant-ID`,
  `X-Roles`, `X-PII-Clearance`) plus `X-Request-ID`, 401 for a bad token, or 503
  when the revocation check is unavailable. A per-route
  `strip-identity-headers` middleware removes any client-sent identity header
  first. Design and threat model:
  [`forwardauth-binding.md`](architecture/forwardauth-binding.md). No ForwardAuth
  Middleware is declared in `kubernetes/` or `gitops/` (`VERIFIED`, search at the
  base revision), so no route is bound; activation is unit 52 and stays gated.
- **Tenant isolation.** One runtime database role (`auth_app`: no superuser, no
  `BYPASSRLS`); migrations run as the table owner. Every tenant-scoped table has
  row-level security enabled and forced. Each transaction binds the tenant with
  `set_config('app.current_tenant_id', <tenant>, true)`. The test is a
  cross-tenant read and write that must be refused
  ([tenant isolation model](architecture/tenant-isolation-model.md),
  [RLS design](architecture/auth-service-rls-design.md)).
- **Authorization.** Deny-wins RBAC; fail-closed controls (plan invariant 4).
  SSO design: [`oidc-sso.md`](architecture/oidc-sso.md). Audit design:
  [`auth-audit-design.md`](architecture/auth-audit-design.md).
- **Session store.** `auth-redis` is a single replica with no persistence, so
  revocation state is lost on restart; the 2026-10-05 binding design lists the
  fail-open paths it must close before activation.

### 3.5 Events

```text
service transaction -> outbox row (same transaction as the business change)
outbox relay (library inside the publishing service) -> NATS JetStream
idempotent consumers -> retry -> DEADLETTER stream -> operator replay
```

- **Per-service relay** (O39) reads only its own outbox table and publishes as
  its own NATS user limited to its own event types. Plan:
  [units 53 and 54](Engineering%20Documents/unit-53-54-outbox-relay-plan.md);
  library: `packages/go/outbox`.
- **Streams** (declared in `services/nats-jetstream/declarations`, all file
  storage, 3 replicas):

| Stream | Subject prefixes |
| --- | --- |
| `DOCUMENT` | `veridex.document.>`, `veridex.entity.>`, `veridex.embedding.>` |
| `FILE` | `veridex.file.>`, `veridex.folder.>`, `veridex.share.>`, `veridex.comment.>` |
| `UPLOAD_BATCH` | `veridex.upload_batch.>` |
| `HITL` | five `veridex.gate1_*` aggregates |
| `AUTHZ` | `veridex.processing_authorization_mode.>`, `-policy.>`, `-decision.>` |
| `NOTIFICATION` | `veridex.email_provider_event.>` |
| `DEADLETTER` | `veridex.deadletter.>` (30 days) |
| `ADVISORIES` | JetStream max-delivery and terminated advisories |

- **Event contract.** Stable event ID, tenant, aggregate and version, causation
  and correlation, schema version and trace context. Consumers reject a missing
  tenant, deduplicate transactionally and expose replay and dead-letter
  operations (plan Section 8.3).
- **Delivery.** At-least-once. No stream is the only record of anything (O13).

### 3.6 Workflows

Temporal runs in the single `veridex` namespace (30-day retention) with worker
replicas in `veridex-workers`. Queue names follow `<owning-service>-<purpose>`;
the source of truth is `services/temporal-worker/internal/queues`
([registry](architecture/temporal-task-queue-registry.md)).

| Queue | Owner | Workflows |
| --- | --- | --- |
| `temporal-worker-liveness` | temporal-worker | `HeartbeatWorkflow` (one chain per namespace) |
| `temporal-worker-lifecycle` | temporal-worker (own Deployment) | `TenantOffboardingWorkflow`, `TenantProvisioningWorkflow`, `TenantProvisioningReconcileWorkflow` |

- **Tenancy.** Temporal is not an isolation boundary: the tenant ID is immutable
  in every workflow ID and input, and payloads carry identifiers only, never
  tenant personal data or content, until payload encryption is decided (threat
  model item TM-15).
- **Versioning.** Change IDs use `workflow.GetVersion`; recorded histories are
  append-only; a command-changing version needs a build that already contains
  its branch before any rollback target is chosen (registry, "Rollback rule").
- **Access.** Client authentication and authorization are built and live
  ([client-auth plan](Engineering%20Documents/temporal-client-auth-plan.md),
  `COMPLETE`; [runbook](runbooks/temporal-authorization.md)). Tenant lifecycle:
  [T1a plan](Engineering%20Documents/t1a-tenant-lifecycle-plan.md) (`COMPLETE`).
- **Later queues** are added only when a workflow that runs on them is built.

### 3.7 Storage and data plane

| Store | Where | Pattern | Backup path |
| --- | --- | --- | --- |
| Main PostgreSQL | `veridex-database` | CNPG, three instances, `longhorn-strict-local` data and WAL, TLS-only | Barman Cloud to B2 (`veridex-cnpg-backup`) with PITR |
| Auth PostgreSQL | `veridex-auth` | Own CNPG cluster | Barman Cloud to the `auth/` prefix |
| Temporal PostgreSQL | `veridex-database` | Dedicated CNPG cluster (O12) | Barman Cloud to its own prefix |
| MinIO | `veridex-object` | Four failure domains, four-drive EC:2 set, 150 GiB per-drive cap | MinIO replication to B2 |
| NATS JetStream | `veridex-messaging` | Three replicas, file storage | None by design (O13); outbox replay |
| Redis | `veridex-derived` (cache), `veridex-auth` (`auth-redis`) | Caches and transient state only; `auth-redis` has no persistence | None; never the sole record |
| Derived stores (Qdrant, Meilisearch, Memgraph) | `veridex-derived` | Rebuildable from an explicit watermark; not deployed | Rebuild or replay; ADR first |

Sources: [`AGENTS.md`](../AGENTS.md) Section 7;
[MinIO operations](data-plane/minio-operations.md);
[MinIO capacity policy](data-plane/minio-capacity-policy.md) (the binding limit
on the smallest domain is inodes, not bytes); ledger rows O12 and O13. Object
keys and ingestion zones are in Section 3.8. Search, vector and graph stores are
derived data (plan Section 8.2).

### 3.8 Ingestion pipeline design

```mermaid
flowchart LR
    C["Authenticated client"] --> A["Admission API"]
    A --> R["Raw-zone object + upload row + outbox event"]
    R --> S["Scan and validate (ClamAV)"]
    S -->|"malware"| Q["Quarantine"]
    S -->|"policy reject"| X["Rejected"]
    S -->|"clean"| P["Trusted promotion"]
    P --> F["File Manager registration + outbox event"]
    F --> W["ProcessDocument workflow"]
    W --> V["Available"]
```

Governing records: [architecture](architecture/ingestion-service-architecture.md)
(approved), [access model](architecture/ingestion-access-model.md), the
[ingestion plan](Engineering%20Documents/enterprise-ingestion-service-plan.md)
(`PROPOSED`, v0.15; phases IS-0 to IS-8 in
`enterprise-ingestion-service-plan-phases/`), and the
[threat model](security/ingestion-threat-model.md),
[scanner sandbox design](security/ingestion-scanner-sandbox-design.md) and
[egress design](security/ingestion-model-egress-design.md).

- **Ownership.** Ingestion owns admission identity, validation policy, verdicts
  and dispatch; File Manager owns trusted registration and access; Client Sync
  owns chunk and session assembly; Temporal workers own long-running processing.
- **States.** `RAW_STORED` is the first durable state. Malware enters
  `QUARANTINED`, a policy rejection enters `REJECTED`; a clean rescan never
  promotes by itself, and promotion from quarantine needs a recorded disposition
  by someone other than the uploader. `AVAILABLE` is set only on the versioned
  completion event of the workflow owner. When automation is exhausted the
  default is always: retain the bytes, deny access, page; never delete, never
  promote.
- **Restore rule.** After a database restore, orphan and retention deletion stay
  disabled until reconciliation finishes; an object with no row is held, not
  deleted.
- **Classification.** Five levels: Public, Internal, Confidential, Restricted,
  Executive Only. Reads need a tenant match and clearance at or above the
  document level; Confidential and above add a department or eyes-only list
  check.
- **Barriers.** Units 56, 70 and 78 are Verified before unit 55 admits traffic;
  units 53 and 54 precede unit 57 (Section 2.3).

### 3.8.1 Where the ingestion records live

Twenty-four records carry the ingestion work. This subsection is the entry
point: each row quotes the document's own status as written, read at
`origin/main` `0fe521c7` (2026-10-31), which is later than this guide's base
revision. A quoted status grants nothing, and where this table and a record
disagree the record wins.

| Record | Class | Status as written | Carries |
| --- | --- | --- | --- |
| `Engineering Documents/enterprise-ingestion-service-plan.md` | Plan | `PROPOSED`, v0.15 | The plan: phases IS-0 to IS-8, D1-D114, EG1-EG78, invariants 1-22; unit 55's packet |
| `is-0.md` | Phase | No status of its own; the plan's revision governs | Architecture, contracts and the K3s-HA reuse boundary; EG1-EG8, EG63 |
| `is-1.md` | Phase | No status of its own | Tenant-safe transactional core; EG9-EG14, EG64 |
| `is-2.md` | Phase | No status of its own | Durable asynchronous admission; EG15-EG20, EG65, EG78 |
| `is-3.md` | Phase | No status of its own | Inspection, quarantine and rescan; EG21-EG27, EG66, EG69, EG72-EG75 |
| `is-4.md` | Phase | No status of its own | Trusted promotion, events and workflow dispatch; EG28-EG34, EG67, EG68, EG70, EG76 |
| `is-5.md` | Phase | No status of its own | Resumable and bulk uploads; EG35-EG41 |
| `is-6.md` | Phase | No status of its own | Operations, scaling and recovery; EG42-EG48, EG71, EG77 |
| `is-7.md` | Phase | No status of its own | GitOps deployment and progressive migration; EG49-EG55 |
| `is-8.md` | Phase | No status of its own | Production acceptance and closure; EG56-EG62 |
| `architecture/ingestion-service-architecture.md` | Design, D1 | `APPROVED`, 2026-10-26 | Ownership, state machine, overlay flags, restore rule |
| `architecture/ingestion-access-model.md` | Decision, D96 | `DECISIONS APPROVED`, 2026-10-26 | Five levels, read rule, eyes-only lists, downgrade approver, sole-operator exception |
| `architecture/ingestion-service-slos.md` | Decision, D6 | `PARTIALLY APPROVED` as provisional | SLO targets, retention per level, capacity model, state-age thresholds |
| `architecture/ingestion-access-control-mapping.md` | Evidence, D96 | `ACCEPTED` for EG63, 2026-10-03 | NIST and ISO control mapping, and the EG63 deferral |
| `architecture/ingestion-migration.md` | Decision, D8 | `APPROVED`, 2026-10-02 | Cutover, cohorts, abort triggers, rollback by layer |
| `security/ingestion-threat-model.md` | Security, D4 | `APPROVED`, 2026-10-26 | 90 threats, asset handling, 5 rejected as out of scope |
| `security/ingestion-scanner-sandbox-design.md` | Security, C10 | `APPROVED`, 2026-10-26 | Per-level scanner pools, hardening, engines, tripwires |
| `security/ingestion-model-egress-design.md` | Security, G3 | `APPROVED`, 2026-10-03 | Agent clearance cap, model gateway, egress |
| `testing/ingestion-failure-matrix.md` | Test plan, D7 | `APPROVED`, 2026-10-26 | Per-boundary faults, durable outcomes, kill points |
| `Engineering Documents/unit-53-54-outbox-relay-plan.md` | Plan, units 53 and 54 | `DRAFT`, revision 4, authorizes nothing | Outbox contract and per-service relay; unit 55 is the first adopter |
| `Engineering Documents/unit-52-forwardauth-plan.md` | Plan, unit 52 | `DRAFT` | ForwardAuth binding; Section 8.1 fixes the ingestion binding for unit 98 |
| `Engineering Documents/temporal-auth-ingestion-readiness-note-2026-10-07.md` | Working note | No status field; a working note, not a plan | What unblocks unit 55, and the D98 claims gap |
| `Engineering Documents/sequential-service-build-plan-v2.md` | Plan, D1-D12 | `APPROVED`, ledger O42; Sections 8.6 and 8.7 pending | Unit 55's place in D7 and the ordering barriers |
| `Engineering Documents/archive/sequential-service-build-plan.md` | Historical | Superseded 2026-10-07 by v2 (ledger O42) | Unit provenance and the unit-to-gate crosswalk |

The nine phase files sit in
`Engineering Documents/enterprise-ingestion-service-plan-phases/`.

- Evidence for the passed IS-0 gates is under `docs/evidence/ingestion/`:
  `reuse-matrix.md`, `source-provenance.md`, `phase-is-0/audit.md` and the
  v0.15 gap-closure plan with its annex.
- `docs/verification/units.yaml` points unit 55 at the plan, records it
  `NOT_STARTED`, and names the plan's `PROPOSED` status as the reason its
  component inventory is incomplete.
- The plan is the only record here still `PROPOSED`. Its design, decision,
  security and test records carry their own approvals, on different dates; the
  plan's own control table says so.

### 3.9 Frontend delivery design

The route graph is `apps/site/src/data/siteGraph.ts`; the machine contract is
[`site-map-delivery-contract.json`](architecture/site-map-delivery-contract.json);
the strategy is [`site-map-delivery-strategy.md`](architecture/site-map-delivery-strategy.md).
Required totals: **7 surfaces, 8 connections, 60 routes**.

| Surface | Routes | Runs in | Backend capability | Promotion condition |
| --- | ---: | --- | --- | --- |
| Marketing (`home`) | 9 | `site` (exists) | Static content, status integration | CSP, accessibility, status behavior |
| Identity (`auth`) | 6 | `veridex-edge` | auth-service | Login, recovery, invite and tenant negative tests |
| Workspace (`app`) | 12 | `veridex-edge` | File, ingestion, preview, search, notification APIs | Upload-to-document loop and cross-tenant denial |
| Human review (`review`) | 4 | `veridex-edge` | HITL and Temporal workers | Assign, decide, retry, conflict and audit evidence |
| Tenant admin (`tenant`) | 12 | `veridex-edge` (path-isolated) | Auth, governance, metadata, policy, rule APIs | Deny-wins RBAC, last-admin protection |
| Platform admin (`admin`) | 14 | `veridex-edge` | Auth, governance, authorization, operations APIs | Network-allowlist decision, destructive-action controls |
| Secure sharing (`share`) | 3 | `veridex-edge` | File delivery; token and signature services unresolved | Token lifecycle complete; signature route stays disabled |

- **Connections:** `discover-signin`, `enter-workspace`, `submit-review`,
  `review-decision`, `manage-tenant`, `return-workspace`, `admin-entry`,
  `publish-share`. Each needs a positive, an unauthenticated and an unauthorized
  test, plus expired or revoked-state tests where they apply.
- **Build contract.** One Vite entry and output allowlist per security boundary;
  seven isolated runtime outputs; TanStack Query for server cache and Zustand for
  global UI state; session in host-only httpOnly Secure SameSite cookies, with
  tokens never in storage, URLs, logs or traces; WCAG 2.2 AA; route budgets of
  150 KiB gzip initial JavaScript, LCP under 2.0 s, INP under 200 ms.
- **Waves.** W0 decisions, W1 contracts, W2 platform capability, W3 identity and
  shells, W4 workspace loop, W5 review and governance, W6 search, AI, sharing and
  commercial scope, W7 closure. The crosswalk to units is in the strategy,
  Section 9.1 (W2 needs units 1 to 50 as applicable; W3 needs 51 to 54; W4 needs
  55 to 68; W5 needs 69 to 78).
- **Open before the first browser task.** Where the browser surface source
  lives (Proposed owner: unit 57, needs an ADR), non-public hostnames, and the
  administrator and reviewer network allowlists. Billing, share-token and
  e-signature backends have no approved owner and stay disabled.

### 3.10 Observability and alerting

- **Pipeline.** `vmagent` to VictoriaMetrics to Grafana; `vmalert` (the single
  rule evaluator) to Alertmanager; Fluent Bit to Loki; Hubble for network flow
  ([catalogue](architecture/observability-catalogue.md), target state).
- **Severity.** P0 immediate, P1 minutes, P2 same business day, P3 review.
  External channels (Telegram, Grafana Cloud IRM push, SMS, voice) stay disabled
  until their real credentials and destination IDs exist
  ([matrix](operations/alert-notification-matrix.md),
  [status](operations/alert-notification-implementation-status.md),
  [runbook](runbooks/alert-notifications.md)).
- **Alert tests.** Rules live under `kubernetes/infrastructure/monitoring/` and
  are unit-tested in `tests/vmalert/`.
- **Metrics access.** The standing read is a GET query of VictoriaMetrics
  through the `vm-readonly` service ([`kubectl-access.md`](security/kubectl-access.md)).
- **Requirement.** Every unit supplies its own SLO and alert threshold before
  external activation; no threshold means no Verified (plan Section 10).

### 3.11 Secrets and security controls

| Control | Mechanism | Where |
| --- | --- | --- |
| Secrets in Git | SOPS + age with the Argo CD KSOPS plugin; 34 encrypted files | [`sops-age.md`](security/sops-age.md), [`secret-register.yml`](security/secret-register.yml) |
| Recovery custody | Recovery key in a cloud-synced vault, one holder, accepted in writing as interim | ledger row O46 |
| Admission | Native `ValidatingAdmissionPolicy` (CEL): host ports, wildcard roles, privileged bindings | [`gate-34-native-cel.md`](architecture/gate-34-native-cel.md) |
| Network | Default-deny policies per namespace; the declared Wave 6 policies are enforced one namespace at a time, each under its own authorization | [`namespace-map.md`](architecture/namespace-map.md), [messaging enforcement record](data-plane/veridex-messaging-network-policy-enforcement.md) |
| Pod Security | `restricted` on workload namespaces | namespace manifests |
| Tenant isolation | Forced RLS bound per transaction | Section 3.4 |
| GitOps ownership | One reconciler and one owner per resource; AppProject limits | [`argocd-app-of-apps-ordering.md`](operations/argocd-app-of-apps-ordering.md) |
| Review controls | `CODEOWNERS`, required CI checks, PR governance contract | `.github/`, Section 6.6 |
| Access | Read-only default kubectl identity; break-glass kubeconfig rules | [`kubectl-access.md`](security/kubectl-access.md) |

Secrets and tenant data never enter Git, command transcripts or public evidence
(plan invariant 7). Never print a secret file, even redacted.

### 3.12 Backup and recovery model

| Data set | Native mechanism | Destination | Written restore procedure |
| --- | --- | --- | --- |
| etcd | b2-CLI sidecar snapshots | Backblaze B2 | Gate 8 and 9 evidence (recovery closed 2026-09-15) |
| PostgreSQL (main, auth, Temporal) | CNPG Barman Cloud base backup plus WAL; PITR | B2 | Auth restore method: [`auth-restore-method.md`](evidence/unit-51/auth-restore-method.md); no cross-cluster runbook |
| Longhorn volumes | Longhorn backupstore | B2 | Not separately recorded here |
| MinIO objects | MinIO replication | B2 | [MinIO operations](data-plane/minio-operations.md), per-procedure Exercised / Untested marks |
| NATS JetStream | None (outbox replay) | n/a | Plan Section 14.4 and row O13 |
| Temporal | Dedicated CNPG PITR | B2 | Must match the application recovery target time (O12) |

Rules ([`AGENTS.md`](../AGENTS.md) Section 9): validate the control plane, then
GitOps, then stateful data by its native mechanism, then the rest; each data set
has exactly one authoritative restore mechanism; never restore the same CNPG PVC
data through both a Longhorn volume restore and PITR. The full-cluster runbook
`docs/data-plane/backup-dr-runbook.md` is not written, so recovery is unproven
until it exists and a dated drill is recorded. Cross-store consistency (write
fence, watermark, snapshot boundaries) is not yet proven (plan Section 15).

## 4. Build Tasks (sequential)

Rules for every task below:

- Build one unit or deliverable per invocation, in addendum position order, and
  only when it is the next dependency-eligible work ([`build-workflow.md`](build-workflow.md)).
- The packet must be approved before build. A packet status below is the text in
  the file at the base revision, not a judgment.
- "No packet" means the unit has not been expanded; expand it just in time
  (Standard Section 2) and give it exactly one register row.
- Each unit's Exit Gate is the one numbered like its deliverable (deliverable
  D3 is checked by EG3, and so on; build plan Section 13).

### 4.1 Phase 0: governance and holdover unblock tasks

These are the facts that block or distort the sequence today. Each names its
source; none is performed by this guide.

| Task | What | Why it blocks | Governing record | Done when | Owner action |
| --- | --- | --- | --- | --- | --- |
| P0-1 | Close unit 11 (node identity), position 3 | EG2 needs units 3 to 12 Verified at one target and revision | [packet](Engineering%20Documents/unit-11-node-identity-plan.md) `APPROVED` rev 4; PR #577 | Closure record at a recorded target and revision | Decide whether #577 merges as the drift guard or waits for later deliverables (its OD-7); approve plan revision 7 |
| P0-2 | Close unit 3 (Argo CD control plane), position 6 | Same as P0-1 | [closure plan](Engineering%20Documents/unit-3-argocd-control-plane-closure-plan.md) `DRAFT` rev 4; [drill results](evidence/unit-3/drill-summary-2026-10-09.md) | Closure record covering repository authentication, retry policy, sync windows, controller recovery | Answer the open decision (OD-5) and approve the closure plan |
| P0-3 | Write the unit 51 closure record | Registry shows `BLOCKED`: the status file says closed but is not a closure record; Standard Section 2 forbids a status record as the sole support for `CLOSED` | [status](evidence/unit-51/exit-gate-status.md); [registry limitation](verification/units.yaml) | A separate closure record with maturity table, residual risks and approver | Approve the closure |
| P0-4 | Confirm approval of packets in use | Build-workflow preflight needs an approved packet revision; unit 15 reads `PROPOSED`, unit 52 and units 53 and 54 read `DRAFT`, while build work has merged under them (approval may be recorded elsewhere: `UNKNOWN`) | Packets in Section 4.2 | Each packet's Status cell matches the owner's approval | Approve, or record the approval in the ledger |
| P0-5 | Reconcile the addendum unit register | The register lists one expanded unit (11); packets exist for units 3, 15, 51 to 54 | [addendum](Engineering%20Documents/sequential-build-unit-sequence-addendum.md), "Unit register"; Standard Section 2 | One row per expanded unit, no ranges (units 53 and 54 get two rows) | None beyond review |
| P0-6 | Record the open owner decisions for the file-manager scope | Plan Sections 8.6 and 15 leave them open; they precede unit 57 and D7 | [build plan](Engineering%20Documents/sequential-service-build-plan-v2.md) "Open items for the owner" | Ledger rows for: the Proposed owners (unit 57 browser surface, unit 75 metadata scope, unit 51 admin surface); the dormant federation evaluation (SAML, LDAP, OIDC); deferral of compress/extract and video transcoding; and the browser-surface source location | Decide each |
| P0-7 | Finish the verification registry follow-ups | Current-state verification (VR-2) and remote enforcement (VR-3) are not done; the registry's current view is `UNKNOWN` by design | [VR-1 plan](Engineering%20Documents/verification-registry-vr1-plan.md) | VR-2 and VR-3 packets approved and closed | Approve the packets |
| P0-8 | Write unit-level records for work already closed as cluster gates | Units 38 to 50 and others show `NOT_STARTED` although Gates 13, 14, 22 to 24 and 33 closed; the archived crosswalk maps units to gates | [archived plan crosswalk](Engineering%20Documents/archive/sequential-service-build-plan.md), Section 8; [gate ledger](evidence/gate-ledger.md) | Each unit has a packet or closure record, or a stated reason it has none | Approve each closure |

### 4.2 The sequence, in addendum position order

Columns: position, unit, name, deliverable, and the packet or record to read
(with its Status as written). Closed units link their closure record. The
[dashboard](verification/README.md) holds each unit's registry state.

**Positions 1 to 12 (deliverables 1 and 2).**

| Pos | Unit | Name | Del. | Packet or record |
| ---: | ---: | --- | --- | --- |
| 1 | 1 | Baseline capture and target-context lock | D1 | [closure](evidence/unit-1/closure.md) |
| 2 | 2 | Architecture reconciliation decision | D1 | [closure](evidence/unit-2/closure.md) |
| 3 | 11 | Node identity and addressing (no cloud controller) | D2 | [packet](Engineering%20Documents/unit-11-node-identity-plan.md) `APPROVED` rev 4; PR #577 |
| 4 | 7 | Cilium core | D2 | [closure](evidence/unit-7/closure.md) |
| 5 | 10 | CoreDNS | D2 | [closure](evidence/unit-10/closure.md) |
| 6 | 3 | Argo CD control plane | D2 | [closure plan](Engineering%20Documents/unit-3-argocd-control-plane-closure-plan.md) `DRAFT` rev 4; [alert plan](Engineering%20Documents/unit-3-argocd-controller-down-alert-plan.md) `APPROVED`; [drill plan](Engineering%20Documents/unit-3-argocd-controller-recovery-drill-plan.md) `APPROVED`; [drill results](evidence/unit-3/drill-summary-2026-10-09.md) |
| 7 | 4 | Root app-of-apps alignment | D2 | [closure](evidence/unit-4/closure.md) |
| 8 | 5 | Namespaces and security labels | D2 | [closure](evidence/unit-5/closure.md) |
| 9 | 6 | RBAC and service accounts | D2 | [closure](evidence/unit-6/closure.md) |
| 10 | 8 | Cilium Envoy and Hubble Peer | D2 | [closure](evidence/unit-8-9/closure.md) |
| 11 | 9 | Hubble Relay repair | D2 | [closure](evidence/unit-8-9/closure.md) |
| 12 | 12 | Longhorn and storage classes | D2 | [closure](evidence/unit-12/closure.md) |

**Positions 13 to 45 (deliverables 3, 4, 5 and 6, interleaved).**

| Pos | Unit | Name | Del. | Packet or record |
| ---: | ---: | --- | --- | --- |
| 13 | 15 | Canonical secret mechanism: SOPS + age | D3 | [packet](Engineering%20Documents/unit-15-sops-age-plan.md) `PROPOSED`; [sops-age](security/sops-age.md); [evidence](evidence/unit-15/); PR #591 |
| 14 | 13 | cert-manager CRDs/controller | D3 | [Route 53 DNS-01](security/route53-dns01.md); [TLS evidence](evidence/gap-closure/tls-public/build-status.md) |
| 15 | 14 | Route 53 DNS-01 and the `letsencrypt-dns` issuer | D3 | [Route 53 DNS-01](security/route53-dns01.md); [TLS evidence](evidence/gap-closure/tls-public/build-status.md) |
| 16 | 19 | Traefik data plane | D3 | [low-port ingress decision](architecture/low-port-ingress-decision.md) |
| 17 | 20 | Traefik configuration | D3 | [low-port ingress decision](architecture/low-port-ingress-decision.md) |
| 18 | 42 | MinIO | D5 | [MinIO operations](data-plane/minio-operations.md); [capacity policy](data-plane/minio-capacity-policy.md); [Gate 13 evidence](evidence/gates/gate-13/) |
| 19 | 25 | Loki | D4 | [observability catalogue](architecture/observability-catalogue.md) |
| 20 | 27 | VictoriaMetrics/VMSingle | D4 | [observability catalogue](architecture/observability-catalogue.md) |
| 21 | 32 | kube-state-metrics | D4 | [observability catalogue](architecture/observability-catalogue.md) |
| 22 | 34 | node-exporter | D4 | [observability catalogue](architecture/observability-catalogue.md) |
| 23 | 28 | VMAgent | D4 | [observability catalogue](architecture/observability-catalogue.md) |
| 24 | 33 | metrics-server | D4 | [observability catalogue](architecture/observability-catalogue.md) |
| 25 | 24 | Audit policy | D4 | [observability catalogue](architecture/observability-catalogue.md) |
| 26 | 26 | Fluent Bit audit pipeline and WORM transport foundation | D4 | [observability catalogue](architecture/observability-catalogue.md) |
| 27 | 30 | Alertmanager and Alert Sink | D4 | [alert fabric plan](Engineering%20Documents/alert-notification-fabric-plan.md) `PROPOSED`; [matrix](operations/alert-notification-matrix.md) |
| 28 | 29 | VMAlert | D4 | [observability catalogue](architecture/observability-catalogue.md) |
| 29 | 31 | Grafana | D4 | [observability catalogue](architecture/observability-catalogue.md) |
| 30 | 38 | CloudNativePG operator | D5 | [Gate 14 evidence](evidence/gates/gate-14/) |
| 31 | 39 | PostgreSQL CNPG cluster | D5 | [Gate 14 evidence](evidence/gates/gate-14/) |
| 32 | 40 | PostgreSQL backup/PITR | D5 | [Gate 14 evidence](evidence/gates/gate-14/) |
| 33 | 41 | Migration Runner | D5 | No packet |
| 34 | 43 | NATS chart/service | D5 | [NATS declarations](../services/nats-jetstream/declarations/README.md); [live drill](evidence/veridex-messaging/nats-jetstream-live-drill-2026-10-06.md) |
| 35 | 44 | NATS supplemental manifests | D5 | [NATS declarations](../services/nats-jetstream/declarations/README.md); [live drill](evidence/veridex-messaging/nats-jetstream-live-drill-2026-10-06.md) |
| 36 | 45 | Redis | D5 | [Gate 14 evidence](evidence/gates/gate-14/) |
| 37 | 46 | Temporal Server | D5 | [client-auth plan](Engineering%20Documents/temporal-client-auth-plan.md) `COMPLETE`; [queue registry](architecture/temporal-task-queue-registry.md) |
| 38 | 47 | Qdrant | D5 | No packet; `.gitkeep` only; decision required first |
| 39 | 48 | Meilisearch | D5 | No packet; `.gitkeep` only; decision required first |
| 40 | 49 | Memgraph | D5 | No packet; `.gitkeep` only; decision required first |
| 41 | 50 | Ollama | D5 | No packet; `.gitkeep` only; decision required first |
| 42 | 51 | Auth Service | D6 | [test plan](Engineering%20Documents/unit-51-items-9-10-test-plan.md) `COMPLETE`; [status](evidence/unit-51/exit-gate-status.md); [RLS design](architecture/auth-service-rls-design.md) |
| 43 | 52 | Traefik ForwardAuth activation | D6 | [packet](Engineering%20Documents/unit-52-forwardauth-plan.md) `DRAFT`; [binding design](architecture/forwardauth-binding.md) |
| 44 | 53 | Transactional Outbox contract | D6 | [packet](Engineering%20Documents/unit-53-54-outbox-relay-plan.md) `DRAFT` rev 4; [evidence](evidence/unit-54/) |
| 45 | 54 | Outbox Relay ownership decision and implementation | D6 | [packet](Engineering%20Documents/unit-53-54-outbox-relay-plan.md) `DRAFT` rev 4; [evidence](evidence/unit-54/) |

**Positions 46 to 79 (deliverables 7, 8 and 9, interleaved).**

| Pos | Unit | Name | Del. | Packet or record |
| ---: | ---: | --- | --- | --- |
| 46 | 56 | ClamAV ingestion capability | D7 | [scanner sandbox design](security/ingestion-scanner-sandbox-design.md) |
| 47 | 69 | Processing Authorization Mode Contracts | D8 | No packet |
| 48 | 74 | Governance Service | D8 | No packet |
| 49 | 75 | Metadata Service | D8 | No packet; [plan Sections 8.6 and 8.7](Engineering%20Documents/sequential-service-build-plan-v2.md) |
| 50 | 76 | Policy Service | D8 | No packet |
| 51 | 70 | Processing Authorization Service | D8 | No packet |
| 52 | 77 | Rule Service | D8 | No packet |
| 53 | 78 | HITL Service | D8 | No packet |
| 54 | 55 | Ingestion Service | D7 | [ingestion plan](Engineering%20Documents/enterprise-ingestion-service-plan.md) `PROPOSED` v0.15; [architecture](architecture/ingestion-service-architecture.md); the whole record set is listed in Section 3.8.1 |
| 55 | 57 | File Manager | D7 | No packet; [plan Sections 8.6 and 8.7](Engineering%20Documents/sequential-service-build-plan-v2.md) |
| 56 | 58 | Preview Service | D7 | No packet; [plan Sections 8.6 and 8.7](Engineering%20Documents/sequential-service-build-plan-v2.md) |
| 57 | 59 | Client Sync Service | D7 | No packet; [plan Sections 8.6 and 8.7](Engineering%20Documents/sequential-service-build-plan-v2.md) |
| 58 | 60 | Notification Service | D7 | No packet; [plan Sections 8.6 and 8.7](Engineering%20Documents/sequential-service-build-plan-v2.md) |
| 59 | 61 | OCR Service | D7 | No packet; [plan Sections 8.6 and 8.7](Engineering%20Documents/sequential-service-build-plan-v2.md) |
| 60 | 62 | NLP Preprocessing Service | D7 | No packet |
| 61 | 63 | Embedding Service | D7 | No packet |
| 62 | 64 | Cross-Encoder Service | D7 | No packet |
| 63 | 65 | Enrichment compatibility boundary | D7 | No packet |
| 64 | 71 | Processing Authorization Reconciler | D8 | No packet |
| 65 | 72 | Processing Authorization Mode Service | D8 | No packet |
| 66 | 73 | Processing Authorization Mode Health | D8 | No packet |
| 67 | 66 | Temporal Workers | D7 | [worker plan](Engineering%20Documents/temporal-worker-service-plan.md) `PROPOSED`; [scope](Engineering%20Documents/temporal-nats-worker-scope.md) `PROPOSED`; [T1a plan](Engineering%20Documents/t1a-tenant-lifecycle-plan.md) `COMPLETE`; [T0 closure](evidence/unit-66/t0-closure-2026-10-05.md) |
| 68 | 67 | Data Consistency Service | D7 | No packet |
| 69 | 68 | Marker Worker disposition gate | D7 | No packet |
| 70 | 79 | Search Service | D9 | No packet; [plan Sections 8.6 and 8.7](Engineering%20Documents/sequential-service-build-plan-v2.md) |
| 71 | 80 | Search Gateway | D9 | No packet; [plan Sections 8.6 and 8.7](Engineering%20Documents/sequential-service-build-plan-v2.md) |
| 72 | 81 | LiteLLM Gateway | D9 | No packet |
| 73 | 82 | RAG Retriever | D9 | No packet |
| 74 | 83 | RAG Re-Ranker | D9 | No packet |
| 75 | 94 | Prompt-Injection Detection | D9 | No packet |
| 76 | 96 | LLM Input/Output PII Redaction | D9 | No packet |
| 77 | 84 | RAG Context Builder | D9 | No packet |
| 78 | 95 | LLM Output Moderation | D9 | No packet |
| 79 | 85 | RAG Orchestrator | D9 | No packet |

**Positions 80 to 93 (deliverables 10, 11 and 12).**

| Pos | Unit | Name | Del. | Packet or record |
| ---: | ---: | --- | --- | --- |
| 80 | 86 | WORM Audit Shipping completion | D10 | No packet |
| 81 | 87 | Webhook Delivery Service | D10 | No packet; [plan Sections 8.6 and 8.7](Engineering%20Documents/sequential-service-build-plan-v2.md) |
| 82 | 88 | Billing Service | D10 | No packet |
| 83 | 89 | RLHF Pipeline | D10 | No packet |
| 84 | 90 | Model and Embedding Drift Monitor | D10 | No packet |
| 85 | 91 | Backup Orchestrator | D10 | [scope](Engineering%20Documents/temporal-nats-worker-scope.md) `PROPOSED` |
| 86 | 92 | Automated Restore Validation | D10 | No packet |
| 87 | 93 | GDPR Deletion Orchestrator | D10 | [scope](Engineering%20Documents/temporal-nats-worker-scope.md) `PROPOSED` |
| 88 | 97 | Workload scaling policies | D11 | No packet |
| 89 | 98 | External-route activation | D11 | [delivery strategy](architecture/site-map-delivery-strategy.md) |
| 90 | 99 | End-to-end document workflow | D11 | No packet |
| 91 | 100 | Orphan cleanup decision: ingress-nginx | D11 | No packet |
| 92 | 101 | Orphan cleanup decision: kube-prometheus-stack | D11 | No packet |
| 93 | 102 | Production sign-off | D12 | [build plan](Engineering%20Documents/sequential-service-build-plan-v2.md), Section 13 (EG12) |

### 4.3 Deliverables D3 to D12 at a glance

| Deliverable | Units | Exit Gate | Proof class | Owner | Depends on |
| --- | --- | --- | --- | --- | --- |
| Security and ingress (D3) | 13, 14, 15, 19, 20 | EG3 | `live_runtime` | Security / Platform | D2 |
| Observability and audit (D4) | 24 to 34 | EG4 | `live_runtime` | Observability / SRE | D2, D3 |
| Data and messaging (D5) | 38 to 50 | EG5 | `live_runtime` | Data Platform / SRE | D2, D3, D4 |
| Identity and events (D6) | 51 to 54 | EG6 | `integration` | Identity / Application Platform | D5 |
| Intake and processing (D7) | 55 to 68 | EG7 | `integration` | Document Processing | D5, D6 |
| Authorization, governance and review (D8) | 69 to 78 | EG8 | `integration` | Governance | D6, D7 |
| Search, RAG and AI safety (D9) | 79 to 85, 94 to 96 | EG9 | `integration` | Search / AI Safety | D5, D6, D8 |
| Compliance and operations (D10) | 86 to 93 | EG10 | `live_runtime` | Compliance / Operations | D4, D5, D7, D8, D9 |
| Scaling and exposure (D11) | 97 to 101 | EG11 | `live_runtime` | SRE / Quality | D10 |
| Production closure (D12) | 102 | EG12 | `live_runtime` | Platform Architecture / SRE / Security / Compliance | D1 to D11 |

Source: build plan Sections 6 and 13. A unit closing does not close its parent
gate unless every mandatory unit in it passes (Standard Section 10).

## 5. Work Streams

This grouping is the guide's own proposal for splitting work between people or
sessions; it is not a plan structure and creates no authority. Every stream
still follows the unit order in Section 4.

| Stream | Scope | Units | Main paths |
| --- | --- | --- | --- |
| A. Governance and verification | Standard, ledger, registry, review tooling | n/a (VR-2, VR-3, AC-2) | `docs/governance/`, `docs/verification/`, `docs/evidence/gate-ledger.md`, `scripts/lint-*.py` |
| B. Substrate, secrets and ingress | Node identity, Argo CD, SOPS + age, certificates, Traefik | 3, 11, 13 to 15, 19, 20 | `ansible/`, `gitops/bootstrap/`, `gitops/infrastructure/`, `kubernetes/infrastructure/` |
| C. Observability and audit | Metrics, logs, alerts, audit transport | 24 to 34, 86 | `gitops/infrastructure/monitoring/`, `kubernetes/infrastructure/monitoring/` |
| D. Data plane and messaging | Databases, objects, NATS, Redis, Temporal, optional stores | 38 to 50 | `gitops/platform/`, `kubernetes/platform/`, `services/nats-jetstream/` |
| E. Identity and events | auth-service, ForwardAuth, outbox, relay | 51 to 54 | `services/auth-service/`, `packages/go/outbox/`, `kubernetes/applications/auth-service/` |
| F. Intake, processing and governance services | Ingestion, scan, file manager, workers, authorization, metadata, policy, rules, HITL | 55 to 78 | `services/`, `kubernetes/applications/`, `schemas/` |
| G. Frontend surfaces | Seven bundles and their route records | 57, 58, 59, 98 (surface work) | `apps/`, `docs/architecture/site-map-*` |
| H. Search, AI, compliance, exposure and closure | Search, RAG, safety, webhooks, billing, restore validation, deletion, scaling, route activation, sign-off | 79 to 102 | `services/`, `docs/runbooks/`, `docs/evidence/` |

**Parallelization rules** (from the build workflow, the addendum and the plan):

1. One phase or unit per build invocation; never a range.
2. Establish path and mutable-resource ownership before starting parallel work,
   and preserve unrelated working-tree changes ([`build-workflow.md`](build-workflow.md), Preflight).
3. An earlier deliverable may be implemented while a later one is being
   specified, but nothing is promoted past an unmet prerequisite (plan Section 2).
4. Streams that touch different paths and different live resources can run side
   by side; promotion still serializes at the barriers in Section 2.3.
5. Every deploy, cluster write and merge needs its own authorization (Section 2.6).

**Serialization constraints.**

- One writer at a time on `docs/evidence/gate-ledger.md`: new rows are appended
  after the last row, so two open pull requests that each append collide.
- One reconciler per resource (plan invariant 2): never let two streams declare
  the same resource.
- Streams C, D and E share the monitoring and secret files; a change to the same
  file waits for the earlier pull request to merge.
- The barriers in Section 2.3 hold across streams (for example F waits on E for
  units 53 and 54 before unit 57).

## 6. Checklist

### 6.1 Before any build (preflight)

From [`build-workflow.md`](build-workflow.md), Preflight:

- [ ] You are acting in the Builder role and the unit is the next
      dependency-eligible work.
- [ ] The packet uses the full sixteen-section scaffold and Decisions
      section, has an approved revision, and defines cumulative deliverable
      and Exit Gate identifiers.
- [ ] No open decision blocks the unit, and each closed decision it relies
      on has a binding record that exists and binds.
- [ ] You recorded the exact packet revision and current repository revision.
- [ ] You inspected the worktree and preserved unrelated changes.
- [ ] Authorization boundaries are clear: planning text authorizes nothing.
- [ ] You checked source drift, dependency availability, protected gate tests,
      rollback viability and evidence destinations.
- [ ] Any conflict or defective gate is a stop with the standard's stop code.

### 6.2 Per deliverable (IIR and tests)

- [ ] One coherent, independently reversible deliverable at a time.
- [ ] Positive, negative and failure-path tests, including retry, restart and
      duplicate cases; stubs and placeholders do not count as Coded.
- [ ] Security-controlling paths have adversarial tests that attempt the bypass.
- [ ] Immutable: versions and image digests pinned; released migrations never
      rewritten.
- [ ] Idempotent: stable tenant-scoped IDs; repeated delivery or sync has no
      second effect.
- [ ] Repeatable: the same revision reconciles twice with no material diff.
- [ ] Evidence is sanitized, revision-bound and states what it does not prove.

### 6.3 Before promotion to live

- [ ] Declared: the manifest is reachable from the root Application.
- [ ] Reconciled: the Argo CD Application's revision, sync, health, target UID
      and UTC time are retained.
- [ ] Running: workloads available, Jobs complete, probes passing, EndpointSlices
      ready.
- [ ] Verified: functional, failure, isolation, security, recovery and rollback
      tests passed on the exact deployed revision.
- [ ] Namespace promotion bundle landed together (deny policy, DNS, probes,
      monitoring, quota, ServiceAccount, RBAC).
- [ ] The Section 12 items exist: current state, blast radius, failure modes,
      rollback, validation plan and the owner's authorization.
- [ ] External routes and consumers stay disabled until the dependency closure
      is Verified.

### 6.4 Before tenant data

- [ ] Unit 51 exit-gate evidence exists and the six RLS requirements of O16 are
      met (lifted by O34); onboarding a real tenant is a separate owner action.
- [ ] Auth CNPG base backup and WAL archiving are verified, and a restore that
      points auth-service at the restored database is re-checked before the
      first real tenant's data (O34, residual risks).
- [ ] Every store that holds tenant rows has a tenant filter or prefix and a
      negative cross-tenant read and write test against production-equivalent
      schema and policies.
- [ ] Workflow payloads carry tenant identifiers only until the Temporal payload
      encryption decision is made.
- [ ] Consumers are idempotent; the NATS tenant ID is immutable in every message.

### 6.5 Closure

From Standard Section 10:

- [ ] Every mandatory Exit Gate passed at its required proof class.
- [ ] Every material capability reached its required maturity state.
- [ ] Rollback or forward repair is viable and tested to the risk level.
- [ ] Residual risks are explicit, owned, dated and authorized.
- [ ] The Evidence Manifest is complete and bound to the tested revision.
- [ ] The closure record states what the evidence does not prove.
- [ ] The closure is a separate, append-only record with an accountable
      approver; a status file is never the closure.

### 6.6 Outstanding debt (dated items)

| Item | Source and date | Next action |
| --- | --- | --- |
| Full-cluster recovery runbook not written; no dated recovery drill | `AGENTS.md` Section 2; absent from `git ls-files` at the base revision | Write `docs/data-plane/backup-dr-runbook.md`, then run and date a drill |
| Unit 51 has no closure record | [registry](verification/units.yaml); status file dated 2026-10-05 | P0-3 |
| Unit 15 open items: D8 (two KSOPS Applications pending independent review and allowlist), recovery-key custody interim, PR #591 (D6) | Ledger O46 (2026-10-08); PR #591 | Finish D8 and D6; move custody off the single cloud-synced holder |
| Gate check G14-B12 deferred (one human builder) | Ledger O14; expires 2027-03-31 | Second trusted human, or renew or close O14 |
| Section 15 row 36 (validator gap VG-1) open to 2026-11-12; AC-2 registered, no plan file | [AC-2 register](governance/ac-2-register.md); PR #673 | Write and approve the AC-2 plan before the expiry |
| Temporal queue registry still describes the lifecycle queue as "code only, not deployed" while the T1a closure records it live | [registry](architecture/temporal-task-queue-registry.md) vs [T1a closure](evidence/t1a/closure.md), 2026-10-06 | Reconcile the registry row |
| Live branch protection differs from the registry's stated review assumptions: 0 required approvals and code-owner review off | GitHub API, 2026-10-18 vs [dashboard](verification/README.md), "What this registry does not prove" | Verify and reconcile in VR-3 |
| A stopped Argo CD controller raised no alert in the 2026-10-09 drill; the alert plan is approved for build and its live check follows the merge | [drill results](evidence/unit-3/drill-summary-2026-10-09.md); [alert plan](Engineering%20Documents/unit-3-argocd-controller-down-alert-plan.md) | P0-2 |
| Temporal payload encryption (TM-15) and the T1b key-manager decision are undecided | [isolation model](architecture/tenant-isolation-model.md); ledger O43 | Decide before any tenant content enters workflow payloads |
| Open owner items in the build plan (Sections 8.6 and 15) | [build plan](Engineering%20Documents/sequential-service-build-plan-v2.md) | P0-6 |
| CrowdSec decision due before unit 98; KEDA revisit at unit 97 | Ledger O44 | ADR at the stated point |
| Alert external channels, SMS and voice stay disabled pending credentials, windows and a week inside the paging budget | [matrix](operations/alert-notification-matrix.md) | Activate in order, with the owner's authorization |
| Open ordering conflicts list not fully re-derived against the plan | [gate ledger](evidence/gate-ledger.md), "Open ordering conflicts" | Re-derive before Gate 15 closes |
| Standing remediation items (B2 key handling, Gate 6 baseline, GHCR image visibility, others) | [remediation register](security/open-remediation-register.md); ledger Position paragraph for Gate 14 | Work the register |
| Cilium MTU gap: large single-datagram UDP can drop between nodes | `AGENTS.md` Section 2 | Revisit only with a measured need |
| This guide's numbers go stale | Base revision `062933a8`, 2026-10-18 | Refresh with Appendix B whenever a linked record changes status |

## 7. Design Audit (sequential)

Run the steps in order; a later step assumes the earlier ones hold. Each step
names what to check and where. Stop and report any conflict between evidence
sources ([`AGENTS.md`](../AGENTS.md) Section 0).

| Step | Check | Where |
| ---: | --- | --- |
| 1 | Authority chain: contract version and status, Standard version and `ACTIVE` status, ledger rows binding under the "Governing Decisions" conditions | `AGENTS.md`; `plan-and-phase-standard.md` Document control; `gate-ledger.md` |
| 2 | Sequence integrity: 102 identifiers, 93 active, positions 1 to 93 unique, withdrawn and deferred units absent from the sequence | addendum; `docs/verification/units.yaml`; run `scripts/validate-verification-registry.py` |
| 3 | Maturity claims: status only from packet, status record or closure record; no status-only `CLOSED`; no live state inferred from files | Standard Sections 2, 5 and 10; registry limitations |
| 4 | Namespace and workload map against manifests; promotion bundle present before any pod | `docs/architecture/namespace-map*.yaml`; `scripts/lint-namespaces.py`, `scripts/lint-namespace-contract.py` |
| 5 | Tenant isolation at every store: forced RLS, per-transaction binding, adversarial cross-tenant read and write | `tenant-isolation-model.md`; `auth-service-rls-design.md`; service tests |
| 6 | Identity edge: JWKS rotation, ForwardAuth contract, header stripping, fail-closed behavior, spoofing tests | `forwardauth-binding.md`; `scripts/lint-forwardauth-bindings.py`; `scripts/test-forwardauth-isolated.py` |
| 7 | Events: one relay owner per outbox, publish-before-mark and mark-before-publish tests, stream declarations valid and within budget, idempotent consumers | unit 53 and 54 packet; `services/nats-jetstream/` validator |
| 8 | Workflows: queue names match `internal/queues`; recorded histories append-only; tenant ID in every workflow ID; rollback rule respected | queue registry; `services/temporal-worker/` |
| 9 | Data plane and backup: one restore mechanism per data set; no CNPG restore through both Longhorn and PITR; restore drills dated | `AGENTS.md` Section 9; MinIO operations; auth restore method |
| 10 | Secrets: only SOPS + age; KSOPS allowlist matches the Applications that use it; register current; no plaintext in evidence | `scripts/verify-sops-age.py`; `scripts/lint-secret-register.py`; `secret-register.yml` |
| 11 | Ingestion: lifecycle states, quarantine rules, classification read rule, ClamAV and authorization units Verified before admission | ingestion architecture, access model and threat model |
| 12 | Frontend: 7 surfaces, 8 connections, 60 routes; no cross-bundle route; blockers listed and routes disabled rather than mocked | `cd apps/site && npm run verify`; delivery contract |
| 13 | Observability: every unit has an SLO and alert; alert rules have tests; runbooks exist for paged alerts | `tests/vmalert/`; `scripts/validate-monitoring-configs.py`; `docs/runbooks/` |
| 14 | Merge gate: required checks, `CODEOWNERS`, PR governance contract match what the documents claim | `.github/`; `gh api` branch protection; `scripts/lint-pr-governance.py` |
| 15 | Exposure: unit 92 Verified before unit 98; one route at a time; share links and admin routes still disabled | addendum; delivery strategy Sections 7.3 and 8 |
| 16 | Closure: evidence manifest complete and bound to the tested revision; stale or expired evidence demoted; unit 102 cannot waive a missing predecessor | build plan Sections 13 and 16; Standard Section 10 |

## Appendix A: Source documents index

Authority classes: **Authoritative** (governs), **Supporting** (approved or
accepted design), **Evidence** (dated record), **Historical** (superseded, kept
for provenance). Statuses are as written at the base revision.

| Document | Class | Governs |
| --- | --- | --- |
| [`AGENTS.md`](../AGENTS.md) | Authoritative | Operating contract for every harness |
| [`plan-and-phase-standard.md`](plan-and-phase-standard.md) | Authoritative | Plans, phases, units, maturity, closure (4.0.0, `ACTIVE` from the merge of #684, ledger O82) |
| [`build-workflow.md`](build-workflow.md) | Authoritative | The build procedure for one unit |
| [`evidence/gate-ledger.md`](evidence/gate-ledger.md) | Authoritative | Append-only decisions and cluster gates |
| [Build plan v2](Engineering%20Documents/sequential-service-build-plan-v2.md) | Authoritative | Deliverables D1 to D12 and Exit Gates EG1 to EG12 (`APPROVED`, O42) |
| [Unit sequence addendum](Engineering%20Documents/sequential-build-unit-sequence-addendum.md) | Authoritative | Execution positions for 93 active units |
| [`verification/README.md`](verification/README.md), [`units.yaml`](verification/units.yaml) | Supporting | Generated historical status per unit |
| [`governance/`](governance/) | Supporting | Artifact authority, review checklist, entry points, AC-2 register |
| [`Initial Stages Plan.txt`](Engineering%20Documents/Initial%20Stages%20Plan.txt) | Authoritative | Cluster gates 0 to 35 |
| [Archived 2026-09-20 plan](Engineering%20Documents/archive/sequential-service-build-plan.md) | Historical | Unit provenance and the gate crosswalk |
| [`architecture/namespace-map.md`](architecture/namespace-map.md) and `.yaml` | Supporting | Namespaces, waves, promotion invariant |
| [`architecture/tenant-isolation-model.md`](architecture/tenant-isolation-model.md) | Supporting | Tenant boundary (O30) |
| [`architecture/forwardauth-binding.md`](architecture/forwardauth-binding.md) | Supporting | ForwardAuth design and threats |
| [`architecture/auth-service-rls-design.md`](architecture/auth-service-rls-design.md) | Supporting | auth-service RLS |
| [`architecture/ingestion-service-architecture.md`](architecture/ingestion-service-architecture.md), [`ingestion-access-model.md`](architecture/ingestion-access-model.md) | Supporting | Ingestion design and access |
| [`architecture/temporal-task-queue-registry.md`](architecture/temporal-task-queue-registry.md) | Supporting | Temporal queues and versioning |
| [`architecture/site-map-delivery-strategy.md`](architecture/site-map-delivery-strategy.md), [contract JSON](architecture/site-map-delivery-contract.json) | Supporting | Seven surfaces, 60 routes, waves |
| [`architecture/observability-catalogue.md`](architecture/observability-catalogue.md) | Supporting | Target dashboards and alerts |
| [`architecture/capacity-budget.md`](architecture/capacity-budget.md) | Supporting | Capacity |
| [`data-plane/`](data-plane/minio-operations.md) | Supporting | MinIO, Temporal mTLS, network-policy enforcement |
| [`security/`](security/sops-age.md) | Supporting | Secrets, access, ingestion security, remediation register |
| [`operations/`](operations/alert-notification-matrix.md), [`runbooks/`](runbooks/namespace-promotion.md) | Supporting | Alerting and operating procedures |
| Unit packets in [`Engineering Documents/`](Engineering%20Documents/unit-11-node-identity-plan.md) | Per file Status | Unit-level plans (Section 4.2) |
| [`evidence/`](evidence/gate-ledger.md) | Evidence | Closure records, drills, reviews |

## Appendix B: Reproducing the numbers

Run from the repository root at the base revision (or newer, then update the
figures). None of these touches the cluster.

```bash
# Unit counts and historical states (validates the registry and the dashboard)
python3 scripts/validate-verification-registry.py --registry docs/verification/units.yaml --dashboard docs/verification/README.md

# Decision rows in the ledger
grep -cE '^\| O[0-9]+ ' docs/evidence/gate-ledger.md

# SOPS-encrypted secret files
git ls-files | grep -c '\.enc\.ya\?ml$'

# Application source and placeholders
ls services packages/go apps
find kubernetes/applications/file-manager kubernetes/applications/frontend kubernetes/applications/ingestion-service -type f

# NATS streams declared
ls services/nats-jetstream/declarations/streams | wc -l

# Argo CD Applications declared in Git
python3 - <<'EOF'
import glob, yaml
n = 0
for f in glob.glob('gitops/**/*.y*ml', recursive=True) + glob.glob('kubernetes/**/*.y*ml', recursive=True):
    for d in yaml.safe_load_all(open(f, encoding='utf-8')):
        if isinstance(d, dict) and d.get('kind') == 'Application' and str(d.get('apiVersion', '')).startswith('argoproj.io'):
            n += 1
print(n)
EOF

# Route graph totals (7 surfaces, 8 connections, 60 routes)
(cd apps/site && npm run verify)

# Open pull requests and the merge gate (read-only)
gh pr list
gh api repos/veridexaicom-source/Veridex-Platform/branches/main/protection
```
