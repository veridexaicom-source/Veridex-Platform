# Phase IS-6 — Operations, Scaling, and Recovery

Part of the [Enterprise Ingestion Service plan](../enterprise-ingestion-service-plan.md). Deliverable and gate IDs are defined there.

## 1. Objective

Prove the service remains bounded, observable, secure, and recoverable under load and failure.

## 2. Preconditions and Dependencies

IS-2 through IS-5 Verified in isolated runtime.

## 3. Scope

In: D65-D75, D110. Out: production traffic. Prohibited: CPU-only scaling or untested recovery claims.

## 4. Processes Activated

Alerting, autoscaling, backup/restore, operational response, and chaos verification.

## 5. Invariants

Scaling preserves fairness and limits; recovery is idempotent and does not duplicate effects.

## 6. Deliverables

D65-D75, D110 (quarantine review age alert, v0.15).

## 7. Capability Maturity

Operational capabilities advance through isolated Verified.

Definitions, identical to the plan-wide Section 7:

- **Specified:** present in the architecture.
- **Coded:** substantive source exists.
- **Declared:** GitOps manifests exist and are reachable from a parent application.
- **Reconciled:** an Argo CD `Application` exists in the target cluster.
- **Running:** desired workloads are available and Services have ready EndpointSlices.
- **Verified:** the unit-specific functional and failure tests pass with retained evidence.

## 8. Technical Detail

Scale on backlog/latency/capacity, enforce disruption budgets, and use one
authoritative restore mechanism per dataset.

## 9. Failure Model

Run D72 across pods, nodes, database, object storage, NATS, Temporal, auth, and network paths.

## 10. Observability and SLOs

Complete D65-D66 and demonstrate alert delivery, missed-run detection, and bounded cardinality.

## 11. Security and Privacy

Prove network isolation, service identity, secret rotation, and telemetry redaction.

## 12. Migration and Compatibility

Operations support both versions through the rollout/rollback window.

## 13. Exit Gates

EG42-EG48, EG71, EG77. EG71 is a protected gate (plan Section 13) and gains the journal rebuild and allowlist suspension cases.

## 14. Rollback

Revert scaling/alert/config changes through Git while preserving state and evidence.

## 15. Residual Risks and Deferred Work

Any missed RPO/RTO or load target blocks IS-7 or requires explicit plan revision.

## 16. Evidence Manifest

Populate `docs/evidence/ingestion/phase-is-6/`.
