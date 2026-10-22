# Plan and Closure Templates for Standard 6.0.0

Status: `ACTIVE` with Standard 6.0.0 upon the repository owner's merge of its
activation pull request. They keep forms out of the normative core.

## Plan, phase, or unit packet

Every packet uses these sixteen numbered sections plus the unnumbered
Decisions and Unit Register sections. A section may say `Not applicable`
only with a reason and alternative control.

```markdown
# [Plan, Phase, or Unit Name]

## Document Control

| Field | Value |
| --- | --- |
| Status | `DRAFT` / `PROPOSED` / `APPROVED` / `ACTIVE` / `COMPLETE` / `SUPERSEDED` |
| Plan ID and revision | [stable ID and immutable revision] |
| Standard version | `VERIDEX-PLAN-STANDARD` 6.0.0 |
| Owner / approver | [accountable owner / approval authority] |
| Planner / model | [planner identity] / `claude-opus-5-5` (Claude Opus 5.5) |
| Created / revised | [YYYY-MM-DD HH:MM UTC] / [YYYY-MM-DD HH:MM UTC] |
| Target | [identity or N/A] |
| Ledger rows / parent / ID registry | [repository-relative links] |
| Supersedes | [link or None] |

## Decisions

### Open Decisions
Decisions still to be made. Write `None open.` when there are none.

#### PD-1: [question to decide]
- Decider: [owner, or the role for a choice `AGENTS.md` leaves to agents]
- Needed by: [deliverable, Exit Gate, or YYYY-MM-DD HH:MM UTC it blocks]

| Option | What it means | Ramifications (benefits, costs, risks, reversibility) |
| --- | --- | --- |
| A | [option] | [ramifications] |
| B | [option] | [ramifications] |

- Recommended: Option [A or B] — [reason]. The recommendation does not decide.

### Closed Decisions
Decisions already made. Write `None closed.` when there are none. A row keeps
the open decision's ID and repeats its question word for word.

| ID | Decision | Chosen option | Decided by / binding record | Closed (UTC) |
| --- | --- | --- | --- | --- |
| PD-[n] | [question] | [option] | [decider / ledger row, pull request, or record] | [YYYY-MM-DD HH:MM UTC] |

## 1. Objective
[Observable outcome.]

## 2. Preconditions and Dependencies
[Each dependency and required maturity evidence.]

## 3. Scope
### 3.1 In Scope
### 3.2 Out of Scope
### 3.3 Prohibited Shortcuts

### 3.4 Applicability
| Area | Applies? | Reason / alternative proof |
| --- | --- | --- |
| Runtime | Yes/No | [reason/alternative proof] |
| Security | Yes/No | [reason; triggers cannot be waived] |
| Tenancy | Yes/No | [reason; triggers cannot be waived] |
| Migration | Yes/No | [reason; triggers cannot be waived] |
| Stateful work and recovery | Yes/No | [reason; triggers cannot be waived] |
| Section 12 trigger | Yes/No | [required authority; packet grants none] |
| Agent-Team | Yes/No | [reason] |

## 4. Processes Activated
| Process | Owner | Trigger | Inputs | Outputs | Failure destination | Change |
| --- | --- | --- | --- | --- | --- | --- |
| [process] | [owner] | [trigger] | [input] | [output] | [destination] | `NEW` / `MODIFIED` / `UNCHANGED` / `RETIRED` |

## 5. Invariants
[Numbered invariants covering success, failure, retry, rollback, and recovery.]

## 6. Deliverables
| ID | Outcome | Owner/layer/path | Dependencies | Risk/auth | Gate-test owner | Tests | Maturity | Exit Gate | Evidence | IIR | Repair | Closure |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |

## 7. Capability Maturity
| Capability | Specified | Coded | Declared | Reconciled | Running | Verified | Required | Effective | Evidence |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |

Specified evidence includes architecture and an independent adversarial
plan-review record.

## Unit Register
| Unit | Packet or record | Status | Effective maturity | Last verified revision | Updated (UTC) |
| --- | --- | --- | --- | --- | --- |

## 8. Technical Detail
### 8.1 Architecture and Ownership
### 8.2 State and Data Model
### 8.3 API and Event Contracts
### 8.4 Transactions, Idempotency, and Ordering
### 8.5 Runtime and Capacity
### 8.6 IIR Delivery
### 8.7 Agent-Team Charter
[Use the optional profile, or state N/A with reason.]

## 9. Failure Model
| Failure | Durable state | Caller result | Retry/recovery owner | Reconciliation | Alert |
| --- | --- | --- | --- | --- | --- |

## 10. Observability and SLOs
| SLI | Threshold | Measurement | Alert | Dashboard |
| --- | --- | --- | --- | --- |

## 11. Security and Privacy
[Assets/trust boundaries; authn/authz; production-equivalent RLS and cross-tenant read/write; replay/injection; network identity; secrets; data/PII; abuse; audit; negative/mutation tests; exact-revision security verdict.]

## 12. Migration and Compatibility
[Transition, database evolution, mixed versions, contracts, backfill, cutover.]

## 13. Exit Gates
| ID | Assertion | D/invariant | Maturity | Method | Proof class | Protected? / owner | Threshold | Evidence | Revalidation | Result |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |

### Protected Gate Ownership
| Gate/path | Builder | Specification owner | Test implementer | Approver/CODEOWNER | Independence result/evidence |
| --- | --- | --- | --- | --- | --- |
| [EG/path] | [identity] | [identity] | [identity] | [identity] | [PASS + immutable reference] |

Validators MUST reject missing roles, Builder self-approval, and forbidden identity
combinations; review evidence proves actual independence.

## 14. Rollback
[Triggers/authority, GitOps reversal, data compatibility, in-flight work, verification.]

## 15. Residual Risks and Deferred Work
| Risk/work | Severity | Control | Owner | Expiry | Closure phase |
| --- | --- | --- | --- | --- | --- |

## 16. Evidence Manifest
| Evidence | D/EG | Packet rev | Proof | Commit/image | Target | UTC | Captured by | Invocation | Hash/ID | Retention | Result | Limits |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |

### Review Manifest
| Seq | Counter | Role / security-pass status | Pass type | Packet hash | Candidate SHA | Reviewer / independence | Scope | Findings/status | Cost/budget | Verdict | UTC | Evidence |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |

### Execution authorization preflight
| Authority class | Command/resource scope | Identity | Expiry | Current-session evidence | Status |
| --- | --- | --- | --- | --- | --- |
| [class] | [exact scope] | [identity] | [UTC/N/A] | [sanitized pointer] | `AUTHORIZATION_REQUIRED` / `PRESENT` / `EXPIRED` |

Repository references describe the planned boundary but never replace
interactive current-session authorization where `AGENTS.md` requires it.

### Closure readiness
[Gates, maturity, repair, residual authorization, manifest completeness, status, closure-record link.]
```

## Separate closure record

```markdown
# [Plan/Phase/Unit ID] Closure Record

| Field | Value |
| --- | --- |
| Packet identity and revision | [path, ID, revision, standard] |
| Tested revision and artifacts | [commit and digests] |
| Target and UTC window | [identity/time or justified N/A] |
| Closure authority | [human repository owner and approval reference] |
| Independent reviewers | [roles, independence, exact revision] |
| Prior closure/reopen record | [link or None] |

## Capability maturity
[Complete six-state table.]

## Exit Gate results
[Every mandatory gate, method, proof, result, and evidence.]

## Evidence Manifest
[Complete manifest.]

## Rollback or forward repair
[Exercise, result, evidence, and limits.]

## Adversarial and security review
[Complete Review Manifest plus findings, fixes, attacks, and exact-revision verdicts.]

## Residual risks and authorization
[Risk, owner, expiry, decision, and closure condition.]

## Known limitations
[What this record does not prove.]

## Verdict
`PASS` / `FAIL` / `BLOCKED` — [reason]

Verdict UTC: [timestamp]
Approver: [human repository owner]
```
