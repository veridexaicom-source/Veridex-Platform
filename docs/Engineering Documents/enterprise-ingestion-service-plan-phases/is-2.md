# Phase IS-2 — Durable Asynchronous Admission

Part of the [Enterprise Ingestion Service plan](../enterprise-ingestion-service-plan.md). Deliverable and gate IDs are defined there.

## 1. Objective

Stream authenticated uploads into the durable raw zone and return a
stable `202 Accepted` identity without synchronous scanning or promotion.

## 2. Preconditions and Dependencies

IS-1 Verified; raw storage and recovery design approved.

## 3. Scope

In: D18-D29, D101-D102, D113. Out: clean promotion and document processing. Prohibited: full-file
memory buffering or acknowledgement before durable raw storage.

## 4. Processes Activated

Upload admission and orphan reconciliation in an isolated environment.

## 5. Invariants

Acknowledged means durable raw bytes plus stable identity; overload remains bounded.

## 6. Deliverables

D18-D29, D101-D102, D113 (API deprecation policy, v0.15).

## 7. Capability Maturity

Admission advances through Coded and isolated Verified; live states remain No.

Definitions, identical to the plan-wide Section 7:

- **Specified:** present in the architecture.
- **Coded:** substantive source exists.
- **Declared:** GitOps manifests exist and are reachable from a parent application.
- **Reconciled:** an Argo CD `Application` exists in the target cluster.
- **Running:** desired workloads are available and Services have ready EndpointSlices.
- **Verified:** the unit-specific functional and failure tests pass with retained evidence.

## 8. Technical Detail

Use streaming checksums, immutable object versions, atomic admission/outbox
commit, tenant/global admission control, and object/database reconciliation.

## 9. Failure Model

Test disconnects, pod kills, lost responses, object/DB split outcomes, and capacity exhaustion.

## 10. Observability and SLOs

Measure final-byte-to-durable-admission latency, memory, queue age, capacity, and fairness.

## 11. Security and Privacy

Raw objects are deny-by-default and unavailable through ordinary document APIs.

## 12. Migration and Compatibility

Expose versioned asynchronous status while preserving accepted legacy identifiers.

## 13. Exit Gates

EG15-EG20, EG65, EG78.

## 14. Rollback

Disable admission; retain and reconcile all admitted objects and identities.

## 15. Residual Risks and Deferred Work

Admitted objects are not trusted documents until IS-3 and IS-4.

## 16. Evidence Manifest

Populate `docs/evidence/ingestion/phase-is-2/`.
