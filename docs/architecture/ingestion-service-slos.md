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
| Retention per level and per data class | Tables below | `DOCUMENTED` common practice; not checked against any jurisdiction |
| SLO targets | Table below | `ASSUMED`; from the plan, not measured |

## Retention

Approved as provisional on 2026-10-02 when Daniel Gessel asked for best-practice
values. Principles: keep each copy only as long as its purpose needs
(storage limitation), keep fewer and shorter-lived copies of more sensitive
data, keep security records longer than the content they describe, and let a
legal hold override every deletion. The values follow common practice (for
example GDPR storage limitation and NIST SP 800-53 audit-record retention)
and are not legal advice. Counsel or the product owner must confirm them
before any real Confidential-or-above content is admitted, which is the same
expiry as the sole-operator exception.

### By classification level

Top Secret values are defined but the level cannot be admitted yet (see the
access model).

| Data class | Public, Internal | Confidential | Restricted | Top Secret |
| --- | --- | --- | --- | --- |
| Raw copy after registry-confirmed promotion | 7 days | 72 hours | 24 hours | 24 hours |
| Quarantined bytes (infected or rejected) | 30 days | 30 days | 14 days | 14 days |
| Verdict, custody, label-history, and access records | 1 year | 3 years | 7 years | 7 years |

### Level-independent

| Data class | Retention |
| --- | --- |
| Raw bytes of an incomplete upload session | Aborted after 24 hours idle |
| Orphan raw object with no database record | Deleted after a 24-hour reconciliation grace |
| Upload session records after completion | 30 days |
| Idempotency keys | 7 days |
| Outbox rows after the relay confirms publish | 7 days; unsent rows are never deleted |
| JetStream replay window | 7 days |
| Dead-letter queue entries | 14 days, then operator disposition |
| Break-glass records | 7 years |
| Trusted documents | The tenant's retention policy; default is until the tenant deletes them |
| Deleted trusted documents | 30-day soft delete, then purge |
| Backups | Expire on the D71 schedule; a deletion is complete only when backups expire (`UNKNOWN` until D71 sets the schedule) |
| Logs and metrics | Set by the monitoring stack; the plan forbids classified fields in them, so no level-specific rule applies |

### Deletion rules

- A legal hold suspends every deletion above for the held documents and
  records, and is itself recorded.
- A tenant erasure request deletes content, filenames, and owner links at once,
  except where a legal hold applies. It keeps a minimal tombstone (document ID,
  level, timestamps) and the audit trail without personal data, so custody
  integrity survives.
- Nothing deletes a document's only durable copy before promotion is confirmed
  (invariant 13).

## SLO targets

Approved as provisional by Daniel Gessel on 2026-10-02. They come from the
observability section of the plan, are not measured, and are re-baselined at
EG43 and confirmed at EG59.

| SLI | Provisional target |
| --- | --- |
| Durable admission availability | 99.9% |
| Admission latency | p95 <= 5s excluding client transfer |
| Scan verdict latency | p95 <= 2m |
| Promotion latency | p95 <= 1m after clean verdict |
| Dispatch latency | p95 <= 30s after promotion |
| Stuck non-terminal records | Zero older than the state threshold |
| Cross-tenant and access-control violations | Zero |

## Open

- Capacity model and per-tenant quotas: `UNKNOWN` until measured.
- Backup retention schedule: `UNKNOWN` until D71.
- State-age thresholds that define a stuck non-terminal record are `UNKNOWN`; set them before Phase IS-2.
