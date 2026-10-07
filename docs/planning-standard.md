# Planning and Phase Authoring Standard

All new plans and phase plans in this repository must use the canonical
[plan and phase template](templates/plan-and-phase-template.md). This includes
architecture, implementation, migration, gap-closure, and multi-phase plans.
The rule is tool-neutral: a human or any approved planning agent may author the
plan, including an agent running in Codex, Claude Code, Kilo Code, Cursor,
Copilot, or another compatible harness. Conformance is determined by the
repository standard and validation, not by which model produced the plan.

## Applicability

- Use the template for every new plan.
- Use it when an existing plan is materially revised or receives a new phase.
- Repeat all sixteen sections for every phase in a multi-phase plan.
- Preserve historical plans, closure records, incidents, and retained evidence
  in their original form. A superseding plan uses the template and links back.
- A required section may say `Not applicable` with a reason; it may not be omitted.

## Mandatory Capability Maturity Verification

Every plan, phase, build-status record, and closure verification must evaluate
every material capability using these exact states and meanings:

- **Specified:** present in the architecture.
- **Coded:** substantive source exists.
- **Declared:** GitOps manifests exist and are reachable from a parent application.
- **Reconciled:** an Argo CD `Application` exists in the target cluster.
- **Running:** desired workloads are available and Services have ready EndpointSlices.
- **Verified:** the unit-specific functional and failure tests pass with retained evidence.

The states are cumulative and cannot be skipped. Repository-only inspection
cannot establish Reconciled, Running, or live Verified status. A regression,
changed revision, missing target identity, or invalid evidence demotes the
capability to the highest state still proved.

## Required Sections

1. Objective
2. Preconditions and Dependencies
3. Scope
4. Processes Activated
5. Invariants
6. Deliverables
7. Capability Maturity
8. Technical Detail
9. Failure Model
10. Observability and SLOs
11. Security and Privacy
12. Migration and Compatibility
13. Exit Gates
14. Rollback
15. Residual Risks and Deferred Work
16. Evidence Manifest

## Numbering and Evidence

- Deliverable IDs (`D1`, `D2`, ...) and Exit Gate IDs (`EG1`, `EG2`, ...) are
  cumulative within a plan and never restart at phase boundaries.
- Published IDs are immutable and never reused.
- Every Exit Gate maps to deliverables, invariants, or maturity transitions.
- Evidence identifies the plan revision, tested commit, image digest when
  applicable, target identity, UTC window, commands, proof class, result, and
  limitations.

## Closure Rule

A phase closes only when every mandatory Exit Gate passes, every capability
reaches its required maturity state (normally Verified), rollback is viable
and tested to the required risk level, residual risks are explicit and
authorized, and the Evidence Manifest is complete.

`Coded`, `Declared`, `Reconciled`, and `Running` are progress states. None is a
synonym for complete or Verified.
