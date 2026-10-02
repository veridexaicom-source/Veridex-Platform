# Phase IS-0 — Architecture, Contracts, and Reuse Boundary

Part of the [Enterprise Ingestion Service plan](../enterprise-ingestion-service-plan.md). Deliverable and gate IDs are defined there.

## 1. Objective

Approve a buildable architecture and a file-by-file K3s-HA reuse boundary. <!-- provider-drift-ok: read-only source platform reference, nothing deployed there -->

## 2. Preconditions and Dependencies

Approved stack and access to the sibling source repository.

## 3. Scope

In: D1-D8, D96-D98. Out: target service code or deployment. Prohibited:
importing code before provenance, threat, and transaction-boundary review.

## 4. Processes Activated

None; this phase specifies processes only.

## 5. Invariants

No implementation begins with unresolved ownership, data-loss, or tenant
isolation questions.

## 6. Deliverables

D1-D8, D96-D98.

## 7. Capability Maturity

Target: architecture and contracts are approved and Specified; contract schemas
reach Verified through their unit tests; runtime capabilities remain not Coded.
Apply the exact Specified/Coded/Declared/Reconciled/Running/Verified
definitions in the plan-wide Section 7.

Definitions, identical to the plan-wide Section 7:

- **Specified:** present in the architecture.
- **Coded:** substantive source exists.
- **Declared:** GitOps manifests exist and are reachable from a parent application.
- **Reconciled:** an Argo CD `Application` exists in the target cluster.
- **Running:** desired workloads are available and Services have ready EndpointSlices.
- **Verified:** the unit-specific functional and failure tests pass with retained evidence.

## 8. Technical Detail

Resolve the raw/trusted boundary, state machine, relay owner, schema evolution,
retention, provisional SLOs, migration contract, the named `isolated_runtime`
environment, and the access model (levels, eyes-only list, clearance source,
downgrade approver).

## 9. Failure Model

Use D7; every external and transaction boundary must have a durable outcome and owner.

## 10. Observability and SLOs

Approve D6; unmeasured proposed values remain assumptions.

## 11. Security and Privacy

Complete D4 and classify raw, quarantine, metadata, events, evidence, and logs.
Include access-control abuse cases and the D96 access model.

## 12. Migration and Compatibility

Complete D2-D3 and D8; explicitly accept or reject each reused package/pattern.

## 13. Exit Gates

EG1-EG8, EG63.

## 14. Rollback

Revert plan approval; no runtime or data exists.

## 15. Residual Risks and Deferred Work

No high/critical architecture risk may pass into IS-1 without an authorized,
expiring control.

## 16. Evidence Manifest

Populate the first row of the plan-wide manifest.
