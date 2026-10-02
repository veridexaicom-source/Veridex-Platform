# Plan and Phase Template

Use this template for every new plan and every materially revised plan or
phase. Multi-phase plans repeat the complete numbered block for every phase.
Required sections may say `Not applicable` with a reason, but may not be
deleted. Deliverable (`D`) and Exit Gate (`EG`) numbering is cumulative and
never restarts at a phase boundary.

# [Plan or Phase Name]

## Document Control

| Field | Value |
| --- | --- |
| Status | `DRAFT` / `PROPOSED` / `APPROVED` / `ACTIVE` / `COMPLETE` / `SUPERSEDED` |
| Owner | [accountable owner] |
| Created | [YYYY-MM-DD] |
| Last revised | [YYYY-MM-DD] |
| Target | [environment or `Not applicable`] |
| Governing decisions | [references] |
| Supersedes | [reference or `None`] |

## 1. Objective

[Observable capability or outcome.]

## 2. Preconditions and Dependencies

- [Dependency and required maturity state.]

## 3. Scope

### 3.1 In Scope

- [Included work.]

### 3.2 Out of Scope

- [Excluded work and its owner.]

### 3.3 Prohibited Shortcuts

- [Shortcut that would violate an invariant or produce false evidence.]

## 4. Processes Activated

| Process | Owner | Trigger | Inputs | Outputs | Failure destination | Change |
| --- | --- | --- | --- | --- | --- | --- |
| [ID/name] | [owner] | [trigger] | [contract] | [contract] | [retry/DLQ/manual] | `NEW` / `MODIFIED` / `MIGRATED` / `VERIFIED` |

## 5. Invariants

1. [Invariant preserved through success, failure, retry, rollback, and recovery.]

## 6. Deliverables

| ID | Deliverable | Type | Owner | Repository path | Depends on |
| --- | --- | --- | --- | --- | --- |
| D1 | [Artifact] | [contract/code/migration/test/manifest/runbook/evidence] | [owner] | [path] | [IDs or `None`] |

## 7. Capability Maturity

Every material capability must be evaluated against all six cumulative states:

- **Specified:** present in the architecture.
- **Coded:** substantive source exists.
- **Declared:** GitOps manifests exist and are reachable from a parent application.
- **Reconciled:** an Argo CD `Application` exists in the target cluster.
- **Running:** desired workloads are available and Services have ready EndpointSlices.
- **Verified:** the unit-specific functional and failure tests pass with retained evidence.

### 7.1 Specified

Record the architecture, behavior, boundaries, dependencies, invariants,
failure semantics, and acceptance criteria.

### 7.2 Coded

Identify substantive source, contracts, migrations, and tests. Stubs,
placeholders, generated shells, and unexecuted tests do not qualify.

### 7.3 Declared

Identify the version-controlled GitOps manifests and the parent
`Application`/`ApplicationSet` path that reaches them.

### 7.4 Reconciled

Record the target Argo CD `Application`, intended revision, sync/health status,
target identity, and observation time. Repository rendering does not qualify.

### 7.5 Running

Record workload availability, successful Jobs, ready EndpointSlices, probes,
and required dependency/network reachability. Running does not prove behavior.

### 7.6 Verified

Record retained functional, security, isolation, recovery, and failure-test
evidence tied to the tested commit, image digest, target identity, UTC time
window, commands, results, and limitations.

| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required state | Evidence |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- | --- |
| [Capability] | No | No | No | No | No | No | `Verified` | [evidence] |

The states are cumulative. A capability cannot skip a state. Invalidated or
stale evidence demotes it to the highest state still proved. Use `N/A` only
with a written reason.

## 8. Technical Detail

### 8.1 Architecture and Ownership

[Components, boundaries, ownership, decisions, and rejected alternatives.]

### 8.2 State and Data Model

[State machine, SQL/RLS, object layout, retention, and lifecycle.]

### 8.3 API and Event Contracts

[OpenAPI/event schemas, versioning, compatibility, and generated clients.]

### 8.4 Transactions, Idempotency, and Ordering

[Transaction boundaries, keys, deduplication, concurrency, and ordering.]

### 8.5 Runtime and Capacity Model

[Resources, admission control, backpressure, scaling, and capacity.]

Label material claims `VERIFIED`, `DOCUMENTED`, `ASSUMED`, or `UNKNOWN`.

## 9. Failure Model

| Failure | Durable state | Caller result | Retry/recovery owner | Reconciliation | Alert threshold |
| --- | --- | --- | --- | --- | --- |
| [Failure] | [state] | [result] | [owner] | [mechanism] | [threshold] |

## 10. Observability and SLOs

| SLI | SLO/threshold | Measurement | Alert | Dashboard |
| --- | --- | --- | --- | --- |
| [indicator] | [target] | [metric/query] | [rule] | [location] |

## 11. Security and Privacy

- Authentication and authorization: [controls and negative tests].
- Tenant isolation: [RLS/store filters/adversarial proof].
- Network/workload identity: [policies and TLS/mTLS].
- Secrets/encryption: [mechanism and rotation].
- Data/PII: [classification, redaction, and retention].
- Abuse controls: [limits and tests].
- Audit/custody: [events and integrity].

## 12. Migration and Compatibility

- Current-to-target transition: [steps].
- Database evolution: [expand/migrate/contract].
- Mixed-version behavior: [supported combinations].
- API/event compatibility: [policy/tests].
- Backfill and reconciliation: [method].
- Cutover and point of no return: [details].

## 13. Exit Gates

| ID | Assertion | Method/command | Proof class | Pass threshold | Evidence |
| --- | --- | --- | --- | --- | --- |
| EG1 | [Falsifiable assertion] | [test/probe] | [static/unit/integration/isolated_runtime/live_runtime] | [threshold] | [path] |

All mandatory Exit Gates must pass before closure. Each gate must advance or
validate a maturity state and must not report a lower proof class as a higher
one.

## 14. Rollback

### 14.1 Triggers and Authority

[Conditions and authorizer.]

### 14.2 Application and GitOps Reversal

[Version-controlled reversal.]

### 14.3 Database and Data Handling

[Forward repair, compatibility, backups, and destructive boundary.]

### 14.4 Event, Workflow, and Object Handling

[Treatment of in-flight and durable work.]

### 14.5 Rollback Verification

[Checks proving restoration without data loss or unsafe drift.]

## 15. Residual Risks and Deferred Work

| Risk/work | Severity | Temporary control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |
| [item] | [severity] | [control] | [owner] | [date] | [phase] |

## 16. Evidence Manifest

| Evidence | D/EG | Proof class | Commit | Image digest | Target identity | UTC window | Result |
| --- | --- | --- | --- | --- | --- | --- | --- |
| [path] | [IDs] | [class] | [SHA] | [digest/N/A] | [target] | [time] | `PASS` / `FAIL` / `PARTIAL` |

Evidence must be immutable or content-addressed, contain no secrets or tenant
data, and state its limitations.
