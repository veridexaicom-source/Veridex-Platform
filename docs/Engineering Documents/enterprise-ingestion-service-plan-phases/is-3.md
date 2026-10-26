# Phase IS-3 — Inspection, Quarantine, and Rescan

Part of the [Enterprise Ingestion Service plan](../enterprise-ingestion-service-plan.md). Deliverable and gate IDs are defined there.

## 1. Objective

Produce trustworthy, evidence-backed security verdicts and a real quarantine/rescan lifecycle.

## 2. Preconditions and Dependencies

IS-2 Verified; approved scanner images/signature update path available.

## 3. Scope

In: D30-D41, D105, D106, D107, D108, D111. Out: OCR/content extraction. Prohibited: treating scanner errors as
malware, state-only rescans, or storing quarantine bytes in trusted storage.

## 4. Processes Activated

Content risk evaluation, malware scanning, quarantine, and rescan.

## 5. Invariants

Every verdict binds to immutable bytes and scanner evidence; only clean accepted
objects may proceed, except a named-signature false positive released under
OD-4a (plan invariant 4). Clean only when every engine returns OK (invariant 22).

## 6. Deliverables

D30-D41, D105; D106 (reserved placeholder for the retro-rescan plan, no work); D107 (false-positive appeal, release and allowlist), D108 (second engine), D111 (pinned ClamAV settings), all v0.15.

## 7. Capability Maturity

Inspection/quarantine advances through isolated Verified; live states remain No.

Definitions, identical to the plan-wide Section 7:

- **Specified:** present in the architecture.
- **Coded:** substantive source exists.
- **Declared:** GitOps manifests exist and are reachable from a parent application.
- **Reconciled:** an Argo CD `Application` exists in the target cluster.
- **Running:** desired workloads are available and Services have ready EndpointSlices.
- **Verified:** the unit-specific functional and failure tests pass with retained evidence.

## 8. Technical Detail

Parse content and archives structurally, classify all ClamAV responses, retain
bounded quarantine evidence, and model rescan as a durable workflow.

## 9. Failure Model

Test stale signatures, timeouts, protocol errors, crashes, malformed containers,
and retry exhaustion.

## 10. Observability and SLOs

Measure scan queue age, verdict latency, signature age, circuit state, quarantine
volume, and stuck rescans.

## 11. Security and Privacy

Use adversarial corpora and negative access tests; restrict rescan authorization
and custody actions.

## 12. Migration and Compatibility

Replace K3s-HA metadata-only quarantine/rescan behavior; do not preserve its false <!-- provider-drift-ok: read-only source platform reference, nothing deployed there -->
`INTEGRITY_VERIFIED` semantics.

## 13. Exit Gates

EG21-EG27, EG66, EG69, EG72, EG73 (reserved placeholder, never counted as passed and excluded from IS-3 closure), EG74, EG75. EG22 to EG24, EG69, EG72, EG74 and EG75 are protected gates (plan Section 13).

## 14. Rollback

Stop scanners, retain raw/quarantine bytes and pending states, and revert workers
without promoting content.

## 15. Residual Risks and Deferred Work

New file formats remain denied until registered and tested.

## 16. Evidence Manifest

Populate `docs/evidence/ingestion/phase-is-3/`.
