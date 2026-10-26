# Ingestion Service SLOs and Retention

| Field | Value |
| --- | --- |
| Status | `PARTIALLY APPROVED` as provisional: the v0.15 amendment was approved by Daniel Gessel (`gesseld`) on 2026-10-26, by typed message naming pull request 754 and `bb287248906aae71042456d79eec42fb5d1c53fc` (https://github.com/veridexaicom-source/Veridex-Platform/pull/754#issuecomment-6406046552) (the rows marked v0.15, as provisional values) |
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
| Capacity model | Table below | Measured inputs; limits `ASSUMED` |
| v0.15 values: quarantine review age (alert 24 hours, page 72 hours), open appeal cap 90 days, allowlist entry expiry 30 days at most, API deprecation notice 90 days, usage bytes rounded up to 100 MiB, usage floor 5 documents | Owner decision OD-2, 2026-10-25 (pull request 752) | `ASSUMED`; not yet measured |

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

Executive Only values are defined but the level cannot be admitted yet (see the
access model). Executive Only is for C-level and board content, and board records often need
longer retention than these values, so counsel confirms them first.

| Data class | Public, Internal | Confidential | Restricted | Executive Only |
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
| Quarantine review age (v0.15, D110) | No document waits longer than 24 h for review; alert at 24 h, page at 72 h |

## Capacity model (provisional)

The approach was approved on 2026-10-02: a conservative provisional model from
measured data, re-baselined at EG43. Daniel Gessel confirmed the capacity numbers
below as provisional values on 2026-10-02 (reply "Confirm capacity numbers").

Measured inputs:

- Nodes (`VERIFIED` 2026-09-15, `docs/architecture/capacity-budget.md`): two
  workers with 7.5 vCPU and about 15.6 GiB each, three control planes with 3 vCPU
  and 6.7 GiB each; 900m CPU and 446Mi memory requested across the cluster.
- Object store (`VERIFIED`, gate 13 evidence): four 150 GiB volumes with EC:2,
  so about 300 GiB usable, shared by every service.

| Component | Replicas | CPU request / limit | Memory request / limit |
| --- | --- | --- | --- |
| Admission API | 2 | 250m / 1 | 256Mi / 512Mi |
| Scanner worker with ClamAV | 2 | 500m / 2 | 2Gi / 3Gi |
| Promotion worker, relay, reconciler (each) | 1 | 100m / 500m | 128Mi / 256Mi |

Requests total about 1.8 CPU and 4.9 GiB. That is about 7.5% of cluster CPU and
10% of memory, or about 12% and 16% of the two workers alone. The scanner figure
is `ASSUMED`: ClamAV loads its signature database into memory. Spread replicas
across both workers (D68).

| Limit | Provisional value (`ASSUMED`) |
| --- | --- |
| Maximum file size | 100 MiB |
| Resumable session size | 1 GiB |
| Bulk batch | 100 files and 1 GiB |
| Concurrent uploads | 4 per tenant, 2 per user |
| Admission byte rate | 10 MiB/s per tenant |
| Concurrent admissions, global | 16 |
| Concurrent scans, global | 4 |
| Raw bytes outstanding | 5 GiB per tenant |
| Raw zone hard cap | 30 GiB, 10% of usable object capacity |
| Quarantine zone hard cap | 15 GiB, 5% of usable object capacity |
| Queue-age backpressure | 10 minutes, five times the provisional scan latency target |

The raw cap leaves the other 90% for trusted documents and every other service.
The existing object-store write-stop threshold (gate 24) stays the final guard.

## State-age thresholds (confirmed as provisional)

These define a stuck record for the "zero stuck records" target and bound the
retry and reconciliation paths. They are `ASSUMED`, about ten times the
provisional latency targets. Daniel Gessel confirmed them as provisional values on
2026-10-03 (reply "Confirm thresholds"). They are re-baselined at EG43.

| State or flag | Stuck after |
| --- | --- |
| `RAW_STORED`, `SCAN_PENDING`, `RESCAN_PENDING` | 15 minutes |
| `SCANNING`, `RESCANNING` | 15 minutes |
| `PROMOTION_PENDING` | 10 minutes |
| `PROMOTED` before the workflow starts | 5 minutes |
| `PROCESSING` | 1 hour (the workflow duration is out of scope here) |
| `PROCESSING_FAILED` automatic restarts | 3, then page |
| `FINALIZING` | 5 minutes |
| `label_move_pending` | 15 minutes |
| `deleting` | 1 hour |
| `retry_wait` | 24 hours, then `reconciliation_required` |
| `reconciliation_required` | Page at 1 hour; the default is retain, deny access, page |

## Open

- Backup retention schedule: `UNKNOWN` until D71.
