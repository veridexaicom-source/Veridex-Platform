# Ingestion Service: Source Provenance and File Inventory (D3)

| Field | Value |
| --- | --- |
| Deliverable | D3 of the Enterprise Ingestion Service plan; evidence for EG1 |
| Proof class | static |
| Status | `APPROVED` by Daniel Gessel (`gesseld`) on 2026-10-02, by explicit reply "Approve D2 and D3"; no agent review recorded. Authorship of the source stays `ASSUMED` until confirmed in writing. |
| Depends on | D2 (`reuse-matrix.md`) |

## Pinned source

| Item | Value | Label |
| --- | --- | --- |
| Repository | `https://github.com/caribrefresh-source/k3s-ha` (read-only reference; never a change target) | `VERIFIED` (`git remote -v`) <!-- provider-drift-ok: read-only source platform reference, nothing deployed there --> |
| Pinned commit | `2f269e8a5edc5853827a071a7cc40a6f71b36a6b` | `VERIFIED` |
| Tree of `services/ingestion-service` at the pin | `17437520978f16cddfc803bd78ccea2e0163fce3` | `VERIFIED` (`git rev-parse <commit>:services/ingestion-service`) |
| Commit date | 2026-09-11 | `VERIFIED` |
| Retrievable | Yes: `git ls-remote origin refs/heads/main` returned the pinned commit as the head of `main` on 2026-10-02 | `VERIFIED` |
| Last change to the service | `c8432f5fa62a5f0348fa5fa794d893f5e9b6ca3d` on 2026-09-09 | `VERIFIED` |

The local K3s-HA checkout was on a feature branch at `b04fc347e3b6`, which is <!-- provider-drift-ok: read-only source platform reference, nothing deployed there -->
not an ancestor of `origin/main` and is not on any remote branch. That commit is
not retrievable, so it is not the pin. The pin is the head of `main`.

To reproduce the inventory, run this against any K3s-HA clone that has the pin: <!-- provider-drift-ok: read-only source platform reference, nothing deployed there -->

```bash
git ls-tree -r -l 2f269e8a5edc5853827a071a7cc40a6f71b36a6b services/ingestion-service
```

The blob prefixes below are the first 12 characters of each blob SHA.

## Ownership and license

| Finding | Label |
| --- | --- |
| Commits touching the service: 24 by `caribrefresh-source <caribrefresh@gmail.com>`, 10 by CI bots (`ci-bot@entrepeai.com`, `ci@entrepeai.com`) (`git shortlog -sne`). No other human author. | `VERIFIED` <!-- provider-drift-ok: read-only source platform reference, nothing deployed there --> |
| The service code is therefore authored by the repository owner, who is also the Veridex owner. The commit email matches the owner's account, and many commits carry `Co-Authored-By: Claude` trailers (see `phase-is-1/entry-conditions.md`, section 4). | `ASSUMED`; the owner still has to confirm authorship and reuse rights in writing |
| The repository's `LICENSE.txt` is a Business Source License text naming Terraform as the Licensed Work. It does not describe a license for the service code. | `VERIFIED` (first 15 lines read) |
| The service carries no license file of its own. | `VERIFIED` (tree listing) |
| Licenses of third-party Go dependencies (17 direct, listed below) have not been audited. | `UNKNOWN` |
| `internal/handler/swaggerui/` vendors a third-party bundle with no recorded license. | `VERIFIED` (listing); rejected below |

## Direct Go dependencies (`go.mod` at the pin)

`go-chi/chi/v5 v5.2.1`, `google/uuid v1.6.0`, `jackc/pgx/v5 v5.10.0`,
`kelseyhightower/envconfig v1.4.0`, `lestrrat-go/jwx/v2 v2.1.3`,
`prometheus/client_golang v1.20.5`, `redis/rueidis v1.0.54`,
`sony/gobreaker v1.0.0`, `otelhttp v0.58.0`, `otel v1.44.0`,
`otlptracegrpc v1.44.0`, `otel/sdk v1.44.0`, `otel/trace v1.44.0`,
`go.temporal.io/api v1.43.0`, `go.temporal.io/sdk v1.31.0`,
`golang.org/x/sync v0.22.0`, `golang.org/x/time v0.3.0`.

