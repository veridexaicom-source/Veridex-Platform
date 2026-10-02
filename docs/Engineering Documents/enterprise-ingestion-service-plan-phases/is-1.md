# Phase IS-1 — Tenant-Safe Transactional Core

Part of the [Enterprise Ingestion Service plan](../enterprise-ingestion-service-plan.md). Deliverable and gate IDs are defined there.

## 1. Objective

Port and harden the proven identity, RLS, idempotency, policy, and outbox
foundations, and add classification and access control, without activating
uploads. The shared workflow-ID package is D46 in Phase IS-4.

## 2. Preconditions and Dependencies

IS-0 Verified; production-equivalent PostgreSQL test role available.

## 3. Scope

In: D9-D17, D99-D100, D104. Out: object admission and deployment. Prohibited:
owner/BYPASSRLS runtime connections or session-wide tenant GUCs.

## 4. Processes Activated

None externally; internal contracts become executable.

## 5. Invariants

Tenant context is transaction-local; business write and outbox event are atomic;
session replay produces one identity.

## 6. Deliverables

D9-D17, D99-D100, D104.

## 7. Capability Maturity

Transactional core advances from Specified to Coded and Verified in integration;
Declared/Reconciled/Running remain No.

Definitions, identical to the plan-wide Section 7:

- **Specified:** present in the architecture.
- **Coded:** substantive source exists.
- **Declared:** GitOps manifests exist and are reachable from a parent application.
- **Reconciled:** an Argo CD `Application` exists in the target cluster.
- **Running:** desired workloads are available and Services have ready EndpointSlices.
- **Verified:** the unit-specific functional and failure tests pass with retained evidence.

## 8. Technical Detail

Port narrow K3s-HA patterns only after D2-D3 acceptance; use non-owner roles, <!-- provider-drift-ok: read-only source platform reference, nothing deployed there -->
FORCE RLS where required, deterministic identity conventions, and the D99 label,
department, and eyes-only schema.

## 9. Failure Model

Inject crashes before/after business/outbox writes and concurrent replay races.

## 10. Observability and SLOs

Expose database, idempotency-conflict, policy, and transaction-failure metrics.

## 11. Security and Privacy

Run cross-tenant read/write attacks through the real runtime role and code path.

## 12. Migration and Compatibility

Use new expand-only schemas; no existing data contract is removed.

## 13. Exit Gates

EG9-EG14, EG64.

## 14. Rollback

Remove undeployed code; reverse only unreleased disposable migrations.

## 15. Residual Risks and Deferred Work

External storage and workflow behavior intentionally remains unproved.

## 16. Evidence Manifest

Populate `docs/evidence/ingestion/phase-is-1/`.
