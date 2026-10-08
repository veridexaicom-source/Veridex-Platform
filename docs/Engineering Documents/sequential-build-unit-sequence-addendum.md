# Sequential Build Unit Sequence — Addendum

**Status:** Approved supporting index (repository owner, 2026-10-07; ledger O42); the Enterprise File Manager ordering constraints added on 2026-10-07 are PROPOSED until the repository owner approves the pull request that carries them  
**Created:** 2026-10-06  
**Governing document:** [`sequential-service-build-plan-v2.md`](sequential-service-build-plan-v2.md)  
**Historical source:** [`archive/sequential-service-build-plan.md`](archive/sequential-service-build-plan.md) (superseded)

This addendum accounts for all 102 immutable unit IDs. The first table contains
the 99 active units in dependency-valid execution order. Execution position is
not the unit ID: IDs remain stable for historical references and evidence.
Units 35–37 are withdrawn and appear in the separate registry after the active
sequence; they are not executable prerequisites.

An earlier unit reaching a repository-only state does not authorize later units
to skip maturity states. At every row, promotion still requires the cumulative
Specified, Coded, Declared, Reconciled, Running, and Verified rules in the
governing document.

## Active execution sequence

| Position | Unit ID | Unit | Governing deliverable |
| ---: | ---: | --- | --- |
| 1 | 1 | Baseline capture and target-context lock | D1 |
| 2 | 2 | Architecture reconciliation decision | D1 |
| 3 | 11 | Node identity and addressing (no cloud controller) | D2 |
| 4 | 7 | Cilium core | D2 |
| 5 | 10 | CoreDNS | D2 |
| 6 | 3 | Argo CD control plane | D2 |
| 7 | 4 | Root app-of-apps alignment | D2 |
| 8 | 5 | Namespaces and security labels | D2 |
| 9 | 6 | RBAC and service accounts | D2 |
| 10 | 8 | Cilium Envoy and Hubble Peer | D2 |
| 11 | 9 | Hubble Relay repair | D2 |
| 12 | 12 | Longhorn and storage classes | D2 |
| 13 | 15 | Canonical secret mechanism: SOPS + age | D3 |
| 14 | 13 | cert-manager CRDs/controller | D3 |
| 15 | 14 | Route 53 DNS-01 and the `letsencrypt-dns` issuer | D3 |
| 16 | 16 | Reflector | D3 |
| 17 | 17 | Vault | D3 |
| 18 | 19 | Traefik data plane | D3 |
| 19 | 20 | Traefik configuration | D3 |
| 20 | 18 | Vaultwarden | D3 |
| 21 | 42 | MinIO | D5 |
| 22 | 25 | Loki | D4 |
| 23 | 21 | CrowdSec | D3 |
| 24 | 27 | VictoriaMetrics/VMSingle | D4 |
| 25 | 32 | kube-state-metrics | D4 |
| 26 | 34 | node-exporter | D4 |
| 27 | 28 | VMAgent | D4 |
| 28 | 33 | metrics-server | D4 |
| 29 | 22 | KEDA control plane | D3 |
| 30 | 23 | Headlamp | D3 |
| 31 | 24 | Audit policy | D4 |
| 32 | 26 | Fluent Bit audit pipeline and WORM transport foundation | D4 |
| 33 | 30 | Alertmanager and Alert Sink | D4 |
| 34 | 29 | VMAlert | D4 |
| 35 | 31 | Grafana | D4 |
| 36 | 38 | CloudNativePG operator | D5 |
| 37 | 39 | PostgreSQL CNPG cluster | D5 |
| 38 | 40 | PostgreSQL backup/PITR | D5 |
| 39 | 41 | Migration Runner | D5 |
| 40 | 43 | NATS chart/service | D5 |
| 41 | 44 | NATS supplemental manifests | D5 |
| 42 | 45 | Redis | D5 |
| 43 | 46 | Temporal Server | D5 |
| 44 | 47 | Qdrant | D5 |
| 45 | 48 | Meilisearch | D5 |
| 46 | 49 | Memgraph | D5 |
| 47 | 50 | Ollama | D5 |
| 48 | 51 | Auth Service | D6 |
| 49 | 52 | Traefik ForwardAuth activation | D6 |
| 50 | 53 | Transactional Outbox contract | D6 |
| 51 | 54 | Outbox Relay ownership decision and implementation | D6 |
| 52 | 56 | ClamAV ingestion capability | D7 |
| 53 | 69 | Processing Authorization Mode Contracts | D8 |
| 54 | 74 | Governance Service | D8 |
| 55 | 75 | Metadata Service | D8 |
| 56 | 76 | Policy Service | D8 |
| 57 | 70 | Processing Authorization Service | D8 |
| 58 | 77 | Rule Service | D8 |
| 59 | 78 | HITL Service | D8 |
| 60 | 55 | Ingestion Service | D7 |
| 61 | 57 | File Manager | D7 |
| 62 | 58 | Preview Service | D7 |
| 63 | 59 | Client Sync Service | D7 |
| 64 | 60 | Notification Service | D7 |
| 65 | 61 | OCR Service | D7 |
| 66 | 62 | NLP Preprocessing Service | D7 |
| 67 | 63 | Embedding Service | D7 |
| 68 | 64 | Cross-Encoder Service | D7 |
| 69 | 65 | Enrichment compatibility boundary | D7 |
| 70 | 71 | Processing Authorization Reconciler | D8 |
| 71 | 72 | Processing Authorization Mode Service | D8 |
| 72 | 73 | Processing Authorization Mode Health | D8 |
| 73 | 66 | Temporal Workers | D7 |
| 74 | 67 | Data Consistency Service | D7 |
| 75 | 68 | Marker Worker disposition gate | D7 |
| 76 | 79 | Search Service | D9 |
| 77 | 80 | Search Gateway | D9 |
| 78 | 81 | LiteLLM Gateway | D9 |
| 79 | 82 | RAG Retriever | D9 |
| 80 | 83 | RAG Re-Ranker | D9 |
| 81 | 94 | Prompt-Injection Detection | D9 |
| 82 | 96 | LLM Input/Output PII Redaction | D9 |
| 83 | 84 | RAG Context Builder | D9 |
| 84 | 95 | LLM Output Moderation | D9 |
| 85 | 85 | RAG Orchestrator | D9 |
| 86 | 86 | WORM Audit Shipping completion | D10 |
| 87 | 87 | Webhook Delivery Service | D10 |
| 88 | 88 | Billing Service | D10 |
| 89 | 89 | RLHF Pipeline | D10 |
| 90 | 90 | Model and Embedding Drift Monitor | D10 |
| 91 | 91 | Backup Orchestrator | D10 |
| 92 | 92 | Automated Restore Validation | D10 |
| 93 | 93 | GDPR Deletion Orchestrator | D10 |
| 94 | 97 | Workload scaling policies | D11 |
| 95 | 98 | External-route activation | D11 |
| 96 | 99 | End-to-end document workflow | D11 |
| 97 | 100 | Orphan cleanup decision: ingress-nginx | D11 |
| 98 | 101 | Orphan cleanup decision: kube-prometheus-stack | D11 |
| 99 | 102 | Production sign-off | D12 |

