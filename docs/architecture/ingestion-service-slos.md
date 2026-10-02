# Ingestion Service SLOs and Retention

| Field | Value |
| --- | --- |
| Status | `PARTIALLY APPROVED` as provisional |
| Deliverable | D6 of the Enterprise Ingestion Service plan |
| Approver | Daniel Gessel (`gesseld`), 2026-10-02, under the sole-operator exception in `ingestion-access-model.md` |
| Rule | Values are provisional and re-baselined from measurements at EG43 and confirmed at EG59 |

## Approved as provisional

| Value | Setting | Basis |
| --- | --- | --- |
| Maximum revocation lag | 5 minutes | `ASSUMED`; not yet measured |
| Label review period | 12 months for Confidential and above | `ASSUMED`; not yet measured |

## Proposed, not yet approved

These come from the observability section of the plan and remain proposals.

| SLI | Proposed target |
| --- | --- |
| Durable admission availability | 99.9% |
| Admission latency | p95 <= 5s excluding client transfer |
| Scan verdict latency | p95 <= 2m |
| Promotion latency | p95 <= 1m after clean verdict |
| Dispatch latency | p95 <= 30s after promotion |
| Stuck non-terminal records | Zero older than the state threshold |
| Cross-tenant and access-control violations | Zero |

## Open

- Retention per level (raw, quarantine, trusted, events, evidence): `UNKNOWN`.
  It needs a product or legal decision. EG5 cannot pass until it is set.
- Capacity model and per-tenant quotas: `UNKNOWN` until measured.
- Tenant erasure and legal-hold rules: `UNKNOWN`.
