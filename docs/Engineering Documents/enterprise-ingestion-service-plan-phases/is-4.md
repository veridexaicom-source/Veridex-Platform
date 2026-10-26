# Phase IS-4 — Trusted Promotion, Events, and Workflow Dispatch

Part of the [Enterprise Ingestion Service plan](../enterprise-ingestion-service-plan.md). Deliverable and gate IDs are defined there.

## 1. Objective

Promote clean documents exactly once, publish governed events, and start durable processing.

## 2. Preconditions and Dependencies

IS-3 Verified; File Manager contract and outbox relay ownership approved.

## 3. Scope

In: D42-D54, D103, D109. Out: OCR/NLP implementation. Prohibited: premature uploaded events
or NATS-triggered workflow starts when the owning service can start directly.

## 4. Processes Activated

Trusted promotion, outbox relay, document events, and ProcessDocument dispatch.

## 5. Invariants

Uploaded means trusted registration; event and workflow effects are replay-safe.

## 6. Deliverables

D42-D54, D103, D109 (status and usage events, v0.15).

## 7. Capability Maturity

Promotion/event/dispatch advances through isolated Verified.

Definitions, identical to the plan-wide Section 7:

- **Specified:** present in the architecture.
- **Coded:** substantive source exists.
- **Declared:** GitOps manifests exist and are reachable from a parent application.
- **Reconciled:** an Argo CD `Application` exists in the target cluster.
- **Running:** desired workloads are available and Services have ready EndpointSlices.
- **Verified:** the unit-specific functional and failure tests pass with retained evidence.

## 8. Technical Detail

Use registry-backed promotion, deterministic workflow IDs, restart sweeps,
versioned envelopes, exact stream coverage, DLQ, and lineage propagation.

## 9. Failure Model

Inject File Manager ambiguity, Temporal outage, NATS outage, relay poison events,
and duplicate/reordered delivery.

## 10. Observability and SLOs

Measure promotion, outbox, dispatch, DLQ, and end-to-end correlation latency.

## 11. Security and Privacy

Limit publishers/consumers to required subjects and prevent classified metadata leakage.

## 12. Migration and Compatibility

Version event names; provide compatibility fixtures for every migrated consumer.

## 13. Exit Gates

EG28-EG34, EG67, EG68, EG70, EG76. EG67 and EG76 are protected gates (plan Section 13).

## 14. Rollback

Stop new promotion/dispatch, retain outbox/workflows, and run compatible reconcilers.

## 15. Residual Risks and Deferred Work

Downstream service readiness remains owned by their phases.

## 16. Evidence Manifest

Populate `docs/evidence/ingestion/phase-is-4/`.
