# Ingestion Service: K3s-HA Reuse and Gap Matrix (D2) <!-- provider-drift-ok: read-only source platform reference, nothing deployed there -->

| Field | Value |
| --- | --- |
| Deliverable | D2 of the Enterprise Ingestion Service plan; evidence for EG1 |
| Proof class | static |
| Source | `services/ingestion-service` in the sibling K3s-HA repository, pinned in `source-provenance.md` (D3) <!-- provider-drift-ok: read-only source platform reference, nothing deployed there --> |
| Pinned commit | `2f269e8a5edc5853827a071a7cc40a6f71b36a6b` |
| Status | `APPROVED` by Daniel Gessel (`gesseld`) on 2026-10-02, by explicit reply "Approve D2 and D3"; no agent review recorded. Authorship of the source stays `ASSUMED` until confirmed in writing. |
| Method | Read the pinned tree with read-only `git show`, `git grep`, and `git ls-tree`. Nothing in the source repository was changed. |

## How to read this

The decision codes are `ADAPT` (port with the named change), `REJECT` (do not
port; rewrite or replace), `DEFER` (decide in a later phase), and `REFERENCE`
(use as a behavior specification, not as code). Every claim about the source
carries a line reference at the pinned commit and the label `VERIFIED` unless
marked otherwise. Absence claims come from searches and are labeled as such.

## Behavior matrix