## Withdrawn unit registry

These identifiers remain reserved for provenance. They have no execution position
and no downstream unit may depend on them.

| Unit ID | Unit | Disposition |
| ---: | --- | --- |
| 35 | Velero CRDs | Withdrawn by gate-ledger decision O5; native recovery paths retained |
| 36 | Velero controller | Withdrawn by gate-ledger decision O5 |
| 37 | Velero resources and schedules | Withdrawn by gate-ledger decision O5 |

## Ordering constraints represented

- Unit 11 precedes Cilium, DNS, Argo, and storage assumptions tied to node identity.
- Unit 15 precedes cert-manager consumers and Route 53 issuer material.
- Unit 42 precedes durable Loki/WORM use and the CNPG backup-provider dependency.
- Units 56, 70, and 78 precede unit 55 so ingestion cannot admit unsafe or
  unauthorized production processing.
- Units 94 and 96 precede unit 84; unit 95 precedes unit 85.
- Unit 92 precedes external-route activation at unit 98.
- Enterprise File Manager scope (governing plan Sections 8.6 and 8.7) is carried
  by existing units and adds no unit or position:
  - Unit 56 precedes unit 58, so Office conversion is never enabled before the
    malware scan is Verified.
  - Units 53 and 54 precede unit 57, so file operations publish events through a
    proven outbox and relay.
  - Unit 75 precedes unit 57 for tag, favorite, comment, and lock behavior; unit
    48 precedes units 79 and 80; unit 61 precedes unit 79 for OCR text indexing.
  - Share links activate only after units 51-54, unit 92, and the unit 98
    external-route gate.
  - Unit 60 follows unit 51, so password-reset mail uses a bounded provider
    contract until unit 60 exists; this is not a precedence edge.
  - Source identifiers (F1-F33, O-00 to O-05, T-*, D-*.*.*, EG-A* to EG-F*) never
    replace unit IDs, and they are not execution positions.
- Unit 102 is terminal and depends on every other active unit; a missing or
  non-Verified predecessor blocks sign-off.

This serialization is conservative. Independent units may be developed in
parallel, but promotion evidence must respect every prerequisite and the listed
barriers. Argo sync order alone is not evidence that a preceding unit is Running
or Verified.

## Unit register

One row per expanded unit (`docs/plan-and-phase-standard.md` Section 2). A unit
without a row has not been expanded. Status comes only from the linked packet,
status record or closure record.

| Unit | Packet or record | Status | Effective maturity | Last verified revision | Updated (UTC) |
| --- | --- | --- | --- | --- | --- |
| 11 | [unit-11-node-identity-plan.md](unit-11-node-identity-plan.md) | `PLANNED` | `Coded` | Not yet verified | 2026-10-08 |
