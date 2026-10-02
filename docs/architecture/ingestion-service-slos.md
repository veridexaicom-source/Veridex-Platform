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
| Orphan raw object with no database record | Deleted after a 24-hour reconciliation grace, except under a post-restore hold: then held until reconciliation finishes and the operator disposes of it |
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

## Capacity model (provisional)

The approach was approved on 2026-10-02: a conservative provisional model from
the measured idle platform, re-baselined at EG43. The numbers below are
`PROPOSED`. They take effect when Daniel Gessel confirms them.

Measured baseline (`VERIFIED` 2026-09-15 in `docs/architecture/capacity-budget.md`):
5 nodes, 24 vCPU, about 50 GiB allocatable memory, and 900m CPU and 446Mi
memory requested across the cluster.

| Component | Replicas | CPU request / limit | Memory request / limit |
| --- | --- | --- | --- |
| Admission API | 2 | 250m / 1 | 256Mi / 512Mi |
| Scanner worker with ClamAV | 2 | 500m / 2 | 2Gi / 3Gi |
| Promotion worker, relay, reconciler (each) | 1 | 100m / 500m | 128Mi / 256Mi |

Requests total about 1.8 CPU and 4.9 GiB, roughly 7.5% of CPU and 10% of memory.
The scanner figure is `ASSUMED`: ClamAV loads its signature database into memory.

| Limit | Provisional value (`ASSUMED`) |
| --- | --- |
| Maximum file size | 100 MiB |
| Concurrent uploads | 4 per tenant, 2 per user |
| Admission byte rate | 10 MiB/s per tenant |
| Concurrent admissions, global | 16 |
| Concurrent scans, global | 4 |
| Raw bytes outstanding | 10 GiB per tenant |
| Raw zone hard cap | 10% of usable object-store capacity (the value is `UNKNOWN` until read from the storage budget) |
| Queue-age backpressure | 10 minutes, five times the provisional scan latency target |

## Open

- Capacity numbers above await Daniel Gessel's confirmation.
- Backup retention schedule: `UNKNOWN` until D71.
- State-age thresholds that define a stuck non-terminal record are `UNKNOWN`; set them before Phase IS-2.
