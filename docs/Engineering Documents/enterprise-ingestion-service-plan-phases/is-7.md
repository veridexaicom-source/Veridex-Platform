# Phase IS-7 — GitOps Deployment and Progressive Migration

Part of the [Enterprise Ingestion Service plan](../enterprise-ingestion-service-plan.md). Deliverable and gate IDs are defined there.

## 1. Objective

Advance the target service through Declared, Reconciled, Running, and live Verified
without exposing production data prematurely.

## 2. Preconditions and Dependencies

IS-1 through IS-6 Verified; namespace and ordering decisions authorized.

## 3. Scope

In: D76-D88. Out: final production acceptance. Prohibited: direct kubectl
deployment, same-change AppProject expansion/dependent Application, or unpinned images.

## 4. Processes Activated

GitOps reconciliation, dark canary, progressive routing, cutover, and rollback.

## 5. Invariants

Safeguards precede pods; each rollout step is observable and reversible; no dual identity writes.

## 6. Deliverables

D76-D88.

## 7. Capability Maturity

Capabilities advance through Declared, Reconciled, Running, and scoped live Verified.

Definitions, identical to the plan-wide Section 7:

- **Specified:** present in the architecture.
- **Coded:** substantive source exists.
- **Declared:** GitOps manifests exist and are reachable from a parent application.
- **Reconciled:** an Argo CD `Application` exists in the target cluster.
- **Running:** desired workloads are available and Services have ready EndpointSlices.
- **Verified:** the unit-specific functional and failure tests pass with retained evidence.

## 8. Technical Detail

Stage permissions separately, deploy dark, verify canary, compare behavior, and
enable cohorts with explicit abort thresholds.

## 9. Failure Model

Test failed sync, unhealthy rollout, canary failure, threshold breach, rollback,
mixed versions, and delayed events/workflows.

## 10. Observability and SLOs

All rollout decisions use D65-D75 signals and retained timestamps.

## 11. Security and Privacy

No tenant data before isolation, backup, network, secret, and canary evidence passes.
Content is synthetic until Phase IS-8 closes.

## 12. Migration and Compatibility

Execute D80-D87; defer contract cleanup until after rollback expiry.

## 13. Exit Gates

EG49-EG55.

## 14. Rollback

Use plan-wide Section 14 and D88; disable traffic before image/config reversal.

## 15. Residual Risks and Deferred Work

Unverified production-scale assumptions remain explicit for IS-8.

## 16. Evidence Manifest

Populate `docs/evidence/ingestion/phase-is-7/`.