| # | Behavior | What the source does at the pin | Decision | Gap against the plan | Target |
| --- | --- | --- | --- | --- | --- |
| R1 | Tenant context | `store/postgres.go:72-79` sets `app.current_tenant_id` with `set_config(..., false)`, which is session-wide. `:25-43` resets it when a connection returns to the pool. `VERIFIED` | `ADAPT` | The plan forbids session-wide tenant settings. Use a transaction-local setting and test it with the runtime role. | D11, D12 |
| R2 | Admission path | `service/ingestion_service.go:186-200` reads the whole upload into `make([]byte, size)`. `:272-273` scans it. `:373-400` builds a second full multipart copy in a `bytes.Buffer` and posts it to File Manager. The workflow starts afterward (`:456`). `VERIFIED` | `REJECT` | This is the synchronous in-request saga the plan prohibits. It holds two full copies in memory and acknowledges only after scan and forward. | D19-D22 |
| R3 | ClamAV replies | `clamav/client.go:111-115` returns clean only for `stream: OK`. Every other reply, including an error reply, returns `ScanVirusFound`. `VERIFIED` | `REJECT` | An engine error is recorded as malware. The plan requires `OK`, `FOUND`, `ERROR`, and unknown to be separate outcomes. | D35 |
| R4 | Scanner health | `circuit/circuit.go:48-51` fails closed when Redis cannot prove scanning is allowed. `clamav/signature.go` keeps freshness state in Redis. `VERIFIED` | `ADAPT` | Keep the fail-closed rule. Redis state is transient, which the plan allows. Retained verdict evidence (engine, signature version, time) is missing. | D36 |
| R5 | Content inspection | `riskdetect/riskdetect.go:24-121` checks executable magic bytes (MZ, ELF), scripts, double extensions, macros, and encrypted zips. `validator/validator.go` checks extension and MIME against an allowlist. `VERIFIED` | `ADAPT` | A search for entry-count, nesting, expansion, and path-traversal handling found nothing (absence `ASSUMED` from search). Polyglot and MIME-mismatch policy is not visible. | D30-D34 |
| R6 | Quarantine and rescan | `service/quarantine_admin_service.go:45-62` moves a document from quarantined to scanning and writes an `INTEGRITY_VERIFIED` custody event. No scan is invoked in those lines. `VERIFIED` | `REJECT` | The plan calls this false verification. Rescan must read the retained bytes, scan them, and record the verdict afterward. | D38, D39 |
| R7 | Outbox | `store/outbox.go:53-102` derives a UUID v5 idempotency key and inserts with `ON CONFLICT (idempotency_key) DO NOTHING`. A transactional variant exists. `VERIFIED` | `ADAPT` | Keep the pattern. The envelope needs correlation, causation, trace, schema, and classification fields. | D14, D49 |
| R8 | Workflow start | `temporal/starter.go:20-66` and `ingestion_service.go:39` derive a deterministic workflow ID from the document ID. `ingestion_service.go:491` has `ReconcilePending`. `VERIFIED` | `ADAPT` | Keep the deterministic ID but move it to the shared package, and start only after trusted promotion commits. | D46-D48 |
| R9 | Service authentication | `authclient/client.go` mints per-tenant service tokens with a cache. `ingestion_service.go:361-370` falls back to forwarding the caller's JWT when minting fails. `VERIFIED` | `ADAPT` | Remove the fallback. The plan forbids downgrading to a caller JWT. Add the clearance, department, and revocation claims from D98. | D16 |
| R10 | Internal API key | `middleware/service_auth.go` compares a static shared key in `X-Internal-API-Key` with a constant-time check. `VERIFIED` | `ADAPT` | Keep the constant-time idiom. The workload identity mechanism is undecided (plan residual risk), so the key is an interim only. | D16, D69 |
| R11 | Upload policy and limits | `store/upload_policies.go` and `handler/admin_handler.go` hold tenant policy. `handler/upload_ceiling_test.go` specifies request ceilings. `VERIFIED` | `ADAPT` | Per-user concurrency, byte-rate limits, and global capacity backpressure are not present in the files read. | D13, D23, D24 |
| R12 | Bulk and resumable sessions | `store/bulk_upload.go`, `store/upload_batch.go`, `service/bulk_upload.go`, and `client_sync_subprocess_test.go` implement batches and finalization. `VERIFIED` | `ADAPT` | Needs one label per batch, per-file idempotent results, and finalization into asynchronous admission. | D55-D60 |
| R13 | Derived documents API | `service/internal_document_service.go:13-32` lets File Manager ask the ingestion service to create a derived document row. `VERIFIED` | `DEFER` | The plan gives trusted registration to File Manager. The ownership of the `documents` table between the two services must be decided. | D42 |
| R14 | Observability | `metrics/metrics.go:14` uses a `tenant` label. `tracing/tracing.go`, `middleware/rfc7807.go`, and `handler/health.go` exist. `VERIFIED` | `ADAPT` | Review the tenant label for cardinality and for invariants 12 and 18. Add redaction and the SLI metrics. | D17, D65 |
| R15 | Swagger UI | `handler/swaggerui/` vendors a 1.4 MB bundle. `VERIFIED` | `REJECT` | Not needed. It adds third-party code whose license is not recorded. | none |
| R16 | Load harness | `cmd/loadtest/main.go` and `Dockerfile.loadtest`. `VERIFIED` | `ADAPT` | Must exercise the asynchronous API and a mixed-level corpus. | D27 |
| R17 | Build and config | `go.mod` (Go 1.26.0), `config/config.go`, `Dockerfile`, `.golangci.yml`, `Makefile`. `VERIFIED` | `ADAPT` | Module path must change. The Go version matches `services/auth-service`. Re-pin the image by digest. Audit dependency licenses before import. | D9, D79 |
| R18 | Classification, department, eyes-only | `git grep` for classification, eyes-only, clearance, and department across the service finds no matches. `VERIFIED` (search) | new build | The whole access model has no source to port. | D96-D105 |

## Gaps with no source to port

| Gap | Plan deliverables |
| --- | --- |
| Durable raw zone and streaming admission with bounded memory | D18-D24 |
| Orphan raw-object reconciler and raw retention | D25, D26 |
| Scanner worker with retry and bounded concurrency | D37 |
| Quarantine isolation and custody | D38 |
| Idempotent raw-to-trusted promotion and its reconciliation | D43-D45 |
| Bounded archive parser | D33 |
| Per-level storage and keys, break-glass | D101, D105 |

## Totals

File-level decisions are in `source-provenance.md`. At the pin, the service has
74 files. `ADAPT` 40, `PORT-WITH-SUBJECT` 9, `REFERENCE` 8, `DEFER` 5, `REJECT` 12.

## EG1 status

EG1 requires a retrievable pinned commit and every imported behavior classified.
The commit is verified retrievable (see D3), and all 74 files carry a decision.
EG1 is met for this matrix: it was approved on 2026-10-02. No code may be
imported until D3's import preconditions are met.
