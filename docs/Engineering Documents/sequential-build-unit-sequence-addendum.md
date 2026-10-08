# Sequential Build Unit Sequence — Addendum

**Status:** Approved supporting index (repository owner, 2026-10-07; ledger O42); the Enterprise File Manager ordering constraints added on 2026-10-07 are PROPOSED until the repository owner approves the pull request that carries them  
**Created:** 2026-10-06  
**Governing document:** [`sequential-service-build-plan-v2.md`](sequential-service-build-plan-v2.md)  
**Historical source:** [`archive/sequential-service-build-plan.md`](archive/sequential-service-build-plan.md) (superseded)

This addendum accounts for all 102 immutable unit IDs. The first table contains
the 93 active units in dependency-valid execution order. Execution position is
not the unit ID: IDs remain stable for historical references and evidence.
Units 16, 17, 18, 23 and 35–37 are withdrawn and units 21 and 22 are deferred.
All of them appear in the separate registry after the active sequence; they are
not executable prerequisites.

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
| 16 | 19 | Traefik data plane | D3 |
| 17 | 20 | Traefik configuration | D3 |
| 18 | 42 | MinIO | D5 |
| 19 | 25 | Loki | D4 |
| 20 | 27 | VictoriaMetrics/VMSingle | D4 |
| 21 | 32 | kube-state-metrics | D4 |
| 22 | 34 | node-exporter | D4 |
| 23 | 28 | VMAgent | D4 |
| 24 | 33 | metrics-server | D4 |
| 25 | 24 | Audit policy | D4 |
| 26 | 26 | Fluent Bit audit pipeline and WORM transport foundation | D4 |
| 27 | 30 | Alertmanager and Alert Sink | D4 |
| 28 | 29 | VMAlert | D4 |
| 29 | 31 | Grafana | D4 |
| 30 | 38 | CloudNativePG operator | D5 |
| 31 | 39 | PostgreSQL CNPG cluster | D5 |
| 32 | 40 | PostgreSQL backup/PITR | D5 |
| 33 | 41 | Migration Runner | D5 |
| 34 | 43 | NATS chart/service | D5 |
| 35 | 44 | NATS supplemental manifests | D5 |
| 36 | 45 | Redis | D5 |
| 37 | 46 | Temporal Server | D5 |
| 38 | 47 | Qdrant | D5 |
| 39 | 48 | Meilisearch | D5 |
| 40 | 49 | Memgraph | D5 |
| 41 | 50 | Ollama | D5 |
| 42 | 51 | Auth Service | D6 |
| 43 | 52 | Traefik ForwardAuth activation | D6 |
| 44 | 53 | Transactional Outbox contract | D6 |
| 45 | 54 | Outbox Relay ownership decision and implementation | D6 |
| 46 | 56 | ClamAV ingestion capability | D7 |
| 47 | 69 | Processing Authorization Mode Contracts | D8 |
| 48 | 74 | Governance Service | D8 |
| 49 | 75 | Metadata Service | D8 |
| 50 | 76 | Policy Service | D8 |
| 51 | 70 | Processing Authorization Service | D8 |
| 52 | 77 | Rule Service | D8 |
| 53 | 78 | HITL Service | D8 |
| 54 | 55 | Ingestion Service | D7 |
| 55 | 57 | File Manager | D7 |
| 56 | 58 | Preview Service | D7 |
| 57 | 59 | Client Sync Service | D7 |
| 58 | 60 | Notification Service | D7 |
| 59 | 61 | OCR Service | D7 |
| 60 | 62 | NLP Preprocessing Service | D7 |
| 61 | 63 | Embedding Service | D7 |
| 62 | 64 | Cross-Encoder Service | D7 |
| 63 | 65 | Enrichment compatibility boundary | D7 |
| 64 | 71 | Processing Authorization Reconciler | D8 |
| 65 | 72 | Processing Authorization Mode Service | D8 |
| 66 | 73 | Processing Authorization Mode Health | D8 |
| 67 | 66 | Temporal Workers | D7 |
| 68 | 67 | Data Consistency Service | D7 |
| 69 | 68 | Marker Worker disposition gate | D7 |
| 70 | 79 | Search Service | D9 |
| 71 | 80 | Search Gateway | D9 |
| 72 | 81 | LiteLLM Gateway | D9 |
| 73 | 82 | RAG Retriever | D9 |
| 74 | 83 | RAG Re-Ranker | D9 |
| 75 | 94 | Prompt-Injection Detection | D9 |
| 76 | 96 | LLM Input/Output PII Redaction | D9 |
| 77 | 84 | RAG Context Builder | D9 |
| 78 | 95 | LLM Output Moderation | D9 |
| 79 | 85 | RAG Orchestrator | D9 |
| 80 | 86 | WORM Audit Shipping completion | D10 |
| 81 | 87 | Webhook Delivery Service | D10 |
| 82 | 88 | Billing Service | D10 |
| 83 | 89 | RLHF Pipeline | D10 |
| 84 | 90 | Model and Embedding Drift Monitor | D10 |
| 85 | 91 | Backup Orchestrator | D10 |
| 86 | 92 | Automated Restore Validation | D10 |
| 87 | 93 | GDPR Deletion Orchestrator | D10 |
| 88 | 97 | Workload scaling policies | D11 |
| 89 | 98 | External-route activation | D11 |
| 90 | 99 | End-to-end document workflow | D11 |
| 91 | 100 | Orphan cleanup decision: ingress-nginx | D11 |
| 92 | 101 | Orphan cleanup decision: kube-prometheus-stack | D11 |
| 93 | 102 | Production sign-off | D12 |

## Withdrawn and deferred unit registry

These identifiers remain reserved for provenance. They have no execution position
and no downstream unit may depend on them.

| Unit ID | Unit | Disposition |
| ---: | --- | --- |
| 35 | Velero CRDs | Withdrawn by gate-ledger decision O5; native recovery paths retained |
| 36 | Velero controller | Withdrawn by gate-ledger decision O5 |
| 37 | Velero resources and schedules | Withdrawn by gate-ledger decision O5 |
| 17 | Vault | Withdrawn by gate-ledger decision O43; SOPS + age remains the single secret mechanism |
| 18 | Vaultwarden | Withdrawn by gate-ledger decision O43; not a platform component |
| 16 | Reflector | Withdrawn by gate-ledger decision O44; certificates are issued per namespace |
| 23 | Headlamp | Withdrawn by gate-ledger decision O44; kubectl and the Argo CD UI remain the operator surfaces |
| 21 | CrowdSec | Deferred by gate-ledger decision O44; decide by ADR before the unit 98 external-route gate |
| 22 | KEDA control plane | Deferred by gate-ledger decision O44; revisit at unit 97 if measurements show a need |

In the four rows above for units 16, 23, 21 and 22 the owner's instruction (O44) is only "drop" (16, 23) or "defer" (21, 22). The reasons, the decide-by points and the revisit points after the semicolons are builder-proposed and have not been separately confirmed by the owner.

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
