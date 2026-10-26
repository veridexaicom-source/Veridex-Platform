# Phase IS-5 — Resumable and Bulk Uploads

Part of the [Enterprise Ingestion Service plan](../enterprise-ingestion-service-plan.md). Deliverable and gate IDs are defined there.

## 1. Objective

Integrate replica-safe resumable and bounded bulk uploads with asynchronous admission.

## 2. Preconditions and Dependencies

IS-2 and IS-4 Verified; Client Sync contract approved.

## 3. Scope

In: D55-D64, D112. Out: native clients. Prohibited: client-authoritative tenant,
offset, completion, or identity decisions.

## 4. Processes Activated

Chunk append/finalization, bulk admission, session/batch expiry, client reconciliation.

## 5. Invariants

Server state wins; concurrent requests serialize; one session yields one document.

## 6. Deliverables

D55-D64, D112 (upload-hook rules, v0.15).

## 7. Capability Maturity

Resumable/bulk capabilities advance through isolated Verified.

Definitions, identical to the plan-wide Section 7:

- **Specified:** present in the architecture.
- **Coded:** substantive source exists.
- **Declared:** GitOps manifests exist and are reachable from a parent application.
- **Reconciled:** an Argo CD `Application` exists in the target cluster.
- **Running:** desired workloads are available and Services have ready EndpointSlices.
- **Verified:** the unit-specific functional and failure tests pass with retained evidence.

## 8. Technical Detail

Port K3s-HA session/RLS/exactly-once patterns, then adapt finalization to D19-D22. <!-- provider-drift-ok: read-only source platform reference, nothing deployed there -->
The label is fixed at session or batch creation; finalization ignores any
client-supplied label (Section 8.6).

## 9. Failure Model

Test replica loss, overlapping chunks, lost responses, stale clients, duplicate
finalization, partial batches, and expiry races.

## 10. Observability and SLOs

Measure active sessions, offset conflicts, restart recovery, batch progress, and expiry lag.

## 11. Security and Privacy

Cross-tenant session enumeration/resume/finalize attempts must be indistinguishable and denied.

## 12. Migration and Compatibility

Maintain structured conflict semantics and migrate browser state with versioned fixtures.

## 13. Exit Gates

EG35-EG41. EG37 is a protected gate (plan Section 13) and gains the lost and forged hook cases.

## 14. Rollback

Disable resumable/bulk creation, preserve existing session/status access, and expire safely.

## 15. Residual Risks and Deferred Work

Client-side queues shape load but never substitute for server controls.

## 16. Evidence Manifest

Populate `docs/evidence/ingestion/phase-is-5/`.
