# Agent-Team Execution Profile for Standard 6.0.0

Status: `ACTIVE` and optional with Standard 6.0.0 upon the repository owner's
merge of its activation pull request. A packet must explicitly opt in. This
profile adds execution detail; it does not weaken the core standard or
`AGENTS.md`.

## 1. Roles

| Role | Produces | Must not do |
| --- | --- | --- |
| Owner | Decisions, scoped authorization, merge and closure | Fabricate evidence |
| Planner | Packet, D/EG, dependencies, risk, open and closed decisions, profile charter; runs on `claude-opus-5-5` | Implement or approve own packet |
| Plan Reviewer | Adversarial plan verdict | Approve own authored plan |
| Test Designer | Protected acceptance-test specification | Implement the feature |
| Gate-Test Implementer | Protected executable tests | Be the feature Builder or weaken approved assertions |
| Orchestrator | Deterministic assignments and stop events | Judge findings or change code/gates |
| Builder | Implementation, ordinary tests, IIR proof | Change approved D/EG semantics |
| Verifier | Independent reproduction and evidence | Fix implementation |
| Integrator | Candidate SHA, ordered integration, combined checks | Make silent semantic changes |
| Adversarial Reviewer | Attacks and exact-revision verdict | Modify or self-approve implementation |
| Security Reviewer | Control-bypass review | Lower security requirements |

## 2. Tier limits and budget

These are execution functions under repository roles preserved by the binding
activation decision; this profile creates no role by itself.

| Tier | Builder cap | Review cap | Security review |
| --- | ---: | ---: | --- |
| A | 5 | 11 | Required independent specialist |
| B | 3 | 5 | Required when security-relevant |
| C | 1 | 1 | Triggered by affected controls |

Every opted-in packet declares an economic review budget and cost unit. Budget
exhaustion stops work; it never removes a security review. Tier B requires a
recorded owner-approved reason before review pass 4 or 5 and before spending
more than half the budget. Raising a cap or budget requires a recorded owner
decision. Counts and costs follow the packet across sessions and candidates.

## 3. Review routing

Capability classes are tool-neutral:

- `S`: deterministic mechanical work;
- `M`: ordinary implementation and tests;
- `L`: architecture, migration, security, complex debugging, and adversarial review.

Planning, final review, and Tier A security review use Class L. Planning
always routes to Claude Opus 5.5 (`claude-opus-5-5`), as core Section 1
requires; no equal-or-stronger substitute applies to the Planner. A Tier B
intermediate Delta Review MAY use Class M when it is independent and not weaker
than the Builder. A confirmed material defect routes the next pass to Class L.
Actual model mappings and prices live in the validated routing file; unavailable
routes block or use an approved equal-or-stronger route, never a downgrade.

## 4. Deterministic execution

The Orchestrator reads the approved packet and immutable event history. It
calculates eligibility, leases, counts, budgets, hashes, and stops. It does not
judge severity, infer maturity, use target credentials, approve, or merge.

Use one immutable event file per event. Each contains schema version, packet and
candidate hashes, run/sequence IDs, role, D/EG, UTC time, status, review type and
delta scope, cost, prior-event hash, and evidence links. Derived summaries are
replaceable views, never authority. Assignments are idempotent by
`(run_id, deliverable_id, attempt)`. One active lease exists per deliverable and
mutable resource.

## 5. Review and verification loop

1. Planner and independent Plan Reviewer freeze the approved packet.
2. Builder implements one deliverable in an isolated worktree.
3. Verifier independently reruns applicable gates and finding reproductions.
4. Adversarial Reviewer examines the exact candidate and retained evidence.
5. Builder fixes confirmed findings; Verifier and Reviewer attack the fix.
6. A final fresh Full Context Review covers the whole candidate and history.
7. Integrator rebases in dependency order and reruns combined checks.
8. Owner-controlled merge occurs separately.
9. Post-merge Verifier collects authorized target-bound evidence.

A material finding states a reproducible gate, invariant, trust-boundary,
security, or `MUST` violation. The Verifier gets one attempt; security,
authorization, tenancy, secret-custody, and data-loss findings get two different
methods, with a separate Verifier session where available and always subject to
the core's mandatory acknowledgement rule. Unreproduced findings
are `UNCONFIRMED`, retained as expiring risks, and acknowledged by the owner
before PR opening for Tier A or those sensitive categories.

## 6. PR gate

Before opening a PR, verify scope traceability, protected gates, Verifier
reruns, secrets and pins, rollback, IIR, over-design, security assurance, exact
candidate hash, and a clean final verdict. Any byte or packet change makes the
verdict stale. GitHub CI and an eligible independent PR reviewer then assess the
exact GitHub SHA. No review claims perfect correctness.

## 7. Stop codes

| Code | Meaning |
| --- | --- |
| `PLANNING_BLOCKED` | Planning did not converge |
| `BLOCKED_DEPENDENCY` | No eligible deliverable |
| `CHANGE_REQUEST` | Approved semantics or a gate is defective |
| `BLOCKED_ISOLATION` | Parallel work collides |
| `BLOCKED_BUILD` | Builder cap reached |
| `UNCONFIRMED` | Finding not reproduced within allowed attempts |
| `BLOCKED_OSCILLATION` | Same finding returned after two fixes |
| `BLOCKED_FINDINGS` | Material findings remain before the cap |
| `BLOCKED_REVIEW_CAP` | Review cap ended with material findings |
| `BLOCKED_BUDGET` | Economic budget exhausted |
| `STALE_REVIEW` | Candidate or packet changed |
| `BLOCKED_CI_DIVERGENCE` | CI contradicts retained verification |
| `FAIL_WRONG_TARGET` | Target identity mismatch |
| `AUTHORIZATION_REQUIRED` | Required authority is absent |
| `BLOCKED_ROUTING` | Required capability class is unavailable |

Rollout is sequential: schema dry run on historical evidence, one-Builder pilot,
two-Builder pilot on disjoint work, Orchestrator dry run, then optional active
orchestration. Merge, destructive authorization, exception, and closure remain
owner actions.
