# Phase IS-8 — Production Acceptance and Closure

Part of the [Enterprise Ingestion Service plan](../enterprise-ingestion-service-plan.md). Deliverable and gate IDs are defined there.

## 1. Objective

Prove the deployed ingestion service satisfies its security, correctness,
recovery, performance, and GitOps invariants and close the plan.

## 2. Preconditions and Dependencies

IS-7 Verified; independent reviewer and authorized test window available.

## 3. Scope

In: D89-D95, D114. Out: unrelated downstream feature validation. Prohibited: closure
from stale, partial, mocked, or lower-proof evidence.

## 4. Processes Activated

All plan processes become production-eligible after closure authorization.

## 5. Invariants

All plan-wide invariants remain true during adversarial, recovery, and rollback tests.

## 6. Deliverables

D89-D95, D114 (custody anchoring, v0.15; deferred until unit 86 exists and tracked by EG61 until then).

## 7. Capability Maturity

Every required capability reaches Verified with complete prior-state evidence.

Definitions, identical to the plan-wide Section 7:

- **Specified:** present in the architecture.
- **Coded:** substantive source exists.
- **Declared:** GitOps manifests exist and are reachable from a parent application.
- **Reconciled:** an Argo CD `Application` exists in the target cluster.
- **Running:** desired workloads are available and Services have ready EndpointSlices.
- **Verified:** the unit-specific functional and failure tests pass with retained evidence.

## 8. Technical Detail

Audit deployed digests, contracts, schema, GitOps ownership, workflows, streams,
policies, stores, alerts, and recovery artifacts against this plan revision.

## 9. Failure Model

Execute the complete D7/D72 matrix and record all deviations.

## 10. Observability and SLOs

Complete the D92 observation window and confirm alerts/dashboards remain truthful.

## 11. Security and Privacy

Complete independent threat-model review, tenant attacks, access tests, secret
rotation negatives, and evidence-residue scanning.

## 12. Migration and Compatibility

Confirm legacy path disablement, rollback-window status, and cleanup readiness.

## 13. Exit Gates

EG56-EG62.

## 14. Rollback

Closure does not remove rollback. Retain the prior compatible version and data
contracts until the approved expiry and cleanup gate.

## 15. Residual Risks and Deferred Work

Every open item requires owner, severity, control, expiry, and closure phase;
unaccepted critical/high risk blocks closure.

## 16. Evidence Manifest

Complete D95 at `docs/evidence/ingestion/closure.md` with plan commit/hash,
tested commit, digests, target identity, UTC windows, commands, results, and limitations.