## Import preconditions (all must hold before any code is ported)

1. D2 and this document are approved by Daniel Gessel.
2. Dependency licenses are audited and recorded (`UNKNOWN` above).
3. The Go module path is rewritten. Every import and `go.mod` carry the old
   `k3s-ha` module path, which the repository's required provider-drift lint <!-- provider-drift-ok: read-only source platform reference, nothing deployed there -->
   rejects.
4. Provider strings are removed: `cmd/server/main.go:227` names the old public
   hostname in a comment.
5. `go.sum` is regenerated, never copied.
6. Ported files keep their source path and blob prefix in the commit message.
7. Per the plan, D4 (threat model) and the D1 transaction boundaries are
   reviewed first.

## File inventory

Decisions: `ADAPT`, `PORT-WITH-SUBJECT` (port only together with the code it
tests), `REJECT`, `DEFER`, `REFERENCE`. Totals: ADAPT 40, DEFER 5, PORT-WITH-SUBJECT 9, REFERENCE 8, REJECT 12; total 74. The D2 column gives
the behavior row in `reuse-matrix.md`.

| File | Bytes | Blob | Decision | D2 | Target | Note |
| --- | ---: | --- | --- | --- | --- | --- |
| `.golangci.yml` | 200 | `4ea343319381` | ADAPT | R17 | D9 | align with the repository lint settings |
| `Dockerfile` | 473 | `674a1c778880` | ADAPT | R17 | D79 | re-pin base image by digest; non-root |
| `Dockerfile.loadtest` | 361 | `2d8223a2b269` | ADAPT | R16 | D27 | load harness image |
| `Makefile` | 411 | `2ca97de86c40` | DEFER | R17 | D9 | decide with the module layout |
| `cmd/loadtest/main.go` | 10143 | `057720329aad` | ADAPT | R16 | D27 | rewrite imports; target the async API |
| `cmd/server/main.go` | 10877 | `e6254fc51f13` | ADAPT | R2 | D9, D17 | rewire for async admission; remove provider-specific comment |
| `go.mod` | 3284 | `127002789b63` | ADAPT | R17 | D9 | new module path; keep Go 1.26.0 (matches auth-service); audit licenses first |
| `go.sum` | 25308 | `d1e60c5fd389` | REJECT | R17 | D9 | regenerate; never copy |
| `internal/authclient/client.go` | 5829 | `0a465ebb0b52` | ADAPT | R9 | D16 | keep mint and cache; remove the degrade-to-caller-JWT path |
| `internal/authclient/client_test.go` | 4480 | `b25bb8de9d77` | PORT-WITH-SUBJECT | R9 | D16 | port with its subject |
| `internal/authn/jwks.go` | 1829 | `bc60f7d25c78` | ADAPT | R9 | D16, D98 | add clearance, department, revocation_epoch claims |
| `internal/authn/jwt.go` | 1696 | `b569ab2ff02c` | ADAPT | R9 | D16, D98 | same as jwks.go |
| `internal/circuit/circuit.go` | 5084 | `e349d9508e81` | ADAPT | R4 | D36 | keep fail-closed; add durable evidence |
| `internal/circuit/circuit_integration_test.go` | 5092 | `6500c5576d05` | PORT-WITH-SUBJECT | R4 | D36 | port with its subject |
| `internal/circuit/circuit_test.go` | 1300 | `5270ceee1ac6` | PORT-WITH-SUBJECT | R4 | D36 | port with its subject |
| `internal/clamav/client.go` | 3918 | `bd4670fc906b` | REJECT | R3 | D35 | rewrite: any reply other than OK is treated as malware |
| `internal/clamav/signature.go` | 1520 | `e24c7e2a4ef3` | ADAPT | R4 | D36 | keep freshness check; record evidence |
| `internal/config/config.go` | 2695 | `94c8c2ced947` | ADAPT | R17 | D9 | audit every default |
| `internal/handler/admin_handler.go` | 3978 | `f2f7f44ebb93` | ADAPT | R11 | D13 | admin policy API; re-scope roles via D98 |
| `internal/handler/bulk_upload_handler.go` | 8649 | `24acea166d5b` | ADAPT | R12 | D59, D60 | per-file results; one label per batch |
| `internal/handler/health.go` | 2246 | `9ffc35700788` | ADAPT | R14 | D17 |  |
| `internal/handler/ingestion_handler.go` | 9331 | `90fae9bc2ab0` | ADAPT | R2 | D21 | 202 Accepted plus status resource |
| `internal/handler/internal_documents_handler.go` | 2703 | `871d826d128e` | DEFER | R13 | D42 | ownership split with File Manager undecided |
| `internal/handler/openapi.go` | 432 | `5c40b8fd3031` | ADAPT | R14 | D5, D21 |  |
| `internal/handler/openapi.json` | 13122 | `2665ccdf955b` | REFERENCE | R14 | D5, D21 | reference for the new contract; do not copy |
| `internal/handler/openapi_test.go` | 1854 | `e8ed05809833` | ADAPT | R14 | D5 |  |
| `internal/handler/quarantine_admin_handler.go` | 2930 | `14354000b5f5` | REJECT | R6 | D39 | replaced by the rescan workflow API |
| `internal/handler/swagger_ui_handler.go` | 1731 | `03b3a1459739` | REJECT | R15 | none | serves a vendored bundle we do not need |
| `internal/handler/swaggerui/index.html` | 353 | `e5c6ee4dca74` | REJECT | R15 | none | vendored third-party UI |
| `internal/handler/swaggerui/init.js` | 195 | `32a6c9768715` | REJECT | R15 | none | vendored third-party UI |
| `internal/handler/swaggerui/swagger-ui-bundle.js` | 1452753 | `551e172e3c66` | REJECT | R15 | none | 1.4 MB vendored bundle; license not recorded |
| `internal/handler/swaggerui/swagger-ui.css` | 152071 | `c288710adea7` | REJECT | R15 | none | vendored third-party UI |
| `internal/handler/upload_ceiling_test.go` | 3268 | `6d59d5907767` | REFERENCE | R11 | D23 | behavior spec for request ceilings |
| `internal/metrics/metrics.go` | 3224 | `a4ce336a7912` | ADAPT | R14 | D17 | tenant is a metric label; review cardinality and invariant 12 |
| `internal/middleware/admin.go` | 1863 | `5b236203203a` | ADAPT | R9 | D16 | roles come from D98 claims |
| `internal/middleware/admin_test.go` | 1982 | `43d184836843` | PORT-WITH-SUBJECT | R9 | D16 | port with its subject |
| `internal/middleware/jwtauth.go` | 1998 | `15a03c16113f` | ADAPT | R9 | D16 |  |
| `internal/middleware/rfc7807.go` | 773 | `08edf6446413` | ADAPT | R14 | D17 |  |
| `internal/middleware/security.go` | 653 | `db8550efda55` | ADAPT | R14 | D17 |  |
| `internal/middleware/service_auth.go` | 1199 | `f8c6c27c44b3` | ADAPT | R10 | D16, D69 | static shared key; keep constant-time compare, mechanism decided later |
| `internal/middleware/tenant.go` | 870 | `b96e3c22e057` | ADAPT | R1 | D11 | tenant from verified identity only |
| `internal/riskdetect/riskdetect.go` | 5357 | `ccecb13b2807` | ADAPT | R5 | D30-D34 | keep magic-byte, script, double-extension, macro, encrypted-zip checks |
| `internal/riskdetect/riskdetect_test.go` | 3818 | `a34e3a7a2854` | PORT-WITH-SUBJECT | R5 | D31, D41 | port with its subject |
| `internal/service/admin_service.go` | 5557 | `bca2ecdfad12` | ADAPT | R11 | D13 |  |
| `internal/service/admin_service_test.go` | 1535 | `940394209e23` | PORT-WITH-SUBJECT | R11 | D13 | port with its subject |
| `internal/service/bulk_upload.go` | 13832 | `ac18f0939934` | ADAPT | R12 | D59 | adapt to async admission |
| `internal/service/bulk_upload_batch_integration_test.go` | 12784 | `175f98be764f` | REFERENCE | R12 | D59, D63 | behavior spec |
| `internal/service/bulk_upload_integration_test.go` | 8743 | `660ba0e304e2` | REFERENCE | R12 | D59, D63 | behavior spec |
| `internal/service/bulk_upload_test.go` | 3785 | `43baa8f61690` | PORT-WITH-SUBJECT | R12 | D59 | port with its subject |
| `internal/service/client_sync_subprocess_test.go` | 9233 | `7fa6a1cf5461` | REFERENCE | R12 | D55-D58 | behavior spec for resumable finalization |
| `internal/service/ingestion_exactly_once_integration_test.go` | 14374 | `cda61d16eebe` | REFERENCE | R2 | D15, D22 | behavior spec for exactly-once finalization |
| `internal/service/ingestion_saga_integration_test.go` | 9775 | `8edadf3cd979` | REJECT | R2 | D19-D22 | tests the synchronous saga we are removing |
| `internal/service/ingestion_service.go` | 32892 | `dd945862d531` | REJECT | R2 | D19-D22 | synchronous scan-and-forward saga; mine for idempotency ideas only |
| `internal/service/internal_document_integration_test.go` | 6261 | `fc4e24af4279` | DEFER | R13 | D42 |  |
| `internal/service/internal_document_service.go` | 2291 | `971a1dff17fd` | DEFER | R13 | D42 | ownership split with File Manager undecided |
| `internal/service/quarantine_admin_service.go` | 2436 | `dd759bd0c8c5` | REJECT | R6 | D39 | records INTEGRITY_VERIFIED without scanning |
| `internal/service/quarantine_integration_test.go` | 10303 | `75390270aced` | REJECT | R6 | D39 | tests metadata-only rescan |
| `internal/service/risk_evaluation.go` | 3730 | `7528507ac5f1` | ADAPT | R5 | D30 |  |
| `internal/service/upload_policy_error_test.go` | 4421 | `98153d31f988` | REFERENCE | R11 | D13 | behavior spec |
| `internal/store/admin_storage.go` | 2075 | `5f901ad34f5a` | DEFER | R11 | D13 | decide with the policy store |
| `internal/store/bulk_upload.go` | 12986 | `1aff0f19c33f` | ADAPT | R12 | D59 |  |
| `internal/store/bulk_upload_integration_test.go` | 4968 | `59a06bd317cf` | REFERENCE | R12 | D59, D63 | behavior spec |
| `internal/store/documents.go` | 18714 | `5b98d9c136f6` | ADAPT | R1 | D12, D99 | add label columns; transaction-local tenant context |
| `internal/store/outbox.go` | 4772 | `4ad042e41807` | ADAPT | R7 | D14, D49 | keep UUID v5 key and ON CONFLICT DO NOTHING; new envelope |
| `internal/store/outbox_integration_test.go` | 2931 | `204cbc794f63` | PORT-WITH-SUBJECT | R7 | D14 | port with its subject |
| `internal/store/postgres.go` | 3655 | `c281dba44119` | ADAPT | R1 | D11 | replace session-scoped tenant setting with transaction-local |
| `internal/store/redis.go` | 569 | `8af9ad0032bf` | ADAPT | R4 | D13 | transient state only |
| `internal/store/risk_registry.go` | 1241 | `e89ee5543319` | ADAPT | R5 | D30 |  |
| `internal/store/upload_batch.go` | 10382 | `8c049ad2bcb2` | ADAPT | R12 | D59 |  |
| `internal/store/upload_policies.go` | 5996 | `e9803522d5b3` | ADAPT | R11 | D13, D23 |  |
| `internal/temporal/starter.go` | 3434 | `e45fbc7c7a4a` | ADAPT | R8 | D46, D47 | move ID derivation to the shared package; start after promotion |
| `internal/tracing/tracing.go` | 2581 | `68396bea6c8c` | ADAPT | R14 | D17 | add redaction |
| `internal/validator/validator.go` | 3603 | `12ed46177deb` | ADAPT | R5 | D32 | add MIME and extension mismatch policy |
| `internal/validator/validator_test.go` | 7316 | `8cfaea9867cc` | PORT-WITH-SUBJECT | R5 | D32 | port with its subject |

## Result

All 74 files at the pin are classified; none is unclassified. No code has been
imported. D2 and this document were approved on 2026-10-02, which meets EG1. The open
license audit and the unconfirmed authorship do not block the approval but do
block the import.
